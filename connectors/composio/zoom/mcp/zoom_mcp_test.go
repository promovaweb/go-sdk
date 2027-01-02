package zoommcp

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"testing"

	"github.com/promovaweb/go-sdk/connectors/composio"
	sdkmcp "github.com/promovaweb/go-sdk/runtime/mcp"
	"github.com/promovaweb/go-sdk/runtime/mcp/accounts"
	"github.com/promovaweb/go-sdk/runtime/mcp/auth"
	zoom "github.com/promovaweb/go-sdk/connectors/composio/zoom"
)

// TestAccountRegistryAndHostValidation verifies account registration,
// required fields, subject isolation, and official/custom Composio host rules.
func TestAccountRegistryAndHostValidation(t *testing.T) {
	t.Parallel()

	// Nil registry rejected by NewServer.
	if _, err := NewServer(nil, nil); err == nil {
		t.Fatal("expected error for nil registry")
	}

	// Default registry rejects custom hosts and accepts official host or empty BaseURL.
	reg := NewAccountRegistry(nil)
	if err := reg.Register("alice", Account{
		Alias:              "bad_host",
		APIKey:             composio.NewSecret("cmp_test_123456"),
		UserID:             "usr_1",
		ConnectedAccountID: "ca_1",
		BaseURL:            "https://evil.example.com",
	}); err == nil {
		t.Fatal("expected error for custom host without WithCustomHosts")
	}
	if err := reg.Register("alice", Account{
		Alias:              "official",
		Label:              "Oficial",
		APIKey:             composio.NewSecret("cmp_test_123456"),
		UserID:             "usr_1",
		ConnectedAccountID: "ca_1",
		BaseURL:            "https://backend.composio.dev",
		ToolkitVersion:     "20261210_00",
	}); err != nil {
		t.Fatalf("official host should succeed: %v", err)
	}

	// Subject isolation: bob cannot see alice's accounts.
	if got := reg.List("bob"); len(got) != 0 {
		t.Fatalf("expected 0 accounts for bob, got %d", len(got))
	}
	if aliases, err := reg.ListAccounts(context.Background(), "alice"); err != nil || len(aliases) != 1 || aliases[0] != "official" {
		t.Fatalf("unexpected ListAccounts: %v %v", aliases, err)
	}

	// Missing required fields.
	for _, tc := range []struct {
		name string
		acc  Account
	}{
		{"missing_api_key", Account{Alias: "a", UserID: "u", ConnectedAccountID: "ca"}},
		{"missing_user_id", Account{Alias: "a", APIKey: composio.NewSecret("k"), ConnectedAccountID: "ca"}},
		{"missing_ca_id", Account{Alias: "a", APIKey: composio.NewSecret("k"), UserID: "u"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := NewAccountRegistry()
			if err := r.Register("alice", tc.acc); err == nil {
				t.Fatalf("%s: expected validation error", tc.name)
			}
		})
	}

	// BaseURL validation edge cases.
	for _, tc := range []struct {
		raw    string
		custom bool
		ok     bool
	}{
		{"", false, true},
		{"https://backend.composio.dev", false, true},
		{"http://backend.composio.dev", false, false},
		{"ftp://backend.composio.dev", true, false},
		{"https://user:pass@backend.composio.dev", true, false},
		{"://bad", true, false},
		{"http://127.0.0.1:8080", true, true},
		{"http://localhost:8080", true, true},
		{"http://[::1]:8080", true, true},
		{"http://example.com", true, false},
		{"https://custom.composio.internal", true, true},
	} {
		err := validateComposioBaseURL(tc.raw, tc.custom)
		if tc.ok && err != nil {
			t.Errorf("validateComposioBaseURL(%q, %v) unexpected error: %v", tc.raw, tc.custom, err)
		}
		if !tc.ok && err == nil {
			t.Errorf("validateComposioBaseURL(%q, %v) expected error", tc.raw, tc.custom)
		}
	}

	// Constructor failure propagation in buildBoundClientWith.
	entry := accounts.Entry[accountConfig]{
		Alias: "x",
		Config: accountConfig{
			APIKey:             composio.NewSecret("cmp_key_123456"),
			UserID:             "u1",
			ConnectedAccountID: "ca1",
		},
	}
	if _, err := buildBoundClientWith(
		entry,
		func(...composio.Option) (*composio.Client, error) { return nil, errors.New("boom composio") },
		zoom.NewClient,
	); err == nil || !strings.Contains(err.Error(), "boom composio") {
		t.Fatalf("expected composio init error, got %v", err)
	}
	if _, err := buildBoundClientWith(
		entry,
		composio.NewClient,
		func(*composio.Client, ...zoom.Option) (*zoom.Client, error) { return nil, errors.New("boom zoom") },
	); err == nil || !strings.Contains(err.Error(), "boom zoom") {
		t.Fatalf("expected zoom init error, got %v", err)
	}

	// Module isolated group flags register without panicking.
	mod := Module(reg, nil, WithCreateMeeting(), WithCancelMeeting(), WithDeleteRecordings())
	if len(mod.IsolatedGroups) != 3 {
		t.Fatalf("expected 3 isolated groups, got %v", mod.IsolatedGroups)
	}
}

