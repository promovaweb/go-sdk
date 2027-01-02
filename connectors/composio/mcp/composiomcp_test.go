package composiomcp_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/promovaweb/go-sdk/connectors/composio"
	composiomcp "github.com/promovaweb/go-sdk/connectors/composio/mcp"
	sdkmcp "github.com/promovaweb/go-sdk/runtime/mcp"
	"github.com/promovaweb/go-sdk/runtime/mcp/auth"
	"github.com/promovaweb/go-sdk/runtime/mcp/mcptest"
)

// newFakeComposioServer returns an httptest.Server implementing a deterministic
// fake Composio Platform API v3.1 server for testing MCP tools.
func newFakeComposioServer() *httptest.Server {
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		p := r.URL.Path
		q := r.URL.Query()

		switch {
		case r.Method == http.MethodGet && p == "/api/v3.1/connected_accounts":
			userFilter := q.Get("user_ids")
			idFilter := q.Get("connected_account_ids")
			all := []map[string]any{
				{
					"id":          "ca_alice_gmail",
					"user_id":     "user_alice",
					"alias":       "Gmail Comercial",
					"status":      "ACTIVE",
					"is_disabled": false,
					"toolkit":     map[string]any{"slug": "gmail"},
					"auth_config": map[string]any{"id": "ac_gmail", "auth_scheme": "OAUTH2", "is_composio_managed": true},
					"state":       map[string]any{"authScheme": "OAUTH2", "val": map[string]any{"access_token": "ya29.secret_alice_tok"}},
					"data":        map[string]any{"access_token": "ya29.secret_alice_tok", "refresh_token": "1//secret_refresh"},
					"created_at":  "2027-01-01T10:00:00Z",
					"updated_at":  "2027-01-01T10:00:00Z",
				},
				{
					"id":            "ca_alice_slack",
					"user_id":       "user_alice",
					"alias":         "Slack Equipe",
					"status":        "EXPIRED",
					"status_reason": "Token expired at provider",
					"is_disabled":   false,
					"toolkit":       map[string]any{"slug": "slack"},
					"auth_config":   map[string]any{"id": "ac_slack", "auth_scheme": "OAUTH2", "is_composio_managed": true},
					"created_at":    "2027-01-01T09:00:00Z",
					"updated_at":    "2027-01-01T11:00:00Z",
				},
				{
					"id":          "ca_alice_pending",
					"user_id":     "user_alice",
					"alias":       "Notion Novo",
					"status":      "INITIATED",
					"is_disabled": false,
					"toolkit":     map[string]any{"slug": "notion"},
					"auth_config": map[string]any{"id": "ac_notion", "auth_scheme": "OAUTH2", "is_composio_managed": true},
					"created_at":  "2027-01-01T11:30:00Z",
					"updated_at":  "2027-01-01T11:30:00Z",
				},
				{
					"id":          "ca_bob_gmail",
					"user_id":     "user_bob",
					"alias":       "Gmail do Bob",
					"status":      "ACTIVE",
					"is_disabled": false,
					"toolkit":     map[string]any{"slug": "gmail"},
					"auth_config": map[string]any{"id": "ac_gmail", "auth_scheme": "OAUTH2", "is_composio_managed": true},
					"data":        map[string]any{"access_token": "ya29.secret_bob_tok"},
					"created_at":  "2027-01-01T08:00:00Z",
					"updated_at":  "2027-01-01T08:00:00Z",
				},
			}
			filtered := make([]map[string]any, 0, len(all))
			for _, item := range all {
				if userFilter != "" && item["user_id"] != userFilter {
					continue
				}
				if idFilter != "" && item["id"] != idFilter {
					continue
				}
				filtered = append(filtered, item)
			}
			_ = json.NewEncoder(w).Encode(map[string]any{"items": filtered, "next_cursor": ""})

		case r.Method == http.MethodGet && strings.HasPrefix(p, "/api/v3.1/connected_accounts/"):
			id := strings.TrimPrefix(p, "/api/v3.1/connected_accounts/")
			switch id {
			case "ca_alice_gmail":
				_ = json.NewEncoder(w).Encode(map[string]any{
					"id":               "ca_alice_gmail",
					"user_id":          "user_alice",
					"alias":            "Gmail Comercial",
					"status":           "ACTIVE",
					"is_disabled":      false,
					"toolkit":          map[string]any{"slug": "gmail"},
					"auth_config":      map[string]any{"id": "ac_gmail", "auth_scheme": "OAUTH2", "is_composio_managed": true},
					"state":            map[string]any{"authScheme": "OAUTH2", "val": map[string]any{"access_token": "ya29.secret_alice_tok"}},
					"data":             map[string]any{"access_token": "ya29.secret_alice_tok"},
					"params":           map[string]any{"client_secret": "cs_secret_val"},
					"requested_scopes": []string{"https://www.googleapis.com/auth/gmail.readonly"},
					"created_at":       "2027-01-01T10:00:00Z",
					"updated_at":       "2027-01-01T10:00:00Z",
				})
			case "ca_bob_gmail":
				_ = json.NewEncoder(w).Encode(map[string]any{
					"id":      "ca_bob_gmail",
					"user_id": "user_bob",
					"alias":   "Gmail do Bob",
					"status":  "ACTIVE",
					"toolkit": map[string]any{"slug": "gmail"},
				})
			default:
				w.WriteHeader(http.StatusNotFound)
				_ = json.NewEncoder(w).Encode(map[string]any{"error": map[string]any{"message": "not found", "code": "not_found"}})
			}

		case r.Method == http.MethodPost && p == "/api/v3.1/connected_accounts/link":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"connected_account_id": "ca_new_123",
				"redirect_url":         "https://connect.composio.dev/link/ln_abc",
				"expires_at":           "2027-01-01T15:00:00Z",
				"link_token":           "lt_super_secret_token_never_expose",
			})

		case r.Method == http.MethodPatch && strings.HasPrefix(p, "/api/v3.1/connected_accounts/"):
			id := strings.TrimPrefix(p, "/api/v3.1/connected_accounts/")
			_ = json.NewEncoder(w).Encode(map[string]any{"id": id, "status": "ACTIVE", "success": true})

		case r.Method == http.MethodPost && strings.HasSuffix(p, "/revoke"):
			_ = json.NewEncoder(w).Encode(map[string]any{
				"connected_account": map[string]any{"id": "ca_alice_gmail", "status": "REVOKED"},
				"revoked_tokens":    []string{"access_token", "refresh_token"},
			})

		case r.Method == http.MethodDelete && strings.HasPrefix(p, "/api/v3.1/connected_accounts/"):
			_ = json.NewEncoder(w).Encode(map[string]any{"success": true, "revoke_job_id": "job_rev_1"})

		case r.Method == http.MethodGet && p == "/api/v3.1/toolkits":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"items": []map[string]any{
					{
						"slug":                          "gmail",
						"name":                          "Gmail",
						"auth_schemes":                  []string{"OAUTH2"},
						"composio_managed_auth_schemes": []string{"OAUTH2"},
						"no_auth":                       false,
						"type":                          "native",
						"toolkit_type":                  "api",
						"meta":                          map[string]any{"description": "Email service by Google"},
					},
				},
				"next_cursor": "",
			})

		case r.Method == http.MethodGet && p == "/api/v3.1/toolkits/categories":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"items": []map[string]any{{"id": "email", "name": "Email"}},
			})

		case r.Method == http.MethodGet && p == "/api/v3.1/toolkits/changelog":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"items": []map[string]any{{"slug": "gmail", "display_name": "Gmail", "versions": []map[string]any{{"version": "20261216_01"}}}},
			})

		case r.Method == http.MethodPost && p == "/api/v3.1/toolkits/multi":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"items": []map[string]any{{"slug": "gmail", "name": "Gmail", "auth_schemes": []string{"OAUTH2"}}},
			})

		case r.Method == http.MethodGet && strings.HasSuffix(p, "/scopes/grant_context"):
			_ = json.NewEncoder(w).Encode(map[string]any{
				"auth_scheme":              "OAUTH2",
				"toolkit_version":          "20261216_01",
				"default_grant_context":    map[string]any{"account_type": "personal"},
				"grant_context_dimensions": []map[string]any{},
			})

		case r.Method == http.MethodGet && strings.HasSuffix(p, "/scopes"):
			_ = json.NewEncoder(w).Encode(map[string]any{
				"auth_scheme":     "OAUTH2",
				"toolkit_version": "20261216_01",
				"scopes":          []map[string]any{{"scope": "gmail.readonly"}},
			})

		case r.Method == http.MethodPost && strings.HasSuffix(p, "/scopes/coverage"):
			_ = json.NewEncoder(w).Encode(map[string]any{
				"auth_scheme":             "OAUTH2",
				"toolkit_version":         "20261216_01",
				"covered_tools":           []string{"GMAIL_FETCH_EMAILS"},
				"partially_covered_tools": []map[string]any{},
			})

		case r.Method == http.MethodPost && strings.HasSuffix(p, "/scopes/recommended"):
			_ = json.NewEncoder(w).Encode(map[string]any{
				"auth_scheme":     "OAUTH2",
				"toolkit_version": "20261216_01",
				"scopes":          map[string]any{"required": []string{"gmail.readonly"}},
			})

		case r.Method == http.MethodGet && strings.HasPrefix(p, "/api/v3.1/toolkits/"):
			slug := strings.TrimPrefix(p, "/api/v3.1/toolkits/")
			_ = json.NewEncoder(w).Encode(map[string]any{
				"slug":                          slug,
				"name":                          "Gmail",
				"enabled":                       true,
				"composio_managed_auth_schemes": []string{"OAUTH2"},
				"docs_url":                      "https://developers.google.com/gmail/api",
				"auth_guide_url":                "https://docs.composio.dev/toolkits/gmail",
				"meta":                          map[string]any{"description": "Email service by Google"},
			})

		case r.Method == http.MethodGet && p == "/api/v3.1/tools":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"items": []map[string]any{
					{
						"slug":        "GMAIL_FETCH_EMAILS",
						"name":        "Fetch Emails",
						"description": "List recent emails from Gmail.",
						"toolkit":     map[string]any{"slug": "gmail", "name": "Gmail"},
						"scopes":      []string{"gmail.readonly"},
						"tags":        []string{"read"},
						"version":     "20261216_01",
					},
				},
			})

		case r.Method == http.MethodGet && p == "/api/v3.1/tools/enum":
			_ = json.NewEncoder(w).Encode([]string{"GMAIL_FETCH_EMAILS", "GMAIL_SEND_EMAIL", "SLACK_LIST_CHANNELS"})

		case r.Method == http.MethodPost && strings.HasPrefix(p, "/api/v3.1/tools/execute/"):
			_ = json.NewEncoder(w).Encode(map[string]any{
				"successful": true,
				"log_id":     "log_exec_1",
				"data": map[string]any{
					"messages":     []any{"Hello from Gmail"},
					"access_token": "ya29.must_not_leak",
					"api_key":      "sk_live_must_not_leak",
				},
			})

		case r.Method == http.MethodGet && strings.HasPrefix(p, "/api/v3.1/tools/"):
			slug := strings.TrimPrefix(p, "/api/v3.1/tools/")
			_ = json.NewEncoder(w).Encode(map[string]any{
				"slug":               slug,
				"name":               "Fetch Emails",
				"description":        "List recent emails from Gmail.",
				"human_description":  "Reads inbox messages.",
				"toolkit":            map[string]any{"slug": "gmail", "name": "Gmail"},
				"version":            "20261216_01",
				"available_versions": []string{"20261216_01"},
				"scopes":             []string{"gmail.readonly"},
				"tags":               []string{"read"},
				"input_parameters":   map[string]any{"type": "object", "properties": map[string]any{"max_results": map[string]any{"type": "integer"}}},
				"output_parameters":  map[string]any{"type": "object"},
			})

		case r.Method == http.MethodPost && p == "/api/v3.1/logs/tool_execution":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"logs": []map[string]any{
					{
						"id":        "log_1",
						"user_id":   "user_alice",
						"type":      "tool.execution",
						"status":    "success",
						"level":     "info",
						"timestamp": "2027-01-01T12:00:00Z",
						"message":   "Executed GMAIL_FETCH_EMAILS",
						"metadata":  map[string]any{"auth_config_id": "ac_gmail", "session_id": "sess_1"},
					},
					{
						"id":        "log_2",
						"type":      "tool.execution",
						"status":    "failed",
						"level":     "error",
						"timestamp": "2027-01-01T12:05:00Z",
						"message":   "Provider rate limit",
					},
				},
				"next_cursor": "",
			})

		case r.Method == http.MethodGet && strings.HasPrefix(p, "/api/v3.1/logs/tool_execution/"):
			id := strings.TrimPrefix(p, "/api/v3.1/logs/tool_execution/")
			_ = json.NewEncoder(w).Encode(map[string]any{
				"id":        id,
				"type":      "tool.execution",
				"status":    "success",
				"level":     "info",
				"timestamp": "2027-01-01T12:00:00Z",
				"message":   "Completed with redirect https://connect.composio.dev/link/ln_1?token=secret_tok",
				"metadata":  map[string]any{"auth_config_id": "ac_gmail"},
				"data": map[string]any{
					"tool_slug":    "GMAIL_FETCH_EMAILS",
					"access_token": "ya29.super_secret",
					"redirect_url": "https://connect.composio.dev/secret_connect_link",
				},
				"metrics": map[string]any{"duration_ms": 120},
			})

		case r.Method == http.MethodGet && p == "/api/v3.1/trigger_instances/active":
			userFilter := q.Get("user_ids")
			idFilter := q.Get("trigger_ids")
			all := []map[string]any{
				{
					"id":                   "trig_alice_1",
					"user_id":              "user_alice",
					"trigger_name":         "GMAIL_NEW_GMAIL_MESSAGE",
					"connected_account_id": "ca_alice_gmail",
					"type":                 "poll",
					"polling_interval":     5,
					"version":              "20261216_01",
					"updated_at":           "2027-01-01T12:00:00Z",
					"state":                map[string]any{"internal_token": "must_not_expose"},
				},
				{
					"id":                   "trig_bob_1",
					"user_id":              "user_bob",
					"trigger_name":         "GMAIL_NEW_GMAIL_MESSAGE",
					"connected_account_id": "ca_bob_gmail",
					"type":                 "poll",
					"polling_interval":     5,
					"version":              "20261216_01",
					"updated_at":           "2027-01-01T12:00:00Z",
				},
			}
			filtered := make([]map[string]any, 0, len(all))
			for _, item := range all {
				if userFilter != "" && item["user_id"] != userFilter {
					continue
				}
				if idFilter != "" && item["id"] != idFilter {
					continue
				}
				filtered = append(filtered, item)
			}
			_ = json.NewEncoder(w).Encode(map[string]any{"items": filtered, "next_cursor": ""})

		case r.Method == http.MethodGet && p == "/api/v3.1/triggers_types":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"items": []map[string]any{
					{
						"slug":        "GMAIL_NEW_GMAIL_MESSAGE",
						"name":        "New Gmail Message",
						"description": "Triggers when a new Gmail message arrives.",
						"toolkit":     map[string]any{"slug": "gmail", "name": "Gmail"},
						"types":       []string{"poll"},
						"version":     "20261216_01",
					},
				},
			})

		case r.Method == http.MethodGet && p == "/api/v3.1/triggers_types/list/enum":
			_ = json.NewEncoder(w).Encode([]string{"GMAIL_NEW_GMAIL_MESSAGE", "SLACK_NEW_MESSAGE"})

		case r.Method == http.MethodGet && strings.HasPrefix(p, "/api/v3.1/triggers_types/"):
			slug := strings.TrimPrefix(p, "/api/v3.1/triggers_types/")
			_ = json.NewEncoder(w).Encode(map[string]any{
				"slug":         slug,
				"name":         "New Gmail Message",
				"description":  "Triggers when a new Gmail message arrives.",
				"instructions": "Connect Gmail first.",
				"toolkit":      map[string]any{"slug": "gmail", "name": "Gmail"},
				"types":        []string{"poll"},
				"version":      "20261216_01",
				"config":       map[string]any{"type": "object"},
				"payload":      map[string]any{"type": "object"},
			})

		case r.Method == http.MethodPost && strings.HasPrefix(p, "/api/v3.1/trigger_instances/") && strings.HasSuffix(p, "/upsert"):
			_ = json.NewEncoder(w).Encode(map[string]any{
				"trigger_id":       "trig_alice_1",
				"type":             "poll",
				"polling_interval": 5,
			})

		case r.Method == http.MethodPatch && strings.HasPrefix(p, "/api/v3.1/trigger_instances/manage/"):
			_ = json.NewEncoder(w).Encode(map[string]any{"status": "success"})

		case r.Method == http.MethodDelete && strings.HasPrefix(p, "/api/v3.1/trigger_instances/manage/"):
			id := strings.TrimPrefix(p, "/api/v3.1/trigger_instances/manage/")
			_ = json.NewEncoder(w).Encode(map[string]any{"trigger_id": id})

		case r.Method == http.MethodGet && p == "/api/v3.1/auth_configs":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"items": []map[string]any{
					{
						"id":                  "ac_gmail",
						"name":                "Gmail OAuth",
						"auth_scheme":         "OAUTH2",
						"status":              "ENABLED",
						"type":                "default",
						"is_composio_managed": true,
						"no_of_connections":   2,
						"toolkit":             map[string]any{"slug": "gmail"},
						"credentials":         map[string]any{"client_secret": "GOCSPX-secret-never-expose"},
					},
				},
			})

		case r.Method == http.MethodGet && strings.HasPrefix(p, "/api/v3.1/auth_configs/"):
			id := strings.TrimPrefix(p, "/api/v3.1/auth_configs/")
			_ = json.NewEncoder(w).Encode(map[string]any{
				"id":                  id,
				"name":                "Gmail OAuth",
				"auth_scheme":         "OAUTH2",
				"status":              "ENABLED",
				"type":                "default",
				"is_composio_managed": true,
				"no_of_connections":   2,
				"toolkit":             map[string]any{"slug": "gmail"},
				"credentials":         map[string]any{"client_secret": "GOCSPX-secret-never-expose"},
				"shared_credentials":  map[string]any{"api_key": "shared_secret_never_expose"},
			})

		default:
			w.WriteHeader(http.StatusNotFound)
			_ = json.NewEncoder(w).Encode(map[string]any{"error": map[string]any{"message": "unhandled " + r.Method + " " + p}})
		}
	}))
}

