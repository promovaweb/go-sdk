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
	"github.com/promovaweb/go-sdk/runtime/mcp/auth"
	"github.com/promovaweb/go-sdk/runtime/mcp/mcptest"
	zoom "github.com/promovaweb/go-sdk/connectors/composio/zoom"
)

// newConfiguredServer creates an *sdkmcp.Server and registry backed by fake
// with explicit sdkmcp options and zoommcp options.
func newConfiguredServer(t *testing.T, fake *fakeComposioZoom, mcpOpts []sdkmcp.Option, opts ...Option) (*sdkmcp.Server, *AccountRegistry) {
	t.Helper()
	reg := NewAccountRegistry(WithCustomHosts())
	err := reg.Register("local", Account{
		Alias:              "trabalho",
		Label:              "Zoom Equipe",
		APIKey:             composio.NewSecret("cmp_test_key_123456"),
		UserID:             "usr_alice",
		ConnectedAccountID: "ca_zoom_1",
		BaseURL:            fake.srv.URL,
		HTTPClient:         fake.srv.Client(),
	})
	if err != nil {
		t.Fatalf("Register failed: %v", err)
	}
	srv, err := NewServer(reg, mcpOpts, opts...)
	if err != nil {
		t.Fatalf("NewServer failed: %v", err)
	}
	return srv, reg
}

// callConfirmed executes a tool that requires confirmation using a two-step
// confirm_token flow and returns the preview text, the execution text, and
// whether execution errored.
func callConfirmed(t *testing.T, ctx context.Context, h *mcptest.Harness, name string, args map[string]any) (previewText string, execText string, execErr bool) {
	t.Helper()
	first, isErr := callToolText(t, ctx, h, name, args)
	if isErr {
		t.Fatalf("first call to %s failed unexpectedly: %s", name, first)
	}
	var pending struct {
		Status  string `json:"status"`
		Preview struct {
			Summary string `json:"summary"`
		} `json:"preview"`
		ConfirmToken string `json:"confirm_token"`
	}
	if err := json.Unmarshal([]byte(first), &pending); err != nil {
		t.Fatalf("unmarshal pending confirmation for %s: %v (raw=%s)", name, err, first)
	}
	if pending.Status != "confirmation_required" || pending.ConfirmToken == "" {
		t.Fatalf("expected confirmation_required with token for %s, got: %s", name, first)
	}
	confirmArgs := make(map[string]any, len(args)+1)
	for k, v := range args {
		confirmArgs[k] = v
	}
	confirmArgs["confirm_token"] = pending.ConfirmToken
	execText, execErr = callToolText(t, ctx, h, name, confirmArgs)
	return pending.Preview.Summary, execText, execErr
}

// TestWriteGroupConfirmationAndPreviews covers R5: zoom_update_meeting
// (before/after only for requested fields, preserving timezone, recurring
// scope, formatted weekday+timezone, refusing empty/unchanged updates) and
// zoom_add_meeting_registrant (meeting name/time, registrant details,
// sanitized join_url, and uncertain_outcome when registrant_id is missing).
func TestWriteGroupConfirmationAndPreviews(t *testing.T) {
	ctx := context.Background()
	fake := newFakeComposioZoom(t)

	// Default server must NOT expose write tools.
	defH, _ := newTestHarness(ctx, t, fake)
	defTools, err := defH.ListTools(ctx)
	if err != nil {
		t.Fatalf("ListTools failed: %v", err)
	}
	for _, tool := range defTools {
		if tool.Name == "zoom_update_meeting" || tool.Name == "zoom_add_meeting_registrant" {
			t.Fatalf("write tool %q must not be exposed in default profile", tool.Name)
		}
	}

	srv, _ := newConfiguredServer(t, fake, []sdkmcp.Option{
		sdkmcp.WithGroups(GroupDefault, GroupWrite),
		sdkmcp.WithPermissions(sdkmcp.Permissions{Read: true, Write: true}),
	})
	h, err := mcptest.NewHarness(ctx, srv)
	if err != nil {
		t.Fatalf("NewHarness failed: %v", err)
	}
	t.Cleanup(func() { _ = h.Close() })

	t.Run("update_meeting before/after and preserved timezone", func(t *testing.T) {
		preview, out, isErr := callConfirmed(t, ctx, h, "zoom_update_meeting", map[string]any{
			"meeting_id": "98765432101",
			"topic":      "Revisão de Arquitetura v2",
			"start_time": "2027-01-12T15:00:00Z",
			"duration":   90,
			"agenda":     "Nova pauta completa",
		})
		if isErr {
			t.Fatalf("update_meeting failed: %s", out)
		}
		for _, want := range []string{
			"Zoom Equipe",
			"Revisão de Arquitetura",
			"Revisão de Arquitetura v2",
			"Sun, 2027-01-10 11:00 (America/Sao_Paulo)",
			"Tue, 2027-01-12 12:00 (America/Sao_Paulo)",
			"60 min -> 90 min",
			"Timezone preserved: \"America/Sao_Paulo\"",
			"Nova pauta completa",
		} {
			if !strings.Contains(preview, want) {
				t.Errorf("preview missing %q:\n%s", want, preview)
			}
		}
		if !strings.Contains(out, `"updated":true`) || !strings.Contains(out, `"America/Sao_Paulo"`) {
			t.Errorf("unexpected update output: %s", out)
		}
		// Ensure preserved timezone was forwarded to Zoom.
		fake.mu.Lock()
		last := fake.calls[len(fake.calls)-1]
		fake.mu.Unlock()
		if last.Slug != "ZOOM_UPDATE_A_MEETING" {
			t.Fatalf("expected ZOOM_UPDATE_A_MEETING, got %s", last.Slug)
		}
		if tz, _ := last.Arguments["timezone"].(string); tz != "America/Sao_Paulo" {
			t.Errorf("expected preserved timezone America/Sao_Paulo, got %q", tz)
		}
	})

	t.Run("update_meeting recurring single occurrence vs entire series", func(t *testing.T) {
		fake.mu.Lock()
		fake.slugHandlers["ZOOM_GET_A_MEETING"] = func(args map[string]any) (int, map[string]any) {
			return http.StatusOK, map[string]any{
				"successful": true,
				"data": map[string]any{
					"id":         "98765432101",
					"topic":      "Daily Engenharia",
					"type":       8,
					"start_time": "2027-01-10T14:00:00Z",
					"timezone":   "America/Sao_Paulo",
				},
			}
		}
		fake.mu.Unlock()
		t.Cleanup(func() {
			fake.mu.Lock()
			delete(fake.slugHandlers, "ZOOM_GET_A_MEETING")
			fake.mu.Unlock()
		})

		// Without occurrence_id: entire recurring series.
		pSeries, _, isErr := callConfirmed(t, ctx, h, "zoom_update_meeting", map[string]any{
			"meeting_id": "98765432101",
			"timezone":   "UTC",
		})
		if isErr {
			t.Fatalf("expected series update success")
		}
		if !strings.Contains(pSeries, "entire recurring series (all occurrences)") {
			t.Errorf("expected entire recurring series notice, got:\n%s", pSeries)
		}

		// With occurrence_id: single occurrence.
		pOcc, _, isErr := callConfirmed(t, ctx, h, "zoom_update_meeting", map[string]any{
			"meeting_id":    "98765432101",
			"occurrence_id": "1799589600000",
			"duration":      30,
		})
		if isErr {
			t.Fatalf("expected occurrence update success")
		}
		if !strings.Contains(pOcc, "single occurrence (\"1799589600000\") of a recurring meeting") {
			t.Errorf("expected single occurrence notice, got:\n%s", pOcc)
		}
	})

	t.Run("update_meeting rejects missing fields and unchanged fields", func(t *testing.T) {
		txt, isErr := callToolText(t, ctx, h, "zoom_update_meeting", map[string]any{
			"meeting_id": "98765432101",
		})
		if !isErr || !strings.Contains(txt, "invalid_argument") {
			t.Errorf("expected invalid_argument for empty update, got isErr=%v txt=%s", isErr, txt)
		}

		txt, isErr = callToolText(t, ctx, h, "zoom_update_meeting", map[string]any{
			"meeting_id": "98765432101",
			"topic":      "Revisão de Arquitetura",
		})
		if !isErr || !strings.Contains(txt, "already match") {
			t.Errorf("expected unchanged fields rejection, got isErr=%v txt=%s", isErr, txt)
		}
	})

	t.Run("add_meeting_registrant preview, secret scrubbing, and uncertain_outcome", func(t *testing.T) {
		preview, out, isErr := callConfirmed(t, ctx, h, "zoom_add_meeting_registrant", map[string]any{
			"meeting_id":     "98765432101",
			"first_name":     "Diego",
			"last_name":      "Moura",
			"email":          "diego@example.com",
			"org":            "Promovaweb",
			"job_title":      "Engenheiro",
			"comments":       "Dúvidas sobre Go",
			"auto_approve":   true,
			"occurrence_ids": "1799589600000,1800194400000",
		})
		if isErr {
			t.Fatalf("add_meeting_registrant failed: %s", out)
		}
		for _, want := range []string{
			"Revisão de Arquitetura",
			"Sun, 2027-01-10 11:00 (America/Sao_Paulo)",
			"Diego Moura",
			"diego@example.com",
			"Promovaweb",
			"Engenheiro",
			"Auto-approve: true",
			"1799589600000,1800194400000",
			"Dúvidas sobre Go",
			"confirmation email",
		} {
			if !strings.Contains(preview, want) {
				t.Errorf("registrant preview missing %q:\n%s", want, preview)
			}
		}
		if strings.Contains(out, "SECRET_REG_PWD") || strings.Contains(out, "pwd=") {
			t.Errorf("registrant join_url leaked pwd=: %s", out)
		}
		if !strings.Contains(out, `"registrant_id":"reg_new_99"`) {
			t.Errorf("expected registrant_id in output: %s", out)
		}

		// Missing registrant_id -> uncertain_outcome.
		fake.mu.Lock()
		fake.slugHandlers["ZOOM_ADD_A_MEETING_REGISTRANT"] = func(args map[string]any) (int, map[string]any) {
			return http.StatusOK, map[string]any{"successful": true, "data": map[string]any{"topic": "ok"}}
		}
		fake.mu.Unlock()
		_, outMissing, isErrMissing := callConfirmed(t, ctx, h, "zoom_add_meeting_registrant", map[string]any{
			"meeting_id": "98765432101",
			"first_name": "Ana",
			"last_name":  "Lima",
			"email":      "ana@example.com",
		})
		if !isErrMissing || !strings.Contains(outMissing, "uncertain_outcome") {
			t.Errorf("expected uncertain_outcome when registrant_id missing, got isErr=%v out=%s", isErrMissing, outMissing)
		}

		// Mismatched meeting_id in response -> uncertain_outcome.
		fake.mu.Lock()
		fake.slugHandlers["ZOOM_ADD_A_MEETING_REGISTRANT"] = func(args map[string]any) (int, map[string]any) {
			return http.StatusOK, map[string]any{
				"successful": true,
				"data":       map[string]any{"registrant_id": "reg_2", "meeting_id": 11111111111},
			}
		}
		fake.mu.Unlock()
		_, outMismatch, isErrMismatch := callConfirmed(t, ctx, h, "zoom_add_meeting_registrant", map[string]any{
			"meeting_id": "98765432101",
			"first_name": "Ana",
			"last_name":  "Lima",
			"email":      "ana@example.com",
		})
		if !isErrMismatch || !strings.Contains(outMismatch, "uncertain_outcome") {
			t.Errorf("expected uncertain_outcome on mismatched meeting_id, got isErr=%v out=%s", isErrMismatch, outMismatch)
		}

		// Unreadable response -> uncertain_outcome.
		fake.mu.Lock()
		fake.slugHandlers["ZOOM_ADD_A_MEETING_REGISTRANT"] = func(args map[string]any) (int, map[string]any) {
			return http.StatusOK, map[string]any{"successful": true, "data": nil}
		}
		fake.mu.Unlock()
		_, outNil, isErrNil := callConfirmed(t, ctx, h, "zoom_add_meeting_registrant", map[string]any{
			"meeting_id": "98765432101",
			"first_name": "Ana",
			"last_name":  "Lima",
			"email":      "ana@example.com",
		})
		if !isErrNil || !strings.Contains(outNil, "uncertain_outcome") {
			t.Errorf("expected uncertain_outcome on nil data for registrant, got isErr=%v out=%s", isErrNil, outNil)
		}

		fake.mu.Lock()
		delete(fake.slugHandlers, "ZOOM_ADD_A_MEETING_REGISTRANT")
		fake.mu.Unlock()
	})

	t.Run("write group changed preview and elicitation full preview", func(t *testing.T) {
		mcptest.AssertRejectsChangedPreview(ctx, t, srv, mcptest.ChangedPreviewConfig{
			Tool: "zoom_update_meeting",
			Arguments: map[string]any{
				"meeting_id": "98765432101",
				"topic":      "Topic A",
			},
			Mutate: func() {
				fake.mu.Lock()
				fake.slugHandlers["ZOOM_GET_A_MEETING"] = func(args map[string]any) (int, map[string]any) {
					return http.StatusOK, map[string]any{
						"successful": true,
						"data": map[string]any{
							"id":         "98765432101",
							"topic":      "Tópico Alterado Por Outro Usuário",
							"start_time": "2027-01-10T14:00:00Z",
							"timezone":   "America/Sao_Paulo",
						},
					}
				}
				fake.mu.Unlock()
			},
		})
		fake.mu.Lock()
		delete(fake.slugHandlers, "ZOOM_GET_A_MEETING")
		fake.mu.Unlock()

		mcptest.AssertElicitationShowsFullPreview(ctx, t, srv, mcptest.FullElicitationConfig{
			Tool: "zoom_update_meeting",
			Arguments: map[string]any{
				"meeting_id": "98765432101",
				"topic":      "Elicitation Topic",
			},
			ExpectedSubstrings: []string{"Revisão de Arquitetura", "Elicitation Topic"},
		})
		mcptest.AssertElicitationShowsFullPreview(ctx, t, srv, mcptest.FullElicitationConfig{
			Tool: "zoom_add_meeting_registrant",
			Arguments: map[string]any{
				"meeting_id": "98765432101",
				"first_name": "Eva",
				"last_name":  "Nunes",
				"email":      "eva@example.com",
			},
			ExpectedSubstrings: []string{"Revisão de Arquitetura", "Eva Nunes", "eva@example.com"},
		})
	})
}

