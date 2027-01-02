package meetmcp_test

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/promovaweb/go-sdk/connectors/composio"
	"github.com/promovaweb/go-sdk/runtime/mcp/mcptest"
	"github.com/promovaweb/go-sdk/runtime/mcp/tooldocs"
	meetmcp "github.com/promovaweb/go-sdk/connectors/composio/google-meet/mcp"
)

// TestToolDocsUpToDate validates mcp/docs/tools.pt.json against the real
// Google Meet MCP module, verifies that every confirmation_example matches the
// live preview produced by mcptest.RecordPreviews, and checks that
// mcp/docs/tools.md and mcp/docs/tools.json are completely up to date. Set
// UPDATE_TOOLDOCS=1 to refresh recorded previews and regenerate both files.
func TestToolDocsUpToDate(t *testing.T) {
	t.Parallel()

	fake := newFakeMeetServer()
	defer fake.Close()

	reg := meetmcp.NewAccountRegistry(meetmcp.WithCustomHosts())
	if err := reg.Register("local", meetmcp.Account{
		Alias:              "trabalho",
		Label:              "Meet Trabalho",
		APIKey:             composio.NewSecret("ak_local_test"),
		UserID:             "user_alice",
		ConnectedAccountID: "ca_alice_meet",
		BaseURL:            fake.URL(),
	}); err != nil {
		t.Fatalf("Register: %v", err)
	}

	mod := meetmcp.Module(
		reg,
		meetmcp.WithSpacesWrite(),
		meetmcp.WithConferenceControl(),
	)
	cfg := tooldocs.Config{
		Version:     meetmcp.Version,
		Title:       "Ferramentas MCP do Google Meet pelo Composio",
		Description: "Referência completa das ferramentas MCP para consultar reuniões, salas, participantes, transcrições, gravações e notas inteligentes, criar ou alterar salas e encerrar conferências ativas no Google Meet via Composio.", //nolint:misspell // Portuguese text
	}

	samples := map[string]mcptest.PreviewSample{
		"create_space": {
			Account: "trabalho",
			Arguments: map[string]any{
				"access_type":        "OPEN",
				"entry_point_access": "ALL",
				"moderation":         "ON",
			},
		},
		"update_space": {
			Account: "trabalho",
			Arguments: map[string]any{
				"space_name":  "spaces/spc-100",
				"access_type": "OPEN",
				"moderation":  "OFF",
			},
		},
		"end_active_conference": {
			Account: "trabalho",
			Arguments: map[string]any{
				"space_name": "spaces/spc-100",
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
