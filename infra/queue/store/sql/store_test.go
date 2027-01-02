package sqlstore_test

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/promovaweb/go-sdk/infra/queue"
	sqlstore "github.com/promovaweb/go-sdk/infra/queue/store/sql"
)

// --- In-memory database/sql/driver for 100% offline, zero-CGO testing ---

type memRow struct {
	id          string
	jobType     string
	tenantID    string
	payload     string
	metadata    string
	status      string
	attempts    int64
	maxAttempts int64
	runAt       int64
	createdAt   int64
	lockedUntil int64
	lastError   string
}

type memDB struct {
	mu      sync.Mutex
	tables  map[string]map[string]*memRow
	indexes map[string]bool
	queries []string
}

func newMemDB() *memDB {
	return &memDB{
		tables:  make(map[string]map[string]*memRow),
		indexes: make(map[string]bool),
	}
}

func (m *memDB) recordedQueries() []string {
	m.mu.Lock()
	defer m.mu.Unlock()
	return slices.Clone(m.queries)
}

func (m *memDB) record(query string) {
	m.queries = append(m.queries, query)
}

type memConnector struct {
	db *memDB
}

func (c *memConnector) Connect(context.Context) (driver.Conn, error) {
	return &memConn{db: c.db}, nil
}

func (c *memConnector) Driver() driver.Driver {
	return memDriver{}
}

type memDriver struct{}

func (memDriver) Open(string) (driver.Conn, error) {
	return nil, errors.New("use sql.OpenDB with memConnector")
}

type memConn struct {
	db   *memDB
	inTx bool
}

func (c *memConn) Prepare(string) (driver.Stmt, error) {
	return nil, errors.New("prepare not used")
}

func (c *memConn) Close() error {
	return nil
}

func (c *memConn) Begin() (driver.Tx, error) {
	return c.BeginTx(context.Background(), driver.TxOptions{})
}

func (c *memConn) BeginTx(context.Context, driver.TxOptions) (driver.Tx, error) {
	c.db.mu.Lock()
	c.inTx = true
	return &memTx{conn: c}, nil
}

type memTx struct {
	conn *memConn
	done bool
}

func (t *memTx) Commit() error {
	if !t.done {
		t.done = true
		t.conn.inTx = false
		t.conn.db.mu.Unlock()
	}
	return nil
}

func (t *memTx) Rollback() error {
	if !t.done {
		t.done = true
		t.conn.inTx = false
		t.conn.db.mu.Unlock()
	}
	return nil
}

func (c *memConn) lock() func() {
	if c.inTx {
		return func() {}
	}
	c.db.mu.Lock()
	return c.db.mu.Unlock
}

