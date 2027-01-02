package chat_test

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/promovaweb/go-sdk/core/identity"
	"github.com/promovaweb/go-sdk/core/tenant"
	"github.com/promovaweb/go-sdk/modules/chat"
	"github.com/promovaweb/go-sdk/runtime/events"
)

type fakeProvider struct {
	name    string
	channel chat.ChannelKind

	mu            sync.Mutex
	textCalls     []chat.SendTextRequest
	mediaCalls    []chat.SendMediaRequest
	markReadCalls [][3]string
	presenceCalls []chat.PresenceState
	sendErr       error
	seq           atomic.Int64
}

func (f *fakeProvider) Name() string            { return f.name }
func (f *fakeProvider) Channel() chat.ChannelKind { return f.channel }

func (f *fakeProvider) SendText(_ context.Context, req chat.SendTextRequest) (chat.SendResult, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.textCalls = append(f.textCalls, req)
	if f.sendErr != nil {
		return chat.SendResult{}, f.sendErr
	}
	return chat.SendResult{
		ExternalID: fmt.Sprintf("ext-%s-%d", f.name, f.seq.Add(1)),
		Status:     chat.MsgSent,
		SentAt:     time.Now().UTC(),
	}, nil
}

func (f *fakeProvider) SendMedia(_ context.Context, req chat.SendMediaRequest) (chat.SendResult, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.mediaCalls = append(f.mediaCalls, req)
	if f.sendErr != nil {
		return chat.SendResult{}, f.sendErr
	}
	return chat.SendResult{
		ExternalID: fmt.Sprintf("ext-media-%s-%d", f.name, f.seq.Add(1)),
		Status:     chat.MsgSent,
		SentAt:     time.Now().UTC(),
	}, nil
}

func (f *fakeProvider) MarkRead(_ context.Context, inboxExt, convExt, msgExt string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.markReadCalls = append(f.markReadCalls, [3]string{inboxExt, convExt, msgExt})
	return nil
}

func (f *fakeProvider) SendPresence(_ context.Context, _, _ string, state chat.PresenceState) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.presenceCalls = append(f.presenceCalls, state)
	return nil
}

func (f *fakeProvider) SyncConversations(_ context.Context, _ string, _ *time.Time) ([]chat.RemoteConversation, error) {
	return nil, nil
}

func (f *fakeProvider) SyncMessages(_ context.Context, _, _ string, _ *time.Time) ([]chat.RemoteMessage, error) {
	return nil, nil
}

func (f *fakeProvider) SyncContacts(_ context.Context, _ string) ([]chat.RemoteContact, error) {
	return nil, nil
}

func tenantCtx(t *testing.T, id string) context.Context {
	t.Helper()
	ctx, err := tenant.WithTenant(context.Background(), id)
	if err != nil {
		t.Fatalf("tenant.WithTenant(%q): %v", id, err)
	}
	return ctx
}

