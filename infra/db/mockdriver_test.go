package db_test

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"fmt"
	"io"
	"maps"
	"slices"
	"strings"
	"sync"
	"time"
)

type memRecord struct {
	version   string
	name      string
	appliedAt time.Time
}

type memState struct {
	tables     map[string]map[string]memRecord
	statements []string
}

func newMemState() *memState {
	return &memState{
		tables: make(map[string]map[string]memRecord),
	}
}

func (s *memState) clone() *memState {
	cp := &memState{
		tables:     make(map[string]map[string]memRecord, len(s.tables)),
		statements: slices.Clone(s.statements),
	}
	for tbl, recs := range s.tables {
		cp.tables[tbl] = maps.Clone(recs)
	}
	return cp
}

type memStore struct {
	mu              sync.Mutex
	state           *memState
	pingErr         error
	pingDelay       time.Duration
	beginErr        error
	commitErr       error
	execErrOnSubstr map[string]error
	begins          int
	commits         int
	rollbacks       int
}

func newMemStore() *memStore {
	return &memStore{
		state:           newMemState(),
		execErrOnSubstr: make(map[string]error),
	}
}

func (s *memStore) openDB() *sql.DB {
	return sql.OpenDB(&memConnector{store: s})
}

func (s *memStore) snapshotStatements() []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return slices.Clone(s.state.statements)
}

func (s *memStore) stats() (begins, commits, rollbacks int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.begins, s.commits, s.rollbacks
}

func (s *memStore) setPingErr(err error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.pingErr = err
}

func (s *memStore) setPingDelay(d time.Duration) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.pingDelay = d
}

func (s *memStore) setExecErrOnSubstr(substr string, err error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.execErrOnSubstr[substr] = err
}

func (s *memStore) checkExecErrLocked(query string) error {
	for substr, err := range s.execErrOnSubstr {
		if strings.Contains(query, substr) {
			return err
		}
	}
	return nil
}

type memDriver struct{}

func (memDriver) Open(string) (driver.Conn, error) {
	return nil, errors.New("memDriver: use sql.OpenDB with memConnector")
}

type memConnector struct {
	store *memStore
}

func (c *memConnector) Connect(context.Context) (driver.Conn, error) {
	return &memConn{store: c.store}, nil
}

func (c *memConnector) Driver() driver.Driver {
	return memDriver{}
}

type memConn struct {
	store *memStore
	tx    *memTx
}

func (c *memConn) Prepare(string) (driver.Stmt, error) {
	return nil, errors.New("memConn: Prepare not implemented")
}

func (c *memConn) Close() error {
	return nil
}

func (c *memConn) Begin() (driver.Tx, error) {
	return c.BeginTx(context.Background(), driver.TxOptions{})
}

func (c *memConn) BeginTx(ctx context.Context, _ driver.TxOptions) (driver.Tx, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	c.store.mu.Lock()
	defer c.store.mu.Unlock()

	if c.store.beginErr != nil {
		return nil, c.store.beginErr
	}
	if c.tx != nil {
		return nil, errors.New("memConn: nested transaction not supported")
	}

	c.store.begins++
	tx := &memTx{
		conn:  c,
		draft: c.store.state.clone(),
	}
	c.tx = tx
	return tx, nil
}

func (c *memConn) Ping(ctx context.Context) error {
	c.store.mu.Lock()
	delay := c.store.pingDelay
	pingErr := c.store.pingErr
	c.store.mu.Unlock()

	if delay > 0 {
		timer := time.NewTimer(delay)
		defer timer.Stop()
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-timer.C:
		}
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	return pingErr
}

func (c *memConn) ExecContext(ctx context.Context, query string, args []driver.NamedValue) (driver.Result, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	c.store.mu.Lock()
	defer c.store.mu.Unlock()

	if err := c.store.checkExecErrLocked(query); err != nil {
		return nil, err
	}

	target := c.store.state
	if c.tx != nil {
		target = c.tx.draft
	}

	return execOnState(target, query, args)
}

