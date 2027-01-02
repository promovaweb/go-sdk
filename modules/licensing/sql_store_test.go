package licensing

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

func TestMigrationsFS(t *testing.T) {
	mfs := Migrations()
	data, err := fs.ReadFile(mfs, "0001_create_licensing_tables.sql")
	if err != nil {
		t.Fatalf("read migration: %v", err)
	}
	sqlText := string(data)
	for _, want := range []string{
		"CREATE TABLE IF NOT EXISTS licenses",
		"CREATE TABLE IF NOT EXISTS license_activations",
		"tenant_id",
	} {
		if !strings.Contains(sqlText, want) {
			t.Errorf("migration missing %q", want)
		}
	}
}

func TestNewSQLStoreNilDB(t *testing.T) {
	if _, err := NewSQLStore(nil); !errors.Is(err, ErrNilDB) {
		t.Fatalf("expected ErrNilDB, got %v", err)
	}
}

func TestSQLStorePlaceholders(t *testing.T) {
	db := openLicensingMockDB(t)
	defer db.Close()

	sDefault, err := NewSQLStore(db)
	if err != nil {
		t.Fatalf("NewSQLStore: %v", err)
	}
	if got := sDefault.q("SELECT * FROM licenses WHERE tenant_id = ? AND id = ?"); got != "SELECT * FROM licenses WHERE tenant_id = ? AND id = ?" {
		t.Fatalf("unexpected default query: %s", got)
	}

	sPG, err := NewSQLStore(db, WithPostgresPlaceholders())
	if err != nil {
		t.Fatalf("NewSQLStore postgres: %v", err)
	}
	if got := sPG.q("SELECT * FROM licenses WHERE tenant_id = ? AND id = ?"); got != "SELECT * FROM licenses WHERE tenant_id = $1 AND id = $2" {
		t.Fatalf("unexpected postgres query: %s", got)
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
			db := openLicensingMockDB(t)
			defer db.Close()

			store, err := NewSQLStore(db, tc.opts...)
			if err != nil {
				t.Fatalf("NewSQLStore: %v", err)
			}

			ctx := context.Background()
			now := time.Date(2027, 1, 2, 10, 0, 0, 0, time.UTC)
			lic := License{
				ID:             "lic_1",
				TenantID:       "t1",
				Key:            "PRO-AAAA-BBBB-CCCC-DDDD",
				Product:        "cli-studio",
				Plan:           "team",
				CustomerID:     "cust_1",
				Status:         StatusActive,
				MaxActivations: 1,
				Entitlements:   []string{"sync"},
				CreatedAt:      now,
				UpdatedAt:      now,
			}

			if err := store.CreateLicense(ctx, "t1", lic); err != nil {
				t.Fatalf("CreateLicense: %v", err)
			}

			got, err := store.GetLicenseByKey(ctx, "t1", lic.Key)
			if err != nil {
				t.Fatalf("GetLicenseByKey: %v", err)
			}
			if got.ID != lic.ID || len(got.Entitlements) != 1 || got.Entitlements[0] != "sync" {
				t.Fatalf("unexpected license: %+v", got)
			}

			// Tenant isolation.
			if _, err := store.GetLicenseByKey(ctx, "t2", lic.Key); !errors.Is(err, ErrLicenseNotFound) {
				t.Fatalf("expected ErrLicenseNotFound for t2, got %v", err)
			}

			got.Status = StatusSuspended
			got.UpdatedAt = now.Add(time.Minute)
			if err := store.UpdateLicense(ctx, "t1", got); err != nil {
				t.Fatalf("UpdateLicense: %v", err)
			}
			byID, err := store.GetLicenseByID(ctx, "t1", lic.ID)
			if err != nil || byID.Status != StatusSuspended {
				t.Fatalf("expected suspended license, got %+v, err=%v", byID, err)
			}

			act, err := store.ActivateSeat(ctx, "t1", lic.ID, 1, Activation{
				Fingerprint: "hw-1",
				Label:       "Laptop",
				ActivatedAt: now,
				LastSeenAt:  now,
			})
			if err != nil || act.Fingerprint != "hw-1" {
				t.Fatalf("ActivateSeat: %+v, err=%v", act, err)
			}

			// Max activations reached for second fingerprint.
			if _, err := store.ActivateSeat(ctx, "t1", lic.ID, 1, Activation{
				Fingerprint: "hw-2",
				ActivatedAt: now,
				LastSeenAt:  now,
			}); !errors.Is(err, ErrMaxActivationsReached) {
				t.Fatalf("expected ErrMaxActivationsReached, got %v", err)
			}

			touched, err := store.TouchActivation(ctx, "t1", lic.ID, "hw-1", now.Add(time.Hour))
			if err != nil || !touched.LastSeenAt.Equal(now.Add(time.Hour)) {
				t.Fatalf("TouchActivation: %+v, err=%v", touched, err)
			}

			acts, err := store.ListActivations(ctx, "t1", lic.ID)
			if err != nil || len(acts) != 1 {
				t.Fatalf("ListActivations: %+v, err=%v", acts, err)
			}

			if err := store.DeleteActivation(ctx, "t1", lic.ID, "hw-1"); err != nil {
				t.Fatalf("DeleteActivation: %v", err)
			}
			if _, err := store.GetActivation(ctx, "t1", lic.ID, "hw-1"); !errors.Is(err, ErrActivationNotFound) {
				t.Fatalf("expected ErrActivationNotFound after delete, got %v", err)
			}
		})
	}
}

