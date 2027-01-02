package notify_test

import (
	"cmp"
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/promovaweb/go-sdk/infra/notify"
)

func TestMigrationsFS(t *testing.T) {
	migrations := notify.Migrations()
	entries, err := fs.ReadDir(migrations, ".")
	if err != nil {
		t.Fatalf("ReadDir migrations: %v", err)
	}
	if len(entries) == 0 {
		t.Fatal("expected at least one migration file")
	}

	data, err := fs.ReadFile(migrations, "0001_create_notifications_tables.sql")
	if err != nil {
		t.Fatalf("ReadFile 0001_create_notifications_tables.sql: %v", err)
	}
	content := string(data)
	if !strings.Contains(content, "CREATE TABLE IF NOT EXISTS notifications") {
		t.Fatalf("unexpected migration content: %s", content)
	}
}

func TestRouterWithoutStoreReturnsErrStoreNotConfigured(t *testing.T) {
	router, err := notify.NewRouter(notify.NewMemoryChannel("email"))
	if err != nil {
		t.Fatalf("NewRouter: %v", err)
	}

	if _, err := router.ListNotifications(t.Context(), notify.Filter{}); !errors.Is(err, notify.ErrStoreNotConfigured) {
		t.Fatalf("expected ErrStoreNotConfigured from ListNotifications, got %v", err)
	}
	if err := router.MarkRead(t.Context(), "t1", "u1", "n1"); !errors.Is(err, notify.ErrStoreNotConfigured) {
		t.Fatalf("expected ErrStoreNotConfigured from MarkRead, got %v", err)
	}
	if err := router.MarkAllRead(t.Context(), "t1", "u1"); !errors.Is(err, notify.ErrStoreNotConfigured) {
		t.Fatalf("expected ErrStoreNotConfigured from MarkAllRead, got %v", err)
	}
	if _, err := router.UnreadCount(t.Context(), "t1", "u1"); !errors.Is(err, notify.ErrStoreNotConfigured) {
		t.Fatalf("expected ErrStoreNotConfigured from UnreadCount, got %v", err)
	}
}