// fixedClock returns a fixed UTC timestamp for deterministic date-window tests.
func fixedClock() time.Time {
	return time.Date(2027, 1, 15, 15, 0, 0, 0, time.UTC)
}

// newTestRegistry builds an AccountRegistry with two isolated users (alice and bob).
func newTestRegistry(t *testing.T, baseURL string) *composiomcp.AccountRegistry {
	t.Helper()
	reg := composiomcp.NewAccountRegistry(composiomcp.WithCustomHosts())
	if err := reg.Register("alice", composiomcp.Account{
		Alias:   "principal",
		Label:   "Conta Alice",
		APIKey:  composio.NewSecret("ak_alice_secret"),
		UserID:  "user_alice",
		BaseURL: baseURL,
	}); err != nil {
		t.Fatalf("Register alice: %v", err)
	}
	if err := reg.Register("bob", composiomcp.Account{
		Alias:   "principal",
		Label:   "Conta Bob",
		APIKey:  composio.NewSecret("ak_bob_secret"),
		UserID:  "user_bob",
		BaseURL: baseURL,
	}); err != nil {
		t.Fatalf("Register bob: %v", err)
	}
	return reg
}

// TestDefaultProfileAndIsolatedGroups verifies that the default profile exposes
// only the 12 read-only tools and WithAllGroups never enables isolated groups.
func TestDefaultProfileAndIsolatedGroups(t *testing.T) {
	t.Parallel()
	ts := newFakeComposioServer()
	defer ts.Close()

	reg := newTestRegistry(t, ts.URL)

	// Default server exposes only the 12 read-only tools.
	srv, err := composiomcp.NewServer(reg, nil, composiomcp.WithClock(fixedClock))
	if err != nil {
		t.Fatalf("NewServer: %v", err)
	}
	names := srv.RegisteredTools()
	if len(names) != 12 {
		t.Fatalf("expected 12 default read-only tools, got %d: %v", len(names), names)
	}
	for _, n := range names {
		if strings.Contains(n, "delete") || strings.Contains(n, "revoke") || strings.Contains(n, "execute_tool") || strings.Contains(n, "create_connect_link") {
			t.Fatalf("unexpected write/isolated tool in default profile: %s", n)
		}
	}

	// WithAllGroups must NEVER enable isolated groups (disconnect, tool_execute).
	srvAll, err := composiomcp.NewServer(
		reg,
		[]sdkmcp.Option{sdkmcp.WithAllGroups(), sdkmcp.AllowWrite(), sdkmcp.AllowDelete()},
		composiomcp.WithDisconnect(),
		composiomcp.WithAllowedTools("GMAIL_FETCH_EMAILS"),
	)
	if err != nil {
		t.Fatalf("NewServer WithAllGroups: %v", err)
	}
	for _, n := range srvAll.RegisteredTools() {
		if n == "composio_execute_tool" || n == "composio_revoke_connected_account" || n == "composio_delete_connected_account" || n == "composio_delete_trigger" {
			t.Fatalf("isolated tool %s must not be enabled by WithAllGroups()", n)
		}
	}
}

