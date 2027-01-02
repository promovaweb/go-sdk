package meetmcp

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/promovaweb/go-sdk/connectors/composio"
	sdkmcp "github.com/promovaweb/go-sdk/runtime/mcp"
	"github.com/promovaweb/go-sdk/runtime/mcp/accounts"
	"github.com/promovaweb/go-sdk/runtime/mcp/auth"
	meet "github.com/promovaweb/go-sdk/connectors/composio/google-meet"
)

// TestInternalHelpersAndErrorMapping covers constructor error injection,
// error mapping branches, sanitization truncation, and JSON helper edge cases
// so statement coverage reaches 100%.
func TestInternalHelpersAndErrorMapping(t *testing.T) {
	t.Parallel()

	// Constructor error injection for buildBoundClientWith.
	validEntry := accounts.Entry[accountConfig]{
		Alias:       "work",
		Environment: defaultAccountEnvironment,
		Config: accountConfig{
			APIKey:             composio.NewSecret("ak"),
			UserID:             "u1",
			ConnectedAccountID: "ca1",
		},
	}
	if _, err := buildBoundClientWith(
		validEntry,
		func(...composio.Option) (*composio.Client, error) { return nil, errors.New("boom composio") },
		meet.NewClient,
	); err == nil {
		t.Fatal("expected error from composio constructor")
	}
	if _, err := buildBoundClientWith(
		validEntry,
		composio.NewClient,
		func(*composio.Client, ...meet.Option) (*meet.Client, error) { return nil, errors.New("boom meet") },
	); err == nil {
		t.Fatal("expected error from meet constructor")
	}

	// sanitizeUpstreamMessage truncates long UTF-8 strings safely (including
	// mid-rune boundaries) and redacts emails.
	longMsg := "failed for alice@example.com " + strings.Repeat("á", 300)
	sanitized := sanitizeUpstreamMessage(longMsg)
	if strings.Contains(sanitized, "alice@example.com") || !strings.HasSuffix(sanitized, "...") {
		t.Fatalf("unexpected sanitized message: %q", sanitized)
	}
	midRune := strings.Repeat("a", maxErrorTextLen-1) + "á" + "tail"
	if got := sanitizeUpstreamMessage(midRune); !strings.HasSuffix(got, "...") {
		t.Fatalf("expected mid-rune truncation, got %q", got)
	}

	// Empty resource ID branches.
	if _, _, err := normalizeResourceName("space_name", "  ", "spaces/"); err == nil {
		t.Fatal("expected error for empty space_name")
	}
	if _, err := validateChildSegmentID("participant_id", "  ", "/participants/"); err == nil {
		t.Fatal("expected error for empty participant_id")
	}

	// mapReadError covers nil, ToolError, ProviderError (404, 403, 429, 503, 400),
	// ToolExecutionError, APIError (401, 403, 404, 429, 502, 400), and generic error.
	if mapReadError(nil) != nil {
		t.Fatal("expected nil for nil error")
	}
	te := sdkmcp.NewToolError("custom", "msg", "hint")
	if !errors.Is(mapReadError(te), te) {
		t.Fatal("expected existing ToolError to pass through")
	}
	for _, tc := range []struct {
		err  error
		code string
	}{
		{&meet.ProviderError{Status: http.StatusNotFound, Message: "missing"}, "not_found"},
		{&meet.ProviderError{Status: http.StatusForbidden, Message: "denied"}, "permission_denied"},
		{&meet.ProviderError{Status: http.StatusTooManyRequests, Message: "slow"}, "rate_limited"},
		{&meet.ProviderError{Status: http.StatusBadGateway, Message: "down"}, "upstream_unavailable"},
		{&meet.ProviderError{Status: http.StatusBadRequest, Code: "INVALID", Message: "bad"}, "upstream_rejected"},
		{&composio.ToolExecutionError{Message: "exec failed"}, "upstream_rejected"},
		{&composio.APIError{StatusCode: http.StatusUnauthorized, Message: "unauth"}, "unauthorized"},
		{&composio.APIError{StatusCode: http.StatusForbidden, Message: "forb"}, "permission_denied"},
		{&composio.APIError{StatusCode: http.StatusNotFound, Message: "nf"}, "not_found"},
		{&composio.APIError{StatusCode: http.StatusTooManyRequests, Message: "rl"}, "rate_limited"},
		{&composio.APIError{StatusCode: http.StatusServiceUnavailable, Message: "down"}, "upstream_unavailable"},
		{&composio.APIError{StatusCode: http.StatusBadRequest, Code: "BAD", Message: "bad"}, "upstream_rejected"},
		{errors.New("network timeout"), "upstream_error"},
	} {
		got := mapReadError(tc.err)
		var out *sdkmcp.ToolError
		if !errors.As(got, &out) || out.Code != tc.code {
			t.Fatalf("mapReadError(%T): got %+v, want code %s", tc.err, got, tc.code)
		}
	}

	// JSON helper edge cases.
	if decodeJSONObject(nil) != nil || decodeJSONObject(json.RawMessage("null")) != nil {
		t.Fatal("expected nil for empty/null JSON")
	}
	if unwrapObject(json.RawMessage(`{"data":{"name":"ok"}}`), "data") == nil {
		t.Fatal("expected unwrapped object")
	}
	if firstJSONString(map[string]json.RawMessage{"a": json.RawMessage(`123`)}, "a") != "" {
		t.Fatal("expected empty string for non-string JSON field")
	}
	if nestedJSONObject(map[string]json.RawMessage{"a": json.RawMessage(`"str"`)}, "a") != nil {
		t.Fatal("expected nil for non-object nested field")
	}
	objs, _, ok := extractListObjects(json.RawMessage(`{"items":[{"name":"a"},"bad"]}`), "items")
	if !ok || len(objs) != 1 {
		t.Fatalf("expected 1 valid object, got %d ok=%v", len(objs), ok)
	}

	// ToolCall parameter type-mismatch branches on handlers.
	reg := NewAccountRegistry(WithCustomHosts())
	_ = reg.Register("local", Account{
		Alias:              "work",
		APIKey:             composio.NewSecret("ak"),
		UserID:             "u1",
		ConnectedAccountID: "ca1",
		BaseURL:            "http://127.0.0.1:1",
	})
	if _, err := resolveAccount(reg, sdkmcp.ToolCall{Arguments: map[string]any{"account": 123}}); err == nil {
		t.Fatal("expected error for non-string account")
	}
	if _, err := resolveBoundedLimit(sdkmcp.ToolCall{Arguments: map[string]any{"limit": "bad"}}); err == nil {
		t.Fatal("expected error for non-int limit")
	}

	// Verify direct handler branches for bad argument types on all tools.
	okSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"items":[{"id":"ca1","user_id":"u1","toolkit":{"slug":"googlemeet"}}]}`))
	}))
	defer okSrv.Close()

	regOK := NewAccountRegistry(WithCustomHosts())
	_ = regOK.Register("local", Account{
		Alias:              "work",
		APIKey:             composio.NewSecret("ak"),
		UserID:             "u1",
		ConnectedAccountID: "ca1",
		BaseURL:            okSrv.URL,
	})

	ctx := context.Background()
	byName := map[string]sdkmcp.Tool{}
	for _, tool := range defaultTools(regOK) {
		byName[tool.Name] = tool
		if tool.Name == "list_accounts" {
			continue
		}
		if _, err := tool.Handler(ctx, sdkmcp.ToolCall{
			Arguments: map[string]any{"account": 123},
		}); err == nil {
			t.Fatalf("%s: expected error for non-string account", tool.Name)
		}
	}

	id := auth.Identity{Subject: "local"}
	for _, tc := range []struct {
		tool string
		args map[string]any
	}{
		{"list_conferences", map[string]any{"filter": 123}},
		{"list_conferences", map[string]any{"page_token": 123}},
		{"get_space", map[string]any{"space_name": 123}},
		{"list_participants", map[string]any{"conference_record_id": 123}},
		{"list_participants", map[string]any{"conference_record_id": "conf-1", "filter": 123}},
		{"list_participants", map[string]any{"conference_record_id": "conf-1", "page_token": 123}},
		{"list_participant_sessions", map[string]any{"conference_record_id": 123, "participant_id": "p-1"}},
		{"list_participant_sessions", map[string]any{"conference_record_id": "conf-1", "participant_id": 123}},
		{"list_participant_sessions", map[string]any{"conference_record_id": "conf-1", "participant_id": "p-1", "filter": 123}},
		{"list_participant_sessions", map[string]any{"conference_record_id": "conf-1", "participant_id": "p-1", "page_token": 123}},
		{"list_transcripts", map[string]any{"conference_record_id": 123}},
		{"list_transcripts", map[string]any{"conference_record_id": "conf-1", "page_token": 123}},
		{"list_transcript_entries", map[string]any{"conference_record_id": 123, "transcript_id": "tr-1"}},
		{"list_transcript_entries", map[string]any{"conference_record_id": "conf-1", "transcript_id": 123}},
		{"list_transcript_entries", map[string]any{"conference_record_id": "conf-1", "transcript_id": "tr-1", "page_token": 123}},
		{"list_recordings", map[string]any{"conference_record_id": 123}},
		{"list_recordings", map[string]any{"conference_record_id": "conf-1", "page_token": 123}},
		{"list_smart_notes", map[string]any{"conference_record_id": 123}},
		{"list_smart_notes", map[string]any{"conference_record_id": "conf-1", "page_token": 123}},
	} {
		if _, err := byName[tc.tool].Handler(ctx, sdkmcp.ToolCall{
			Identity:  id,
			Arguments: tc.args,
		}); err == nil {
			t.Fatalf("%s(%v): expected type error", tc.tool, tc.args)
		}
	}
}
