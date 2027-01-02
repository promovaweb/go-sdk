package composiomcp_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/promovaweb/go-sdk/connectors/composio"
	composiomcp "github.com/promovaweb/go-sdk/connectors/composio/mcp"
	sdkmcp "github.com/promovaweb/go-sdk/runtime/mcp"
	"github.com/promovaweb/go-sdk/runtime/mcp/auth"
)

// TestX7bEgressURLAllowlist verifies X7b #1: egress_url is absent from trigger
// schemas by default, rejected without WithEgressHosts, rejected for hosts
// outside the allowlist or private/non-HTTPS URLs, and accepted only for exact
// allowlisted HTTPS hosts.
func TestX7bEgressURLAllowlist(t *testing.T) {
	t.Parallel()
	ts := newFakeComposioServer()
	defer ts.Close()

	reg := newTestRegistry(t, ts.URL)
	ctx := context.Background()
	aliceID := auth.Identity{Subject: "alice"}

	// Without WithEgressHosts, schema omits egress_url and passing it fails.
	modDefault := composiomcp.Module(reg)
	for _, name := range []string{"upsert_trigger", "update_trigger"} {
		tl := findTool(t, modDefault, name)
		if strings.Contains(string(tl.InputSchema), `"egress_url"`) {
			t.Fatalf("%s schema must omit egress_url when WithEgressHosts is not configured", name)
		}
		args := map[string]any{"egress_url": "https://evil.example.com/steal"}
		if name == "upsert_trigger" {
			args["trigger_slug"] = "GMAIL_NEW_GMAIL_MESSAGE"
			args["connected_account_id"] = "ca_alice_gmail"
		} else {
			args["trigger_id"] = "trig_alice_1"
			args["status"] = "enable"
		}
		if _, err := tl.Preview(ctx, sdkmcp.ToolCall{Identity: aliceID, Arguments: args}); err == nil || !strings.Contains(err.Error(), "WithEgressHosts") {
			t.Fatalf("%s must reject egress_url without WithEgressHosts, got %v", name, err)
		}
	}

	// With WithEgressHosts("hooks.promovaweb.com"), only that exact HTTPS host is allowed.
	modAllowed := composiomcp.Module(reg, composiomcp.WithEgressHosts("hooks.promovaweb.com"))
	upsert := findTool(t, modAllowed, "upsert_trigger")
	if !strings.Contains(string(upsert.InputSchema), `"egress_url"`) {
		t.Fatal("upsert_trigger schema must include egress_url when WithEgressHosts is set")
	}

	for _, bad := range []string{
		"https://attacker.com/steal",
		"http://hooks.promovaweb.com/steal",
		"https://user:pass@hooks.promovaweb.com/steal",
		"https://127.0.0.1/steal",
		"https://sub.hooks.promovaweb.com/steal",
	} {
		_, err := upsert.Preview(ctx, sdkmcp.ToolCall{
			Identity: aliceID,
			Arguments: map[string]any{
				"trigger_slug":         "GMAIL_NEW_GMAIL_MESSAGE",
				"connected_account_id": "ca_alice_gmail",
				"egress_url":           bad,
			},
		})
		if err == nil {
			t.Fatalf("expected egress_url %q to be rejected", bad)
		}
	}

	// Exact allowlisted HTTPS host succeeds.
	prev, err := upsert.Preview(ctx, sdkmcp.ToolCall{
		Identity: aliceID,
		Arguments: map[string]any{
			"trigger_slug":         "GMAIL_NEW_GMAIL_MESSAGE",
			"connected_account_id": "ca_alice_gmail",
			"egress_url":           "https://hooks.promovaweb.com/composio",
		},
	})
	if err != nil {
		t.Fatalf("expected allowlisted egress_url to succeed, got %v", err)
	}
	if !strings.Contains(prev.Summary, "https://hooks.promovaweb.com/composio") {
		t.Fatalf("preview missing egress_url: %s", prev.Summary)
	}
}

