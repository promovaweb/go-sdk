package calendar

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
	data, err := fs.ReadFile(Migrations(), "0001_create_calendar_tables.sql")
	if err != nil {
		t.Fatalf("ReadFile(0001_create_calendar_tables.sql): %v", err)
	}
	sqlText := string(data)
	for _, table := range []string{"calendars", "events", "event_types", "slot_holds", "date_overrides", "reminders"} {
		if !strings.Contains(sqlText, "CREATE TABLE IF NOT EXISTS "+table) {
			t.Errorf("migration missing table %q", table)
		}
	}
}

func TestSQLStorePlaceholders(t *testing.T) {
	if _, err := NewSQLStore(nil); !errors.Is(err, ErrNilDB) {
		t.Fatalf("expected ErrNilDB, got %v", err)
	}

	db := openStubCalendarDB(t)
	sDefault, err := NewSQLStore(db)
	if err != nil {
		t.Fatalf("NewSQLStore: %v", err)
	}
	if got := sDefault.q("SELECT * FROM events WHERE tenant_id = ? AND id = ?"); got != "SELECT * FROM events WHERE tenant_id = ? AND id = ?" {
		t.Fatalf("unexpected default query: %s", got)
	}

	sPG, err := NewSQLStore(db, WithPostgresPlaceholders())
	if err != nil {
		t.Fatalf("NewSQLStore(pg): %v", err)
	}
	if got := sPG.q("SELECT * FROM events WHERE tenant_id = ? AND id = ?"); got != "SELECT * FROM events WHERE tenant_id = $1 AND id = $2" {
		t.Fatalf("unexpected postgres query: %s", got)
	}
}

func TestSQLStoreCRUD(t *testing.T) {
	db := openStubCalendarDB(t)
	store, err := NewSQLStore(db)
	if err != nil {
		t.Fatalf("NewSQLStore: %v", err)
	}
	ctx := context.Background()
	now := time.Date(2027, 1, 2, 10, 0, 0, 0, time.UTC)

	// Calendar CRUD
	cal := Calendar{
		ID: "cal_1", TenantID: "t1", Name: "Primary", Timezone: "UTC",
		WorkingHours: map[time.Weekday][]TimeWindow{time.Monday: {{Start: "09:00", End: "17:00"}}},
	}
	if err := store.CreateCalendar(ctx, cal); err != nil {
		t.Fatalf("CreateCalendar: %v", err)
	}
	gotCal, err := store.GetCalendar(ctx, "t1", "cal_1")
	if err != nil || gotCal.Name != "Primary" || len(gotCal.WorkingHours[time.Monday]) != 1 {
		t.Fatalf("GetCalendar: got=%+v err=%v", gotCal, err)
	}
	if _, err := store.GetCalendar(ctx, "t2", "cal_1"); !errors.Is(err, ErrCalendarNotFound) {
		t.Fatalf("expected tenant isolation ErrCalendarNotFound, got %v", err)
	}

	// Event CRUD
	ev := Event{
		ID: "ev_1", TenantID: "t1", CalendarID: "cal_1", Title: "Demo",
		StartsAt: now, EndsAt: now.Add(time.Hour), Busy: true, Status: EventConfirmed,
		Attendees: []string{"a@example.com"}, Metadata: map[string]string{"k": "v"},
	}
	if err := store.Create(ctx, ev); err != nil {
		t.Fatalf("Create event: %v", err)
	}
	gotEv, err := store.Get(ctx, "t1", "ev_1")
	if err != nil || gotEv.Title != "Demo" || gotEv.Metadata["k"] != "v" {
		t.Fatalf("Get event: got=%+v err=%v", gotEv, err)
	}
	ev.Title = "Demo Updated"
	if err := store.Update(ctx, ev); err != nil {
		t.Fatalf("Update event: %v", err)
	}
	evs, err := store.ListByCalendar(ctx, "t1", "cal_1")
	if err != nil || len(evs) != 1 || evs[0].Title != "Demo Updated" {
		t.Fatalf("ListByCalendar: got=%+v err=%v", evs, err)
	}

	// EventType CRUD
	et := EventType{
		ID: "et_1", TenantID: "t1", CalendarID: "cal_1", Slug: "intro", Name: "Intro",
		Duration: 30 * time.Minute, MaxSeats: 1, Active: true,
	}
	if err := store.CreateEventType(ctx, et); err != nil {
		t.Fatalf("CreateEventType: %v", err)
	}
	gotET, err := store.GetEventTypeBySlug(ctx, "t1", "intro")
	if err != nil || gotET.ID != "et_1" {
		t.Fatalf("GetEventTypeBySlug: got=%+v err=%v", gotET, err)
	}

	// SlotHold CRUD
	hold := SlotHold{
		ID: "h_1", TenantID: "t1", CalendarID: "cal_1", EventTypeID: "et_1",
		StartsAt: now, EndsAt: now.Add(30 * time.Minute), ExpiresAt: now.Add(15 * time.Minute), CreatedAt: now,
	}
	if err := store.CreateHold(ctx, hold); err != nil {
		t.Fatalf("CreateHold: %v", err)
	}
	if gotH, err := store.GetHold(ctx, "t1", "h_1"); err != nil || gotH.ID != "h_1" {
		t.Fatalf("GetHold: got=%+v err=%v", gotH, err)
	}

	// DateOverride CRUD
	ov := DateOverride{ID: "ov_1", TenantID: "t1", CalendarID: "cal_1", Date: "2027-01-03", Closed: true, Reason: "Holiday"}
	if err := store.SetDateOverride(ctx, ov); err != nil {
		t.Fatalf("SetDateOverride: %v", err)
	}
	ovs, err := store.ListDateOverrides(ctx, "t1", "cal_1")
	if err != nil || len(ovs) != 1 || !ovs[0].Closed {
		t.Fatalf("ListDateOverrides: got=%+v err=%v", ovs, err)
	}

	// Reminder CRUD
	rem := ScheduledReminder{ID: "rem_1", TenantID: "t1", EventID: "ev_1", Channel: "email", FireAt: now}
	if err := store.CreateReminder(ctx, rem); err != nil {
		t.Fatalf("CreateReminder: %v", err)
	}
	rems, err := store.ListReminders(ctx, "t1")
	if err != nil || len(rems) != 1 || rems[0].Channel != "email" {
		t.Fatalf("ListReminders: got=%+v err=%v", rems, err)
	}

	// Delete event
	if err := store.Delete(ctx, "t1", "ev_1"); err != nil {
		t.Fatalf("Delete event: %v", err)
	}
	if _, err := store.Get(ctx, "t1", "ev_1"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("expected ErrNotFound after delete, got %v", err)
	}
}

