package composiomcp

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/promovaweb/go-sdk/connectors/composio"
	sdkmcp "github.com/promovaweb/go-sdk/runtime/mcp"
	"github.com/promovaweb/go-sdk/runtime/mcp/auth"
)

// roundTripFunc adapts a function to http.RoundTripper in internal tests.
type roundTripFunc func(*http.Request) (*http.Response, error)

// RoundTrip executes the wrapped function.
func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

// errReader always returns an I/O error on Read.
type errReader struct{}

// Read always fails with io.ErrUnexpectedEOF.
func (errReader) Read([]byte) (int, error) { return 0, io.ErrUnexpectedEOF }

// TestAccountsValidationAndRegistryHelpers verifies account registration,
// official host enforcement, and registry listing helpers.
func TestAccountsValidationAndRegistryHelpers(t *testing.T) {
	t.Parallel()

	// Default registry rejects custom hosts and non-HTTPS URLs.
	reg := NewAccountRegistry(nil)
	if err := reg.Register("u1", Account{Alias: "a", APIKey: composio.NewSecret("k"), UserID: "u1", BaseURL: "https://evil.example.com"}); err == nil {
		t.Fatal("expected custom host rejection without WithCustomHosts")
	}
	if err := reg.Register("u1", Account{Alias: "a", APIKey: composio.NewSecret("k"), UserID: "u1", BaseURL: "https://backend.composio.dev"}); err != nil {
		t.Fatalf("official host should succeed: %v", err)
	}
	if list := reg.List("u1"); len(list) != 1 || list[0].Alias != "a" {
		t.Fatalf("List mismatch: %+v", list)
	}
	aliases, err := reg.ListAccounts(context.Background(), "u1")
	if err != nil || len(aliases) != 1 || aliases[0] != "a" {
		t.Fatalf("ListAccounts mismatch: %v, %v", aliases, err)
	}

	// Missing APIKey, missing UserID, invalid URLs, userinfo, non-http scheme, plain http non-loopback.
	regCustom := NewAccountRegistry(WithCustomHosts())
	cases := []struct {
		name string
		acc  Account
	}{
		{"missing_key", Account{Alias: "x", UserID: "u1"}},
		{"missing_user", Account{Alias: "x", APIKey: composio.NewSecret("k")}},
		{"bad_url", Account{Alias: "x", APIKey: composio.NewSecret("k"), UserID: "u1", BaseURL: "://bad"}},
		{"userinfo", Account{Alias: "x", APIKey: composio.NewSecret("k"), UserID: "u1", BaseURL: "https://user:pass@example.com"}},
		{"ftp_scheme", Account{Alias: "x", APIKey: composio.NewSecret("k"), UserID: "u1", BaseURL: "ftp://example.com"}},
		{"plain_http_remote", Account{Alias: "x", APIKey: composio.NewSecret("k"), UserID: "u1", BaseURL: "http://remote.example.com"}},
	}
	for _, tc := range cases {
		if err := regCustom.Register("u1", tc.acc); err == nil {
			t.Fatalf("case %s: expected error", tc.name)
		}
	}

	// Loopback HTTP with custom HTTPClient succeeds.
	if err := regCustom.Register("u1", Account{
		Alias:      "local",
		APIKey:     composio.NewSecret("k"),
		UserID:     "u1",
		BaseURL:    "http://127.0.0.1:9999",
		HTTPClient: &http.Client{Timeout: time.Second},
	}); err != nil {
		t.Fatalf("expected loopback with HTTPClient to succeed: %v", err)
	}

	// NewServer with nil registry fails.
	if _, err := NewServer(nil, nil); err == nil {
		t.Fatal("expected NewServer(nil) to fail")
	}
	// Module with nil option and nil clock option does not panic.
	_ = Module(regCustom, nil, WithClock(nil), WithAllowedTools(" ", "GMAIL_FETCH_EMAILS"), WithEgressHosts(" ", "hooks.example.com"))
}

