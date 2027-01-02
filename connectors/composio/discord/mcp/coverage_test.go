package discordmcp

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/promovaweb/go-sdk/connectors/composio"
	discord "github.com/promovaweb/go-sdk/connectors/composio/discord"
	sdkmcp "github.com/promovaweb/go-sdk/runtime/mcp"
	"github.com/promovaweb/go-sdk/runtime/mcp/accounts"
	"github.com/promovaweb/go-sdk/runtime/mcp/auth"
)

// makeCall builds a ToolCall for unit testing internal tool handlers.
func makeCall(args map[string]any) sdkmcp.ToolCall {
	return sdkmcp.ToolCall{
		Identity:  auth.Identity{Subject: "local"},
		Account:   "comunidade",
		Arguments: args,
	}
}

// TestInternalHelpersAndCoverage exercises internal validation, URL checks,
// ownership errors, decode branches, and handler error paths to reach 100% coverage.
func TestInternalHelpersAndCoverage(t *testing.T) {
	t.Parallel()

	// validateComposioBaseURL branches.
	for _, tc := range []struct {
		url    string
		custom bool
		ok     bool
	}{
		{"", false, true},
		{"https://backend.composio.dev", false, true},
		{"http://backend.composio.dev", false, false},
		{"https://evil.example.com", false, false},
		{"https://custom.example.com", true, true},
		{"http://127.0.0.1:8080", true, true},
		{"http://localhost:8080", true, true},
		{"http://custom.example.com", true, false},
		{"://bad", true, false},
		{"ftp://backend.composio.dev", true, false},
		{"https://u:p@backend.composio.dev", true, false},
		{"https://", true, false},
	} {
		err := validateComposioBaseURL(tc.url, tc.custom)
		if tc.ok && err != nil {
			t.Fatalf("validateComposioBaseURL(%q, %v) unexpected err: %v", tc.url, tc.custom, err)
		}
		if !tc.ok && err == nil {
			t.Fatalf("validateComposioBaseURL(%q, %v) expected error", tc.url, tc.custom)
		}
	}

	// buildBoundClientWith branches.
	validEntry := accounts.Entry[accountConfig]{
		Alias: "ok",
		Config: accountConfig{
			APIKey:             composio.NewSecret("ak_test"),
			UserID:             "u_1",
			ConnectedAccountID: "ca_1",
			HTTPClient:         &http.Client{Timeout: 5 * time.Second},
			ToolkitVersion:     "20261116_00",
		},
	}
	if _, err := buildBoundClientWith(validEntry, func(...composio.Option) (*composio.Client, error) {
		return nil, errors.New("composio fail")
	}, discord.NewBotClient); err == nil {
		t.Fatal("expected composio constructor error")
	}
	if _, err := buildBoundClientWith(validEntry, composio.NewClient, func(*composio.Client, ...discord.BotOption) (*discord.BotClient, error) {
		return nil, errors.New("bot fail")
	}); err == nil {
		t.Fatal("expected bot constructor error")
	}
	if _, err := buildBoundClientWith(validEntry, composio.NewClient, discord.NewBotClient); err != nil {
		t.Fatalf("expected validEntry to succeed: %v", err)
	}

	// Register validation branches.
	reg := NewAccountRegistry()
	for _, acc := range []Account{
		{Alias: "a"},
		{Alias: "a", APIKey: composio.NewSecret("ak")},
		{Alias: "a", APIKey: composio.NewSecret("ak"), UserID: "u"},
		{Alias: "a", APIKey: composio.NewSecret("ak"), UserID: "u", ConnectedAccountID: "ca", BaseURL: "https://evil.example.com"},
	} {
		if err := reg.Register("local", acc); err == nil {
			t.Fatalf("expected Register error for %+v", acc)
		}
	}
	if err := reg.Register("local", Account{
		Alias:              "ok",
		APIKey:             composio.NewSecret("ak_valid"),
		UserID:             "u",
		ConnectedAccountID: "ca",
	}); err != nil {
		t.Fatalf("Register valid: %v", err)
	}
	if aliases, err := reg.ListAccounts(context.Background(), "local"); err != nil || len(aliases) != 1 {
		t.Fatalf("ListAccounts: %v %v", aliases, err)
	}
	if _, err := NewServer(nil, nil); err == nil {
		t.Fatal("expected error for nil registry")
	}
	_ = Module(reg, nil, WithCustomHosts())
	_ = summarizeMember(rawMember{User: rawAuthor{ID: "1", Username: "u"}})

	// formatAccountDisplay, sanitizeIdentifier, mustSchema.
	if got := formatAccountDisplay(resolvedAccount{Alias: "a"}); got != "a" {
		t.Fatalf("formatAccountDisplay blank label: %q", got)
	}
	if got := formatAccountDisplay(resolvedAccount{Alias: "a", Label: "Bot"}); got != `a ("Bot")` {
		t.Fatalf("formatAccountDisplay with label: %q", got)
	}
	if got := sanitizeIdentifier("a\nb\rc"); got != "abc" {
		t.Fatalf("sanitizeIdentifier: %q", got)
	}
	func() {
		defer func() {
			if r := recover(); r == nil {
				t.Fatal("expected mustSchema panic")
			}
		}()
		mustSchema(map[string]any{"bad": func() {}})
	}()

	// validateSnowflake & validateOptionalSnowflake & resolveLimit.
	for _, bad := range []string{"", "abc", "123456789012345678901234567890123"} {
		if _, err := validateSnowflake(bad, "id"); err == nil {
			t.Fatalf("expected validateSnowflake(%q) error", bad)
		}
	}
	if s, err := validateOptionalSnowflake("", "after"); err != nil || s != "" {
		t.Fatalf("expected empty optional snowflake: %q %v", s, err)
	}
	if _, err := resolveLimit(makeCall(map[string]any{"limit": "bad"})); err == nil {
		t.Fatal("expected resolveLimit type error")
	}
	if _, err := resolveLimit(makeCall(map[string]any{"limit": 0})); err == nil {
		t.Fatal("expected resolveLimit bounds error")
	}

	// extractUpstreamError & mapReadError.
	if st, det := extractUpstreamError(&discord.ProviderError{Status: 403, Message: "forbidden"}); st != 403 || len(det) != 1 {
		t.Fatalf("ProviderError extract: %d %v", st, det)
	}
	if st, det := extractUpstreamError(&composio.ToolExecutionError{Message: "exec err"}); st != 422 || len(det) != 1 {
		t.Fatalf("ToolExecutionError extract: %d %v", st, det)
	}
	if st, det := extractUpstreamError(&composio.APIError{StatusCode: 503, Message: "down"}); st != 503 || len(det) != 1 {
		t.Fatalf("APIError extract: %d %v", st, det)
	}
	_ = mapReadError(&composio.APIError{StatusCode: 404, Message: "missing"})
	_ = mapReadError(&composio.APIError{StatusCode: 500, Message: "boom"})
	_ = mapReadError(errors.New("eof"))

	// decodePayload & decodeSlice branches.
	if _, err := decodePayload(discord.ToolResult{}); err == nil {
		t.Fatal("expected decodePayload error on empty result")
	}
	if raw, err := decodePayload(discord.ToolResult{Data: json.RawMessage(`{"response_data":{"id":"1"}}`)}); err != nil || !strings.Contains(string(raw), `"1"`) {
		t.Fatalf("decodePayload unwrap response_data: %s %v", raw, err)
	}
	if _, err := decodeSlice[rawChannel](discord.ToolResult{}); err == nil {
		t.Fatal("expected decodeSlice error on empty")
	}
	if _, err := decodeSlice[rawChannel](discord.ToolResult{Data: json.RawMessage(`["bad"]`)}); err == nil {
		t.Fatal("expected decodeSlice array item error")
	}
	if _, err := decodeSlice[rawChannel](discord.ToolResult{Data: json.RawMessage(`"not-obj"`)}); err == nil {
		t.Fatal("expected decodeSlice non-object error")
	}
	if items, err := decodeSlice[rawChannel](discord.ToolResult{Data: json.RawMessage(`{"items":null}`)}, "items"); err != nil || len(items) != 0 {
		t.Fatalf("decodeSlice null items: %v %v", items, err)
	}
	if _, err := decodeSlice[rawChannel](discord.ToolResult{Data: json.RawMessage(`{"items":"bad"}`)}, "items"); err == nil {
		t.Fatal("expected decodeSlice bad items error")
	}
	if items, err := decodeSlice[rawChannel](discord.ToolResult{Data: json.RawMessage(`{}`)}, "items"); err != nil || len(items) != 0 {
		t.Fatalf("decodeSlice missing key: %v %v", items, err)
	}

	// Handler error paths using a mode-switching httptest server.
	var mode atomic.Int32
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		m := mode.Load()
		if r.URL.Path == "/api/v3.1/connected_accounts" {
			switch m {
			case 1:
				w.WriteHeader(http.StatusInternalServerError)
				_, _ = w.Write([]byte(`{"message":"ca error"}`))
				return
			case 2:
				_, _ = w.Write([]byte(`{"items":[{"id":"ca_1","user_id":"u_1","status":"ACTIVE","toolkit":{"slug":"gmail"}}]}`))
				return
			default:
				_, _ = w.Write([]byte(`{"items":[{"id":"ca_1","user_id":"u_1","status":"ACTIVE","toolkit":{"slug":"discordbot"}}]}`))
				return
			}
		}
		switch m {
		case 10:
			w.WriteHeader(http.StatusInternalServerError)
			_, _ = w.Write([]byte(`{"message":"tool 500"}`))
		case 11:
			_, _ = w.Write([]byte(`{"successful":true,"data":"not-an-object"}`))
		case 12:
			_, _ = w.Write([]byte(`{"successful":true,"data":{"id":"3001","channel_id":"9999"}}`))
		case 13:
			_, _ = w.Write([]byte(`{"successful":true,"data":{}}`))
		default:
			_, _ = w.Write([]byte(`{"successful":true}`))
		}
	}))
	defer ts.Close()

	reg2 := NewAccountRegistry(WithCustomHosts())
	_ = reg2.Register("local", Account{
		Alias:              "comunidade",
		APIKey:             composio.NewSecret("ak_test"),
		UserID:             "u_1",
		ConnectedAccountID: "ca_1",
		BaseURL:            ts.URL,
	})
	ctx := context.Background()

	// Ownership error branches.
	bc, _ := reg2.Resolve("local", "comunidade")
	mode.Store(1)
	if err := verifyConnectedAccountOwnership(ctx, bc.Client); err == nil {
		t.Fatal("expected ownership 500 error")
	}
	mode.Store(2)
	if err := verifyConnectedAccountOwnership(ctx, bc.Client); err == nil {
		t.Fatal("expected wrong toolkit error")
	}
	mode.Store(0)

	// getConnectedGuildTool error paths.
	tConn := getConnectedGuildTool(reg2)
	_, _ = tConn.Handler(ctx, sdkmcp.ToolCall{Identity: auth.Identity{Subject: "local"}, Account: "nope"})
	for _, m := range []int32{10, 0, 11, 13} {
		mode.Store(m)
		_, _ = tConn.Handler(ctx, makeCall(map[string]any{}))
	}

	// getGuildTool error paths.
	tGuild := getGuildTool(reg2)
	_, _ = tGuild.Handler(ctx, sdkmcp.ToolCall{Identity: auth.Identity{Subject: "local"}, Account: "nope"})
	for _, args := range []map[string]any{
		{},
		{"guild_id": "bad"},
		{"guild_id": "1001", "with_counts": "bad"},
	} {
		_, _ = tGuild.Handler(ctx, makeCall(args))
	}
	for _, m := range []int32{10, 0, 11} {
		mode.Store(m)
		_, _ = tGuild.Handler(ctx, makeCall(map[string]any{"guild_id": "1001"}))
	}

	// listChannelsTool error paths.
	tChans := listChannelsTool(reg2)
	_, _ = tChans.Handler(ctx, sdkmcp.ToolCall{Identity: auth.Identity{Subject: "local"}, Account: "nope"})
	_, _ = tChans.Handler(ctx, makeCall(map[string]any{}))
	_, _ = tChans.Handler(ctx, makeCall(map[string]any{"guild_id": "bad"}))
	for _, m := range []int32{10, 11} {
		mode.Store(m)
		_, _ = tChans.Handler(ctx, makeCall(map[string]any{"guild_id": "1001"}))
	}

	// getChannelTool error paths.
	tChan := getChannelTool(reg2)
	_, _ = tChan.Handler(ctx, sdkmcp.ToolCall{Identity: auth.Identity{Subject: "local"}, Account: "nope"})
	_, _ = tChan.Handler(ctx, makeCall(map[string]any{}))
	_, _ = tChan.Handler(ctx, makeCall(map[string]any{"channel_id": "bad"}))
	for _, m := range []int32{10, 0, 11} {
		mode.Store(m)
		_, _ = tChan.Handler(ctx, makeCall(map[string]any{"channel_id": "2001"}))
	}

	// listMessagesTool error paths.
	tMsgs := listMessagesTool(reg2)
	_, _ = tMsgs.Handler(ctx, sdkmcp.ToolCall{Identity: auth.Identity{Subject: "local"}, Account: "nope"})
	for _, args := range []map[string]any{
		{},
		{"channel_id": "bad"},
		{"channel_id": "2001", "limit": "bad"},
		{"channel_id": "2001", "before": 123},
		{"channel_id": "2001", "before": "bad"},
		{"channel_id": "2001", "after": 123},
		{"channel_id": "2001", "after": "bad"},
		{"channel_id": "2001", "around": 123},
		{"channel_id": "2001", "around": "bad"},
		{"channel_id": "2001", "before": "100", "after": "200"},
	} {
		_, _ = tMsgs.Handler(ctx, makeCall(args))
	}
	for _, m := range []int32{10, 11} {
		mode.Store(m)
		_, _ = tMsgs.Handler(ctx, makeCall(map[string]any{"channel_id": "2001"}))
	}

	// getMessageTool error paths.
	tMsg := getMessageTool(reg2)
	_, _ = tMsg.Handler(ctx, sdkmcp.ToolCall{Identity: auth.Identity{Subject: "local"}, Account: "nope"})
	for _, args := range []map[string]any{
		{},
		{"channel_id": "bad"},
		{"channel_id": "2001"},
		{"channel_id": "2001", "message_id": "bad"},
	} {
		_, _ = tMsg.Handler(ctx, makeCall(args))
	}
	for _, m := range []int32{10, 0, 11, 12} {
		mode.Store(m)
		_, _ = tMsg.Handler(ctx, makeCall(map[string]any{"channel_id": "2001", "message_id": "3001"}))
	}

	// listActiveThreadsTool error paths.
	tTh := listActiveThreadsTool(reg2)
	_, _ = tTh.Handler(ctx, sdkmcp.ToolCall{Identity: auth.Identity{Subject: "local"}, Account: "nope"})
	_, _ = tTh.Handler(ctx, makeCall(map[string]any{}))
	_, _ = tTh.Handler(ctx, makeCall(map[string]any{"guild_id": "bad"}))
	for _, m := range []int32{10, 11} {
		mode.Store(m)
		_, _ = tTh.Handler(ctx, makeCall(map[string]any{"guild_id": "1001"}))
	}

	// listMembersTool error paths.
	tMem := listMembersTool(reg2)
	_, _ = tMem.Handler(ctx, sdkmcp.ToolCall{Identity: auth.Identity{Subject: "local"}, Account: "nope"})
	for _, args := range []map[string]any{
		{},
		{"guild_id": "bad"},
		{"guild_id": "1001", "limit": "bad"},
		{"guild_id": "1001", "after": 123},
		{"guild_id": "1001", "after": "bad"},
	} {
		_, _ = tMem.Handler(ctx, makeCall(args))
	}
	for _, m := range []int32{10, 11} {
		mode.Store(m)
		_, _ = tMem.Handler(ctx, makeCall(map[string]any{"guild_id": "1001"}))
	}

	// listRolesTool error paths.
	tRoles := listRolesTool(reg2)
	_, _ = tRoles.Handler(ctx, sdkmcp.ToolCall{Identity: auth.Identity{Subject: "local"}, Account: "nope"})
	_, _ = tRoles.Handler(ctx, makeCall(map[string]any{}))
	_, _ = tRoles.Handler(ctx, makeCall(map[string]any{"guild_id": "bad"}))
	for _, m := range []int32{10, 11} {
		mode.Store(m)
		_, _ = tRoles.Handler(ctx, makeCall(map[string]any{"guild_id": "1001"}))
	}

	// Write/delete helpers and error paths.
	_ = mapWriteError(&composio.APIError{StatusCode: 400, Message: "bad"}, "discord_list_messages")
	_ = mapWriteError(errors.New("timeout"), "discord_list_messages")
	_ = formatAuthorDisplay(rawAuthor{ID: "1", Username: "bob"})
	_ = formatAuthorDisplay(rawAuthor{ID: "1"})
	if _, err := validateMessageContent("   "); err == nil {
		t.Fatal("expected error for blank content")
	}
	if _, err := validateMessageContent(strings.Repeat("a", maxMessageContentRunes+1)); err == nil {
		t.Fatal("expected error for >2000 rune content")
	}

	// Mode-switching server for write/delete tools (GET succeeds, write fails/malformed/missing ID).
	var wMode atomic.Int32
	tsW := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.URL.Path == "/api/v3.1/connected_accounts" {
			_, _ = w.Write([]byte(`{"items":[{"id":"ca_1","user_id":"u_1","status":"ACTIVE","toolkit":{"slug":"discordbot"}}]}`))
			return
		}
		slug := strings.TrimPrefix(r.URL.Path, "/api/v3.1/tools/execute/")
		wm := wMode.Load()
		if slug == "DISCORDBOT_GET_CHANNEL" {
			if wm == 1 {
				w.WriteHeader(http.StatusInternalServerError)
				_, _ = w.Write([]byte(`{"message":"get channel 500"}`))
				return
			}
			if wm == 2 {
				_, _ = w.Write([]byte(`{"successful":true,"data":"bad"}`))
				return
			}
			if wm == 3 {
				_, _ = w.Write([]byte(`{"successful":true,"data":{"id":"9999","name":"wrong"}}`))
				return
			}
			if wm == 4 {
				_, _ = w.Write([]byte(`{"successful":true}`))
				return
			}
			_, _ = w.Write([]byte(`{"successful":true,"data":{"id":"2001","guild_id":"1001","name":"geral"}}`))
			return
		}
		if slug == "DISCORDBOT_GET_MESSAGE" {
			if wm == 5 {
				w.WriteHeader(http.StatusInternalServerError)
				_, _ = w.Write([]byte(`{"message":"get msg 500"}`))
				return
			}
			if wm == 6 {
				_, _ = w.Write([]byte(`{"successful":true,"data":"bad"}`))
				return
			}
			if wm == 7 {
				_, _ = w.Write([]byte(`{"successful":true,"data":{"id":"9999","channel_id":"2001"}}`))
				return
			}
			if wm == 8 {
				_, _ = w.Write([]byte(`{"successful":true,"data":{"id":"3001","channel_id":"9999"}}`))
				return
			}
			if wm == 9 {
				_, _ = w.Write([]byte(`{"successful":true}`))
				return
			}
			_, _ = w.Write([]byte(`{"successful":true,"data":{"id":"3001","channel_id":"2001","content":"hi","author":{"id":"4001","username":"alice"},"attachments":[{"id":"5001","filename":"doc.pdf","size":123}]}}`))
			return
		}
		switch wm {
		case 20:
			w.WriteHeader(http.StatusInternalServerError)
			_, _ = w.Write([]byte(`{"message":"write 500"}`))
		case 21:
			_, _ = w.Write([]byte(`{"successful":true}`))
		case 22:
			_, _ = w.Write([]byte(`{"successful":true,"data":"bad"}`))
		case 23:
			_, _ = w.Write([]byte(`{"successful":true,"data":{"id":""}}`))
		default:
			_, _ = w.Write([]byte(`{"successful":true,"data":{"id":"3001","channel_id":"2001","content":"ok"}}`))
		}
	}))
	defer tsW.Close()

	regW := NewAccountRegistry(WithCustomHosts())
	_ = regW.Register("local", Account{
		Alias:              "comunidade",
		APIKey:             composio.NewSecret("ak_test"),
		UserID:             "u_1",
		ConnectedAccountID: "ca_1",
		BaseURL:            tsW.URL,
	})
	bcW, _ := regW.Resolve("local", "comunidade")
	for _, wm := range []int32{1, 2, 3, 4} {
		wMode.Store(wm)
		_, _ = fetchVerifiedChannel(ctx, bcW.Client, "2001")
	}
	for _, wm := range []int32{5, 6, 7, 8, 9} {
		wMode.Store(wm)
		_, _ = fetchVerifiedMessage(ctx, bcW.Client, "2001", "3001")
	}
	wMode.Store(0)

	// send_message error paths.
	tSend := sendMessageTool(regW, false)
	_, _ = tSend.Preview(ctx, sdkmcp.ToolCall{Identity: auth.Identity{Subject: "local"}, Account: "nope"})
	_, _ = tSend.Handler(ctx, sdkmcp.ToolCall{Identity: auth.Identity{Subject: "local"}, Account: "nope"})
	for _, args := range []map[string]any{
		{},
		{"channel_id": "bad"},
		{"channel_id": "2001"},
		{"channel_id": "2001", "content": ""},
		{"channel_id": "2001", "content": strings.Repeat("a", maxMessageContentRunes+1)},
		{"channel_id": "2001", "content": "ok", "reply_to_message_id": 123},
		{"channel_id": "2001", "content": "ok", "reply_to_message_id": "bad"},
	} {
		_, _ = tSend.Preview(ctx, makeCall(args))
	}
	_, _ = tSend.Handler(ctx, makeCall(map[string]any{}))
	wMode.Store(1)
	_, _ = tSend.Preview(ctx, makeCall(map[string]any{"channel_id": "2001", "content": "hi"}))
	wMode.Store(5)
	_, _ = tSend.Preview(ctx, makeCall(map[string]any{"channel_id": "2001", "content": "hi", "reply_to_message_id": "3001"}))
	for _, wm := range []int32{20, 21, 22, 23} {
		wMode.Store(wm)
		_, _ = tSend.Handler(ctx, makeCall(map[string]any{"channel_id": "2001", "content": "hi"}))
	}
	wMode.Store(0)

	// edit_message error paths.
	tEdit := editMessageTool(regW, false)
	_, _ = tEdit.Preview(ctx, sdkmcp.ToolCall{Identity: auth.Identity{Subject: "local"}, Account: "nope"})
	_, _ = tEdit.Handler(ctx, sdkmcp.ToolCall{Identity: auth.Identity{Subject: "local"}, Account: "nope"})
	for _, args := range []map[string]any{
		{},
		{"channel_id": "bad"},
		{"channel_id": "2001"},
		{"channel_id": "2001", "message_id": "bad"},
		{"channel_id": "2001", "message_id": "3001"},
		{"channel_id": "2001", "message_id": "3001", "content": ""},
		{"channel_id": "2001", "message_id": "3001", "content": strings.Repeat("a", maxMessageContentRunes+1)},
	} {
		_, _ = tEdit.Preview(ctx, makeCall(args))
	}
	_, _ = tEdit.Handler(ctx, makeCall(map[string]any{}))
	wMode.Store(1)
	_, _ = tEdit.Preview(ctx, makeCall(map[string]any{"channel_id": "2001", "message_id": "3001", "content": "hi"}))
	wMode.Store(5)
	_, _ = tEdit.Preview(ctx, makeCall(map[string]any{"channel_id": "2001", "message_id": "3001", "content": "hi"}))
	_, _ = tEdit.Handler(ctx, makeCall(map[string]any{"channel_id": "2001", "message_id": "3001", "content": "hi"}))
	for _, wm := range []int32{20, 21, 22, 23} {
		wMode.Store(wm)
		_, _ = tEdit.Handler(ctx, makeCall(map[string]any{"channel_id": "2001", "message_id": "3001", "content": "hi"}))
	}
	wMode.Store(0)

	// create_thread error paths.
	tThread := createThreadTool(regW)
	_, _ = tThread.Preview(ctx, sdkmcp.ToolCall{Identity: auth.Identity{Subject: "local"}, Account: "nope"})
	_, _ = tThread.Handler(ctx, sdkmcp.ToolCall{Identity: auth.Identity{Subject: "local"}, Account: "nope"})
	for _, args := range []map[string]any{
		{},
		{"channel_id": "bad"},
		{"channel_id": "2001"},
		{"channel_id": "2001", "name": "   "},
		{"channel_id": "2001", "name": ""},
		{"channel_id": "2001", "name": strings.Repeat("x", maxThreadNameRunes+1)},
		{"channel_id": "2001", "name": "ok", "auto_archive_duration": "bad"},
		{"channel_id": "2001", "name": "ok", "auto_archive_duration": 999},
	} {
		_, _ = tThread.Preview(ctx, makeCall(args))
	}
	_, _ = tThread.Handler(ctx, makeCall(map[string]any{}))
	wMode.Store(1)
	_, _ = tThread.Preview(ctx, makeCall(map[string]any{"channel_id": "2001", "name": "ok"}))
	for _, wm := range []int32{20, 21, 22, 23} {
		wMode.Store(wm)
		_, _ = tThread.Handler(ctx, makeCall(map[string]any{"channel_id": "2001", "name": "ok"}))
	}
	wMode.Store(0)

	// add_reaction error paths.
	tReact := addReactionTool(regW)
	_, _ = tReact.Preview(ctx, sdkmcp.ToolCall{Identity: auth.Identity{Subject: "local"}, Account: "nope"})
	_, _ = tReact.Handler(ctx, sdkmcp.ToolCall{Identity: auth.Identity{Subject: "local"}, Account: "nope"})
	for _, args := range []map[string]any{
		{},
		{"channel_id": "bad"},
		{"channel_id": "2001"},
		{"channel_id": "2001", "message_id": "bad"},
		{"channel_id": "2001", "message_id": "3001"},
		{"channel_id": "2001", "message_id": "3001", "emoji": "a\nb"},
	} {
		_, _ = tReact.Preview(ctx, makeCall(args))
	}
	_, _ = tReact.Handler(ctx, makeCall(map[string]any{}))
	wMode.Store(1)
	_, _ = tReact.Preview(ctx, makeCall(map[string]any{"channel_id": "2001", "message_id": "3001", "emoji": "✅"}))
	wMode.Store(5)
	_, _ = tReact.Preview(ctx, makeCall(map[string]any{"channel_id": "2001", "message_id": "3001", "emoji": "✅"}))
	_, _ = tReact.Handler(ctx, makeCall(map[string]any{"channel_id": "2001", "message_id": "3001", "emoji": "✅"}))
	wMode.Store(20)
	_, _ = tReact.Handler(ctx, makeCall(map[string]any{"channel_id": "2001", "message_id": "3001", "emoji": "✅"}))
	wMode.Store(0)

	// delete_message error paths (including attachments preview!).
	tDel := deleteMessageTool(regW)
	_, _ = tDel.Preview(ctx, sdkmcp.ToolCall{Identity: auth.Identity{Subject: "local"}, Account: "nope"})
	_, _ = tDel.Handler(ctx, sdkmcp.ToolCall{Identity: auth.Identity{Subject: "local"}, Account: "nope"})
	for _, args := range []map[string]any{
		{},
		{"channel_id": "bad"},
		{"channel_id": "2001"},
		{"channel_id": "2001", "message_id": "bad"},
	} {
		_, _ = tDel.Preview(ctx, makeCall(args))
	}
	_, _ = tDel.Handler(ctx, makeCall(map[string]any{}))
	// Preview with attachment present hits attachment listing branch.
	prev, err := tDel.Preview(ctx, makeCall(map[string]any{"channel_id": "2001", "message_id": "3001"}))
	if err != nil || !strings.Contains(prev.Summary, "doc.pdf") {
		t.Fatalf("expected attachment doc.pdf in delete preview: err=%v summary=%s", err, prev.Summary)
	}
	wMode.Store(1)
	_, _ = tDel.Preview(ctx, makeCall(map[string]any{"channel_id": "2001", "message_id": "3001"}))
	wMode.Store(5)
	_, _ = tDel.Preview(ctx, makeCall(map[string]any{"channel_id": "2001", "message_id": "3001"}))
	_, _ = tDel.Handler(ctx, makeCall(map[string]any{"channel_id": "2001", "message_id": "3001"}))
	wMode.Store(20)
	_, _ = tDel.Handler(ctx, makeCall(map[string]any{"channel_id": "2001", "message_id": "3001"}))
}