// --- Offline in-memory database/sql/driver stub ---

var (
	stubCalendarDriverOnce sync.Once
	stubCalendarMu         sync.Mutex
	stubCalendarDBs        = map[string]*stubCalendarState{}
)

type stubCalendarState struct {
	mu            sync.Mutex
	calendars     map[string][]driver.Value
	events        map[string][]driver.Value
	eventTypes    map[string][]driver.Value
	holds         map[string][]driver.Value
	dateOverrides map[string][]driver.Value
	reminders     map[string][]driver.Value
}

func openStubCalendarDB(t *testing.T) *sql.DB {
	t.Helper()
	stubCalendarDriverOnce.Do(func() {
		sql.Register("calendar_stub", &stubCalendarDriver{})
	})
	dsn := t.Name()
	stubCalendarMu.Lock()
	stubCalendarDBs[dsn] = &stubCalendarState{
		calendars:     map[string][]driver.Value{},
		events:        map[string][]driver.Value{},
		eventTypes:    map[string][]driver.Value{},
		holds:         map[string][]driver.Value{},
		dateOverrides: map[string][]driver.Value{},
		reminders:     map[string][]driver.Value{},
	}
	stubCalendarMu.Unlock()

	db, err := sql.Open("calendar_stub", dsn)
	if err != nil {
		t.Fatalf("sql.Open: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	return db
}

type stubCalendarDriver struct{}

func (d *stubCalendarDriver) Open(dsn string) (driver.Conn, error) {
	stubCalendarMu.Lock()
	st := stubCalendarDBs[dsn]
	stubCalendarMu.Unlock()
	return &stubCalendarConn{st: st}, nil
}

type stubCalendarConn struct{ st *stubCalendarState }

func (c *stubCalendarConn) Prepare(string) (driver.Stmt, error) { return nil, errors.New("not implemented") }
func (c *stubCalendarConn) Close() error                        { return nil }
func (c *stubCalendarConn) Begin() (driver.Tx, error)           { return &stubCalendarTx{}, nil }

type stubCalendarTx struct{}

func (t *stubCalendarTx) Commit() error   { return nil }
func (t *stubCalendarTx) Rollback() error { return nil }

func (c *stubCalendarConn) ExecContext(_ context.Context, query string, args []driver.NamedValue) (driver.Result, error) {
	c.st.mu.Lock()
	defer c.st.mu.Unlock()
	q := strings.ToUpper(strings.TrimSpace(query))
	vals := make([]driver.Value, len(args))
	for i, a := range args {
		vals[i] = a.Value
	}

	switch {
	case strings.HasPrefix(q, "INSERT INTO CALENDARS"):
		key := vals[1].(string) + "|" + vals[0].(string)
		c.st.calendars[key] = vals
		return driver.RowsAffected(1), nil
	case strings.HasPrefix(q, "INSERT INTO EVENTS"):
		key := vals[1].(string) + "|" + vals[0].(string)
		c.st.events[key] = vals
		return driver.RowsAffected(1), nil
	case strings.HasPrefix(q, "UPDATE EVENTS"):
		key := vals[24].(string) + "|" + vals[25].(string)
		if _, ok := c.st.events[key]; !ok {
			return driver.RowsAffected(0), nil
		}
		row := make([]driver.Value, 26)
		row[0], row[1] = vals[25], vals[24]
		copy(row[2:], vals[:24])
		c.st.events[key] = row
		return driver.RowsAffected(1), nil
	case strings.HasPrefix(q, "DELETE FROM EVENTS"):
		key := vals[0].(string) + "|" + vals[1].(string)
		if _, ok := c.st.events[key]; ok {
			delete(c.st.events, key)
			return driver.RowsAffected(1), nil
		}
		return driver.RowsAffected(0), nil
	case strings.HasPrefix(q, "INSERT INTO EVENT_TYPES"):
		key := vals[1].(string) + "|" + vals[0].(string)
		c.st.eventTypes[key] = vals
		return driver.RowsAffected(1), nil
	case strings.HasPrefix(q, "INSERT INTO SLOT_HOLDS"):
		key := vals[1].(string) + "|" + vals[0].(string)
		c.st.holds[key] = vals
		return driver.RowsAffected(1), nil
	case strings.HasPrefix(q, "UPDATE DATE_OVERRIDES"):
		key := vals[3].(string) + "|" + vals[4].(string) + "|" + vals[5].(string)
		if r, ok := c.st.dateOverrides[key]; ok {
			r[4], r[5], r[6] = vals[0], vals[1], vals[2]
			return driver.RowsAffected(1), nil
		}
		return driver.RowsAffected(0), nil
	case strings.HasPrefix(q, "INSERT INTO DATE_OVERRIDES"):
		key := vals[1].(string) + "|" + vals[2].(string) + "|" + vals[3].(string)
		c.st.dateOverrides[key] = vals
		return driver.RowsAffected(1), nil
	case strings.HasPrefix(q, "INSERT INTO REMINDERS"):
		key := vals[1].(string) + "|" + vals[0].(string)
		c.st.reminders[key] = vals
		return driver.RowsAffected(1), nil
	}
	return driver.RowsAffected(0), nil
}

func (c *stubCalendarConn) QueryContext(_ context.Context, query string, args []driver.NamedValue) (driver.Rows, error) {
	c.st.mu.Lock()
	defer c.st.mu.Unlock()
	q := strings.ToUpper(strings.TrimSpace(query))
	vals := make([]driver.Value, len(args))
	for i, a := range args {
		vals[i] = a.Value
	}

	var rows [][]driver.Value
	switch {
	case strings.Contains(q, "FROM CALENDARS") && strings.Contains(q, "AND ID ="):
		key := vals[0].(string) + "|" + vals[1].(string)
		if r, ok := c.st.calendars[key]; ok {
			rows = append(rows, r)
		}
		return &stubCalendarRows{cols: make([]string, 10), rows: rows}, nil
	case strings.Contains(q, "FROM EVENTS") && strings.Contains(q, "AND ID ="):
		key := vals[0].(string) + "|" + vals[1].(string)
		if r, ok := c.st.events[key]; ok {
			rows = append(rows, r)
		}
		return &stubCalendarRows{cols: make([]string, 26), rows: rows}, nil
	case strings.Contains(q, "FROM EVENTS"):
		tid, cid := vals[0].(string), vals[1].(string)
		for _, r := range c.st.events {
			if r[1] == tid && r[2] == cid {
				rows = append(rows, r)
			}
		}
		return &stubCalendarRows{cols: make([]string, 26), rows: rows}, nil
	case strings.Contains(q, "FROM EVENT_TYPES") && strings.Contains(q, "AND SLUG ="):
		tid, slug := vals[0].(string), vals[1].(string)
		for _, r := range c.st.eventTypes {
			if r[1] == tid && r[3] == slug {
				rows = append(rows, r)
			}
		}
		return &stubCalendarRows{cols: make([]string, 22), rows: rows}, nil
	case strings.Contains(q, "FROM SLOT_HOLDS") && strings.Contains(q, "AND ID ="):
		key := vals[0].(string) + "|" + vals[1].(string)
		if r, ok := c.st.holds[key]; ok {
			rows = append(rows, r)
		}
		return &stubCalendarRows{cols: make([]string, 10), rows: rows}, nil
	case strings.Contains(q, "FROM DATE_OVERRIDES"):
		tid, cid := vals[0].(string), vals[1].(string)
		for _, r := range c.st.dateOverrides {
			if r[1] == tid && r[2] == cid {
				rows = append(rows, r)
			}
		}
		return &stubCalendarRows{cols: make([]string, 7), rows: rows}, nil
	case strings.Contains(q, "FROM REMINDERS"):
		tid := vals[0].(string)
		for _, r := range c.st.reminders {
			if r[1] == tid {
				rows = append(rows, r)
			}
		}
		return &stubCalendarRows{cols: make([]string, 6), rows: rows}, nil
	}
	return &stubCalendarRows{}, nil
}

type stubCalendarRows struct {
	cols []string
	rows [][]driver.Value
	idx  int
}

func (r *stubCalendarRows) Columns() []string { return r.cols }
func (r *stubCalendarRows) Close() error      { return nil }
func (r *stubCalendarRows) Next(dest []driver.Value) error {
	if r.idx >= len(r.rows) {
		return io.EOF
	}
	copy(dest, r.rows[r.idx])
	r.idx++
	return nil
}
