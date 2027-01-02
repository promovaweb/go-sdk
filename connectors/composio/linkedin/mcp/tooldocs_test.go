package linkedinmcp_test

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/promovaweb/go-sdk/connectors/composio"
	"github.com/promovaweb/go-sdk/runtime/mcp/mcptest"
	"github.com/promovaweb/go-sdk/runtime/mcp/tooldocs"
	linkedinmcp "github.com/promovaweb/go-sdk/connectors/composio/linkedin/mcp"
)

// TestToolDocsUpToDate validates mcp/docs/tools.pt.json against the real
// LinkedIn MCP module, verifies that every confirmation_example matches the
// live preview produced by mcptest.RecordPreviews, and checks that
// mcp/docs/tools.md and mcp/docs/tools.json are completely up to date. Set
// UPDATE_TOOLDOCS=1 to refresh recorded previews and regenerate both files.
func TestToolDocsUpToDate(t *testing.T) {
	t.Parallel()

	fake := newFakeLinkedInServer()
	defer fake.Close()

	reg := linkedinmcp.NewAccountRegistry(linkedinmcp.WithCustomHosts())
	if err := reg.Register("local", linkedinmcp.Account{
		Alias:              "pessoal",
		Label:              "LinkedIn Pessoal",
		APIKey:             composio.NewSecret("test-composio-key-123456"),
		UserID:             "user_alice",
		ConnectedAccountID: "ca_alice_li",
		BaseURL:            fake.URL(),
	}); err != nil {
		t.Fatalf("Register: %v", err)
	}

	mod := linkedinmcp.Module(
		reg,
		linkedinmcp.WithCustomHosts(),
		linkedinmcp.WithPublish(),
		linkedinmcp.WithPermanentDelete(),
	)
	cfg := tooldocs.Config{
		Version:     linkedinmcp.Version,
		Title:       "Ferramentas MCP do LinkedIn pelo Composio",
		Description: "Referência completa das ferramentas MCP para consulta de perfis, empresas, estatísticas, publicações, reações e ações protegidas por confirmação no LinkedIn via Composio.",
	}

	samples := map[string]mcptest.PreviewSample{
		"create_post": {
			Account: "pessoal",
			Arguments: map[string]any{
				"author":     "urn:li:organization:99001",
				"commentary": "Lançamos hoje a nova versão da integração em Go com @[Bob Costa](urn:li:person:bob99).",
				"visibility": "PUBLIC",
			},
		},
		"create_article_share": {
			Account: "pessoal",
			Arguments: map[string]any{
				"author":     "urn:li:person:abc123",
				"url":        "https://promovaweb.com/artigo",
				"title":      "Guia prático de integrações em Go",
				"commentary": "Compartilhando nosso guia técnico atualizado.",
				"visibility": "PUBLIC",
			},
		},
		"create_comment": {
			Account: "pessoal",
			Arguments: map[string]any{
				"actor":    "urn:li:person:abc123",
				"post_urn": "urn:li:ugcPost:555",
				"message":  "Excelente ponto sobre observabilidade!",
			},
		},
		"delete_post": {
			Account: "pessoal",
			Arguments: map[string]any{
				"post_urn": "urn:li:ugcPost:555",
			},
		},
		"delete_comment": {
			Account: "pessoal",
			Arguments: map[string]any{
				"entity_urn": "urn:li:ugcPost:555",
				"comment_id": "cmt_1",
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
