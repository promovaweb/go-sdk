package workflow_test

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/promovaweb/go-sdk/infra/workflow"
)

func TestExecuteSequentialSuccess(t *testing.T) {
	store := workflow.NewMemoryStateStore()
	engine := workflow.NewEngine(
		workflow.WithStore(store),
		workflow.WithIDGenerator(func() string { return "exec-001" }),
	)

	def := workflow.New("order-checkout").
		Step(workflow.Step{
			Name: "validate",
			Run: func(ctx context.Context, state *workflow.State) error {
				orderID, ok := state.Get("order_id")
				if !ok || orderID != "ord_42" {
					return errors.New("missing order_id")
				}
				state.Set("validated", true)
				return nil
			},
		}).
		Step(workflow.Step{
			Name: "charge",
			Run: func(ctx context.Context, state *workflow.State) error {
				state.Set("payment_id", "pay_99")
				return nil
			},
		}).
		Step(workflow.Step{
			Name: "ship",
			Run: func(ctx context.Context, state *workflow.State) error {
				if v, ok := state.Get("payment_id"); !ok || v != "pay_99" {
					return errors.New("missing payment_id")
				}
				state.Set("shipped", true)
				return nil
			},
		})

	ctx := workflow.WithTenantID(context.Background(), "acme")
	report, err := engine.Execute(ctx, def, map[string]any{"order_id": "ord_42"})
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if report.ID != "exec-001" {
		t.Fatalf("expected ID exec-001, got %q", report.ID)
	}
	if report.WorkflowName != "order-checkout" {
		t.Fatalf("expected workflow name order-checkout, got %q", report.WorkflowName)
	}
	if report.TenantID != "acme" {
		t.Fatalf("expected tenant acme, got %q", report.TenantID)
	}
	if report.Status != workflow.StatusCompleted {
		t.Fatalf("expected status %q, got %q", workflow.StatusCompleted, report.Status)
	}
	if len(report.Steps) != 3 {
		t.Fatalf("expected 3 steps, got %d", len(report.Steps))
	}
	for i, s := range report.Steps {
		if s.Status != workflow.StatusCompleted {
			t.Fatalf("step %d (%s) expected status completed, got %q", i, s.Name, s.Status)
		}
		if s.StartedAt.IsZero() || s.FinishedAt.IsZero() {
			t.Fatalf("step %d (%s) missing timestamps", i, s.Name)
		}
	}

	stored, err := store.Get(context.Background(), "exec-001")
	if err != nil {
		t.Fatalf("expected report in store, got %v", err)
	}
	if stored.Status != workflow.StatusCompleted || len(stored.Steps) != 3 {
		t.Fatalf("unexpected stored report: %+v", stored)
	}
}

func TestExecuteSequentialSagaRollbackReverseOrder(t *testing.T) {
	store := workflow.NewMemoryStateStore()
	engine := workflow.NewEngine(
		workflow.WithStore(store),
		workflow.WithIDGenerator(func() string { return "exec-saga" }),
	)

	var compensated []string
	step3Err := errors.New("inventory unavailable")

	def := workflow.New("booking-saga").
		Step(workflow.Step{
			Name: "reserve-seat",
			Run: func(ctx context.Context, state *workflow.State) error {
				state.Set("seat", "12A")
				return nil
			},
			Compensate: func(ctx context.Context, state *workflow.State) error {
				compensated = append(compensated, "reserve-seat")
				state.Delete("seat")
				return nil
			},
		}).
		Step(workflow.Step{
			Name: "charge-card",
			Run: func(ctx context.Context, state *workflow.State) error {
				state.Set("charge", "chg_1")
				return nil
			},
			Compensate: func(ctx context.Context, state *workflow.State) error {
				compensated = append(compensated, "charge-card")
				return nil
			},
		}).
		Step(workflow.Step{
			Name: "issue-ticket",
			Run: func(ctx context.Context, state *workflow.State) error {
				return step3Err
			},
			Compensate: func(ctx context.Context, state *workflow.State) error {
				compensated = append(compensated, "issue-ticket")
				return nil
			},
		})

	report, err := engine.Execute(context.Background(), def, nil)
	if !errors.Is(err, step3Err) {
		t.Fatalf("expected error %v, got %v", step3Err, err)
	}

	wantOrder := []string{"charge-card", "reserve-seat"}
	if !slices.Equal(compensated, wantOrder) {
		t.Fatalf("expected compensation order %v, got %v", wantOrder, compensated)
	}

	if report.Status != workflow.StatusCompensated {
		t.Fatalf("expected status %q, got %q", workflow.StatusCompensated, report.Status)
	}
	if len(report.Steps) != 3 {
		t.Fatalf("expected 3 step reports, got %d", len(report.Steps))
	}
	if report.Steps[0].Status != workflow.StatusCompensated {
		t.Fatalf("step 0 expected compensated, got %q", report.Steps[0].Status)
	}
	if report.Steps[1].Status != workflow.StatusCompensated {
		t.Fatalf("step 1 expected compensated, got %q", report.Steps[1].Status)
	}
	if report.Steps[2].Status != workflow.StatusFailed {
		t.Fatalf("step 2 expected failed, got %q", report.Steps[2].Status)
	}

	stored, err := store.Get(context.Background(), "exec-saga")
	if err != nil {
		t.Fatalf("expected stored report, got %v", err)
	}
	if stored.Status != workflow.StatusCompensated {
		t.Fatalf("expected stored status compensated, got %q", stored.Status)
	}
}