// --- In-memory database/sql/driver mock for 100% offline SQLStore testing ---

var (
	licMockOnce   sync.Once
	licMockMu     sync.Mutex
	licMockStores = map[string]*licMockState{}
	licMockSeq    int
)

type licMockLicense struct {
	id, tenantID, key, product, plan, customerID, status string
	maxActivations                                       int64
	entJSON, metaJSON                                    string
	expiresAt                                            any
	createdAt, updatedAt                                 time.Time
}

type licMockActivation struct {
	tenantID, licenseID, fingerprint, label string
	activatedAt, lastSeenAt                 time.Time
}

type licMockState struct {
	mu          sync.Mutex
	licenses    []*licMockLicense
	activations []*licMockActivation
}

func openLicensingMockDB(t *testing.T) *sql.DB {
	t.Helper()
	licMockOnce.Do(func() {
		sql.Register("licensing_mock", &licMockDriver{})
	})
	licMockMu.Lock()
	licMockSeq++
	dsn := "lic_" + time.Now().Format("150405.000000000") + "_" + string(rune('a'+licMockSeq%26))
	licMockStores[dsn] = &licMockState{}
	licMockMu.Unlock()

	db, err := sql.Open("licensing_mock", dsn)
	if err != nil {
		t.Fatalf("sql.Open: %v", err)
	}
	return db
}

type licMockDriver struct{}

func (d *licMockDriver) Open(name string) (driver.Conn, error) {
	licMockMu.Lock()
	st := licMockStores[name]
	licMockMu.Unlock()
	return &licMockConn{st: st}, nil
}

type licMockConn struct{ st *licMockState }

func (c *licMockConn) Prepare(string) (driver.Stmt, error) { return nil, errors.New("unsupported") }
func (c *licMockConn) Close() error                        { return nil }
func (c *licMockConn) Begin() (driver.Tx, error)           { return &licMockTx{}, nil }
func (c *licMockConn) BeginTx(context.Context, driver.TxOptions) (driver.Tx, error) {
	return &licMockTx{}, nil
}

type licMockTx struct{}

func (t *licMockTx) Commit() error   { return nil }
func (t *licMockTx) Rollback() error { return nil }

