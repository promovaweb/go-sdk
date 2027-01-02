package facebookmcp_test

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/promovaweb/go-sdk/connectors/composio"
	facebookmcp "github.com/promovaweb/go-sdk/connectors/composio/facebook/mcp"
	"github.com/promovaweb/go-sdk/runtime/mcp/mcptest"
)

// newTestHarness creates an AccountRegistry registered with Alice's fake
// Facebook account and returns a connected mcptest.Harness.
func newTestHarness(t *testing.T, srv *fakeFacebookServer) *mcptest.Harness {
	t.Helper()
	reg := facebookmcp.NewAccountRegistry(facebookmcp.WithCustomHosts())
	if err := reg.Register("local", facebookmcp.Account{
		Alias:              "pagina",
		Label:              "Main Page",
		APIKey:             composio.NewSecret("test-composio-key-123456"),
		UserID:             "user_alice",
		ConnectedAccountID: "ca_alice_fb",
		BaseURL:            srv.URL(),
	}); err != nil {
		t.Fatalf("Register failed: %v", err)
	}
	s, err := facebookmcp.NewServer(reg, nil, facebookmcp.WithCustomHosts())
	if err != nil {
		t.Fatalf("NewServer failed: %v", err)
	}
	h, err := mcptest.NewHarness(context.Background(), s)
	if err != nil {
		t.Fatalf("NewHarness failed: %v", err)
	}
	t.Cleanup(func() { _ = h.Close() })
	return h
}

// callTool invokes name on h and returns (isError, text).
func callTool(t *testing.T, h *mcptest.Harness, name string, args map[string]any) (bool, string) {
	t.Helper()
	res, err := h.CallTool(context.Background(), name, args)
	if err != nil {
		t.Fatalf("CallTool(%s) transport error: %v", name, err)
	}
	var b strings.Builder
	for _, c := range res.Content {
		if tc, ok := c.(*mcp.TextContent); ok {
			b.WriteString(tc.Text)
		}
	}
	return res.IsError, b.String()
}

// callJSON invokes name expecting a non-error JSON response.
func callJSON(t *testing.T, h *mcptest.Harness, name string, args map[string]any) json.RawMessage {
	t.Helper()
	isErr, text := callTool(t, h, name, args)
	if isErr {
		t.Fatalf("CallTool(%s) returned unexpected error: %s", name, text)
	}
	return json.RawMessage(text)
}

// callError invokes name expecting a tool error response.
func callError(t *testing.T, h *mcptest.Harness, name string, args map[string]any) string {
	t.Helper()
	isErr, text := callTool(t, h, name, args)
	if !isErr {
		t.Fatalf("CallTool(%s) expected error, got success: %s", name, text)
	}
	return text
}

// decodeMap decodes a JSON object into map[string]any.
func decodeMap(t *testing.T, raw json.RawMessage) map[string]any {
	t.Helper()
	var m map[string]any
	if err := json.Unmarshal(raw, &m); err != nil {
		t.Fatalf("unmarshal result: %v\nraw: %s", err, string(raw))
	}
	return m
}

// TestAccountRegistryAndHostValidation verifies required fields, subject
// isolation, official Composio host enforcement, and WithCustomHosts.
// Spec 0002: R1, R2.
func TestAccountRegistryAndHostValidation(t *testing.T) {
	t.Parallel()

	reg := facebookmcp.NewAccountRegistry(nil)
	err := reg.Register("local", facebookmcp.Account{
		Alias:              "pagina",
		APIKey:             composio.NewSecret("key-123"),
		UserID:             "u1",
		ConnectedAccountID: "ca1",
		BaseURL:            "https://evil.example.com",
	})
	if err == nil || !strings.Contains(err.Error(), "WithCustomHosts") {
		t.Fatalf("expected custom host rejection, got: %v", err)
	}

	if err = reg.Register("local", facebookmcp.Account{
		Alias:              "official",
		APIKey:             composio.NewSecret("key-123"),
		UserID:             "u1",
		ConnectedAccountID: "ca1",
		ToolkitVersion:     "20261228_00",
		BaseURL:            "https://backend.composio.dev",
	}); err != nil {
		t.Fatalf("expected official host to succeed, got: %v", err)
	}

	accs, err := reg.ListAccounts(context.Background(), "local")
	if err != nil || len(accs) != 1 || accs[0] != "official" {
		t.Fatalf("unexpected ListAccounts: %v, err=%v", accs, err)
	}

	customReg := facebookmcp.NewAccountRegistry(facebookmcp.WithCustomHosts())
	err = customReg.Register("local", facebookmcp.Account{
		Alias:              "plain",
		APIKey:             composio.NewSecret("key-123"),
		UserID:             "u1",
		ConnectedAccountID: "ca1",
		BaseURL:            "http://remote.example.com",
	})
	if err == nil || !strings.Contains(err.Error(), "loopback") {
		t.Fatalf("expected loopback-only http error, got: %v", err)
	}

	if _, err = facebookmcp.NewServer(nil, nil); err == nil {
		t.Fatal("expected error from NewServer(nil, ...)")
	}
}

