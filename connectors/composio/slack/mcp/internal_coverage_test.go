package slackmcp

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/promovaweb/go-sdk/connectors/composio"
	sdkmcp "github.com/promovaweb/go-sdk/runtime/mcp"
	"github.com/promovaweb/go-sdk/runtime/mcp/accounts"
	"github.com/promovaweb/go-sdk/runtime/mcp/auth"
	slack "github.com/promovaweb/go-sdk/connectors/composio/slack"
)

// TestAccountsAndOptionsEdgeCases verifies base URL validation, bound client
// construction errors, account listing, and nil-registry rejection.
func TestAccountsAndOptionsEdgeCases(t *testing.T) {
	t.Parallel()

	// validateComposioBaseURL branches.
	for _, tc := range []struct {
		name        string
		url         string
		allowCustom bool
		wantErr     bool
	}{
		{"empty", "", false, false},
		{"official", "https://backend.composio.dev", false, false},
		{"invalid_url", "://bad", false, true},
		{"no_host", "https://", false, true},
		{"credentials", "https://user:pass@backend.composio.dev", false, true},
		{"bad_scheme", "ftp://backend.composio.dev", false, true},
		{"custom_disallowed", "https://custom.example.com", false, true},
		{"http_official_disallowed", "http://backend.composio.dev", false, true},
		{"custom_https_allowed", "https://custom.example.com", true, false},
		{"custom_http_non_loopback", "http://custom.example.com", true, true},
		{"custom_http_loopback", "http://127.0.0.1:8080", true, false},
		{"custom_http_localhost", "http://localhost:8080", true, false},
		{"custom_http_ipv6_loopback", "http://[::1]:8080", true, false},
	} {
		err := validateComposioBaseURL(tc.url, tc.allowCustom)
		if (err != nil) != tc.wantErr {
			t.Errorf("%s: err=%v wantErr=%v", tc.name, err, tc.wantErr)
		}
	}

	// buildBoundClientWith branches.
	baseEntry := accounts.Entry[accountConfig]{
		Alias: "work",
		Config: accountConfig{
			APIKey:             composio.NewSecret("ak_1"),
			UserID:             "u_1",
			ConnectedAccountID: "ca_1",
			ToolkitVersion:     "20261211_01",
			BaseURL:            "https://backend.composio.dev",
			HTTPClient:         &http.Client{},
		},
	}
	if _, err := buildBoundClientWith(accounts.Entry[accountConfig]{}, composio.NewClient, slack.NewClient); err == nil {
		t.Fatal("expected missing APIKey error")
	}
	eNoUser := baseEntry
	eNoUser.Config.UserID = ""
	if _, err := buildBoundClientWith(eNoUser, composio.NewClient, slack.NewClient); err == nil {
		t.Fatal("expected missing UserID error")
	}
	eNoCA := baseEntry
	eNoCA.Config.ConnectedAccountID = ""
	if _, err := buildBoundClientWith(eNoCA, composio.NewClient, slack.NewClient); err == nil {
		t.Fatal("expected missing ConnectedAccountID error")
	}
	eBadURL := baseEntry
	eBadURL.Config.BaseURL = "https://evil.example.com"
	if _, err := buildBoundClientWith(eBadURL, composio.NewClient, slack.NewClient); err == nil {
		t.Fatal("expected disallowed BaseURL error")
	}
	if _, err := buildBoundClientWith(baseEntry, func(...composio.Option) (*composio.Client, error) {
		return nil, errors.New("composio boom")
	}, slack.NewClient); err == nil {
		t.Fatal("expected composio constructor error")
	}
	if _, err := buildBoundClientWith(baseEntry, composio.NewClient, func(*composio.Client, ...slack.Option) (*slack.Client, error) {
		return nil, errors.New("slack boom")
	}); err == nil {
		t.Fatal("expected slack constructor error")
	}
	if _, err := buildBoundClientWith(baseEntry, composio.NewClient, slack.NewClient); err != nil {
		t.Fatalf("expected valid bound client, got %v", err)
	}

	// NewAccountRegistry + ListAccounts + NewServer nil registry.
	reg := NewAccountRegistry(nil, WithCustomHosts())
	if err := reg.Register("local", Account{
		Alias:              "work",
		APIKey:             composio.NewSecret("ak_1"),
		UserID:             "u_1",
		ConnectedAccountID: "ca_1",
		BaseURL:            "http://127.0.0.1:9999",
	}); err != nil {
		t.Fatalf("Register: %v", err)
	}
	names, err := reg.ListAccounts(context.Background(), "local")
	if err != nil || len(names) != 1 || names[0] != "work" {
		t.Fatalf("ListAccounts: names=%v err=%v", names, err)
	}
	if _, err := NewServer(nil, nil); err == nil {
		t.Fatal("expected nil registry error")
	}
	_ = Module(reg, nil)
}

