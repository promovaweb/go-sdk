package meetmcp_test

import (
	"context"
	"encoding/json"
	"net/http"
	"slices"
	"strings"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/promovaweb/go-sdk/connectors/composio"
	sdkmcp "github.com/promovaweb/go-sdk/runtime/mcp"
	"github.com/promovaweb/go-sdk/runtime/mcp/mcptest"
	meetmcp "github.com/promovaweb/go-sdk/connectors/composio/google-meet/mcp"
)

// confirmAndCallTool requests a confirmation preview token and immediately
// confirms execution with that token.
func confirmAndCallTool(ctx context.Context, t *testing.T, h *mcptest.Harness, name string, args map[string]any) (bool, string) {
	t.Helper()
	firstRes, err := h.CallTool(ctx, name, args)
	if err != nil {
		t.Fatalf("CallTool(%s) preview transport error: %v", name, err)
	}
	firstText := extractTextContent(firstRes)
	var env struct {
		ConfirmToken string `json:"confirm_token"`
	}
	if decErr := json.Unmarshal([]byte(firstText), &env); decErr != nil || env.ConfirmToken == "" {
		t.Fatalf("expected confirm_token from %s, got: %s", name, firstText)
	}
	confirmed := make(map[string]any, len(args)+1)
	for k, v := range args {
		confirmed[k] = v
	}
	confirmed["confirm_token"] = env.ConfirmToken
	res, err := h.CallTool(ctx, name, confirmed)
	if err != nil {
		t.Fatalf("CallTool(%s) confirm transport error: %v", name, err)
	}
	return res.IsError, extractTextContent(res)
}

// extractTextContent joins all TextContent blocks from res.
func extractTextContent(res *mcp.CallToolResult) string {
	var b strings.Builder
	for _, c := range res.Content {
		if tc, ok := c.(*mcp.TextContent); ok {
			b.WriteString(tc.Text)
		}
	}
	return b.String()
}

// newWriteTestServer builds a server with spaces_write and conference_control
// enabled and a registered account pointing to fake.
func newWriteTestServer(t *testing.T, fake *fakeMeetServer, label string) *sdkmcp.Server {
	t.Helper()
	reg := meetmcp.NewAccountRegistry(meetmcp.WithCustomHosts())
	if err := reg.Register("local", meetmcp.Account{
		Alias:              "trabalho",
		Label:              label,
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
			sdkmcp.WithAllGroups(),
			sdkmcp.WithGroups(meetmcp.GroupSpacesWrite, meetmcp.GroupConferenceControl),
		},
		meetmcp.WithSpacesWrite(),
		meetmcp.WithConferenceControl(),
	)
	if err != nil {
		t.Fatalf("NewServer: %v", err)
	}
	return srv
}

