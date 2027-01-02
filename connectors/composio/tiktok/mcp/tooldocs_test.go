package tiktokmcp

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/promovaweb/go-sdk/runtime/mcp/mcptest"
	"github.com/promovaweb/go-sdk/runtime/mcp/tooldocs"
	tiktok "github.com/promovaweb/go-sdk/connectors/composio/tiktok"
)

// TestToolDocsUpToDate validates mcp/docs/tools.pt.json against the real TikTok
// MCP module, verifies that every confirmation_example matches the live preview
// produced by mcptest.RecordPreviews, and checks that mcp/docs/tools.md and
// mcp/docs/tools.json are completely up to date. Set UPDATE_TOOLDOCS=1 to
// refresh recorded previews and regenerate both files.
func TestToolDocsUpToDate(t *testing.T) {
	t.Parallel()

	fake := newFakeComposioServer(t)
	configureMutationFakeHandlers(fake)
	reg := newTestRegistry(t, fake)

	mod := Module(reg, WithWrite(), WithPublish(), WithDestructive())
	cfg := tooldocs.Config{
		Version:     Version,
		Title:       "Ferramentas MCP do TikTok pelo Composio",
		Description: "Referência completa das ferramentas MCP para leitura de perfil, vídeos, status de publicação, colaborações, rascunhos na caixa de entrada e publicação protegida no TikTok via Composio.",
	}

	samples := map[string]mcptest.PreviewSample{
		"upload_video_draft": {
			Account: "main",
			Arguments: map[string]any{
				"video_url":                "https://cdn.example.com/video.mp4",
				"caption":                  "Bastidores do lançamento",
				"video_cover_timestamp_ms": 1500,
			},
		},
		"upload_photo_draft": {
			Account: "main",
			Arguments: map[string]any{
				"photo_urls":  []any{"https://cdn.example.com/foto1.jpg", "https://cdn.example.com/foto2.webp"},
				"cover_index": 0,
				"title":       "Novidades da semana",
				"description": "Resumo em imagens do evento",
			},
		},
		"cancel_url_pull": {
			Account:   "main",
			Arguments: map[string]any{"publish_id": "pub_pull_1"},
		},
		"respond_to_collab_invitation": {
			Account: "main",
			Arguments: map[string]any{
				"item_id":  "7312345678901234567",
				"decision": "accept",
			},
		},
		"publish_video": {
			Account: "main",
			Arguments: map[string]any{
				"video_url":            "https://cdn.example.com/video.mp4",
				"privacy_level":        tiktok.PrivacyPublicToEveryone,
				"caption":              "Lançamento oficial",
				"brand_content_toggle": false,
				"brand_organic_toggle": true,
			},
		},
		"publish_photo": {
			Account: "main",
			Arguments: map[string]any{
				"photo_urls":           []any{"https://cdn.example.com/foto1.jpg"},
				"cover_index":          0,
				"privacy_level":        tiktok.PrivacyPublicToEveryone,
				"title":                "Galeria oficial",
				"description":          "Fotos do lançamento",
				"brand_content_toggle": false,
				"brand_organic_toggle": false,
			},
		},
		"leave_collaboration": {
			Account:   "main",
			Arguments: map[string]any{"item_id": "7312345678901234567"},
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
