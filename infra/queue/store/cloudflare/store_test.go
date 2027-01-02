package cloudflare

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/promovaweb/go-sdk/infra/queue"
)

type fakeMessage struct {
	id           string
	leaseID      string
	attempts     int
	delaySeconds int
	body         json.RawMessage
	inFlight     bool
}

type fakeCloudflareServer struct {
	mu           sync.Mutex
	expectedAuth string
	accountID    string
	queueID      string
	dlqID        string

	seq         int
	messages    []*fakeMessage
	dlqMessages []json.RawMessage
	ackCalls    []ackMessagesRequest
	pushDelays  []int
	lastVisMs   int64
}

func newFakeCloudflareServer(accountID, queueID, dlqID, token string) *fakeCloudflareServer {
	return &fakeCloudflareServer{
		expectedAuth: "Bearer " + token,
		accountID:    accountID,
		queueID:      queueID,
		dlqID:        dlqID,
	}
}

func (f *fakeCloudflareServer) handler() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.Header.Get("Authorization") != f.expectedAuth {
			w.WriteHeader(http.StatusUnauthorized)
			_ = json.NewEncoder(w).Encode(apiEnvelope{
				Success: false,
				Errors:  []apiErrorItem{{Code: 10000, Message: "Authentication error"}},
			})
			return
		}

		mainPrefix := fmt.Sprintf("/accounts/%s/queues/%s", f.accountID, f.queueID)
		dlqPrefix := fmt.Sprintf("/accounts/%s/queues/%s", f.accountID, f.dlqID)

		switch {
		case r.Method == http.MethodPost && r.URL.Path == mainPrefix+"/messages":
			f.handlePush(w, r, false)
		case r.Method == http.MethodPost && r.URL.Path == mainPrefix+"/messages/batch":
			f.handlePushBatch(w, r)
		case r.Method == http.MethodPost && f.dlqID != "" && r.URL.Path == dlqPrefix+"/messages":
			f.handlePush(w, r, true)
		case r.Method == http.MethodPost && r.URL.Path == mainPrefix+"/messages/pull":
			f.handlePull(w, r)
		case r.Method == http.MethodPost && r.URL.Path == mainPrefix+"/messages/ack":
			f.handleAck(w, r)
		default:
			w.WriteHeader(http.StatusNotFound)
			_ = json.NewEncoder(w).Encode(apiEnvelope{
				Success: false,
				Errors:  []apiErrorItem{{Code: 404, Message: "not found: " + r.URL.Path}},
			})
		}
	})
}

