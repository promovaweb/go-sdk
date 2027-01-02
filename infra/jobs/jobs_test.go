package jobs_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/promovaweb/go-sdk/infra/jobs"
	"github.com/promovaweb/go-sdk/infra/queue"
	"github.com/promovaweb/go-sdk/core/tenant"
)

type emailJob struct {
	To      string `json:"to"`
	Subject string `json:"subject"`
}

func (emailJob) JobType() string { return "email.send" }

type invoiceJob struct {
	Number int  `json:"number"`
	Fail   bool `json:"fail,omitempty"`
}

func (invoiceJob) JobType() string { return "invoice.process" }

type emptyTypeJob struct{}

func (emptyTypeJob) JobType() string { return "   " }

func TestDispatchAndRegisterIntegration(t *testing.T) {
	q := queue.NewMemoryQueue()
	dispatcher := jobs.NewDispatcher(q)

	pool := queue.NewWorkerPool(
		q,
		queue.WithConcurrency(2),
		queue.WithPollInterval(5*time.Millisecond),
		queue.WithBaseBackoff(10*time.Millisecond),
	)

	var (
		mu          sync.Mutex
		gotPayload  emailJob
		gotTenantID string
		done        = make(chan struct{}, 1)
	)

	err := jobs.Register(pool, "email.send", func(ctx context.Context, j emailJob) error {
		mu.Lock()
		gotPayload = j
		gotTenantID, _ = tenant.FromContext(ctx)
		mu.Unlock()
		done <- struct{}{}
		return nil
	})
	if err != nil {
		t.Fatalf("Register failed: %v", err)
	}

	dispatchCtx := tenant.MustWithTenant(t.Context(), "acme-corp")
	enqueued, err := dispatcher.
		Dispatch(dispatchCtx, emailJob{To: "ana@acme.com", Subject: "Boas-vindas"}).
		OnQueue("emails").
		MaxAttempts(5).
		WithMetadata("trace_id", "trc_123").
		Send()
	if err != nil {
		t.Fatalf("Send failed: %v", err)
	}

	if enqueued.Type != "email.send" {
		t.Fatalf("expected type email.send, got %q", enqueued.Type)
	}
	if enqueued.TenantID != "acme-corp" {
		t.Fatalf("expected tenant acme-corp, got %q", enqueued.TenantID)
	}
	if enqueued.MaxAttempts != 5 {
		t.Fatalf("expected max_attempts 5, got %d", enqueued.MaxAttempts)
	}
	if enqueued.Metadata[jobs.MetaQueue] != "emails" {
		t.Fatalf("expected metadata queue=emails, got %q", enqueued.Metadata[jobs.MetaQueue])
	}
	if enqueued.Metadata["trace_id"] != "trc_123" {
		t.Fatalf("expected metadata trace_id=trc_123, got %q", enqueued.Metadata["trace_id"])
	}

	runCtx, cancel := context.WithCancel(t.Context())
	poolErrCh := make(chan error, 1)
	go func() {
		poolErrCh <- pool.Run(runCtx)
	}()

	select {
	case <-done:
	case <-time.After(2 * time.Second):
		cancel()
		t.Fatal("timed out waiting for registered handler to run")
	}

	cancel()
	if err := <-poolErrCh; err != nil {
		t.Fatalf("WorkerPool.Run returned error: %v", err)
	}

	mu.Lock()
	defer mu.Unlock()
	if gotPayload.To != "ana@acme.com" || gotPayload.Subject != "Boas-vindas" {
		t.Fatalf("unexpected decoded payload: %+v", gotPayload)
	}
	if gotTenantID != "acme-corp" {
		t.Fatalf("expected tenant acme-corp in handler ctx, got %q", gotTenantID)
	}
}

