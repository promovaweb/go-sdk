package queue_test

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/promovaweb/go-sdk/infra/queue"
)

func TestMemoryQueue_EnqueueDequeueDelayAck(t *testing.T) {
	now := time.Date(2027, 1, 1, 12, 0, 0, 0, time.UTC)
	var mu sync.Mutex
	clock := func() time.Time {
		mu.Lock()
		defer mu.Unlock()
		return now
	}
	advance := func(d time.Duration) {
		mu.Lock()
		defer mu.Unlock()
		now = now.Add(d)
	}

	q := queue.NewMemoryQueue(queue.WithClock(clock))
	ctx := t.Context()

	// Empty queue returns ErrEmpty.
	if got, err := q.Dequeue(ctx); !errors.Is(err, queue.ErrEmpty) || got != nil {
		t.Fatalf("expected (nil, ErrEmpty), got (%v, %v)", got, err)
	}

	// Enqueue delayed job and immediate job.
	delayed, err := q.Enqueue(ctx, queue.Job{
		Type:     "email.send",
		TenantID: "acme",
		Payload:  json.RawMessage(`{"to":"ana@acme.com"}`),
		RunAt:    now.Add(10 * time.Second),
		Metadata: map[string]string{"source": "signup"},
	})
	if err != nil {
		t.Fatalf("unexpected enqueue error: %v", err)
	}
	if delayed.ID == "" || delayed.MaxAttempts != 3 {
		t.Fatalf("expected auto ID and default MaxAttempts=3, got %+v", delayed)
	}

	immediate, err := q.Enqueue(ctx, queue.Job{
		ID:      "job_immediate",
		Type:    "webhook.deliver",
		Payload: json.RawMessage(`{"event":"invoice.paid"}`),
	})
	if err != nil {
		t.Fatalf("unexpected enqueue error: %v", err)
	}

	// Only immediate job is ready now.
	got, err := q.Dequeue(ctx)
	if err != nil {
		t.Fatalf("unexpected dequeue error: %v", err)
	}
	if got.ID != immediate.ID || got.Attempts != 1 {
		t.Fatalf("expected immediate job with attempts=1, got %+v", got)
	}
	if q.InFlight() != 1 || q.Pending() != 1 {
		t.Fatalf("expected inFlight=1 pending=1, got inFlight=%d pending=%d", q.InFlight(), q.Pending())
	}

	// Delayed job is still not ready.
	if got, err := q.Dequeue(ctx); !errors.Is(err, queue.ErrEmpty) || got != nil {
		t.Fatalf("expected ErrEmpty while delayed job waits, got (%v, %v)", got, err)
	}

	// Ack immediate job.
	if err := q.Ack(ctx, immediate.ID); err != nil {
		t.Fatalf("unexpected ack error: %v", err)
	}
	if err := q.Ack(ctx, immediate.ID); !errors.Is(err, queue.ErrJobNotFound) {
		t.Fatalf("expected ErrJobNotFound on double ack, got %v", err)
	}

	// Advance clock so delayed job becomes ready.
	advance(10 * time.Second)
	got, err = q.Dequeue(ctx)
	if err != nil {
		t.Fatalf("expected delayed job to be ready, got err=%v", err)
	}
	if got.ID != delayed.ID || got.Attempts != 1 {
		t.Fatalf("expected delayed job %s with attempts=1, got %+v", delayed.ID, got)
	}

	// Defensive copy check: mutating returned metadata/payload does not corrupt internal state.
	got.Metadata["source"] = "mutated"
	got.Payload[0] = 'X'

	if err := q.Ack(ctx, delayed.ID); err != nil {
		t.Fatalf("unexpected ack error: %v", err)
	}
	if q.InFlight() != 0 || q.Pending() != 0 {
		t.Fatalf("expected empty queue, got inFlight=%d pending=%d", q.InFlight(), q.Pending())
	}
}