// TestSecurityHelpersAndLargeIntegerPreservation verifies date windows,
// scrubbing, error mapping, and 64-bit integer preservation in raw JSON args.
func TestSecurityHelpersAndLargeIntegerPreservation(t *testing.T) {
	t.Parallel()

	// loadSaoPauloLocation fallback when tzdata loader fails.
	loc := loadSaoPauloLocation(func(string) (*time.Location, error) { return nil, errors.New("no tz") })
	if loc == nil {
		t.Fatal("expected non-nil fallback location")
	}

	// resolveBoundedLimit edge cases.
	if _, err := resolveBoundedLimit(sdkmcp.ToolCall{Arguments: map[string]any{"limit": "bad"}}, 10, 50); err == nil {
		t.Fatal("expected type error")
	}
	if _, err := resolveBoundedLimit(sdkmcp.ToolCall{Arguments: map[string]any{"limit": 0}}, 10, 50); err == nil {
		t.Fatal("expected range error")
	}
	if _, err := resolveBoundedLimit(sdkmcp.ToolCall{Arguments: map[string]any{"limit": 51}}, 10, 50); err == nil {
		t.Fatal("expected max range error")
	}

	// resolveLogPeriod all branches.
	now := time.Date(2027, 1, 20, 15, 0, 0, 0, time.UTC)
	if _, _, _, _, err := resolveLogPeriod(sdkmcp.ToolCall{Arguments: map[string]any{"start_date": "bad"}}, now); err == nil {
		t.Fatal("expected start_date parse error")
	}
	if _, _, _, _, err := resolveLogPeriod(sdkmcp.ToolCall{Arguments: map[string]any{"end_date": "bad"}}, now); err == nil {
		t.Fatal("expected end_date parse error")
	}
	if _, _, _, _, err := resolveLogPeriod(sdkmcp.ToolCall{Arguments: map[string]any{"start_date": "2027-01-10", "end_date": "2027-01-05"}}, now); err == nil {
		t.Fatal("expected inverted range error")
	}
	if _, _, _, _, err := resolveLogPeriod(sdkmcp.ToolCall{Arguments: map[string]any{"start_date": "2026-12-01", "end_date": "2027-01-20"}}, now); err == nil {
		t.Fatal("expected >31 days error")
	}
	// start_date only (clamped to today) and end_date only.
	if _, _, s, e, err := resolveLogPeriod(sdkmcp.ToolCall{Arguments: map[string]any{"start_date": "2027-01-18"}}, now); err != nil || s != "2027-01-18" || e != "2027-01-20" {
		t.Fatalf("start_date-only mismatch: %s..%s err=%v", s, e, err)
	}
	if _, _, s, e, err := resolveLogPeriod(sdkmcp.ToolCall{Arguments: map[string]any{"end_date": "2027-01-15"}}, now); err != nil || s != "2027-01-09" || e != "2027-01-15" {
		t.Fatalf("end_date-only mismatch: %s..%s err=%v", s, e, err)
	}

	// extractRawJSONObject preserves 64-bit integer IDs verbatim (never float64!).
	rawInput := json.RawMessage(`{"arguments":{"snowflake_id":1234567890123456789,"note":"ok"}}`)
	rawObj, decodedMap, err := extractRawJSONObject(rawInput, nil, "arguments")
	if err != nil {
		t.Fatalf("extractRawJSONObject: %v", err)
	}
	if !strings.Contains(string(rawObj), "1234567890123456789") {
		t.Fatalf("64-bit integer corrupted in rawObj: %s", string(rawObj))
	}
	previewStr := formatSafeArguments(decodedMap)
	if !strings.Contains(previewStr, "1234567890123456789") {
		t.Fatalf("64-bit integer corrupted in preview: %s", previewStr)
	}
	// Missing/null/invalid JSON object branches.
	if r, m, e := extractRawJSONObject(json.RawMessage(`{}`), nil, "arguments"); e != nil || r != nil || m != nil {
		t.Fatalf("missing field mismatch: %s %v %v", r, m, e)
	}
	if r, m, e := extractRawJSONObject(json.RawMessage(`{"arguments":null}`), nil, "arguments"); e != nil || r != nil || m != nil {
		t.Fatalf("null field mismatch: %s %v %v", r, m, e)
	}
	if _, _, e := extractRawJSONObject(json.RawMessage(`{"arguments":[1,2]}`), nil, "arguments"); e == nil {
		t.Fatal("expected non-object error")
	}
	if _, _, e := extractRawJSONObject(nil, map[string]any{"arguments": "not-obj"}, "arguments"); e == nil {
		t.Fatal("expected fallback non-object error")
	}
	if _, _, e := extractRawJSONObject(nil, map[string]any{"arguments": map[string]any{"bad": func() {}}}, "arguments"); e == nil {
		t.Fatal("expected fallback marshal error")
	}

	// scrubText, scrubPreviewText, scrubRawJSON, scrubPreviewValue, formatSafeArguments, mustSchema, sortedKeys.
	if scrubText("") != "" || scrubPreviewText("") != "" {
		t.Fatal("empty scrub must stay empty")
	}
	longText := strings.Repeat("x", maxStringPreviewLen+50)
	if !strings.HasSuffix(scrubText(longText), "...") {
		t.Fatal("scrubText should truncate long text")
	}
	if got := scrubPreviewText("see https://example.com/cb?token=secret123"); strings.Contains(got, "secret123") {
		t.Fatalf("scrubPreviewText leaked query token: %s", got)
	}
	if scrubRawJSON(nil) != nil || scrubRawJSON(json.RawMessage("null")) != nil {
		t.Fatal("nil/null raw json must return nil")
	}
	if got := scrubRawJSON(json.RawMessage("not-json")); got != "not-json" {
		t.Fatalf("invalid raw json fallback mismatch: %v", got)
	}
	previewNested := formatSafeArguments(map[string]any{
		"access_token": "tok_secret",
		"tags":         []any{"a", "b"},
		"count":        42,
	})
	if strings.Contains(previewNested, "tok_secret") || !strings.Contains(previewNested, "[REDACTED]") {
		t.Fatalf("formatSafeArguments leaked secret: %s", previewNested)
	}
	if formatSafeArguments(nil) != "{}" {
		t.Fatal("empty formatSafeArguments must return {}")
	}
	if sortedKeys(nil) != nil {
		t.Fatal("sortedKeys(nil) must return nil")
	}
	if toolkitSlugOf(nil) != "" {
		t.Fatal("toolkitSlugOf(nil) must be empty")
	}
	if connectedAccountStatusCategory("ACTIVE", true) != "needs_reauth" {
		t.Fatal("disabled account must be needs_reauth")
	}
	if extractLogOwner(map[string]json.RawMessage{"entity_id": json.RawMessage(`"u_extra"`)}) != "u_extra" {
		t.Fatal("extractLogOwner Extra failed")
	}

	// logOwnerRoundTripper edge cases: transport error, body read error, entity_id fallback.
	errRT := &logOwnerRoundTripper{base: roundTripFunc(func(*http.Request) (*http.Response, error) {
		return nil, io.ErrUnexpectedEOF
	})}
	reqErr, _ := http.NewRequestWithContext(context.Background(), http.MethodPost, "http://127.0.0.1/api/v3.1/logs/tool_execution", nil)
	if resp, err := errRT.RoundTrip(reqErr); err == nil {
		_ = resp.Body.Close()
		t.Fatal("expected transport error")
	}
	badBodyRT := &logOwnerRoundTripper{base: roundTripFunc(func(*http.Request) (*http.Response, error) {
		return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(errReader{})}, nil
	})}
	capCtx, owners := withLogOwnersCapture(context.Background())
	reqBadBody, _ := http.NewRequestWithContext(capCtx, http.MethodPost, "http://127.0.0.1/api/v3.1/logs/tool_execution", nil)
	if resp, err := badBodyRT.RoundTrip(reqBadBody); err != nil {
		t.Fatalf("unexpected error on body read failure: %v", err)
	} else {
		_ = resp.Body.Close()
	}
	entityRT := &logOwnerRoundTripper{base: roundTripFunc(func(*http.Request) (*http.Response, error) {
		return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader(`{"logs":[{"id":"l1","entity_id":"ent_1"}]}`))}, nil
	})}
	reqEntity, _ := http.NewRequestWithContext(capCtx, http.MethodPost, "http://127.0.0.1/api/v3.1/logs/tool_execution", nil)
	if resp, err := entityRT.RoundTrip(reqEntity); err != nil || owners["l1"] != "ent_1" {
		t.Fatalf("expected entity_id capture, got %v err=%v", owners, err)
	} else {
		_ = resp.Body.Close()
	}

	// mapReadError, mapWriteError, extractAPIErrorDetails all branches.
	if mapReadError(nil) != nil || mapWriteError(nil, "x") != nil {
		t.Fatal("nil error must stay nil")
	}
	te := sdkmcp.NewToolError("c", "m", "h")
	if !errors.Is(mapReadError(te), te) || !errors.Is(mapWriteError(te, "x"), te) {
		t.Fatal("ToolError must pass through")
	}
	for _, code := range []int{401, 403, 404, 429, 502, 422} {
		apiErr := &composio.APIError{
			StatusCode: code,
			Code:       "err_code",
			Message:    "msg",
			Errors: []composio.ErrorItem{
				{Field: "f", Description: "bad"},
				{Code: "c_only"},
			},
		}
		if mapReadError(apiErr) == nil {
			t.Fatalf("mapReadError(%d) returned nil", code)
		}
		if mapWriteError(apiErr, "composio_list_connected_accounts") == nil {
			t.Fatalf("mapWriteError(%d) returned nil", code)
		}
	}
	if mapReadError(io.ErrUnexpectedEOF) == nil {
		t.Fatal("network error should map to ToolError")
	}
	if mapWriteError(io.ErrUnexpectedEOF, "composio_list_connected_accounts") == nil {
		t.Fatal("write network error should map to uncertain_outcome")
	}
	if mapWriteError(&composio.ToolExecutionError{ToolSlug: "T", LogID: "L", Message: "boom"}, "composio_list_execution_logs") == nil {
		t.Fatal("ToolExecutionError should map cleanly")
	}
	if extractAPIErrorDetails(nil) != nil {
		t.Fatal("extractAPIErrorDetails(nil) should be nil")
	}

	// Trigger fallback accessors (deprecated camelCase fields).
	tr := composio.TriggerInstance{
		ConnectedAccountID: "ca_old",
		TriggerName:        "OLD_TRIG",
		DisabledAt:         "2027-01-01T00:00:00Z",
		UpdatedAt:          "2027-01-01T01:00:00Z",
	}
	if triggerConnectedAccountID(tr) != "ca_old" || triggerDisplayName(tr) != "OLD_TRIG" || triggerDisabledAt(tr) == "" || triggerUpdatedAt(tr) == "" {
		t.Fatal("trigger fallback accessors failed")
	}

	// mustSchema panics on unmarshalable map.
	func() {
		defer func() {
			if recover() == nil {
				t.Fatal("expected mustSchema to panic on func value")
			}
		}()
		mustSchema(map[string]any{"bad": func() {}})
	}()
}

