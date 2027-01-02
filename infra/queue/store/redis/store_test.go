package redis

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/promovaweb/go-sdk/infra/queue"
)

func TestNewValidation(t *testing.T) {
	if _, err := New(nil); !errors.Is(err, ErrNilCommander) {
		t.Fatalf("expected ErrNilCommander, got %v", err)
	}
}

func TestStoreEnqueueDequeueAckLifecycle(t *testing.T) {
	srv := startMockRedis(t, "", "")
	now := time.Date(2027, 1, 1, 12, 0, 0, 0, time.UTC)

	store, err := Dial(t.Context(), Config{
		Addr:      srv.Addr(),
		KeyPrefix: "test:queue",
	}, WithClock(func() time.Time { return now }))
	if err != nil {
		t.Fatalf("dial store: %v", err)
	}
	defer func() { _ = store.Close() }()

	ctx := t.Context()

	// Empty queue returns ErrEmpty.
	if _, err := store.Dequeue(ctx); !errors.Is(err, queue.ErrEmpty) {
		t.Fatalf("expected ErrEmpty, got %v", err)
	}

	// Invalid job rejected.
	if _, err := store.Enqueue(ctx, queue.Job{}); !errors.Is(err, queue.ErrInvalidJob) {
		t.Fatalf("expected ErrInvalidJob, got %v", err)
	}

	// Enqueue ready job.
	enqueued, err := store.Enqueue(ctx, queue.Job{
		Type:     "email.send",
		TenantID: "acme",
		Payload:  json.RawMessage(`{"to":"dev@acme.com"}`),
		Metadata: map[string]string{"trace": "abc"},
	})
	if err != nil {
		t.Fatalf("enqueue: %v", err)
	}
	if enqueued.ID == "" {
		t.Fatal("expected generated job ID")
	}
	if enqueued.MaxAttempts != 3 {
		t.Fatalf("MaxAttempts = %d, want 3", enqueued.MaxAttempts)
	}

	// Dequeue claims job and increments Attempts.
	claimed, err := store.Dequeue(ctx)
	if err != nil {
		t.Fatalf("dequeue: %v", err)
	}
	if claimed.ID != enqueued.ID || claimed.Attempts != 1 || claimed.TenantID != "acme" {
		t.Fatalf("unexpected claimed job: %+v", claimed)
	}

	// Queue is now empty.
	if _, err := store.Dequeue(ctx); !errors.Is(err, queue.ErrEmpty) {
		t.Fatalf("expected ErrEmpty after dequeue, got %v", err)
	}

	// Ack removes from inflight.
	if err := store.Ack(ctx, claimed.ID); err != nil {
		t.Fatalf("ack: %v", err)
	}

	// Double Ack returns ErrJobNotFound.
	if err := store.Ack(ctx, claimed.ID); !errors.Is(err, queue.ErrJobNotFound) {
		t.Fatalf("expected ErrJobNotFound on second ack, got %v", err)
	}
}