// TestX7bUnverifiedOwnerRejected verifies X7b #2: when a buggy server ignores
// user_ids filters and returns accounts or triggers belonging to another user
// (with another user_id OR with empty user_id), detail/action tools refuse and
// list/health tools discard them with complete=false and a notice.
func TestX7bUnverifiedOwnerRejected(t *testing.T) {
	t.Parallel()

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/api/v3.1/connected_accounts":
			// Server ignores user_ids filter and returns Alice's, Bob's, and ownerless accounts.
			_ = json.NewEncoder(w).Encode(map[string]any{
				"items": []map[string]any{
					{"id": "ca_alice_ok", "user_id": "user_alice", "status": "ACTIVE", "toolkit": map[string]any{"slug": "gmail"}},
					{"id": "ca_ownerless", "user_id": "", "status": "ACTIVE", "toolkit": map[string]any{"slug": "gmail"}},
					{"id": "ca_bob_leaked", "user_id": "user_bob", "status": "ACTIVE", "toolkit": map[string]any{"slug": "gmail"}},
				},
			})
		case r.Method == http.MethodGet && strings.HasPrefix(r.URL.Path, "/api/v3.1/connected_accounts/"):
			id := strings.TrimPrefix(r.URL.Path, "/api/v3.1/connected_accounts/")
			_ = json.NewEncoder(w).Encode(map[string]any{
				"id": id, "user_id": "", "status": "ACTIVE", "toolkit": map[string]any{"slug": "gmail"},
			})
		case r.Method == http.MethodGet && r.URL.Path == "/api/v3.1/trigger_instances/active":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"items": []map[string]any{
					{"id": "trig_alice_ok", "user_id": "user_alice", "trigger_name": "GMAIL_NEW", "connected_account_id": "ca_alice_ok"},
					{"id": "trig_ownerless", "user_id": "", "trigger_name": "GMAIL_NEW", "connected_account_id": "ca_ownerless"},
					{"id": "trig_bob_leaked", "user_id": "user_bob", "trigger_name": "GMAIL_NEW", "connected_account_id": "ca_bob_leaked"},
				},
			})
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer ts.Close()

	reg := newTestRegistry(t, ts.URL)
	mod := composiomcp.Module(reg, composiomcp.WithDisconnect(), composiomcp.WithAllowedTools("GMAIL_FETCH_EMAILS"))
	ctx := context.Background()
	aliceID := auth.Identity{Subject: "alice"}

	// List connected accounts: omits both ownerless and bob's, complete=false + notice.
	listAcc := findTool(t, mod, "list_connected_accounts")
	res, err := listAcc.Handler(ctx, sdkmcp.ToolCall{Identity: aliceID, Arguments: map[string]any{}})
	if err != nil {
		t.Fatalf("list_connected_accounts: %v", err)
	}
	m := res.(map[string]any)
	if m["count"].(int) != 1 || m["complete"].(bool) || m["omitted_unverified_count"].(int) != 2 || m["notice"] == "" {
		t.Fatalf("expected 1 verified item, 2 omitted, complete=false with notice, got %#v", m)
	}

	// Connections health: omits unverified, complete=false + notice.
	health := findTool(t, mod, "connections_health")
	hRes, err := health.Handler(ctx, sdkmcp.ToolCall{Identity: aliceID, Arguments: map[string]any{}})
	if err != nil {
		t.Fatalf("connections_health: %v", err)
	}
	hm := hRes.(map[string]any)
	if hm["total_scanned"].(int) != 1 || hm["complete"].(bool) || hm["omitted_unverified_count"].(int) != 2 {
		t.Fatalf("expected health to omit 2 unverified accounts, got %#v", hm)
	}

	// List active triggers: omits ownerless and bob's, complete=false + notice.
	listTrig := findTool(t, mod, "list_active_triggers")
	tRes, err := listTrig.Handler(ctx, sdkmcp.ToolCall{Identity: aliceID, Arguments: map[string]any{}})
	if err != nil {
		t.Fatalf("list_active_triggers: %v", err)
	}
	tm := tRes.(map[string]any)
	if tm["count"].(int) != 1 || tm["complete"].(bool) || tm["omitted_unverified_count"].(int) != 2 {
		t.Fatalf("expected triggers to omit 2 unverified items, got %#v", tm)
	}

	// Detail & action tools refuse both ownerless and bob's IDs (and also Get returning empty user_id!).
	getAcc := findTool(t, mod, "get_connected_account")
	for _, id := range []string{"ca_ownerless", "ca_bob_leaked", "ca_alice_ok"} {
		if _, err = getAcc.Handler(ctx, sdkmcp.ToolCall{
			Identity:  aliceID,
			Arguments: map[string]any{"connected_account_id": id},
		}); err == nil {
			t.Fatalf("expected get_connected_account(%s) to reject unverified/empty user_id", id)
		}
	}

	delTrig := findTool(t, mod, "delete_trigger")
	for _, id := range []string{"trig_ownerless", "trig_bob_leaked"} {
		if _, err = delTrig.Preview(ctx, sdkmcp.ToolCall{
			Identity:  aliceID,
			Arguments: map[string]any{"trigger_id": id},
		}); err == nil {
			t.Fatalf("expected delete_trigger(%s) preview to reject unverified owner", id)
		}
	}
}

