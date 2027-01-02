package cloudflare

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"sync"
	"time"
)

// Driver implements database/sql/driver.Driver for Cloudflare D1.
// Connections should be opened using OpenDB or NewConnector rather than sql.Open.
type Driver struct{}

var _ driver.Driver = (*Driver)(nil)

// Open returns an error instructing callers to use OpenDB or NewConnector with a Config.
func (d *Driver) Open(name string) (driver.Conn, error) {
	return nil, errors.New("cloudflare d1: use cloudflare.OpenDB or cloudflare.NewConnector with Config")
}

// Connector implements database/sql/driver.Connector for Cloudflare D1.
type Connector struct {
	client *Client
	drv    *Driver
}

var _ driver.Connector = (*Connector)(nil)

// NewConnector validates cfg and returns a driver.Connector ready for sql.OpenDB.
func NewConnector(cfg Config) (*Connector, error) {
	client, err := NewClient(cfg)
	if err != nil {
		return nil, err
	}
	return &Connector{
		client: client,
		drv:    &Driver{},
	}, nil
}

// OpenDB validates cfg and returns a *sql.DB backed by Cloudflare D1.
func OpenDB(cfg Config) (*sql.DB, error) {
	connector, err := NewConnector(cfg)
	if err != nil {
		return nil, err
	}
	return sql.OpenDB(connector), nil
}

// Connect returns a new logical connection backed by the Cloudflare D1 HTTP client.
func (c *Connector) Connect(ctx context.Context) (driver.Conn, error) {
	if ctx != nil {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
	}
	return &Conn{client: c.client}, nil
}

// Driver returns the underlying Driver implementation.
func (c *Connector) Driver() driver.Driver {
	return c.drv
}

// Client returns the underlying Cloudflare D1 HTTP Client.
func (c *Connector) Client() *Client {
	return c.client
}

// Conn implements database/sql/driver.Conn and its context-aware extensions
// over the Cloudflare D1 REST API.
type Conn struct {
	client *Client

	mu     sync.Mutex
	closed bool
	inTx   bool
}

var (
	_ driver.Conn               = (*Conn)(nil)
	_ driver.ConnBeginTx        = (*Conn)(nil)
	_ driver.ConnPrepareContext = (*Conn)(nil)
	_ driver.ExecerContext      = (*Conn)(nil)
	_ driver.QueryerContext     = (*Conn)(nil)
	_ driver.Pinger             = (*Conn)(nil)
	_ driver.NamedValueChecker  = (*Conn)(nil)
	_ driver.SessionResetter    = (*Conn)(nil)
	_ driver.Validator          = (*Conn)(nil)
)

// Ping verifies connectivity with Cloudflare D1 by executing SELECT 1.
func (c *Conn) Ping(ctx context.Context) error {
	if c.isClosed() {
		return driver.ErrBadConn
	}
	_, err := c.client.Query(ctx, "SELECT 1")
	return err
}

// Prepare returns a prepared statement bound to this connection.
func (c *Conn) Prepare(query string) (driver.Stmt, error) {
	return c.PrepareContext(context.Background(), query)
}

// PrepareContext returns a prepared statement bound to this connection.
func (c *Conn) PrepareContext(ctx context.Context, query string) (driver.Stmt, error) {
	if c.isClosed() {
		return nil, driver.ErrBadConn
	}
	if ctx != nil {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
	}
	return &d1Stmt{conn: c, query: query}, nil
}

// Close marks the logical connection as closed.
func (c *Conn) Close() error {
	c.mu.Lock()
	c.closed = true
	c.inTx = false
	c.mu.Unlock()
	return nil
}

// Begin starts a logical transaction on the connection.
//
// Note: Cloudflare D1's HTTP REST API executes each statement in autocommit mode
// and does not maintain server-side transaction state across HTTP requests.
// Statements executed on the returned transaction are sent directly to D1,
// ensuring full compatibility with db.Migrator and db.WithTx.
func (c *Conn) Begin() (driver.Tx, error) {
	return c.BeginTx(context.Background(), driver.TxOptions{})
}

// BeginTx starts a logical transaction on the connection.
//
// Note: Cloudflare D1's HTTP REST API executes each statement in autocommit mode
// and does not maintain server-side transaction state across HTTP requests.
// Statements executed inside the transaction are dispatched directly so callers
// receive immediate RowsAffected, LastInsertId, and query results, remaining
// compatible with db.Migrator and db.WithTx. Commit and Rollback finalize the
// local transaction handle without issuing BEGIN/COMMIT/ROLLBACK SQL statements
// rejected by the D1 HTTP endpoint.
func (c *Conn) BeginTx(ctx context.Context, _ driver.TxOptions) (driver.Tx, error) {
	if ctx != nil {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
	}

	c.mu.Lock()
	defer c.mu.Unlock()

	if c.closed {
		return nil, driver.ErrBadConn
	}
	if c.inTx {
		return nil, ErrTxActive
	}
	c.inTx = true
	return &d1Tx{conn: c}, nil
}

// ExecContext executes a statement that does not return rows.
func (c *Conn) ExecContext(ctx context.Context, query string, args []driver.NamedValue) (driver.Result, error) {
	if c.isClosed() {
		return nil, driver.ErrBadConn
	}
	res, err := c.client.Query(ctx, query, namedValuesToParams(args)...)
	if err != nil {
		return nil, err
	}
	return &d1Result{
		lastInsertID: res.Meta.LastRowID,
		rowsAffected: res.Meta.Changes,
	}, nil
}

// QueryContext executes a query that returns rows.
func (c *Conn) QueryContext(ctx context.Context, query string, args []driver.NamedValue) (driver.Rows, error) {
	if c.isClosed() {
		return nil, driver.ErrBadConn
	}
	res, err := c.client.Query(ctx, query, namedValuesToParams(args)...)
	if err != nil {
		return nil, err
	}
	return &d1Rows{
		columns: res.Columns,
		rows:    res.rows,
	}, nil
}

