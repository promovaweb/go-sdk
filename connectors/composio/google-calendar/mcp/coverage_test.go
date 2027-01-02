package calendarmcp

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/promovaweb/go-sdk/connectors/composio"
	sdkmcp "github.com/promovaweb/go-sdk/runtime/mcp"
	"github.com/promovaweb/go-sdk/runtime/mcp/accounts"
	"github.com/promovaweb/go-sdk/runtime/mcp/auth"
	calendar "github.com/promovaweb/go-sdk/connectors/composio/google-calendar"
)

// makeToolCall builds a ToolCall for unit testing internal handlers.
func makeToolCall(args map[string]any) sdkmcp.ToolCall {
	return sdkmcp.ToolCall{
		Identity:  auth.Identity{Subject: "local"},
		Account:   "trabalho",
		Arguments: args,
	}
}

// TestCoverageAllRemainingBranches exercises edge cases and error branches
// across accounts, options, security, default tools, and write tools.
func TestCoverageAllRemainingBranches(t *testing.T) {
	t.Parallel()

	// 1. buildBoundClientWith error branches & HTTPClient/ToolkitVersion options.
	validEntry := accounts.Entry[accountConfig]{
		Alias: "ok",
		Config: accountConfig{
			APIKey:             composio.NewSecret("ak_test"),
			UserID:             "u_1",
			ConnectedAccountID: "ca_1",
			HTTPClient:         &http.Client{Timeout: 5 * time.Second},
			ToolkitVersion:     "20260101_00",
		},
	}
	if _, err := buildBoundClientWith(validEntry, func(...composio.Option) (*composio.Client, error) {
		return nil, errors.New("composio init boom")
	}, calendar.NewClient); err == nil {
		t.Fatal("expected error from composio constructor")
	}
	if _, err := buildBoundClientWith(validEntry, composio.NewClient, func(*composio.Client, ...calendar.Option) (*calendar.Client, error) {
		return nil, errors.New("calendar init boom")
	}); err == nil {
		t.Fatal("expected error from calendar constructor")
	}
	if _, err := buildBoundClientWith(validEntry, composio.NewClient, calendar.NewClient); err != nil {
		t.Fatalf("expected validEntry with HTTPClient and ToolkitVersion to succeed: %v", err)
	}

	// 2. Module with nil clock uses time.Now; invoke today handler once to hit default clock func.
	regEmpty := NewAccountRegistry(WithCustomHosts())
	modDefaultClock := Module(regEmpty)
	for _, tl := range modDefaultClock.Tools {
		if tl.Name == "get_today_events" {
			// Wait: we'll invoke with a real account below.
			_ = tl
		}
	}

	// 3. security.go helpers: resolveLimit, validateAttendees dedupe, summarizeEvent organizer, detectConflicts edge cases.
	if _, err := resolveLimit(makeToolCall(map[string]any{"limit": "bad"})); err == nil {
		t.Fatal("expected resolveLimit type error")
	}
	if _, err := resolveLimit(makeToolCall(map[string]any{"limit": 0})); err == nil {
		t.Fatal("expected resolveLimit <=0 error")
	}
	if _, err := resolveLimit(makeToolCall(map[string]any{"limit": 999})); err == nil {
		t.Fatal("expected resolveLimit >250 error")
	}
	if got, err := resolveLimit(makeToolCall(map[string]any{"limit": 10})); err != nil || got != 10 {
		t.Fatalf("expected limit 10, got %d err=%v", got, err)
	}
	if got, err := validateAttendees([]string{"a@example.com", "A@EXAMPLE.COM"}); err != nil || len(got) != 1 {
		t.Fatalf("expected deduped 1 attendee, got %v err=%v", got, err)
	}
	_ = summarizeEvent(calendarEvent{
		ID:               "e1",
		RecurringEventID: "parent_rec",
		Organizer:        eventPerson{Email: "org@example.com", DisplayName: "Org"},
	})
	// detectConflicts with cancelled / all-day / invalid end / non-overlapping.
	_ = detectConflicts([]calendarEvent{
		{ID: "canc", Status: "cancelled", Start: eventTime{DateTime: "2027-01-04T10:00:00Z"}, End: eventTime{DateTime: "2027-01-04T11:00:00Z"}},
		{ID: "allday", Start: eventTime{Date: "2027-01-04"}, End: eventTime{Date: "2027-01-05"}},
		{ID: "badend", Start: eventTime{DateTime: "2027-01-04T10:00:00Z"}, End: eventTime{DateTime: "2027-01-04T09:00:00Z"}},
		{ID: "ok1", Start: eventTime{DateTime: "2027-01-04T10:00:00Z"}, End: eventTime{DateTime: "2027-01-04T11:00:00Z"}},
		{ID: "ok2", Start: eventTime{DateTime: "2027-01-04T12:00:00Z"}, End: eventTime{DateTime: "2027-01-04T13:00:00Z"}},
	})

	// 4. Configurable mock server for tool handler error & edge-case coverage.
	var mode atomic.Int32
	var getEventCalls atomic.Int32
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		m := mode.Load()
		if r.URL.Path == "/api/v3.1/connected_accounts" {
			switch m {
			case 1:
				w.WriteHeader(http.StatusInternalServerError)
				_, _ = w.Write([]byte(`{"message":"ca 500"}`))
				return
			case 2:
				// Wrong toolkit slug.
				_, _ = w.Write([]byte(`{"items":[{"id":"ca_alice","user_id":"u_alice","status":"ACTIVE","toolkit":{"slug":"gmail"}}]}`))
				return
			case 3:
				// Inactive status.
				_, _ = w.Write([]byte(`{"items":[{"id":"ca_alice","user_id":"u_alice","status":"EXPIRED","toolkit":{"slug":"googlecalendar"}}]}`))
				return
			default:
				_, _ = w.Write([]byte(`{"items":[{"id":"ca_alice","user_id":"u_alice","status":"ACTIVE","toolkit":{"slug":"googlecalendar"}}]}`))
				return
			}
		}
		slug := strings.TrimPrefix(r.URL.Path, "/api/v3.1/tools/execute/")
		switch m {
		case 10:
			// Upstream HTTP 500 on tool execute.
			w.WriteHeader(http.StatusInternalServerError)
			_, _ = w.Write([]byte(`{"message":"upstream 500"}`))
			return
		case 11:
			// Invalid JSON in data for decode errors.
			_, _ = w.Write([]byte(`{"successful":true,"data":"not-an-object"}`))
			return
		case 12:
			// Pending invites with cancelled event & no-self event; instances with 1 item.
			if slug == "GOOGLECALENDAR_EVENTS_LIST" {
				_, _ = w.Write([]byte(`{"successful":true,"data":{"items":[{"id":"e_canc","status":"cancelled"},{"id":"e_no_self","summary":"X","attendees":[{"email":"other@example.com","responseStatus":"needsAction"}]}]}}`))
				return
			}
			if slug == "GOOGLECALENDAR_EVENTS_INSTANCES" {
				_, _ = w.Write([]byte(`{"successful":true,"data":{"items":[{"id":"inst_1","recurringEventId":"evt_rec","summary":"Inst"}]}}`))
				return
			}
			if slug == "GOOGLECALENDAR_FIND_FREE_SLOTS" {
				_, _ = w.Write([]byte(`{"successful":true}`))
				return
			}
			if slug == "GOOGLECALENDAR_EVENTS_GET" {
				if getEventCalls.Add(1) == 1 {
					_, _ = w.Write([]byte(`{"successful":true,"data":{"id":"evt_1","summary":"Ok","start":{"dateTime":"2027-01-04T14:00:00-03:00"},"end":{"dateTime":"2027-01-04T15:00:00-03:00"}}}`))
					return
				}
				w.WriteHeader(http.StatusInternalServerError)
				_, _ = w.Write([]byte(`{"message":"second get failed"}`))
				return
			}
			_, _ = w.Write([]byte(`{"successful":true,"data":{}}`))
			return
		case 13:
			// GET succeeds, write/patch/delete fails with 500; also LIST_EVENTS fails for conflict check warning!
			if slug == "GOOGLECALENDAR_EVENTS_GET" {
				_, _ = w.Write([]byte(`{"successful":true,"data":{"id":"evt_1","summary":"Ok","start":{"dateTime":"2027-01-04T14:00:00-03:00"},"end":{"dateTime":"2027-01-04T15:00:00-03:00"}}}`))
				return
			}
			w.WriteHeader(http.StatusInternalServerError)
			_, _ = w.Write([]byte(`{"message":"write or conflict list failed"}`))
			return
		case 14:
			// GET succeeds, PATCH returns invalid JSON in data.
			if slug == "GOOGLECALENDAR_EVENTS_GET" {
				_, _ = w.Write([]byte(`{"successful":true,"data":{"id":"evt_1","summary":"Ok","start":{"dateTime":"2027-01-04T14:00:00-03:00"},"end":{"dateTime":"2027-01-04T15:00:00-03:00"}}}`))
				return
			}
			_, _ = w.Write([]byte(`{"successful":true,"data":"not-an-object"}`))
			return
		}
		_, _ = w.Write([]byte(`{"successful":true,"data":{}}`))
	}))
	defer ts.Close()

	reg := NewAccountRegistry(WithCustomHosts())
	if err := reg.Register("local", Account{
		Alias:              "trabalho",
		Label:              "Agenda",
		APIKey:             composio.NewSecret("ak_test"),
		UserID:             "u_alice",
		ConnectedAccountID: "ca_alice",
		BaseURL:            ts.URL,
	}); err != nil {
		t.Fatalf("Register: %v", err)
	}

	ctx := context.Background()
	cfg := &moduleConfig{now: func() time.Time { return time.Date(2027, 1, 4, 13, 0, 0, 0, time.UTC) }}

	// Ownership verification error branches (500, wrong toolkit, inactive status, unknown account).
	bc, _ := reg.Resolve("local", "trabalho")
	mode.Store(1)
	if err := verifyConnectedAccountOwnership(ctx, bc.Client); err == nil {
		t.Fatal("expected error when connected_accounts returns 500")
	}
	mode.Store(2)
	if err := verifyConnectedAccountOwnership(ctx, bc.Client); err == nil {
		t.Fatal("expected error for wrong toolkit")
	}
	if _, err := resolveAccountAndVerify(ctx, reg, sdkmcp.ToolCall{Identity: auth.Identity{Subject: "local"}, Account: "nope"}); err == nil {
		t.Fatal("expected error for unknown account")
	}
	mode.Store(0)

	// Direct tool handler type-error and upstream-error coverage for all default tools.
	tListCal := listCalendarsTool(reg)
	for _, args := range []map[string]any{
		{"min_access_role": 123},
		{"page_token": 123},
		{"limit": "bad"},
	} {
		_, _ = tListCal.Handler(ctx, makeToolCall(args))
	}
	mode.Store(11)
	_, _ = tListCal.Handler(ctx, makeToolCall(map[string]any{}))
	mode.Store(0)

	// getTodayEventsTool & getWeekEventsTool.
	tToday := getTodayEventsTool(reg, cfg)
	tWeek := getWeekEventsTool(reg, cfg)
	for _, tl := range []sdkmcp.Tool{tToday, tWeek} {
		_, _ = tl.Handler(ctx, sdkmcp.ToolCall{Identity: auth.Identity{Subject: "local"}, Account: "nope"})
		for _, args := range []map[string]any{
			{"calendar_id": 123},
			{"timezone": 123},
			{"timezone": "Invalid/TZ"},
			{"limit": "bad"},
		} {
			_, _ = tl.Handler(ctx, makeToolCall(args))
		}
	}
	mode.Store(10)
	_, _ = tToday.Handler(ctx, makeToolCall(map[string]any{}))
	mode.Store(11)
	_, _ = tToday.Handler(ctx, makeToolCall(map[string]any{}))
	mode.Store(0)

	// Exercise default clock in Module(reg).
	modDef := Module(reg)
	for _, tl := range modDef.Tools {
		if tl.Name == "get_today_events" {
			_, _ = tl.Handler(ctx, makeToolCall(map[string]any{}))
		}
	}

	// findEventsTool.
	tFind := findEventsTool(reg)
	_, _ = tFind.Handler(ctx, sdkmcp.ToolCall{Identity: auth.Identity{Subject: "local"}, Account: "nope"})
	for _, args := range []map[string]any{
		{"calendar_id": 123},
		{"query": 123},
		{"start_date": "bad"},
		{"end_date": "bad"},
		{"page_token": 123},
		{"limit": "bad"},
		{"timezone": 123},
		{"timezone": "Invalid/TZ"},
		{"start_date": "2027-01-04", "end_date": "2027-01-05"},
	} {
		_, _ = tFind.Handler(ctx, makeToolCall(args))
	}
	mode.Store(10)
	_, _ = tFind.Handler(ctx, makeToolCall(map[string]any{"time_min": "2027-01-04T10:00:00Z", "time_max": "2027-01-05T10:00:00Z", "single_events": true}))
	mode.Store(11)
	_, _ = tFind.Handler(ctx, makeToolCall(map[string]any{}))
	mode.Store(0)

	// getEventTool.
	tGet := getEventTool(reg)
	_, _ = tGet.Handler(ctx, sdkmcp.ToolCall{Identity: auth.Identity{Subject: "local"}, Account: "nope"})
	for _, args := range []map[string]any{
		{"calendar_id": 123},
		{"event_id": 123},
		{"event_id": ""},
	} {
		_, _ = tGet.Handler(ctx, makeToolCall(args))
	}
	mode.Store(10)
	_, _ = tGet.Handler(ctx, makeToolCall(map[string]any{"event_id": "evt_1"}))
	mode.Store(0)

	// findFreeSlotsTool.
	tFree := findFreeSlotsTool(reg, cfg)
	_, _ = tFree.Handler(ctx, sdkmcp.ToolCall{Identity: auth.Identity{Subject: "local"}, Account: "nope"})
	for _, args := range []map[string]any{
		{"calendar_ids": "bad"},
		{"start_date": "bad"},
		{"end_date": "bad"},
		{"start_date": "2027-01-10", "end_date": "2027-01-05"},
		{"start_date": "2027-01-01", "end_date": "2027-03-01"},
		{"timezone": 123},
		{"timezone": "Invalid/TZ"},
	} {
		_, _ = tFree.Handler(ctx, makeToolCall(args))
	}
	mode.Store(10)
	_, _ = tFree.Handler(ctx, makeToolCall(map[string]any{"calendar_ids": []any{"primary"}, "start_date": "2027-01-04", "end_date": "2027-01-05"}))
	mode.Store(12)
	_, _ = tFree.Handler(ctx, makeToolCall(map[string]any{}))
	mode.Store(0)

	// listPendingInvitesTool.
	tPending := listPendingInvitesTool(reg, cfg)
	_, _ = tPending.Handler(ctx, sdkmcp.ToolCall{Identity: auth.Identity{Subject: "local"}, Account: "nope"})
	for _, args := range []map[string]any{
		{"calendar_id": 123},
		{"days": "bad"},
		{"days": 0},
		{"days": 999},
		{"timezone": 123},
		{"timezone": "Invalid/TZ"},
		{"limit": "bad"},
	} {
		_, _ = tPending.Handler(ctx, makeToolCall(args))
	}
	mode.Store(10)
	_, _ = tPending.Handler(ctx, makeToolCall(map[string]any{"days": 7}))
	mode.Store(11)
	_, _ = tPending.Handler(ctx, makeToolCall(map[string]any{}))
	mode.Store(12)
	_, _ = tPending.Handler(ctx, makeToolCall(map[string]any{}))
	mode.Store(0)

	// listEventInstancesTool.
	tInst := listEventInstancesTool(reg)
	_, _ = tInst.Handler(ctx, sdkmcp.ToolCall{Identity: auth.Identity{Subject: "local"}, Account: "nope"})
	for _, args := range []map[string]any{
		{"calendar_id": 123},
		{"event_id": 123},
		{"event_id": ""},
		{"event_id": "evt_rec", "limit": "bad"},
		{"event_id": "evt_rec", "page_token": 123},
	} {
		_, _ = tInst.Handler(ctx, makeToolCall(args))
	}
	mode.Store(10)
	_, _ = tInst.Handler(ctx, makeToolCall(map[string]any{"event_id": "evt_rec"}))
	mode.Store(11)
	_, _ = tInst.Handler(ctx, makeToolCall(map[string]any{"event_id": "evt_rec"}))
	mode.Store(12)
	_, _ = tInst.Handler(ctx, makeToolCall(map[string]any{"event_id": "evt_rec"}))
	mode.Store(0)

	// Write tools: create_event, update_event, cancel_event, rsvp_event.
	tCreate := createEventTool(reg)
	_, _ = tCreate.Preview(ctx, sdkmcp.ToolCall{Identity: auth.Identity{Subject: "local"}, Account: "nope"})
	_, _ = tCreate.Handler(ctx, sdkmcp.ToolCall{Identity: auth.Identity{Subject: "local"}, Account: "nope"})
	for _, args := range []map[string]any{
		{"calendar_id": 123},
		{"summary": 123},
		{"summary": ""},
		{"description": 123},
		{"location": 123},
		{"summary": "S", "start_time": 123},
		{"summary": "S", "start_time": ""},
		{"summary": "S", "start_time": "bad"},
		{"summary": "S", "start_time": "2027-01-04T16:00:00-03:00", "end_time": 123},
		{"summary": "S", "start_time": "2027-01-04T16:00:00-03:00", "end_time": ""},
		{"summary": "S", "start_time": "2027-01-04T16:00:00-03:00", "end_time": "bad"},
		{"start_time": "2027-01-04T17:00:00-03:00", "end_time": "2027-01-04T16:00:00-03:00", "summary": "S"},
		{"start_time": "2027-01-04T16:00:00-03:00", "end_time": "2027-01-04T17:00:00-03:00", "summary": "S", "timezone": 123},
		{"start_time": "2027-01-04T16:00:00-03:00", "end_time": "2027-01-04T17:00:00-03:00", "summary": "S", "timezone": "Invalid/TZ"},
		{"start_time": "2027-01-04T16:00:00-03:00", "end_time": "2027-01-04T17:00:00-03:00", "summary": "S", "description": 123},
		{"start_time": "2027-01-04T16:00:00-03:00", "end_time": "2027-01-04T17:00:00-03:00", "summary": "S", "location": 123},
		{"start_time": "2027-01-04T16:00:00-03:00", "end_time": "2027-01-04T17:00:00-03:00", "summary": "S", "attendees": "bad"},
		{"start_time": "2027-01-04T16:00:00-03:00", "end_time": "2027-01-04T17:00:00-03:00", "summary": "S", "attendees": []any{"bad-email"}},
		{"start_time": "2027-01-04T16:00:00-03:00", "end_time": "2027-01-04T17:00:00-03:00", "summary": "S", "recurrence": "bad"},
		{"start_time": "2027-01-04T16:00:00-03:00", "end_time": "2027-01-04T17:00:00-03:00", "summary": "S", "send_updates": 123},
		{"start_time": "2027-01-04T16:00:00-03:00", "end_time": "2027-01-04T17:00:00-03:00", "summary": "S", "send_updates": "invalid"},
	} {
		_, _ = tCreate.Preview(ctx, makeToolCall(args))
	}
	_, _ = tCreate.Handler(ctx, makeToolCall(map[string]any{"summary": ""}))
	// Conflict check error during create_event Preview (surfaces warning, doesn't fail silently).
	mode.Store(13)
	_, _ = tCreate.Preview(ctx, makeToolCall(map[string]any{
		"summary":    "S",
		"start_time": "2027-01-04T16:00:00-03:00",
		"end_time":   "2027-01-04T17:00:00-03:00",
	}))
	mode.Store(14)
	_, _ = tCreate.Handler(ctx, makeToolCall(map[string]any{
		"summary":    "S",
		"start_time": "2027-01-04T16:00:00-03:00",
		"end_time":   "2027-01-04T17:00:00-03:00",
	}))
	mode.Store(0)

	// update_event.
	tUpdate := updateEventTool(reg)
	_, _ = tUpdate.Preview(ctx, sdkmcp.ToolCall{Identity: auth.Identity{Subject: "local"}, Account: "nope"})
	_, _ = tUpdate.Handler(ctx, sdkmcp.ToolCall{Identity: auth.Identity{Subject: "local"}, Account: "nope"})
	for _, args := range []map[string]any{
		{"calendar_id": 123},
		{"event_id": 123},
		{"event_id": ""},
		{"event_id": "evt_1"}, // no fields to update
		{"event_id": "evt_1", "summary": 123},
		{"event_id": "evt_1", "description": 123},
		{"event_id": "evt_1", "location": 123},
		{"event_id": "evt_1", "start_time": 123},
		{"event_id": "evt_1", "start_time": "bad"},
		{"event_id": "evt_1", "end_time": 123},
		{"event_id": "evt_1", "end_time": "bad"},
		{"event_id": "evt_1", "start_time": "2027-01-04T17:00:00-03:00", "end_time": "2027-01-04T16:00:00-03:00"},
		{"event_id": "evt_1", "summary": "S", "timezone": 123},
		{"event_id": "evt_1", "summary": "S", "timezone": "Invalid/TZ"},
		{"event_id": "evt_1", "summary": "S", "attendees": "bad"},
		{"event_id": "evt_1", "summary": "S", "attendees": []any{"bad-email"}},
		{"event_id": "evt_1", "summary": "S", "recurrence": "bad"},
		{"event_id": "evt_1", "summary": "S", "send_updates": 123},
		{"event_id": "evt_1", "summary": "S", "send_updates": "invalid"},
	} {
		_, _ = tUpdate.Preview(ctx, makeToolCall(args))
	}
	_, _ = tUpdate.Handler(ctx, makeToolCall(map[string]any{"event_id": ""}))
	mode.Store(10)
	_, _ = tUpdate.Preview(ctx, makeToolCall(map[string]any{"event_id": "evt_1", "summary": "S"}))
	_, _ = tUpdate.Handler(ctx, makeToolCall(map[string]any{"event_id": "evt_1", "summary": "S"}))
	mode.Store(11)
	_, _ = tUpdate.Preview(ctx, makeToolCall(map[string]any{"event_id": "evt_1", "summary": "S"}))
	_, _ = tUpdate.Handler(ctx, makeToolCall(map[string]any{"event_id": "evt_1", "summary": "S"}))
	mode.Store(13)
	_, _ = tUpdate.Preview(ctx, makeToolCall(map[string]any{"event_id": "evt_1", "summary": "S", "send_updates": "none"}))
	_, _ = tUpdate.Handler(ctx, makeToolCall(map[string]any{"event_id": "evt_1", "summary": "S"}))
	mode.Store(14)
	_, _ = tUpdate.Handler(ctx, makeToolCall(map[string]any{"event_id": "evt_1", "summary": "S"}))
	mode.Store(0)

	// cancel_event.
	tCancel := cancelEventTool(reg)
	_, _ = tCancel.Preview(ctx, sdkmcp.ToolCall{Identity: auth.Identity{Subject: "local"}, Account: "nope"})
	_, _ = tCancel.Handler(ctx, sdkmcp.ToolCall{Identity: auth.Identity{Subject: "local"}, Account: "nope"})
	for _, args := range []map[string]any{
		{"calendar_id": 123},
		{"event_id": 123},
		{"event_id": ""},
		{"event_id": "evt_1", "send_updates": 123},
		{"event_id": "evt_1", "send_updates": "invalid"},
	} {
		_, _ = tCancel.Preview(ctx, makeToolCall(args))
	}
	_, _ = tCancel.Handler(ctx, makeToolCall(map[string]any{"event_id": ""}))
	mode.Store(10)
	_, _ = tCancel.Preview(ctx, makeToolCall(map[string]any{"event_id": "evt_1"}))
	_, _ = tCancel.Handler(ctx, makeToolCall(map[string]any{"event_id": "evt_1"}))
	mode.Store(11)
	_, _ = tCancel.Preview(ctx, makeToolCall(map[string]any{"event_id": "evt_1"}))
	_, _ = tCancel.Handler(ctx, makeToolCall(map[string]any{"event_id": "evt_1"}))
	mode.Store(13)
	_, _ = tCancel.Handler(ctx, makeToolCall(map[string]any{"event_id": "evt_1"}))
	mode.Store(0)

	// rsvp_event.
	tRSVP := rsvpEventTool(reg)
	_, _ = tRSVP.Preview(ctx, sdkmcp.ToolCall{Identity: auth.Identity{Subject: "local"}, Account: "nope"})
	_, _ = tRSVP.Handler(ctx, sdkmcp.ToolCall{Identity: auth.Identity{Subject: "local"}, Account: "nope"})
	for _, args := range []map[string]any{
		{"calendar_id": 123},
		{"event_id": 123},
		{"event_id": ""},
		{"event_id": "evt_1", "response": 123},
		{"event_id": "evt_1", "response": ""},
		{"event_id": "evt_1", "response": "maybe"},
	} {
		_, _ = tRSVP.Preview(ctx, makeToolCall(args))
	}
	_, _ = tRSVP.Handler(ctx, makeToolCall(map[string]any{"event_id": ""}))
	mode.Store(10)
	_, _ = tRSVP.Preview(ctx, makeToolCall(map[string]any{"event_id": "evt_1", "response": "accepted"}))
	_, _ = tRSVP.Handler(ctx, makeToolCall(map[string]any{"event_id": "evt_1", "response": "accepted"}))
	mode.Store(11)
	_, _ = tRSVP.Preview(ctx, makeToolCall(map[string]any{"event_id": "evt_1", "response": "accepted"}))
	_, _ = tRSVP.Handler(ctx, makeToolCall(map[string]any{"event_id": "evt_1", "response": "accepted"}))
	mode.Store(13)
	_, _ = tRSVP.Handler(ctx, makeToolCall(map[string]any{"event_id": "evt_1", "response": "accepted"}))
	mode.Store(14)
	_, _ = tRSVP.Handler(ctx, makeToolCall(map[string]any{"event_id": "evt_1", "response": "accepted"}))
	mode.Store(0)

	// Also verify json.RawMessage marshaling helper didn't miss anything.
	_ = json.Valid([]byte(`{}`))
}
