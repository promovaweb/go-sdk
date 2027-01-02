package users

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

func TestMigrations(t *testing.T) {
	fsys := Migrations()
	entries, err := fs.ReadDir(fsys, ".")
	if err != nil {
		t.Fatalf("ReadDir failed: %v", err)
	}
	if len(entries) == 0 {
		t.Fatal("expected at least one migration file")
	}

	data, err := fs.ReadFile(fsys, "0001_create_users_tables.sql")
	if err != nil {
		t.Fatalf("ReadFile failed: %v", err)
	}
	content := string(data)
	if strings.TrimSpace(content) == "" {
		t.Fatal("migration file is empty")
	}
	if !strings.Contains(content, "CREATE TABLE IF NOT EXISTS users") {
		t.Fatalf("expected CREATE TABLE IF NOT EXISTS users in migration, got:\n%s", content)
	}
	if !strings.Contains(content, "tenant_id") {
		t.Fatal("expected tenant_id column in migration")
	}
}

func TestNewSQLStoreNilDB(t *testing.T) {
	if _, err := NewSQLStore(nil); !errors.Is(err, ErrNilDB) {
		t.Fatalf("expected ErrNilDB, got %v", err)
	}
}

func TestSQLStorePlaceholders(t *testing.T) {
	db := openTestUsersDB(t)
	defer db.Close()

	sqliteStore, err := NewSQLStore(db)
	if err != nil {
		t.Fatalf("NewSQLStore failed: %v", err)
	}
	pgStore, err := NewSQLStore(db, WithPostgresPlaceholders())
	if err != nil {
		t.Fatalf("NewSQLStore(pg) failed: %v", err)
	}

	q := "SELECT id FROM users WHERE tenant_id = ? AND email = ?"
	if got := sqliteStore.q(q); got != q {
		t.Fatalf("expected unchanged ? placeholders, got %q", got)
	}
	wantPG := "SELECT id FROM users WHERE tenant_id = $1 AND email = $2"
	if got := pgStore.q(q); got != wantPG {
		t.Fatalf("expected %q, got %q", wantPG, got)
	}
}

func TestSQLStoreCRUD(t *testing.T) {
	for _, tc := range []struct {
		name string
		opts []SQLOption
	}{
		{name: "sqlite_placeholders"},
		{name: "postgres_placeholders", opts: []SQLOption{WithPostgresPlaceholders()}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			db := openTestUsersDB(t)
			defer db.Close()

			store, err := NewSQLStore(db, tc.opts...)
			if err != nil {
				t.Fatalf("NewSQLStore failed: %v", err)
			}
			var _ Store = store

			ctx := context.Background()
			now := time.Date(2026, 1, 2, 10, 0, 0, 0, time.UTC)

			created, err := store.Create(ctx, User{
				ID:        "usr_1",
				TenantID:  "acme",
				Email:     "Ana@Acme.com",
				Name:      "Ana Silva",
				Status:    StatusActive,
				Roles:     []string{"admin"},
				Metadata:  map[string]string{"plan": "pro"},
				CreatedAt: now,
				UpdatedAt: now,
			})
			if err != nil {
				t.Fatalf("Create failed: %v", err)
			}
			if created.Email != "ana@acme.com" {
				t.Fatalf("expected normalized email, got %q", created.Email)
			}

			// Duplicate email in same tenant fails.
			if _, err := store.Create(ctx, User{
				ID:        "usr_2",
				TenantID:  "acme",
				Email:     "ANA@acme.com",
				Status:    StatusActive,
				CreatedAt: now,
				UpdatedAt: now,
			}); !errors.Is(err, ErrDuplicateEmail) {
				t.Fatalf("expected ErrDuplicateEmail, got %v", err)
			}

			// Get by ID and GetByEmail.
			got, err := store.Get(ctx, "acme", "usr_1")
			if err != nil {
				t.Fatalf("Get failed: %v", err)
			}
			if got.Name != "Ana Silva" || len(got.Roles) != 1 || got.Roles[0] != "admin" || got.Metadata["plan"] != "pro" {
				t.Fatalf("unexpected user from Get: %+v", got)
			}

			if _, err := store.Get(ctx, "other-tenant", "usr_1"); !errors.Is(err, ErrNotFound) {
				t.Fatalf("expected cross-tenant ErrNotFound, got %v", err)
			}

			byEmail, err := store.GetByEmail(ctx, "acme", "ANA@ACME.COM")
			if err != nil {
				t.Fatalf("GetByEmail failed: %v", err)
			}
			if byEmail.ID != "usr_1" {
				t.Fatalf("expected usr_1, got %q", byEmail.ID)
			}

			// Update.
			got.Name = "Ana Souza"
			got.Status = StatusSuspended
			got.UpdatedAt = now.Add(time.Minute)
			updated, err := store.Update(ctx, got)
			if err != nil {
				t.Fatalf("Update failed: %v", err)
			}
			if updated.Name != "Ana Souza" || updated.Status != StatusSuspended {
				t.Fatalf("unexpected updated user: %+v", updated)
			}

			// List.
			list, err := store.List(ctx, "acme", ListFilter{Status: StatusSuspended, Role: "admin"})
			if err != nil {
				t.Fatalf("List failed: %v", err)
			}
			if len(list) != 1 || list[0].ID != "usr_1" {
				t.Fatalf("unexpected list result: %+v", list)
			}

			// Delete.
			if err := store.Delete(ctx, "acme", "usr_1"); err != nil {
				t.Fatalf("Delete failed: %v", err)
			}
			if _, err := store.Get(ctx, "acme", "usr_1"); !errors.Is(err, ErrNotFound) {
				t.Fatalf("expected ErrNotFound after delete, got %v", err)
			}
		})
	}
}