func TestDispatchDelayAndNamedQueue(t *testing.T) {
	now := time.Date(2027, 1, 1, 12, 0, 0, 0, time.UTC)
	clock := func() time.Time { return now }

	defaultQ := queue.NewMemoryQueue(queue.WithClock(clock))
	priorityQ := queue.NewMemoryQueue(queue.WithClock(clock))

	dispatcher := jobs.NewDispatcher(
		defaultQ,
		jobs.WithClock(clock),
		jobs.WithNamedQueue("priority", priorityQ),
	)

	job, err := dispatcher.
		Dispatch(t.Context(), emailJob{To: "vip@acme.com", Subject: "Alerta"}).
		OnQueue("priority").
		Delay(30 * time.Second).
		Send()
	if err != nil {
		t.Fatalf("Send failed: %v", err)
	}

	wantRunAt := now.Add(30 * time.Second)
	if !job.RunAt.Equal(wantRunAt) {
		t.Fatalf("expected RunAt %v, got %v", wantRunAt, job.RunAt)
	}
	if defaultQ.Pending() != 0 {
		t.Fatalf("expected 0 jobs on default queue, got %d", defaultQ.Pending())
	}
	if priorityQ.Pending() != 1 {
		t.Fatalf("expected 1 job on priority queue, got %d", priorityQ.Pending())
	}

	if _, err := priorityQ.Dequeue(t.Context()); !errors.Is(err, queue.ErrEmpty) {
		t.Fatalf("expected ErrEmpty before delay, got %v", err)
	}

	now = now.Add(30 * time.Second)
	claimed, err := priorityQ.Dequeue(t.Context())
	if err != nil {
		t.Fatalf("expected job after delay, got %v", err)
	}
	if claimed.ID != job.ID {
		t.Fatalf("expected job ID %s, got %s", job.ID, claimed.ID)
	}
}

func TestDispatchAndRegisterValidationErrors(t *testing.T) {
	q := queue.NewMemoryQueue()
	d := jobs.NewDispatcher(q)

	var nilDispatcher *jobs.Dispatcher
	if _, err := nilDispatcher.Dispatch(t.Context(), emailJob{}).Send(); !errors.Is(err, jobs.ErrNilDispatcher) {
		t.Fatalf("expected ErrNilDispatcher, got %v", err)
	}

	if _, err := jobs.NewDispatcher(nil).Dispatch(t.Context(), emailJob{}).Send(); !errors.Is(err, jobs.ErrNilQueue) {
		t.Fatalf("expected ErrNilQueue, got %v", err)
	}

	if _, err := d.Dispatch(t.Context(), nil).Send(); !errors.Is(err, jobs.ErrNilJob) {
		t.Fatalf("expected ErrNilJob, got %v", err)
	}

	var typedNil *emailJob
	if _, err := d.Dispatch(t.Context(), typedNil).Send(); !errors.Is(err, jobs.ErrNilJob) {
		t.Fatalf("expected ErrNilJob for typed nil pointer, got %v", err)
	}

	if _, err := d.Dispatch(t.Context(), emptyTypeJob{}).Send(); !errors.Is(err, jobs.ErrInvalidJobType) {
		t.Fatalf("expected ErrInvalidJobType, got %v", err)
	}

	pool := queue.NewWorkerPool(q)
	if err := jobs.Register(nil, "email.send", func(context.Context, emailJob) error { return nil }); !errors.Is(err, jobs.ErrNilPool) {
		t.Fatalf("expected ErrNilPool, got %v", err)
	}
	if err := jobs.Register[emailJob](pool, "email.send", nil); !errors.Is(err, jobs.ErrNilHandler) {
		t.Fatalf("expected ErrNilHandler, got %v", err)
	}
	if err := jobs.Register(pool, "  ", func(context.Context, emailJob) error { return nil }); !errors.Is(err, jobs.ErrInvalidJobType) {
		t.Fatalf("expected ErrInvalidJobType, got %v", err)
	}

	// Verify invalid JSON payload fails cleanly inside WorkerPool.
	decodeErrCh := make(chan error, 1)
	badPool := queue.NewWorkerPool(
		q,
		queue.WithPollInterval(5*time.Millisecond),
		queue.WithOnError(func(_ queue.Job, err error) {
			select {
			case decodeErrCh <- err:
			default:
			}
		}),
	)
	if err := jobs.Register(badPool, "email.send", func(context.Context, emailJob) error { return nil }); err != nil {
		t.Fatalf("Register failed: %v", err)
	}
	if _, err := q.Enqueue(t.Context(), queue.Job{
		Type:        "email.send",
		Payload:     json.RawMessage(`{invalid-json`),
		MaxAttempts: 1,
	}); err != nil {
		t.Fatalf("Enqueue failed: %v", err)
	}

	ctx, cancel := context.WithCancel(t.Context())
	done := make(chan error, 1)
	go func() { done <- badPool.Run(ctx) }()

	select {
	case err := <-decodeErrCh:
		if err == nil {
			t.Fatal("expected decode error")
		}
	case <-time.After(2 * time.Second):
		cancel()
		t.Fatal("timed out waiting for decode error")
	}
	cancel()
	<-done
}