// TestSecurityHelpersAndErrorMapping verifies mention detection, error
// sanitization, read/write error mapping, and JSON/summary helpers.
func TestSecurityHelpersAndErrorMapping(t *testing.T) {
	t.Parallel()

	// detectBroadcastMentions dedup & variants (including punctuation prefix).
	mentions := detectBroadcastMentions("Hi (@channel), <!channel>, @here, @HERE, <!here|here>, @everyone, <!subteam^S123|@eng>")
	if len(mentions) < 4 {
		t.Fatalf("expected multiple broadcast mentions, got %v", mentions)
	}
	if got := detectBroadcastMentions("email@channel.com plain text"); len(got) != 0 {
		t.Fatalf("expected no broadcast mentions in email, got %v", got)
	}

	// sanitizeErrText branches.
	if sanitizeErrText("") != "" {
		t.Fatal("expected empty sanitize")
	}
	longErr := sanitizeErrText(strings.Repeat("a", maxErrorTextLen+50))
	if !strings.HasSuffix(longErr, "...") {
		t.Fatalf("expected truncated error, got len=%d", len(longErr))
	}

	// mapReadError branches.
	if mapReadError(nil) != nil {
		t.Fatal("expected nil")
	}
	te := sdkmcp.NewToolError("custom", "msg", "hint")
	if !errors.Is(mapReadError(te), te) {
		t.Fatal("expected passthrough ToolError")
	}
	for _, err := range []error{
		&slack.ProviderError{Code: "channel_not_found", Status: 200, Message: "missing"},
		&slack.ProviderError{Code: "missing_scope", Status: 200, Message: "scope"},
		&slack.ProviderError{Code: "ratelimited", Status: 429, Message: "slow"},
		&slack.ProviderError{Code: "other", Status: 429, Message: "slow"},
		&slack.ProviderError{Code: "server_err", Status: 503, Message: "down"},
		&slack.ProviderError{Code: "bad_req", Status: 400, Message: "bad"},
		&composio.ToolExecutionError{Message: "exec failed"},
		&composio.APIError{StatusCode: 401, Message: "unauth"},
		&composio.APIError{StatusCode: 403, Message: "forbid"},
		&composio.APIError{StatusCode: 404, Message: "nf"},
		&composio.APIError{StatusCode: 429, Message: "rl"},
		&composio.APIError{StatusCode: 502, Message: "gw"},
		&composio.APIError{StatusCode: 400, Code: "bad", Message: "bad"},
		errors.New("network dial error"),
	} {
		if mapReadError(err) == nil {
			t.Fatalf("expected mapped read error for %T", err)
		}
	}

	// mapWriteError branches.
	if mapWriteError(nil, "slack_list_channels") != nil {
		t.Fatal("expected nil")
	}
	if !errors.Is(mapWriteError(te, "slack_list_channels"), te) {
		t.Fatal("expected passthrough ToolError")
	}
	for _, err := range []error{
		slack.ErrBroadcastMentionNotAllowed,
		slack.ErrMessageResultUncertain,
		composio.ErrWriteResponseUnreadable,
		&slack.ProviderError{Code: "internal", Status: 500, Message: "err"},
		&slack.ProviderError{Code: "cant_update", Status: 400, Message: "err"},
		&composio.ToolExecutionError{Message: "exec fail"},
		&composio.APIError{StatusCode: 503, Message: "unavailable"},
		&composio.APIError{StatusCode: 400, Code: "bad", Message: "bad"},
		errors.New("connection reset"),
	} {
		if mapWriteError(err, "slack_get_conversation_history") == nil {
			t.Fatalf("expected mapped write error for %T", err)
		}
	}

	// decodeJSONObject, extractNextCursor, parseChannelSummary, parseUserSummary, formatUserDisplay, formatChannelAudience.
	if decodeJSONObject(nil) != nil {
		t.Fatal("expected nil on empty")
	}
	if decodeJSONObject(json.RawMessage(`"{\"a\":\"b\"}"`))["a"] == nil {
		t.Fatal("expected unquoted object decode")
	}
	if decodeJSONObject(json.RawMessage(`not-json`)) != nil {
		t.Fatal("expected nil on invalid json")
	}
	if extractNextCursor(nil) != "" {
		t.Fatal("expected empty cursor on nil")
	}
	if extractNextCursor(decodeJSONObject(json.RawMessage(`{"response_metadata":{"next_cursor":"c1"}}`))) != "c1" {
		t.Fatal("expected nested next_cursor")
	}
	if extractNextCursor(decodeJSONObject(json.RawMessage(`{"next_cursor":"c2"}`))) != "c2" {
		t.Fatal("expected top-level next_cursor")
	}
	if parseChannelSummary(nil).ID != "" {
		t.Fatal("expected empty channelSummary on nil")
	}
	chIM := parseChannelSummary(decodeJSONObject(json.RawMessage(`{"id":"D1","is_im":true}`)))
	if chIM.Visibility != "direct_message" || !strings.Contains(formatChannelAudience(chIM), "D1") {
		t.Fatalf("unexpected IM summary: %+v", chIM)
	}
	chMPIM := parseChannelSummary(decodeJSONObject(json.RawMessage(`{"id":"G1","is_mpim":true}`)))
	if chMPIM.Visibility != "group_dm" {
		t.Fatalf("unexpected MPIM summary: %+v", chMPIM)
	}
	if parseUserSummary(nil).ID != "" {
		t.Fatal("expected empty userSummary on nil")
	}
	uProfileOnly := parseUserSummary(decodeJSONObject(json.RawMessage(`{"id":"U9","profile":{"real_name":"Ana","display_name":"ana"}}`)))
	if uProfileOnly.RealName != "Ana" {
		t.Fatalf("unexpected profile real_name: %+v", uProfileOnly)
	}
	if !strings.Contains(formatUserDisplay(userSummary{ID: "U1", DisplayName: "disp"}), "disp") {
		t.Fatal("expected display_name fallback")
	}
	if !strings.Contains(formatUserDisplay(userSummary{ID: "U1", Name: "handle"}), "handle") {
		t.Fatal("expected name fallback")
	}
	if formatUserDisplay(userSummary{ID: "U1"}) != "U1" {
		t.Fatal("expected ID fallback")
	}

	// parseMessageItems edge cases.
	if len(parseMessageItems(nil, "C1")) != 0 {
		t.Fatal("expected empty slice")
	}
	parsed := parseMessageItems(json.RawMessage(`[123, {"ts":"1.0","text":"hi"}]`), "C1")
	if len(parsed) != 1 || parsed[0].Channel != "C1" {
		t.Fatalf("unexpected parsed messages: %+v", parsed)
	}

	// mustSchema panic branch.
	func() {
		defer func() {
			if recover() == nil {
				t.Fatal("expected panic from mustSchema on invalid value")
			}
		}()
		mustSchema(map[string]any{"bad": make(chan int)})
	}()
}

