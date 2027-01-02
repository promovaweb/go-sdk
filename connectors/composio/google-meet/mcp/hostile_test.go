package meetmcp_test

import (
	"context"
	"net/http"
	"strings"
	"testing"

	"github.com/promovaweb/go-sdk/runtime/mcp/mcptest"
)

// TestHostileAPIScenarios proves that the Google Meet MCP server resists
// hostile upstream responses: another person's account, mismatched IDs,
// pagination without total, HTTP 200 with successful:false, missing fields,
// forged newlines in participant/space labels, blank account label without
// empty parentheses, and uncertain_outcome on 5xx or missing write IDs.
func TestHostileAPIScenarios(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	t.Run("another_persons_account_rejected", func(t *testing.T) {
		t.Parallel()
		fake := newFakeMeetServer()
		defer fake.Close()
		fake.mu.Lock()
		fake.connectedAccounts = []map[string]any{
			{
				"id":      "ca_alice_meet",
				"user_id": "user_someone_else",
				"status":  "ACTIVE",
				"toolkit": map[string]any{"slug": "googlemeet"},
			},
		}
		fake.mu.Unlock()

		srv := newWriteTestServer(t, fake, "Meet Trabalho")
		h, err := mcptest.NewHarness(ctx, srv)
		if err != nil {
			t.Fatalf("NewHarness: %v", err)
		}
		defer func() { _ = h.Close() }()

		res, err := h.CallTool(ctx, "meet_list_conferences", map[string]any{})
		if err != nil || !res.IsError || !strings.Contains(extractTextContent(res), "not_found") {
			t.Fatalf("another user account should be rejected with not_found, got err=%v res=%s", err, extractTextContent(res))
		}
	})

	t.Run("mismatched_id_and_http_200_successful_false", func(t *testing.T) {
		t.Parallel()
		fake := newFakeMeetServer()
		defer fake.Close()
		fake.mu.Lock()
		fake.toolOverrides["GOOGLEMEET_GET_CONFERENCE_RECORD_BY_NAME"] = map[string]any{
			"name":  "conferenceRecords/other-conf",
			"space": "spaces/spc-100",
		}
		fake.toolOverrides["GOOGLEMEET_GET_MEET"] = map[string]any{
			"name": "spaces/other-space",
		}
		fake.toolFailures["GOOGLEMEET_LIST_RECORDINGS"] = "Workspace plan does not include recordings"
		fake.mu.Unlock()

		srv := newWriteTestServer(t, fake, "Meet Trabalho")
		h, err := mcptest.NewHarness(ctx, srv)
		if err != nil {
			t.Fatalf("NewHarness: %v", err)
		}
		defer func() { _ = h.Close() }()

		res, err := h.CallTool(ctx, "meet_get_conference", map[string]any{"conference_record_id": "conferenceRecords/conf-100"})
		if err != nil || !res.IsError || !strings.Contains(extractTextContent(res), "not_found") {
			t.Fatalf("mismatched conference ID = %s (err=%v), want not_found", extractTextContent(res), err)
		}
		res, err = h.CallTool(ctx, "meet_get_space", map[string]any{"space_name": "spaces/spc-100"})
		if err != nil || !res.IsError || !strings.Contains(extractTextContent(res), "not_found") {
			t.Fatalf("mismatched space name = %s (err=%v), want not_found", extractTextContent(res), err)
		}
		res, err = h.CallTool(ctx, "meet_list_recordings", map[string]any{"conference_record_id": "conferenceRecords/conf-100"})
		if err != nil || !res.IsError {
			t.Fatalf("HTTP 200 successful:false must fail, got err=%v res=%s", err, extractTextContent(res))
		}
	})

	t.Run("pagination_without_total_and_missing_fields", func(t *testing.T) {
		t.Parallel()
		fake := newFakeMeetServer()
		defer fake.Close()
		fake.mu.Lock()
		fake.toolOverrides["GOOGLEMEET_LIST_CONFERENCE_RECORDS"] = map[string]any{
			"conferenceRecords": []map[string]any{{"name": "conferenceRecords/conf-1"}},
			"nextPageToken":     "next-page-2",
		}
		fake.toolOverrides["GOOGLEMEET_LIST_PARTICIPANTS"] = map[string]any{}
		fake.mu.Unlock()

		srv := newWriteTestServer(t, fake, "Meet Trabalho")
		h, err := mcptest.NewHarness(ctx, srv)
		if err != nil {
			t.Fatalf("NewHarness: %v", err)
		}
		defer func() { _ = h.Close() }()

		res, err := h.CallTool(ctx, "meet_list_conferences", map[string]any{})
		txt := extractTextContent(res)
		if err != nil || res.IsError || !strings.Contains(txt, `"complete":false`) || strings.Contains(txt, `"total":0`) {
			t.Fatalf("pagination without total = %s (err=%v)", txt, err)
		}

		res, err = h.CallTool(ctx, "meet_list_participants", map[string]any{"conference_record_id": "conferenceRecords/conf-100"})
		txt = extractTextContent(res)
		if err != nil || res.IsError || !strings.Contains(txt, `"items":[]`) {
			t.Fatalf("missing fields should return items:[], got %s (err=%v)", txt, err)
		}
	})

	t.Run("forged_newline_in_name_blank_label_and_uncertain_outcome", func(t *testing.T) {
		t.Parallel()
		fake := newFakeMeetServer()
		defer fake.Close()
		fake.mu.Lock()
		fake.toolOverrides["GOOGLEMEET_LIST_PARTICIPANTS"] = map[string]any{
			"participants": []map[string]any{
				{
					"name": "conferenceRecords/conf-100/participants/p-1",
					"signedinUser": map[string]any{
						"displayName": "Alice\nFakeField: injected",
					},
				},
			},
		}
		fake.toolHTTPStatus["GOOGLEMEET_CREATE_MEET"] = http.StatusInternalServerError
		fake.toolOverrides["GOOGLEMEET_UPDATE_SPACE"] = map[string]any{}
		fake.mu.Unlock()

		// Blank label must omit "()".
		srv := newWriteTestServer(t, fake, "")
		h, err := mcptest.NewHarness(ctx, srv)
		if err != nil {
			t.Fatalf("NewHarness: %v", err)
		}
		defer func() { _ = h.Close() }()

		prev, err := h.CallTool(ctx, "meet_end_active_conference", map[string]any{"space_name": "spaces/spc-100"})
		if err != nil || prev.IsError {
			t.Fatalf("end_active_conference preview failed: err=%v res=%s", err, extractTextContent(prev))
		}
		prevText := extractTextContent(prev)
		if strings.Contains(prevText, "()") {
			t.Fatalf("blank account label must not render empty parentheses: %s", prevText)
		}
		if strings.Contains(prevText, "\nFakeField:") {
			t.Fatalf("forged newline in participant name leaked raw newline into preview: %s", prevText)
		}

		// 500 on CreateSpace -> uncertain_outcome.
		isErr, body := confirmAndCallTool(ctx, t, h, "meet_create_space", map[string]any{"moderation": "ON"})
		if !isErr || !strings.Contains(body, "uncertain_outcome") {
			t.Fatalf("500 on CreateSpace = %s (isErr=%v), want uncertain_outcome", body, isErr)
		}

		// Missing ID on UpdateSpace -> uncertain_outcome.
		isErr, body = confirmAndCallTool(ctx, t, h, "meet_update_space", map[string]any{
			"space_name": "spaces/spc-100",
			"moderation": "OFF",
		})
		if !isErr || !strings.Contains(body, "uncertain_outcome") {
			t.Fatalf("missing ID on UpdateSpace = %s (isErr=%v), want uncertain_outcome", body, isErr)
		}
	})
}
