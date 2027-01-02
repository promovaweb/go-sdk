package supabase

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/promovaweb/go-sdk/infra/queue"
)

type fakePGMQMessage struct {
	MsgID      int64
	ReadCt     int64
	EnqueuedAt time.Time
	VT         time.Time
	Message    json.RawMessage
}

type fakePGMQServer struct {
	mu              sync.Mutex
	now             func() time.Time
	nextID          int64
	queues          map[string][]*fakePGMQMessage
	archives        map[string][]*fakePGMQMessage
	lastSendDelay   int
	lastReadVT      int
	lastHeaders     http.Header
	deleteCalls     int
	archiveCalls    int
	expectedAPIKey  string
	expectedBearer  string
	expectedProfile string
}

func newFakePGMQServer(now func() time.Time, apiKey, bearer, profile string) *fakePGMQServer {
	return &fakePGMQServer{
		now:             now,
		queues:          make(map[string][]*fakePGMQMessage),
		archives:        make(map[string][]*fakePGMQMessage),
		expectedAPIKey:  apiKey,
		expectedBearer:  bearer,
		expectedProfile: profile,
	}
}

func (f *fakePGMQServer) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	f.mu.Lock()
	f.lastHeaders = r.Header.Clone()
	f.mu.Unlock()

	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if r.Header.Get("apikey") != f.expectedAPIKey {
		w.WriteHeader(http.StatusUnauthorized)
		_, _ = w.Write([]byte(`{"code":"401","message":"invalid apikey"}`))
		return
	}
	if r.Header.Get("Authorization") != "Bearer "+f.expectedBearer {
		w.WriteHeader(http.StatusUnauthorized)
		_, _ = w.Write([]byte(`{"code":"401","message":"invalid bearer"}`))
		return
	}
	if r.Header.Get("Content-Profile") != f.expectedProfile || r.Header.Get("Accept-Profile") != f.expectedProfile {
		w.WriteHeader(http.StatusNotAcceptable)
		_, _ = w.Write([]byte(`{"code":"PGRST106","message":"invalid profile"}`))
		return
	}

	switch r.URL.Path {
	case "/rest/v1/rpc/send":
		var req struct {
			QueueName    string          `json:"queue_name"`
			Message      json.RawMessage `json:"message"`
			SleepSeconds int             `json:"sleep_seconds"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		f.mu.Lock()
		f.nextID++
		id := f.nextID
		now := f.now().UTC()
		f.lastSendDelay = req.SleepSeconds
		f.queues[req.QueueName] = append(f.queues[req.QueueName], &fakePGMQMessage{
			MsgID:      id,
			EnqueuedAt: now,
			VT:         now.Add(time.Duration(req.SleepSeconds) * time.Second),
			Message:    append([]byte(nil), req.Message...),
		})
		f.mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(id)

	case "/rest/v1/rpc/read":
		var req struct {
			QueueName    string `json:"queue_name"`
			SleepSeconds int    `json:"sleep_seconds"`
			N            int    `json:"n"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		f.mu.Lock()
		f.lastReadVT = req.SleepSeconds
		now := f.now().UTC()
		var out []rpcQueueMessage
		for _, msg := range f.queues[req.QueueName] {
			if len(out) >= req.N {
				break
			}
			if !msg.VT.After(now) {
				msg.ReadCt++
				msg.VT = now.Add(time.Duration(req.SleepSeconds) * time.Second)
				out = append(out, rpcQueueMessage{
					MsgID:      msg.MsgID,
					ReadCt:     msg.ReadCt,
					EnqueuedAt: msg.EnqueuedAt,
					VT:         msg.VT,
					Message:    append([]byte(nil), msg.Message...),
				})
			}
		}
		f.mu.Unlock()
		if out == nil {
			out = []rpcQueueMessage{}
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(out)

	case "/rest/v1/rpc/delete":
		var req rpcMessageIDRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		f.mu.Lock()
		f.deleteCalls++
		deleted := f.removeLocked(req.QueueName, req.MessageID) != nil
		f.mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(deleted)

	case "/rest/v1/rpc/archive":
		var req rpcMessageIDRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		f.mu.Lock()
		f.archiveCalls++
		msg := f.removeLocked(req.QueueName, req.MessageID)
		archived := msg != nil
		if msg != nil {
			f.archives[req.QueueName] = append(f.archives[req.QueueName], msg)
		}
		f.mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(archived)

	default:
		http.NotFound(w, r)
	}
}

func (f *fakePGMQServer) removeLocked(queueName string, msgID int64) *fakePGMQMessage {
	list := f.queues[queueName]
	for i, m := range list {
		if m.MsgID == msgID {
			f.queues[queueName] = append(list[:i], list[i+1:]...)
			return m
		}
	}
	return nil
}

func TestNewAPIStoreValidation(t *testing.T) {
	if _, err := NewAPIStore(APIConfig{}); !errors.Is(err, ErrInvalidConfig) {
		t.Fatalf("expected ErrInvalidConfig for empty config, got %v", err)
	}
	if _, err := NewAPIStore(APIConfig{ProjectURL: "://bad", APIKey: "k"}); !errors.Is(err, ErrInvalidConfig) {
		t.Fatalf("expected ErrInvalidConfig for bad url, got %v", err)
	}
	if _, err := NewAPIStore(APIConfig{ProjectURL: "https://proj.supabase.co"}); !errors.Is(err, ErrInvalidConfig) {
		t.Fatalf("expected ErrInvalidConfig for missing api key, got %v", err)
	}
	if _, err := NewAPIStore(APIConfig{ProjectURL: "https://proj.supabase.co", APIKey: "k", QueueName: "bad-name;"}); !errors.Is(err, ErrInvalidQueueName) {
		t.Fatalf("expected ErrInvalidQueueName, got %v", err)
	}
	if _, err := NewAPIStore(APIConfig{ProjectURL: "https://proj.supabase.co", APIKey: "k", DeadLetterQueue: "dlq drop"}); !errors.Is(err, ErrInvalidQueueName) {
		t.Fatalf("expected ErrInvalidQueueName for dlq, got %v", err)
	}
}

func TestAPIStoreEnqueueDequeueAckAndDelay(t *testing.T) {
	var mu sync.Mutex
	now := time.Date(2027, 1, 1, 12, 0, 0, 0, time.UTC)
	clock := func() time.Time {
		mu.Lock()
		defer mu.Unlock()
		return now
	}
	advance := func(d time.Duration) {
		mu.Lock()
		now = now.Add(d)
		mu.Unlock()
	}

	fake := newFakePGMQServer(clock, "sb_anon_key", "sb_service_token", "pgmq_custom")
	srv := httptest.NewServer(fake)
	defer srv.Close()

	store, err := NewAPIStore(
		APIConfig{
			ProjectURL:  srv.URL,
			APIKey:      "sb_anon_key",
			BearerToken: "sb_service_token",
			QueueName:   "emails_queue",
		},
		WithContentProfile("pgmq_custom"),
		WithVisibilityTimeout(45*time.Second),
		WithClock(clock),
		WithHTTPClient(srv.Client()),
	)
	if err != nil {
		t.Fatalf("NewAPIStore: %v", err)
	}

	// Empty queue returns queue.ErrEmpty.
	if _, err := store.Dequeue(t.Context()); !errors.Is(err, queue.ErrEmpty) {
		t.Fatalf("expected queue.ErrEmpty, got %v", err)
	}
	if fake.lastReadVT != 45 {
		t.Fatalf("expected read visibility timeout 45s, got %d", fake.lastReadVT)
	}

	// Invalid job rejected locally.
	if _, err := store.Enqueue(t.Context(), queue.Job{}); !errors.Is(err, queue.ErrInvalidJob) {
		t.Fatalf("expected queue.ErrInvalidJob, got %v", err)
	}

	// Immediate enqueue.
	j1, err := store.Enqueue(t.Context(), queue.Job{
		Type:     "email.send",
		TenantID: "acme",
		Payload:  json.RawMessage(`{"to":"a@acme.com"}`),
	})
	if err != nil {
		t.Fatalf("Enqueue immediate: %v", err)
	}
	if j1.ID == "" || j1.MaxAttempts != DefaultMaxAttempts {
		t.Fatalf("unexpected enqueued job: %+v", j1)
	}
	if fake.lastSendDelay != 0 {
		t.Fatalf("expected sleep_seconds 0, got %d", fake.lastSendDelay)
	}

	// Delayed enqueue (10.2s -> 11s).
	j2, err := store.Enqueue(t.Context(), queue.Job{
		ID:    "delayed_1",
		Type:  "email.followup",
		RunAt: clock().Add(10*time.Second + 200*time.Millisecond),
	})
	if err != nil {
		t.Fatalf("Enqueue delayed: %v", err)
	}
	if fake.lastSendDelay != 11 {
		t.Fatalf("expected sleep_seconds 11, got %d", fake.lastSendDelay)
	}

	// Dequeue claims j1 first; j2 is still delayed.
	claimed, err := store.Dequeue(t.Context())
	if err != nil {
		t.Fatalf("Dequeue j1: %v", err)
	}
	if claimed.ID != j1.ID || claimed.Attempts != 1 {
		t.Fatalf("unexpected claimed job: %+v", claimed)
	}
	if _, err := store.Dequeue(t.Context()); !errors.Is(err, queue.ErrEmpty) {
		t.Fatalf("expected ErrEmpty while j2 is delayed, got %v", err)
	}

	// Ack j1.
	if err := store.Ack(t.Context(), j1.ID); err != nil {
		t.Fatalf("Ack j1: %v", err)
	}
	if err := store.Ack(t.Context(), j1.ID); !errors.Is(err, queue.ErrJobNotFound) {
		t.Fatalf("expected ErrJobNotFound on second Ack, got %v", err)
	}

	// Advance clock to release j2.
	advance(11 * time.Second)
	claimed2, err := store.Dequeue(t.Context())
	if err != nil {
		t.Fatalf("Dequeue j2: %v", err)
	}
	if claimed2.ID != j2.ID {
		t.Fatalf("expected %s, got %s", j2.ID, claimed2.ID)
	}
	if err := store.Ack(t.Context(), j2.ID); err != nil {
		t.Fatalf("Ack j2: %v", err)
	}
}

func TestAPIStoreNackRetryArchiveAndDLQ(t *testing.T) {
	var mu sync.Mutex
	now := time.Date(2027, 1, 1, 12, 0, 0, 0, time.UTC)
	clock := func() time.Time {
		mu.Lock()
		defer mu.Unlock()
		return now
	}
	advance := func(d time.Duration) {
		mu.Lock()
		now = now.Add(d)
		mu.Unlock()
	}

	// 1) Archive mode (no dedicated DLQ).
	fake := newFakePGMQServer(clock, "key1", "key1", DefaultContentProfile)
	srv := httptest.NewServer(fake)
	defer srv.Close()

	store, err := NewAPIStore(
		APIConfig{
			ProjectURL: srv.URL,
			APIKey:     "key1",
			QueueName:  "jobs_main",
		},
		WithClock(clock),
		WithHTTPClient(srv.Client()),
	)
	if err != nil {
		t.Fatalf("NewAPIStore: %v", err)
	}

	if err := store.Nack(t.Context(), "missing", now, errors.New("boom")); !errors.Is(err, queue.ErrJobNotFound) {
		t.Fatalf("expected ErrJobNotFound, got %v", err)
	}

	if _, err := store.Enqueue(t.Context(), queue.Job{
		ID:          "job_retry",
		Type:        "billing.charge",
		MaxAttempts: 2,
	}); err != nil {
		t.Fatalf("Enqueue: %v", err)
	}

	// Attempt 1 -> Nack retries with 5s delay.
	j, err := store.Dequeue(t.Context())
	if err != nil || j.Attempts != 1 {
		t.Fatalf("Dequeue 1: job=%+v err=%v", j, err)
	}
	if err := store.Nack(t.Context(), j.ID, clock().Add(5*time.Second), errors.New("gateway timeout")); err != nil {
		t.Fatalf("Nack 1: %v", err)
	}
	if fake.lastSendDelay != 5 {
		t.Fatalf("expected retry delay 5s, got %d", fake.lastSendDelay)
	}

	// Advance clock -> Attempt 2 -> Nack exhausts attempts and archives.
	advance(5 * time.Second)
	j, err = store.Dequeue(t.Context())
	if err != nil || j.Attempts != 2 || j.LastError != "gateway timeout" {
		t.Fatalf("Dequeue 2: job=%+v err=%v", j, err)
	}
	if err := store.Nack(t.Context(), j.ID, clock(), errors.New("card declined")); err != nil {
		t.Fatalf("Nack 2: %v", err)
	}
	if fake.archiveCalls != 1 {
		t.Fatalf("expected 1 archive call, got %d", fake.archiveCalls)
	}

	dls, err := store.DeadLetters(t.Context())
	if err != nil || len(dls) != 1 || dls[0].ID != "job_retry" || dls[0].LastError != "card declined" {
		t.Fatalf("unexpected DeadLetters: %+v err=%v", dls, err)
	}

	// 2) Dedicated DLQ mode.
	dlqStore, err := NewAPIStore(
		APIConfig{
			ProjectURL:      srv.URL,
			APIKey:          "key1",
			QueueName:       "jobs_with_dlq",
			DeadLetterQueue: "jobs_with_dlq_dlq",
		},
		WithClock(clock),
		WithHTTPClient(srv.Client()),
	)
	if err != nil {
		t.Fatalf("NewAPIStore DLQ: %v", err)
	}
	if _, err := dlqStore.Enqueue(t.Context(), queue.Job{
		ID:          "job_dlq",
		Type:        "unknown.type",
		MaxAttempts: 3,
	}); err != nil {
		t.Fatalf("Enqueue DLQ: %v", err)
	}
	claimed, err := dlqStore.Dequeue(t.Context())
	if err != nil {
		t.Fatalf("Dequeue DLQ: %v", err)
	}
	if err := dlqStore.Nack(t.Context(), claimed.ID, time.Time{}, queue.ErrUnknownHandler); err != nil {
		t.Fatalf("Nack ErrUnknownHandler: %v", err)
	}

	fake.mu.Lock()
	dlqCount := len(fake.queues["jobs_with_dlq_dlq"])
	mainCount := len(fake.queues["jobs_with_dlq"])
	fake.mu.Unlock()
	if dlqCount != 1 || mainCount != 0 {
		t.Fatalf("expected 1 msg in dlq and 0 in main, got dlq=%d main=%d", dlqCount, mainCount)
	}
}

func TestAPIStoreErrorRedaction(t *testing.T) {
	const (
		secretKey    = "sbp_secret_apikey_998877"
		secretBearer = "eyJhbGciOiJIUzI1NiJ9.super_secret_jwt_payload"
	)

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusForbidden)
		_, _ = w.Write([]byte(`{"code":"42501","message":"permission denied for key ` + secretKey + `","details":"bearer ` + secretBearer + ` rejected","hint":"check ` + secretKey + `"}`))
	}))
	defer srv.Close()

	store, err := NewAPIStore(
		APIConfig{
			ProjectURL:  srv.URL,
			APIKey:      secretKey,
			BearerToken: secretBearer,
		},
		WithHTTPClient(srv.Client()),
	)
	if err != nil {
		t.Fatalf("NewAPIStore: %v", err)
	}

	_, err = store.Enqueue(t.Context(), queue.Job{Type: "audit.log"})
	if err == nil {
		t.Fatal("expected APIError, got nil")
	}

	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected *APIError, got %T: %v", err, err)
	}
	if apiErr.StatusCode != http.StatusForbidden || apiErr.Code != "42501" {
		t.Fatalf("unexpected APIError metadata: %+v", apiErr)
	}

	for _, s := range []string{apiErr.Error(), apiErr.Message, apiErr.Details, apiErr.Hint} {
		if strings.Contains(s, secretKey) || strings.Contains(s, secretBearer) {
			t.Fatalf("secret leaked in error output: %q", s)
		}
	}
	if !strings.Contains(apiErr.Message, "[REDACTED]") || !strings.Contains(apiErr.Details, "[REDACTED]") {
		t.Fatalf("expected [REDACTED] placeholder in APIError: %+v", apiErr)
	}
}

