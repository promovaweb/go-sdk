package supervisor_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/promovaweb/go-sdk/runtime/supervisor"
)

func TestRegisterValidation(t *testing.T) {
	sup := supervisor.New()

	if err := sup.Register("", func(ctx context.Context) error { return nil }); !errors.Is(err, supervisor.ErrInvalidServiceName) {
		t.Fatalf("expected ErrInvalidServiceName for empty name, got %v", err)
	}
	if err := sup.Register("   ", func(ctx context.Context) error { return nil }); !errors.Is(err, supervisor.ErrInvalidServiceName) {
		t.Fatalf("expected ErrInvalidServiceName for whitespace name, got %v", err)
	}
	if err := sup.Register("http", nil); !errors.Is(err, supervisor.ErrNilServiceFunc) {
		t.Fatalf("expected ErrNilServiceFunc, got %v", err)
	}
	if err := sup.Register("http", func(ctx context.Context) error { return nil }); err != nil {
		t.Fatalf("unexpected error registering valid service: %v", err)
	}
	if err := sup.Register(" http ", func(ctx context.Context) error { return nil }); !errors.Is(err, supervisor.ErrDuplicateService) {
		t.Fatalf("expected ErrDuplicateService, got %v", err)
	}
}

func TestRunEmptySupervisor(t *testing.T) {
	sup := supervisor.New()
	if err := sup.Run(context.Background()); err != nil {
		t.Fatalf("expected nil on empty supervisor Run, got %v", err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := sup.Run(ctx); !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context.Canceled, got %v", err)
	}
}

func TestRestartOnFailureWithBackoff(t *testing.T) {
	var attempts atomic.Int32
	var stateEvents []supervisor.ServiceHealth
	var mu sync.Mutex

	sup := supervisor.New()
	err := sup.Register(
		"queue-worker",
		func(ctx context.Context) error {
			n := attempts.Add(1)
			if n < 3 {
				return fmt.Errorf("temporary broker disconnect #%d", n)
			}
			// 3rd attempt succeeds and exits cleanly; RestartOnFailure must NOT restart on nil error.
			return nil
		},
		supervisor.WithRestartPolicy(supervisor.RestartOnFailure),
		supervisor.WithBackoff(10*time.Millisecond, 30*time.Millisecond),
		supervisor.WithOnStateChange(func(sh supervisor.ServiceHealth) {
			mu.Lock()
			stateEvents = append(stateEvents, sh)
			mu.Unlock()
		}),
	)
	if err != nil {
		t.Fatalf("register failed: %v", err)
	}

	start := time.Now()
	if err := sup.Run(context.Background()); err != nil {
		t.Fatalf("expected nil error after recovery and clean exit, got %v", err)
	}
	elapsed := time.Since(start)

	if got := attempts.Load(); got != 3 {
		t.Fatalf("expected 3 execution attempts, got %d", got)
	}
	if elapsed < 20*time.Millisecond {
		t.Fatalf("expected backoff delay of at least 20ms across 2 restarts, elapsed=%s", elapsed)
	}

	snap := sup.HealthSnapshot()
	if len(snap) != 1 {
		t.Fatalf("expected 1 service in snapshot, got %d", len(snap))
	}
	if snap[0].State != supervisor.StateStopped {
		t.Fatalf("expected terminal state %q, got %q", supervisor.StateStopped, snap[0].State)
	}
	if snap[0].Restarts != 2 {
		t.Fatalf("expected 2 restarts, got %d", snap[0].Restarts)
	}

	mu.Lock()
	defer mu.Unlock()
	if len(stateEvents) < 5 {
		t.Fatalf("expected at least 5 state transitions (running->restarting->running->restarting->running->stopped), got %d", len(stateEvents))
	}
}

func TestRestartAlwaysAndRestartNever(t *testing.T) {
	t.Run("RestartAlways restarts even on nil return until context cancel", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()

		var runs atomic.Int32
		sup := supervisor.New()
		err := sup.Register(
			"heartbeat-loop",
			func(svcCtx context.Context) error {
				if runs.Add(1) >= 3 {
					cancel()
					<-svcCtx.Done()
					return svcCtx.Err()
				}
				return nil
			},
			supervisor.WithRestartPolicy(supervisor.RestartAlways),
			supervisor.WithBackoff(5*time.Millisecond, 10*time.Millisecond),
		)
		if err != nil {
			t.Fatalf("register failed: %v", err)
		}

		if err := sup.Run(ctx); err != nil {
			t.Fatalf("expected clean stop on cancel, got %v", err)
		}
		if got := runs.Load(); got < 3 {
			t.Fatalf("expected at least 3 runs under RestartAlways, got %d", got)
		}
	})

	t.Run("RestartNever stops after single failure", func(t *testing.T) {
		var runs atomic.Int32
		boom := errors.New("fatal migration failure")

		sup := supervisor.New()
		err := sup.Register(
			"one-shot",
			func(ctx context.Context) error {
				runs.Add(1)
				return boom
			},
			supervisor.WithRestartPolicy(supervisor.RestartNever),
		)
		if err != nil {
			t.Fatalf("register failed: %v", err)
		}

		runErr := sup.Run(context.Background())
		if !errors.Is(runErr, boom) {
			t.Fatalf("expected error wrapping %v, got %v", boom, runErr)
		}
		if got := runs.Load(); got != 1 {
			t.Fatalf("expected 1 run under RestartNever, got %d", got)
		}
		snap := sup.HealthSnapshot()
		if snap[0].State != supervisor.StateFailed || snap[0].Restarts != 0 {
			t.Fatalf("unexpected snapshot: %+v", snap[0])
		}
	})
}

