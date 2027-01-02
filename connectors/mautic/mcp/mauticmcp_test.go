package mauticmcp_test

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/promovaweb/go-sdk/connectors/mautic"
	mauticmcp "github.com/promovaweb/go-sdk/connectors/mautic/mcp"
	sdkmcp "github.com/promovaweb/go-sdk/runtime/mcp"
	"github.com/promovaweb/go-sdk/runtime/mcp/auth"
)

func testCtx(write bool) context.Context {
	scopes := []string{auth.ScopeRead}
	if write {
		scopes = append(scopes, auth.ScopeWrite)
	}
	return auth.ContextWithIdentity(context.Background(), auth.Identity{
		Subject: "test-user",
		Scopes:  scopes,
	})
}

func newTestClient(t *testing.T, handler http.Handler) (*mautic.Client, *httptest.Server) {
	t.Helper()
	ts := httptest.NewServer(handler)
	t.Cleanup(ts.Close)

	client, err := mautic.NewClient(
		mautic.WithBaseURL(ts.URL),
		mautic.WithAllowInsecureHTTP(),
		mautic.WithAuth(mautic.BasicAuth("api-user", mautic.NewSecret("super-secret-password-123"))),
	)
	if err != nil {
		t.Fatalf("mautic.NewClient: %v", err)
	}
	return client, ts
}

func resultText(t *testing.T, res *mcp.CallToolResult) string {
	t.Helper()
	if res == nil || len(res.Content) == 0 {
		t.Fatal("expected non-empty CallToolResult content")
	}
	tc, ok := res.Content[0].(*mcp.TextContent)
	if !ok {
		t.Fatalf("expected *mcp.TextContent, got %T", res.Content[0])
	}
	return tc.Text
}

func TestDefaultReadOnlyProfile(t *testing.T) {
	client, _ := newTestClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{}`))
	}))

	srv, err := mauticmcp.NewServer(client)
	if err != nil {
		t.Fatalf("NewServer: %v", err)
	}

	cat := srv.Catalog()
	if len(cat.Tools) != 8 {
		t.Fatalf("expected 8 read-only tools in default catalog, got %d", len(cat.Tools))
	}

	writeNames := map[string]bool{
		"mautic_contacts_create":         true,
		"mautic_contacts_update":         true,
		"mautic_segments_add_contact":    true,
		"mautic_segments_remove_contact": true,
		"mautic_campaigns_add_contact":   true,
		"mautic_tags_create":             true,
	}

	for _, tool := range cat.Tools {
		if !strings.HasPrefix(tool.Name, "mautic_") {
			t.Errorf("tool %q missing mautic_ prefix", tool.Name)
		}
		if writeNames[tool.Name] {
			t.Errorf("write tool %q must not be exposed in default read-only profile", tool.Name)
		}
		if tool.Permission != sdkmcp.PermissionRead {
			t.Errorf("tool %q expected PermissionRead, got %q", tool.Name, tool.Permission)
		}
		if !tool.Annotations.ReadOnlyHint {
			t.Errorf("tool %q expected ReadOnlyHint annotation true", tool.Name)
		}
	}

	if _, err := srv.CallTool(context.Background(), "mautic_contacts_create", map[string]any{"email": "a@b.com"}); err == nil {
		t.Fatal("expected error calling unregistered write tool in default read-only profile")
	}
}

func TestWriteToolsEnabled(t *testing.T) {
	client, _ := newTestClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{}`))
	}))

	srv, err := mauticmcp.NewServer(client, mauticmcp.WithEnableWriteTools(true))
	if err != nil {
		t.Fatalf("NewServer with write tools: %v", err)
	}

	cat := srv.Catalog()
	if len(cat.Tools) != 14 {
		t.Fatalf("expected 14 tools (8 read + 6 write), got %d", len(cat.Tools))
	}

	found := make(map[string]bool, len(cat.Tools))
	for _, tool := range cat.Tools {
		found[tool.Name] = true
	}
	for _, want := range []string{
		"mautic_users_self",
		"mautic_contacts_list",
		"mautic_contacts_get",
		"mautic_contacts_create",
		"mautic_contacts_update",
		"mautic_segments_add_contact",
		"mautic_segments_remove_contact",
		"mautic_campaigns_add_contact",
		"mautic_tags_create",
	} {
		if !found[want] {
			t.Errorf("expected tool %q in catalog", want)
		}
	}
}

