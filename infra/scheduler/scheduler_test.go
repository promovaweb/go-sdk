package scheduler_test

import (
	"context"
	"encoding/json"
	"errors"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/promovaweb/go-sdk/infra/cache"
	"github.com/promovaweb/go-sdk/infra/queue"
	"github.com/promovaweb/go-sdk/infra/scheduler"
)

func TestParseCronAndMatches(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name      string
		expr      string
		match     time.Time
		noMatch   time.Time
		wantError bool
	}{
		{
			name:    "every minute",
			expr:    scheduler.EveryMinute(),
			match:   time.Date(2027, 1, 1, 10, 15, 0, 0, time.UTC),
			noMatch: time.Time{},
		},
		{
			name:    "step every 15 minutes",
			expr:    "*/15 * * * *",
			match:   time.Date(2027, 1, 1, 10, 30, 0, 0, time.UTC),
			noMatch: time.Date(2027, 1, 1, 10, 31, 0, 0, time.UTC),
		},
		{
			name:    "list and range",
			expr:    "1,15 9-17 * * 1-5",
			match:   time.Date(2027, 1, 4, 9, 15, 0, 0, time.UTC), // Monday
			noMatch: time.Date(2027, 1, 3, 9, 15, 0, 0, time.UTC), // Sunday
		},
		{
			name:    "shortcut hourly",
			expr:    "@hourly",
			match:   time.Date(2027, 1, 1, 14, 0, 0, 0, time.UTC),
			noMatch: time.Date(2027, 1, 1, 14, 1, 0, 0, time.UTC),
		},
		{
			name:    "shortcut daily",
			expr:    "@daily",
			match:   time.Date(2027, 1, 1, 0, 0, 0, 0, time.UTC),
			noMatch: time.Date(2027, 1, 1, 1, 0, 0, 0, time.UTC),
		},
		{
			name:    "shortcut weekly",
			expr:    "@weekly",
			match:   time.Date(2027, 1, 3, 0, 0, 0, 0, time.UTC), // Sunday
			noMatch: time.Date(2027, 1, 4, 0, 0, 0, 0, time.UTC), // Monday
		},
		{
			name:    "shortcut monthly",
			expr:    "@monthly",
			match:   time.Date(2027, 2, 1, 0, 0, 0, 0, time.UTC),
			noMatch: time.Date(2027, 2, 2, 0, 0, 0, 0, time.UTC),
		},
		{
			name:    "helper DailyAt",
			expr:    scheduler.DailyAt(8, 30),
			match:   time.Date(2027, 5, 10, 8, 30, 0, 0, time.UTC),
			noMatch: time.Date(2027, 5, 10, 8, 31, 0, 0, time.UTC),
		},
		{
			name:    "helper WeeklyOn",
			expr:    scheduler.WeeklyOn(time.Wednesday, 18, 45),
			match:   time.Date(2027, 1, 6, 18, 45, 0, 0, time.UTC), // Wednesday
			noMatch: time.Date(2027, 1, 7, 18, 45, 0, 0, time.UTC), // Thursday
		},
		{
			name:    "sunday as 7",
			expr:    "0 12 * * 7",
			match:   time.Date(2027, 1, 3, 12, 0, 0, 0, time.UTC),
			noMatch: time.Date(2027, 1, 4, 12, 0, 0, 0, time.UTC),
		},
		{
			name:    "dom and dow union",
			expr:    "0 9 15 * 1", // 15th OR Monday
			match:   time.Date(2027, 1, 4, 9, 0, 0, 0, time.UTC), // Monday (not 15th)
			noMatch: time.Date(2027, 1, 5, 9, 0, 0, 0, time.UTC), // Tuesday (not 15th)
		},
		{name: "empty", expr: "", wantError: true},
		{name: "too few fields", expr: "* * *", wantError: true},
		{name: "too many fields", expr: "* * * * * *", wantError: true},
		{name: "minute out of range", expr: "60 * * * *", wantError: true},
		{name: "hour out of range", expr: "0 24 * * *", wantError: true},
		{name: "day zero", expr: "0 0 0 * *", wantError: true},
		{name: "month 13", expr: "0 0 1 13 *", wantError: true},
		{name: "weekday 8", expr: "0 0 * * 8", wantError: true},
		{name: "invalid step zero", expr: "*/0 * * * *", wantError: true},
		{name: "inverted range", expr: "10-5 * * * *", wantError: true},
		{name: "unknown shortcut", expr: "@forever", wantError: true},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			sched, err := scheduler.ParseCron(tc.expr)
			if tc.wantError {
				if !errors.Is(err, scheduler.ErrInvalidCron) {
					t.Fatalf("esperava ErrInvalidCron para %q, obteve %v", tc.expr, err)
				}
				return
			}
			if err != nil {
				t.Fatalf("erro inesperado ao parsear %q: %v", tc.expr, err)
			}
			if !sched.Matches(tc.match) {
				t.Fatalf("esperava match para %q em %v", tc.expr, tc.match)
			}
			if !tc.noMatch.IsZero() && sched.Matches(tc.noMatch) {
				t.Fatalf("não esperava match para %q em %v", tc.expr, tc.noMatch)
			}
		})
	}
}

