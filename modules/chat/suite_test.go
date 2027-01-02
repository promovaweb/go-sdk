package chat_test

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
	"github.com/promovaweb/go-sdk/modules/chat"
	"github.com/promovaweb/go-sdk/runtime/events"
)

func testCtx(t *testing.T, tenantID, userID, userName string) context.Context {
	t.Helper()
	ctx, err := tenant.WithTenant(context.Background(), tenantID)
	if err != nil {
		t.Fatalf("WithTenant: %v", err)
	}
	if userID != "" {
		ctx = identity.WithActor(ctx, identity.Actor{
			ID:   userID,
			Type: identity.TypeUser,
			Name: userName,
		})
	}
	return ctx
}

func TestMigrationsFS(t *testing.T) {
	mfs := chat.Migrations()
	entries, err := fs.ReadDir(mfs, ".")
	if err != nil {
		t.Fatalf("ReadDir migrations: %v", err)
	}
	if len(entries) == 0 {
		t.Fatal("expected at least one migration file")
	}
	data, err := fs.ReadFile(mfs, "0001_create_chat_tables.sql")
	if err != nil {
		t.Fatalf("ReadFile 0001_create_chat_tables.sql: %v", err)
	}
	sqlText := string(data)
	for _, table := range []string{
		"chat_inboxes",
		"chat_conversations",
		"chat_messages",
		"chat_reactions",
		"chat_assignments",
		"chat_summaries",
		"chat_canned_responses",
		"chat_ratings",
	} {
		if !strings.Contains(sqlText, table) {
			t.Errorf("migration missing table %q", table)
		}
	}
}

func TestLocalProviderStandaloneWeb(t *testing.T) {
	ctx := testCtx(t, "acme", "agent_1", "Ana")
	bus := events.NewBus()
	defer bus.Close()

	lp := chat.NewLocalProvider()
	if lp.Name() != "local" || lp.Channel() != chat.ChannelWeb {
		t.Fatalf("unexpected local provider defaults: name=%s ch=%s", lp.Name(), lp.Channel())
	}

	svc := chat.NewService(chat.NewMemoryStore(), chat.WithEventBus(bus))
	inbox, err := svc.CreateInbox(ctx, chat.Inbox{
		Name:         "Web Widget",
		Channel:      chat.ChannelWeb,
		ProviderName: lp.Name(),
		ExternalID:   "web_main",
	})
	if err != nil {
		t.Fatalf("CreateInbox: %v", err)
	}
	svc.RegisterProvider(inbox.ID, lp)

	conv, created, err := svc.UpsertConversation(ctx, chat.Conversation{
		InboxID:    inbox.ID,
		ExternalID: "session_42",
		Participant: chat.Participant{
			ExternalID: "visitor_42",
			Name:       "Carlos",
		},
	})
	if err != nil || !created {
		t.Fatalf("UpsertConversation: created=%v err=%v", created, err)
	}

	msg, err := svc.SendMessage(ctx, chat.Message{
		ConversationID: conv.ID,
		Body:           "Olá! Como posso ajudar?",
	})
	if err != nil {
		t.Fatalf("SendMessage: %v", err)
	}
	if msg.Status != chat.MsgDelivered || !strings.HasPrefix(msg.ExternalID, "local_msg_") {
		t.Fatalf("unexpected local message result: status=%s ext=%s", msg.Status, msg.ExternalID)
	}

	mediaMsg, err := svc.SendMessage(ctx, chat.Message{
		ConversationID: conv.ID,
		Kind:           chat.KindImage,
		Media:          &chat.MediaAttachment{URL: "https://cdn.example/img.png", Filename: "img.png"},
	})
	if err != nil || mediaMsg.Status != chat.MsgDelivered {
		t.Fatalf("SendMessage media: status=%s err=%v", mediaMsg.Status, err)
	}

	if err := svc.EmitPresence(ctx, conv.ID, chat.PresenceComposing); err != nil {
		t.Fatalf("EmitPresence: %v", err)
	}
	if _, err := svc.MarkRead(ctx, conv.ID, msg.ExternalID); err != nil {
		t.Fatalf("MarkRead: %v", err)
	}

	if len(lp.SentTexts()) != 1 || len(lp.SentMedia()) != 1 || len(lp.ReadReceipts()) != 1 || len(lp.Presences()) != 1 {
		t.Fatalf("unexpected LocalProvider records: texts=%d media=%d reads=%d pres=%d",
			len(lp.SentTexts()), len(lp.SentMedia()), len(lp.ReadReceipts()), len(lp.Presences()))
	}
}