func (c *memConn) QueryContext(ctx context.Context, query string, _ []driver.NamedValue) (driver.Rows, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	c.store.mu.Lock()
	defer c.store.mu.Unlock()

	target := c.store.state
	if c.tx != nil {
		target = c.tx.draft
	}

	trimmed := strings.TrimSpace(query)
	upper := strings.ToUpper(trimmed)
	if strings.HasPrefix(upper, "SELECT VERSION, NAME, APPLIED_AT FROM ") {
		rest := trimmed[len("SELECT version, name, applied_at FROM "):]
		fields := strings.Fields(rest)
		if len(fields) == 0 {
			return nil, fmt.Errorf("memConn: malformed SELECT query %q", query)
		}
		table := fields[0]
		recs, ok := target.tables[table]
		if !ok {
			return nil, fmt.Errorf("memConn: table %q does not exist", table)
		}

		list := make([]memRecord, 0, len(recs))
		for _, rec := range recs {
			list = append(list, rec)
		}
		slices.SortFunc(list, func(a, b memRecord) int {
			return strings.Compare(a.version, b.version)
		})

		return &memRows{records: list}, nil
	}

	return nil, fmt.Errorf("memConn: unsupported query %q", query)
}

func execOnState(st *memState, query string, args []driver.NamedValue) (driver.Result, error) {
	trimmed := strings.TrimSpace(query)
	upper := strings.ToUpper(trimmed)

	switch {
	case strings.HasPrefix(upper, "CREATE TABLE IF NOT EXISTS "):
		rest := trimmed[len("CREATE TABLE IF NOT EXISTS "):]
		table := strings.Fields(rest)[0]
		table = strings.TrimSuffix(table, "(")
		if _, exists := st.tables[table]; !exists {
			st.tables[table] = make(map[string]memRecord)
		}
		return driver.RowsAffected(0), nil

	case strings.HasPrefix(upper, "INSERT INTO ") && strings.Contains(upper, "(VERSION, NAME, APPLIED_AT)"):
		rest := trimmed[len("INSERT INTO "):]
		table := strings.Fields(rest)[0]
		recs, ok := st.tables[table]
		if !ok {
			return nil, fmt.Errorf("memConn: table %q does not exist", table)
		}
		if len(args) != 3 {
			return nil, fmt.Errorf("memConn: expected 3 args for INSERT, got %d", len(args))
		}
		ver, _ := args[0].Value.(string)
		name, _ := args[1].Value.(string)
		appliedAt, _ := args[2].Value.(time.Time)
		if _, dup := recs[ver]; dup {
			return nil, fmt.Errorf("memConn: duplicate version %q", ver)
		}
		recs[ver] = memRecord{
			version:   ver,
			name:      name,
			appliedAt: appliedAt,
		}
		return driver.RowsAffected(1), nil

	case strings.HasPrefix(upper, "DELETE FROM ") && strings.Contains(upper, "WHERE VERSION = ?"):
		rest := trimmed[len("DELETE FROM "):]
		table := strings.Fields(rest)[0]
		recs, ok := st.tables[table]
		if !ok {
			return nil, fmt.Errorf("memConn: table %q does not exist", table)
		}
		if len(args) != 1 {
			return nil, fmt.Errorf("memConn: expected 1 arg for DELETE, got %d", len(args))
		}
		ver, _ := args[0].Value.(string)
		if _, exists := recs[ver]; !exists {
			return driver.RowsAffected(0), nil
		}
		delete(recs, ver)
		return driver.RowsAffected(1), nil

	default:
		st.statements = append(st.statements, trimmed)
		return driver.RowsAffected(1), nil
	}
}

type memTx struct {
	conn  *memConn
	draft *memState
	done  bool
}

func (t *memTx) Commit() error {
	t.conn.store.mu.Lock()
	defer t.conn.store.mu.Unlock()

	if t.done {
		return sql.ErrTxDone
	}
	t.done = true
	t.conn.tx = nil

	if t.conn.store.commitErr != nil {
		return t.conn.store.commitErr
	}
	t.conn.store.state = t.draft
	t.conn.store.commits++
	return nil
}

func (t *memTx) Rollback() error {
	t.conn.store.mu.Lock()
	defer t.conn.store.mu.Unlock()

	if t.done {
		return sql.ErrTxDone
	}
	t.done = true
	t.conn.tx = nil
	t.conn.store.rollbacks++
	return nil
}

type memRows struct {
	records []memRecord
	idx     int
}

func (r *memRows) Columns() []string {
	return []string{"version", "name", "applied_at"}
}

func (r *memRows) Close() error {
	return nil
}

func (r *memRows) Next(dest []driver.Value) error {
	if r.idx >= len(r.records) {
		return io.EOF
	}
	rec := r.records[r.idx]
	r.idx++
	dest[0] = rec.version
	dest[1] = rec.name
	dest[2] = rec.appliedAt
	return nil
}
