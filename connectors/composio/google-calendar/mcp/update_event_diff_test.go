package calendarmcp_test

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/promovaweb/go-sdk/connectors/composio"
	sdkmcp "github.com/promovaweb/go-sdk/runtime/mcp"
	"github.com/promovaweb/go-sdk/runtime/mcp/mcptest"
	calendarmcp "github.com/promovaweb/go-sdk/connectors/composio/google-calendar/mcp"
)

// TestUpdateEventDiffTimezoneAndAttendees verifies R8: update_event previews
// only requested fields with before/after (including current description),
// splits attendee changes into added/removed/unchanged with cancellation email
// notice and count, rejects no-op updates, preserves non-default timezones,
// validates partial start/end order against the existing event, and rejects
// confirmation when the attendee list changes between preview and confirm.
func TestUpdateEventDiffTimezoneAndAttendees(t *testing.T) {
	t.Parallel()

	fake := newFakeCalendarServer()
	defer fake.Close()

	fake.mu.Lock()
	fake.events["evt_ny"] = map[string]any{
		"id":          "evt_ny",
		"summary":     "Board Sync NY",
		"description": "Pauta atual da diretoria",
		"location":    "Sala NY",
		"status":      "confirmed",
		"start": map[string]any{
			"dateTime": "2027-01-04T10:00:00-05:00",
			"timeZone": "America/New_York",
		},
		"end": map[string]any{
			"dateTime": "2027-01-04T11:00:00-05:00",
			"timeZone": "America/New_York",
		},
		"attendees": []map[string]any{
			{"email": "alice@example.com", "responseStatus": "accepted"},
			{"email": "bob@example.com", "responseStatus": "accepted"},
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

	// 1. No-op update (no fields to change) must be refused.
	noOpTxt, noOpErr := callToolText(t, h, "gcal_update_event", map[string]any{
		"account":  "trabalho",
		"event_id": "evt_ny",
	})
	if !noOpErr || !strings.Contains(noOpTxt, "at least one field") {
		t.Fatalf("expected invalid_arguments for no-op update, isError=%v out=%s", noOpErr, noOpTxt)
	}

	// 2. Partial start_time >= current end_time must be refused in preview.
	badStartTxt, badStartErr := callToolText(t, h, "gcal_update_event", map[string]any{
		"account":    "trabalho",
		"event_id":   "evt_ny",
		"start_time": "2027-01-04T11:30:00-05:00",
	})
	if !badStartErr || !strings.Contains(badStartTxt, "before the event's current end_time") {
		t.Fatalf("expected start_time order error, isError=%v out=%s", badStartErr, badStartTxt)
	}

	// 3. Partial end_time <= current start_time must be refused in preview.
	badEndTxt, badEndErr := callToolText(t, h, "gcal_update_event", map[string]any{
		"account":  "trabalho",
		"event_id": "evt_ny",
		"end_time": "2027-01-04T09:30:00-05:00",
	})
	if !badEndErr || !strings.Contains(badEndTxt, "after the event's current start_time") {
		t.Fatalf("expected end_time order error, isError=%v out=%s", badEndErr, badEndTxt)
	}

	// 4. Changing only summary on an America/New_York event:
	// - preview shows ONLY Title before -> after (no "New location", no "New description", no "Timezone:")
	// - confirmed patch does NOT send timezone="America/Sao_Paulo".
	prevTxt, prevErr := callToolText(t, h, "gcal_update_event", map[string]any{
		"account":  "trabalho",
		"event_id": "evt_ny",
		"summary":  "Board Sync NY v2",
	})
	if prevErr {
		t.Fatalf("summary-only preview failed: out=%s", prevTxt)
	}
	var tokResp struct {
		ConfirmToken  string `json:"confirm_token"`
		PromptSummary string `json:"prompt_summary"`
	}
	if uErr := json.Unmarshal([]byte(prevTxt), &tokResp); uErr != nil || tokResp.ConfirmToken == "" {
		t.Fatalf("expected confirm_token: %s", prevTxt)
	}
	if !strings.Contains(tokResp.PromptSummary, `Title: "Board Sync NY" -> "Board Sync NY v2"`) {
		t.Fatalf("expected before -> after title in preview, got: %s", tokResp.PromptSummary)
	}
	for _, forbidden := range []string{"New title:", "Location:", "Start time:", "End time:", "Timezone:", "Current description", "New description", "America/Sao_Paulo"} {
		if strings.Contains(tokResp.PromptSummary, forbidden) {
			t.Fatalf("unexpected unrequested field %q in summary-only preview: %s", forbidden, tokResp.PromptSummary)
		}
	}
	confTxt, confErr := callToolText(t, h, "gcal_update_event", map[string]any{
		"account":       "trabalho",
		"event_id":      "evt_ny",
		"summary":       "Board Sync NY v2",
		"confirm_token": tokResp.ConfirmToken,
	})
	if confErr {
		t.Fatalf("summary-only confirm failed: out=%s", confTxt)
	}
	fake.mu.Lock()
	var patchArgs map[string]any
	for _, c := range fake.executedCalls {
		if c.Slug == "GOOGLECALENDAR_PATCH_EVENT" {
			patchArgs = c.Arguments
		}
	}
	fake.mu.Unlock()
	if patchArgs == nil {
		t.Fatal("expected GOOGLECALENDAR_PATCH_EVENT to be executed")
	}
	if tzVal, ok := patchArgs["timezone"]; ok && tzVal != "" {
		t.Fatalf("expected timezone to be omitted when not requested, got %q", tzVal)
	}

	// 5. Updating description + attendees shows current/new description AND
	// 3 attendee lists (added, removed with cancellation notice, unchanged)
	// with total email count including removed attendees.
	attTxt, attErr := callToolText(t, h, "gcal_update_event", map[string]any{
		"account":     "trabalho",
		"event_id":    "evt_ny",
		"description": "Nova pauta revisada",
		"attendees":   []any{"alice@example.com", "carol@example.com"},
	})
	if attErr {
		t.Fatalf("attendees+description preview failed: out=%s", attTxt)
	}
	for _, want := range []string{
		"Current description",
		"Pauta atual da diretoria",
		"New description",
		"Nova pauta revisada",
		"Attendees added",
		"carol@example.com",
		"Attendees removed (will receive cancellation)",
		"bob@example.com",
		"Attendees unchanged",
		"alice@example.com",
		"notifications to 3 attendee(s) (including cancellation emails to 1 removed attendee(s))",
	} {
		if !strings.Contains(attTxt, want) {
			t.Fatalf("expected %q in attendees+description preview, got: %s", want, attTxt)
		}
	}

	// 6. AssertRejectsChangedPreview when attendee list changes between preview and confirmation.
	beforeCount := fake.countCalls("GOOGLECALENDAR_PATCH_EVENT")
	mcptest.AssertRejectsChangedPreview(ctx, t, srv, mcptest.ChangedPreviewConfig{
		Tool: "gcal_update_event",
		Arguments: map[string]any{
			"account":   "trabalho",
			"event_id":  "evt_ny",
			"attendees": []any{"alice@example.com", "carol@example.com"},
		},
		Mutate: func() {
			fake.mu.Lock()
			defer fake.mu.Unlock()
			fake.events["evt_ny"]["attendees"] = []map[string]any{
				{"email": "alice@example.com", "responseStatus": "accepted"},
				{"email": "bob@example.com", "responseStatus": "accepted"},
				{"email": "dave@example.com", "responseStatus": "needsAction"},
			}
		},
		VerifyNotExecuted: func() {
			if got := fake.countCalls("GOOGLECALENDAR_PATCH_EVENT"); got != beforeCount {
				t.Fatalf("expected no additional PATCH_EVENT calls after attendee list changed, before=%d got=%d", beforeCount, got)
			}
		},
	})
}