// --- Offline in-memory database/sql/driver for testing SQLStore without CGO ---

var (
	usersDriverOnce sync.Once
	usersDriverMu   sync.Mutex
	usersDBRegistry = make(map[string]*fakeUsersDB)
)

type fakeUserRow struct {
	id, tenantID, email, name, status, rolesJSON, metaJSON string
	createdAt, updatedAt                                   time.Time
}

type fakeUsersDB struct {
	mu   sync.Mutex
	rows map[string]fakeUserRow // key: tenantID + ":" + id
}

func openTestUsersDB(t *testing.T) *sql.DB {
	t.Helper()
	usersDriverOnce.Do(func() {
		sql.Register("fake_users_sql", &fakeUsersDriver{})
	})
	dsn := t.Name() + "_" + time.Now().UTC().Format("150405.000000000")
	usersDriverMu.Lock()
	usersDBRegistry[dsn] = &fakeUsersDB{rows: make(map[string]fakeUserRow)}
	usersDriverMu.Unlock()
	t.Cleanup(func() {
		usersDriverMu.Lock()
		delete(usersDBRegistry, dsn)
		usersDriverMu.Unlock()
	})
	db, err := sql.Open("fake_users_sql", dsn)
	if err != nil {
		t.Fatalf("sql.Open failed: %v", err)
	}
	return db
}

type fakeUsersDriver struct{}

func (d *fakeUsersDriver) Open(name string) (driver.Conn, error) {
	usersDriverMu.Lock()
	mem, ok := usersDBRegistry[name]
	usersDriverMu.Unlock()
	if !ok {
		return nil, errors.New("fake_users_sql: unknown dsn")
	}
	return &fakeUsersConn{db: mem}, nil
}

type fakeUsersConn struct {
	db *fakeUsersDB
}

func (c *fakeUsersConn) Prepare(string) (driver.Stmt, error) { return nil, errors.New("not implemented") }
func (c *fakeUsersConn) Close() error                        { return nil }
func (c *fakeUsersConn) Begin() (driver.Tx, error)           { return &fakeUsersTx{}, nil }

type fakeUsersTx struct{}

func (t *fakeUsersTx) Commit() error   { return nil }
func (t *fakeUsersTx) Rollback() error { return nil }

