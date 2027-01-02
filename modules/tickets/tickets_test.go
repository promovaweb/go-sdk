package tickets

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

	"github.com/promovaweb/go-sdk/core/identity"
	"github.com/promovaweb/go-sdk/core/tenant"
	"github.com/promovaweb/go-sdk/runtime/events"
)

func testCtx(tenantID string) context.Context {
	return tenant.MustWithTenant(context.Background(), tenantID)
}

func TestSequentialNumberingAndTenantIsolation(t *testing.T) {
	svc := NewService(NewMemoryStore())
	ctxA := testCtx("tenant-a")
	ctxB := testCtx("tenant-b")

	t1, err := svc.Create(ctxA, CreateInput{Subject: "First A", RequesterID: "u1"})
	if err != nil {
		t.Fatalf("Create t1: %v", err)
	}
	t2, err := svc.Create(ctxA, CreateInput{Subject: "Second A", RequesterID: "u1"})
	if err != nil {
		t.Fatalf("Create t2: %v", err)
	}
	tb1, err := svc.Create(ctxB, CreateInput{Subject: "First B", RequesterID: "u2"})
	if err != nil {
		t.Fatalf("Create tb1: %v", err)
	}

	if t1.Number != "TKT-00001" || t2.Number != "TKT-00002" {
		t.Fatalf("unexpected tenant-a numbers: %q, %q", t1.Number, t2.Number)
	}
	if tb1.Number != "TKT-00001" {
		t.Fatalf("expected tenant-b sequence to start at TKT-00001, got %q", tb1.Number)
	}

	// Fail-closed: missing tenant
	if _, err := svc.Create(context.Background(), CreateInput{Subject: "No tenant", RequesterID: "u1"}); !errors.Is(err, tenant.ErrMissingTenant) {
		t.Fatalf("expected ErrMissingTenant, got %v", err)
	}
	// Cross-tenant isolation
	if _, err := svc.Get(ctxB, t1.ID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("expected ErrNotFound for cross-tenant Get, got %v", err)
	}
}

func TestDynamicSLAByPlan(t *testing.T) {
	base := time.Date(2027, 1, 2, 10, 0, 0, 0, time.UTC)
	resolver := func(_ context.Context, _, accountID string, priority Priority) (SLAPolicy, error) {
		if accountID == "acc-enterprise" {
			if priority == PriorityUrgent {
				return SLAPolicy{FirstResponseMinutes: 15, ResolutionMinutes: 120, WarningThresholdPercent: 80}, nil
			}
			return SLAPolicy{FirstResponseMinutes: 60, ResolutionMinutes: 480, WarningThresholdPercent: 80}, nil
		}
		// Free plan
		return SLAPolicy{FirstResponseMinutes: 480, ResolutionMinutes: 2880, WarningThresholdPercent: 80}, nil
	}

	svc := NewService(NewMemoryStore(), WithClock(func() time.Time { return base }), WithSLAResolver(resolver))
	ctx := testCtx("acme")

	ent, err := svc.Create(ctx, CreateInput{
		Subject:     "Production outage",
		Priority:    PriorityUrgent,
		RequesterID: "u-ent",
		AccountID:   "acc-enterprise",
	})
	if err != nil {
		t.Fatalf("Create enterprise: %v", err)
	}
	free, err := svc.Create(ctx, CreateInput{
		Subject:     "How to export CSV",
		Priority:    PriorityNormal,
		RequesterID: "u-free",
		AccountID:   "acc-free",
	})
	if err != nil {
		t.Fatalf("Create free: %v", err)
	}

	if ent.FirstResponseDueAt == nil || !ent.FirstResponseDueAt.Equal(base.Add(15*time.Minute)) {
		t.Fatalf("unexpected enterprise first response due: %v", ent.FirstResponseDueAt)
	}
	if ent.ResolutionDueAt == nil || !ent.ResolutionDueAt.Equal(base.Add(120*time.Minute)) {
		t.Fatalf("unexpected enterprise resolution due: %v", ent.ResolutionDueAt)
	}
	if free.FirstResponseDueAt == nil || !free.FirstResponseDueAt.Equal(base.Add(480*time.Minute)) {
		t.Fatalf("unexpected free first response due: %v", free.FirstResponseDueAt)
	}
	if free.ResolutionDueAt == nil || !free.ResolutionDueAt.Equal(base.Add(2880*time.Minute)) {
		t.Fatalf("unexpected free resolution due: %v", free.ResolutionDueAt)
	}
}

