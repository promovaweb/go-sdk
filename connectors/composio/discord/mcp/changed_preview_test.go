package discordmcp_test

import (
	"context"
	"testing"

	"github.com/promovaweb/go-sdk/connectors/composio"
	discordmcp "github.com/promovaweb/go-sdk/connectors/composio/discord/mcp"
	sdkmcp "github.com/promovaweb/go-sdk/runtime/mcp"
	"github.com/promovaweb/go-sdk/runtime/mcp/mcptest"
)

// TestRejectsChangedPreview verifies via mcptest.AssertRejectsChangedPreview
// that write and delete tools across both isolated groups refuse execution
// when upstream Discord state changes between preview and confirmation.
func TestRejectsChangedPreview(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name   string
		tool   string
		slug   string
		args   map[string]any
		mutate func(*fakeDiscordServer)
	}{
		{
			name: "send_message_channel_renamed",
			tool: "discord_send_message",
			slug: "DISCORDBOT_CREATE_MESSAGE",
			args: map[string]any{
				"channel_id": "2001",
				"content":    "Olá canal!",
			},
			mutate: func(f *fakeDiscordServer) {
				f.mu.Lock()
				defer f.mu.Unlock()
				f.channelNameOverride = "anuncios-publicos"
			},
		},
		{
			name: "edit_message_changed",
			tool: "discord_edit_message",
			slug: "DISCORDBOT_UPDATE_MESSAGE",
			args: map[string]any{
				"channel_id": "2001",
				"message_id": "3001",
				"content":    "Novo texto",
			},
			mutate: func(f *fakeDiscordServer) {
				f.mu.Lock()
				defer f.mu.Unlock()
				f.messageContentOverride = "Mensagem alterada por outra pessoa"
			},
		},
		{
			name: "delete_message_changed",
			tool: "discord_delete_message",
			slug: "DISCORDBOT_DELETE_MESSAGE",
			args: map[string]any{
				"channel_id": "2001",
				"message_id": "3001",
			},
			mutate: func(f *fakeDiscordServer) {
				f.mu.Lock()
				defer f.mu.Unlock()
				f.messageContentOverride = "Mensagem diferente antes de apagar"
			},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			fake := newFakeDiscordServer()
			defer fake.Close()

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

			mcptest.AssertRejectsChangedPreview(context.Background(), t, srv, mcptest.ChangedPreviewConfig{
				Tool:      tc.tool,
				Arguments: tc.args,
				Mutate:    func() { tc.mutate(fake) },
				VerifyNotExecuted: func() {
					if got := fake.countCalls(tc.slug); got != 0 {
						t.Fatalf("expected 0 calls to %s after changed preview, got %d", tc.slug, got)
					}
				},
			})
		})
	}
}

// TestElicitationShowsFullPreview verifies via go-sdk-mcp v0.3.1's
// mcptest.AssertElicitationShowsFullPreview that every sensitive write and
// delete action across messages_write and permanent_delete displays the full
// preview (channel name, author name, before/after content, public warning) in
// the MCP Elicitation prompt.
func TestElicitationShowsFullPreview(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name     string
		tool     string
		slug     string
		args     map[string]any
		expected []string
	}{
		{
			name: "send_message",
			tool: "discord_send_message",
			slug: "DISCORDBOT_CREATE_MESSAGE",
			args: map[string]any{
				"channel_id":          "2001",
				"content":             "Linha 1 do aviso\nLinha final obrigatória no canal",
				"reply_to_message_id": "3001",
			},
			expected: []string{
				"geral",
				"Promovaweb Bot",
				"Linha final obrigatória no canal",
				"WARNING:",
			},
		},
		{
			name: "edit_message",
			tool: "discord_edit_message",
			slug: "DISCORDBOT_UPDATE_MESSAGE",
			args: map[string]any{
				"channel_id": "2001",
				"message_id": "3001",
				"content":    "Texto novo revisado com detalhe final",
			},
			expected: []string{
				"geral",
				"Promovaweb Bot",
				"Before",
				"After",
				"Texto novo revisado com detalhe final",
			},
		},
		{
			name: "create_thread",
			tool: "discord_create_thread",
			slug: "DISCORDBOT_CREATE_THREAD",
			args: map[string]any{
				"channel_id":            "2001",
				"name":                  "Lançamento v0.2.0",
				"auto_archive_duration": 1440,
			},
			expected: []string{
				"geral",
				"Lançamento v0.2.0",
				"1440",
				"WARNING:",
			},
		},
		{
			name: "add_reaction",
			tool: "discord_add_reaction",
			slug: "DISCORDBOT_ADD_MY_MESSAGE_REACTION",
			args: map[string]any{
				"channel_id": "2001",
				"message_id": "3001",
				"emoji":      "✅",
			},
			expected: []string{
				"geral",
				"Promovaweb Bot",
				"✅",
			},
		},
		{
			name: "delete_message",
			tool: "discord_delete_message",
			slug: "DISCORDBOT_DELETE_MESSAGE",
			args: map[string]any{
				"channel_id": "2001",
				"message_id": "3001",
			},
			expected: []string{
				"PERMANENTLY delete",
				"geral",
				"Promovaweb Bot",
				"cannot be undone",
			},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			fake := newFakeDiscordServer()
			defer fake.Close()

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

			mcptest.AssertElicitationShowsFullPreview(context.Background(), t, srv, mcptest.FullElicitationConfig{
				Tool:               tc.tool,
				Arguments:          tc.args,
				ExpectedSubstrings: tc.expected,
				VerifyNotExecuted: func() {
					if got := fake.countCalls(tc.slug); got != 0 {
						t.Fatalf("expected 0 calls to %s after declined elicitation, got %d", tc.slug, got)
					}
				},
			})
		})
	}
}
