package notionmcp_test

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/promovaweb/go-sdk/connectors/composio"
	"github.com/promovaweb/go-sdk/runtime/mcp/mcptest"
	"github.com/promovaweb/go-sdk/runtime/mcp/tooldocs"
	notionmcp "github.com/promovaweb/go-sdk/connectors/composio/notion/mcp"
)

// TestToolDocsUpToDate validates mcp/docs/tools.pt.json against the real Notion
// MCP module, verifies recorded previews, and checks mcp/docs/tools.md and
// mcp/docs/tools.json. Set UPDATE_TOOLDOCS=1 to regenerate.
func TestToolDocsUpToDate(t *testing.T) {
	t.Parallel()

	fake := newFakeNotionServer()
	defer fake.Close()

	reg := notionmcp.NewAccountRegistry(notionmcp.WithCustomHosts())
	if err := reg.Register("local", notionmcp.Account{
		Alias:              "workspace",
		Label:              "Notion Equipe",
		APIKey:             composio.NewSecret("ak_local_test"),
		UserID:             "user_alice",
		ConnectedAccountID: "ca_alice_notion",
		BaseURL:            fake.URL(),
	}); err != nil {
		t.Fatalf("Register: %v", err)
	}

	mod := notionmcp.Module(reg, notionmcp.WithArchive())
	cfg := tooldocs.Config{
		Version:     "0.1.0",
		Title:       "Ferramentas MCP do Notion pelo Composio",
		Description: "Referência completa das ferramentas MCP para pesquisar, ler páginas, consultar bases e editar conteúdo no Notion via Composio.",
	}

	samples := map[string]mcptest.PreviewSample{
		"create_page": {
			Account:   "workspace",
			Arguments: map[string]any{"parent_id": "pg_root", "title": "Guia Novo", "markdown": "# Seção 1", "icon": "📘"},
		},
		"append_content": {
			Account:   "workspace",
			Arguments: map[string]any{"parent_id": "pg_1", "text": "Nova nota adicionada."},
		},
		"update_page_markdown": {
			Account:   "workspace",
			Arguments: map[string]any{"page_id": "pg_1", "markdown": "# Roadmap Atualizado"},
		},
		"create_database_item": {
			Account:   "workspace",
			Arguments: map[string]any{"database_id": "db_1", "title_name": "Nome", "title_value": "Entrega X", "content": "Notas"},
		},
		"create_comment": {
			Account:   "workspace",
			Arguments: map[string]any{"parent_page_id": "pg_1", "text": "Aprovado!"},
		},
		"duplicate_page": {
			Account:   "workspace",
			Arguments: map[string]any{"page_id": "pg_1", "parent_id": "pg_root", "title": "Copia Q1"},
		},
		"move_page": {
			Account:   "workspace",
			Arguments: map[string]any{"page_id": "pg_1", "parent": "pg_dest"},
		},
		"archive_page": {
			Account:   "workspace",
			Arguments: map[string]any{"page_id": "pg_1"},
		},
		"restore_page": {
			Account:   "workspace",
			Arguments: map[string]any{"page_id": "pg_archived"},
		},
		"delete_block": {
			Account:   "workspace",
			Arguments: map[string]any{"block_id": "blk_1"},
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