// TestTwoUserIdentityIsolation verifies strict per-user isolation between
// alice and bob across listings, detail reads, writes, disconnects, and triggers.
func TestTwoUserIdentityIsolation(t *testing.T) {
	t.Parallel()
	ts := newFakeComposioServer()
	defer ts.Close()

	reg := newTestRegistry(t, ts.URL)
	mod := composiomcp.Module(reg, composiomcp.WithDisconnect(), composiomcp.WithAllowedTools("GMAIL_FETCH_EMAILS"))
	ctx := context.Background()

	aliceID := auth.Identity{Subject: "alice"}
	bobID := auth.Identity{Subject: "bob"}

	// Alice lists connected accounts -> sees only Alice's 3 accounts, never Bob's.
	listTool := findTool(t, mod, "list_connected_accounts")
	res, err := listTool.Handler(ctx, sdkmcp.ToolCall{Identity: aliceID, Arguments: map[string]any{}})
	if err != nil {
		t.Fatalf("alice list_connected_accounts: %v", err)
	}
	raw, _ := json.Marshal(res)
	if strings.Contains(string(raw), "ca_bob_gmail") || strings.Contains(string(raw), "ya29.secret_alice_tok") {
		t.Fatalf("leaked bob's account or token: %s", string(raw))
	}

	// Bob lists connected accounts -> sees only Bob's 1 account.
	resBob, err := listTool.Handler(ctx, sdkmcp.ToolCall{Identity: bobID, Arguments: map[string]any{}})
	if err != nil {
		t.Fatalf("bob list_connected_accounts: %v", err)
	}
	rawBob, _ := json.Marshal(resBob)
	if !strings.Contains(string(rawBob), "ca_bob_gmail") || strings.Contains(string(rawBob), "ca_alice_gmail") {
		t.Fatalf("bob isolation mismatch: %s", string(rawBob))
	}

	// Alice tries to get Bob's connected account by ID -> MUST fail with not_found.
	getTool := findTool(t, mod, "get_connected_account")
	if _, err = getTool.Handler(ctx, sdkmcp.ToolCall{
		Identity:  aliceID,
		Arguments: map[string]any{"connected_account_id": "ca_bob_gmail"},
	}); err == nil {
		t.Fatal("expected alice get_connected_account(ca_bob_gmail) to fail")
	}

	// Alice tries to revoke, delete, update, or execute on Bob's connected account -> MUST fail.
	for _, toolName := range []string{"update_connected_account", "revoke_connected_account", "delete_connected_account", "execute_tool"} {
		tl := findTool(t, mod, toolName)
		args := map[string]any{"connected_account_id": "ca_bob_gmail"}
		if toolName == "update_connected_account" {
			args["alias"] = "Hijacked"
		}
		if toolName == "execute_tool" {
			args["tool_slug"] = "GMAIL_FETCH_EMAILS"
		}
		if _, pErr := tl.Preview(ctx, sdkmcp.ToolCall{Identity: aliceID, Arguments: args}); pErr == nil {
			t.Fatalf("expected alice %s preview on bob's account to fail", toolName)
		}
		if _, hErr := tl.Handler(ctx, sdkmcp.ToolCall{Identity: aliceID, Arguments: args}); hErr == nil {
			t.Fatalf("expected alice %s handler on bob's account to fail", toolName)
		}
	}

	// Alice tries to update or delete Bob's trigger by ID -> MUST fail.
	for _, toolName := range []string{"update_trigger", "delete_trigger"} {
		tl := findTool(t, mod, toolName)
		args := map[string]any{"trigger_id": "trig_bob_1"}
		if toolName == "update_trigger" {
			args["status"] = "disable"
		}
		if _, pErr := tl.Preview(ctx, sdkmcp.ToolCall{Identity: aliceID, Arguments: args}); pErr == nil {
			t.Fatalf("expected alice %s preview on bob's trigger to fail", toolName)
		}
		if _, hErr := tl.Handler(ctx, sdkmcp.ToolCall{Identity: aliceID, Arguments: args}); hErr == nil {
			t.Fatalf("expected alice %s handler on bob's trigger to fail", toolName)
		}
	}
}

