// Package cloudflare implements queue.Queue over the Cloudflare Queues REST
// API (Pull Consumer API) using only the Go standard library.
package cloudflare

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/promovaweb/go-sdk/infra/queue"
)

const (
	// DefaultBaseURL is the default Cloudflare API v4 base URL.
	DefaultBaseURL = "https://api.cloudflare.com/client/v4"

	defaultVisibilityTimeout = 30 * time.Second
	defaultHTTPTimeout       = 30 * time.Second
	defaultMaxAttempts       = 3
)

// ErrInvalidConfig is returned by New when required configuration fields are missing or invalid.
var ErrInvalidConfig = errors.New("cloudflare queue: invalid config")

// APIError represents an error returned by the Cloudflare Queues REST API.
// Sensitive credentials such as APIToken are always redacted from its fields.
type APIError struct {
	StatusCode int
	Code       int
	Message    string
	Endpoint   string
}

// Error implements the error interface.
func (e *APIError) Error() string {
	if e.Code != 0 {
		return fmt.Sprintf("cloudflare queue: %s failed (status %d, code %d): %s", e.Endpoint, e.StatusCode, e.Code, e.Message)
	}
	return fmt.Sprintf("cloudflare queue: %s failed (status %d): %s", e.Endpoint, e.StatusCode, e.Message)
}

// Config holds the settings required to connect to a Cloudflare Queue.
type Config struct {
	AccountID          string
	QueueID            string
	APIToken           string
	BaseURL            string
	VisibilityTimeout  time.Duration
	HTTPClient         *http.Client
	DeadLetterQueueID  string
	DefaultMaxAttempts int
}

// Option customizes a Store created with New.
type Option func(*Store)

// WithHTTPClient overrides the HTTP client used to call the Cloudflare API.
func WithHTTPClient(c *http.Client) Option {
	return func(s *Store) {
		if c != nil {
			s.httpClient = c
		}
	}
}

// WithBaseURL overrides the Cloudflare API base URL.
func WithBaseURL(rawURL string) Option {
	return func(s *Store) {
		if trimmed := strings.TrimSpace(rawURL); trimmed != "" {
			s.baseURL = strings.TrimRight(trimmed, "/")
		}
	}
}

// WithClock injects a custom clock function, useful for deterministic tests.
func WithClock(fn func() time.Time) Option {
	return func(s *Store) {
		if fn != nil {
			s.now = fn
		}
	}
}

// WithVisibilityTimeout sets the lease visibility timeout requested on Pull.
func WithVisibilityTimeout(d time.Duration) Option {
	return func(s *Store) {
		if d > 0 {
			s.visibilityTimeout = d
		}
	}
}

// WithDefaultMaxAttempts sets the default MaxAttempts applied when a job has MaxAttempts == 0.
func WithDefaultMaxAttempts(n int) Option {
	return func(s *Store) {
		if n > 0 {
			s.defaultMaxAttempts = n
		}
	}
}

type inflightEntry struct {
	leaseID string
	job     queue.Job
}

// Store implements queue.Queue backed by Cloudflare Queues Pull Consumer REST API.
type Store struct {
	accountID          string
	queueID            string
	dlqID              string
	apiToken           string
	baseURL            string
	visibilityTimeout  time.Duration
	defaultMaxAttempts int
	httpClient         *http.Client
	now                func() time.Time

	seq atomic.Uint64

	mu          sync.Mutex
	inflight    map[string]inflightEntry
	deadLetters []queue.Job
}

var _ queue.Queue = (*Store)(nil)