// TestConnectedAccountOwnershipVerification verifies server-side rejection of
// missing user_id, mismatched user_id, wrong toolkit, and upstream errors.
func TestConnectedAccountOwnershipVerification(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	t.Run("rejects_missing_user_id", func(t *testing.T) {
		fake := newFakeComposioZoom(t)
		fake.mu.Lock()
		fake.connectedAccounts = []map[string]any{
			{"id": "ca_zoom_1", "toolkit": map[string]any{"slug": "zoom"}},
		}
		fake.mu.Unlock()
		h, _ := newTestHarness(ctx, t, fake)
		text, isErr := callToolText(t, ctx, h, "zoom_get_current_user", nil)
		if !isErr || !strings.Contains(text, "not_found") {
			t.Fatalf("expected not_found for missing user_id, got isErr=%v text=%s", isErr, text)
		}
	})

	t.Run("rejects_mismatched_user_id", func(t *testing.T) {
		fake := newFakeComposioZoom(t)
		fake.mu.Lock()
		fake.connectedAccounts = []map[string]any{
			{"id": "ca_zoom_1", "user_id": "usr_other", "toolkit": map[string]any{"slug": "zoom"}},
		}
		fake.mu.Unlock()
		h, _ := newTestHarness(ctx, t, fake)
		text, isErr := callToolText(t, ctx, h, "zoom_get_current_user", nil)
		if !isErr || !strings.Contains(text, "not_found") {
			t.Fatalf("expected not_found for mismatched user_id, got isErr=%v text=%s", isErr, text)
		}
	})

	t.Run("rejects_wrong_toolkit", func(t *testing.T) {
		fake := newFakeComposioZoom(t)
		fake.mu.Lock()
		fake.connectedAccounts = []map[string]any{
			{"id": "ca_zoom_1", "user_id": "usr_alice", "toolkit": map[string]any{"slug": "gmail"}},
		}
		fake.mu.Unlock()
		h, _ := newTestHarness(ctx, t, fake)
		text, isErr := callToolText(t, ctx, h, "zoom_get_current_user", nil)
		if !isErr || !strings.Contains(text, "forbidden") {
			t.Fatalf("expected forbidden for non-zoom toolkit, got isErr=%v text=%s", isErr, text)
		}
	})

	t.Run("propagates_connected_accounts_api_error", func(t *testing.T) {
		fake := newFakeComposioZoom(t)
		fake.mu.Lock()
		fake.connectedAccountsStatus = http.StatusUnauthorized
		fake.mu.Unlock()
		h, _ := newTestHarness(ctx, t, fake)
		text, isErr := callToolText(t, ctx, h, "zoom_get_current_user", nil)
		if !isErr || !strings.Contains(text, "unauthorized") {
			t.Fatalf("expected unauthorized on 401 connected_accounts, got isErr=%v text=%s", isErr, text)
		}
	})
}