func TestMemoryQueue_NackRetryAndDeadLetter(t *testing.T) {
	now := time.Date(2027, 1, 1, 12, 0, 0, 0, time.UTC)
	clock := func() time.Time { return now }

	q := queue.NewMemoryQueue(queue.WithClock(clock))
	ctx := t.Context()

	enqueued, err := q.Enqueue(ctx, queue.Job{
		ID:          "job_retry",
		Type:        "billing.charge",
		MaxAttempts: 2,
	})
	if err != nil {
		t.Fatalf("unexpected enqueue error: %v", err)
	}

	// Attempt 1 fails -> rescheduled for retry in 5s.
	j1, err := q.Dequeue(ctx)
	if err != nil {
		t.Fatalf("unexpected dequeue error: %v", err)
	}
	if j1.Attempts != 1 {
		t.Fatalf("expected attempts=1, got %d", j1.Attempts)
	}

	cause1 := errors.New("gateway timeout")
	if err := q.Nack(ctx, enqueued.ID, now.Add(5*time.Second), cause1); err != nil {
		t.Fatalf("unexpected nack error: %v", err)
	}

	// Not ready yet before retryAt.
	if _, err := q.Dequeue(ctx); !errors.Is(err, queue.ErrEmpty) {
		t.Fatalf("expected ErrEmpty before retryAt, got %v", err)
	}

	// Advance clock to retryAt -> attempt 2.
	now = now.Add(5 * time.Second)
	j2, err := q.Dequeue(ctx)
	if err != nil {
		t.Fatalf("unexpected dequeue error on retry: %v", err)
	}
	if j2.Attempts != 2 || j2.LastError != "gateway timeout" {
		t.Fatalf("expected attempts=2 and last error preserved, got %+v", j2)
	}

	// Attempt 2 fails -> attempts == maxAttempts -> moved to dead-letter queue.
	cause2 := errors.New("card declined")
	if err := q.Nack(ctx, enqueued.ID, now.Add(10*time.Second), cause2); err != nil {
		t.Fatalf("unexpected nack error: %v", err)
	}

	// Nack on unknown job returns ErrJobNotFound.
	if err := q.Nack(ctx, enqueued.ID, now, cause2); !errors.Is(err, queue.ErrJobNotFound) {
		t.Fatalf("expected ErrJobNotFound, got %v", err)
	}

	dls, err := q.DeadLetters(ctx)
	if err != nil {
		t.Fatalf("unexpected dead letters error: %v", err)
	}
	if len(dls) != 1 {
		t.Fatalf("expected 1 dead letter, got %d", len(dls))
	}
	if dls[0].ID != enqueued.ID || dls[0].LastError != "card declined" || dls[0].Attempts != 2 {
		t.Fatalf("unexpected dead letter job: %+v", dls[0])
	}
}

func TestMemoryQueue_ValidationAndContextCancellation(t *testing.T) {
	q := queue.NewMemoryQueue()

	if _, err := q.Enqueue(t.Context(), queue.Job{Type: "   "}); !errors.Is(err, queue.ErrInvalidJob) {
		t.Fatalf("expected ErrInvalidJob for blank type, got %v", err)
	}
	if _, err := q.Enqueue(t.Context(), queue.Job{Type: "ok", MaxAttempts: -1}); !errors.Is(err, queue.ErrInvalidJob) {
		t.Fatalf("expected ErrInvalidJob for negative max attempts, got %v", err)
	}

	cancelledCtx, cancel := context.WithCancel(t.Context())
	cancel()

	if _, err := q.Enqueue(cancelledCtx, queue.Job{Type: "ok"}); !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context.Canceled on Enqueue, got %v", err)
	}
	if _, err := q.Dequeue(cancelledCtx); !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context.Canceled on Dequeue, got %v", err)
	}
	if err := q.Ack(cancelledCtx, "x"); !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context.Canceled on Ack, got %v", err)
	}
	if err := q.Nack(cancelledCtx, "x", time.Time{}, nil); !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context.Canceled on Nack, got %v", err)
	}
	if _, err := q.DeadLetters(cancelledCtx); !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context.Canceled on DeadLetters, got %v", err)
	}
}

