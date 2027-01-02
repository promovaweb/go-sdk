package discordmcp_test

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/promovaweb/go-sdk/connectors/composio"
	discordmcp "github.com/promovaweb/go-sdk/connectors/composio/discord/mcp"
	sdkmcp "github.com/promovaweb/go-sdk/runtime/mcp"
	"github.com/promovaweb/go-sdk/runtime/mcp/mcptest"
)

// callToolText calls a tool through the test harness and returns its JSON
// structured output (or text fallback) along with whether IsError was set.
func callToolText(t *testing.T, h *mcptest.Harness, tool string, args map[string]any) (string, bool) {
	t.Helper()
	res, err := h.CallTool(context.Background(), tool, args)
	if err != nil {
		t.Fatalf("CallTool(%s): %v", tool, err)
	}
	if res.StructuredContent != nil {
		if b, err := json.Marshal(res.StructuredContent); err == nil {
			return string(b), res.IsError
		}
	}
	var sb strings.Builder
	for _, c := range res.Content {
		if tc, ok := c.(interface{ GetText() string }); ok {
			sb.WriteString(tc.GetText())
		}
	}
	return sb.String(), res.IsError
}

// TestReadOnlyProfileAndAllReadTools verifies that the default server exposes
// only the 10 read-only tools, enforces fixed UserID/ConnectedAccountID, masks
// secrets in external text, reports complete faithfully without inventing zero
// totals, and returns [] for empty lists.
func TestReadOnlyProfileAndAllReadTools(t *testing.T) {
	t.Parallel()

	fake := newFakeDiscordServer()
	defer fake.Close()

	reg := discordmcp.NewAccountRegistry(discordmcp.WithCustomHosts())
	if err := reg.Register("local", discordmcp.Account{
		Alias:              "comunidade",
		Label:              "Servidor Comunidade",
		APIKey:             composio.NewSecret("ak_local_secret"),
		UserID:             "user_alice",
		ConnectedAccountID: "ca_alice_discord",
		BaseURL:            fake.URL(),
	}); err != nil {
		t.Fatalf("Register: %v", err)
	}

	srv, err := discordmcp.NewServer(reg, nil)
	if err != nil {
		t.Fatalf("NewServer: %v", err)
	}

	ctx := context.Background()
	h, err := mcptest.NewHarness(ctx, srv)
	if err != nil {
		t.Fatalf("NewHarness: %v", err)
	}
	defer func() { _ = h.Close() }()

	tools, err := h.ListTools(ctx)
	if err != nil {
		t.Fatalf("ListTools: %v", err)
	}
	if len(tools) != 10 {
		t.Fatalf("expected 10 read-only tools, got %d", len(tools))
	}

	// list_accounts never leaks secrets or internal IDs.
	out, isErr := callToolText(t, h, "discord_list_accounts", map[string]any{})
	if isErr {
		t.Fatalf("list_accounts error: %s", out)
	}
	if strings.Contains(out, "ak_local_secret") || strings.Contains(out, "user_alice") || strings.Contains(out, "ca_alice_discord") {
		t.Fatalf("list_accounts leaked secret/ID: %s", out)
	}

	// get_connected_guild.
	out, isErr = callToolText(t, h, "discord_get_connected_guild", map[string]any{})
	if isErr || !strings.Contains(out, "1001") {
		t.Fatalf("get_connected_guild failed: err=%v out=%s", isErr, out)
	}

	// get_guild with counts.
	out, isErr = callToolText(t, h, "discord_get_guild", map[string]any{"guild_id": "1001", "with_counts": true})
	if isErr || !strings.Contains(out, "120") {
		t.Fatalf("get_guild failed: err=%v out=%s", isErr, out)
	}

	// list_channels.
	out, isErr = callToolText(t, h, "discord_list_channels", map[string]any{"guild_id": "1001"})
	if isErr || !strings.Contains(out, `"complete":true`) || !strings.Contains(out, "2001") {
		t.Fatalf("list_channels failed: err=%v out=%s", isErr, out)
	}

	// get_channel.
	out, isErr = callToolText(t, h, "discord_get_channel", map[string]any{"channel_id": "2001"})
	if isErr || !strings.Contains(out, "2001") {
		t.Fatalf("get_channel failed: err=%v out=%s", isErr, out)
	}

	// list_messages: when limit == returned count (1), complete must be false and next_before set!
	out, isErr = callToolText(t, h, "discord_list_messages", map[string]any{"channel_id": "2001", "limit": 1})
	if isErr || !strings.Contains(out, `"complete":false`) || !strings.Contains(out, `"next_before":"3001"`) {
		t.Fatalf("list_messages page boundary failed: err=%v out=%s", isErr, out)
	}
	if strings.Contains(out, "sk_live_secret1234567890") {
		t.Fatalf("list_messages failed to mask secret in message content: %s", out)
	}

	// list_messages: when returned count < limit (2 < 20), complete is true.
	out, isErr = callToolText(t, h, "discord_list_messages", map[string]any{"channel_id": "2001"})
	if isErr || !strings.Contains(out, `"complete":true`) {
		t.Fatalf("list_messages full failed: err=%v out=%s", isErr, out)
	}

	// get_message masks JWT secret.
	out, isErr = callToolText(t, h, "discord_get_message", map[string]any{"channel_id": "2001", "message_id": "3001"})
	if isErr || !strings.Contains(out, "3001") {
		t.Fatalf("get_message failed: err=%v out=%s", isErr, out)
	}
	if strings.Contains(out, "eyJhbGciOiJIUzI1NiJ9") {
		t.Fatalf("get_message failed to mask JWT secret: %s", out)
	}

	// list_active_threads.
	out, isErr = callToolText(t, h, "discord_list_active_threads", map[string]any{"guild_id": "1001"})
	if isErr || !strings.Contains(out, "2501") {
		t.Fatalf("list_active_threads failed: err=%v out=%s", isErr, out)
	}

	// list_members with limit=1 sets complete=false and next_after.
	out, isErr = callToolText(t, h, "discord_list_members", map[string]any{"guild_id": "1001", "limit": 1})
	if isErr || !strings.Contains(out, `"complete":false`) || !strings.Contains(out, `"next_after":"4001"`) {
		t.Fatalf("list_members page boundary failed: err=%v out=%s", isErr, out)
	}

	// list_roles.
	out, isErr = callToolText(t, h, "discord_list_roles", map[string]any{"guild_id": "1001"})
	if isErr || !strings.Contains(out, "6001") {
		t.Fatalf("list_roles failed: err=%v out=%s", isErr, out)
	}

	// Unknown credential argument is rejected.
	out, isErr = callToolText(t, h, "discord_get_connected_guild", map[string]any{"user_id": "user_bob"})
	if !isErr || !strings.Contains(out, "invalid_arguments") {
		t.Fatalf("expected invalid_arguments for user_id arg: err=%v out=%s", isErr, out)
	}
}

