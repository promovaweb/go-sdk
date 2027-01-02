package tags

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
)

var _ Store = (*SQLStore)(nil)

type fakeTagAssoc struct {
	tenantID    string
	tagID       string
	subjectType string
	subjectID   string
}

type fakeTagsState struct {
	mu      sync.Mutex
	queries []string
	tags    []Tag
	assocs  []fakeTagAssoc
}

type fakeTagsDriver struct {
	state *fakeTagsState
}

func (d *fakeTagsDriver) Open(string) (driver.Conn, error) {
	return &fakeTagsConn{state: d.state}, nil
}

type fakeTagsConn struct {
	state *fakeTagsState
}

func (c *fakeTagsConn) Prepare(string) (driver.Stmt, error) {
	return nil, errors.New("not implemented")
}
func (c *fakeTagsConn) Close() error              { return nil }
func (c *fakeTagsConn) Begin() (driver.Tx, error) { return fakeTagsTx{}, nil }

func (c *fakeTagsConn) ExecContext(_ context.Context, query string, args []driver.NamedValue) (driver.Result, error) {
	c.state.mu.Lock()
	defer c.state.mu.Unlock()
	c.state.queries = append(c.state.queries, query)

	switch {
	case strings.Contains(query, "INSERT INTO tags"):
		c.state.tags = append(c.state.tags, Tag{
			ID:        args[0].Value.(string),
			TenantID:  args[1].Value.(string),
			Name:      args[2].Value.(string),
			Slug:      args[3].Value.(string),
			Type:      args[4].Value.(string),
			Color:     args[5].Value.(string),
			Order:     int(args[6].Value.(int64)),
			CreatedAt: args[7].Value.(time.Time),
		})
		return driver.RowsAffected(1), nil

	case strings.Contains(query, "DELETE FROM tags"):
		tenantID := args[0].Value.(string)
		tagID := args[1].Value.(string)
		var kept []Tag
		var removed int64
		for _, t := range c.state.tags {
			if t.TenantID == tenantID && t.ID == tagID {
				removed++
				continue
			}
			kept = append(kept, t)
		}
		c.state.tags = kept
		return driver.RowsAffected(removed), nil

	case strings.Contains(query, "INSERT INTO tag_subjects"):
		c.state.assocs = append(c.state.assocs, fakeTagAssoc{
			tenantID:    args[0].Value.(string),
			tagID:       args[1].Value.(string),
			subjectType: args[2].Value.(string),
			subjectID:   args[3].Value.(string),
		})
		return driver.RowsAffected(1), nil

	case strings.Contains(query, "DELETE FROM tag_subjects"):
		tenantID := args[0].Value.(string)
		var kept []fakeTagAssoc
		var removed int64
		for _, a := range c.state.assocs {
			match := a.tenantID == tenantID
			if strings.Contains(query, "tag_id =") && len(args) >= 2 {
				match = match && a.tagID == args[1].Value.(string)
			}
			if strings.Contains(query, "subject_type =") && len(args) == 4 {
				match = match && a.subjectType == args[2].Value.(string) && a.subjectID == args[3].Value.(string)
			} else if strings.Contains(query, "subject_type =") && len(args) == 3 {
				match = match && a.subjectType == args[1].Value.(string) && a.subjectID == args[2].Value.(string)
			}
			if match {
				removed++
				continue
			}
			kept = append(kept, a)
		}
		c.state.assocs = kept
		return driver.RowsAffected(removed), nil
	}

	return driver.RowsAffected(1), nil
}