func TestRouterWithMemoryStoreDeliveriesAndInAppFlow(t *testing.T) {
	emailCh := notify.NewMemoryChannel("email")
	whatsCh := notify.NewMemoryChannel("whatsapp")
	store := notify.NewMemoryStore()

	router, err := notify.NewRouter(emailCh, whatsCh)
	if err != nil {
		t.Fatalf("NewRouter: %v", err)
	}
	router.WithStore(store)

	// 1) Full success notification
	_, err = router.Dispatch(
		t.Context(),
		notify.Recipient{ID: "usr_1", TenantID: "acme", Email: "ana@acme.com"},
		notify.Notification{
			ID:       "ntf_1",
			Category: "billing",
			Subject:  "Fatura paga",
			Body:     "Pagamento confirmado.",
			Severity: notify.SeveritySuccess,
			Metadata: map[string]string{"invoice_id": "inv_1"},
		},
	)
	if err != nil {
		t.Fatalf("Dispatch 1: %v", err)
	}

	// 2) Partial failure notification: whatsapp fails, email succeeds
	whatsErr := errors.New("whatsapp offline")
	whatsCh.SetError(whatsErr)

	_, err = router.Dispatch(
		t.Context(),
		notify.Recipient{ID: "usr_1", TenantID: "acme"},
		notify.Notification{
			ID:       "ntf_2",
			Category: "alerts",
			Subject:  "Cota em 90%",
			Body:     "Seu plano atingiu 90% da cota.",
			Severity: notify.SeverityWarning,
		},
	)
	if !errors.Is(err, whatsErr) {
		t.Fatalf("expected whatsErr, got %v", err)
	}

	// 3) Another tenant / recipient for isolation check
	whatsCh.SetError(nil)
	_, err = router.Dispatch(
		t.Context(),
		notify.Recipient{ID: "usr_2", TenantID: "acme"},
		notify.Notification{ID: "ntf_3", Body: "Mensagem para usr_2", Severity: notify.SeverityInfo},
	)
	if err != nil {
		t.Fatalf("Dispatch 3: %v", err)
	}
	_, err = router.Dispatch(
		t.Context(),
		notify.Recipient{ID: "usr_1", TenantID: "other_tenant"},
		notify.Notification{ID: "ntf_4", Body: "Mensagem para outro tenant", Severity: notify.SeverityError},
	)
	if err != nil {
		t.Fatalf("Dispatch 4: %v", err)
	}

	// Verify UnreadCount isolation
	unread, err := router.UnreadCount(t.Context(), "acme", "usr_1")
	if err != nil {
		t.Fatalf("UnreadCount: %v", err)
	}
	if unread != 2 {
		t.Fatalf("expected 2 unread for acme/usr_1, got %d", unread)
	}

	// Verify Deliveries on partial failure record
	rec2, err := store.Get(t.Context(), "acme", "usr_1", "ntf_2")
	if err != nil {
		t.Fatalf("store.Get ntf_2: %v", err)
	}
	if rec2.Title != "Cota em 90%" || rec2.Category != "alerts" || rec2.Severity != notify.SeverityWarning {
		t.Fatalf("unexpected record fields: %+v", rec2)
	}
	if !rec2.Deliveries["email"].Sent || rec2.Deliveries["email"].Error != "" {
		t.Fatalf("expected email delivery succeeded, got %+v", rec2.Deliveries["email"])
	}
	if rec2.Deliveries["whatsapp"].Sent || !strings.Contains(rec2.Deliveries["whatsapp"].Error, "whatsapp offline") {
		t.Fatalf("expected whatsapp delivery failed, got %+v", rec2.Deliveries["whatsapp"])
	}

	// Cross-tenant / cross-recipient isolation on Get and MarkRead
	if _, err := store.Get(t.Context(), "other_tenant", "usr_1", "ntf_1"); !errors.Is(err, notify.ErrNotFound) {
		t.Fatalf("expected ErrNotFound for cross-tenant Get, got %v", err)
	}
	if err := router.MarkRead(t.Context(), "acme", "usr_2", "ntf_1"); !errors.Is(err, notify.ErrNotFound) {
		t.Fatalf("expected ErrNotFound for cross-recipient MarkRead, got %v", err)
	}

	// MarkRead single notification
	if err := router.MarkRead(t.Context(), "acme", "usr_1", "ntf_1"); err != nil {
		t.Fatalf("MarkRead ntf_1: %v", err)
	}
	unread, err = router.UnreadCount(t.Context(), "acme", "usr_1")
	if err != nil || unread != 1 {
		t.Fatalf("expected 1 unread after MarkRead, got %d (err=%v)", unread, err)
	}

	// ListNotifications with UnreadOnly
	unreadList, err := router.ListNotifications(t.Context(), notify.Filter{
		TenantID:    "acme",
		RecipientID: "usr_1",
		UnreadOnly:  true,
	})
	if err != nil {
		t.Fatalf("ListNotifications UnreadOnly: %v", err)
	}
	if len(unreadList) != 1 || unreadList[0].ID != "ntf_2" {
		t.Fatalf("expected only ntf_2 unread, got %+v", unreadList)
	}

	// MarkAllRead
	if err := router.MarkAllRead(t.Context(), "acme", "usr_1"); err != nil {
		t.Fatalf("MarkAllRead: %v", err)
	}
	unread, err = router.UnreadCount(t.Context(), "acme", "usr_1")
	if err != nil || unread != 0 {
		t.Fatalf("expected 0 unread after MarkAllRead, got %d (err=%v)", unread, err)
	}

	// Other tenant and recipient remain untouched
	if c, err := router.UnreadCount(t.Context(), "acme", "usr_2"); err != nil || c != 1 {
		t.Fatalf("expected acme/usr_2 to still have 1 unread, got %d (err=%v)", c, err)
	}
	if c, err := router.UnreadCount(t.Context(), "other_tenant", "usr_1"); err != nil || c != 1 {
		t.Fatalf("expected other_tenant/usr_1 to still have 1 unread, got %d (err=%v)", c, err)
	}
}