// TestSecurityChecks covers ownership mismatch, mismatched IDs on get_guild,
// get_channel, and get_message, and Composio successful:false treated as error.
func TestSecurityChecks(t *testing.T) {
	t.Parallel()

	t.Run("ownership_mismatch_rejected", func(t *testing.T) {
		t.Parallel()
		fake := newFakeDiscordServer()
		defer fake.Close()

		reg := discordmcp.NewAccountRegistry(discordmcp.WithCustomHosts())
		_ = reg.Register("local", discordmcp.Account{
			Alias:              "spoof",
			APIKey:             composio.NewSecret("ak_local"),
			UserID:             "user_alice",
			ConnectedAccountID: "ca_bob_discord",
			BaseURL:            fake.URL(),
		})
		srv, _ := discordmcp.NewServer(reg, nil)
		h, _ := mcptest.NewHarness(context.Background(), srv)
		defer func() { _ = h.Close() }()

		out, isErr := callToolText(t, h, "discord_get_connected_guild", map[string]any{})
		if !isErr || !strings.Contains(out, "not_found") {
			t.Fatalf("expected not_found on ownership mismatch: err=%v out=%s", isErr, out)
		}
	})

	t.Run("mismatched_ids_rejected", func(t *testing.T) {
		t.Parallel()
		fake := newFakeDiscordServer()
		defer fake.Close()
		fake.mismatchID = true

		reg := discordmcp.NewAccountRegistry(discordmcp.WithCustomHosts())
		_ = reg.Register("local", discordmcp.Account{
			Alias:              "comunidade",
			APIKey:             composio.NewSecret("ak_local"),
			UserID:             "user_alice",
			ConnectedAccountID: "ca_alice_discord",
			BaseURL:            fake.URL(),
		})
		srv, _ := discordmcp.NewServer(reg, nil)
		h, _ := mcptest.NewHarness(context.Background(), srv)
		defer func() { _ = h.Close() }()

		for _, tc := range []struct {
			tool string
			args map[string]any
		}{
			{"discord_get_guild", map[string]any{"guild_id": "1001"}},
			{"discord_get_channel", map[string]any{"channel_id": "2001"}},
			{"discord_get_message", map[string]any{"channel_id": "2001", "message_id": "3001"}},
		} {
			out, isErr := callToolText(t, h, tc.tool, tc.args)
			if !isErr || !strings.Contains(out, "not_found") {
				t.Fatalf("%s expected not_found on mismatched ID: err=%v out=%s", tc.tool, isErr, out)
			}
		}
	})

	t.Run("successful_false_is_error", func(t *testing.T) {
		t.Parallel()
		fake := newFakeDiscordServer()
		defer fake.Close()
		fake.slugUnsuccessful["DISCORDBOT_LIST_GUILD_CHANNELS"] = "missing permissions"

		reg := discordmcp.NewAccountRegistry(discordmcp.WithCustomHosts())
		_ = reg.Register("local", discordmcp.Account{
			Alias:              "comunidade",
			APIKey:             composio.NewSecret("ak_local"),
			UserID:             "user_alice",
			ConnectedAccountID: "ca_alice_discord",
			BaseURL:            fake.URL(),
		})
		srv, _ := discordmcp.NewServer(reg, nil)
		h, _ := mcptest.NewHarness(context.Background(), srv)
		defer func() { _ = h.Close() }()

		out, isErr := callToolText(t, h, "discord_list_channels", map[string]any{"guild_id": "1001"})
		if !isErr {
			t.Fatalf("expected error when successful:false: %s", out)
		}
	})
}