func TestPanicRecoveryWithoutCrashingProcess(t *testing.T) {
	var attempts atomic.Int32
	sup := supervisor.New()

	err := sup.Register(
		"panicking-worker",
		func(ctx context.Context) error {
			n := attempts.Add(1)
			if n == 1 {
				panic("unexpected nil pointer dereference in worker")
			}
			return nil
		},
		supervisor.WithRestartPolicy(supervisor.RestartOnFailure),
		supervisor.WithBackoff(5*time.Millisecond, 10*time.Millisecond),
	)
	if err != nil {
		t.Fatalf("register failed: %v", err)
	}

	if err := sup.Run(context.Background()); err != nil {
		t.Fatalf("expected recovery from panic on 2nd run, got %v", err)
	}

	snap := sup.HealthSnapshot()
	if snap[0].Restarts != 1 {
		t.Fatalf("expected 1 restart after panic, got %d", snap[0].Restarts)
	}
	if !strings.Contains(snap[0].LastError, "panicked: unexpected nil pointer dereference in worker") {
		t.Fatalf("expected panic message preserved in LastError, got %q", snap[0].LastError)
	}

	// Verify PanicError unwrapping when RestartNever fails immediately on panic.
	sup2 := supervisor.New()
	_ = sup2.Register(
		"fatal-panic",
		func(ctx context.Context) error {
			panic("boom-123")
		},
		supervisor.WithRestartPolicy(supervisor.RestartNever),
	)
	err2 := sup2.Run(context.Background())
	var panicErr *supervisor.PanicError
	if !errors.As(err2, &panicErr) {
		t.Fatalf("expected errors.As(*PanicError), got %T: %v", err2, err2)
	}
	if panicErr.Service != "fatal-panic" || fmt.Sprint(panicErr.Value) != "boom-123" || len(panicErr.Stack) == 0 {
		t.Fatalf("unexpected PanicError fields: %+v", panicErr)
	}
}

