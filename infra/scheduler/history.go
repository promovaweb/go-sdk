package scheduler

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strings"
	"sync"
	"time"
)

var (
	// ErrRunNotFound is returned when an execution record cannot be found by RunID.
	ErrRunNotFound = errors.New("scheduler: execution record not found")

	// ErrTaskNotFound is returned when an operation references an unregistered task name.
	ErrTaskNotFound = errors.New("scheduler: task not found")

	// ErrNilDB is returned when NewSQLExecutionStore is called with a nil *sql.DB.
	ErrNilDB = errors.New("scheduler: nil sql.DB")

	// ErrInvalidTableName is returned when an invalid SQL table identifier is configured.
	ErrInvalidTableName = errors.New("scheduler: invalid SQL table name")
)

// RunStatus represents the lifecycle state of a task execution.
type RunStatus string

const (
	StatusRunning   RunStatus = "running"
	StatusSucceeded RunStatus = "succeeded"
	StatusFailed    RunStatus = "failed"
	StatusPanicked  RunStatus = "panicked"
	StatusSkipped   RunStatus = "skipped"
)

// ExecutionRecord captures metadata and outcome for a single scheduled or triggered run.
type ExecutionRecord struct {
	RunID      string
	TaskName   string
	Expression string
	Status     RunStatus
	StartedAt  time.Time
	FinishedAt time.Time
	Duration   time.Duration
	Attempt    int
	Error      string
	Output     string
	NextRunAt  time.Time
}

// RunFilter filters execution history queries.
type RunFilter struct {
	TaskName string
	Status   RunStatus
	Since    time.Time
	Until    time.Time
	Limit    int
	Offset   int
}

// TaskInfo describes the current configuration and latest execution state of a registered task.
type TaskInfo struct {
	Name       string
	Expression string
	Paused     bool
	NextRunAt  time.Time
	LastRun    *ExecutionRecord
}

// TaskStats aggregates execution metrics for a single task.
type TaskStats struct {
	TaskName    string
	TotalRuns   int64
	Succeeded   int64
	Failed      int64
	Panicked    int64
	SuccessRate float64
	AvgDuration time.Duration
	MaxDuration time.Duration
	LastError   string
}

// NotificationType identifies why a scheduler notification was emitted.
type NotificationType string

const (
	NotifyFailure  NotificationType = "failure"
	NotifyRecovery NotificationType = "recovery"
	NotifySuccess  NotificationType = "success"
)

// NotificationEvent is passed to the notifier callback configured via WithNotifier.
type NotificationEvent struct {
	Type      NotificationType
	TaskName  string
	Record    ExecutionRecord
	Err       error
	Timestamp time.Time
}

// ExecutionStore persists and queries task execution history.
type ExecutionStore interface {
	Save(ctx context.Context, rec ExecutionRecord) error
	Get(ctx context.Context, runID string) (ExecutionRecord, error)
	List(ctx context.Context, filter RunFilter) ([]ExecutionRecord, error)
	Stats(ctx context.Context, taskName string) (TaskStats, error)
}

// MemoryExecutionStore is a thread-safe in-memory ExecutionStore implementation.
type MemoryExecutionStore struct {
	mu      sync.RWMutex
	records []ExecutionRecord
	index   map[string]int
}

// NewMemoryExecutionStore creates a new empty MemoryExecutionStore.
func NewMemoryExecutionStore() *MemoryExecutionStore {
	return &MemoryExecutionStore{
		index: make(map[string]int),
	}
}

// Save inserts or updates an ExecutionRecord keyed by RunID.
func (m *MemoryExecutionStore) Save(ctx context.Context, rec ExecutionRecord) error {
	if ctx != nil {
		if err := ctx.Err(); err != nil {
			return err
		}
	}
	if strings.TrimSpace(rec.RunID) == "" {
		return fmt.Errorf("%w: empty run_id", ErrInvalidTask)
	}

	m.mu.Lock()
	defer m.mu.Unlock()

	if m.index == nil {
		m.index = make(map[string]int)
	}
	if idx, ok := m.index[rec.RunID]; ok {
		m.records[idx] = rec
		return nil
	}
	m.index[rec.RunID] = len(m.records)
	m.records = append(m.records, rec)
	return nil
}