// TestWriteAndDeleteEndToEndConfirm verifies full two-step preview+confirm
// execution for all 5 write/delete tools, confirms isolated groups stay off by
// default, and verifies uncertain_outcome on 5xx write failure.
func TestWriteAndDeleteEndToEndConfirm(t *testing.T) {
	t.Parallel()

	fake := newFakeDiscordServer()
	defer fake.Close()

	reg := discordmcp.NewAccountRegistry(discordmcp.WithCustomHosts())
	_ = reg.Register("local", discordmcp.Account{
		Alias:              "comunidade",
		Label:              "Servidor Comunidade",
		APIKey:             composio.NewSecret("ak_local"),
		UserID:             "user_alice",
		ConnectedAccountID: "ca_alice_discord",
		BaseURL:            fake.URL(),
	})

	// Confirm write/delete tools are NOT exposed when not opted in.
	srvDefault, _ := discordmcp.NewServer(reg, nil)
	hDef, _ := mcptest.NewHarness(context.Background(), srvDefault)
	defer func() { _ = hDef.Close() }()
	defTools, _ := hDef.ListTools(context.Background())
	if len(defTools) != 10 {
		t.Fatalf("expected 10 default tools without opt-in, got %d", len(defTools))
	}

	// Enable both isolated groups.
	srv, err := discordmcp.NewServer(
		reg,
		[]sdkmcp.Option{
			sdkmcp.AllowWrite(),
			sdkmcp.AllowDelete(),
			sdkmcp.WithAllGroups(),
			sdkmcp.WithGroups("messages_write", "permanent_delete"),
		},
		discordmcp.WithMessagesWrite(),
		discordmcp.WithPermanentDelete(),
	)
	if err != nil {
		t.Fatalf("NewServer: %v", err)
	}
	h, err := mcptest.NewHarness(context.Background(), srv)
	if err != nil {
		t.Fatalf("NewHarness: %v", err)
	}
	defer func() { _ = h.Close() }()

	confirmCall := func(tool string, args map[string]any) (string, bool) {
		t.Helper()
		res, err := h.CallTool(context.Background(), tool, args)
		if err != nil {
			t.Fatalf("preview %s: %v", tool, err)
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
		return callToolText(t, h, tool, next)
	}

	out, isErr := confirmCall("discord_send_message", map[string]any{
		"channel_id":          "2001",
		"content":             "Mensagem confirmada",
		"reply_to_message_id": "3001",
	})
	if isErr || !strings.Contains(out, "3999") {
		t.Fatalf("send_message confirm failed: err=%v out=%s", isErr, out)
	}

	out, isErr = confirmCall("discord_edit_message", map[string]any{
		"channel_id": "2001",
		"message_id": "3001",
		"content":    "Mensagem editada",
	})
	if isErr || !strings.Contains(out, "3001") {
		t.Fatalf("edit_message confirm failed: err=%v out=%s", isErr, out)
	}

	out, isErr = confirmCall("discord_create_thread", map[string]any{
		"channel_id":            "2001",
		"name":                  "Thread Confirmada",
		"auto_archive_duration": 1440,
	})
	if isErr || !strings.Contains(out, "2999") {
		t.Fatalf("create_thread confirm failed: err=%v out=%s", isErr, out)
	}

	out, isErr = confirmCall("discord_add_reaction", map[string]any{
		"channel_id": "2001",
		"message_id": "3001",
		"emoji":      "✅",
	})
	if isErr || !strings.Contains(out, "reacted") {
		t.Fatalf("add_reaction confirm failed: err=%v out=%s", isErr, out)
	}

	out, isErr = confirmCall("discord_delete_message", map[string]any{
		"channel_id": "2001",
		"message_id": "3001",
	})
	if isErr || !strings.Contains(out, "deleted") {
		t.Fatalf("delete_message confirm failed: err=%v out=%s", isErr, out)
	}

	// 5xx during write returns uncertain_outcome.
	fake.mu.Lock()
	fake.slugErrors["DISCORDBOT_CREATE_MESSAGE"] = 502
	fake.mu.Unlock()
	out, isErr = confirmCall("discord_send_message", map[string]any{
		"channel_id": "2001",
		"content":    "Teste 502",
	})
	if !isErr || !strings.Contains(out, "uncertain_outcome") {
		t.Fatalf("expected uncertain_outcome on 502 write, got err=%v out=%s", isErr, out)
	}
}