// TestIsolatedGroupsMeetingsCancelAndDeleteRecordings covers R6, R7, and R8:
// isolated groups off by default, full previews, password omission notice,
// email notification flags in cancel_meeting, trash vs permanent delete in
// delete_meeting_recordings, empty data under successful:true, uncertain_outcome
// on 5xx/missing successful/failure flags, AssertRejectsChangedPreview, and
// AssertElicitationShowsFullPreview.
func TestIsolatedGroupsMeetingsCancelAndDeleteRecordings(t *testing.T) {
	ctx := context.Background()
	fake := newFakeComposioZoom(t)

	// Without WithCreateMeeting/WithCancelMeeting/WithDeleteRecordings, isolated
	// groups are not registered at all: requesting them fails closed at NewServer,
	// and granting all permissions on the default server still exposes only default tools.
	regDisabled := NewAccountRegistry(WithCustomHosts())
	if err := regDisabled.Register("local", Account{
		Alias:              "trabalho",
		Label:              "Zoom Equipe",
		APIKey:             composio.NewSecret("cmp_test_key_123456"),
		UserID:             "usr_alice",
		ConnectedAccountID: "ca_zoom_1",
		BaseURL:            fake.srv.URL,
		HTTPClient:         fake.srv.Client(),
	}); err != nil {
		t.Fatalf("Register disabled failed: %v", err)
	}
	for _, g := range []string{GroupMeetings, GroupCancel, GroupDeleteRecordings} {
		if _, err := NewServer(regDisabled, []sdkmcp.Option{
			sdkmcp.WithGroups(g),
			sdkmcp.WithPermissions(sdkmcp.Permissions{Read: true, Write: true, Delete: true}),
		}); err == nil {
			t.Fatalf("expected NewServer to reject isolated group %q without opt-in option", g)
		}
	}
	srvDisabled, err := NewServer(regDisabled, []sdkmcp.Option{
		sdkmcp.WithPermissions(sdkmcp.Permissions{Read: true, Write: true, Delete: true}),
	})
	if err != nil {
		t.Fatalf("NewServer default with all permissions failed: %v", err)
	}
	hDisabled, err := mcptest.NewHarness(ctx, srvDisabled)
	if err != nil {
		t.Fatalf("NewHarness disabled failed: %v", err)
	}
	t.Cleanup(func() { _ = hDisabled.Close() })
	toolsDisabled, err := hDisabled.ListTools(ctx)
	if err != nil {
		t.Fatalf("ListTools disabled failed: %v", err)
	}
	for _, tool := range toolsDisabled {
		switch tool.Name {
		case "zoom_create_meeting", "zoom_cancel_meeting", "zoom_delete_meeting_recordings":
			t.Fatalf("isolated tool %q must not be registered without opt-in option", tool.Name)
		}
	}

	// Enable all three isolated groups explicitly.
	srv, _ := newConfiguredServer(t, fake, []sdkmcp.Option{
		sdkmcp.WithGroups(GroupDefault, GroupWrite, GroupMeetings, GroupCancel, GroupDeleteRecordings),
		sdkmcp.WithPermissions(sdkmcp.Permissions{Read: true, Write: true, Delete: true}),
	}, WithCreateMeeting(), WithCancelMeeting(), WithDeleteRecordings())
	h, err := mcptest.NewHarness(ctx, srv)
	if err != nil {
		t.Fatalf("NewHarness enabled failed: %v", err)
	}
	t.Cleanup(func() { _ = h.Close() })

	t.Run("create_meeting hides passcode and explains where to find it", func(t *testing.T) {
		preview, out, isErr := callConfirmed(t, ctx, h, "zoom_create_meeting", map[string]any{
			"topic":      "Alinhamento Trimestral",
			"start_time": "2027-01-15T14:00:00Z",
			"duration":   45,
			"timezone":   "America/Sao_Paulo",
			"agenda":     "Metas do trimestre",
			"type":       2,
		})
		if isErr {
			t.Fatalf("create_meeting failed: %s", out)
		}
		for _, want := range []string{
			"Alinhamento Trimestral",
			"Fri, 2027-01-15 11:00 (America/Sao_Paulo)",
			"45 min",
			"Metas do trimestre",
			"passcode and host start_url will not be shown",
		} {
			if !strings.Contains(preview, want) {
				t.Errorf("create_meeting preview missing %q:\n%s", want, preview)
			}
		}
		for _, forbidden := range []string{"CREATE_SECRET_PWD", "CREATE_ZAK", "HOST_CREATE_ZAK", "CREATE_PASS_999", "CREATE_ENC_999", "/s/55544433322"} {
			if strings.Contains(out, forbidden) {
				t.Errorf("create_meeting output leaked %q: %s", forbidden, out)
			}
		}
		if !strings.Contains(out, `"meeting_id":"55544433322"`) || !strings.Contains(out, "Zoom web portal") {
			t.Errorf("create_meeting output missing meeting_id or password_notice: %s", out)
		}

		// Missing ID on create -> uncertain_outcome.
		fake.mu.Lock()
		fake.slugHandlers["ZOOM_CREATE_A_MEETING"] = func(args map[string]any) (int, map[string]any) {
			return http.StatusOK, map[string]any{"successful": true, "data": map[string]any{"topic": "Sem ID"}}
		}
		fake.mu.Unlock()
		_, outNoID, isErrNoID := callConfirmed(t, ctx, h, "zoom_create_meeting", map[string]any{
			"topic": "Sem ID",
		})
		if !isErrNoID || !strings.Contains(outNoID, "uncertain_outcome") {
			t.Errorf("expected uncertain_outcome when create_meeting omits id, got isErr=%v out=%s", isErrNoID, outNoID)
		}

		// Unreadable create response -> uncertain_outcome.
		fake.mu.Lock()
		fake.slugHandlers["ZOOM_CREATE_A_MEETING"] = func(args map[string]any) (int, map[string]any) {
			return http.StatusOK, map[string]any{"successful": true, "data": ""}
		}
		fake.mu.Unlock()
		_, outEmpty, isErrEmpty := callConfirmed(t, ctx, h, "zoom_create_meeting", map[string]any{
			"topic": "Empty Data",
		})
		if !isErrEmpty || !strings.Contains(outEmpty, "uncertain_outcome") {
			t.Errorf("expected uncertain_outcome on empty create data, got isErr=%v out=%s", isErrEmpty, outEmpty)
		}

		fake.mu.Lock()
		delete(fake.slugHandlers, "ZOOM_CREATE_A_MEETING")
		fake.mu.Unlock()
	})

	t.Run("cancel_meeting email notices, registrants summary, and empty data success", func(t *testing.T) {
		// With both reminders true.
		preview, out, isErr := callConfirmed(t, ctx, h, "zoom_cancel_meeting", map[string]any{
			"meeting_id":              "98765432101",
			"cancel_meeting_reminder": true,
			"schedule_for_reminder":   true,
		})
		if isErr {
			t.Fatalf("cancel_meeting failed: %s", out)
		}
		for _, want := range []string{
			"Revisão de Arquitetura",
			"Sun, 2027-01-10 11:00 (America/Sao_Paulo)",
			"Carla Dias <carla@example.com>",
			"Registrant email notification: YES",
			"Host email notification: YES",
		} {
			if !strings.Contains(preview, want) {
				t.Errorf("cancel preview missing %q:\n%s", want, preview)
			}
		}
		if !strings.Contains(out, `"canceled":true`) {
			t.Errorf("expected canceled:true on null data under successful:true, got: %s", out)
		}

		// When registrants fail to load and reminders are false/omitted.
		fake.mu.Lock()
		fake.slugHandlers["ZOOM_LIST_MEETING_REGISTRANTS"] = func(args map[string]any) (int, map[string]any) {
			return http.StatusNotFound, map[string]any{"successful": false, "error": "registration not enabled"}
		}
		fake.slugHandlers["ZOOM_DELETE_A_MEETING"] = func(args map[string]any) (int, map[string]any) {
			return http.StatusOK, map[string]any{"successful": true, "data": ""}
		}
		fake.mu.Unlock()
		previewNoRem, outEmptyStr, isErrEmptyStr := callConfirmed(t, ctx, h, "zoom_cancel_meeting", map[string]any{
			"meeting_id": "98765432101",
		})
		if isErrEmptyStr {
			t.Fatalf("cancel_meeting with empty string data should succeed: %s", outEmptyStr)
		}
		for _, want := range []string{
			"Affected registrants: unknown",
			"Registrant email notification: NO",
			"Host email notification: NO",
		} {
			if !strings.Contains(previewNoRem, want) {
				t.Errorf("cancel preview missing %q:\n%s", want, previewNoRem)
			}
		}

		// Missing successful field in Composio envelope -> uncertain_outcome.
		fake.mu.Lock()
		fake.slugHandlers["ZOOM_DELETE_A_MEETING"] = func(args map[string]any) (int, map[string]any) {
			return http.StatusOK, map[string]any{"data": map[string]any{}}
		}
		fake.mu.Unlock()
		_, outNoSucc, isErrNoSucc := callConfirmed(t, ctx, h, "zoom_cancel_meeting", map[string]any{
			"meeting_id": "98765432101",
		})
		if !isErrNoSucc || !strings.Contains(outNoSucc, "uncertain_outcome") {
			t.Errorf("expected uncertain_outcome when successful field missing, got isErr=%v out=%s", isErrNoSucc, outNoSucc)
		}

		// HTTP 500 -> uncertain_outcome without automatic retry.
		fake.mu.Lock()
		callsBefore := len(fake.calls)
		fake.slugHandlers["ZOOM_DELETE_A_MEETING"] = func(args map[string]any) (int, map[string]any) {
			return http.StatusInternalServerError, map[string]any{"error": map[string]any{"message": "boom"}}
		}
		fake.mu.Unlock()
		_, out500, isErr500 := callConfirmed(t, ctx, h, "zoom_cancel_meeting", map[string]any{
			"meeting_id": "98765432101",
		})
		if !isErr500 || !strings.Contains(out500, "uncertain_outcome") {
			t.Errorf("expected uncertain_outcome on 500, got isErr=%v out=%s", isErr500, out500)
		}
		fake.mu.Lock()
		delCount := 0
		for _, c := range fake.calls[callsBefore:] {
			if c.Slug == "ZOOM_DELETE_A_MEETING" {
				delCount++
			}
		}
		delete(fake.slugHandlers, "ZOOM_LIST_MEETING_REGISTRANTS")
		delete(fake.slugHandlers, "ZOOM_DELETE_A_MEETING")
		fake.mu.Unlock()
		if delCount != 1 {
			t.Errorf("expected exactly 1 ZOOM_DELETE_A_MEETING attempt (no retry), got %d", delCount)
		}
	})

	t.Run("delete_meeting_recordings trash default vs permanent delete", func(t *testing.T) {
		// Default action = trash (30-day recovery).
		pTrash, outTrash, isErrTrash := callConfirmed(t, ctx, h, "zoom_delete_meeting_recordings", map[string]any{
			"meeting_id": "98765432101",
		})
		if isErrTrash {
			t.Fatalf("delete_meeting_recordings trash failed: %s", outTrash)
		}
		for _, want := range []string{
			"Gravação Sprint",
			"Sat, 2027-01-02 12:00 (America/Sao_Paulo)",
			"Move to Zoom trash",
			"30 days",
			"1 file(s)",
			"audio_transcript",
			"2.0 KB",
		} {
			if !strings.Contains(pTrash, want) {
				t.Errorf("trash preview missing %q:\n%s", want, pTrash)
			}
		}
		if !strings.Contains(outTrash, `"action":"trash"`) || !strings.Contains(outTrash, `"deleted":true`) {
			t.Errorf("unexpected trash output: %s", outTrash)
		}

		// Permanent delete action = delete.
		pPerm, outPerm, isErrPerm := callConfirmed(t, ctx, h, "zoom_delete_meeting_recordings", map[string]any{
			"meeting_id": "98765432101",
			"action":     "delete",
		})
		if isErrPerm {
			t.Fatalf("delete_meeting_recordings permanent failed: %s", outPerm)
		}
		if !strings.Contains(pPerm, "PERMANENT DELETE") || !strings.Contains(pPerm, "irreversible") {
			t.Errorf("permanent delete preview missing warning:\n%s", pPerm)
		}
		if !strings.Contains(outPerm, `"action":"delete"`) {
			t.Errorf("unexpected permanent delete output: %s", outPerm)
		}
	})

	t.Run("isolated groups changed preview and elicitation full preview", func(t *testing.T) {
		mcptest.AssertElicitationShowsFullPreview(ctx, t, srv, mcptest.FullElicitationConfig{
			Tool:               "zoom_create_meeting",
			Arguments:          map[string]any{"topic": "Elicitation Create"},
			ExpectedSubstrings: []string{"Elicitation Create", "passcode and host start_url"},
		})

		mcptest.AssertRejectsChangedPreview(ctx, t, srv, mcptest.ChangedPreviewConfig{
			Tool:      "zoom_cancel_meeting",
			Arguments: map[string]any{"meeting_id": "98765432101", "cancel_meeting_reminder": false},
			Mutate: func() {
				fake.mu.Lock()
				fake.slugHandlers["ZOOM_GET_A_MEETING"] = func(args map[string]any) (int, map[string]any) {
					return http.StatusOK, map[string]any{
						"successful": true,
						"data": map[string]any{
							"id":         "98765432101",
							"topic":      "Reunião Renomeada Antes da Confirmação",
							"start_time": "2027-01-10T14:00:00Z",
							"timezone":   "America/Sao_Paulo",
						},
					}
				}
				fake.mu.Unlock()
			},
		})
		fake.mu.Lock()
		delete(fake.slugHandlers, "ZOOM_GET_A_MEETING")
		fake.mu.Unlock()

		mcptest.AssertElicitationShowsFullPreview(ctx, t, srv, mcptest.FullElicitationConfig{
			Tool:               "zoom_cancel_meeting",
			Arguments:          map[string]any{"meeting_id": "98765432101", "cancel_meeting_reminder": true},
			ExpectedSubstrings: []string{"Revisão de Arquitetura", "Registrant email notification: YES"},
		})

		mcptest.AssertRejectsChangedPreview(ctx, t, srv, mcptest.ChangedPreviewConfig{
			Tool:      "zoom_delete_meeting_recordings",
			Arguments: map[string]any{"meeting_id": "98765432101", "action": "trash"},
			Mutate: func() {
				fake.mu.Lock()
				fake.slugHandlers["ZOOM_GET_MEETING_RECORDINGS"] = func(args map[string]any) (int, map[string]any) {
					return http.StatusOK, map[string]any{
						"successful": true,
						"data": map[string]any{
							"id":         98765432101,
							"topic":      "Gravação Sprint Alterada",
							"start_time": "2027-01-02T15:00:00Z",
							"timezone":   "America/Sao_Paulo",
							"total_size": 4096,
							"recording_files": []any{
								map[string]any{"recording_type": "MP4", "file_type": "MP4", "file_extension": "MP4", "file_size": 4096},
							},
						},
					}
				}
				fake.mu.Unlock()
			},
		})
		fake.mu.Lock()
		delete(fake.slugHandlers, "ZOOM_GET_MEETING_RECORDINGS")
		fake.mu.Unlock()

		mcptest.AssertElicitationShowsFullPreview(ctx, t, srv, mcptest.FullElicitationConfig{
			Tool:               "zoom_delete_meeting_recordings",
			Arguments:          map[string]any{"meeting_id": "98765432101", "action": "delete"},
			ExpectedSubstrings: []string{"Gravação Sprint", "PERMANENT DELETE", "audio_transcript"},
		})
	})
}

