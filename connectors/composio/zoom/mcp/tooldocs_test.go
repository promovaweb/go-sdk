package zoommcp

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/promovaweb/go-sdk/connectors/composio"
	"github.com/promovaweb/go-sdk/runtime/mcp/mcptest"
	"github.com/promovaweb/go-sdk/runtime/mcp/tooldocs"
)

// TestToolDocsUpToDate validates mcp/docs/tools.pt.json against the real Zoom
// MCP module, verifies that every confirmation_example matches the live preview
// produced by mcptest.RecordPreviews, and checks that mcp/docs/tools.md and
// mcp/docs/tools.json are completely up to date. Set UPDATE_TOOLDOCS=1 to
// refresh recorded previews and regenerate both files.
func TestToolDocsUpToDate(t *testing.T) {
	t.Parallel()

	fake := newFakeComposioZoom(t)

	reg := NewAccountRegistry(WithCustomHosts())
	if err := reg.Register("local", Account{
		Alias:              "trabalho",
		Label:              "Zoom Equipe",
		APIKey:             composio.NewSecret("test-composio-key-123456"),
		UserID:             "usr_alice",
		ConnectedAccountID: "ca_zoom_1",
		BaseURL:            fake.srv.URL,
	}); err != nil {
		t.Fatalf("Register: %v", err)
	}

	mod := Module(
		reg,
		WithCustomHosts(),
		WithCreateMeeting(),
		WithCancelMeeting(),
		WithDeleteRecordings(),
	)
	cfg := tooldocs.Config{
		Version:     Version,
		Title:       "Ferramentas MCP do Zoom pelo Composio",
		Description: "Referência completa das ferramentas MCP para consulta de reuniões, gravações, transcrições, participantes e ações protegidas por confirmação no Zoom via Composio.", //nolint:misspell // Portuguese text
	}

	samples := map[string]mcptest.PreviewSample{
		"update_meeting": {
			Account: "trabalho",
			Arguments: map[string]any{
				"meeting_id": "98765432101",
				"topic":      "Revisão Trimestral de Produto",
				"duration":   45,
			},
		},
		"add_meeting_registrant": {
			Account: "trabalho",
			Arguments: map[string]any{
				"meeting_id": "98765432101",
				"first_name": "Carla",
				"last_name":  "Mendes",
				"email":      "carla@example.com",
				"org":        "Promovaweb",
			},
		},
		"create_meeting": {
			Account: "trabalho",
			Arguments: map[string]any{
				"topic":      "Kickoff da Nova Sprint",
				"start_time": "2027-01-20T14:00:00Z",
				"duration":   45,
				"timezone":   "America/Sao_Paulo",
				"agenda":     "Alinhamento de entregas e prioridades da semana.",
				"type":       2,
			},
		},
		"cancel_meeting": {
			Account: "trabalho",
			Arguments: map[string]any{
				"meeting_id":              "98765432101",
				"cancel_meeting_reminder": true,
				"schedule_for_reminder":   false,
			},
		},
		"delete_meeting_recordings": {
			Account: "trabalho",
			Arguments: map[string]any{
				"meeting_id": "98765432101",
				"action":     "trash",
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
