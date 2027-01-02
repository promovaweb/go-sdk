package webinars

import (
	"bytes"
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"io"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/promovaweb/go-sdk/core/identity"
	"github.com/promovaweb/go-sdk/core/tenant"
	sdkcsv "github.com/promovaweb/go-sdk/infra/csv"
	"github.com/promovaweb/go-sdk/runtime/events"
)

func tenantCtx(id string) context.Context {
	ctx := tenant.MustWithTenant(context.Background(), id)
	return identity.WithActor(ctx, identity.Actor{ID: "usr_1", Type: identity.TypeUser, TenantID: id})
}

func TestSeriesAndRegisterSeries(t *testing.T) {
	t.Parallel()
	ctx := tenantCtx("tenant-alpha")
	svc := NewService(NewMemoryStore())

	sr, err := svc.CreateSeries(ctx, CreateSeriesInput{
		Slug:        "go-masterclass",
		Title:       "Go Masterclass",
		Description: "Série semanal sobre Go",
		Metadata:    map[string]string{"track": "backend"},
	})
	if err != nil {
		t.Fatalf("CreateSeries: %v", err)
	}
	if sr.CreatedBy != "usr_1" {
		t.Fatalf("expected CreatedBy usr_1, got %q", sr.CreatedBy)
	}

	got, err := svc.GetSeries(ctx, sr.ID)
	if err != nil || got.Slug != "go-masterclass" {
		t.Fatalf("GetSeries: got=%+v err=%v", got, err)
	}

	list, err := svc.ListSeries(ctx)
	if err != nil || len(list) != 1 {
		t.Fatalf("ListSeries: len=%d err=%v", len(list), err)
	}

	base := time.Date(2027, 2, 1, 18, 0, 0, 0, time.UTC)
	_, err = svc.CreateWebinar(ctx, CreateWebinarInput{
		Slug:     "ep-1",
		SeriesID: sr.ID,
		Title:    "Episódio 1",
		StartsAt: base,
		EndsAt:   base.Add(time.Hour),
	})
	if err != nil {
		t.Fatalf("CreateWebinar ep-1: %v", err)
	}
	_, err = svc.CreateWebinar(ctx, CreateWebinarInput{
		Slug:     "ep-2",
		SeriesID: sr.ID,
		Title:    "Episódio 2",
		StartsAt: base.Add(24 * time.Hour),
		EndsAt:   base.Add(25 * time.Hour),
	})
	if err != nil {
		t.Fatalf("CreateWebinar ep-2: %v", err)
	}

	regs, err := svc.RegisterSeries(ctx, sr.ID, RegisterInput{
		Email:     "ana@example.com",
		Name:      "Ana Silva",
		UTMSource: "newsletter",
	})
	if err != nil {
		t.Fatalf("RegisterSeries: %v", err)
	}
	if len(regs) != 2 {
		t.Fatalf("expected 2 registrations, got %d", len(regs))
	}
}