// TestAllWriteAndDeletePreviewsCoverInputSchema verifies R10: every tool with
// RequireConfirmation covers all of its InputSchema fields in its Preview.
func TestAllWriteAndDeletePreviewsCoverInputSchema(t *testing.T) {
	ctx := context.Background()
	fake := newFakeComposioZoom(t)
	_, reg := newConfiguredServer(t, fake, nil)
	mod := Module(reg, WithCreateMeeting(), WithCancelMeeting(), WithDeleteRecordings())

	mcptest.AssertPreviewCoversInputSchema(ctx, t, mod, mcptest.PreviewCoverageConfig{
		Variants: map[string][]mcptest.PreviewVariant{
			"update_meeting": {
				{
					Name: "all_fields",
					Arguments: map[string]any{
						"meeting_id":    "98765432101",
						"topic":         "Novo Tópico Único",
						"start_time":    "2027-01-12T15:00:00Z",
						"duration":      45,
						"timezone":      "Europe/Lisbon",
						"agenda":        "Agenda atualizada exclusiva",
						"occurrence_id": "1799589600000",
					},
					AlternateArguments: map[string]any{
						"meeting_id":    "98765432102",
						"topic":         "Outro Tópico",
						"start_time":    "2027-01-14T16:00:00Z",
						"duration":      75,
						"timezone":      "UTC",
						"agenda":        "Outra agenda",
						"occurrence_id": "1800194400000",
					},
					Expect: map[string]string{
						"meeting_id":    "98765432101",
						"topic":         "Novo Tópico Único",
						"start_time":    "Tue, 2027-01-12 15:00",
						"duration":      "45 min",
						"timezone":      "Europe/Lisbon",
						"agenda":        "Agenda atualizada exclusiva",
						"occurrence_id": "1799589600000",
					},
				},
			},
			"add_meeting_registrant": {
				{
					Name: "all_fields",
					Arguments: map[string]any{
						"meeting_id":     "98765432101",
						"first_name":     "Lucas",
						"last_name":      "Alves",
						"email":          "lucas@example.com",
						"org":            "Promovaweb",
						"job_title":      "Engenheiro Go",
						"comments":       "Comentário de teste único",
						"auto_approve":   true,
						"occurrence_ids": "1799589600000",
					},
					AlternateArguments: map[string]any{
						"meeting_id":     "98765432102",
						"first_name":     "Marina",
						"last_name":      "Souza",
						"email":          "marina@example.com",
						"org":            "OutraOrg",
						"job_title":      "Designer",
						"comments":       "Outro comentário",
						"auto_approve":   false,
						"occurrence_ids": "1800194400000",
					},
					Expect: map[string]string{
						"meeting_id":     "98765432101",
						"first_name":     "Lucas",
						"last_name":      "Alves",
						"email":          "lucas@example.com",
						"org":            "Promovaweb",
						"job_title":      "Engenheiro Go",
						"comments":       "Comentário de teste único",
						"auto_approve":   "Auto-approve: true",
						"occurrence_ids": "1799589600000",
					},
				},
			},
			"create_meeting": {
				{
					Name: "all_fields",
					Arguments: map[string]any{
						"topic":      "Kickoff Projeto Exclusivo",
						"start_time": "2027-01-20T14:00:00Z",
						"duration":   55,
						"timezone":   "America/Sao_Paulo",
						"agenda":     "Alinhamento inicial único",
						"type":       3,
					},
					AlternateArguments: map[string]any{
						"topic":      "Outro Kickoff",
						"start_time": "2027-01-21T18:00:00Z",
						"duration":   30,
						"timezone":   "UTC",
						"agenda":     "Outro alinhamento",
						"type":       2,
					},
					Expect: map[string]string{
						"topic":      "Kickoff Projeto Exclusivo",
						"start_time": "Wed, 2027-01-20 11:00",
						"duration":   "55 min",
						"timezone":   "America/Sao_Paulo",
						"agenda":     "Alinhamento inicial único",
						"type":       "recurring without fixed time (3)",
					},
				},
			},
			"cancel_meeting": {
				{
					Name: "all_fields",
					Arguments: map[string]any{
						"meeting_id":              "98765432101",
						"occurrence_id":           "1799589600000",
						"cancel_meeting_reminder": true,
						"schedule_for_reminder":   true,
					},
					AlternateArguments: map[string]any{
						"meeting_id":              "98765432102",
						"occurrence_id":           "1800194400000",
						"cancel_meeting_reminder": false,
						"schedule_for_reminder":   false,
					},
					Expect: map[string]string{
						"meeting_id":              "98765432101",
						"occurrence_id":           "1799589600000",
						"cancel_meeting_reminder": "Registrant email notification: YES",
						"schedule_for_reminder":   "Host email notification: YES",
					},
				},
			},
			"delete_meeting_recordings": {
				{
					Name: "delete_permanent",
					Arguments: map[string]any{
						"meeting_id": "98765432101",
						"action":     "delete",
					},
					AlternateArguments: map[string]any{
						"meeting_id": "98765432102",
						"action":     "trash",
					},
					Expect: map[string]string{
						"meeting_id": "98765432101",
						"action":     "PERMANENT DELETE",
					},
				},
			},
		},
	})
}

