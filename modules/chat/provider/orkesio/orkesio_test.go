package orkesiochat_test

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/promovaweb/go-sdk/connectors/orkesio"
	"github.com/promovaweb/go-sdk/core/tenant"
	"github.com/promovaweb/go-sdk/modules/chat"
	orkesiochat "github.com/promovaweb/go-sdk/modules/chat/provider/orkesio"
	"github.com/promovaweb/go-sdk/runtime/events"
)

func newTestClient(t *testing.T, baseURL, token, inboxID string) *orkesio.Client {
	t.Helper()
	opts := []orkesio.Option{
		orkesio.WithBaseURL(baseURL),
		orkesio.WithToken(orkesio.NewSecret(token)),
	}
	if inboxID != "" {
		opts = append(opts, orkesio.WithInboxID(inboxID))
	}
	c, err := orkesio.NewClient(opts...)
	if err != nil {
		t.Fatalf("orkesio.NewClient: %v", err)
	}
	return c
}

func TestProvider_SendText_SendMedia_MarkRead_SendPresence(t *testing.T) {
	var (
		mu       sync.Mutex
		requests []string
	)

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("token") != "tok_secret_123" {
			w.WriteHeader(http.StatusUnauthorized)
			_, _ = w.Write([]byte(`{"error":"unauthorized","message":"invalid token"}`))
			return
		}
		if r.Header.Get("inboxid") != "inb_ext_01" {
			w.WriteHeader(http.StatusBadRequest)
			_, _ = w.Write([]byte(`{"error":"bad_inbox","message":"wrong inboxid"}`))
			return
		}

		mu.Lock()
		requests = append(requests, r.Method+" "+r.URL.Path)
		mu.Unlock()

		w.Header().Set("Content-Type", "application/json")
		switch {
		case r.Method == http.MethodPost && r.URL.Path == "/messages":
			var body map[string]any
			_ = json.NewDecoder(r.Body).Decode(&body)
			msgType, _ := body["type"].(string)
			_ = json.NewEncoder(w).Encode(map[string]any{
				"id":      "ork_msg_" + msgType,
				"chat_id": body["to"],
				"type":    msgType,
				"status":  "sent",
				"sent_at": time.Now().UTC().Format(time.RFC3339),
			})
		case r.Method == http.MethodPost && r.URL.Path == "/messages/read":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"results": []map[string]any{{"message_id": "ork_msg_1", "ok": true}},
			})
		case r.Method == http.MethodPost && r.URL.Path == "/chats/presence":
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{}`))
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer srv.Close()

	client := newTestClient(t, srv.URL, "tok_secret_123", "inb_default")
	prov, err := orkesiochat.NewProvider(client)
	if err != nil {
		t.Fatalf("NewProvider: %v", err)
	}
	if prov.Name() != "orkesio" {
		t.Fatalf("expected name orkesio, got %q", prov.Name())
	}
	if prov.Channel() != chat.ChannelWhatsApp {
		t.Fatalf("expected default channel whatsapp, got %q", prov.Channel())
	}

	ctx := context.Background()

	res, err := prov.SendText(ctx, chat.SendTextRequest{
		InboxExternalID:        "inb_ext_01",
		ConversationExternalID: "5511999990000@s.whatsapp.net",
		Body:                   "Olá pela Orkesio!",
	})
	if err != nil {
		t.Fatalf("SendText: %v", err)
	}
	if res.ExternalID != "ork_msg_text" || res.Status != chat.MsgSent {
		t.Fatalf("unexpected SendText result: %+v", res)
	}

	for _, kind := range []chat.MessageKind{chat.KindImage, chat.KindAudio, chat.KindVideo, chat.KindDocument} {
		mres, err := prov.SendMedia(ctx, chat.SendMediaRequest{
			InboxExternalID:        "inb_ext_01",
			ConversationExternalID: "5511999990000@s.whatsapp.net",
			Kind:                   kind,
			Media: chat.MediaAttachment{
				URL:      "https://cdn.example.com/file." + string(kind),
				MIMEType: "application/octet-stream",
				Filename: "file." + string(kind),
				Caption:  "legenda",
			},
		})
		if err != nil {
			t.Fatalf("SendMedia(%s): %v", kind, err)
		}
		if mres.ExternalID != "ork_msg_"+string(kind) {
			t.Fatalf("SendMedia(%s) unexpected id: %s", kind, mres.ExternalID)
		}
	}

	if err := prov.MarkRead(ctx, "inb_ext_01", "5511999990000@s.whatsapp.net", "ork_msg_1"); err != nil {
		t.Fatalf("MarkRead: %v", err)
	}
	if err := prov.SendPresence(ctx, "inb_ext_01", "5511999990000@s.whatsapp.net", chat.PresenceComposing); err != nil {
		t.Fatalf("SendPresence: %v", err)
	}

	mu.Lock()
	count := len(requests)
	mu.Unlock()
	if count != 7 {
		t.Fatalf("expected 7 HTTP requests, got %d", count)
	}
}

func TestProvider_InstagramChannel(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"id":     "ig_msg_1",
			"status": "sent",
		})
	}))
	defer srv.Close()

	client := newTestClient(t, srv.URL, "tok_ig", "inb_ig")
	prov, err := orkesiochat.NewProvider(client, orkesiochat.WithChannel(chat.ChannelInstagram))
	if err != nil {
		t.Fatalf("NewProvider Instagram: %v", err)
	}
	if prov.Channel() != chat.ChannelInstagram {
		t.Fatalf("expected instagram channel, got %q", prov.Channel())
	}

	svc := chat.NewService(chat.NewMemoryStore())
	ctx := tenant.MustWithTenant(context.Background(), "acme")
	inbox, err := svc.CreateInbox(ctx, chat.Inbox{
		Name:       "Instagram Orkesio",
		Channel:    chat.ChannelInstagram,
		ExternalID: "inb_ig",
	})
	if err != nil {
		t.Fatalf("CreateInbox: %v", err)
	}
	svc.RegisterProvider(inbox.ID, prov)

	conv, _, err := svc.UpsertConversation(ctx, chat.Conversation{
		InboxID:    inbox.ID,
		ExternalID: "ig_user_42",
		Participant: chat.Participant{
			ExternalID: "ig_user_42",
			Handle:     "@maria",
		},
	})
	if err != nil {
		t.Fatalf("UpsertConversation: %v", err)
	}

	sent, err := svc.SendMessage(ctx, chat.Message{
		ConversationID: conv.ID,
		Body:           "Oi pelo Instagram!",
	})
	if err != nil {
		t.Fatalf("SendMessage Instagram: %v", err)
	}
	if sent.ExternalID != "ig_msg_1" || sent.Channel != chat.ChannelInstagram {
		t.Fatalf("unexpected sent message: %+v", sent)
	}
}

func TestProvider_ErrorRedactsToken(t *testing.T) {
	secretToken := "ork_live_super_secret_token_999"
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusUnauthorized)
		_, _ = fmt.Fprintf(w, `{"error":"unauthorized","message":"rejected token=%s"}`, secretToken)
	}))
	defer srv.Close()

	client := newTestClient(t, srv.URL, secretToken, "inb_01")
	prov, err := orkesiochat.NewProvider(client, orkesiochat.WithRedactSecrets(secretToken))
	if err != nil {
		t.Fatalf("NewProvider: %v", err)
	}

	_, err = prov.SendText(context.Background(), chat.SendTextRequest{
		InboxExternalID:        "inb_01",
		ConversationExternalID: "5511999990000@s.whatsapp.net",
		Body:                   "test",
	})
	if err == nil {
		t.Fatal("expected error on 401")
	}
	if strings.Contains(err.Error(), secretToken) {
		t.Fatalf("error leaked secret token: %s", err.Error())
	}
}

func TestSyncer_SyncInbox_InitialAndIncrementalIdempotent(t *testing.T) {
	now := time.Now().UTC().Truncate(time.Second)

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/contacts/list":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"contacts": []map[string]any{
					{
						"id":    "5511999991111@s.whatsapp.net",
						"name":  "Ana Costa",
						"phone": "+5511999991111",
					},
				},
			})
		case "/chats":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"chats": []map[string]any{
					{
						"id":              "5511999991111@s.whatsapp.net",
						"name":            "Ana Costa",
						"phone":           "+5511999991111",
						"unread_count":    1,
						"last_message_at": now.Format(time.RFC3339),
					},
				},
			})
		case "/messages":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"messages": []map[string]any{
					{
						"id":        "wamid_sync_1",
						"chat_id":   "5511999991111@s.whatsapp.net",
						"direction": "in",
						"type":      "text",
						"text":      "Primeira mensagem",
						"sent_at":   now.Format(time.RFC3339),
					},
					{
						"id":        "wamid_sync_out_1",
						"chat_id":   "5511999991111@s.whatsapp.net",
						"direction": "out",
						"type":      "text",
						"text":      "Resposta já enviada",
						"sent_at":   now.Format(time.RFC3339),
					},
				},
			})
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer srv.Close()

	client := newTestClient(t, srv.URL, "tok_sync", "inb_sync")
	prov, err := orkesiochat.NewProvider(client)
	if err != nil {
		t.Fatalf("NewProvider: %v", err)
	}

	svc := chat.NewService(chat.NewMemoryStore())
	syncer := orkesiochat.NewSyncer(svc, prov)

	// Fail-closed without tenant.
	if _, err := syncer.SyncInbox(context.Background(), "inb_1", nil); err == nil {
		t.Fatal("expected fail-closed error without tenant")
	}

	ctx := tenant.MustWithTenant(context.Background(), "acme")
	inbox, err := svc.CreateInbox(ctx, chat.Inbox{
		Name:       "WhatsApp Sync",
		Channel:    chat.ChannelWhatsApp,
		ExternalID: "inb_sync",
	})
	if err != nil {
		t.Fatalf("CreateInbox: %v", err)
	}

	// Initial sync.
	rep1, err := syncer.SyncInbox(ctx, inbox.ID, nil)
	if err != nil {
		t.Fatalf("SyncInbox initial: %v", err)
	}
	if rep1.ContactsSynced != 1 || rep1.ConversationsSynced != 1 || rep1.MessagesSynced != 1 {
		t.Fatalf("unexpected initial report: %+v", rep1)
	}

	// Second incremental sync must be idempotent (0 new messages).
	since := now.Add(-time.Minute)
	rep2, err := syncer.SyncInbox(ctx, inbox.ID, &since)
	if err != nil {
		t.Fatalf("SyncInbox incremental: %v", err)
	}
	if rep2.MessagesSynced != 0 {
		t.Fatalf("expected 0 duplicate messages on second sync, got %d", rep2.MessagesSynced)
	}
}

func TestWebhookHandler_AllEventsAndSecurity(t *testing.T) {
	bus := events.NewBus()
	defer bus.Close()

	svc := chat.NewService(chat.NewMemoryStore(), chat.WithEventBus(bus))
	ctx := tenant.MustWithTenant(context.Background(), "acme")
	inbox, err := svc.CreateInbox(ctx, chat.Inbox{
		Name:       "Orkesio Webhook",
		Channel:    chat.ChannelWhatsApp,
		ExternalID: "inb_wh",
	})
	if err != nil {
		t.Fatalf("CreateInbox: %v", err)
	}

	sub, err := bus.Subscribe(ctx, "chat.*")
	if err != nil {
		t.Fatalf("bus.Subscribe: %v", err)
	}
	defer sub.Close()

	handler := orkesiochat.WebhookHandler(
		svc,
		inbox.ID,
		orkesiochat.WithWebhookSecret("wh_secret_abc"),
		orkesiochat.WithTenantResolver(tenant.HeaderExtractor("X-Tenant-ID")),
	)

	// 1. Fail-closed without tenant header.
	reqNoTenant := httptest.NewRequest(http.MethodPost, "/webhook", strings.NewReader(`{}`))
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, reqNoTenant)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 without tenant, got %d", rec.Code)
	}

	// 2. Wrong secret -> 401.
	reqBadSecret := httptest.NewRequest(http.MethodPost, "/webhook", strings.NewReader(`{}`))
	reqBadSecret.Header.Set("X-Tenant-ID", "acme")
	reqBadSecret.Header.Set("X-Webhook-Secret", "wrong")
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, reqBadSecret)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 with bad secret, got %d", rec.Code)
	}

	postEvent := func(payload string) {
		t.Helper()
		req := httptest.NewRequest(http.MethodPost, "/webhook", bytes.NewBufferString(payload))
		req.Header.Set("X-Tenant-ID", "acme")
		req.Header.Set("X-Webhook-Secret", "wh_secret_abc")
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, req)
		if w.Code != http.StatusOK {
			t.Fatalf("expected 200, got %d: %s", w.Code, w.Body.String())
		}
	}

	// 3. Inbound text message.
	postEvent(`{
		"id": "evt_1",
		"type": "message.received",
		"inbox": {"id": "inb_wh"},
		"data": {
			"message": {
				"id": "wamid_text_1",
				"chat_id": "5511999992222@s.whatsapp.net",
				"direction": "in",
				"type": "text",
				"text": "Olá suporte!"
			},
			"chat": {"id": "5511999992222@s.whatsapp.net", "name": "Carlos", "phone": "+5511999992222"}
		}
	}`)

	// 4. Inbound media message.
	postEvent(`{
		"id": "evt_2",
		"type": "message.received",
		"inbox": {"id": "inb_wh"},
		"data": {
			"message": {
				"id": "wamid_img_1",
				"chat_id": "5511999992222@s.whatsapp.net",
				"direction": "in",
				"type": "image",
				"url": "https://cdn.example.com/foto.jpg",
				"mime_type": "image/jpeg",
				"text": "Comprovante"
			}
		}
	}`)

	// 5. Inbound story_reply message.
	postEvent(`{
		"id": "evt_3",
		"type": "message.received",
		"inbox": {"id": "inb_wh"},
		"data": {
			"message": {
				"id": "wamid_story_1",
				"chat_id": "5511999992222@s.whatsapp.net",
				"direction": "in",
				"type": "story_reply",
				"text": "Adorei o story!"
			}
		}
	}`)

	// 6. Status update (delivered -> read).
	postEvent(`{
		"id": "evt_4",
		"type": "message.status",
		"inbox": {"id": "inb_wh"},
		"data": {
			"chat": {"id": "5511999992222@s.whatsapp.net"},
			"status": "read",
			"messages": [{"id": "wamid_text_1"}]
		}
	}`)

	// 7. Presence event (composing).
	postEvent(`{
		"id": "evt_5",
		"type": "chat.presence",
		"inbox": {"id": "inb_wh"},
		"data": {
			"chat": {"id": "5511999992222@s.whatsapp.net"},
			"state": "composing"
		}
	}`)

	// Verify stored messages and status update.
	convs, _, err := svc.ListConversations(ctx, chat.ConversationFilter{InboxID: inbox.ID})
	if err != nil || len(convs) != 1 {
		t.Fatalf("expected 1 conversation, got %d (err=%v)", len(convs), err)
	}
	msgs, err := svc.ListMessages(ctx, convs[0].ID, chat.MessageFilter{})
	if err != nil || len(msgs) != 3 {
		t.Fatalf("expected 3 messages, got %d (err=%v)", len(msgs), err)
	}
	if msgs[0].Status != chat.MsgRead {
		t.Fatalf("expected first message status read, got %s", msgs[0].Status)
	}
	if msgs[1].Kind != chat.KindImage || msgs[1].Media == nil {
		t.Fatalf("expected second message to be image with media: %+v", msgs[1])
	}
	if msgs[2].Kind != chat.KindStoryReply {
		t.Fatalf("expected third message to be story_reply, got %s", msgs[2].Kind)
	}
}

func TestSSEBridge_RealTimeEventsOnBus(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/events" {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		w.Header().Set("Content-Type", "text/event-stream")
		w.Header().Set("Cache-Control", "no-cache")
		w.WriteHeader(http.StatusOK)
		flusher, _ := w.(http.Flusher)

		_, _ = fmt.Fprint(w, ": connected\n\n")
		if flusher != nil {
			flusher.Flush()
		}

		payload := `{"id":"evt_sse_1","type":"message.received","inbox":{"id":"inb_sse"},"data":{"message":{"id":"wamid_sse_1","chat_id":"5511999993333@s.whatsapp.net","direction":"in","type":"text","text":"Tempo real via SSE!"},"chat":{"id":"5511999993333@s.whatsapp.net","name":"Bruno"}}}`
		_, _ = fmt.Fprintf(w, "id: evt_sse_1\ndata: %s\n\n", payload)
		if flusher != nil {
			flusher.Flush()
		}

		<-r.Context().Done()
	}))
	defer srv.Close()

	bus := events.NewBus()
	defer bus.Close()

	svc := chat.NewService(chat.NewMemoryStore(), chat.WithEventBus(bus))
	ctx, cancel := context.WithCancel(tenant.MustWithTenant(context.Background(), "acme"))
	defer cancel()

	inbox, err := svc.CreateInbox(ctx, chat.Inbox{
		Name:       "Orkesio SSE",
		Channel:    chat.ChannelWhatsApp,
		ExternalID: "inb_sse",
	})
	if err != nil {
		t.Fatalf("CreateInbox: %v", err)
	}

	sub, err := bus.Subscribe(ctx, chat.EventMessageReceived)
	if err != nil {
		t.Fatalf("bus.Subscribe: %v", err)
	}
	defer sub.Close()

	client := newTestClient(t, srv.URL, "tok_sse", "inb_sse")
	bridge, err := orkesiochat.NewSSEBridge(svc, client, inbox.ID,
		orkesiochat.WithSSEInboxExternalID("inb_sse"),
	)
	if err != nil {
		t.Fatalf("NewSSEBridge: %v", err)
	}

	done := make(chan error, 1)
	go func() {
		done <- bridge.Run(ctx)
	}()

	select {
	case ev := <-sub.Events():
		if ev.Topic != chat.EventMessageReceived {
			t.Fatalf("expected topic %s, got %s", chat.EventMessageReceived, ev.Topic)
		}
		cancel()
	case <-time.After(3 * time.Second):
		cancel()
		t.Fatal("timed out waiting for SSEBridge event on runtime/events.Bus")
	}

	if err := <-done; err != nil {
		t.Fatalf("SSEBridge.Run returned error: %v", err)
	}
}

func TestConcurrency_RaceSafe(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"id":     "ork_race_msg",
			"status": "sent",
		})
	}))
	defer srv.Close()

	client := newTestClient(t, srv.URL, "tok_race", "inb_race")
	prov, err := orkesiochat.NewProvider(client)
	if err != nil {
		t.Fatalf("NewProvider: %v", err)
	}

	svc := chat.NewService(chat.NewMemoryStore())
	ctx := tenant.MustWithTenant(context.Background(), "acme")
	inbox, err := svc.CreateInbox(ctx, chat.Inbox{
		Name:       "Race Inbox",
		Channel:    chat.ChannelWhatsApp,
		ExternalID: "inb_race",
	})
	if err != nil {
		t.Fatalf("CreateInbox: %v", err)
	}

	handler := orkesiochat.WebhookHandler(
		svc,
		inbox.ID,
		orkesiochat.WithTenantResolver(tenant.HeaderExtractor("X-Tenant-ID")),
	)

	var wg sync.WaitGroup
	for i := range 10 {
		wg.Add(2)
		go func(idx int) {
			defer wg.Done()
			_, _ = prov.SendText(ctx, chat.SendTextRequest{
				InboxExternalID:        "inb_race",
				ConversationExternalID: fmt.Sprintf("551199999%04d@s.whatsapp.net", idx),
				Body:                   "concurrent send",
			})
		}(i)
		go func(idx int) {
			defer wg.Done()
			body := fmt.Sprintf(`{"id":"evt_%d","type":"message.received","inbox":{"id":"inb_race"},"data":{"message":{"id":"msg_%d","chat_id":"551188888%04d@s.whatsapp.net","direction":"in","type":"text","text":"hi"}}}`, idx, idx, idx)
			req := httptest.NewRequest(http.MethodPost, "/webhook", strings.NewReader(body))
			req.Header.Set("X-Tenant-ID", "acme")
			w := httptest.NewRecorder()
			handler.ServeHTTP(w, req)
		}(i)
	}
	wg.Wait()
}
