package calendarmcp_test

import (
	"context"
	"testing"

	"github.com/promovaweb/go-sdk/connectors/composio"
	sdkmcp "github.com/promovaweb/go-sdk/runtime/mcp"
	"github.com/promovaweb/go-sdk/runtime/mcp/mcptest"
	calendarmcp "github.com/promovaweb/go-sdk/connectors/composio/google-calendar/mcp"
)

// TestRejectsChangedPreview verifies that update_event, cancel_event, and
// rsvp_event refuse execution when the underlying event changes between
// preview and confirmation.
func TestRejectsChangedPreview(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name      string
		tool      string
		slug      string
		eventID   string
		arguments map[string]any
	}{
		{
			name:    "update_event",
			tool:    "gcal_update_event",
			slug:    "GOOGLECALENDAR_PATCH_EVENT",
			eventID: "evt_1",
			arguments: map[string]any{
				"account":  "trabalho",
				"event_id": "evt_1",
				"summary":  "Novo Título",
			},
		},
		{
			name:    "cancel_event",
			tool:    "gcal_cancel_event",
			slug:    "GOOGLECALENDAR_DELETE_EVENT",
			eventID: "evt_1",
			arguments: map[string]any{
				"account":  "trabalho",
				"event_id": "evt_1",
			},
		},
		{
			name:    "rsvp_event",
			tool:    "gcal_rsvp_event",
			slug:    "GOOGLECALENDAR_PATCH_EVENT",
			eventID: "evt_2",
			arguments: map[string]any{
				"account":  "trabalho",
				"event_id": "evt_2",
				"response": "accepted",
			},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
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

			srv, err := calendarmcp.NewServer(
				reg,
				[]sdkmcp.Option{
					sdkmcp.AllowWrite(),
					sdkmcp.AllowDelete(),
					sdkmcp.WithGroups("events_write"),
				},
				calendarmcp.WithClock(fixedClock),
				calendarmcp.WithEventWrite(),
			)
			if err != nil {
				t.Fatalf("NewServer: %v", err)
			}

			mcptest.AssertRejectsChangedPreview(context.Background(), t, srv, mcptest.ChangedPreviewConfig{
				Tool:      tc.tool,
				Arguments: tc.arguments,
				Mutate: func() {
					fake.mu.Lock()
					defer fake.mu.Unlock()
					fake.events[tc.eventID]["summary"] = "Evento alterado por terceiro"
				},
				VerifyNotExecuted: func() {
					if got := fake.countCalls(tc.slug); got != 0 {
						t.Fatalf("expected 0 calls to %s after changed preview, got %d", tc.slug, got)
					}
				},
			})
		})
	}
}

// TestElicitationShowsFullPreview verifies via go-sdk-mcp v0.3.1's
// mcptest.AssertElicitationShowsFullPreview that every sensitive write/delete
// tool displays the full preview (attendees, timezone, recurrence, scope,
// notifications) inside the MCP Elicitation prompt without truncation.
func TestElicitationShowsFullPreview(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name     string
		tool     string
		slug     string
		args     map[string]any
		expected []string
	}{
		{
			name: "create_event",
			tool: "gcal_create_event",
			slug: "GOOGLECALENDAR_CREATE_EVENT",
			args: map[string]any{
				"account":      "trabalho",
				"calendar_id":  "primary",
				"summary":      "Comitê Estratégico",
				"description":  "Linha 1 da pauta\nLinha 2 final crítica",
				"location":     "Auditório Central",
				"start_time":   "2027-01-04T16:00:00-03:00",
				"end_time":     "2027-01-04T17:00:00-03:00",
				"timezone":     "America/Sao_Paulo",
				"attendees":    []any{"bob@example.com", "carol@example.com", "diretoria@external.org"},
				"recurrence":   []any{"RRULE:FREQ=WEEKLY;COUNT=4"},
				"send_updates": "all",
			},
			expected: []string{
				"Comitê Estratégico",
				"Linha 2 final crítica",
				"bob@example.com",
				"carol@example.com",
				"diretoria@external.org",
				"America/Sao_Paulo",
				"RRULE:FREQ=WEEKLY;COUNT=4",
				"all",
			},
		},
		{
			name: "update_event",
			tool: "gcal_update_event",
			slug: "GOOGLECALENDAR_PATCH_EVENT",
			args: map[string]any{
				"account":      "trabalho",
				"event_id":     "evt_rec",
				"summary":      "Daily Engenharia Novo Horário",
				"attendees":    []any{"bob@example.com", "novo@external.org"},
				"send_updates": "all",
			},
			expected: []string{
				"evt_rec",
				"Daily Engenharia Novo Horário",
				"novo@external.org",
				"all",
			},
		},
		{
			name: "cancel_event",
			tool: "gcal_cancel_event",
			slug: "GOOGLECALENDAR_DELETE_EVENT",
			args: map[string]any{
				"account":      "trabalho",
				"event_id":     "evt_rec",
				"send_updates": "all",
			},
			expected: []string{
				"evt_rec",
				"Daily Engenharia",
				"bob@example.com",
				"all",
			},
		},
		{
			name: "rsvp_event",
			tool: "gcal_rsvp_event",
			slug: "GOOGLECALENDAR_PATCH_EVENT",
			args: map[string]any{
				"account":  "trabalho",
				"event_id": "evt_2",
				"response": "declined",
			},
			expected: []string{
				"evt_2",
				"Revisão de Arquitetura",
				"declined",
			},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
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

			srv, err := calendarmcp.NewServer(
				reg,
				[]sdkmcp.Option{
					sdkmcp.AllowWrite(),
					sdkmcp.AllowDelete(),
					sdkmcp.WithGroups("events_write"),
				},
				calendarmcp.WithClock(fixedClock),
				calendarmcp.WithEventWrite(),
			)
			if err != nil {
				t.Fatalf("NewServer: %v", err)
			}

			mcptest.AssertElicitationShowsFullPreview(context.Background(), t, srv, mcptest.FullElicitationConfig{
				Tool:               tc.tool,
				Arguments:          tc.args,
				ExpectedSubstrings: tc.expected,
				VerifyNotExecuted: func() {
					if got := fake.countCalls(tc.slug); got != 0 {
						t.Fatalf("expected 0 calls to %s after declined elicitation, got %d", tc.slug, got)
					}
				},
			})
		})
	}
}
