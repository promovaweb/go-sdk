package slackmcp_test

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/promovaweb/go-sdk/connectors/composio"
	"github.com/promovaweb/go-sdk/runtime/mcp/mcptest"
	"github.com/promovaweb/go-sdk/runtime/mcp/tooldocs"
	slackmcp "github.com/promovaweb/go-sdk/connectors/composio/slack/mcp"
)

// TestToolDocsUpToDate validates mcp/docs/tools.pt.json against the real Slack
// MCP module, verifies recorded previews, and checks mcp/docs/tools.md and
// mcp/docs/tools.json. Set UPDATE_TOOLDOCS=1 to regenerate.
func TestToolDocsUpToDate(t *testing.T) {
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

	mod := slackmcp.Module(
		reg,
		slackmcp.WithSendMessage(),
		slackmcp.WithDeleteMessage(),
		slackmcp.WithInviteUsers(),
	)
	cfg := tooldocs.Config{
		Version:     "0.1.0",
		Title:       "Ferramentas MCP do Slack pelo Composio",
		Description: "Referência completa das ferramentas MCP para ler canais, mensagens não lidas, threads e operar no Slack via Composio.",
	}

	samples := map[string]mcptest.PreviewSample{
		"add_reaction": {
			Account:   "work",
			Arguments: map[string]any{"channel": "C01GENERAL", "timestamp": "1700000000.000100", "name": "thumbsup"},
		},
		"remove_reaction": {
			Account:   "work",
			Arguments: map[string]any{"channel": "C01GENERAL", "timestamp": "1700000000.000100", "name": "thumbsup"},
		},
		"update_message": {
			Account:   "work",
			Arguments: map[string]any{"channel": "C01GENERAL", "ts": "1700000000.000100", "markdown_text": "Deploy concluido com sucesso."},
		},
		"send_message": {
			Account:   "work",
			Arguments: map[string]any{"channel": "C01GENERAL", "markdown": "Bom dia! A release 0.2.0 foi publicada."},
		},
		"reply_thread": {
			Account:   "work",
			Arguments: map[string]any{"channel": "C01GENERAL", "thread_ts": "1700000000.000100", "markdown": "Acompanhando aqui."},
		},
		"delete_message": {
			Account:   "work",
			Arguments: map[string]any{"channel": "C01GENERAL", "ts": "1700000000.000100"},
		},
		"invite_users": {
			Account:   "work",
			Arguments: map[string]any{"channel": "C01GENERAL", "users": []any{"U01ALICE", "U02BOB"}},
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
