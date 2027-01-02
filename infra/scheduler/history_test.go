package scheduler_test

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/promovaweb/go-sdk/infra/scheduler"
)

func TestMigrationsFS(t *testing.T) {
	t.Parallel()

	mfs := scheduler.Migrations()
	entries, err := fs.ReadDir(mfs, ".")
	if err != nil {
		t.Fatalf("fs.ReadDir falhou: %v", err)
	}
	if len(entries) == 0 {
		t.Fatal("esperava ao menos 1 arquivo de migration")
	}

	raw, err := fs.ReadFile(mfs, "0001_create_scheduler_tables.sql")
	if err != nil {
		t.Fatalf("falha ao ler 0001_create_scheduler_tables.sql: %v", err)
	}
	sqlText := string(raw)
	if !strings.Contains(sqlText, "CREATE TABLE IF NOT EXISTS scheduler_executions") {
		t.Fatalf("migration não contém tabela scheduler_executions: %s", sqlText)
	}
}

func TestMemoryExecutionStoreCRUDAndStats(t *testing.T) {
	t.Parallel()

	store := scheduler.NewMemoryExecutionStore()
	base := time.Date(2027, 1, 1, 10, 0, 0, 0, time.UTC)

	if _, err := store.Get(t.Context(), "missing"); !errors.Is(err, scheduler.ErrRunNotFound) {
		t.Fatalf("esperava ErrRunNotFound, obteve %v", err)
	}

	r1 := scheduler.ExecutionRecord{
		RunID:      "run-1",
		TaskName:   "billing",
		Expression: "@hourly",
		Status:     scheduler.StatusRunning,
		StartedAt:  base,
		Attempt:    1,
	}
	if err := store.Save(t.Context(), r1); err != nil {
		t.Fatal(err)
	}

	// Update existing record to succeeded.
	r1.Status = scheduler.StatusSucceeded
	r1.FinishedAt = base.Add(200 * time.Millisecond)
	r1.Duration = 200 * time.Millisecond
	r1.Output = "ok"
	if err := store.Save(t.Context(), r1); err != nil {
		t.Fatal(err)
	}

	got, err := store.Get(t.Context(), "run-1")
	if err != nil {
		t.Fatal(err)
	}
	if got.Status != scheduler.StatusSucceeded || got.Output != "ok" {
		t.Fatalf("registro atualizado inesperado: %+v", got)
	}

	// Add failed and panicked runs.
	r2 := scheduler.ExecutionRecord{
		RunID:      "run-2",
		TaskName:   "billing",
		Expression: "@hourly",
		Status:     scheduler.StatusFailed,
		StartedAt:  base.Add(time.Minute),
		FinishedAt: base.Add(time.Minute + 400*time.Millisecond),
		Duration:   400 * time.Millisecond,
		Attempt:    2,
		Error:      "timeout",
	}
	r3 := scheduler.ExecutionRecord{
		RunID:      "run-3",
		TaskName:   "billing",
		Expression: "@hourly",
		Status:     scheduler.StatusPanicked,
		StartedAt:  base.Add(2 * time.Minute),
		FinishedAt: base.Add(2*time.Minute + 600*time.Millisecond),
		Duration:   600 * time.Millisecond,
		Attempt:    1,
		Error:      "scheduler: task panic: boom",
	}
	rOther := scheduler.ExecutionRecord{
		RunID:      "run-4",
		TaskName:   "cleanup",
		Expression: "@daily",
		Status:     scheduler.StatusSucceeded,
		StartedAt:  base.Add(3 * time.Minute),
		FinishedAt: base.Add(3*time.Minute + 100*time.Millisecond),
		Duration:   100 * time.Millisecond,
		Attempt:    1,
	}
	for _, rec := range []scheduler.ExecutionRecord{r2, r3, rOther} {
		if err := store.Save(t.Context(), rec); err != nil {
			t.Fatal(err)
		}
	}

	// List with filters + pagination.
	list, err := store.List(t.Context(), scheduler.RunFilter{
		TaskName: "billing",
		Since:    base.Add(30 * time.Second),
		Limit:    1,
		Offset:   0,
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(list) != 1 || list[0].RunID != "run-3" {
		t.Fatalf("esperava run-3 primeiro, obteve %+v", list)
	}

	failedOnly, err := store.List(t.Context(), scheduler.RunFilter{
		TaskName: "billing",
		Status:   scheduler.StatusFailed,
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(failedOnly) != 1 || failedOnly[0].RunID != "run-2" {
		t.Fatalf("esperava apenas run-2, obteve %+v", failedOnly)
	}

	stats, err := store.Stats(t.Context(), "billing")
	if err != nil {
		t.Fatal(err)
	}
	if stats.TotalRuns != 3 || stats.Succeeded != 1 || stats.Failed != 1 || stats.Panicked != 1 {
		t.Fatalf("contadores inesperados: %+v", stats)
	}
	if stats.MaxDuration != 600*time.Millisecond || stats.AvgDuration != 400*time.Millisecond {
		t.Fatalf("durações inesperadas: %+v", stats)
	}
	if stats.LastError != "scheduler: task panic: boom" {
		t.Fatalf("LastError inesperado: %q", stats.LastError)
	}
}

func TestSQLExecutionStoreWithInMemoryDriver(t *testing.T) {
	t.Parallel()

	if _, err := scheduler.NewSQLExecutionStore(nil); !errors.Is(err, scheduler.ErrNilDB) {
		t.Fatalf("esperava ErrNilDB, obteve %v", err)
	}

	db := openInMemorySchedulerDB(t)
	if _, err := scheduler.NewSQLExecutionStore(db, scheduler.WithTableName("bad;drop")); !errors.Is(err, scheduler.ErrInvalidTableName) {
		t.Fatalf("esperava ErrInvalidTableName, obteve %v", err)
	}

	store, err := scheduler.NewSQLExecutionStore(db, scheduler.WithPlaceholderStyle(scheduler.PlaceholderDollar))
	if err != nil {
		t.Fatal(err)
	}

	base := time.Date(2027, 1, 1, 12, 0, 0, 0, time.UTC)

	if _, err := store.Get(t.Context(), "none"); !errors.Is(err, scheduler.ErrRunNotFound) {
		t.Fatalf("esperava ErrRunNotFound, obteve %v", err)
	}

	rec1 := scheduler.ExecutionRecord{
		RunID:      "sql-1",
		TaskName:   "reports",
		Expression: "@daily",
		Status:     scheduler.StatusRunning,
		StartedAt:  base,
		Attempt:    1,
		NextRunAt:  base.Add(24 * time.Hour),
	}
	if err := store.Save(t.Context(), rec1); err != nil {
		t.Fatalf("Save insert falhou: %v", err)
	}

	rec1.Status = scheduler.StatusSucceeded
	rec1.FinishedAt = base.Add(300 * time.Millisecond)
	rec1.Duration = 300 * time.Millisecond
	rec1.Output = "generated"
	if err := store.Save(t.Context(), rec1); err != nil {
		t.Fatalf("Save update falhou: %v", err)
	}

	got, err := store.Get(t.Context(), "sql-1")
	if err != nil {
		t.Fatalf("Get falhou: %v", err)
	}
	if got.Status != scheduler.StatusSucceeded || got.Output != "generated" || got.Duration != 300*time.Millisecond {
		t.Fatalf("registro SQL inesperado: %+v", got)
	}

	rec2 := scheduler.ExecutionRecord{
		RunID:      "sql-2",
		TaskName:   "reports",
		Expression: "@daily",
		Status:     scheduler.StatusFailed,
		StartedAt:  base.Add(time.Hour),
		FinishedAt: base.Add(time.Hour + 500*time.Millisecond),
		Duration:   500 * time.Millisecond,
		Attempt:    2,
		Error:      "disk full",
	}
	if err := store.Save(t.Context(), rec2); err != nil {
		t.Fatal(err)
	}

	runs, err := store.List(t.Context(), scheduler.RunFilter{
		TaskName: "reports",
		Limit:    10,
	})
	if err != nil {
		t.Fatalf("List falhou: %v", err)
	}
	if len(runs) != 2 || runs[0].RunID != "sql-2" || runs[1].RunID != "sql-1" {
		t.Fatalf("ordem/itens inesperados em List SQL: %+v", runs)
	}

	stats, err := store.Stats(t.Context(), "reports")
	if err != nil {
		t.Fatalf("Stats falhou: %v", err)
	}
	if stats.TotalRuns != 2 || stats.Succeeded != 1 || stats.Failed != 1 || stats.SuccessRate != 0.5 {
		t.Fatalf("stats SQL inesperados: %+v", stats)
	}
	if stats.AvgDuration != 400*time.Millisecond || stats.MaxDuration != 500*time.Millisecond || stats.LastError != "disk full" {
		t.Fatalf("métricas SQL inesperadas: %+v", stats)
	}
}

func TestPauseResumeTriggerNowAndListTasks(t *testing.T) {
	t.Parallel()

	now := time.Date(2027, 1, 1, 10, 0, 0, 0, time.UTC)
	var runs atomic.Int32

	s := scheduler.New(scheduler.WithClock(func() time.Time { return now }))

	if err := s.PauseTask("unknown"); !errors.Is(err, scheduler.ErrTaskNotFound) {
		t.Fatalf("esperava ErrTaskNotFound em PauseTask, obteve %v", err)
	}
	if err := s.ResumeTask("unknown"); !errors.Is(err, scheduler.ErrTaskNotFound) {
		t.Fatalf("esperava ErrTaskNotFound em ResumeTask, obteve %v", err)
	}
	if _, err := s.TriggerNow(t.Context(), "unknown"); !errors.Is(err, scheduler.ErrTaskNotFound) {
		t.Fatalf("esperava ErrTaskNotFound em TriggerNow, obteve %v", err)
	}

	if err := s.Register("sync", scheduler.EveryMinute(), func(ctx context.Context) error {
		runs.Add(1)
		return nil
	}); err != nil {
		t.Fatal(err)
	}

	// Pausar impede execução no Tick.
	if err := s.PauseTask("sync"); err != nil {
		t.Fatal(err)
	}
	report, err := s.Tick(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	if len(report.Executed) != 0 || len(report.Skipped) != 1 || report.Skipped[0] != "sync" {
		t.Fatalf("tarefa pausada deveria ser ignorada no Tick: %+v", report)
	}

	tasks := s.ListTasks()
	if len(tasks) != 1 || !tasks[0].Paused || tasks[0].Name != "sync" || tasks[0].Expression != "* * * * *" {
		t.Fatalf("ListTasks inesperado após PauseTask: %+v", tasks)
	}

	// TriggerNow executa imediatamente mesmo com tarefa pausada.
	rec, err := s.TriggerNow(t.Context(), "sync")
	if err != nil {
		t.Fatalf("TriggerNow falhou: %v", err)
	}
	if rec.Status != scheduler.StatusSucceeded || rec.TaskName != "sync" || runs.Load() != 1 {
		t.Fatalf("resultado inesperado de TriggerNow: rec=%+v runs=%d", rec, runs.Load())
	}

	// Retomar permite execução normal no Tick.
	if err := s.ResumeTask("sync"); err != nil {
		t.Fatal(err)
	}
	report, err = s.Tick(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	if len(report.Executed) != 1 || runs.Load() != 2 {
		t.Fatalf("tarefa retomada deveria executar no Tick: report=%+v runs=%d", report, runs.Load())
	}

	tasks = s.ListTasks()
	if tasks[0].Paused || tasks[0].LastRun == nil || tasks[0].LastRun.Status != scheduler.StatusSucceeded {
		t.Fatalf("ListTasks após execução inesperado: %+v", tasks)
	}

	history, err := s.ListRuns(t.Context(), scheduler.RunFilter{TaskName: "sync"})
	if err != nil {
		t.Fatal(err)
	}
	if len(history) != 2 {
		t.Fatalf("esperava 2 execuções no histórico, obteve %d", len(history))
	}

	stats, err := s.GetTaskStats(t.Context(), "sync")
	if err != nil {
		t.Fatal(err)
	}
	if stats.TotalRuns != 2 || stats.Succeeded != 2 || stats.SuccessRate != 1.0 {
		t.Fatalf("stats inesperados: %+v", stats)
	}
}

func TestRetriesAndNotifications(t *testing.T) {
	t.Parallel()

	now := time.Date(2027, 1, 1, 10, 0, 0, 0, time.UTC)

	var (
		mu     sync.Mutex
		events []scheduler.NotificationEvent
	)

	s := scheduler.New(
		scheduler.WithClock(func() time.Time { return now }),
		scheduler.WithNotifier(func(ctx context.Context, ev scheduler.NotificationEvent) {
			mu.Lock()
			defer mu.Unlock()
			events = append(events, ev)
		}),
		scheduler.WithNotifyOnSuccess(true),
	)

	// Tarefa com retry que falha 2 vezes e sucede na 3a tentativa.
	var flakyAttempts atomic.Int32
	if err := s.Register("flaky", scheduler.EveryMinute(), func(ctx context.Context) error {
		n := flakyAttempts.Add(1)
		if n < 3 {
			return fmt.Errorf("erro temporário #%d", n)
		}
		return nil
	}, scheduler.WithMaxRetries(2), scheduler.WithRetryDelay(time.Millisecond)); err != nil {
		t.Fatal(err)
	}

	rec, err := s.TriggerNow(t.Context(), "flaky")
	if err != nil {
		t.Fatalf("esperava sucesso na 3a tentativa, obteve %v", err)
	}
	if rec.Status != scheduler.StatusSucceeded || rec.Attempt != 3 {
		t.Fatalf("esperava succeeded na tentativa 3, obteve %+v", rec)
	}

	// Tarefa que falha na 1a execução (OnFailure) e depois recupera na 2a (OnRecovery).
	var shouldFail atomic.Bool
	shouldFail.Store(true)
	if err := s.Register("recoverable", scheduler.EveryMinute(), func(ctx context.Context) error {
		if shouldFail.Load() {
			return errors.New("serviço fora do ar")
		}
		return nil
	}, scheduler.WithMaxRetries(1)); err != nil {
		t.Fatal(err)
	}

	recFail, err := s.TriggerNow(t.Context(), "recoverable")
	if err == nil || recFail.Status != scheduler.StatusFailed || recFail.Attempt != 2 {
		t.Fatalf("esperava falha após 2 tentativas, obteve rec=%+v err=%v", recFail, err)
	}

	shouldFail.Store(false)
	recRecover, err := s.TriggerNow(t.Context(), "recoverable")
	if err != nil || recRecover.Status != scheduler.StatusSucceeded {
		t.Fatalf("esperava recuperação com sucesso, obteve rec=%+v err=%v", recRecover, err)
	}

	mu.Lock()
	defer mu.Unlock()
	// Sequência esperada:
	// 1. flaky -> NotifySuccess
	// 2. recoverable -> NotifyFailure
	// 3. recoverable -> NotifyRecovery
	// 4. recoverable -> NotifySuccess (pois WithNotifyOnSuccess(true))
	if len(events) != 4 {
		t.Fatalf("esperava 4 eventos de notificação, obteve %d: %+v", len(events), events)
	}
	if events[0].Type != scheduler.NotifySuccess || events[0].TaskName != "flaky" {
		t.Fatalf("evento 0 inesperado: %+v", events[0])
	}
	if events[1].Type != scheduler.NotifyFailure || events[1].TaskName != "recoverable" || events[1].Err == nil {
		t.Fatalf("evento 1 inesperado: %+v", events[1])
	}
	if events[2].Type != scheduler.NotifyRecovery || events[2].TaskName != "recoverable" {
		t.Fatalf("evento 2 inesperado: %+v", events[2])
	}
	if events[3].Type != scheduler.NotifySuccess || events[3].TaskName != "recoverable" {
		t.Fatalf("evento 3 inesperado: %+v", events[3])
	}
}

func TestOperationalConcurrencyRace(t *testing.T) {
	t.Parallel()

	now := time.Date(2027, 1, 1, 10, 0, 0, 0, time.UTC)
	store := scheduler.NewMemoryExecutionStore()
	s := scheduler.New(
		scheduler.WithClock(func() time.Time { return now }),
		scheduler.WithExecutionStore(store),
		scheduler.WithNotifier(func(ctx context.Context, ev scheduler.NotificationEvent) {}),
	)

	if err := s.Register("worker", scheduler.EveryMinute(), func(ctx context.Context) error {
		return nil
	}); err != nil {
		t.Fatal(err)
	}

	const goroutines = 12
	var wg sync.WaitGroup
	wg.Add(goroutines)
	for i := range goroutines {
		go func(id int) {
			defer wg.Done()
			if id%3 == 0 {
				_, _ = s.TriggerNow(t.Context(), "worker")
			} else if id%3 == 1 {
				_ = s.PauseTask("worker")
				_ = s.ResumeTask("worker")
			} else {
				_ = s.ListTasks()
				_, _ = s.ListRuns(t.Context(), scheduler.RunFilter{TaskName: "worker"})
				_, _ = s.GetTaskStats(t.Context(), "worker")
			}
		}(i)
	}
	wg.Wait()

	stats, err := s.GetTaskStats(t.Context(), "worker")
	if err != nil {
		t.Fatal(err)
	}
	if stats.TotalRuns < 4 {
		t.Fatalf("esperava ao menos 4 execuções concorrentes, obteve %+v", stats)
	}
}

// --- In-memory database/sql driver for offline SQLExecutionStore tests ---

var (
	inMemDriverOnce sync.Once
	inMemDBsMu      sync.Mutex
	inMemDBs        = make(map[string]*inMemSQLDB)
	inMemDBSeq      atomic.Int64
)

func openInMemorySchedulerDB(t *testing.T) *sql.DB {
	t.Helper()
	inMemDriverOnce.Do(func() {
		sql.Register("scheduler_mem_sql", &inMemSQLDriver{})
	})
	dsn := fmt.Sprintf("mem-%d", inMemDBSeq.Add(1))
	inMemDBsMu.Lock()
	inMemDBs[dsn] = &inMemSQLDB{
		rows: make(map[string]scheduler.ExecutionRecord),
	}
	inMemDBsMu.Unlock()

	db, err := sql.Open("scheduler_mem_sql", dsn)
	if err != nil {
		t.Fatalf("sql.Open falhou: %v", err)
	}
	t.Cleanup(func() {
		_ = db.Close()
		inMemDBsMu.Lock()
		delete(inMemDBs, dsn)
		inMemDBsMu.Unlock()
	})
	return db
}

type inMemSQLDB struct {
	mu   sync.RWMutex
	rows map[string]scheduler.ExecutionRecord
}

type inMemSQLDriver struct{}

func (d *inMemSQLDriver) Open(name string) (driver.Conn, error) {
	inMemDBsMu.Lock()
	db := inMemDBs[name]
	inMemDBsMu.Unlock()
	if db == nil {
		return nil, errors.New("unknown dsn")
	}
	return &inMemSQLConn{db: db}, nil
}

type inMemSQLConn struct {
	db *inMemSQLDB
}

func (c *inMemSQLConn) Prepare(query string) (driver.Stmt, error) {
	return nil, errors.New("prepare not supported")
}
func (c *inMemSQLConn) Close() error              { return nil }
func (c *inMemSQLConn) Begin() (driver.Tx, error) { return nil, errors.New("tx not supported") }

func (c *inMemSQLConn) ExecContext(_ context.Context, query string, args []driver.NamedValue) (driver.Result, error) {
	upper := strings.ToUpper(strings.TrimSpace(query))
	c.db.mu.Lock()
	defer c.db.mu.Unlock()

	switch {
	case strings.HasPrefix(upper, "UPDATE "):
		runID := args[10].Value.(string)
		if _, ok := c.db.rows[runID]; !ok {
			return driver.RowsAffected(0), nil
		}
		rec := scheduler.ExecutionRecord{
			RunID:      runID,
			TaskName:   args[0].Value.(string),
			Expression: args[1].Value.(string),
			Status:     scheduler.RunStatus(args[2].Value.(string)),
			StartedAt:  args[3].Value.(time.Time),
			FinishedAt: toTime(args[4].Value),
			Duration:   time.Duration(args[5].Value.(int64)),
			Attempt:    int(args[6].Value.(int64)),
			Error:      args[7].Value.(string),
			Output:     args[8].Value.(string),
			NextRunAt:  toTime(args[9].Value),
		}
		c.db.rows[runID] = rec
		return driver.RowsAffected(1), nil

	case strings.HasPrefix(upper, "INSERT "):
		rec := scheduler.ExecutionRecord{
			RunID:      args[0].Value.(string),
			TaskName:   args[1].Value.(string),
			Expression: args[2].Value.(string),
			Status:     scheduler.RunStatus(args[3].Value.(string)),
			StartedAt:  args[4].Value.(time.Time),
			FinishedAt: toTime(args[5].Value),
			Duration:   time.Duration(args[6].Value.(int64)),
			Attempt:    int(args[7].Value.(int64)),
			Error:      args[8].Value.(string),
			Output:     args[9].Value.(string),
			NextRunAt:  toTime(args[10].Value),
		}
		c.db.rows[rec.RunID] = rec
		return driver.RowsAffected(1), nil
	default:
		return nil, fmt.Errorf("unsupported exec query: %s", query)
	}
}

func (c *inMemSQLConn) QueryContext(_ context.Context, query string, args []driver.NamedValue) (driver.Rows, error) {
	c.db.mu.RLock()
	defer c.db.mu.RUnlock()

	if strings.Contains(query, "WHERE run_id =") {
		runID := args[0].Value.(string)
		rec, ok := c.db.rows[runID]
		if !ok {
			return &inMemSQLRows{}, nil
		}
		return &inMemSQLRows{records: []scheduler.ExecutionRecord{rec}}, nil
	}

	var (
		taskFilter   string
		statusFilter scheduler.RunStatus
		limit        int
		offset       int
	)
	argIdx := 0
	if strings.Contains(query, "task_name =") {
		taskFilter = args[argIdx].Value.(string)
		argIdx++
	}
	if strings.Contains(query, "status =") {
		statusFilter = scheduler.RunStatus(args[argIdx].Value.(string))
		argIdx++
	}
	if strings.Contains(query, "started_at >=") {
		argIdx++
	}
	if strings.Contains(query, "started_at <=") {
		argIdx++
	}
	if strings.Contains(query, "LIMIT ") {
		limit = int(args[argIdx].Value.(int64))
		argIdx++
	}
	if strings.Contains(query, "OFFSET ") {
		offset = int(args[argIdx].Value.(int64))
	}

	matched := make([]scheduler.ExecutionRecord, 0, len(c.db.rows))
	for _, rec := range c.db.rows {
		if taskFilter != "" && rec.TaskName != taskFilter {
			continue
		}
		if statusFilter != "" && rec.Status != statusFilter {
			continue
		}
		matched = append(matched, rec)
	}
	slices.SortFunc(matched, func(a, b scheduler.ExecutionRecord) int {
		if a.StartedAt.After(b.StartedAt) {
			return -1
		}
		if a.StartedAt.Before(b.StartedAt) {
			return 1
		}
		return strings.Compare(b.RunID, a.RunID)
	})
	if offset > 0 {
		if offset >= len(matched) {
			matched = nil
		} else {
			matched = matched[offset:]
		}
	}
	if limit > 0 && limit < len(matched) {
		matched = matched[:limit]
	}
	return &inMemSQLRows{records: matched}, nil
}

func toTime(v any) time.Time {
	if v == nil {
		return time.Time{}
	}
	if t, ok := v.(time.Time); ok {
		return t
	}
	return time.Time{}
}

type inMemSQLRows struct {
	records []scheduler.ExecutionRecord
	idx     int
}

func (r *inMemSQLRows) Columns() []string {
	return []string{
		"run_id", "task_name", "expression", "status",
		"started_at", "finished_at", "duration_ns", "attempt",
		"error", "output", "next_run_at",
	}
}

func (r *inMemSQLRows) Close() error { return nil }

func (r *inMemSQLRows) Next(dest []driver.Value) error {
	if r.idx >= len(r.records) {
		return io.EOF
	}
	rec := r.records[r.idx]
	r.idx++

	dest[0] = rec.RunID
	dest[1] = rec.TaskName
	dest[2] = rec.Expression
	dest[3] = string(rec.Status)
	dest[4] = rec.StartedAt
	if !rec.FinishedAt.IsZero() {
		dest[5] = rec.FinishedAt
	} else {
		dest[5] = nil
	}
	dest[6] = int64(rec.Duration)
	dest[7] = int64(rec.Attempt)
	dest[8] = rec.Error
	dest[9] = rec.Output
	if !rec.NextRunAt.IsZero() {
		dest[10] = rec.NextRunAt
	} else {
		dest[10] = nil
	}
	return nil
}
