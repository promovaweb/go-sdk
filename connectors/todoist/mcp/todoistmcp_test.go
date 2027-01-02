package todoistmcp_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	todoist "github.com/promovaweb/go-sdk/connectors/todoist"
	todoistmcp "github.com/promovaweb/go-sdk/connectors/todoist/mcp"
	sdkmcp "github.com/promovaweb/go-sdk/runtime/mcp"
	"github.com/promovaweb/go-sdk/runtime/mcp/auth"
)

func authCtx(scopes ...string) context.Context {
	return auth.ContextWithIdentity(context.Background(), auth.Identity{
		Subject: "test-user",
		Scopes:  scopes,
	})
}

const testAPIToken = "todoist_test_super_secret_token_987654321"

func newTestClient(t *testing.T, handler http.HandlerFunc) *todoist.Client {
	t.Helper()
	ts := httptest.NewServer(handler)
	t.Cleanup(ts.Close)

	client, err := todoist.NewClient(
		todoist.WithBaseURL(ts.URL),
		todoist.WithToken(todoist.NewSecret(testAPIToken)),
	)
	if err != nil {
		t.Fatalf("todoist.NewClient() error = %v", err)
	}
	return client
}

func extractText(t *testing.T, res *mcp.CallToolResult) string {
	t.Helper()
	if res == nil || len(res.Content) == 0 {
		t.Fatalf("expected non-empty CallToolResult content")
	}
	tc, ok := res.Content[0].(*mcp.TextContent)
	if !ok {
		t.Fatalf("expected *mcp.TextContent, got %T", res.Content[0])
	}
	return tc.Text
}

func TestNewServer_DefaultReadOnlyProfile(t *testing.T) {
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	srv, err := todoistmcp.NewServer(client)
	if err != nil {
		t.Fatalf("NewServer() error = %v", err)
	}

	cat := srv.Catalog()
	if len(cat.Tools) == 0 {
		t.Fatalf("expected read-only tools in catalog, got 0")
	}

	found := make(map[string]bool, len(cat.Tools))
	for _, tool := range cat.Tools {
		if !strings.HasPrefix(tool.Name, "todoist_") {
			t.Errorf("tool %q missing todoist_ prefix", tool.Name)
		}
		if tool.Permission != sdkmcp.PermissionRead {
			t.Errorf("tool %q has permission %q in default read-only profile", tool.Name, tool.Permission)
		}
		found[tool.Name] = true
	}

	for _, readTool := range []string{
		"todoist_list_projects",
		"todoist_get_project",
		"todoist_list_sections",
		"todoist_get_section",
		"todoist_list_tasks",
		"todoist_get_task",
		"todoist_filter_tasks",
		"todoist_list_labels",
		"todoist_list_comments",
	} {
		if !found[readTool] {
			t.Errorf("missing expected read tool %q in catalog", readTool)
		}
	}

	for _, writeTool := range []string{
		"todoist_create_task",
		"todoist_update_task",
		"todoist_close_task",
		"todoist_reopen_task",
		"todoist_create_project",
		"todoist_create_comment",
	} {
		if found[writeTool] {
			t.Errorf("write tool %q must NOT be exposed in default read-only profile", writeTool)
		}
		if _, err := srv.CallTool(context.Background(), writeTool, map[string]any{}); err == nil {
			t.Errorf("CallTool(%q) succeeded in read-only profile, want error", writeTool)
		}
	}
}

func TestNewServer_WriteEnabledProfile(t *testing.T) {
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	srv, err := todoistmcp.NewServer(client, todoistmcp.WithEnableWriteTools(true))
	if err != nil {
		t.Fatalf("NewServer(WithEnableWriteTools(true)) error = %v", err)
	}

	cat := srv.Catalog()
	found := make(map[string]bool, len(cat.Tools))
	for _, tool := range cat.Tools {
		found[tool.Name] = true
	}

	for _, name := range []string{
		"todoist_list_projects",
		"todoist_list_tasks",
		"todoist_create_task",
		"todoist_update_task",
		"todoist_close_task",
		"todoist_reopen_task",
		"todoist_create_project",
		"todoist_create_comment",
	} {
		if !found[name] {
			t.Errorf("expected tool %q in write-enabled catalog", name)
		}
	}
}