func TestCircuitBreakerTripsOnExcessiveRestarts(t *testing.T) {
	var nowMu sync.Mutex
	fakeNow := time.Date(2026, 5, 1, 12, 0, 0, 0, time.UTC)
	clock := func() time.Time {
		nowMu.Lock()
		defer nowMu.Unlock()
		return fakeNow
	}
	advanceClock := func(d time.Duration) {
		nowMu.Lock()
		fakeNow = fakeNow.Add(d)
		nowMu.Unlock()
	}

	var calls atomic.Int32
	sup := supervisor.New(supervisor.WithClock(clock))
	err := sup.Register(
		"flapping-bridge",
		func(ctx context.Context) error {
			calls.Add(1)
			advanceClock(1 * time.Second)
			return errors.New("upstream connection refused")
		},
		supervisor.WithRestartPolicy(supervisor.RestartOnFailure),
		supervisor.WithBackoff(2*time.Millisecond, 4*time.Millisecond),
		supervisor.WithCircuitBreaker(3, 30*time.Second),
	)
	if err != nil {
		t.Fatalf("register failed: %v", err)
	}

	runErr := sup.Run(context.Background())
	if !errors.Is(runErr, supervisor.ErrCircuitOpen) {
		t.Fatalf("expected ErrCircuitOpen, got %v", runErr)
	}

	// Initial run + 3 restarts = 4 total calls; 4th failure exceeds maxRestarts=3 within 30s window.
	if got := calls.Load(); got != 4 {
		t.Fatalf("expected 4 calls (1 initial + 3 restarts before circuit opened), got %d", got)
	}

	snap := sup.HealthSnapshot()
	if snap[0].State != supervisor.StateFailed {
		t.Fatalf("expected StateFailed, got %s", snap[0].State)
	}
	if snap[0].Restarts != 3 {
		t.Fatalf("expected 3 restarts recorded, got %d", snap[0].Restarts)
	}
	if !strings.Contains(snap[0].LastError, supervisor.ErrCircuitOpen.Error()) {
		t.Fatalf("expected LastError to contain ErrCircuitOpen, got %q", snap[0].LastError)
	}
}

func TestGracefulShutdownReverseOrder(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	names := []string{"1-database", "2-eventbus", "3-workers", "4-http-server"}
	readyWg := sync.WaitGroup{}
	readyWg.Add(len(names))

	var stopMu sync.Mutex
	var stopOrder []string

	sup := supervisor.New(supervisor.WithShutdownTimeout(3 * time.Second))

	for _, name := range names {
		svcName := name
		err := sup.Register(svcName, func(svcCtx context.Context) error {
			readyWg.Done()
			<-svcCtx.Done()
			// Small sleep ensures if services were cancelled concurrently instead of sequentially
			// in reverse order, their append timestamps/order would interleave or race.
			time.Sleep(15 * time.Millisecond)
			stopMu.Lock()
			stopOrder = append(stopOrder, svcName)
			stopMu.Unlock()
			return nil
		})
		if err != nil {
			t.Fatalf("register %s: %v", svcName, err)
		}
	}

	runDone := make(chan error, 1)
	go func() {
		runDone <- sup.Run(ctx)
	}()

	readyWg.Wait()

	// Verify HealthSnapshot order & running state while active.
	snap := sup.HealthSnapshot()
	if len(snap) != len(names) {
		t.Fatalf("expected %d services in snapshot, got %d", len(names), len(snap))
	}
	for i, want := range names {
		if snap[i].Name != want {
			t.Fatalf("snapshot[%d].Name = %q, want %q", i, snap[i].Name, want)
		}
		if snap[i].State != supervisor.StateRunning {
			t.Fatalf("snapshot[%d].State = %q, want running", i, snap[i].State)
		}
	}

	// Verify Register and Run reject concurrent calls while already running.
	if err := sup.Register("late", func(ctx context.Context) error { return nil }); !errors.Is(err, supervisor.ErrAlreadyRunning) {
		t.Fatalf("expected ErrAlreadyRunning on late Register, got %v", err)
	}
	if err := sup.Run(context.Background()); !errors.Is(err, supervisor.ErrAlreadyRunning) {
		t.Fatalf("expected ErrAlreadyRunning on concurrent Run, got %v", err)
	}

	cancel()

	if err := <-runDone; err != nil {
		t.Fatalf("expected nil shutdown error, got %v", err)
	}

	expectedStop := []string{"4-http-server", "3-workers", "2-eventbus", "1-database"}
	stopMu.Lock()
	defer stopMu.Unlock()
	if len(stopOrder) != len(expectedStop) {
		t.Fatalf("stopOrder = %v, want %v", stopOrder, expectedStop)
	}
	for i, want := range expectedStop {
		if stopOrder[i] != want {
			t.Fatalf("stopOrder[%d] = %q, want %q (full=%v)", i, stopOrder[i], want, stopOrder)
		}
	}
}