func TestExecuteCompensationFailureContinuesRollback(t *testing.T) {
	engine := workflow.NewEngine()
	runErr := errors.New("step 3 failed")
	compErr := errors.New("refund gateway down")
	var step1Compensated bool

	def := workflow.New("partial-comp-fail").
		Step(workflow.Step{
			Name: "step-1",
			Run:  func(ctx context.Context, state *workflow.State) error { return nil },
			Compensate: func(ctx context.Context, state *workflow.State) error {
				step1Compensated = true
				return nil
			},
		}).
		Step(workflow.Step{
			Name: "step-2",
			Run:  func(ctx context.Context, state *workflow.State) error { return nil },
			Compensate: func(ctx context.Context, state *workflow.State) error {
				return compErr
			},
		}).
		Step(workflow.Step{
			Name: "step-3",
			Run:  func(ctx context.Context, state *workflow.State) error { return runErr },
		})

	report, err := engine.Execute(context.Background(), def, nil)
	if !errors.Is(err, runErr) || !errors.Is(err, compErr) {
		t.Fatalf("expected joined runErr and compErr, got %v", err)
	}
	if !step1Compensated {
		t.Fatal("expected step-1 compensation to run even after step-2 compensation failed")
	}
	if report.Status != workflow.StatusCompensateFailed {
		t.Fatalf("expected status %q, got %q", workflow.StatusCompensateFailed, report.Status)
	}
	if report.Steps[0].Status != workflow.StatusCompensated {
		t.Fatalf("expected step-1 status compensated, got %q", report.Steps[0].Status)
	}
	if report.Steps[1].Status != workflow.StatusCompensateFailed {
		t.Fatalf("expected step-2 status compensate_failed, got %q", report.Steps[1].Status)
	}
	if report.Steps[1].CompensationError == "" {
		t.Fatal("expected CompensationError to be populated on step-2")
	}
}

func TestExecuteParallelSuccess(t *testing.T) {
	engine := workflow.NewEngine()
	var running atomic.Int32
	var maxConcurrent atomic.Int32

	barrier := make(chan struct{})
	var arrived atomic.Int32

	makeParallelStep := func(name string) workflow.Step {
		return workflow.Step{
			Name: name,
			Run: func(ctx context.Context, state *workflow.State) error {
				cur := running.Add(1)
				for {
					prev := maxConcurrent.Load()
					if cur <= prev || maxConcurrent.CompareAndSwap(prev, cur) {
						break
					}
				}
				if arrived.Add(1) == 3 {
					close(barrier)
				}
				select {
				case <-barrier:
				case <-ctx.Done():
					running.Add(-1)
					return ctx.Err()
				}
				state.Set(name, "ok")
				running.Add(-1)
				return nil
			},
		}
	}

	def := workflow.New("parallel-ok").
		Parallel("fanout",
			makeParallelStep("branch-a"),
			makeParallelStep("branch-b"),
			makeParallelStep("branch-c"),
		).
		Step(workflow.Step{
			Name: "aggregate",
			Run: func(ctx context.Context, state *workflow.State) error {
				snap := state.Snapshot()
				if len(snap) != 3 {
					return fmt.Errorf("expected 3 keys in state, got %d", len(snap))
				}
				return nil
			},
		})

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	report, err := engine.Execute(ctx, def, nil)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if report.Status != workflow.StatusCompleted {
		t.Fatalf("expected completed, got %q", report.Status)
	}
	if maxConcurrent.Load() < 2 {
		t.Fatalf("expected parallel execution, max concurrent was %d", maxConcurrent.Load())
	}
	if len(report.Steps) != 4 {
		t.Fatalf("expected 4 step reports, got %d", len(report.Steps))
	}
}