func TestCallTool_ReadAndWriteAgainstHTTPTest(t *testing.T) {
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if got := r.Header.Get("Authorization"); got != "Bearer "+testAPIToken {
			w.WriteHeader(http.StatusUnauthorized)
			_, _ = w.Write([]byte(`{"error":"invalid token"}`))
			return
		}
		w.Header().Set("Content-Type", "application/json")
		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/api/v1/projects":
			_, _ = w.Write([]byte(`{"results":[{"id":"proj_1","name":"Roadmap"}],"next_cursor":""}`))
		case r.Method == http.MethodGet && r.URL.Path == "/api/v1/tasks":
			_, _ = w.Write([]byte(`{"results":[{"id":"task_1","content":"Ship v0.24.0","project_id":"proj_1"}],"next_cursor":""}`))
		case r.Method == http.MethodPost && r.URL.Path == "/api/v1/tasks":
			_, _ = w.Write([]byte(`{"id":"task_2","content":"Write docs","project_id":"proj_1"}`))
		case r.Method == http.MethodPost && r.URL.Path == "/api/v1/tasks/task_2/close":
			w.WriteHeader(http.StatusNoContent)
		case r.Method == http.MethodPost && r.URL.Path == "/api/v1/tasks/task_2/reopen":
			w.WriteHeader(http.StatusNoContent)
		case r.Method == http.MethodPost && r.URL.Path == "/api/v1/projects":
			_, _ = w.Write([]byte(`{"id":"proj_2","name":"Q2 Goals"}`))
		case r.Method == http.MethodPost && r.URL.Path == "/api/v1/comments":
			_, _ = w.Write([]byte(`{"id":"cmt_1","content":"Looks good","task_id":"task_2"}`))
		default:
			http.NotFound(w, r)
		}
	})

	srv, err := todoistmcp.NewServer(client, todoistmcp.WithEnableWriteTools(true))
	if err != nil {
		t.Fatalf("NewServer() error = %v", err)
	}
	ctx := authCtx(auth.ScopeRead, auth.ScopeWrite)

	// Read: list projects
	projRes, err := srv.CallTool(ctx, "todoist_list_projects", map[string]any{"limit": 10})
	if err != nil {
		t.Fatalf("CallTool(todoist_list_projects) error = %v", err)
	}
	if projRes.IsError {
		t.Fatalf("CallTool(todoist_list_projects) IsError = true: %s", extractText(t, projRes))
	}
	if txt := extractText(t, projRes); !strings.Contains(txt, "Roadmap") {
		t.Errorf("expected project name in output, got: %s", txt)
	}

	// Read: list tasks
	taskRes, err := srv.CallTool(ctx, "todoist_list_tasks", map[string]any{"project_id": "proj_1"})
	if err != nil {
		t.Fatalf("CallTool(todoist_list_tasks) error = %v", err)
	}
	if taskRes.IsError {
		t.Fatalf("CallTool(todoist_list_tasks) IsError = true: %s", extractText(t, taskRes))
	}
	if txt := extractText(t, taskRes); !strings.Contains(txt, "Ship v0.24.0") {
		t.Errorf("expected task content in output, got: %s", txt)
	}

	// Write: create task
	createRes, err := srv.CallTool(ctx, "todoist_create_task", map[string]any{
		"content":    "Write docs",
		"project_id": "proj_1",
	})
	if err != nil {
		t.Fatalf("CallTool(todoist_create_task) error = %v", err)
	}
	if createRes.IsError {
		t.Fatalf("CallTool(todoist_create_task) IsError = true: %s", extractText(t, createRes))
	}
	if txt := extractText(t, createRes); !strings.Contains(txt, "task_2") {
		t.Errorf("expected task_2 in output, got: %s", txt)
	}

	// Write: close task
	closeRes, err := srv.CallTool(ctx, "todoist_close_task", map[string]any{"task_id": "task_2"})
	if err != nil {
		t.Fatalf("CallTool(todoist_close_task) error = %v", err)
	}
	if closeRes.IsError {
		t.Fatalf("CallTool(todoist_close_task) IsError = true: %s", extractText(t, closeRes))
	}

	// Write: reopen task
	reopenRes, err := srv.CallTool(ctx, "todoist_reopen_task", map[string]any{"task_id": "task_2"})
	if err != nil {
		t.Fatalf("CallTool(todoist_reopen_task) error = %v", err)
	}
	if reopenRes.IsError {
		t.Fatalf("CallTool(todoist_reopen_task) IsError = true: %s", extractText(t, reopenRes))
	}

	// Write: create project
	newProjRes, err := srv.CallTool(ctx, "todoist_create_project", map[string]any{"name": "Q2 Goals"})
	if err != nil {
		t.Fatalf("CallTool(todoist_create_project) error = %v", err)
	}
	if newProjRes.IsError {
		t.Fatalf("CallTool(todoist_create_project) IsError = true: %s", extractText(t, newProjRes))
	}

	// Write: create comment
	cmtRes, err := srv.CallTool(ctx, "todoist_create_comment", map[string]any{
		"content": "Looks good",
		"task_id": "task_2",
	})
	if err != nil {
		t.Fatalf("CallTool(todoist_create_comment) error = %v", err)
	}
	if cmtRes.IsError {
		t.Fatalf("CallTool(todoist_create_comment) IsError = true: %s", extractText(t, cmtRes))
	}
}