// TestEdgeBranchesAndErrorPathsAcrossTools exercises account errors, upstream
// 500s, and invalid arguments across all registered MCP tools.
func TestEdgeBranchesAndErrorPathsAcrossTools(t *testing.T) {
	t.Parallel()

	// Server returning 500 on everything to exercise upstream error paths in every tool.
	errSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
		_, _ = w.Write([]byte(`{"error":{"message":"internal"}}`))
	}))
	defer errSrv.Close()

	reg := NewAccountRegistry(WithCustomHosts())
	if err := reg.Register("u1", Account{
		Alias:   "p",
		Label:   "Principal",
		APIKey:  composio.NewSecret("k"),
		UserID:  "user_1",
		BaseURL: errSrv.URL,
	}); err != nil {
		t.Fatalf("Register: %v", err)
	}
	mod := Module(reg, WithDisconnect(), WithAllowedTools("GMAIL_FETCH_EMAILS"), WithEgressHosts("hooks.example.com"))
	ctx := context.Background()
	id := auth.Identity{Subject: "u1"}

	// Call list_accounts directly.
	for _, tl := range mod.Tools {
		if tl.Name == "list_accounts" {
			res, err := tl.Handler(ctx, sdkmcp.ToolCall{Identity: id})
			if err != nil {
				t.Fatalf("list_accounts: %v", err)
			}
			if res.(map[string]any)["count"].(int) != 1 {
				t.Fatalf("expected 1 account, got %v", res)
			}
		}
	}

	// Call every tool with invalid account alias + upstream 500 to cover resolveAccount & error branches.
	validArgs := map[string]map[string]any{
		"list_connected_accounts":  {"statuses": []any{"ACTIVE"}},
		"get_connected_account":    {"connected_account_id": "ca_1"},
		"connections_health":       {},
		"list_toolkits":            {},
		"get_toolkit":              {"slug": "gmail"},
		"list_tools":               {},
		"get_tool":                 {"tool_slug": "GMAIL_FETCH_EMAILS"},
		"list_execution_logs":      {"status": "failed", "toolkit_slug": "gmail", "tool_slug": "GMAIL_FETCH_EMAILS"},
		"get_execution_log":        {"log_id": "log_1"},
		"list_active_triggers":     {},
		"list_trigger_types":       {},
		"list_toolkit_categories":  {},
		"get_toolkit_changelog":    {},
		"list_toolkit_scopes":      {"toolkit_slug": "gmail"},
		"get_scope_grant_context":  {"toolkit_slug": "gmail"},
		"check_scope_coverage":     {"toolkit_slug": "gmail", "scopes": []any{"s1"}},
		"recommend_scopes":         {"toolkit_slug": "gmail"},
		"list_toolkits_multi":      {"toolkits": []any{"gmail"}},
		"list_tool_slugs":          {"prefix": "GMAIL_", "limit": 1},
		"get_trigger_type":         {"slug": "T1"},
		"list_trigger_type_slugs":  {"prefix": "GMAIL_", "limit": 1},
		"list_auth_configs":        {},
		"get_auth_config":          {"auth_config_id": "ac_1"},
		"create_connect_link":      {"auth_config_id": "ac_1", "callback_url": "https://app.promovaweb.com/cb"},
		"update_connected_account": {"connected_account_id": "ca_1", "alias": "New"},
		"upsert_trigger":           {"trigger_slug": "T1", "connected_account_id": "ca_1", "type": "poll", "polling_interval": 5},
		"update_trigger":           {"trigger_id": "tr_1", "status": "disable"},
		"revoke_connected_account": {"connected_account_id": "ca_1"},
		"delete_connected_account": {"connected_account_id": "ca_1", "revoke_on_delete": true},
		"delete_trigger":           {"trigger_id": "tr_1"},
		"execute_tool":             {"tool_slug": "GMAIL_FETCH_EMAILS", "connected_account_id": "ca_1"},
	}

	for _, tl := range mod.Tools {
		if tl.Name == "list_accounts" {
			continue
		}
		// Wrong account alias -> resolveAccount error.
		if _, err := tl.Handler(ctx, sdkmcp.ToolCall{Identity: id, Arguments: map[string]any{"account": "missing"}}); err == nil {
			t.Fatalf("%s handler expected account error", tl.Name)
		}
		if tl.Preview != nil {
			if _, err := tl.Preview(ctx, sdkmcp.ToolCall{Identity: id, Arguments: map[string]any{"account": "missing"}}); err == nil {
				t.Fatalf("%s preview expected account error", tl.Name)
			}
			// Upstream 500 on preview.
			if _, err := tl.Preview(ctx, sdkmcp.ToolCall{Identity: id, Arguments: validArgs[tl.Name]}); err == nil {
				t.Fatalf("%s preview expected upstream 500 error", tl.Name)
			}
		}
		// Upstream 500 on handler.
		if _, err := tl.Handler(ctx, sdkmcp.ToolCall{Identity: id, Arguments: validArgs[tl.Name]}); err == nil {
			t.Fatalf("%s handler expected upstream 500 error", tl.Name)
		}
	}

	// Specific invalid-argument rejections across tools.
	badCalls := []struct {
		tool string
		args map[string]any
	}{
		{"list_connected_accounts", map[string]any{"statuses": []any{"BOGUS"}}},
		{"list_execution_logs", map[string]any{"status": "bogus"}},
		{"check_scope_coverage", map[string]any{"toolkit_slug": "gmail", "scopes": []any{}}},
		{"list_toolkits_multi", map[string]any{"toolkits": []any{}}},
		{"create_connect_link", map[string]any{"auth_config_id": "ac_1", "callback_url": "http://127.0.0.1/cb"}},
		{"upsert_trigger", map[string]any{"trigger_slug": "T1", "connected_account_id": "ca_1", "type": "bogus"}},
		{"upsert_trigger", map[string]any{"trigger_slug": "T1", "connected_account_id": "ca_1", "polling_interval": 0}},
		{"update_trigger", map[string]any{"trigger_id": "tr_1", "status": "bogus"}},
		{"update_trigger", map[string]any{"trigger_id": "tr_1"}},
	}
	for _, bc := range badCalls {
		for _, tl := range mod.Tools {
			if tl.Name == bc.tool {
				if _, err := tl.Handler(ctx, sdkmcp.ToolCall{Identity: id, Arguments: bc.args}); err == nil {
					t.Fatalf("%s with %v expected invalid_argument error", bc.tool, bc.args)
				}
			}
		}
	}
}