// New creates a new Cloudflare Queues Store with the provided configuration and options.
func New(cfg Config, opts ...Option) (*Store, error) {
	accountID := strings.TrimSpace(cfg.AccountID)
	queueID := strings.TrimSpace(cfg.QueueID)
	apiToken := strings.TrimSpace(cfg.APIToken)

	if accountID == "" {
		return nil, fmt.Errorf("%w: account_id is required", ErrInvalidConfig)
	}
	if queueID == "" {
		return nil, fmt.Errorf("%w: queue_id is required", ErrInvalidConfig)
	}
	if apiToken == "" {
		return nil, fmt.Errorf("%w: api_token is required", ErrInvalidConfig)
	}

	baseURL := strings.TrimRight(strings.TrimSpace(cfg.BaseURL), "/")
	if baseURL == "" {
		baseURL = DefaultBaseURL
	}

	visTimeout := cfg.VisibilityTimeout
	if visTimeout <= 0 {
		visTimeout = defaultVisibilityTimeout
	}

	maxAttempts := cfg.DefaultMaxAttempts
	if maxAttempts <= 0 {
		maxAttempts = defaultMaxAttempts
	}

	httpClient := cfg.HTTPClient
	if httpClient == nil {
		httpClient = &http.Client{Timeout: defaultHTTPTimeout}
	}

	s := &Store{
		accountID:          accountID,
		queueID:            queueID,
		dlqID:              strings.TrimSpace(cfg.DeadLetterQueueID),
		apiToken:           apiToken,
		baseURL:            baseURL,
		visibilityTimeout:  visTimeout,
		defaultMaxAttempts: maxAttempts,
		httpClient:         httpClient,
		now:                time.Now,
		inflight:           make(map[string]inflightEntry),
	}

	for _, opt := range opts {
		if opt != nil {
			opt(s)
		}
	}

	return s, nil
}

// Enqueue publishes a single job to the Cloudflare Queue.
func (s *Store) Enqueue(ctx context.Context, job queue.Job) (queue.Job, error) {
	prepared, delaySeconds, err := s.prepareJob(job)
	if err != nil {
		return queue.Job{}, err
	}

	reqBody := pushMessageRequest{
		Body:         prepared,
		ContentType:  "json",
		DelaySeconds: delaySeconds,
	}

	endpoint := s.queuePath(s.queueID, "/messages")
	if err := s.doJSON(ctx, http.MethodPost, endpoint, reqBody, nil); err != nil {
		return queue.Job{}, err
	}

	return prepared.Clone(), nil
}

// EnqueueBatch publishes multiple jobs in a single request to /messages/batch.
func (s *Store) EnqueueBatch(ctx context.Context, jobs []queue.Job) ([]queue.Job, error) {
	if len(jobs) == 0 {
		return nil, nil
	}

	preparedJobs := make([]queue.Job, 0, len(jobs))
	messages := make([]pushMessageRequest, 0, len(jobs))
	for _, job := range jobs {
		prepared, delaySeconds, err := s.prepareJob(job)
		if err != nil {
			return nil, err
		}
		preparedJobs = append(preparedJobs, prepared)
		messages = append(messages, pushMessageRequest{
			Body:         prepared,
			ContentType:  "json",
			DelaySeconds: delaySeconds,
		})
	}

	endpoint := s.queuePath(s.queueID, "/messages/batch")
	if err := s.doJSON(ctx, http.MethodPost, endpoint, pushBatchRequest{Messages: messages}, nil); err != nil {
		return nil, err
	}

	out := make([]queue.Job, len(preparedJobs))
	for i, j := range preparedJobs {
		out[i] = j.Clone()
	}
	return out, nil
}

// Dequeue pulls the next available job from the Cloudflare Queue.
// Returns (nil, queue.ErrEmpty) when no messages are ready.
func (s *Store) Dequeue(ctx context.Context) (*queue.Job, error) {
	visMs := s.visibilityTimeout.Milliseconds()
	if visMs <= 0 {
		visMs = defaultVisibilityTimeout.Milliseconds()
	}

	reqBody := pullMessagesRequest{
		BatchSize:           1,
		VisibilityTimeoutMs: visMs,
	}

	var result pullMessagesResult
	endpoint := s.queuePath(s.queueID, "/messages/pull")
	if err := s.doJSON(ctx, http.MethodPost, endpoint, reqBody, &result); err != nil {
		return nil, err
	}

	if len(result.Messages) == 0 {
		return nil, queue.ErrEmpty
	}

	msg := result.Messages[0]
	var job queue.Job
	if err := json.Unmarshal(msg.Body, &job); err != nil {
		return nil, fmt.Errorf("cloudflare queue: decode message body: %w", err)
	}

	if strings.TrimSpace(job.ID) == "" {
		job.ID = msg.ID
	}
	if msg.Attempts > job.Attempts {
		job.Attempts = msg.Attempts
	}
	if job.Attempts <= 0 {
		job.Attempts = 1
	}
	if job.MaxAttempts <= 0 {
		job.MaxAttempts = s.defaultMaxAttempts
	}

	stored := job.Clone()
	s.mu.Lock()
	s.inflight[stored.ID] = inflightEntry{
		leaseID: msg.LeaseID,
		job:     stored,
	}
	s.mu.Unlock()

	out := stored.Clone()
	return &out, nil
}