// TestDirectToolAndPreviewErrorBranches exercises parameter validation and
// upstream error paths across all Slack MCP tools and previews.
func TestDirectToolAndPreviewErrorBranches(t *testing.T) {
	t.Parallel()

	// Create a dynamic test server whose handler can be swapped per case.
	var handler http.HandlerFunc
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api/v3.1/connected_accounts" {
			if handler != nil && r.Header.Get("X-Fail-CA") != "" {
				handler(w, r)
				return
			}
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"items":[{"id":"ca_1","user_id":"u_1","toolkit":{"slug":"slack"}}]}`))
			return
		}
		if handler != nil {
			handler(w, r)
			return
		}
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer ts.Close()

	reg := NewAccountRegistry(WithCustomHosts())
	if err := reg.Register("local", Account{
		Alias:              "work",
		APIKey:             composio.NewSecret("ak_1"),
		UserID:             "u_1",
		ConnectedAccountID: "ca_1",
		BaseURL:            ts.URL,
	}); err != nil {
		t.Fatalf("Register: %v", err)
	}

	ctx := context.Background()
	makeCall := func(args map[string]any) sdkmcp.ToolCall {
		return sdkmcp.ToolCall{
			Identity:  auth.Identity{Subject: "local"},
			Arguments: args,
		}
	}

	// resolveAccount invalid type & resolveBoundedLimit branches.
	if _, err := resolveAccount(reg, makeCall(map[string]any{"account": 123})); err == nil {
		t.Fatal("expected account type error")
	}
	if _, err := resolveAccountAndVerify(ctx, reg, makeCall(map[string]any{"account": "missing"})); err == nil {
		t.Fatal("expected missing account error")
	}
	if _, err := resolveBoundedLimit(makeCall(map[string]any{"limit": "bad"})); err == nil {
		t.Fatal("expected limit type error")
	}
	if _, err := resolveBoundedLimit(makeCall(map[string]any{"limit": 0})); err == nil {
		t.Fatal("expected limit < 1 error")
	}
	if _, err := resolveBoundedLimit(makeCall(map[string]any{"limit": 999})); err == nil {
		t.Fatal("expected limit > max error")
	}

	// verifyConnectedAccountOwnership HTTP error.
	badReg := NewAccountRegistry(WithCustomHosts())
	_ = badReg.Register("local", Account{
		Alias:              "bad",
		APIKey:             composio.NewSecret("ak_1"),
		UserID:             "u_1",
		ConnectedAccountID: "ca_1",
		BaseURL:            "http://127.0.0.1:1",
	})
	if _, err := resolveAccountAndVerify(ctx, badReg, makeCall(map[string]any{})); err == nil {
		t.Fatal("expected ownership network error")
	}

	acc, _ := reg.Resolve("local", "work")

	// fetchChannelForPreview, fetchMessageForPreview, fetchUserForPreview error branches.
	handler = func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"successful":true,"data":"not-an-object"}`))
	}
	if _, err := fetchChannelForPreview(ctx, acc.Client.slack, "C1"); err == nil {
		t.Fatal("expected channel unrecognized payload error")
	}
	if _, err := fetchMessageForPreview(ctx, acc.Client.slack, "C1", "1.0", ""); err == nil {
		t.Fatal("expected message unrecognized payload error")
	}
	if _, err := fetchUserForPreview(ctx, acc.Client.slack, "U1"); err == nil {
		t.Fatal("expected user unrecognized payload error")
	}

	// Message not found / bad item in array / user ID mismatch.
	handler = func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"successful":true,"data":{"messages":[123,{"ts":"other"}],"user":{"id":"U_OTHER"}}}`))
	}
	if _, err := fetchMessageForPreview(ctx, acc.Client.slack, "C1", "1.0", ""); err == nil {
		t.Fatal("expected message not_found")
	}
	if _, err := fetchUserForPreview(ctx, acc.Client.slack, "U1"); err == nil {
		t.Fatal("expected user mismatch")
	}

	// Upstream 500 error for fetch helpers.
	handler = func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}
	if _, err := fetchChannelForPreview(ctx, acc.Client.slack, "C1"); err == nil {
		t.Fatal("expected channel read error")
	}
	if _, err := fetchMessageForPreview(ctx, acc.Client.slack, "C1", "1.0", ""); err == nil {
		t.Fatal("expected message read error")
	}
	if _, err := fetchUserForPreview(ctx, acc.Client.slack, "U1"); err == nil {
		t.Fatal("expected user read error")
	}

	// Cover R8 helpers edge cases (firstJSONBoolWithPresence non-bool, resolveDMParticipants
	// empty/error, resolveAuthorDisplay empty/error, formatAuthorOwnershipWarning error/empty,
	// and thread_ts invalid type on update_message/delete_message).
	if _, ok := firstJSONBoolWithPresence(map[string]json.RawMessage{"k": json.RawMessage(`"not-bool"`)}, "k"); ok {
		t.Fatal("expected non-bool to return false")
	}
	chEmptyDM := channelSummary{ID: "D1", Visibility: "direct_message"}
	resolveDMParticipants(ctx, acc.Client.slack, &chEmptyDM)
	chErrMPIM := channelSummary{ID: "G1", Visibility: "group_dm"}
	resolveDMParticipants(ctx, acc.Client.slack, &chErrMPIM)
	if got := resolveAuthorDisplay(ctx, acc.Client.slack, ""); got != "unknown" {
		t.Fatalf("expected unknown for empty userID, got %q", got)
	}
	if got := resolveAuthorDisplay(ctx, acc.Client.slack, "U_ERR"); !strings.Contains(got, "name unavailable") {
		t.Fatalf("expected name unavailable fallback, got %q", got)
	}
	if w := formatAuthorOwnershipWarning(ctx, acc.Client.slack, "U1", "U1"); !strings.Contains(w, "Could not verify") {
		t.Fatalf("expected ownership warning on WhoAmI error, got %q", w)
	}
	handler = func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"successful":true,"data":{"members":[]}}`))
	}
	chEmptyMPIM := channelSummary{ID: "G2", Visibility: "group_dm"}
	resolveDMParticipants(ctx, acc.Client.slack, &chEmptyMPIM)
	if set := fetchChannelMemberSet(ctx, acc.Client.slack, "G2"); set != nil {
		t.Fatalf("expected nil memberSet for empty members, got %v", set)
	}
	handler = func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"successful":true,"data":"not-an-object"}`))
	}
	if set := fetchChannelMemberSet(ctx, acc.Client.slack, "G2"); set != nil {
		t.Fatalf("expected nil memberSet for non-object data, got %v", set)
	}
	handler = func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"successful":true,"data":{"members":[]}}`))
	}
	if w := formatAuthorOwnershipWarning(ctx, acc.Client.slack, "U1", "U1"); !strings.Contains(w, "Could not verify") {
		t.Fatalf("expected ownership warning on empty user_id, got %q", w)
	}
	_, _ = newUpdateMessageTool(reg).Preview(ctx, sdkmcp.ToolCall{
		Identity:  auth.Identity{Subject: "local"},
		Arguments: map[string]any{"account": "work", "channel": "C1", "ts": "1.0", "thread_ts": 123, "markdown_text": "x"},
	})
	_, _ = newDeleteMessageTool(reg).Preview(ctx, sdkmcp.ToolCall{
		Identity:  auth.Identity{Subject: "local"},
		Arguments: map[string]any{"account": "work", "channel": "C1", "ts": "1.0", "thread_ts": 123},
	})
	// Restore HTTP 500 handler for the direct tool error-branch tests below.
	handler = func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}

	// Direct tool handler error branches (invalid args & upstream errors).
	allTools := make(map[string]sdkmcp.Tool)
	for _, tl := range defaultReadTools(reg) {
		allTools[tl.Name] = tl
	}
	for _, tl := range writeTools(reg) {
		allTools[tl.Name] = tl
	}
	for _, tl := range sendTools(reg) {
		allTools[tl.Name] = tl
	}
	for _, tl := range deleteTools(reg) {
		allTools[tl.Name] = tl
	}
	for _, tl := range inviteTools(reg) {
		allTools[tl.Name] = tl
	}

	// Bad account on every tool's Handler and Preview.
	for name, tl := range allTools {
		if name == "list_accounts" {
			continue
		}
		if _, err := tl.Handler(ctx, makeCall(map[string]any{"account": "nope"})); err == nil {
			t.Errorf("%s handler: expected account error", name)
		}
		if tl.Preview != nil {
			if _, err := tl.Preview(ctx, makeCall(map[string]any{"account": "nope"})); err == nil {
				t.Errorf("%s preview: expected account error", name)
			}
		}
	}

	// Read tool specific parameter errors and upstream errors.
	_, _ = allTools["get_workspace_user"].Handler(ctx, makeCall(map[string]any{}))
	for _, args := range []map[string]any{
		{"limit": 999},
		{"types": 123},
		{"cursor": 123},
		{"exclude_archived": "bad"},
		{},
	} {
		_, _ = allTools["list_channels"].Handler(ctx, makeCall(args))
	}
	_, _ = allTools["get_channel_info"].Handler(ctx, makeCall(map[string]any{}))
	for _, args := range []map[string]any{
		{},
		{"channel": "C1", "limit": 999},
		{"channel": "C1", "cursor": 123},
		{"channel": "C1"},
	} {
		_, _ = allTools["get_unread_messages"].Handler(ctx, makeCall(args))
	}
	for _, args := range []map[string]any{
		{},
		{"user_id": "U1", "limit": 999},
		{"user_id": "U1"},
	} {
		_, _ = allTools["get_unread_from_user"].Handler(ctx, makeCall(args))
	}
	for _, args := range []map[string]any{
		{},
		{"query": "x", "limit": 999},
		{"query": "x", "sort": 123},
		{"query": "x", "sort_dir": 123},
		{"query": "x", "page": "bad"},
		{"query": "x", "page": 0},
		{"query": "x"},
	} {
		_, _ = allTools["search_messages"].Handler(ctx, makeCall(args))
	}
	for _, args := range []map[string]any{
		{},
		{"channel": "C1", "limit": 999},
		{"channel": "C1", "oldest": 123},
		{"channel": "C1", "latest": 123},
		{"channel": "C1", "cursor": 123},
		{"channel": "C1"},
	} {
		_, _ = allTools["get_conversation_history"].Handler(ctx, makeCall(args))
	}
	for _, args := range []map[string]any{
		{},
		{"channel": "C1"},
		{"channel": "C1", "ts": "1.0", "limit": 999},
		{"channel": "C1", "ts": "1.0", "cursor": 123},
		{"channel": "C1", "ts": "1.0"},
	} {
		_, _ = allTools["get_thread_replies"].Handler(ctx, makeCall(args))
	}
	for _, args := range []map[string]any{
		{"limit": 999},
		{"cursor": 123},
		{},
	} {
		_, _ = allTools["list_users"].Handler(ctx, makeCall(args))
	}

	// Cover fallback branches in list_channels (missing ID), search_messages (top-level matches), list_users (users key + missing ID).
	handler = func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch {
		case strings.HasSuffix(r.URL.Path, "SLACK_LIST_ALL_CHANNELS"):
			_, _ = w.Write([]byte(`{"successful":true,"data":{"channels":[{"name":"no-id"}]}}`))
		case strings.HasSuffix(r.URL.Path, "SLACK_SEARCH_MESSAGES"):
			_, _ = w.Write([]byte(`{"successful":true,"data":{"matches":[{"ts":"1.0","text":"hi"}]}}`))
		case strings.HasSuffix(r.URL.Path, "SLACK_LIST_ALL_USERS"):
			_, _ = w.Write([]byte(`{"successful":true,"data":{"users":[{"name":"no-id"},{"id":"U1","name":"a"}]}}`))
		default:
			w.WriteHeader(http.StatusInternalServerError)
		}
	}
	_, _ = allTools["list_channels"].Handler(ctx, makeCall(map[string]any{}))
	_, _ = allTools["search_messages"].Handler(ctx, makeCall(map[string]any{"query": "hi"}))
	_, _ = allTools["list_users"].Handler(ctx, makeCall(map[string]any{}))

	// Write/Send/Delete/Invite Preview & Handler validation and upstream error branches.
	handler = func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}
	for _, name := range []string{"add_reaction", "remove_reaction"} {
		tl := allTools[name]
		for _, args := range []map[string]any{
			{},
			{"channel": "C1"},
			{"channel": "C1", "timestamp": "1.0"},
			{"channel": "C1", "timestamp": "1.0", "name": ":::"},
			{"channel": "C1", "timestamp": "1.0", "name": "thumbsup"},
		} {
			_, _ = tl.Preview(ctx, makeCall(args))
			_, _ = tl.Handler(ctx, makeCall(args))
		}
	}
	for _, args := range []map[string]any{
		{},
		{"channel": "C1"},
		{"channel": "C1", "ts": "1.0"},
		{"channel": "C1", "ts": "1.0", "markdown_text": "hi", "allow_broadcast_mentions": "bad"},
		{"channel": "C1", "ts": "1.0", "markdown_text": "hi @here"},
		{"channel": "C1", "ts": "1.0", "markdown_text": "hi @here", "allow_broadcast_mentions": true},
	} {
		_, _ = allTools["update_message"].Preview(ctx, makeCall(args))
		_, _ = allTools["update_message"].Handler(ctx, makeCall(args))
	}
	for _, args := range []map[string]any{
		{},
		{"channel": "C1"},
		{"channel": "C1", "markdown": "hi", "allow_broadcast_mentions": "bad"},
		{"channel": "C1", "markdown": "hi", "unfurl_links": "bad"},
		{"channel": "C1", "markdown": "hi", "unfurl_media": "bad"},
		{"channel": "C1", "markdown": "hi @channel"},
		{"channel": "C1", "markdown": "hi"},
	} {
		_, _ = allTools["send_message"].Preview(ctx, makeCall(args))
		_, _ = allTools["send_message"].Handler(ctx, makeCall(args))
	}
	for _, args := range []map[string]any{
		{},
		{"channel": "C1"},
		{"channel": "C1", "thread_ts": "1.0"},
		{"channel": "C1", "thread_ts": "1.0", "markdown": "hi", "broadcast_to_channel": "bad"},
		{"channel": "C1", "thread_ts": "1.0", "markdown": "hi", "allow_broadcast_mentions": "bad"},
		{"channel": "C1", "thread_ts": "1.0", "markdown": "hi", "unfurl_links": "bad"},
		{"channel": "C1", "thread_ts": "1.0", "markdown": "hi", "unfurl_media": "bad"},
		{"channel": "C1", "thread_ts": "1.0", "markdown": "hi @here"},
		{"channel": "C1", "thread_ts": "1.0", "markdown": "hi"},
	} {
		_, _ = allTools["reply_thread"].Preview(ctx, makeCall(args))
		_, _ = allTools["reply_thread"].Handler(ctx, makeCall(args))
	}
	for _, args := range []map[string]any{
		{},
		{"channel": "C1"},
		{"channel": "C1", "ts": "1.0"},
	} {
		_, _ = allTools["delete_message"].Preview(ctx, makeCall(args))
		_, _ = allTools["delete_message"].Handler(ctx, makeCall(args))
	}

	// parseInviteUserIDs edge cases (bad type, empty, blank element, duplicates, > max).
	many := make([]any, maxInviteUsers+1)
	for i := range many {
		many[i] = "U" + string(rune('A'+(i%26))) + string(rune('0'+(i/26)))
	}
	if got, err := parseInviteUserIDs(makeCall(map[string]any{"users": []string{"U1", "U1"}})); err != nil || len(got) != 1 {
		t.Fatalf("expected deduplicated users, got=%v err=%v", got, err)
	}
	if _, err := parseInviteUserIDs(makeCall(map[string]any{"users": many})); err == nil {
		t.Fatal("expected maxInviteUsers error")
	}
	if _, err := parseInviteUserIDs(makeCall(map[string]any{"users": []string{"  "}})); err == nil {
		t.Fatal("expected blank user ID error")
	}
	for _, args := range []map[string]any{
		{},
		{"channel": "C1", "users": "not-array"},
		{"channel": "C1", "users": []any{}},
		{"channel": "C1", "users": []any{"  "}},
		{"channel": "C1", "users": many},
		{"channel": "C1", "users": []any{"U1", "U1"}, "force": "bad"},
		{"channel": "C1", "users": []any{"U1", "U1"}},
	} {
		_, _ = allTools["invite_users"].Preview(ctx, makeCall(args))
		_, _ = allTools["invite_users"].Handler(ctx, makeCall(args))
	}

	// Channel succeeds, but secondary lookup (message or user) fails in previews.
	handler = func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if strings.HasSuffix(r.URL.Path, "SLACK_RETRIEVE_CONVERSATION_INFORMATION") {
			_, _ = w.Write([]byte(`{"successful":true,"data":{"channel":{"id":"C1","name":"geral","num_members":5}}}`))
			return
		}
		w.WriteHeader(http.StatusInternalServerError)
	}
	_, _ = allTools["update_message"].Preview(ctx, makeCall(map[string]any{"channel": "C1", "ts": "1.0", "markdown_text": "hi"}))
	_, _ = allTools["delete_message"].Preview(ctx, makeCall(map[string]any{"channel": "C1", "ts": "1.0"}))
	_, _ = allTools["invite_users"].Preview(ctx, makeCall(map[string]any{"channel": "C1", "users": []any{"U1"}}))
	// reply_thread preview with failing parent fetch MUST refuse (R9).
	if _, err := allTools["reply_thread"].Preview(ctx, makeCall(map[string]any{
		"channel":                  "C1",
		"thread_ts":                "1.0",
		"markdown":                 "Aviso @here",
		"allow_broadcast_mentions": true,
	})); err == nil {
		t.Fatal("expected reply_thread preview to refuse when parent message cannot be read")
	}

	// update_message preview with valid channel+message and broadcast mention warning.
	handler = func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if strings.HasSuffix(r.URL.Path, "SLACK_RETRIEVE_CONVERSATION_INFORMATION") {
			_, _ = w.Write([]byte(`{"successful":true,"data":{"channel":{"id":"C1","name":"geral","num_members":5}}}`))
			return
		}
		_, _ = w.Write([]byte(`{"successful":true,"data":{"messages":[{"ts":"1.0","user":"U1","text":"old"}]}}`))
	}
	prev, err := allTools["update_message"].Preview(ctx, makeCall(map[string]any{
		"channel":                  "C1",
		"ts":                       "1.0",
		"markdown_text":            "new @here",
		"allow_broadcast_mentions": true,
	}))
	if err != nil || !strings.Contains(prev.Summary, "WARNING: Updated message contains broadcast mentions") {
		t.Fatalf("expected broadcast warning in update_message preview, err=%v summary=%q", err, prev.Summary)
	}
	prev, err = allTools["reply_thread"].Preview(ctx, makeCall(map[string]any{
		"channel":                  "C1",
		"thread_ts":                "1.0",
		"markdown":                 "Aviso <!subteam^S01ENG|@eng>",
		"allow_broadcast_mentions": true,
	}))
	if err != nil || !strings.Contains(prev.Summary, "WARNING: Reply contains broadcast mentions") {
		t.Fatalf("expected broadcast warning in reply_thread preview, err=%v summary=%q", err, prev.Summary)
	}
}