func (f *fakeCloudflareServer) handlePush(w http.ResponseWriter, r *http.Request, isDLQ bool) {
	var req struct {
		Body         json.RawMessage `json:"body"`
		ContentType  string          `json:"content_type"`
		DelaySeconds int             `json:"delay_seconds"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	f.mu.Lock()
	defer f.mu.Unlock()

	if isDLQ {
		f.dlqMessages = append(f.dlqMessages, req.Body)
	} else {
		f.seq++
		f.pushDelays = append(f.pushDelays, req.DelaySeconds)
		f.messages = append(f.messages, &fakeMessage{
			id:           fmt.Sprintf("cf-msg-%d", f.seq),
			delaySeconds: req.DelaySeconds,
			body:         req.Body,
		})
	}

	_ = json.NewEncoder(w).Encode(apiEnvelope{
		Success: true,
		Result:  json.RawMessage(`{"message_id":"ok"}`),
	})
}

func (f *fakeCloudflareServer) handlePushBatch(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Messages []struct {
			Body         json.RawMessage `json:"body"`
			ContentType  string          `json:"content_type"`
			DelaySeconds int             `json:"delay_seconds"`
		} `json:"messages"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	f.mu.Lock()
	defer f.mu.Unlock()

	for _, m := range req.Messages {
		f.seq++
		f.pushDelays = append(f.pushDelays, m.DelaySeconds)
		f.messages = append(f.messages, &fakeMessage{
			id:           fmt.Sprintf("cf-msg-%d", f.seq),
			delaySeconds: m.DelaySeconds,
			body:         m.Body,
		})
	}

	_ = json.NewEncoder(w).Encode(apiEnvelope{
		Success: true,
		Result:  json.RawMessage(`{}`),
	})
}

func (f *fakeCloudflareServer) handlePull(w http.ResponseWriter, r *http.Request) {
	var req pullMessagesRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	f.mu.Lock()
	defer f.mu.Unlock()

	f.lastVisMs = req.VisibilityTimeoutMs

	var pulled []pulledMessage
	for _, m := range f.messages {
		if m.inFlight {
			continue
		}
		m.inFlight = true
		m.attempts++
		m.leaseID = fmt.Sprintf("lease-%s-%d", m.id, m.attempts)
		pulled = append(pulled, pulledMessage{
			ID:       m.id,
			LeaseID:  m.leaseID,
			Attempts: m.attempts,
			Body:     m.body,
		})
		if len(pulled) >= req.BatchSize {
			break
		}
	}

	resBytes, _ := json.Marshal(pullMessagesResult{Messages: pulled})
	_ = json.NewEncoder(w).Encode(apiEnvelope{
		Success: true,
		Result:  resBytes,
	})
}

func (f *fakeCloudflareServer) handleAck(w http.ResponseWriter, r *http.Request) {
	var req ackMessagesRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	f.mu.Lock()
	defer f.mu.Unlock()

	f.ackCalls = append(f.ackCalls, req)

	for _, ack := range req.Acks {
		for i, m := range f.messages {
			if m.leaseID == ack.LeaseID {
				f.messages = append(f.messages[:i], f.messages[i+1:]...)
				break
			}
		}
	}
	for _, retry := range req.Retries {
		for _, m := range f.messages {
			if m.leaseID == retry.LeaseID {
				m.inFlight = false
				m.delaySeconds = retry.DelaySeconds
				break
			}
		}
	}

	_ = json.NewEncoder(w).Encode(apiEnvelope{
		Success: true,
		Result:  json.RawMessage(`{"ackCount":1}`),
	})
}

func TestNewValidation(t *testing.T) {
	if _, err := New(Config{QueueID: "q1", APIToken: "tok"}); !errors.Is(err, ErrInvalidConfig) {
		t.Fatalf("expected ErrInvalidConfig for missing AccountID, got %v", err)
	}
	if _, err := New(Config{AccountID: "acc", APIToken: "tok"}); !errors.Is(err, ErrInvalidConfig) {
		t.Fatalf("expected ErrInvalidConfig for missing QueueID, got %v", err)
	}
	if _, err := New(Config{AccountID: "acc", QueueID: "q1"}); !errors.Is(err, ErrInvalidConfig) {
		t.Fatalf("expected ErrInvalidConfig for missing APIToken, got %v", err)
	}

	customClient := &http.Client{Timeout: 5 * time.Second}
	store, err := New(
		Config{AccountID: "acc", QueueID: "q1", APIToken: "tok"},
		WithBaseURL("https://example.test/v4/"),
		WithHTTPClient(customClient),
		WithVisibilityTimeout(45*time.Second),
		WithDefaultMaxAttempts(5),
	)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if store.baseURL != "https://example.test/v4" {
		t.Fatalf("unexpected baseURL: %s", store.baseURL)
	}
	if store.httpClient != customClient {
		t.Fatalf("expected custom HTTP client")
	}
	if store.visibilityTimeout != 45*time.Second {
		t.Fatalf("unexpected visibilityTimeout: %v", store.visibilityTimeout)
	}
	if store.defaultMaxAttempts != 5 {
		t.Fatalf("unexpected defaultMaxAttempts: %d", store.defaultMaxAttempts)
	}
}

func TestEnqueueDequeueAck(t *testing.T) {
	fake := newFakeCloudflareServer("acc_1", "q_main", "", "secret-token-123")
	srv := httptest.NewServer(fake.handler())
	defer srv.Close()

	now := time.Date(2027, 1, 1, 12, 0, 0, 0, time.UTC)
	store, err := New(
		Config{
			AccountID:         "acc_1",
			QueueID:           "q_main",
			APIToken:          "secret-token-123",
			BaseURL:           srv.URL,
			VisibilityTimeout: 15 * time.Second,
		},
		WithClock(func() time.Time { return now }),
		WithHTTPClient(srv.Client()),
	)
	if err != nil {
		t.Fatalf("New failed: %v", err)
	}

	// Empty queue returns queue.ErrEmpty.
	if _, err := store.Dequeue(t.Context()); !errors.Is(err, queue.ErrEmpty) {
		t.Fatalf("expected ErrEmpty, got %v", err)
	}

	// Enqueue with future RunAt computes delay_seconds.
	enqueued, err := store.Enqueue(t.Context(), queue.Job{
		Type:        "email.send",
		TenantID:    "tenant-1",
		Payload:     json.RawMessage(`{"to":"user@example.com"}`),
		RunAt:       now.Add(12*time.Second + 200*time.Millisecond),
		MaxAttempts: 3,
	})
	if err != nil {
		t.Fatalf("Enqueue failed: %v", err)
	}
	if enqueued.ID == "" {
		t.Fatalf("expected generated job ID")
	}

	fake.mu.Lock()
	if len(fake.pushDelays) != 1 || fake.pushDelays[0] != 13 {
		t.Fatalf("expected delay_seconds=13, got %v", fake.pushDelays)
	}
	fake.mu.Unlock()

	// Dequeue claims job and tracks lease_id.
	claimed, err := store.Dequeue(t.Context())
	if err != nil {
		t.Fatalf("Dequeue failed: %v", err)
	}
	if claimed.ID != enqueued.ID || claimed.Attempts != 1 {
		t.Fatalf("unexpected claimed job: %+v", claimed)
	}

	fake.mu.Lock()
	if fake.lastVisMs != 15000 {
		t.Fatalf("expected visibility_timeout_ms=15000, got %d", fake.lastVisMs)
	}
	fake.mu.Unlock()

	// Ack unknown job returns queue.ErrJobNotFound.
	if err := store.Ack(t.Context(), "missing-id"); !errors.Is(err, queue.ErrJobNotFound) {
		t.Fatalf("expected ErrJobNotFound, got %v", err)
	}

	// Ack claimed job succeeds and removes it from inflight.
	if err := store.Ack(t.Context(), claimed.ID); err != nil {
		t.Fatalf("Ack failed: %v", err)
	}
	if err := store.Ack(t.Context(), claimed.ID); !errors.Is(err, queue.ErrJobNotFound) {
		t.Fatalf("expected ErrJobNotFound after Ack, got %v", err)
	}

	fake.mu.Lock()
	if len(fake.ackCalls) != 1 || len(fake.ackCalls[0].Acks) != 1 {
		t.Fatalf("expected 1 ack call with 1 lease, got %+v", fake.ackCalls)
	}
	fake.mu.Unlock()
}

func TestEnqueueBatch(t *testing.T) {
	fake := newFakeCloudflareServer("acc_1", "q_main", "", "tok-batch")
	srv := httptest.NewServer(fake.handler())
	defer srv.Close()

	store, err := New(Config{
		AccountID: "acc_1",
		QueueID:   "q_main",
		APIToken:  "tok-batch",
		BaseURL:   srv.URL,
	}, WithHTTPClient(srv.Client()))
	if err != nil {
		t.Fatal(err)
	}

	jobs, err := store.EnqueueBatch(t.Context(), []queue.Job{
		{Type: "sync.a"},
		{Type: "sync.b"},
	})
	if err != nil {
		t.Fatalf("EnqueueBatch failed: %v", err)
	}
	if len(jobs) != 2 {
		t.Fatalf("expected 2 jobs, got %d", len(jobs))
	}

	fake.mu.Lock()
	defer fake.mu.Unlock()
	if len(fake.messages) != 2 {
		t.Fatalf("expected 2 messages in fake queue, got %d", len(fake.messages))
	}
}

func TestNackRetryAndDeadLetter(t *testing.T) {
	fake := newFakeCloudflareServer("acc_1", "q_main", "q_dlq", "tok-dlq")
	srv := httptest.NewServer(fake.handler())
	defer srv.Close()

	now := time.Date(2027, 1, 1, 15, 0, 0, 0, time.UTC)
	store, err := New(
		Config{
			AccountID:         "acc_1",
			QueueID:           "q_main",
			DeadLetterQueueID: "q_dlq",
			APIToken:          "tok-dlq",
			BaseURL:           srv.URL,
		},
		WithClock(func() time.Time { return now }),
		WithHTTPClient(srv.Client()),
	)
	if err != nil {
		t.Fatal(err)
	}

	job, err := store.Enqueue(t.Context(), queue.Job{
		ID:          "job-retry-1",
		Type:        "webhook.deliver",
		MaxAttempts: 2,
	})
	if err != nil {
		t.Fatal(err)
	}

	// Attempt 1 -> Nack sends retry with delay_seconds=10.
	first, err := store.Dequeue(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	if first.Attempts != 1 {
		t.Fatalf("expected attempts=1, got %d", first.Attempts)
	}
	if err := store.Nack(t.Context(), first.ID, now.Add(10*time.Second), errors.New("temporary 503")); err != nil {
		t.Fatalf("Nack retry failed: %v", err)
	}

	// Attempt 2 -> Nack exhausts MaxAttempts, acks main queue, forwards to DLQ.
	second, err := store.Dequeue(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	if second.Attempts != 2 {
		t.Fatalf("expected attempts=2, got %d", second.Attempts)
	}
	if err := store.Nack(t.Context(), second.ID, now.Add(20*time.Second), errors.New("permanent failure")); err != nil {
		t.Fatalf("Nack DLQ failed: %v", err)
	}

	dls, err := store.DeadLetters(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	if len(dls) != 1 || dls[0].ID != job.ID || dls[0].LastError != "permanent failure" {
		t.Fatalf("unexpected dead letters: %+v", dls)
	}

	fake.mu.Lock()
	defer fake.mu.Unlock()
	if len(fake.ackCalls) != 2 {
		t.Fatalf("expected 2 ack calls, got %d", len(fake.ackCalls))
	}
	if len(fake.ackCalls[0].Retries) != 1 || fake.ackCalls[0].Retries[0].DelaySeconds != 10 {
		t.Fatalf("expected first Nack to retry with 10s, got %+v", fake.ackCalls[0])
	}
	if len(fake.ackCalls[1].Acks) != 1 {
		t.Fatalf("expected second Nack to ack main queue, got %+v", fake.ackCalls[1])
	}
	if len(fake.dlqMessages) != 1 {
		t.Fatalf("expected 1 message forwarded to DLQ, got %d", len(fake.dlqMessages))
	}
}

func TestAPIErrorRedactsToken(t *testing.T) {
	const secretToken = "cf_super_secret_token_987654"

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusForbidden)
		_ = json.NewEncoder(w).Encode(apiEnvelope{
			Success: false,
			Errors: []apiErrorItem{{
				Code:    9109,
				Message: "invalid token: " + secretToken,
			}},
		})
	}))
	defer srv.Close()

	store, err := New(Config{
		AccountID: "acc_1",
		QueueID:   "q_main",
		APIToken:  secretToken,
		BaseURL:   srv.URL,
	}, WithHTTPClient(srv.Client()))
	if err != nil {
		t.Fatal(err)
	}

	_, err = store.Enqueue(t.Context(), queue.Job{Type: "audit.log"})
	if err == nil {
		t.Fatal("expected APIError, got nil")
	}

	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected *APIError, got %T: %v", err, err)
	}
	if apiErr.StatusCode != http.StatusForbidden || apiErr.Code != 9109 {
		t.Fatalf("unexpected APIError fields: %+v", apiErr)
	}
	if strings.Contains(err.Error(), secretToken) || strings.Contains(apiErr.Message, secretToken) {
		t.Fatalf("APIError leaked APIToken: %s", err.Error())
	}
	if !strings.Contains(apiErr.Message, "[REDACTED]") {
		t.Fatalf("expected [REDACTED] in error message, got %q", apiErr.Message)
	}
}

