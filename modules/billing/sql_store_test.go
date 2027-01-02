package billing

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
	data, err := fs.ReadFile(mfs, "0001_create_billing_tables.sql")
	if err != nil {
		t.Fatalf("read migration: %v", err)
	}
	sqlText := string(data)
	for _, want := range []string{
		"CREATE TABLE IF NOT EXISTS products",
		"CREATE TABLE IF NOT EXISTS plans",
		"CREATE TABLE IF NOT EXISTS addons",
		"CREATE TABLE IF NOT EXISTS billing_profiles",
		"CREATE TABLE IF NOT EXISTS subscriptions",
		"CREATE TABLE IF NOT EXISTS allowance_grants",
		"CREATE TABLE IF NOT EXISTS entitlements",
		"CREATE TABLE IF NOT EXISTS usage_logs",
		"CREATE TABLE IF NOT EXISTS invoices",
		"CREATE TABLE IF NOT EXISTS refunds",
		"CREATE TABLE IF NOT EXISTS coupons",
		"CREATE TABLE IF NOT EXISTS audit_logs",
		"tenant_id",
		"BIGINT",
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
	db := openBillingMockDB(t)
	defer db.Close()

	sDefault, err := NewSQLStore(db)
	if err != nil {
		t.Fatalf("NewSQLStore: %v", err)
	}
	if got := sDefault.q("SELECT * FROM plans WHERE tenant_id = ? AND id = ?"); got != "SELECT * FROM plans WHERE tenant_id = ? AND id = ?" {
		t.Fatalf("unexpected default query: %s", got)
	}

	sPG, err := NewSQLStore(db, WithPostgresPlaceholders())
	if err != nil {
		t.Fatalf("NewSQLStore postgres: %v", err)
	}
	if got := sPG.q("SELECT * FROM plans WHERE tenant_id = ? AND id = ?"); got != "SELECT * FROM plans WHERE tenant_id = $1 AND id = $2" {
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
			db := openBillingMockDB(t)
			defer db.Close()

			store, err := NewSQLStore(db, tc.opts...)
			if err != nil {
				t.Fatalf("NewSQLStore: %v", err)
			}

			ctx := context.Background()
			now := time.Date(2027, 1, 2, 10, 0, 0, 0, time.UTC)
			subj := Subject{Kind: SubjectAccount, ID: "acc_1"}

			// Plan CRUD
			plan, err := store.UpsertPlan(ctx, "t1", Plan{
				ID:              "plan_1",
				Code:            "pro",
				Name:            "Pro",
				PriceCents:      9900,
				Currency:        "BRL",
				BillingInterval: IntervalMonth,
				Features:        map[string]bool{"sso": true},
				Active:          true,
			})
			if err != nil || plan.PriceCents != 9900 {
				t.Fatalf("UpsertPlan: %+v, err=%v", plan, err)
			}
			gotPlan, err := store.GetPlanByCode(ctx, "t1", "pro")
			if err != nil || gotPlan.ID != "plan_1" || !gotPlan.Features["sso"] {
				t.Fatalf("GetPlanByCode: %+v, err=%v", gotPlan, err)
			}
			if _, err := store.GetPlan(ctx, "t2", "plan_1"); !errors.Is(err, ErrNotFound) {
				t.Fatalf("expected ErrNotFound for t2, got %v", err)
			}

			// Subscription CRUD
			sub, err := store.SaveSubscription(ctx, "t1", Subscription{
				ID:                 "sub_1",
				Subject:            subj,
				PlanID:             "plan_1",
				Status:             SubStatusActive,
				Quantity:           1,
				CurrentPeriodStart: now,
				CurrentPeriodEnd:   now.AddDate(0, 1, 0),
				QuotaPeriodStart:   now,
				QuotaPeriodEnd:     now.AddDate(0, 1, 0),
				CreatedAt:          now,
				UpdatedAt:          now,
			})
			if err != nil || sub.ID != "sub_1" {
				t.Fatalf("SaveSubscription: %+v, err=%v", sub, err)
			}
			activeSub, err := store.GetActiveSubscription(ctx, "t1", subj)
			if err != nil || activeSub.ID != "sub_1" {
				t.Fatalf("GetActiveSubscription: %+v, err=%v", activeSub, err)
			}

			// Invoice numbering & CRUD
			num, err := store.NextInvoiceNumber(ctx, "t1", 2027)
			if err != nil || num != "INV-2027-00001" {
				t.Fatalf("NextInvoiceNumber: %q, err=%v", num, err)
			}
			inv, err := store.SaveInvoice(ctx, "t1", Invoice{
				ID:         "inv_1",
				Number:     num,
				Subject:    subj,
				Status:     InvoiceOpen,
				Currency:   "BRL",
				TotalCents: 9900,
				DueAt:      now.AddDate(0, 0, 7),
				CreatedAt:  now,
			})
			if err != nil || inv.TotalCents != 9900 {
				t.Fatalf("SaveInvoice: %+v, err=%v", inv, err)
			}
			gotInv, err := store.GetInvoice(ctx, "t1", "inv_1")
			if err != nil || gotInv.Number != num {
				t.Fatalf("GetInvoice: %+v, err=%v", gotInv, err)
			}
		})
	}
}

