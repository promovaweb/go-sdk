package supabase

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/promovaweb/go-sdk/infra/queue"
)

// APIError represents an error returned by the Supabase PostgREST RPC API.
// Sensitive credentials (APIKey and BearerToken) are always redacted.
type APIError struct {
	StatusCode int
	Code       string
	Message    string
	Details    string
	Hint       string
	Endpoint   string
}

// Error implements the error interface.
func (e *APIError) Error() string {
	if e.Code != "" {
		return fmt.Sprintf("supabase queue: %s failed (status %d, code %s): %s", e.Endpoint, e.StatusCode, e.Code, e.Message)
	}
	return fmt.Sprintf("supabase queue: %s failed (status %d): %s", e.Endpoint, e.StatusCode, e.Message)
}

// APIConfig holds settings for connecting to Supabase Queues (pgmq) via PostgREST RPC.
type APIConfig struct {
	ProjectURL         string
	APIKey             string
	BearerToken        string
	QueueName          string
	DeadLetterQueue    string
	ContentProfile     string
	VisibilityTimeout  time.Duration
	DefaultMaxAttempts int
	HTTPClient         *http.Client
}

// APIStore implements queue.Queue over Supabase Queues PostgREST RPC endpoints
// (/rest/v1/rpc/send, /read, /delete, /archive).
type APIStore struct {
	projectURL         string
	apiKey             string
	bearerToken        string
	queueName          string
	dlqName            string
	contentProfile     string
	visibilityTimeout  time.Duration
	defaultMaxAttempts int
	httpClient         *http.Client
	now                func() time.Time

	seq atomic.Uint64

	mu          sync.Mutex
	inflight    map[string]inflightEntry
	deadLetters []queue.Job
}

var _ queue.Queue = (*APIStore)(nil)

// NewAPIStore creates a new PostgREST RPC-backed Supabase Queue store.
func NewAPIStore(cfg APIConfig, opts ...Option) (*APIStore, error) {
	projectURL := strings.TrimRight(strings.TrimSpace(cfg.ProjectURL), "/")
	if projectURL == "" {
		return nil, fmt.Errorf("%w: project_url is required", ErrInvalidConfig)
	}
	parsed, err := url.Parse(projectURL)
	if err != nil || parsed.Scheme == "" || parsed.Host == "" {
		return nil, fmt.Errorf("%w: invalid project_url", ErrInvalidConfig)
	}

	apiKey := strings.TrimSpace(cfg.APIKey)
	if apiKey == "" {
		return nil, fmt.Errorf("%w: api_key is required", ErrInvalidConfig)
	}

	bearerToken := strings.TrimSpace(cfg.BearerToken)
	if bearerToken == "" {
		bearerToken = apiKey
	}

	o := defaultStoreOptions()
	if q := strings.TrimSpace(cfg.QueueName); q != "" {
		o.queueName = q
	}
	if dlq := strings.TrimSpace(cfg.DeadLetterQueue); dlq != "" {
		o.dlqName = dlq
	}
	if prof := strings.TrimSpace(cfg.ContentProfile); prof != "" {
		o.contentProfile = prof
	}
	if cfg.VisibilityTimeout > 0 {
		o.visibilityTimeout = cfg.VisibilityTimeout
	}
	if cfg.DefaultMaxAttempts > 0 {
		o.defaultMaxAttempts = cfg.DefaultMaxAttempts
	}
	if cfg.HTTPClient != nil {
		o.httpClient = cfg.HTTPClient
	}

	for _, opt := range opts {
		if opt != nil {
			opt(&o)
		}
	}

	if err := ValidateQueueName(o.queueName); err != nil {
		return nil, err
	}
	if o.dlqName != "" {
		if err := ValidateQueueName(o.dlqName); err != nil {
			return nil, fmt.Errorf("dead-letter queue: %w", err)
		}
	}

	if o.httpClient == nil {
		o.httpClient = &http.Client{Timeout: DefaultHTTPTimeout}
	}

	return &APIStore{
		projectURL:         projectURL,
		apiKey:             apiKey,
		bearerToken:        bearerToken,
		queueName:          o.queueName,
		dlqName:            o.dlqName,
		contentProfile:     o.contentProfile,
		visibilityTimeout:  o.visibilityTimeout,
		defaultMaxAttempts: o.defaultMaxAttempts,
		httpClient:         o.httpClient,
		now:                o.now,
		inflight:           make(map[string]inflightEntry),
	}, nil
}

