package credits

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
	data, err := fs.ReadFile(mfs, "0001_create_credits_tables.sql")
	if err != nil {
		t.Fatalf("read migration: %v", err)
	}
	sqlText := string(data)
	for _, want := range []string{
		"CREATE TABLE IF NOT EXISTS credit_lots",
		"CREATE TABLE IF NOT EXISTS credit_ledger_entries",
		"CREATE TABLE IF NOT EXISTS credit_holds",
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
	db := openCreditsMockDB(t)
	defer db.Close()

	sDefault, err := NewSQLStore(db)
	if err != nil {
		t.Fatalf("NewSQLStore: %v", err)
	}
	if got := sDefault.q("SELECT * FROM credit_lots WHERE tenant_id = ? AND wallet_id = ?"); got != "SELECT * FROM credit_lots WHERE tenant_id = ? AND wallet_id = ?" {
		t.Fatalf("unexpected default query: %s", got)
	}

	sPG, err := NewSQLStore(db, WithPostgresPlaceholders())
	if err != nil {
		t.Fatalf("NewSQLStore postgres: %v", err)
	}
	if got := sPG.q("SELECT * FROM credit_lots WHERE tenant_id = ? AND wallet_id = ?"); got != "SELECT * FROM credit_lots WHERE tenant_id = $1 AND wallet_id = $2" {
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
			db := openCreditsMockDB(t)
			defer db.Close()

			store, err := NewSQLStore(db, tc.opts...)
			if err != nil {
				t.Fatalf("NewSQLStore: %v", err)
			}

			ctx := context.Background()
			now := time.Date(2027, 1, 2, 10, 0, 0, 0, time.UTC)
			seq := 0
			newID := func() string {
				seq++
				return "cr_" + string(rune('0'+seq))
			}

			grantEntry, err := store.Grant(ctx, "t1", "w1", GrantRequest{
				ActorID:        "u1",
				Amount:         100,
				IdempotencyKey: "g1",
				Source:         "topup",
				Now:            now,
				NewID:          newID,
			})
			if err != nil {
				t.Fatalf("Grant: %v", err)
			}
			if grantEntry.BalanceAfter != 100 {
				t.Fatalf("expected balance 100, got %d", grantEntry.BalanceAfter)
			}

			debitEntry, err := store.Debit(ctx, "t1", "w1", DebitRequest{
				ActorID: "u1",
				Amount:  30,
				Source:  "usage",
				Now:     now.Add(time.Minute),
				NewID:   newID,
			})
			if err != nil {
				t.Fatalf("Debit: %v", err)
			}
			if debitEntry.BalanceAfter != 70 {
				t.Fatalf("expected balance 70, got %d", debitEntry.BalanceAfter)
			}

			hold, err := store.Reserve(ctx, "t1", "w1", ReserveRequest{
				ActorID: "u1",
				Amount:  20,
				Now:     now.Add(2 * time.Minute),
				NewID:   newID,
			})
			if err != nil {
				t.Fatalf("Reserve: %v", err)
			}

			bal, err := store.Balance(ctx, "t1", "w1", now.Add(3*time.Minute), newID)
			if err != nil {
				t.Fatalf("Balance: %v", err)
			}
			if bal.Available != 50 || bal.Reserved != 20 || bal.Total != 70 {
				t.Fatalf("unexpected balance: %+v", bal)
			}

			commitEntry, err := store.Commit(ctx, "t1", hold.ID, CommitRequest{
				ActorID:      "u1",
				ActualAmount: 15,
				Now:          now.Add(4 * time.Minute),
				NewID:        newID,
			})
			if err != nil {
				t.Fatalf("Commit: %v", err)
			}
			if commitEntry.BalanceAfter != 55 {
				t.Fatalf("expected balance 55 after partial commit, got %d", commitEntry.BalanceAfter)
			}

			stmt, err := store.Statement(ctx, "t1", "w1", now.Add(5*time.Minute), newID, 10, 0)
			if err != nil {
				t.Fatalf("Statement: %v", err)
			}
			if len(stmt) != 4 {
				t.Fatalf("expected 4 ledger entries, got %d", len(stmt))
			}

			// Tenant isolation check.
			otherBal, err := store.Balance(ctx, "t2", "w1", now.Add(5*time.Minute), newID)
			if err != nil {
				t.Fatalf("Balance t2: %v", err)
			}
			if otherBal.Total != 0 {
				t.Fatalf("expected 0 balance for t2, got %+v", otherBal)
			}
		})
	}
}

// --- In-memory database/sql/driver mock for 100% offline SQLStore testing ---

var (
	creditsMockOnce   sync.Once
	creditsMockMu     sync.Mutex
	creditsMockStores = map[string]*creditsMockState{}
	creditsMockSeq    int
)

type creditsMockLot struct {
	id, tenantID, walletID string
	remaining              int64
	expiresAt              any
	createdAt              time.Time
	seq                    int64
}

type creditsMockEntry struct {
	id, tenantID, walletID, actorID, kind string
	amount, balanceAfter                  int64
	idempKey, source, meter               string
	expiresAt                             any
	metaJSON                              string
	createdAt                             time.Time
}

