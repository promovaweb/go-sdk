package pipeline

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
	entries, err := fs.ReadDir(Migrations(), ".")
	if err != nil {
		t.Fatalf("ReadDir(Migrations()): %v", err)
	}
	if len(entries) == 0 {
		t.Fatal("expected at least one embedded migration file")
	}
	data, err := fs.ReadFile(Migrations(), "0001_create_pipeline_tables.sql")
	if err != nil {
		t.Fatalf("ReadFile(0001_create_pipeline_tables.sql): %v", err)
	}
	sqlText := string(data)
	for _, table := range []string{"pipelines", "pipeline_stages", "pipeline_deals"} {
		if !strings.Contains(sqlText, "CREATE TABLE IF NOT EXISTS "+table) {
			t.Errorf("migration missing table %q", table)
		}
	}
}

func TestSQLStorePlaceholders(t *testing.T) {
	if _, err := NewSQLStore(nil); !errors.Is(err, ErrNilDB) {
		t.Fatalf("expected ErrNilDB, got %v", err)
	}

	db := openStubPipelineDB(t)
	sDefault, err := NewSQLStore(db)
	if err != nil {
		t.Fatalf("NewSQLStore: %v", err)
	}
	if got := sDefault.q("SELECT * FROM pipelines WHERE tenant_id = ? AND id = ?"); got != "SELECT * FROM pipelines WHERE tenant_id = ? AND id = ?" {
		t.Fatalf("unexpected default query: %s", got)
	}

	sPG, err := NewSQLStore(db, WithPostgresPlaceholders())
	if err != nil {
		t.Fatalf("NewSQLStore(pg): %v", err)
	}
	if got := sPG.q("SELECT * FROM pipelines WHERE tenant_id = ? AND id = ?"); got != "SELECT * FROM pipelines WHERE tenant_id = $1 AND id = $2" {
		t.Fatalf("unexpected postgres query: %s", got)
	}
}

func TestSQLStoreCRUD(t *testing.T) {
	db := openStubPipelineDB(t)
	store, err := NewSQLStore(db)
	if err != nil {
		t.Fatalf("NewSQLStore: %v", err)
	}
	ctx := context.Background()
	now := time.Date(2027, 1, 2, 10, 0, 0, 0, time.UTC)

	p := Pipeline{ID: "pip_1", TenantID: "t1", Name: "Sales", Currency: "BRL", CreatedAt: now}
	if err := store.SavePipeline(ctx, p); err != nil {
		t.Fatalf("SavePipeline: %v", err)
	}
	gotP, err := store.GetPipeline(ctx, "t1", "pip_1")
	if err != nil || gotP.Name != "Sales" {
		t.Fatalf("GetPipeline: got=%+v err=%v", gotP, err)
	}
	if _, err := store.GetPipeline(ctx, "t2", "pip_1"); !errors.Is(err, ErrPipelineNotFound) {
		t.Fatalf("expected tenant isolation ErrPipelineNotFound, got %v", err)
	}
	pips, err := store.ListPipelines(ctx, "t1")
	if err != nil || len(pips) != 1 {
		t.Fatalf("ListPipelines: len=%d err=%v", len(pips), err)
	}

	st := Stage{ID: "stg_1", TenantID: "t1", PipelineID: "pip_1", Name: "Lead", Position: 1, Probability: 30}
	if err := store.SaveStage(ctx, st); err != nil {
		t.Fatalf("SaveStage: %v", err)
	}
	gotSt, err := store.GetStage(ctx, "t1", "stg_1")
	if err != nil || gotSt.Probability != 30 {
		t.Fatalf("GetStage: got=%+v err=%v", gotSt, err)
	}
	stages, err := store.ListStages(ctx, "t1", "pip_1")
	if err != nil || len(stages) != 1 {
		t.Fatalf("ListStages: len=%d err=%v", len(stages), err)
	}

	deal := Deal{
		ID:         "dl_1",
		TenantID:   "t1",
		PipelineID: "pip_1",
		StageID:    "stg_1",
		Title:      "Enterprise",
		ValueCents: 100000,
		Currency:   "BRL",
		Status:     StatusOpen,
		OwnerID:    "u1",
		History:    []Transition{{ToStageID: "stg_1", ActorID: "u1", MovedAt: now}},
		Metadata:   map[string]string{"src": "web"},
		CreatedAt:  now,
		UpdatedAt:  now,
	}
	if err := store.SaveDeal(ctx, deal); err != nil {
		t.Fatalf("SaveDeal: %v", err)
	}
	gotD, err := store.GetDeal(ctx, "t1", "dl_1")
	if err != nil || gotD.Title != "Enterprise" || len(gotD.History) != 1 || gotD.Metadata["src"] != "web" {
		t.Fatalf("GetDeal: got=%+v err=%v", gotD, err)
	}
	deals, err := store.ListDeals(ctx, "t1", "pip_1")
	if err != nil || len(deals) != 1 {
		t.Fatalf("ListDeals: len=%d err=%v", len(deals), err)
	}

	// Update deal
	deal.Status = StatusWon
	closed := now.Add(time.Hour)
	deal.ClosedAt = &closed
	if err := store.SaveDeal(ctx, deal); err != nil {
		t.Fatalf("SaveDeal update: %v", err)
	}
	gotD, err = store.GetDeal(ctx, "t1", "dl_1")
	if err != nil || gotD.Status != StatusWon || gotD.ClosedAt == nil {
		t.Fatalf("GetDeal after update: got=%+v err=%v", gotD, err)
	}
}