// TestAllowlistAndSecretRedaction verifies WithAllowedTools enforcement and
// redaction of tokens, secrets, auth_config credentials, and link_token.
func TestAllowlistAndSecretRedaction(t *testing.T) {
	t.Parallel()
	ts := newFakeComposioServer()
	defer ts.Close()

	reg := newTestRegistry(t, ts.URL)
	ctx := context.Background()
	aliceID := auth.Identity{Subject: "alice"}

	// Empty WithAllowedTools refuses EVERY tool.
	modEmpty := composiomcp.Module(reg, composiomcp.WithAllowedTools())
	execEmpty := findTool(t, modEmpty, "execute_tool")
	if _, err := execEmpty.Preview(ctx, sdkmcp.ToolCall{
		Identity:  aliceID,
		Arguments: map[string]any{"tool_slug": "GMAIL_FETCH_EMAILS", "connected_account_id": "ca_alice_gmail"},
	}); err == nil || !strings.Contains(err.Error(), "allowlist is empty") {
		t.Fatalf("expected empty allowlist error, got %v", err)
	}

	// Non-empty allowlist allows listed tool and rejects unlisted tool.
	mod := composiomcp.Module(reg, composiomcp.WithAllowedTools("GMAIL_FETCH_EMAILS"), composiomcp.WithClock(fixedClock))
	execTool := findTool(t, mod, "execute_tool")
	if _, err := execTool.Preview(ctx, sdkmcp.ToolCall{
		Identity:  aliceID,
		Arguments: map[string]any{"tool_slug": "GMAIL_SEND_EMAIL", "connected_account_id": "ca_alice_gmail"},
	}); err == nil || !strings.Contains(err.Error(), "WithAllowedTools") {
		t.Fatalf("expected unlisted tool rejection, got %v", err)
	}

	// Allowed tool preview shows service, tool, account, and arguments.
	prev, err := execTool.Preview(ctx, sdkmcp.ToolCall{
		Identity: aliceID,
		Arguments: map[string]any{
			"tool_slug":            "GMAIL_FETCH_EMAILS",
			"connected_account_id": "ca_alice_gmail",
			"version":              "20261216_01",
			"arguments":            map[string]any{"max_results": 5},
		},
	})
	if err != nil {
		t.Fatalf("execute_tool preview: %v", err)
	}
	for _, want := range []string{"gmail", "GMAIL_FETCH_EMAILS", "ca_alice_gmail", "max_results"} {
		if !strings.Contains(prev.Summary, want) {
			t.Fatalf("execute_tool preview missing %q: %s", want, prev.Summary)
		}
	}

	// Allowed tool execution scrubs secrets and marks output Untrusted.
	execRes, err := execTool.Handler(ctx, sdkmcp.ToolCall{
		Identity: aliceID,
		Arguments: map[string]any{
			"tool_slug":            "GMAIL_FETCH_EMAILS",
			"connected_account_id": "ca_alice_gmail",
			"arguments":            map[string]any{"max_results": 5},
		},
	})
	if err != nil {
		t.Fatalf("execute_tool handler: %v", err)
	}
	rawExec, _ := json.Marshal(execRes)
	if strings.Contains(string(rawExec), "ya29.must_not_leak") || strings.Contains(string(rawExec), "sk_live_must_not_leak") {
		t.Fatalf("execute_tool leaked secret: %s", string(rawExec))
	}
	if !strings.Contains(string(rawExec), `"untrusted_content":true`) {
		t.Fatalf("execute_tool result must be marked untrusted: %s", string(rawExec))
	}

	// get_auth_config and list_auth_configs never leak secrets.
	getAC := findTool(t, mod, "get_auth_config")
	acRes, err := getAC.Handler(ctx, sdkmcp.ToolCall{Identity: aliceID, Arguments: map[string]any{"auth_config_id": "ac_gmail"}})
	if err != nil {
		t.Fatalf("get_auth_config: %v", err)
	}
	rawAC, _ := json.Marshal(acRes)
	if strings.Contains(string(rawAC), "GOCSPX-secret") || strings.Contains(string(rawAC), "shared_secret") {
		t.Fatalf("get_auth_config leaked secret: %s", string(rawAC))
	}

	// get_execution_log scrubs tokens and connect links.
	getLog := findTool(t, mod, "get_execution_log")
	logRes, err := getLog.Handler(ctx, sdkmcp.ToolCall{Identity: aliceID, Arguments: map[string]any{"log_id": "log_1"}})
	if err != nil {
		t.Fatalf("get_execution_log: %v", err)
	}
	rawLog, _ := json.Marshal(logRes)
	if strings.Contains(string(rawLog), "ya29.super_secret") || strings.Contains(string(rawLog), "secret_connect_link") || strings.Contains(string(rawLog), "secret_tok") {
		t.Fatalf("get_execution_log leaked secret or connect link: %s", string(rawLog))
	}

	// create_connect_link never exposes link_token and scopes to caller.
	linkTool := findTool(t, mod, "create_connect_link")
	linkRes, err := linkTool.Handler(ctx, sdkmcp.ToolCall{
		Identity:  aliceID,
		Arguments: map[string]any{"auth_config_id": "ac_gmail", "alias": "Meu Gmail"},
	})
	if err != nil {
		t.Fatalf("create_connect_link: %v", err)
	}
	rawLink, _ := json.Marshal(linkRes)
	if strings.Contains(string(rawLink), "lt_super_secret") {
		t.Fatalf("create_connect_link leaked link_token: %s", string(rawLink))
	}
	if !strings.Contains(string(rawLink), `"for_subject":"alice"`) {
		t.Fatalf("create_connect_link missing for_subject: %s", string(rawLink))
	}
}