func TestFailClosedWithoutTenant(t *testing.T) {
	svc := chat.NewService(chat.NewMemoryStore())
	ctx := context.Background()

	if _, err := svc.CreateInbox(ctx, chat.Inbox{Name: "WA", Channel: chat.ChannelWhatsApp}); !errors.Is(err, tenant.ErrMissingTenant) {
		t.Fatalf("CreateInbox expected ErrMissingTenant, got %v", err)
	}
	if _, err := svc.ListInboxes(ctx); !errors.Is(err, tenant.ErrMissingTenant) {
		t.Fatalf("ListInboxes expected ErrMissingTenant, got %v", err)
	}
	if _, _, err := svc.UpsertConversation(ctx, chat.Conversation{InboxID: "i1", ExternalID: "e1"}); !errors.Is(err, tenant.ErrMissingTenant) {
		t.Fatalf("UpsertConversation expected ErrMissingTenant, got %v", err)
	}
	if _, _, err := svc.ReceiveMessage(ctx, chat.Message{ConversationID: "c1", Body: "hi"}); !errors.Is(err, tenant.ErrMissingTenant) {
		t.Fatalf("ReceiveMessage expected ErrMissingTenant, got %v", err)
	}
	if _, err := svc.SendMessage(ctx, chat.Message{ConversationID: "c1", Body: "hi"}); !errors.Is(err, tenant.ErrMissingTenant) {
		t.Fatalf("SendMessage expected ErrMissingTenant, got %v", err)
	}
	if _, err := svc.AddInternalNote(ctx, "c1", "note"); !errors.Is(err, tenant.ErrMissingTenant) {
		t.Fatalf("AddInternalNote expected ErrMissingTenant, got %v", err)
	}
	if _, err := svc.MarkRead(ctx, "c1", "m1"); !errors.Is(err, tenant.ErrMissingTenant) {
		t.Fatalf("MarkRead expected ErrMissingTenant, got %v", err)
	}
	if _, err := svc.Assign(ctx, "c1", "agent-1"); !errors.Is(err, tenant.ErrMissingTenant) {
		t.Fatalf("Assign expected ErrMissingTenant, got %v", err)
	}
	if _, err := svc.UpdateStatus(ctx, "c1", chat.StatusResolved); !errors.Is(err, tenant.ErrMissingTenant) {
		t.Fatalf("UpdateStatus expected ErrMissingTenant, got %v", err)
	}
	if err := svc.EmitPresence(ctx, "c1", chat.PresenceComposing); !errors.Is(err, tenant.ErrMissingTenant) {
		t.Fatalf("EmitPresence expected ErrMissingTenant, got %v", err)
	}
}

func TestWhatsAppInstagramMultiInboxAndContactSync(t *testing.T) {
	var synced []chat.Participant
	syncFn := func(_ context.Context, p chat.Participant) (string, error) {
		synced = append(synced, p)
		return "cnt_" + p.ExternalID, nil
	}

	svc := chat.NewService(chat.NewMemoryStore(), chat.WithContactSync(syncFn))
	ctx := tenantCtx(t, "acme")

	waInbox, err := svc.CreateInbox(ctx, chat.Inbox{
		Name:         "WhatsApp Comercial",
		Channel:      chat.ChannelWhatsApp,
		ProviderName: "orkesio",
		ExternalID:   "wa-inst-1",
	})
	if err != nil {
		t.Fatalf("CreateInbox WA: %v", err)
	}

	igInbox, err := svc.CreateInbox(ctx, chat.Inbox{
		Name:         "Instagram Oficial",
		Channel:      chat.ChannelInstagram,
		ProviderName: "meta-ig",
		ExternalID:   "ig-page-1",
	})
	if err != nil {
		t.Fatalf("CreateInbox IG: %v", err)
	}

	inboxes, err := svc.ListInboxes(ctx)
	if err != nil || len(inboxes) != 2 {
		t.Fatalf("ListInboxes expected 2, got %d (err=%v)", len(inboxes), err)
	}

	// WhatsApp conversation with phone normalization
	waConv, created, err := svc.UpsertConversation(ctx, chat.Conversation{
		InboxID:    waInbox.ID,
		ExternalID: "5511999991111@s.whatsapp.net",
		Participant: chat.Participant{
			ExternalID: "5511999991111@s.whatsapp.net",
			Name:       "Maria Silva",
			Phone:      "+55 (11) 99999-1111",
		},
	})
	if err != nil || !created {
		t.Fatalf("UpsertConversation WA: created=%v err=%v", created, err)
	}
	if waConv.Participant.Phone != "+5511999991111" {
		t.Fatalf("expected normalized phone +5511999991111, got %q", waConv.Participant.Phone)
	}
	if waConv.ContactID != "cnt_5511999991111@s.whatsapp.net" {
		t.Fatalf("expected synced ContactID, got %q", waConv.ContactID)
	}

	// Instagram conversation with handle normalization and KindStoryReply
	igConv, created, err := svc.UpsertConversation(ctx, chat.Conversation{
		InboxID:    igInbox.ID,
		ExternalID: "ig-user-42",
		Participant: chat.Participant{
			ExternalID: "ig-user-42",
			Name:       "Joao IG",
			Handle:     "Joao.Dev",
		},
	})
	if err != nil || !created {
		t.Fatalf("UpsertConversation IG: created=%v err=%v", created, err)
	}
	if igConv.Participant.Handle != "@joao.dev" {
		t.Fatalf("expected normalized handle @joao.dev, got %q", igConv.Participant.Handle)
	}

	storyMsg, msgCreated, err := svc.ReceiveMessage(ctx, chat.Message{
		ConversationID: igConv.ID,
		ExternalID:     "ig-msg-1",
		Kind:           chat.KindStoryReply,
		Body:           "Adorei esse produto no story!",
	})
	if err != nil || !msgCreated {
		t.Fatalf("ReceiveMessage IG story reply: created=%v err=%v", msgCreated, err)
	}
	if storyMsg.Kind != chat.KindStoryReply || storyMsg.Channel != chat.ChannelInstagram {
		t.Fatalf("unexpected story message: %+v", storyMsg)
	}
	if len(synced) != 2 {
		t.Fatalf("expected 2 ContactSyncFunc calls, got %d", len(synced))
	}
}