func TestSLAPauseInWaitingCustomer(t *testing.T) {
	now := time.Date(2027, 1, 2, 10, 0, 0, 0, time.UTC)
	svc := NewService(
		NewMemoryStore(),
		WithClock(func() time.Time { return now }),
		WithSLAResolver(func(_ context.Context, _, _ string, _ Priority) (SLAPolicy, error) {
			return SLAPolicy{FirstResponseMinutes: 60, ResolutionMinutes: 120}, nil
		}),
	)
	ctx := testCtx("acme")

	tk, err := svc.Create(ctx, CreateInput{Subject: "Need logs", RequesterID: "cust-1"})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	origFirstDue := *tk.FirstResponseDueAt
	origResDue := *tk.ResolutionDueAt

	// Advance 20 min, enter waiting_customer (pauses SLA clock)
	now = now.Add(20 * time.Minute)
	tk, err = svc.UpdateStatus(ctx, tk.ID, StatusWaitingCustomer)
	if err != nil {
		t.Fatalf("UpdateStatus waiting_customer: %v", err)
	}
	if tk.SLAPausedAt == nil {
		t.Fatal("expected SLAPausedAt to be set")
	}

	// Advance 50 min while paused: CheckSLAs must NOT breach
	now = now.Add(50 * time.Minute)
	changed, err := svc.CheckSLAs(ctx)
	if err != nil {
		t.Fatalf("CheckSLAs while paused: %v", err)
	}
	if len(changed) != 0 {
		t.Fatalf("expected 0 SLA changes while paused, got %d", len(changed))
	}

	// Resume to in_progress: due dates must extend by 50 min
	tk, err = svc.UpdateStatus(ctx, tk.ID, StatusInProgress)
	if err != nil {
		t.Fatalf("UpdateStatus in_progress: %v", err)
	}
	if tk.SLAPausedAt != nil {
		t.Fatal("expected SLAPausedAt to be cleared on resume")
	}
	if tk.SLAPausedDuration != 50*time.Minute {
		t.Fatalf("expected SLAPausedDuration=50m, got %v", tk.SLAPausedDuration)
	}
	if !tk.FirstResponseDueAt.Equal(origFirstDue.Add(50 * time.Minute)) {
		t.Fatalf("expected FirstResponseDueAt extended by 50m, got %v", tk.FirstResponseDueAt)
	}
	if !tk.ResolutionDueAt.Equal(origResDue.Add(50 * time.Minute)) {
		t.Fatalf("expected ResolutionDueAt extended by 50m, got %v", tk.ResolutionDueAt)
	}
}

func TestCheckSLAsWarningBreachedAndEscalate(t *testing.T) {
	now := time.Date(2027, 1, 2, 10, 0, 0, 0, time.UTC)
	bus := events.NewBus()
	defer bus.Close()

	ctx := testCtx("acme")
	sub, err := bus.Subscribe(ctx, "ticket.*")
	if err != nil {
		t.Fatalf("Subscribe: %v", err)
	}
	defer sub.Close()

	svc := NewService(
		NewMemoryStore(),
		WithEventBus(bus),
		WithClock(func() time.Time { return now }),
		WithSLAResolver(func(_ context.Context, _, _ string, _ Priority) (SLAPolicy, error) {
			return SLAPolicy{FirstResponseMinutes: 100, ResolutionMinutes: 200, WarningThresholdPercent: 80}, nil
		}),
	)

	tk, err := svc.Create(ctx, CreateInput{Subject: "SLA test", RequesterID: "cust-1"})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}

	// At 85 minutes -> warning (>= 80% of 100m)
	now = now.Add(85 * time.Minute)
	changed, err := svc.CheckSLAs(ctx)
	if err != nil {
		t.Fatalf("CheckSLAs warning: %v", err)
	}
	if len(changed) != 1 || changed[0].SLAState != SLAWarning {
		t.Fatalf("expected 1 warning ticket, got %+v", changed)
	}

	// At 105 minutes -> breached
	now = now.Add(20 * time.Minute)
	changed, err = svc.CheckSLAs(ctx)
	if err != nil {
		t.Fatalf("CheckSLAs breached: %v", err)
	}
	if len(changed) != 1 || changed[0].SLAState != SLABreached {
		t.Fatalf("expected 1 breached ticket, got %+v", changed)
	}

	// Escalate
	tk, err = svc.Escalate(ctx, tk.ID, "SLA breached")
	if err != nil {
		t.Fatalf("Escalate: %v", err)
	}
	if !tk.Escalated {
		t.Fatal("expected Escalated=true")
	}

	// Verify events received
	seen := map[string]bool{}
	for len(seen) < 4 {
		select {
		case ev := <-sub.Events():
			seen[ev.Topic] = true
		case <-time.After(time.Second):
			t.Fatalf("timed out waiting for events, seen=%v", seen)
		}
	}
	for _, want := range []string{TopicTicketCreated, TopicTicketSLAWarning, TopicTicketSLABreached, TopicTicketEscalated} {
		if !seen[want] {
			t.Errorf("expected event %q, seen=%v", want, seen)
		}
	}
}

