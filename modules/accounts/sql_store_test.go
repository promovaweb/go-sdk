package accounts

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

	data, err := fs.ReadFile(fsys, "0001_create_accounts_tables.sql")
	if err != nil {
		t.Fatalf("ReadFile failed: %v", err)
	}
	content := string(data)
	if strings.TrimSpace(content) == "" {
		t.Fatal("migration file is empty")
	}
	for _, table := range []string{"accounts", "account_members", "account_invitations"} {
		if !strings.Contains(content, "CREATE TABLE IF NOT EXISTS "+table) {
			t.Fatalf("expected CREATE TABLE IF NOT EXISTS %s in migration", table)
		}
	}
}

func TestNewSQLStoreNilDB(t *testing.T) {
	if _, err := NewSQLStore(nil); !errors.Is(err, ErrNilDB) {
		t.Fatalf("expected ErrNilDB, got %v", err)
	}
}

func TestSQLStorePlaceholders(t *testing.T) {
	db := openTestAccountsDB(t)
	defer db.Close()

	sqliteStore, err := NewSQLStore(db)
	if err != nil {
		t.Fatalf("NewSQLStore failed: %v", err)
	}
	pgStore, err := NewSQLStore(db, WithPostgresPlaceholders())
	if err != nil {
		t.Fatalf("NewSQLStore(pg) failed: %v", err)
	}

	q := "SELECT id FROM accounts WHERE tenant_id = ? AND id = ?"
	if got := sqliteStore.q(q); got != q {
		t.Fatalf("expected unchanged ? placeholders, got %q", got)
	}
	wantPG := "SELECT id FROM accounts WHERE tenant_id = $1 AND id = $2"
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
			db := openTestAccountsDB(t)
			defer db.Close()

			store, err := NewSQLStore(db, tc.opts...)
			if err != nil {
				t.Fatalf("NewSQLStore failed: %v", err)
			}
			var _ Store = store

			ctx := context.Background()
			now := time.Date(2026, 1, 2, 10, 0, 0, 0, time.UTC)

			acc := Account{
				ID:        "acc_1",
				TenantID:  "acme",
				Name:      "Engenharia",
				Slug:      "engenharia",
				Metadata:  map[string]string{"tier": "enterprise"},
				CreatedAt: now,
				UpdatedAt: now,
			}
			if err := store.CreateAccount(ctx, acc); err != nil {
				t.Fatalf("CreateAccount failed: %v", err)
			}
			if err := store.CreateAccount(ctx, acc); !errors.Is(err, ErrAccountExists) {
				t.Fatalf("expected ErrAccountExists, got %v", err)
			}

			got, err := store.GetAccount(ctx, "acme", "acc_1")
			if err != nil {
				t.Fatalf("GetAccount failed: %v", err)
			}
			if got.Name != "Engenharia" || got.Metadata["tier"] != "enterprise" {
				t.Fatalf("unexpected account: %+v", got)
			}
			if _, err := store.GetAccount(ctx, "other", "acc_1"); !errors.Is(err, ErrAccountNotFound) {
				t.Fatalf("expected cross-tenant ErrAccountNotFound, got %v", err)
			}

			// Members.
			if err := store.AddMember(ctx, "acme", Member{
				AccountID: "acc_1",
				UserID:    "usr_1",
				Role:      RoleOwner,
				JoinedAt:  now,
			}); err != nil {
				t.Fatalf("AddMember failed: %v", err)
			}
			if err := store.UpdateMemberRole(ctx, "acme", "acc_1", "usr_1", RoleAdmin); !errors.Is(err, ErrLastOwner) {
				t.Fatalf("expected ErrLastOwner, got %v", err)
			}
			if err := store.AddMember(ctx, "acme", Member{
				AccountID: "acc_1",
				UserID:    "usr_2",
				Role:      RoleMember,
				JoinedAt:  now.Add(time.Minute),
			}); err != nil {
				t.Fatalf("AddMember usr_2 failed: %v", err)
			}

			members, err := store.ListMembers(ctx, "acme", "acc_1")
			if err != nil {
				t.Fatalf("ListMembers failed: %v", err)
			}
			if len(members) != 2 {
				t.Fatalf("expected 2 members, got %d", len(members))
			}

			userAccs, err := store.ListUserAccounts(ctx, "acme", "usr_1")
			if err != nil {
				t.Fatalf("ListUserAccounts failed: %v", err)
			}
			if len(userAccs) != 1 || userAccs[0].ID != "acc_1" {
				t.Fatalf("unexpected user accounts: %+v", userAccs)
			}

			// Invitations.
			inv := Invitation{
				ID:        "inv_1",
				TenantID:  "acme",
				AccountID: "acc_1",
				Email:     "novo@acme.com",
				Role:      RoleAdmin,
				InvitedBy: "usr_1",
				ExpiresAt: now.Add(24 * time.Hour),
				CreatedAt: now,
			}
			if err := store.CreateInvitation(ctx, inv); err != nil {
				t.Fatalf("CreateInvitation failed: %v", err)
			}
			gotInv, err := store.GetInvitation(ctx, "acme", "inv_1")
			if err != nil {
				t.Fatalf("GetInvitation failed: %v", err)
			}
			if gotInv.Email != "novo@acme.com" {
				t.Fatalf("unexpected invitation: %+v", gotInv)
			}
			acceptedAt := now.Add(time.Hour)
			gotInv.AcceptedAt = &acceptedAt
			if err := store.UpdateInvitation(ctx, gotInv); err != nil {
				t.Fatalf("UpdateInvitation failed: %v", err)
			}
			if err := store.DeleteInvitation(ctx, "acme", "inv_1"); err != nil {
				t.Fatalf("DeleteInvitation failed: %v", err)
			}

			// Update & Delete account.
			got.Name = "Platform"
			got.UpdatedAt = now.Add(2 * time.Minute)
			if err := store.UpdateAccount(ctx, got); err != nil {
				t.Fatalf("UpdateAccount failed: %v", err)
			}
			if err := store.DeleteAccount(ctx, "acme", "acc_1"); err != nil {
				t.Fatalf("DeleteAccount failed: %v", err)
			}
			if _, err := store.GetAccount(ctx, "acme", "acc_1"); !errors.Is(err, ErrAccountNotFound) {
				t.Fatalf("expected ErrAccountNotFound after delete, got %v", err)
			}
		})
	}
}