// TestDefaultReadOnlyToolsAndPrivacyRedaction verifies the 10 read-only
// default tools, Untrusted marking, and complete redaction of Zoom secrets.
func TestDefaultReadOnlyToolsAndPrivacyRedaction(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	fake := newFakeComposioZoom(t)
	h, _ := newTestHarness(ctx, t, fake)

	// Default profile must be read-only and expose exactly 10 tools (<= 14).
	tools, err := h.ListTools(ctx)
	if err != nil {
		t.Fatalf("ListTools failed: %v", err)
	}
	if len(tools) != 10 {
		t.Fatalf("expected 10 default tools, got %d", len(tools))
	}
	for _, tl := range tools {
		if tl.Annotations == nil || !tl.Annotations.ReadOnlyHint {
			t.Errorf("default tool %s must have ReadOnlyHint=true", tl.Name)
		}
	}

	// Forbidden secrets that must NEVER appear in any tool response.
	forbiddenSecrets := []string{
		"EMBEDDED_SECRET_PWD",
		"HOST_SECRET_ZAK",
		"MEETING_PASS_123",
		"ENC_PASS_456",
		"PSTN_PASS_789",
		"H323_PASS_000",
		"PASSCODE_999",
		"REC_PASS_111",
		"PLAY_PASS_222",
		"JWT_DOWNLOAD_TOKEN_SECRET",
		"SECRET_DL",
		"SECRET_VTT",
		"REG_SECRET_PWD",
		"secret_zak_token_do_not_leak",
		"supersecret",
		"secretzak",
		"LEAKME",
		"HIDE_ME",
		"SECRET_VTT_PWD",
		"pwd=",
		"zak=",
		"start_url",
		"download_access_token",
	}

	assertNoSecrets := func(toolName, text string) {
		t.Helper()
		for _, secret := range forbiddenSecrets {
			if strings.Contains(text, secret) {
				t.Errorf("%s leaked forbidden secret %q in output:\n%s", toolName, secret, text)
			}
		}
	}

	// 1. zoom_list_accounts
	text, isErr := callToolText(t, ctx, h, "zoom_list_accounts", nil)
	if isErr || !strings.Contains(text, `"alias":"trabalho"`) {
		t.Fatalf("zoom_list_accounts failed: isErr=%v text=%s", isErr, text)
	}

	// 2. zoom_get_current_user
	text, isErr = callToolText(t, ctx, h, "zoom_get_current_user", nil)
	if isErr || !strings.Contains(text, `"id":"zoom_u_42"`) || !strings.Contains(text, "zoom_user_name") {
		t.Fatalf("zoom_get_current_user failed: isErr=%v text=%s", isErr, text)
	}
	assertNoSecrets("zoom_get_current_user", text)

	// 3. zoom_list_upcoming_meetings
	text, isErr = callToolText(t, ctx, h, "zoom_list_upcoming_meetings", map[string]any{
		"type":     "scheduled",
		"from":     "2027-01-01",
		"to":       "2027-01-31",
		"timezone": "America/Sao_Paulo",
		"limit":    10,
	})
	if isErr || !strings.Contains(text, `"id":"98765432101"`) || !strings.Contains(text, `"complete":true`) || !strings.Contains(text, "zoom_meeting_topic") {
		t.Fatalf("zoom_list_upcoming_meetings failed: isErr=%v text=%s", isErr, text)
	}
	assertNoSecrets("zoom_list_upcoming_meetings", text)

	// 4. zoom_get_meeting
	text, isErr = callToolText(t, ctx, h, "zoom_get_meeting", map[string]any{"meeting_id": "98765432101"})
	if isErr || !strings.Contains(text, `"id":"98765432101"`) || !strings.Contains(text, "zoom_meeting_agenda") {
		t.Fatalf("zoom_get_meeting failed: isErr=%v text=%s", isErr, text)
	}
	assertNoSecrets("zoom_get_meeting", text)

	// 5. zoom_list_recordings
	text, isErr = callToolText(t, ctx, h, "zoom_list_recordings", map[string]any{"from": "2027-01-01", "to": "2027-01-31"})
	if isErr || !strings.Contains(text, `"file_count":1`) || !strings.Contains(text, `"complete":true`) {
		t.Fatalf("zoom_list_recordings failed: isErr=%v text=%s", isErr, text)
	}
	assertNoSecrets("zoom_list_recordings", text)

	// 6. zoom_get_meeting_recordings (double-encoded UUID with / and //)
	text, isErr = callToolText(t, ctx, h, "zoom_get_meeting_recordings", map[string]any{"meeting_id": "/double//slash=="})
	if isErr || !strings.Contains(text, `"file_count":1`) {
		t.Fatalf("zoom_get_meeting_recordings failed: isErr=%v text=%s", isErr, text)
	}
	assertNoSecrets("zoom_get_meeting_recordings", text)

	// 7. zoom_get_meeting_summary
	text, isErr = callToolText(t, ctx, h, "zoom_get_meeting_summary", map[string]any{"meeting_id": "/double//slash=="})
	if isErr || !strings.Contains(text, "zoom_summary_overview") || !strings.Contains(text, "zoom_summary_next_step") {
		t.Fatalf("zoom_get_meeting_summary failed: isErr=%v text=%s", isErr, text)
	}
	assertNoSecrets("zoom_get_meeting_summary", text)

	// 8. zoom_get_meeting_transcript
	text, isErr = callToolText(t, ctx, h, "zoom_get_meeting_transcript", map[string]any{"meeting_id": "/double//slash=="})
	if isErr || !strings.Contains(text, "zoom_meeting_transcript") {
		t.Fatalf("zoom_get_meeting_transcript failed: isErr=%v text=%s", isErr, text)
	}
	assertNoSecrets("zoom_get_meeting_transcript", text)

	// 9. zoom_list_past_participants
	text, isErr = callToolText(t, ctx, h, "zoom_list_past_participants", map[string]any{"meeting_id": "/double//slash=="})
	if isErr || !strings.Contains(text, "zoom_participant_name") || !strings.Contains(text, `"complete":true`) {
		t.Fatalf("zoom_list_past_participants failed: isErr=%v text=%s", isErr, text)
	}
	assertNoSecrets("zoom_list_past_participants", text)

	// 10. zoom_list_meeting_registrants
	text, isErr = callToolText(t, ctx, h, "zoom_list_meeting_registrants", map[string]any{"meeting_id": "98765432101", "status": "approved"})
	if isErr || !strings.Contains(text, "zoom_registrant_email") || !strings.Contains(text, `"complete":true`) {
		t.Fatalf("zoom_list_meeting_registrants failed: isErr=%v text=%s", isErr, text)
	}
	assertNoSecrets("zoom_list_meeting_registrants", text)

	// Verify user_id and connected_account_id are rejected as tool arguments (additionalProperties: false).
	text, isErr = callToolText(t, ctx, h, "zoom_list_upcoming_meetings", map[string]any{"user_id": "other"})
	if !isErr {
		t.Fatalf("expected error when passing user_id argument, got: %s", text)
	}
}

