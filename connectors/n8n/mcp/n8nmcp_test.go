package n8nmcp_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	n8n "github.com/promovaweb/go-sdk/connectors/n8n"
	n8nmcp "github.com/promovaweb/go-sdk/connectors/n8n/mcp"
	sdkmcp "github.com/promovaweb/go-sdk/runtime/mcp"
	"github.com/promovaweb/go-sdk/runtime/mcp/auth"
)

func authCtx(scopes ...string) context.Context {
	return auth.ContextWithIdentity(context.Background(), auth.Identity{
		Subject: "test-user",
		Scopes:  scopes,
	})
}

const testAPIKey = "n8n_test_super_secret_api_key_987654321"

func newTestClient(t *testing.T, handler http.HandlerFunc) *n8n.Client {
	t.Helper()
	ts := httptest.NewServer(handler)
	t.Cleanup(ts.Close)

	client, err := n8n.NewClient(
		n8n.WithBaseURL(ts.URL),
		n8n.WithAPIKey(n8n.NewSecret(testAPIKey)),
		n8n.WithAllowInsecureHTTP(),
	)
	if err != nil {
		t.Fatalf("n8n.NewClient() error = %v", err)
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

	srv, err := n8nmcp.NewServer(client)
	if err != nil {
		t.Fatalf("NewServer() error = %v", err)
	}

	cat := srv.Catalog()
	if len(cat.Tools) == 0 {
		t.Fatalf("expected read-only tools in catalog, got 0")
	}

	found := make(map[string]bool, len(cat.Tools))
	for _, tool := range cat.Tools {
		if !strings.HasPrefix(tool.Name, "n8n_") {
			t.Errorf("tool %q missing n8n_ prefix", tool.Name)
		}
		if tool.Permission != sdkmcp.PermissionRead {
			t.Errorf("tool %q has permission %q in default read-only profile", tool.Name, tool.Permission)
		}
		found[tool.Name] = true
	}

	if !found["n8n_list_workflows"] || !found["n8n_get_workflow"] || !found["n8n_list_executions"] {
		t.Errorf("missing expected core read tools in catalog: %v", found)
	}
	for _, writeTool := range []string{"n8n_publish_workflow", "n8n_unpublish_workflow", "n8n_retry_execution", "n8n_create_tag"} {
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

	srv, err := n8nmcp.NewServer(client, n8nmcp.WithEnableWriteTools(true))
	if err != nil {
		t.Fatalf("NewServer(WithEnableWriteTools(true)) error = %v", err)
	}

	cat := srv.Catalog()
	found := make(map[string]bool, len(cat.Tools))
	for _, tool := range cat.Tools {
		found[tool.Name] = true
	}

	for _, name := range []string{
		"n8n_list_workflows",
		"n8n_get_workflow",
		"n8n_publish_workflow",
		"n8n_unpublish_workflow",
		"n8n_activate_workflow",
		"n8n_deactivate_workflow",
		"n8n_retry_execution",
		"n8n_stop_execution",
		"n8n_create_tag",
		"n8n_update_tag",
	} {
		if !found[name] {
			t.Errorf("expected tool %q in write-enabled catalog", name)
		}
	}
}

func TestCallTool_ReadAndWriteAgainstHTTPTest(t *testing.T) {
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if got := r.Header.Get("X-N8N-API-KEY"); got != testAPIKey {
			w.WriteHeader(http.StatusUnauthorized)
			_, _ = w.Write([]byte(`{"message":"invalid api key"}`))
			return
		}
		w.Header().Set("Content-Type", "application/json")
		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/api/v1/workflows":
			_, _ = w.Write([]byte(`{"data":[{"id":"wf_1","name":"Daily Sync","active":true}],"nextCursor":""}`))
		case r.Method == http.MethodGet && r.URL.Path == "/api/v1/workflows/wf_1":
			_, _ = w.Write([]byte(`{"id":"wf_1","name":"Daily Sync","active":true,"nodes":[],"connections":{}}`))
		case r.Method == http.MethodGet && r.URL.Path == "/api/v1/variables":
			_, _ = w.Write([]byte(`{"data":[{"id":"var_1","key":"DB_PASS","value":"super_secret_var_value"}],"nextCursor":""}`))
		case r.Method == http.MethodPost && r.URL.Path == "/api/v1/workflows/wf_1/publish":
			_, _ = w.Write([]byte(`{"id":"wf_1","name":"Daily Sync","active":true}`))
		case r.Method == http.MethodPost && r.URL.Path == "/api/v1/tags":
			_, _ = w.Write([]byte(`{"id":"tag_1","name":"production"}`))
		case r.Method == http.MethodPost && r.URL.Path == "/api/v1/executions/ex_9/retry":
			_, _ = w.Write([]byte(`{"id":"ex_10","status":"running","workflowId":"wf_1"}`))
		default:
			http.NotFound(w, r)
		}
	})

	srv, err := n8nmcp.NewServer(client, n8nmcp.WithEnableWriteTools(true))
	if err != nil {
		t.Fatalf("NewServer() error = %v", err)
	}
	ctx := authCtx(auth.ScopeRead, auth.ScopeWrite)

	// Read: list workflows
	res, err := srv.CallTool(ctx, "n8n_list_workflows", map[string]any{"limit": 10})
	if err != nil {
		t.Fatalf("CallTool(n8n_list_workflows) error = %v", err)
	}
	if res.IsError {
		t.Fatalf("CallTool(n8n_list_workflows) IsError = true: %s", extractText(t, res))
	}
	if txt := extractText(t, res); !strings.Contains(txt, "Daily Sync") {
		t.Errorf("expected workflow name in output, got: %s", txt)
	}

	// Read: list variables must redact secret values
	varRes, err := srv.CallTool(ctx, "n8n_list_variables", map[string]any{})
	if err != nil {
		t.Fatalf("CallTool(n8n_list_variables) error = %v", err)
	}
	varTxt := extractText(t, varRes)
	if strings.Contains(varTxt, "super_secret_var_value") {
		t.Fatalf("variable value leaked in tool output: %s", varTxt)
	}
	if !strings.Contains(varTxt, "[REDACTED]") {
		t.Errorf("expected [REDACTED] placeholder in variable output, got: %s", varTxt)
	}

	// Write: publish workflow
	pubRes, err := srv.CallTool(ctx, "n8n_publish_workflow", map[string]any{
		"workflow_id": "wf_1",
		"name":        "v1.0",
	})
	if err != nil {
		t.Fatalf("CallTool(n8n_publish_workflow) error = %v", err)
	}
	if pubRes.IsError {
		t.Fatalf("CallTool(n8n_publish_workflow) IsError = true: %s", extractText(t, pubRes))
	}

	// Write: create tag
	tagRes, err := srv.CallTool(ctx, "n8n_create_tag", map[string]any{"name": "production"})
	if err != nil {
		t.Fatalf("CallTool(n8n_create_tag) error = %v", err)
	}
	if tagRes.IsError {
		t.Fatalf("CallTool(n8n_create_tag) IsError = true: %s", extractText(t, tagRes))
	}
	if txt := extractText(t, tagRes); !strings.Contains(txt, "tag_1") {
		t.Errorf("expected tag_1 in output, got: %s", txt)
	}

	// Write: retry execution
	retryRes, err := srv.CallTool(ctx, "n8n_retry_execution", map[string]any{"execution_id": "ex_9"})
	if err != nil {
		t.Fatalf("CallTool(n8n_retry_execution) error = %v", err)
	}
	if retryRes.IsError {
		t.Fatalf("CallTool(n8n_retry_execution) IsError = true: %s", extractText(t, retryRes))
	}
}