// --- Offline in-memory database/sql/driver for testing SQLStore without CGO ---

var (
	accountsDriverOnce sync.Once
	accountsDriverMu   sync.Mutex
	accountsDBRegistry = make(map[string]*fakeAccountsDB)
)

type fakeAccountRow struct {
	id, tenantID, name, slug, metaJSON string
	createdAt, updatedAt               time.Time
}

type fakeMemberRow struct {
	tenantID, accountID, userID, role string
	joinedAt                          time.Time
}

type fakeInvitationRow struct {
	id, tenantID, accountID, email, role, invitedBy string
	expiresAt, createdAt                            time.Time
	acceptedAt                                      any
}

type fakeAccountsDB struct {
	mu          sync.Mutex
	accounts    map[string]fakeAccountRow
	members     map[string]fakeMemberRow
	invitations map[string]fakeInvitationRow
}

func openTestAccountsDB(t *testing.T) *sql.DB {
	t.Helper()
	accountsDriverOnce.Do(func() {
		sql.Register("fake_accounts_sql", &fakeAccountsDriver{})
	})
	dsn := t.Name() + "_" + time.Now().UTC().Format("150405.000000000")
	accountsDriverMu.Lock()
	accountsDBRegistry[dsn] = &fakeAccountsDB{
		accounts:    make(map[string]fakeAccountRow),
		members:     make(map[string]fakeMemberRow),
		invitations: make(map[string]fakeInvitationRow),
	}
	accountsDriverMu.Unlock()
	t.Cleanup(func() {
		accountsDriverMu.Lock()
		delete(accountsDBRegistry, dsn)
		accountsDriverMu.Unlock()
	})
	db, err := sql.Open("fake_accounts_sql", dsn)
	if err != nil {
		t.Fatalf("sql.Open failed: %v", err)
	}
	return db
}