func TestPublicViewHidesInternalMetadataAndInternalNotes(t *testing.T) {
	svc := NewService(NewMemoryStore())
	ctx := testCtx("acme")

	tk, err := svc.Create(ctx, CreateInput{
		Subject:     "Billing bug",
		RequesterID: "cust-1",
		InternalMetadata: InternalMetadata{
			Urgency:   "high",
			Impact:    "revenue",
			Severity:  "sev2",
			RootCause: "race condition in webhook",
		},
	})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}

	_, err = svc.AddInternalNote(ctx, tk.ID, NoteInput{
		Body:     "Customer is VIP, check DB logs privately",
		AuthorID: "agent-1",
	})
	if err != nil {
		t.Fatalf("AddInternalNote: %v", err)
	}

	// Internal note must NOT set FirstRespondedAt
	got, err := svc.Get(ctx, tk.ID)
	if err != nil {
		t.Fatalf("Get: %v", err)
	}
	if got.FirstRespondedAt != nil {
		t.Fatal("internal note must not set FirstRespondedAt")
	}

	// Public reply sets FirstRespondedAt
	_, err = svc.Reply(ctx, tk.ID, ReplyInput{
		Body:     "We are investigating your invoice.",
		AuthorID: "agent-1",
		Attachments: []Attachment{
			{ID: "att-1", Filename: "receipt.pdf", MIMEType: "application/pdf", SizeBytes: 1024},
		},
	})
	if err != nil {
		t.Fatalf("Reply: %v", err)
	}

	got, _ = svc.Get(ctx, tk.ID)
	if got.FirstRespondedAt == nil {
		t.Fatal("expected FirstRespondedAt to be set after public support reply")
	}
	if got.InteractionCount != 1 {
		t.Fatalf("expected InteractionCount=1, got %d", got.InteractionCount)
	}

	// UpdateInternalMetadata
	got, err = svc.UpdateInternalMetadata(ctx, tk.ID, InternalMetadata{
		Urgency:   "critical",
		RootCause: "idempotency key missing",
	})
	if err != nil {
		t.Fatalf("UpdateInternalMetadata: %v", err)
	}
	if got.InternalMetadata.RootCause != "idempotency key missing" {
		t.Fatalf("unexpected RootCause: %q", got.InternalMetadata.RootCause)
	}

	// PublicView must omit internal notes and InternalMetadata
	pub, err := svc.GetPublicView(ctx, tk.ID)
	if err != nil {
		t.Fatalf("GetPublicView: %v", err)
	}
	if len(pub.Messages) != 1 || pub.Messages[0].InternalNote {
		t.Fatalf("expected only 1 public message in PublicView, got %+v", pub.Messages)
	}
	if pub.Ticket.Number != tk.Number {
		t.Fatalf("expected ticket number %q, got %q", tk.Number, pub.Ticket.Number)
	}

	// Full thread has 2 messages
	allMsgs, err := svc.ListMessages(ctx, tk.ID)
	if err != nil {
		t.Fatalf("ListMessages: %v", err)
	}
	if len(allMsgs) != 2 {
		t.Fatalf("expected 2 total messages, got %d", len(allMsgs))
	}
}

