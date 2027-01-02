package timeline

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

type fakeTimelineState struct {
	mu      sync.Mutex
	queries []string
	rows    [][]driver.Value
}

type fakeTimelineDriver struct {
	state *fakeTimelineState
}

func (d *fakeTimelineDriver) Open(string) (driver.Conn, error) {
	return &fakeTimelineConn{state: d.state}, nil
}

type fakeTimelineConn struct {
	state *fakeTimelineState
}

func (c *fakeTimelineConn) Prepare(string) (driver.Stmt, error) {
	return nil, errors.New("not implemented")
}
func (c *fakeTimelineConn) Close() error              { return nil }
func (c *fakeTimelineConn) Begin() (driver.Tx, error) { return fakeTimelineTx{}, nil }

func (c *fakeTimelineConn) ExecContext(_ context.Context, query string, args []driver.NamedValue) (driver.Result, error) {
	c.state.mu.Lock()
	defer c.state.mu.Unlock()
	c.state.queries = append(c.state.queries, query)

	switch {
	case strings.Contains(query, "INSERT INTO timeline_items"):
		row := make([]driver.Value, len(args))
		for i, a := range args {
			row[i] = a.Value
		}
		c.state.rows = append(c.state.rows, row)
		return driver.RowsAffected(1), nil

	case strings.Contains(query, "UPDATE timeline_items"):
		tenantID := args[11].Value.(string)
		id := args[12].Value.(string)
		for i, r := range c.state.rows {
			if r[1] == tenantID && r[0] == id {
				c.state.rows[i][2] = args[0].Value
				c.state.rows[i][3] = args[1].Value
				c.state.rows[i][4] = args[2].Value
				c.state.rows[i][5] = args[3].Value
				c.state.rows[i][6] = args[4].Value
				c.state.rows[i][7] = args[5].Value
				c.state.rows[i][8] = args[6].Value
				c.state.rows[i][9] = args[7].Value
				c.state.rows[i][10] = args[8].Value
				c.state.rows[i][11] = args[9].Value
				c.state.rows[i][12] = args[10].Value
				return driver.RowsAffected(1), nil
			}
		}
		return driver.RowsAffected(0), nil

	case strings.Contains(query, "DELETE FROM timeline_items"):
		tenantID := args[0].Value.(string)
		id := args[1].Value.(string)
		var kept [][]driver.Value
		var removed int64
		for _, r := range c.state.rows {
			if r[1] == tenantID && r[0] == id {
				removed++
				continue
			}
			kept = append(kept, r)
		}
		c.state.rows = kept
		return driver.RowsAffected(removed), nil
	}

	return driver.RowsAffected(1), nil
}

func (c *fakeTimelineConn) QueryContext(_ context.Context, query string, args []driver.NamedValue) (driver.Rows, error) {
	c.state.mu.Lock()
	defer c.state.mu.Unlock()
	c.state.queries = append(c.state.queries, query)

	if strings.Contains(query, "SELECT 1 FROM timeline_items") {
		tenantID := args[0].Value.(string)
		id := args[1].Value.(string)
		var rows [][]driver.Value
		for _, r := range c.state.rows {
			if r[1] == tenantID && r[0] == id {
				rows = append(rows, []driver.Value{int64(1)})
				break
			}
		}
		return &fakeTimelineRows{cols: []string{"one"}, rows: rows}, nil
	}

	tenantID := args[0].Value.(string)
	var matched [][]driver.Value
	for _, r := range c.state.rows {
		if r[1] != tenantID {
			continue
		}
		if strings.Contains(query, "AND id =") && len(args) == 2 {
			if r[0] != args[1].Value.(string) {
				continue
			}
		}
		cp := make([]driver.Value, len(r))
		copy(cp, r)
		matched = append(matched, cp)
	}

	return &fakeTimelineRows{
		cols: []string{
			"id", "tenant_id", "subject_type", "subject_id", "kind", "title", "body",
			"actor_id", "actor_type", "pinned", "archived", "metadata_json",
			"occurred_at", "created_at",
		},
		rows: matched,
	}, nil
}

type fakeTimelineTx struct{}

func (fakeTimelineTx) Commit() error   { return nil }
func (fakeTimelineTx) Rollback() error { return nil }

type fakeTimelineRows struct {
	cols []string
	rows [][]driver.Value
	idx  int
}

