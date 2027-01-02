package calendarmcp_test

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/promovaweb/go-sdk/connectors/composio"
	"github.com/promovaweb/go-sdk/runtime/mcp/mcptest"
	"github.com/promovaweb/go-sdk/runtime/mcp/tooldocs"
	calendarmcp "github.com/promovaweb/go-sdk/connectors/composio/google-calendar/mcp"
)

// TestToolDocsUpToDate validates mcp/docs/tools.pt.json against the real Google
// Calendar MCP module, verifies that every confirmation_example matches the
// live preview produced by mcptest.RecordPreviews, and checks that
// mcp/docs/tools.md and mcp/docs/tools.json are completely up to date. Set
// UPDATE_TOOLDOCS=1 to refresh recorded previews and regenerate both files.
func TestToolDocsUpToDate(t *testing.T) {
	t.Parallel()

	fake := newFakeCalendarServer()
	defer fake.Close()

	reg := calendarmcp.NewAccountRegistry(calendarmcp.WithCustomHosts())
	if err := reg.Register("local", calendarmcp.Account{
		Alias:              "trabalho",
		Label:              "Agenda Trabalho",
		APIKey:             composio.NewSecret("ak_local_test"),
		UserID:             "user_alice",
		ConnectedAccountID: "ca_alice_gcal",
		BaseURL:            fake.URL(),
	}); err != nil {
		t.Fatalf("Register: %v", err)
	}

	mod := calendarmcp.Module(
		reg,
		calendarmcp.WithClock(fixedClock),
		calendarmcp.WithEventWrite(),
	)
	cfg := tooldocs.Config{
		Version:     calendarmcp.Version,
		Title:       "Ferramentas MCP do Google Calendar pelo Composio",
		Description: "Referência completa das ferramentas MCP para consultar agendas, eventos, conflitos, horários livres, convites pendentes e gerenciar eventos no Google Calendar via Composio.",
	}

	samples := map[string]mcptest.PreviewSample{
		"create_event": {
			Account: "trabalho",
			Arguments: map[string]any{
				"calendar_id":  "primary",
				"summary":      "Revisão Trimestral",
				"description":  "Revisar metas do trimestre.",
				"location":     "Sala 3",
				"start_time":   "2027-01-04T16:00:00-03:00",
				"end_time":     "2027-01-04T17:00:00-03:00",
				"timezone":     "America/Sao_Paulo",
				"attendees":    []any{"bob@example.com", "carol@example.com"},
				"send_updates": "all",
			},
		},
		"update_event": {
			Account: "trabalho",
			Arguments: map[string]any{
				"calendar_id": "primary",
				"event_id":    "evt_1",
				"summary":     "Alinhamento Semanal Atualizado",
				"location":    "Sala 5",
			},
		},
		"cancel_event": {
			Account: "trabalho",
			Arguments: map[string]any{
				"calendar_id":  "primary",
				"event_id":     "evt_1",
				"send_updates": "all",
			},
		},
		"rsvp_event": {
			Account: "trabalho",
			Arguments: map[string]any{
				"calendar_id": "primary",
				"event_id":    "evt_2",
				"response":    "accepted",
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
