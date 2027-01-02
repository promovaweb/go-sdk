package contacts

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

	data, err := fs.ReadFile(fsys, "0001_create_contacts_tables.sql")
	if err != nil {
		t.Fatalf("ReadFile failed: %v", err)
	}
	content := string(data)
	if strings.TrimSpace(content) == "" {
		t.Fatal("migration file is empty")
	}
	if !strings.Contains(content, "CREATE TABLE IF NOT EXISTS contacts") {
		t.Fatalf("expected CREATE TABLE IF NOT EXISTS contacts in migration, got:\n%s", content)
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
	db := openTestContactsDB(t)
	defer db.Close()

	sqliteStore, err := NewSQLStore(db)
	if err != nil {
		t.Fatalf("NewSQLStore failed: %v", err)
	}
	pgStore, err := NewSQLStore(db, WithPostgresPlaceholders())
	if err != nil {
		t.Fatalf("NewSQLStore(pg) failed: %v", err)
	}

	q := "SELECT id FROM contacts WHERE tenant_id = ? AND email = ?"
	if got := sqliteStore.q(q); got != q {
		t.Fatalf("expected unchanged ? placeholders, got %q", got)
	}
	wantPG := "SELECT id FROM contacts WHERE tenant_id = $1 AND email = $2"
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
			db := openTestContactsDB(t)
			defer db.Close()

			store, err := NewSQLStore(db, tc.opts...)
			if err != nil {
				t.Fatalf("NewSQLStore failed: %v", err)
			}
			var _ Store = store

			ctx := context.Background()
			now := time.Date(2026, 1, 2, 10, 0, 0, 0, time.UTC)

			created, err := store.Create(ctx, Contact{
				ID:           "cnt_1",
				TenantID:     "acme",
				Name:         "Ana Silva",
				Email:        "ana@acme.com",
				Phone:        "+5511999991111",
				Handle:       "@anasilva",
				Company:      "Acme",
				Role:         "CTO",
				OwnerID:      "usr_1",
				Tags:         []string{"vip"},
				CustomFields: map[string]string{"source": "web"},
				Notes:        "Cliente VIP",
				CreatedAt:    now,
				UpdatedAt:    now,
			})
			if err != nil {
				t.Fatalf("Create failed: %v", err)
			}
			if created.ID != "cnt_1" {
				t.Fatalf("unexpected ID: %q", created.ID)
			}

			// Duplicate email fails.
			if _, err := store.Create(ctx, Contact{
				ID:       "cnt_2",
				TenantID: "acme",
				Email:    "ana@acme.com",
			}); !errors.Is(err, ErrDuplicateEmail) {
				t.Fatalf("expected ErrDuplicateEmail, got %v", err)
			}

			// Duplicate phone fails.
			if _, err := store.Create(ctx, Contact{
				ID:       "cnt_3",
				TenantID: "acme",
				Phone:    "+5511999991111",
			}); !errors.Is(err, ErrDuplicatePhone) {
				t.Fatalf("expected ErrDuplicatePhone, got %v", err)
			}

			// Get + cross-tenant isolation.
			got, err := store.Get(ctx, "acme", "cnt_1")
			if err != nil {
				t.Fatalf("Get failed: %v", err)
			}
			if got.Name != "Ana Silva" || got.CustomFields["source"] != "web" || len(got.Tags) != 1 {
				t.Fatalf("unexpected contact: %+v", got)
			}
			if _, err := store.Get(ctx, "other", "cnt_1"); !errors.Is(err, ErrNotFound) {
				t.Fatalf("expected cross-tenant ErrNotFound, got %v", err)
			}

			// FindByEmail / FindByPhone / FindByHandle.
			if c, err := store.FindByEmail(ctx, "acme", "ANA@ACME.COM"); err != nil || c.ID != "cnt_1" {
				t.Fatalf("FindByEmail failed: %+v, %v", c, err)
			}
			if c, err := store.FindByPhone(ctx, "acme", "+55 (11) 99999-1111"); err != nil || c.ID != "cnt_1" {
				t.Fatalf("FindByPhone failed: %+v, %v", c, err)
			}
			if c, err := store.FindByHandle(ctx, "acme", "AnaSilva"); err != nil || c.ID != "cnt_1" {
				t.Fatalf("FindByHandle failed: %+v, %v", c, err)
			}

			// Update.
			got.Company = "Acme Corp"
			got.UpdatedAt = now.Add(time.Minute)
			updated, err := store.Update(ctx, got)
			if err != nil {
				t.Fatalf("Update failed: %v", err)
			}
			if updated.Company != "Acme Corp" {
				t.Fatalf("unexpected updated contact: %+v", updated)
			}

			// List.
			list, err := store.List(ctx, "acme", Filter{OwnerID: "usr_1", Tag: "VIP"})
			if err != nil {
				t.Fatalf("List failed: %v", err)
			}
			if len(list) != 1 || list[0].ID != "cnt_1" {
				t.Fatalf("unexpected list result: %+v", list)
			}

			// Delete.
			if err := store.Delete(ctx, "acme", "cnt_1"); err != nil {
				t.Fatalf("Delete failed: %v", err)
			}
			if _, err := store.Get(ctx, "acme", "cnt_1"); !errors.Is(err, ErrNotFound) {
				t.Fatalf("expected ErrNotFound after delete, got %v", err)
			}
		})
	}
}