// CheckNamedValue validates and normalizes parameter values for Cloudflare D1.
func (c *Conn) CheckNamedValue(nv *driver.NamedValue) error {
	if nv == nil {
		return nil
	}
	switch v := nv.Value.(type) {
	case nil, int64, float64, bool, []byte, string, time.Time:
		return nil
	case int:
		nv.Value = int64(v)
		return nil
	case int8:
		nv.Value = int64(v)
		return nil
	case int16:
		nv.Value = int64(v)
		return nil
	case int32:
		nv.Value = int64(v)
		return nil
	case uint:
		nv.Value = int64(v)
		return nil
	case uint8:
		nv.Value = int64(v)
		return nil
	case uint16:
		nv.Value = int64(v)
		return nil
	case uint32:
		nv.Value = int64(v)
		return nil
	case float32:
		nv.Value = float64(v)
		return nil
	default:
		val, err := driver.DefaultParameterConverter.ConvertValue(v)
		if err != nil {
			return err
		}
		nv.Value = val
		return nil
	}
}

// ResetSession implements driver.SessionResetter.
func (c *Conn) ResetSession(ctx context.Context) error {
	if ctx != nil {
		if err := ctx.Err(); err != nil {
			return err
		}
	}
	if c.isClosed() {
		return driver.ErrBadConn
	}
	return nil
}

// IsValid implements driver.Validator.
func (c *Conn) IsValid() bool {
	return !c.isClosed()
}

func (c *Conn) isClosed() bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.closed
}

type d1Stmt struct {
	conn   *Conn
	query  string
	mu     sync.Mutex
	closed bool
}

var (
	_ driver.Stmt             = (*d1Stmt)(nil)
	_ driver.StmtExecContext  = (*d1Stmt)(nil)
	_ driver.StmtQueryContext = (*d1Stmt)(nil)
)

func (s *d1Stmt) Close() error {
	s.mu.Lock()
	s.closed = true
	s.mu.Unlock()
	return nil
}

func (s *d1Stmt) NumInput() int {
	return -1
}

func (s *d1Stmt) Exec(args []driver.Value) (driver.Result, error) {
	return s.ExecContext(context.Background(), valuesToNamed(args))
}

func (s *d1Stmt) Query(args []driver.Value) (driver.Rows, error) {
	return s.QueryContext(context.Background(), valuesToNamed(args))
}

func (s *d1Stmt) ExecContext(ctx context.Context, args []driver.NamedValue) (driver.Result, error) {
	s.mu.Lock()
	closed := s.closed
	s.mu.Unlock()
	if closed {
		return nil, ErrClosed
	}
	return s.conn.ExecContext(ctx, s.query, args)
}

func (s *d1Stmt) QueryContext(ctx context.Context, args []driver.NamedValue) (driver.Rows, error) {
	s.mu.Lock()
	closed := s.closed
	s.mu.Unlock()
	if closed {
		return nil, ErrClosed
	}
	return s.conn.QueryContext(ctx, s.query, args)
}

type d1Tx struct {
	conn *Conn
	mu   sync.Mutex
	done bool
}

var _ driver.Tx = (*d1Tx)(nil)

func (t *d1Tx) Commit() error {
	return t.finish()
}

func (t *d1Tx) Rollback() error {
	return t.finish()
}

func (t *d1Tx) finish() error {
	t.mu.Lock()
	defer t.mu.Unlock()

	if t.done {
		return ErrTxDone
	}
	t.done = true

	t.conn.mu.Lock()
	t.conn.inTx = false
	t.conn.mu.Unlock()
	return nil
}

type d1Result struct {
	lastInsertID int64
	rowsAffected int64
}

var _ driver.Result = (*d1Result)(nil)

func (r *d1Result) LastInsertId() (int64, error) {
	return r.lastInsertID, nil
}

func (r *d1Result) RowsAffected() (int64, error) {
	return r.rowsAffected, nil
}

type d1Rows struct {
	columns []string
	rows    [][]any
	idx     int
	closed  bool
}

var _ driver.Rows = (*d1Rows)(nil)

func (r *d1Rows) Columns() []string {
	return r.columns
}

func (r *d1Rows) Close() error {
	r.closed = true
	return nil
}

func (r *d1Rows) Next(dest []driver.Value) error {
	if r.closed || r.idx >= len(r.rows) {
		return io.EOF
	}
	row := r.rows[r.idx]
	r.idx++

	for i := range dest {
		if i < len(row) {
			v, err := toDriverValue(row[i])
			if err != nil {
				return err
			}
			dest[i] = v
		} else {
			dest[i] = nil
		}
	}
	return nil
}

func toDriverValue(v any) (driver.Value, error) {
	switch val := v.(type) {
	case nil, int64, float64, bool, []byte, string, time.Time:
		return val, nil
	case int:
		return int64(val), nil
	default:
		b, err := json.Marshal(val)
		if err != nil {
			return nil, fmt.Errorf("cloudflare d1: unsupported column value %T: %w", v, err)
		}
		return b, nil
	}
}

func namedValuesToParams(args []driver.NamedValue) []any {
	if len(args) == 0 {
		return nil
	}
	params := make([]any, len(args))
	for i, arg := range args {
		params[i] = arg.Value
	}
	return params
}

func valuesToNamed(args []driver.Value) []driver.NamedValue {
	if len(args) == 0 {
		return nil
	}
	out := make([]driver.NamedValue, len(args))
	for i, v := range args {
		out[i] = driver.NamedValue{
			Ordinal: i + 1,
			Value:   v,
		}
	}
	return out
}