func (c *fakeUsersConn) ExecContext(_ context.Context, query string, args []driver.NamedValue) (driver.Result, error) {
	q := strings.Join(strings.Fields(query), " ")
	c.db.mu.Lock()
	defer c.db.mu.Unlock()

	switch {
	case strings.HasPrefix(q, "INSERT INTO users"):
		row := fakeUserRow{
			id:        args[0].Value.(string),
			tenantID:  args[1].Value.(string),
			email:     args[2].Value.(string),
			name:      args[3].Value.(string),
			status:    args[4].Value.(string),
			rolesJSON: args[5].Value.(string),
			metaJSON:  args[6].Value.(string),
			createdAt: args[7].Value.(time.Time),
			updatedAt: args[8].Value.(time.Time),
		}
		c.db.rows[row.tenantID+":"+row.id] = row
		return driver.RowsAffected(1), nil

	case strings.HasPrefix(q, "UPDATE users"):
		tenantID := args[6].Value.(string)
		id := args[7].Value.(string)
		key := tenantID + ":" + id
		existing, ok := c.db.rows[key]
		if !ok {
			return driver.RowsAffected(0), nil
		}
		existing.email = args[0].Value.(string)
		existing.name = args[1].Value.(string)
		existing.status = args[2].Value.(string)
		existing.rolesJSON = args[3].Value.(string)
		existing.metaJSON = args[4].Value.(string)
		existing.updatedAt = args[5].Value.(time.Time)
		c.db.rows[key] = existing
		return driver.RowsAffected(1), nil

	case strings.HasPrefix(q, "DELETE FROM users"):
		tenantID := args[0].Value.(string)
		id := args[1].Value.(string)
		key := tenantID + ":" + id
		if _, ok := c.db.rows[key]; !ok {
			return driver.RowsAffected(0), nil
		}
		delete(c.db.rows, key)
		return driver.RowsAffected(1), nil
	}
	return driver.RowsAffected(0), nil
}

func (c *fakeUsersConn) QueryContext(_ context.Context, query string, args []driver.NamedValue) (driver.Rows, error) {
	q := strings.Join(strings.Fields(query), " ")
	c.db.mu.Lock()
	defer c.db.mu.Unlock()

	if strings.HasPrefix(q, "SELECT id FROM users") {
		tenantID := args[0].Value.(string)
		email := args[1].Value.(string)
		excludeID := ""
		if len(args) > 2 {
			excludeID = args[2].Value.(string)
		}
		for _, r := range c.db.rows {
			if r.tenantID == tenantID && r.email == email && r.id != excludeID {
				return &fakeUsersRows{cols: []string{"id"}, data: [][]driver.Value{{r.id}}}, nil
			}
		}
		return &fakeUsersRows{cols: []string{"id"}}, nil
	}

	cols := []string{"id", "tenant_id", "email", "name", "status", "roles_json", "metadata_json", "created_at", "updated_at"}
	var matched [][]driver.Value

	switch {
	case strings.Contains(q, "WHERE tenant_id = ") && strings.Contains(q, "AND id = "):
		tenantID := args[0].Value.(string)
		id := args[1].Value.(string)
		if r, ok := c.db.rows[tenantID+":"+id]; ok {
			matched = append(matched, userRowToValues(r))
		}
	case strings.Contains(q, "WHERE tenant_id = ") && strings.Contains(q, "AND email = "):
		tenantID := args[0].Value.(string)
		email := args[1].Value.(string)
		for _, r := range c.db.rows {
			if r.tenantID == tenantID && r.email == email {
				matched = append(matched, userRowToValues(r))
			}
		}
	default:
		tenantID := args[0].Value.(string)
		statusFilter := ""
		if strings.Contains(q, "status = ") && len(args) > 1 {
			statusFilter = args[1].Value.(string)
		}
		for _, r := range c.db.rows {
			if r.tenantID != tenantID {
				continue
			}
			if statusFilter != "" && r.status != statusFilter {
				continue
			}
			matched = append(matched, userRowToValues(r))
		}
	}
	return &fakeUsersRows{cols: cols, data: matched}, nil
}

func userRowToValues(r fakeUserRow) []driver.Value {
	return []driver.Value{r.id, r.tenantID, r.email, r.name, r.status, r.rolesJSON, r.metaJSON, r.createdAt, r.updatedAt}
}

type fakeUsersRows struct {
	cols []string
	data [][]driver.Value
	idx  int
}

func (r *fakeUsersRows) Columns() []string { return r.cols }
func (r *fakeUsersRows) Close() error      { return nil }
func (r *fakeUsersRows) Next(dest []driver.Value) error {
	if r.idx >= len(r.data) {
		return io.EOF
	}
	copy(dest, r.data[r.idx])
	r.idx++
	return nil
}