func TestRouterWithMemoryStoreConcurrent(t *testing.T) {
	memCh := notify.NewMemoryChannel("inapp")
	store := notify.NewMemoryStore()
	router, err := notify.NewRouter(memCh)
	if err != nil {
		t.Fatalf("NewRouter: %v", err)
	}
	router.WithStore(store)

	const workers = 25
	var wg sync.WaitGroup
	wg.Add(workers)
	for i := range workers {
		go func(idx int) {
			defer wg.Done()
			_, dispatchErr := router.Dispatch(
				t.Context(),
				notify.Recipient{ID: "usr_race", TenantID: "acme"},
				notify.Notification{
					ID:       fmt.Sprintf("ntf_race_%02d", idx),
					Subject:  "Race test",
					Body:     "Concurrent notification",
					Severity: notify.SeverityInfo,
				},
			)
			if dispatchErr != nil {
				t.Errorf("dispatch %d: %v", idx, dispatchErr)
			}
			_, _ = router.UnreadCount(t.Context(), "acme", "usr_race")
			_, _ = router.ListNotifications(t.Context(), notify.Filter{
				TenantID:    "acme",
				RecipientID: "usr_race",
				Limit:       5,
			})
		}(i)
	}
	wg.Wait()

	unread, err := router.UnreadCount(t.Context(), "acme", "usr_race")
	if err != nil {
		t.Fatalf("UnreadCount: %v", err)
	}
	if unread != workers {
		t.Fatalf("expected %d unread notifications, got %d", workers, unread)
	}

	if err := router.MarkAllRead(t.Context(), "acme", "usr_race"); err != nil {
		t.Fatalf("MarkAllRead: %v", err)
	}
	unread, err = router.UnreadCount(t.Context(), "acme", "usr_race")
	if err != nil || unread != 0 {
		t.Fatalf("expected 0 unread after MarkAllRead, got %d (err=%v)", unread, err)
	}
}

func TestSQLStoreWithInMemoryDriver(t *testing.T) {
	db := openMemSQLDB(t)
	defer func() { _ = db.Close() }()

	if _, err := notify.NewSQLStore(nil); err == nil {
		t.Fatal("expected error for nil *sql.DB")
	}
	if _, err := notify.NewSQLStore(db, notify.WithTableName("bad; DROP TABLE users;")); err == nil {
		t.Fatal("expected error for invalid table name")
	}

	store, err := notify.NewSQLStore(db)
	if err != nil {
		t.Fatalf("NewSQLStore: %v", err)
	}

	emailCh := notify.NewMemoryChannel("email")
	slackCh := notify.NewMemoryChannel("slack")
	slackCh.SetError(errors.New("slack 503"))

	router, err := notify.NewRouter(emailCh, slackCh)
	if err != nil {
		t.Fatalf("NewRouter: %v", err)
	}
	router.WithStore(store)

	t1 := time.Date(2027, 1, 2, 10, 0, 0, 0, time.UTC)
	t2 := t1.Add(time.Minute)

	_, err = router.Dispatch(
		t.Context(),
		notify.Recipient{ID: "u1", TenantID: "t1"},
		notify.Notification{
			ID:        "sql_1",
			Category:  "deploy",
			Subject:   "Deploy v1",
			Body:      "Publicado",
			Severity:  notify.SeveritySuccess,
			Metadata:  map[string]string{"env": "prod"},
			CreatedAt: t1,
		},
	)
	if err == nil {
		t.Fatal("expected partial failure error from slack")
	}

	slackCh.SetError(nil)
	_, err = router.Dispatch(
		t.Context(),
		notify.Recipient{ID: "u1", TenantID: "t1"},
		notify.Notification{
			ID:        "sql_2",
			Category:  "billing",
			Subject:   "Fatura",
			Body:      "Vence amanha",
			Severity:  notify.SeverityWarning,
			CreatedAt: t2,
		},
	)
	if err != nil {
		t.Fatalf("Dispatch sql_2: %v", err)
	}

	// Another tenant for isolation
	_, err = router.Dispatch(
		t.Context(),
		notify.Recipient{ID: "u1", TenantID: "t2"},
		notify.Notification{
			ID:        "sql_3",
			Body:      "Outro tenant",
			Severity:  notify.SeverityInfo,
			CreatedAt: t2,
		},
	)
	if err != nil {
		t.Fatalf("Dispatch sql_3: %v", err)
	}

	// Get & verify Deliveries + Metadata round-trip
	rec1, err := store.Get(t.Context(), "t1", "u1", "sql_1")
	if err != nil {
		t.Fatalf("Get sql_1: %v", err)
	}
	if !rec1.Deliveries["email"].Sent || rec1.Deliveries["slack"].Sent {
		t.Fatalf("unexpected deliveries in SQLStore: %+v", rec1.Deliveries)
	}
	if rec1.Metadata["env"] != "prod" {
		t.Fatalf("unexpected metadata: %+v", rec1.Metadata)
	}

	// List ordered by created_at DESC
	list, err := router.ListNotifications(t.Context(), notify.Filter{
		TenantID:    "t1",
		RecipientID: "u1",
	})
	if err != nil {
		t.Fatalf("ListNotifications: %v", err)
	}
	if len(list) != 2 || list[0].ID != "sql_2" || list[1].ID != "sql_1" {
		t.Fatalf("unexpected SQL list order: %+v", list)
	}

	// MarkRead + UnreadCount + MarkAllRead
	if err := router.MarkRead(t.Context(), "t1", "u1", "sql_1"); err != nil {
		t.Fatalf("MarkRead sql_1: %v", err)
	}
	if err := router.MarkRead(t.Context(), "t1", "u1", "nonexistent"); !errors.Is(err, notify.ErrNotFound) {
		t.Fatalf("expected ErrNotFound, got %v", err)
	}

	unread, err := router.UnreadCount(t.Context(), "t1", "u1")
	if err != nil || unread != 1 {
		t.Fatalf("expected 1 unread in SQLStore, got %d (err=%v)", unread, err)
	}

	if err := router.MarkAllRead(t.Context(), "t1", "u1"); err != nil {
		t.Fatalf("MarkAllRead: %v", err)
	}
	unread, err = router.UnreadCount(t.Context(), "t1", "u1")
	if err != nil || unread != 0 {
		t.Fatalf("expected 0 unread after MarkAllRead, got %d (err=%v)", unread, err)
	}

	// Verify tenant t2 still has 1 unread
	if c, err := router.UnreadCount(t.Context(), "t2", "u1"); err != nil || c != 1 {
		t.Fatalf("expected t2/u1 to have 1 unread, got %d (err=%v)", c, err)
	}
}