type creditsMockHold struct {
	id, tenantID, walletID string
	amount                 int64
	status, idempKey       string
	allocsJSON             string
	createdAt              time.Time
}

type creditsMockState struct {
	mu      sync.Mutex
	lots    []*creditsMockLot
	entries []*creditsMockEntry
	holds   []*creditsMockHold
}

func openCreditsMockDB(t *testing.T) *sql.DB {
	t.Helper()
	creditsMockOnce.Do(func() {
		sql.Register("credits_mock", &creditsMockDriver{})
	})
	creditsMockMu.Lock()
	creditsMockSeq++
	dsn := "credits_" + time.Now().Format("150405.000000000") + "_" + string(rune('a'+creditsMockSeq%26))
	creditsMockStores[dsn] = &creditsMockState{}
	creditsMockMu.Unlock()

	db, err := sql.Open("credits_mock", dsn)
	if err != nil {
		t.Fatalf("sql.Open: %v", err)
	}
	return db
}

type creditsMockDriver struct{}

func (d *creditsMockDriver) Open(name string) (driver.Conn, error) {
	creditsMockMu.Lock()
	st := creditsMockStores[name]
	creditsMockMu.Unlock()
	return &creditsMockConn{st: st}, nil
}

type creditsMockConn struct{ st *creditsMockState }

func (c *creditsMockConn) Prepare(string) (driver.Stmt, error) { return nil, errors.New("unsupported") }
func (c *creditsMockConn) Close() error                        { return nil }
func (c *creditsMockConn) Begin() (driver.Tx, error)           { return &creditsMockTx{}, nil }
func (c *creditsMockConn) BeginTx(context.Context, driver.TxOptions) (driver.Tx, error) {
	return &creditsMockTx{}, nil
}

type creditsMockTx struct{}

func (t *creditsMockTx) Commit() error   { return nil }
func (t *creditsMockTx) Rollback() error { return nil }

func (c *creditsMockConn) ExecContext(_ context.Context, query string, args []driver.NamedValue) (driver.Result, error) {
	c.st.mu.Lock()
	defer c.st.mu.Unlock()
	q := strings.ToUpper(strings.Join(strings.Fields(query), " "))

	switch {
	case strings.HasPrefix(q, "INSERT INTO CREDIT_LOTS"):
		c.st.lots = append(c.st.lots, &creditsMockLot{
			id:        args[0].Value.(string),
			tenantID:  args[1].Value.(string),
			walletID:  args[2].Value.(string),
			remaining: args[3].Value.(int64),
			expiresAt: args[4].Value,
			createdAt: args[5].Value.(time.Time),
			seq:       args[6].Value.(int64),
		})
	case strings.HasPrefix(q, "UPDATE CREDIT_LOTS SET REMAINING = 0"):
		for _, l := range c.st.lots {
			if l.tenantID == args[0].Value.(string) && l.id == args[1].Value.(string) {
				l.remaining = 0
			}
		}
	case strings.HasPrefix(q, "UPDATE CREDIT_LOTS SET REMAINING = REMAINING -"):
		delta := args[0].Value.(int64)
		for _, l := range c.st.lots {
			if l.tenantID == args[1].Value.(string) && l.id == args[2].Value.(string) {
				l.remaining -= delta
			}
		}
	case strings.HasPrefix(q, "UPDATE CREDIT_LOTS SET REMAINING = REMAINING +"):
		delta := args[0].Value.(int64)
		for _, l := range c.st.lots {
			if l.tenantID == args[1].Value.(string) && l.id == args[2].Value.(string) {
				l.remaining += delta
			}
		}
	case strings.HasPrefix(q, "INSERT INTO CREDIT_LEDGER_ENTRIES"):
		c.st.entries = append(c.st.entries, &creditsMockEntry{
			id:           args[0].Value.(string),
			tenantID:     args[1].Value.(string),
			walletID:     args[2].Value.(string),
			actorID:      args[3].Value.(string),
			kind:         args[4].Value.(string),
			amount:       args[5].Value.(int64),
			balanceAfter: args[6].Value.(int64),
			idempKey:     args[7].Value.(string),
			source:       args[8].Value.(string),
			meter:        args[9].Value.(string),
			expiresAt:    args[10].Value,
			metaJSON:     args[11].Value.(string),
			createdAt:    args[12].Value.(time.Time),
		})
	case strings.HasPrefix(q, "INSERT INTO CREDIT_HOLDS"):
		c.st.holds = append(c.st.holds, &creditsMockHold{
			id:         args[0].Value.(string),
			tenantID:   args[1].Value.(string),
			walletID:   args[2].Value.(string),
			amount:     args[3].Value.(int64),
			status:     args[4].Value.(string),
			idempKey:   args[5].Value.(string),
			allocsJSON: args[6].Value.(string),
			createdAt:  args[7].Value.(time.Time),
		})
	case strings.HasPrefix(q, "UPDATE CREDIT_HOLDS SET STATUS"):
		for _, h := range c.st.holds {
			if h.tenantID == args[1].Value.(string) && h.id == args[2].Value.(string) {
				h.status = args[0].Value.(string)
			}
		}
	}
	return driver.RowsAffected(1), nil
}

