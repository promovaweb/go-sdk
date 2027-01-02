package tasksmcp

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/promovaweb/go-sdk/connectors/composio"
	sdkmcp "github.com/promovaweb/go-sdk/runtime/mcp"
	"github.com/promovaweb/go-sdk/runtime/mcp/accounts"
	"github.com/promovaweb/go-sdk/runtime/mcp/auth"
	"github.com/promovaweb/go-sdk/runtime/mcp/mcptest"
	tasks "github.com/promovaweb/go-sdk/connectors/composio/google-tasks"
)

// Separated prefixes used by fakeCredential to assemble synthetic tokens only
// at runtime so source files never carry credential-shaped literals.
const (
	// fakeStripePrefix is the prefix part for synthetic Stripe-like test tokens.
	fakeStripePrefix = "sk_" + "live_"
	// fakeGitHubPrefix is the prefix part for synthetic GitHub-like test tokens.
	fakeGitHubPrefix = "ghp" + "_"
)

// fakeCredential joins prefix and body at runtime so redaction tests verify
// secret masking without storing literal credential strings in source files.
func fakeCredential(prefix, body string) string {
	return prefix + body
}

// toolResult wraps a *mcp.CallToolResult with its concatenated text payload.
type toolResult struct {
	// isError reports whether the tool returned an error result.
	isError bool
	// text is the concatenated text content of the result.
	text string
}

// openHarness connects srv to an in-memory mcptest.Harness and registers cleanup.
func openHarness(t *testing.T, srv *sdkmcp.Server) *mcptest.Harness {
	t.Helper()
	h, err := mcptest.NewHarness(context.Background(), srv)
	if err != nil {
		t.Fatalf("NewHarness: %v", err)
	}
	t.Cleanup(func() { _ = h.Close() })
	return h
}

// callTool invokes name on h and fails only on transport errors.
func callTool(t *testing.T, h *mcptest.Harness, name string, args map[string]any) toolResult {
	t.Helper()
	res, err := h.CallTool(context.Background(), name, args)
	if err != nil {
		t.Fatalf("CallTool(%s) transport error: %v", name, err)
	}
	var b strings.Builder
	for _, c := range res.Content {
		if tc, ok := c.(*mcp.TextContent); ok {
			b.WriteString(tc.Text)
		}
	}
	return toolResult{isError: res.IsError, text: b.String()}
}