func (c *memConn) ExecContext(ctx context.Context, query string, args []driver.NamedValue) (driver.Result, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	unlock := c.lock()
	defer unlock()

	c.db.record(query)
	trimmed := strings.TrimSpace(query)

	switch {
	case strings.HasPrefix(trimmed, "CREATE TABLE IF NOT EXISTS "):
		table := extractAfter(trimmed, "CREATE TABLE IF NOT EXISTS ")
		if _, ok := c.db.tables[table]; !ok {
			c.db.tables[table] = make(map[string]*memRow)
		}
		if strings.Contains(trimmed, "INDEX ") {
			c.db.indexes[table+"_inline"] = true
		}
		return driver.RowsAffected(0), nil

	case strings.HasPrefix(trimmed, "CREATE INDEX IF NOT EXISTS "):
		idx := extractAfter(trimmed, "CREATE INDEX IF NOT EXISTS ")
		c.db.indexes[idx] = true
		return driver.RowsAffected(0), nil

	case strings.HasPrefix(trimmed, "INSERT INTO "):
		table := extractAfter(trimmed, "INSERT INTO ")
		rows, ok := c.db.tables[table]
		if !ok {
			return nil, fmt.Errorf("table %s does not exist", table)
		}
		id := asString(args[0].Value)
		if _, exists := rows[id]; exists {
			return nil, fmt.Errorf("duplicate primary key: %s", id)
		}
		rows[id] = &memRow{
			id:          id,
			jobType:     asString(args[1].Value),
			tenantID:    asString(args[2].Value),
			payload:     asString(args[3].Value),
			metadata:    asString(args[4].Value),
			status:      asString(args[5].Value),
			attempts:    asInt64(args[6].Value),
			maxAttempts: asInt64(args[7].Value),
			runAt:       asInt64(args[8].Value),
			createdAt:   asInt64(args[9].Value),
			lockedUntil: asInt64(args[10].Value),
			lastError:   asString(args[11].Value),
		}
		return driver.RowsAffected(1), nil

	case strings.HasPrefix(trimmed, "DELETE FROM "):
		table := extractAfter(trimmed, "DELETE FROM ")
		rows, ok := c.db.tables[table]
		if !ok {
			return nil, fmt.Errorf("table %s does not exist", table)
		}
		id := asString(args[0].Value)
		status := asString(args[1].Value)
		row, exists := rows[id]
		if !exists || row.status != status {
			return driver.RowsAffected(0), nil
		}
		delete(rows, id)
		return driver.RowsAffected(1), nil

	case strings.HasPrefix(trimmed, "UPDATE "):
		table := extractAfter(trimmed, "UPDATE ")
		rows, ok := c.db.tables[table]
		if !ok {
			return nil, fmt.Errorf("table %s does not exist", table)
		}
		switch {
		// Claim in Dequeue: SET status = ?, attempts = ?, locked_until = ? WHERE id = ?
		case strings.Contains(trimmed, "SET status = ") && strings.Contains(trimmed, "attempts = ") && strings.Contains(trimmed, "locked_until = ") && !strings.Contains(trimmed, "run_at = "):
			id := asString(args[3].Value)
			row, exists := rows[id]
			if !exists {
				return driver.RowsAffected(0), nil
			}
			row.status = asString(args[0].Value)
			row.attempts = asInt64(args[1].Value)
			row.lockedUntil = asInt64(args[2].Value)
			return driver.RowsAffected(1), nil

		// RequeueDead: SET status = ?, attempts = ?, run_at = ?, locked_until = ?, last_error = ? WHERE id = ? AND status = ?
		case strings.Contains(trimmed, "attempts = ") && strings.Contains(trimmed, "run_at = ") && strings.Contains(trimmed, "last_error = "):
			id := asString(args[5].Value)
			expectedStatus := asString(args[6].Value)
			row, exists := rows[id]
			if !exists || row.status != expectedStatus {
				return driver.RowsAffected(0), nil
			}
			row.status = asString(args[0].Value)
			row.attempts = asInt64(args[1].Value)
			row.runAt = asInt64(args[2].Value)
			row.lockedUntil = asInt64(args[3].Value)
			row.lastError = asString(args[4].Value)
			return driver.RowsAffected(1), nil

		// Nack reschedule: SET status = ?, run_at = ?, locked_until = ?, last_error = ? WHERE id = ? AND status = ?
		case strings.Contains(trimmed, "run_at = ") && strings.Contains(trimmed, "last_error = "):
			id := asString(args[4].Value)
			expectedStatus := asString(args[5].Value)
			row, exists := rows[id]
			if !exists || row.status != expectedStatus {
				return driver.RowsAffected(0), nil
			}
			row.status = asString(args[0].Value)
			row.runAt = asInt64(args[1].Value)
			row.lockedUntil = asInt64(args[2].Value)
			row.lastError = asString(args[3].Value)
			return driver.RowsAffected(1), nil

		// Nack dead: SET status = ?, locked_until = ?, last_error = ? WHERE id = ? AND status = ?
		case strings.Contains(trimmed, "locked_until = ") && strings.Contains(trimmed, "last_error = "):
			id := asString(args[3].Value)
			expectedStatus := asString(args[4].Value)
			row, exists := rows[id]
			if !exists || row.status != expectedStatus {
				return driver.RowsAffected(0), nil
			}
			row.status = asString(args[0].Value)
			row.lockedUntil = asInt64(args[1].Value)
			row.lastError = asString(args[2].Value)
			return driver.RowsAffected(1), nil
		}
	}

	return nil, fmt.Errorf("unsupported exec query: %s", query)
}