func TestCapacityWaitlistAndPromotionOnCancel(t *testing.T) {
	t.Parallel()
	ctx := tenantCtx("tenant-cap")
	bus := events.NewBus()
	sub, err := bus.Subscribe(ctx, TopicRegistrationPromoted)
	if err != nil {
		t.Fatalf("Subscribe: %v", err)
	}
	defer sub.Close()

	var synced []string
	svc := NewService(
		NewMemoryStore(),
		WithEventBus(bus),
		WithContactSync(func(ctx context.Context, reg Registration) (string, error) {
			synced = append(synced, reg.Email)
			return "cnt_" + reg.Email, nil
		}),
	)

	base := time.Date(2027, 3, 1, 19, 0, 0, 0, time.UTC)
	w, err := svc.CreateWebinar(ctx, CreateWebinarInput{
		Slug:       "workshop-go",
		Title:      "Workshop Go",
		StartsAt:   base,
		EndsAt:     base.Add(2 * time.Hour),
		Capacity:   2,
		PriceCents: 9900,
		Currency:   "BRL",
	})
	if err != nil {
		t.Fatalf("CreateWebinar: %v", err)
	}

	r1, err := svc.Register(ctx, w.ID, RegisterInput{Email: "u1@example.com", Name: "User 1"})
	if err != nil || r1.Status != RegistrationRegistered || r1.ContactID != "cnt_u1@example.com" {
		t.Fatalf("r1 unexpected: %+v err=%v", r1, err)
	}
	r2, err := svc.Register(ctx, w.ID, RegisterInput{Email: "u2@example.com", Name: "User 2"})
	if err != nil || r2.Status != RegistrationRegistered {
		t.Fatalf("r2 unexpected: %+v err=%v", r2, err)
	}
	r3, err := svc.Register(ctx, w.ID, RegisterInput{Email: "u3@example.com", Name: "User 3"})
	if err != nil || r3.Status != RegistrationWaitlisted {
		t.Fatalf("r3 expected waitlisted, got %+v err=%v", r3, err)
	}
	if len(synced) != 3 {
		t.Fatalf("expected 3 contact syncs, got %d", len(synced))
	}

	// Confirma pagamento de r1
	r1, err = svc.ConfirmPayment(ctx, r1.ID, 9900)
	if err != nil || r1.Status != RegistrationConfirmed || r1.PaidCents != 9900 {
		t.Fatalf("ConfirmPayment: %+v err=%v", r1, err)
	}

	// Cancela r2 -> promove r3 automaticamente
	canceled, promoted, err := svc.CancelRegistration(ctx, r2.ID)
	if err != nil {
		t.Fatalf("CancelRegistration: %v", err)
	}
	if canceled.Status != RegistrationCanceled {
		t.Fatalf("expected canceled, got %s", canceled.Status)
	}
	if promoted == nil || promoted.ID != r3.ID || promoted.Status != RegistrationRegistered {
		t.Fatalf("expected r3 promoted to registered (paid webinar), got %+v", promoted)
	}

	select {
	case ev := <-sub.Events():
		if ev.Topic != TopicRegistrationPromoted {
			t.Fatalf("unexpected topic: %s", ev.Topic)
		}
	case <-time.After(time.Second):
		t.Fatal("expected promotion event")
	}
}

func TestResolveRedirectAndHandlerAllPhases(t *testing.T) {
	t.Parallel()
	ctx := tenantCtx("tenant-redir")
	svc := NewService(NewMemoryStore())

	starts := time.Date(2027, 4, 10, 15, 0, 0, 0, time.UTC)
	ends := starts.Add(time.Hour)
	liveAt := starts.Add(-15 * time.Minute)
	replayAt := ends.Add(10 * time.Minute)
	replayExp := ends.Add(48 * time.Hour)

	w, err := svc.CreateWebinar(ctx, CreateWebinarInput{
		Slug:             "lancamento",
		Title:            "Lançamento",
		StartsAt:         starts,
		EndsAt:           ends,
		RegistrationURL:  "https://example.com/register",
		LiveURL:          "https://example.com/live",
		ReplayURL:        "https://example.com/replay",
		ExpiredURL:       "https://example.com/expired",
		LiveRedirectAt:   &liveAt,
		ReplayRedirectAt: &replayAt,
		ReplayExpiresAt:  &replayExp,
	})
	if err != nil {
		t.Fatalf("CreateWebinar: %v", err)
	}

	reg, err := svc.Register(ctx, w.ID, RegisterInput{Email: "lead@example.com", Name: "Lead"})
	if err != nil {
		t.Fatalf("Register: %v", err)
	}

	cases := []struct {
		name      string
		at        time.Time
		wantPhase RedirectPhase
		wantURL   string
	}{
		{"pre", starts.Add(-30 * time.Minute), PhasePre, "https://example.com/register"},
		{"live", starts.Add(10 * time.Minute), PhaseLive, "https://example.com/live"},
		{"replay", ends.Add(2 * time.Hour), PhaseReplay, "https://example.com/replay"},
		{"expired", replayExp.Add(time.Minute), PhaseExpired, "https://example.com/expired"},
	}

	for _, tc := range cases {
		res, err := svc.ResolveRedirect(ctx, w.ID, tc.at)
		if err != nil {
			t.Fatalf("%s ResolveRedirect: %v", tc.name, err)
		}
		if res.Phase != tc.wantPhase || res.TargetURL != tc.wantURL {
			t.Fatalf("%s got (%s, %s), want (%s, %s)", tc.name, res.Phase, res.TargetURL, tc.wantPhase, tc.wantURL)
		}

		now := tc.at
		handler := RedirectHandler(
			svc,
			WithRedirectClock(func() time.Time { return now }),
			WithRedirectCheckIn(nil),
		)
		req := httptest.NewRequest(http.MethodGet, "/r/"+w.ID+"?registration_id="+reg.ID, nil).WithContext(ctx)
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)

		if rec.Code != http.StatusFound {
			t.Fatalf("%s handler status=%d, want 302", tc.name, rec.Code)
		}
		if loc := rec.Header().Get("Location"); loc != tc.wantURL {
			t.Fatalf("%s location=%q, want %q", tc.name, loc, tc.wantURL)
		}
	}

	// Confere que o tracking de check-in e replay funcionou
	stats, err := svc.GetStats(ctx, w.ID)
	if err != nil {
		t.Fatalf("GetStats: %v", err)
	}
	if stats.Attended != 1 || stats.ReplayViews != 1 {
		t.Fatalf("expected Attended=1 and ReplayViews=1, got %+v", stats)
	}
}