func TestAIResponderDirectReplyAndInternalDraft(t *testing.T) {
	ctx := testCtx("acme")

	// 1. Direct public reply
	svcDirect := NewService(
		NewMemoryStore(),
		WithAIResponder(func(_ context.Context, tk Ticket) (string, bool, float64, error) {
			return "Hi! You can reset your password at /reset.", false, 0.96, nil
		}),
	)
	tk1, err := svcDirect.Create(ctx, CreateInput{Subject: "Reset password", RequesterID: "cust-1"})
	if err != nil {
		t.Fatalf("Create direct: %v", err)
	}
	if tk1.FirstRespondedAt == nil {
		t.Fatal("expected direct AI reply to set FirstRespondedAt")
	}
	if tk1.InteractionCount != 1 {
		t.Fatalf("expected InteractionCount=1, got %d", tk1.InteractionCount)
	}
	pub1, err := svcDirect.GetPublicView(ctx, tk1.ID)
	if err != nil {
		t.Fatalf("GetPublicView: %v", err)
	}
	if len(pub1.Messages) != 1 || pub1.Messages[0].AuthorKind != AssigneeAIAgent {
		t.Fatalf("expected 1 public AI message, got %+v", pub1.Messages)
	}

	// 2. Internal draft
	svcDraft := NewService(
		NewMemoryStore(),
		WithAIResponder(func(_ context.Context, tk Ticket) (string, bool, float64, error) {
			return "Suggested draft: ask for account ID.", true, 0.62, nil
		}),
	)
	tk2, err := svcDraft.Create(ctx, CreateInput{Subject: "Complex issue", RequesterID: "cust-2"})
	if err != nil {
		t.Fatalf("Create draft: %v", err)
	}
	if tk2.FirstRespondedAt != nil {
		t.Fatal("internal draft must not set FirstRespondedAt")
	}
	pub2, err := svcDraft.GetPublicView(ctx, tk2.ID)
	if err != nil {
		t.Fatalf("GetPublicView draft: %v", err)
	}
	if len(pub2.Messages) != 0 {
		t.Fatalf("expected 0 public messages for draft, got %d", len(pub2.Messages))
	}
	all2, err := svcDraft.ListMessages(ctx, tk2.ID)
	if err != nil {
		t.Fatalf("ListMessages draft: %v", err)
	}
	if len(all2) != 1 || !all2[0].InternalNote {
		t.Fatalf("expected 1 internal note draft, got %+v", all2)
	}
}