func TestScheduleNext(t *testing.T) {
	t.Parallel()

	s, err := scheduler.ParseCron("15 9 * * 1-5")
	if err != nil {
		t.Fatal(err)
	}

	// Friday 2027-01-01 09:15:00 -> next should be Monday 2027-01-04 09:15:00.
	after := time.Date(2027, 1, 1, 9, 15, 0, 0, time.UTC)
	got := s.Next(after)
	want := time.Date(2027, 1, 4, 9, 15, 0, 0, time.UTC)
	if !got.Equal(want) {
		t.Fatalf("Next(%v) = %v, esperava %v", after, got, want)
	}

	// Leap day schedule: Feb 29.
	leap, err := scheduler.ParseCron("0 0 29 2 *")
	if err != nil {
		t.Fatal(err)
	}
	gotLeap := leap.Next(time.Date(2027, 1, 1, 0, 0, 0, 0, time.UTC))
	wantLeap := time.Date(2028, 2, 29, 0, 0, 0, 0, time.UTC)
	if !gotLeap.Equal(wantLeap) {
		t.Fatalf("Next(leap) = %v, esperava %v", gotLeap, wantLeap)
	}

	// Impossible date: Feb 31 -> zero time.
	impossible, err := scheduler.ParseCron("0 0 31 2 *")
	if err != nil {
		t.Fatal(err)
	}
	if next := impossible.Next(after); !next.IsZero() {
		t.Fatalf("esperava tempo zero para 31 de fevereiro, obteve %v", next)
	}
}