func TestChainRunSuccessAndAbortOnFailure(t *testing.T) {
	t.Run("success in strict order", func(t *testing.T) {
		var executed []int
		chain := jobs.NewChain(
			invoiceJob{Number: 1},
			invoiceJob{Number: 2},
			invoiceJob{Number: 3},
		)

		var failureCalled bool
		chain.OnFailure(func(_ int, _ error) {
			failureCalled = true
		})

		err := chain.Run(t.Context(), func(_ context.Context, j jobs.Job) error {
			inv := j.(invoiceJob)
			executed = append(executed, inv.Number)
			return nil
		})
		if err != nil {
			t.Fatalf("Chain.Run failed: %v", err)
		}
		if failureCalled {
			t.Fatal("expected OnFailure not to be called on success")
		}
		if !slices.Equal(executed, []int{1, 2, 3}) {
			t.Fatalf("expected execution order [1 2 3], got %v", executed)
		}
	})

	t.Run("abort on step failure and trigger OnFailure", func(t *testing.T) {
		boom := errors.New("gateway indisponível")
		var (
			executed   []int
			failedStep = -1
			failedErr  error
		)

		chain := jobs.NewChain(
			invoiceJob{Number: 1},
			invoiceJob{Number: 2, Fail: true},
			invoiceJob{Number: 3},
		).OnFailure(func(step int, err error) {
			failedStep = step
			failedErr = err
		})

		err := chain.Run(t.Context(), func(_ context.Context, j jobs.Job) error {
			inv := j.(invoiceJob)
			executed = append(executed, inv.Number)
			if inv.Fail {
				return boom
			}
			return nil
		})
		if !errors.Is(err, boom) {
			t.Fatalf("expected error %v, got %v", boom, err)
		}
		if failedStep != 1 {
			t.Fatalf("expected failed step 1, got %d", failedStep)
		}
		if !errors.Is(failedErr, boom) {
			t.Fatalf("expected OnFailure err %v, got %v", boom, failedErr)
		}
		if !slices.Equal(executed, []int{1, 2}) {
			t.Fatalf("expected step 3 to be aborted, executed=%v", executed)
		}
	})
}

func TestChainDispatchAndEdgeCases(t *testing.T) {
	q := queue.NewMemoryQueue()
	d := jobs.NewDispatcher(q)

	chain := jobs.NewChain(
		invoiceJob{Number: 10},
		invoiceJob{Number: 20},
	).OnQueue("billing").MaxAttempts(4).WithMetadata("origin", "cli")

	dispatched, err := chain.Dispatch(t.Context(), d)
	if err != nil {
		t.Fatalf("Chain.Dispatch failed: %v", err)
	}
	if len(dispatched) != 2 {
		t.Fatalf("expected 2 dispatched jobs, got %d", len(dispatched))
	}
	for i, qj := range dispatched {
		if qj.Metadata[jobs.MetaChainID] != chain.ID() {
			t.Fatalf("step %d: expected chain_id %s, got %s", i, chain.ID(), qj.Metadata[jobs.MetaChainID])
		}
		if qj.Metadata[jobs.MetaChainStep] != fmt.Sprintf("%d", i) {
			t.Fatalf("step %d: expected chain_step %d, got %s", i, i, qj.Metadata[jobs.MetaChainStep])
		}
		if qj.Metadata[jobs.MetaQueue] != "billing" {
			t.Fatalf("step %d: expected queue billing, got %s", i, qj.Metadata[jobs.MetaQueue])
		}
		if qj.MaxAttempts != 4 {
			t.Fatalf("step %d: expected max_attempts 4, got %d", i, qj.MaxAttempts)
		}
	}

	// Abort dispatch on invalid job in step 1.
	var failedStep = -1
	badChain := jobs.NewChain(invoiceJob{Number: 1}, emptyTypeJob{}, invoiceJob{Number: 3}).
		OnFailure(func(step int, _ error) { failedStep = step })

	partial, err := badChain.Dispatch(t.Context(), d)
	if !errors.Is(err, jobs.ErrInvalidJobType) {
		t.Fatalf("expected ErrInvalidJobType, got %v", err)
	}
	if len(partial) != 1 {
		t.Fatalf("expected 1 dispatched job before abort, got %d", len(partial))
	}
	if failedStep != 1 {
		t.Fatalf("expected OnFailure step 1, got %d", failedStep)
	}

	if err := jobs.NewChain().Run(t.Context(), func(context.Context, jobs.Job) error { return nil }); !errors.Is(err, jobs.ErrEmptyChain) {
		t.Fatalf("expected ErrEmptyChain, got %v", err)
	}
	if err := jobs.NewChain(invoiceJob{}).Run(t.Context(), nil); !errors.Is(err, jobs.ErrNilRunner) {
		t.Fatalf("expected ErrNilRunner, got %v", err)
	}
}