// TestConnectedAccountOwnershipVerification verifies server-side ownership
// checks reject missing user_id, mismatched user_id, and wrong toolkit slug.
// Spec 0002: R2.
func TestConnectedAccountOwnershipVerification(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name        string
		ownerUserID string
		toolkitSlug string
		wantCode    string
	}{
		{"empty_user_id", "", "facebook", "not_found"},
		{"wrong_user_id", "user_mallory", "facebook", "not_found"},
		{"wrong_toolkit", "user_alice", "gmail", "forbidden"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			srv := newFakeFacebookServer()
			defer srv.Close()
			srv.ownerUserID = tc.ownerUserID
			srv.toolkitSlug = tc.toolkitSlug

			h := newTestHarness(t, srv)
			errText := callError(t, h, "facebook_get_page_details", map[string]any{"page_id": "12345"})
			if !strings.Contains(errText, tc.wantCode) {
				t.Fatalf("expected %q, got: %s", tc.wantCode, errText)
			}
			if len(srv.slugs()) != 0 {
				t.Fatalf("expected 0 tool executions after ownership rejection, got %v", srv.slugs())
			}
		})
	}
}

// TestDefaultReadOnlyToolsAndUntrustedContent verifies the read-only default
// profile (12 tools), Untrusted markers, secret/Page-token masking, ID
// verification, pagination complete & omitted unknown total, empty lists [],
// and successful:false error handling.
// Spec 0002: R3, R4.
func TestDefaultReadOnlyToolsAndUntrustedContent(t *testing.T) {
	t.Parallel()
	srv := newFakeFacebookServer()
	defer srv.Close()
	h := newTestHarness(t, srv)

	// 1. Default profile is strictly read-only (12 tools, all ReadOnlyHint=true).
	tools, err := h.ListTools(context.Background())
	if err != nil {
		t.Fatalf("ListTools: %v", err)
	}
	if len(tools) != 12 {
		t.Fatalf("expected 12 default read-only tools, got %d", len(tools))
	}
	for _, tl := range tools {
		if tl.Annotations == nil || !tl.Annotations.ReadOnlyHint {
			t.Errorf("tool %q must have ReadOnlyHint=true", tl.Name)
		}
	}

	// 2. list_accounts: no secrets/IDs leaked; empty registry returns [].
	rawAccs := callJSON(t, h, "facebook_list_accounts", map[string]any{})
	if strings.Contains(string(rawAccs), "test-composio-key") || strings.Contains(string(rawAccs), "user_alice") || strings.Contains(string(rawAccs), "ca_alice_fb") {
		t.Fatalf("facebook_list_accounts leaked secret/ID: %s", string(rawAccs))
	}
	emptyReg := facebookmcp.NewAccountRegistry(facebookmcp.WithCustomHosts())
	emptySrv, err := facebookmcp.NewServer(emptyReg, nil, facebookmcp.WithCustomHosts())
	if err != nil {
		t.Fatalf("NewServer empty: %v", err)
	}
	emptyH, err := mcptest.NewHarness(context.Background(), emptySrv)
	if err != nil {
		t.Fatalf("NewHarness empty: %v", err)
	}
	t.Cleanup(func() { _ = emptyH.Close() })
	if strings.Contains(string(callJSON(t, emptyH, "facebook_list_accounts", map[string]any{})), `"accounts":null`) {
		t.Fatal("empty accounts must be []")
	}

	// 3. get_current_user.
	rawMe := callJSON(t, h, "facebook_get_current_user", map[string]any{"fields": "id,name,email"})
	if !strings.Contains(string(rawMe), "facebook_user_name") || strings.Contains(string(rawMe), "\u200B") {
		t.Fatalf("unexpected get_current_user output: %s", string(rawMe))
	}

	// 4. list_pages: Page access token never exposed; unknown total omitted; complete=true.
	rawPages := callJSON(t, h, "facebook_list_pages", map[string]any{"limit": 10})
	if strings.Contains(string(rawPages), "secretPageToken") || strings.Contains(string(rawPages), "access_token") {
		t.Fatalf("Page access token leaked in list_pages: %s", string(rawPages))
	}
	pagesOut := decodeMap(t, rawPages)
	if pagesOut["complete"] != true {
		t.Fatalf("expected complete=true, got %v", pagesOut["complete"])
	}
	if _, hasTotal := pagesOut["total"]; hasTotal {
		t.Fatalf("unknown total must be omitted, got %v", pagesOut["total"])
	}

	// 5. get_page_details: token masked/omitted, ID verified.
	rawPage := callJSON(t, h, "facebook_get_page_details", map[string]any{"page_id": "12345", "fields": "id,name,about"})
	if strings.Contains(string(rawPage), "neverExpose") || strings.Contains(string(rawPage), "secretInBio") {
		t.Fatalf("Page token leaked in get_page_details: %s", string(rawPage))
	}
	srv.setCustomResponse("FACEBOOK_GET_PAGE_DETAILS", `{"id":"99999","name":"Wrong"}`)
	if errText := callError(t, h, "facebook_get_page_details", map[string]any{"page_id": "12345"}); !strings.Contains(errText, "not_found") {
		t.Fatalf("expected not_found on swapped page_id, got: %s", errText)
	}
	srv.setCustomResponse("FACEBOOK_GET_PAGE_DETAILS", `{"id":"","name":"Empty"}`)
	if errText := callError(t, h, "facebook_get_page_details", map[string]any{"page_id": "12345"}); !strings.Contains(errText, "not_found") {
		t.Fatalf("expected not_found on empty page_id, got: %s", errText)
	}
	srv.setCustomResponse("FACEBOOK_GET_PAGE_DETAILS", "")

	// 6. list_page_posts & pagination complete=false when paging.next or total > count.
	rawPosts := callJSON(t, h, "facebook_list_page_posts", map[string]any{"page_id": "12345", "since": "2027-01-01", "until": "2027-01-02", "fields": "id,message", "limit": 5})
	if !strings.Contains(string(rawPosts), "facebook_post_message") || strings.Contains(string(rawPosts), "\u202E") {
		t.Fatalf("unexpected list_page_posts output: %s", string(rawPosts))
	}
	srv.setCustomResponse("FACEBOOK_GET_PAGE_POSTS", `{"data":[{"id":"1"}],"paging":{"cursors":{"after":"cur_2"},"next":"https://graph.facebook.com/next"},"summary":{"total_count":10}}`)
	postsOut := decodeMap(t, callJSON(t, h, "facebook_list_page_posts", map[string]any{"page_id": "12345"}))
	if postsOut["complete"] != false || postsOut["next_cursor"] != "cur_2" || postsOut["total"] != float64(10) {
		t.Fatalf("unexpected paginated list_page_posts: %v", postsOut)
	}
	srv.setCustomResponse("FACEBOOK_GET_PAGE_POSTS", "")

	// 7. get_post: secret masked, ID verified.
	rawPost := callJSON(t, h, "facebook_get_post", map[string]any{"post_id": "12345_1", "page_id": "12345", "fields": "id,message"})
	if strings.Contains(string(rawPost), "sk-proj-abcdefghijklmnopqrstuvwxyz123456") {
		t.Fatalf("secret leaked in get_post: %s", string(rawPost))
	}
	srv.setCustomResponse("FACEBOOK_GET_POST", `{"id":"12345_other","message":"Wrong"}`)
	if errText := callError(t, h, "facebook_get_post", map[string]any{"post_id": "12345_1"}); !strings.Contains(errText, "not_found") {
		t.Fatalf("expected not_found on swapped post_id, got: %s", errText)
	}
	srv.setCustomResponse("FACEBOOK_GET_POST", "")

	// 8. list_scheduled_posts.
	rawSched := callJSON(t, h, "facebook_list_scheduled_posts", map[string]any{"page_id": "12345", "fields": "id,message", "limit": 5})
	if !strings.Contains(string(rawSched), "12345_sched_1") {
		t.Fatalf("unexpected list_scheduled_posts: %s", string(rawSched))
	}

	// 9. list_comments.
	rawComments := callJSON(t, h, "facebook_list_comments", map[string]any{
		"object_id": "12345_1",
		"page_id":   "12345",
		"order":     "chronological",
		"filter":    "stream",
		"fields":    "id,message,from",
		"limit":     10,
	})
	if !strings.Contains(string(rawComments), "facebook_comment_message") || !strings.Contains(string(rawComments), "Bob Reader") {
		t.Fatalf("unexpected list_comments: %s", string(rawComments))
	}

	// 10. get_page_insights & get_post_insights.
	rawPageIns := callJSON(t, h, "facebook_get_page_insights", map[string]any{"page_id": "12345", "metrics": "page_impressions", "period": "day", "since": "2027-01-01", "until": "2027-01-02"})
	if !strings.Contains(string(rawPageIns), "page_impressions") {
		t.Fatalf("unexpected get_page_insights: %s", string(rawPageIns))
	}
	rawPostIns := callJSON(t, h, "facebook_get_post_insights", map[string]any{"post_id": "12345_1", "page_id": "12345", "metrics": "post_impressions", "period": "lifetime"})
	if !strings.Contains(string(rawPostIns), "post_impressions") {
		t.Fatalf("unexpected get_post_insights: %s", string(rawPostIns))
	}

	// 11. list_conversations & get_conversation_messages (secret masked, ID verified).
	rawConvs := callJSON(t, h, "facebook_list_conversations", map[string]any{"page_id": "12345", "fields": "id,snippet,participants", "limit": 10})
	if !strings.Contains(string(rawConvs), "Carol Customer") || !strings.Contains(string(rawConvs), "facebook_messenger_snippet") {
		t.Fatalf("unexpected list_conversations: %s", string(rawConvs))
	}
	rawMsgs := callJSON(t, h, "facebook_get_conversation_messages", map[string]any{"page_id": "12345", "conversation_id": "t_9001", "fields": "id,message,from", "limit": 10})
	if strings.Contains(string(rawMsgs), "userLeak") || !strings.Contains(string(rawMsgs), "facebook_messenger_message") {
		t.Fatalf("unexpected get_conversation_messages: %s", string(rawMsgs))
	}
	srv.setCustomResponse("FACEBOOK_GET_CONVERSATION_MESSAGES", `{"conversation_id":"t_wrong","data":[]}`)
	if errText := callError(t, h, "facebook_get_conversation_messages", map[string]any{"page_id": "12345", "conversation_id": "t_9001"}); !strings.Contains(errText, "not_found") {
		t.Fatalf("expected not_found on swapped conversation_id, got: %s", errText)
	}
	srv.setCustomResponse("FACEBOOK_GET_CONVERSATION_MESSAGES", "")

	// 12. successful:false with HTTP 200 is an error with secrets masked.
	srv.setFailNext("FACEBOOK_GET_POST", 200, `{"log_id":"l1","successful":false,"error":"invalid token EAAGm0PX4ZCpsBA1234567890errLeak","data":{"status":400,"code":"190"}}`)
	errText := callError(t, h, "facebook_get_post", map[string]any{"post_id": "12345_1"})
	if strings.Contains(errText, "errLeak") || !strings.Contains(errText, "upstream_rejected") {
		t.Fatalf("unexpected successful:false handling: %s", errText)
	}
}