func TestCheckInReplayNoShowCSVICSFeedbackStats(t *testing.T) {
	t.Parallel()
	ctx := tenantCtx("tenant-ops")
	svc := NewService(NewMemoryStore())

	starts := time.Date(2027, 5, 1, 20, 0, 0, 0, time.UTC)
	w, err := svc.CreateWebinar(ctx, CreateWebinarInput{
		Slug:        "arquitetura-go",
		Title:       "Arquitetura Go, ao vivo; Parte 1",
		Description: "Linha 1\nLinha 2",
		StartsAt:    starts,
		EndsAt:      starts.Add(90 * time.Minute),
		LiveURL:     "https://live.example.com/go",
		PriceCents:  5000,
	})
	if err != nil {
		t.Fatalf("CreateWebinar: %v", err)
	}

	bySlug, err := svc.GetBySlug(ctx, "arquitetura-go")
	if err != nil || bySlug.ID != w.ID {
		t.Fatalf("GetBySlug: %+v err=%v", bySlug, err)
	}

	newTitle := "Arquitetura Go Atualizado"
	w, err = svc.UpdateWebinar(ctx, w.ID, UpdateWebinarInput{Title: &newTitle})
	if err != nil || w.Title != newTitle {
		t.Fatalf("UpdateWebinar: %+v err=%v", w, err)
	}

	r1, _ := svc.Register(ctx, w.ID, RegisterInput{Email: "a@example.com", Name: "Alice", UTMSource: "google"})
	r2, _ := svc.Register(ctx, w.ID, RegisterInput{Email: "b@example.com", Name: "Bob", UTMSource: "google"})
	_, _ = svc.ConfirmPayment(ctx, r1.ID, 5000)
	_, _ = svc.ConfirmPayment(ctx, r2.ID, 5000)

	if _, err := svc.CheckIn(ctx, r1.ID); err != nil {
		t.Fatalf("CheckIn: %v", err)
	}
	if _, err := svc.RecordReplayView(ctx, r1.ID, 1200); err != nil {
		t.Fatalf("RecordReplayView: %v", err)
	}

	noShows, err := svc.MarkNoShow(ctx, w.ID)
	if err != nil || len(noShows) != 1 || noShows[0].ID != r2.ID {
		t.Fatalf("MarkNoShow: %+v err=%v", noShows, err)
	}

	// CSV com filtro por status
	var buf bytes.Buffer
	if err := svc.ExportRegistrationsCSV(ctx, w.ID, RegistrationAttended, &buf, sdkcsv.WriteOptions{SanitizeFormulas: true}); err != nil {
		t.Fatalf("ExportRegistrationsCSV: %v", err)
	}
	csvOut := buf.String()
	if !strings.Contains(csvOut, "a@example.com") || strings.Contains(csvOut, "b@example.com") {
		t.Fatalf("CSV filter failed:\n%s", csvOut)
	}

	// ICS RFC 5545
	ics := ExportICS(w)
	for _, token := range []string{"BEGIN:VCALENDAR\r\n", "BEGIN:VEVENT\r\n", "DTSTART:20270501T200000Z\r\n", "SUMMARY:Arquitetura Go Atualizado\r\n", "END:VCALENDAR\r\n"} {
		if !strings.Contains(ics, token) {
			t.Fatalf("ICS missing %q:\n%s", token, ics)
		}
	}

	// Feedback
	if _, err := svc.SubmitFeedback(ctx, w.ID, FeedbackInput{RegistrationID: r1.ID, Rating: 6}); !errors.Is(err, ErrInvalidInput) {
		t.Fatalf("expected ErrInvalidInput for rating 6, got %v", err)
	}
	if _, err := svc.SubmitFeedback(ctx, w.ID, FeedbackInput{RegistrationID: r1.ID, Rating: 5, Comment: "Excelente"}); err != nil {
		t.Fatalf("SubmitFeedback 1: %v", err)
	}
	if _, err := svc.SubmitFeedback(ctx, w.ID, FeedbackInput{RegistrationID: r2.ID, Rating: 4, Comment: "Muito bom"}); err != nil {
		t.Fatalf("SubmitFeedback 2: %v", err)
	}

	stats, err := svc.GetStats(ctx, w.ID)
	if err != nil {
		t.Fatalf("GetStats: %v", err)
	}
	if stats.TotalRegistered != 2 || stats.Attended != 1 || stats.NoShow != 1 || stats.ShowUpRate != 0.5 ||
		stats.ReplayViews != 1 || stats.RevenueCents != 10000 || stats.AvgRating != 4.5 || stats.ByUTM["google"] != 2 {
		t.Fatalf("unexpected stats: %+v", stats)
	}
}