func TestGracefulShutdownTimeout(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	started := make(chan struct{})
	unblockStuck := make(chan struct{})
	defer close(unblockStuck)

	sup := supervisor.New(supervisor.WithShutdownTimeout(40 * time.Millisecond))
	_ = sup.Register("fast-service", func(svcCtx context.Context) error {
		<-svcCtx.Done()
		return nil
	})
	_ = sup.Register("stuck-service", func(svcCtx context.Context) error {
		close(started)
		// Ignore svcCtx.Done() until test finishes to trigger ShutdownTimeout.
		<-unblockStuck
		return nil
	})

	errCh := make(chan error, 1)
	go func() {
		errCh <- sup.Run(ctx)
	}()

	<-started
	cancel()

	err := <-errCh
	if !errors.Is(err, supervisor.ErrShutdownTimeout) {
		t.Fatalf("expected ErrShutdownTimeout, got %v", err)
	}
}

func TestHealthSnapshotUptimeAndConcurrency(t *testing.T) {
	var nowMu sync.Mutex
	baseTime := time.Date(2026, 8, 10, 9, 0, 0, 0, time.UTC)
	current := baseTime

	clock := func() time.Time {
		nowMu.Lock()
		defer nowMu.Unlock()
		return current
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	runningCh := make(chan struct{})
	sup := supervisor.New(supervisor.WithClock(clock))
	_ = sup.Register("sse-hub", func(svcCtx context.Context) error {
		close(runningCh)
		<-svcCtx.Done()
		return nil
	})

	done := make(chan error, 1)
	go func() {
		done <- sup.Run(ctx)
	}()

	<-runningCh

	nowMu.Lock()
	current = baseTime.Add(45 * time.Second)
	nowMu.Unlock()

	// Hammer HealthSnapshot concurrently from multiple goroutines under -race.
	var wg sync.WaitGroup
	for i := 0; i < 16; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < 25; j++ {
				snaps := sup.HealthSnapshot()
				if len(snaps) != 1 || snaps[0].Uptime != 45*time.Second {
					t.Errorf("unexpected snapshot uptime: %+v", snaps)
					return
				}
			}
		}()
	}
	wg.Wait()

	cancel()
	if err := <-done; err != nil {
		t.Fatalf("unexpected run error: %v", err)
	}

	finalSnap := sup.HealthSnapshot()
	if finalSnap[0].State != supervisor.StateStopped || finalSnap[0].Uptime != 0 {
		t.Fatalf("expected stopped state with 0 uptime, got %+v", finalSnap[0])
	}
}