func TestReadAndWriteExecution(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/users/self", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"id":1,"username":"admin","email":"admin@example.com"}`))
	})
	mux.HandleFunc("GET /api/contacts", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"total":"1","contacts":{"42":{"id":42,"fields":{"all":{"email":"ana@example.com","firstname":"Ana"}}}}}`))
	})
	mux.HandleFunc("GET /api/contacts/42", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"contact":{"id":42,"fields":{"all":{"email":"ana@example.com","firstname":"Ana"}}}}`))
	})
	mux.HandleFunc("GET /api/segments", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"total":"1","lists":{"7":{"id":7,"name":"VIP"}}}`))
	})
	mux.HandleFunc("GET /api/campaigns", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"total":"1","campaigns":{"9":{"id":9,"name":"Boas-vindas"}}}`))
	})
	mux.HandleFunc("GET /api/emails", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"total":"1","emails":{"11":{"id":11,"name":"Welcome Email"}}}`))
	})
	mux.HandleFunc("GET /api/forms", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"total":"1","forms":{"3":{"id":3,"name":"Newsletter"}}}`))
	})
	mux.HandleFunc("GET /api/tags", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"total":"1","tags":{"5":{"id":5,"tag":"cliente"}}}`))
	})
	mux.HandleFunc("POST /api/contacts/new", func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		var payload map[string]any
		if err := json.Unmarshal(body, &payload); err != nil {
			http.Error(w, "bad json", http.StatusBadRequest)
			return
		}
		if payload["email"] != "novo@example.com" {
			http.Error(w, "unexpected email", http.StatusBadRequest)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		_, _ = w.Write([]byte(`{"contact":{"id":99,"fields":{"all":{"email":"novo@example.com","firstname":"Novo"}}}}`))
	})
	mux.HandleFunc("PATCH /api/contacts/99/edit", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"contact":{"id":99,"fields":{"all":{"email":"novo@example.com","firstname":"Atualizado"}}}}`))
	})
	mux.HandleFunc("POST /api/segments/7/contact/99/add", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"success":true}`))
	})
	mux.HandleFunc("POST /api/segments/7/contact/99/remove", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"success":true}`))
	})
	mux.HandleFunc("POST /api/campaigns/9/contact/99/add", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"success":true}`))
	})
	mux.HandleFunc("POST /api/tags/new", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		_, _ = w.Write([]byte(`{"tag":{"id":12,"tag":"lead-quente"}}`))
	})

	client, _ := newTestClient(t, mux)
	srv, err := mauticmcp.NewServer(client, mauticmcp.WithEnableWriteTools(true))
	if err != nil {
		t.Fatalf("NewServer: %v", err)
	}

	ctx := testCtx(true)

	cases := []struct {
		name     string
		args     map[string]any
		contains string
	}{
		{"mautic_users_self", nil, `"username":"admin"`},
		{"mautic_contacts_list", map[string]any{"search": "email:ana@example.com", "limit": 10}, `"ana@example.com"`},
		{"mautic_contacts_get", map[string]any{"id": 42}, `"id":42`},
		{"mautic_segments_list", nil, `"VIP"`},
		{"mautic_campaigns_list", nil, `"Boas-vindas"`},
		{"mautic_emails_list", nil, `"Welcome Email"`},
		{"mautic_forms_list", nil, `"Newsletter"`},
		{"mautic_tags_list", nil, `"cliente"`},
		{"mautic_contacts_create", map[string]any{"firstname": "Novo", "email": "novo@example.com"}, `"id":99`},
		{"mautic_contacts_update", map[string]any{"id": 99, "firstname": "Atualizado"}, `"Atualizado"`},
		{"mautic_segments_add_contact", map[string]any{"segment_id": 7, "contact_id": 99}, `"success":true`},
		{"mautic_segments_remove_contact", map[string]any{"segment_id": 7, "contact_id": 99}, `"success":true`},
		{"mautic_campaigns_add_contact", map[string]any{"campaign_id": 9, "contact_id": 99}, `"success":true`},
		{"mautic_tags_create", map[string]any{"tag": "lead-quente"}, `"lead-quente"`},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			res, err := srv.CallTool(ctx, tc.name, tc.args)
			if err != nil {
				t.Fatalf("CallTool(%s): %v", tc.name, err)
			}
			if res.IsError {
				t.Fatalf("CallTool(%s) returned error result: %s", tc.name, resultText(t, res))
			}
			got := resultText(t, res)
			if !strings.Contains(got, tc.contains) {
				t.Errorf("CallTool(%s) = %s, want substring %q", tc.name, got, tc.contains)
			}
		})
	}
}

func TestHTTPErrorNoCredentialLeak(t *testing.T) {
	const secretPass = "super-secret-password-123"
	client, _ := newTestClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusUnauthorized)
		_, _ = w.Write([]byte(`{"errors":[{"code":401,"message":"Invalid credentials for ` + secretPass + `"}]}`))
	}))

	srv, err := mauticmcp.NewServer(client)
	if err != nil {
		t.Fatalf("NewServer: %v", err)
	}

	res, err := srv.CallTool(testCtx(false), "mautic_users_self", nil)
	if err != nil {
		t.Fatalf("CallTool returned unexpected transport error: %v", err)
	}
	if !res.IsError {
		t.Fatal("expected IsError=true for HTTP 401")
	}
	text := resultText(t, res)
	if strings.Contains(text, secretPass) {
		t.Fatalf("credential leaked in error response: %s", text)
	}
	if !strings.Contains(text, "upstream_unauthorized") {
		t.Errorf("expected upstream_unauthorized error code in response: %s", text)
	}
}

func TestValidationAndRegisterTools(t *testing.T) {
	if _, err := mauticmcp.NewServer(nil); err == nil {
		t.Fatal("expected NewServer(nil) to fail")
	}

	client, _ := newTestClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"id":1,"username":"admin"}`))
	}))

	if err := mauticmcp.RegisterTools(nil, client); err == nil {
		t.Fatal("expected RegisterTools(nil, client) to fail")
	}

	baseSrv, err := sdkmcp.New(sdkmcp.WithModule(sdkmcp.Module{
		Name:        "dummy",
		Description: "dummy module",
		Tools: []sdkmcp.Tool{
			{
				Name:        "ping",
				Description: "ping",
				Default:     true,
				Permission:  sdkmcp.PermissionRead,
				Annotations: sdkmcp.ReadOnlyAnnotations("Ping"),
				Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
					return map[string]any{"ok": true}, nil
				},
			},
		},
	}))
	if err != nil {
		t.Fatalf("sdkmcp.New: %v", err)
	}
	if err := mauticmcp.RegisterTools(baseSrv, nil); err == nil {
		t.Fatal("expected RegisterTools(srv, nil) to fail")
	}
	if err := mauticmcp.RegisterTools(baseSrv, client); err != nil {
		t.Fatalf("RegisterTools: %v", err)
	}
}