func TestProcessDueRemindersIdempotent(t *testing.T) {
	t.Parallel()
	ctx := tenantCtx("tenant-rem")
	bus := events.NewBus()
	sub, err := bus.Subscribe(ctx, TopicReminderDue)
	if err != nil {
		t.Fatalf("Subscribe: %v", err)
	}
	defer sub.Close()

	svc := NewService(NewMemoryStore(), WithEventBus(bus))
	starts := time.Date(2027, 6, 1, 18, 0, 0, 0, time.UTC)
	_, err = svc.CreateWebinar(ctx, CreateWebinarInput{
		Slug:     "lembrete-webinar",
		Title:    "Webinar com Lembrete",
		StartsAt: starts,
		EndsAt:   starts.Add(time.Hour),
		Reminders: []ReminderRule{
			{Key: "24h", OffsetBefore: 24 * time.Hour, Channel: "email", Template: "rem_24h"},
			{Key: "15m", OffsetBefore: 15 * time.Minute, Channel: "whatsapp", Template: "rem_15m"},
		},
	})
	if err != nil {
		t.Fatalf("CreateWebinar: %v", err)
	}

	// 2 horas antes: apenas o lembrete de 24h está vencido
	first, err := svc.ProcessDueReminders(ctx, starts.Add(-2*time.Hour))
	if err != nil || len(first) != 1 || first[0].ReminderKey != "24h" {
		t.Fatalf("first ProcessDueReminders: %+v err=%v", first, err)
	}

	// Idempotente no mesmo instante
	again, err := svc.ProcessDueReminders(ctx, starts.Add(-2*time.Hour))
	if err != nil || len(again) != 0 {
		t.Fatalf("expected 0 on idempotent rerun, got %+v err=%v", again, err)
	}

	// 5 minutos antes: dispara o de 15m
	second, err := svc.ProcessDueReminders(ctx, starts.Add(-5*time.Minute))
	if err != nil || len(second) != 1 || second[0].ReminderKey != "15m" {
		t.Fatalf("second ProcessDueReminders: %+v err=%v", second, err)
	}

	// Deve ter publicado 2 eventos
	for i := 0; i < 2; i++ {
		select {
		case ev := <-sub.Events():
			if ev.Topic != TopicReminderDue {
				t.Fatalf("unexpected topic: %s", ev.Topic)
			}
		case <-time.After(time.Second):
			t.Fatalf("missing reminder event %d", i)
		}
	}
}