func TestTransferHandoffAndWatchers(t *testing.T) {
	ctx := testCtx(t, "acme", "sup_1", "Supervisor")
	svc := chat.NewService(chat.NewMemoryStore())

	inbox, _ := svc.CreateInbox(ctx, chat.Inbox{Name: "Web", Channel: chat.ChannelWeb})
	conv, _, _ := svc.UpsertConversation(ctx, chat.Conversation{InboxID: inbox.ID, ExternalID: "c1"})

	conv, rec1, err := svc.HandoffToAI(ctx, conv.ID, "bot_triage", "triagem inicial")
	if err != nil {
		t.Fatalf("HandoffToAI: %v", err)
	}
	if conv.AssigneeID != "bot_triage" || conv.AssigneeKind != chat.AssigneeAIAgent {
		t.Fatalf("unexpected assignee: %s (%s)", conv.AssigneeID, conv.AssigneeKind)
	}
	if rec1.ToAssigneeKind != chat.AssigneeAIAgent || rec1.ActorID != "sup_1" {
		t.Fatalf("unexpected assignment record: %+v", rec1)
	}

	conv, rec2, err := svc.HandoffToHuman(ctx, conv.ID, "agent_maria", "cliente pediu humano")
	if err != nil {
		t.Fatalf("HandoffToHuman: %v", err)
	}
	if conv.AssigneeID != "agent_maria" || conv.AssigneeKind != chat.AssigneeHuman {
		t.Fatalf("unexpected human assignee: %s (%s)", conv.AssigneeID, conv.AssigneeKind)
	}
	if rec2.FromAssigneeID != "bot_triage" || rec2.FromAssigneeKind != chat.AssigneeAIAgent {
		t.Fatalf("expected previous assignee recorded: %+v", rec2)
	}

	conv, _, err = svc.Transfer(ctx, conv.ID, "team_billing", chat.AssigneeTeam, "escalonado")
	if err != nil || conv.AssigneeKind != chat.AssigneeTeam {
		t.Fatalf("Transfer to team: kind=%s err=%v", conv.AssigneeKind, err)
	}

	history, err := svc.ListAssignments(ctx, conv.ID)
	if err != nil || len(history) != 3 {
		t.Fatalf("ListAssignments: len=%d err=%v", len(history), err)
	}

	// Watchers idempotent
	conv, err = svc.AddWatcher(ctx, conv.ID, "obs_1")
	if err != nil || len(conv.Watchers) != 1 {
		t.Fatalf("AddWatcher: %+v err=%v", conv.Watchers, err)
	}
	conv, err = svc.AddWatcher(ctx, conv.ID, "obs_1")
	if err != nil || len(conv.Watchers) != 1 {
		t.Fatalf("AddWatcher idempotent: %+v err=%v", conv.Watchers, err)
	}
	conv, err = svc.RemoveWatcher(ctx, conv.ID, "obs_1")
	if err != nil || len(conv.Watchers) != 0 {
		t.Fatalf("RemoveWatcher: %+v err=%v", conv.Watchers, err)
	}
}

