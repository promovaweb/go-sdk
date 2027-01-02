package meetmcp_test

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"testing"

	"github.com/promovaweb/go-sdk/connectors/composio"
	sdkmcp "github.com/promovaweb/go-sdk/runtime/mcp"
	"github.com/promovaweb/go-sdk/runtime/mcp/mcptest"
	meetmcp "github.com/promovaweb/go-sdk/connectors/composio/google-meet/mcp"
)

// TestAccountRegistryAndOwnership proves R1 and R2: AccountRegistry validates
// required credentials (APIKey, UserID, ConnectedAccountID), enforces the
// official Composio host unless WithCustomHosts() is passed, isolates accounts
// by subject, and verifies server-side ownership and googlemeet toolkit slug.
func TestAccountRegistryAndOwnership(t *testing.T) {
	t.Parallel()

	// NewServer rejects nil registry.
	if _, err := meetmcp.NewServer(nil, nil); err == nil {
		t.Fatal("expected error for nil registry")
	}

	// Default registry enforces official host.
	strictReg := meetmcp.NewAccountRegistry(nil)
	for _, tc := range []struct {
		name string
		acc  meetmcp.Account
	}{
		{
			name: "missing APIKey",
			acc:  meetmcp.Account{Alias: "a", UserID: "u1", ConnectedAccountID: "ca1"},
		},
		{
			name: "missing UserID",
			acc:  meetmcp.Account{Alias: "a", APIKey: composio.NewSecret("ak"), ConnectedAccountID: "ca1"},
		},
		{
			name: "missing ConnectedAccountID",
			acc:  meetmcp.Account{Alias: "a", APIKey: composio.NewSecret("ak"), UserID: "u1"},
		},
		{
			name: "custom host rejected without WithCustomHosts",
			acc:  meetmcp.Account{Alias: "a", APIKey: composio.NewSecret("ak"), UserID: "u1", ConnectedAccountID: "ca1", BaseURL: "https://evil.example.com"},
		},
		{
			name: "plain http official host rejected",
			acc:  meetmcp.Account{Alias: "a", APIKey: composio.NewSecret("ak"), UserID: "u1", ConnectedAccountID: "ca1", BaseURL: "http://backend.composio.dev"},
		},
		{
			name: "invalid URL rejected",
			acc:  meetmcp.Account{Alias: "a", APIKey: composio.NewSecret("ak"), UserID: "u1", ConnectedAccountID: "ca1", BaseURL: "://bad"},
		},
		{
			name: "URL with credentials rejected",
			acc:  meetmcp.Account{Alias: "a", APIKey: composio.NewSecret("ak"), UserID: "u1", ConnectedAccountID: "ca1", BaseURL: "https://user:pass@backend.composio.dev"},
		},
		{
			name: "non-http scheme rejected",
			acc:  meetmcp.Account{Alias: "a", APIKey: composio.NewSecret("ak"), UserID: "u1", ConnectedAccountID: "ca1", BaseURL: "ftp://backend.composio.dev"},
		},
	} {
		if err := strictReg.Register("local", tc.acc); err == nil {
			t.Fatalf("%s: expected error, got nil", tc.name)
		}
	}

	// Official HTTPS host and optional fields succeed on strict registry.
	if err := strictReg.Register("local", meetmcp.Account{
		Alias:              "prod",
		Label:              "Prod Meet",
		APIKey:             composio.NewSecret("ak_prod"),
		UserID:             "u_prod",
		ConnectedAccountID: "ca_prod",
		ToolkitVersion:     "20260401_00",
		BaseURL:            "https://backend.composio.dev",
		HTTPClient:         &http.Client{},
	}); err != nil {
		t.Fatalf("Register official host: %v", err)
	}

	aliases, err := strictReg.ListAccounts(context.Background(), "local")
	if err != nil || len(aliases) != 1 || aliases[0] != "prod" {
		t.Fatalf("ListAccounts: aliases=%v err=%v", aliases, err)
	}
	if _, resErr := strictReg.Resolve("other-subject", "prod"); resErr == nil {
		t.Fatal("expected subject isolation error")
	}

	// WithCustomHosts allows loopback HTTP and custom HTTPS, rejects non-loopback HTTP.
	customReg := meetmcp.NewAccountRegistry(meetmcp.WithCustomHosts())
	if regErr := customReg.Register("local", meetmcp.Account{
		Alias:              "badhttp",
		APIKey:             composio.NewSecret("ak"),
		UserID:             "u1",
		ConnectedAccountID: "ca1",
		BaseURL:            "http://remote.example.com",
	}); regErr == nil {
		t.Fatal("expected error for non-loopback plain http")
	}

	// Ownership verification scenarios against fake server.
	fake := newFakeMeetServer()
	defer fake.Close()

	if regErr := customReg.Register("local", meetmcp.Account{
		Alias:              "work",
		Label:              "Work Meet",
		APIKey:             composio.NewSecret("ak_local_test"),
		UserID:             "user_alice",
		ConnectedAccountID: "ca_alice_meet",
		BaseURL:            fake.URL(),
	}); regErr != nil {
		t.Fatalf("Register custom loopback: %v", regErr)
	}

	srv, err := meetmcp.NewServer(customReg, nil, nil, meetmcp.WithCustomHosts())
	if err != nil {
		t.Fatalf("NewServer: %v", err)
	}
	ctx := context.Background()
	h, err := mcptest.NewHarness(ctx, srv)
	if err != nil {
		t.Fatalf("NewHarness: %v", err)
	}
	defer func() { _ = h.Close() }()

	// Wrong user_id -> not_found.
	fake.mu.Lock()
	fake.connectedAccounts = []map[string]any{
		{"id": "ca_alice_meet", "user_id": "user_bob", "toolkit": map[string]any{"slug": "googlemeet"}},
	}
	fake.mu.Unlock()
	res, err := h.CallTool(ctx, "meet_list_conferences", map[string]any{})
	if err != nil || !res.IsError || !strings.Contains(mustMarshal(res.StructuredContent), "not_found") {
		t.Fatalf("expected not_found on mismatched user_id: err=%v res=%+v", err, res)
	}

	// Missing user_id -> not_found.
	fake.mu.Lock()
	fake.connectedAccounts = []map[string]any{
		{"id": "ca_alice_meet", "toolkit": map[string]any{"slug": "googlemeet"}},
	}
	fake.mu.Unlock()
	res, err = h.CallTool(ctx, "meet_list_conferences", map[string]any{})
	if err != nil || !res.IsError || !strings.Contains(mustMarshal(res.StructuredContent), "not_found") {
		t.Fatalf("expected not_found on missing user_id: err=%v res=%+v", err, res)
	}

	// Wrong toolkit (gmail instead of googlemeet) -> permission_denied.
	fake.mu.Lock()
	fake.connectedAccounts = []map[string]any{
		{"id": "ca_alice_meet", "user_id": "user_alice", "toolkit": map[string]any{"slug": "gmail"}},
	}
	fake.mu.Unlock()
	res, err = h.CallTool(ctx, "meet_list_conferences", map[string]any{})
	if err != nil || !res.IsError || !strings.Contains(mustMarshal(res.StructuredContent), "permission_denied") {
		t.Fatalf("expected permission_denied on wrong toolkit: err=%v res=%+v", err, res)
	}

	// Connected accounts API error -> mapped error.
	fake.mu.Lock()
	fake.connectedAccountsStatus = http.StatusUnauthorized
	fake.mu.Unlock()
	res, err = h.CallTool(ctx, "meet_list_conferences", map[string]any{})
	if err != nil || !res.IsError || !strings.Contains(mustMarshal(res.StructuredContent), "unauthorized") {
		t.Fatalf("expected unauthorized on 401 connected_accounts: err=%v res=%+v", err, res)
	}
}