func TestMigrationsFS(t *testing.T) {
	t.Parallel()
	fsys := Migrations()
	entries, err := fs.ReadDir(fsys, ".")
	if err != nil {
		t.Fatalf("ReadDir: %v", err)
	}
	if len(entries) == 0 || entries[0].Name() != "0001_create_webinars_tables.sql" {
		t.Fatalf("unexpected migrations entries: %+v", entries)
	}
	data, err := fs.ReadFile(fsys, "0001_create_webinars_tables.sql")
	if err != nil || !strings.Contains(string(data), "CREATE TABLE IF NOT EXISTS webinars") {
		t.Fatalf("unexpected migration SQL: err=%v", err)
	}
}

func TestFailClosedMultiTenantIsolation(t *testing.T) {
	t.Parallel()
	svc := NewService(NewMemoryStore())
	noTenant := context.Background()

	if _, err := svc.ListWebinars(noTenant, ListWebinarsFilter{}); !errors.Is(err, tenant.ErrMissingTenant) {
		t.Fatalf("expected ErrMissingTenant, got %v", err)
	}

	ctxA := tenantCtx("tenant-a")
	ctxB := tenantCtx("tenant-b")
	w, err := svc.CreateWebinar(ctxA, CreateWebinarInput{
		Slug:     "privado",
		Title:    "Privado A",
		StartsAt: time.Now().UTC().Add(time.Hour),
		EndsAt:   time.Now().UTC().Add(2 * time.Hour),
	})
	if err != nil {
		t.Fatalf("CreateWebinar A: %v", err)
	}
	if _, err := svc.GetWebinar(ctxB, w.ID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("tenant B should not see tenant A webinar, got err=%v", err)
	}
}

func TestConcurrentRegistrationsRace(t *testing.T) {
	t.Parallel()
	ctx := tenantCtx("tenant-race")
	svc := NewService(NewMemoryStore())

	w, err := svc.CreateWebinar(ctx, CreateWebinarInput{
		Slug:     "concorrente",
		Title:    "Webinar Concorrente",
		StartsAt: time.Now().UTC().Add(time.Hour),
		EndsAt:   time.Now().UTC().Add(2 * time.Hour),
		Capacity: 5,
	})
	if err != nil {
		t.Fatalf("CreateWebinar: %v", err)
	}

	const total = 20
	var wg sync.WaitGroup
	wg.Add(total)
	for i := 0; i < total; i++ {
		go func(idx int) {
			defer wg.Done()
			_, _ = svc.Register(ctx, w.ID, RegisterInput{
				Email: "user" + string(rune('a'+idx)) + "@example.com",
				Name:  "Participante",
			})
		}(i)
	}
	wg.Wait()

	stats, err := svc.GetStats(ctx, w.ID)
	if err != nil {
		t.Fatalf("GetStats: %v", err)
	}
	if stats.TotalRegistered != 5 || stats.Waitlisted != 15 {
		t.Fatalf("expected 5 registered and 15 waitlisted, got %+v", stats)
	}
}

// --- Fake SQL driver para testar SQLStore 100% offline sem CGO ---

type fakeSQLDriver struct {
	mu      sync.Mutex
	queries []string
}

func (d *fakeSQLDriver) Open(string) (driver.Conn, error) {
	return &fakeSQLConn{drv: d}, nil
}

type fakeSQLConn struct {
	drv *fakeSQLDriver
}

func (c *fakeSQLConn) Prepare(string) (driver.Stmt, error) { return nil, errors.New("not used") }
func (c *fakeSQLConn) Close() error                        { return nil }
func (c *fakeSQLConn) Begin() (driver.Tx, error)           { return nil, errors.New("not used") }