func (c *memConn) QueryContext(ctx context.Context, query string, args []driver.NamedValue) (driver.Rows, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	unlock := c.lock()
	defer unlock()

	c.db.record(query)
	trimmed := strings.TrimSpace(query)
	table := extractTableFromSelect(trimmed)
	rows, ok := c.db.tables[table]
	if !ok {
		return nil, fmt.Errorf("table %s does not exist", table)
	}

	switch {
	// Stats: SELECT status, COUNT(*) FROM table GROUP BY status
	case strings.HasPrefix(trimmed, "SELECT status, COUNT(*)"):
		counts := make(map[string]int64)
		for _, r := range rows {
			counts[r.status]++
		}
		var data [][]driver.Value
		for status, cnt := range counts {
			data = append(data, []driver.Value{status, cnt})
		}
		return &memRows{cols: []string{"status", "count"}, data: data}, nil

	// Nack load: SELECT attempts, max_attempts, last_error FROM table WHERE id = ? AND status = ?
	case strings.HasPrefix(trimmed, "SELECT attempts, max_attempts, last_error"):
		id := asString(args[0].Value)
		status := asString(args[1].Value)
		var data [][]driver.Value
		if r, exists := rows[id]; exists && r.status == status {
			data = append(data, []driver.Value{r.attempts, r.maxAttempts, r.lastError})
		}
		return &memRows{cols: []string{"attempts", "max_attempts", "last_error"}, data: data}, nil

	// Dequeue: SELECT ... WHERE (status = ? AND run_at <= ?) OR (status = ? AND locked_until > 0 AND locked_until <= ?)
	case strings.Contains(trimmed, "locked_until > 0"):
		pendingStatus := asString(args[0].Value)
		nowNano := asInt64(args[1].Value)
		processingStatus := asString(args[2].Value)
		nowNano2 := asInt64(args[3].Value)

		var candidates []*memRow
		for _, r := range rows {
			readyPending := r.status == pendingStatus && r.runAt <= nowNano
			expiredLock := r.status == processingStatus && r.lockedUntil > 0 && r.lockedUntil <= nowNano2
			if readyPending || expiredLock {
				candidates = append(candidates, r)
			}
		}
		slices.SortFunc(candidates, func(a, b *memRow) int {
			if a.runAt != b.runAt {
				if a.runAt < b.runAt {
					return -1
				}
				return 1
			}
			if a.createdAt != b.createdAt {
				if a.createdAt < b.createdAt {
					return -1
				}
				return 1
			}
			return strings.Compare(a.id, b.id)
		})
		var data [][]driver.Value
		if len(candidates) > 0 {
			data = append(data, jobRowValues(candidates[0]))
		}
		return &memRows{cols: jobColumns, data: data}, nil

	// DeadLetters: SELECT ... WHERE status = ? ORDER BY created_at ASC, id ASC
	case strings.Contains(trimmed, "ORDER BY created_at ASC, id ASC"):
		status := asString(args[0].Value)
		var matched []*memRow
		for _, r := range rows {
			if r.status == status {
				matched = append(matched, r)
			}
		}
		slices.SortFunc(matched, func(a, b *memRow) int {
			if a.createdAt != b.createdAt {
				if a.createdAt < b.createdAt {
					return -1
				}
				return 1
			}
			return strings.Compare(a.id, b.id)
		})
		data := make([][]driver.Value, 0, len(matched))
		for _, r := range matched {
			data = append(data, jobRowValues(r))
		}
		return &memRows{cols: jobColumns, data: data}, nil
	}

	return nil, fmt.Errorf("unsupported query: %s", query)
}

var jobColumns = []string{
	"id", "type", "tenant_id", "payload", "metadata",
	"attempts", "max_attempts", "run_at", "created_at", "last_error",
}

func jobRowValues(r *memRow) []driver.Value {
	return []driver.Value{
		r.id, r.jobType, r.tenantID, r.payload, r.metadata,
		r.attempts, r.maxAttempts, r.runAt, r.createdAt, r.lastError,
	}
}

type memRows struct {
	cols []string
	data [][]driver.Value
	idx  int
}

func (r *memRows) Columns() []string { return r.cols }
func (r *memRows) Close() error      { return nil }
func (r *memRows) Next(dest []driver.Value) error {
	if r.idx >= len(r.data) {
		return io.EOF
	}
	copy(dest, r.data[r.idx])
	r.idx++
	return nil
}

func extractAfter(s, prefix string) string {
	rest := strings.TrimSpace(strings.TrimPrefix(s, prefix))
	fields := strings.FieldsFunc(rest, func(r rune) bool {
		return r == ' ' || r == '\t' || r == '\n' || r == '('
	})
	if len(fields) == 0 {
		return ""
	}
	return fields[0]
}

func extractTableFromSelect(s string) string {
	_, after, ok := strings.Cut(s, " FROM ")
	if !ok {
		return ""
	}
	fields := strings.Fields(after)
	if len(fields) == 0 {
		return ""
	}
	return fields[0]
}