func TestTenantIsolation(t *testing.T) {
	svc := chat.NewService(chat.NewMemoryStore())
	ctxA := tenantCtx(t, "tenant-a")
	ctxB := tenantCtx(t, "tenant-b")

	inbA, err := svc.CreateInbox(ctxA, chat.Inbox{Name: "WA A", Channel: chat.ChannelWhatsApp, ExternalID: "same-ext"})
	if err != nil {
		t.Fatalf("CreateInbox A: %v", err)
	}
	// Same ExternalID in another tenant must succeed.
	if _, err := svc.CreateInbox(ctxB, chat.Inbox{Name: "WA B", Channel: chat.ChannelWhatsApp, ExternalID: "same-ext"}); err != nil {
		t.Fatalf("CreateInbox B with same ExternalID should succeed: %v", err)
	}

	convA, _, err := svc.UpsertConversation(ctxA, chat.Conversation{
		InboxID:    inbA.ID,
		ExternalID: "ext-1",
		Participant: chat.Participant{Name: "Cliente A"},
	})
	if err != nil {
		t.Fatalf("UpsertConversation A: %v", err)
	}

	if _, err := svc.GetInbox(ctxB, inbA.ID); !errors.Is(err, chat.ErrNotFound) {
		t.Fatalf("tenant B should not see tenant A inbox, got %v", err)
	}
	if _, err := svc.GetConversation(ctxB, convA.ID); !errors.Is(err, chat.ErrNotFound) {
		t.Fatalf("tenant B should not see tenant A conversation, got %v", err)
	}
	listB, _, err := svc.ListConversations(ctxB, chat.ConversationFilter{})
	if err != nil || len(listB) != 0 {
		t.Fatalf("tenant B should have 0 conversations, got %d (err=%v)", len(listB), err)
	}
}

func TestIdempotencyExternalID(t *testing.T) {
	svc := chat.NewService(chat.NewMemoryStore())
	ctx := tenantCtx(t, "acme")

	inb, _ := svc.CreateInbox(ctx, chat.Inbox{Name: "WA", Channel: chat.ChannelWhatsApp})
	c1, created1, err := svc.UpsertConversation(ctx, chat.Conversation{
		InboxID:    inb.ID,
		ExternalID: "chat-1",
		Participant: chat.Participant{Name: "Ana"},
	})
	if err != nil || !created1 {
		t.Fatalf("first UpsertConversation failed: created=%v err=%v", created1, err)
	}
	c2, created2, err := svc.UpsertConversation(ctx, chat.Conversation{
		InboxID:    inb.ID,
		ExternalID: "chat-1",
		Participant: chat.Participant{Name: "Ana Atualizada"},
	})
	if err != nil || created2 || c2.ID != c1.ID || c2.Participant.Name != "Ana Atualizada" {
		t.Fatalf("second UpsertConversation unexpected: id=%s created=%v name=%q err=%v", c2.ID, created2, c2.Participant.Name, err)
	}

	m1, mCreated1, err := svc.ReceiveMessage(ctx, chat.Message{
		ConversationID: c1.ID,
		ExternalID:     "wamid-123",
		Body:           "Oi!",
	})
	if err != nil || !mCreated1 {
		t.Fatalf("first ReceiveMessage failed: created=%v err=%v", mCreated1, err)
	}
	m2, mCreated2, err := svc.ReceiveMessage(ctx, chat.Message{
		ConversationID: c1.ID,
		ExternalID:     "wamid-123",
		Body:           "Oi duplicado!",
	})
	if err != nil || mCreated2 || m2.ID != m1.ID {
		t.Fatalf("duplicate ReceiveMessage should be idempotent: id=%s created=%v err=%v", m2.ID, mCreated2, err)
	}

	conv, _ := svc.GetConversation(ctx, c1.ID)
	if conv.UnreadCount != 1 {
		t.Fatalf("expected UnreadCount=1 after duplicate delivery, got %d", conv.UnreadCount)
	}
}