// Ack acknowledges a currently in-flight job on the Cloudflare Queue.
func (s *Store) Ack(ctx context.Context, jobID string) error {
	s.mu.Lock()
	entry, ok := s.inflight[jobID]
	s.mu.Unlock()
	if !ok {
		return queue.ErrJobNotFound
	}

	reqBody := ackMessagesRequest{
		Acks: []ackLease{{LeaseID: entry.leaseID}},
	}
	endpoint := s.queuePath(s.queueID, "/messages/ack")
	if err := s.doJSON(ctx, http.MethodPost, endpoint, reqBody, nil); err != nil {
		return err
	}

	s.mu.Lock()
	delete(s.inflight, jobID)
	s.mu.Unlock()
	return nil
}

// Nack reports a failed attempt for an in-flight job.
// When attempts are exhausted (or the handler is unknown), the message is
// acknowledged on the main queue, optionally forwarded to DeadLetterQueueID,
// and recorded for DeadLetters. Otherwise it is retried with the computed delay.
func (s *Store) Nack(ctx context.Context, jobID string, retryAt time.Time, cause error) error {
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
	endpoint := s.queuePath(s.queueID, "/messages/ack")

	if dead {
		ackReq := ackMessagesRequest{
			Acks: []ackLease{{LeaseID: entry.leaseID}},
		}
		if err := s.doJSON(ctx, http.MethodPost, endpoint, ackReq, nil); err != nil {
			return err
		}

		if s.dlqID != "" {
			dlqEndpoint := s.queuePath(s.dlqID, "/messages")
			dlqReq := pushMessageRequest{
				Body:        job,
				ContentType: "json",
			}
			if err := s.doJSON(ctx, http.MethodPost, dlqEndpoint, dlqReq, nil); err != nil {
				return err
			}
		}

		s.mu.Lock()
		delete(s.inflight, jobID)
		s.deadLetters = append(s.deadLetters, job.Clone())
		s.mu.Unlock()
		return nil
	}

	delaySeconds := computeDelaySeconds(s.now(), retryAt)
	retryReq := ackMessagesRequest{
		Retries: []retryLease{{
			LeaseID:      entry.leaseID,
			DelaySeconds: delaySeconds,
		}},
	}
	if err := s.doJSON(ctx, http.MethodPost, endpoint, retryReq, nil); err != nil {
		return err
	}

	s.mu.Lock()
	delete(s.inflight, jobID)
	s.mu.Unlock()
	return nil
}

// DeadLetters returns defensive copies of all jobs moved to the dead-letter queue
// through this Store instance.
func (s *Store) DeadLetters(_ context.Context) ([]queue.Job, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	out := make([]queue.Job, len(s.deadLetters))
	for i, j := range s.deadLetters {
		out[i] = j.Clone()
	}
	return out, nil
}

func (s *Store) prepareJob(job queue.Job) (queue.Job, int, error) {
	if err := job.Validate(); err != nil {
		return queue.Job{}, 0, err
	}

	now := s.now().UTC()
	prepared := job.Clone()
	if strings.TrimSpace(prepared.ID) == "" {
		seq := s.seq.Add(1)
		prepared.ID = fmt.Sprintf("cf_%d_%d", now.UnixNano(), seq)
	}
	if prepared.CreatedAt.IsZero() {
		prepared.CreatedAt = now
	}
	if prepared.RunAt.IsZero() {
		prepared.RunAt = now
	}
	if prepared.MaxAttempts == 0 {
		prepared.MaxAttempts = s.defaultMaxAttempts
	}

	delaySeconds := computeDelaySeconds(now, prepared.RunAt)
	return prepared, delaySeconds, nil
}

func computeDelaySeconds(now, target time.Time) int {
	if target.IsZero() || !target.After(now) {
		return 0
	}
	secs := int(math.Ceil(target.Sub(now).Seconds()))
	if secs < 0 {
		return 0
	}
	return secs
}