func TestExecuteParallelPartialFailureRollback(t *testing.T) {
	engine := workflow.NewEngine()

	var (
		mu          sync.Mutex
		compensated []string
		siblingSeen atomic.Bool
	)
	recordComp := func(name string) {
		mu.Lock()
		defer mu.Unlock()
		compensated = append(compensated, name)
	}

	fastDone := make(chan struct{})
	boom := errors.New("branch-fail boom")

	def := workflow.New("parallel-rollback").
		Step(workflow.Step{
			Name: "prepare",
			Run:  func(ctx context.Context, state *workflow.State) error { return nil },
			Compensate: func(ctx context.Context, state *workflow.State) error {
				recordComp("prepare")
				return nil
			},
		}).
		Parallel("fanout",
			workflow.Step{
				Name: "branch-fast-ok",
				Run: func(ctx context.Context, state *workflow.State) error {
					close(fastDone)
					return nil
				},
				Compensate: func(ctx context.Context, state *workflow.State) error {
					recordComp("branch-fast-ok")
					return nil
				},
			},
			workflow.Step{
				Name: "branch-fail",
				Run: func(ctx context.Context, state *workflow.State) error {
					<-fastDone
					return boom
				},
			},
			workflow.Step{
				Name: "branch-slow-canceled",
				Run: func(ctx context.Context, state *workflow.State) error {
					<-ctx.Done()
					siblingSeen.Store(true)
					return ctx.Err()
				},
				Compensate: func(ctx context.Context, state *workflow.State) error {
					recordComp("branch-slow-canceled")
					return nil
				},
			},
		)

	report, err := engine.Execute(context.Background(), def, nil)
	if !errors.Is(err, boom) {
		t.Fatalf("expected error containing boom, got %v", err)
	}
	if !siblingSeen.Load() {
		t.Fatal("expected sibling branch to observe context cancellation")
	}
	if report.Status != workflow.StatusCompensated {
		t.Fatalf("expected status compensated, got %q", report.Status)
	}

	wantOrder := []string{"branch-fast-ok", "prepare"}
	if !slices.Equal(compensated, wantOrder) {
		t.Fatalf("expected compensation order %v, got %v", wantOrder, compensated)
	}
}

func TestExecuteStepTimeoutTriggersCompensation(t *testing.T) {
	engine := workflow.NewEngine()
	var step1Compensated bool

	def := workflow.New("timeout-saga").
		Step(workflow.Step{
			Name: "setup",
			Run:  func(ctx context.Context, state *workflow.State) error { return nil },
			Compensate: func(ctx context.Context, state *workflow.State) error {
				step1Compensated = true
				return nil
			},
		}).
		Step(workflow.Step{
			Name:    "slow-step",
			Timeout: 25 * time.Millisecond,
			Run: func(ctx context.Context, state *workflow.State) error {
				<-ctx.Done()
				return ctx.Err()
			},
		})

	report, err := engine.Execute(context.Background(), def, nil)
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("expected DeadlineExceeded, got %v", err)
	}
	if !step1Compensated {
		t.Fatal("expected setup step to be compensated after timeout")
	}
	if report.Status != workflow.StatusCompensated {
		t.Fatalf("expected status compensated, got %q", report.Status)
	}
	if report.Steps[1].Status != workflow.StatusFailed {
		t.Fatalf("expected slow-step failed, got %q", report.Steps[1].Status)
	}
}

func TestExecuteContextCancellationStillCompensates(t *testing.T) {
	store := workflow.NewMemoryStateStore()
	engine := workflow.NewEngine(
		workflow.WithStore(store),
		workflow.WithIDGenerator(func() string { return "exec-cancel" }),
	)

	ctx, cancel := context.WithCancel(context.Background())
	var compensated bool

	def := workflow.New("cancel-saga").
		Step(workflow.Step{
			Name: "step-1",
			Run: func(ctx context.Context, state *workflow.State) error {
				cancel()
				return nil
			},
			Compensate: func(ctx context.Context, state *workflow.State) error {
				if ctx.Err() != nil {
					return fmt.Errorf("compensation context should not be canceled: %w", ctx.Err())
				}
				compensated = true
				return nil
			},
		}).
		Step(workflow.Step{
			Name: "step-2",
			Run: func(ctx context.Context, state *workflow.State) error {
				t.Error("step-2 should not run after context cancellation")
				return nil
			},
		})

	report, err := engine.Execute(ctx, def, nil)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context.Canceled, got %v", err)
	}
	if !compensated {
		t.Fatal("expected step-1 to be compensated even though parent ctx was canceled")
	}
	if report.Status != workflow.StatusCompensated {
		t.Fatalf("expected status compensated, got %q", report.Status)
	}

	stored, getErr := store.Get(context.Background(), "exec-cancel")
	if getErr != nil {
		t.Fatalf("expected report saved to store after cancel, got %v", getErr)
	}
	if stored.Status != workflow.StatusCompensated {
		t.Fatalf("expected stored status compensated, got %q", stored.Status)
	}
}

