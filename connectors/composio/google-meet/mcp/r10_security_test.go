package meetmcp_test

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/promovaweb/go-sdk/connectors/composio"
	sdkmcp "github.com/promovaweb/go-sdk/runtime/mcp"
	"github.com/promovaweb/go-sdk/runtime/mcp/mcptest"
	meetmcp "github.com/promovaweb/go-sdk/connectors/composio/google-meet/mcp"
)

// TestConferenceActiveParticipantsAndVerifiedWrites proves R10:
//   - end_active_conference lists only participants still in the room (without
//     latestEndTime), excluding those who already left even when the fake
//     server returns them;
//   - end_active_conference refuses spaces with no active conference on both
//     preview and execution;
//   - failed participant listing reports "unknown" (never "none"), and
//     truncated lists warn that more active participants exist;
//   - end_active_conference refuses with preview_changed when the active
//     conference changes between preview and confirmation;
//   - ended:true is returned only when the response (or empty-object re-read)
//     confirms termination; otherwise uncertain_outcome is returned;
//   - update_space refuses no-op updates matching current settings, renders
//     missing current settings as "unknown", warns when an active conference is
//     live, and returns uncertain_outcome when the response does not confirm
//     the requested values;
//   - create_space without access_type reports applied_access_type (or
//     "unknown") and warns prominently when Google Meet applies OPEN.
func TestConferenceActiveParticipantsAndVerifiedWrites(t *testing.T) {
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

	srv, err := meetmcp.NewServer(
		reg,
		[]sdkmcp.Option{
			sdkmcp.AllowWrite(),
			sdkmcp.AllowDelete(),
			sdkmcp.WithGroups(meetmcp.GroupSpacesWrite, meetmcp.GroupConferenceControl),
		},
		meetmcp.WithSpacesWrite(),
		meetmcp.WithConferenceControl(),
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

	// 1. end_active_conference preview excludes Alice (who already has latestEndTime)
	// and lists only the 2 participants still in the room.
	res, err := h.CallTool(ctx, "meet_end_active_conference", map[string]any{"space_name": "spaces/spc-100"})
	if err != nil || res.IsError {
		t.Fatalf("end_active_conference preview: err=%v res=%+v", err, res)
	}
	out := mustMarshal(res.StructuredContent)
	if strings.Contains(out, "Alice Silva") {
		t.Fatalf("preview must exclude participant who already left: %s", out)
	}
	if !strings.Contains(out, "Convidado Externo") || !strings.Contains(out, "2:") {
		t.Fatalf("preview must list only active participants still in room: %s", out)
	}

	// 2. Participant listing failure shows "unknown" (never "none").
	fake.mu.Lock()
	fake.toolHTTPStatus["GOOGLEMEET_LIST_PARTICIPANTS"] = 500
	fake.mu.Unlock()
	res, err = h.CallTool(ctx, "meet_end_active_conference", map[string]any{"space_name": "spaces/spc-100"})
	if err != nil || res.IsError {
		t.Fatalf("end_active_conference preview with participant error: err=%v res=%+v", err, res)
	}
	out = mustMarshal(res.StructuredContent)
	if !strings.Contains(out, "unknown") || strings.Contains(out, "none") {
		t.Fatalf("failed participant listing must say unknown and never none: %s", out)
	}
	fake.mu.Lock()
	delete(fake.toolHTTPStatus, "GOOGLEMEET_LIST_PARTICIPANTS")
	fake.mu.Unlock()

	// 3. Truncated participant list (only exited people on page 1 + nextPageToken) says more exist.
	fake.mu.Lock()
	fake.toolOverrides["GOOGLEMEET_LIST_PARTICIPANTS"] = map[string]any{
		"participants": []map[string]any{
			{
				"name":          "conferenceRecords/conf-100/participants/p-left",
				"latestEndTime": "2026-12-01T14:59:00Z",
				"signedinUser":  map[string]any{"displayName": "Saiu Antes"},
			},
		},
		"nextPageToken": "tok-more",
	}
	fake.mu.Unlock()
	res, err = h.CallTool(ctx, "meet_end_active_conference", map[string]any{"space_name": "spaces/spc-100"})
	if err != nil || res.IsError {
		t.Fatalf("end_active_conference preview truncated: err=%v res=%+v", err, res)
	}
	out = mustMarshal(res.StructuredContent)
	if strings.Contains(out, "Saiu Antes") || !strings.Contains(out, "more active participants exist") {
		t.Fatalf("truncated preview must warn about subsequent pages: %s", out)
	}
	// Empty page with no nextPageToken says none currently in the room.
	fake.mu.Lock()
	fake.toolOverrides["GOOGLEMEET_LIST_PARTICIPANTS"] = map[string]any{
		"participants": []map[string]any{
			{
				"name":          "conferenceRecords/conf-100/participants/p-left",
				"latestEndTime": "2026-12-01T14:59:00Z",
			},
		},
	}
	fake.mu.Unlock()
	res, err = h.CallTool(ctx, "meet_end_active_conference", map[string]any{"space_name": "spaces/spc-100"})
	if err != nil || res.IsError || !strings.Contains(mustMarshal(res.StructuredContent), "none currently in the room") {
		t.Fatalf("expected none currently in the room: err=%v res=%+v", err, res)
	}
	fake.mu.Lock()
	delete(fake.toolOverrides, "GOOGLEMEET_LIST_PARTICIPANTS")
	fake.mu.Unlock()

	// 4. Space with no active conference is refused on preview.
	fake.mu.Lock()
	fake.toolOverrides["GOOGLEMEET_GET_MEET"] = map[string]any{
		"name":        "spaces/spc-100",
		"meetingCode": "abc-defg-hij",
	}
	fake.mu.Unlock()
	res, err = h.CallTool(ctx, "meet_end_active_conference", map[string]any{"space_name": "spaces/spc-100"})
	if err != nil || !res.IsError || !strings.Contains(mustMarshal(res.StructuredContent), "not_found") {
		t.Fatalf("expected not_found when no active conference: err=%v res=%+v", err, res)
	}
	fake.mu.Lock()
	delete(fake.toolOverrides, "GOOGLEMEET_GET_MEET")
	fake.mu.Unlock()

	// 5. Active conference changing between preview and confirmation is rejected with preview_changed.
	mcptest.AssertRejectsChangedPreview(ctx, t, srv, mcptest.ChangedPreviewConfig{
		Tool:      "meet_end_active_conference",
		Arguments: map[string]any{"space_name": "spaces/spc-100"},
		Mutate: func() {
			fake.mu.Lock()
			fake.toolOverrides["GOOGLEMEET_GET_MEET"] = map[string]any{
				"name":             "spaces/spc-100",
				"meetingCode":      "abc-defg-hij",
				"activeConference": map[string]any{"conferenceRecord": "conferenceRecords/conf-999"},
			}
			fake.mu.Unlock()
		},
	})
	fake.mu.Lock()
	delete(fake.toolOverrides, "GOOGLEMEET_GET_MEET")
	fake.mu.Unlock()

	// 6. end_active_conference response verification:
	// (a) ended:false, ok:false, wrong space_name, non-object, unknown object, or {} still active -> uncertain_outcome.
	confirmCall := func(tool string, args map[string]any) *sdkmcp.ToolError {
		t.Helper()
		pRes, pErr := h.CallTool(ctx, tool, args)
		if pErr != nil || pRes.IsError {
			t.Fatalf("%s preview failed: err=%v res=%+v", tool, pErr, pRes)
		}
		sc, _ := pRes.StructuredContent.(map[string]any)
		tok, _ := sc["confirm_token"].(string)
		callArgs := map[string]any{"confirm_token": tok}
		for k, v := range args {
			callArgs[k] = v
		}
		cRes, cErr := h.CallTool(ctx, tool, callArgs)
		if cErr != nil {
			t.Fatalf("%s confirm failed: %v", tool, cErr)
		}
		if !cRes.IsError {
			return nil
		}
		b, _ := json.Marshal(cRes.StructuredContent)
		var te sdkmcp.ToolError
		_ = json.Unmarshal(b, &te)
		return &te
	}

	for _, badResp := range []any{
		map[string]any{"ended": false, "space_name": "spaces/spc-100"},
		map[string]any{"ok": false},
		map[string]any{"ended": true, "space_name": "spaces/spc-OTHER"},
		map[string]any{"unexpected": "payload"},
		map[string]any{}, // empty {} while GetSpace still shows active conference conf-100
	} {
		fake.mu.Lock()
		fake.toolOverrides["GOOGLEMEET_END_ACTIVE_CONFERENCE"] = badResp
		fake.mu.Unlock()
		te := confirmCall("meet_end_active_conference", map[string]any{"space_name": "spaces/spc-100"})
		if te == nil || te.Code != "uncertain_outcome" {
			t.Fatalf("expected uncertain_outcome for %v, got %+v", badResp, te)
		}
	}
	fake.mu.Lock()
	delete(fake.toolOverrides, "GOOGLEMEET_END_ACTIVE_CONFERENCE")
	fake.toolRawOverrides["GOOGLEMEET_END_ACTIVE_CONFERENCE"] = json.RawMessage(`"not-an-object"`)
	fake.mu.Unlock()
	if te := confirmCall("meet_end_active_conference", map[string]any{"space_name": "spaces/spc-100"}); te == nil || te.Code != "uncertain_outcome" {
		t.Fatalf("expected uncertain_outcome for non-object end response, got %+v", te)
	}
	fake.mu.Lock()
	delete(fake.toolRawOverrides, "GOOGLEMEET_END_ACTIVE_CONFERENCE")
	// (b) ok:true confirms termination.
	fake.toolOverrides["GOOGLEMEET_END_ACTIVE_CONFERENCE"] = map[string]any{"ok": true}
	fake.mu.Unlock()
	if te := confirmCall("meet_end_active_conference", map[string]any{"space_name": "spaces/spc-100"}); te != nil {
		t.Fatalf("expected ok:true to confirm termination, got %+v", te)
	}
	fake.mu.Lock()
	delete(fake.toolOverrides, "GOOGLEMEET_END_ACTIVE_CONFERENCE")
	fake.mu.Unlock()

	// 7. update_space: refuses no-op equal to current values; warns about active conference;
	// shows "unknown" when current fields are missing; rejects unapplied values in response.
	res, err = h.CallTool(ctx, "meet_update_space", map[string]any{
		"space_name":         "spaces/spc-100",
		"access_type":        "TRUSTED",
		"entry_point_access": "ALL",
		"moderation":         "ON",
	})
	if err != nil || !res.IsError || !strings.Contains(mustMarshal(res.StructuredContent), "invalid_arguments") {
		t.Fatalf("update_space with unchanged values must be refused: err=%v res=%+v", err, res)
	}

	// Active conference warning in update_space preview.
	res, err = h.CallTool(ctx, "meet_update_space", map[string]any{
		"space_name": "spaces/spc-100",
		"moderation": "OFF",
	})
	if err != nil || res.IsError || !strings.Contains(mustMarshal(res.StructuredContent), "active_conference_warning") {
		t.Fatalf("update_space preview must warn about active conference: err=%v res=%+v", err, res)
	}

	// Missing current config fields appear as "unknown" (never "(unset)").
	fake.mu.Lock()
	fake.toolOverrides["GOOGLEMEET_GET_MEET"] = map[string]any{
		"name":        "spaces/spc-100",
		"meetingCode": "abc-defg-hij",
	}
	fake.mu.Unlock()
	res, err = h.CallTool(ctx, "meet_update_space", map[string]any{
		"space_name":         "spaces/spc-100",
		"access_type":        "RESTRICTED",
		"entry_point_access": "CREATOR_APP_ONLY",
		"moderation":         "OFF",
	})
	if err != nil || res.IsError {
		t.Fatalf("update_space with missing current fields: err=%v res=%+v", err, res)
	}
	out = mustMarshal(res.StructuredContent)
	if !strings.Contains(out, `unknown -\u003e RESTRICTED`) || !strings.Contains(out, `unknown -\u003e CREATOR_APP_ONLY`) || !strings.Contains(out, `unknown -\u003e OFF`) {
		t.Fatalf("missing current fields must appear as unknown: %s", out)
	}
	fake.mu.Lock()
	delete(fake.toolOverrides, "GOOGLEMEET_GET_MEET")
	fake.mu.Unlock()

	// Response that fails to confirm requested access_type / entry_point_access / moderation -> uncertain_outcome.
	for _, tc := range []struct {
		args map[string]any
		resp map[string]any
	}{
		{
			args: map[string]any{"space_name": "spaces/spc-100", "access_type": "RESTRICTED"},
			resp: map[string]any{"name": "spaces/spc-100", "config": map[string]any{"accessType": "TRUSTED"}},
		},
		{
			args: map[string]any{"space_name": "spaces/spc-100", "entry_point_access": "CREATOR_APP_ONLY"},
			resp: map[string]any{"name": "spaces/spc-100", "config": map[string]any{"entryPointAccess": "ALL"}},
		},
		{
			args: map[string]any{"space_name": "spaces/spc-100", "moderation": "OFF"},
			resp: map[string]any{"name": "spaces/spc-100", "config": map[string]any{"moderation": "ON"}},
		},
	} {
		fake.mu.Lock()
		fake.toolOverrides["GOOGLEMEET_UPDATE_SPACE"] = tc.resp
		fake.mu.Unlock()
		if te := confirmCall("meet_update_space", tc.args); te == nil || te.Code != "uncertain_outcome" {
			t.Fatalf("expected uncertain_outcome when update_space response does not confirm %v, got %+v", tc.args, te)
		}
	}
	fake.mu.Lock()
	delete(fake.toolOverrides, "GOOGLEMEET_UPDATE_SPACE")
	fake.mu.Unlock()

	// 8. create_space without access_type reports applied_access_type and warns if Google applied OPEN.
	fake.mu.Lock()
	fake.toolOverrides["GOOGLEMEET_CREATE_MEET"] = map[string]any{
		"name":        "spaces/spc-open-default",
		"meetingUri":  "https://meet.google.com/opn-defg-hij",
		"meetingCode": "opn-defg-hij",
		"config":      map[string]any{"accessType": "OPEN"},
	}
	fake.mu.Unlock()
	pRes, err := h.CallTool(ctx, "meet_create_space", map[string]any{})
	if err != nil || pRes.IsError {
		t.Fatalf("create_space preview: err=%v res=%+v", err, pRes)
	}
	sc, _ := pRes.StructuredContent.(map[string]any)
	tok, _ := sc["confirm_token"].(string)
	cRes, err := h.CallTool(ctx, "meet_create_space", map[string]any{"confirm_token": tok})
	if err != nil || cRes.IsError {
		t.Fatalf("create_space confirm: err=%v res=%+v", err, cRes)
	}
	out = mustMarshal(cRes.StructuredContent)
	if !strings.Contains(out, `"applied_access_type":"OPEN"`) || !strings.Contains(out, "external_access_warning") {
		t.Fatalf("create_space without access_type must report applied_access_type and OPEN warning: %s", out)
	}
	fake.mu.Lock()
	delete(fake.toolOverrides, "GOOGLEMEET_CREATE_MEET")
	fake.mu.Unlock()
}
