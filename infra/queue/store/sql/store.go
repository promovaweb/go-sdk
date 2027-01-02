package sqlstore

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"sync/atomic"
	"time"

	"github.com/promovaweb/go-sdk/infra/queue"
)

const (
	defaultTableName         = "gosdk_queue_jobs"
	defaultMaxAttempts       = 3
	defaultVisibilityTimeout = 5 * time.Minute

	statusPending    = "pending"
	statusProcessing = "processing"
	statusDead       = "dead"
)

var (
	// ErrNilDB is returned by New when db is nil.
	ErrNilDB = errors.New("queue/store/sql: nil database")

	// ErrInvalidTableName is returned by New when the table name is empty or
	// contains characters outside [a-zA-Z0-9_].
	ErrInvalidTableName = errors.New("queue/store/sql: invalid table name")

	// ErrInvalidDialect is returned by New when an unsupported Dialect is provided.
	ErrInvalidDialect = errors.New("queue/store/sql: invalid dialect")
)

var _ queue.Queue = (*Store)(nil)

// Option configures a Store.
type Option func(*config)

type config struct {
	dialect            Dialect
	tableName          string
	now                func() time.Time
	defaultMaxAttempts int
	visibilityTimeout  time.Duration
}

// WithDialect selects the SQL dialect used for placeholders, schema creation,
// and row locking. Defaults to DialectSQLite.
func WithDialect(d Dialect) Option {
	return func(c *config) {
		c.dialect = d
	}
}

// WithTableName sets the SQL table name used to persist jobs.
// Only ASCII letters, digits, and underscores ([a-zA-Z0-9_]) are allowed.
// Defaults to "gosdk_queue_jobs".
func WithTableName(name string) Option {
	return func(c *config) {
		c.tableName = name
	}
}

// WithClock overrides the clock function used for timestamps, delayed
// scheduling checks, and visibility timeout calculation.
func WithClock(fn func() time.Time) Option {
	return func(c *config) {
		if fn != nil {
			c.now = fn
		}
	}
}

// WithDefaultMaxAttempts sets the default MaxAttempts applied when Enqueue
// receives a job with MaxAttempts == 0. Non-positive values are ignored.
func WithDefaultMaxAttempts(n int) Option {
	return func(c *config) {
		if n > 0 {
			c.defaultMaxAttempts = n
		}
	}
}

// WithVisibilityTimeout sets how long a claimed job remains reserved before
// becoming eligible for redelivery by another worker. Non-positive values are
// ignored. Defaults to 5 minutes.
func WithVisibilityTimeout(d time.Duration) Option {
	return func(c *config) {
		if d > 0 {
			c.visibilityTimeout = d
		}
	}
}

// Stats reports the current count of jobs in each queue state.
type Stats struct {
	Pending    int64 `json:"pending"`
	Processing int64 `json:"processing"`
	Dead       int64 `json:"dead"`
}

// Store is a persistent database/sql implementation of queue.Queue compatible
// with PostgreSQL, SQLite, and MySQL.
type Store struct {
	db                 *sql.DB
	dialect            Dialect
	tableName          string
	now                func() time.Time
	defaultMaxAttempts int
	visibilityTimeout  time.Duration
	seq                atomic.Uint64
}

// New creates a new SQL-backed queue Store with the provided database handle
// and options.
func New(db *sql.DB, opts ...Option) (*Store, error) {
	if db == nil {
		return nil, ErrNilDB
	}

	cfg := config{
		dialect:            DialectSQLite,
		tableName:          defaultTableName,
		now:                time.Now,
		defaultMaxAttempts: defaultMaxAttempts,
		visibilityTimeout:  defaultVisibilityTimeout,
	}
	for _, opt := range opts {
		if opt != nil {
			opt(&cfg)
		}
	}

	if !cfg.dialect.Valid() {
		return nil, fmt.Errorf("%w: %q", ErrInvalidDialect, cfg.dialect)
	}
	if !isValidTableName(cfg.tableName) {
		return nil, fmt.Errorf("%w: %q", ErrInvalidTableName, cfg.tableName)
	}

	return &Store{
		db:                 db,
		dialect:            cfg.dialect,
		tableName:          cfg.tableName,
		now:                cfg.now,
		defaultMaxAttempts: cfg.defaultMaxAttempts,
		visibilityTimeout:  cfg.visibilityTimeout,
	}, nil
}

// Dialect returns the configured SQL dialect.
func (s *Store) Dialect() Dialect {
	return s.dialect
}

// TableName returns the validated SQL table name.
func (s *Store) TableName() string {
	return s.tableName
}

