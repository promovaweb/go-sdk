package slackmcp_test

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/promovaweb/go-sdk/connectors/composio"
	sdkmcp "github.com/promovaweb/go-sdk/runtime/mcp"
	"github.com/promovaweb/go-sdk/runtime/mcp/mcptest"
	slackmcp "github.com/promovaweb/go-sdk/connectors/composio/slack/mcp"
)

// TestInvitesWriteVerificationAndSubteamMentions proves R9:
// (1) invite_users separates invited_users and failed_users with reasons on
// partial force=true invites and returns uncertain_outcome when confirmation
// cannot be determined; (2) invite_users preview flags external/guest users,
// bots, deactivated accounts, and existing channel members; (3) reply_thread
// refuses when the parent message is unreadable; (4) delete, update, and
// reaction handlers reject negative or mismatched channel/ts responses; and
// (5) <!subteam^ID> user-group mentions are refused without
// allow_broadcast_mentions=true and warned when explicitly allowed.
func TestInvitesWriteVerificationAndSubteamMentions(t *testing.T) {
	t.Parallel()

	fake := newFakeSlackServer()
	defer fake.Close()

	reg := slackmcp.NewAccountRegistry(slackmcp.WithCustomHosts())
	if err := reg.Register("local", slackmcp.Account{
		Alias:              "work",
		Label:              "Work Slack",
		APIKey:             composio.NewSecret("ak_local_test"),
		UserID:             "user_alice",
		ConnectedAccountID: "ca_alice_slack",
		BaseURL:            fake.URL(),
	}); err != nil {
		t.Fatalf("Register: %v", err)
	}

	srv, err := slackmcp.NewServer(
		reg,
		[]sdkmcp.Option{
			sdkmcp.AllowWrite(),
			sdkmcp.AllowDelete(),
			sdkmcp.WithAllGroups(),
			sdkmcp.WithGroups(slackmcp.GroupWrite, slackmcp.GroupSend, slackmcp.GroupDelete, slackmcp.GroupInvite),
		},
		slackmcp.WithSendMessage(),
		slackmcp.WithDeleteMessage(),
		slackmcp.WithInviteUsers(),
	)
	if err != nil {
		t.Fatalf("NewServer: %v", err)
	}

	ctx := context.Background()
	h, err := mcptest.NewHarness(ctx, srv)
	if err != nil {
		t.Fatalf("NewHarness: %v", err)
	}
	defer func() { _ = h.Close() }()

	callJSON := func(tool string, args map[string]any) (string, bool) {
		t.Helper()
		res, callErr := h.CallTool(ctx, tool, args)
		if callErr != nil {
			t.Fatalf("CallTool(%s): %v", tool, callErr)
		}
		b, _ := json.Marshal(res.StructuredContent)
		return string(b), res.IsError
	}

	confirmJSON := func(tool string, args map[string]any) (string, bool) {
		t.Helper()
		res, callErr := h.CallTool(ctx, tool, args)
		if callErr != nil {
			t.Fatalf("preview %s: %v", tool, callErr)
		}
		if res.IsError {
			b, _ := json.Marshal(res.StructuredContent)
			return string(b), true
		}
		sc, _ := res.StructuredContent.(map[string]any)
		tok, _ := sc["confirm_token"].(string)
		if tok == "" {
			t.Fatalf("missing confirm_token for %s: %#v", tool, sc)
		}
		next := make(map[string]any, len(args)+1)
		for k, v := range args {
			next[k] = v
		}
		next["confirm_token"] = tok
		return callJSON(tool, next)
	}

	// 1. invite_users preview flags guest, bot, deactivated account, and already-in-channel member.
	out, isErr := callJSON("slack_invite_users", map[string]any{
		"channel": "C01GENERAL",
		"users":   []any{"U01ALICE", "U03GUEST", "U04BOT", "U05DELETED"},
	})
	if isErr {
		t.Fatalf("invite_users preview failed: %s", out)
	}
	for _, want := range []string{"already in channel", "external/guest user", "bot", "deactivated account"} {
		if !strings.Contains(out, want) {
			t.Fatalf("invite_users preview missing %q: %s", want, out)
		}
	}

	// 2. invite_users partial result with force=true separates invited_users and failed_users with reasons.
	fake.mu.Lock()
	fake.inviteResponseOverride = map[string]any{
		"ok":      true,
		"channel": map[string]any{"id": "C01GENERAL"},
		"errors": []any{
			123,
			map[string]any{"user": "U01ALICE", "ok": false, "error": "already_in_channel"},
		},
	}
	fake.mu.Unlock()
	out, isErr = confirmJSON("slack_invite_users", map[string]any{
		"channel": "C01GENERAL",
		"users":   []any{"U01ALICE", "U02BOB"},
		"force":   true,
	})
	if isErr || !strings.Contains(out, `"partial":true`) || !strings.Contains(out, `"invited_users":["U02BOB"]`) || !strings.Contains(out, "already_in_channel") {
		t.Fatalf("invite_users partial response mismatch: err=%v out=%s", isErr, out)
	}

	// 3. invite_users uncertain_outcome when response is unreadable, ok:false, or missing metadata.
	for _, ov := range []any{
		"not-an-object",
		map[string]any{"ok": false},
		map[string]any{},
	} {
		fake.mu.Lock()
		fake.inviteResponseOverride = ov
		fake.mu.Unlock()
		out, isErr = confirmJSON("slack_invite_users", map[string]any{
			"channel": "C01GENERAL",
			"users":   []any{"U02BOB"},
		})
		if !isErr || !strings.Contains(out, "uncertain_outcome") {
			t.Fatalf("expected uncertain_outcome for invite override %#v: err=%v out=%s", ov, isErr, out)
		}
	}
	fake.mu.Lock()
	fake.inviteResponseOverride = nil
	fake.mu.Unlock()

	// 4. reply_thread with unreadable parent message refuses instead of proceeding with a warning.
	out, isErr = callJSON("slack_reply_thread", map[string]any{
		"channel":   "C01GENERAL",
		"thread_ts": "9999999999.000000",
		"markdown":  "Tentando responder",
	})
	if !isErr || !strings.Contains(out, "not_found") {
		t.Fatalf("reply_thread must refuse unreadable parent message: err=%v out=%s", isErr, out)
	}

	// 5. delete, update, add_reaction, remove_reaction reject negative (ok:false) or mismatched channel/ts responses.
	writeChecks := []struct {
		tool string
		slug string
		args map[string]any
		ov   any
	}{
		{
			tool: "slack_delete_message",
			slug: "SLACK_DELETES_A_MESSAGE_FROM_A_CHAT",
			args: map[string]any{"channel": "C01GENERAL", "ts": "1700000000.000100"},
			ov:   map[string]any{"ok": true, "channel": "C99WRONG", "ts": "1700000000.000100"},
		},
		{
			tool: "slack_update_message",
			slug: "SLACK_UPDATES_A_SLACK_MESSAGE",
			args: map[string]any{"channel": "C01GENERAL", "ts": "1700000000.000100", "markdown_text": "Novo"},
			ov:   map[string]any{"ok": true, "channel": "C01GENERAL", "ts": "9999999999.999999"},
		},
		{
			tool: "slack_add_reaction",
			slug: "SLACK_ADD_REACTION_TO_AN_ITEM",
			args: map[string]any{"channel": "C01GENERAL", "timestamp": "1700000000.000100", "name": "thumbsup"},
			ov:   map[string]any{"ok": false},
		},
		{
			tool: "slack_remove_reaction",
			slug: "SLACK_REMOVE_REACTION_FROM_ITEM",
			args: map[string]any{"channel": "C01GENERAL", "timestamp": "1700000000.000100", "name": "thumbsup"},
			ov:   "not-an-object",
		},
	}
	for _, wc := range writeChecks {
		fake.mu.Lock()
		fake.writeResponseOverride[wc.slug] = wc.ov
		fake.mu.Unlock()
		out, isErr = confirmJSON(wc.tool, wc.args)
		if !isErr || !strings.Contains(out, "uncertain_outcome") {
			t.Fatalf("%s must return uncertain_outcome for override %#v: err=%v out=%s", wc.tool, wc.ov, isErr, out)
		}
		fake.mu.Lock()
		delete(fake.writeResponseOverride, wc.slug)
		fake.mu.Unlock()
	}

	// 6. User-group mention (<!subteam^S01ENG|@eng>) refused without allow_broadcast_mentions=true, warned when allowed.
	out, isErr = callJSON("slack_send_message", map[string]any{
		"channel":  "C01GENERAL",
		"markdown": "Atenção <!subteam^S01ENG|@eng>: deploy agora.",
	})
	if !isErr || !strings.Contains(out, "invalid_argument") {
		t.Fatalf("expected invalid_argument for <!subteam^...> without allow_broadcast_mentions: err=%v out=%s", isErr, out)
	}
	out, isErr = callJSON("slack_send_message", map[string]any{
		"channel":                  "C01GENERAL",
		"markdown":                 "Atenção <!subteam^S01ENG|@eng>: deploy agora.",
		"allow_broadcast_mentions": true,
	})
	if isErr || !strings.Contains(out, "WARNING:") || !strings.Contains(out, "!subteam^S01ENG|@eng") {
		t.Fatalf("expected prominent WARNING for <!subteam^...> when allowed: err=%v out=%s", isErr, out)
	}
}