func TestReactionsEditDeleteAndSearch(t *testing.T) {
	ctx := testCtx(t, "acme", "agent_1", "Ana")
	svc := chat.NewService(chat.NewMemoryStore())
	inbox, _ := svc.CreateInbox(ctx, chat.Inbox{Name: "Web", Channel: chat.ChannelWeb})
	conv, _, _ := svc.UpsertConversation(ctx, chat.Conversation{InboxID: inbox.ID, ExternalID: "c1"})

	m1, _ := svc.SendMessage(ctx, chat.Message{ConversationID: conv.ID, Body: "Boleto enviado para pagamento"})
	m2, _ := svc.SendMessage(ctx, chat.Message{ConversationID: conv.ID, Body: "Segunda mensagem"})

	// Reactions idempotent
	r1, created, err := svc.AddReaction(ctx, m1.ID, "👍", "user_1")
	if err != nil || !created || r1.Emoji != "👍" {
		t.Fatalf("AddReaction: created=%v err=%v", created, err)
	}
	_, created2, err := svc.AddReaction(ctx, m1.ID, "👍", "user_1")
	if err != nil || created2 {
		t.Fatalf("AddReaction should be idempotent: created=%v err=%v", created2, err)
	}
	rxns, err := svc.ListReactions(ctx, m1.ID)
	if err != nil || len(rxns) != 1 {
		t.Fatalf("ListReactions: len=%d err=%v", len(rxns), err)
	}
	if err := svc.RemoveReaction(ctx, m1.ID, "👍", "user_1"); err != nil {
		t.Fatalf("RemoveReaction: %v", err)
	}
	// Idempotent remove
	if err := svc.RemoveReaction(ctx, m1.ID, "👍", "user_1"); err != nil {
		t.Fatalf("RemoveReaction second time: %v", err)
	}

	// Edit message
	edited, err := svc.EditMessage(ctx, m1.ID, "Boleto atualizado com vencimento amanhã")
	if err != nil || edited.EditedAt == nil || !strings.Contains(edited.Body, "atualizado") {
		t.Fatalf("EditMessage: %+v err=%v", edited, err)
	}

	// Search
	found, err := svc.SearchMessages(ctx, "boleto", chat.MessageSearchFilter{ConversationID: conv.ID})
	if err != nil || len(found) != 1 || found[0].ID != m1.ID {
		t.Fatalf("SearchMessages: len=%d err=%v", len(found), err)
	}

	// Soft delete
	del, err := svc.DeleteMessage(ctx, m2.ID)
	if err != nil || del.DeletedAt == nil {
		t.Fatalf("DeleteMessage: %+v err=%v", del, err)
	}
	if _, err := svc.EditMessage(ctx, m2.ID, "nope"); !errors.Is(err, chat.ErrMessageDeleted) {
		t.Fatalf("expected ErrMessageDeleted on edit, got %v", err)
	}
	// Deleted excluded from search by default, included when IncludeDeleted=true
	foundNoDel, _ := svc.SearchMessages(ctx, "segunda", chat.MessageSearchFilter{})
	if len(foundNoDel) != 0 {
		t.Fatalf("expected 0 results for deleted message, got %d", len(foundNoDel))
	}
	foundWithDel, _ := svc.SearchMessages(ctx, "segunda", chat.MessageSearchFilter{IncludeDeleted: true})
	if len(foundWithDel) != 1 {
		t.Fatalf("expected 1 result with IncludeDeleted, got %d", len(foundWithDel))
	}
}

