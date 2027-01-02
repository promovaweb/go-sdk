package clickupmcp_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/promovaweb/go-sdk/connectors/clickup"
	clickupmcp "github.com/promovaweb/go-sdk/connectors/clickup/mcp"
	sdkmcp "github.com/promovaweb/go-sdk/runtime/mcp"
	"github.com/promovaweb/go-sdk/runtime/mcp/auth"
)

const testSecretToken = "pk_super_secret_token_999"

func testContext() context.Context {
	return auth.ContextWithIdentity(context.Background(), auth.Identity{
		Subject: "test-user",
		Scopes:  []string{auth.ScopeRead, auth.ScopeWrite},
	})
}

func newFakeClickUpServer(t *testing.T) *httptest.Server {
	t.Helper()
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/api/v2/team":
			_, _ = w.Write([]byte(`{"teams":[{"id":"9001","name":"Promovaweb"}]}`))
		case r.Method == http.MethodGet && r.URL.Path == "/api/v2/task/t-401":
			w.WriteHeader(http.StatusUnauthorized)
			_, _ = w.Write([]byte(`{"err":"Token invalid: ` + testSecretToken + `","ECODE":"OAUTH_025"}`))
		case r.Method == http.MethodGet && r.URL.Path == "/api/v2/task/t-1":
			_, _ = w.Write([]byte(`{"id":"t-1","name":"Implement MCP","status":{"status":"in progress"}}`))
		case r.Method == http.MethodGet && r.URL.Path == "/api/v2/list/l-1/task":
			_, _ = w.Write([]byte(`{"tasks":[{"id":"t-1","name":"Implement MCP"}]}`))
		case r.Method == http.MethodPost && r.URL.Path == "/api/v2/list/l-1/task":
			var body map[string]any
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				w.WriteHeader(http.StatusBadRequest)
				return
			}
			name, _ := body["name"].(string)
			_, _ = w.Write([]byte(`{"id":"t-new","name":"` + name + `","status":{"status":"to do"}}`))
		case r.Method == http.MethodPut && r.URL.Path == "/api/v2/task/t-1":
			var body map[string]any
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				w.WriteHeader(http.StatusBadRequest)
				return
			}
			status, _ := body["status"].(string)
			_, _ = w.Write([]byte(`{"id":"t-1","name":"Implement MCP","status":{"status":"` + status + `"}}`))
		case r.Method == http.MethodPost && r.URL.Path == "/api/v2/task/t-1/comment":
			_, _ = w.Write([]byte(`{"id":"c-1","hist_id":"h-1","date":1700000000000}`))
		case r.Method == http.MethodPost && r.URL.Path == "/api/v2/task/t-1/tag/urgent":
			_, _ = w.Write([]byte(`{}`))
		case r.Method == http.MethodPost && r.URL.Path == "/api/v2/folder/f-1/list":
			_, _ = w.Write([]byte(`{"id":"l-new","name":"Sprint 1"}`))
		default:
			w.WriteHeader(http.StatusNotFound)
			_, _ = w.Write([]byte(`{"err":"not found","ECODE":"ITEM_015"}`))
		}
	}))
}

func newTestClient(t *testing.T, baseURL string) *clickup.Client {
	t.Helper()
	client, err := clickup.NewClient(
		clickup.WithBaseURL(baseURL),
		clickup.WithPersonalToken(clickup.NewSecret(testSecretToken)),
	)
	if err != nil {
		t.Fatalf("clickup.NewClient failed: %v", err)
	}
	return client
}