// TestAccountRegistryAndOwnership verifies account registration validation,
// host restrictions, per-subject isolation, and server-side connected account
// ownership and toolkit checks.
func TestAccountRegistryAndOwnership(t *testing.T) {
	if _, err := NewServer(nil, nil); err == nil {
		t.Fatal("NewServer(nil, nil) = nil, want error")
	}

	regDefault := NewAccountRegistry(nil, WithTasksWrite(), WithPermanentDelete())
	if err := regDefault.Register("local", Account{
		Alias:              "bad_empty_key",
		UserID:             "usr_1",
		ConnectedAccountID: "ca_1",
	}); err == nil {
		t.Fatal("expected error for missing APIKey")
	}
	if err := regDefault.Register("local", Account{
		Alias:              "bad_empty_user",
		APIKey:             composio.NewSecret("k"),
		ConnectedAccountID: "ca_1",
	}); err == nil {
		t.Fatal("expected error for missing UserID")
	}
	if err := regDefault.Register("local", Account{
		Alias:  "bad_empty_ca",
		APIKey: composio.NewSecret("k"),
		UserID: "usr_1",
	}); err == nil {
		t.Fatal("expected error for missing ConnectedAccountID")
	}
	if err := regDefault.Register("local", Account{
		Alias:              "bad_custom_host",
		APIKey:             composio.NewSecret("k"),
		UserID:             "usr_1",
		ConnectedAccountID: "ca_1",
		BaseURL:            "https://evil.example.com",
	}); err == nil {
		t.Fatal("expected error for custom host without WithCustomHosts")
	}
	if err := regDefault.Register("local", Account{
		Alias:              "official_ok",
		Label:              "Oficial",
		APIKey:             composio.NewSecret("k"),
		UserID:             "usr_1",
		ConnectedAccountID: "ca_1",
		ToolkitVersion:     "20261116_00",
		BaseURL:            "https://backend.composio.dev",
		HTTPClient:         &http.Client{},
	}); err != nil {
		t.Fatalf("official BaseURL failed: %v", err)
	}

	// BaseURL validation edge cases.
	for _, tc := range []struct {
		name        string
		raw         string
		allowCustom bool
		wantErr     bool
	}{
		{name: "empty", raw: "", allowCustom: false, wantErr: false},
		{name: "invalid_url", raw: "://bad", allowCustom: true, wantErr: true},
		{name: "userinfo", raw: "https://user:pass@backend.composio.dev", allowCustom: true, wantErr: true},
		{name: "ftp_scheme", raw: "ftp://backend.composio.dev", allowCustom: true, wantErr: true},
		{name: "http_remote", raw: "http://example.com", allowCustom: true, wantErr: true},
		{name: "http_loopback", raw: "http://127.0.0.1:8080", allowCustom: true, wantErr: false},
		{name: "https_custom", raw: "https://proxy.example.com", allowCustom: true, wantErr: false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			err := validateComposioBaseURL(tc.raw, tc.allowCustom)
			if (err != nil) != tc.wantErr {
				t.Fatalf("validateComposioBaseURL(%q, %v) = %v, wantErr=%v", tc.raw, tc.allowCustom, err, tc.wantErr)
			}
		})
	}

	// Constructor failure branches in buildBoundClientWith.
	validEntry := accounts.Entry[accountConfig]{
		Alias:       "a",
		Environment: defaultAccountEnvironment,
		Config: accountConfig{
			APIKey:             composio.NewSecret("k"),
			UserID:             "usr_1",
			ConnectedAccountID: "ca_1",
		},
	}
	if _, err := buildBoundClientWith(validEntry,
		func(...composio.Option) (*composio.Client, error) { return nil, errors.New("boom-composio") },
		tasks.NewClient,
	); err == nil {
		t.Fatal("expected error when composio.NewClient fails")
	}
	if _, err := buildBoundClientWith(validEntry,
		composio.NewClient,
		func(*composio.Client, ...tasks.Option) (*tasks.Client, error) { return nil, errors.New("boom-tasks") },
	); err == nil {
		t.Fatal("expected error when tasks.NewClient fails")
	}

	// ListAccounts and Resolve.
	aliases, err := regDefault.ListAccounts(context.Background(), "local")
	if err != nil || len(aliases) != 1 || aliases[0] != "official_ok" {
		t.Fatalf("ListAccounts = (%v, %v), want [official_ok]", aliases, err)
	}
	if _, resolveErr := regDefault.Resolve("other_subject", "official_ok"); resolveErr == nil {
		t.Fatal("expected Resolve to isolate accounts across subjects")
	}

	// Ownership verification cases via fake server.
	f := newFakeComposioServer(t)
	reg := newTestRegistry(t, f)
	srv, err := NewServer(reg, nil, WithClock(func() time.Time {
		return time.Date(2027, 1, 2, 1, 30, 0, 0, time.UTC)
	}))
	if err != nil {
		t.Fatalf("NewServer: %v", err)
	}
	h := openHarness(t, srv)

	// Wrong user_id on server -> not_found.
	f.mu.Lock()
	f.connectedAccounts = []fakeConnectedAccount{
		{ID: "ca_tasks_1", UserID: "usr_other", ToolkitSlug: "googletasks"},
	}
	f.mu.Unlock()
	res := callTool(t, h, "tasks_list_task_lists", map[string]any{})
	if !res.isError || !strings.Contains(res.text, "not_found") {
		t.Fatalf("wrong user_id = %q (isErr=%v), want not_found", res.text, res.isError)
	}

	// Wrong toolkit -> permission_denied.
	f.mu.Lock()
	f.connectedAccounts = []fakeConnectedAccount{
		{ID: "ca_tasks_1", UserID: "usr_1", ToolkitSlug: "gmail"},
	}
	f.mu.Unlock()
	res = callTool(t, h, "tasks_list_task_lists", map[string]any{})
	if !res.isError || !strings.Contains(res.text, "permission_denied") {
		t.Fatalf("wrong toolkit = %q (isErr=%v), want permission_denied", res.text, res.isError)
	}

	// Upstream error on connected accounts list.
	f.mu.Lock()
	f.connectedErrStatus = http.StatusUnauthorized
	f.mu.Unlock()
	res = callTool(t, h, "tasks_list_task_lists", map[string]any{})
	if !res.isError || !strings.Contains(res.text, "unauthorized") {
		t.Fatalf("401 connected accounts = %q (isErr=%v), want unauthorized", res.text, res.isError)
	}
}