// Get retrieves an ExecutionRecord by RunID.
func (m *MemoryExecutionStore) Get(ctx context.Context, runID string) (ExecutionRecord, error) {
	if ctx != nil {
		if err := ctx.Err(); err != nil {
			return ExecutionRecord{}, err
		}
	}

	m.mu.RLock()
	defer m.mu.RUnlock()

	idx, ok := m.index[runID]
	if !ok {
		return ExecutionRecord{}, ErrRunNotFound
	}
	return m.records[idx], nil
}

// List returns execution records matching filter, ordered newest first.
func (m *MemoryExecutionStore) List(ctx context.Context, filter RunFilter) ([]ExecutionRecord, error) {
	if ctx != nil {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
	}

	m.mu.RLock()
	defer m.mu.RUnlock()

	matched := make([]ExecutionRecord, 0, len(m.records))
	// Iterate in reverse insertion order so equal StartedAt values keep newest-first order.
	for i := len(m.records) - 1; i >= 0; i-- {
		rec := m.records[i]
		if filter.TaskName != "" && rec.TaskName != filter.TaskName {
			continue
		}
		if filter.Status != "" && rec.Status != filter.Status {
			continue
		}
		if !filter.Since.IsZero() && rec.StartedAt.Before(filter.Since) {
			continue
		}
		if !filter.Until.IsZero() && rec.StartedAt.After(filter.Until) {
			continue
		}
		matched = append(matched, rec)
	}

	slices.SortStableFunc(matched, func(a, b ExecutionRecord) int {
		if a.StartedAt.After(b.StartedAt) {
			return -1
		}
		if a.StartedAt.Before(b.StartedAt) {
			return 1
		}
		return 0
	})

	if filter.Offset > 0 {
		if filter.Offset >= len(matched) {
			return []ExecutionRecord{}, nil
		}
		matched = matched[filter.Offset:]
	}
	if filter.Limit > 0 && filter.Limit < len(matched) {
		matched = matched[:filter.Limit]
	}

	return matched, nil
}

// Stats computes aggregate execution metrics for taskName.
func (m *MemoryExecutionStore) Stats(ctx context.Context, taskName string) (TaskStats, error) {
	if ctx != nil {
		if err := ctx.Err(); err != nil {
			return TaskStats{}, err
		}
	}

	m.mu.RLock()
	defer m.mu.RUnlock()

	stats := TaskStats{TaskName: taskName}
	var totalDuration time.Duration
	var lastErrorTime time.Time

	for _, rec := range m.records {
		if rec.TaskName != taskName {
			continue
		}
		if rec.Status == StatusRunning || rec.Status == StatusSkipped {
			continue
		}
		stats.TotalRuns++
		totalDuration += rec.Duration
		if rec.Duration > stats.MaxDuration {
			stats.MaxDuration = rec.Duration
		}
		switch rec.Status {
		case StatusSucceeded:
			stats.Succeeded++
		case StatusFailed:
			stats.Failed++
		case StatusPanicked:
			stats.Panicked++
		}
		if rec.Error != "" && (lastErrorTime.IsZero() || !rec.StartedAt.Before(lastErrorTime)) {
			lastErrorTime = rec.StartedAt
			stats.LastError = rec.Error
		}
	}

	if stats.TotalRuns > 0 {
		stats.SuccessRate = float64(stats.Succeeded) / float64(stats.TotalRuns)
		stats.AvgDuration = time.Duration(int64(totalDuration) / stats.TotalRuns)
	}
	return stats, nil
}

// PlaceholderStyle defines the SQL bind parameter syntax used by SQLExecutionStore.
type PlaceholderStyle int

const (
	// PlaceholderQuestion uses "?" placeholders (SQLite, MySQL, generic SQL).
	PlaceholderQuestion PlaceholderStyle = iota
	// PlaceholderDollar uses "$1", "$2", ... placeholders (PostgreSQL).
	PlaceholderDollar
)

var validSQLIdent = regexp.MustCompile(`^[a-zA-Z_][a-zA-Z0-9_]*$`)

// SQLStoreOption configures a SQLExecutionStore.
type SQLStoreOption func(*SQLExecutionStore)

// WithTableName overrides the SQL table name used by SQLExecutionStore.
// Defaults to "scheduler_executions".
func WithTableName(name string) SQLStoreOption {
	return func(s *SQLExecutionStore) {
		if name != "" {
			s.table = name
		}
	}
}