type fakeAccountsDriver struct{}

func (d *fakeAccountsDriver) Open(name string) (driver.Conn, error) {
	accountsDriverMu.Lock()
	mem, ok := accountsDBRegistry[name]
	accountsDriverMu.Unlock()
	if !ok {
		return nil, errors.New("fake_accounts_sql: unknown dsn")
	}
	return &fakeAccountsConn{db: mem}, nil
}

type fakeAccountsConn struct {
	db *fakeAccountsDB
}

func (c *fakeAccountsConn) Prepare(string) (driver.Stmt, error) {
	return nil, errors.New("not implemented")
}
func (c *fakeAccountsConn) Close() error              { return nil }
func (c *fakeAccountsConn) Begin() (driver.Tx, error) { return &fakeAccountsTx{}, nil }

type fakeAccountsTx struct{}

func (t *fakeAccountsTx) Commit() error   { return nil }
func (t *fakeAccountsTx) Rollback() error { return nil }

func (c *fakeAccountsConn) ExecContext(_ context.Context, query string, args []driver.NamedValue) (driver.Result, error) {
	q := strings.Join(strings.Fields(query), " ")
	c.db.mu.Lock()
	defer c.db.mu.Unlock()

	switch {
	case strings.HasPrefix(q, "INSERT INTO accounts"):
		r := fakeAccountRow{
			id:        args[0].Value.(string),
			tenantID:  args[1].Value.(string),
			name:      args[2].Value.(string),
			slug:      args[3].Value.(string),
			metaJSON:  args[4].Value.(string),
			createdAt: args[5].Value.(time.Time),
			updatedAt: args[6].Value.(time.Time),
		}
		c.db.accounts[r.tenantID+":"+r.id] = r
		return driver.RowsAffected(1), nil

	case strings.HasPrefix(q, "UPDATE accounts"):
		tenantID := args[4].Value.(string)
		id := args[5].Value.(string)
		key := tenantID + ":" + id
		existing, ok := c.db.accounts[key]
		if !ok {
			return driver.RowsAffected(0), nil
		}
		existing.name = args[0].Value.(string)
		existing.slug = args[1].Value.(string)
		existing.metaJSON = args[2].Value.(string)
		existing.updatedAt = args[3].Value.(time.Time)
		c.db.accounts[key] = existing
		return driver.RowsAffected(1), nil

	case strings.HasPrefix(q, "DELETE FROM accounts"):
		key := args[0].Value.(string) + ":" + args[1].Value.(string)
		if _, ok := c.db.accounts[key]; !ok {
			return driver.RowsAffected(0), nil
		}
		delete(c.db.accounts, key)
		return driver.RowsAffected(1), nil

	case strings.HasPrefix(q, "INSERT INTO account_members"):
		m := fakeMemberRow{
			tenantID:  args[0].Value.(string),
			accountID: args[1].Value.(string),
			userID:    args[2].Value.(string),
			role:      args[3].Value.(string),
			joinedAt:  args[4].Value.(time.Time),
		}
		c.db.members[m.tenantID+":"+m.accountID+":"+m.userID] = m
		return driver.RowsAffected(1), nil

	case strings.HasPrefix(q, "UPDATE account_members"):
		key := args[1].Value.(string) + ":" + args[2].Value.(string) + ":" + args[3].Value.(string)
		m, ok := c.db.members[key]
		if !ok {
			return driver.RowsAffected(0), nil
		}
		m.role = args[0].Value.(string)
		c.db.members[key] = m
		return driver.RowsAffected(1), nil

	case strings.HasPrefix(q, "DELETE FROM account_members"):
		if len(args) == 2 {
			tenantID, accountID := args[0].Value.(string), args[1].Value.(string)
			var n int64
			for k, m := range c.db.members {
				if m.tenantID == tenantID && m.accountID == accountID {
					delete(c.db.members, k)
					n++
				}
			}
			return driver.RowsAffected(n), nil
		}
		key := args[0].Value.(string) + ":" + args[1].Value.(string) + ":" + args[2].Value.(string)
		if _, ok := c.db.members[key]; !ok {
			return driver.RowsAffected(0), nil
		}
		delete(c.db.members, key)
		return driver.RowsAffected(1), nil

	case strings.HasPrefix(q, "INSERT INTO account_invitations"):
		inv := fakeInvitationRow{
			id:         args[0].Value.(string),
			tenantID:   args[1].Value.(string),
			accountID:  args[2].Value.(string),
			email:      args[3].Value.(string),
			role:       args[4].Value.(string),
			invitedBy:  args[5].Value.(string),
			expiresAt:  args[6].Value.(time.Time),
			acceptedAt: args[7].Value,
			createdAt:  args[8].Value.(time.Time),
		}
		c.db.invitations[inv.tenantID+":"+inv.id] = inv
		return driver.RowsAffected(1), nil

	case strings.HasPrefix(q, "UPDATE account_invitations"):
		key := args[5].Value.(string) + ":" + args[6].Value.(string)
		inv, ok := c.db.invitations[key]
		if !ok {
			return driver.RowsAffected(0), nil
		}
		inv.email = args[0].Value.(string)
		inv.role = args[1].Value.(string)
		inv.invitedBy = args[2].Value.(string)
		inv.expiresAt = args[3].Value.(time.Time)
		inv.acceptedAt = args[4].Value
		c.db.invitations[key] = inv
		return driver.RowsAffected(1), nil

	case strings.HasPrefix(q, "DELETE FROM account_invitations"):
		if strings.Contains(q, "account_id = ") {
			tenantID, accountID := args[0].Value.(string), args[1].Value.(string)
			var n int64
			for k, inv := range c.db.invitations {
				if inv.tenantID == tenantID && inv.accountID == accountID {
					delete(c.db.invitations, k)
					n++
				}
			}
			return driver.RowsAffected(n), nil
		}
		key := args[0].Value.(string) + ":" + args[1].Value.(string)
		if _, ok := c.db.invitations[key]; !ok {
			return driver.RowsAffected(0), nil
		}
		delete(c.db.invitations, key)
		return driver.RowsAffected(1), nil
	}
	return driver.RowsAffected(0), nil
}