// --- Pure-Go in-memory database/sql driver for offline SQLStore testing (zero CGO) ---

var (
	memDriverOnce sync.Once
	memDBRegistry = struct {
		mu  sync.Mutex
		dbs map[string]*memSQLState
	}{dbs: make(map[string]*memSQLState)}
)

type memSQLRow struct {
	id             string
	tenantID       string
	recipientID    string
	category       string
	title          string
	body           string
	severity       string
	channelsJSON   string
	deliveriesJSON string
	metadataJSON   string
	readAt         any
	createdAt      string
}

type memSQLState struct {
	mu   sync.Mutex
	rows []memSQLRow
}

func openMemSQLDB(t *testing.T) *sql.DB {
	t.Helper()
	memDriverOnce.Do(func() {
		sql.Register("notify_mem_driver", &memSQLDriver{})
	})
	dsn := fmt.Sprintf("mem_%s_%d", t.Name(), time.Now().UnixNano())
	memDBRegistry.mu.Lock()
	memDBRegistry.dbs[dsn] = &memSQLState{}
	memDBRegistry.mu.Unlock()

	db, err := sql.Open("notify_mem_driver", dsn)
	if err != nil {
		t.Fatalf("sql.Open: %v", err)
	}
	return db
}

type memSQLDriver struct{}

func (d *memSQLDriver) Open(name string) (driver.Conn, error) {
	memDBRegistry.mu.Lock()
	state, ok := memDBRegistry.dbs[name]
	memDBRegistry.mu.Unlock()
	if !ok {
		return nil, fmt.Errorf("unknown mem db %q", name)
	}
	return &memSQLConn{state: state}, nil
}

type memSQLConn struct {
	state *memSQLState
}

func (c *memSQLConn) Prepare(string) (driver.Stmt, error) { return nil, errors.New("not implemented") }
func (c *memSQLConn) Close() error                        { return nil }
func (c *memSQLConn) Begin() (driver.Tx, error)           { return nil, errors.New("not implemented") }

func (c *memSQLConn) ExecContext(_ context.Context, query string, args []driver.NamedValue) (driver.Result, error) {
	c.state.mu.Lock()
	defer c.state.mu.Unlock()

	q := strings.TrimSpace(query)
	switch {
	case strings.HasPrefix(q, "INSERT INTO "):
		c.state.rows = append(c.state.rows, memSQLRow{
			id:             args[0].Value.(string),
			tenantID:       args[1].Value.(string),
			recipientID:    args[2].Value.(string),
			category:       args[3].Value.(string),
			title:          args[4].Value.(string),
			body:           args[5].Value.(string),
			severity:       args[6].Value.(string),
			channelsJSON:   args[7].Value.(string),
			deliveriesJSON: args[8].Value.(string),
			metadataJSON:   args[9].Value.(string),
			readAt:         args[10].Value,
			createdAt:      args[11].Value.(string),
		})
		return driver.RowsAffected(1), nil

	case strings.HasPrefix(q, "UPDATE ") && strings.Contains(q, "AND id = "):
		now := args[0].Value.(string)
		tenantID := args[1].Value.(string)
		recipientID := args[2].Value.(string)
		id := args[3].Value.(string)
		var affected int64
		for i := range c.state.rows {
			r := &c.state.rows[i]
			if r.tenantID == tenantID && r.recipientID == recipientID && r.id == id && r.readAt == nil {
				r.readAt = now
				affected++
			}
		}
		return driver.RowsAffected(affected), nil

	case strings.HasPrefix(q, "UPDATE "):
		now := args[0].Value.(string)
		tenantID := args[1].Value.(string)
		recipientID := args[2].Value.(string)
		var affected int64
		for i := range c.state.rows {
			r := &c.state.rows[i]
			if r.tenantID == tenantID && r.recipientID == recipientID && r.readAt == nil {
				r.readAt = now
				affected++
			}
		}
		return driver.RowsAffected(affected), nil
	}

	return nil, fmt.Errorf("unsupported exec query: %s", query)
}