func asString(v any) string {
	if s, ok := v.(string); ok {
		return s
	}
	return fmt.Sprint(v)
}

func asInt64(v any) int64 {
	switch n := v.(type) {
	case int64:
		return n
	case int:
		return int64(n)
	default:
		return 0
	}
}

func openTestDB(t *testing.T) (*sql.DB, *memDB) {
	t.Helper()
	mdb := newMemDB()
	db := sql.OpenDB(&memConnector{db: mdb})
	t.Cleanup(func() {
		_ = db.Close()
	})
	return db, mdb
}

// --- Tests ---

func TestNewValidation(t *testing.T) {
	db, _ := openTestDB(t)

	if _, err := sqlstore.New(nil); !errors.Is(err, sqlstore.ErrNilDB) {
		t.Fatalf("expected ErrNilDB, got %v", err)
	}

	if _, err := sqlstore.New(db, sqlstore.WithDialect(sqlstore.Dialect("oracle"))); !errors.Is(err, sqlstore.ErrInvalidDialect) {
		t.Fatalf("expected ErrInvalidDialect, got %v", err)
	}

	badTables := []string{"", "jobs; DROP TABLE users", "my-jobs", "public.jobs", "jobs table"}
	for _, tbl := range badTables {
		if _, err := sqlstore.New(db, sqlstore.WithTableName(tbl)); !errors.Is(err, sqlstore.ErrInvalidTableName) {
			t.Fatalf("table %q: expected ErrInvalidTableName, got %v", tbl, err)
		}
	}

	store, err := sqlstore.New(db, sqlstore.WithTableName("custom_jobs_2027"), sqlstore.WithDialect(sqlstore.DialectPostgres))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if store.TableName() != "custom_jobs_2027" {
		t.Fatalf("expected table custom_jobs_2027, got %s", store.TableName())
	}
	if store.Dialect() != sqlstore.DialectPostgres {
		t.Fatalf("expected postgres dialect, got %s", store.Dialect())
	}
}

func TestEnsureSchemaAndDialects(t *testing.T) {
	tests := []struct {
		name              string
		dialect           sqlstore.Dialect
		wantPlaceholder   string
		wantLockClause    bool
		wantSeparateIndex bool
	}{
		{
			name:              "sqlite",
			dialect:           sqlstore.DialectSQLite,
			wantPlaceholder:   "?",
			wantLockClause:    false,
			wantSeparateIndex: true,
		},
		{
			name:              "postgres",
			dialect:           sqlstore.DialectPostgres,
			wantPlaceholder:   "$1",
			wantLockClause:    true,
			wantSeparateIndex: true,
		},
		{
			name:              "mysql",
			dialect:           sqlstore.DialectMySQL,
			wantPlaceholder:   "?",
			wantLockClause:    true,
			wantSeparateIndex: false,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			db, mdb := openTestDB(t)
			now := time.Date(2027, 1, 1, 10, 0, 0, 0, time.UTC)

			store, err := sqlstore.New(
				db,
				sqlstore.WithDialect(tc.dialect),
				sqlstore.WithTableName("test_queue_jobs"),
				sqlstore.WithClock(func() time.Time { return now }),
			)
			if err != nil {
				t.Fatalf("New failed: %v", err)
			}

			// EnsureSchema must be idempotent.
			if err := store.EnsureSchema(t.Context()); err != nil {
				t.Fatalf("EnsureSchema #1 failed: %v", err)
			}
			if err := store.EnsureSchema(t.Context()); err != nil {
				t.Fatalf("EnsureSchema #2 failed: %v", err)
			}

			enqueued, err := store.Enqueue(t.Context(), queue.Job{
				Type:    "email.send",
				Payload: json.RawMessage(`{"to":"dev@example.com"}`),
			})
			if err != nil {
				t.Fatalf("Enqueue failed: %v", err)
			}

			claimed, err := store.Dequeue(t.Context())
			if err != nil {
				t.Fatalf("Dequeue failed: %v", err)
			}
			if claimed.ID != enqueued.ID {
				t.Fatalf("expected %s, got %s", enqueued.ID, claimed.ID)
			}

			if err := store.Ack(t.Context(), claimed.ID); err != nil {
				t.Fatalf("Ack failed: %v", err)
			}

			queries := mdb.recordedQueries()
			var sawCreateTable, sawCreateIndex, sawInsertPlaceholder, sawSelectLock bool
			for _, q := range queries {
				if strings.HasPrefix(q, "CREATE TABLE IF NOT EXISTS test_queue_jobs") {
					sawCreateTable = true
					if !tc.wantSeparateIndex && !strings.Contains(q, "INDEX idx_test_queue_jobs_status_run_at (status, run_at)") {
						t.Fatalf("mysql schema missing inline index: %s", q)
					}
				}
				if strings.HasPrefix(q, "CREATE INDEX IF NOT EXISTS idx_test_queue_jobs_status_run_at") {
					sawCreateIndex = true
				}
				if strings.HasPrefix(q, "INSERT INTO test_queue_jobs") && strings.Contains(q, tc.wantPlaceholder) {
					sawInsertPlaceholder = true
					if tc.dialect == sqlstore.DialectPostgres && strings.Contains(q, "?") {
						t.Fatalf("postgres query must not contain '?': %s", q)
					}
				}
				if strings.Contains(q, "locked_until > 0") {
					if strings.Contains(q, "FOR UPDATE SKIP LOCKED") {
						sawSelectLock = true
					}
				}
			}

			if !sawCreateTable {
				t.Fatal("expected CREATE TABLE statement")
			}
			if tc.wantSeparateIndex != sawCreateIndex {
				t.Fatalf("wantSeparateIndex=%v, sawCreateIndex=%v", tc.wantSeparateIndex, sawCreateIndex)
			}
			if !sawInsertPlaceholder {
				t.Fatalf("expected INSERT with placeholder %q", tc.wantPlaceholder)
			}
			if tc.wantLockClause != sawSelectLock {
				t.Fatalf("wantLockClause=%v, sawSelectLock=%v", tc.wantLockClause, sawSelectLock)
			}
		})
	}
}