func TestAIHooksSentimentSummarizeAndCompactHistory(t *testing.T) {
	ctx := testCtx(t, "acme", "agent_1", "Ana")
	bus := events.NewBus()
	defer bus.Close()

	baseTime := time.Date(2026, 5, 1, 10, 0, 0, 0, time.UTC)
	now := baseTime

	analyzer := chat.FuncAnalyzer{
		AnalyzeSentimentFunc: func(_ context.Context, _ chat.Conversation, msgs []chat.Message) (chat.SentimentResult, error) {
			return chat.SentimentResult{
				Label:      chat.SentimentUrgent,
				Score:      -0.85,
				Confidence: 0.94,
				Topics:     []string{"fatura", "cancelamento"},
			}, nil
		},
		SummarizeFunc: func(_ context.Context, _ chat.Conversation, msgs []chat.Message) (chat.ConversationSummary, error) {
			return chat.ConversationSummary{
				Summary:     "Cliente reportou cobrança duplicada e solicitou estorno.",
				KeyPoints:   []string{"Cobrança duplicada"},
				ActionItems: []string{"Estornar parcela"},
			}, nil
		},
	}

	svc := chat.NewService(
		chat.NewMemoryStore(),
		chat.WithEventBus(bus),
		chat.WithAnalyzer(analyzer),
		chat.WithClock(func() time.Time { return now }),
	)

	var sentimentEvents int
	var mu sync.Mutex
	sub, err := bus.Subscribe(ctx, chat.EventSentimentUpdated)
	if err != nil {
		t.Fatalf("Subscribe: %v", err)
	}
	done := make(chan struct{})
	go func() {
		defer close(done)
		for range sub.Events() {
			mu.Lock()
			sentimentEvents++
			mu.Unlock()
		}
	}()

	inbox, _ := svc.CreateInbox(ctx, chat.Inbox{Name: "Web", Channel: chat.ChannelWeb})
	conv, _, _ := svc.UpsertConversation(ctx, chat.Conversation{InboxID: inbox.ID, ExternalID: "c1"})

	_, _, _ = svc.ReceiveMessage(ctx, chat.Message{ConversationID: conv.ID, Body: "Cobrança duplicada!", SentAt: baseTime})
	now = baseTime.Add(5 * time.Minute)
	_, _, _ = svc.ReceiveMessage(ctx, chat.Message{ConversationID: conv.ID, Body: "Preciso de estorno urgente", SentAt: now})
	now = baseTime.Add(30 * time.Minute)
	_, _ = svc.SendMessage(ctx, chat.Message{ConversationID: conv.ID, Body: "Vou verificar agora"})

	sent, err := svc.AnalyzeConversationSentiment(ctx, conv.ID)
	if err != nil || sent.Label != chat.SentimentUrgent || sent.Confidence < 0.9 {
		t.Fatalf("AnalyzeConversationSentiment: %+v err=%v", sent, err)
	}

	sum, err := svc.SummarizeConversation(ctx, conv.ID)
	if err != nil || sum.MessageCount != 3 || sum.Compacted {
		t.Fatalf("SummarizeConversation: %+v err=%v", sum, err)
	}

	// Compact messages before baseTime + 15m (should compact the first 2 messages)
	compactedSum, count, err := svc.CompactHistory(ctx, conv.ID, baseTime.Add(15*time.Minute))
	if err != nil || count != 2 || !compactedSum.Compacted {
		t.Fatalf("CompactHistory: count=%d compacted=%v err=%v", count, compactedSum.Compacted, err)
	}

	msgs, _ := svc.ListMessages(ctx, conv.ID, chat.MessageFilter{})
	compactedCount := 0
	for _, m := range msgs {
		if m.Compacted && m.CompactedSummaryID == compactedSum.ID {
			compactedCount++
		}
	}
	if compactedCount != 2 {
		t.Fatalf("expected 2 compacted messages, got %d", compactedCount)
	}

	summaries, err := svc.ListSummaries(ctx, conv.ID)
	if err != nil || len(summaries) != 2 {
		t.Fatalf("ListSummaries: len=%d err=%v", len(summaries), err)
	}

	bus.Close()
	<-done
	mu.Lock()
	if sentimentEvents != 1 {
		t.Fatalf("expected 1 sentiment event, got %d", sentimentEvents)
	}
	mu.Unlock()
}

