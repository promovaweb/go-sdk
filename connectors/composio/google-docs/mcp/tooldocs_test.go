package docsmcp_test

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/promovaweb/go-sdk/connectors/composio"
	"github.com/promovaweb/go-sdk/runtime/mcp/mcptest"
	"github.com/promovaweb/go-sdk/runtime/mcp/tooldocs"
	docsmcp "github.com/promovaweb/go-sdk/connectors/composio/google-docs/mcp"
)

// TestToolDocsUpToDate validates mcp/docs/tools.pt.json against the real Google
// Docs MCP module, verifies recorded previews, and checks mcp/docs/tools.md and
// mcp/docs/tools.json. Set UPDATE_TOOLDOCS=1 to regenerate.
func TestToolDocsUpToDate(t *testing.T) {
	t.Parallel()

	fake := newFakeDocsServer()
	defer fake.Close()

	reg := docsmcp.NewAccountRegistry(docsmcp.WithCustomHosts())
	if err := reg.Register("local", docsmcp.Account{
		Alias:              "work",
		Label:              "Work Docs",
		APIKey:             composio.NewSecret("ak_local_test"),
		UserID:             "user_alice",
		ConnectedAccountID: "ca_alice_docs",
		BaseURL:            fake.URL(),
	}); err != nil {
		t.Fatalf("Register: %v", err)
	}

	mod := docsmcp.Module(reg, docsmcp.WithOverwrite(), docsmcp.WithDelete())
	cfg := tooldocs.Config{
		Version:     "0.1.0",
		Title:       "Ferramentas MCP do Google Docs pelo Composio",
		Description: "Referência completa das ferramentas MCP para pesquisar, ler, editar e gerenciar documentos no Google Docs via Composio.",
	}

	samples := map[string]mcptest.PreviewSample{
		"create_document": {
			Account:   "work",
			Arguments: map[string]any{"title": "Pauta Q1", "text": "# Pauta\n\n- Revisar metas", "is_markdown": true},
		},
		"copy_document": {
			Account:   "work",
			Arguments: map[string]any{"document_id": "doc_1", "title": "Copia Q1"},
		},
		"append_text": {
			Account:   "work",
			Arguments: map[string]any{"document_id": "doc_1", "text": "Conclusao da reuniao."},
		},
		"insert_text": {
			Account:   "work",
			Arguments: map[string]any{"document_id": "doc_1", "insertion_index": 1, "text": "Resumo inicial."},
		},
		"replace_all_text": {
			Account:   "work",
			Arguments: map[string]any{"document_id": "doc_1", "find_text": "Hello", "replace_text": "Olá"},
		},
		"create_tab": {
			Account:   "work",
			Arguments: map[string]any{"document_id": "doc_1", "title": "Anexos"},
		},
		"update_document_markdown": {
			Account:   "work",
			Arguments: map[string]any{"document_id": "doc_1", "new_markdown_text": "# Documento Atualizado\n\nNovo corpo."},
		},
		"delete_content_range": {
			Account:   "work",
			Arguments: map[string]any{"document_id": "doc_1", "start_index": 1, "end_index": 5},
		},
		"delete_tab": {
			Account:   "work",
			Arguments: map[string]any{"document_id": "doc_1", "tab_id": "t.0"},
		},
		"delete_header": {
			Account:   "work",
			Arguments: map[string]any{"document_id": "doc_1", "header_id": "kix.hdr1"},
		},
		"delete_footer": {
			Account:   "work",
			Arguments: map[string]any{"document_id": "doc_1", "footer_id": "kix.ftr1"},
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