func (c *fakeTagsConn) QueryContext(_ context.Context, query string, args []driver.NamedValue) (driver.Rows, error) {
	c.state.mu.Lock()
	defer c.state.mu.Unlock()
	c.state.queries = append(c.state.queries, query)

	switch {
	case strings.Contains(query, "SELECT 1 FROM tags"):
		tenantID, tagID := args[0].Value.(string), args[1].Value.(string)
		var rows [][]driver.Value
		for _, t := range c.state.tags {
			if t.TenantID == tenantID && t.ID == tagID {
				rows = append(rows, []driver.Value{int64(1)})
				break
			}
		}
		return &fakeTagsRows{cols: []string{"one"}, rows: rows}, nil

	case strings.Contains(query, "SELECT 1 FROM tag_subjects"):
		tenantID, tagID := args[0].Value.(string), args[1].Value.(string)
		subjType, subjID := args[2].Value.(string), args[3].Value.(string)
		var rows [][]driver.Value
		for _, a := range c.state.assocs {
			if a.tenantID == tenantID && a.tagID == tagID && a.subjectType == subjType && a.subjectID == subjID {
				rows = append(rows, []driver.Value{int64(1)})
				break
			}
		}
		return &fakeTagsRows{cols: []string{"one"}, rows: rows}, nil

	case strings.Contains(query, "INNER JOIN tag_subjects"):
		tenantID, subjType, subjID := args[0].Value.(string), args[1].Value.(string), args[2].Value.(string)
		var rows [][]driver.Value
		for _, a := range c.state.assocs {
			if a.tenantID == tenantID && a.subjectType == subjType && a.subjectID == subjID {
				for _, t := range c.state.tags {
					if t.TenantID == tenantID && t.ID == a.tagID {
						rows = append(rows, tagToRow(t))
					}
				}
			}
		}
		return &fakeTagsRows{cols: tagCols, rows: rows}, nil

	case strings.Contains(query, "SELECT subject_id"):
		tenantID, tagID := args[0].Value.(string), args[1].Value.(string)
		var subjType string
		if len(args) >= 3 {
			subjType = args[2].Value.(string)
		}
		var rows [][]driver.Value
		for _, a := range c.state.assocs {
			if a.tenantID == tenantID && a.tagID == tagID && (subjType == "" || a.subjectType == subjType) {
				rows = append(rows, []driver.Value{a.subjectID})
			}
		}
		return &fakeTagsRows{cols: []string{"subject_id"}, rows: rows}, nil

	default:
		tenantID := args[0].Value.(string)
		var rows [][]driver.Value
		for _, t := range c.state.tags {
			if t.TenantID != tenantID {
				continue
			}
			if strings.Contains(query, "slug =") && len(args) == 3 {
				if t.Type == args[1].Value.(string) && t.Slug == args[2].Value.(string) {
					rows = append(rows, tagToRow(t))
				}
			} else if strings.Contains(query, "AND id =") && len(args) == 2 {
				if t.ID == args[1].Value.(string) {
					rows = append(rows, tagToRow(t))
				}
			} else if strings.Contains(query, "tag_type =") && len(args) == 2 {
				if t.Type == args[1].Value.(string) {
					rows = append(rows, tagToRow(t))
				}
			} else {
				rows = append(rows, tagToRow(t))
			}
		}
		return &fakeTagsRows{cols: tagCols, rows: rows}, nil
	}
}

var tagCols = []string{"id", "tenant_id", "name", "slug", "tag_type", "color", "sort_order", "created_at"}

func tagToRow(t Tag) []driver.Value {
	return []driver.Value{t.ID, t.TenantID, t.Name, t.Slug, t.Type, t.Color, int64(t.Order), t.CreatedAt}
}

type fakeTagsTx struct{}

func (fakeTagsTx) Commit() error   { return nil }
func (fakeTagsTx) Rollback() error { return nil }

type fakeTagsRows struct {
	cols []string
	rows [][]driver.Value
	idx  int
}

func (r *fakeTagsRows) Columns() []string { return r.cols }
func (r *fakeTagsRows) Close() error      { return nil }
func (r *fakeTagsRows) Next(dest []driver.Value) error {
	if r.idx >= len(r.rows) {
		return io.EOF
	}
	copy(dest, r.rows[r.idx])
	r.idx++
	return nil
}

