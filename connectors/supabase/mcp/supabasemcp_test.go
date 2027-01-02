package supabasemcp_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	supabase "github.com/promovaweb/go-sdk/connectors/supabase"
	supabasemcp "github.com/promovaweb/go-sdk/connectors/supabase/mcp"
	sdkmcp "github.com/promovaweb/go-sdk/runtime/mcp"
	"github.com/promovaweb/go-sdk/runtime/mcp/auth"
)

const testAccessToken = "sbp_super_secret_token_do_not_leak_987654"

func authCtx(scopes ...string) context.Context {
	return auth.ContextWithIdentity(context.Background(), auth.Identity{
		Subject: "test-user",
		Scopes:  scopes,
	})
}

func newTestClient(t *testing.T, handler http.HandlerFunc) *supabase.ManagementClient {
	t.Helper()
	ts := httptest.NewServer(handler)
	t.Cleanup(ts.Close)

	client, err := supabase.NewManagementClient(
		supabase.WithBaseURL(ts.URL),
		supabase.WithAccessToken(supabase.NewSecret(testAccessToken)),
	)
	if err != nil {
		t.Fatalf("NewManagementClient: %v", err)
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

func TestNewServer_ReadOnlyByDefault(t *testing.T) {
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`[]`))
	})

	srv, err := supabasemcp.NewServer(client)
	if err != nil {
		t.Fatalf("NewServer: %v", err)
	}

	cat := srv.Catalog()
	if len(cat.Tools) == 0 {
		t.Fatal("expected non-empty catalog")
	}

	seen := make(map[string]bool, len(cat.Tools))
	for _, entry := range cat.Tools {
		seen[entry.Name] = true
		if !strings.HasPrefix(entry.Name, "supabase_") {
			t.Errorf("tool %q missing supabase_ prefix", entry.Name)
		}
		if entry.Permission != sdkmcp.PermissionRead {
			t.Errorf("default fail-closed profile exposed write tool %q (permission=%q)", entry.Name, entry.Permission)
		}
	}

	for _, readTool := range []string{
		"supabase_list_organizations",
		"supabase_list_projects",
		"supabase_get_project",
		"supabase_query_readonly",
		"supabase_list_functions",
		"supabase_list_branches",
		"supabase_list_storage_buckets",
		"supabase_get_security_advisors",
	} {
		if !seen[readTool] {
			t.Errorf("expected read tool %q in default catalog", readTool)
		}
	}

	for _, writeTool := range []string{
		"supabase_update_project",
		"supabase_pause_project",
		"supabase_apply_migration",
		"supabase_run_query",
		"supabase_create_branch",
		"supabase_delete_branch",
	} {
		if seen[writeTool] {
			t.Errorf("write tool %q must not be exposed in default read-only profile", writeTool)
		}
		if _, err := srv.CallTool(context.Background(), writeTool, map[string]any{"ref": "abc"}); err == nil {
			t.Errorf("expected CallTool(%q) to fail in read-only profile", writeTool)
		}
	}
}

