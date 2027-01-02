package kanban

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"io"
	"io/fs"
	"sort"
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
	data, err := fs.ReadFile(Migrations(), "0001_create_kanban_tables.sql")
	if err != nil {
		t.Fatalf("ReadFile(0001_create_kanban_tables.sql): %v", err)
	}
	sqlText := string(data)
	for _, table := range []string{"kanban_boards", "kanban_columns", "kanban_cards"} {
		if !strings.Contains(sqlText, "CREATE TABLE IF NOT EXISTS "+table) {
			t.Errorf("migration missing table %q", table)
		}
	}
}

func TestSQLStorePlaceholders(t *testing.T) {
	if _, err := NewSQLStore(nil); !errors.Is(err, ErrNilDB) {
		t.Fatalf("expected ErrNilDB, got %v", err)
	}

	db := openStubKanbanDB(t)
	sDefault, err := NewSQLStore(db)
	if err != nil {
		t.Fatalf("NewSQLStore: %v", err)
	}
	if got := sDefault.q("SELECT * FROM kanban_boards WHERE tenant_id = ? AND id = ?"); got != "SELECT * FROM kanban_boards WHERE tenant_id = ? AND id = ?" {
		t.Fatalf("unexpected default query: %s", got)
	}

	sPG, err := NewSQLStore(db, WithPostgresPlaceholders())
	if err != nil {
		t.Fatalf("NewSQLStore(pg): %v", err)
	}
	if got := sPG.q("SELECT * FROM kanban_boards WHERE tenant_id = ? AND id = ?"); got != "SELECT * FROM kanban_boards WHERE tenant_id = $1 AND id = $2" {
		t.Fatalf("unexpected postgres query: %s", got)
	}
}

func TestSQLStoreCRUD(t *testing.T) {
	db := openStubKanbanDB(t)
	store, err := NewSQLStore(db)
	if err != nil {
		t.Fatalf("NewSQLStore: %v", err)
	}
	ctx := context.Background()
	now := time.Date(2027, 1, 2, 10, 0, 0, 0, time.UTC)

	board := Board{ID: "b1", TenantID: "t1", Name: "Sprint", Currency: "BRL", Kind: BoardKindDeals, CreatedAt: now, UpdatedAt: now}
	if err := store.CreateBoard(ctx, board); err != nil {
		t.Fatalf("CreateBoard: %v", err)
	}
	gotB, err := store.GetBoard(ctx, "t1", "b1")
	if err != nil || gotB.Name != "Sprint" {
		t.Fatalf("GetBoard: got=%+v err=%v", gotB, err)
	}
	if _, err := store.GetBoard(ctx, "t2", "b1"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("expected tenant isolation ErrNotFound, got %v", err)
	}
	boards, err := store.ListBoards(ctx, "t1")
	if err != nil || len(boards) != 1 {
		t.Fatalf("ListBoards: len=%d err=%v", len(boards), err)
	}

	col1, err := store.CreateColumn(ctx, Column{ID: "col1", TenantID: "t1", BoardID: "b1", Name: "Todo", Position: 0, StageKind: StageOpen})
	if err != nil || col1.Position != 0 {
		t.Fatalf("CreateColumn col1: got=%+v err=%v", col1, err)
	}
	col2, err := store.CreateColumn(ctx, Column{ID: "col2", TenantID: "t1", BoardID: "b1", Name: "Won", Position: 1, StageKind: StageWon})
	if err != nil || col2.Position != 1 {
		t.Fatalf("CreateColumn col2: got=%+v err=%v", col2, err)
	}
	cols, err := store.ListColumns(ctx, "t1", "b1")
	if err != nil || len(cols) != 2 {
		t.Fatalf("ListColumns: len=%d err=%v", len(cols), err)
	}

	card, err := store.CreateCard(ctx, Card{
		ID: "c1", TenantID: "t1", BoardID: "b1", ColumnID: "col1",
		Title: "Deal 1", ValueCents: 50000, Currency: "BRL",
		Labels: []string{"vip"}, Tags: []string{"hot"}, Metadata: map[string]string{"k": "v"},
		CreatedAt: now, UpdatedAt: now,
	})
	if err != nil || card.Position != 0 {
		t.Fatalf("CreateCard: got=%+v err=%v", card, err)
	}

	card.Title = "Deal 1 Updated"
	updated, err := store.UpdateCard(ctx, card)
	if err != nil || updated.Title != "Deal 1 Updated" {
		t.Fatalf("UpdateCard: got=%+v err=%v", updated, err)
	}

	moved, err := store.MoveCard(ctx, "t1", "c1", "col2", 0, now.Add(time.Hour))
	if err != nil || moved.ColumnID != "col2" || moved.ClosedAt == nil {
		t.Fatalf("MoveCard: got=%+v err=%v", moved, err)
	}

	cards, err := store.ListCards(ctx, "t1", "b1")
	if err != nil || len(cards) != 1 {
		t.Fatalf("ListCards: len=%d err=%v", len(cards), err)
	}

	if err := store.DeleteCard(ctx, "t1", "c1"); err != nil {
		t.Fatalf("DeleteCard: %v", err)
	}
	if _, err := store.GetCard(ctx, "t1", "c1"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("expected ErrNotFound after delete, got %v", err)
	}
}