// TestDefaultReadOnlyProfileAndAllTools exercises all 7 default read-only
// tools, verifying schema isolation, America/Sao_Paulo overdue calculation,
// pagination completeness, empty list serialization, ID verification, secret
// masking, and Untrusted wrapping.
func TestDefaultReadOnlyProfileAndAllTools(t *testing.T) {
	f := newFakeComposioServer(t)
	reg := newTestRegistry(t, f)

	// 2027-01-02T01:30:00Z is 2027-01-01 22:30 in America/Sao_Paulo.
	fixedNow := func() time.Time {
		return time.Date(2027, 1, 2, 1, 30, 0, 0, time.UTC)
	}
	srv, err := NewServer(reg, nil, nil, WithClock(fixedNow))
	if err != nil {
		t.Fatalf("NewServer: %v", err)
	}
	h := openHarness(t, srv)

	// Verify exact 7 read-only tools in the default profile.
	tools, err := h.ListTools(context.Background())
	if err != nil {
		t.Fatalf("ListTools: %v", err)
	}
	wantTools := map[string]bool{
		"tasks_list_accounts":      true,
		"tasks_list_task_lists":    true,
		"tasks_get_task_list":      true,
		"tasks_list_tasks":         true,
		"tasks_list_pending_tasks": true,
		"tasks_list_overdue_tasks": true,
		"tasks_get_task":           true,
	}
	if len(tools) != len(wantTools) {
		t.Fatalf("default profile has %d tools, want %d", len(tools), len(wantTools))
	}
	for _, tl := range tools {
		if !wantTools[tl.Name] {
			t.Fatalf("unexpected default tool %q", tl.Name)
		}
		if tl.Annotations == nil || !tl.Annotations.ReadOnlyHint {
			t.Fatalf("default tool %q must have ReadOnlyHint=true", tl.Name)
		}
	}

	// 1) tasks_list_accounts.
	res := callTool(t, h, "tasks_list_accounts", map[string]any{})
	if res.isError {
		t.Fatalf("tasks_list_accounts failed: %s", res.text)
	}
	if !strings.Contains(res.text, `"alias":"pessoal"`) || !strings.Contains(res.text, `"complete":true`) {
		t.Fatalf("tasks_list_accounts output = %s", res.text)
	}

	// 2) tasks_list_task_lists (with pagination, total, secret masking, and empty list).
	stripeTok1 := fakeCredential(fakeStripePrefix, "1234567890abcdef1234")
	f.setHandler(tasks.SlugListTaskLists, func(args map[string]any) (int, map[string]any) {
		if args["pageToken"] == "p2" {
			return http.StatusOK, map[string]any{
				"successful": true,
				"data": map[string]any{
					"items": []any{},
				},
			}
		}
		return http.StatusOK, map[string]any{
			"successful": true,
			"data": map[string]any{
				"response_data": map[string]any{
					"items": []any{
						map[string]any{
							"id":       "list_1",
							"title":    "Trabalho token " + stripeTok1,
							"updated":  "2027-01-01T10:00:00Z",
							"selfLink": "https://tasks.googleapis.com/lists/list_1",
						},
					},
					"nextPageToken": "p2",
					"total":         "2",
				},
			},
		}
	})
	res = callTool(t, h, "tasks_list_task_lists", map[string]any{"limit": 10})
	if res.isError {
		t.Fatalf("tasks_list_task_lists failed: %s", res.text)
	}
	txt := res.text
	if strings.Contains(txt, stripeTok1) {
		t.Fatalf("secret leaked in tasks_list_task_lists: %s", txt)
	}
	if !strings.Contains(txt, `"complete":false`) || !strings.Contains(txt, `"untrusted_content":true`) || !strings.Contains(txt, `"total":2`) {
		t.Fatalf("tasks_list_task_lists unexpected payload: %s", txt)
	}

	res = callTool(t, h, "tasks_list_task_lists", map[string]any{"page_token": "p2"})
	if res.isError || !strings.Contains(res.text, `"items":[]`) || !strings.Contains(res.text, `"complete":true`) {
		t.Fatalf("tasks_list_task_lists page 2 = %s (isErr=%v)", res.text, res.isError)
	}

	// 3) tasks_get_task_list (@default, explicit match, mismatch, missing).
	f.setHandler(tasks.SlugGetTaskList, func(args map[string]any) (int, map[string]any) {
		switch args["tasklist_id"] {
		case "@default":
			return http.StatusOK, map[string]any{
				"successful": true,
				"data":       map[string]any{"id": "list_primary", "title": "Minhas Tarefas"},
			}
		case "list_1":
			return http.StatusOK, map[string]any{
				"successful": true,
				"data":       map[string]any{"id": "list_1", "title": "Trabalho"},
			}
		case "list_wrong":
			return http.StatusOK, map[string]any{
				"successful": true,
				"data":       map[string]any{"id": "list_other", "title": "Outra"},
			}
		default:
			return http.StatusOK, map[string]any{"successful": true, "data": map[string]any{}}
		}
	})
	if got := callTool(t, h, "tasks_get_task_list", map[string]any{"task_list_id": "@default"}); got.isError || !strings.Contains(got.text, `"id":"list_primary"`) {
		t.Fatalf("get_task_list @default = %s (isErr=%v)", got.text, got.isError)
	}
	if got := callTool(t, h, "tasks_get_task_list", map[string]any{"task_list_id": "list_1"}); got.isError || !strings.Contains(got.text, `"id":"list_1"`) {
		t.Fatalf("get_task_list list_1 = %s (isErr=%v)", got.text, got.isError)
	}
	if got := callTool(t, h, "tasks_get_task_list", map[string]any{"task_list_id": "list_wrong"}); !got.isError || !strings.Contains(got.text, "not_found") {
		t.Fatalf("get_task_list mismatched ID = %s (isErr=%v), want not_found", got.text, got.isError)
	}

	// 4) tasks_list_tasks with due_min, due_max, show_completed, show_hidden.
	githubTok := fakeCredential(fakeGitHubPrefix, "1234567890abcdefghij1234567890abcdef")
	f.setHandler(tasks.SlugListTasks, func(args map[string]any) (int, map[string]any) {
		if args["pageToken"] == "page2" {
			return http.StatusOK, map[string]any{
				"successful": true,
				"data": map[string]any{
					"items": []any{
						map[string]any{
							"id":          "t_overdue",
							"title":       "Pagar boleto",
							"notes":       "chave " + githubTok,
							"status":      "needsAction",
							"due":         "2026-12-31T00:00:00.000Z",
							"webViewLink": "https://tasks.google.com/task/t_overdue",
						},
						map[string]any{
							"id":     "t_today",
							"title":  "Reunião hoje",
							"status": "needsAction",
							"due":    "2027-01-01T00:00:00.000Z",
						},
						map[string]any{
							"id":     "t_done",
							"title":  "Concluída",
							"status": "completed",
							"due":    "2026-12-20T00:00:00.000Z",
						},
						map[string]any{
							"id":      "t_hidden",
							"title":   "Oculta",
							"status":  "needsAction",
							"due":     "2026-12-19T00:00:00.000Z",
							"hidden":  true,
							"deleted": false,
						},
					},
				},
			}
		}
		return http.StatusOK, map[string]any{
			"successful": true,
			"data": map[string]any{
				"items": []any{
					map[string]any{
						"id":     "t_p1",
						"title":  "Sem prazo",
						"status": "needsAction",
					},
				},
				"nextPageToken": "page2",
				"totalItems":    5,
			},
		}
	})
	res = callTool(t, h, "tasks_list_tasks", map[string]any{
		"due_min":        "2026-12-01",
		"due_max":        "2027-01-31",
		"show_completed": true,
		"show_hidden":    false,
		"limit":          10,
	})
	if res.isError || !strings.Contains(res.text, `"complete":false`) || !strings.Contains(res.text, `"total":5`) {
		t.Fatalf("tasks_list_tasks = %s (isErr=%v)", res.text, res.isError)
	}

	// 5) tasks_list_pending_tasks across 2 pages (complete=true) and capped (complete=false).
	res = callTool(t, h, "tasks_list_pending_tasks", map[string]any{"task_list_id": "list_1"})
	if res.isError {
		t.Fatalf("tasks_list_pending_tasks failed: %s", res.text)
	}
	txt = res.text
	if !strings.Contains(txt, `"count":3`) || !strings.Contains(txt, `"complete":true`) ||
		strings.Contains(txt, "t_done") || strings.Contains(txt, "t_hidden") ||
		strings.Contains(txt, githubTok) {
		t.Fatalf("tasks_list_pending_tasks unexpected = %s", txt)
	}

	res = callTool(t, h, "tasks_list_pending_tasks", map[string]any{"limit": 1})
	if res.isError || !strings.Contains(res.text, `"count":1`) || !strings.Contains(res.text, `"complete":false`) {
		t.Fatalf("tasks_list_pending_tasks capped = %s (isErr=%v)", res.text, res.isError)
	}

	// 6) tasks_list_overdue_tasks: America/Sao_Paulo clock says 2027-01-01, so only t_overdue (2026-12-31) is overdue.
	res = callTool(t, h, "tasks_list_overdue_tasks", map[string]any{})
	if res.isError {
		t.Fatalf("tasks_list_overdue_tasks failed: %s", res.text)
	}
	txt = res.text
	if !strings.Contains(txt, `"reference_date":"2027-01-01"`) || !strings.Contains(txt, `"count":1`) ||
		!strings.Contains(txt, `"id":"t_overdue"`) || strings.Contains(txt, `"id":"t_today"`) {
		t.Fatalf("tasks_list_overdue_tasks unexpected = %s", txt)
	}

	// Explicit reference_date 2027-01-02 includes both t_overdue and t_today.
	res = callTool(t, h, "tasks_list_overdue_tasks", map[string]any{"reference_date": "2027-01-02"})
	if res.isError || !strings.Contains(res.text, `"count":2`) {
		t.Fatalf("tasks_list_overdue_tasks explicit date = %s (isErr=%v)", res.text, res.isError)
	}

	// 7) tasks_get_task: exact match passes, mismatched ID returns not_found.
	stripeTok2 := fakeCredential(fakeStripePrefix, "abcdefghijklmnopqrstuvwx")
	f.setHandler(tasks.SlugGetTask, func(args map[string]any) (int, map[string]any) {
		if args["task_id"] == "t_bad" {
			return http.StatusOK, map[string]any{
				"successful": true,
				"data":       map[string]any{"id": "t_other", "title": "Errada"},
			}
		}
		return http.StatusOK, map[string]any{
			"successful": true,
			"data": map[string]any{
				"id":          "t_1",
				"title":       "Comprar café",
				"notes":       "segredo " + stripeTok2,
				"status":      "needsAction",
				"due":         "2027-01-10T00:00:00Z",
				"webViewLink": "https://tasks.google.com/task/t_1",
			},
		}
	})
	res = callTool(t, h, "tasks_get_task", map[string]any{"task_id": "t_1"})
	if res.isError || !strings.Contains(res.text, `"id":"t_1"`) || strings.Contains(res.text, stripeTok2) {
		t.Fatalf("tasks_get_task = %s (isErr=%v)", res.text, res.isError)
	}
	res = callTool(t, h, "tasks_get_task", map[string]any{"task_id": "t_bad"})
	if !res.isError || !strings.Contains(res.text, "not_found") {
		t.Fatalf("tasks_get_task mismatch = %s (isErr=%v), want not_found", res.text, res.isError)
	}
}