func TestNewServer_WithEnableWriteTools(t *testing.T) {
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{}`))
	})

	srv, err := supabasemcp.NewServer(client, supabasemcp.WithEnableWriteTools(true))
	if err != nil {
		t.Fatalf("NewServer(write): %v", err)
	}

	seen := make(map[string]bool)
	var writeCount int
	for _, entry := range srv.Catalog().Tools {
		seen[entry.Name] = true
		if entry.Permission == sdkmcp.PermissionWrite {
			writeCount++
		}
	}
	if writeCount == 0 {
		t.Fatal("expected write tools when WithEnableWriteTools(true)")
	}
	for _, expected := range []string{
		"supabase_update_project",
		"supabase_pause_project",
		"supabase_restore_project",
		"supabase_restart_project",
		"supabase_apply_migration",
		"supabase_run_query",
		"supabase_create_branch",
		"supabase_delete_branch",
	} {
		if !seen[expected] {
			t.Errorf("expected write tool %q in catalog", expected)
		}
	}
}

func TestCallTool_ReadAndWriteExecution(t *testing.T) {
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if got := r.Header.Get("Authorization"); got != "Bearer "+testAccessToken {
			t.Errorf("unexpected Authorization header: %q", got)
		}
		w.Header().Set("Content-Type", "application/json")

		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/v1/projects":
			_, _ = w.Write([]byte(`[{"id":"proj-1","name":"Prod","status":"ACTIVE_HEALTHY"}]`))
		case r.Method == http.MethodGet && r.URL.Path == "/v1/projects/proj-1":
			_, _ = w.Write([]byte(`{"id":"proj-1","name":"Prod","status":"ACTIVE_HEALTHY"}`))
		case r.Method == http.MethodPost && r.URL.Path == "/v1/projects/proj-1/database/query/read-only":
			_, _ = w.Write([]byte(`[{"now":"2027-01-02T00:00:00Z"}]`))
		case r.Method == http.MethodPatch && r.URL.Path == "/v1/projects/proj-1":
			_, _ = w.Write([]byte(`{"id":1,"ref":"proj-1","name":"Prod Renamed"}`))
		case r.Method == http.MethodPost && r.URL.Path == "/v1/projects/proj-1/pause":
			w.WriteHeader(http.StatusOK)
		case r.Method == http.MethodPost && r.URL.Path == "/v1/projects/proj-1/database/migrations":
			w.WriteHeader(http.StatusOK)
		case r.Method == http.MethodPost && r.URL.Path == "/v1/projects/proj-1/branches":
			_, _ = w.Write([]byte(`{"id":"br-1","name":"feat-mcp"}`))
		default:
			w.WriteHeader(http.StatusNotFound)
			_, _ = w.Write([]byte(`{"message":"not found"}`))
		}
	})

	srv, err := supabasemcp.NewServer(client, supabasemcp.WithEnableWriteTools(true))
	if err != nil {
		t.Fatalf("NewServer: %v", err)
	}

	ctx := authCtx("read", "write")

	// Read: list_projects
	res, err := srv.CallTool(ctx, "supabase_list_projects", map[string]any{})
	if err != nil {
		t.Fatalf("supabase_list_projects failed: %v", err)
	}
	if res.IsError || !strings.Contains(extractText(t, res), "proj-1") {
		t.Fatalf("unexpected list_projects result: isError=%v text=%s", res.IsError, extractText(t, res))
	}

	// Read: query_readonly
	res, err = srv.CallTool(ctx, "supabase_query_readonly", map[string]any{"ref": "proj-1", "query": "select now()"})
	if err != nil {
		t.Fatalf("supabase_query_readonly failed: %v", err)
	}
	if res.IsError || !strings.Contains(extractText(t, res), "2027-01-02T00:00:00Z") {
		t.Fatalf("unexpected query_readonly result: isError=%v text=%s", res.IsError, extractText(t, res))
	}

	// Write: update_project
	res, err = srv.CallTool(ctx, "supabase_update_project", map[string]any{"ref": "proj-1", "name": "Prod Renamed"})
	if err != nil {
		t.Fatalf("supabase_update_project failed: %v", err)
	}
	if res.IsError || !strings.Contains(extractText(t, res), "Prod Renamed") {
		t.Fatalf("unexpected update_project result: isError=%v text=%s", res.IsError, extractText(t, res))
	}

	// Write: pause_project
	res, err = srv.CallTool(ctx, "supabase_pause_project", map[string]any{"ref": "proj-1"})
	if err != nil {
		t.Fatalf("supabase_pause_project failed: %v", err)
	}
	if res.IsError || !strings.Contains(extractText(t, res), "paused") {
		t.Fatalf("unexpected pause_project result: isError=%v text=%s", res.IsError, extractText(t, res))
	}

	// Write: apply_migration
	res, err = srv.CallTool(ctx, "supabase_apply_migration", map[string]any{"ref": "proj-1", "name": "init", "query": "create table t(id int);"})
	if err != nil {
		t.Fatalf("supabase_apply_migration failed: %v", err)
	}
	if res.IsError || !strings.Contains(extractText(t, res), `"applied":true`) {
		t.Fatalf("unexpected apply_migration result: isError=%v text=%s", res.IsError, extractText(t, res))
	}

	// Write: create_branch
	res, err = srv.CallTool(ctx, "supabase_create_branch", map[string]any{"ref": "proj-1", "branch_name": "feat-mcp"})
	if err != nil {
		t.Fatalf("supabase_create_branch failed: %v", err)
	}
	if res.IsError || !strings.Contains(extractText(t, res), "feat-mcp") {
		t.Fatalf("unexpected create_branch result: isError=%v text=%s", res.IsError, extractText(t, res))
	}
}

func TestCallTool_HTTPErrorDoesNotLeakCredentials(t *testing.T) {
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusUnauthorized)
		// Simulate an upstream echoing back the bearer token in error body.
		_, _ = w.Write([]byte(`{"message":"invalid token ` + testAccessToken + `"}`))
	})

	srv, err := supabasemcp.NewServer(client)
	if err != nil {
		t.Fatalf("NewServer: %v", err)
	}

	res, err := srv.CallTool(authCtx("read"), "supabase_list_projects", map[string]any{})
	if err != nil {
		if strings.Contains(err.Error(), testAccessToken) {
			t.Fatalf("error leaked access token: %v", err)
		}
		return
	}
	if !res.IsError {
		t.Fatalf("expected IsError=true on HTTP 401, got: %s", extractText(t, res))
	}
	text := extractText(t, res)
	if !strings.Contains(text, "upstream_unauthorized") {
		t.Fatalf("expected upstream_unauthorized error code, got: %s", text)
	}
	if strings.Contains(text, testAccessToken) {
		t.Fatalf("tool error payload leaked access token: %s", text)
	}
}

func TestRegisterTools_ValidationAndRegistration(t *testing.T) {
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`[]`))
	})

	if _, err := supabasemcp.NewServer(nil); err == nil {
		t.Error("expected error for nil client in NewServer")
	}
	if err := supabasemcp.RegisterTools(nil, client); err == nil {
		t.Error("expected error for nil server in RegisterTools")
	}

	srv, err := sdkmcp.New(
		sdkmcp.WithBranding(sdkmcp.Branding{Name: "custom", Version: "0.0.1"}),
		sdkmcp.WithModule(sdkmcp.Module{
			Name:        "base",
			Description: "base",
			Tools: []sdkmcp.Tool{
				{
					Name:        "ping",
					Description: "ping",
					Group:       "base",
					Default:     true,
					Permission:  sdkmcp.PermissionRead,
					Annotations: sdkmcp.ReadOnlyAnnotations("ping"),
					Handler: func(_ context.Context, _ sdkmcp.ToolCall) (any, error) {
						return map[string]any{"ok": true}, nil
					},
				},
			},
		}),
	)
	if err != nil {
		t.Fatalf("sdkmcp.New: %v", err)
	}
	if err := supabasemcp.RegisterTools(srv, nil); err == nil {
		t.Error("expected error for nil client in RegisterTools")
	}
	if err := supabasemcp.RegisterTools(srv, client); err != nil {
		t.Fatalf("RegisterTools failed: %v", err)
	}
}

func TestConcurrentCatalogAndCallTool(t *testing.T) {
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/v1/projects":
			_, _ = w.Write([]byte(`[{"id":"proj-1","name":"Prod"}]`))
		case "/v1/organizations":
			_, _ = w.Write([]byte(`[{"id":"org-1","name":"Acme"}]`))
		default:
			_, _ = w.Write([]byte(`[]`))
		}
	})

	srv, err := supabasemcp.NewServer(client)
	if err != nil {
		t.Fatalf("NewServer: %v", err)
	}

	ctx := authCtx("read")
	const workers = 16
	var wg sync.WaitGroup
	wg.Add(workers)
	for i := range workers {
		go func(idx int) {
			defer wg.Done()
			if len(srv.Catalog().Tools) == 0 {
				t.Errorf("worker %d: empty catalog", idx)
				return
			}
			tool := "supabase_list_projects"
			if idx%2 == 1 {
				tool = "supabase_list_organizations"
			}
			res, err := srv.CallTool(ctx, tool, map[string]any{})
			if err != nil || res.IsError {
				t.Errorf("worker %d: CallTool(%s) failed: err=%v isError=%v", idx, tool, err, res != nil && res.IsError)
			}
		}(i)
	}
	wg.Wait()
}