func TestSLAAutoAssignCannedBusinessHoursCSATAndMetrics(t *testing.T) {
	ctx := testCtx(t, "acme", "agent_1", "Ana")
	baseTime := time.Date(2026, 5, 4, 10, 0, 0, 0, time.UTC) // Monday 10:00 UTC
	now := baseTime

	bh := chat.BusinessHours{
		Location: time.UTC,
		Schedule: []chat.DaySchedule{
			{Weekday: time.Monday, StartHour: 9, StartMinute: 0, EndHour: 18, EndMinute: 0},
		},
	}

	svc := chat.NewService(
		chat.NewMemoryStore(),
		chat.WithClock(func() time.Time { return now }),
		chat.WithSLAPolicy(chat.SLAPolicy{
			FirstResponseTimeout: 10 * time.Minute,
			ResolutionTimeout:    60 * time.Minute,
		}),
		chat.WithBusinessHours(bh),
	)

	// BusinessHours
	if !svc.IsWithinBusinessHours(baseTime) {
		t.Fatal("expected Monday 10:00 UTC to be within business hours")
	}
	if svc.IsWithinBusinessHours(baseTime.Add(10 * time.Hour)) {
		t.Fatal("expected Monday 20:00 UTC to be outside business hours")
	}

	inbox, _ := svc.CreateInbox(ctx, chat.Inbox{Name: "Web", Channel: chat.ChannelWeb})
	c1, _, _ := svc.UpsertConversation(ctx, chat.Conversation{InboxID: inbox.ID, ExternalID: "c1"})
	c2, _, _ := svc.UpsertConversation(ctx, chat.Conversation{InboxID: inbox.ID, ExternalID: "c2"})

	// AutoAssign round-robin & least-load
	c1, err := svc.AutoAssign(ctx, c1.ID, []string{"ag_1", "ag_2"}, chat.RoutingRoundRobin)
	if err != nil || c1.AssigneeID != "ag_1" {
		t.Fatalf("AutoAssign RR: %s err=%v", c1.AssigneeID, err)
	}
	c2, err = svc.AutoAssign(ctx, c2.ID, []string{"ag_1", "ag_2"}, chat.RoutingLeastLoad)
	if err != nil || c2.AssigneeID != "ag_2" {
		t.Fatalf("AutoAssign LeastLoad: %s err=%v", c2.AssigneeID, err)
	}

	// Respond to c1 within SLA, leave c2 without response
	now = baseTime.Add(5 * time.Minute)
	_, _ = svc.SendMessage(ctx, chat.Message{ConversationID: c1.ID, Body: "Resposta rápida"})
	now = baseTime.Add(15 * time.Minute)

	breached, err := svc.CheckSLAs(ctx)
	if err != nil || len(breached) != 1 || breached[0].ID != c2.ID || !breached[0].SLABreached {
		t.Fatalf("CheckSLAs: len=%d err=%v", len(breached), err)
	}

	// Resolve c1 and submit CSAT
	now = baseTime.Add(20 * time.Minute)
	c1, err = svc.UpdateStatus(ctx, c1.ID, chat.StatusResolved)
	if err != nil || c1.ResolvedAt == nil {
		t.Fatalf("UpdateStatus resolved: %+v err=%v", c1, err)
	}
	rating, err := svc.SubmitRating(ctx, c1.ID, 5, "Excelente atendimento!")
	if err != nil || rating.Score != 5 {
		t.Fatalf("SubmitRating: %+v err=%v", rating, err)
	}
	if _, err := svc.SubmitRating(ctx, c1.ID, 6, "invalid"); !errors.Is(err, chat.ErrInvalidInput) {
		t.Fatalf("expected ErrInvalidInput for score 6, got %v", err)
	}

	// CannedResponse CRUD
	cr, err := svc.CreateCannedResponse(ctx, chat.CannedResponse{
		Shortcut: "ola",
		Title:    "Saudação",
		Body:     "Olá! Como posso ajudar?",
	})
	if err != nil || cr.Shortcut != "/ola" {
		t.Fatalf("CreateCannedResponse: %+v err=%v", cr, err)
	}
	gotCR, err := svc.GetCannedResponseByShortcut(ctx, "/ola")
	if err != nil || gotCR.ID != cr.ID {
		t.Fatalf("GetCannedResponseByShortcut: %+v err=%v", gotCR, err)
	}
	cr.Body = "Olá! Em que posso ajudar hoje?"
	if _, err := svc.UpdateCannedResponse(ctx, cr); err != nil {
		t.Fatalf("UpdateCannedResponse: %v", err)
	}
	listCR, _ := svc.ListCannedResponses(ctx)
	if len(listCR) != 1 {
		t.Fatalf("ListCannedResponses: len=%d", len(listCR))
	}
	if err := svc.DeleteCannedResponse(ctx, cr.ID); err != nil {
		t.Fatalf("DeleteCannedResponse: %v", err)
	}

	// Metrics
	metrics, err := svc.GetMetrics(ctx, baseTime.Add(-time.Minute), baseTime.Add(time.Hour))
	if err != nil {
		t.Fatalf("GetMetrics: %v", err)
	}
	if metrics.TotalConversations != 2 || metrics.ResolvedConversations != 1 || metrics.SLABreachedCount != 1 || metrics.RatingCount != 1 || metrics.AvgCSAT != 5.0 {
		t.Fatalf("unexpected metrics: %+v", metrics)
	}
}