// TestReadHostileResponsesPaginationAndValidation verifies swapped/empty ID
// rejection, pagination complete semantics, successful:false, and validation.
func TestReadHostileResponsesPaginationAndValidation(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	t.Run("swapped_or_empty_ids_rejected", func(t *testing.T) {
		fake := newFakeComposioZoom(t)
		fake.mu.Lock()
		fake.slugHandlers["ZOOM_GET_USER"] = func(map[string]any) (int, map[string]any) {
			return http.StatusOK, map[string]any{"successful": true, "data": map[string]any{"email": "no-id@example.com"}}
		}
		fake.slugHandlers["ZOOM_GET_A_MEETING"] = func(map[string]any) (int, map[string]any) {
			return http.StatusOK, map[string]any{"successful": true, "data": map[string]any{"id": 9999999, "topic": "Wrong"}}
		}
		fake.slugHandlers["ZOOM_GET_MEETING_RECORDINGS"] = func(map[string]any) (int, map[string]any) {
			return http.StatusOK, map[string]any{"successful": true, "data": map[string]any{"id": 9999999, "recording_files": []any{}}}
		}
		fake.slugHandlers["ZOOM_GET_A_MEETING_SUMMARY"] = func(map[string]any) (int, map[string]any) {
			return http.StatusOK, map[string]any{"successful": true, "data": map[string]any{"meeting_id": 9999999}}
		}
		fake.slugHandlers["ZOOM_GET_MEETING_TRANSCRIPT"] = func(map[string]any) (int, map[string]any) {
			return http.StatusOK, map[string]any{"successful": true, "data": map[string]any{"meeting_id": 9999999}}
		}
		fake.slugHandlers["ZOOM_GET_PAST_MEETING_PARTICIPANTS"] = func(map[string]any) (int, map[string]any) {
			return http.StatusOK, map[string]any{"successful": true, "data": map[string]any{"meeting_id": 9999999, "participants": []any{}}}
		}
		fake.slugHandlers["ZOOM_LIST_MEETING_REGISTRANTS"] = func(map[string]any) (int, map[string]any) {
			return http.StatusOK, map[string]any{"successful": true, "data": map[string]any{"meeting_id": 9999999, "registrants": []any{}}}
		}
		fake.mu.Unlock()

		h, _ := newTestHarness(ctx, t, fake)
		for _, tc := range []struct {
			tool string
			args map[string]any
		}{
			{"zoom_get_current_user", nil},
			{"zoom_get_meeting", map[string]any{"meeting_id": "12345"}},
			{"zoom_get_meeting_recordings", map[string]any{"meeting_id": "12345"}},
			{"zoom_get_meeting_summary", map[string]any{"meeting_id": "12345"}},
			{"zoom_get_meeting_transcript", map[string]any{"meeting_id": "12345"}},
			{"zoom_list_past_participants", map[string]any{"meeting_id": "12345"}},
			{"zoom_list_meeting_registrants", map[string]any{"meeting_id": "12345"}},
		} {
			text, isErr := callToolText(t, ctx, h, tc.tool, tc.args)
			if !isErr || !strings.Contains(text, "not_found") {
				t.Errorf("%s expected not_found on swapped/empty ID, got isErr=%v text=%s", tc.tool, isErr, text)
			}
		}
	})

	t.Run("pagination_unknown_total_and_empty_slices", func(t *testing.T) {
		fake := newFakeComposioZoom(t)
		fake.mu.Lock()
		// Unknown total with 1 item and no next_page_token -> complete must be false and total_records must NOT be 0.
		fake.slugHandlers["ZOOM_LIST_MEETINGS"] = func(map[string]any) (int, map[string]any) {
			return http.StatusOK, map[string]any{
				"successful": true,
				"data": map[string]any{
					"meetings": []any{"non-object-ignored", map[string]any{"id": 111, "topic": "Solo"}},
				},
			}
		}
		// Empty list with no total -> [] (never null), complete true.
		fake.slugHandlers["ZOOM_LIST_ALL_RECORDINGS"] = func(map[string]any) (int, map[string]any) {
			return http.StatusOK, map[string]any{
				"successful": true,
				"data": map[string]any{
					"meetings": []any{"ignored"},
				},
			}
		}
		// next_page_token present -> complete false.
		fake.slugHandlers["ZOOM_GET_PAST_MEETING_PARTICIPANTS"] = func(map[string]any) (int, map[string]any) {
			return http.StatusOK, map[string]any{
				"successful": true,
				"data": map[string]any{
					"next_page_token": "tok_2",
					"total_records":   5,
					"participants":    []any{"ignored", map[string]any{"id": "p1", "name": "Ana"}},
				},
			}
		}
		fake.slugHandlers["ZOOM_LIST_MEETING_REGISTRANTS"] = func(map[string]any) (int, map[string]any) {
			return http.StatusOK, map[string]any{
				"successful": true,
				"data": map[string]any{
					"page_number": 1,
					"page_count":  2,
					"registrants": []any{"ignored"},
				},
			}
		}
		fake.mu.Unlock()

		h, _ := newTestHarness(ctx, t, fake)

		text, isErr := callToolText(t, ctx, h, "zoom_list_upcoming_meetings", nil)
		if isErr || !strings.Contains(text, `"complete":false`) || strings.Contains(text, `"total_records"`) {
			t.Fatalf("expected complete=false and omitted total_records, got: %s", text)
		}

		text, isErr = callToolText(t, ctx, h, "zoom_list_recordings", nil)
		if isErr || !strings.Contains(text, `"recordings":[]`) || !strings.Contains(text, `"complete":true`) {
			t.Fatalf("expected empty recordings [] and complete=true, got: %s", text)
		}

		text, isErr = callToolText(t, ctx, h, "zoom_list_past_participants", map[string]any{"meeting_id": "111"})
		if isErr || !strings.Contains(text, `"complete":false`) {
			t.Fatalf("expected complete=false when next_page_token present, got: %s", text)
		}

		text, isErr = callToolText(t, ctx, h, "zoom_list_meeting_registrants", map[string]any{"meeting_id": "111"})
		if isErr || !strings.Contains(text, `"complete":false`) || !strings.Contains(text, `"registrants":[]`) {
			t.Fatalf("expected complete=false when page_number < page_count, got: %s", text)
		}
	})

	t.Run("successful_false_and_malformed_payloads", func(t *testing.T) {
		fake := newFakeComposioZoom(t)
		fake.mu.Lock()
		fake.slugHandlers["ZOOM_GET_USER"] = func(map[string]any) (int, map[string]any) {
			return http.StatusOK, map[string]any{
				"successful": true,
				"data":       map[string]any{"successful": false, "message": "Zoom inner error password=LEAK"},
			}
		}
		fake.slugHandlers["ZOOM_LIST_MEETINGS"] = func(map[string]any) (int, map[string]any) {
			return http.StatusOK, map[string]any{
				"successful": true,
				"data":       map[string]any{"successful": false},
			}
		}
		fake.slugHandlers["ZOOM_GET_A_MEETING"] = func(map[string]any) (int, map[string]any) {
			return http.StatusOK, map[string]any{"successful": true, "data": nil}
		}
		fake.slugHandlers["ZOOM_GET_MEETING_RECORDINGS"] = func(map[string]any) (int, map[string]any) {
			return http.StatusOK, map[string]any{"successful": true, "data": "not-json"}
		}
		fake.slugHandlers["ZOOM_GET_A_MEETING_SUMMARY"] = func(map[string]any) (int, map[string]any) {
			return http.StatusOK, map[string]any{
				"successful": true,
				"data":       `{"meeting_id": 123, "summary_details": ["skip", {"label":"A","summary":"B"}], "next_steps": [123, "Go"]}`,
			}
		}
		fake.slugHandlers["ZOOM_GET_MEETING_TRANSCRIPT"] = func(map[string]any) (int, map[string]any) {
			return http.StatusOK, map[string]any{"successful": false, "error": "transcript unavailable"}
		}
		fake.slugHandlers["ZOOM_LIST_ALL_RECORDINGS"] = func(map[string]any) (int, map[string]any) {
			return http.StatusOK, map[string]any{"successful": false, "error": "recording forbidden"}
		}
		fake.slugHandlers["ZOOM_GET_PAST_MEETING_PARTICIPANTS"] = func(map[string]any) (int, map[string]any) {
			return http.StatusOK, map[string]any{"successful": false, "error": "participants error"}
		}
		fake.slugHandlers["ZOOM_LIST_MEETING_REGISTRANTS"] = func(map[string]any) (int, map[string]any) {
			return http.StatusOK, map[string]any{"successful": false, "error": "registrants error"}
		}
		fake.mu.Unlock()

		h, _ := newTestHarness(ctx, t, fake)

		text, isErr := callToolText(t, ctx, h, "zoom_get_current_user", nil)
		if !isErr || !strings.Contains(text, "upstream_rejected") || strings.Contains(text, "LEAK") {
			t.Fatalf("expected sanitized upstream_rejected, got: %s", text)
		}
		text, isErr = callToolText(t, ctx, h, "zoom_list_upcoming_meetings", nil)
		if !isErr || !strings.Contains(text, "upstream_rejected") {
			t.Fatalf("expected upstream_rejected for successful:false without message, got: %s", text)
		}
		text, isErr = callToolText(t, ctx, h, "zoom_get_meeting", map[string]any{"meeting_id": "123"})
		if !isErr || !strings.Contains(text, "upstream_rejected") {
			t.Fatalf("expected upstream_rejected for null data, got: %s", text)
		}
		text, isErr = callToolText(t, ctx, h, "zoom_get_meeting_recordings", map[string]any{"meeting_id": "123"})
		if !isErr || !strings.Contains(text, "upstream_rejected") {
			t.Fatalf("expected upstream_rejected for invalid JSON string, got: %s", text)
		}
		// String-encoded JSON succeeds for summary.
		text, isErr = callToolText(t, ctx, h, "zoom_get_meeting_summary", map[string]any{"meeting_id": "123"})
		if isErr || !strings.Contains(text, "zoom_summary_next_step") {
			t.Fatalf("expected string-encoded JSON summary to succeed, got: %s", text)
		}
		for _, tc := range []struct {
			tool string
			args map[string]any
		}{
			{"zoom_get_meeting_transcript", map[string]any{"meeting_id": "123"}},
			{"zoom_list_recordings", nil},
			{"zoom_list_past_participants", map[string]any{"meeting_id": "123"}},
			{"zoom_list_meeting_registrants", map[string]any{"meeting_id": "123"}},
		} {
			text, isErr = callToolText(t, ctx, h, tc.tool, tc.args)
			if !isErr {
				t.Errorf("%s expected error on successful:false, got: %s", tc.tool, text)
			}
		}
	})

	t.Run("upstream_and_decode_errors_for_all_read_tools", func(t *testing.T) {
		// 1. All read tools handle upstream execution errors (HTTP 500).
		fake500 := newFakeComposioZoom(t)
		fake500.mu.Lock()
		for _, slug := range []string{
			"ZOOM_GET_USER",
			"ZOOM_LIST_MEETINGS",
			"ZOOM_GET_A_MEETING",
			"ZOOM_LIST_ALL_RECORDINGS",
			"ZOOM_GET_MEETING_RECORDINGS",
			"ZOOM_GET_A_MEETING_SUMMARY",
			"ZOOM_GET_MEETING_TRANSCRIPT",
			"ZOOM_GET_PAST_MEETING_PARTICIPANTS",
			"ZOOM_LIST_MEETING_REGISTRANTS",
		} {
			fake500.slugHandlers[slug] = func(map[string]any) (int, map[string]any) {
				return http.StatusInternalServerError, map[string]any{"error": map[string]any{"message": "boom"}}
			}
		}
		fake500.mu.Unlock()
		h500, _ := newTestHarness(ctx, t, fake500)

		// 2. All read tools handle unreadable/empty data payloads.
		fakeBad := newFakeComposioZoom(t)
		fakeBad.mu.Lock()
		for _, slug := range []string{
			"ZOOM_LIST_ALL_RECORDINGS",
			"ZOOM_GET_A_MEETING_SUMMARY",
			"ZOOM_GET_MEETING_TRANSCRIPT",
			"ZOOM_GET_PAST_MEETING_PARTICIPANTS",
			"ZOOM_LIST_MEETING_REGISTRANTS",
		} {
			fakeBad.slugHandlers[slug] = func(map[string]any) (int, map[string]any) {
				return http.StatusOK, map[string]any{"successful": true, "data": nil}
			}
		}
		fakeBad.mu.Unlock()
		hBad, _ := newTestHarness(ctx, t, fakeBad)

		calls := []struct {
			tool string
			args map[string]any
		}{
			{"zoom_get_current_user", nil},
			{"zoom_list_upcoming_meetings", nil},
			{"zoom_get_meeting", map[string]any{"meeting_id": "123"}},
			{"zoom_list_recordings", nil},
			{"zoom_get_meeting_recordings", map[string]any{"meeting_id": "123"}},
			{"zoom_get_meeting_summary", map[string]any{"meeting_id": "123"}},
			{"zoom_get_meeting_transcript", map[string]any{"meeting_id": "123"}},
			{"zoom_list_past_participants", map[string]any{"meeting_id": "123"}},
			{"zoom_list_meeting_registrants", map[string]any{"meeting_id": "123"}},
		}
		for _, tc := range calls {
			if _, isErr := callToolText(t, ctx, h500, tc.tool, tc.args); !isErr {
				t.Errorf("%s expected error on HTTP 500", tc.tool)
			}
		}
		for _, tc := range calls[3:] {
			if tc.tool == "zoom_get_meeting_recordings" {
				continue
			}
			if _, isErr := callToolText(t, ctx, hBad, tc.tool, tc.args); !isErr {
				t.Errorf("%s expected error on empty data payload", tc.tool)
			}
		}
	})

	t.Run("argument_validation_and_unknown_account", func(t *testing.T) {
		fake := newFakeComposioZoom(t)
		h, _ := newTestHarness(ctx, t, fake)

		cases := []struct {
			tool string
			args map[string]any
		}{
			{"zoom_get_current_user", map[string]any{"account": "missing"}},
			{"zoom_list_upcoming_meetings", map[string]any{"account": "missing"}},
			{"zoom_list_upcoming_meetings", map[string]any{"limit": 0}},
			{"zoom_list_upcoming_meetings", map[string]any{"limit": 51}},
			{"zoom_list_upcoming_meetings", map[string]any{"type": "bogus"}},
			{"zoom_list_upcoming_meetings", map[string]any{"from": "2027/01/01"}},
			{"zoom_list_upcoming_meetings", map[string]any{"from": "2027-02-30"}},
			{"zoom_list_upcoming_meetings", map[string]any{"to": "bad-date"}},
			{"zoom_list_upcoming_meetings", map[string]any{"timezone": "Local"}},
			{"zoom_list_upcoming_meetings", map[string]any{"timezone": "Mars/Olympus"}},
			{"zoom_get_meeting", map[string]any{"account": "missing", "meeting_id": "123"}},
			{"zoom_get_meeting", map[string]any{"meeting_id": "   "}},
			{"zoom_get_meeting", map[string]any{"meeting_id": "123\n456"}},
			{"zoom_get_meeting", map[string]any{"meeting_id": "../123"}},
			{"zoom_list_recordings", map[string]any{"account": "missing"}},
			{"zoom_list_recordings", map[string]any{"limit": 99}},
			{"zoom_list_recordings", map[string]any{"from": "invalid"}},
			{"zoom_list_recordings", map[string]any{"to": "invalid"}},
			{"zoom_get_meeting_recordings", map[string]any{"account": "missing", "meeting_id": "123"}},
			{"zoom_get_meeting_recordings", map[string]any{"meeting_id": ""}},
			{"zoom_get_meeting_summary", map[string]any{"account": "missing", "meeting_id": "123"}},
			{"zoom_get_meeting_summary", map[string]any{"meeting_id": ""}},
			{"zoom_get_meeting_transcript", map[string]any{"account": "missing", "meeting_id": "123"}},
			{"zoom_get_meeting_transcript", map[string]any{"meeting_id": ""}},
			{"zoom_list_past_participants", map[string]any{"account": "missing", "meeting_id": "123"}},
			{"zoom_list_past_participants", map[string]any{"meeting_id": ""}},
			{"zoom_list_past_participants", map[string]any{"meeting_id": "123", "limit": 99}},
			{"zoom_list_meeting_registrants", map[string]any{"account": "missing", "meeting_id": "123"}},
			{"zoom_list_meeting_registrants", map[string]any{"meeting_id": ""}},
			{"zoom_list_meeting_registrants", map[string]any{"meeting_id": "abc"}},
			{"zoom_list_meeting_registrants", map[string]any{"meeting_id": "-5"}},
			{"zoom_list_meeting_registrants", map[string]any{"meeting_id": "123", "status": "bogus"}},
			{"zoom_list_meeting_registrants", map[string]any{"meeting_id": "123", "limit": 99}},
		}
		for _, tc := range cases {
			text, isErr := callToolText(t, ctx, h, tc.tool, tc.args)
			if !isErr {
				t.Errorf("%s(%v) expected error, got: %s", tc.tool, tc.args, text)
			}
		}
	})
}