func (c *licMockConn) ExecContext(_ context.Context, query string, args []driver.NamedValue) (driver.Result, error) {
	c.st.mu.Lock()
	defer c.st.mu.Unlock()
	q := strings.ToUpper(strings.Join(strings.Fields(query), " "))

	switch {
	case strings.HasPrefix(q, "INSERT INTO LICENSES"):
		c.st.licenses = append(c.st.licenses, &licMockLicense{
			id:             args[0].Value.(string),
			tenantID:       args[1].Value.(string),
			key:            args[2].Value.(string),
			product:        args[3].Value.(string),
			plan:           args[4].Value.(string),
			customerID:     args[5].Value.(string),
			status:         args[6].Value.(string),
			maxActivations: args[7].Value.(int64),
			entJSON:        args[8].Value.(string),
			expiresAt:      args[9].Value,
			metaJSON:       args[10].Value.(string),
			createdAt:      args[11].Value.(time.Time),
			updatedAt:      args[12].Value.(time.Time),
		})
		return driver.RowsAffected(1), nil

	case strings.HasPrefix(q, "UPDATE LICENSES"):
		for _, l := range c.st.licenses {
			if l.tenantID == args[10].Value.(string) && l.id == args[11].Value.(string) {
				l.key = args[0].Value.(string)
				l.product = args[1].Value.(string)
				l.plan = args[2].Value.(string)
				l.customerID = args[3].Value.(string)
				l.status = args[4].Value.(string)
				l.maxActivations = args[5].Value.(int64)
				l.entJSON = args[6].Value.(string)
				l.expiresAt = args[7].Value
				l.metaJSON = args[8].Value.(string)
				l.updatedAt = args[9].Value.(time.Time)
				return driver.RowsAffected(1), nil
			}
		}
		return driver.RowsAffected(0), nil

	case strings.HasPrefix(q, "INSERT INTO LICENSE_ACTIVATIONS"):
		c.st.activations = append(c.st.activations, &licMockActivation{
			tenantID:    args[0].Value.(string),
			licenseID:   args[1].Value.(string),
			fingerprint: args[2].Value.(string),
			label:       args[3].Value.(string),
			activatedAt: args[4].Value.(time.Time),
			lastSeenAt:  args[5].Value.(time.Time),
		})
		return driver.RowsAffected(1), nil

	case strings.HasPrefix(q, "UPDATE LICENSE_ACTIVATIONS SET LABEL"):
		for _, a := range c.st.activations {
			if a.tenantID == args[2].Value.(string) && a.licenseID == args[3].Value.(string) && a.fingerprint == args[4].Value.(string) {
				a.label = args[0].Value.(string)
				a.lastSeenAt = args[1].Value.(time.Time)
				return driver.RowsAffected(1), nil
			}
		}
		return driver.RowsAffected(0), nil

	case strings.HasPrefix(q, "UPDATE LICENSE_ACTIVATIONS SET LAST_SEEN_AT"):
		for _, a := range c.st.activations {
			if a.tenantID == args[1].Value.(string) && a.licenseID == args[2].Value.(string) && a.fingerprint == args[3].Value.(string) {
				a.lastSeenAt = args[0].Value.(time.Time)
				return driver.RowsAffected(1), nil
			}
		}
		return driver.RowsAffected(0), nil

	case strings.HasPrefix(q, "DELETE FROM LICENSE_ACTIVATIONS"):
		for i, a := range c.st.activations {
			if a.tenantID == args[0].Value.(string) && a.licenseID == args[1].Value.(string) && a.fingerprint == args[2].Value.(string) {
				c.st.activations = append(c.st.activations[:i], c.st.activations[i+1:]...)
				return driver.RowsAffected(1), nil
			}
		}
		return driver.RowsAffected(0), nil
	}
	return driver.RowsAffected(0), nil
}