func TestSendMessageProviderInternalNoteAndWorkflow(t *testing.T) {
	svc := chat.NewService(chat.NewMemoryStore())
	ctx := tenantCtx(t, "acme")
	ctx = identity.WithActor(ctx, identity.Actor{
		ID:   "agent-7",
		Type: identity.TypeUser,
		Name: "Carla",
	})

	inb, _ := svc.CreateInbox(ctx, chat.Inbox{
		Name:       "WhatsApp",
		Channel:    chat.ChannelWhatsApp,
		ExternalID: "wa-1",
	})
	prov := &fakeProvider{name: "fake-wa", channel: chat.ChannelWhatsApp}
	svc.RegisterProvider(inb.ID, prov)

	conv, _, _ := svc.UpsertConversation(ctx, chat.Conversation{
		InboxID:    inb.ID,
		ExternalID: "5511999990000",
		Participant: chat.Participant{Name: "Pedro"},
	})

	// Inbound message
	_, _, err := svc.ReceiveMessage(ctx, chat.Message{
		ConversationID: conv.ID,
		ExternalID:     "in-1",
		Body:           "Preciso de ajuda",
	})
	if err != nil {
		t.Fatalf("ReceiveMessage: %v", err)
	}

	// Outbound text via FakeProvider
	sent, err := svc.SendMessage(ctx, chat.Message{
		ConversationID: conv.ID,
		Body:           "Ola Pedro, como posso ajudar?",
	})
	if err != nil {
		t.Fatalf("SendMessage text: %v", err)
	}
	if sent.Status != chat.MsgSent || sent.ExternalID == "" || sent.SenderID != "agent-7" {
		t.Fatalf("unexpected sent message: %+v", sent)
	}

	// Outbound media via FakeProvider
	mediaMsg, err := svc.SendMessage(ctx, chat.Message{
		ConversationID: conv.ID,
		Kind:           chat.KindImage,
		Media:          &chat.MediaAttachment{URL: "https://cdn.example.com/a.png", Caption: "Comprovante"},
	})
	if err != nil || mediaMsg.Status != chat.MsgSent {
		t.Fatalf("SendMessage media failed: msg=%+v err=%v", mediaMsg, err)
	}

	// Internal note MUST NOT call provider
	note, err := svc.AddInternalNote(ctx, conv.ID, "Cliente VIP, priorizar.")
	if err != nil {
		t.Fatalf("AddInternalNote: %v", err)
	}
	if !note.Internal || note.Kind != chat.KindNote || note.SenderID != "agent-7" {
		t.Fatalf("unexpected note: %+v", note)
	}
	if len(prov.textCalls) != 1 || len(prov.mediaCalls) != 1 {
		t.Fatalf("provider should only receive 1 text + 1 media, got text=%d media=%d", len(prov.textCalls), len(prov.mediaCalls))
	}

	// MarkRead, Assign, UpdateStatus, UpdateMessageStatus, EmitPresence
	conv, err = svc.MarkRead(ctx, conv.ID, "in-1")
	if err != nil || conv.UnreadCount != 0 || len(prov.markReadCalls) != 1 {
		t.Fatalf("MarkRead failed: unread=%d calls=%d err=%v", conv.UnreadCount, len(prov.markReadCalls), err)
	}

	conv, err = svc.Assign(ctx, conv.ID, "agent-7")
	if err != nil || conv.AssigneeID != "agent-7" {
		t.Fatalf("Assign failed: assignee=%q err=%v", conv.AssigneeID, err)
	}

	conv, err = svc.UpdateStatus(ctx, conv.ID, chat.StatusResolved)
	if err != nil || conv.Status != chat.StatusResolved {
		t.Fatalf("UpdateStatus failed: status=%q err=%v", conv.Status, err)
	}

	updatedMsg, err := svc.UpdateMessageStatus(ctx, sent.ID, chat.MsgRead)
	if err != nil || updatedMsg.Status != chat.MsgRead {
		t.Fatalf("UpdateMessageStatus failed: status=%q err=%v", updatedMsg.Status, err)
	}

	if err := svc.EmitPresence(ctx, conv.ID, chat.PresenceComposing); err != nil {
		t.Fatalf("EmitPresence failed: %v", err)
	}
	if len(prov.presenceCalls) != 1 || prov.presenceCalls[0] != chat.PresenceComposing {
		t.Fatalf("expected 1 composing presence call, got %+v", prov.presenceCalls)
	}
}