func TestStoreDelayedNackAndDeadLetters(t *testing.T) {
	srv := startMockRedis(t, "", "pass123")
	var mu sync.Mutex
	now := time.Date(2027, 1, 1, 15, 0, 0, 0, time.UTC)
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

	store, err := Dial(t.Context(), Config{
		Addr:      srv.Addr(),
		Password:  "pass123",
		DB:        1,
		KeyPrefix: "billing:jobs",
	}, WithClock(clock), WithDefaultMaxAttempts(2))
	if err != nil {
		t.Fatalf("dial store: %v", err)
	}
	defer func() { _ = store.Close() }()

	ctx := t.Context()

	// Enqueue delayed job.
	job, err := store.Enqueue(ctx, queue.Job{
		ID:      "inv_42",
		Type:    "invoice.charge",
		Payload: json.RawMessage(`{"amount":9900}`),
		RunAt:   clock().Add(30 * time.Second),
	})
	if err != nil {
		t.Fatalf("enqueue delayed: %v", err)
	}
	if job.MaxAttempts != 2 {
		t.Fatalf("MaxAttempts = %d, want 2", job.MaxAttempts)
	}

	// Not ready yet.
	if _, err := store.Dequeue(ctx); !errors.Is(err, queue.ErrEmpty) {
		t.Fatalf("expected ErrEmpty before RunAt, got %v", err)
	}

	// Advance clock to RunAt -> attempt 1.
	advance(30 * time.Second)
	claimed, err := store.Dequeue(ctx)
	if err != nil {
		t.Fatalf("dequeue attempt 1: %v", err)
	}
	if claimed.Attempts != 1 {
		t.Fatalf("Attempts = %d, want 1", claimed.Attempts)
	}

	// Nack with future retryAt -> goes back to delayed.
	if err := store.Nack(ctx, claimed.ID, clock().Add(15*time.Second), errors.New("gateway timeout")); err != nil {
		t.Fatalf("nack attempt 1: %v", err)
	}

	// Not ready before retryAt.
	if _, err := store.Dequeue(ctx); !errors.Is(err, queue.ErrEmpty) {
		t.Fatalf("expected ErrEmpty before retryAt, got %v", err)
	}

	// Advance clock -> attempt 2.
	advance(15 * time.Second)
	claimed2, err := store.Dequeue(ctx)
	if err != nil {
		t.Fatalf("dequeue attempt 2: %v", err)
	}
	if claimed2.Attempts != 2 || claimed2.LastError != "gateway timeout" {
		t.Fatalf("unexpected attempt 2 job: %+v", claimed2)
	}

	// Nack on final attempt -> dead-letter queue.
	if err := store.Nack(ctx, claimed2.ID, clock(), errors.New("card declined")); err != nil {
		t.Fatalf("nack attempt 2: %v", err)
	}

	// Nack on missing job returns ErrJobNotFound.
	if err := store.Nack(ctx, "missing", clock(), errors.New("x")); !errors.Is(err, queue.ErrJobNotFound) {
		t.Fatalf("expected ErrJobNotFound, got %v", err)
	}

	dls, err := store.DeadLetters(ctx)
	if err != nil {
		t.Fatalf("dead letters: %v", err)
	}
	if len(dls) != 1 {
		t.Fatalf("len(DeadLetters) = %d, want 1", len(dls))
	}
	if dls[0].ID != "inv_42" || dls[0].LastError != "card declined" || dls[0].Attempts != 2 {
		t.Fatalf("unexpected dead letter: %+v", dls[0])
	}
}

