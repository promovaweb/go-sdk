package facebookmcp_test

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/promovaweb/go-sdk/connectors/composio"
	facebookmcp "github.com/promovaweb/go-sdk/connectors/composio/facebook/mcp"
	"github.com/promovaweb/go-sdk/runtime/mcp/mcptest"
	"github.com/promovaweb/go-sdk/runtime/mcp/tooldocs"
)

// TestToolDocsUpToDate validates mcp/docs/tools.pt.json against the real
// Facebook MCP module, verifies that every confirmation_example matches the
// live preview produced by mcptest.RecordPreviews, and checks that
// mcp/docs/tools.md and mcp/docs/tools.json are completely up to date. Set
// UPDATE_TOOLDOCS=1 to refresh recorded previews and regenerate both files.
func TestToolDocsUpToDate(t *testing.T) {
	t.Parallel()

	fake := newFakeFacebookServer()
	defer fake.Close()

	reg := facebookmcp.NewAccountRegistry(facebookmcp.WithCustomHosts())
	if err := reg.Register("local", facebookmcp.Account{
		Alias:              "pagina",
		Label:              "Pagina Principal",
		APIKey:             composio.NewSecret("test-composio-key-123456"),
		UserID:             "user_alice",
		ConnectedAccountID: "ca_alice_fb",
		BaseURL:            fake.URL(),
	}); err != nil {
		t.Fatalf("Register: %v", err)
	}

	mod := facebookmcp.Module(
		reg,
		facebookmcp.WithCustomHosts(),
		facebookmcp.WithClock(fixedClock),
		facebookmcp.WithPublish(),
		facebookmcp.WithMessenger(),
		facebookmcp.WithDelete(),
	)
	cfg := tooldocs.Config{
		Version:     facebookmcp.Version,
		Title:       "Ferramentas MCP do Facebook pelo Composio",
		Description: "Referência completa das ferramentas MCP para consulta de Páginas do Facebook, publicações, comentários, métricas, Messenger e ações protegidas por confirmação via Composio.",
	}

	samples := map[string]mcptest.PreviewSample{
		"update_post": {
			Account: "pagina",
			Arguments: map[string]any{
				"page_id": "12345",
				"post_id": "12345_1",
				"message": "Texto atualizado da publicação.",
			},
		},
		"reschedule_post": {
			Account: "pagina",
			Arguments: map[string]any{
				"page_id":                "12345",
				"post_id":                "12345_sched_1",
				"scheduled_publish_time": "2027-01-10T18:00:00Z",
			},
		},
		"create_comment": {
			Account: "pagina",
			Arguments: map[string]any{
				"page_id":   "12345",
				"object_id": "12345_1",
				"message":   "Obrigado pelo comentário!",
			},
		},
		"update_comment": {
			Account: "pagina",
			Arguments: map[string]any{
				"page_id":    "12345",
				"comment_id": "c_page_1",
				"message":    "Comentário revisado.",
				"is_hidden":  false,
			},
		},
		"publish_post": {
			Account: "pagina",
			Arguments: map[string]any{
				"page_id": "12345",
				"message": "Novidade publicada hoje na nossa Página.",
				"link":    "https://promovaweb.com/lancamento",
			},
		},
		"publish_photo_post": {
			Account: "pagina",
			Arguments: map[string]any{
				"page_id": "12345",
				"url":     "https://cdn.example.com/banner.jpg",
				"caption": "Foto da equipe no lançamento.",
			},
		},
		"publish_scheduled_post": {
			Account: "pagina",
			Arguments: map[string]any{
				"page_id":                "12345",
				"message":                "Lembrete agendado do evento.",
				"link":                   "https://promovaweb.com/evento",
				"scheduled_publish_time": "2027-01-10T18:00:00Z",
			},
		},
		"send_message": {
			Account: "pagina",
			Arguments: map[string]any{
				"page_id":        "12345",
				"recipient_id":   "u_77",
				"message_text":   "Olá Carol, seu atendimento foi concluído.",
				"messaging_type": "RESPONSE",
			},
		},
		"delete_post": {
			Account: "pagina",
			Arguments: map[string]any{
				"page_id": "12345",
				"post_id": "12345_1",
			},
		},
		"delete_comment": {
			Account: "pagina",
			Arguments: map[string]any{
				"page_id":    "12345",
				"comment_id": "c_1",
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