func TestReadOnlyDefaultProfile(t *testing.T) {
	ts := newFakeClickUpServer(t)
	defer ts.Close()

	srv, err := clickupmcp.NewServer(newTestClient(t, ts.URL))
	if err != nil {
		t.Fatalf("NewServer failed: %v", err)
	}

	cat := srv.Catalog()
	if len(cat.Tools) == 0 {
		t.Fatal("expected read-only tools in catalog")
	}

	writeNames := map[string]bool{
		"clickup_create_task":         true,
		"clickup_update_task":         true,
		"clickup_create_task_comment": true,
		"clickup_add_tag_to_task":     true,
		"clickup_create_list":         true,
	}

	for _, tool := range cat.Tools {
		if !strings.HasPrefix(tool.Name, "clickup_") {
			t.Errorf("tool %q missing clickup_ prefix", tool.Name)
		}
		if writeNames[tool.Name] {
			t.Errorf("write tool %q must not be exposed in default read-only profile", tool.Name)
		}
		if tool.Annotations == nil || !tool.Annotations.ReadOnlyHint {
			t.Errorf("tool %q must have ReadOnlyHint=true", tool.Name)
		}
		if tool.Permission != sdkmcp.PermissionRead {
			t.Errorf("tool %q has permission %q, want %q", tool.Name, tool.Permission, sdkmcp.PermissionRead)
		}
	}

	if _, err := srv.CallTool(testContext(), "clickup_create_task", map[string]any{
		"list_id": "l-1",
		"name":    "Blocked",
	}); err == nil {
		t.Fatal("expected error calling unregistered write tool in read-only profile")
	}
}

func TestWriteEnabledProfileAndExecution(t *testing.T) {
	ts := newFakeClickUpServer(t)
	defer ts.Close()

	srv, err := clickupmcp.NewServer(
		newTestClient(t, ts.URL),
		clickupmcp.WithEnableWriteTools(true),
	)
	if err != nil {
		t.Fatalf("NewServer(WithEnableWriteTools(true)) failed: %v", err)
	}

	cat := srv.Catalog()
	found := make(map[string]sdkmcp.ToolDescriptor, len(cat.Tools))
	for _, tool := range cat.Tools {
		found[tool.Name] = tool
	}

	for _, name := range []string{
		"clickup_list_workspaces",
		"clickup_get_task",
		"clickup_create_task",
		"clickup_update_task",
		"clickup_create_task_comment",
		"clickup_add_tag_to_task",
		"clickup_create_list",
	} {
		if _, ok := found[name]; !ok {
			t.Errorf("expected tool %q in catalog", name)
		}
	}
	if found["clickup_create_task"].Annotations.ReadOnlyHint {
		t.Error("clickup_create_task must have ReadOnlyHint=false")
	}

	ctx := testContext()

	// Read execution: list workspaces
	res, err := srv.CallTool(ctx, "clickup_list_workspaces", nil)
	if err != nil {
		t.Fatalf("CallTool(clickup_list_workspaces) failed: %v", err)
	}
	if res.IsError {
		t.Fatalf("unexpected tool error: %+v", res)
	}
	raw, _ := json.Marshal(res)
	if !strings.Contains(string(raw), "Promovaweb") {
		t.Errorf("expected workspace name in result, got: %s", raw)
	}

	// Read execution: get task
	res, err = srv.CallTool(ctx, "clickup_get_task", map[string]any{"task_id": "t-1"})
	if err != nil || res.IsError {
		t.Fatalf("CallTool(clickup_get_task) failed: err=%v res=%+v", err, res)
	}

	// Write execution: create task
	res, err = srv.CallTool(ctx, "clickup_create_task", map[string]any{
		"list_id": "l-1",
		"name":    "New MCP Task",
	})
	if err != nil || res.IsError {
		t.Fatalf("CallTool(clickup_create_task) failed: err=%v res=%+v", err, res)
	}
	raw, _ = json.Marshal(res)
	if !strings.Contains(string(raw), "New MCP Task") {
		t.Errorf("expected created task name in result, got: %s", raw)
	}

	// Write execution: update task
	res, err = srv.CallTool(ctx, "clickup_update_task", map[string]any{
		"task_id": "t-1",
		"status":  "complete",
	})
	if err != nil || res.IsError {
		t.Fatalf("CallTool(clickup_update_task) failed: err=%v res=%+v", err, res)
	}

	// Write execution: add comment
	res, err = srv.CallTool(ctx, "clickup_create_task_comment", map[string]any{
		"task_id":      "t-1",
		"comment_text": "Done!",
	})
	if err != nil || res.IsError {
		t.Fatalf("CallTool(clickup_create_task_comment) failed: err=%v res=%+v", err, res)
	}

	// Write execution: add tag
	res, err = srv.CallTool(ctx, "clickup_add_tag_to_task", map[string]any{
		"task_id":  "t-1",
		"tag_name": "urgent",
	})
	if err != nil || res.IsError {
		t.Fatalf("CallTool(clickup_add_tag_to_task) failed: err=%v res=%+v", err, res)
	}

	// Write execution: create list
	res, err = srv.CallTool(ctx, "clickup_create_list", map[string]any{
		"folder_id": "f-1",
		"name":      "Sprint 1",
	})
	if err != nil || res.IsError {
		t.Fatalf("CallTool(clickup_create_list) failed: err=%v res=%+v", err, res)
	}
}