func (r *fakeTimelineRows) Columns() []string { return r.cols }
func (r *fakeTimelineRows) Close() error      { return nil }
func (r *fakeTimelineRows) Next(dest []driver.Value) error {
	if r.idx >= len(r.rows) {
		return io.EOF
	}
	copy(dest, r.rows[r.idx])
	r.idx++
	return nil
}

func openFakeTimelineDB(t *testing.T, name string) (*sql.DB, *fakeTimelineState) {
	t.Helper()
	state := &fakeTimelineState{}
	sql.Register(name, &fakeTimelineDriver{state: state})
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
	data, err := fs.ReadFile(mfs, "0001_create_timeline_tables.sql")
	if err != nil {
		t.Fatalf("ReadFile: %v", err)
	}
	ddl := string(data)
	for _, want := range []string{"CREATE TABLE IF NOT EXISTS timeline_items", "tenant_id", "CREATE INDEX IF NOT EXISTS"} {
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
	db, state := openFakeTimelineDB(t, "fake_timeline_sqlite")
	store, err := NewSQLStore(db)
	if err != nil {
		t.Fatalf("NewSQLStore: %v", err)
	}

	ctx := context.Background()
	now := time.Date(2026, 5, 10, 14, 30, 0, 0, time.UTC)

	item := Item{
		ID:          "tl_1",
		TenantID:    "acme",
		SubjectType: "ticket",
		SubjectID:   "tkt_42",
		Kind:        "note",
		Title:       "Contato realizado",
		Body:        "Cliente confirmou proposta",
		ActorID:     "usr_1",
		ActorType:   identity.TypeUser,
		Metadata:    map[string]any{"channel": "whatsapp"},
		OccurredAt:  now,
		CreatedAt:   now,
	}

	if err := store.Append(ctx, item); err != nil {
		t.Fatalf("Append: %v", err)
	}
	if err := store.Append(ctx, item); !errors.Is(err, ErrDuplicateID) {
		t.Fatalf("expected ErrDuplicateID, got %v", err)
	}
	if err := store.Append(ctx, Item{ID: "tl_bad", TenantID: ""}); !errors.Is(err, tenant.ErrMissingTenant) {
		t.Fatalf("expected ErrMissingTenant, got %v", err)
	}

	got, err := store.Get(ctx, "acme", "tl_1")
	if err != nil {
		t.Fatalf("Get: %v", err)
	}
	if got.Title != "Contato realizado" || got.Metadata["channel"] != "whatsapp" {
		t.Fatalf("unexpected item: %+v", got)
	}
	if _, err := store.Get(ctx, "other", "tl_1"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("expected ErrNotFound for other tenant, got %v", err)
	}

	item.Pinned = true
	item.Title = "Contato atualizado"
	if err := store.Update(ctx, item); err != nil {
		t.Fatalf("Update: %v", err)
	}
	updated, err := store.Get(ctx, "acme", "tl_1")
	if err != nil || !updated.Pinned || updated.Title != "Contato atualizado" {
		t.Fatalf("unexpected updated item: %+v (err=%v)", updated, err)
	}

	list, err := store.List(ctx, "acme", ListOptions{
		SubjectType: "ticket",
		SubjectID:   "tkt_42",
		Kinds:       []string{"note", "call"},
		PinnedFirst: true,
		Limit:       10,
	})
	if err != nil || len(list) != 1 {
		t.Fatalf("List: got=%d err=%v", len(list), err)
	}

	if err := store.Delete(ctx, "acme", "tl_1"); err != nil {
		t.Fatalf("Delete: %v", err)
	}
	if err := store.Delete(ctx, "acme", "tl_1"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("expected ErrNotFound on second delete, got %v", err)
	}

	if len(state.queries) == 0 || !strings.Contains(state.queries[0], "?") {
		t.Fatalf("expected ? placeholders, got: %v", state.queries)
	}

	// PostgreSQL placeholders.
	pgDB, pgState := openFakeTimelineDB(t, "fake_timeline_pg")
	pgStore, err := NewSQLStore(pgDB, WithPostgresPlaceholders())
	if err != nil {
		t.Fatalf("NewSQLStore pg: %v", err)
	}
	if err := pgStore.Append(ctx, item); err != nil {
		t.Fatalf("pg Append: %v", err)
	}
	if _, err := pgStore.List(ctx, "acme", ListOptions{SubjectType: "ticket", Kinds: []string{"note"}, Limit: 5}); err != nil {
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