// Enqueue publishes a job to the pgmq queue via POST /rest/v1/rpc/send.
func (s *APIStore) Enqueue(ctx context.Context, job queue.Job) (queue.Job, error) {
	prepared, delaySeconds, err := prepareJob(job, s.now(), s.seq.Add(1), s.defaultMaxAttempts)
	if err != nil {
		return queue.Job{}, err
	}

	reqBody := rpcSendRequest{
		QueueName:    s.queueName,
		Message:      prepared,
		SleepSeconds: delaySeconds,
	}
	if err := s.callRPC(ctx, "send", reqBody, nil); err != nil {
		return queue.Job{}, err
	}

	return prepared.Clone(), nil
}

// Dequeue claims the next ready job via POST /rest/v1/rpc/read.
// Returns (nil, queue.ErrEmpty) when no message is ready.
func (s *APIStore) Dequeue(ctx context.Context) (*queue.Job, error) {
	reqBody := rpcReadRequest{
		QueueName:    s.queueName,
		SleepSeconds: visibilitySeconds(s.visibilityTimeout),
		N:            1,
	}

	var msgs []rpcQueueMessage
	if err := s.callRPC(ctx, "read", reqBody, &msgs); err != nil {
		return nil, err
	}
	if len(msgs) == 0 {
		return nil, queue.ErrEmpty
	}

	msg := msgs[0]
	var job queue.Job
	if err := json.Unmarshal(msg.Message, &job); err != nil {
		return nil, fmt.Errorf("supabase queue: decode message payload: %w", err)
	}

	stored := normalizeClaimedJob(job, msg.MsgID, msg.ReadCt, s.defaultMaxAttempts).Clone()

	s.mu.Lock()
	s.inflight[stored.ID] = inflightEntry{
		msgID: msg.MsgID,
		job:   stored,
	}
	s.mu.Unlock()

	out := stored.Clone()
	return &out, nil
}

// Ack confirms completion of an in-flight job via POST /rest/v1/rpc/delete.
func (s *APIStore) Ack(ctx context.Context, jobID string) error {
	s.mu.Lock()
	entry, ok := s.inflight[jobID]
	s.mu.Unlock()
	if !ok {
		return queue.ErrJobNotFound
	}

	reqBody := rpcMessageIDRequest{
		QueueName: s.queueName,
		MessageID: entry.msgID,
	}
	if err := s.callRPC(ctx, "delete", reqBody, nil); err != nil {
		return err
	}

	s.mu.Lock()
	delete(s.inflight, jobID)
	s.mu.Unlock()
	return nil
}

// Nack reports a failed attempt for an in-flight job.
// When attempts are exhausted (or cause is queue.ErrUnknownHandler), the job is
// moved to DeadLetterQueue (send + delete) or archived (archive) on the main queue.
// Otherwise, it is rescheduled with the computed delay (send + delete).
func (s *APIStore) Nack(ctx context.Context, jobID string, retryAt time.Time, cause error) error {
	s.mu.Lock()
	entry, ok := s.inflight[jobID]
	s.mu.Unlock()
	if !ok {
		return queue.ErrJobNotFound
	}

	job := entry.job.Clone()
	if cause != nil {
		job.LastError = cause.Error()
	}

	maxAttempts := job.MaxAttempts
	if maxAttempts <= 0 {
		maxAttempts = s.defaultMaxAttempts
	}

	dead := errors.Is(cause, queue.ErrUnknownHandler) || job.Attempts >= maxAttempts
	if dead {
		if s.dlqName != "" {
			if err := s.callRPC(ctx, "send", rpcSendRequest{
				QueueName:    s.dlqName,
				Message:      job,
				SleepSeconds: 0,
			}, nil); err != nil {
				return err
			}
			if err := s.callRPC(ctx, "delete", rpcMessageIDRequest{
				QueueName: s.queueName,
				MessageID: entry.msgID,
			}, nil); err != nil {
				return err
			}
		} else {
			if err := s.callRPC(ctx, "archive", rpcMessageIDRequest{
				QueueName: s.queueName,
				MessageID: entry.msgID,
			}, nil); err != nil {
				return err
			}
		}

		s.mu.Lock()
		delete(s.inflight, jobID)
		s.deadLetters = append(s.deadLetters, job.Clone())
		s.mu.Unlock()
		return nil
	}

	now := s.now().UTC()
	if !retryAt.IsZero() {
		job.RunAt = retryAt.UTC()
	} else {
		job.RunAt = now
	}
	sleepSeconds := computeDelaySeconds(now, job.RunAt)

	if err := s.callRPC(ctx, "send", rpcSendRequest{
		QueueName:    s.queueName,
		Message:      job,
		SleepSeconds: sleepSeconds,
	}, nil); err != nil {
		return err
	}
	if err := s.callRPC(ctx, "delete", rpcMessageIDRequest{
		QueueName: s.queueName,
		MessageID: entry.msgID,
	}, nil); err != nil {
		return err
	}

	s.mu.Lock()
	delete(s.inflight, jobID)
	s.mu.Unlock()
	return nil
}