func TestLifecycleDelayRetryDeadLetterRequeueAndStats(t *testing.T) {
	db, _ := openTestDB(t)
	now := time.Date(2027, 1, 1, 12, 0, 0, 0, time.UTC)

	store, err := sqlstore.New(
		db,
		sqlstore.WithDialect(sqlstore.DialectPostgres),
		sqlstore.WithClock(func() time.Time { return now }),
		sqlstore.WithDefaultMaxAttempts(2),
		sqlstore.WithVisibilityTimeout(30*time.Second),
	)
	if err != nil {
		t.Fatalf("New failed: %v", err)
	}
	if err := store.EnsureSchema(t.Context()); err != nil {
		t.Fatalf("EnsureSchema failed: %v", err)
	}

	// Invalid job validation.
	if _, err := store.Enqueue(t.Context(), queue.Job{}); !errors.Is(err, queue.ErrInvalidJob) {
		t.Fatalf("expected ErrInvalidJob, got %v", err)
	}

	// Enqueue delayed job.
	job, err := store.Enqueue(t.Context(), queue.Job{
		ID:       "job_invoice_42",
		Type:     "invoice.sync",
		TenantID: "acme",
		Payload:  json.RawMessage(`{"invoice":42}`),
		Metadata: map[string]string{"trace_id": "tr_123"},
		RunAt:    now.Add(1 * time.Minute),
	})
	if err != nil {
		t.Fatalf("Enqueue failed: %v", err)
	}
	if job.MaxAttempts != 2 {
		t.Fatalf("expected default MaxAttempts=2, got %d", job.MaxAttempts)
	}

	// Before RunAt -> ErrEmpty.
	if _, err := store.Dequeue(t.Context()); !errors.Is(err, queue.ErrEmpty) {
		t.Fatalf("expected ErrEmpty before RunAt, got %v", err)
	}

	// Stats: 1 pending.
	stats, err := store.Stats(t.Context())
	if err != nil {
		t.Fatalf("Stats failed: %v", err)
	}
	if stats != (sqlstore.Stats{Pending: 1}) {
		t.Fatalf("unexpected stats: %+v", stats)
	}

	// Advance clock to RunAt -> Dequeue attempt 1.
	now = now.Add(1 * time.Minute)
	claimed, err := store.Dequeue(t.Context())
	if err != nil {
		t.Fatalf("Dequeue attempt 1 failed: %v", err)
	}
	if claimed.Attempts != 1 || claimed.TenantID != "acme" || claimed.Metadata["trace_id"] != "tr_123" {
		t.Fatalf("unexpected claimed job: %+v", claimed)
	}

	// Stats: 1 processing.
	stats, err = store.Stats(t.Context())
	if err != nil {
		t.Fatalf("Stats failed: %v", err)
	}
	if stats != (sqlstore.Stats{Processing: 1}) {
		t.Fatalf("unexpected stats: %+v", stats)
	}

	// Nack attempt 1 -> rescheduled for +10s.
	if err := store.Nack(t.Context(), claimed.ID, now.Add(10*time.Second), errors.New("temporary timeout")); err != nil {
		t.Fatalf("Nack #1 failed: %v", err)
	}
	if _, err := store.Dequeue(t.Context()); !errors.Is(err, queue.ErrEmpty) {
		t.Fatalf("expected ErrEmpty before retryAt, got %v", err)
	}

	// Advance clock to retryAt -> Dequeue attempt 2.
	now = now.Add(10 * time.Second)
	claimed2, err := store.Dequeue(t.Context())
	if err != nil {
		t.Fatalf("Dequeue attempt 2 failed: %v", err)
	}
	if claimed2.Attempts != 2 || claimed2.LastError != "temporary timeout" {
		t.Fatalf("unexpected claimed2: %+v", claimed2)
	}

	// Nack attempt 2 (attempts == max_attempts) -> moves to dead.
	if err := store.Nack(t.Context(), claimed2.ID, now.Add(10*time.Second), errors.New("permanent failure")); err != nil {
		t.Fatalf("Nack #2 failed: %v", err)
	}

	// Ack / Nack on non-processing job -> ErrJobNotFound.
	if err := store.Ack(t.Context(), claimed2.ID); !errors.Is(err, queue.ErrJobNotFound) {
		t.Fatalf("expected ErrJobNotFound on Ack of dead job, got %v", err)
	}
	if err := store.Nack(t.Context(), claimed2.ID, now, errors.New("again")); !errors.Is(err, queue.ErrJobNotFound) {
		t.Fatalf("expected ErrJobNotFound on Nack of dead job, got %v", err)
	}

	dls, err := store.DeadLetters(t.Context())
	if err != nil {
		t.Fatalf("DeadLetters failed: %v", err)
	}
	if len(dls) != 1 || dls[0].ID != "job_invoice_42" || dls[0].LastError != "permanent failure" {
		t.Fatalf("unexpected dead letters: %+v", dls)
	}

	stats, err = store.Stats(t.Context())
	if err != nil {
		t.Fatalf("Stats failed: %v", err)
	}
	if stats != (sqlstore.Stats{Dead: 1}) {
		t.Fatalf("unexpected stats: %+v", stats)
	}

	// RequeueDead moves job back to pending with reset attempts.
	if err := store.RequeueDead(t.Context(), "missing_id"); !errors.Is(err, queue.ErrJobNotFound) {
		t.Fatalf("expected ErrJobNotFound for unknown dead job, got %v", err)
	}
	if err := store.RequeueDead(t.Context(), "job_invoice_42"); err != nil {
		t.Fatalf("RequeueDead failed: %v", err)
	}

	reclaimed, err := store.Dequeue(t.Context())
	if err != nil {
		t.Fatalf("Dequeue after RequeueDead failed: %v", err)
	}
	if reclaimed.Attempts != 1 || reclaimed.LastError != "" {
		t.Fatalf("expected reset attempts=1 and empty LastError, got %+v", reclaimed)
	}

	if err := store.Ack(t.Context(), reclaimed.ID); err != nil {
		t.Fatalf("Ack failed: %v", err)
	}

	stats, err = store.Stats(t.Context())
	if err != nil {
		t.Fatalf("Stats failed: %v", err)
	}
	if stats != (sqlstore.Stats{}) {
		t.Fatalf("expected empty stats after Ack, got %+v", stats)
	}
}