func TestRealtimeEventsBusAndSSEHandler(t *testing.T) {
	bus := events.NewBus()
	defer bus.Close()

	svc := chat.NewService(chat.NewMemoryStore(), chat.WithEventBus(bus))
	ctx := tenantCtx(t, "acme")

	inb, _ := svc.CreateInbox(ctx, chat.Inbox{Name: "Web Chat", Channel: chat.ChannelWeb})
	conv, _, _ := svc.UpsertConversation(ctx, chat.Conversation{
		InboxID:    inb.ID,
		ExternalID: "web-sess-1",
		Participant: chat.Participant{Name: "Visitante"},
	})

	// Subscribe via SSEHandler using httptest.Server
	sseHandler := events.SSEHandler(bus, "chat.*", events.WithKeepAlive(0))
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		rCtx, err := tenant.WithTenant(r.Context(), "acme")
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		sseHandler.ServeHTTP(w, r.WithContext(rCtx))
	}))
	defer srv.Close()

	reqCtx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	req, _ := http.NewRequestWithContext(reqCtx, http.MethodGet, srv.URL, nil)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("SSE connect: %v", err)
	}
	defer resp.Body.Close()

	if ct := resp.Header.Get("Content-Type"); !strings.HasPrefix(ct, "text/event-stream") {
		t.Fatalf("expected text/event-stream, got %q", ct)
	}

	// Publish a message while SSE stream is open
	if _, _, err := svc.ReceiveMessage(ctx, chat.Message{
		ConversationID: conv.ID,
		ExternalID:     "sse-m1",
		Body:           "Mensagem em tempo real",
	}); err != nil {
		t.Fatalf("ReceiveMessage: %v", err)
	}

	scanner := bufio.NewScanner(resp.Body)
	foundEvent := false
	for scanner.Scan() {
		line := scanner.Text()
		if line == "event: "+chat.EventMessageReceived {
			foundEvent = true
			break
		}
	}
	if !foundEvent {
		t.Fatalf("did not receive SSE event %q", chat.EventMessageReceived)
	}
}