func TestWorkerPoolIntegration(t *testing.T) {
	fake := newFakeCloudflareServer("acc_1", "q_main", "q_dlq", "tok-pool")
	srv := httptest.NewServer(fake.handler())
	defer srv.Close()

	store, err := New(Config{
		AccountID:         "acc_1",
		QueueID:           "q_main",
		DeadLetterQueueID: "q_dlq",
		APIToken:          "tok-pool",
		BaseURL:           srv.URL,
	}, WithHTTPClient(srv.Client()))
	if err != nil {
		t.Fatal(err)
	}

	var completed atomic.Int32
	var flakyCalls atomic.Int32

	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()

	pool := queue.NewWorkerPool(
		store,
		queue.WithConcurrency(2),
		queue.WithPollInterval(10*time.Millisecond),
		queue.WithBaseBackoff(5*time.Millisecond),
		queue.WithOnComplete(func(_ queue.Job) {
			if completed.Add(1) == 2 {
				cancel()
			}
		}),
	)

	if err := pool.Register("ok.job", func(_ context.Context, _ queue.Job) error {
		return nil
	}); err != nil {
		t.Fatal(err)
	}

	if err := pool.Register("flaky.job", func(_ context.Context, _ queue.Job) error {
		if flakyCalls.Add(1) == 1 {
			return errors.New("first attempt fails")
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}

	if _, err := store.Enqueue(t.Context(), queue.Job{Type: "ok.job", MaxAttempts: 2}); err != nil {
		t.Fatal(err)
	}
	if _, err := store.Enqueue(t.Context(), queue.Job{Type: "flaky.job", MaxAttempts: 3}); err != nil {
		t.Fatal(err)
	}

	done := make(chan error, 1)
	go func() {
		done <- pool.Run(ctx)
	}()

	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("WorkerPool.Run failed: %v", err)
		}
	case <-time.After(5 * time.Second):
		cancel()
		t.Fatal("timed out waiting for WorkerPool")
	}

	if completed.Load() != 2 {
		t.Fatalf("expected 2 completed jobs, got %d", completed.Load())
	}
	if flakyCalls.Load() != 2 {
		t.Fatalf("expected flaky.job to run twice, got %d", flakyCalls.Load())
	}
}