func TestStateOperationsAndDefensiveCopy(t *testing.T) {
	initial := map[string]any{"a": 1}
	st := workflow.NewState(initial)
	initial["a"] = 999

	v, ok := st.Get("a")
	if !ok || v != 1 {
		t.Fatalf("expected isolated initial value 1, got %v (ok=%v)", v, ok)
	}

	st.Set("b", "hello")
	snap := st.Snapshot()
	snap["b"] = "mutated"

	v2, ok := st.Get("b")
	if !ok || v2 != "hello" {
		t.Fatalf("expected snapshot mutation to be isolated, got %v", v2)
	}

	st.Delete("a")
	if _, exists := st.Get("a"); exists {
		t.Fatal("expected key 'a' to be deleted")
	}
}

func TestMemoryStateStoreNotFoundAndDefensiveCopy(t *testing.T) {
	store := workflow.NewMemoryStateStore()
	if _, err := store.Get(context.Background(), "missing"); !errors.Is(err, workflow.ErrNotFound) {
		t.Fatalf("expected ErrNotFound, got %v", err)
	}

	rep := workflow.ExecutionReport{
		ID:           "r1",
		WorkflowName: "wf",
		Status:       workflow.StatusCompleted,
		Steps:        []workflow.StepReport{{Name: "s1", Status: workflow.StatusCompleted}},
	}
	if err := store.Save(context.Background(), rep); err != nil {
		t.Fatalf("save failed: %v", err)
	}
	rep.Steps[0].Name = "mutated"

	got, err := store.Get(context.Background(), "r1")
	if err != nil {
		t.Fatalf("get failed: %v", err)
	}
	if got.Steps[0].Name != "s1" {
		t.Fatalf("expected defensive copy in store, got %q", got.Steps[0].Name)
	}
}

func TestValidationErrors(t *testing.T) {
	engine := workflow.NewEngine()

	if _, err := engine.Execute(context.Background(), nil, nil); !errors.Is(err, workflow.ErrNilDefinition) {
		t.Fatalf("expected ErrNilDefinition, got %v", err)
	}
	if _, err := engine.Execute(context.Background(), workflow.New("empty"), nil); !errors.Is(err, workflow.ErrEmptyWorkflow) {
		t.Fatalf("expected ErrEmptyWorkflow, got %v", err)
	}
	badStep := workflow.New("bad").Step(workflow.Step{Name: "no-fn"})
	if _, err := engine.Execute(context.Background(), badStep, nil); !errors.Is(err, workflow.ErrInvalidStep) {
		t.Fatalf("expected ErrInvalidStep, got %v", err)
	}
	emptyParallel := workflow.New("empty-par").Parallel("p")
	if _, err := engine.Execute(context.Background(), emptyParallel, nil); !errors.Is(err, workflow.ErrInvalidStep) {
		t.Fatalf("expected ErrInvalidStep for empty parallel stage, got %v", err)
	}
}

func TestConcurrentExecutionsRaceSafety(t *testing.T) {
	store := workflow.NewMemoryStateStore()
	engine := workflow.NewEngine(workflow.WithStore(store))

	def := workflow.New("concurrent-wf").
		Step(workflow.Step{
			Name: "init",
			Run: func(ctx context.Context, state *workflow.State) error {
				state.Set("started", true)
				return nil
			},
		}).
		Parallel("work",
			workflow.Step{
				Name: "w1",
				Run: func(ctx context.Context, state *workflow.State) error {
					state.Set("w1", 1)
					_ = state.Snapshot()
					return nil
				},
			},
			workflow.Step{
				Name: "w2",
				Run: func(ctx context.Context, state *workflow.State) error {
					state.Set("w2", 2)
					_, _ = state.Get("started")
					return nil
				},
			},
		)

	const workers = 20
	var wg sync.WaitGroup
	errs := make(chan error, workers)

	for i := range workers {
		wg.Add(1)
		go func(n int) {
			defer wg.Done()
			ctx := workflow.WithTenantID(context.Background(), fmt.Sprintf("tenant-%d", n))
			rep, err := engine.Execute(ctx, def, map[string]any{"worker": n})
			if err != nil {
				errs <- err
				return
			}
			if _, err := store.Get(context.Background(), rep.ID); err != nil {
				errs <- err
			}
		}(i)
	}

	wg.Wait()
	close(errs)

	for err := range errs {
		t.Fatalf("concurrent execution failed: %v", err)
	}
}
