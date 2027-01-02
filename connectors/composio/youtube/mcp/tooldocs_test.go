package youtubemcp_test

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/promovaweb/go-sdk/connectors/composio"
	"github.com/promovaweb/go-sdk/runtime/mcp/mcptest"
	"github.com/promovaweb/go-sdk/runtime/mcp/tooldocs"
	youtubemcp "github.com/promovaweb/go-sdk/connectors/composio/youtube/mcp"
)

// TestToolDocsUpToDate validates mcp/docs/tools.pt.json against the real
// YouTube MCP module, verifies that every confirmation_example matches the
// live preview produced by mcptest.RecordPreviews, and checks that
// mcp/docs/tools.md and mcp/docs/tools.json are completely up to date. Set
// UPDATE_TOOLDOCS=1 to refresh recorded previews and regenerate both files.
func TestToolDocsUpToDate(t *testing.T) {
	t.Parallel()

	fake := newFakeYouTubeServer()
	defer fake.Close()

	reg := youtubemcp.NewAccountRegistry(youtubemcp.WithCustomHosts())
	if err := reg.Register("local", youtubemcp.Account{
		Alias:              "canal",
		Label:              "Canal Principal",
		APIKey:             composio.NewSecret("ak_local_test"),
		UserID:             "user_alice",
		ConnectedAccountID: "ca_alice_yt",
		BaseURL:            fake.URL(),
	}); err != nil {
		t.Fatalf("Register: %v", err)
	}

	mod := youtubemcp.Module(
		reg,
		youtubemcp.WithPublish(),
		youtubemcp.WithComments(),
		youtubemcp.WithDelete(),
	)
	cfg := tooldocs.Config{
		Version:     youtubemcp.Version,
		Title:       "Ferramentas MCP do YouTube pelo Composio",
		Description: "Referência completa das ferramentas MCP para leitura de canal, vídeos, playlists, comentários, analytics, legendas e gerenciamento protegido do YouTube via Composio.",
	}

	samples := map[string]mcptest.PreviewSample{
		"create_playlist": {
			Account: "canal",
			Arguments: map[string]any{
				"title":          "Série MCP em Go",
				"description":    "Aulas sobre servidores MCP",
				"privacy_status": "private",
			},
		},
		"update_playlist": {
			Account: "canal",
			Arguments: map[string]any{
				"playlist_id": "PL_001",
				"title":       "Série Go SDK Atualizada",
			},
		},
		"add_video_to_playlist": {
			Account: "canal",
			Arguments: map[string]any{
				"playlist_id": "PL_001",
				"video_id":    "vid_001",
			},
		},
		"update_video_metadata": {
			Account: "canal",
			Arguments: map[string]any{
				"video_id": "vid_001",
				"title":    "SDKs em Go na Prática (Atualizado)",
			},
		},
		"set_video_privacy": {
			Account: "canal",
			Arguments: map[string]any{
				"video_id":       "vid_001",
				"privacy_status": "unlisted",
			},
		},
		"post_comment": {
			Account: "canal",
			Arguments: map[string]any{
				"video_id": "vid_001",
				"text":     "Excelente explicação!",
			},
		},
		"reply_comment": {
			Account: "canal",
			Arguments: map[string]any{
				"parent_id": "comment_001",
				"text":      "Obrigado pelo retorno!",
			},
		},
		"update_comment": {
			Account: "canal",
			Arguments: map[string]any{
				"comment_id": "comment_001",
				"text":       "Excelente aula atualizada!",
			},
		},
		"delete_video": {
			Account:   "canal",
			Arguments: map[string]any{"video_id": "vid_001"},
		},
		"delete_playlist": {
			Account:   "canal",
			Arguments: map[string]any{"playlist_id": "PL_001"},
		},
		"delete_playlist_item": {
			Account: "canal",
			Arguments: map[string]any{
				"playlist_id":      "PL_001",
				"playlist_item_id": "PLI_001",
			},
		},
		"delete_comment": {
			Account:   "canal",
			Arguments: map[string]any{"comment_id": "comment_001"},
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