func TestHTTPErrorPropagationWithoutCredentialLeak(t *testing.T) {
	ts := newFakeClickUpServer(t)
	defer ts.Close()

	srv, err := clickupmcp.NewServer(newTestClient(t, ts.URL))
	if err != nil {
		t.Fatalf("NewServer failed: %v", err)
	}

	res, err := srv.CallTool(testContext(), "clickup_get_task", map[string]any{"task_id": "t-401"})
	if err != nil {
		t.Fatalf("CallTool returned unexpected transport error: %v", err)
	}
	if !res.IsError {
		t.Fatalf("expected IsError=true for HTTP 401, got: %+v", res)
	}
	raw, _ := json.Marshal(res)
	if strings.Contains(string(raw), testSecretToken) {
		t.Fatalf("secret token leaked in tool error response: %s", raw)
	}
	if !strings.Contains(string(raw), "401") {
		t.Errorf("expected HTTP 401 status in error response, got: %s", raw)
	}
}

func TestRegisterToolsAndNilValidation(t *testing.T) {
	ts := newFakeClickUpServer(t)
	defer ts.Close()
	client := newTestClient(t, ts.URL)

	if _, err := clickupmcp.NewServer(nil); err == nil {
		t.Error("expected error for nil client in NewServer")
	}
	if err := clickupmcp.RegisterTools(nil, client); err == nil {
		t.Error("expected error for nil server in RegisterTools")
	}
	srv, err := clickupmcp.NewServer(client)
	if err != nil {
		t.Fatalf("NewServer failed: %v", err)
	}
	if err := clickupmcp.RegisterTools(srv, nil); err == nil {
		t.Error("expected error for nil client in RegisterTools")
	}
	if err := clickupmcp.RegisterTools(srv, client); err != nil {
		t.Errorf("RegisterTools returned unexpected error: %v", err)
	}
}

func TestConcurrentCalls(t *testing.T) {
	ts := newFakeClickUpServer(t)
	defer ts.Close()

	srv, err := clickupmcp.NewServer(
		newTestClient(t, ts.URL),
		clickupmcp.WithEnableWriteTools(true),
	)
	if err != nil {
		t.Fatalf("NewServer failed: %v", err)
	}

	const workers = 8
	var wg sync.WaitGroup
	wg.Add(workers)
	for i := 0; i < workers; i++ {
		go func(id int) {
			defer wg.Done()
			_ = srv.Catalog()
			res, err := srv.CallTool(testContext(), "clickup_get_task", map[string]any{"task_id": "t-1"})
			if err != nil || res.IsError {
				t.Errorf("worker %d: clickup_get_task failed: err=%v res=%+v", id, err, res)
			}
			res, err = srv.CallTool(testContext(), "clickup_create_task", map[string]any{
				"list_id": "l-1",
				"name":    "Concurrent Task",
			})
			if err != nil || res.IsError {
				t.Errorf("worker %d: clickup_create_task failed: err=%v res=%+v", id, err, res)
			}
		}(i)
	}
	wg.Wait()
}
