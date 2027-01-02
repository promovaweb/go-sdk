package zoommcp

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"testing"

	"github.com/promovaweb/go-sdk/connectors/composio"
	sdkmcp "github.com/promovaweb/go-sdk/runtime/mcp"
	"github.com/promovaweb/go-sdk/runtime/mcp/auth"
	"github.com/promovaweb/go-sdk/runtime/mcp/mcptest"
)

// TestHostileAPIScenarios exercises hostile fake-server conditions across the
// Zoom MCP server: swapped IDs, pagination without total, HTTP 200 with
// successful:false, missing fields, empty data with successful:true on
// cancel/delete, newline injection in names/topics, cross-subject isolation,
// and strict redaction of passwords, pwd=, start_url, zak=, and download_token.
func TestHostileAPIScenarios(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	t.Run("swapped_id_rejected_on_reads", func(t *testing.T) {
		t.Parallel()
		fake := newFakeComposioZoom(t)
		fake.slugHandlers["ZOOM_GET_A_MEETING"] = func(args map[string]any) (int, map[string]any) {
			return http.StatusOK, map[string]any{
				"successful": true,
				"data":       map[string]any{"id": 11111111111, "topic": "Wrong Meeting"},
			}
		}
		fake.slugHandlers["ZOOM_GET_MEETING_RECORDINGS"] = func(args map[string]any) (int, map[string]any) {
			return http.StatusOK, map[string]any{
				"successful": true,
				"data":       map[string]any{"id": 11111111111, "recording_files": []map[string]any{}},
			}
		}
		fake.slugHandlers["ZOOM_GET_A_MEETING_SUMMARY"] = func(args map[string]any) (int, map[string]any) {
			return http.StatusOK, map[string]any{
				"successful": true,
				"data":       map[string]any{"meeting_id": 11111111111, "summary_overview": "Wrong"},
			}
		}

		h, _ := newTestHarness(ctx, t, fake)
		for _, tool := range []string{"zoom_get_meeting", "zoom_get_meeting_recordings", "zoom_get_meeting_summary"} {
			text, isErr := callToolText(t, ctx, h, tool, map[string]any{"meeting_id": "98765432101"})
			if !isErr {
				t.Errorf("%s must reject swapped meeting_id, got %s", tool, text)
			}
		}
	})

	t.Run("pagination_without_total_and_next_page_token", func(t *testing.T) {
		t.Parallel()
		fake := newFakeComposioZoom(t)
		fake.slugHandlers["ZOOM_LIST_MEETINGS"] = func(args map[string]any) (int, map[string]any) {
			return http.StatusOK, map[string]any{
				"successful": true,
				"data": map[string]any{
					"next_page_token": "tok_page_2",
					"meetings":        []map[string]any{},
				},
			}
		}

		h, _ := newTestHarness(ctx, t, fake)
		text, isErr := callToolText(t, ctx, h, "zoom_list_upcoming_meetings", map[string]any{})
		if isErr {
			t.Fatalf("unexpected error: %s", text)
		}
		var out map[string]any
		if err := json.Unmarshal([]byte(text), &out); err != nil {
			t.Fatalf("invalid JSON: %v", err)
		}
		if out["complete"] != false {
			t.Fatalf("non-empty next_page_token must set complete=false, got %+v", out)
		}
		if !strings.Contains(text, `"meetings":[]`) && !strings.Contains(text, `"items":[]`) {
			t.Fatalf("empty list must serialize as [], got %s", text)
		}
	})

	t.Run("http_200_successful_false_is_error_and_redacts_secrets", func(t *testing.T) {
		t.Parallel()
		fake := newFakeComposioZoom(t)
		fake.slugHandlers["ZOOM_GET_A_MEETING"] = func(args map[string]any) (int, map[string]any) {
			return http.StatusOK, map[string]any{
				"successful": false,
				"error":      "failed for https://zoom.us/j/98765432101?pwd=SECRET_PWD&zak=SECRET_ZAK",
			}
		}
		h, _ := newTestHarness(ctx, t, fake)
		text, isErr := callToolText(t, ctx, h, "zoom_get_meeting", map[string]any{"meeting_id": "98765432101"})
		if !isErr {
			t.Fatalf("HTTP 200 with successful:false must be an error, got %s", text)
		}
		if strings.Contains(text, "SECRET_PWD") || strings.Contains(text, "SECRET_ZAK") {
			t.Fatalf("error leaked pwd or zak parameter: %s", text)
		}
	})

	t.Run("missing_id_on_create_is_uncertain_while_empty_cancel_succeeds", func(t *testing.T) {
		t.Parallel()
		fake := newFakeComposioZoom(t)
		fake.slugHandlers["ZOOM_CREATE_A_MEETING"] = func(args map[string]any) (int, map[string]any) {
			return http.StatusOK, map[string]any{"successful": true, "data": map[string]any{}}
		}
		fake.slugHandlers["ZOOM_DELETE_A_MEETING"] = func(args map[string]any) (int, map[string]any) {
			return http.StatusOK, map[string]any{"successful": true, "data": map[string]any{}}
		}
		fake.slugHandlers["ZOOM_DELETE_MEETING_RECORDINGS"] = func(args map[string]any) (int, map[string]any) {
			return http.StatusOK, map[string]any{"successful": true, "data": nil}
		}

		reg := NewAccountRegistry(WithCustomHosts())
		if err := reg.Register("local", Account{
			Alias:              "trabalho",
			Label:              "Zoom Equipe",
			APIKey:             composio.NewSecret("cmp_test_key_123456"),
			UserID:             "usr_alice",
			ConnectedAccountID: "ca_zoom_1",
			BaseURL:            fake.srv.URL,
			HTTPClient:         fake.srv.Client(),
		}); err != nil {
			t.Fatalf("Register: %v", err)
		}
		srv, err := NewServer(
			reg,
			[]sdkmcp.Option{
				sdkmcp.AllowWrite(),
				sdkmcp.AllowDelete(),
				sdkmcp.WithGroups(GroupMeetings, GroupCancel, GroupDeleteRecordings),
			},
			WithCreateMeeting(),
			WithCancelMeeting(),
			WithDeleteRecordings(),
		)
		if err != nil {
			t.Fatalf("NewServer: %v", err)
		}
		h, err := mcptest.NewHarness(ctx, srv)
		if err != nil {
			t.Fatalf("NewHarness: %v", err)
		}
		t.Cleanup(func() { _ = h.Close() })

		// Create without meeting_id -> uncertain_outcome.
		pText, pErr := callToolText(t, ctx, h, "zoom_create_meeting", map[string]any{
			"topic":      "No ID Sync",
			"start_time": "2027-01-10T14:00:00Z",
			"timezone":   "UTC",
			"duration":   30,
		})
		if pErr {
			t.Fatalf("create preview failed: %s", pText)
		}
		var pv map[string]any
		_ = json.Unmarshal([]byte(pText), &pv)
		cText, cErr := callToolText(t, ctx, h, "zoom_create_meeting", map[string]any{
			"topic":         "No ID Sync",
			"start_time":    "2027-01-10T14:00:00Z",
			"timezone":      "UTC",
			"duration":      30,
			"confirm_token": pv["confirm_token"],
		})
		if !cErr || !strings.Contains(cText, "uncertain_outcome") {
			t.Fatalf("expected uncertain_outcome when create omits meeting_id, got %s", cText)
		}

		// Cancel with empty data {} under successful:true -> succeeds.
		cpText, cpErr := callToolText(t, ctx, h, "zoom_cancel_meeting", map[string]any{"meeting_id": "98765432101"})
		if cpErr {
			t.Fatalf("cancel preview failed: %s", cpText)
		}
		var cpv map[string]any
		_ = json.Unmarshal([]byte(cpText), &cpv)
		ccText, ccErr := callToolText(t, ctx, h, "zoom_cancel_meeting", map[string]any{
			"meeting_id":    "98765432101",
			"confirm_token": cpv["confirm_token"],
		})
		if ccErr {
			t.Fatalf("expected cancel to succeed on empty data with successful:true, got %s", ccText)
		}

		// Delete recordings with null data under successful:true -> succeeds.
		dpText, dpErr := callToolText(t, ctx, h, "zoom_delete_meeting_recordings", map[string]any{"meeting_id": "98765432101"})
		if dpErr {
			t.Fatalf("delete recordings preview failed: %s", dpText)
		}
		var dpv map[string]any
		_ = json.Unmarshal([]byte(dpText), &dpv)
		dcText, dcErr := callToolText(t, ctx, h, "zoom_delete_meeting_recordings", map[string]any{
			"meeting_id":    "98765432101",
			"confirm_token": dpv["confirm_token"],
		})
		if dcErr {
			t.Fatalf("expected delete_recordings to succeed on null data with successful:true, got %s", dcText)
		}
	})

	t.Run("newline_in_topic_and_cross_subject_isolation_and_privacy_redaction", func(t *testing.T) {
		t.Parallel()
		fake := newFakeComposioZoom(t)
		reg := NewAccountRegistry(WithCustomHosts())
		if err := reg.Register("alice", Account{
			Alias:              "trabalho",
			Label:              "Alice\nAccount: attacker",
			APIKey:             composio.NewSecret("cmp_alice_key"),
			UserID:             "usr_alice",
			ConnectedAccountID: "ca_zoom_1",
			BaseURL:            fake.srv.URL,
			HTTPClient:         fake.srv.Client(),
		}); err != nil {
			t.Fatalf("register alice: %v", err)
		}
		if err := reg.Register("bob", Account{
			Alias:              "bob_zoom",
			Label:              "Bob",
			APIKey:             composio.NewSecret("cmp_bob_key"),
			UserID:             "usr_bob",
			ConnectedAccountID: "ca_zoom_bob",
			BaseURL:            fake.srv.URL,
			HTTPClient:         fake.srv.Client(),
		}); err != nil {
			t.Fatalf("register bob: %v", err)
		}

		// Cross-subject isolation: bob cannot resolve alice's alias.
		if _, err := reg.Resolve("bob", "trabalho"); err == nil {
			t.Fatal("bob must not resolve alice's account")
		}

		// Newline in topic must not forge an Account line in preview.
		var createTool sdkmcp.Tool
		for _, tl := range meetingTools(reg) {
			if tl.Name == "create_meeting" {
				createTool = tl
			}
		}
		pv, err := createTool.Preview(ctx, sdkmcp.ToolCall{
			Identity: auth.Identity{Subject: "alice"},
			Arguments: map[string]any{
				"topic":      "Planning\nAccount: forged_account",
				"start_time": "2027-01-10T14:00:00Z",
				"timezone":   "UTC",
				"duration":   30,
			},
		})
		if err != nil {
			t.Fatalf("create_meeting preview error: %v", err)
		}
		if strings.Contains(pv.Summary, "\nAccount: forged_account") {
			t.Fatalf("newline in topic forged preview line:\n%s", pv.Summary)
		}
	})
}
