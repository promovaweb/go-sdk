package sheetsmcp_test

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/promovaweb/go-sdk/connectors/composio"
	"github.com/promovaweb/go-sdk/runtime/mcp/mcptest"
	"github.com/promovaweb/go-sdk/runtime/mcp/tooldocs"
	sheetsmcp "github.com/promovaweb/go-sdk/connectors/composio/google-sheets/mcp"
)

// TestToolDocsUpToDate validates mcp/docs/tools.pt.json against the real
// Google Sheets MCP module, verifies that every confirmation_example matches
// the live preview produced by mcptest.RecordPreviews, and checks that
// mcp/docs/tools.md and mcp/docs/tools.json are completely up to date. Set
// UPDATE_TOOLDOCS=1 to refresh recorded previews and regenerate both files.
func TestToolDocsUpToDate(t *testing.T) {
	t.Parallel()

	ts := newFakeSheetsServer(nil, nil)
	defer ts.Close()

	reg := sheetsmcp.NewAccountRegistry(sheetsmcp.WithCustomHosts())
	if err := reg.Register("local", sheetsmcp.Account{
		Alias:              "principal",
		Label:              "Planilhas Principal",
		APIKey:             composio.NewSecret("cmp_test_key"),
		UserID:             "user-1",
		ConnectedAccountID: "ca-sheets-1",
		BaseURL:            ts.URL,
	}); err != nil {
		t.Fatalf("Register: %v", err)
	}

	mod := sheetsmcp.Module(reg, sheetsmcp.WithDestructive())
	cfg := tooldocs.Config{
		Version:     sheetsmcp.Version,
		Title:       "Ferramentas MCP do Google Planilhas pelo Composio",
		Description: "Referência completa das ferramentas MCP para consulta de planilhas, abas, células e escrita protegida no Google Planilhas via Composio.",
	}

	samples := map[string]mcptest.PreviewSample{
		"create_spreadsheet": {
			Account: "principal",
			Arguments: map[string]any{
				"title":   "Vendas 2027",
				"headers": []any{"Cliente", "Valor"},
				"rows":    []any{[]any{"Maria", 150}},
			},
		},
		"add_sheet": {
			Account: "principal",
			Arguments: map[string]any{
				"spreadsheet_id": "sheet-123",
				"title":          "Fevereiro",
			},
		},
		"append_rows": {
			Account: "principal",
			Arguments: map[string]any{
				"spreadsheet_id": "sheet-123",
				"range":          "Vendas!A:B",
				"rows":           []any{[]any{"Maria", 150}},
			},
		},
		"update_range": {
			Account: "principal",
			Arguments: map[string]any{
				"spreadsheet_id": "sheet-123",
				"range":          "Vendas!A2:B2",
				"values":         []any{[]any{"Maria", 200}},
			},
		},
		"clear_values": {
			Account: "principal",
			Arguments: map[string]any{
				"spreadsheet_id": "sheet-123",
				"range":          "Vendas!A2:B2",
			},
		},
		"delete_sheet": {
			Account: "principal",
			Arguments: map[string]any{
				"spreadsheet_id": "sheet-123",
				"sheet_id":       1,
			},
		},
		"delete_dimension": {
			Account: "principal",
			Arguments: map[string]any{
				"spreadsheet_id": "sheet-123",
				"sheet_id":       1,
				"dimension":      "ROWS",
				"start_index":    1,
				"end_index":      2,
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