// --- In-memory database/sql/driver mock for 100% offline SQLStore testing ---

var (
	billingMockOnce   sync.Once
	billingMockMu     sync.Mutex
	billingMockStores = map[string]*billingMockState{}
	billingMockSeq    int
)

type billingMockState struct {
	mu    sync.Mutex
	plans [][]driver.Value
	subs  [][]driver.Value
	invs  [][]driver.Value
	seqs  map[string]int64
}

func openBillingMockDB(t *testing.T) *sql.DB {
	t.Helper()
	billingMockOnce.Do(func() {
		sql.Register("billing_mock", &billingMockDriver{})
	})
	billingMockMu.Lock()
	billingMockSeq++
	dsn := "bill_" + time.Now().Format("150405.000000000") + "_" + string(rune('a'+billingMockSeq%26))
	billingMockStores[dsn] = &billingMockState{seqs: map[string]int64{}}
	billingMockMu.Unlock()

	db, err := sql.Open("billing_mock", dsn)
	if err != nil {
		t.Fatalf("sql.Open: %v", err)
	}
	return db
}

type billingMockDriver struct{}

func (d *billingMockDriver) Open(name string) (driver.Conn, error) {
	billingMockMu.Lock()
	st := billingMockStores[name]
	billingMockMu.Unlock()
	return &billingMockConn{st: st}, nil
}

type billingMockConn struct{ st *billingMockState }

func (c *billingMockConn) Prepare(string) (driver.Stmt, error) { return nil, errors.New("unsupported") }
func (c *billingMockConn) Close() error                        { return nil }
func (c *billingMockConn) Begin() (driver.Tx, error)           { return &billingMockTx{}, nil }
func (c *billingMockConn) BeginTx(context.Context, driver.TxOptions) (driver.Tx, error) {
	return &billingMockTx{}, nil
}

type billingMockTx struct{}

func (t *billingMockTx) Commit() error   { return nil }
func (t *billingMockTx) Rollback() error { return nil }

func copyArgs(args []driver.NamedValue) []driver.Value {
	out := make([]driver.Value, len(args))
	for i, a := range args {
		out[i] = a.Value
	}
	return out
}

