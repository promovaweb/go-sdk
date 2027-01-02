package calendarmcp_test

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"testing"

	"github.com/promovaweb/go-sdk/connectors/composio"
	sdkmcp "github.com/promovaweb/go-sdk/runtime/mcp"
	"github.com/promovaweb/go-sdk/runtime/mcp/mcptest"
	calendarmcp "github.com/promovaweb/go-sdk/connectors/composio/google-calendar/mcp"
)

// TestCalendarNameSharingAndUserRoleGuards verifies R9:
// - create/update/cancel/rsvp previews resolve calendar name and warn on shared/public calendars (or warn when unreadable)
// - update_event refuses events organized by another person when guestsCanModify is false, and warns when true
// - cancel_event refuses already-cancelled events and warns of local-only effect on events organized by another person
// - rsvp_event displays current -> new RSVP response and refuses when caller is not an attendee.
func TestCalendarNameSharingAndUserRoleGuards(t *testing.T) {
	t.Parallel()

	fake := newFakeCalendarServer()
	defer fake.Close()

	fake.mu.Lock()
	fake.calendars = append(fake.calendars, map[string]any{
		"id":         "public@group.calendar.google.com",
		"summary":    "Eventos Públicos",
		"accessRole": "owner",
		"primary":    false,
		"public":     true,
	})
	fake.events["evt_cancelled"] = map[string]any{
		"id":        "evt_cancelled",
		"status":    "cancelled",
		"summary":   "Reunião Cancelada",
		"start":     map[string]any{"dateTime": "2027-01-04T14:00:00-03:00", "timeZone": "America/Sao_Paulo"},
		"end":       map[string]any{"dateTime": "2027-01-04T15:00:00-03:00", "timeZone": "America/Sao_Paulo"},
		"organizer": map[string]any{"email": "alice@example.com", "self": true},
	}
	fake.events["evt_other_editable"] = map[string]any{
		"id":              "evt_other_editable",
		"status":          "confirmed",
		"summary":         "Workshop Aberto",
		"start":           map[string]any{"dateTime": "2027-01-04T14:00:00-03:00", "timeZone": "America/Sao_Paulo"},
		"end":             map[string]any{"dateTime": "2027-01-04T15:00:00-03:00", "timeZone": "America/Sao_Paulo"},
		"organizer":       map[string]any{"email": "carol@example.com", "displayName": "Carol"},
		"guestsCanModify": true,
		"attendees": []map[string]any{
			{"email": "alice@example.com", "self": true, "responseStatus": "accepted"},
			{"email": "carol@example.com", "responseStatus": "accepted"},
		},
	}
	fake.events["evt_not_invited"] = map[string]any{
		"id":        "evt_not_invited",
		"status":    "confirmed",
		"summary":   "Reunião de Outro Time",
		"start":     map[string]any{"dateTime": "2027-01-04T16:00:00-03:00", "timeZone": "America/Sao_Paulo"},
		"end":       map[string]any{"dateTime": "2027-01-04T17:00:00-03:00", "timeZone": "America/Sao_Paulo"},
		"organizer": map[string]any{"email": "carol@example.com", "displayName": "Carol"},
		"attendees": []map[string]any{
			{"email": "bob@example.com", "responseStatus": "accepted"},
		},
	}
	fake.events["evt_blank_rsvp"] = map[string]any{
		"id":        "evt_blank_rsvp",
		"status":    "confirmed",
		"summary":   "Convite Sem Status",
		"start":     map[string]any{"dateTime": "2027-01-04T16:00:00-03:00", "timeZone": "America/Sao_Paulo"},
		"end":       map[string]any{"dateTime": "2027-01-04T17:00:00-03:00", "timeZone": "America/Sao_Paulo"},
		"organizer": map[string]any{"email": "carol@example.com", "displayName": "Carol"},
		"attendees": []map[string]any{
			{"email": "alice@example.com", "self": true},
		},
	}
	fake.mu.Unlock()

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

	ctx := context.Background()
	h, err := mcptest.NewHarness(ctx, srv)
	if err != nil {
		t.Fatalf("NewHarness: %v", err)
	}
	defer func() { _ = h.Close() }()

	extractSummary := func(t *testing.T, raw string) string {
		t.Helper()
		var obj struct {
			PromptSummary string `json:"prompt_summary"`
		}
		if uErr := json.Unmarshal([]byte(raw), &obj); uErr != nil {
			t.Fatalf("unmarshal preview: %v (raw=%s)", uErr, raw)
		}
		return obj.PromptSummary
	}

	// 1. Primary calendar name appears on create/update/cancel.
	raw, isErr := callToolText(t, h, "gcal_create_event", map[string]any{
		"account":    "trabalho",
		"summary":    "Teste",
		"start_time": "2027-01-04T16:00:00-03:00",
		"end_time":   "2027-01-04T17:00:00-03:00",
	})
	if isErr || !strings.Contains(extractSummary(t, raw), `Calendar: "Agenda Principal" (primary)`) {
		t.Fatalf("expected primary calendar name, isErr=%v out=%s", isErr, raw)
	}

	// 2. Shared calendar shows name + SHARED warning.
	raw, isErr = callToolText(t, h, "gcal_create_event", map[string]any{
		"account":     "trabalho",
		"calendar_id": "team@group.calendar.google.com",
		"summary":     "Evento Compartilhado",
		"start_time":  "2027-01-04T16:00:00-03:00",
		"end_time":    "2027-01-04T17:00:00-03:00",
	})
	if isErr {
		t.Fatalf("shared calendar preview failed: %s", raw)
	}
	sum := extractSummary(t, raw)
	if !strings.Contains(sum, "Time Produto") || !strings.Contains(sum, "WARNING: This calendar is SHARED") {
		t.Fatalf("expected shared calendar warning, got: %s", sum)
	}

	// 3. Public calendar shows name + PUBLIC warning.
	raw, isErr = callToolText(t, h, "gcal_create_event", map[string]any{
		"account":     "trabalho",
		"calendar_id": "public@group.calendar.google.com",
		"summary":     "Evento Publico",
		"start_time":  "2027-01-04T16:00:00-03:00",
		"end_time":    "2027-01-04T17:00:00-03:00",
	})
	if isErr {
		t.Fatalf("public calendar preview failed: %s", raw)
	}
	sum = extractSummary(t, raw)
	if !strings.Contains(sum, "Eventos Públicos") || !strings.Contains(sum, "WARNING: This calendar is PUBLIC") {
		t.Fatalf("expected public calendar warning, got: %s", sum)
	}

	// 4. Unreadable calendar list emits explicit "could not read calendar name or sharing status".
	fake.mu.Lock()
	fake.slugErrors["GOOGLECALENDAR_LIST_CALENDARS"] = http.StatusInternalServerError
	fake.mu.Unlock()
	raw, isErr = callToolText(t, h, "gcal_cancel_event", map[string]any{
		"account":  "trabalho",
		"event_id": "evt_1",
	})
	fake.mu.Lock()
	delete(fake.slugErrors, "GOOGLECALENDAR_LIST_CALENDARS")
	fake.mu.Unlock()
	if isErr || !strings.Contains(extractSummary(t, raw), "could not read calendar name or sharing status") {
		t.Fatalf("expected unreadable calendar warning, isErr=%v out=%s", isErr, raw)
	}

	// 5. update_event on event organized by another person WITHOUT guestsCanModify is refused.
	raw, isErr = callToolText(t, h, "gcal_update_event", map[string]any{
		"account":  "trabalho",
		"event_id": "evt_2",
		"summary":  "Tentando editar evento de terceiro",
	})
	if !isErr || !strings.Contains(raw, "organized by carol@example.com and guests cannot modify") {
		t.Fatalf("expected refusal when editing another organizer's event, isErr=%v out=%s", isErr, raw)
	}

	// 6. update_event on event organized by another person WITH guestsCanModify warns clearly.
	raw, isErr = callToolText(t, h, "gcal_update_event", map[string]any{
		"account":  "trabalho",
		"event_id": "evt_other_editable",
		"summary":  "Workshop Editado",
	})
	if isErr || !strings.Contains(extractSummary(t, raw), "guestsCanModify is enabled") {
		t.Fatalf("expected guestsCanModify warning, isErr=%v out=%s", isErr, raw)
	}

	// 7. cancel_event on event organized by another person warns of local-only effect.
	raw, isErr = callToolText(t, h, "gcal_cancel_event", map[string]any{
		"account":  "trabalho",
		"event_id": "evt_2",
	})
	if isErr {
		t.Fatalf("cancel_event on other organizer's event failed: %s", raw)
	}
	sum = extractSummary(t, raw)
	if !strings.Contains(sum, "does NOT cancel the meeting for the organizer or other attendees") {
		t.Fatalf("expected local-only warning on cancel_event, got: %s", sum)
	}

	// 8. cancel_event on already-cancelled event is refused.
	raw, isErr = callToolText(t, h, "gcal_cancel_event", map[string]any{
		"account":  "trabalho",
		"event_id": "evt_cancelled",
	})
	if !isErr || !strings.Contains(raw, "already cancelled") {
		t.Fatalf("expected refusal on already-cancelled event, isErr=%v out=%s", isErr, raw)
	}

	// 9. rsvp_event displays current -> new response (both explicit and blank->needsAction).
	raw, isErr = callToolText(t, h, "gcal_rsvp_event", map[string]any{
		"account":  "trabalho",
		"event_id": "evt_2",
		"response": "accepted",
	})
	if isErr || !strings.Contains(extractSummary(t, raw), "RSVP response: needsAction -> accepted") {
		t.Fatalf("expected current -> new RSVP in preview, isErr=%v out=%s", isErr, raw)
	}
	raw, isErr = callToolText(t, h, "gcal_rsvp_event", map[string]any{
		"account":  "trabalho",
		"event_id": "evt_blank_rsvp",
		"response": "tentative",
	})
	if isErr || !strings.Contains(extractSummary(t, raw), "RSVP response: needsAction -> tentative") {
		t.Fatalf("expected needsAction fallback -> tentative in preview, isErr=%v out=%s", isErr, raw)
	}

	// 10. rsvp_event when authenticated user is NOT listed as an attendee is refused.
	raw, isErr = callToolText(t, h, "gcal_rsvp_event", map[string]any{
		"account":  "trabalho",
		"event_id": "evt_not_invited",
		"response": "declined",
	})
	if !isErr || !strings.Contains(raw, "not listed as an attendee") {
		t.Fatalf("expected non-attendee refusal in rsvp_event, isErr=%v out=%s", isErr, raw)
	}
}