// --- Offline in-memory database/sql/driver for testing SQLStore without CGO ---

var (
	contactsDriverOnce sync.Once
	contactsDriverMu   sync.Mutex
	contactsDBRegistry = make(map[string]*fakeContactsDB)
)

type fakeContactRow struct {
	id, tenantID, name, email, phone, handle, company, role, ownerID string
	tagsJSON, cfJSON, notes                                          string
	createdAt, updatedAt                                             time.Time
}

type fakeContactsDB struct {
	mu   sync.Mutex
	rows map[string]fakeContactRow
}

func openTestContactsDB(t *testing.T) *sql.DB {
	t.Helper()
	contactsDriverOnce.Do(func() {
		sql.Register("fake_contacts_sql", &fakeContactsDriver{})
	})
	dsn := t.Name() + "_" + time.Now().UTC().Format("150405.000000000")
	contactsDriverMu.Lock()
	contactsDBRegistry[dsn] = &fakeContactsDB{rows: make(map[string]fakeContactRow)}
	contactsDriverMu.Unlock()
	t.Cleanup(func() {
		contactsDriverMu.Lock()
		delete(contactsDBRegistry, dsn)
		contactsDriverMu.Unlock()
	})
	db, err := sql.Open("fake_contacts_sql", dsn)
	if err != nil {
		t.Fatalf("sql.Open failed: %v", err)
	}
	return db
}

type fakeContactsDriver struct{}

func (d *fakeContactsDriver) Open(name string) (driver.Conn, error) {
	contactsDriverMu.Lock()
	mem, ok := contactsDBRegistry[name]
	contactsDriverMu.Unlock()
	if !ok {
		return nil, errors.New("fake_contacts_sql: unknown dsn")
	}
	return &fakeContactsConn{db: mem}, nil
}

type fakeContactsConn struct {
	db *fakeContactsDB
}

func (c *fakeContactsConn) Prepare(string) (driver.Stmt, error) {
	return nil, errors.New("not implemented")
}
func (c *fakeContactsConn) Close() error              { return nil }
func (c *fakeContactsConn) Begin() (driver.Tx, error) { return &fakeContactsTx{}, nil }

type fakeContactsTx struct{}

func (t *fakeContactsTx) Commit() error   { return nil }
func (t *fakeContactsTx) Rollback() error { return nil }

func (c *fakeContactsConn) ExecContext(_ context.Context, query string, args []driver.NamedValue) (driver.Result, error) {
	q := strings.Join(strings.Fields(query), " ")
	c.db.mu.Lock()
	defer c.db.mu.Unlock()

	switch {
	case strings.HasPrefix(q, "INSERT INTO contacts"):
		r := fakeContactRow{
			id:        args[0].Value.(string),
			tenantID:  args[1].Value.(string),
			name:      args[2].Value.(string),
			email:     args[3].Value.(string),
			phone:     args[4].Value.(string),
			handle:    args[5].Value.(string),
			company:   args[6].Value.(string),
			role:      args[7].Value.(string),
			ownerID:   args[8].Value.(string),
			tagsJSON:  args[9].Value.(string),
			cfJSON:    args[10].Value.(string),
			notes:     args[11].Value.(string),
			createdAt: args[12].Value.(time.Time),
			updatedAt: args[13].Value.(time.Time),
		}
		c.db.rows[r.tenantID+":"+r.id] = r
		return driver.RowsAffected(1), nil

	case strings.HasPrefix(q, "UPDATE contacts"):
		key := args[11].Value.(string) + ":" + args[12].Value.(string)
		r, ok := c.db.rows[key]
		if !ok {
			return driver.RowsAffected(0), nil
		}
		r.name = args[0].Value.(string)
		r.email = args[1].Value.(string)
		r.phone = args[2].Value.(string)
		r.handle = args[3].Value.(string)
		r.company = args[4].Value.(string)
		r.role = args[5].Value.(string)
		r.ownerID = args[6].Value.(string)
		r.tagsJSON = args[7].Value.(string)
		r.cfJSON = args[8].Value.(string)
		r.notes = args[9].Value.(string)
		r.updatedAt = args[10].Value.(time.Time)
		c.db.rows[key] = r
		return driver.RowsAffected(1), nil

	case strings.HasPrefix(q, "DELETE FROM contacts"):
		key := args[0].Value.(string) + ":" + args[1].Value.(string)
		if _, ok := c.db.rows[key]; !ok {
			return driver.RowsAffected(0), nil
		}
		delete(c.db.rows, key)
		return driver.RowsAffected(1), nil
	}
	return driver.RowsAffected(0), nil
}