func TestReopenCSATAndMetrics(t *testing.T) {
	now := time.Date(2027, 1, 2, 10, 0, 0, 0, time.UTC)
	bus := events.NewBus()
	defer bus.Close()

	ctx := identity.WithActor(testCtx("acme"), identity.Actor{ID: "cust-1", Type: identity.TypeUser})
	sub, err := bus.Subscribe(ctx, TopicTicketCSATRequested)
	if err != nil {
		t.Fatalf("Subscribe: %v", err)
	}
	defer sub.Close()

	svc := NewService(
		NewMemoryStore(),
		WithEventBus(bus),
		WithClock(func() time.Time { return now }),
		WithSLAResolver(func(_ context.Context, _, _ string, _ Priority) (SLAPolicy, error) {
			return SLAPolicy{FirstResponseMinutes: 60, ResolutionMinutes: 240}, nil
		}),
	)

	// Ticket 1: resolved on time, CSAT 5
	tk1, err := svc.Create(ctx, CreateInput{Subject: "Issue 1"}) // RequesterID from identity.Actor
	if err != nil {
		t.Fatalf("Create tk1: %v", err)
	}
	if tk1.RequesterID != "cust-1" {
		t.Fatalf("expected RequesterID from identity, got %q", tk1.RequesterID)
	}

	now = now.Add(10 * time.Minute)
	_, err = svc.Reply(ctx, tk1.ID, ReplyInput{Body: "On it", AuthorID: "agent-1"})
	if err != nil {
		t.Fatalf("Reply tk1: %v", err)
	}

	now = now.Add(20 * time.Minute)
	tk1, err = svc.UpdateStatus(ctx, tk1.ID, StatusResolved)
	if err != nil {
		t.Fatalf("Resolve tk1: %v", err)
	}

	// Expect ticket.csat.requested
	select {
	case ev := <-sub.Events():
		if ev.Topic != TopicTicketCSATRequested {
			t.Fatalf("unexpected topic: %s", ev.Topic)
		}
	case <-time.After(time.Second):
		t.Fatal("expected ticket.csat.requested event")
	}

	// Reopen increments ReopenCount
	tk1, err = svc.UpdateStatus(ctx, tk1.ID, StatusReopened)
	if err != nil {
		t.Fatalf("Reopen tk1: %v", err)
	}
	if tk1.ReopenCount != 1 {
		t.Fatalf("expected ReopenCount=1, got %d", tk1.ReopenCount)
	}
	tk1, err = svc.UpdateStatus(ctx, tk1.ID, StatusResolved)
	if err != nil {
		t.Fatalf("Re-resolve tk1: %v", err)
	}

	// CSAT validation + submit
	if _, err := svc.SubmitCSAT(ctx, tk1.ID, 6, "invalid"); !errors.Is(err, ErrInvalidCSAT) {
		t.Fatalf("expected ErrInvalidCSAT, got %v", err)
	}
	tk1, err = svc.SubmitCSAT(ctx, tk1.ID, 5, "Great support!")
	if err != nil {
		t.Fatalf("SubmitCSAT: %v", err)
	}
	if tk1.CSATRating != 5 || tk1.CSATComment != "Great support!" {
		t.Fatalf("unexpected CSAT: %d %q", tk1.CSATRating, tk1.CSATComment)
	}

	// Ticket 2: still open
	tk2, err := svc.Create(ctx, CreateInput{Subject: "Issue 2", RequesterID: "cust-2"})
	if err != nil {
		t.Fatalf("Create tk2: %v", err)
	}
	_, _ = svc.Assign(ctx, tk2.ID, "agent-2", AssigneeHuman)

	metrics, err := svc.GetMetrics(ctx, time.Time{}, time.Time{})
	if err != nil {
		t.Fatalf("GetMetrics: %v", err)
	}
	if metrics.Total != 2 || metrics.Open != 1 || metrics.Resolved != 1 {
		t.Fatalf("unexpected counts: %+v", metrics)
	}
	if metrics.AvgFirstResponse != 10*time.Minute {
		t.Fatalf("expected AvgFirstResponse=10m, got %v", metrics.AvgFirstResponse)
	}
	if metrics.AvgResolution != 30*time.Minute {
		t.Fatalf("expected AvgResolution=30m, got %v", metrics.AvgResolution)
	}
	if metrics.SLAComplianceRate != 100 {
		t.Fatalf("expected SLAComplianceRate=100, got %v", metrics.SLAComplianceRate)
	}
	if metrics.AvgCSAT != 5 {
		t.Fatalf("expected AvgCSAT=5, got %v", metrics.AvgCSAT)
	}
}

func TestMigrationsFS(t *testing.T) {
	mfs := Migrations()
	entries, err := fs.ReadDir(mfs, ".")
	if err != nil {
		t.Fatalf("ReadDir: %v", err)
	}
	if len(entries) == 0 {
		t.Fatal("expected at least one migration file")
	}
	data, err := fs.ReadFile(mfs, "0001_create_tickets_tables.sql")
	if err != nil {
		t.Fatalf("ReadFile migration: %v", err)
	}
	content := string(data)
	if !strings.Contains(content, "CREATE TABLE IF NOT EXISTS tickets") ||
		!strings.Contains(content, "CREATE TABLE IF NOT EXISTS ticket_messages") {
		t.Fatal("migration SQL missing expected tables")
	}
}

func TestConcurrencyUnderRace(t *testing.T) {
	svc := NewService(NewMemoryStore())
	ctx := testCtx("race-tenant")

	const workers = 16
	var wg sync.WaitGroup
	wg.Add(workers)
	for i := 0; i < workers; i++ {
		go func(idx int) {
			defer wg.Done()
			tk, err := svc.Create(ctx, CreateInput{
				Subject:     "Concurrent ticket",
				RequesterID: "cust",
				Priority:    PriorityHigh,
			})
			if err != nil {
				t.Errorf("Create %d: %v", idx, err)
				return
			}
			_, _ = svc.Reply(ctx, tk.ID, ReplyInput{Body: "Reply", AuthorID: "agent"})
			_, _ = svc.AddInternalNote(ctx, tk.ID, NoteInput{Body: "Note", AuthorID: "agent"})
			_, _ = svc.UpdateStatus(ctx, tk.ID, StatusInProgress)
			_, _ = svc.CheckSLAs(ctx)
			_, _ = svc.List(ctx, Filter{Priority: PriorityHigh})
		}(i)
	}
	wg.Wait()

	all, err := svc.List(ctx, Filter{})
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	if len(all) != workers {
		t.Fatalf("expected %d tickets, got %d", workers, len(all))
	}
}

