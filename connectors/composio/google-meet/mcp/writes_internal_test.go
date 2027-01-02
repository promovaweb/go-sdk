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
	"github.com/promovaweb/go-sdk/runtime/mcp/auth"
	meet "github.com/promovaweb/go-sdk/connectors/composio/google-meet"
)

// TestWriteHelpersAndBranchesFullCoverage covers all internal error mapping,
// preview helper, and handler validation branches of spaces_write and
// conference_control to guarantee 100% statement coverage.
func TestWriteHelpersAndBranchesFullCoverage(t *testing.T) {
	t.Parallel()

	// mapWriteError full branch matrix.
	if mapWriteError(nil) != nil {
		t.Fatal("mapWriteError(nil) != nil")
	}
	existing := sdkmcp.NewToolError("custom", "msg", "hint")
	if !errors.Is(mapWriteError(existing), existing) {
		t.Fatal("mapWriteError must preserve ToolError")
	}
	for _, errCase := range []error{
		composio.ErrWriteResponseUnreadable,
		&meet.ProviderError{Status: http.StatusInternalServerError, Message: "500"},
		&meet.ProviderError{Status: http.StatusNotFound, Message: "404"},
		&meet.ProviderError{Status: http.StatusForbidden, Message: "403"},
		&meet.ProviderError{Status: http.StatusTooManyRequests, Message: "429"},
		&meet.ProviderError{Status: http.StatusBadRequest, Code: "BAD", Message: "400"},
		&composio.ToolExecutionError{Message: "exec failed"},
		&composio.APIError{StatusCode: http.StatusBadGateway, Message: "502"},
		&composio.APIError{StatusCode: http.StatusUnauthorized, Message: "401"},
		&composio.APIError{StatusCode: http.StatusForbidden, Message: "403"},
		&composio.APIError{StatusCode: http.StatusNotFound, Message: "404"},
		&composio.APIError{StatusCode: http.StatusTooManyRequests, Message: "429"},
		&composio.APIError{StatusCode: http.StatusBadRequest, Code: "BAD", Message: "400"},
		errors.New("timeout"),
	} {
		if mapWriteError(errCase) == nil {
			t.Fatalf("mapWriteError(%T) = nil", errCase)
		}
	}

	// parseSpaceObject / formatSpaceOutput / extractParticipantPreviewName edge cases.
	if _, ok := parseSpaceObject(json.RawMessage(`null`)); ok {
		t.Fatal("parseSpaceObject(null) should fail")
	}
	out := formatSpaceOutput(spacePreviewState{
		Name:                   "spaces/s1",
		MeetingCode:            "abc-defg-hij",
		MeetingURI:             "https://meet.google.com/abc-defg-hij",
		ActiveConferenceRecord: "conferenceRecords/c1",
	})
	if out["active_conference_record"] != "conferenceRecords/c1" {
		t.Fatalf("formatSpaceOutput missing active_conference_record: %v", out)
	}
	if got := extractParticipantPreviewName(map[string]json.RawMessage{"name": json.RawMessage(`"participants/p1"`)}); !strings.Contains(got, "participants/p1") {
		t.Fatalf("extractParticipantPreviewName fallback name = %q", got)
	}
	if got := extractParticipantPreviewName(map[string]json.RawMessage{}); got != `"unknown participant"` {
		t.Fatalf("extractParticipantPreviewName empty = %q", got)
	}

	// Local stub server covering preview/handler edge cases for spaces & conferences.
	var mode string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.Method == http.MethodGet {
			_ = json.NewEncoder(w).Encode(map[string]any{
				"items": []map[string]any{
					{"id": "ca_1", "user_id": "u_1", "toolkit": map[string]any{"slug": "googlemeet"}},
				},
			})
			return
		}
		slug := strings.TrimPrefix(r.URL.Path, "/api/v3.1/tools/execute/")
		switch slug {
		case "GOOGLEMEET_GET_MEET":
			switch mode {
			case "get_space_err":
				w.WriteHeader(http.StatusNotFound)
				_ = json.NewEncoder(w).Encode(map[string]any{"error": map[string]any{"message": "nf"}})
			case "get_space_mismatch":
				_ = json.NewEncoder(w).Encode(map[string]any{"successful": true, "data": map[string]any{"name": "spaces/wrong"}})
			case "no_active_conf":
				_ = json.NewEncoder(w).Encode(map[string]any{"successful": true, "data": map[string]any{"name": "spaces/s1"}})
			case "same_config":
				_ = json.NewEncoder(w).Encode(map[string]any{"successful": true, "data": map[string]any{"name": "spaces/s1", "config": map[string]any{"accessType": "TRUSTED"}}})
			default:
				_ = json.NewEncoder(w).Encode(map[string]any{
					"successful": true,
					"data": map[string]any{
						"name":             "spaces/s1",
						"activeConference": map[string]any{"conferenceRecord": "conferenceRecords/c1"},
					},
				})
			}
		case "GOOGLEMEET_LIST_PARTICIPANTS":
			switch mode {
			case "participants_err":
				w.WriteHeader(http.StatusForbidden)
				_ = json.NewEncoder(w).Encode(map[string]any{"error": map[string]any{"message": "forbidden"}})
			case "participants_non_obj":
				_ = json.NewEncoder(w).Encode(map[string]any{"successful": true, "data": "not-an-object"})
			case "participants_more":
				_ = json.NewEncoder(w).Encode(map[string]any{
					"successful": true,
					"data": map[string]any{
						"participants":  []map[string]any{{"signedinUser": map[string]any{"displayName": "Ana"}}},
						"nextPageToken": "p2",
					},
				})
			default:
				_ = json.NewEncoder(w).Encode(map[string]any{"successful": true, "data": map[string]any{"participants": []any{}}})
			}
		default:
			_ = json.NewEncoder(w).Encode(map[string]any{"successful": true, "data": map[string]any{"name": "spaces/s1"}})
		}
	}))
	defer srv.Close()

	reg := NewAccountRegistry(WithCustomHosts())
	if err := reg.Register("local", Account{
		Alias:              "a",
		APIKey:             composio.NewSecret("k"),
		UserID:             "u_1",
		ConnectedAccountID: "ca_1",
		BaseURL:            srv.URL,
	}); err != nil {
		t.Fatalf("Register: %v", err)
	}

	mod := Module(reg, WithSpacesWrite(), WithConferenceControl())
	toolsByName := make(map[string]sdkmcp.Tool, len(mod.Tools))
	for _, tl := range mod.Tools {
		toolsByName[tl.Name] = tl
	}

	mkCall := func(args map[string]any) sdkmcp.ToolCall {
		raw, _ := json.Marshal(args)
		return sdkmcp.ToolCall{
			Identity:     auth.Identity{Subject: "local"},
			RawArguments: raw,
			Arguments:    args,
		}
	}
	ctx := context.Background()

	// Preview & Handler edge cases for end_active_conference.
	endTool := toolsByName["end_active_conference"]
	for _, m := range []string{"participants_err", "participants_non_obj", "participants_more"} {
		mode = m
		if _, err := endTool.Preview(ctx, mkCall(map[string]any{"space_name": "spaces/s1"})); err != nil {
			t.Fatalf("end_active_conference.Preview(mode=%s) = %v", m, err)
		}
	}
	for _, m := range []string{"get_space_err", "get_space_mismatch", "no_active_conf"} {
		mode = m
		if _, err := endTool.Preview(ctx, mkCall(map[string]any{"space_name": "spaces/s1"})); err == nil {
			t.Fatalf("end_active_conference.Preview(mode=%s) = nil, want error", m)
		}
		if _, err := endTool.Handler(ctx, mkCall(map[string]any{"space_name": "spaces/s1"})); err == nil {
			t.Fatalf("end_active_conference.Handler(mode=%s) = nil, want error", m)
		}
	}

	// Direct Handler & Preview bad-type argument checks for all 3 write/control tools.
	mode = ""
	for _, tc := range []struct {
		tool string
		args map[string]any
	}{
		{"create_space", map[string]any{"account": "missing"}},
		{"create_space", map[string]any{"access_type": 123}},
		{"create_space", map[string]any{"entry_point_access": 123}},
		{"create_space", map[string]any{"moderation": 123}},
		{"update_space", map[string]any{"account": "missing", "space_name": "spaces/s1", "moderation": "ON"}},
		{"update_space", map[string]any{"space_name": 123, "moderation": "ON"}},
		{"update_space", map[string]any{"space_name": "spaces/s1", "access_type": "BAD"}},
		{"update_space", map[string]any{"space_name": "spaces/s1"}},
		{"update_space", map[string]any{"space_name": "../bad", "moderation": "ON"}},
		{"end_active_conference", map[string]any{"account": "missing", "space_name": "spaces/s1"}},
		{"end_active_conference", map[string]any{"space_name": 123}},
		{"end_active_conference", map[string]any{"space_name": "../bad"}},
	} {
		tl := toolsByName[tc.tool]
		if _, err := tl.Preview(ctx, mkCall(tc.args)); err == nil {
			t.Fatalf("%s.Preview(%v) = nil, want error", tc.tool, tc.args)
		}
		if _, err := tl.Handler(ctx, mkCall(tc.args)); err == nil {
			t.Fatalf("%s.Handler(%v) = nil, want error", tc.tool, tc.args)
		}
	}

	// update_space fetchSpaceForPreview error in preview & handler, plus no-op check in handler.
	mode = "get_space_err"
	updTool := toolsByName["update_space"]
	if _, err := updTool.Preview(ctx, mkCall(map[string]any{"space_name": "spaces/s1", "moderation": "ON"})); err == nil {
		t.Fatal("update_space.Preview should fail when space cannot be read")
	}
	if _, err := updTool.Handler(ctx, mkCall(map[string]any{"space_name": "spaces/s1", "moderation": "ON"})); err == nil {
		t.Fatal("update_space.Handler should fail when space cannot be read")
	}
	mode = "same_config"
	if _, err := updTool.Handler(ctx, mkCall(map[string]any{"space_name": "spaces/s1", "access_type": "TRUSTED"})); err == nil {
		t.Fatal("update_space.Handler should refuse no-op equal to current value")
	}
}