func TestBatchSuccessWithThenAndFinally(t *testing.T) {
	q := queue.NewMemoryQueue()
	store := jobs.NewMemoryBatchStore()
	d := jobs.NewDispatcher(q, jobs.WithBatchStore(store))

	var (
		thenCalled    atomic.Int32
		catchCalled   atomic.Int32
		finallyCalled atomic.Int32
		done          = make(chan jobs.BatchState, 1)
	)

	batch, err := d.NewBatch(
		"emitir-faturas",
		invoiceJob{Number: 1},
		invoiceJob{Number: 2},
		invoiceJob{Number: 3},
	).
		OnQueue("billing").
		MaxAttempts(2).
		Then(func(_ jobs.BatchState) {
			thenCalled.Add(1)
		}).
		Catch(func(_ jobs.BatchState, _ error) {
			catchCalled.Add(1)
		}).
		Finally(func(s jobs.BatchState) {
			finallyCalled.Add(1)
			done <- s
		}).
		Dispatch(t.Context())
	if err != nil {
		t.Fatalf("Batch.Dispatch failed: %v", err)
	}

	if len(batch.Jobs()) != 3 {
		t.Fatalf("expected 3 dispatched jobs, got %d", len(batch.Jobs()))
	}

	pool := queue.NewWorkerPool(
		q,
		queue.WithConcurrency(3),
		queue.WithPollInterval(5*time.Millisecond),
		queue.WithOnComplete(func(j queue.Job) {
			batch.OnJobComplete(t.Context(), j)
		}),
		queue.WithOnError(func(j queue.Job, err error) {
			batch.OnJobError(t.Context(), j, err)
		}),
	)

	if err := jobs.Register(pool, "invoice.process", func(_ context.Context, _ invoiceJob) error {
		return nil
	}); err != nil {
		t.Fatalf("Register failed: %v", err)
	}

	runCtx, cancel := context.WithCancel(t.Context())
	poolDone := make(chan error, 1)
	go func() { poolDone <- pool.Run(runCtx) }()

	var finalState jobs.BatchState
	select {
	case finalState = <-done:
	case <-time.After(2 * time.Second):
		cancel()
		t.Fatal("timed out waiting for batch Finally callback")
	}

	cancel()
	if err := <-poolDone; err != nil {
		t.Fatalf("WorkerPool.Run failed: %v", err)
	}

	if thenCalled.Load() != 1 {
		t.Fatalf("expected Then called once, got %d", thenCalled.Load())
	}
	if catchCalled.Load() != 0 {
		t.Fatalf("expected Catch not called, got %d", catchCalled.Load())
	}
	if finallyCalled.Load() != 1 {
		t.Fatalf("expected Finally called once, got %d", finallyCalled.Load())
	}
	if finalState.Processed != 3 || finalState.Failed != 0 || finalState.Pending() != 0 || !finalState.Finished() {
		t.Fatalf("unexpected final batch state: %+v", finalState)
	}

	stored, err := store.Get(t.Context(), batch.ID())
	if err != nil {
		t.Fatalf("store.Get failed: %v", err)
	}
	if stored.Name != "emitir-faturas" || stored.Processed != 3 || !stored.Finished() {
		t.Fatalf("unexpected stored batch state: %+v", stored)
	}
}