// TestIsolatedGroupsAndConfirmedWrites verifies that spaces_write and
// conference_control are disabled by default, enforce complete confirmation
// previews (including OPEN access warnings, before/after settings, active
// participant names, and no empty parentheses when label is blank), reject
// invalid arguments in preview, return uncertain_outcome on 5xx/missing IDs,
// and pass AssertPreviewCoversInputSchema, AssertRejectsChangedPreview, and
// AssertElicitationShowsFullPreview across both isolated groups.
func TestIsolatedGroupsAndConfirmedWrites(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	t.Run("isolated_groups_disabled_by_default", func(t *testing.T) {
		t.Parallel()
		fake := newFakeMeetServer()
		defer fake.Close()

		reg := meetmcp.NewAccountRegistry(meetmcp.WithCustomHosts())
		if err := reg.Register("local", meetmcp.Account{
			Alias:              "trabalho",
			APIKey:             composio.NewSecret("ak_local_test"),
			UserID:             "user_alice",
			ConnectedAccountID: "ca_alice_meet",
			BaseURL:            fake.URL(),
		}); err != nil {
			t.Fatalf("Register: %v", err)
		}
		srv, err := meetmcp.NewServer(reg, []sdkmcp.Option{
			sdkmcp.AllowWrite(),
			sdkmcp.AllowDelete(),
			sdkmcp.WithAllGroups(),
		})
		if err != nil {
			t.Fatalf("NewServer: %v", err)
		}
		h, err := mcptest.NewHarness(ctx, srv)
		if err != nil {
			t.Fatalf("NewHarness: %v", err)
		}
		defer func() { _ = h.Close() }()

		tools, err := h.ListTools(ctx)
		if err != nil {
			t.Fatalf("ListTools: %v", err)
		}
		for _, tl := range tools {
			if tl.Name == "meet_create_space" || tl.Name == "meet_update_space" || tl.Name == "meet_end_active_conference" {
				t.Fatalf("isolated tool %q must not be registered by default", tl.Name)
			}
		}
	})

	t.Run("preview_covers_input_schema", func(t *testing.T) {
		t.Parallel()
		fake := newFakeMeetServer()
		defer fake.Close()

		reg := meetmcp.NewAccountRegistry(meetmcp.WithCustomHosts())
		if err := reg.Register("local", meetmcp.Account{
			Alias:              "trabalho",
			Label:              "Meet Trabalho",
			APIKey:             composio.NewSecret("ak_local_test"),
			UserID:             "user_alice",
			ConnectedAccountID: "ca_alice_meet",
			BaseURL:            fake.URL(),
		}); err != nil {
			t.Fatalf("Register: %v", err)
		}
		mod := meetmcp.Module(reg, meetmcp.WithSpacesWrite(), meetmcp.WithConferenceControl())

		mcptest.AssertPreviewCoversInputSchema(ctx, t, mod, mcptest.PreviewCoverageConfig{
			Variants: map[string][]mcptest.PreviewVariant{
				"create_space": {{
					Account: "trabalho",
					Arguments: map[string]any{
						"access_type":        "OPEN",
						"entry_point_access": "ALL",
						"moderation":         "ON",
					},
					AlternateArguments: map[string]any{"access_type": "RESTRICTED"},
					Expect: map[string]string{
						"access_type":        "OPEN",
						"entry_point_access": "ALL",
						"moderation":         "ON",
					},
				}},
				"update_space": {{
					Account: "trabalho",
					Arguments: map[string]any{
						"space_name":         "spaces/spc-100",
						"access_type":        "OPEN",
						"entry_point_access": "CREATOR_APP_ONLY",
						"moderation":         "OFF",
					},
					AlternateArguments: map[string]any{"moderation": "ON"},
					Expect: map[string]string{
						"space_name":         "spaces/spc-100",
						"access_type":        "TRUSTED -> OPEN",
						"entry_point_access": "ALL -> CREATOR_APP_ONLY",
						"moderation":         "ON -> OFF",
					},
				}},
				"end_active_conference": {{
					Account:   "trabalho",
					Arguments: map[string]any{"space_name": "spaces/spc-100"},
					Expect: map[string]string{
						"space_name": "spaces/spc-100",
					},
				}},
			},
		})
	})

	t.Run("confirmed_execution_and_previews", func(t *testing.T) {
		t.Parallel()
		fake := newFakeMeetServer()
		defer fake.Close()

		// Empty label must omit "()" in previews.
		srv := newWriteTestServer(t, fake, "")
		h, err := mcptest.NewHarness(ctx, srv)
		if err != nil {
			t.Fatalf("NewHarness: %v", err)
		}
		defer func() { _ = h.Close() }()

		// 1) create_space with OPEN access warning and no "()".
		prevRes, err := h.CallTool(ctx, "meet_create_space", map[string]any{"access_type": "OPEN"})
		if err != nil {
			t.Fatalf("create_space preview: %v", err)
		}
		prevText := extractTextContent(prevRes)
		if strings.Contains(prevText, "()") {
			t.Fatalf("preview must omit empty parentheses when label is blank: %s", prevText)
		}
		if !strings.Contains(prevText, "OPEN") || !strings.Contains(prevText, "WARNING") {
			t.Fatalf("create_space OPEN preview missing warning: %s", prevText)
		}
		isErr, body := confirmAndCallTool(ctx, t, h, "meet_create_space", map[string]any{
			"access_type":        "OPEN",
			"entry_point_access": "ALL",
			"moderation":         "ON",
		})
		if isErr || !strings.Contains(body, `"name":"spaces/spc-new-1"`) {
			t.Fatalf("create_space confirmed = %s (isErr=%v)", body, isErr)
		}

		// create_space default config (no optional fields).
		isErr, body = confirmAndCallTool(ctx, t, h, "meet_create_space", map[string]any{})
		if isErr || !strings.Contains(body, `"name":"spaces/spc-new-1"`) {
			t.Fatalf("create_space default = %s (isErr=%v)", body, isErr)
		}

		// 2) update_space with before/after preview and OPEN warning.
		isErr, body = confirmAndCallTool(ctx, t, h, "meet_update_space", map[string]any{
			"space_name":         "spaces/spc-100",
			"access_type":        "OPEN",
			"entry_point_access": "CREATOR_APP_ONLY",
			"moderation":         "OFF",
		})
		if isErr || !strings.Contains(body, `"name":"spaces/spc-100"`) || !strings.Contains(body, "config.accessType") {
			t.Fatalf("update_space confirmed = %s (isErr=%v)", body, isErr)
		}

		// 3) end_active_conference preview shows active participant names and executes.
		endPrev, err := h.CallTool(ctx, "meet_end_active_conference", map[string]any{"space_name": "spaces/spc-100"})
		if err != nil {
			t.Fatalf("end_active_conference preview: %v", err)
		}
		endPrevText := extractTextContent(endPrev)
		if !strings.Contains(endPrevText, "Convidado Externo") || !strings.Contains(endPrevText, "abc-defg-hij") {
			t.Fatalf("end_active_conference preview missing participants/code: %s", endPrevText)
		}
		isErr, body = confirmAndCallTool(ctx, t, h, "meet_end_active_conference", map[string]any{"space_name": "spaces/spc-100"})
		if isErr || !strings.Contains(body, `"ended":true`) {
			t.Fatalf("end_active_conference confirmed = %s (isErr=%v)", body, isErr)
		}

		// Invalid arguments must be rejected in preview before any write executes.
		for _, tc := range []struct {
			tool string
			args map[string]any
		}{
			{"meet_create_space", map[string]any{"access_type": "PUBLIC_ALL"}},
			{"meet_create_space", map[string]any{"entry_point_access": "ANYWHERE"}},
			{"meet_create_space", map[string]any{"moderation": "MAYBE"}},
			{"meet_update_space", map[string]any{"space_name": "spaces/spc-100"}},
			{"meet_update_space", map[string]any{"space_name": "../bad", "moderation": "ON"}},
			{"meet_end_active_conference", map[string]any{"space_name": "../bad"}},
		} {
			r, callErr := h.CallTool(ctx, tc.tool, tc.args)
			if callErr != nil || !r.IsError {
				t.Fatalf("%s(%v) should fail in preview, got err=%v res=%s", tc.tool, tc.args, callErr, extractTextContent(r))
			}
		}

		// Missing/mismatched ID on write -> uncertain_outcome.
		fake.mu.Lock()
		fake.toolOverrides["GOOGLEMEET_CREATE_MEET"] = map[string]any{}
		fake.toolOverrides["GOOGLEMEET_UPDATE_SPACE"] = map[string]any{"name": "spaces/other"}
		fake.toolHTTPStatus["GOOGLEMEET_END_ACTIVE_CONFERENCE"] = http.StatusBadGateway
		fake.mu.Unlock()

		if isErr, body = confirmAndCallTool(ctx, t, h, "meet_create_space", map[string]any{"moderation": "ON"}); !isErr || !strings.Contains(body, "uncertain_outcome") {
			t.Fatalf("create_space missing ID = %s (isErr=%v), want uncertain_outcome", body, isErr)
		}
		if isErr, body = confirmAndCallTool(ctx, t, h, "meet_update_space", map[string]any{"space_name": "spaces/spc-100", "moderation": "OFF"}); !isErr || !strings.Contains(body, "uncertain_outcome") {
			t.Fatalf("update_space mismatched ID = %s (isErr=%v), want uncertain_outcome", body, isErr)
		}
		if isErr, body = confirmAndCallTool(ctx, t, h, "meet_end_active_conference", map[string]any{"space_name": "spaces/spc-100"}); !isErr || !strings.Contains(body, "uncertain_outcome") {
			t.Fatalf("end_active_conference 502 = %s (isErr=%v), want uncertain_outcome", body, isErr)
		}

		// successful:false on write -> error.
		fake.mu.Lock()
		delete(fake.toolOverrides, "GOOGLEMEET_CREATE_MEET")
		delete(fake.toolOverrides, "GOOGLEMEET_UPDATE_SPACE")
		delete(fake.toolHTTPStatus, "GOOGLEMEET_END_ACTIVE_CONFERENCE")
		fake.toolFailures["GOOGLEMEET_CREATE_MEET"] = "quota exceeded"
		fake.toolFailures["GOOGLEMEET_UPDATE_SPACE"] = "forbidden"
		fake.mu.Unlock()

		if isErr, _ = confirmAndCallTool(ctx, t, h, "meet_create_space", map[string]any{"moderation": "ON"}); !isErr {
			t.Fatal("create_space successful:false should fail")
		}
		if isErr, _ = confirmAndCallTool(ctx, t, h, "meet_update_space", map[string]any{"space_name": "spaces/spc-100", "moderation": "OFF"}); !isErr {
			t.Fatal("update_space successful:false should fail")
		}
	})

	t.Run("rejects_changed_preview_both_groups", func(t *testing.T) {
		t.Parallel()

		assertNotExecuted := func(t *testing.T, fake *fakeMeetServer, slug string) {
			t.Helper()
			fake.mu.Lock()
			ran := slices.Contains(fake.executedSlugs, slug)
			fake.mu.Unlock()
			if ran {
				t.Fatalf("expected %s NOT to execute after preview changed", slug)
			}
		}

		// Group spaces_write: space config changes between preview and confirmation.
		fake1 := newFakeMeetServer()
		defer fake1.Close()
		srv1 := newWriteTestServer(t, fake1, "Meet Trabalho")
		mcptest.AssertRejectsChangedPreview(ctx, t, srv1, mcptest.ChangedPreviewConfig{
			Tool: "meet_update_space",
			Arguments: map[string]any{
				"space_name":  "spaces/spc-100",
				"access_type": "OPEN",
			},
			Mutate: func() {
				fake1.mu.Lock()
				fake1.toolOverrides["GOOGLEMEET_GET_MEET"] = map[string]any{
					"name":        "spaces/spc-100",
					"meetingCode": "abc-defg-hij",
					"config": map[string]any{
						"accessType":       "RESTRICTED",
						"entryPointAccess": "ALL",
						"moderation":       "ON",
					},
				}
				fake1.mu.Unlock()
			},
			VerifyNotExecuted: func() { assertNotExecuted(t, fake1, "GOOGLEMEET_UPDATE_SPACE") },
		})

		// Group conference_control: a new participant joins between preview and confirmation.
		fake2 := newFakeMeetServer()
		defer fake2.Close()
		srv2 := newWriteTestServer(t, fake2, "Meet Trabalho")
		mcptest.AssertRejectsChangedPreview(ctx, t, srv2, mcptest.ChangedPreviewConfig{
			Tool:      "meet_end_active_conference",
			Arguments: map[string]any{"space_name": "spaces/spc-100"},
			Mutate: func() {
				fake2.mu.Lock()
				fake2.toolOverrides["GOOGLEMEET_LIST_PARTICIPANTS"] = map[string]any{
					"participants": []map[string]any{
						{
							"name":         "conferenceRecords/conf-100/participants/p-99",
							"signedinUser": map[string]any{"displayName": "Diretor Novo"},
						},
					},
				}
				fake2.mu.Unlock()
			},
			VerifyNotExecuted: func() { assertNotExecuted(t, fake2, "GOOGLEMEET_END_ACTIVE_CONFERENCE") },
		})
	})

	t.Run("elicitation_shows_full_preview_both_groups", func(t *testing.T) {
		t.Parallel()
		fake := newFakeMeetServer()
		defer fake.Close()
		srv := newWriteTestServer(t, fake, "Meet Trabalho")

		mcptest.AssertElicitationShowsFullPreview(ctx, t, srv, mcptest.FullElicitationConfig{
			Tool: "meet_create_space",
			Arguments: map[string]any{
				"access_type":        "OPEN",
				"entry_point_access": "ALL",
				"moderation":         "ON",
			},
			ExpectedSubstrings: []string{"trabalho", "OPEN", "ALL", "ON", "WARNING"},
		})

		mcptest.AssertElicitationShowsFullPreview(ctx, t, srv, mcptest.FullElicitationConfig{
			Tool: "meet_update_space",
			Arguments: map[string]any{
				"space_name":  "spaces/spc-100",
				"access_type": "OPEN",
				"moderation":  "OFF",
			},
			ExpectedSubstrings: []string{"spaces/spc-100", "abc-defg-hij", "TRUSTED -> OPEN", "ON -> OFF", "WARNING"},
		})

		mcptest.AssertElicitationShowsFullPreview(ctx, t, srv, mcptest.FullElicitationConfig{
			Tool:               "meet_end_active_conference",
			Arguments:          map[string]any{"space_name": "spaces/spc-100"},
			ExpectedSubstrings: []string{"spaces/spc-100", "abc-defg-hij", "Convidado Externo", "Destructive"},
		})
	})
}