// DeadLetters returns defensive copies of all jobs moved to the dead-letter
// queue or archived by this APIStore instance.
func (s *APIStore) DeadLetters(_ context.Context) ([]queue.Job, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	out := make([]queue.Job, len(s.deadLetters))
	for i, j := range s.deadLetters {
		out[i] = j.Clone()
	}
	return out, nil
}

func (s *APIStore) callRPC(ctx context.Context, fn string, reqBody any, out any) error {
	if ctx == nil {
		ctx = context.Background()
	}

	endpoint := "/rest/v1/rpc/" + fn
	data, err := json.Marshal(reqBody)
	if err != nil {
		return fmt.Errorf("supabase queue: marshal request: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, s.projectURL+endpoint, bytes.NewReader(data))
	if err != nil {
		return fmt.Errorf("supabase queue: build request: %s", redactSecrets(err.Error(), s.apiKey, s.bearerToken))
	}
	req.Header.Set("apikey", s.apiKey)
	req.Header.Set("Authorization", "Bearer "+s.bearerToken)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")
	req.Header.Set("Content-Profile", s.contentProfile)
	req.Header.Set("Accept-Profile", s.contentProfile)

	resp, err := s.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("supabase queue: POST %s: %s", endpoint, redactSecrets(err.Error(), s.apiKey, s.bearerToken))
	}
	defer resp.Body.Close()

	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("supabase queue: read response: %s", redactSecrets(err.Error(), s.apiKey, s.bearerToken))
	}

	if resp.StatusCode >= http.StatusBadRequest {
		var pgrst postgrestError
		apiErr := &APIError{
			StatusCode: resp.StatusCode,
			Endpoint:   endpoint,
		}
		if len(raw) > 0 && json.Unmarshal(raw, &pgrst) == nil && (pgrst.Message != "" || pgrst.Code != "") {
			apiErr.Code = redactSecrets(pgrst.Code, s.apiKey, s.bearerToken)
			apiErr.Message = redactSecrets(pgrst.Message, s.apiKey, s.bearerToken)
			apiErr.Details = redactSecrets(pgrst.Details, s.apiKey, s.bearerToken)
			apiErr.Hint = redactSecrets(pgrst.Hint, s.apiKey, s.bearerToken)
		} else if len(raw) > 0 {
			apiErr.Message = redactSecrets(strings.TrimSpace(string(raw)), s.apiKey, s.bearerToken)
		} else {
			apiErr.Message = http.StatusText(resp.StatusCode)
		}
		return apiErr
	}

	if out != nil && len(raw) > 0 && strings.TrimSpace(string(raw)) != "null" {
		if err := json.Unmarshal(raw, out); err != nil {
			return fmt.Errorf("supabase queue: decode response: %w", err)
		}
	}

	return nil
}

type postgrestError struct {
	Code    string `json:"code"`
	Message string `json:"message"`
	Details string `json:"details"`
	Hint    string `json:"hint"`
}

type rpcSendRequest struct {
	QueueName    string    `json:"queue_name"`
	Message      queue.Job `json:"message"`
	SleepSeconds int       `json:"sleep_seconds"`
}

type rpcReadRequest struct {
	QueueName    string `json:"queue_name"`
	SleepSeconds int    `json:"sleep_seconds"`
	N            int    `json:"n"`
}

type rpcMessageIDRequest struct {
	QueueName string `json:"queue_name"`
	MessageID int64  `json:"message_id"`
}

type rpcQueueMessage struct {
	MsgID      int64           `json:"msg_id"`
	ReadCt     int64           `json:"read_ct"`
	EnqueuedAt time.Time       `json:"enqueued_at"`
	VT         time.Time       `json:"vt"`
	Message    json.RawMessage `json:"message"`
}