func TestCallTool_HTTPErrorDoesNotLeakCredentials(t *testing.T) {
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusUnauthorized)
		_, _ = w.Write([]byte(`{"error":"unauthorized for token ` + testAPIToken + `"}`))
	})

	srv, err := todoistmcp.NewServer(client)
	if err != nil {
		t.Fatalf("NewServer() error = %v", err)
	}

	res, err := srv.CallTool(authCtx(auth.ScopeRead), "todoist_list_projects", map[string]any{})
	if err != nil {
		t.Fatalf("CallTool() unexpected transport error = %v", err)
	}
	if !res.IsError {
		t.Fatalf("expected IsError = true for HTTP 401")
	}

	txt := extractText(t, res)
	if strings.Contains(txt, testAPIToken) {
		t.Fatalf("API token leaked in error response: %s", txt)
	}
	var payload map[string]any
	if err := json.Unmarshal([]byte(txt), &payload); err != nil {
		t.Fatalf("error payload is not valid JSON: %v", err)
	}
	if payload["code"] != sdkmcp.CodeUpstreamUnauthorized {
		t.Errorf("error code = %v, want %q", payload["code"], sdkmcp.CodeUpstreamUnauthorized)
	}
}

func TestRegisterTools_Validation(t *testing.T) {
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})
	if err := todoistmcp.RegisterTools(nil, client); err == nil {
		t.Errorf("RegisterTools(nil, client) expected error")
	}
	srv, err := todoistmcp.NewServer(client)
	if err != nil {
		t.Fatalf("NewServer() error = %v", err)
	}
	if err := todoistmcp.RegisterTools(srv, nil); err == nil {
		t.Errorf("RegisterTools(srv, nil) expected error")
	}
	if err := todoistmcp.RegisterTools(srv, client); err != nil {
		t.Errorf("RegisterTools(srv, client) unexpected error = %v", err)
	}
}

func TestCallTool_Concurrency(t *testing.T) {
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"results":[{"id":"task_1","content":"Concurrent Task"}],"next_cursor":""}`))
	})

	srv, err := todoistmcp.NewServer(client)
	if err != nil {
		t.Fatalf("NewServer() error = %v", err)
	}

	const workers = 12
	var wg sync.WaitGroup
	errs := make(chan error, workers)

	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			res, err := srv.CallTool(authCtx(auth.ScopeRead), "todoist_list_tasks", map[string]any{"limit": 5})
			if err != nil {
				errs <- err
				return
			}
			if res.IsError {
				errs <- sdkmcp.NewToolError("test_error", "unexpected tool error", "")
			}
		}()
	}
	wg.Wait()
	close(errs)

	for err := range errs {
		t.Errorf("concurrent CallTool failed: %v", err)
	}
}