func TestVisibilityTimeoutRedelivery(t *testing.T) {
	db, _ := openTestDB(t)
	now := time.Date(2027, 1, 1, 15, 0, 0, 0, time.UTC)

	store, err := sqlstore.New(
		db,
		sqlstore.WithClock(func() time.Time { return now }),
		sqlstore.WithVisibilityTimeout(20*time.Second),
	)
	if err != nil {
		t.Fatalf("New failed: %v", err)
	}
	if err := store.EnsureSchema(t.Context()); err != nil {
		t.Fatalf("EnsureSchema failed: %v", err)
	}

	if _, err := store.Enqueue(t.Context(), queue.Job{ID: "job_vt", Type: "vt.test"}); err != nil {
		t.Fatalf("Enqueue failed: %v", err)
	}

	first, err := store.Dequeue(t.Context())
	if err != nil {
		t.Fatalf("first Dequeue failed: %v", err)
	}
	if first.Attempts != 1 {
		t.Fatalf("expected attempts=1, got %d", first.Attempts)
	}

	// Still within visibility timeout -> ErrEmpty.
	now = now.Add(19 * time.Second)
	if _, err := store.Dequeue(t.Context()); !errors.Is(err, queue.ErrEmpty) {
		t.Fatalf("expected ErrEmpty before visibility timeout, got %v", err)
	}

	// Visibility timeout expired -> redelivered to another worker with attempts=2.
	now = now.Add(1 * time.Second)
	second, err := store.Dequeue(t.Context())
	if err != nil {
		t.Fatalf("second Dequeue after timeout failed: %v", err)
	}
	if second.ID != "job_vt" || second.Attempts != 2 {
		t.Fatalf("unexpected redelivered job: %+v", second)
	}
}