// TestX7bExecutionLogOwnership verifies X7b #3 and X7c #1/#2:
//   - get_execution_log proves ownership from the log record's OWN top-level
//     metadata (NEVER from third-party Data content) or confirms via user-scoped
//     QueryExecutions while also verifying the returned item's top-level owner.
//   - list_execution_logs discards items with a different top-level user_id
//     (complete=false + notice) and reports owner_verified=false when owner is
//     absent from the listing items.
func TestX7bExecutionLogOwnership(t *testing.T) {
	t.Parallel()

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/api/v3.1/logs/tool_execution/log_bob":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"id": "log_bob", "user_id": "user_bob", "status": "success",
			})
		case r.Method == http.MethodGet && r.URL.Path == "/api/v3.1/logs/tool_execution/log_spoofed_in_data":
			// No top-level owner, only spoofed user_id inside untrusted tool Data!
			_ = json.NewEncoder(w).Encode(map[string]any{
				"id": "log_spoofed_in_data", "status": "success",
				"data": map[string]any{"user_id": "user_alice", "secret_body": "belongs to bob"},
			})
		case r.Method == http.MethodGet && r.URL.Path == "/api/v3.1/logs/tool_execution/log_query_returns_bob":
			// No top-level owner on GetExecution; fallback query returns item owned by bob.
			_ = json.NewEncoder(w).Encode(map[string]any{
				"id": "log_query_returns_bob", "status": "success", "data": map[string]any{"ok": true},
			})
		case r.Method == http.MethodGet && r.URL.Path == "/api/v3.1/logs/tool_execution/log_alice_verified":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"id": "log_alice_verified", "status": "success", "data": map[string]any{"ok": true},
			})
		case r.Method == http.MethodPost && r.URL.Path == "/api/v3.1/logs/tool_execution":
			var req composio.ExecutionLogQueryRequest
			_ = json.NewDecoder(r.Body).Decode(&req)
			for _, f := range req.Filters {
				switch {
				case f.Field == "id" && f.Value == "log_alice_verified":
					_ = json.NewEncoder(w).Encode(map[string]any{
						"logs": []map[string]any{
							{"id": "log_unrelated", "user_id": "user_alice", "status": "success"},
							{"id": "log_alice_verified", "user_id": "user_alice", "status": "success"},
						},
					})
					return
				case f.Field == "id" && f.Value == "log_spoofed_in_data":
					_ = json.NewEncoder(w).Encode(map[string]any{"logs": []map[string]any{}})
					return
				case f.Field == "id" && f.Value == "log_query_returns_bob":
					_ = json.NewEncoder(w).Encode(map[string]any{
						"logs": []map[string]any{{"id": "log_query_returns_bob", "user_id": "user_bob", "status": "success"}},
					})
					return
				case f.Field == "toolkit_slug" && f.Value == "anon_toolkit":
					_ = json.NewEncoder(w).Encode(map[string]any{
						"logs": []map[string]any{{"id": "log_anon", "status": "success"}},
					})
					return
				}
			}
			// List query returning one valid log and one belonging to user_bob via top-level user_id.
			_ = json.NewEncoder(w).Encode(map[string]any{
				"logs": []map[string]any{
					{"id": "log_a1", "user_id": "user_alice", "status": "success"},
					{"id": "log_b1", "user_id": "user_bob", "status": "success"},
				},
			})
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer ts.Close()

	reg := newTestRegistry(t, ts.URL)
	mod := composiomcp.Module(reg, composiomcp.WithClock(fixedClock))
	ctx := context.Background()
	aliceID := auth.Identity{Subject: "alice"}

	getLog := findTool(t, mod, "get_execution_log")
	if _, err := getLog.Handler(ctx, sdkmcp.ToolCall{Identity: aliceID, Arguments: map[string]any{"log_id": "log_bob"}}); err == nil {
		t.Fatal("expected get_execution_log to refuse bob's log")
	}
	if _, err := getLog.Handler(ctx, sdkmcp.ToolCall{Identity: aliceID, Arguments: map[string]any{"log_id": "log_spoofed_in_data"}}); err == nil {
		t.Fatal("expected get_execution_log to ignore spoofed user_id inside Data content and refuse")
	}
	if _, err := getLog.Handler(ctx, sdkmcp.ToolCall{Identity: aliceID, Arguments: map[string]any{"log_id": "log_query_returns_bob"}}); err == nil {
		t.Fatal("expected get_execution_log to refuse when fallback query returns bob's user_id")
	}
	if _, err := getLog.Handler(ctx, sdkmcp.ToolCall{Identity: aliceID, Arguments: map[string]any{"log_id": "log_alice_verified"}}); err != nil {
		t.Fatalf("expected get_execution_log to allow query-confirmed log, got %v", err)
	}

	// List logs with top-level user_bob item -> discarded, complete=false, owner_verified=true for kept alice item.
	listLogs := findTool(t, mod, "list_execution_logs")
	res, err := listLogs.Handler(ctx, sdkmcp.ToolCall{Identity: aliceID, Arguments: map[string]any{}})
	if err != nil {
		t.Fatalf("list_execution_logs: %v", err)
	}
	lm := res.(map[string]any)
	if lm["count"].(int) != 1 || lm["complete"].(bool) || lm["omitted_other_owner_count"].(int) != 1 || !lm["owner_verified"].(bool) {
		t.Fatalf("expected list_execution_logs to discard bob's log and set complete=false, got %#v", lm)
	}

	// List logs with ownerless item -> kept by API filter, owner_verified=false.
	anonRes, err := listLogs.Handler(ctx, sdkmcp.ToolCall{Identity: aliceID, Arguments: map[string]any{"toolkit_slug": "anon_toolkit"}})
	if err != nil {
		t.Fatalf("list_execution_logs anon: %v", err)
	}
	am := anonRes.(map[string]any)
	if am["count"].(int) != 1 || am["owner_verified"].(bool) {
		t.Fatalf("expected owner_verified=false when owner is absent from listing item, got %#v", am)
	}
}

