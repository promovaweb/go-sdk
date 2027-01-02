package activitylog

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"io"
	"io/fs"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/promovaweb/go-sdk/core/identity"
	"github.com/promovaweb/go-sdk/core/tenant"
)

var _ Store = (*SQLStore)(nil)

type fakeActivityState struct {
	mu      sync.Mutex
	queries []string
	rows    [][]driver.Value
}

type fakeActivityDriver struct {
	state *fakeActivityState
}

func (d *fakeActivityDriver) Open(string) (driver.Conn, error) {
	return &fakeActivityConn{state: d.state}, nil
}

type fakeActivityConn struct {
	state *fakeActivityState
}

func (c *fakeActivityConn) Prepare(string) (driver.Stmt, error) {
	return nil, errors.New("not implemented")
}
func (c *fakeActivityConn) Close() error              { return nil }
func (c *fakeActivityConn) Begin() (driver.Tx, error) { return fakeActivityTx{}, nil }

func (c *fakeActivityConn) ExecContext(_ context.Context, query string, args []driver.NamedValue) (driver.Result, error) {
	c.state.mu.Lock()
	defer c.state.mu.Unlock()
	c.state.queries = append(c.state.queries, query)

	if strings.Contains(query, "INSERT INTO activity_logs") {
		row := make([]driver.Value, len(args))
		for i, a := range args {
			row[i] = a.Value
		}
		c.state.rows = append(c.state.rows, row)
	}
	return driver.RowsAffected(1), nil
}

func (c *fakeActivityConn) QueryContext(_ context.Context, query string, args []driver.NamedValue) (driver.Rows, error) {
	c.state.mu.Lock()
	defer c.state.mu.Unlock()
	c.state.queries = append(c.state.queries, query)

	var tenantID string
	if len(args) > 0 {
		tenantID, _ = args[0].Value.(string)
	}

	var matched [][]driver.Value
	for _, r := range c.state.rows {
		if len(r) >= 2 && r[1] == tenantID {
			cp := make([]driver.Value, len(r))
			copy(cp, r)
			matched = append(matched, cp)
		}
	}

	return &fakeActivityRows{
		cols: []string{
			"id", "tenant_id", "log_name", "event", "description",
			"subject_type", "subject_id", "causer_id", "causer_type",
			"properties_json", "old_json", "new_json", "created_at",
		},
		rows: matched,
	}, nil
}

type fakeActivityTx struct{}

func (fakeActivityTx) Commit() error   { return nil }
func (fakeActivityTx) Rollback() error { return nil }

type fakeActivityRows struct {
	cols []string
	rows [][]driver.Value
	idx  int
}

func (r *fakeActivityRows) Columns() []string { return r.cols }
func (r *fakeActivityRows) Close() error      { return nil }
func (r *fakeActivityRows) Next(dest []driver.Value) error {
	if r.idx >= len(r.rows) {
		return io.EOF
	}
	copy(dest, r.rows[r.idx])
	r.idx++
	return nil
}

func openFakeActivityDB(t *testing.T, name string) (*sql.DB, *fakeActivityState) {
	t.Helper()
	state := &fakeActivityState{}
	sql.Register(name, &fakeActivityDriver{state: state})
	db, err := sql.Open(name, "")
	if err != nil {
		t.Fatalf("sql.Open: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	return db, state
}

func TestMigrationsFS(t *testing.T) {
	mfs := Migrations()
	entries, err := fs.ReadDir(mfs, ".")
	if err != nil {
		t.Fatalf("ReadDir: %v", err)
	}
	if len(entries) == 0 {
		t.Fatal("expected at least one migration file")
	}
	data, err := fs.ReadFile(mfs, "0001_create_activitylog_tables.sql")
	if err != nil {
		t.Fatalf("ReadFile: %v", err)
	}
	ddl := string(data)
	for _, want := range []string{"CREATE TABLE IF NOT EXISTS activity_logs", "tenant_id", "CREATE INDEX IF NOT EXISTS"} {
		if !strings.Contains(ddl, want) {
			t.Errorf("migration DDL missing %q", want)
		}
	}
}

func TestNewSQLStoreNilDB(t *testing.T) {
	if _, err := NewSQLStore(nil); !errors.Is(err, ErrNilDB) {
		t.Fatalf("expected ErrNilDB, got %v", err)
	}
}

func TestSQLStorePlaceholdersAndCRUD(t *testing.T) {
	db, state := openFakeActivityDB(t, "fake_activitylog_sqlite")
	store, err := NewSQLStore(db)
	if err != nil {
		t.Fatalf("NewSQLStore: %v", err)
	}

	ctx := context.Background()
	now := time.Date(2026, 5, 10, 14, 30, 0, 0, time.UTC)

	entry := Entry{
		ID:          "act_1",
		TenantID:    "acme",
		LogName:     "billing",
		Event:       "paid",
		Description: "Invoice paid",
		SubjectType: "invoice",
		SubjectID:   "inv_1",
		CauserID:    "usr_1",
		CauserType:  identity.TypeUser,
		Properties:  map[string]any{"gateway": "stripe"},
		Old:         map[string]any{"status": "open"},
		New:         map[string]any{"status": "paid"},
		CreatedAt:   now,
	}

	if err := store.Append(ctx, entry); err != nil {
		t.Fatalf("Append: %v", err)
	}
	if err := store.Append(ctx, Entry{ID: "act_2", TenantID: "other", LogName: "default", Description: "Other", CreatedAt: now}); err != nil {
		t.Fatalf("Append other tenant: %v", err)
	}

	got, err := store.List(ctx, "acme", Query{LogName: "billing", Event: "paid", Limit: 10})
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	if len(got) != 1 {
		t.Fatalf("expected 1 entry for acme, got %d", len(got))
	}
	if got[0].ID != "act_1" || got[0].Properties["gateway"] != "stripe" || got[0].New["status"] != "paid" {
		t.Fatalf("unexpected entry: %+v", got[0])
	}

	if err := store.Append(ctx, Entry{ID: "act_bad", TenantID: ""}); !errors.Is(err, tenant.ErrMissingTenant) {
		t.Fatalf("expected ErrMissingTenant, got %v", err)
	}

	// Default placeholders should use ?.
	if len(state.queries) == 0 || !strings.Contains(state.queries[0], "?") {
		t.Fatalf("expected ? placeholders, got: %v", state.queries)
	}

	// PostgreSQL placeholders should rewrite ? to $1, $2, ...
	pgDB, pgState := openFakeActivityDB(t, "fake_activitylog_pg")
	pgStore, err := NewSQLStore(pgDB, WithPostgresPlaceholders())
	if err != nil {
		t.Fatalf("NewSQLStore pg: %v", err)
	}
	if err := pgStore.Append(ctx, entry); err != nil {
		t.Fatalf("pg Append: %v", err)
	}
	if _, err := pgStore.List(ctx, "acme", Query{LogName: "billing", Limit: 5, Offset: 1}); err != nil {
		t.Fatalf("pg List: %v", err)
	}
	for _, q := range pgState.queries {
		if strings.Contains(q, "?") {
			t.Errorf("pg query still contains ?: %s", q)
		}
		if !strings.Contains(q, "$1") {
			t.Errorf("pg query missing $1: %s", q)
		}
	}
}