func TestTimezoneSaoPaulo(t *testing.T) {
	t.Parallel()

	loc, err := time.LoadLocation("America/Sao_Paulo")
	if err != nil {
		t.Fatalf("falha ao carregar America/Sao_Paulo: %v", err)
	}

	// 2027-01-01 12:00 UTC == 2027-01-01 09:00 America/Sao_Paulo (UTC-3).
	now := time.Date(2027, 1, 1, 12, 0, 15, 0, time.UTC)

	var ran int
	s := scheduler.New(
		scheduler.WithClock(func() time.Time { return now }),
		scheduler.WithLocation(loc),
	)

	if err := s.Register("morning-report", scheduler.DailyAt(9, 0), func(ctx context.Context) error {
		ran++
		return nil
	}); err != nil {
		t.Fatal(err)
	}

	report, err := s.Tick(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	if report.At.Location().String() != "America/Sao_Paulo" {
		t.Fatalf("location esperada America/Sao_Paulo, obteve %s", report.At.Location())
	}
	if ran != 1 || len(report.Executed) != 1 || report.Executed[0] != "morning-report" {
		t.Fatalf("esperava 1 execução em 09:00 BRT, obteve ran=%d report=%+v", ran, report)
	}

	// Next() deve preservar America/Sao_Paulo.
	sched, err := scheduler.ParseCron(scheduler.DailyAt(9, 0))
	if err != nil {
		t.Fatal(err)
	}
	next := sched.Next(now.In(loc))
	wantNext := time.Date(2027, 1, 2, 9, 0, 0, 0, loc)
	if !next.Equal(wantNext) || next.Location().String() != "America/Sao_Paulo" {
		t.Fatalf("Next em America/Sao_Paulo = %v (%s), esperava %v", next, next.Location(), wantNext)
	}
}

func TestMemoryLockerAndCacheLocker(t *testing.T) {
	t.Parallel()

	t.Run("MemoryLocker", func(t *testing.T) {
		t.Parallel()
		now := time.Date(2027, 1, 1, 10, 0, 0, 0, time.UTC)
		locker := scheduler.NewMemoryLocker(scheduler.WithLockerClock(func() time.Time { return now }))

		if _, err := locker.Acquire(t.Context(), "   ", time.Minute); !errors.Is(err, scheduler.ErrInvalidLockKey) {
			t.Fatalf("esperava ErrInvalidLockKey, obteve %v", err)
		}

		ok, err := locker.Acquire(t.Context(), "billing:202701011000", time.Minute)
		if err != nil || !ok {
			t.Fatalf("primeira aquisição deveria ter sucesso: ok=%v err=%v", ok, err)
		}

		ok, err = locker.Acquire(t.Context(), "billing:202701011000", time.Minute)
		if err != nil || ok {
			t.Fatalf("segunda aquisição antes do TTL deveria falhar: ok=%v err=%v", ok, err)
		}

		now = now.Add(time.Minute)
		ok, err = locker.Acquire(t.Context(), "billing:202701011000", time.Minute)
		if err != nil || !ok {
			t.Fatalf("aquisição após expiração do TTL deveria ter sucesso: ok=%v err=%v", ok, err)
		}
	})

	t.Run("CacheLocker", func(t *testing.T) {
		t.Parallel()
		now := time.Date(2027, 1, 1, 10, 0, 0, 0, time.UTC)
		store := cache.NewMemoryStore(cache.WithClock(func() time.Time { return now }))
		locker := scheduler.CacheLocker(store)

		ok, err := locker.Acquire(t.Context(), "sync:202701011000", 2*time.Minute)
		if err != nil || !ok {
			t.Fatalf("primeira aquisição no CacheLocker deveria ter sucesso: ok=%v err=%v", ok, err)
		}

		// Segunda réplica compartilhando o mesmo cache.Store não deve adquirir.
		replicaLocker := scheduler.CacheLocker(store)
		ok, err = replicaLocker.Acquire(t.Context(), "sync:202701011000", 2*time.Minute)
		if err != nil || ok {
			t.Fatalf("réplica não deveria adquirir lock ativo: ok=%v err=%v", ok, err)
		}

		now = now.Add(2 * time.Minute)
		ok, err = replicaLocker.Acquire(t.Context(), "sync:202701011000", 2*time.Minute)
		if err != nil || !ok {
			t.Fatalf("réplica deveria adquirir após TTL: ok=%v err=%v", ok, err)
		}

		nilLocker := scheduler.CacheLocker(nil)
		if _, err := nilLocker.Acquire(t.Context(), "k", time.Minute); !errors.Is(err, scheduler.ErrNilStore) {
			t.Fatalf("esperava ErrNilStore, obteve %v", err)
		}
	})
}

func TestTickDeduplicationSameMinute(t *testing.T) {
	t.Parallel()

	now := time.Date(2027, 1, 1, 10, 0, 5, 0, time.UTC)
	store := cache.NewMemoryStore(cache.WithClock(func() time.Time { return now }))

	var executions atomic.Int32
	fn := func(ctx context.Context) error {
		executions.Add(1)
		return nil
	}

	// Duas réplicas independentes compartilhando o mesmo CacheLocker.
	s1 := scheduler.New(
		scheduler.WithClock(func() time.Time { return now }),
		scheduler.WithLocker(scheduler.CacheLocker(store)),
	)
	s2 := scheduler.New(
		scheduler.WithClock(func() time.Time { return now }),
		scheduler.WithLocker(scheduler.CacheLocker(store)),
	)

	if err := s1.Register("heartbeat", scheduler.EveryMinute(), fn); err != nil {
		t.Fatal(err)
	}
	if err := s2.Register("heartbeat", scheduler.EveryMinute(), fn); err != nil {
		t.Fatal(err)
	}

	r1, err := s1.Tick(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	if len(r1.Executed) != 1 || len(r1.Skipped) != 0 {
		t.Fatalf("s1 deveria executar 1 tarefa: %+v", r1)
	}

	// Ainda no mesmo minuto (10:00:45), s2 deve ignorar por lock já adquirido.
	now = now.Add(40 * time.Second)
	r2, err := s2.Tick(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	if len(r2.Executed) != 0 || len(r2.Skipped) != 1 || r2.Skipped[0] != "heartbeat" {
		t.Fatalf("s2 deveria pular a tarefa no mesmo minuto: %+v", r2)
	}

	// No minuto seguinte (10:01:05), deve executar novamente.
	now = now.Add(20 * time.Second)
	r3, err := s2.Tick(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	if len(r3.Executed) != 1 || executions.Load() != 2 {
		t.Fatalf("esperava 2 execuções no total, obteve %d (report=%+v)", executions.Load(), r3)
	}
}

func TestRegisterJobIntegratesQueue(t *testing.T) {
	t.Parallel()

	now := time.Date(2027, 1, 1, 10, 0, 0, 0, time.UTC)
	q := queue.NewMemoryQueue(queue.WithClock(func() time.Time { return now }))

	s := scheduler.New(scheduler.WithClock(func() time.Time { return now }))

	if err := s.RegisterJob("nil-queue", scheduler.Hourly(), nil, queue.Job{Type: "a"}); !errors.Is(err, scheduler.ErrNilQueue) {
		t.Fatalf("esperava ErrNilQueue, obteve %v", err)
	}
	if err := s.RegisterJob("invalid-job", scheduler.Hourly(), q, queue.Job{}); !errors.Is(err, queue.ErrInvalidJob) {
		t.Fatalf("esperava ErrInvalidJob, obteve %v", err)
	}

	err := s.RegisterJob("hourly-digest", scheduler.Hourly(), q, queue.Job{
		Type:        "email.digest",
		TenantID:    "acme",
		Payload:     json.RawMessage(`{"period":"hourly"}`),
		MaxAttempts: 3,
		Metadata:    map[string]string{"source": "scheduler"},
	})
	if err != nil {
		t.Fatal(err)
	}

	report, err := s.Tick(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	if len(report.Executed) != 1 || report.Executed[0] != "hourly-digest" {
		t.Fatalf("esperava disparo de hourly-digest, obteve %+v", report)
	}

	claimed, err := q.Dequeue(t.Context())
	if err != nil {
		t.Fatalf("esperava job na fila, obteve erro: %v", err)
	}
	if claimed.Type != "email.digest" || claimed.TenantID != "acme" || string(claimed.Payload) != `{"period":"hourly"}` {
		t.Fatalf("job desenfileirado inesperado: %+v", claimed)
	}

	// Segundo Tick no mesmo minuto não deve enfileirar duplicata.
	if _, err := s.Tick(t.Context()); err != nil {
		t.Fatal(err)
	}
	if _, err := q.Dequeue(t.Context()); !errors.Is(err, queue.ErrEmpty) {
		t.Fatalf("esperava fila vazia após tick duplicado no mesmo minuto, obteve %v", err)
	}
}

func TestPanicRecoveryAndOnError(t *testing.T) {
	t.Parallel()

	now := time.Date(2027, 1, 1, 10, 0, 0, 0, time.UTC)

	var (
		mu       sync.Mutex
		reported []scheduler.TaskError
	)

	s := scheduler.New(
		scheduler.WithClock(func() time.Time { return now }),
		scheduler.WithOnError(func(name string, err error) {
			mu.Lock()
			defer mu.Unlock()
			reported = append(reported, scheduler.TaskError{Name: name, Err: err})
		}),
	)

	if err := s.Register("panicky", scheduler.EveryMinute(), func(ctx context.Context) error {
		panic("boom")
	}); err != nil {
		t.Fatal(err)
	}

	boomErr := errors.New("falha de conexão")
	if err := s.Register("failing", scheduler.EveryMinute(), func(ctx context.Context) error {
		return boomErr
	}); err != nil {
		t.Fatal(err)
	}

	var healthyRan bool
	if err := s.Register("healthy", scheduler.EveryMinute(), func(ctx context.Context) error {
		healthyRan = true
		return nil
	}); err != nil {
		t.Fatal(err)
	}

	report, err := s.Tick(t.Context())
	if err != nil {
		t.Fatal(err)
	}

	if !healthyRan || len(report.Executed) != 1 || report.Executed[0] != "healthy" {
		t.Fatalf("tarefa saudável deveria executar mesmo após panic: %+v", report)
	}
	if len(report.Failed) != 2 {
		t.Fatalf("esperava 2 falhas no report, obteve %+v", report.Failed)
	}
	if !errors.Is(report.Failed[0].Err, scheduler.ErrTaskPanic) {
		t.Fatalf("esperava ErrTaskPanic, obteve %v", report.Failed[0].Err)
	}
	if !errors.Is(report.Failed[1].Err, boomErr) {
		t.Fatalf("esperava boomErr, obteve %v", report.Failed[1].Err)
	}

	mu.Lock()
	defer mu.Unlock()
	if len(reported) != 2 {
		t.Fatalf("esperava 2 callbacks em WithOnError, obteve %d", len(reported))
	}
}

func TestRunGracefulShutdown(t *testing.T) {
	t.Parallel()

	now := time.Date(2027, 1, 1, 10, 0, 0, 0, time.UTC)
	var runs atomic.Int32

	s := scheduler.New(
		scheduler.WithClock(func() time.Time { return now }),
		scheduler.WithTickInterval(10*time.Millisecond),
	)

	if err := s.Register("pulse", scheduler.EveryMinute(), func(ctx context.Context) error {
		runs.Add(1)
		return nil
	}); err != nil {
		t.Fatal(err)
	}

	ctx, cancel := context.WithTimeout(t.Context(), 50*time.Millisecond)
	defer cancel()

	if err := s.Run(ctx); err != nil {
		t.Fatalf("Run retornou erro inesperado: %v", err)
	}
	if runs.Load() != 1 {
		t.Fatalf("esperava exatamente 1 execução no mesmo minuto durante Run, obteve %d", runs.Load())
	}
}

func TestConcurrentTicksRace(t *testing.T) {
	t.Parallel()

	now := time.Date(2027, 1, 1, 10, 0, 0, 0, time.UTC)
	store := cache.NewMemoryStore(cache.WithClock(func() time.Time { return now }))
	sharedLocker := scheduler.CacheLocker(store)

	var runs atomic.Int32
	s := scheduler.New(
		scheduler.WithClock(func() time.Time { return now }),
		scheduler.WithLocker(sharedLocker),
	)

	if err := s.Register("single-run", scheduler.EveryMinute(), func(ctx context.Context) error {
		runs.Add(1)
		return nil
	}); err != nil {
		t.Fatal(err)
	}

	const workers = 16
	var wg sync.WaitGroup
	wg.Add(workers)
	for range workers {
		go func() {
			defer wg.Done()
			if _, err := s.Tick(t.Context()); err != nil {
				t.Errorf("erro inesperado em Tick concorrente: %v", err)
			}
		}()
	}
	wg.Wait()

	if got := runs.Load(); got != 1 {
		t.Fatalf("esperava exatamente 1 execução concorrente no mesmo minuto, obteve %d", got)
	}
}