func TestSuiteConcurrencyRace(t *testing.T) {
	ctx := testCtx(t, "acme", "agent_1", "Ana")
	svc := chat.NewService(chat.NewMemoryStore())
	inbox, _ := svc.CreateInbox(ctx, chat.Inbox{Name: "Web", Channel: chat.ChannelWeb})
	conv, _, _ := svc.UpsertConversation(ctx, chat.Conversation{InboxID: inbox.ID, ExternalID: "race_conv"})
	msg, _ := svc.SendMessage(ctx, chat.Message{ConversationID: conv.ID, Body: "hello"})

	var wg sync.WaitGroup
	for i := 0; i < 20; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			_, _, _ = svc.AddReaction(ctx, msg.ID, "🔥", "u1")
			_, _ = svc.AddWatcher(ctx, conv.ID, "w1")
			_, _ = svc.AutoAssign(ctx, conv.ID, []string{"a1", "a2", "a3"}, chat.RoutingRoundRobin)
			_, _ = svc.GetMetrics(ctx, time.Time{}, time.Time{})
		}(i)
	}
	wg.Wait()
}

// --- Offline SQLStore test using a lightweight pure-Go database/sql/driver stub ---

type stubDriver struct{}
type stubConn struct{}
type stubResult struct{}
type stubRows struct{}

func (stubDriver) Open(string) (driver.Conn, error) { return stubConn{}, nil }
func (stubConn) Prepare(string) (driver.Stmt, error) {
	return nil, errors.New("not implemented")
}
func (stubConn) Close() error              { return nil }
func (stubConn) Begin() (driver.Tx, error) { return nil, errors.New("not implemented") }
func (stubConn) ExecContext(_ context.Context, _ string, _ []driver.NamedValue) (driver.Result, error) {
	return stubResult{}, nil
}
func (stubConn) QueryContext(_ context.Context, _ string, _ []driver.NamedValue) (driver.Rows, error) {
	return &stubRows{}, nil
}
func (stubResult) LastInsertId() (int64, error) { return 1, nil }
func (stubResult) RowsAffected() (int64, error) { return 1, nil }
func (*stubRows) Columns() []string             { return []string{"id"} }
func (*stubRows) Close() error                  { return nil }
func (*stubRows) Next([]driver.Value) error     { return io.EOF }

var registerStubOnce sync.Once

func TestSQLStoreConstructionAndStubExec(t *testing.T) {
	if _, err := chat.NewSQLStore(nil); !errors.Is(err, chat.ErrNilDB) {
		t.Fatalf("expected ErrNilDB, got %v", err)
	}

	registerStubOnce.Do(func() {
		sql.Register("chat_stub_driver", stubDriver{})
	})
	db, err := sql.Open("chat_stub_driver", "")
	if err != nil {
		t.Fatalf("sql.Open: %v", err)
	}
	defer db.Close()

	store, err := chat.NewSQLStore(db, chat.WithPostgresPlaceholders())
	if err != nil {
		t.Fatalf("NewSQLStore: %v", err)
	}

	// Verify SQLStore satisfies SuiteStore and executes queries cleanly against *sql.DB
	var _ chat.SuiteStore = store
	ctx := context.Background()
	now := time.Now().UTC()

	if _, err := store.CreateInbox(ctx, chat.Inbox{
		ID: "inb_1", TenantID: "t1", Name: "Web", Channel: chat.ChannelWeb, Active: true, CreatedAt: now, UpdatedAt: now,
	}); err != nil {
		t.Fatalf("SQLStore.CreateInbox: %v", err)
	}
	if _, err := store.SaveAssignment(ctx, chat.AssignmentRecord{
		ID: "asg_1", TenantID: "t1", ConversationID: "c1", ToAssigneeID: "a1", ToAssigneeKind: chat.AssigneeHuman, CreatedAt: now,
	}); err != nil {
		t.Fatalf("SQLStore.SaveAssignment: %v", err)
	}
	if _, err := store.SaveSummary(ctx, chat.ConversationSummary{
		ID: "sum_1", TenantID: "t1", ConversationID: "c1", Summary: "ok", PeriodStart: now, PeriodEnd: now, CreatedAt: now,
	}); err != nil {
		t.Fatalf("SQLStore.SaveSummary: %v", err)
	}
	if _, err := store.SaveRating(ctx, chat.Rating{
		ID: "rat_1", TenantID: "t1", ConversationID: "c1", Score: 5, CreatedAt: now,
	}); err != nil {
		t.Fatalf("SQLStore.SaveRating: %v", err)
	}
}
