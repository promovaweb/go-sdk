package instagrammcp

import (
	"context"
	"os"
	"testing"

	"github.com/promovaweb/go-sdk/connectors/composio"
	"github.com/promovaweb/go-sdk/runtime/mcp/mcptest"
	"github.com/promovaweb/go-sdk/runtime/mcp/tooldocs"
)

// igPreviewSamples documents igPreviewSamples in the Instagram MCP module.
func igPreviewSamples() map[string]mcptest.PreviewSample {
	const acc = "principal"
	return map[string]mcptest.PreviewSample{
		"instagram_set_comment_hidden": {
			Account: acc,
			Arguments: map[string]any{
				"comment_id": "179001",
				"hide":       true,
			},
		},
		"instagram_publish_photo": {
			Account: acc,
			Arguments: map[string]any{
				"image_url": "https://cdn.example.com/lancamento.jpg",
				"caption":   "Novo guia prático disponível hoje.",
				"alt_text":  "Capa do guia prático",
			},
		},
		"instagram_publish_video": {
			Account: acc,
			Arguments: map[string]any{
				"video_url":  "https://cdn.example.com/reel.mp4",
				"media_type": "REELS",
				"caption":    "Resumo em 60 segundos.",
				"cover_url":  "https://cdn.example.com/capa.jpg",
			},
		},
		"instagram_publish_carousel": {
			Account: acc,
			Arguments: map[string]any{
				"items": []any{
					map[string]any{"image_url": "https://cdn.example.com/slide1.jpg", "alt_text": "Passo 1"},
					map[string]any{"image_url": "https://cdn.example.com/slide2.jpg", "alt_text": "Passo 2"},
				},
				"caption": "Passo a passo em dois slides.",
			},
		},
		"instagram_reply_comment": {
			Account: acc,
			Arguments: map[string]any{
				"comment_id": "179001",
				"message":    "O link está na bio e nos destaques!",
			},
		},
		"instagram_delete_comment": {
			Account: acc,
			Arguments: map[string]any{
				"comment_id": "179001",
			},
		},
	}
}

// TestToolDocsUpToDate verifies that mcp/docs/tools.md, mcp/docs/tools.json,
// and every real confirmation_example in mcp/docs/tools.pt.json match the live
// Instagram MCP module.
func TestToolDocsUpToDate(t *testing.T) {
	t.Parallel()

	st := &igMockState{}
	srv := newIGMockServer(t, st, nil)
	defer srv.Close()

	reg := NewAccountRegistry(WithCustomHosts())
	if err := reg.Register("local", Account{
		Alias:              "principal",
		Label:              "Instagram Principal",
		APIKey:             composio.NewSecret("cmp_key_docs_123456"),
		UserID:             "usr_1",
		ConnectedAccountID: "ca_ig_1",
		BaseURL:            srv.URL,
	}); err != nil {
		t.Fatalf("Register: %v", err)
	}

	mod := Module(reg, WithAllowedMediaHosts("cdn.example.com"), WithPublish(), WithCommentReply(), WithPermanentDelete())
	previews, err := mcptest.RecordPreviews(context.Background(), mod, igPreviewSamples(), nil)
	if err != nil {
		t.Fatalf("mcptest.RecordPreviews: %v", err)
	}

	cfg := tooldocs.Config{
		Version:          "0.1.0",
		Title:            "Ferramentas do servidor MCP do Instagram",
		ExpectedPreviews: previews,
	}

	const (
		ptPath   = "docs/tools.pt.json"
		mdPath   = "docs/tools.md"
		jsonPath = "docs/tools.json"
	)

	if os.Getenv("UPDATE_TOOL_DOCS") == "1" {
		if err := mcptest.UpdateCatalogPreviews(ptPath, previews); err != nil {
			t.Fatalf("mcptest.UpdateCatalogPreviews: %v", err)
		}
		if err := tooldocs.WriteFiles(mod, cfg, ptPath, mdPath, jsonPath); err != nil {
			t.Fatalf("tooldocs.WriteFiles: %v", err)
		}
	}

	tooldocs.AssertUpToDate(t, mod, cfg, ptPath, mdPath, jsonPath)
}