func (c *memSQLConn) QueryContext(_ context.Context, query string, args []driver.NamedValue) (driver.Rows, error) {
	c.state.mu.Lock()
	defer c.state.mu.Unlock()

	q := strings.TrimSpace(query)
	if strings.HasPrefix(q, "SELECT COUNT(*)") {
		tenantID := args[0].Value.(string)
		recipientID := args[1].Value.(string)
		var count int64
		for _, r := range c.state.rows {
			if r.tenantID == tenantID && r.recipientID == recipientID && r.readAt == nil {
				count++
			}
		}
		return &memSQLRows{
			cols: []string{"count"},
			data: [][]driver.Value{{count}},
		}, nil
	}

	if strings.HasPrefix(q, "SELECT id, tenant_id,") {
		matched := make([]memSQLRow, 0, len(c.state.rows))
		argIdx := 0
		var filterTenant, filterRecipient, filterCategory, filterSeverity, filterID string
		hasTenant := strings.Contains(q, "tenant_id = ")
		hasRecipient := strings.Contains(q, "recipient_id = ")
		hasCategory := strings.Contains(q, "category = ")
		hasSeverity := strings.Contains(q, "severity = ")
		hasID := strings.Contains(q, " AND id = ")
		unreadOnly := strings.Contains(q, "read_at IS NULL")

		if hasTenant {
			filterTenant = args[argIdx].Value.(string)
			argIdx++
		}
		if hasRecipient {
			filterRecipient = args[argIdx].Value.(string)
			argIdx++
		}
		if hasID {
			filterID = args[argIdx].Value.(string)
			argIdx++
		}
		if hasCategory {
			filterCategory = args[argIdx].Value.(string)
			argIdx++
		}
		if hasSeverity {
			filterSeverity = args[argIdx].Value.(string)
			argIdx++
		}

		for _, r := range c.state.rows {
			if hasTenant && r.tenantID != filterTenant {
				continue
			}
			if hasRecipient && r.recipientID != filterRecipient {
				continue
			}
			if hasID && r.id != filterID {
				continue
			}
			if hasCategory && r.category != filterCategory {
				continue
			}
			if hasSeverity && r.severity != filterSeverity {
				continue
			}
			if unreadOnly && r.readAt != nil {
				continue
			}
			matched = append(matched, r)
		}

		slices.SortFunc(matched, func(a, b memSQLRow) int {
			if a.createdAt != b.createdAt {
				return cmp.Compare(b.createdAt, a.createdAt)
			}
			return cmp.Compare(b.id, a.id)
		})

		data := make([][]driver.Value, 0, len(matched))
		for _, r := range matched {
			data = append(data, []driver.Value{
				r.id, r.tenantID, r.recipientID, r.category, r.title, r.body,
				r.severity, r.channelsJSON, r.deliveriesJSON, r.metadataJSON,
				r.readAt, r.createdAt,
			})
		}
		return &memSQLRows{
			cols: []string{
				"id", "tenant_id", "recipient_id", "category", "title", "body",
				"severity", "channels_json", "deliveries_json", "metadata_json",
				"read_at", "created_at",
			},
			data: data,
		}, nil
	}

	return nil, fmt.Errorf("unsupported query: %s", query)
}

type memSQLRows struct {
	cols []string
	data [][]driver.Value
	idx  int
}

func (r *memSQLRows) Columns() []string { return r.cols }
func (r *memSQLRows) Close() error      { return nil }
func (r *memSQLRows) Next(dest []driver.Value) error {
	if r.idx >= len(r.data) {
		return io.EOF
	}
	copy(dest, r.data[r.idx])
	r.idx++
	return nil
}