// TestDefaultReadOnlyProfileAndAllTools proves R3 and R4: default profile
// exposes only the 10 read-only tools, verifies returned IDs on get_conference
// and get_space, returns items: [] (never null), reports complete faithfully
// without inventing total=0, wraps external/personal fields with
// MaskSensitiveText + Untrusted, and maps upstream errors safely.
func TestDefaultReadOnlyProfileAndAllTools(t *testing.T) {
	t.Parallel()

	fake := newFakeMeetServer()
	defer fake.Close()

	reg := meetmcp.NewAccountRegistry(meetmcp.WithCustomHosts())
	if err := reg.Register("local", meetmcp.Account{
		Alias:              "work",
		Label:              "Work Meet",
		APIKey:             composio.NewSecret("ak_local_test"),
		UserID:             "user_alice",
		ConnectedAccountID: "ca_alice_meet",
		BaseURL:            fake.URL(),
	}); err != nil {
		t.Fatalf("Register: %v", err)
	}

	mod := meetmcp.Module(reg)
	if len(mod.Tools) != 10 {
		t.Fatalf("expected 10 default tools, got %d", len(mod.Tools))
	}
	for _, tool := range mod.Tools {
		if tool.Permission != sdkmcp.PermissionRead {
			t.Fatalf("tool %s must be PermissionRead, got %v", tool.Name, tool.Permission)
		}
	}

	srv, err := meetmcp.NewServer(reg, nil)
	if err != nil {
		t.Fatalf("NewServer: %v", err)
	}
	ctx := context.Background()
	h, err := mcptest.NewHarness(ctx, srv)
	if err != nil {
		t.Fatalf("NewHarness: %v", err)
	}
	defer func() { _ = h.Close() }()

	// 1. meet_list_accounts (no secrets, complete=true).
	res, err := h.CallTool(ctx, "meet_list_accounts", map[string]any{})
	if err != nil || res.IsError {
		t.Fatalf("meet_list_accounts: err=%v res=%+v", err, res)
	}
	out := mustMarshal(res.StructuredContent)
	if !strings.Contains(out, `"alias":"work"`) || strings.Contains(out, "ak_local_test") {
		t.Fatalf("unexpected list_accounts output: %s", out)
	}

	// 2. meet_list_conferences: complete=true when nextPageToken="", complete=false when present, no invented total.
	res, err = h.CallTool(ctx, "meet_list_conferences", map[string]any{"limit": 10, "filter": "end_time IS NULL"})
	if err != nil || res.IsError {
		t.Fatalf("meet_list_conferences: err=%v res=%+v", err, res)
	}
	out = mustMarshal(res.StructuredContent)
	if !strings.Contains(out, `"complete":true`) || strings.Contains(out, `"total"`) || !strings.Contains(out, `"untrusted_content":true`) {
		t.Fatalf("unexpected list_conferences output: %s", out)
	}

	fake.mu.Lock()
	fake.toolOverrides["GOOGLEMEET_LIST_CONFERENCE_RECORDS"] = map[string]any{
		"conferenceRecords": nil,
		"nextPageToken":     "tok-next",
	}
	fake.mu.Unlock()
	res, err = h.CallTool(ctx, "meet_list_conferences", map[string]any{})
	if err != nil || res.IsError {
		t.Fatalf("meet_list_conferences empty/paged: err=%v res=%+v", err, res)
	}
	out = mustMarshal(res.StructuredContent)
	if !strings.Contains(out, `"items":[]`) || !strings.Contains(out, `"complete":false`) || strings.Contains(out, `"items":null`) {
		t.Fatalf("expected items:[] and complete:false, got: %s", out)
	}
	fake.mu.Lock()
	delete(fake.toolOverrides, "GOOGLEMEET_LIST_CONFERENCE_RECORDS")
	fake.mu.Unlock()

	// 3. meet_get_conference: happy path, mismatched ID rejected, empty ID rejected, invalid ID rejected.
	res, err = h.CallTool(ctx, "meet_get_conference", map[string]any{"conference_record_id": "conf-100"})
	if err != nil || res.IsError {
		t.Fatalf("meet_get_conference: err=%v res=%+v", err, res)
	}
	fake.mu.Lock()
	fake.toolOverrides["GOOGLEMEET_GET_CONFERENCE_RECORD_BY_NAME"] = map[string]any{"name": "conferenceRecords/conf-OTHER"}
	fake.mu.Unlock()
	res, err = h.CallTool(ctx, "meet_get_conference", map[string]any{"conference_record_id": "conf-100"})
	if err != nil || !res.IsError || !strings.Contains(mustMarshal(res.StructuredContent), "not_found") {
		t.Fatalf("expected not_found on conference ID mismatch: err=%v res=%+v", err, res)
	}
	fake.mu.Lock()
	fake.toolOverrides["GOOGLEMEET_GET_CONFERENCE_RECORD_BY_NAME"] = map[string]any{"name": ""}
	fake.mu.Unlock()
	res, err = h.CallTool(ctx, "meet_get_conference", map[string]any{"conference_record_id": "conf-100"})
	if err != nil || !res.IsError || !strings.Contains(mustMarshal(res.StructuredContent), "not_found") {
		t.Fatalf("expected not_found on empty conference ID: err=%v res=%+v", err, res)
	}
	fake.mu.Lock()
	delete(fake.toolOverrides, "GOOGLEMEET_GET_CONFERENCE_RECORD_BY_NAME")
	fake.mu.Unlock()

	// 4. meet_get_space: by space ID, by meeting code, and mismatch rejection.
	res, err = h.CallTool(ctx, "meet_get_space", map[string]any{"space_name": "spaces/spc-100"})
	if err != nil || res.IsError || !strings.Contains(mustMarshal(res.StructuredContent), `"access_type":"TRUSTED"`) {
		t.Fatalf("meet_get_space: err=%v res=%+v", err, res)
	}
	fake.mu.Lock()
	fake.toolOverrides["GOOGLEMEET_GET_MEET"] = map[string]any{"name": "spaces/spc-OTHER", "meetingCode": "zzz-zzzz-zzz"}
	fake.mu.Unlock()
	res, err = h.CallTool(ctx, "meet_get_space", map[string]any{"space_name": "spaces/spc-100"})
	if err != nil || !res.IsError || !strings.Contains(mustMarshal(res.StructuredContent), "not_found") {
		t.Fatalf("expected not_found on space mismatch: err=%v res=%+v", err, res)
	}
	fake.mu.Lock()
	delete(fake.toolOverrides, "GOOGLEMEET_GET_MEET")
	fake.mu.Unlock()

	// 5. meet_list_participants: masks CPF & secret token via MaskSensitiveText and wraps as Untrusted.
	res, err = h.CallTool(ctx, "meet_list_participants", map[string]any{"conference_record_id": "conf-100"})
	if err != nil || res.IsError {
		t.Fatalf("meet_list_participants: err=%v res=%+v", err, res)
	}
	out = mustMarshal(res.StructuredContent)
	if strings.Contains(out, "123.456.789-01") || strings.Contains(out, "sk-secret-1234567890") || !strings.Contains(out, `"untrusted_content":true`) {
		t.Fatalf("participants output must mask sensitive text and wrap Untrusted: %s", out)
	}

	// 6. meet_list_participant_sessions.
	res, err = h.CallTool(ctx, "meet_list_participant_sessions", map[string]any{
		"conference_record_id": "conferenceRecords/conf-100",
		"participant_id":       "conferenceRecords/conf-100/participants/p-1",
	})
	if err != nil || res.IsError || !strings.Contains(mustMarshal(res.StructuredContent), `"complete":true`) {
		t.Fatalf("meet_list_participant_sessions: err=%v res=%+v", err, res)
	}

	// 7. meet_list_transcripts.
	res, err = h.CallTool(ctx, "meet_list_transcripts", map[string]any{"conference_record_id": "conf-100"})
	if err != nil || res.IsError || !strings.Contains(mustMarshal(res.StructuredContent), `"transcript_id":"tr-1"`) {
		t.Fatalf("meet_list_transcripts: err=%v res=%+v", err, res)
	}

	// 8. meet_list_transcript_entries: masks secret token and marks Untrusted.
	res, err = h.CallTool(ctx, "meet_list_transcript_entries", map[string]any{
		"conference_record_id": "conf-100",
		"transcript_id":        "conferenceRecords/conf-100/transcripts/tr-1",
	})
	if err != nil || res.IsError {
		t.Fatalf("meet_list_transcript_entries: err=%v res=%+v", err, res)
	}
	out = mustMarshal(res.StructuredContent)
	if strings.Contains(out, "sk-live-secret-999999") || !strings.Contains(out, `"untrusted_content":true`) {
		t.Fatalf("transcript entries must mask secrets and mark Untrusted: %s", out)
	}

	// 9. meet_list_recordings.
	res, err = h.CallTool(ctx, "meet_list_recordings", map[string]any{"conference_record_id": "conf-100"})
	if err != nil || res.IsError || !strings.Contains(mustMarshal(res.StructuredContent), `"drive_file_id":"drive-file-1"`) {
		t.Fatalf("meet_list_recordings: err=%v res=%+v", err, res)
	}

	// 10. meet_list_smart_notes: masks Bearer token and marks Untrusted.
	res, err = h.CallTool(ctx, "meet_list_smart_notes", map[string]any{"conference_record_id": "conf-100"})
	if err != nil || res.IsError {
		t.Fatalf("meet_list_smart_notes: err=%v res=%+v", err, res)
	}
	out = mustMarshal(res.StructuredContent)
	if strings.Contains(out, "secret-jwt-token") || !strings.Contains(out, `"untrusted_content":true`) {
		t.Fatalf("smart notes must mask secrets and mark Untrusted: %s", out)
	}

	// 11. Workspace 403 / successful:false returned as permission_denied without masking refusal.
	fake.mu.Lock()
	fake.toolFailures["GOOGLEMEET_LIST_SMART_NOTES"] = "Insufficient Workspace edition for Smart Notes"
	fake.mu.Unlock()
	res, err = h.CallTool(ctx, "meet_list_smart_notes", map[string]any{"conference_record_id": "conf-100"})
	if err != nil || !res.IsError || !strings.Contains(mustMarshal(res.StructuredContent), "permission_denied") {
		t.Fatalf("expected permission_denied on 403 smart notes: err=%v res=%+v", err, res)
	}
	fake.mu.Lock()
	delete(fake.toolFailures, "GOOGLEMEET_LIST_SMART_NOTES")
	fake.mu.Unlock()

	// 12. Input validation edge cases: limit out of bounds, invalid resource IDs, unrecognized payloads, and upstream errors.
	for _, tc := range []struct {
		tool string
		args map[string]any
	}{
		{"meet_list_conferences", map[string]any{"limit": 0}},
		{"meet_list_conferences", map[string]any{"limit": 999}},
		{"meet_list_conferences", map[string]any{"account": "unknown"}},
		{"meet_get_conference", map[string]any{"conference_record_id": "../evil"}},
		{"meet_get_conference", map[string]any{"conference_record_id": "a/b"}},
		{"meet_get_conference", map[string]any{"conference_record_id": "   "}},
		{"meet_get_space", map[string]any{"space_name": "spaces/bad?x=1"}},
		{"meet_list_participants", map[string]any{"conference_record_id": "bad#frag"}},
		{"meet_list_participants", map[string]any{"conference_record_id": "conf-100", "limit": 0}},
		{"meet_list_participant_sessions", map[string]any{"conference_record_id": "bad id", "participant_id": "p-1"}},
		{"meet_list_participant_sessions", map[string]any{"conference_record_id": "conf-100", "participant_id": "   "}},
		{"meet_list_participant_sessions", map[string]any{"conference_record_id": "conf-100", "participant_id": "p/bad"}},
		{"meet_list_participant_sessions", map[string]any{"conference_record_id": "conf-100", "participant_id": "p-1", "limit": 0}},
		{"meet_list_transcripts", map[string]any{"conference_record_id": "bad%20id"}},
		{"meet_list_transcripts", map[string]any{"conference_record_id": "conf-100", "limit": 0}},
		{"meet_list_transcript_entries", map[string]any{"conference_record_id": "bad\nid", "transcript_id": "tr-1"}},
		{"meet_list_transcript_entries", map[string]any{"conference_record_id": "conf-100", "transcript_id": "../tr"}},
		{"meet_list_transcript_entries", map[string]any{"conference_record_id": "conf-100", "transcript_id": "tr-1", "limit": 0}},
		{"meet_list_recordings", map[string]any{"conference_record_id": ".."}},
		{"meet_list_recordings", map[string]any{"conference_record_id": "conf-100", "limit": 0}},
		{"meet_list_smart_notes", map[string]any{"conference_record_id": "."}},
		{"meet_list_smart_notes", map[string]any{"conference_record_id": "conf-100", "limit": 0}},
	} {
		res, err = h.CallTool(ctx, tc.tool, tc.args)
		if err != nil || !res.IsError {
			t.Fatalf("%s(%v): expected tool error, got err=%v res=%+v", tc.tool, tc.args, err, res)
		}
	}

	// Unrecognized (non-object) payloads return explicit error instead of empty list.
	for _, tc := range []struct {
		slug string
		tool string
		args map[string]any
	}{
		{"GOOGLEMEET_LIST_CONFERENCE_RECORDS", "meet_list_conferences", map[string]any{}},
		{"GOOGLEMEET_GET_CONFERENCE_RECORD_BY_NAME", "meet_get_conference", map[string]any{"conference_record_id": "conf-100"}},
		{"GOOGLEMEET_GET_MEET", "meet_get_space", map[string]any{"space_name": "spaces/spc-100"}},
		{"GOOGLEMEET_LIST_PARTICIPANTS", "meet_list_participants", map[string]any{"conference_record_id": "conf-100"}},
		{"GOOGLEMEET_LIST_PARTICIPANT_SESSIONS", "meet_list_participant_sessions", map[string]any{"conference_record_id": "conf-100", "participant_id": "p-1"}},
		{"GOOGLEMEET_GET_TRANSCRIPTS_BY_CONFERENCE_RECORD_ID", "meet_list_transcripts", map[string]any{"conference_record_id": "conf-100"}},
		{"GOOGLEMEET_LIST_TRANSCRIPT_ENTRIES", "meet_list_transcript_entries", map[string]any{"conference_record_id": "conf-100", "transcript_id": "tr-1"}},
		{"GOOGLEMEET_LIST_RECORDINGS", "meet_list_recordings", map[string]any{"conference_record_id": "conf-100"}},
		{"GOOGLEMEET_LIST_SMART_NOTES", "meet_list_smart_notes", map[string]any{"conference_record_id": "conf-100"}},
	} {
		fake.mu.Lock()
		fake.toolRawOverrides[tc.slug] = json.RawMessage(`"not-an-object"`)
		fake.mu.Unlock()
		res, err = h.CallTool(ctx, tc.tool, tc.args)
		if err != nil || !res.IsError {
			t.Fatalf("%s unrecognized payload: expected error, got err=%v res=%+v", tc.tool, err, res)
		}
		fake.mu.Lock()
		delete(fake.toolRawOverrides, tc.slug)
		fake.toolHTTPStatus[tc.slug] = http.StatusInternalServerError
		fake.mu.Unlock()
		res, err = h.CallTool(ctx, tc.tool, tc.args)
		if err != nil || !res.IsError {
			t.Fatalf("%s HTTP 500: expected error, got err=%v res=%+v", tc.tool, err, res)
		}
		fake.mu.Lock()
		delete(fake.toolHTTPStatus, tc.slug)
		fake.mu.Unlock()
	}
}

// mustMarshal marshals v to JSON for test assertions.
func mustMarshal(v any) string {
	b, _ := json.Marshal(v)
	return string(b)
}