// TestWriteSafetyInternalCoverage exercises all fallback and handler-side
// re-validation branches in write_safety.go and tools_write.go to maintain
// 100% statement coverage.
func TestWriteSafetyInternalCoverage(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	// Pure helper branches.
	if got := resolveMentionHighlights(ctx, boundClient{}, "", parsedMentions{}); got != "(none)" {
		t.Fatalf("resolveMentionHighlights empty: %q", got)
	}
	if got := formatServerDisplay("unknown", ""); got != "unknown" {
		t.Fatalf("formatServerDisplay unknown empty: %q", got)
	}
	if got := formatServerDisplay("Servidor", ""); got != `"Servidor"` {
		t.Fatalf("formatServerDisplay named no ID: %q", got)
	}
	if body, ok := describeMessageContent(rawMessage{StickerItems: []json.RawMessage{json.RawMessage(`{"id":"1"}`)}}); !ok || !strings.Contains(body, "Stickers: 1") {
		t.Fatalf("describeMessageContent stickers: ok=%v body=%q", ok, body)
	}

	var mode atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.URL.Path == "/api/v3.1/connected_accounts" {
			_, _ = w.Write([]byte(`{"items":[{"id":"ca_w","user_id":"user_w","toolkit":{"slug":"discordbot"}}]}`))
			return
		}
		m := mode.Load()
		switch {
		case strings.HasSuffix(r.URL.Path, "DISCORDBOT_GET_CHANNEL"):
			switch m {
			case 1:
				w.WriteHeader(http.StatusInternalServerError)
				_, _ = w.Write([]byte(`{"message":"err"}`))
			case 2:
				_, _ = w.Write([]byte(`{"successful":true,"data":{"id":"2001","guild_id":"1001","name":"cat","type":4}}`))
			default:
				_, _ = w.Write([]byte(`{"successful":true,"data":{"id":"2001","guild_id":"1001","name":"geral","type":0}}`))
			}
		case strings.HasSuffix(r.URL.Path, "DISCORDBOT_GET_MESSAGE"):
			_, _ = w.Write([]byte(`{"successful":true,"data":{"id":"3001","channel_id":"2001","content":"same","author":{"id":"9001","username":"bot","bot":true}}}`))
		case strings.HasSuffix(r.URL.Path, "DISCORDBOT_GET_MY_APPLICATION"):
			switch m {
			case 10:
				w.WriteHeader(http.StatusInternalServerError)
				_, _ = w.Write([]byte(`{"message":"err"}`))
			case 11:
				_, _ = w.Write([]byte(`{"successful":true,"data":"not-json-obj"}`))
			case 12:
				_, _ = w.Write([]byte(`{"successful":true,"data":{"id":"9001"}}`))
			default:
				_, _ = w.Write([]byte(`{"successful":true,"data":{"id":"9001","bot":{"id":"9001"}}}`))
			}
		case strings.HasSuffix(r.URL.Path, "DISCORDBOT_LIST_GUILD_ROLES"):
			switch m {
			case 20:
				w.WriteHeader(http.StatusInternalServerError)
				_, _ = w.Write([]byte(`{"message":"err"}`))
			default:
				_, _ = w.Write([]byte(`{"successful":true,"data":"bad-slice"}`))
			}
		case strings.HasSuffix(r.URL.Path, "DISCORDBOT_GET_USER"):
			switch m {
			case 30:
				_, _ = w.Write([]byte(`{"successful":true}`))
			case 31:
				_, _ = w.Write([]byte(`{"successful":true,"data":{"id":123}}`))
			default:
				_, _ = w.Write([]byte(`{"successful":true,"data":{"id":"4001"}}`))
			}
		case strings.HasSuffix(r.URL.Path, "DISCORDBOT_GET_GUILD"):
			_, _ = w.Write([]byte(`{"successful":true}`))
		case strings.HasSuffix(r.URL.Path, "DISCORDBOT_UPDATE_MESSAGE"):
			switch m {
			case 40:
				w.WriteHeader(http.StatusInternalServerError)
				_, _ = w.Write([]byte(`{"message":"err"}`))
			case 41:
				_, _ = w.Write([]byte(`{"successful":true}`))
			default:
				_, _ = w.Write([]byte(`{"successful":true,"data":{"id":"wrong"}}`))
			}
		default:
			_, _ = w.Write([]byte(`{"successful":true,"data":null}`))
		}
	}))
	defer srv.Close()

	reg := NewAccountRegistry(WithCustomHosts())
	if err := reg.Register("local", Account{
		Alias:              "w",
		APIKey:             composio.NewSecret("ak"),
		UserID:             "user_w",
		ConnectedAccountID: "ca_w",
		BaseURL:            srv.URL,
	}); err != nil {
		t.Fatalf("Register: %v", err)
	}
	acc, err := resolveAccountAndVerify(ctx, reg, sdkmcp.ToolCall{Identity: auth.Identity{Subject: "local"}, Account: "w"})
	if err != nil {
		t.Fatalf("resolveAccount: %v", err)
	}

	// fetchRoleNameMapBestEffort branches: empty guildID, HTTP error, decodeSlice error.
	_ = fetchRoleNameMapBestEffort(ctx, acc.Client, "")
	mode.Store(20)
	_ = fetchRoleNameMapBestEffort(ctx, acc.Client, "1001")
	mode.Store(21)
	_ = fetchRoleNameMapBestEffort(ctx, acc.Client, "1001")

	// fetchUserNameBestEffort branches: bad payload, unmarshal error, empty names.
	for _, m := range []int32{30, 31, 32} {
		mode.Store(m)
		if got := fetchUserNameBestEffort(ctx, acc.Client, "4001"); got != "unknown" {
			t.Fatalf("mode %d expected unknown, got %q", m, got)
		}
	}

	// fetchGuildNameBestEffort branches: empty guildID, bad payload.
	if got := fetchGuildNameBestEffort(ctx, acc.Client, ""); got != "unknown" {
		t.Fatalf("expected unknown for empty guildID, got %q", got)
	}
	if got := fetchGuildNameBestEffort(ctx, acc.Client, "1001"); got != "unknown" {
		t.Fatalf("expected unknown for bad guild payload, got %q", got)
	}

	// fetchBotUserID branches: error, bad payload, fallback to app.ID.
	mode.Store(10)
	_ = fetchBotUserID(ctx, acc.Client)
	mode.Store(11)
	_ = fetchBotUserID(ctx, acc.Client)
	mode.Store(12)
	if got := fetchBotUserID(ctx, acc.Client); got != "9001" {
		t.Fatalf("expected fallback app.ID 9001, got %q", got)
	}

	makeCall := func(args map[string]any) sdkmcp.ToolCall {
		return sdkmcp.ToolCall{Identity: auth.Identity{Subject: "local"}, Account: "w", Arguments: args}
	}

	// send_message Handler re-validation branches: channel error, non-messageable channel, mass mention blocked.
	tSend := sendMessageTool(reg, false)
	mode.Store(1)
	_, _ = tSend.Handler(ctx, makeCall(map[string]any{"channel_id": "2001", "content": "hi"}))
	mode.Store(2)
	_, _ = tSend.Handler(ctx, makeCall(map[string]any{"channel_id": "2001", "content": "hi"}))
	mode.Store(0)
	_, _ = tSend.Handler(ctx, makeCall(map[string]any{"channel_id": "2001", "content": "hi @everyone"}))

	// edit_message Handler re-validation branches: wrong author/botID error, same content, mass mention, update error/decode/mismatch.
	tEdit := editMessageTool(reg, false)
	mode.Store(10)
	_, _ = tEdit.Handler(ctx, makeCall(map[string]any{"channel_id": "2001", "message_id": "3001", "content": "changed"}))
	mode.Store(0)
	_, _ = tEdit.Handler(ctx, makeCall(map[string]any{"channel_id": "2001", "message_id": "3001", "content": "same"}))
	_, _ = tEdit.Handler(ctx, makeCall(map[string]any{"channel_id": "2001", "message_id": "3001", "content": "hi @everyone"}))
	for _, m := range []int32{40, 41, 42} {
		mode.Store(m)
		_, _ = tEdit.Handler(ctx, makeCall(map[string]any{"channel_id": "2001", "message_id": "3001", "content": "changed"}))
	}

	// create_thread Handler re-validation branches: channel error, category channel.
	tThread := createThreadTool(reg)
	mode.Store(1)
	_, _ = tThread.Handler(ctx, makeCall(map[string]any{"channel_id": "2001", "name": "T"}))
	mode.Store(2)
	_, _ = tThread.Handler(ctx, makeCall(map[string]any{"channel_id": "2001", "name": "T"}))
}