func TestFileLockInProcessContentionAndReacquire(t *testing.T) {
	if _, err := supervisor.Acquire("   "); !errors.Is(err, supervisor.ErrInvalidLockPath) {
		t.Fatalf("expected ErrInvalidLockPath, got %v", err)
	}

	lockPath := filepath.Join(t.TempDir(), "state", "app.lock")

	lock1, err := supervisor.Acquire(lockPath)
	if err != nil {
		t.Fatalf("first Acquire failed: %v", err)
	}
	defer func() { _ = lock1.Release() }()

	if lock1.PID() != os.Getpid() {
		t.Fatalf("expected PID %d, got %d", os.Getpid(), lock1.PID())
	}
	if lock1.AcquiredAt().IsZero() {
		t.Fatal("expected non-zero AcquiredAt timestamp")
	}

	// Inspect persisted JSON metadata in lock file.
	raw, err := os.ReadFile(lock1.Path())
	if err != nil {
		t.Fatalf("read lock file: %v", err)
	}
	var meta supervisor.LockMetadata
	if err := json.Unmarshal(raw, &meta); err != nil {
		t.Fatalf("unmarshal lock metadata %q: %v", string(raw), err)
	}
	if meta.PID != os.Getpid() || meta.AcquiredAt.IsZero() {
		t.Fatalf("unexpected lock metadata: %+v", meta)
	}

	// Second acquisition in same process must fail with ErrLockHeld.
	if _, err := supervisor.TryAcquire(lockPath); !errors.Is(err, supervisor.ErrLockHeld) {
		t.Fatalf("expected ErrLockHeld on second TryAcquire, got %v", err)
	}

	// Release (and verify idempotency on double Release).
	if err := lock1.Release(); err != nil {
		t.Fatalf("first Release failed: %v", err)
	}
	if err := lock1.Release(); err != nil {
		t.Fatalf("idempotent second Release failed: %v", err)
	}

	// Re-acquisition after release must succeed.
	lock2, err := supervisor.TryAcquire(lockPath)
	if err != nil {
		t.Fatalf("re-acquisition after Release failed: %v", err)
	}
	if err := lock2.Release(); err != nil {
		t.Fatalf("lock2 Release failed: %v", err)
	}
}

func TestFileLockCrossProcessContention(t *testing.T) {
	if os.Getenv("GO_SUPERVISOR_HELPER_LOCK_PATH") != "" {
		path := os.Getenv("GO_SUPERVISOR_HELPER_LOCK_PATH")
		_, err := supervisor.TryAcquire(path)
		if errors.Is(err, supervisor.ErrLockHeld) {
			os.Exit(42)
		}
		if err != nil {
			fmt.Fprintf(os.Stderr, "unexpected helper error: %v\n", err)
			os.Exit(2)
		}
		os.Exit(0)
	}

	lockPath := filepath.Join(t.TempDir(), "sqlite.db.lock")
	lock, err := supervisor.Acquire(lockPath)
	if err != nil {
		t.Fatalf("parent Acquire failed: %v", err)
	}
	defer func() { _ = lock.Release() }()

	// Spawn real child process attempting to lock the same file.
	cmd := exec.Command(os.Args[0], "-test.run=^TestFileLockCrossProcessContention$")
	cmd.Env = append(os.Environ(), "GO_SUPERVISOR_HELPER_LOCK_PATH="+lockPath)
	out, err := cmd.CombinedOutput()

	var exitErr *exec.ExitError
	if !errors.As(err, &exitErr) || exitErr.ExitCode() != 42 {
		t.Fatalf("expected child process exit code 42 (ErrLockHeld), got err=%v, output=%s", err, string(out))
	}

	// Release in parent and verify child process can now acquire the lock cleanly.
	if err := lock.Release(); err != nil {
		t.Fatalf("parent Release failed: %v", err)
	}

	cmd2 := exec.Command(os.Args[0], "-test.run=^TestFileLockCrossProcessContention$")
	cmd2.Env = append(os.Environ(), "GO_SUPERVISOR_HELPER_LOCK_PATH="+lockPath)
	out2, err2 := cmd2.CombinedOutput()
	if err2 != nil {
		t.Fatalf("expected child process to acquire lock after parent release, got err=%v, output=%s", err2, string(out2))
	}
}