func (c *fakeContactsConn) QueryContext(_ context.Context, query string, args []driver.NamedValue) (driver.Rows, error) {
	q := strings.Join(strings.Fields(query), " ")
	c.db.mu.Lock()
	defer c.db.mu.Unlock()

	if strings.HasPrefix(q, "SELECT id FROM contacts") {
		tenantID := args[0].Value.(string)
		val := args[1].Value.(string)
		excludeID := ""
		if len(args) > 2 {
			excludeID = args[2].Value.(string)
		}
		for _, r := range c.db.rows {
			if r.tenantID != tenantID || r.id == excludeID {
				continue
			}
			if strings.Contains(q, "email = ") && r.email == val {
				return &fakeContactsRows{cols: []string{"id"}, data: [][]driver.Value{{r.id}}}, nil
			}
			if strings.Contains(q, "phone = ") && r.phone == val {
				return &fakeContactsRows{cols: []string{"id"}, data: [][]driver.Value{{r.id}}}, nil
			}
		}
		return &fakeContactsRows{cols: []string{"id"}}, nil
	}

	cols := []string{
		"id", "tenant_id", "name", "email", "phone", "handle", "company", "role",
		"owner_id", "tags_json", "custom_fields_json", "notes", "created_at", "updated_at",
	}
	var out [][]driver.Value
	tenantID := args[0].Value.(string)

	switch {
	case strings.Contains(q, "AND id = "):
		if r, ok := c.db.rows[tenantID+":"+args[1].Value.(string)]; ok {
			out = append(out, contactRowToValues(r))
		}
	case strings.Contains(q, "AND email = "):
		email := args[1].Value.(string)
		for _, r := range c.db.rows {
			if r.tenantID == tenantID && r.email == email {
				out = append(out, contactRowToValues(r))
			}
		}
	case strings.Contains(q, "AND phone = "):
		phone := args[1].Value.(string)
		for _, r := range c.db.rows {
			if r.tenantID == tenantID && r.phone == phone {
				out = append(out, contactRowToValues(r))
			}
		}
	case strings.Contains(q, "AND handle = "):
		handle := args[1].Value.(string)
		for _, r := range c.db.rows {
			if r.tenantID == tenantID && r.handle == handle {
				out = append(out, contactRowToValues(r))
			}
		}
	default:
		ownerID := ""
		if strings.Contains(q, "owner_id = ") && len(args) > 1 {
			ownerID = args[1].Value.(string)
		}
		for _, r := range c.db.rows {
			if r.tenantID != tenantID {
				continue
			}
			if ownerID != "" && r.ownerID != ownerID {
				continue
			}
			out = append(out, contactRowToValues(r))
		}
	}

	return &fakeContactsRows{cols: cols, data: out}, nil
}

func contactRowToValues(r fakeContactRow) []driver.Value {
	return []driver.Value{
		r.id, r.tenantID, r.name, r.email, r.phone, r.handle, r.company, r.role,
		r.ownerID, r.tagsJSON, r.cfJSON, r.notes, r.createdAt, r.updatedAt,
	}
}

type fakeContactsRows struct {
	cols []string
	data [][]driver.Value
	idx  int
}

func (r *fakeContactsRows) Columns() []string { return r.cols }
func (r *fakeContactsRows) Close() error      { return nil }
func (r *fakeContactsRows) Next(dest []driver.Value) error {
	if r.idx >= len(r.data) {
		return io.EOF
	}
	copy(dest, r.data[r.idx])
	r.idx++
	return nil
}