func (c *fakeAccountsConn) QueryContext(_ context.Context, query string, args []driver.NamedValue) (driver.Rows, error) {
	q := strings.Join(strings.Fields(query), " ")
	c.db.mu.Lock()
	defer c.db.mu.Unlock()

	switch {
	case strings.HasPrefix(q, "SELECT id FROM accounts"):
		tenantID := args[0].Value.(string)
		if strings.Contains(q, "OR slug =") {
			id, slug := args[1].Value.(string), args[2].Value.(string)
			for _, a := range c.db.accounts {
				if a.tenantID == tenantID && (a.id == id || a.slug == slug) {
					return &fakeAccountsRows{cols: []string{"id"}, data: [][]driver.Value{{a.id}}}, nil
				}
			}
		} else {
			slug, excludeID := args[1].Value.(string), args[2].Value.(string)
			for _, a := range c.db.accounts {
				if a.tenantID == tenantID && a.slug == slug && a.id != excludeID {
					return &fakeAccountsRows{cols: []string{"id"}, data: [][]driver.Value{{a.id}}}, nil
				}
			}
		}
		return &fakeAccountsRows{cols: []string{"id"}}, nil

	case strings.HasPrefix(q, "SELECT a.id, a.tenant_id"):
		tenantID, userID := args[0].Value.(string), args[1].Value.(string)
		var out [][]driver.Value
		for _, m := range c.db.members {
			if m.tenantID == tenantID && m.userID == userID {
				if a, ok := c.db.accounts[tenantID+":"+m.accountID]; ok {
					out = append(out, []driver.Value{a.id, a.tenantID, a.name, a.slug, a.metaJSON, a.createdAt, a.updatedAt})
				}
			}
		}
		return &fakeAccountsRows{cols: []string{"id", "tenant_id", "name", "slug", "metadata_json", "created_at", "updated_at"}, data: out}, nil

	case strings.HasPrefix(q, "SELECT id, tenant_id, name, slug"):
		cols := []string{"id", "tenant_id", "name", "slug", "metadata_json", "created_at", "updated_at"}
		var out [][]driver.Value
		if strings.Contains(q, "AND id = ") {
			if a, ok := c.db.accounts[args[0].Value.(string)+":"+args[1].Value.(string)]; ok {
				out = append(out, []driver.Value{a.id, a.tenantID, a.name, a.slug, a.metaJSON, a.createdAt, a.updatedAt})
			}
		} else {
			tenantID := args[0].Value.(string)
			for _, a := range c.db.accounts {
				if a.tenantID == tenantID {
					out = append(out, []driver.Value{a.id, a.tenantID, a.name, a.slug, a.metaJSON, a.createdAt, a.updatedAt})
				}
			}
		}
		return &fakeAccountsRows{cols: cols, data: out}, nil

	case strings.HasPrefix(q, "SELECT COUNT(*) FROM account_members"):
		tenantID, accountID, role := args[0].Value.(string), args[1].Value.(string), args[2].Value.(string)
		var n int64
		for _, m := range c.db.members {
			if m.tenantID == tenantID && m.accountID == accountID && m.role == role {
				n++
			}
		}
		return &fakeAccountsRows{cols: []string{"count"}, data: [][]driver.Value{{n}}}, nil

	case strings.HasPrefix(q, "SELECT user_id FROM account_members"):
		key := args[0].Value.(string) + ":" + args[1].Value.(string) + ":" + args[2].Value.(string)
		if m, ok := c.db.members[key]; ok {
			return &fakeAccountsRows{cols: []string{"user_id"}, data: [][]driver.Value{{m.userID}}}, nil
		}
		return &fakeAccountsRows{cols: []string{"user_id"}}, nil

	case strings.HasPrefix(q, "SELECT account_id, user_id, role, joined_at"):
		cols := []string{"account_id", "user_id", "role", "joined_at"}
		var out [][]driver.Value
		if strings.Contains(q, "AND user_id = ") {
			key := args[0].Value.(string) + ":" + args[1].Value.(string) + ":" + args[2].Value.(string)
			if m, ok := c.db.members[key]; ok {
				out = append(out, []driver.Value{m.accountID, m.userID, m.role, m.joinedAt})
			}
		} else {
			tenantID, accountID := args[0].Value.(string), args[1].Value.(string)
			for _, m := range c.db.members {
				if m.tenantID == tenantID && m.accountID == accountID {
					out = append(out, []driver.Value{m.accountID, m.userID, m.role, m.joinedAt})
				}
			}
		}
		return &fakeAccountsRows{cols: cols, data: out}, nil

	case strings.HasPrefix(q, "SELECT id, tenant_id, account_id, email"):
		cols := []string{"id", "tenant_id", "account_id", "email", "role", "invited_by", "expires_at", "accepted_at", "created_at"}
		var out [][]driver.Value
		key := args[0].Value.(string) + ":" + args[1].Value.(string)
		if inv, ok := c.db.invitations[key]; ok {
			out = append(out, []driver.Value{inv.id, inv.tenantID, inv.accountID, inv.email, inv.role, inv.invitedBy, inv.expiresAt, inv.acceptedAt, inv.createdAt})
		}
		return &fakeAccountsRows{cols: cols, data: out}, nil
	}
	return &fakeAccountsRows{cols: []string{"id"}}, nil
}

type fakeAccountsRows struct {
	cols []string
	data [][]driver.Value
	idx  int
}

func (r *fakeAccountsRows) Columns() []string { return r.cols }
func (r *fakeAccountsRows) Close() error      { return nil }
func (r *fakeAccountsRows) Next(dest []driver.Value) error {
	if r.idx >= len(r.data) {
		return io.EOF
	}
	copy(dest, r.data[r.idx])
	r.idx++
	return nil
}