// TestWriteHelpersAndValidationBranches covers edge branches of write/delete
// validators, verifyDeleteOrUpdateConfirmed, mapWriteError, and formatting.
func TestWriteHelpersAndValidationBranches(t *testing.T) {
	// verifyDeleteOrUpdateConfirmed edge cases.
	for _, tc := range []struct {
		name    string
		raw     string
		wantErr bool
	}{
		{name: "empty", raw: "", wantErr: false},
		{name: "null", raw: "null", wantErr: false},
		{name: "empty_string", raw: `""`, wantErr: false},
		{name: "whitespace_string", raw: `"   "`, wantErr: false},
		{name: "empty_object", raw: `{}`, wantErr: false},
		{name: "string_encoded_object", raw: `"{\"id\":\"98765432101\"}"`, wantErr: false},
		{name: "string_non_object", raw: `"plain text"`, wantErr: true},
		{name: "invalid_string_json", raw: `"unterminated`, wantErr: true},
		{name: "array", raw: `[]`, wantErr: true},
		{name: "deleted_false", raw: `{"deleted":false}`, wantErr: true},
		{name: "ok_false", raw: `{"ok":false}`, wantErr: true},
		{name: "error_non_empty", raw: `{"error":"denied"}`, wantErr: true},
		{name: "status_failed", raw: `{"status":"failed"}`, wantErr: true},
		{name: "mismatched_id", raw: `{"id":"11111"}`, wantErr: true},
		{name: "matching_id", raw: `{"id":"98765432101"}`, wantErr: false},
	} {
		t.Run("verify_"+tc.name, func(t *testing.T) {
			err := verifyDeleteOrUpdateConfirmed(json.RawMessage(tc.raw), "test_op", "98765432101", "hint")
			if (err != nil) != tc.wantErr {
				t.Fatalf("verifyDeleteOrUpdateConfirmed(%s) err=%v wantErr=%v", tc.raw, err, tc.wantErr)
			}
		})
	}

	// mapWriteError edge cases.
	if mapWriteError(nil, "hint") != nil {
		t.Error("expected nil for nil error")
	}
	te := sdkmcp.NewToolError("invalid_argument", "bad", "fix")
	if !errors.Is(mapWriteError(te, "hint"), te) {
		t.Error("expected ToolError passthrough")
	}
	for _, err := range []error{
		composio.ErrWriteResponseUnreadable,
		context.DeadlineExceeded,
		&zoom.ProviderError{Status: 503, Message: "down"},
		&composio.APIError{StatusCode: 502, Message: "bad gateway"},
		errors.New("connection reset"),
	} {
		mapped := mapWriteError(err, "verify")
		var mappedTE *sdkmcp.ToolError
		if !errors.As(mapped, &mappedTE) || mappedTE.Code != "uncertain_outcome" {
			t.Errorf("expected uncertain_outcome for %v, got %v", err, mapped)
		}
	}
	for _, err := range []error{
		&zoom.ProviderError{Status: 404, Message: "missing"},
		&composio.APIError{StatusCode: 401, Message: "unauth"},
		&composio.ToolExecutionError{Message: "rejected"},
	} {
		mapped := mapWriteError(err, "verify")
		var mappedTE *sdkmcp.ToolError
		if !errors.As(mapped, &mappedTE) || mappedTE.Code == "uncertain_outcome" {
			t.Errorf("expected non-uncertain ToolError for %v, got %v", err, mapped)
		}
	}

	// formatAccountDisplay with empty label.
	if got := formatAccountDisplay(resolvedAccount{Alias: "work"}); got != `"work"` {
		t.Errorf("expected quoted alias without parens, got %q", got)
	}

	// formatMeetingTimeWithWeekday branches.
	if got := formatMeetingTimeWithWeekday("", "UTC"); got != "(not set)" {
		t.Errorf("unexpected empty time: %q", got)
	}
	if got := formatMeetingTimeWithWeekday("2027-01-10T11:00:00", "America/Sao_Paulo"); !strings.Contains(got, "Sun, 2027-01-10 11:00 (America/Sao_Paulo)") {
		t.Errorf("unexpected local time with tz: %q", got)
	}
	if got := formatMeetingTimeWithWeekday("2027-01-10T11:00:00", ""); !strings.Contains(got, "Sun, 2027-01-10 11:00") {
		t.Errorf("unexpected local time without tz: %q", got)
	}
	if got := formatMeetingTimeWithWeekday("2027-01-10T11:00:00", "Invalid/Zone"); !strings.Contains(got, "Invalid/Zone") {
		t.Errorf("unexpected time with invalid tz: %q", got)
	}
	if got := formatMeetingTimeWithWeekday("not-a-date", "UTC"); !strings.Contains(got, "not-a-date") || !strings.Contains(got, "UTC") {
		t.Errorf("unexpected unparseable time with tz: %q", got)
	}
	if got := formatMeetingTimeWithWeekday("not-a-date", ""); !strings.Contains(got, "not-a-date") {
		t.Errorf("unexpected unparseable time without tz: %q", got)
	}

	// Validators.
	if _, err := validateStartTime("bad-date"); err == nil {
		t.Error("expected error for invalid start_time")
	}
	if got, err := validateStartTime("2027-01-10T11:00:00"); err != nil || got != "2027-01-10T11:00:00" {
		t.Errorf("expected local ISO start_time valid, got %q err=%v", got, err)
	}
	for _, badEmail := range []string{"", "a b@example.com", "Alice <a@example.com>", "user@localhost"} {
		if _, err := validateSingleEmail("email", badEmail); err == nil {
			t.Errorf("expected error for email %q", badEmail)
		}
	}
	for _, badOcc := range []string{"bad\nid", "a/b", "a..b"} {
		if _, err := validateOccurrenceID("occurrence_id", badOcc, false); err == nil {
			t.Errorf("expected error for occurrence_id %q", badOcc)
		}
	}
	if _, err := validateOccurrenceID("occurrence_id", "1,2", false); err == nil {
		t.Error("expected error for comma when allowComma=false")
	}

	// formatBytes branches.
	if formatBytes(500) != "500 B" || formatBytes(2048) != "2.0 KB" || formatBytes(2*1024*1024) != "2.00 MB" || formatBytes(2*1024*1024*1024) != "2.00 GB" {
		t.Error("unexpected formatBytes output")
	}

	// meetingTypeLabel branches.
	if meetingTypeLabel(1) != "instant (1)" || meetingTypeLabel(3) != "recurring without fixed time (3)" || meetingTypeLabel(8) != "recurring with fixed time (8)" || meetingTypeLabel(2) != "scheduled (2)" {
		t.Error("unexpected meetingTypeLabel output")
	}

	// describeMeetingScope non-recurring with occurrence_id.
	if got := describeMeetingScope(meetingPreviewInfo{IsRecurring: false}, "occ1"); !strings.Contains(got, "occ1") {
		t.Errorf("unexpected non-recurring scope with occ: %q", got)
	}
}