func (c *billingMockConn) ExecContext(_ context.Context, query string, args []driver.NamedValue) (driver.Result, error) {
	c.st.mu.Lock()
	defer c.st.mu.Unlock()
	q := strings.ToUpper(strings.Join(strings.Fields(query), " "))

	switch {
	case strings.HasPrefix(q, "DELETE FROM PLANS"):
		var kept [][]driver.Value
		for _, r := range c.st.plans {
			if !(r[1] == args[0].Value && r[0] == args[1].Value) {
				kept = append(kept, r)
			}
		}
		c.st.plans = kept
	case strings.HasPrefix(q, "INSERT INTO PLANS"):
		c.st.plans = append(c.st.plans, copyArgs(args))
	case strings.HasPrefix(q, "DELETE FROM SUBSCRIPTIONS"):
		var kept [][]driver.Value
		for _, r := range c.st.subs {
			if !(r[1] == args[0].Value && r[0] == args[1].Value) {
				kept = append(kept, r)
			}
		}
		c.st.subs = kept
	case strings.HasPrefix(q, "INSERT INTO SUBSCRIPTIONS"):
		c.st.subs = append(c.st.subs, copyArgs(args))
	case strings.HasPrefix(q, "DELETE FROM INVOICES"):
		var kept [][]driver.Value
		for _, r := range c.st.invs {
			if !(r[1] == args[0].Value && r[0] == args[1].Value) {
				kept = append(kept, r)
			}
		}
		c.st.invs = kept
	case strings.HasPrefix(q, "INSERT INTO INVOICES"):
		c.st.invs = append(c.st.invs, copyArgs(args))
	case strings.HasPrefix(q, "INSERT INTO BILLING_SEQUENCES"):
		k := args[0].Value.(string) + "|" + args[1].Value.(string) + "|" + string(rune(args[2].Value.(int64)))
		c.st.seqs[k] = args[3].Value.(int64)
	case strings.HasPrefix(q, "UPDATE BILLING_SEQUENCES"):
		k := args[1].Value.(string) + "|" + args[2].Value.(string) + "|" + string(rune(args[3].Value.(int64)))
		c.st.seqs[k] = args[0].Value.(int64)
	}
	return driver.RowsAffected(1), nil
}

func (c *billingMockConn) QueryContext(_ context.Context, query string, args []driver.NamedValue) (driver.Rows, error) {
	c.st.mu.Lock()
	defer c.st.mu.Unlock()
	q := strings.ToUpper(strings.Join(strings.Fields(query), " "))

	switch {
	case strings.Contains(q, "FROM PLANS") && strings.Contains(q, "CODE ="):
		var out [][]driver.Value
		for _, r := range c.st.plans {
			if r[1] == args[0].Value && r[3] == args[1].Value {
				out = append(out, r)
				break
			}
		}
		return &billingMockRows{ncols: 20, rows: out}, nil
	case strings.Contains(q, "FROM PLANS"):
		var out [][]driver.Value
		for _, r := range c.st.plans {
			if r[1] == args[0].Value && r[0] == args[1].Value {
				out = append(out, r)
				break
			}
		}
		return &billingMockRows{ncols: 20, rows: out}, nil
	case strings.Contains(q, "FROM SUBSCRIPTIONS") && strings.Contains(q, "STATUS IN"):
		var out [][]driver.Value
		for _, r := range c.st.subs {
			if r[1] == args[0].Value && r[2] == args[1].Value && r[3] == args[2].Value {
				out = append(out, r)
				break
			}
		}
		return &billingMockRows{ncols: 23, rows: out}, nil
	case strings.Contains(q, "FROM BILLING_SEQUENCES"):
		k := args[0].Value.(string) + "|" + args[1].Value.(string) + "|" + string(rune(args[2].Value.(int64)))
		if v, ok := c.st.seqs[k]; ok {
			return &billingMockRows{ncols: 1, rows: [][]driver.Value{{v}}}, nil
		}
		return &billingMockRows{ncols: 1}, nil
	case strings.Contains(q, "FROM INVOICES"):
		var out [][]driver.Value
		for _, r := range c.st.invs {
			if r[1] == args[0].Value && r[0] == args[1].Value {
				out = append(out, r)
				break
			}
		}
		return &billingMockRows{ncols: 24, rows: out}, nil
	}
	return &billingMockRows{}, nil
}

type billingMockRows struct {
	ncols int
	rows  [][]driver.Value
	idx   int
}

func (r *billingMockRows) Columns() []string {
	cols := make([]string, r.ncols)
	for i := range cols {
		cols[i] = "c"
	}
	return cols
}
func (r *billingMockRows) Close() error { return nil }
func (r *billingMockRows) Next(dest []driver.Value) error {
	if r.idx >= len(r.rows) {
		return io.EOF
	}
	copy(dest, r.rows[r.idx])
	r.idx++
	return nil
}