// TestPaginationTruncationAndCursorLoops verifies complete=false and notice
// reporting when pagination continues or repeats cursors.
func TestPaginationTruncationAndCursorLoops(t *testing.T) {
	t.Parallel()

	pageCalls := 0
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/api/v3.1/connected_accounts":
			pageCalls++
			// Return next_cursor="cur_loop" repeatedly to test loop guard in connections_health
			// and next_cursor!="" in list_connected_accounts.
			_ = json.NewEncoder(w).Encode(map[string]any{
				"items": []map[string]any{
					{"id": "ca_1", "user_id": "user_1", "status": "ACTIVE", "authScheme": "API_KEY", "toolkit": map[string]any{"slug": "gmail"}},
					{"id": "ca_2", "user_id": "user_1", "status": "INITIATED", "toolkit": map[string]any{"slug": "slack"}},
					{"id": "ca_3", "user_id": "user_1", "status": "FAILED", "toolkit": map[string]any{"slug": "notion"}},
				},
				"next_cursor": "cur_loop",
			})
		case "/api/v3.1/toolkits":
			_ = json.NewEncoder(w).Encode(map[string]any{"items": []map[string]any{}, "next_cursor": "c2"})
		case "/api/v3.1/tools":
			_ = json.NewEncoder(w).Encode(map[string]any{"items": []map[string]any{}, "next_cursor": "c2"})
		case "/api/v3.1/tools/enum":
			_ = json.NewEncoder(w).Encode([]string{"GMAIL_A", "GMAIL_B", "SLACK_A"})
		case "/api/v3.1/triggers_types/list/enum":
			_ = json.NewEncoder(w).Encode([]string{"GMAIL_T1", "GMAIL_T2", "SLACK_T1"})
		case "/api/v3.1/logs/tool_execution":
			_ = json.NewEncoder(w).Encode(map[string]any{"logs": []map[string]any{}, "next_cursor": "c2"})
		case "/api/v3.1/trigger_instances/active":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"items": []map[string]any{
					{"id": "t1", "user_id": "user_1", "trigger_name": "T", "connected_account_id": "ca_1", "disabled_at": "2027-01-01", "disabled_reason": "paused", "fallback_reason": "poll"},
				},
				"next_cursor": "c2",
			})
		case "/api/v3.1/triggers_types":
			_ = json.NewEncoder(w).Encode(map[string]any{"items": []map[string]any{}, "next_cursor": "c2"})
		case "/api/v3.1/auth_configs":
			_ = json.NewEncoder(w).Encode(map[string]any{"items": []map[string]any{}, "next_cursor": "c2"})
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer ts.Close()

	reg := NewAccountRegistry(WithCustomHosts())
	_ = reg.Register("u1", Account{Alias: "p", APIKey: composio.NewSecret("k"), UserID: "user_1", BaseURL: ts.URL})
	mod := Module(reg)
	ctx := context.Background()
	id := auth.Identity{Subject: "u1"}

	for _, name := range []string{
		"list_connected_accounts", "connections_health", "list_toolkits",
		"list_tools", "list_tool_slugs", "list_trigger_type_slugs",
		"list_execution_logs", "list_active_triggers", "list_trigger_types", "list_auth_configs",
	} {
		for _, tl := range mod.Tools {
			if tl.Name == name {
				args := map[string]any{}
				if name == "list_tool_slugs" || name == "list_trigger_type_slugs" {
					args["prefix"] = "GMAIL_"
					args["limit"] = 1
				}
				res, err := tl.Handler(ctx, sdkmcp.ToolCall{Identity: id, Arguments: args})
				if err != nil {
					t.Fatalf("%s: %v", name, err)
				}
				m := res.(map[string]any)
				if m["complete"].(bool) {
					t.Fatalf("%s expected complete=false", name)
				}
				if m["notice"] == "" {
					t.Fatalf("%s expected non-empty notice when complete=false", name)
				}
			}
		}
	}
}