// --- Pure-Go in-memory database/sql/driver stub for offline SQLStore tests (zero CGO) ---

type stubDriver struct {
	mu       sync.Mutex
	seq      map[string]int
	tickets  map[string]Ticket
	messages []TicketMessage
}

func (d *stubDriver) Open(_ string) (driver.Conn, error) {
	return &stubConn{d: d}, nil
}

type stubConn struct{ d *stubDriver }

func (c *stubConn) Prepare(query string) (driver.Stmt, error) { return nil, errors.New("unused") }
func (c *stubConn) Close() error                              { return nil }
func (c *stubConn) Begin() (driver.Tx, error)                 { return nil, errors.New("unused") }

func (c *stubConn) ExecContext(_ context.Context, query string, args []driver.NamedValue) (driver.Result, error) {
	c.d.mu.Lock()
	defer c.d.mu.Unlock()
	switch {
	case strings.HasPrefix(query, "INSERT INTO tickets "):
		tk := Ticket{
			ID:        args[0].Value.(string),
			TenantID:  args[1].Value.(string),
			Number:    args[2].Value.(string),
			Subject:   args[3].Value.(string),
			Priority:  Priority(args[7].Value.(string)),
			Status:    Status(args[8].Value.(string)),
			RequesterID: args[9].Value.(string),
			SLAState:  SLAState(args[23].Value.(string)),
			CreatedAt: args[29].Value.(time.Time),
			UpdatedAt: args[30].Value.(time.Time),
		}
		c.d.tickets[tk.TenantID+":"+tk.ID] = tk
		return driver.RowsAffected(1), nil
	case strings.HasPrefix(query, "UPDATE tickets SET"):
		tenantID := args[27].Value.(string)
		id := args[28].Value.(string)
		tk, ok := c.d.tickets[tenantID+":"+id]
		if !ok {
			return driver.RowsAffected(0), nil
		}
		tk.Status = Status(args[5].Value.(string))
		tk.InteractionCount = int(args[22].Value.(int64))
		tk.UpdatedAt = args[26].Value.(time.Time)
		c.d.tickets[tenantID+":"+id] = tk
		return driver.RowsAffected(1), nil
	case strings.HasPrefix(query, "INSERT INTO ticket_messages"):
		c.d.messages = append(c.d.messages, TicketMessage{
			ID:           args[0].Value.(string),
			TicketID:     args[1].Value.(string),
			TenantID:     args[2].Value.(string),
			Body:         args[3].Value.(string),
			InternalNote: args[4].Value.(bool),
			AuthorID:     args[6].Value.(string),
			AuthorKind:   AssigneeKind(args[7].Value.(string)),
			CreatedAt:    args[8].Value.(time.Time),
		})
		return driver.RowsAffected(1), nil
	default:
		return driver.RowsAffected(0), nil
	}
}

func (c *stubConn) QueryContext(_ context.Context, query string, args []driver.NamedValue) (driver.Rows, error) {
	c.d.mu.Lock()
	defer c.d.mu.Unlock()
	switch {
	case strings.HasPrefix(query, "INSERT INTO tickets_sequences"):
		tid := args[0].Value.(string)
		c.d.seq[tid]++
		return &stubRows{
			cols: []string{"last_number"},
			rows: [][]driver.Value{{int64(c.d.seq[tid])}},
		}, nil
	case strings.Contains(query, "FROM tickets WHERE tenant_id ="):
		tid := args[0].Value.(string)
		id := args[1].Value.(string)
		tk, ok := c.d.tickets[tid+":"+id]
		if !ok {
			return &stubRows{cols: ticketCols()}, nil
		}
		return &stubRows{
			cols: ticketCols(),
			rows: [][]driver.Value{ticketToRow(tk)},
		}, nil
	case strings.Contains(query, "FROM ticket_messages"):
		tid := args[0].Value.(string)
		ticketID := args[1].Value.(string)
		var rows [][]driver.Value
		for _, m := range c.d.messages {
			if m.TenantID == tid && m.TicketID == ticketID {
				rows = append(rows, []driver.Value{
					m.ID, m.TicketID, m.TenantID, m.Body, m.InternalNote,
					"[]", m.AuthorID, string(m.AuthorKind), m.CreatedAt,
				})
			}
		}
		return &stubRows{
			cols: []string{"id", "ticket_id", "tenant_id", "body", "internal_note", "attachments_json", "author_id", "author_kind", "created_at"},
			rows: rows,
		}, nil
	default:
		return &stubRows{cols: ticketCols()}, nil
	}
}