// TestWriteAndIsolatedErrorAndCoverageBranches covers validation failures,
// handler re-read errors, upstream write failures, and formatting edge cases
// across all five write and isolated tools.
func TestWriteAndIsolatedErrorAndCoverageBranches(t *testing.T) {
	ctx := context.Background()
	fake := newFakeComposioZoom(t)
	srv, _ := newConfiguredServer(t, fake, []sdkmcp.Option{
		sdkmcp.WithGroups(GroupDefault, GroupWrite, GroupMeetings, GroupCancel, GroupDeleteRecordings),
		sdkmcp.WithPermissions(sdkmcp.Permissions{Read: true, Write: true, Delete: true}),
	}, WithCreateMeeting(), WithCancelMeeting(), WithDeleteRecordings())
	h, err := mcptest.NewHarness(ctx, srv)
	if err != nil {
		t.Fatalf("NewHarness failed: %v", err)
	}
	t.Cleanup(func() { _ = h.Close() })

	// Invalid arguments across all 5 tools (cover parser error branches).
	invalidCalls := []struct {
		tool string
		args map[string]any
	}{
		{"zoom_update_meeting", map[string]any{}},
		{"zoom_update_meeting", map[string]any{"meeting_id": "abc", "topic": "x"}},
		{"zoom_update_meeting", map[string]any{"meeting_id": "98765432101", "topic": 123}},
		{"zoom_update_meeting", map[string]any{"meeting_id": "98765432101", "start_time": 123}},
		{"zoom_update_meeting", map[string]any{"meeting_id": "98765432101", "start_time": "bad"}},
		{"zoom_update_meeting", map[string]any{"meeting_id": "98765432101", "duration": "bad"}},
		{"zoom_update_meeting", map[string]any{"meeting_id": "98765432101", "duration": 0}},
		{"zoom_update_meeting", map[string]any{"meeting_id": "98765432101", "timezone": 123}},
		{"zoom_update_meeting", map[string]any{"meeting_id": "98765432101", "timezone": "Local"}},
		{"zoom_update_meeting", map[string]any{"meeting_id": "98765432101", "agenda": 123}},
		{"zoom_update_meeting", map[string]any{"meeting_id": "98765432101", "occurrence_id": 123, "topic": "x"}},
		{"zoom_update_meeting", map[string]any{"meeting_id": "98765432101", "occurrence_id": "a/b", "topic": "x"}},
		{"zoom_update_meeting", map[string]any{"account": "missing", "meeting_id": "98765432101", "topic": "x"}},

		{"zoom_add_meeting_registrant", map[string]any{}},
		{"zoom_add_meeting_registrant", map[string]any{"meeting_id": "abc", "first_name": "A", "last_name": "B", "email": "a@b.com"}},
		{"zoom_add_meeting_registrant", map[string]any{"meeting_id": "98765432101"}},
		{"zoom_add_meeting_registrant", map[string]any{"meeting_id": "98765432101", "first_name": "A"}},
		{"zoom_add_meeting_registrant", map[string]any{"meeting_id": "98765432101", "first_name": "A", "last_name": "B"}},
		{"zoom_add_meeting_registrant", map[string]any{"meeting_id": "98765432101", "first_name": "A", "last_name": "B", "email": "bad"}},
		{"zoom_add_meeting_registrant", map[string]any{"meeting_id": "98765432101", "first_name": "A", "last_name": "B", "email": "a@b.com", "org": 1}},
		{"zoom_add_meeting_registrant", map[string]any{"meeting_id": "98765432101", "first_name": "A", "last_name": "B", "email": "a@b.com", "job_title": 1}},
		{"zoom_add_meeting_registrant", map[string]any{"meeting_id": "98765432101", "first_name": "A", "last_name": "B", "email": "a@b.com", "comments": 1}},
		{"zoom_add_meeting_registrant", map[string]any{"meeting_id": "98765432101", "first_name": "A", "last_name": "B", "email": "a@b.com", "auto_approve": "yes"}},
		{"zoom_add_meeting_registrant", map[string]any{"meeting_id": "98765432101", "first_name": "A", "last_name": "B", "email": "a@b.com", "occurrence_ids": 1}},
		{"zoom_add_meeting_registrant", map[string]any{"meeting_id": "98765432101", "first_name": "A", "last_name": "B", "email": "a@b.com", "occurrence_ids": "a/b"}},
		{"zoom_add_meeting_registrant", map[string]any{"account": "missing", "meeting_id": "98765432101", "first_name": "A", "last_name": "B", "email": "a@b.com"}},

		{"zoom_create_meeting", map[string]any{}},
		{"zoom_create_meeting", map[string]any{"topic": "T", "start_time": 1}},
		{"zoom_create_meeting", map[string]any{"topic": "T", "start_time": "bad"}},
		{"zoom_create_meeting", map[string]any{"topic": "T", "duration": 9999}},
		{"zoom_create_meeting", map[string]any{"topic": "T", "timezone": 1}},
		{"zoom_create_meeting", map[string]any{"topic": "T", "timezone": "Local"}},
		{"zoom_create_meeting", map[string]any{"topic": "T", "agenda": 1}},
		{"zoom_create_meeting", map[string]any{"topic": "T", "type": "bad"}},
		{"zoom_create_meeting", map[string]any{"topic": "T", "type": 8}},
		{"zoom_create_meeting", map[string]any{"topic": "T", "type": 9}},
		{"zoom_create_meeting", map[string]any{"topic": "T", "type": 1, "start_time": "2027-01-20T14:00:00Z"}},
		{"zoom_create_meeting", map[string]any{"account": "missing", "topic": "T"}},

		{"zoom_cancel_meeting", map[string]any{}},
		{"zoom_cancel_meeting", map[string]any{"meeting_id": "abc"}},
		{"zoom_cancel_meeting", map[string]any{"meeting_id": "98765432101", "occurrence_id": 1}},
		{"zoom_cancel_meeting", map[string]any{"meeting_id": "98765432101", "occurrence_id": "a/b"}},
		{"zoom_cancel_meeting", map[string]any{"meeting_id": "98765432101", "cancel_meeting_reminder": "yes"}},
		{"zoom_cancel_meeting", map[string]any{"meeting_id": "98765432101", "schedule_for_reminder": "yes"}},
		{"zoom_cancel_meeting", map[string]any{"account": "missing", "meeting_id": "98765432101"}},

		{"zoom_delete_meeting_recordings", map[string]any{}},
		{"zoom_delete_meeting_recordings", map[string]any{"meeting_id": "a..b"}},
		{"zoom_delete_meeting_recordings", map[string]any{"meeting_id": "98765432101", "action": 1}},
		{"zoom_delete_meeting_recordings", map[string]any{"meeting_id": "98765432101", "action": "burn"}},
		{"zoom_delete_meeting_recordings", map[string]any{"account": "missing", "meeting_id": "98765432101"}},
	}
	for _, tc := range invalidCalls {
		if txt, isErr := callToolText(t, ctx, h, tc.tool, tc.args); !isErr {
			t.Errorf("expected error for %s(%v), got success: %s", tc.tool, tc.args, txt)
		}
	}

	// fetchMeetingForPreview error branches (404, bad JSON, mismatched ID, empty ID/duration/timezone).
	fake.mu.Lock()
	fake.slugHandlers["ZOOM_GET_A_MEETING"] = func(args map[string]any) (int, map[string]any) {
		return http.StatusNotFound, map[string]any{"successful": false, "error": "not found"}
	}
	fake.mu.Unlock()
	if _, isErr := callToolText(t, ctx, h, "zoom_update_meeting", map[string]any{"meeting_id": "98765432101", "topic": "X"}); !isErr {
		t.Error("expected error when GetMeeting returns 404")
	}
	if _, isErr := callToolText(t, ctx, h, "zoom_add_meeting_registrant", map[string]any{"meeting_id": "98765432101", "first_name": "A", "last_name": "B", "email": "a@b.com"}); !isErr {
		t.Error("expected error when GetMeeting returns 404 for registrant")
	}
	if _, isErr := callToolText(t, ctx, h, "zoom_cancel_meeting", map[string]any{"meeting_id": "98765432101"}); !isErr {
		t.Error("expected error when GetMeeting returns 404 for cancel")
	}

	fake.mu.Lock()
	fake.slugHandlers["ZOOM_GET_A_MEETING"] = func(args map[string]any) (int, map[string]any) {
		return http.StatusOK, map[string]any{"successful": true, "data": nil}
	}
	fake.mu.Unlock()
	if _, isErr := callToolText(t, ctx, h, "zoom_cancel_meeting", map[string]any{"meeting_id": "98765432101"}); !isErr {
		t.Error("expected error when GetMeeting returns nil data")
	}

	fake.mu.Lock()
	fake.slugHandlers["ZOOM_GET_A_MEETING"] = func(args map[string]any) (int, map[string]any) {
		return http.StatusOK, map[string]any{"successful": true, "data": map[string]any{"id": "11111", "topic": "Wrong"}}
	}
	fake.mu.Unlock()
	if _, isErr := callToolText(t, ctx, h, "zoom_cancel_meeting", map[string]any{"meeting_id": "98765432101"}); !isErr {
		t.Error("expected error when GetMeeting returns mismatched ID")
	}

	// Meeting with uuid only (no id), no duration, no timezone -> exercises fallback branches in update_meeting.
	fake.mu.Lock()
	fake.slugHandlers["ZOOM_GET_A_MEETING"] = func(args map[string]any) (int, map[string]any) {
		return http.StatusOK, map[string]any{"successful": true, "data": map[string]any{"uuid": "98765432101", "topic": "Bare"}}
	}
	fake.mu.Unlock()
	pBare, _, isErrBare := callConfirmed(t, ctx, h, "zoom_update_meeting", map[string]any{
		"meeting_id": "98765432101",
		"duration":   30,
		"timezone":   "UTC",
	})
	if isErrBare || !strings.Contains(pBare, "(not set) -> 30 min") || !strings.Contains(pBare, `(not set) -> "UTC"`) {
		t.Errorf("unexpected bare update preview: isErr=%v preview=%s", isErrBare, pBare)
	}
	fake.mu.Lock()
	delete(fake.slugHandlers, "ZOOM_GET_A_MEETING")
	fake.mu.Unlock()

	// fetchRegistrantsSummaryForPreview branches: nil data, 0 registrants, name-only/email-only/non-map/truncated.
	fake.mu.Lock()
	fake.slugHandlers["ZOOM_LIST_MEETING_REGISTRANTS"] = func(args map[string]any) (int, map[string]any) {
		return http.StatusOK, map[string]any{"successful": true, "data": nil}
	}
	fake.mu.Unlock()
	pRegNil, _, _ := callConfirmed(t, ctx, h, "zoom_cancel_meeting", map[string]any{"meeting_id": "98765432101"})
	if !strings.Contains(pRegNil, "Affected registrants: unknown") {
		t.Errorf("expected unknown registrants on nil data, got: %s", pRegNil)
	}

	fake.mu.Lock()
	fake.slugHandlers["ZOOM_LIST_MEETING_REGISTRANTS"] = func(args map[string]any) (int, map[string]any) {
		return http.StatusOK, map[string]any{"successful": true, "data": map[string]any{"registrants": []any{}}}
	}
	fake.mu.Unlock()
	pRegZero, _, _ := callConfirmed(t, ctx, h, "zoom_cancel_meeting", map[string]any{"meeting_id": "98765432101"})
	if !strings.Contains(pRegZero, "Affected registrants: 0") {
		t.Errorf("expected 0 registrants, got: %s", pRegZero)
	}

	fake.mu.Lock()
	fake.slugHandlers["ZOOM_LIST_MEETING_REGISTRANTS"] = func(args map[string]any) (int, map[string]any) {
		return http.StatusOK, map[string]any{
			"successful": true,
			"data": map[string]any{
				"total_records":   25,
				"next_page_token": "tok_next",
				"registrants": []any{
					"not-a-map",
					map[string]any{"first_name": "Solo"},
					map[string]any{"email": "only@example.com"},
				},
			},
		}
	}
	fake.mu.Unlock()
	pRegTrunc, _, _ := callConfirmed(t, ctx, h, "zoom_cancel_meeting", map[string]any{"meeting_id": "98765432101"})
	if !strings.Contains(pRegTrunc, "showing first 2 of 25") || !strings.Contains(pRegTrunc, "Solo") || !strings.Contains(pRegTrunc, "only@example.com") {
		t.Errorf("expected truncated registrants summary, got: %s", pRegTrunc)
	}
	fake.mu.Lock()
	delete(fake.slugHandlers, "ZOOM_LIST_MEETING_REGISTRANTS")
	fake.mu.Unlock()

	// fetchRecordingsForPreview branches: error, nil data, mismatched ID, uuid-only + sumSize + fallback kind/ext.
	fake.mu.Lock()
	fake.slugHandlers["ZOOM_GET_MEETING_RECORDINGS"] = func(args map[string]any) (int, map[string]any) {
		return http.StatusNotFound, map[string]any{"successful": false, "error": "no recordings"}
	}
	fake.mu.Unlock()
	if _, isErr := callToolText(t, ctx, h, "zoom_delete_meeting_recordings", map[string]any{"meeting_id": "98765432101"}); !isErr {
		t.Error("expected error when recordings 404")
	}
	fake.mu.Lock()
	fake.slugHandlers["ZOOM_GET_MEETING_RECORDINGS"] = func(args map[string]any) (int, map[string]any) {
		return http.StatusOK, map[string]any{"successful": true, "data": nil}
	}
	fake.mu.Unlock()
	if _, isErr := callToolText(t, ctx, h, "zoom_delete_meeting_recordings", map[string]any{"meeting_id": "98765432101"}); !isErr {
		t.Error("expected error when recordings nil data")
	}
	fake.mu.Lock()
	fake.slugHandlers["ZOOM_GET_MEETING_RECORDINGS"] = func(args map[string]any) (int, map[string]any) {
		return http.StatusOK, map[string]any{"successful": true, "data": map[string]any{"id": "11111"}}
	}
	fake.mu.Unlock()
	if _, isErr := callToolText(t, ctx, h, "zoom_delete_meeting_recordings", map[string]any{"meeting_id": "98765432101"}); !isErr {
		t.Error("expected error when recordings ID mismatched")
	}
	fake.mu.Lock()
	fake.slugHandlers["ZOOM_GET_MEETING_RECORDINGS"] = func(args map[string]any) (int, map[string]any) {
		return http.StatusOK, map[string]any{
			"successful": true,
			"data": map[string]any{
				"uuid": "98765432101",
				"recording_files": []any{
					"not-a-map",
					map[string]any{"file_type": "MP4", "file_size": 1024},
				},
			},
		}
	}
	fake.mu.Unlock()
	pRecFallback, _, isErrRecFB := callConfirmed(t, ctx, h, "zoom_delete_meeting_recordings", map[string]any{"meeting_id": "98765432101"})
	if isErrRecFB || !strings.Contains(pRecFallback, "1.0 KB") || !strings.Contains(pRecFallback, `"MP4"`) {
		t.Errorf("unexpected recordings fallback preview: isErr=%v p=%s", isErrRecFB, pRecFallback)
	}
	fake.mu.Lock()
	delete(fake.slugHandlers, "ZOOM_GET_MEETING_RECORDINGS")
	fake.mu.Unlock()

	// Upstream write errors and verifyDeleteOrUpdateConfirmed failures in handlers.
	fake.mu.Lock()
	fake.slugHandlers["ZOOM_UPDATE_A_MEETING"] = func(args map[string]any) (int, map[string]any) {
		return http.StatusInternalServerError, map[string]any{"error": map[string]any{"message": "500"}}
	}
	fake.mu.Unlock()
	if _, out, isErr := callConfirmed(t, ctx, h, "zoom_update_meeting", map[string]any{"meeting_id": "98765432101", "topic": "Err500"}); !isErr || !strings.Contains(out, "uncertain_outcome") {
		t.Errorf("expected uncertain_outcome on update 500, got isErr=%v out=%s", isErr, out)
	}
	fake.mu.Lock()
	fake.slugHandlers["ZOOM_UPDATE_A_MEETING"] = func(args map[string]any) (int, map[string]any) {
		return http.StatusOK, map[string]any{"successful": true, "data": map[string]any{"ok": false}}
	}
	fake.mu.Unlock()
	if _, out, isErr := callConfirmed(t, ctx, h, "zoom_update_meeting", map[string]any{"meeting_id": "98765432101", "topic": "OkFalse"}); !isErr || !strings.Contains(out, "uncertain_outcome") {
		t.Errorf("expected uncertain_outcome on update ok:false, got isErr=%v out=%s", isErr, out)
	}
	fake.mu.Lock()
	delete(fake.slugHandlers, "ZOOM_UPDATE_A_MEETING")

	fake.slugHandlers["ZOOM_ADD_A_MEETING_REGISTRANT"] = func(args map[string]any) (int, map[string]any) {
		return http.StatusInternalServerError, map[string]any{"error": map[string]any{"message": "500"}}
	}
	fake.mu.Unlock()
	if _, out, isErr := callConfirmed(t, ctx, h, "zoom_add_meeting_registrant", map[string]any{"meeting_id": "98765432101", "first_name": "A", "last_name": "B", "email": "a@b.com"}); !isErr || !strings.Contains(out, "uncertain_outcome") {
		t.Errorf("expected uncertain_outcome on registrant 500, got isErr=%v out=%s", isErr, out)
	}
	fake.mu.Lock()
	delete(fake.slugHandlers, "ZOOM_ADD_A_MEETING_REGISTRANT")

	fake.slugHandlers["ZOOM_CREATE_A_MEETING"] = func(args map[string]any) (int, map[string]any) {
		return http.StatusInternalServerError, map[string]any{"error": map[string]any{"message": "500"}}
	}
	fake.mu.Unlock()
	if _, out, isErr := callConfirmed(t, ctx, h, "zoom_create_meeting", map[string]any{"topic": "Err500"}); !isErr || !strings.Contains(out, "uncertain_outcome") {
		t.Errorf("expected uncertain_outcome on create 500, got isErr=%v out=%s", isErr, out)
	}
	// create_meeting response omitting topic/start_time/timezone -> falls back to input values.
	fake.mu.Lock()
	fake.slugHandlers["ZOOM_CREATE_A_MEETING"] = func(args map[string]any) (int, map[string]any) {
		return http.StatusOK, map[string]any{"successful": true, "data": map[string]any{"id": 777888999}}
	}
	fake.mu.Unlock()
	if _, out, isErr := callConfirmed(t, ctx, h, "zoom_create_meeting", map[string]any{"topic": "FallbackTopic", "timezone": "UTC"}); isErr || !strings.Contains(out, "FallbackTopic") {
		t.Errorf("expected create fallback topic, got isErr=%v out=%s", isErr, out)
	}
	fake.mu.Lock()
	delete(fake.slugHandlers, "ZOOM_CREATE_A_MEETING")

	fake.slugHandlers["ZOOM_DELETE_A_MEETING"] = func(args map[string]any) (int, map[string]any) {
		return http.StatusOK, map[string]any{"successful": true, "data": map[string]any{"deleted": false}}
	}
	fake.mu.Unlock()
	if _, out, isErr := callConfirmed(t, ctx, h, "zoom_cancel_meeting", map[string]any{"meeting_id": "98765432101"}); !isErr || !strings.Contains(out, "uncertain_outcome") {
		t.Errorf("expected uncertain_outcome on cancel deleted:false, got isErr=%v out=%s", isErr, out)
	}
	fake.mu.Lock()
	delete(fake.slugHandlers, "ZOOM_DELETE_A_MEETING")

	fake.slugHandlers["ZOOM_DELETE_MEETING_RECORDINGS"] = func(args map[string]any) (int, map[string]any) {
		return http.StatusInternalServerError, map[string]any{"error": map[string]any{"message": "500"}}
	}
	fake.mu.Unlock()
	if _, out, isErr := callConfirmed(t, ctx, h, "zoom_delete_meeting_recordings", map[string]any{"meeting_id": "98765432101"}); !isErr || !strings.Contains(out, "uncertain_outcome") {
		t.Errorf("expected uncertain_outcome on delete_recordings 500, got isErr=%v out=%s", isErr, out)
	}
	fake.mu.Lock()
	fake.slugHandlers["ZOOM_DELETE_MEETING_RECORDINGS"] = func(args map[string]any) (int, map[string]any) {
		return http.StatusOK, map[string]any{"successful": true, "data": map[string]any{"deleted": false}}
	}
	fake.mu.Unlock()
	if _, out, isErr := callConfirmed(t, ctx, h, "zoom_delete_meeting_recordings", map[string]any{"meeting_id": "98765432101"}); !isErr || !strings.Contains(out, "uncertain_outcome") {
		t.Errorf("expected uncertain_outcome on delete_recordings deleted:false, got isErr=%v out=%s", isErr, out)
	}
	fake.mu.Lock()
	delete(fake.slugHandlers, "ZOOM_DELETE_MEETING_RECORDINGS")
	fake.mu.Unlock()
}

