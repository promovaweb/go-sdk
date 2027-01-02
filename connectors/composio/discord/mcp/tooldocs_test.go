package discordmcp_test

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/promovaweb/go-sdk/connectors/composio"
	discordmcp "github.com/promovaweb/go-sdk/connectors/composio/discord/mcp"
	"github.com/promovaweb/go-sdk/runtime/mcp/mcptest"
	"github.com/promovaweb/go-sdk/runtime/mcp/tooldocs"
)

// TestToolDocsUpToDate validates mcp/docs/tools.pt.json against the real
// Discord Bot MCP module, verifies that every confirmation_example matches the
// live preview produced by mcptest.RecordPreviews, and checks that
// mcp/docs/tools.md and mcp/docs/tools.json are completely up to date. Set
// UPDATE_TOOLDOCS=1 to refresh recorded previews and regenerate both files.
func TestToolDocsUpToDate(t *testing.T) {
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
	cfg := tooldocs.Config{
		Version:     discordmcp.Version,
		Title:       "Ferramentas MCP do Discord Bot pelo Composio",
		Description: "Referência completa das ferramentas MCP para consulta de servidores, canais, mensagens, membros e escrita protegida no Discord Bot via Composio.",
	}

	samples := map[string]mcptest.PreviewSample{
		"send_message": {
			Account: "comunidade",
			Arguments: map[string]any{
				"channel_id":          "2001",
				"content":             "Aviso importante para o canal geral.",
				"reply_to_message_id": "3001",
			},
		},
		"edit_message": {
			Account: "comunidade",
			Arguments: map[string]any{
				"channel_id": "2001",
				"message_id": "3001",
				"content":    "Texto corrigido da mensagem.",
			},
		},
		"create_thread": {
			Account: "comunidade",
			Arguments: map[string]any{
				"channel_id":            "2001",
				"name":                  "Suporte Go SDK",
				"auto_archive_duration": 1440,
			},
		},
		"add_reaction": {
			Account: "comunidade",
			Arguments: map[string]any{
				"channel_id": "2001",
				"message_id": "3001",
				"emoji":      "✅",
			},
		},
		"delete_message": {
			Account: "comunidade",
			Arguments: map[string]any{
				"channel_id": "2001",
				"message_id": "3001",
			},
		},
	}

	previews, err := mcptest.RecordPreviews(context.Background(), mod, samples, nil)
	if err != nil {
		t.Fatalf("RecordPreviews: %v", err)
	}

	ptPath := filepath.Join("docs", "tools.pt.json")
	mdPath := filepath.Join("docs", "tools.md")
	jsonPath := filepath.Join("docs", "tools.json")

	if os.Getenv("UPDATE_TOOLDOCS") == "1" {
		if err := mcptest.UpdateCatalogPreviews(ptPath, previews); err != nil {
			t.Fatalf("UpdateCatalogPreviews: %v", err)
		}
		if err := tooldocs.WriteFiles(mod, cfg, ptPath, mdPath, jsonPath); err != nil {
			t.Fatalf("WriteFiles: %v", err)
		}
	}
	mcptest.AssertPreviewsMatch(t, ptPath, previews)
	tooldocs.AssertUpToDate(t, mod, cfg, ptPath, mdPath, jsonPath)
}
