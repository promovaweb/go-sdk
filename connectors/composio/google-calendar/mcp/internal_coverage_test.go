package calendarmcp

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/promovaweb/go-sdk/connectors/composio"
	sdkmcp "github.com/promovaweb/go-sdk/runtime/mcp"
	"github.com/promovaweb/go-sdk/runtime/mcp/auth"
	calendar "github.com/promovaweb/go-sdk/connectors/composio/google-calendar"
)

// TestInternalSecurityAndAccountHelpers tests internal account validation,
// URL checks, formatting, and error-mapping helpers.
func TestInternalSecurityAndAccountHelpers(t *testing.T) {
	t.Parallel()

	// validateComposioBaseURL edge cases.
	if err := validateComposioBaseURL("", false); err != nil {
		t.Fatalf("empty baseURL should be allowed: %v", err)
	}
	if err := validateComposioBaseURL("https://backend.composio.dev", false); err != nil {
		t.Fatalf("official host should be allowed: %v", err)
	}
	if err := validateComposioBaseURL("http://backend.composio.dev", false); err == nil {
		t.Fatal("expected error for non-https official host")
	}
	if err := validateComposioBaseURL("https://evil.example.com", false); err == nil {
		t.Fatal("expected error for untrusted host without WithCustomHosts")
	}
	if err := validateComposioBaseURL("http://127.0.0.1:8080", true); err != nil {
		t.Fatalf("custom host should be allowed when enabled: %v", err)
	}
	if err := validateComposioBaseURL("https://custom.example.com", true); err != nil {
		t.Fatalf("https custom host should be allowed when enabled: %v", err)
	}
	if err := validateComposioBaseURL("http://custom.example.com", true); err == nil {
		t.Fatal("expected error for non-loopback http custom host")
	}
	if err := validateComposioBaseURL("://bad-url", true); err == nil {
		t.Fatal("expected error for invalid URL")
	}
	if err := validateComposioBaseURL("ftp://backend.composio.dev", true); err == nil {
		t.Fatal("expected error for ftp scheme")
	}
	if err := validateComposioBaseURL("https://user:pass@backend.composio.dev", true); err == nil {
		t.Fatal("expected error for userinfo in URL")
	}
	if err := validateComposioBaseURL("https://", true); err == nil {
		t.Fatal("expected error for empty host")
	}

	// Register validation errors.
	reg := NewAccountRegistry()
	if err := reg.Register("local", Account{}); err == nil {
		t.Fatal("expected error for empty account")
	}
	if err := reg.Register("local", Account{
		Alias:              "a",
		APIKey:             composio.NewSecret("ak"),
		UserID:             "u",
		ConnectedAccountID: "ca",
		BaseURL:            "https://evil.example.com",
	}); err == nil {
		t.Fatal("expected error for untrusted BaseURL")
	}
	if err := reg.Register("local", Account{
		Alias:              "a",
		APIKey:             composio.NewSecret("ak"),
		UserID:             "",
		ConnectedAccountID: "ca",
	}); err == nil {
		t.Fatal("expected error for empty UserID")
	}
	if err := reg.Register("local", Account{
		Alias:              "a",
		APIKey:             composio.NewSecret("ak"),
		UserID:             "u",
		ConnectedAccountID: "",
	}); err == nil {
		t.Fatal("expected error for empty ConnectedAccountID")
	}
	if err := reg.Register("local", Account{
		Alias:              "a",
		APIKey:             composio.NewSecret(""),
		UserID:             "u",
		ConnectedAccountID: "ca",
	}); err == nil {
		t.Fatal("expected error for empty APIKey")
	}
	if err := reg.Register("local", Account{
		Alias:              "ok",
		Label:              "Ok",
		APIKey:             composio.NewSecret("ak_valid"),
		UserID:             "u",
		ConnectedAccountID: "ca",
	}); err != nil {
		t.Fatalf("Register valid: %v", err)
	}
	if len(reg.List("local")) != 1 {
		t.Fatalf("expected 1 listed account")
	}
	aliases, err := reg.ListAccounts(context.Background(), "local")
	if err != nil || len(aliases) != 1 {
		t.Fatalf("expected 1 ListAccounts item, got %v err=%v", aliases, err)
	}
	if _, err := reg.Resolve("local", "ok"); err != nil {
		t.Fatalf("Resolve ok: %v", err)
	}

	// NewServer with nil registry.
	if _, err := NewServer(nil, nil); err == nil {
		t.Fatal("expected error for nil registry")
	}

	// loadSaoPauloLocation fallback branch.
	if loc := loadSaoPauloLocation(func(string) (*time.Location, error) { return nil, errors.New("no tzdata") }); loc == nil {
		t.Fatal("expected non-nil fallback location")
	}

	// formatAccountDisplay with and without label.
	if got := formatAccountDisplay(resolvedAccount{Alias: "work"}); got != "work" {
		t.Fatalf("unexpected formatAccountDisplay without label: %q", got)
	}
	if got := formatAccountDisplay(resolvedAccount{Alias: "work", Label: "Work"}); got != `work ("Work")` {
		t.Fatalf("unexpected formatAccountDisplay with label: %q", got)
	}

	// mustSchema panic on unmarshalable value.
	func() {
		defer func() {
			if r := recover(); r == nil {
				t.Fatal("expected mustSchema to panic on func value")
			}
		}()
		mustSchema(map[string]any{"bad": func() {}})
	}()

	// sanitizeIdentifier strips control chars.
	if got := sanitizeIdentifier("id\nwith\rctrl"); got != "idwithctrl" {
		t.Fatalf("unexpected sanitizeIdentifier: %q", got)
	}

	// validateSingleEmail and validateAttendees errors.
	if _, err := validateSingleEmail("not-an-email", "attendees"); err == nil {
		t.Fatal("expected error for invalid email")
	}
	if _, err := validateSingleEmail("a\nb@example.com", "attendees"); err == nil {
		t.Fatal("expected error for newline in email")
	}
	if _, err := validateAttendees([]string{"bad"}); err == nil {
		t.Fatal("expected error for invalid attendee")
	}

	// extractUpstreamError, mapReadError, mapWriteError.
	st, det := extractUpstreamError(&calendar.ProviderError{Status: 403, Message: "forbidden"})
	if st != 403 || len(det) != 1 {
		t.Fatalf("unexpected ProviderError extraction: %d %v", st, det)
	}
	st, det = extractUpstreamError(&composio.ToolExecutionError{Message: "exec failed"})
	if st != 422 || len(det) != 1 {
		t.Fatalf("unexpected ToolExecutionError extraction: %d %v", st, det)
	}
	st, det = extractUpstreamError(&composio.APIError{StatusCode: 503, Message: "unavailable"})
	if st != 503 || len(det) != 1 {
		t.Fatalf("unexpected APIError extraction: %d %v", st, det)
	}
	if err := mapReadError(&composio.APIError{StatusCode: 404, Message: "missing"}); err == nil {
		t.Fatal("expected non-nil mapReadError 404")
	}
	if err := mapReadError(&composio.APIError{StatusCode: 500, Message: "boom"}); err == nil {
		t.Fatal("expected non-nil mapReadError 500")
	}
	if err := mapReadError(errors.New("network timeout")); err == nil {
		t.Fatal("expected non-nil mapReadError generic")
	}
	if err := mapWriteError(&composio.APIError{StatusCode: http.StatusBadRequest, Message: "bad"}, "gcal_get_event"); err == nil {
		t.Fatal("expected non-nil mapWriteError 400")
	}
	if err := mapWriteError(&composio.APIError{StatusCode: http.StatusInternalServerError, Message: "err"}, "gcal_get_event"); err == nil {
		t.Fatal("expected non-nil mapWriteError 500")
	}
	if err := mapWriteError(errors.New("eof"), "gcal_get_event"); err == nil {
		t.Fatal("expected non-nil mapWriteError generic")
	}

	// minTime both branches.
	t1 := time.Date(2027, 1, 1, 10, 0, 0, 0, time.UTC)
	t2 := time.Date(2027, 1, 1, 11, 0, 0, 0, time.UTC)
	if !minTime(t1, t2).Equal(t1) || !minTime(t2, t1).Equal(t1) {
		t.Fatal("minTime mismatch")
	}

	// describeRecurrenceScope all branches.
	if s := describeRecurrenceScope(calendarEvent{RecurringEventID: "parent"}); s == "" {
		t.Fatal("expected non-empty scope for single occurrence")
	}
	if s := describeRecurrenceScope(calendarEvent{Recurrence: []string{"RRULE:FREQ=DAILY"}}); s == "" {
		t.Fatal("expected non-empty scope for recurring series")
	}
	if s := describeRecurrenceScope(calendarEvent{}); s == "" {
		t.Fatal("expected non-empty scope for standalone event")
	}

	// parsedTime with date-only (returns false so all-day events don't clash) and invalid strings.
	if _, ok := (eventTime{Date: "2027-01-04"}).parsedTime(); ok {
		t.Fatal("expected date-only parsedTime to return false")
	}
	if lbl := (eventTime{Date: "2027-01-04"}).label(); lbl != "2027-01-04" {
		t.Fatalf("unexpected date-only label: %q", lbl)
	}
	if _, ok := (eventTime{DateTime: "invalid"}).parsedTime(); ok {
		t.Fatal("expected invalid parsedTime to fail")
	}

	// decodeEventList / decodeSingleEvent invalid JSON.
	if _, err := decodeEventList(calendar.ToolResult{Data: json.RawMessage(`{invalid`)}); err == nil {
		t.Fatal("expected decodeEventList error on invalid JSON")
	}
	if _, err := decodeSingleEvent(calendar.ToolResult{Data: json.RawMessage(`{invalid`)}, "evt_1"); err == nil {
		t.Fatal("expected decodeSingleEvent error on invalid JSON")
	}

	// resolveLimit default.
	call := sdkmcp.ToolCall{}
	if _, err := resolveLimit(call); err != nil {
		t.Fatalf("resolveLimit default: %v", err)
	}

	// updateEventTool Handler rejects partial start_time >= current end_time directly.
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if strings.HasSuffix(r.URL.Path, "/connected_accounts") {
			_, _ = w.Write([]byte(`{"items":[{"id":"ca_1","user_id":"u_1","toolkit":{"slug":"googlecalendar"}}]}`))
			return
		}
		_, _ = w.Write([]byte(`{"successful":true,"data":{"id":"evt_1","summary":"Sync","start":{"dateTime":"2027-01-04T10:00:00-03:00"},"end":{"dateTime":"2027-01-04T11:00:00-03:00"}}}`))
	}))
	defer ts.Close()
	reg2 := NewAccountRegistry(WithCustomHosts())
	_ = reg2.Register("local", Account{
		Alias:              "a1",
		APIKey:             composio.NewSecret("ak"),
		UserID:             "u_1",
		ConnectedAccountID: "ca_1",
		BaseURL:            ts.URL,
	})
	if _, err := updateEventTool(reg2).Handler(context.Background(), sdkmcp.ToolCall{
		Identity: auth.Identity{Subject: "local"},
		Arguments: map[string]any{
			"event_id":   "evt_1",
			"start_time": "2027-01-04T12:00:00-03:00",
		},
	}); err == nil {
		t.Fatal("expected handler to reject partial start_time after current end_time")
	}

	// Cover direct Handler guards (other organizer without guestsCanModify,
	// already-cancelled event, non-attendee RSVP) and fetchCalendarPreviewInfo decode/empty branches.
	var mode string
	ts2 := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if strings.HasSuffix(r.URL.Path, "/connected_accounts") {
			_, _ = w.Write([]byte(`{"items":[{"id":"ca_1","user_id":"u_1","toolkit":{"slug":"googlecalendar"}}]}`))
			return
		}
		switch mode {
		case "other_org":
			_, _ = w.Write([]byte(`{"successful":true,"data":{"id":"evt_1","status":"confirmed","organizer":{"email":"other@example.com"}}}`))
		case "cancelled":
			_, _ = w.Write([]byte(`{"successful":true,"data":{"id":"evt_1","status":"cancelled"}}`))
		case "not_invited":
			_, _ = w.Write([]byte(`{"successful":true,"data":{"id":"evt_1","status":"confirmed","attendees":[{"email":"bob@example.com"}]}}`))
		case "rsvp_patch_err":
			if strings.HasSuffix(r.URL.Path, "GOOGLECALENDAR_PATCH_EVENT") {
				w.WriteHeader(http.StatusInternalServerError)
				return
			}
			_, _ = w.Write([]byte(`{"successful":true,"data":{"id":"evt_1","status":"confirmed","attendees":[{"email":"alice@example.com","self":true}]}}`))
		case "rsvp_patch_wrong_id":
			if strings.HasSuffix(r.URL.Path, "GOOGLECALENDAR_PATCH_EVENT") {
				_, _ = w.Write([]byte(`{"successful":true,"data":{"id":"evt_other"}}`))
				return
			}
			_, _ = w.Write([]byte(`{"successful":true,"data":{"id":"evt_1","status":"confirmed","attendees":[{"email":"alice@example.com","self":true}]}}`))
		case "bad_cals":
			_, _ = w.Write([]byte(`{"successful":true,"data":"not-json-obj"}`))
		case "empty_cals":
			_, _ = w.Write([]byte(`{"successful":true,"data":{"items":[]}}`))
		}
	}))
	defer ts2.Close()
	reg3 := NewAccountRegistry(WithCustomHosts())
	_ = reg3.Register("local", Account{
		Alias:              "a1",
		APIKey:             composio.NewSecret("ak"),
		UserID:             "u_1",
		ConnectedAccountID: "ca_1",
		BaseURL:            ts2.URL,
	})
	acc3, _ := reg3.Resolve("local", "a1")

	mode = "other_org"
	if _, err := updateEventTool(reg3).Handler(context.Background(), sdkmcp.ToolCall{
		Identity:  auth.Identity{Subject: "local"},
		Arguments: map[string]any{"event_id": "evt_1", "summary": "New"},
	}); err == nil {
		t.Fatal("expected handler to reject update_event on other organizer's event")
	}
	mode = "cancelled"
	if _, err := cancelEventTool(reg3).Handler(context.Background(), sdkmcp.ToolCall{
		Identity:  auth.Identity{Subject: "local"},
		Arguments: map[string]any{"event_id": "evt_1"},
	}); err == nil {
		t.Fatal("expected handler to reject cancel_event on cancelled event")
	}
	mode = "not_invited"
	if _, err := rsvpEventTool(reg3).Handler(context.Background(), sdkmcp.ToolCall{
		Identity:  auth.Identity{Subject: "local"},
		Arguments: map[string]any{"event_id": "evt_1", "response": "accepted"},
	}); err == nil {
		t.Fatal("expected handler to reject rsvp_event for non-attendee")
	}
	mode = "rsvp_patch_err"
	if _, err := rsvpEventTool(reg3).Handler(context.Background(), sdkmcp.ToolCall{
		Identity:  auth.Identity{Subject: "local"},
		Arguments: map[string]any{"event_id": "evt_1", "response": "accepted"},
	}); err == nil {
		t.Fatal("expected handler to return error on PatchEvent failure")
	}
	mode = "rsvp_patch_wrong_id"
	if _, err := rsvpEventTool(reg3).Handler(context.Background(), sdkmcp.ToolCall{
		Identity:  auth.Identity{Subject: "local"},
		Arguments: map[string]any{"event_id": "evt_1", "response": "accepted"},
	}); err == nil {
		t.Fatal("expected handler to reject mismatched event ID from PatchEvent")
	}
	mode = "bad_cals"
	if info := fetchCalendarPreviewInfo(context.Background(), acc3.Client.cal, "primary"); info.Found {
		t.Fatal("expected Found=false on bad calendar decode")
	}
	mode = "empty_cals"
	if info := fetchCalendarPreviewInfo(context.Background(), acc3.Client.cal, "primary"); info.Found {
		t.Fatal("expected Found=false when calendar is not in list")
	}
	if lines := formatCalendarPreviewLines("cal_1", calendarPreviewInfo{Found: true}); len(lines) != 1 || !strings.Contains(lines[0], "cal_1") {
		t.Fatalf("expected fallback to calID when Summary is empty, got %v", lines)
	}
}