// TestHostileReadScenariosAndErrorMapping covers hostile upstream payloads,
// argument validation, pagination loops/truncation, error mapping, and helper
// edge cases for 100% statement coverage.
func TestHostileReadScenariosAndErrorMapping(t *testing.T) {
	f := newFakeComposioServer(t)
	reg := newTestRegistry(t, f)
	srv, err := NewServer(reg, nil)
	if err != nil {
		t.Fatalf("NewServer: %v", err)
	}
	h := openHarness(t, srv)

	// HTTP 200 with successful:false must fail as upstream_rejected.
	stripeTokErr := fakeCredential(fakeStripePrefix, "1234567890abcdef1234")
	f.setHandler(tasks.SlugListTaskLists, func(args map[string]any) (int, map[string]any) {
		return http.StatusOK, map[string]any{
			"successful": false,
			"error":      "provider rejected with token " + stripeTokErr,
		}
	})
	res := callTool(t, h, "tasks_list_task_lists", map[string]any{})
	if !res.isError || strings.Contains(res.text, stripeTokErr) {
		t.Fatalf("successful:false = %s (isErr=%v)", res.text, res.isError)
	}

	// Repeated page token and truncated/max-pages behavior in collectFilteredTasks.
	f.setHandler(tasks.SlugListTasks, func(args map[string]any) (int, map[string]any) {
		return http.StatusOK, map[string]any{
			"successful": true,
			"data": map[string]any{
				"items":         []any{},
				"nextPageToken": "same_token",
			},
		}
	})
	res = callTool(t, h, "tasks_list_pending_tasks", map[string]any{})
	if !res.isError || !strings.Contains(res.text, "repeated pagination token") {
		t.Fatalf("repeated page token = %s (isErr=%v)", res.text, res.isError)
	}

	f.setHandler(tasks.SlugListTasks, func(args map[string]any) (int, map[string]any) {
		return http.StatusOK, map[string]any{
			"successful": true,
			"data": map[string]any{
				"items":     []any{},
				"truncated": true,
			},
		}
	})
	res = callTool(t, h, "tasks_list_pending_tasks", map[string]any{})
	if res.isError || !strings.Contains(res.text, `"complete":false`) {
		t.Fatalf("truncated page = %s (isErr=%v)", res.text, res.isError)
	}

	pageCounter := 0
	f.setHandler(tasks.SlugListTasks, func(args map[string]any) (int, map[string]any) {
		pageCounter++
		return http.StatusOK, map[string]any{
			"successful": true,
			"data": map[string]any{
				"items":         []any{},
				"nextPageToken": fmt.Sprintf("tok_%d", pageCounter),
			},
		}
	})
	res = callTool(t, h, "tasks_list_pending_tasks", map[string]any{})
	if res.isError || !strings.Contains(res.text, `"complete":false`) {
		t.Fatalf("maxListPages cap = %s (isErr=%v)", res.text, res.isError)
	}

	// Upstream error propagation in every read tool.
	f.setHandler(tasks.SlugGetTaskList, func(args map[string]any) (int, map[string]any) {
		return http.StatusNotFound, map[string]any{"error": map[string]any{"message": "not found"}}
	})
	if res := callTool(t, h, "tasks_get_task_list", map[string]any{"task_list_id": "missing"}); !res.isError {
		t.Fatal("expected error from get_task_list 404")
	}
	f.setHandler(tasks.SlugListTasks, func(args map[string]any) (int, map[string]any) {
		return http.StatusTooManyRequests, map[string]any{"error": map[string]any{"message": "rate limit"}}
	})
	if res := callTool(t, h, "tasks_list_tasks", map[string]any{}); !res.isError {
		t.Fatal("expected error from list_tasks 429")
	}
	if res := callTool(t, h, "tasks_list_pending_tasks", map[string]any{}); !res.isError {
		t.Fatal("expected error from list_pending_tasks 429")
	}
	if res := callTool(t, h, "tasks_list_overdue_tasks", map[string]any{}); !res.isError {
		t.Fatal("expected error from list_overdue_tasks 429")
	}
	f.setHandler(tasks.SlugGetTask, func(args map[string]any) (int, map[string]any) {
		return http.StatusInternalServerError, map[string]any{"error": map[string]any{"message": "boom"}}
	})
	if res := callTool(t, h, "tasks_get_task", map[string]any{"task_id": "t_1"}); !res.isError {
		t.Fatal("expected error from get_task 500")
	}

	// Argument validation error branches across all tools.
	for _, tc := range []struct {
		tool string
		args map[string]any
	}{
		{"tasks_list_task_lists", map[string]any{"limit": 0}},
		{"tasks_list_task_lists", map[string]any{"limit": 101}},
		{"tasks_get_task_list", map[string]any{"task_list_id": "   "}},
		{"tasks_get_task_list", map[string]any{"task_list_id": "../secret"}},
		{"tasks_get_task_list", map[string]any{"task_list_id": "bad\nid"}},
		{"tasks_list_tasks", map[string]any{"task_list_id": "bad/id"}},
		{"tasks_list_tasks", map[string]any{"due_min": "not-a-date"}},
		{"tasks_list_tasks", map[string]any{"due_max": "2027-02-30"}},
		{"tasks_list_tasks", map[string]any{"limit": -1}},
		{"tasks_list_pending_tasks", map[string]any{"task_list_id": "bad?id"}},
		{"tasks_list_pending_tasks", map[string]any{"limit": 500}},
		{"tasks_list_overdue_tasks", map[string]any{"task_list_id": "bad#id"}},
		{"tasks_list_overdue_tasks", map[string]any{"reference_date": "invalid"}},
		{"tasks_list_overdue_tasks", map[string]any{"limit": 0}},
		{"tasks_get_task", map[string]any{"task_list_id": "bad%id", "task_id": "t1"}},
		{"tasks_get_task", map[string]any{"task_id": "  "}},
		{"tasks_get_task", map[string]any{"account": "unknown_alias", "task_id": "t1"}},
		{"tasks_get_task_list", map[string]any{"account": "unknown_alias", "task_list_id": "l1"}},
		{"tasks_list_tasks", map[string]any{"account": "unknown_alias"}},
		{"tasks_list_pending_tasks", map[string]any{"account": "unknown_alias"}},
		{"tasks_list_overdue_tasks", map[string]any{"account": "unknown_alias"}},
	} {
		if res := callTool(t, h, tc.tool, tc.args); !res.isError {
			t.Fatalf("%s(%v) succeeded, want error", tc.tool, tc.args)
		}
	}

	// Direct unit tests for helper branches not reachable via JSON Schema validation.
	loc := loadSaoPauloLocation(func(string) (*time.Location, error) { return nil, errors.New("no tzdata") })
	if loc.String() != "America/Sao_Paulo" {
		t.Fatalf("fallback location = %q", loc.String())
	}

	// mustSchema panic branch.
	func() {
		defer func() {
			if recover() == nil {
				t.Fatal("expected mustSchema panic on unmarshalable map")
			}
		}()
		mustSchema(map[string]any{"bad": make(chan int)})
	}()

	// sanitizeUpstreamMessage UTF-8 truncation (landing mid-rune at maxErrorTextLen).
	longMsg := "x" + strings.Repeat("á", 200)
	truncated := sanitizeUpstreamMessage(longMsg)
	if !strings.HasSuffix(truncated, "...") || len(truncated) > maxErrorTextLen+3 {
		t.Fatalf("sanitizeUpstreamMessage len=%d suffix=%q", len(truncated), truncated[len(truncated)-5:])
	}

	// mapReadError full branch coverage.
	if mapReadError(nil) != nil {
		t.Fatal("mapReadError(nil) != nil")
	}
	existingToolErr := sdkmcp.NewToolError("custom", "msg", "hint")
	if !errors.Is(mapReadError(existingToolErr), existingToolErr) {
		t.Fatal("mapReadError did not preserve ToolError")
	}
	for _, errCase := range []error{
		&tasks.ProviderError{Status: http.StatusNotFound, Message: "nf"},
		&tasks.ProviderError{Status: http.StatusForbidden, Message: "fb"},
		&tasks.ProviderError{Status: http.StatusTooManyRequests, Message: "rl"},
		&tasks.ProviderError{Status: http.StatusBadGateway, Message: "bg"},
		&tasks.ProviderError{Status: http.StatusBadRequest, Code: "INVALID", Message: "bad"},
		&composio.ToolExecutionError{Message: "exec fail"},
		&composio.APIError{StatusCode: http.StatusUnauthorized, Message: "unauth"},
		&composio.APIError{StatusCode: http.StatusForbidden, Message: "forb"},
		&composio.APIError{StatusCode: http.StatusNotFound, Message: "nf"},
		&composio.APIError{StatusCode: http.StatusTooManyRequests, Message: "rl"},
		&composio.APIError{StatusCode: http.StatusServiceUnavailable, Message: "su"},
		&composio.APIError{StatusCode: http.StatusBadRequest, Code: "BAD", Message: "bad"},
		errors.New("network down"),
	} {
		if mapReadError(errCase) == nil {
			t.Fatalf("mapReadError(%T) = nil", errCase)
		}
	}

	// JSON decoder edge cases.
	if decodeJSONObject(json.RawMessage(`null`)) != nil || decodeJSONObject(json.RawMessage(`{bad`)) != nil {
		t.Fatal("decodeJSONObject should return nil on null/invalid JSON")
	}
	if unwrapDataObject(json.RawMessage(`null`)) != nil {
		t.Fatal("unwrapDataObject(null) != nil")
	}
	if _, ok := decodeTaskListObject(json.RawMessage(`null`)); ok {
		t.Fatal("decodeTaskListObject(null) should fail")
	}
	if len(decodeTaskListsPage(json.RawMessage(`null`)).Items) != 0 {
		t.Fatal("decodeTaskListsPage(null) should be empty")
	}
	if len(decodeTaskListsPage(json.RawMessage(`{"items":"not-an-array"}`)).Items) != 0 {
		t.Fatal("decodeTaskListsPage(non-array) should be empty")
	}
	if _, ok := decodeTaskObject(json.RawMessage(`null`)); ok {
		t.Fatal("decodeTaskObject(null) should fail")
	}
	if len(decodeTasksPage(json.RawMessage(`null`)).Items) != 0 {
		t.Fatal("decodeTasksPage(null) should be empty")
	}
	if len(decodeTasksPage(json.RawMessage(`{"items":"not-an-array"}`)).Items) != 0 {
		t.Fatal("decodeTasksPage(non-array) should be empty")
	}
	if normalizeDueDate("short") != "" || normalizeDueDate("2027-99-99") != "" {
		t.Fatal("normalizeDueDate should reject invalid dates")
	}
	if firstJSONPositiveInt(map[string]json.RawMessage{"total": json.RawMessage(`"bad"`)}, "total") != 0 {
		t.Fatal("firstJSONPositiveInt should ignore non-numeric strings")
	}
	if isPageComplete(1, 5, "", false) {
		t.Fatal("isPageComplete should return false when itemCount < totalReported")
	}

	// Direct Handler calls with wrong Go argument types to cover call.* error returns.
	badCall := func(args map[string]any) sdkmcp.ToolCall {
		raw, _ := json.Marshal(args)
		return sdkmcp.ToolCall{
			Identity:     auth.Identity{Subject: "local"},
			RawArguments: raw,
			Arguments:    args,
		}
	}
	mod := Module(reg)
	byName := make(map[string]sdkmcp.Tool, len(mod.Tools))
	for _, tl := range mod.Tools {
		byName[tl.Name] = tl
	}
	for _, tc := range []struct {
		name string
		args map[string]any
	}{
		{"list_task_lists", map[string]any{"account": 123}},
		{"list_task_lists", map[string]any{"limit": "bad"}},
		{"list_task_lists", map[string]any{"page_token": 123}},
		{"get_task_list", map[string]any{"task_list_id": 123}},
		{"list_tasks", map[string]any{"task_list_id": 123}},
		{"list_tasks", map[string]any{"show_completed": "bad"}},
		{"list_tasks", map[string]any{"show_hidden": "bad"}},
		{"list_tasks", map[string]any{"due_min": 123}},
		{"list_tasks", map[string]any{"due_max": 123}},
		{"list_tasks", map[string]any{"limit": "bad"}},
		{"list_tasks", map[string]any{"page_token": 123}},
		{"list_pending_tasks", map[string]any{"task_list_id": 123}},
		{"list_pending_tasks", map[string]any{"limit": "bad"}},
		{"list_overdue_tasks", map[string]any{"task_list_id": 123}},
		{"list_overdue_tasks", map[string]any{"reference_date": 123}},
		{"list_overdue_tasks", map[string]any{"limit": "bad"}},
		{"get_task", map[string]any{"task_list_id": 123, "task_id": "t1"}},
		{"get_task", map[string]any{"task_id": 123}},
	} {
		if _, err := byName[tc.name].Handler(context.Background(), badCall(tc.args)); err == nil {
			t.Fatalf("direct Handler %s(%v) = nil, want error", tc.name, tc.args)
		}
	}
}
