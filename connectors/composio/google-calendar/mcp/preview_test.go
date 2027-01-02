package calendarmcp_test

import (
	"context"
	"testing"

	"github.com/promovaweb/go-sdk/connectors/composio"
	"github.com/promovaweb/go-sdk/runtime/mcp/mcptest"
	calendarmcp "github.com/promovaweb/go-sdk/connectors/composio/google-calendar/mcp"
)

// TestPreviewCoversInputSchema verifies that every write/delete tool's
// confirmation preview covers every field in its input schema.
func TestPreviewCoversInputSchema(t *testing.T) {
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

	mcptest.AssertPreviewCoversInputSchema(context.Background(), t, mod, mcptest.PreviewCoverageConfig{
		Variants: map[string][]mcptest.PreviewVariant{
			"create_event": {{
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
					"recurrence":   []any{"RRULE:FREQ=WEEKLY;COUNT=4"},
					"send_updates": "all",
				},
				AlternateArguments: map[string]any{"summary": "Outro Evento"},
				Expect: map[string]string{
					"calendar_id":  "primary",
					"summary":      "Revisão Trimestral",
					"description":  "Revisar metas do trimestre.",
					"location":     "Sala 3",
					"start_time":   "2027-01-04T16:00:00-03:00",
					"end_time":     "2027-01-04T17:00:00-03:00",
					"timezone":     "America/Sao_Paulo",
					"attendees":    "bob@example.com",
					"recurrence":   "RRULE:FREQ=WEEKLY;COUNT=4",
					"send_updates": "all",
				},
			}},
			"update_event": {{
				Account: "trabalho",
				Arguments: map[string]any{
					"calendar_id":  "primary",
					"event_id":     "evt_1",
					"summary":      "Alinhamento Semanal Atualizado",
					"description":  "Nova pauta.",
					"location":     "Sala 5",
					"start_time":   "2027-01-04T16:00:00-03:00",
					"end_time":     "2027-01-04T17:00:00-03:00",
					"timezone":     "America/Sao_Paulo",
					"attendees":    []any{"bob@example.com", "dave@example.com"},
					"recurrence":   []any{"RRULE:FREQ=WEEKLY;COUNT=2"},
					"send_updates": "all",
				},
				AlternateArguments: map[string]any{"summary": "Outro Alinhamento"},
				Expect: map[string]string{
					"calendar_id":  "primary",
					"event_id":     "evt_1",
					"summary":      "Alinhamento Semanal Atualizado",
					"description":  "Nova pauta.",
					"location":     "Sala 5",
					"start_time":   "2027-01-04T16:00:00-03:00",
					"end_time":     "2027-01-04T17:00:00-03:00",
					"timezone":     "America/Sao_Paulo",
					"attendees":    "dave@example.com",
					"recurrence":   "RRULE:FREQ=WEEKLY;COUNT=2",
					"send_updates": "all",
				},
			}},
			"cancel_event": {{
				Account: "trabalho",
				Arguments: map[string]any{
					"calendar_id":  "primary",
					"event_id":     "evt_1",
					"send_updates": "all",
				},
				Expect: map[string]string{
					"calendar_id":  "primary",
					"event_id":     "evt_1",
					"send_updates": "all",
				},
			}},
			"rsvp_event": {{
				Account: "trabalho",
				Arguments: map[string]any{
					"calendar_id": "primary",
					"event_id":    "evt_2",
					"response":    "accepted",
				},
				AlternateArguments: map[string]any{"response": "declined"},
				Expect: map[string]string{
					"calendar_id": "primary",
					"event_id":    "evt_2",
					"response":    "accepted",
				},
			}},
		},
	})
}