func (c *creditsMockConn) QueryContext(_ context.Context, query string, args []driver.NamedValue) (driver.Rows, error) {
	c.st.mu.Lock()
	defer c.st.mu.Unlock()
	q := strings.ToUpper(strings.Join(strings.Fields(query), " "))

	switch {
	case strings.Contains(q, "SELECT MAX(SEQ) FROM CREDIT_LOTS"):
		var maxSeq int64
		for _, l := range c.st.lots {
			if l.tenantID == args[0].Value.(string) && l.walletID == args[1].Value.(string) && l.seq > maxSeq {
				maxSeq = l.seq
			}
		}
		return &creditsMockRows{cols: []string{"max"}, rows: [][]driver.Value{{maxSeq}}}, nil

	case strings.Contains(q, "FROM CREDIT_LOTS WHERE"):
		var out [][]driver.Value
		for _, l := range c.st.lots {
			if l.tenantID == args[0].Value.(string) && l.walletID == args[1].Value.(string) && l.remaining > 0 {
				out = append(out, []driver.Value{l.id, l.remaining, l.expiresAt, l.createdAt, l.seq})
			}
		}
		return &creditsMockRows{cols: []string{"id", "remaining", "expires_at", "created_at", "seq"}, rows: out}, nil

	case strings.Contains(q, "FROM CREDIT_LEDGER_ENTRIES") && strings.Contains(q, "AND IDEMPOTENCY_KEY ="):
		var out [][]driver.Value
		for _, e := range c.st.entries {
			if e.tenantID == args[0].Value.(string) && e.walletID == args[1].Value.(string) && e.kind == args[2].Value.(string) && e.idempKey == args[3].Value.(string) {
				out = append(out, []driver.Value{e.id, e.tenantID, e.walletID, e.actorID, e.kind, e.amount, e.balanceAfter, e.idempKey, e.source, e.meter, e.expiresAt, e.metaJSON, e.createdAt})
				break
			}
		}
		return &creditsMockRows{cols: []string{"id", "tenant_id", "wallet_id", "actor_id", "kind", "amount", "balance_after", "idempotency_key", "source", "meter", "expires_at", "metadata_json", "created_at"}, rows: out}, nil

	case strings.Contains(q, "FROM CREDIT_LEDGER_ENTRIES"):
		var out [][]driver.Value
		for _, e := range c.st.entries {
			if e.tenantID == args[0].Value.(string) && e.walletID == args[1].Value.(string) {
				out = append(out, []driver.Value{e.id, e.tenantID, e.walletID, e.actorID, e.kind, e.amount, e.balanceAfter, e.idempKey, e.source, e.meter, e.expiresAt, e.metaJSON, e.createdAt})
			}
		}
		return &creditsMockRows{cols: []string{"id", "tenant_id", "wallet_id", "actor_id", "kind", "amount", "balance_after", "idempotency_key", "source", "meter", "expires_at", "metadata_json", "created_at"}, rows: out}, nil

	case strings.Contains(q, "COALESCE(SUM(AMOUNT), 0) FROM CREDIT_HOLDS"):
		var sum int64
		for _, h := range c.st.holds {
			if h.tenantID == args[0].Value.(string) && h.walletID == args[1].Value.(string) && h.status == args[2].Value.(string) {
				sum += h.amount
			}
		}
		return &creditsMockRows{cols: []string{"sum"}, rows: [][]driver.Value{{sum}}}, nil

	case strings.Contains(q, "FROM CREDIT_HOLDS") && strings.Contains(q, "ALLOCATIONS_JSON"):
		var out [][]driver.Value
		for _, h := range c.st.holds {
			if h.tenantID == args[0].Value.(string) && h.id == args[1].Value.(string) {
				out = append(out, []driver.Value{h.walletID, h.amount, h.status, h.allocsJSON})
				break
			}
		}
		return &creditsMockRows{cols: []string{"wallet_id", "amount", "status", "allocations_json"}, rows: out}, nil

	case strings.Contains(q, "FROM CREDIT_HOLDS"):
		var out [][]driver.Value
		for _, h := range c.st.holds {
			if h.tenantID == args[0].Value.(string) && h.walletID == args[1].Value.(string) && h.idempKey == args[2].Value.(string) {
				out = append(out, []driver.Value{h.id, h.tenantID, h.walletID, h.amount, h.status, h.idempKey, h.createdAt})
				break
			}
		}
		return &creditsMockRows{cols: []string{"id", "tenant_id", "wallet_id", "amount", "status", "idempotency_key", "created_at"}, rows: out}, nil
	}
	return &creditsMockRows{}, nil
}

type creditsMockRows struct {
	cols []string
	rows [][]driver.Value
	idx  int
}

func (r *creditsMockRows) Columns() []string { return r.cols }
func (r *creditsMockRows) Close() error      { return nil }
func (r *creditsMockRows) Next(dest []driver.Value) error {
	if r.idx >= len(r.rows) {
		return io.EOF
	}
	copy(dest, r.rows[r.idx])
	r.idx++
	return nil
}