func TestBatchFailureAllowFailuresAndFailFast(t *testing.T) {
	t.Run("AllowFailures triggers Catch once and Finally at end", func(t *testing.T) {
		q := queue.NewMemoryQueue()
		var (
			thenCount    int
			catchCount   int
			finallyCount int
			firstErr     error
		)

		batch, err := jobs.NewBatch(
			"importar-clientes",
			invoiceJob{Number: 1},
			invoiceJob{Number: 2},
			invoiceJob{Number: 3},
		).
			WithQueue(q).
			AllowFailures().
			Then(func(jobs.BatchState) { thenCount++ }).
			Catch(func(_ jobs.BatchState, err error) {
				catchCount++
				firstErr = err
			}).
			Finally(func(jobs.BatchState) { finallyCount++ }).
			Dispatch(t.Context())
		if err != nil {
			t.Fatalf("Dispatch failed: %v", err)
		}

		err1 := errors.New("falha linha 1")
		err2 := errors.New("falha linha 2")

		s1, err := batch.RecordFailure(t.Context(), err1)
		if err != nil {
			t.Fatalf("RecordFailure 1 failed: %v", err)
		}
		if s1.Finished() || s1.Cancelled {
			t.Fatalf("expected batch still running with AllowFailures, got %+v", s1)
		}

		s2, err := batch.RecordFailure(t.Context(), err2)
		if err != nil {
			t.Fatalf("RecordFailure 2 failed: %v", err)
		}
		if s2.Finished() {
			t.Fatalf("expected batch still waiting for 3rd job, got %+v", s2)
		}

		s3, err := batch.RecordSuccess(t.Context())
		if err != nil {
			t.Fatalf("RecordSuccess failed: %v", err)
		}
		if !s3.Finished() || s3.Processed != 1 || s3.Failed != 2 || !s3.HasFailures() {
			t.Fatalf("unexpected finished state: %+v", s3)
		}
		if !slices.Equal(s3.Errors, []string{"falha linha 1", "falha linha 2"}) {
			t.Fatalf("unexpected errors list: %v", s3.Errors)
		}
		if thenCount != 0 {
			t.Fatalf("expected Then not called, got %d", thenCount)
		}
		if catchCount != 1 {
			t.Fatalf("expected Catch called once on first error, got %d", catchCount)
		}
		if !errors.Is(firstErr, err1) {
			t.Fatalf("expected Catch to receive first error %v, got %v", err1, firstErr)
		}
		if finallyCount != 1 {
			t.Fatalf("expected Finally called once, got %d", finallyCount)
		}
	})

	t.Run("fail fast without AllowFailures cancels on first failure", func(t *testing.T) {
		q := queue.NewMemoryQueue()
		var catchCount, finallyCount int

		batch, err := jobs.NewBatch("fechamento", invoiceJob{Number: 1}, invoiceJob{Number: 2}).
			WithQueue(q).
			Catch(func(jobs.BatchState, error) { catchCount++ }).
			Finally(func(jobs.BatchState) { finallyCount++ }).
			Dispatch(t.Context())
		if err != nil {
			t.Fatalf("Dispatch failed: %v", err)
		}

		state, err := batch.RecordFailure(t.Context(), errors.New("erro crítico"))
		if err != nil {
			t.Fatalf("RecordFailure failed: %v", err)
		}
		if !state.Cancelled || !state.Finished() {
			t.Fatalf("expected cancelled and finished state, got %+v", state)
		}

		// Subsequent completions are ignored once finished.
		after, err := batch.RecordSuccess(t.Context())
		if err != nil {
			t.Fatalf("RecordSuccess after cancel failed: %v", err)
		}
		if after.Processed != 0 {
			t.Fatalf("expected Processed to remain 0 after cancel, got %d", after.Processed)
		}
		if catchCount != 1 || finallyCount != 1 {
			t.Fatalf("expected catch=1 finally=1, got catch=%d finally=%d", catchCount, finallyCount)
		}
	})
}