func (s *Store) queuePath(queueID, suffix string) string {
	return fmt.Sprintf(
		"/accounts/%s/queues/%s%s",
		url.PathEscape(s.accountID),
		url.PathEscape(queueID),
		suffix,
	)
}

func (s *Store) doJSON(ctx context.Context, method, endpoint string, reqBody any, out any) error {
	if ctx == nil {
		ctx = context.Background()
	}

	var bodyReader io.Reader
	if reqBody != nil {
		data, err := json.Marshal(reqBody)
		if err != nil {
			return fmt.Errorf("cloudflare queue: marshal request: %w", err)
		}
		bodyReader = bytes.NewReader(data)
	}

	req, err := http.NewRequestWithContext(ctx, method, s.baseURL+endpoint, bodyReader)
	if err != nil {
		return fmt.Errorf("cloudflare queue: build request: %s", redactToken(err.Error(), s.apiToken))
	}
	req.Header.Set("Authorization", "Bearer "+s.apiToken)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")

	resp, err := s.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("cloudflare queue: %s %s: %s", method, endpoint, redactToken(err.Error(), s.apiToken))
	}
	defer resp.Body.Close()

	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("cloudflare queue: read response: %s", redactToken(err.Error(), s.apiToken))
	}

	var env apiEnvelope
	if len(raw) > 0 {
		if err := json.Unmarshal(raw, &env); err != nil {
			if resp.StatusCode >= http.StatusBadRequest {
				return &APIError{
					StatusCode: resp.StatusCode,
					Message:    redactToken(strings.TrimSpace(string(raw)), s.apiToken),
					Endpoint:   endpoint,
				}
			}
			return fmt.Errorf("cloudflare queue: decode response: %w", err)
		}
	}

	if resp.StatusCode >= http.StatusBadRequest || !env.Success {
		apiErr := &APIError{
			StatusCode: resp.StatusCode,
			Endpoint:   endpoint,
		}
		if len(env.Errors) > 0 {
			apiErr.Code = env.Errors[0].Code
			apiErr.Message = redactToken(env.Errors[0].Message, s.apiToken)
		} else if len(raw) > 0 {
			apiErr.Message = redactToken(strings.TrimSpace(string(raw)), s.apiToken)
		} else {
			apiErr.Message = http.StatusText(resp.StatusCode)
		}
		return apiErr
	}

	if out != nil && len(env.Result) > 0 && string(env.Result) != "null" {
		if err := json.Unmarshal(env.Result, out); err != nil {
			return fmt.Errorf("cloudflare queue: decode result: %w", err)
		}
	}

	return nil
}

func redactToken(msg, token string) string {
	if token == "" {
		return msg
	}
	return strings.ReplaceAll(msg, token, "[REDACTED]")
}

type apiEnvelope struct {
	Success bool            `json:"success"`
	Errors  []apiErrorItem  `json:"errors"`
	Result  json.RawMessage `json:"result"`
}

type apiErrorItem struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

type pushMessageRequest struct {
	Body         queue.Job `json:"body"`
	ContentType  string    `json:"content_type"`
	DelaySeconds int       `json:"delay_seconds,omitempty"`
}

type pushBatchRequest struct {
	Messages []pushMessageRequest `json:"messages"`
}

type pullMessagesRequest struct {
	BatchSize           int   `json:"batch_size"`
	VisibilityTimeoutMs int64 `json:"visibility_timeout_ms"`
}

type pullMessagesResult struct {
	Messages []pulledMessage `json:"messages"`
}

type pulledMessage struct {
	ID       string          `json:"id"`
	LeaseID  string          `json:"lease_id"`
	Attempts int             `json:"attempts"`
	Body     json.RawMessage `json:"body"`
}

type ackMessagesRequest struct {
	Acks    []ackLease   `json:"acks,omitempty"`
	Retries []retryLease `json:"retries,omitempty"`
}

type ackLease struct {
	LeaseID string `json:"lease_id"`
}

type retryLease struct {
	LeaseID      string `json:"lease_id"`
	DelaySeconds int    `json:"delay_seconds,omitempty"`
}