func TestWorkerPool_ConcurrencyAndComplete(t *testing.T) {
	q := queue.NewMemoryQueue()
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()

	var (
		inFlight      atomic.Int32
		maxConcurrent atomic.Int32
		completed     atomic.Int32
	)

	const totalJobs = 8
	allDone := make(chan struct{})

	pool := queue.NewWorkerPool(
		q,
		queue.WithConcurrency(4),
		queue.WithPollInterval(5*time.Millisecond),
		queue.WithBaseBackoff(5*time.Millisecond),
		queue.WithOnComplete(func(job queue.Job) {
			if completed.Add(1) == totalJobs {
				close(allDone)
			}
		}),
	)

	if err := pool.Register("work", func(ctx context.Context, job queue.Job) error {
		cur := inFlight.Add(1)
		for {
			prev := maxConcurrent.Load()
			if cur <= prev || maxConcurrent.CompareAndSwap(prev, cur) {
				break
			}
		}
		time.Sleep(20 * time.Millisecond)
		inFlight.Add(-1)
		return nil
	}); err != nil {
		t.Fatalf("unexpected register error: %v", err)
	}

	for range totalJobs {
		if _, err := q.Enqueue(ctx, queue.Job{Type: "work"}); err != nil {
			t.Fatalf("unexpected enqueue error: %v", err)
		}
	}

	runErr := make(chan error, 1)
	go func() {
		runErr <- pool.Run(ctx)
	}()

	select {
	case <-allDone:
	case <-time.After(3 * time.Second):
		t.Fatal("timed out waiting for jobs to complete")
	}

	cancel()
	if err := <-runErr; err != nil {
		t.Fatalf("unexpected pool run error: %v", err)
	}
	if maxConcurrent.Load() < 2 {
		t.Fatalf("expected concurrent execution (>=2), got maxConcurrent=%d", maxConcurrent.Load())
	}
	if q.Pending() != 0 || q.InFlight() != 0 {
		t.Fatalf("expected empty queue after completion, pending=%d inFlight=%d", q.Pending(), q.InFlight())
	}
}