func TestConcurrentCallsRace(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/contacts", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"total":"1","contacts":{"1":{"id":1}}}`))
	})
	mux.HandleFunc("POST /api/tags/new", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		_, _ = w.Write([]byte(`{"tag":{"id":2,"tag":"race-test"}}`))
	})

	client, _ := newTestClient(t, mux)
	srv, err := mauticmcp.NewServer(client, mauticmcp.WithEnableWriteTools(true))
	if err != nil {
		t.Fatalf("NewServer: %v", err)
	}

	const workers = 12
	var wg sync.WaitGroup
	wg.Add(workers)
	for i := range workers {
		go func(idx int) {
			defer wg.Done()
			ctx := testCtx(true)
			var (
				res *mcp.CallToolResult
				err error
			)
			if idx%2 == 0 {
				res, err = srv.CallTool(ctx, "mautic_contacts_list", map[string]any{"limit": 5})
			} else {
				res, err = srv.CallTool(ctx, "mautic_tags_create", map[string]any{"tag": "race-test"})
			}
			if err != nil {
				t.Errorf("worker %d CallTool error: %v", idx, err)
				return
			}
			if res.IsError {
				t.Errorf("worker %d tool error: %s", idx, resultText(t, res))
			}
		}(i)
	}
	wg.Wait()
}