func TestAPIStoreWorkerPoolIntegration(t *testing.T) {
	fake := newFakePGMQServer(time.Now, "wp_key", "wp_key", DefaultContentProfile)
	srv := httptest.NewServer(fake)
	defer srv.Close()

	store, err := NewAPIStore(
		APIConfig{
			ProjectURL: srv.URL,
			APIKey:     "wp_key",
			QueueName:  "worker_jobs",
		},
		WithHTTPClient(srv.Client()),
	)
	if err != nil {
		t.Fatalf("NewAPIStore: %v", err)
	}

	var completed atomic.Int32
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()

	pool := queue.NewWorkerPool(
		store,
		queue.WithConcurrency(2),
		queue.WithPollInterval(10*time.Millisecond),
		queue.WithBaseBackoff(10*time.Millisecond),
		queue.WithOnComplete(func(_ queue.Job) {
			if completed.Add(1) == 2 {
				cancel()
			}
		}),
	)

	if err := pool.Register("report.build", func(_ context.Context, _ queue.Job) error {
		return nil
	}); err != nil {
		t.Fatalf("Register: %v", err)
	}

	for i := range 2 {
		if _, err := store.Enqueue(t.Context(), queue.Job{
			Type:    "report.build",
			Payload: json.RawMessage(`{"idx":` + string(rune('0'+i)) + `}`),
		}); err != nil {
			t.Fatalf("Enqueue %d: %v", i, err)
		}
	}

	if err := pool.Run(ctx); err != nil {
		t.Fatalf("pool.Run: %v", err)
	}
	if got := completed.Load(); got != 2 {
		t.Fatalf("expected 2 completed jobs, got %d", got)
	}
}