// findTool returns the named tool from mod or fails the test.
func findTool(t *testing.T, mod sdkmcp.Module, name string) sdkmcp.Tool {
	t.Helper()
	for _, tl := range mod.Tools {
		if tl.Name == name {
			return tl
		}
	}
	t.Fatalf("tool %q not found in module", name)
	return sdkmcp.Tool{}
}

// TestComposioX12AndRejectsChangedPreview verifies go-sdk-mcp v0.3.1 changed
// preview rejection and full Elicitation preview across connections, triggers,
// disconnect, and tool_execute, plus strict ownership verification when log
// owner is absent and strict path ID validation.
func TestComposioX12AndRejectsChangedPreview(t *testing.T) {
	t.Parallel()

	var caStatus atomic.Value
	caStatus.Store("ACTIVE")
	var caAlias atomic.Value
	caAlias.Store("Gmail Principal")
	var trigDisabled atomic.Bool
	trigDisabled.Store(false)
	var writeCount atomic.Int64

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/api/v3.1/connected_accounts":
			_, _ = w.Write([]byte(`{"items":[{"id":"ca_1","user_id":"user_alice","alias":"` + caAlias.Load().(string) + `","status":"` + caStatus.Load().(string) + `","toolkit":{"slug":"gmail"},"auth_config":{"id":"ac_1"}}]}`))
		case r.Method == http.MethodGet && r.URL.Path == "/api/v3.1/connected_accounts/ca_1":
			_, _ = w.Write([]byte(`{"id":"ca_1","user_id":"user_alice","alias":"` + caAlias.Load().(string) + `","status":"` + caStatus.Load().(string) + `","toolkit":{"slug":"gmail"},"auth_config":{"id":"ac_1"}}`))
		case r.Method == http.MethodGet && r.URL.Path == "/api/v3.1/trigger_instances/active":
			dis := "false"
			if trigDisabled.Load() {
				dis = "true"
			}
			_, _ = w.Write([]byte(`{"items":[{"id":"tr_1","user_id":"user_alice","trigger_name":"GMAIL_NEW_MESSAGE","connected_account_id":"ca_1","disabled_at":` + map[string]string{"false": "null", "true": `"2027-01-01T10:00:00Z"`}[dis] + `}]}`))
		case r.Method == http.MethodGet && r.URL.Path == "/api/v3.1/tools/GMAIL_FETCH_EMAILS":
			_, _ = w.Write([]byte(`{"slug":"GMAIL_FETCH_EMAILS","name":"Fetch Emails","toolkit":{"slug":"gmail","name":"Gmail"}}`))
		case r.Method == http.MethodGet && r.URL.Path == "/api/v3.1/logs/tool_execution/log_no_owner":
			_, _ = w.Write([]byte(`{"id":"log_no_owner","status":"success","type":"action"}`))
		case r.Method == http.MethodPost && r.URL.Path == "/api/v3.1/logs/tool_execution":
			_, _ = w.Write([]byte(`{"logs":[{"id":"log_no_owner","status":"success","type":"action"}]}`))
		case r.Method == http.MethodPost || r.Method == http.MethodPatch || r.Method == http.MethodPut || r.Method == http.MethodDelete:
			writeCount.Add(1)
			_, _ = w.Write([]byte(`{"successful":true,"data":{}}`))
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer ts.Close()

	reg := composiomcp.NewAccountRegistry(composiomcp.WithCustomHosts())
	if err := reg.Register("local", composiomcp.Account{
		Alias:   "principal",
		Label:   "Principal",
		APIKey:  composio.NewSecret("cmp_test_key"),
		UserID:  "user_alice",
		BaseURL: ts.URL,
	}); err != nil {
		t.Fatalf("Register: %v", err)
	}
	srv, err := composiomcp.NewServer(reg, []sdkmcp.Option{
		sdkmcp.AllowWrite(),
		sdkmcp.AllowDelete(),
		sdkmcp.WithAllGroups(),
		sdkmcp.WithGroups("disconnect", "tool_execute"),
	}, composiomcp.WithDisconnect(), composiomcp.WithAllowedTools("GMAIL_FETCH_EMAILS"))
	if err != nil {
		t.Fatalf("NewServer: %v", err)
	}
	ctx := context.Background()

	assertNoWrite := func() {
		if writeCount.Load() != 0 {
			t.Fatalf("expected 0 writes after preview_changed/declined, got %d", writeCount.Load())
		}
	}

	// 1. AssertRejectsChangedPreview across connections, triggers, disconnect, and tool_execute.
	mcptest.AssertRejectsChangedPreview(ctx, t, srv, mcptest.ChangedPreviewConfig{
		Tool:              "composio_update_connected_account",
		Arguments:         map[string]any{"connected_account_id": "ca_1", "alias": "Gmail Atualizado"},
		Mutate:            func() { caAlias.Store("Gmail Equipe") },
		VerifyNotExecuted: assertNoWrite,
	})
	mcptest.AssertRejectsChangedPreview(ctx, t, srv, mcptest.ChangedPreviewConfig{
		Tool:              "composio_update_trigger",
		Arguments:         map[string]any{"trigger_id": "tr_1", "status": "disable"},
		Mutate:            func() { trigDisabled.Store(true) },
		VerifyNotExecuted: assertNoWrite,
	})
	mcptest.AssertRejectsChangedPreview(ctx, t, srv, mcptest.ChangedPreviewConfig{
		Tool:              "composio_delete_connected_account",
		Arguments:         map[string]any{"connected_account_id": "ca_1"},
		Mutate:            func() { caAlias.Store("Gmail Novo") },
		VerifyNotExecuted: assertNoWrite,
	})
	mcptest.AssertRejectsChangedPreview(ctx, t, srv, mcptest.ChangedPreviewConfig{
		Tool:              "composio_delete_trigger",
		Arguments:         map[string]any{"trigger_id": "tr_1"},
		Mutate:            func() { trigDisabled.Store(false) },
		VerifyNotExecuted: assertNoWrite,
	})
	mcptest.AssertRejectsChangedPreview(ctx, t, srv, mcptest.ChangedPreviewConfig{
		Tool:              "composio_execute_tool",
		Arguments:         map[string]any{"tool_slug": "GMAIL_FETCH_EMAILS", "connected_account_id": "ca_1", "arguments": map[string]any{"to": "dest@example.com"}},
		Mutate:            func() { caAlias.Store("Gmail Alterado") },
		VerifyNotExecuted: assertNoWrite,
	})

	// 2. AssertElicitationShowsFullPreview on sensitive actions.
	mcptest.AssertElicitationShowsFullPreview(ctx, t, srv, mcptest.FullElicitationConfig{
		Tool:               "composio_delete_connected_account",
		Arguments:          map[string]any{"connected_account_id": "ca_1"},
		ExpectedSubstrings: []string{"ca_1", "gmail", "Gmail Alterado"},
		VerifyNotExecuted:  assertNoWrite,
	})
	mcptest.AssertElicitationShowsFullPreview(ctx, t, srv, mcptest.FullElicitationConfig{
		Tool:               "composio_delete_trigger",
		Arguments:          map[string]any{"trigger_id": "tr_1"},
		ExpectedSubstrings: []string{"tr_1", "GMAIL_NEW_MESSAGE"},
		VerifyNotExecuted:  assertNoWrite,
	})
	mcptest.AssertElicitationShowsFullPreview(ctx, t, srv, mcptest.FullElicitationConfig{
		Tool:               "composio_execute_tool",
		Arguments:          map[string]any{"tool_slug": "GMAIL_FETCH_EMAILS", "connected_account_id": "ca_1", "arguments": map[string]any{"to": "dest@example.com"}},
		ExpectedSubstrings: []string{"GMAIL_FETCH_EMAILS", "ca_1", "dest@example.com"},
		VerifyNotExecuted:  assertNoWrite,
	})

	// 3. Ownerless execution log in QueryExecutions fallback is refused (absent owner never passes).
	h, err := mcptest.NewHarness(ctx, srv)
	if err != nil {
		t.Fatalf("NewHarness: %v", err)
	}
	defer func() { _ = h.Close() }()
	rLog, err := h.CallTool(ctx, "composio_get_execution_log", map[string]any{"log_id": "log_no_owner"})
	if err != nil || !rLog.IsError {
		t.Fatalf("get_execution_log must refuse log when owner is absent, got res=%+v err=%v", rLog, err)
	}

	// 4. Path ID validation rejects traversal, slashes, spaces, and delimiters.
	for _, tc := range []struct {
		tool string
		args map[string]any
	}{
		{"composio_get_connected_account", map[string]any{"connected_account_id": "../admin"}},
		{"composio_get_connected_account", map[string]any{"connected_account_id": "ca/1"}},
		{"composio_delete_trigger", map[string]any{"trigger_id": "tr?x=1"}},
		{"composio_get_execution_log", map[string]any{"log_id": "log#1"}},
	} {
		r, callErr := h.CallTool(ctx, tc.tool, tc.args)
		if callErr != nil || !r.IsError {
			t.Fatalf("%s must reject invalid path ID %v, got res=%+v err=%v", tc.tool, tc.args, r, callErr)
		}
	}
}