func TestWorkerPoolIntegration(t *testing.T) {
	db, _ := openTestDB(t)

	store, err := sqlstore.New(
		db,
		sqlstore.WithDialect(sqlstore.DialectMySQL),
		sqlstore.WithDefaultMaxAttempts(3),
	)
	if err != nil {
		t.Fatalf("New failed: %v", err)
	}
	if err := store.EnsureSchema(t.Context()); err != nil {
		t.Fatalf("EnsureSchema failed: %v", err)
	}

	var (
		completed   atomic.Int32
		flakyRuns   atomic.Int32
		unknownSeen atomic.Int32
	)

	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()

	checkDone := func() {
		if completed.Load() == 2 && unknownSeen.Load() == 1 {
			cancel()
		}
	}

	pool := queue.NewWorkerPool(
		store,
		queue.WithConcurrency(3),
		queue.WithPollInterval(5*time.Millisecond),
		queue.WithBaseBackoff(5*time.Millisecond),
		queue.WithOnComplete(func(job queue.Job) {
			completed.Add(1)
			checkDone()
		}),
		queue.WithOnError(func(job queue.Job, err error) {
			if errors.Is(err, queue.ErrUnknownHandler) {
				unknownSeen.Add(1)
				checkDone()
			}
		}),
	)

	if err := pool.Register("email.welcome", func(ctx context.Context, job queue.Job) error {
		return nil
	}); err != nil {
		t.Fatalf("Register email.welcome failed: %v", err)
	}

	if err := pool.Register("webhook.flaky", func(ctx context.Context, job queue.Job) error {
		if flakyRuns.Add(1) == 1 {
			return errors.New("transient error")
		}
		return nil
	}); err != nil {
		t.Fatalf("Register webhook.flaky failed: %v", err)
	}

	if _, err := store.Enqueue(t.Context(), queue.Job{Type: "email.welcome"}); err != nil {
		t.Fatalf("Enqueue #1 failed: %v", err)
	}
	if _, err := store.Enqueue(t.Context(), queue.Job{Type: "webhook.flaky"}); err != nil {
		t.Fatalf("Enqueue #2 failed: %v", err)
	}
	if _, err := store.Enqueue(t.Context(), queue.Job{Type: "unknown.type"}); err != nil {
		t.Fatalf("Enqueue #3 failed: %v", err)
	}

	// Guard against hanging test.
	runCtx, runCancel := context.WithTimeout(ctx, 2*time.Second)
	defer runCancel()

	if err := pool.Run(runCtx); err != nil {
		t.Fatalf("WorkerPool.Run failed: %v", err)
	}

	if completed.Load() != 2 {
		t.Fatalf("expected 2 completed jobs, got %d", completed.Load())
	}
	if flakyRuns.Load() != 2 {
		t.Fatalf("expected flaky handler to run twice, got %d", flakyRuns.Load())
	}

	dls, err := store.DeadLetters(t.Context())
	if err != nil {
		t.Fatalf("DeadLetters failed: %v", err)
	}
	if len(dls) != 1 || dls[0].Type != "unknown.type" {
		t.Fatalf("expected 1 dead-lettered unknown.type job, got %+v", dls)
	}
}