func TestCallTool_HTTPErrorDoesNotLeakCredentials(t *testing.T) {
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusUnauthorized)
		_, _ = w.Write([]byte(`{"message":"unauthorized for key ` + testAPIKey + `"}`))
	})

	srv, err := n8nmcp.NewServer(client)
	if err != nil {
		t.Fatalf("NewServer() error = %v", err)
	}

	res, err := srv.CallTool(authCtx(auth.ScopeRead), "n8n_list_workflows", map[string]any{})
	if err != nil {
		t.Fatalf("CallTool() unexpected transport error = %v", err)
	}
	if !res.IsError {
		t.Fatalf("expected IsError = true for HTTP 401")
	}

	txt := extractText(t, res)
	if strings.Contains(txt, testAPIKey) {
		t.Fatalf("API key leaked in error response: %s", txt)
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
	if err := n8nmcp.RegisterTools(nil, client); err == nil {
		t.Errorf("RegisterTools(nil, client) expected error")
	}
	srv, err := n8nmcp.NewServer(client)
	if err != nil {
		t.Fatalf("NewServer() error = %v", err)
	}
	if err := n8nmcp.RegisterTools(srv, nil); err == nil {
		t.Errorf("RegisterTools(srv, nil) expected error")
	}
	if err := n8nmcp.RegisterTools(srv, client); err != nil {
		t.Errorf("RegisterTools(srv, client) unexpected error = %v", err)
	}
}

func TestCallTool_Concurrency(t *testing.T) {
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"data":[{"id":"wf_1","name":"Concurrent Flow","active":true}],"nextCursor":""}`))
	})

	srv, err := n8nmcp.NewServer(client)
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
			res, err := srv.CallTool(authCtx(auth.ScopeRead), "n8n_list_workflows", map[string]any{"limit": 5})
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