func TestStoreWithWorkerPoolEndToEnd(t *testing.T) {
	srv := startMockRedis(t, "", "")
	store, err := Dial(t.Context(), Config{
		Addr:      srv.Addr(),
		KeyPrefix: "e2e:pool",
	})
	if err != nil {
		t.Fatalf("dial store: %v", err)
	}
	defer func() { _ = store.Close() }()

	const totalJobs = 12
	var completed atomic.Int32
	var flaked atomic.Int32

	pool := queue.NewWorkerPool(
		store,
		queue.WithConcurrency(4),
		queue.WithPollInterval(5*time.Millisecond),
		queue.WithBaseBackoff(10*time.Millisecond),
		queue.WithOnComplete(func(job queue.Job) {
			completed.Add(1)
		}),
	)

	if err := pool.Register("task.ok", func(ctx context.Context, job queue.Job) error {
		return nil
	}); err != nil {
		t.Fatalf("register task.ok: %v", err)
	}

	if err := pool.Register("task.flaky", func(ctx context.Context, job queue.Job) error {
		if flaked.Add(1) == 1 {
			return errors.New("temporary failure")
		}
		return nil
	}); err != nil {
		t.Fatalf("register task.flaky: %v", err)
	}

	if err := pool.Register("task.fail", func(ctx context.Context, job queue.Job) error {
		return errors.New("permanent failure")
	}); err != nil {
		t.Fatalf("register task.fail: %v", err)
	}

	ctx := t.Context()
	for i := range totalJobs - 2 {
		if _, err := store.Enqueue(ctx, queue.Job{
			ID:      fmt.Sprintf("ok_%d", i),
			Type:    "task.ok",
			Payload: json.RawMessage(`{"ok":true}`),
		}); err != nil {
			t.Fatalf("enqueue ok_%d: %v", i, err)
		}
	}

	// 1 flaky job (succeeds on 2nd attempt).
	if _, err := store.Enqueue(ctx, queue.Job{
		ID:          "flaky_1",
		Type:        "task.flaky",
		MaxAttempts: 3,
	}); err != nil {
		t.Fatalf("enqueue flaky: %v", err)
	}

	// 1 permanently failing job (goes to dead-letter after 2 attempts).
	if _, err := store.Enqueue(ctx, queue.Job{
		ID:          "fail_1",
		Type:        "task.fail",
		MaxAttempts: 2,
	}); err != nil {
		t.Fatalf("enqueue fail: %v", err)
	}

	// 1 unknown handler job (goes straight to dead-letter).
	if _, err := store.Enqueue(ctx, queue.Job{
		ID:   "unknown_1",
		Type: "task.unknown",
	}); err != nil {
		t.Fatalf("enqueue unknown: %v", err)
	}

	runCtx, cancel := context.WithCancel(ctx)
	done := make(chan error, 1)
	go func() {
		done <- pool.Run(runCtx)
	}()

	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		dls, err := store.DeadLetters(ctx)
		if err == nil && completed.Load() == totalJobs-1 && len(dls) == 2 {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}

	cancel()
	if err := <-done; err != nil {
		t.Fatalf("pool.Run error: %v", err)
	}

	if got := completed.Load(); got != totalJobs-1 {
		t.Fatalf("completed = %d, want %d", got, totalJobs-1)
	}

	dls, err := store.DeadLetters(ctx)
	if err != nil {
		t.Fatalf("dead letters: %v", err)
	}
	if len(dls) != 2 {
		t.Fatalf("len(DeadLetters) = %d, want 2: %+v", len(dls), dls)
	}
}

type commanderFunc func(ctx context.Context, args ...any) (any, error)

func (f commanderFunc) Do(ctx context.Context, args ...any) (any, error) {
	return f(ctx, args...)
}

func TestStoreCustomCommanderAndImmediateNack(t *testing.T) {
	srv := startMockRedis(t, "", "")
	client, err := DialClient(Config{Addr: srv.Addr()})
	if err != nil {
		t.Fatalf("dial client: %v", err)
	}
	defer func() { _ = client.Close() }()

	var calls atomic.Int32
	wrapped := commanderFunc(func(ctx context.Context, args ...any) (any, error) {
		calls.Add(1)
		return client.Do(ctx, args...)
	})

	now := time.Date(2027, 1, 1, 18, 0, 0, 0, time.UTC)
	store, err := New(
		wrapped,
		WithKeyPrefix("custom:prefix:"),
		WithClock(func() time.Time { return now }),
		WithIDGenerator(func() string { return "fixed_id_1" }),
	)
	if err != nil {
		t.Fatalf("new store: %v", err)
	}

	ctx := t.Context()
	job, err := store.Enqueue(ctx, queue.Job{Type: "sync.run", MaxAttempts: 2})
	if err != nil {
		t.Fatalf("enqueue: %v", err)
	}
	if job.ID != "fixed_id_1" {
		t.Fatalf("ID = %q, want fixed_id_1", job.ID)
	}

	claimed, err := store.Dequeue(ctx)
	if err != nil {
		t.Fatalf("dequeue: %v", err)
	}

	// Nack with zero retryAt -> immediate requeue into ready list.
	if err := store.Nack(ctx, claimed.ID, time.Time{}, errors.New("retry now")); err != nil {
		t.Fatalf("nack immediate: %v", err)
	}

	claimed2, err := store.Dequeue(ctx)
	if err != nil {
		t.Fatalf("dequeue after immediate nack: %v", err)
	}
	if claimed2.Attempts != 2 || claimed2.LastError != "retry now" {
		t.Fatalf("unexpected retry job: %+v", claimed2)
	}
	if err := store.Ack(ctx, claimed2.ID); err != nil {
		t.Fatalf("ack: %v", err)
	}
	if calls.Load() == 0 {
		t.Fatal("expected custom commander to be invoked")
	}
}