// WithPlaceholderStyle configures the SQL placeholder format (? or $1).
func WithPlaceholderStyle(style PlaceholderStyle) SQLStoreOption {
	return func(s *SQLExecutionStore) {
		s.placeholder = style
	}
}

// SQLExecutionStore persists ExecutionRecord entries using database/sql.
type SQLExecutionStore struct {
	db          *sql.DB
	table       string
	placeholder PlaceholderStyle
}

// NewSQLExecutionStore creates a SQLExecutionStore backed by db.
func NewSQLExecutionStore(db *sql.DB, opts ...SQLStoreOption) (*SQLExecutionStore, error) {
	if db == nil {
		return nil, ErrNilDB
	}
	s := &SQLExecutionStore{
		db:          db,
		table:       "scheduler_executions",
		placeholder: PlaceholderQuestion,
	}
	for _, opt := range opts {
		if opt != nil {
			opt(s)
		}
	}
	if !validSQLIdent.MatchString(s.table) {
		return nil, fmt.Errorf("%w: %q", ErrInvalidTableName, s.table)
	}
	return s, nil
}

func (s *SQLExecutionStore) ph(index int) string {
	if s.placeholder == PlaceholderDollar {
		return fmt.Sprintf("$%d", index)
	}
	return "?"
}

// Save upserts rec into the SQL executions table.
func (s *SQLExecutionStore) Save(ctx context.Context, rec ExecutionRecord) error {
	if ctx == nil {
		ctx = context.Background()
	}
	if strings.TrimSpace(rec.RunID) == "" {
		return fmt.Errorf("%w: empty run_id", ErrInvalidTask)
	}

	var finishedAt sql.NullTime
	if !rec.FinishedAt.IsZero() {
		finishedAt = sql.NullTime{Time: rec.FinishedAt.UTC(), Valid: true}
	}
	var nextRunAt sql.NullTime
	if !rec.NextRunAt.IsZero() {
		nextRunAt = sql.NullTime{Time: rec.NextRunAt.UTC(), Valid: true}
	}

	updateQuery := fmt.Sprintf(
		`UPDATE %s SET task_name = %s, expression = %s, status = %s, started_at = %s, finished_at = %s, duration_ns = %s, attempt = %s, error = %s, output = %s, next_run_at = %s WHERE run_id = %s`,
		s.table,
		s.ph(1), s.ph(2), s.ph(3), s.ph(4), s.ph(5), s.ph(6), s.ph(7), s.ph(8), s.ph(9), s.ph(10), s.ph(11),
	)
	res, err := s.db.ExecContext(ctx, updateQuery,
		rec.TaskName,
		rec.Expression,
		string(rec.Status),
		rec.StartedAt.UTC(),
		finishedAt,
		int64(rec.Duration),
		rec.Attempt,
		rec.Error,
		rec.Output,
		nextRunAt,
		rec.RunID,
	)
	if err != nil {
		return err
	}
	if rows, err := res.RowsAffected(); err == nil && rows > 0 {
		return nil
	}

	insertQuery := fmt.Sprintf(
		`INSERT INTO %s (run_id, task_name, expression, status, started_at, finished_at, duration_ns, attempt, error, output, next_run_at) VALUES (%s, %s, %s, %s, %s, %s, %s, %s, %s, %s, %s)`,
		s.table,
		s.ph(1), s.ph(2), s.ph(3), s.ph(4), s.ph(5), s.ph(6), s.ph(7), s.ph(8), s.ph(9), s.ph(10), s.ph(11),
	)
	_, err = s.db.ExecContext(ctx, insertQuery,
		rec.RunID,
		rec.TaskName,
		rec.Expression,
		string(rec.Status),
		rec.StartedAt.UTC(),
		finishedAt,
		int64(rec.Duration),
		rec.Attempt,
		rec.Error,
		rec.Output,
		nextRunAt,
	)
	return err
}

// Get retrieves a single ExecutionRecord by RunID from SQL storage.
func (s *SQLExecutionStore) Get(ctx context.Context, runID string) (ExecutionRecord, error) {
	if ctx == nil {
		ctx = context.Background()
	}

	query := fmt.Sprintf(
		`SELECT run_id, task_name, expression, status, started_at, finished_at, duration_ns, attempt, error, output, next_run_at FROM %s WHERE run_id = %s`,
		s.table,
		s.ph(1),
	)
	row := s.db.QueryRowContext(ctx, query, runID)
	rec, err := scanExecutionRecord(row)
	if errors.Is(err, sql.ErrNoRows) {
		return ExecutionRecord{}, ErrRunNotFound
	}
	return rec, err
}