func openFakeTagsDB(t *testing.T, name string) (*sql.DB, *fakeTagsState) {
	t.Helper()
	state := &fakeTagsState{}
	sql.Register(name, &fakeTagsDriver{state: state})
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
	data, err := fs.ReadFile(mfs, "0001_create_tags_tables.sql")
	if err != nil {
		t.Fatalf("ReadFile: %v", err)
	}
	ddl := string(data)
	for _, want := range []string{"CREATE TABLE IF NOT EXISTS tags", "CREATE TABLE IF NOT EXISTS tag_subjects", "tenant_id"} {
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
	db, state := openFakeTagsDB(t, "fake_tags_sqlite")
	store, err := NewSQLStore(db)
	if err != nil {
		t.Fatalf("NewSQLStore: %v", err)
	}

	ctx := context.Background()
	now := time.Date(2026, 5, 10, 14, 30, 0, 0, time.UTC)

	t1, err := store.Create(ctx, Tag{
		ID: "tag_1", TenantID: "acme", Name: "Urgente", Slug: "urgente",
		Type: "priority", Color: "#ff0000", Order: 1, CreatedAt: now,
	})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}

	// Idempotent Create by (tenant, type, slug).
	dup, err := store.Create(ctx, Tag{
		ID: "tag_dup", TenantID: "acme", Name: "Urgente", Slug: "urgente",
		Type: "priority", CreatedAt: now,
	})
	if err != nil || dup.ID != t1.ID {
		t.Fatalf("expected idempotent create to return %s, got %+v (err=%v)", t1.ID, dup, err)
	}

	got, ok, err := store.Get(ctx, "acme", t1.ID)
	if err != nil || !ok || got.Slug != "urgente" {
		t.Fatalf("Get failed: got=%+v ok=%v err=%v", got, ok, err)
	}
	if _, ok, err := store.Get(ctx, "other", t1.ID); err != nil || ok {
		t.Fatalf("expected tenant isolation, ok=%v err=%v", ok, err)
	}

	subj := Subject{Type: "ticket", ID: "tk_1"}
	if err := store.Attach(ctx, "acme", subj, []string{t1.ID}); err != nil {
		t.Fatalf("Attach: %v", err)
	}

	subjTags, err := store.TagsForSubject(ctx, "acme", subj)
	if err != nil || len(subjTags) != 1 || subjTags[0].ID != t1.ID {
		t.Fatalf("TagsForSubject: got=%+v err=%v", subjTags, err)
	}

	ids, err := store.SubjectsWithTag(ctx, "acme", t1.ID, "ticket")
	if err != nil || len(ids) != 1 || ids[0] != "tk_1" {
		t.Fatalf("SubjectsWithTag: got=%+v err=%v", ids, err)
	}

	if err := store.Detach(ctx, "acme", subj, []string{t1.ID}); err != nil {
		t.Fatalf("Detach: %v", err)
	}
	if err := store.Sync(ctx, "acme", subj, []string{t1.ID}); err != nil {
		t.Fatalf("Sync: %v", err)
	}
	if err := store.Delete(ctx, "acme", t1.ID); err != nil {
		t.Fatalf("Delete: %v", err)
	}
	if err := store.Delete(ctx, "acme", t1.ID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("expected ErrNotFound on second delete, got %v", err)
	}

	if len(state.queries) == 0 || !strings.Contains(state.queries[0], "?") {
		t.Fatalf("expected ? placeholders, got: %v", state.queries)
	}

	// PostgreSQL placeholders.
	pgDB, pgState := openFakeTagsDB(t, "fake_tags_pg")
	pgStore, err := NewSQLStore(pgDB, WithPostgresPlaceholders())
	if err != nil {
		t.Fatalf("NewSQLStore pg: %v", err)
	}
	if _, err := pgStore.Create(ctx, t1); err != nil {
		t.Fatalf("pg Create: %v", err)
	}
	if _, err := pgStore.List(ctx, "acme", "priority"); err != nil {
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