// TestDirectParsersAndHandlerDefenseBranches exercises defensive type checks in
// argument parsers and Handler re-validation guards when invoked directly
// outside the JSON Schema middleware.
func TestDirectParsersAndHandlerDefenseBranches(t *testing.T) {
	ctx := context.Background()
	fake := newFakeComposioZoom(t)
	_, reg := newConfiguredServer(t, fake, nil)
	localID := auth.Identity{Subject: "local"}

	// Direct parser type/range errors.
	for _, args := range []map[string]any{
		{},
		{"meeting_id": "98765432101", "topic": 1},
		{"meeting_id": "98765432101", "start_time": 1},
		{"meeting_id": "98765432101", "duration": "bad"},
		{"meeting_id": "98765432101", "duration": 0},
		{"meeting_id": "98765432101", "timezone": 1},
		{"meeting_id": "98765432101", "agenda": 1},
		{"meeting_id": "98765432101", "occurrence_id": 1},
	} {
		if _, err := parseUpdateMeetingInput(sdkmcp.ToolCall{Arguments: args}); err == nil {
			t.Errorf("parseUpdateMeetingInput(%v) expected error", args)
		}
	}

	for _, args := range []map[string]any{
		{},
		{"meeting_id": "98765432101"},
		{"meeting_id": "98765432101", "first_name": "A"},
		{"meeting_id": "98765432101", "first_name": "A", "last_name": "B"},
		{"meeting_id": "98765432101", "first_name": "A", "last_name": "B", "email": "a@b.com", "org": 1},
		{"meeting_id": "98765432101", "first_name": "A", "last_name": "B", "email": "a@b.com", "job_title": 1},
		{"meeting_id": "98765432101", "first_name": "A", "last_name": "B", "email": "a@b.com", "comments": 1},
		{"meeting_id": "98765432101", "first_name": "A", "last_name": "B", "email": "a@b.com", "auto_approve": "yes"},
		{"meeting_id": "98765432101", "first_name": "A", "last_name": "B", "email": "a@b.com", "occurrence_ids": 1},
	} {
		if _, err := parseAddRegistrantInput(sdkmcp.ToolCall{Arguments: args}); err == nil {
			t.Errorf("parseAddRegistrantInput(%v) expected error", args)
		}
	}

	for _, args := range []map[string]any{
		{},
		{"topic": "T", "start_time": 1},
		{"topic": "T", "duration": "bad"},
		{"topic": "T", "timezone": 1},
		{"topic": "T", "agenda": 1},
		{"topic": "T", "type": "bad"},
		{"topic": "T", "type": 9},
	} {
		if _, err := parseCreateMeetingInput(sdkmcp.ToolCall{Arguments: args}); err == nil {
			t.Errorf("parseCreateMeetingInput(%v) expected error", args)
		}
	}

	for _, args := range []map[string]any{
		{},
		{"meeting_id": "98765432101", "occurrence_id": 1},
		{"meeting_id": "98765432101", "cancel_meeting_reminder": "yes"},
		{"meeting_id": "98765432101", "schedule_for_reminder": "yes"},
	} {
		if _, err := parseCancelMeetingInput(sdkmcp.ToolCall{Arguments: args}); err == nil {
			t.Errorf("parseCancelMeetingInput(%v) expected error", args)
		}
	}

	for _, args := range []map[string]any{
		{},
		{"meeting_id": "98765432101", "action": 1},
		{"meeting_id": "98765432101", "action": "burn"},
	} {
		if _, err := parseDeleteRecordingsInput(sdkmcp.ToolCall{Arguments: args}); err == nil {
			t.Errorf("parseDeleteRecordingsInput(%v) expected error", args)
		}
	}

	// Direct Handler defensive re-validation branches.
	upd := updateMeetingTool(reg)
	if _, err := upd.Handler(ctx, sdkmcp.ToolCall{Identity: localID, Arguments: map[string]any{}}); err == nil {
		t.Error("update Handler expected parse error")
	}
	if _, err := upd.Handler(ctx, sdkmcp.ToolCall{Identity: localID, Arguments: map[string]any{"account": "missing", "meeting_id": "98765432101", "topic": "X"}}); err == nil {
		t.Error("update Handler expected account error")
	}
	if _, err := upd.Handler(ctx, sdkmcp.ToolCall{Identity: localID, Arguments: map[string]any{"meeting_id": "98765432101", "topic": "Revisão de Arquitetura"}}); err == nil {
		t.Error("update Handler expected unchanged diff error")
	}

	addReg := addMeetingRegistrantTool(reg)
	if _, err := addReg.Handler(ctx, sdkmcp.ToolCall{Identity: localID, Arguments: map[string]any{}}); err == nil {
		t.Error("add_registrant Handler expected parse error")
	}
	if _, err := addReg.Handler(ctx, sdkmcp.ToolCall{Identity: localID, Arguments: map[string]any{"account": "missing", "meeting_id": "98765432101", "first_name": "A", "last_name": "B", "email": "a@b.com"}}); err == nil {
		t.Error("add_registrant Handler expected account error")
	}

	cre := createMeetingTool(reg)
	if _, err := cre.Handler(ctx, sdkmcp.ToolCall{Identity: localID, Arguments: map[string]any{}}); err == nil {
		t.Error("create Handler expected parse error")
	}
	if _, err := cre.Handler(ctx, sdkmcp.ToolCall{Identity: localID, Arguments: map[string]any{"account": "missing", "topic": "X"}}); err == nil {
		t.Error("create Handler expected account error")
	}

	can := cancelMeetingTool(reg)
	if _, err := can.Handler(ctx, sdkmcp.ToolCall{Identity: localID, Arguments: map[string]any{}}); err == nil {
		t.Error("cancel Handler expected parse error")
	}
	if _, err := can.Handler(ctx, sdkmcp.ToolCall{Identity: localID, Arguments: map[string]any{"account": "missing", "meeting_id": "98765432101"}}); err == nil {
		t.Error("cancel Handler expected account error")
	}

	delRec := deleteMeetingRecordingsTool(reg)
	if _, err := delRec.Handler(ctx, sdkmcp.ToolCall{Identity: localID, Arguments: map[string]any{}}); err == nil {
		t.Error("delete_recordings Handler expected parse error")
	}
	if _, err := delRec.Handler(ctx, sdkmcp.ToolCall{Identity: localID, Arguments: map[string]any{"account": "missing", "meeting_id": "98765432101"}}); err == nil {
		t.Error("delete_recordings Handler expected account error")
	}

	// Handler re-read failures (target deleted between preview and execution).
	fake.mu.Lock()
	fake.slugHandlers["ZOOM_GET_A_MEETING"] = func(args map[string]any) (int, map[string]any) {
		return http.StatusNotFound, map[string]any{"successful": false, "error": "gone"}
	}
	fake.slugHandlers["ZOOM_GET_MEETING_RECORDINGS"] = func(args map[string]any) (int, map[string]any) {
		return http.StatusNotFound, map[string]any{"successful": false, "error": "gone"}
	}
	fake.mu.Unlock()
	if _, err := upd.Handler(ctx, sdkmcp.ToolCall{Identity: localID, Arguments: map[string]any{"meeting_id": "98765432101", "topic": "X"}}); err == nil {
		t.Error("update Handler expected fetch error")
	}
	if _, err := addReg.Handler(ctx, sdkmcp.ToolCall{Identity: localID, Arguments: map[string]any{"meeting_id": "98765432101", "first_name": "A", "last_name": "B", "email": "a@b.com"}}); err == nil {
		t.Error("add_registrant Handler expected fetch error")
	}
	if _, err := can.Handler(ctx, sdkmcp.ToolCall{Identity: localID, Arguments: map[string]any{"meeting_id": "98765432101"}}); err == nil {
		t.Error("cancel Handler expected fetch error")
	}
	if _, err := delRec.Handler(ctx, sdkmcp.ToolCall{Identity: localID, Arguments: map[string]any{"meeting_id": "98765432101"}}); err == nil {
		t.Error("delete_recordings Handler expected fetch error")
	}
	fake.mu.Lock()
	delete(fake.slugHandlers, "ZOOM_GET_A_MEETING")
	delete(fake.slugHandlers, "ZOOM_GET_MEETING_RECORDINGS")
	fake.mu.Unlock()

	// Review hardening: masked input warning on create/update/add_registrant +
	// explicit cancel_meeting_reminder=false & schedule_for_reminder=false when omitted.
	secretNote := "Agenda com ?pwd=SecretPass123"
	if prev, err := cre.Preview(ctx, sdkmcp.ToolCall{Identity: localID, Arguments: map[string]any{"topic": "Sync", "agenda": secretNote}}); err != nil || !strings.Contains(prev.Summary, maskedInputWarning) {
		t.Errorf("create_meeting expected maskedInputWarning, got err=%v summary=%s", err, prev.Summary)
	}
	if _, err := cre.Preview(ctx, sdkmcp.ToolCall{Identity: localID, Arguments: map[string]any{"topic": "Sync", "type": 8}}); err == nil {
		t.Error("create_meeting direct call expected invalid_argument for type 8")
	}
	if prev, err := upd.Preview(ctx, sdkmcp.ToolCall{Identity: localID, Arguments: map[string]any{"meeting_id": "98765432101", "agenda": secretNote}}); err != nil || !strings.Contains(prev.Summary, maskedInputWarning) {
		t.Errorf("update_meeting expected maskedInputWarning, got err=%v summary=%s", err, prev.Summary)
	}
	if prev, err := addReg.Preview(ctx, sdkmcp.ToolCall{Identity: localID, Arguments: map[string]any{"meeting_id": "98765432101", "first_name": "Ana", "last_name": "Lima", "email": "ana@example.com", "comments": secretNote}}); err != nil || !strings.Contains(prev.Summary, maskedInputWarning) {
		t.Errorf("add_meeting_registrant expected maskedInputWarning, got err=%v summary=%s", err, prev.Summary)
	}

	var capturedCancelArgs map[string]any
	fake.mu.Lock()
	fake.slugHandlers["ZOOM_DELETE_A_MEETING"] = func(args map[string]any) (int, map[string]any) {
		capturedCancelArgs = args
		return http.StatusOK, map[string]any{"successful": true, "data": map[string]any{}}
	}
	fake.mu.Unlock()
	if _, err := can.Handler(ctx, sdkmcp.ToolCall{Identity: localID, Arguments: map[string]any{"meeting_id": "98765432101"}}); err != nil {
		t.Fatalf("cancel_meeting omitted flags failed: %v", err)
	}
	if capturedCancelArgs["cancel_meeting_reminder"] != false || capturedCancelArgs["schedule_for_reminder"] != false {
		t.Errorf("cancel_meeting must send explicit false for omitted reminder flags, got %#v", capturedCancelArgs)
	}
	fake.mu.Lock()
	delete(fake.slugHandlers, "ZOOM_DELETE_A_MEETING")
	fake.mu.Unlock()
}