// --- Offline in-memory database/sql/driver stub ---

var (
	stubPipelineDriverOnce sync.Once
	stubPipelineMu         sync.Mutex
	stubPipelineDBs        = map[string]*stubPipelineState{}
)

type stubPipelineState struct {
	mu        sync.Mutex
	pipelines map[string][]driver.Value
	stages    map[string][]driver.Value
	deals     map[string][]driver.Value
}

func openStubPipelineDB(t *testing.T) *sql.DB {
	t.Helper()
	stubPipelineDriverOnce.Do(func() {
		sql.Register("pipeline_stub", &stubPipelineDriver{})
	})
	dsn := t.Name()
	stubPipelineMu.Lock()
	stubPipelineDBs[dsn] = &stubPipelineState{
		pipelines: map[string][]driver.Value{},
		stages:    map[string][]driver.Value{},
		deals:     map[string][]driver.Value{},
	}
	stubPipelineMu.Unlock()

	db, err := sql.Open("pipeline_stub", dsn)
	if err != nil {
		t.Fatalf("sql.Open: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	return db
}

type stubPipelineDriver struct{}

func (d *stubPipelineDriver) Open(dsn string) (driver.Conn, error) {
	stubPipelineMu.Lock()
	st := stubPipelineDBs[dsn]
	stubPipelineMu.Unlock()
	return &stubPipelineConn{st: st}, nil
}

type stubPipelineConn struct{ st *stubPipelineState }

func (c *stubPipelineConn) Prepare(string) (driver.Stmt, error) { return nil, errors.New("not implemented") }
func (c *stubPipelineConn) Close() error                        { return nil }
func (c *stubPipelineConn) Begin() (driver.Tx, error)           { return &stubPipelineTx{}, nil }

type stubPipelineTx struct{}

func (t *stubPipelineTx) Commit() error   { return nil }
func (t *stubPipelineTx) Rollback() error { return nil }

func (c *stubPipelineConn) ExecContext(_ context.Context, query string, args []driver.NamedValue) (driver.Result, error) {
	c.st.mu.Lock()
	defer c.st.mu.Unlock()
	q := strings.ToUpper(strings.TrimSpace(query))
	vals := make([]driver.Value, len(args))
	for i, a := range args {
		vals[i] = a.Value
	}

	switch {
	case strings.HasPrefix(q, "UPDATE PIPELINES"):
		key := vals[3].(string) + "|" + vals[4].(string)
		if _, ok := c.st.pipelines[key]; !ok {
			return driver.RowsAffected(0), nil
		}
		c.st.pipelines[key] = []driver.Value{vals[4], vals[3], vals[0], vals[1], vals[2]}
		return driver.RowsAffected(1), nil
	case strings.HasPrefix(q, "INSERT INTO PIPELINES"):
		key := vals[1].(string) + "|" + vals[0].(string)
		c.st.pipelines[key] = vals
		return driver.RowsAffected(1), nil
	case strings.HasPrefix(q, "UPDATE PIPELINE_STAGES"):
		key := vals[4].(string) + "|" + vals[5].(string)
		if _, ok := c.st.stages[key]; !ok {
			return driver.RowsAffected(0), nil
		}
		c.st.stages[key] = []driver.Value{vals[5], vals[4], vals[0], vals[1], vals[2], vals[3]}
		return driver.RowsAffected(1), nil
	case strings.HasPrefix(q, "INSERT INTO PIPELINE_STAGES"):
		key := vals[1].(string) + "|" + vals[0].(string)
		c.st.stages[key] = vals
		return driver.RowsAffected(1), nil
	case strings.HasPrefix(q, "UPDATE PIPELINE_DEALS"):
		key := vals[12].(string) + "|" + vals[13].(string)
		prev, ok := c.st.deals[key]
		if !ok {
			return driver.RowsAffected(0), nil
		}
		c.st.deals[key] = []driver.Value{
			vals[13], vals[12], vals[0], vals[1], vals[2], vals[3], vals[4],
			vals[5], vals[6], vals[7], vals[8], vals[9], vals[10], prev[13], vals[11],
		}
		return driver.RowsAffected(1), nil
	case strings.HasPrefix(q, "INSERT INTO PIPELINE_DEALS"):
		key := vals[1].(string) + "|" + vals[0].(string)
		c.st.deals[key] = vals
		return driver.RowsAffected(1), nil
	}
	return driver.RowsAffected(0), nil
}

func (c *stubPipelineConn) QueryContext(_ context.Context, query string, args []driver.NamedValue) (driver.Rows, error) {
	c.st.mu.Lock()
	defer c.st.mu.Unlock()
	q := strings.ToUpper(strings.TrimSpace(query))
	vals := make([]driver.Value, len(args))
	for i, a := range args {
		vals[i] = a.Value
	}

	var rows [][]driver.Value
	switch {
	case strings.Contains(q, "FROM PIPELINES") && strings.Contains(q, "AND ID ="):
		key := vals[0].(string) + "|" + vals[1].(string)
		if r, ok := c.st.pipelines[key]; ok {
			rows = append(rows, r)
		}
		return &stubPipelineRows{cols: []string{"id", "tenant_id", "name", "currency", "created_at"}, rows: rows}, nil
	case strings.Contains(q, "FROM PIPELINES"):
		tid := vals[0].(string)
		for _, r := range c.st.pipelines {
			if r[1] == tid {
				rows = append(rows, r)
			}
		}
		return &stubPipelineRows{cols: []string{"id", "tenant_id", "name", "currency", "created_at"}, rows: rows}, nil
	case strings.Contains(q, "FROM PIPELINE_STAGES") && strings.Contains(q, "AND ID ="):
		key := vals[0].(string) + "|" + vals[1].(string)
		if r, ok := c.st.stages[key]; ok {
			rows = append(rows, r)
		}
		return &stubPipelineRows{cols: []string{"id", "tenant_id", "pipeline_id", "name", "position", "probability"}, rows: rows}, nil
	case strings.Contains(q, "FROM PIPELINE_STAGES"):
		tid, pid := vals[0].(string), vals[1].(string)
		for _, r := range c.st.stages {
			if r[1] == tid && r[2] == pid {
				rows = append(rows, r)
			}
		}
		return &stubPipelineRows{cols: []string{"id", "tenant_id", "pipeline_id", "name", "position", "probability"}, rows: rows}, nil
	case strings.Contains(q, "FROM PIPELINE_DEALS") && strings.Contains(q, "AND ID ="):
		key := vals[0].(string) + "|" + vals[1].(string)
		if r, ok := c.st.deals[key]; ok {
			rows = append(rows, r)
		}
		return &stubPipelineRows{cols: make([]string, 15), rows: rows}, nil
	case strings.Contains(q, "FROM PIPELINE_DEALS"):
		tid, pid := vals[0].(string), vals[1].(string)
		for _, r := range c.st.deals {
			if r[1] == tid && r[2] == pid {
				rows = append(rows, r)
			}
		}
		return &stubPipelineRows{cols: make([]string, 15), rows: rows}, nil
	}
	return &stubPipelineRows{}, nil
}

type stubPipelineRows struct {
	cols []string
	rows [][]driver.Value
	idx  int
}

func (r *stubPipelineRows) Columns() []string { return r.cols }
func (r *stubPipelineRows) Close() error      { return nil }
func (r *stubPipelineRows) Next(dest []driver.Value) error {
	if r.idx >= len(r.rows) {
		return io.EOF
	}
	copy(dest, r.rows[r.idx])
	r.idx++
	return nil
}
