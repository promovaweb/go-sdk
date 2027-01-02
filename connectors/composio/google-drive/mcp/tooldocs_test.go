package drivemcp_test

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/promovaweb/go-sdk/connectors/composio"
	"github.com/promovaweb/go-sdk/runtime/mcp/mcptest"
	"github.com/promovaweb/go-sdk/runtime/mcp/tooldocs"
	drivemcp "github.com/promovaweb/go-sdk/connectors/composio/google-drive/mcp"
)

// TestToolDocsUpToDate validates mcp/docs/tools.pt.json against the real Google
// Drive MCP module, verifies that every confirmation_example matches the live
// preview produced by mcptest.RecordPreviews, and checks that mcp/docs/tools.md
// and mcp/docs/tools.json are completely up to date. Set UPDATE_TOOLDOCS=1 to
// refresh recorded previews and regenerate both files.
func TestToolDocsUpToDate(t *testing.T) {
	t.Parallel()

	fake := newFakeDriveServer(t, fullWriteFakeOverrides())

	reg := drivemcp.NewAccountRegistry(drivemcp.WithCustomHosts())
	if err := reg.Register("local", drivemcp.Account{
		Alias:              "trabalho",
		Label:              "Drive Trabalho",
		APIKey:             composio.NewSecret("ak_local_test"),
		UserID:             "usr_ana",
		ConnectedAccountID: "ca_drive_1",
		BaseURL:            fake.server.URL,
	}); err != nil {
		t.Fatalf("Register: %v", err)
	}

	mod := drivemcp.Module(
		reg,
		drivemcp.WithSharing(),
		drivemcp.WithPermanentDelete(),
	)
	cfg := tooldocs.Config{
		Version:     drivemcp.Version,
		Title:       "Ferramentas MCP do Google Drive pelo Composio",
		Description: "Referência completa das ferramentas MCP para buscar arquivos e pastas, inspecionar metadados, permissões, comentários, revisões, documentos, planilhas e executar escritas, compartilhamento e exclusões sob confirmação no Google Drive via Composio.",
	}

	samples := map[string]mcptest.PreviewSample{
		"create_folder": {
			Account: "trabalho",
			Arguments: map[string]any{
				"name":             "Pasta Q1",
				"parent_folder_id": "folder_1",
			},
		},
		"create_file_from_text": {
			Account: "trabalho",
			Arguments: map[string]any{
				"file_name":        "resumo.txt",
				"text_content":     "Conteúdo completo do arquivo.",
				"mime_type":        "text/plain",
				"parent_folder_id": "folder_1",
			},
		},
		"update_file_metadata": {
			Account: "trabalho",
			Arguments: map[string]any{
				"file_id":     "file_1",
				"title":       "Contrato Final",
				"description": "Versão aprovada",
			},
		},
		"move_file": {
			Account: "trabalho",
			Arguments: map[string]any{
				"file_id":               "file_1",
				"destination_folder_id": "folder_2",
			},
		},
		"trash_file": {
			Account:   "trabalho",
			Arguments: map[string]any{"file_id": "file_1"},
		},
		"untrash_file": {
			Account:   "trabalho",
			Arguments: map[string]any{"file_id": "file_trashed"},
		},
		"create_comment": {
			Account: "trabalho",
			Arguments: map[string]any{
				"file_id": "file_1",
				"content": "Aprovado para publicação.",
			},
		},
		"create_reply": {
			Account: "trabalho",
			Arguments: map[string]any{
				"file_id":    "file_1",
				"comment_id": "cmt_1",
				"content":    "Obrigado pelo retorno.",
				"action":     "resolve",
			},
		},
		"update_spreadsheet_values": {
			Account: "trabalho",
			Arguments: map[string]any{
				"spreadsheet_id":     "sheet_1",
				"range":              "Resumo!A1:B1",
				"values":             []any{[]any{"Item", "100"}},
				"value_input_option": "RAW",
			},
		},
		"create_permission": {
			Account: "trabalho",
			Arguments: map[string]any{
				"file_id":                 "file_1",
				"type":                    "user",
				"role":                    "reader",
				"email_address":           "bob@example.com",
				"email_message":           "Segue acesso de leitura.",
				"send_notification_email": true,
			},
		},
		"delete_permission": {
			Account: "trabalho",
			Arguments: map[string]any{
				"file_id":       "file_1",
				"permission_id": "perm_1",
			},
		},
		"delete_file_permanently": {
			Account:   "trabalho",
			Arguments: map[string]any{"file_id": "file_1"},
		},
		"empty_trash": {
			Account:   "trabalho",
			Arguments: map[string]any{"drive_id": "drv_1"},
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