func (c *fakeSQLConn) ExecContext(_ context.Context, query string, _ []driver.NamedValue) (driver.Result, error) {
	c.drv.mu.Lock()
	c.drv.queries = append(c.drv.queries, query)
	c.drv.mu.Unlock()
	return driver.RowsAffected(1), nil
}

func (c *fakeSQLConn) QueryContext(_ context.Context, query string, _ []driver.NamedValue) (driver.Rows, error) {
	c.drv.mu.Lock()
	c.drv.queries = append(c.drv.queries, query)
	c.drv.mu.Unlock()
	if strings.Contains(query, "COUNT(1)") {
		return &fakeRows{cols: []string{"cnt"}, data: [][]driver.Value{{int64(1)}}}, nil
	}
	return &fakeRows{cols: []string{"id"}, data: nil}, nil
}

type fakeRows struct {
	cols []string
	data [][]driver.Value
	idx  int
}

func (r *fakeRows) Columns() []string { return r.cols }
func (r *fakeRows) Close() error      { return nil }
func (r *fakeRows) Next(dest []driver.Value) error {
	if r.idx >= len(r.data) {
		return io.EOF
	}
	copy(dest, r.data[r.idx])
	r.idx++
	return nil
}

func TestSQLStoreOffline(t *testing.T) {
	if _, err := NewSQLStore(nil); !errors.Is(err, ErrNilDB) {
		t.Fatalf("expected ErrNilDB, got %v", err)
	}

	drv := &fakeSQLDriver{}
	sql.Register("webinars_fake_sql", drv)
	db, err := sql.Open("webinars_fake_sql", "")
	if err != nil {
		t.Fatalf("sql.Open: %v", err)
	}
	defer db.Close()

	store, err := NewSQLStore(db, WithPostgresPlaceholders())
	if err != nil {
		t.Fatalf("NewSQLStore: %v", err)
	}

	ctx := context.Background()
	now := time.Now().UTC()
	if err := store.CreateSeries(ctx, Series{ID: "ser_1", TenantID: "t1", Slug: "s1", Title: "S1", CreatedAt: now, UpdatedAt: now}); err != nil {
		t.Fatalf("CreateSeries: %v", err)
	}
	if err := store.CreateWebinar(ctx, Webinar{ID: "web_1", TenantID: "t1", Slug: "w1", Title: "W1", Status: StatusScheduled, StartsAt: now, EndsAt: now.Add(time.Hour), CreatedAt: now, UpdatedAt: now}); err != nil {
		t.Fatalf("CreateWebinar: %v", err)
	}
	if err := store.CreateRegistration(ctx, Registration{ID: "reg_1", TenantID: "t1", WebinarID: "web_1", Status: RegistrationConfirmed, Email: "a@b.com", Name: "A", CreatedAt: now, UpdatedAt: now}); err != nil {
		t.Fatalf("CreateRegistration: %v", err)
	}
	if err := store.CreateFeedback(ctx, Feedback{ID: "fb_1", TenantID: "t1", WebinarID: "web_1", Rating: 5, CreatedAt: now}); err != nil {
		t.Fatalf("CreateFeedback: %v", err)
	}
	if err := store.RecordReminderDispatch(ctx, ReminderDispatch{TenantID: "t1", WebinarID: "web_1", ReminderKey: "24h", ScheduledAt: now, DispatchedAt: now}); err != nil {
		t.Fatalf("RecordReminderDispatch: %v", err)
	}
	has, err := store.HasReminderDispatch(ctx, "t1", "web_1", "24h")
	if err != nil || !has {
		t.Fatalf("HasReminderDispatch: has=%v err=%v", has, err)
	}

	drv.mu.Lock()
	defer drv.mu.Unlock()
	if len(drv.queries) < 6 {
		t.Fatalf("expected >= 6 SQL queries, got %d", len(drv.queries))
	}
	if !strings.Contains(drv.queries[0], "$1") || strings.Contains(drv.queries[0], "?") {
		t.Fatalf("expected postgres placeholders in query: %s", drv.queries[0])
	}
}