func TestBatchCancelAndEmptyBatch(t *testing.T) {
	q := queue.NewMemoryQueue()

	var thenCount, finallyCount int
	batch, err := jobs.NewBatch("relatorio", invoiceJob{Number: 1}, invoiceJob{Number: 2}).
		WithQueue(q).
		Then(func(jobs.BatchState) { thenCount++ }).
		Finally(func(jobs.BatchState) { finallyCount++ }).
		Dispatch(t.Context())
	if err != nil {
		t.Fatalf("Dispatch failed: %v", err)
	}

	cancelled, err := batch.Cancel(t.Context())
	if err != nil {
		t.Fatalf("Cancel failed: %v", err)
	}
	if !cancelled.Cancelled || !cancelled.Finished() {
		t.Fatalf("expected cancelled & finished, got %+v", cancelled)
	}

	// Second Cancel is idempotent and must not fire Finally again.
	if _, err := batch.Cancel(t.Context()); err != nil {
		t.Fatalf("second Cancel failed: %v", err)
	}
	if thenCount != 0 || finallyCount != 1 {
		t.Fatalf("expected then=0 finally=1, got then=%d finally=%d", thenCount, finallyCount)
	}

	// Empty batch finishes immediately and triggers Then + Finally.
	var emptyThen, emptyFinally int
	emptyBatch, err := jobs.NewBatch("vazio").
		WithQueue(q).
		Then(func(jobs.BatchState) { emptyThen++ }).
		Finally(func(jobs.BatchState) { emptyFinally++ }).
		Dispatch(t.Context())
	if err != nil {
		t.Fatalf("empty Dispatch failed: %v", err)
	}
	st, err := emptyBatch.State(t.Context())
	if err != nil || !st.Finished() || emptyThen != 1 || emptyFinally != 1 {
		t.Fatalf("unexpected empty batch result: state=%+v err=%v then=%d finally=%d", st, err, emptyThen, emptyFinally)
	}

	// Unknown batch ID returns ErrBatchNotFound.
	store := jobs.NewMemoryBatchStore()
	if _, err := store.Get(t.Context(), "missing"); !errors.Is(err, jobs.ErrBatchNotFound) {
		t.Fatalf("expected ErrBatchNotFound, got %v", err)
	}
	if err := store.Update(t.Context(), jobs.BatchState{ID: "missing"}); !errors.Is(err, jobs.ErrBatchNotFound) {
		t.Fatalf("expected ErrBatchNotFound on Update, got %v", err)
	}
}

func TestBatchConcurrencyRace(t *testing.T) {
	const total = 50

	q := queue.NewMemoryQueue()
	d := jobs.NewDispatcher(q)

	jobList := make([]jobs.Job, total)
	for i := range total {
		jobList[i] = invoiceJob{Number: i, Fail: i%10 == 0}
	}

	var (
		catchCount   atomic.Int32
		finallyCount atomic.Int32
		done         = make(chan jobs.BatchState, 1)
	)

	batch, err := d.NewBatch("lote-concorrente", jobList...).
		AllowFailures().
		MaxAttempts(1).
		Catch(func(jobs.BatchState, error) { catchCount.Add(1) }).
		Finally(func(s jobs.BatchState) {
			finallyCount.Add(1)
			done <- s
		}).
		Dispatch(t.Context())
	if err != nil {
		t.Fatalf("Dispatch failed: %v", err)
	}

	pool := queue.NewWorkerPool(
		q,
		queue.WithConcurrency(8),
		queue.WithPollInterval(2*time.Millisecond),
		queue.WithBaseBackoff(5*time.Millisecond),
		queue.WithOnComplete(func(j queue.Job) {
			batch.OnJobComplete(t.Context(), j)
		}),
		queue.WithOnError(func(j queue.Job, err error) {
			batch.OnJobError(t.Context(), j, err)
		}),
	)

	if err := jobs.Register(pool, "invoice.process", func(_ context.Context, inv invoiceJob) error {
		if inv.Fail {
			return fmt.Errorf("erro na fatura %d", inv.Number)
		}
		return nil
	}); err != nil {
		t.Fatalf("Register failed: %v", err)
	}

	runCtx, cancel := context.WithCancel(t.Context())
	poolDone := make(chan error, 1)
	go func() { poolDone <- pool.Run(runCtx) }()

	// Concurrent readers inspecting batch state while workers run.
	var readerWG sync.WaitGroup
	for range 4 {
		readerWG.Add(1)
		go func() {
			defer readerWG.Done()
			for range 25 {
				_, _ = batch.State(t.Context())
			}
		}()
	}

	var finalState jobs.BatchState
	select {
	case finalState = <-done:
	case <-time.After(5 * time.Second):
		cancel()
		t.Fatal("timed out waiting for concurrent batch to finish")
	}

	readerWG.Wait()
	cancel()
	if err := <-poolDone; err != nil {
		t.Fatalf("WorkerPool.Run failed: %v", err)
	}

	if finalState.Processed != 45 || finalState.Failed != 5 || finalState.Pending() != 0 {
		t.Fatalf("expected processed=45 failed=5 pending=0, got %+v", finalState)
	}
	if len(finalState.Errors) != 5 {
		t.Fatalf("expected 5 recorded errors, got %d", len(finalState.Errors))
	}
	if catchCount.Load() != 1 {
		t.Fatalf("expected Catch called exactly once, got %d", catchCount.Load())
	}
	if finallyCount.Load() != 1 {
		t.Fatalf("expected Finally called exactly once, got %d", finallyCount.Load())
	}
}