// TestSecurityHelpersAndErrorMapping verifies secret scrubbing, join URL
// sanitization, JSON helpers, error mapping, and argument type checks.
func TestSecurityHelpersAndErrorMapping(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	// mustSchema panic on unmarshalable value.
	func() {
		defer func() {
			if recover() == nil {
				t.Fatal("expected panic from mustSchema")
			}
		}()
		mustSchema(map[string]any{"bad": make(chan int)})
	}()

	// sanitizeJoinURL edge cases.
	if got := sanitizeJoinURL(""); got != "" {
		t.Fatalf("expected empty, got %q", got)
	}
	if got := sanitizeJoinURL("://bad"); got != "" {
		t.Fatalf("expected empty for bad URL, got %q", got)
	}
	if got := sanitizeJoinURL("ftp://zoom.us/j/123"); got != "" {
		t.Fatalf("expected empty for ftp, got %q", got)
	}
	if got := sanitizeJoinURL("https://us02web.zoom.us/s/123?zak=abc"); got != "" {
		t.Fatalf("expected empty for host start URL, got %q", got)
	}
	if got := sanitizeJoinURL("https://user:pass@us02web.zoom.us/j/123?pwd=sec&zak=tok&keep=1"); got != "https://us02web.zoom.us/j/123?keep=1" {
		t.Fatalf("unexpected sanitized join URL: %q", got)
	}

	// scrubZoomSecrets and sanitizeErrorText truncation.
	if got := scrubZoomSecrets(""); got != "" {
		t.Fatalf("expected empty, got %q", got)
	}
	longErr := strings.Repeat("a", maxErrorTextLen+50)
	if got := sanitizeErrorText(longErr); len(got) != maxErrorTextLen+3 {
		t.Fatalf("expected truncated error len %d, got %d", maxErrorTextLen+3, len(got))
	}

	// JSON helpers edge cases.
	obj := map[string]any{
		"nil_val": nil,
		"num_str": "42",
		"num_val": json.Number("100"),
		"bad_arr": "not-a-slice",
	}
	if got := jsonString(obj, "nil_val", "missing"); got != "" {
		t.Fatalf("unexpected jsonString: %q", got)
	}
	if got := jsonIDString(obj, "nil_val", "num_val"); got != "100" {
		t.Fatalf("unexpected jsonIDString: %q", got)
	}
	if got := jsonInt64Ptr(obj, "nil_val", "num_str"); got == nil || *got != 42 {
		t.Fatalf("unexpected jsonInt64Ptr: %v", got)
	}
	if got := jsonSlice(obj, "bad_arr"); got != nil {
		t.Fatalf("expected nil slice for non-slice value")
	}
	if got := jsonSlice(obj, "missing_arr"); got != nil {
		t.Fatalf("expected nil slice for missing key")
	}
	if got := sanitizeRecordingFiles([]any{"not-a-map"}); len(got) != 0 {
		t.Fatalf("expected 0 files for non-map entry")
	}

	// computeComplete branches.
	two := int64(2)
	if !computeComplete("", 2, nil, &two, &two) {
		t.Fatal("expected complete=true when page_number == page_count")
	}
	if computeComplete("", 1, &two, nil, nil) {
		t.Fatal("expected complete=false when itemCount < totalRecords")
	}

	// mapReadError branches.
	if mapReadError(nil) != nil {
		t.Fatal("expected nil for nil error")
	}
	existing := sdkmcp.NewToolError("custom", "msg", "hint")
	if !errors.Is(mapReadError(existing), existing) {
		t.Fatal("expected passthrough for *sdkmcp.ToolError")
	}
	for _, tc := range []struct {
		err  error
		code string
	}{
		{context.DeadlineExceeded, "upstream_unavailable"},
		{&zoom.ProviderError{Status: http.StatusNotFound, Message: "missing"}, "not_found"},
		{&zoom.ProviderError{Status: http.StatusForbidden, Message: "no plan"}, "forbidden"},
		{&zoom.ProviderError{Status: http.StatusTooManyRequests, Message: "slow down"}, "rate_limited"},
		{&zoom.ProviderError{Status: http.StatusBadGateway, Message: "502"}, "upstream_unavailable"},
		{&zoom.ProviderError{Status: http.StatusBadRequest, Code: "300", Message: "bad pwd=SECRET"}, "upstream_rejected"},
		{&composio.ToolExecutionError{Message: "exec failed password=SECRET"}, "upstream_rejected"},
		{&composio.APIError{StatusCode: http.StatusUnauthorized, Message: "bad key"}, "unauthorized"},
		{&composio.APIError{StatusCode: http.StatusForbidden, Message: "denied"}, "forbidden"},
		{&composio.APIError{StatusCode: http.StatusNotFound, Message: "missing"}, "not_found"},
		{&composio.APIError{StatusCode: http.StatusTooManyRequests, Message: "limit"}, "rate_limited"},
		{&composio.APIError{StatusCode: http.StatusInternalServerError, Message: "500"}, "upstream_unavailable"},
		{&composio.APIError{StatusCode: http.StatusBadRequest, Code: "400", Message: "bad"}, "upstream_rejected"},
		{errors.New("dial tcp timeout"), "upstream_unavailable"},
	} {
		mapped := mapReadError(tc.err)
		var te *sdkmcp.ToolError
		if !errors.As(mapped, &te) || te.Code != tc.code {
			t.Errorf("mapReadError(%T) got %v, want code %s", tc.err, mapped, tc.code)
		}
		if strings.Contains(te.Message, "SECRET") {
			t.Errorf("mapReadError leaked secret: %s", te.Message)
		}
	}

	// ToolCall type mismatch errors directly via Handler.
	reg := NewAccountRegistry()
	for _, tl := range defaultTools(reg) {
		if tl.Name == "list_accounts" {
			continue
		}
		if _, err := tl.Handler(context.Background(), sdkmcp.ToolCall{
			Identity:  auth.Identity{Subject: "local"},
			Arguments: map[string]any{"account": 123},
		}); err == nil {
			t.Errorf("%s expected account type error", tl.Name)
		}
	}
	// Additional non-string/non-int parameter errors on registered account.
	fake := newFakeComposioZoom(t)
	_, reg2 := newTestHarness(ctx, t, fake)
	toolMap := make(map[string]sdkmcp.Tool)
	for _, tl := range defaultTools(reg2) {
		toolMap[tl.Name] = tl
	}
	badArgCases := []struct {
		tool string
		args map[string]any
	}{
		{"list_upcoming_meetings", map[string]any{"limit": "bad"}},
		{"list_upcoming_meetings", map[string]any{"type": 123}},
		{"list_upcoming_meetings", map[string]any{"from": 123}},
		{"list_upcoming_meetings", map[string]any{"to": 123}},
		{"list_upcoming_meetings", map[string]any{"timezone": 123}},
		{"list_upcoming_meetings", map[string]any{"page_token": 123}},
		{"get_meeting", map[string]any{"meeting_id": 123}},
		{"get_meeting", map[string]any{"meeting_id": "123", "occurrence_id": 123}},
		{"list_recordings", map[string]any{"limit": "bad"}},
		{"list_recordings", map[string]any{"from": 123}},
		{"list_recordings", map[string]any{"to": 123}},
		{"list_recordings", map[string]any{"page_token": 123}},
		{"get_meeting_recordings", map[string]any{"meeting_id": 123}},
		{"get_meeting_summary", map[string]any{"meeting_id": 123}},
		{"get_meeting_transcript", map[string]any{"meeting_id": 123}},
		{"list_past_participants", map[string]any{"meeting_id": 123}},
		{"list_past_participants", map[string]any{"meeting_id": "123", "limit": "bad"}},
		{"list_past_participants", map[string]any{"meeting_id": "123", "page_token": 123}},
		{"list_meeting_registrants", map[string]any{"meeting_id": 123}},
		{"list_meeting_registrants", map[string]any{"meeting_id": "123", "status": 123}},
		{"list_meeting_registrants", map[string]any{"meeting_id": "123", "occurrence_id": 123}},
		{"list_meeting_registrants", map[string]any{"meeting_id": "123", "limit": "bad"}},
		{"list_meeting_registrants", map[string]any{"meeting_id": "123", "page_token": 123}},
	}
	for _, bc := range badArgCases {
		if _, err := toolMap[bc.tool].Handler(context.Background(), sdkmcp.ToolCall{
			Identity:  auth.Identity{Subject: "local"},
			Arguments: bc.args,
		}); err == nil {
			t.Errorf("%s(%v) expected argument type error", bc.tool, bc.args)
		}
	}
}