// TestAllInputTypeErrorsAndRemainingBranches covers remaining edge cases and
// schema property type-mismatch paths across every tool.
func TestAllInputTypeErrorsAndRemainingBranches(t *testing.T) {
	t.Parallel()

	// 1. accounts.go: empty BaseURL (official default) + query string BaseURL failing composio.NewClient.
	regDef := NewAccountRegistry()
	if err := regDef.Register("u1", Account{Alias: "def", APIKey: composio.NewSecret("k"), UserID: "u1"}); err != nil {
		t.Fatalf("default empty BaseURL should succeed: %v", err)
	}
	if err := regDef.Register("u1", Account{Alias: "q", APIKey: composio.NewSecret("k"), UserID: "u1", BaseURL: "https://backend.composio.dev?x=1"}); err == nil {
		t.Fatal("expected composio.NewClient to reject BaseURL with query")
	}

	// 2. security.go: resolveAccount non-string account, formatSafeArguments unmarshalable, extractRawJSONObject bad JSON.
	if _, err := resolveAccount(regDef, sdkmcp.ToolCall{Identity: auth.Identity{Subject: "u1"}, Arguments: map[string]any{"account": 123}}); err == nil {
		t.Fatal("expected non-string account error")
	}
	if formatSafeArguments(map[string]any{"bad": func() {}}) != "{}" {
		t.Fatal("expected {} fallback on unmarshalable map")
	}
	if _, _, err := extractRawJSONObject(json.RawMessage(`{"arguments":{bad}}`), nil, "arguments"); err == nil {
		t.Fatal("expected invalid JSON object error")
	}

	// 3. Server supporting special edge cases (health 10-page cap, write 500s, missing toolkit, disabled trigger, etc.)
	pageNum := 0
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		p := r.URL.Path
		switch {
		case r.Method == http.MethodGet && p == "/api/v3.1/connected_accounts":
			id := r.URL.Query().Get("connected_account_ids")
			switch id {
			case "ca_get_err":
				_ = json.NewEncoder(w).Encode(map[string]any{"items": []map[string]any{{"id": "ca_get_err", "user_id": "user_1", "status": "ACTIVE", "toolkit": map[string]any{"slug": "gmail"}}}})
			case "ca_no_tk":
				_ = json.NewEncoder(w).Encode(map[string]any{"items": []map[string]any{{"id": "ca_no_tk", "user_id": "user_1", "status": "ACTIVE"}}})
			case "ca_ok":
				_ = json.NewEncoder(w).Encode(map[string]any{"items": []map[string]any{{"id": "ca_ok", "user_id": "user_1", "status": "ACTIVE", "alias": "Same", "toolkit": map[string]any{"slug": "gmail"}}}})
			default:
				pageNum++
				_ = json.NewEncoder(w).Encode(map[string]any{
					"items":       []map[string]any{{"id": "ca_ok", "user_id": "user_1", "status": "ACTIVE", "toolkit": map[string]any{"slug": "gmail"}}},
					"next_cursor": strings.Repeat("c", pageNum),
				})
			}
		case r.Method == http.MethodGet && p == "/api/v3.1/connected_accounts/ca_get_err":
			w.WriteHeader(http.StatusInternalServerError)
		case r.Method == http.MethodGet && p == "/api/v3.1/connected_accounts/ca_ok":
			_ = json.NewEncoder(w).Encode(map[string]any{"id": "ca_ok", "user_id": "user_1", "status": "ACTIVE", "alias": "Same", "authScheme": "API_KEY", "status_reason": "ok", "toolkit": map[string]any{"slug": "gmail"}})
		case r.Method == http.MethodGet && p == "/api/v3.1/auth_configs/ac_mismatch":
			_ = json.NewEncoder(w).Encode(map[string]any{"id": "ac_other", "name": "Other"})
		case r.Method == http.MethodGet && p == "/api/v3.1/logs/tool_execution/log_owned":
			_ = json.NewEncoder(w).Encode(map[string]any{"id": "log_owned", "user_id": "user_1", "status": "success"})
		case r.Method == http.MethodGet && p == "/api/v3.1/logs/tool_execution/log_mismatch":
			_ = json.NewEncoder(w).Encode(map[string]any{"id": "log_other", "status": "success"})
		case r.Method == http.MethodGet && p == "/api/v3.1/logs/tool_execution/log_query_err":
			_ = json.NewEncoder(w).Encode(map[string]any{"id": "log_query_err", "status": "success"})
		case r.Method == http.MethodPost && p == "/api/v3.1/logs/tool_execution":
			w.WriteHeader(http.StatusInternalServerError)
		case r.Method == http.MethodGet && p == "/api/v3.1/tools/GMAIL_FETCH_EMAILS":
			_ = json.NewEncoder(w).Encode(map[string]any{"slug": "GMAIL_FETCH_EMAILS", "name": "Fetch", "toolkit": map[string]any{"slug": "gmail"}})
		case r.Method == http.MethodGet && p == "/api/v3.1/triggers_types/T_OK":
			_ = json.NewEncoder(w).Encode(map[string]any{"slug": "T_OK", "name": "Trigger OK"})
		case r.Method == http.MethodGet && p == "/api/v3.1/trigger_instances/active":
			id := r.URL.Query().Get("trigger_ids")
			switch id {
			case "tr_no_conn":
				_ = json.NewEncoder(w).Encode(map[string]any{"items": []map[string]any{{"id": "tr_no_conn", "user_id": "user_1", "trigger_name": "T"}}})
			case "tr_bad_conn":
				_ = json.NewEncoder(w).Encode(map[string]any{"items": []map[string]any{{"id": "tr_bad_conn", "user_id": "user_1", "trigger_name": "T", "connected_account_id": "ca_missing"}}})
			case "tr_no_tk":
				_ = json.NewEncoder(w).Encode(map[string]any{"items": []map[string]any{{"id": "tr_no_tk", "user_id": "user_1", "trigger_name": "T", "connected_account_id": "ca_no_tk"}}})
			case "tr_disabled":
				_ = json.NewEncoder(w).Encode(map[string]any{"items": []map[string]any{{"id": "tr_disabled", "user_id": "user_1", "trigger_name": "T", "connected_account_id": "ca_ok", "disabled_at": "2027-01-01"}}})
			default:
				_ = json.NewEncoder(w).Encode(map[string]any{"items": []map[string]any{}})
			}
		case r.Method == http.MethodPost && p == "/api/v3.1/trigger_instances/T_OK/upsert":
			_ = json.NewEncoder(w).Encode(map[string]any{"trigger_id": "tr_new", "type": "poll", "fallback_reason": "webhook unavailable"})
		default:
			w.WriteHeader(http.StatusInternalServerError)
		}
	}))
	defer ts.Close()

	reg := NewAccountRegistry(WithCustomHosts())
	_ = reg.Register("u1", Account{Alias: "p", APIKey: composio.NewSecret("k"), UserID: "user_1", BaseURL: ts.URL})
	mod := Module(reg, WithDisconnect(), WithAllowedTools("GMAIL_FETCH_EMAILS"), WithEgressHosts("hooks.example.com"))
	ctx := context.Background()
	id := auth.Identity{Subject: "u1"}

	find := func(name string) sdkmcp.Tool {
		for _, tl := range mod.Tools {
			if tl.Name == name {
				return tl
			}
		}
		t.Fatalf("missing tool %s", name)
		return sdkmcp.Tool{}
	}

	// Health 10-page cap (distinct cursors -> pagesRead == maxHealthPages -> complete=false).
	if res, err := find("connections_health").Handler(ctx, sdkmcp.ToolCall{Identity: id, Arguments: map[string]any{}}); err != nil || res.(map[string]any)["complete"].(bool) {
		t.Fatalf("expected 10-page cap complete=false, got %v err=%v", res, err)
	}
	// get_connected_account: authScheme fallback + status_reason + Get error.
	if _, err := find("get_connected_account").Handler(ctx, sdkmcp.ToolCall{Identity: id, Arguments: map[string]any{"connected_account_id": "ca_ok"}}); err != nil {
		t.Fatalf("get_connected_account ca_ok: %v", err)
	}
	if _, err := find("get_connected_account").Handler(ctx, sdkmcp.ToolCall{Identity: id, Arguments: map[string]any{"connected_account_id": "ca_get_err"}}); err == nil {
		t.Fatal("expected Get error")
	}
	// get_execution_log: explicit matching owner, ID mismatch, and query error.
	if _, err := find("get_execution_log").Handler(ctx, sdkmcp.ToolCall{Identity: id, Arguments: map[string]any{"log_id": "log_owned"}}); err != nil {
		t.Fatalf("expected log_owned to succeed, got %v", err)
	}
	// get_toolkit / get_tool / get_trigger_type with version options, delete_connected_account with revoke_on_delete, execute_tool Tools.Get error.
	_, _ = find("get_toolkit").Handler(ctx, sdkmcp.ToolCall{Identity: id, Arguments: map[string]any{"slug": "gmail", "version": "20261216_01"}})
	_, _ = find("get_tool").Handler(ctx, sdkmcp.ToolCall{Identity: id, Arguments: map[string]any{"tool_slug": "GMAIL_FETCH_EMAILS", "version": "20261216_01"}})
	_, _ = find("get_trigger_type").Handler(ctx, sdkmcp.ToolCall{Identity: id, Arguments: map[string]any{"slug": "T_OK", "toolkit_versions": "20261216_01"}})
	_, _ = find("delete_connected_account").Handler(ctx, sdkmcp.ToolCall{Identity: id, Arguments: map[string]any{"connected_account_id": "ca_ok", "revoke_on_delete": true}})
	modErrTool := Module(reg, WithAllowedTools("MISSING_TOOL"))
	for _, tl := range modErrTool.Tools {
		if tl.Name == "execute_tool" {
			if _, err := tl.Preview(ctx, sdkmcp.ToolCall{Identity: id, Arguments: map[string]any{"tool_slug": "MISSING_TOOL", "connected_account_id": "ca_ok"}}); err == nil {
				t.Fatal("expected Tools.Get error in execute_tool")
			}
		}
	}
	if _, err := find("get_execution_log").Handler(ctx, sdkmcp.ToolCall{Identity: id, Arguments: map[string]any{"log_id": "log_mismatch"}}); err == nil {
		t.Fatal("expected log ID mismatch error")
	}
	if _, err := find("get_execution_log").Handler(ctx, sdkmcp.ToolCall{Identity: id, Arguments: map[string]any{"log_id": "log_query_err"}}); err == nil {
		t.Fatal("expected log query error")
	}
	// create_connect_link: auth config ID mismatch + write error.
	if _, err := find("create_connect_link").Preview(ctx, sdkmcp.ToolCall{Identity: id, Arguments: map[string]any{"auth_config_id": "ac_mismatch"}}); err == nil {
		t.Fatal("expected auth_config ID mismatch error")
	}
	// update_connected_account: unchanged alias preview + write 500 error.
	if _, err := find("update_connected_account").Preview(ctx, sdkmcp.ToolCall{Identity: id, Arguments: map[string]any{"connected_account_id": "ca_ok", "alias": "Same"}}); err != nil {
		t.Fatalf("unchanged alias preview: %v", err)
	}
	if _, err := find("update_connected_account").Handler(ctx, sdkmcp.ToolCall{Identity: id, Arguments: map[string]any{"connected_account_id": "ca_ok", "alias": "New"}}); err == nil {
		t.Fatal("expected write 500 error")
	}
	// revoke_connected_account & delete_connected_account: write 500 error.
	if _, err := find("revoke_connected_account").Handler(ctx, sdkmcp.ToolCall{Identity: id, Arguments: map[string]any{"connected_account_id": "ca_ok"}}); err == nil {
		t.Fatal("expected revoke 500 error")
	}
	if _, err := find("delete_connected_account").Handler(ctx, sdkmcp.ToolCall{Identity: id, Arguments: map[string]any{"connected_account_id": "ca_ok"}}); err == nil {
		t.Fatal("expected delete 500 error")
	}
	// delete_trigger: missing connID, unowned connID, missing toolkit, and delete 500 error.
	for _, tid := range []string{"tr_no_conn", "tr_bad_conn", "tr_no_tk"} {
		if _, err := find("delete_trigger").Preview(ctx, sdkmcp.ToolCall{Identity: id, Arguments: map[string]any{"trigger_id": tid}}); err == nil {
			t.Fatalf("expected delete_trigger(%s) preview error", tid)
		}
	}
	if _, err := find("delete_trigger").Handler(ctx, sdkmcp.ToolCall{Identity: id, Arguments: map[string]any{"trigger_id": "tr_disabled"}}); err == nil {
		t.Fatal("expected delete_trigger 500 error")
	}
	// update_trigger: disabled trigger preview + write 500 error.
	if _, err := find("update_trigger").Preview(ctx, sdkmcp.ToolCall{Identity: id, Arguments: map[string]any{"trigger_id": "tr_disabled", "status": "enable"}}); err != nil {
		t.Fatalf("disabled trigger preview: %v", err)
	}
	if _, err := find("update_trigger").Handler(ctx, sdkmcp.ToolCall{Identity: id, Arguments: map[string]any{"trigger_id": "tr_disabled", "status": "enable"}}); err == nil {
		t.Fatal("expected update_trigger 500 error")
	}
	// upsert_trigger: fallback_reason response + preview GetType error + handler write error.
	if res, err := find("upsert_trigger").Handler(ctx, sdkmcp.ToolCall{Identity: id, Arguments: map[string]any{"trigger_slug": "T_OK", "connected_account_id": "ca_ok"}}); err != nil || res.(map[string]any)["fallback_reason"] == nil {
		t.Fatalf("expected fallback_reason, got %v err=%v", res, err)
	}
	if _, err := find("upsert_trigger").Preview(ctx, sdkmcp.ToolCall{Identity: id, Arguments: map[string]any{"trigger_slug": "T_ERR", "connected_account_id": "ca_ok"}}); err == nil {
		t.Fatal("expected GetType error")
	}
	if _, err := find("upsert_trigger").Handler(ctx, sdkmcp.ToolCall{Identity: id, Arguments: map[string]any{"trigger_slug": "T_ERR", "connected_account_id": "ca_ok"}}); err == nil {
		t.Fatal("expected UpsertInstance 500 error")
	}
	// execute_tool: account without toolkit service + Tools.Execute 500 error.
	if _, err := find("execute_tool").Preview(ctx, sdkmcp.ToolCall{Identity: id, Arguments: map[string]any{"tool_slug": "GMAIL_FETCH_EMAILS", "connected_account_id": "ca_no_tk"}}); err == nil {
		t.Fatal("expected unknown_account_service error")
	}
	if _, err := find("execute_tool").Handler(ctx, sdkmcp.ToolCall{Identity: id, Arguments: map[string]any{"tool_slug": "GMAIL_FETCH_EMAILS", "connected_account_id": "ca_ok"}}); err == nil {
		t.Fatal("expected Tools.Execute 500 error")
	}

	// 4. Exhaustive schema property type-mismatch sweep across every tool!
	for _, tl := range mod.Tools {
		if tl.Name == "list_accounts" {
			continue
		}
		var schema struct {
			Properties map[string]map[string]any `json:"properties"`
			Required   []string                  `json:"required"`
		}
		_ = json.Unmarshal(tl.InputSchema, &schema)
		base := map[string]any{}
		for _, req := range schema.Required {
			switch schema.Properties[req]["type"] {
			case "array":
				base[req] = []any{"v"}
			case "integer":
				base[req] = 1
			case "boolean":
				base[req] = true
			default:
				if req == "tool_slug" {
					base[req] = "GMAIL_FETCH_EMAILS"
				} else {
					base[req] = "v"
				}
			}
		}
		for prop, def := range schema.Properties {
			if prop == "account" {
				continue
			}
			args := make(map[string]any, len(base)+1)
			for k, v := range base {
				args[k] = v
			}
			switch def["type"] {
			case "string":
				args[prop] = 12345
			case "integer":
				args[prop] = "not-an-int"
			case "boolean":
				args[prop] = "not-a-bool"
			case "array":
				args[prop] = 12345
			case "object":
				args[prop] = "not-an-obj"
			}
			_, _ = tl.Handler(ctx, sdkmcp.ToolCall{Identity: id, Arguments: args})
			if tl.Preview != nil {
				_, _ = tl.Preview(ctx, sdkmcp.ToolCall{Identity: id, Arguments: args})
			}
		}
	}
}