// List queries execution records matching filter, ordered by started_at DESC.
func (s *SQLExecutionStore) List(ctx context.Context, filter RunFilter) ([]ExecutionRecord, error) {
	if ctx == nil {
		ctx = context.Background()
	}

	var (
		clauses []string
		args    []any
	)
	nextArg := func(v any) string {
		args = append(args, v)
		return s.ph(len(args))
	}

	if filter.TaskName != "" {
		clauses = append(clauses, "task_name = "+nextArg(filter.TaskName))
	}
	if filter.Status != "" {
		clauses = append(clauses, "status = "+nextArg(string(filter.Status)))
	}
	if !filter.Since.IsZero() {
		clauses = append(clauses, "started_at >= "+nextArg(filter.Since.UTC()))
	}
	if !filter.Until.IsZero() {
		clauses = append(clauses, "started_at <= "+nextArg(filter.Until.UTC()))
	}

	var sb strings.Builder
	fmt.Fprintf(&sb, "SELECT run_id, task_name, expression, status, started_at, finished_at, duration_ns, attempt, error, output, next_run_at FROM %s", s.table)
	if len(clauses) > 0 {
		sb.WriteString(" WHERE ")
		sb.WriteString(strings.Join(clauses, " AND "))
	}
	sb.WriteString(" ORDER BY started_at DESC")
	if filter.Limit > 0 {
		sb.WriteString(" LIMIT ")
		sb.WriteString(nextArg(filter.Limit))
	}
	if filter.Offset > 0 {
		sb.WriteString(" OFFSET ")
		sb.WriteString(nextArg(filter.Offset))
	}

	rows, err := s.db.QueryContext(ctx, sb.String(), args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var result []ExecutionRecord
	for rows.Next() {
		rec, err := scanExecutionRecord(rows)
		if err != nil {
			return nil, err
		}
		result = append(result, rec)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if result == nil {
		result = []ExecutionRecord{}
	}
	return result, nil
}

// Stats aggregates execution statistics for taskName from SQL storage.
func (s *SQLExecutionStore) Stats(ctx context.Context, taskName string) (TaskStats, error) {
	if ctx == nil {
		ctx = context.Background()
	}

	records, err := s.List(ctx, RunFilter{TaskName: taskName})
	if err != nil {
		return TaskStats{}, err
	}

	stats := TaskStats{TaskName: taskName}
	var totalDuration time.Duration
	for _, rec := range records {
		if rec.Status == StatusRunning || rec.Status == StatusSkipped {
			continue
		}
		stats.TotalRuns++
		totalDuration += rec.Duration
		if rec.Duration > stats.MaxDuration {
			stats.MaxDuration = rec.Duration
		}
		switch rec.Status {
		case StatusSucceeded:
			stats.Succeeded++
		case StatusFailed:
			stats.Failed++
		case StatusPanicked:
			stats.Panicked++
		}
		if stats.LastError == "" && rec.Error != "" {
			stats.LastError = rec.Error
		}
	}

	if stats.TotalRuns > 0 {
		stats.SuccessRate = float64(stats.Succeeded) / float64(stats.TotalRuns)
		stats.AvgDuration = time.Duration(int64(totalDuration) / stats.TotalRuns)
	}
	return stats, nil
}

type rowScanner interface {
	Scan(dest ...any) error
}

func scanExecutionRecord(s rowScanner) (ExecutionRecord, error) {
	var (
		rec        ExecutionRecord
		status     string
		finishedAt sql.NullTime
		durationNS int64
		nextRunAt  sql.NullTime
	)
	if err := s.Scan(
		&rec.RunID,
		&rec.TaskName,
		&rec.Expression,
		&status,
		&rec.StartedAt,
		&finishedAt,
		&durationNS,
		&rec.Attempt,
		&rec.Error,
		&rec.Output,
		&nextRunAt,
	); err != nil {
		return ExecutionRecord{}, err
	}
	rec.Status = RunStatus(status)
	rec.Duration = time.Duration(durationNS)
	if finishedAt.Valid {
		rec.FinishedAt = finishedAt.Time
	}
	if nextRunAt.Valid {
		rec.NextRunAt = nextRunAt.Time
	}
	return rec, nil
}
