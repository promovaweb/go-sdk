package orkesiomcp

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	sdkmcp "github.com/promovaweb/go-sdk/runtime/mcp"
	"github.com/promovaweb/go-sdk/runtime/mcp/auth"
	"github.com/promovaweb/go-sdk/runtime/mcp/mcptest"
	"github.com/promovaweb/go-sdk/connectors/orkesio"
)

// TestCoverageAllErrorAndHelperBranches exercises every error branch across
// accounts, security helpers, default tools, and optional tools to maintain
// 100% statement coverage.
func TestCoverageAllErrorAndHelperBranches(t *testing.T) {
	t.Parallel()

	ctx := context.Background()

	// Helper edge cases.
	if argInt(map[string]any{"f": float64(7), "i": 9}, "f") != 7 || argInt(map[string]any{"i": 9}, "i") != 9 || argInt(map[string]any{}, "x") != 0 {
		t.Fatalf("unexpected argInt results")
	}
	if argStringSlice(map[string]any{}, "missing") != nil {
		t.Fatalf("expected nil for missing argStringSlice")
	}
	if argIntSlice(map[string]any{}, "missing") != nil {
		t.Fatalf("expected nil for missing argIntSlice")
	}
	if got := argIntSlice(map[string]any{"n": []any{float64(1), 2, json.Number("3")}}, "n"); len(got) != 3 {
		t.Fatalf("unexpected argIntSlice: %v", got)
	}
	if argStringMap(map[string]any{}, "missing") != nil {
		t.Fatalf("expected nil for missing argStringMap")
	}
	if formatTimeRFC3339(nil) != "" {
		t.Fatalf("expected empty time for nil")
	}
	if sanitizeURLForOutput("") != "" || sanitizeURLForOutput("://bad") != "[invalid-url]" || hostOfURL("://bad") != "[invalid-url]" {
		t.Fatalf("unexpected URL sanitizer output")
	}
	if sanitizePreviewSingleLine("a\x00b\u0085c", 0) != "abc" || isAllDigits("") {
		t.Fatalf("unexpected sanitizePreviewSingleLine/isAllDigits output")
	}
	if disp, red := sanitizeIntegrationURLForOutput("://bad"); disp != "[invalid-url]" || !red {
		t.Fatalf("unexpected sanitizeIntegrationURLForOutput for invalid URL: %q %v", disp, red)
	}
	if disp, red := sanitizeIntegrationURLForOutput(""); disp != "" || red {
		t.Fatalf("unexpected sanitizeIntegrationURLForOutput for empty URL: %q %v", disp, red)
	}
	if isMaskedSecret("") || !isMaskedSecret("REDACTED") {
		t.Fatalf("unexpected isMaskedSecret output")
	}
	for _, badURL := range []string{"://bad", "https://", "https://user:pass@public.example/a", "https://public.example/a#frag", "https://singlelabel/a", "https://127.0.0.1/a"} {
		if _, err := validatePublicHTTPSURL("u", badURL); err == nil {
			t.Fatalf("expected validatePublicHTTPSURL error for %q", badURL)
		}
	}
	if !isForbiddenHost("127.0.0.1") || !isForbiddenHost("localhost") || !isForbiddenHost("intranet") {
		t.Fatalf("expected forbidden host")
	}
	if translateSendError(nil) != nil || translateOrkesioError(nil) != nil {
		t.Fatalf("expected nil error passthrough")
	}
	if err := translateSendError(context.DeadlineExceeded); err == nil {
		t.Fatalf("expected uncertain_outcome for deadline exceeded")
	}
	if err := translateSendError(&orkesio.APIError{StatusCode: 401}); err == nil {
		t.Fatalf("expected ToolError for 401")
	}
	if err := translateOrkesioError(errors.New("plain")); err == nil {
		t.Fatalf("expected passthrough for non-APIError")
	}
	for _, code := range []int{400, 401, 403, 404, 429, 500} {
		if translateAPIError(&orkesio.APIError{StatusCode: code}) == nil {
			t.Fatalf("expected ToolError for status %d", code)
		}
	}
	// hourlyLimiter negative remaining / window pruning edge.
	tNow := time.Date(2027, 1, 1, 12, 0, 0, 0, time.UTC)
	lim := newHourlyLimiter(1, func() time.Time { return tNow })
	lim.stamps["k"] = []time.Time{tNow, tNow}
	if ok, rem := lim.Consume("k", 1); ok || rem != 0 {
		t.Fatalf("expected clamped 0 remaining, got ok=%v rem=%d", ok, rem)
	}
	tNow = tNow.Add(2 * time.Hour)
	if ok, _ := lim.Consume("k", 1); !ok {
		t.Fatalf("expected window expiry to allow consume")
	}

	if _, err := buildSendParams(map[string]any{"chat_id": "c1", "phone": "55119", "text": "hi"}, true); err == nil {
		t.Fatalf("expected error for phone when textOnly=true")
	}
	if _, err := buildSendParams(map[string]any{"chat_id": "c1", "media_url": "https://cdn.example/a.png", "text": "hi"}, true); err == nil {
		t.Fatalf("expected error for media_url when textOnly=true")
	}
	if _, err := buildSendParams(map[string]any{"chat_id": "c1", "forwarded": true, "text": "hi"}, true); err == nil {
		t.Fatalf("expected error for forwarded when textOnly=true")
	}
	if _, err := buildSendParams(map[string]any{}, true); err == nil {
		t.Fatalf("expected error for missing chat_id when textOnly=true")
	}
	if _, err := buildSendParams(map[string]any{"chat_id": "c1"}, true); err == nil {
		t.Fatalf("expected error for missing text when textOnly=true")
	}
	if _, err := buildSendParams(map[string]any{}, false); err == nil {
		t.Fatalf("expected error for missing recipient")
	}
	if _, err := buildSendParams(map[string]any{"phone": "55119"}, false); err == nil {
		t.Fatalf("expected error for missing text and media_url")
	}
	if _, err := buildSendParams(map[string]any{"phone": "55119", "media_url": "http://bad.example/x"}, false); err == nil {
		t.Fatalf("expected error for bad media_url")
	}

	emptyReg := NewAccountRegistry()
	if got := emptyReg.List("nobody"); len(got) != 0 {
		t.Fatalf("expected empty list for unknown subject")
	}
	if _, err := emptyReg.Resolve("nobody", ""); err == nil {
		t.Fatalf("expected account_not_configured")
	}

	// Build a failing Orkesio server (always HTTP 500) to exercise every tool's
	// upstream error path AND an empty registry for every tool's account error path.
	failTS := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		_, _ = w.Write([]byte(`{"error":"boom"}`))
	}))
	defer failTS.Close()

	failCli, err := orkesio.NewClient(
		orkesio.WithBaseURL(failTS.URL),
		orkesio.WithToken(orkesio.NewSecret("tok")),
		orkesio.WithInboxID("inb"),
		orkesio.WithRetry(orkesio.RetryPolicy{MaxAttempts: 1}),
	)
	if err != nil {
		t.Fatalf("NewClient fail: %v", err)
	}

	regFail := NewAccountRegistry()
	_ = regFail.Register("local", Account{Alias: "comercial", Client: failCli})

	modFail := Module(regFail, WithSkipConfirmForExistingChatReplies(), WithWebhookHosts("hook.example"))
	modEmpty := Module(emptyReg, WithSkipConfirmForExistingChatReplies())

	// Multi-variant args per tool to hit every switch case + invalid case on failCli.
	toolVariants := map[string][]map[string]any{
		"inbox_status":              {{}},
		"list_chats":                {{"waiting_only": true, "waiting_longer_than_minutes": 10}},
		"get_chat":                  {{"chat_id": "c1"}},
		"resolve_chat":              {{"chats": []any{"c1"}}, {"chats": []any{}}},
		"count_chats":               {{}},
		"list_messages":             {{"chat_id": "c1"}},
		"list_contacts":             {{}},
		"check_numbers":             {{"phones": []any{"5511999"}}, {"phones": []any{}}},
		"list_labels":               {{}},
		"list_replies":              {{}},
		"send_message":              {{"phone": "5511999", "text": "hi"}, {}},
		"reply_chat":                {{"chat_id": "c1", "text": "hi"}, {}},
		"get_account_info":          {{"kind": "privacy"}, {"kind": "devices"}, {"kind": "history_sync"}, {"kind": "message_limits"}, {"kind": "bad"}},
		"update_account_privacy":    {{"last_seen": "contacts"}},
		"list_blocks":               {{}},
		"manage_block":              {{"action": "block", "contact_id": "55119"}, {"action": "unblock", "contact_id": "55119"}, {"action": "bad"}},
		"list_call_agents":          {{}},
		"make_call":                 {{"to": "55119"}, {"to": "55119", "audio_url": "http://bad.example/a.ogg"}},
		"reject_call":               {{"call_id": "c1"}},
		"get_chat_picture":          {{"chat_id": "c1"}},
		"update_chat":               {{"chat_id": "c1", "archived": true}},
		"chat_action":               {{"action": "refresh_notes", "chat_id": "c1"}, {"action": "request_history", "chat_id": "c1"}, {"action": "send_presence", "chat_id": "c1", "state": "composing"}, {"action": "bad", "chat_id": "c1"}},
		"delete_chat":               {{"chat_id": "c1"}},
		"save_contact":              {{"contact_id": "55119", "name": "Ana"}},
		"delete_contact":            {{"contact_id": "55119"}},
		"create_label":              {{"name": "VIP"}},
		"update_label":              {{"label_id": "l1", "name": "VIP", "color": 1}, {"label_id": "l1"}},
		"sync_labels":               {{"full": true}},
		"delete_label":              {{"label_id": "l1"}},
		"list_leads":                {{}},
		"get_lead_info":             {{"kind": "lead", "chat_id": "c1"}, {"kind": "fields"}, {"kind": "tags"}, {"kind": "bad"}},
		"update_lead":               {{"chat_id": "c1"}},
		"update_lead_fields":        {{"fields": map[string]any{"k": "v"}}},
		"save_lead_tag":             {{"action": "create", "name": "Hot"}, {"action": "update", "tag_id": "t1"}, {"action": "bad"}},
		"delete_lead_tag":           {{"tag_id": "t1"}},
		"message_activity":          {{}},
		"get_message_receipts":      {{"message_id": "m1"}},
		"edit_message":              {{"message_id": "m1", "text": "hi"}},
		"message_action":            {{"action": "mark_read", "message_id": "m1"}, {"action": "reload", "message_id": "m1"}, {"action": "bad"}},
		"react_message":             {{"message_id": "m1", "emoji": "👍"}},
		"pin_message":               {{"message_id": "m1", "pin": true}},
		"update_payment_status":     {{"message_id": "m1", "status": "paid"}},
		"delete_message":            {{"message_id": "m1"}},
		"update_profile":            {{"name": "Acme"}},
		"get_queue_info":            {{"kind": "queue"}, {"kind": "settings"}, {"kind": "bad"}},
		"update_queue_settings":     {{"delay_min_seconds": 1}},
		"clear_queue":               {{}},
		"get_reply":                 {{"reply_id": "r1"}},
		"save_reply":                {{"action": "create", "shortcut": "oi", "text": "hi"}, {"action": "update", "reply_id": "r1", "text": "hi"}, {"action": "bad"}},
		"delete_reply":              {{"reply_id": "r1"}},
		"list_status_posts":         {{}},
		"post_status":               {{"type": "text", "text": "hi"}, {"type": "image", "media_url": "http://bad.example/x.png"}},
		"list_groups":               {{}},
		"get_group_info":            {{"kind": "details", "group_id": "g1"}, {"kind": "invite", "invite_code": "ABC"}, {"kind": "bad"}},
		"create_group":              {{"name": "Team"}},
		"update_group":              {{"action": "update", "group_id": "g1"}, {"action": "reset_invite", "group_id": "g1"}, {"action": "subgroups", "group_id": "g1"}, {"action": "bad", "group_id": "g1"}},
		"accept_group_invite":       {{"invite_code": "ABC"}},
		"update_group_participants": {{"group_id": "g1", "action": "add", "participants": []any{"5511999"}}},
		"leave_group":               {{"group_id": "g1"}},
		"get_inbox_group":           {{}},
		"update_inbox":              {{"name": "Comercial"}},
		"manage_inbox_group":        {{"action": "leave"}, {"action": "remove_member", "member_inbox_id": "inb2"}, {"action": "bad"}},
		"disconnect_inbox":          {{}, {"action": "disconnect"}, {"action": "reset"}, {"action": "delete"}, {"action": "bad"}},
		"list_campaigns":            {{}},
		"get_campaign_info":         {{"kind": "details", "campaign_id": "c1"}, {"kind": "messages", "campaign_id": "c1"}, {"kind": "stats", "campaign_id": "c1"}, {"kind": "bad", "campaign_id": "c1"}},
		"create_campaign":           {{"name": "C", "recipients": []any{"5511999"}, "text": "hi"}},
		"update_campaign":           {{"campaign_id": "c1", "status": "paused"}},
		"delete_campaign":           {{"campaign_id": "c1"}},
		"delete_many_campaigns":     {{"status": "paused"}, {}},
		"get_business_info":         {{"kind": "profile", "chat_id": "me"}, {"kind": "categories"}, {"kind": "products"}, {"kind": "product", "product_id": "p1"}, {"kind": "collections"}, {"kind": "bad"}},
		"update_business_profile":   {{"address": "Rua 1"}},
		"create_catalog_product":    {{"name": "P"}, {"name": "P", "url": "http://bad.example/p"}},
		"update_catalog_product":    {{"product_id": "p1", "name": "P"}},
		"manage_catalog_collection": {{"action": "create", "name": "C"}, {"action": "update", "collection_id": "c1"}, {"action": "bad"}},
		"delete_catalog_item":       {{"kind": "product", "item_id": "p1"}, {"kind": "collection", "item_id": "c1"}, {"kind": "bad", "item_id": "p1"}},
		"list_newsletters":          {{}, {"mode": "list"}, {"mode": "search"}, {"mode": "bad"}},
		"get_newsletter_info":       {{"kind": "details", "newsletter_id": "n1"}, {"kind": "invite", "invite_code": "INV"}, {"kind": "posts", "newsletter_id": "n1"}, {"kind": "bad"}},
		"create_newsletter":         {{"name": "N"}},
		"update_newsletter":         {{"newsletter_id": "n1", "name": "N"}},
		"newsletter_post_action":    {{"action": "edit_post", "newsletter_id": "n1"}, {"action": "react_post", "newsletter_id": "n1"}, {"action": "mark_viewed", "newsletter_id": "n1"}, {"action": "subscribe_live", "newsletter_id": "n1"}, {"action": "bad", "newsletter_id": "n1"}},
		"newsletter_membership":     {{"action": "follow", "newsletter_id": "n1"}, {"action": "unfollow", "newsletter_id": "n1"}, {"action": "invite_admin", "newsletter_id": "n1"}, {"action": "accept_admin", "newsletter_id": "n1"}, {"action": "remove_admin", "newsletter_id": "n1"}, {"action": "revoke_admin_invite", "newsletter_id": "n1"}, {"action": "transfer_owner", "newsletter_id": "n1"}, {"action": "bad", "newsletter_id": "n1"}},
		"delete_newsletter_item":    {{"kind": "newsletter", "newsletter_id": "n1"}, {"kind": "post", "newsletter_id": "n1", "message_id": "m1"}, {"kind": "bad", "newsletter_id": "n1"}},
		"list_webhooks":             {{}},
		"get_webhook_info":          {{"kind": "details", "webhook_id": "w1"}, {"kind": "failures", "webhook_id": "w1"}, {"kind": "bad", "webhook_id": "w1"}},
		"create_webhook":            {{"url": "https://hook.example/cb", "events": []any{"message"}}},
		"update_webhook":            {{"webhook_id": "w1", "url": "https://hook.example/cb"}},
		"resend_webhook_failures":   {{"webhook_id": "w1"}},
		"delete_webhook":            {{"webhook_id": "w1"}},
		"get_chatwoot":              {{}},
		"update_chatwoot":           {{"enabled": true}},
		"get_proxy_info":            {{}, {"kind": "config"}, {"kind": "countries"}, {"kind": "cities"}, {"kind": "bad"}},
		"update_proxy":              {{"mode": "none"}},
	}

	localID := auth.Identity{Subject: "local", ClientID: "test", Method: auth.MethodEnv}
	for _, tl := range modEmpty.Tools {
		if tl.Name == "list_accounts" {
			continue
		}
		variants := toolVariants[tl.Name]
		call := sdkmcp.ToolCall{Tool: tl.Name, Identity: localID, Arguments: variants[0]}
		if tl.Preview != nil {
			if _, pErr := tl.Preview(ctx, call); pErr == nil {
				t.Fatalf("expected account error in Preview for %s", tl.Name)
			}
		}
		if _, hErr := tl.Handler(ctx, call); hErr == nil {
			t.Fatalf("expected account error in Handler for %s", tl.Name)
		}
	}

	for _, tl := range modFail.Tools {
		if tl.Name == "list_accounts" {
			continue
		}
		for _, args := range toolVariants[tl.Name] {
			call := sdkmcp.ToolCall{Tool: tl.Name, Identity: localID, Arguments: args}
			if tl.Preview != nil {
				_, _ = tl.Preview(ctx, call)
			}
			if _, hErr := tl.Handler(ctx, call); hErr == nil {
				t.Fatalf("expected error in Handler for %s with args %v", tl.Name, args)
			}
		}
	}

	// Cover remaining edge branches:
	// - list_chats filtering out a waiting chat too recent for waiting_longer_than_minutes, plus missing LastMessageAt
	// - get_chat on a group chat
	// - list_status_posts with items
	// - lookupRecipientForPreview when chat_id has empty name
	// - mergeChatwootConfig when existing URL is invalid (non-HTTPS)
	// - reply_chat send error after Chats.Get succeeds
	now := time.Date(2027, 1, 1, 12, 0, 0, 0, time.UTC)
	edgeTS := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/chats":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"chats": []map[string]any{
					{"id": "c_recent", "awaiting_reply": true, "last_message_direction": "in", "last_message_at": now.Add(-5 * time.Minute).Format(time.RFC3339)},
					{"id": "c_notime", "awaiting_reply": true, "last_message_direction": "in"},
					{"id": "5511777776666@s.whatsapp.net"},
				},
			})
		case r.Method == http.MethodGet && r.URL.Path == "/webhooks/w_path":
			_, _ = w.Write([]byte(`{"id":"w_path","url":"https://hooks.example/secret/path"}`))
		case r.Method == http.MethodGet && r.URL.Path == "/chats/c_ok":
			_, _ = w.Write([]byte(`{"id":"c_ok","type":"group"}`))
		case r.Method == http.MethodGet && r.URL.Path == "/status-posts":
			_, _ = w.Write([]byte(`{"status_posts":[{"id":"sp1","type":"text","text":"Hi"}]}`))
		case r.Method == http.MethodGet && r.URL.Path == "/integrations/chatwoot":
			if r.Header.Get("X-Fail-Put") != "" {
				_, _ = w.Write([]byte(`{"enabled":true,"url":"https://cw.example","access_token":"real-tok"}`))
				return
			}
			_, _ = w.Write([]byte(`{"enabled":true,"url":"http://insecure.example","access_token":"real-tok"}`))
		case r.Method == http.MethodPut && r.URL.Path == "/integrations/chatwoot":
			w.WriteHeader(http.StatusInternalServerError)
			_, _ = w.Write([]byte(`{"error":"put_fail"}`))
		case r.Method == http.MethodPost && r.URL.Path == "/messages":
			w.WriteHeader(http.StatusInternalServerError)
			_, _ = w.Write([]byte(`{"error":"send_fail"}`))
		}
	}))
	defer edgeTS.Close()

	edgeCli, _ := orkesio.NewClient(
		orkesio.WithBaseURL(edgeTS.URL),
		orkesio.WithToken(orkesio.NewSecret("tok")),
		orkesio.WithInboxID("inb"),
		orkesio.WithRetry(orkesio.RetryPolicy{MaxAttempts: 1}),
	)
	regEdge := NewAccountRegistry()
	_ = regEdge.Register("local", Account{Alias: "comercial", Client: edgeCli})
	srvEdge, err := NewServer(regEdge, []sdkmcp.Option{
		sdkmcp.AllowWrite(),
		sdkmcp.WithGroups("chats", "messages", "status_posts", "integrations"),
	}, WithClock(func() time.Time { return now }), WithSkipConfirmForExistingChatReplies())
	if err != nil {
		t.Fatalf("NewServer edge: %v", err)
	}
	hEdge, err := mcptest.NewHarness(ctx, srvEdge)
	if err != nil {
		t.Fatalf("NewHarness edge: %v", err)
	}
	defer func() { _ = hEdge.Close() }()

	if r, _ := hEdge.CallTool(ctx, "orkesio_list_chats", map[string]any{"waiting_longer_than_minutes": 60}); r.IsError {
		t.Fatalf("expected empty filtered list_chats to succeed")
	}
	if r, _ := hEdge.CallTool(ctx, "orkesio_get_chat", map[string]any{"chat_id": "c_ok"}); r.IsError {
		t.Fatalf("expected group get_chat to succeed")
	}
	if r, _ := hEdge.CallTool(ctx, "orkesio_list_status_posts", nil); r.IsError {
		t.Fatalf("expected list_status_posts with item to succeed")
	}
	if r, _ := hEdge.CallTool(ctx, "orkesio_send_message", map[string]any{"chat_id": "c_ok", "text": "oi"}); r.IsError {
		t.Fatalf("expected preview for nameless chat_id to succeed")
	}
	if r, _ := hEdge.CallTool(ctx, "orkesio_send_message", map[string]any{"phone": "5511777776666", "text": "oi"}); r.IsError {
		t.Fatalf("expected preview for nameless phone matched via JID to succeed")
	}
	if r, _ := hEdge.CallTool(ctx, "orkesio_send_message", map[string]any{"phone": "no-digits", "text": "oi"}); r.IsError {
		t.Fatalf("expected preview for non-digit phone to succeed")
	}
	if r, _ := hEdge.CallTool(ctx, "orkesio_get_webhook_info", map[string]any{"kind": "details", "webhook_id": "w_path"}); r.IsError {
		t.Fatalf("expected get_webhook_info with redacted path to succeed")
	}
	if r, _ := hEdge.CallTool(ctx, "orkesio_update_chatwoot", map[string]any{"enabled": true}); !r.IsError {
		t.Fatalf("expected insecure existing chatwoot URL to fail")
	}
	if r, _ := hEdge.CallTool(ctx, "orkesio_reply_chat", map[string]any{"chat_id": "c_ok", "text": "oi"}); !r.IsError {
		t.Fatalf("expected reply_chat send error to return ToolError")
	}

	// Cover update_chatwoot Handler when Get succeeds (valid HTTPS URL) and PUT returns 500.
	putFailCli, _ := orkesio.NewClient(
		orkesio.WithBaseURL(edgeTS.URL),
		orkesio.WithToken(orkesio.NewSecret("tok")),
		orkesio.WithInboxID("inb"),
		orkesio.WithHeader("X-Fail-Put", "1"),
		orkesio.WithRetry(orkesio.RetryPolicy{MaxAttempts: 1}),
	)
	regPutFail := NewAccountRegistry()
	_ = regPutFail.Register("local", Account{Alias: "comercial", Client: putFailCli})
	if _, err := toolUpdateChatwoot(regPutFail, &moduleConfig{}).Handler(ctx, sdkmcp.ToolCall{
		Identity:  localID,
		Arguments: map[string]any{"enabled": false},
	}); err == nil {
		t.Fatalf("expected update_chatwoot PUT 500 error")
	}
}