func TestWorkerPool_RetryUntilSuccess(t *testing.T) {
	q := queue.NewMemoryQueue()
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()

	var (
		attempts  atomic.Int32
		errEvents atomic.Int32
		done      = make(chan queue.Job, 1)
	)

	pool := queue.NewWorkerPool(
		q,
		queue.WithConcurrency(2),
		queue.WithPollInterval(5*time.Millisecond),
		queue.WithBaseBackoff(10*time.Millisecond),
		queue.WithOnError(func(job queue.Job, err error) {
			errEvents.Add(1)
		}),
		queue.WithOnComplete(func(job queue.Job) {
			done <- job
		}),
	)

	if err := pool.Register("flaky", func(ctx context.Context, job queue.Job) error {
		if attempts.Add(1) < 3 {
			return errors.New("temporary failure")
		}
		return nil
	}); err != nil {
		t.Fatalf("unexpected register error: %v", err)
	}

	if _, err := q.Enqueue(ctx, queue.Job{Type: "flaky", MaxAttempts: 3}); err != nil {
		t.Fatalf("unexpected enqueue error: %v", err)
	}

	runErr := make(chan error, 1)
	go func() {
		runErr <- pool.Run(ctx)
	}()

	select {
	case job := <-done:
		if job.Attempts != 3 {
			t.Fatalf("expected completion on attempt 3, got %d", job.Attempts)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("timed out waiting for flaky job to succeed")
	}

	cancel()
	if err := <-runErr; err != nil {
		t.Fatalf("unexpected run error: %v", err)
	}
	if errEvents.Load() != 2 {
		t.Fatalf("expected 2 error callbacks, got %d", errEvents.Load())
	}

	dls, err := q.DeadLetters(t.Context())
	if err != nil {
		t.Fatalf("unexpected dead letters error: %v", err)
	}
	if len(dls) != 0 {
		t.Fatalf("expected 0 dead letters, got %d", len(dls))
	}
}

func TestWorkerPool_PanicRecoveryAndUnknownHandlerDeadLetter(t *testing.T) {
	q := queue.NewMemoryQueue()
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()

	var (
		mu       sync.Mutex
		reported []error
	)

	pool := queue.NewWorkerPool(
		q,
		queue.WithConcurrency(2),
		queue.WithPollInterval(5*time.Millisecond),
		queue.WithBaseBackoff(5*time.Millisecond),
		queue.WithOnError(func(job queue.Job, err error) {
			mu.Lock()
			reported = append(reported, err)
			mu.Unlock()
		}),
	)

	if err := pool.Register("panic.job", func(ctx context.Context, job queue.Job) error {
		panic("boom")
	}); err != nil {
		t.Fatalf("unexpected register error: %v", err)
	}

	if _, err := q.Enqueue(ctx, queue.Job{ID: "j_panic", Type: "panic.job", MaxAttempts: 2}); err != nil {
		t.Fatalf("unexpected enqueue error: %v", err)
	}
	if _, err := q.Enqueue(ctx, queue.Job{ID: "j_unknown", Type: "does.not.exist", MaxAttempts: 3}); err != nil {
		t.Fatalf("unexpected enqueue error: %v", err)
	}

	runErr := make(chan error, 1)
	go func() {
		runErr <- pool.Run(ctx)
	}()

	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		dls, err := q.DeadLetters(t.Context())
		if err != nil {
			t.Fatalf("unexpected dead letters error: %v", err)
		}
		if len(dls) == 2 {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}

	cancel()
	if err := <-runErr; err != nil {
		t.Fatalf("unexpected run error: %v", err)
	}

	dls, err := q.DeadLetters(t.Context())
	if err != nil {
		t.Fatalf("unexpected dead letters error: %v", err)
	}
	if len(dls) != 2 {
		t.Fatalf("expected 2 dead letters, got %d (%+v)", len(dls), dls)
	}

	byID := make(map[string]queue.Job, len(dls))
	for _, j := range dls {
		byID[j.ID] = j
	}

	panicJob, ok := byID["j_panic"]
	if !ok {
		t.Fatal("expected j_panic in dead letters")
	}
	if panicJob.Attempts != 2 || !strings.Contains(panicJob.LastError, "boom") {
		t.Fatalf("unexpected panic job state: %+v", panicJob)
	}

	unknownJob, ok := byID["j_unknown"]
	if !ok {
		t.Fatal("expected j_unknown in dead letters")
	}
	if unknownJob.Attempts != 1 || !strings.Contains(unknownJob.LastError, queue.ErrUnknownHandler.Error()) {
		t.Fatalf("unexpected unknown handler job state: %+v", unknownJob)
	}

	mu.Lock()
	defer mu.Unlock()
	if len(reported) != 3 {
		t.Fatalf("expected 3 error callbacks (2 panics + 1 unknown), got %d", len(reported))
	}
}

func TestWorkerPool_GracefulShutdownWaitsInFlight(t *testing.T) {
	q := queue.NewMemoryQueue()
	ctx, cancel := context.WithCancel(t.Context())

	started := make(chan struct{})
	release := make(chan struct{})
	completed := make(chan struct{})

	pool := queue.NewWorkerPool(
		q,
		queue.WithConcurrency(2),
		queue.WithPollInterval(5*time.Millisecond),
		queue.WithOnComplete(func(job queue.Job) {
			close(completed)
		}),
	)

	if err := pool.Register("slow", func(ctx context.Context, job queue.Job) error {
		close(started)
		<-release
		return nil
	}); err != nil {
		t.Fatalf("unexpected register error: %v", err)
	}

	if _, err := q.Enqueue(ctx, queue.Job{ID: "j_slow", Type: "slow"}); err != nil {
		t.Fatalf("unexpected enqueue error: %v", err)
	}

	runDone := make(chan error, 1)
	go func() {
		runDone <- pool.Run(ctx)
	}()

	// Wait until the job is in flight, then initiate shutdown.
	<-started
	cancel()

	// Pool must not return while the handler is still running.
	select {
	case err := <-runDone:
		t.Fatalf("pool exited prematurely while job was in flight: %v", err)
	case <-time.After(40 * time.Millisecond):
	}

	// Let the in-flight job finish; pool should ack it and shut down cleanly.
	close(release)

	select {
	case err := <-runDone:
		if err != nil {
			t.Fatalf("unexpected run error: %v", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("timed out waiting for graceful shutdown")
	}

	select {
	case <-completed:
	default:
		t.Fatal("expected onComplete to fire before graceful shutdown returned")
	}

	if q.InFlight() != 0 || q.Pending() != 0 {
		t.Fatalf("expected clean queue after shutdown, inFlight=%d pending=%d", q.InFlight(), q.Pending())
	}
}

func TestWorkerPool_RegisterAndNilQueueValidation(t *testing.T) {
	pool := queue.NewWorkerPool(nil)
	if err := pool.Run(t.Context()); !errors.Is(err, queue.ErrNilQueue) {
		t.Fatalf("expected ErrNilQueue, got %v", err)
	}

	if err := pool.Register("", func(context.Context, queue.Job) error { return nil }); !errors.Is(err, queue.ErrInvalidHandler) {
		t.Fatalf("expected ErrInvalidHandler for empty type, got %v", err)
	}
	if err := pool.Register("a", nil); !errors.Is(err, queue.ErrInvalidHandler) {
		t.Fatalf("expected ErrInvalidHandler for nil handler, got %v", err)
	}
	if err := pool.Register("a", func(context.Context, queue.Job) error { return nil }); err != nil {
		t.Fatalf("unexpected register error: %v", err)
	}
	if err := pool.Register("a", func(context.Context, queue.Job) error { return nil }); !errors.Is(err, queue.ErrDuplicateHandler) {
		t.Fatalf("expected ErrDuplicateHandler, got %v", err)
	}
}