// EnsureSchema creates the jobs table and the (status, run_at) index if they
// do not already exist.
func (s *Store) EnsureSchema(ctx context.Context) error {
	ctx = normalizeContext(ctx)
	for _, stmt := range s.dialect.schemaStatements(s.tableName) {
		if _, err := s.db.ExecContext(ctx, stmt); err != nil {
			return fmt.Errorf("queue/store/sql: ensure schema: %w", err)
		}
	}
	return nil
}

// Enqueue validates, applies defaults, and persists a job in the SQL store.
func (s *Store) Enqueue(ctx context.Context, job queue.Job) (queue.Job, error) {
	ctx = normalizeContext(ctx)
	if err := ctx.Err(); err != nil {
		return queue.Job{}, err
	}

	cloned := job.Clone()
	cloned.Type = strings.TrimSpace(cloned.Type)
	if err := cloned.Validate(); err != nil {
		return queue.Job{}, err
	}

	now := s.now().UTC()
	if strings.TrimSpace(cloned.ID) == "" {
		cloned.ID = s.nextJobID()
	}
	if cloned.MaxAttempts == 0 {
		cloned.MaxAttempts = s.defaultMaxAttempts
	}
	if cloned.CreatedAt.IsZero() {
		cloned.CreatedAt = now
	} else {
		cloned.CreatedAt = cloned.CreatedAt.UTC()
	}
	if cloned.RunAt.IsZero() {
		cloned.RunAt = now
	} else {
		cloned.RunAt = cloned.RunAt.UTC()
	}

	metaJSON, err := encodeMetadata(cloned.Metadata)
	if err != nil {
		return queue.Job{}, fmt.Errorf("queue/store/sql: encode metadata: %w", err)
	}

	query := s.dialect.rebind(fmt.Sprintf(
		`INSERT INTO %s (id, type, tenant_id, payload, metadata, status, attempts, max_attempts, run_at, created_at, locked_until, last_error) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		s.tableName,
	))

	_, err = s.db.ExecContext(
		ctx,
		query,
		cloned.ID,
		cloned.Type,
		cloned.TenantID,
		string(cloned.Payload),
		metaJSON,
		statusPending,
		cloned.Attempts,
		cloned.MaxAttempts,
		cloned.RunAt.UnixNano(),
		cloned.CreatedAt.UnixNano(),
		int64(0),
		cloned.LastError,
	)
	if err != nil {
		return queue.Job{}, fmt.Errorf("queue/store/sql: enqueue: %w", err)
	}

	return cloned.Clone(), nil
}

// Dequeue atomically claims the earliest ready job (or a processing job whose
// visibility timeout has expired), increments Attempts, sets locked_until, and
// returns the claimed job. When no job is ready, it returns (nil, queue.ErrEmpty).
func (s *Store) Dequeue(ctx context.Context) (*queue.Job, error) {
	ctx = normalizeContext(ctx)
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, fmt.Errorf("queue/store/sql: begin dequeue tx: %w", err)
	}
	defer func() {
		_ = tx.Rollback()
	}()

	now := s.now().UTC()
	nowNano := now.UnixNano()
	lockedUntil := now.Add(s.visibilityTimeout).UnixNano()

	selectQuery := s.dialect.rebind(fmt.Sprintf(
		`SELECT id, type, tenant_id, payload, metadata, attempts, max_attempts, run_at, created_at, last_error FROM %s WHERE (status = ? AND run_at <= ?) OR (status = ? AND locked_until > 0 AND locked_until <= ?) ORDER BY run_at ASC, created_at ASC LIMIT 1%s`,
		s.tableName,
		s.dialect.lockClause(),
	))

	var (
		job         queue.Job
		payloadStr  string
		metaStr     string
		runAtNano   int64
		createdNano int64
	)

	err = tx.QueryRowContext(ctx, selectQuery, statusPending, nowNano, statusProcessing, nowNano).Scan(
		&job.ID,
		&job.Type,
		&job.TenantID,
		&payloadStr,
		&metaStr,
		&job.Attempts,
		&job.MaxAttempts,
		&runAtNano,
		&createdNano,
		&job.LastError,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, queue.ErrEmpty
	}
	if err != nil {
		return nil, fmt.Errorf("queue/store/sql: select next job: %w", err)
	}

	if payloadStr != "" {
		job.Payload = json.RawMessage(payloadStr)
	}
	meta, err := decodeMetadata(metaStr)
	if err != nil {
		return nil, fmt.Errorf("queue/store/sql: decode metadata: %w", err)
	}
	job.Metadata = meta
	job.RunAt = time.Unix(0, runAtNano).UTC()
	job.CreatedAt = time.Unix(0, createdNano).UTC()
	job.Attempts++

	updateQuery := s.dialect.rebind(fmt.Sprintf(
		`UPDATE %s SET status = ?, attempts = ?, locked_until = ? WHERE id = ?`,
		s.tableName,
	))
	if _, err := tx.ExecContext(ctx, updateQuery, statusProcessing, job.Attempts, lockedUntil, job.ID); err != nil {
		return nil, fmt.Errorf("queue/store/sql: claim job: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("queue/store/sql: commit dequeue tx: %w", err)
	}

	out := job.Clone()
	return &out, nil
}

// Ack marks an in-flight job as completed and deletes it from the table.
func (s *Store) Ack(ctx context.Context, jobID string) error {
	ctx = normalizeContext(ctx)
	if err := ctx.Err(); err != nil {
		return err
	}

	query := s.dialect.rebind(fmt.Sprintf(
		`DELETE FROM %s WHERE id = ? AND status = ?`,
		s.tableName,
	))
	res, err := s.db.ExecContext(ctx, query, jobID, statusProcessing)
	if err != nil {
		return fmt.Errorf("queue/store/sql: ack: %w", err)
	}
	affected, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("queue/store/sql: ack rows affected: %w", err)
	}
	if affected == 0 {
		return fmt.Errorf("%w: %s", queue.ErrJobNotFound, jobID)
	}
	return nil
}

// Nack records a failed attempt for an in-flight job. When Attempts has reached
// MaxAttempts (or when cause wraps queue.ErrUnknownHandler), the job is moved
// to status "dead"; otherwise it is rescheduled as "pending" at retryAt.
func (s *Store) Nack(ctx context.Context, jobID string, retryAt time.Time, cause error) error {
	ctx = normalizeContext(ctx)
	if err := ctx.Err(); err != nil {
		return err
	}

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("queue/store/sql: begin nack tx: %w", err)
	}
	defer func() {
		_ = tx.Rollback()
	}()

	selectQuery := s.dialect.rebind(fmt.Sprintf(
		`SELECT attempts, max_attempts, last_error FROM %s WHERE id = ? AND status = ?`,
		s.tableName,
	))

	var (
		attempts    int
		maxAttempts int
		lastErr     string
	)
	err = tx.QueryRowContext(ctx, selectQuery, jobID, statusProcessing).Scan(&attempts, &maxAttempts, &lastErr)
	if errors.Is(err, sql.ErrNoRows) {
		return fmt.Errorf("%w: %s", queue.ErrJobNotFound, jobID)
	}
	if err != nil {
		return fmt.Errorf("queue/store/sql: load job for nack: %w", err)
	}

	if cause != nil {
		lastErr = cause.Error()
	}

	if attempts >= maxAttempts || errors.Is(cause, queue.ErrUnknownHandler) {
		deadQuery := s.dialect.rebind(fmt.Sprintf(
			`UPDATE %s SET status = ?, locked_until = ?, last_error = ? WHERE id = ? AND status = ?`,
			s.tableName,
		))
		if _, err := tx.ExecContext(ctx, deadQuery, statusDead, int64(0), lastErr, jobID, statusProcessing); err != nil {
			return fmt.Errorf("queue/store/sql: move job to dead: %w", err)
		}
	} else {
		if retryAt.IsZero() {
			retryAt = s.now().UTC()
		} else {
			retryAt = retryAt.UTC()
		}
		retryQuery := s.dialect.rebind(fmt.Sprintf(
			`UPDATE %s SET status = ?, run_at = ?, locked_until = ?, last_error = ? WHERE id = ? AND status = ?`,
			s.tableName,
		))
		if _, err := tx.ExecContext(ctx, retryQuery, statusPending, retryAt.UnixNano(), int64(0), lastErr, jobID, statusProcessing); err != nil {
			return fmt.Errorf("queue/store/sql: reschedule job: %w", err)
		}
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("queue/store/sql: commit nack tx: %w", err)
	}
	return nil
}

// DeadLetters returns a snapshot of all jobs currently in status "dead".
func (s *Store) DeadLetters(ctx context.Context) ([]queue.Job, error) {
	ctx = normalizeContext(ctx)
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	query := s.dialect.rebind(fmt.Sprintf(
		`SELECT id, type, tenant_id, payload, metadata, attempts, max_attempts, run_at, created_at, last_error FROM %s WHERE status = ? ORDER BY created_at ASC, id ASC`,
		s.tableName,
	))
	rows, err := s.db.QueryContext(ctx, query, statusDead)
	if err != nil {
		return nil, fmt.Errorf("queue/store/sql: query dead letters: %w", err)
	}
	defer rows.Close()

	jobs := make([]queue.Job, 0)
	for rows.Next() {
		var (
			job         queue.Job
			payloadStr  string
			metaStr     string
			runAtNano   int64
			createdNano int64
		)
		if err := rows.Scan(
			&job.ID,
			&job.Type,
			&job.TenantID,
			&payloadStr,
			&metaStr,
			&job.Attempts,
			&job.MaxAttempts,
			&runAtNano,
			&createdNano,
			&job.LastError,
		); err != nil {
			return nil, fmt.Errorf("queue/store/sql: scan dead letter: %w", err)
		}
		if payloadStr != "" {
			job.Payload = json.RawMessage(payloadStr)
		}
		meta, err := decodeMetadata(metaStr)
		if err != nil {
			return nil, fmt.Errorf("queue/store/sql: decode dead letter metadata: %w", err)
		}
		job.Metadata = meta
		job.RunAt = time.Unix(0, runAtNano).UTC()
		job.CreatedAt = time.Unix(0, createdNano).UTC()
		jobs = append(jobs, job.Clone())
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("queue/store/sql: iterate dead letters: %w", err)
	}

	return jobs, nil
}

// RequeueDead moves a dead-lettered job back to "pending", resetting its
// attempts, lock expiration, and last error, and scheduling it to run now.
func (s *Store) RequeueDead(ctx context.Context, jobID string) error {
	ctx = normalizeContext(ctx)
	if err := ctx.Err(); err != nil {
		return err
	}

	nowNano := s.now().UTC().UnixNano()
	query := s.dialect.rebind(fmt.Sprintf(
		`UPDATE %s SET status = ?, attempts = ?, run_at = ?, locked_until = ?, last_error = ? WHERE id = ? AND status = ?`,
		s.tableName,
	))
	res, err := s.db.ExecContext(ctx, query, statusPending, 0, nowNano, int64(0), "", jobID, statusDead)
	if err != nil {
		return fmt.Errorf("queue/store/sql: requeue dead job: %w", err)
	}
	affected, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("queue/store/sql: requeue dead rows affected: %w", err)
	}
	if affected == 0 {
		return fmt.Errorf("%w: %s", queue.ErrJobNotFound, jobID)
	}
	return nil
}

// Stats returns the current count of pending, processing, and dead jobs.
func (s *Store) Stats(ctx context.Context) (Stats, error) {
	ctx = normalizeContext(ctx)
	if err := ctx.Err(); err != nil {
		return Stats{}, err
	}

	query := fmt.Sprintf(`SELECT status, COUNT(*) FROM %s GROUP BY status`, s.tableName)
	rows, err := s.db.QueryContext(ctx, query)
	if err != nil {
		return Stats{}, fmt.Errorf("queue/store/sql: stats: %w", err)
	}
	defer rows.Close()

	var stats Stats
	for rows.Next() {
		var (
			status string
			count  int64
		)
		if err := rows.Scan(&status, &count); err != nil {
			return Stats{}, fmt.Errorf("queue/store/sql: scan stats: %w", err)
		}
		switch status {
		case statusPending:
			stats.Pending = count
		case statusProcessing:
			stats.Processing = count
		case statusDead:
			stats.Dead = count
		}
	}
	if err := rows.Err(); err != nil {
		return Stats{}, fmt.Errorf("queue/store/sql: iterate stats: %w", err)
	}
	return stats, nil
}

func (s *Store) nextJobID() string {
	var buf [8]byte
	if _, err := rand.Read(buf[:]); err == nil {
		return "job_" + hex.EncodeToString(buf[:])
	}
	return fmt.Sprintf("job_%d_%d", s.now().UnixNano(), s.seq.Add(1))
}

func isValidTableName(name string) bool {
	if name == "" {
		return false
	}
	for i := range len(name) {
		c := name[i]
		isLetter := (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z')
		isDigit := c >= '0' && c <= '9'
		if !isLetter && !isDigit && c != '_' {
			return false
		}
	}
	return true
}

func encodeMetadata(meta map[string]string) (string, error) {
	if len(meta) == 0 {
		return "", nil
	}
	b, err := json.Marshal(meta)
	if err != nil {
		return "", err
	}
	return string(b), nil
}

func decodeMetadata(raw string) (map[string]string, error) {
	if strings.TrimSpace(raw) == "" {
		return nil, nil
	}
	var meta map[string]string
	if err := json.Unmarshal([]byte(raw), &meta); err != nil {
		return nil, err
	}
	return meta, nil
}

func normalizeContext(ctx context.Context) context.Context {
	if ctx == nil {
		return context.Background()
	}
	return ctx
}