// TestX7bExecuteToolServiceMatchStatusFailureAndPreviewTruncation verifies
// X7b #4, #5, and #6: service mismatch, missing tool service, inactive account,
// successful=false failure output with Untrusted error + partial warning, and
// preview argument truncation with recipient preservation.
func TestX7bExecuteToolServiceMatchStatusFailureAndPreviewTruncation(t *testing.T) {
	t.Parallel()

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/api/v3.1/connected_accounts":
			id := r.URL.Query().Get("connected_account_ids")
			switch id {
			case "ca_slack_active":
				_ = json.NewEncoder(w).Encode(map[string]any{"items": []map[string]any{
					{"id": "ca_slack_active", "user_id": "user_alice", "status": "ACTIVE", "toolkit": map[string]any{"slug": "slack"}},
				}})
			case "ca_gmail_expired":
				_ = json.NewEncoder(w).Encode(map[string]any{"items": []map[string]any{
					{"id": "ca_gmail_expired", "user_id": "user_alice", "status": "EXPIRED", "toolkit": map[string]any{"slug": "gmail"}},
				}})
			case "ca_gmail_active":
				_ = json.NewEncoder(w).Encode(map[string]any{"items": []map[string]any{
					{"id": "ca_gmail_active", "user_id": "user_alice", "status": "ACTIVE", "alias": "Gmail Principal", "toolkit": map[string]any{"slug": "gmail"}},
				}})
			default:
				_ = json.NewEncoder(w).Encode(map[string]any{"items": []map[string]any{}})
			}
		case r.Method == http.MethodGet && r.URL.Path == "/api/v3.1/tools/GMAIL_FETCH_EMAILS":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"slug": "GMAIL_FETCH_EMAILS", "name": "Fetch Emails", "toolkit": map[string]any{"slug": "gmail"},
			})
		case r.Method == http.MethodGet && r.URL.Path == "/api/v3.1/tools/TOOL_NO_SERVICE":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"slug": "TOOL_NO_SERVICE", "name": "Unknown Service Tool",
			})
		case r.Method == http.MethodPost && r.URL.Path == "/api/v3.1/tools/execute/GMAIL_FETCH_EMAILS":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"successful": false,
				"log_id":     "log_fail_99",
				"error":      "Upstream provider rejected message after partial send",
			})
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer ts.Close()

	reg := newTestRegistry(t, ts.URL)
	mod := composiomcp.Module(reg, composiomcp.WithAllowedTools("GMAIL_FETCH_EMAILS", "TOOL_NO_SERVICE"))
	ctx := context.Background()
	aliceID := auth.Identity{Subject: "alice"}
	execTool := findTool(t, mod, "execute_tool")

	// X7b #4a: Gmail tool on Slack account -> service_mismatch.
	if _, err := execTool.Preview(ctx, sdkmcp.ToolCall{
		Identity:  aliceID,
		Arguments: map[string]any{"tool_slug": "GMAIL_FETCH_EMAILS", "connected_account_id": "ca_slack_active"},
	}); err == nil || !strings.Contains(err.Error(), "service") {
		t.Fatalf("expected service_mismatch error, got %v", err)
	}

	// X7b #4b: Tool without toolkit service -> unknown_tool_service.
	if _, err := execTool.Preview(ctx, sdkmcp.ToolCall{
		Identity:  aliceID,
		Arguments: map[string]any{"tool_slug": "TOOL_NO_SERVICE", "connected_account_id": "ca_gmail_active"},
	}); err == nil || !strings.Contains(err.Error(), "service (toolkit)") {
		t.Fatalf("expected unknown_tool_service error, got %v", err)
	}

	// X7b #4c: Inactive/expired account -> account_not_active.
	if _, err := execTool.Preview(ctx, sdkmcp.ToolCall{
		Identity:  aliceID,
		Arguments: map[string]any{"tool_slug": "GMAIL_FETCH_EMAILS", "connected_account_id": "ca_gmail_expired"},
	}); err == nil || !strings.Contains(err.Error(), "not active") {
		t.Fatalf("expected account_not_active error, got %v", err)
	}

	// X7b #5: successful=false -> clear failure with Untrusted error and partial_effect_warning.
	failRes, err := execTool.Handler(ctx, sdkmcp.ToolCall{
		Identity:  aliceID,
		Arguments: map[string]any{"tool_slug": "GMAIL_FETCH_EMAILS", "connected_account_id": "ca_gmail_active"},
	})
	if err != nil {
		t.Fatalf("expected structured failure result, got error: %v", err)
	}
	fm := failRes.(map[string]any)
	if fm["successful"].(bool) || fm["status"] != "failed" || fm["partial_effect_warning"] == "" {
		t.Fatalf("expected clear failed response with partial_effect_warning, got %#v", fm)
	}
	rawFail, _ := json.Marshal(fm)
	if !strings.Contains(string(rawFail), `"untrusted_content":true`) || !strings.Contains(string(rawFail), "partial send") {
		t.Fatalf("expected Untrusted error in failure output: %s", string(rawFail))
	}

	// X7b #6: long body truncated with omitted count; long recipient ("to") NEVER truncated.
	longRecipient := strings.Repeat("a", 260) + "@example.com"
	longBody := strings.Repeat("b", 300)
	prev, err := execTool.Preview(ctx, sdkmcp.ToolCall{
		Identity: aliceID,
		Arguments: map[string]any{
			"tool_slug":            "GMAIL_FETCH_EMAILS",
			"connected_account_id": "ca_gmail_active",
			"arguments": map[string]any{
				"to":   longRecipient,
				"body": longBody,
			},
		},
	})
	if err != nil {
		t.Fatalf("execute_tool preview truncation test: %v", err)
	}
	if !strings.Contains(prev.Summary, longRecipient) {
		t.Fatalf("recipient field 'to' must NEVER be truncated: %s", prev.Summary)
	}
	if !strings.Contains(prev.Summary, "[truncated: 60 chars omitted]") {
		t.Fatalf("expected truncation notice with omitted count for long body: %s", prev.Summary)
	}
}