// --- Offline in-memory database/sql/driver stub ---

var (
	stubKanbanDriverOnce sync.Once
	stubKanbanMu         sync.Mutex
	stubKanbanDBs        = map[string]*stubKanbanState{}
)

type stubKanbanState struct {
	mu      sync.Mutex
	boards  map[string][]driver.Value
	columns map[string][]driver.Value
	cards   map[string][]driver.Value
}

func openStubKanbanDB(t *testing.T) *sql.DB {
	t.Helper()
	stubKanbanDriverOnce.Do(func() {
		sql.Register("kanban_stub", &stubKanbanDriver{})
	})
	dsn := t.Name()
	stubKanbanMu.Lock()
	stubKanbanDBs[dsn] = &stubKanbanState{
		boards:  map[string][]driver.Value{},
		columns: map[string][]driver.Value{},
		cards:   map[string][]driver.Value{},
	}
	stubKanbanMu.Unlock()

	db, err := sql.Open("kanban_stub", dsn)
	if err != nil {
		t.Fatalf("sql.Open: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	return db
}

type stubKanbanDriver struct{}

func (d *stubKanbanDriver) Open(dsn string) (driver.Conn, error) {
	stubKanbanMu.Lock()
	st := stubKanbanDBs[dsn]
	stubKanbanMu.Unlock()
	return &stubKanbanConn{st: st}, nil
}

type stubKanbanConn struct{ st *stubKanbanState }

func (c *stubKanbanConn) Prepare(string) (driver.Stmt, error) { return nil, errors.New("not implemented") }
func (c *stubKanbanConn) Close() error                        { return nil }
func (c *stubKanbanConn) Begin() (driver.Tx, error)           { return &stubKanbanTx{}, nil }

type stubKanbanTx struct{}

func (t *stubKanbanTx) Commit() error   { return nil }
func (t *stubKanbanTx) Rollback() error { return nil }

func (c *stubKanbanConn) ExecContext(_ context.Context, query string, args []driver.NamedValue) (driver.Result, error) {
	c.st.mu.Lock()
	defer c.st.mu.Unlock()
	q := strings.ToUpper(strings.TrimSpace(query))
	vals := make([]driver.Value, len(args))
	for i, a := range args {
		vals[i] = a.Value
	}

	switch {
	case strings.HasPrefix(q, "INSERT INTO KANBAN_BOARDS"):
		key := vals[1].(string) + "|" + vals[0].(string)
		c.st.boards[key] = vals
		return driver.RowsAffected(1), nil
	case strings.HasPrefix(q, "INSERT INTO KANBAN_COLUMNS"):
		key := vals[1].(string) + "|" + vals[0].(string)
		c.st.columns[key] = vals
		return driver.RowsAffected(1), nil
	case strings.HasPrefix(q, "UPDATE KANBAN_COLUMNS SET POSITION"):
		key := vals[1].(string) + "|" + vals[2].(string)
		if r, ok := c.st.columns[key]; ok {
			r[4] = vals[0]
			return driver.RowsAffected(1), nil
		}
		return driver.RowsAffected(0), nil
	case strings.HasPrefix(q, "INSERT INTO KANBAN_CARDS"):
		key := vals[1].(string) + "|" + vals[0].(string)
		c.st.cards[key] = vals
		return driver.RowsAffected(1), nil
	case strings.HasPrefix(q, "UPDATE KANBAN_CARDS") && strings.Contains(q, "SET TITLE ="):
		key := vals[16].(string) + "|" + vals[17].(string)
		prev, ok := c.st.cards[key]
		if !ok {
			return driver.RowsAffected(0), nil
		}
		c.st.cards[key] = []driver.Value{
			prev[0], prev[1], prev[2], prev[3],
			vals[0], vals[1], prev[6],
			vals[2], vals[3], vals[4], vals[5], vals[6], vals[7],
			vals[8], vals[9], vals[10], vals[11], vals[12], vals[13],
			vals[14], prev[20], vals[15],
		}
		return driver.RowsAffected(1), nil
	case strings.HasPrefix(q, "UPDATE KANBAN_CARDS") && strings.Contains(q, "SET COLUMN_ID ="):
		key := vals[5].(string) + "|" + vals[6].(string)
		if r, ok := c.st.cards[key]; ok {
			r[3] = vals[0]
			r[6] = vals[1]
			r[18] = vals[2]
			r[17] = vals[3]
			r[21] = vals[4]
			return driver.RowsAffected(1), nil
		}
		return driver.RowsAffected(0), nil
	case strings.HasPrefix(q, "UPDATE KANBAN_CARDS") && strings.Contains(q, "SET POSITION = ?") && strings.Contains(q, "UPDATED_AT"):
		key := vals[2].(string) + "|" + vals[3].(string)
		if r, ok := c.st.cards[key]; ok {
			r[6] = vals[0]
			r[21] = vals[1]
			return driver.RowsAffected(1), nil
		}
		return driver.RowsAffected(0), nil
	case strings.HasPrefix(q, "UPDATE KANBAN_CARDS") && strings.Contains(q, "SET POSITION = ?"):
		key := vals[1].(string) + "|" + vals[2].(string)
		if r, ok := c.st.cards[key]; ok {
			r[6] = vals[0]
			return driver.RowsAffected(1), nil
		}
		return driver.RowsAffected(0), nil
	case strings.HasPrefix(q, "DELETE FROM KANBAN_CARDS"):
		key := vals[0].(string) + "|" + vals[1].(string)
		if _, ok := c.st.cards[key]; ok {
			delete(c.st.cards, key)
			return driver.RowsAffected(1), nil
		}
		return driver.RowsAffected(0), nil
	}
	return driver.RowsAffected(0), nil
}

func (c *stubKanbanConn) QueryContext(_ context.Context, query string, args []driver.NamedValue) (driver.Rows, error) {
	c.st.mu.Lock()
	defer c.st.mu.Unlock()
	q := strings.ToUpper(strings.TrimSpace(query))
	vals := make([]driver.Value, len(args))
	for i, a := range args {
		vals[i] = a.Value
	}

	var rows [][]driver.Value
	switch {
	case strings.Contains(q, "FROM KANBAN_BOARDS") && strings.Contains(q, "AND ID ="):
		key := vals[0].(string) + "|" + vals[1].(string)
		if r, ok := c.st.boards[key]; ok {
			rows = append(rows, r)
		}
		return &stubKanbanRows{cols: make([]string, 8), rows: rows}, nil
	case strings.Contains(q, "FROM KANBAN_BOARDS"):
		tid := vals[0].(string)
		for _, r := range c.st.boards {
			if r[1] == tid {
				rows = append(rows, r)
			}
		}
		return &stubKanbanRows{cols: make([]string, 8), rows: rows}, nil
	case strings.Contains(q, "FROM KANBAN_COLUMNS") && strings.Contains(q, "AND ID ="):
		key := vals[0].(string) + "|" + vals[1].(string)
		if r, ok := c.st.columns[key]; ok {
			rows = append(rows, r)
		}
		return &stubKanbanRows{cols: make([]string, 8), rows: rows}, nil
	case strings.Contains(q, "FROM KANBAN_COLUMNS"):
		tid, bid := vals[0].(string), vals[1].(string)
		for _, r := range c.st.columns {
			if r[1] == tid && r[2] == bid {
				rows = append(rows, r)
			}
		}
		sort.Slice(rows, func(i, j int) bool {
			return rows[i][4].(int64) < rows[j][4].(int64)
		})
		return &stubKanbanRows{cols: make([]string, 8), rows: rows}, nil
	case strings.Contains(q, "FROM KANBAN_CARDS") && strings.Contains(q, "AND ID ="):
		key := vals[0].(string) + "|" + vals[1].(string)
		if r, ok := c.st.cards[key]; ok {
			rows = append(rows, r)
		}
		return &stubKanbanRows{cols: make([]string, 22), rows: rows}, nil
	case strings.Contains(q, "FROM KANBAN_CARDS") && strings.Contains(q, "AND COLUMN_ID ="):
		tid, cid := vals[0].(string), vals[1].(string)
		for _, r := range c.st.cards {
			if r[1] == tid && r[3] == cid {
				rows = append(rows, r)
			}
		}
		sort.Slice(rows, func(i, j int) bool {
			return rows[i][6].(int64) < rows[j][6].(int64)
		})
		return &stubKanbanRows{cols: make([]string, 22), rows: rows}, nil
	case strings.Contains(q, "FROM KANBAN_CARDS"):
		tid, bid := vals[0].(string), vals[1].(string)
		for _, r := range c.st.cards {
			if r[1] == tid && r[2] == bid {
				rows = append(rows, r)
			}
		}
		return &stubKanbanRows{cols: make([]string, 22), rows: rows}, nil
	}
	return &stubKanbanRows{}, nil
}

type stubKanbanRows struct {
	cols []string
	rows [][]driver.Value
	idx  int
}

func (r *stubKanbanRows) Columns() []string { return r.cols }
func (r *stubKanbanRows) Close() error      { return nil }
func (r *stubKanbanRows) Next(dest []driver.Value) error {
	if r.idx >= len(r.rows) {
		return io.EOF
	}
	copy(dest, r.rows[r.idx])
	r.idx++
	return nil
}
