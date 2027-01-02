package composiomcp_test

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/promovaweb/go-sdk/connectors/composio"
	composiomcp "github.com/promovaweb/go-sdk/connectors/composio/mcp"
	"github.com/promovaweb/go-sdk/runtime/mcp/mcptest"
	"github.com/promovaweb/go-sdk/runtime/mcp/tooldocs"
)

// TestToolDocsUpToDate validates mcp/docs/tools.pt.json against the real
// Composio MCP module, verifies that every confirmation_example matches the
// live preview produced by mcptest.RecordPreviews, and checks that
// mcp/docs/tools.md and mcp/docs/tools.json are completely up to date.
// Set UPDATE_TOOLDOCS=1 to refresh recorded previews and regenerate both files.
func TestToolDocsUpToDate(t *testing.T) {
	t.Parallel()

	ts := newFakeComposioServer()
	defer ts.Close()

	reg := composiomcp.NewAccountRegistry(composiomcp.WithCustomHosts())
	if err := reg.Register("local", composiomcp.Account{
		Alias:   "principal",
		Label:   "Conta Composio",
		APIKey:  composio.NewSecret("ak_local_test"),
		UserID:  "user_alice",
		BaseURL: ts.URL,
	}); err != nil {
		t.Fatalf("Register: %v", err)
	}

	mod := composiomcp.Module(
		reg,
		composiomcp.WithClock(fixedClock),
		composiomcp.WithDisconnect(),
		composiomcp.WithAllowedTools("GMAIL_FETCH_EMAILS"),
		composiomcp.WithEgressHosts("hooks.example.com"),
	)
	cfg := tooldocs.Config{
		Version:     "0.3.0",
		Title:       "Ferramentas MCP do Composio",
		Description: "Referência completa das ferramentas MCP para gerenciar contas conectadas, serviços, ferramentas, registros de execução e gatilhos no Composio.",
	}

	samples := map[string]mcptest.PreviewSample{
		"create_connect_link": {
			Account: "principal",
			Arguments: map[string]any{
				"auth_config_id": "ac_gmail",
				"alias":          "Gmail Vendas",
				"callback_url":   "https://app.promovaweb.com/callback",
			},
		},
		"update_connected_account": {
			Account: "principal",
			Arguments: map[string]any{
				"connected_account_id": "ca_alice_gmail",
				"alias":                "Gmail Financeiro",
			},
		},
		"upsert_trigger": {
			Account: "principal",
			Arguments: map[string]any{
				"trigger_slug":         "GMAIL_NEW_GMAIL_MESSAGE",
				"connected_account_id": "ca_alice_gmail",
				"type":                 "poll",
				"polling_interval":     10,
				"egress_url":           "https://hooks.example.com/gmail",
				"trigger_config":       map[string]any{"labelIds": "INBOX"},
			},
		},
		"update_trigger": {
			Account: "principal",
			Arguments: map[string]any{
				"trigger_id": "trig_alice_1",
				"status":     "disable",
				"egress_url": "https://hooks.example.com/updated",
			},
		},
		"revoke_connected_account": {
			Account:   "principal",
			Arguments: map[string]any{"connected_account_id": "ca_alice_gmail"},
		},
		"delete_connected_account": {
			Account:   "principal",
			Arguments: map[string]any{"connected_account_id": "ca_alice_gmail", "revoke_on_delete": true},
		},
		"delete_trigger": {
			Account:   "principal",
			Arguments: map[string]any{"trigger_id": "trig_alice_1"},
		},
		"execute_tool": {
			Account: "principal",
			Arguments: map[string]any{
				"tool_slug":            "GMAIL_FETCH_EMAILS",
				"connected_account_id": "ca_alice_gmail",
				"version":              "20261216_01",
				"arguments":            map[string]any{"max_results": 5},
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
