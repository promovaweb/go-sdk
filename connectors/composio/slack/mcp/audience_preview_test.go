package slackmcp_test

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/promovaweb/go-sdk/connectors/composio"
	sdkmcp "github.com/promovaweb/go-sdk/runtime/mcp"
	"github.com/promovaweb/go-sdk/runtime/mcp/mcptest"
	slack "github.com/promovaweb/go-sdk/connectors/composio/slack"
	slackmcp "github.com/promovaweb/go-sdk/connectors/composio/slack/mcp"
)

// TestAudienceExternalSharingAndThreadMessagePreviews proves R8:
// external-shared channel warning and unknown-status warning on send/reply/
// update/invite, DM and group DM participant names, add/remove reaction author
// and text with refusal when message is unreadable, resolved author name and
// other-person warning on update/delete, reply_count notice on delete_message,
// and thread_ts lookup for editing/deleting a thread-only reply.
func TestAudienceExternalSharingAndThreadMessagePreviews(t *testing.T) {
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

	previewSummary := func(tool string, args map[string]any) (string, bool) {
		t.Helper()
		res, callErr := h.CallTool(ctx, tool, args)
		if callErr != nil {
			t.Fatalf("CallTool(%s): %v", tool, callErr)
		}
		if res.IsError {
			b, _ := json.Marshal(res.StructuredContent)
			return string(b), true
		}
		sc, _ := res.StructuredContent.(map[string]any)
		p, _ := sc["preview"].(string)
		if p == "" {
			b, _ := json.Marshal(sc)
			p = string(b)
		}
		return p, false
	}

	// 1. External shared channel (C04SHARED) warns prominently on send, reply, update, invite.
	fake.mu.Lock()
	fake.messages["C04SHARED"] = map[string]map[string]any{
		"1700000000.000100": {
			"ts":   "1700000000.000100",
			"user": "U01ALICE",
			"text": "Mensagem compartilhada.",
		},
	}
	fake.mu.Unlock()
	for _, tc := range []struct {
		tool string
		args map[string]any
	}{
		{"slack_send_message", map[string]any{"channel": "C04SHARED", "markdown": "Oi parceiro"}},
		{"slack_reply_thread", map[string]any{"channel": "C04SHARED", "thread_ts": "1700000000.000100", "markdown": "Resposta"}},
		{"slack_update_message", map[string]any{"channel": "C04SHARED", "ts": "1700000000.000100", "markdown_text": "Editado"}},
		{"slack_invite_users", map[string]any{"channel": "C04SHARED", "users": []any{"U02BOB"}}},
	} {
		sum, isErr := previewSummary(tc.tool, tc.args)
		if isErr || !strings.Contains(sum, "Shared with external organization") {
			t.Fatalf("%s on shared channel must warn prominently: err=%v sum=%s", tc.tool, isErr, sum)
		}
	}

	// 2. Channel without sharing metadata (C03NOCOUNT) explicitly says external sharing status is unknown.
	sum, isErr := previewSummary("slack_send_message", map[string]any{"channel": "C03NOCOUNT", "markdown": "Oi"})
	if isErr || !strings.Contains(sum, "External sharing status unknown") {
		t.Fatalf("expected unknown external sharing warning on C03NOCOUNT: err=%v sum=%s", isErr, sum)
	}

	// 3. Direct message (D01BOB) and Group DM (G01GROUP) show resolved human names.
	sum, isErr = previewSummary("slack_send_message", map[string]any{"channel": "D01BOB", "markdown": "Oi Bob"})
	if isErr || !strings.Contains(sum, "DM with") || !strings.Contains(sum, "Bob") {
		t.Fatalf("DM preview must show resolved person name: err=%v sum=%s", isErr, sum)
	}
	sum, isErr = previewSummary("slack_send_message", map[string]any{"channel": "G01GROUP", "markdown": "Oi grupo"})
	if isErr || !strings.Contains(sum, "Group DM with") || !strings.Contains(sum, "Alice Silva") || !strings.Contains(sum, "Bob") {
		t.Fatalf("Group DM preview must show resolved member names: err=%v sum=%s", isErr, sum)
	}

	// 4. add_reaction and remove_reaction show author name and message text; unreadable message is refused.
	for _, tool := range []string{"slack_add_reaction", "slack_remove_reaction"} {
		sum, isErr = previewSummary(tool, map[string]any{"channel": "C01GENERAL", "timestamp": "1700000000.000100", "name": "thumbsup"})
		if isErr || !strings.Contains(sum, "Alice Silva") || !strings.Contains(sum, "Deploy da versao 0.2.0 agendado para 18h.") {
			t.Fatalf("%s must show author and message text: err=%v sum=%s", tool, isErr, sum)
		}
		sum, isErr = previewSummary(tool, map[string]any{"channel": "C01GENERAL", "timestamp": "9999999999.000000", "name": "thumbsup"})
		if !isErr || !strings.Contains(sum, "not_found") {
			t.Fatalf("%s must refuse when message cannot be read: err=%v sum=%s", tool, isErr, sum)
		}
	}

	// 5. delete_message shows resolved author name, other-person warning (U02BOB != U01ALICE), and reply_count notice.
	sum, isErr = previewSummary("slack_delete_message", map[string]any{"channel": "C01GENERAL", "ts": "1700000000.000100"})
	if isErr || !strings.Contains(sum, "Alice Silva") || !strings.Contains(sum, "Thread replies: 1") || !strings.Contains(sum, "orphaned thread") {
		t.Fatalf("delete_message must show author and reply_count warning: err=%v sum=%s", isErr, sum)
	}
	sum, isErr = previewSummary("slack_delete_message", map[string]any{"channel": "C01GENERAL", "ts": "1700000000.000200"})
	if isErr || !strings.Contains(sum, "Bob") || !strings.Contains(sum, "authored by another person") {
		t.Fatalf("delete_message on Bob's message must warn it belongs to another person: err=%v sum=%s", isErr, sum)
	}

	// 6. Editing and deleting a thread-only reply (1700000000.000999, NOT in channel history) succeeds with thread_ts!
	sum, isErr = previewSummary("slack_update_message", map[string]any{
		"channel":       "C01GENERAL",
		"ts":            "1700000000.000999",
		"thread_ts":     "1700000000.000100",
		"markdown_text": "Resposta corrigida no fio.",
	})
	if isErr || !strings.Contains(sum, "Resposta exclusiva dentro do fio.") || !strings.Contains(sum, "Bob") || !strings.Contains(sum, "authored by another person") {
		t.Fatalf("update_message with thread_ts failed: err=%v sum=%s", isErr, sum)
	}
	sum, isErr = previewSummary("slack_delete_message", map[string]any{
		"channel":   "C01GENERAL",
		"ts":        "1700000000.000999",
		"thread_ts": "1700000000.000100",
	})
	if isErr || !strings.Contains(sum, "Resposta exclusiva dentro do fio.") || !strings.Contains(sum, "Bob") {
		t.Fatalf("delete_message with thread_ts failed: err=%v sum=%s", isErr, sum)
	}

	// 7. Verify the fake server enforces Slack's inclusive=true boundary rule in
	// both history and thread replies (messages at oldest/latest are excluded
	// without inclusive=true, proving fetchMessageForPreview passes Inclusive: true).
	compCli, err := composio.NewClient(
		composio.WithAPIKey(composio.NewSecret("ak_local_test")),
		composio.WithBaseURL(fake.URL()),
	)
	if err != nil {
		t.Fatalf("composio.NewClient: %v", err)
	}
	slackCli, err := slack.NewClient(compCli, slack.WithUserID("user_alice"), slack.WithConnectedAccountID("ca_alice_slack"))
	if err != nil {
		t.Fatalf("slack.NewClient: %v", err)
	}
	inclusiveTrue := true
	countMessages := func(raw json.RawMessage) int {
		var payload struct {
			Messages []json.RawMessage `json:"messages"`
		}
		if uErr := json.Unmarshal(raw, &payload); uErr != nil {
			t.Fatalf("unmarshal messages: %v", uErr)
		}
		return len(payload.Messages)
	}
	histNoInc, _, err := slackCli.FetchConversationHistory(ctx, slack.FetchConversationHistoryParams{
		Channel: "C01GENERAL",
		Oldest:  "1700000000.000100",
		Latest:  "1700000000.000100",
	})
	if err != nil || countMessages(histNoInc.Data) != 0 {
		t.Fatalf("FetchConversationHistory without Inclusive must exclude boundary ts: err=%v count=%d", err, countMessages(histNoInc.Data))
	}
	histInc, _, err := slackCli.FetchConversationHistory(ctx, slack.FetchConversationHistoryParams{
		Channel:   "C01GENERAL",
		Oldest:    "1700000000.000100",
		Latest:    "1700000000.000100",
		Inclusive: &inclusiveTrue,
	})
	if err != nil || countMessages(histInc.Data) != 1 {
		t.Fatalf("FetchConversationHistory with Inclusive=true must include boundary ts: err=%v count=%d", err, countMessages(histInc.Data))
	}
	threadNoInc, _, err := slackCli.FetchThreadReplies(ctx, slack.FetchThreadRepliesParams{
		Channel: "C01GENERAL",
		Ts:      "1700000000.000100",
		Oldest:  "1700000000.000999",
		Latest:  "1700000000.000999",
	})
	if err != nil || countMessages(threadNoInc.Data) != 0 {
		t.Fatalf("FetchThreadReplies without Inclusive must exclude boundary ts: err=%v count=%d", err, countMessages(threadNoInc.Data))
	}
	threadInc, _, err := slackCli.FetchThreadReplies(ctx, slack.FetchThreadRepliesParams{
		Channel:   "C01GENERAL",
		Ts:        "1700000000.000100",
		Oldest:    "1700000000.000999",
		Latest:    "1700000000.000999",
		Inclusive: &inclusiveTrue,
	})
	if err != nil || countMessages(threadInc.Data) != 1 {
		t.Fatalf("FetchThreadReplies with Inclusive=true must include boundary ts: err=%v count=%d", err, countMessages(threadInc.Data))
	}
}