func (c *licMockConn) QueryContext(_ context.Context, query string, args []driver.NamedValue) (driver.Rows, error) {
	c.st.mu.Lock()
	defer c.st.mu.Unlock()
	q := strings.ToUpper(strings.Join(strings.Fields(query), " "))

	switch {
	case strings.HasPrefix(q, "SELECT 1 FROM LICENSES") && strings.Contains(q, "OR LICENSE_KEY"):
		for _, l := range c.st.licenses {
			if l.tenantID == args[0].Value.(string) && (l.id == args[1].Value.(string) || l.key == args[2].Value.(string)) {
				return &licMockRows{cols: []string{"1"}, rows: [][]driver.Value{{int64(1)}}}, nil
			}
		}
		return &licMockRows{cols: []string{"1"}}, nil

	case strings.HasPrefix(q, "SELECT 1 FROM LICENSES"):
		for _, l := range c.st.licenses {
			if l.tenantID == args[0].Value.(string) && l.id == args[1].Value.(string) {
				return &licMockRows{cols: []string{"1"}, rows: [][]driver.Value{{int64(1)}}}, nil
			}
		}
		return &licMockRows{cols: []string{"1"}}, nil

	case strings.Contains(q, "FROM LICENSES") && strings.Contains(q, "LICENSE_KEY ="):
		var out [][]driver.Value
		for _, l := range c.st.licenses {
			if l.tenantID == args[0].Value.(string) && l.key == args[1].Value.(string) {
				out = append(out, []driver.Value{l.id, l.tenantID, l.key, l.product, l.plan, l.customerID, l.status, l.maxActivations, l.entJSON, l.expiresAt, l.metaJSON, l.createdAt, l.updatedAt})
				break
			}
		}
		return &licMockRows{cols: []string{"id", "tenant_id", "license_key", "product", "plan", "customer_id", "status", "max_activations", "entitlements_json", "expires_at", "metadata_json", "created_at", "updated_at"}, rows: out}, nil

	case strings.Contains(q, "FROM LICENSES"):
		var out [][]driver.Value
		for _, l := range c.st.licenses {
			if l.tenantID == args[0].Value.(string) && l.id == args[1].Value.(string) {
				out = append(out, []driver.Value{l.id, l.tenantID, l.key, l.product, l.plan, l.customerID, l.status, l.maxActivations, l.entJSON, l.expiresAt, l.metaJSON, l.createdAt, l.updatedAt})
				break
			}
		}
		return &licMockRows{cols: []string{"id", "tenant_id", "license_key", "product", "plan", "customer_id", "status", "max_activations", "entitlements_json", "expires_at", "metadata_json", "created_at", "updated_at"}, rows: out}, nil

	case strings.HasPrefix(q, "SELECT COUNT(*) FROM LICENSE_ACTIVATIONS"):
		var cnt int64
		for _, a := range c.st.activations {
			if a.tenantID == args[0].Value.(string) && a.licenseID == args[1].Value.(string) {
				cnt++
			}
		}
		return &licMockRows{cols: []string{"count"}, rows: [][]driver.Value{{cnt}}}, nil

	case strings.Contains(q, "FROM LICENSE_ACTIVATIONS") && strings.Contains(q, "FINGERPRINT ="):
		var out [][]driver.Value
		for _, a := range c.st.activations {
			if a.tenantID == args[0].Value.(string) && a.licenseID == args[1].Value.(string) && a.fingerprint == args[2].Value.(string) {
				out = append(out, []driver.Value{a.licenseID, a.fingerprint, a.label, a.activatedAt, a.lastSeenAt})
				break
			}
		}
		return &licMockRows{cols: []string{"license_id", "fingerprint", "label", "activated_at", "last_seen_at"}, rows: out}, nil

	case strings.Contains(q, "FROM LICENSE_ACTIVATIONS"):
		var out [][]driver.Value
		for _, a := range c.st.activations {
			if a.tenantID == args[0].Value.(string) && a.licenseID == args[1].Value.(string) {
				out = append(out, []driver.Value{a.licenseID, a.fingerprint, a.label, a.activatedAt, a.lastSeenAt})
			}
		}
		return &licMockRows{cols: []string{"license_id", "fingerprint", "label", "activated_at", "last_seen_at"}, rows: out}, nil
	}
	return &licMockRows{}, nil
}

type licMockRows struct {
	cols []string
	rows [][]driver.Value
	idx  int
}

func (r *licMockRows) Columns() []string { return r.cols }
func (r *licMockRows) Close() error      { return nil }
func (r *licMockRows) Next(dest []driver.Value) error {
	if r.idx >= len(r.rows) {
		return io.EOF
	}
	copy(dest, r.rows[r.idx])
	r.idx++
	return nil
}