func ticketCols() []string {
	return []string{
		"id", "tenant_id", "number", "subject", "description", "category", "queue",
		"priority", "status", "requester_id", "account_id", "assignee_id", "assignee_kind",
		"tags_json", "attachments_json", "internal_meta_json",
		"first_response_due_at", "resolution_due_at", "first_responded_at", "resolved_at",
		"sla_paused_at", "sla_paused_ns", "sla_warning_threshold", "sla_state",
		"escalated", "interaction_count", "reopen_count", "csat_rating", "csat_comment",
		"created_at", "updated_at",
	}
}

func ticketToRow(t Ticket) []driver.Value {
	return []driver.Value{
		t.ID, t.TenantID, t.Number, t.Subject, t.Description, t.Category, t.Queue,
		string(t.Priority), string(t.Status), t.RequesterID, t.AccountID, t.AssigneeID, string(t.AssigneeKind),
		"[]", "[]", "{}",
		nil, nil, nil, nil,
		nil, int64(t.SLAPausedDuration), int64(t.SLAWarningThreshold), string(t.SLAState),
		t.Escalated, int64(t.InteractionCount), int64(t.ReopenCount), int64(t.CSATRating), t.CSATComment,
		t.CreatedAt, t.UpdatedAt,
	}
}

type stubRows struct {
	cols []string
	rows [][]driver.Value
	idx  int
}

func (r *stubRows) Columns() []string { return r.cols }
func (r *stubRows) Close() error      { return nil }
func (r *stubRows) Next(dest []driver.Value) error {
	if r.idx >= len(r.rows) {
		return io.EOF
	}
	copy(dest, r.rows[r.idx])
	r.idx++
	return nil
}

func TestSQLStore(t *testing.T) {
	if _, err := NewSQLStore(nil); !errors.Is(err, ErrNilDB) {
		t.Fatalf("expected ErrNilDB, got %v", err)
	}

	drv := &stubDriver{
		seq:     make(map[string]int),
		tickets: make(map[string]Ticket),
	}
	sql.Register("tickets_stub_driver", drv)
	db, err := sql.Open("tickets_stub_driver", "")
	if err != nil {
		t.Fatalf("sql.Open: %v", err)
	}
	defer db.Close()

	store, err := NewSQLStore(db)
	if err != nil {
		t.Fatalf("NewSQLStore: %v", err)
	}
	pgStore, _ := NewSQLStore(db, WithPostgresPlaceholders(true))
	if got := pgStore.rebind("SELECT * FROM tickets WHERE tenant_id = ? AND id = ?"); got != "SELECT * FROM tickets WHERE tenant_id = $1 AND id = $2" {
		t.Fatalf("unexpected postgres rebind: %q", got)
	}

	svc := NewService(store)
	ctx := testCtx("sql-tenant")

	tk, err := svc.Create(ctx, CreateInput{Subject: "SQL ticket", RequesterID: "u1"})
	if err != nil {
		t.Fatalf("Create via SQLStore: %v", err)
	}
	if tk.Number != "TKT-00001" {
		t.Fatalf("expected TKT-00001, got %q", tk.Number)
	}

	_, err = svc.Reply(ctx, tk.ID, ReplyInput{Body: "Hello from SQL", AuthorID: "agent-1"})
	if err != nil {
		t.Fatalf("Reply via SQLStore: %v", err)
	}

	got, err := svc.Get(ctx, tk.ID)
	if err != nil {
		t.Fatalf("Get via SQLStore: %v", err)
	}
	if got.InteractionCount != 1 {
		t.Fatalf("expected InteractionCount=1, got %d", got.InteractionCount)
	}

	msgs, err := svc.ListMessages(ctx, tk.ID)
	if err != nil {
		t.Fatalf("ListMessages via SQLStore: %v", err)
	}
	if len(msgs) != 1 || msgs[0].Body != "Hello from SQL" {
		t.Fatalf("unexpected messages: %+v", msgs)
	}
}