func TestFiltersSearchAndPagination(t *testing.T) {
	now := time.Date(2026, 1, 1, 10, 0, 0, 0, time.UTC)
	svc := chat.NewService(chat.NewMemoryStore(), chat.WithClock(func() time.Time {
		now = now.Add(time.Minute)
		return now
	}))
	ctx := tenantCtx(t, "acme")

	inbWA, _ := svc.CreateInbox(ctx, chat.Inbox{Name: "WA", Channel: chat.ChannelWhatsApp})
	inbIG, _ := svc.CreateInbox(ctx, chat.Inbox{Name: "IG", Channel: chat.ChannelInstagram})

	c1, _, _ := svc.UpsertConversation(ctx, chat.Conversation{
		InboxID: inbWA.ID, ExternalID: "wa-1",
		Participant: chat.Participant{Name: "Alice", Phone: "+5511999991111"},
	})
	c2, _, _ := svc.UpsertConversation(ctx, chat.Conversation{
		InboxID: inbIG.ID, ExternalID: "ig-1",
		Participant: chat.Participant{Name: "Bruno", Handle: "@brunodev"},
	})
	_, _, _ = svc.ReceiveMessage(ctx, chat.Message{ConversationID: c1.ID, ExternalID: "m1", Body: "Pedido #101"})
	_, _, _ = svc.ReceiveMessage(ctx, chat.Message{ConversationID: c1.ID, ExternalID: "m2", Body: "Pedido #102"})
	_, _, _ = svc.ReceiveMessage(ctx, chat.Message{ConversationID: c1.ID, ExternalID: "m3", Body: "Pedido #103"})
	_, _, _ = svc.ReceiveMessage(ctx, chat.Message{ConversationID: c2.ID, ExternalID: "m4", Body: "Oi no Instagram"})

	// Search by handle
	found, _, err := svc.ListConversations(ctx, chat.ConversationFilter{Search: "@brunodev"})
	if err != nil || len(found) != 1 || found[0].ID != c2.ID {
		t.Fatalf("search @brunodev expected c2, got %+v (err=%v)", found, err)
	}

	// Filter by channel
	waOnly, _, err := svc.ListConversations(ctx, chat.ConversationFilter{Channel: chat.ChannelWhatsApp})
	if err != nil || len(waOnly) != 1 || waOnly[0].ID != c1.ID {
		t.Fatalf("channel filter expected c1, got %+v (err=%v)", waOnly, err)
	}

	// Paginate messages with Limit & BeforeID
	page1, err := svc.ListMessages(ctx, c1.ID, chat.MessageFilter{Limit: 2})
	if err != nil || len(page1) != 2 || page1[0].Body != "Pedido #102" || page1[1].Body != "Pedido #103" {
		t.Fatalf("page1 unexpected: %+v (err=%v)", page1, err)
	}
	page2, err := svc.ListMessages(ctx, c1.ID, chat.MessageFilter{Limit: 2, BeforeID: page1[0].ID})
	if err != nil || len(page2) != 1 || page2[0].Body != "Pedido #101" {
		t.Fatalf("page2 unexpected: %+v (err=%v)", page2, err)
	}
}

func TestConcurrencyRace(t *testing.T) {
	bus := events.NewBus()
	defer bus.Close()

	svc := chat.NewService(chat.NewMemoryStore(), chat.WithEventBus(bus))
	ctx := tenantCtx(t, "acme")

	inb, _ := svc.CreateInbox(ctx, chat.Inbox{Name: "WA", Channel: chat.ChannelWhatsApp})
	conv, _, _ := svc.UpsertConversation(ctx, chat.Conversation{
		InboxID:    inb.ID,
		ExternalID: "race-chat",
		Participant: chat.Participant{Name: "Concurrent"},
	})

	var wg sync.WaitGroup
	for i := 0; i < 20; i++ {
		wg.Add(2)
		idx := i
		go func() {
			defer wg.Done()
			_, _, _ = svc.ReceiveMessage(ctx, chat.Message{
				ConversationID: conv.ID,
				ExternalID:     fmt.Sprintf("in-%d", idx),
				Body:           fmt.Sprintf("inbound %d", idx),
			})
		}()
		go func() {
			defer wg.Done()
			_, _ = svc.SendMessage(ctx, chat.Message{
				ConversationID: conv.ID,
				Body:           fmt.Sprintf("outbound %d", idx),
			})
		}()
	}
	wg.Wait()

	msgs, err := svc.ListMessages(ctx, conv.ID, chat.MessageFilter{})
	if err != nil || len(msgs) != 40 {
		t.Fatalf("expected 40 messages under concurrency, got %d (err=%v)", len(msgs), err)
	}
}
