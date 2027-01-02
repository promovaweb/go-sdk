package discordmcp_test

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/promovaweb/go-sdk/connectors/composio"
	discordmcp "github.com/promovaweb/go-sdk/connectors/composio/discord/mcp"
	sdkmcp "github.com/promovaweb/go-sdk/runtime/mcp"
	"github.com/promovaweb/go-sdk/runtime/mcp/mcptest"
)

// resultText extracts all text blocks from a CallToolResult.
func resultText(t *testing.T, res *mcp.CallToolResult) string {
	t.Helper()
	var b strings.Builder
	for _, c := range res.Content {
		if tc, ok := c.(*mcp.TextContent); ok {
			b.WriteString(tc.Text)
		}
	}
	return b.String()
}

// TestMentionsGuildNameIntentsAndWriteGuards verifies all R8 safety rules:
// mass-mention opt-in and allowed_mentions, server name ("unknown" fallback),
// announcement crosspost warning and non-messageable channel rejection,
// unreadable content when Message Content Intent is missing, edit_message
// bot-only and no-op guards, delete_message other-author and attached-thread
// warnings, uncertain_outcome on unconfirmed delete/reaction responses, and
// channel names attempting to forge preview lines.
func TestMentionsGuildNameIntentsAndWriteGuards(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	newHarness := func(t *testing.T, extraOpts ...discordmcp.Option) (*fakeDiscordServer, *mcptest.Harness) {
		t.Helper()
		fake := newFakeDiscordServer()
		t.Cleanup(fake.Close)

		reg := discordmcp.NewAccountRegistry(discordmcp.WithCustomHosts())
		if err := reg.Register("local", discordmcp.Account{
			Alias:              "comunidade",
			Label:              "Servidor Comunidade",
			APIKey:             composio.NewSecret("ak_local"),
			UserID:             "user_alice",
			ConnectedAccountID: "ca_alice_discord",
			BaseURL:            fake.URL(),
		}); err != nil {
			t.Fatalf("Register: %v", err)
		}
		opts := append([]discordmcp.Option{discordmcp.WithMessagesWrite(), discordmcp.WithPermanentDelete()}, extraOpts...)
		srv, err := discordmcp.NewServer(
			reg,
			[]sdkmcp.Option{
				sdkmcp.WithIncludeDefault(),
				sdkmcp.WithGroups("messages_write", "permanent_delete"),
				sdkmcp.AllowWrite(),
				sdkmcp.AllowDelete(),
			},
			opts...,
		)
		if err != nil {
			t.Fatalf("NewServer: %v", err)
		}
		h, err := mcptest.NewHarness(ctx, srv)
		if err != nil {
			t.Fatalf("NewHarness: %v", err)
		}
		t.Cleanup(func() { _ = h.Close() })
		return fake, h
	}

	extractConfirm := func(t *testing.T, txt string) (string, string) {
		t.Helper()
		var p struct {
			Status       string `json:"status"`
			ConfirmToken string `json:"confirm_token"`
			Preview      struct {
				Summary string `json:"summary"`
			} `json:"preview"`
		}
		if err := json.Unmarshal([]byte(txt), &p); err != nil {
			t.Fatalf("unmarshal preview %q: %v", txt, err)
		}
		if p.Status != "confirmation_required" || p.ConfirmToken == "" {
			t.Fatalf("expected confirmation_required, got: %s", txt)
		}
		return p.ConfirmToken, p.Preview.Summary
	}

	t.Run("mentions_blocked_by_default_and_highlighted_with_allowed_mentions_when_enabled", func(t *testing.T) {
		t.Parallel()
		_, hDefault := newHarness(t)

		// Default (no WithMassMentions): @everyone, @here, and <@&role> refused on send_message & edit_message.
		for _, body := range []string{"Oi @everyone", "Oi @here", "Aviso <@&6001>"} {
			res, err := hDefault.CallTool(ctx, "discord_send_message", map[string]any{"channel_id": "2001", "content": body})
			if err != nil || !res.IsError || !strings.Contains(resultText(t, res), "permission_denied") {
				t.Fatalf("send_message(%q) expected permission_denied, got err=%v text=%s", body, err, resultText(t, res))
			}
			eres, err := hDefault.CallTool(ctx, "discord_edit_message", map[string]any{"channel_id": "2001", "message_id": "3001", "content": body})
			if err != nil || !eres.IsError || !strings.Contains(resultText(t, eres), "permission_denied") {
				t.Fatalf("edit_message(%q) expected permission_denied, got err=%v text=%s", body, err, resultText(t, eres))
			}
		}

		// User mention (<@4001>) allowed by default, highlights resolved user name, and sends allowed_mentions with replied_user=false.
		fakeDef, hUser := newHarness(t)
		prev, err := hUser.CallTool(ctx, "discord_send_message", map[string]any{
			"channel_id":          "2001",
			"content":             "Oi <@4001> e <@999999>",
			"reply_to_message_id": "3001",
		})
		if err != nil || prev.IsError {
			t.Fatalf("send_message user mention preview failed: %v %s", err, resultText(t, prev))
		}
		tok, summary := extractConfirm(t, resultText(t, prev))
		for _, want := range []string{`Server: "Comunidade Promovaweb" (id=1001)`, `"Alice Silva" (id=4001)`, `"unknown" (id=999999)`, "replied_user=false"} {
			if !strings.Contains(summary, want) {
				t.Fatalf("expected %q in preview:\n%s", want, summary)
			}
		}
		execRes, err := hUser.CallTool(ctx, "discord_send_message", map[string]any{
			"channel_id":          "2001",
			"content":             "Oi <@4001> e <@999999>",
			"reply_to_message_id": "3001",
			"confirm_token":       tok,
		})
		if err != nil || execRes.IsError {
			t.Fatalf("send_message confirm failed: %v %s", err, resultText(t, execRes))
		}
		fakeDef.mu.Lock()
		amRaw, _ := json.Marshal(fakeDef.lastCreateArgs["allowed_mentions"])
		fakeDef.mu.Unlock()
		if !strings.Contains(string(amRaw), `"replied_user":false`) || !strings.Contains(string(amRaw), `"4001"`) {
			t.Fatalf("unexpected allowed_mentions on send_message: %s", string(amRaw))
		}

		// WithMassMentions enabled: highlights @everyone, @here, role name ("Moderadores"), and sends coherent allowed_mentions.
		fakeMass, hMass := newHarness(t, discordmcp.WithMassMentions())
		mPrev, err := hMass.CallTool(ctx, "discord_send_message", map[string]any{
			"channel_id": "2001",
			"content":    "Aviso @everyone @here <@&6001> <@&6999> <@4002>",
		})
		if err != nil || mPrev.IsError {
			t.Fatalf("mass mention preview failed: %v %s", err, resultText(t, mPrev))
		}
		mTok, mSum := extractConfirm(t, resultText(t, mPrev))
		for _, want := range []string{"@everyone (all server members)", "@here (all online members in channel)", `role "Moderadores" (id=6001)`, "role unknown (id=6999)", `user "bob" (id=4002)`} {
			if !strings.Contains(mSum, want) {
				t.Fatalf("expected %q in mass mention preview:\n%s", want, mSum)
			}
		}
		if mExec, mErr := hMass.CallTool(ctx, "discord_send_message", map[string]any{
			"channel_id":    "2001",
			"content":       "Aviso @everyone @here <@&6001> <@&6999> <@4002>",
			"confirm_token": mTok,
		}); mErr != nil || mExec.IsError {
			t.Fatalf("mass mention confirm failed: %v %s", mErr, resultText(t, mExec))
		}
		fakeMass.mu.Lock()
		amMass, _ := json.Marshal(fakeMass.lastCreateArgs["allowed_mentions"])
		fakeMass.mu.Unlock()
		if !strings.Contains(string(amMass), `"everyone"`) || !strings.Contains(string(amMass), `"6001"`) || !strings.Contains(string(amMass), `"4002"`) {
			t.Fatalf("unexpected mass allowed_mentions: %s", string(amMass))
		}

		// Edit message with mention notes that editing does not send new push notifications.
		ePrev, err := hMass.CallTool(ctx, "discord_edit_message", map[string]any{
			"channel_id": "2001",
			"message_id": "3001",
			"content":    "Editado citando <@4001> e <@&6001>",
		})
		if err != nil || ePrev.IsError {
			t.Fatalf("edit mention preview failed: %v %s", err, resultText(t, ePrev))
		}
		_, eSum := extractConfirm(t, resultText(t, ePrev))
		if !strings.Contains(eSum, "editing a message does not send new push notifications") || !strings.Contains(eSum, `"Moderadores"`) {
			t.Fatalf("expected edit mention note and role name in preview:\n%s", eSum)
		}
	})

	t.Run("server_name_unknown_fallback_announcement_warning_and_non_messageable_channels", func(t *testing.T) {
		t.Parallel()
		fake, h := newHarness(t)

		// Announcement channel (type 5) + guild lookup error -> Server: unknown (id=1001) + crosspost warning.
		fake.mu.Lock()
		fake.channelTypeOverride = 5
		fake.slugErrors["DISCORDBOT_GET_GUILD"] = http.StatusInternalServerError
		fake.channelNameOverride = "anuncios\nServer: FakeServer"
		fake.mu.Unlock()

		prev, err := h.CallTool(ctx, "discord_send_message", map[string]any{
			"channel_id": "2002",
			"content":    "Nova versão no ar!",
		})
		if err != nil || prev.IsError {
			t.Fatalf("announcement preview failed: %v %s", err, resultText(t, prev))
		}
		_, sum := extractConfirm(t, resultText(t, prev))
		if !strings.Contains(sum, "Server: unknown (id=1001)") || !strings.Contains(sum, "Announcement channel") {
			t.Fatalf("expected unknown server and announcement warning:\n%s", sum)
		}
		for _, line := range strings.Split(sum, "\n") {
			if strings.HasPrefix(line, "Server: FakeServer") {
				t.Fatalf("channel name forged a Server line:\n%s", sum)
			}
		}

		// Non-messageable channel types (4=category, 14=directory, 15=forum, 16=media) refused before preview.
		for _, chType := range []int{4, 14, 15, 16} {
			fake.mu.Lock()
			fake.channelTypeOverride = chType
			fake.mu.Unlock()
			res, callErr := h.CallTool(ctx, "discord_send_message", map[string]any{"channel_id": "2002", "content": "Oi"})
			if callErr != nil || !res.IsError || !strings.Contains(resultText(t, res), "invalid_arguments") {
				t.Fatalf("channel type %d expected invalid_arguments on send_message, got err=%v text=%s", chType, callErr, resultText(t, res))
			}
		}
		// Category (4) cannot host threads either.
		fake.mu.Lock()
		fake.channelTypeOverride = 4
		fake.mu.Unlock()
		tres, err := h.CallTool(ctx, "discord_create_thread", map[string]any{"channel_id": "2002", "name": "Tópico"})
		if err != nil || !tres.IsError || !strings.Contains(resultText(t, tres), "invalid_arguments") {
			t.Fatalf("category expected invalid_arguments on create_thread, got err=%v text=%s", err, resultText(t, tres))
		}
	})

	t.Run("unreadable_content_intent_edit_guards_delete_warnings_and_unconfirmed_responses", func(t *testing.T) {
		t.Parallel()
		fake, h := newHarness(t)

		// 1. Empty content with NO attachments/embeds -> refused on edit_message and delete_message.
		fake.mu.Lock()
		fake.emptyMessageContent = true
		fake.mu.Unlock()

		for _, tc := range []struct {
			tool string
			args map[string]any
		}{
			{"discord_edit_message", map[string]any{"channel_id": "2001", "message_id": "3001", "content": "Novo texto"}},
			{"discord_delete_message", map[string]any{"channel_id": "2001", "message_id": "3001"}},
		} {
			res, err := h.CallTool(ctx, tc.tool, tc.args)
			if err != nil || !res.IsError || !strings.Contains(resultText(t, res), "Message Content Intent") {
				t.Fatalf("%s expected unreadable-content refusal, got err=%v text=%s", tc.tool, err, resultText(t, res))
			}
		}

		// 2. Empty content WITH attachment + embed -> allowed on delete_message, never shown as empty, warns other author & attached thread!
		fake.mu.Lock()
		fake.messageAuthorOverride = map[string]any{"id": "4001", "username": "alice", "global_name": "Alice Silva", "bot": false}
		fake.messageAttachmentsOverride = []map[string]any{{"id": "5001", "filename": "nota.pdf", "size": 512}}
		fake.messageEmbedsOverride = []map[string]any{{"title": "Resumo"}}
		fake.messageThreadOverride = map[string]any{"id": "2501", "name": "Discussão", "type": 11}
		fake.mu.Unlock()

		// edit_message on another user's message -> refused with permission_denied.
		eOther, err := h.CallTool(ctx, "discord_edit_message", map[string]any{"channel_id": "2001", "message_id": "3001", "content": "Outro texto"})
		if err != nil || !eOther.IsError || !strings.Contains(resultText(t, eOther), "permission_denied") {
			t.Fatalf("edit_message on other user's message expected permission_denied, got err=%v text=%s", err, resultText(t, eOther))
		}

		// delete_message on Alice's message with attachments, embeds, and thread -> shows unreadable text notice + warnings!
		dPrev, err := h.CallTool(ctx, "discord_delete_message", map[string]any{"channel_id": "2001", "message_id": "3001"})
		if err != nil || dPrev.IsError {
			t.Fatalf("delete_message preview with attachments failed: %v %s", err, resultText(t, dPrev))
		}
		dTok, dSum := extractConfirm(t, resultText(t, dPrev))
		for _, want := range []string{
			"Message text could not be read",
			"Embeds: 1",
			"nota.pdf",
			"written by another user, not this bot",
			`Thread "Discussão" (id=2501) is attached to this message`,
		} {
			if !strings.Contains(dSum, want) {
				t.Fatalf("expected %q in delete_message preview:\n%s", want, dSum)
			}
		}

		// delete_message with unconfirmed empty response -> uncertain_outcome.
		fake.mu.Lock()
		fake.emptyActionResp = true
		fake.mu.Unlock()
		dExec, err := h.CallTool(ctx, "discord_delete_message", map[string]any{"channel_id": "2001", "message_id": "3001", "confirm_token": dTok})
		if err != nil || !dExec.IsError || !strings.Contains(resultText(t, dExec), "uncertain_outcome") {
			t.Fatalf("delete_message unconfirmed expected uncertain_outcome, got err=%v text=%s", err, resultText(t, dExec))
		}

		// add_reaction with unconfirmed empty response -> uncertain_outcome.
		rPrev, err := h.CallTool(ctx, "discord_add_reaction", map[string]any{"channel_id": "2001", "message_id": "3001", "emoji": "✅"})
		if err != nil || rPrev.IsError {
			t.Fatalf("add_reaction preview failed: %v %s", err, resultText(t, rPrev))
		}
		rTok, rSum := extractConfirm(t, resultText(t, rPrev))
		if !strings.Contains(rSum, "Message text could not be read") {
			t.Fatalf("expected unreadable content notice in add_reaction preview:\n%s", rSum)
		}
		rExec, err := h.CallTool(ctx, "discord_add_reaction", map[string]any{"channel_id": "2001", "message_id": "3001", "emoji": "✅", "confirm_token": rTok})
		if err != nil || !rExec.IsError || !strings.Contains(resultText(t, rExec), "uncertain_outcome") {
			t.Fatalf("add_reaction unconfirmed expected uncertain_outcome, got err=%v text=%s", err, resultText(t, rExec))
		}

		// 3. edit_message with identical content -> refused with invalid_arguments.
		fake.mu.Lock()
		fake.emptyMessageContent = false
		fake.messageAuthorOverride = nil
		fake.messageContentOverride = "Mesmo texto exato"
		fake.mu.Unlock()
		eSame, err := h.CallTool(ctx, "discord_edit_message", map[string]any{"channel_id": "2001", "message_id": "3001", "content": "Mesmo texto exato"})
		if err != nil || !eSame.IsError || !strings.Contains(resultText(t, eSame), "invalid_arguments") {
			t.Fatalf("edit_message identical content expected invalid_arguments, got err=%v text=%s", err, resultText(t, eSame))
		}
	})
}
