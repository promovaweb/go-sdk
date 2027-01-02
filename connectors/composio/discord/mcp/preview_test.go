package discordmcp_test

import (
	"context"
	"testing"

	"github.com/promovaweb/go-sdk/connectors/composio"
	discordmcp "github.com/promovaweb/go-sdk/connectors/composio/discord/mcp"
	"github.com/promovaweb/go-sdk/runtime/mcp/mcptest"
)

// TestAllWriteAndDeletePreviewsCoverInputSchema proves that every tool in
// messages_write and permanent_delete surfaces every InputSchema property in
// its confirmation preview with mutation-sensitive values.
func TestAllWriteAndDeletePreviewsCoverInputSchema(t *testing.T) {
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

	mod := discordmcp.Module(
		reg,
		discordmcp.WithMessagesWrite(),
		discordmcp.WithPermanentDelete(),
	)

	mcptest.AssertPreviewCoversInputSchema(context.Background(), t, mod, mcptest.PreviewCoverageConfig{
		Variants: map[string][]mcptest.PreviewVariant{
			"send_message": {{
				Account: "comunidade",
				Arguments: map[string]any{
					"channel_id":          "2001",
					"content":             "Aviso importante para o canal geral.",
					"reply_to_message_id": "3001",
				},
				AlternateArguments: map[string]any{"content": "Outro aviso diferente."},
				Expect: map[string]string{
					"channel_id":          "2001",
					"content":             "Aviso importante para o canal geral.",
					"reply_to_message_id": "3001",
				},
			}},
			"edit_message": {{
				Account: "comunidade",
				Arguments: map[string]any{
					"channel_id": "2001",
					"message_id": "3001",
					"content":    "Texto corrigido da mensagem.",
				},
				AlternateArguments: map[string]any{"content": "Texto alternativo."},
				Expect: map[string]string{
					"channel_id": "2001",
					"message_id": "3001",
					"content":    "Texto corrigido da mensagem.",
				},
			}},
			"create_thread": {{
				Account: "comunidade",
				Arguments: map[string]any{
					"channel_id":            "2001",
					"name":                  "Suporte Go SDK",
					"auto_archive_duration": 1440,
				},
				AlternateArguments: map[string]any{"name": "Outro Tópico"},
				Expect: map[string]string{
					"channel_id":            "2001",
					"name":                  "Suporte Go SDK",
					"auto_archive_duration": "1440",
				},
			}},
			"add_reaction": {{
				Account: "comunidade",
				Arguments: map[string]any{
					"channel_id": "2001",
					"message_id": "3001",
					"emoji":      "✅",
				},
				AlternateArguments: map[string]any{"emoji": "🔥"},
				Expect: map[string]string{
					"channel_id": "2001",
					"message_id": "3001",
					"emoji":      "✅",
				},
			}},
			"delete_message": {{
				Account: "comunidade",
				Arguments: map[string]any{
					"channel_id": "2001",
					"message_id": "3001",
				},
				Expect: map[string]string{
					"channel_id": "2001",
					"message_id": "3001",
				},
			}},
		},
	})
}
