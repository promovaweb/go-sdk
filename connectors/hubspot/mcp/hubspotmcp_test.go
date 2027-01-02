package hubspotmcp_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	hubspot "github.com/promovaweb/go-sdk/connectors/hubspot"
	hubspotmcp "github.com/promovaweb/go-sdk/connectors/hubspot/mcp"
	sdkmcp "github.com/promovaweb/go-sdk/runtime/mcp"
	"github.com/promovaweb/go-sdk/runtime/mcp/auth"
)

func authCtx(scopes ...string) context.Context {
	return auth.ContextWithIdentity(context.Background(), auth.Identity{
		Subject: "test-user",
		Scopes:  scopes,
	})
}

const testAccessToken = "pat-na1-hubspot_test_super_secret_token_987654321"

func newTestClient(t *testing.T, handler http.HandlerFunc) *hubspot.Client {
	t.Helper()
	ts := httptest.NewServer(handler)
	t.Cleanup(ts.Close)

	client, err := hubspot.NewClient(
		hubspot.WithBaseURL(ts.URL),
		hubspot.WithAccessToken(hubspot.NewSecret(testAccessToken)),
		hubspot.WithRetry(hubspot.NoRetry()),
	)
	if err != nil {
		t.Fatalf("hubspot.NewClient() error = %v", err)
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

	srv, err := hubspotmcp.NewServer(client)
	if err != nil {
		t.Fatalf("NewServer() error = %v", err)
	}

	cat := srv.Catalog()
	if len(cat.Tools) == 0 {
		t.Fatalf("expected read-only tools in catalog, got 0")
	}

	found := make(map[string]bool, len(cat.Tools))
	for _, tool := range cat.Tools {
		if !strings.HasPrefix(tool.Name, "hubspot_") {
			t.Errorf("tool %q missing hubspot_ prefix", tool.Name)
		}
		if tool.Permission != sdkmcp.PermissionRead {
			t.Errorf("tool %q has permission %q in default read-only profile", tool.Name, tool.Permission)
		}
		found[tool.Name] = true
	}

	for _, name := range []string{
		"hubspot_list_contacts",
		"hubspot_get_contact",
		"hubspot_list_companies",
		"hubspot_get_company",
		"hubspot_list_deals",
		"hubspot_get_deal",
		"hubspot_list_pipelines",
		"hubspot_list_owners",
		"hubspot_list_properties",
		"hubspot_list_associations",
	} {
		if !found[name] {
			t.Errorf("missing expected read tool %q in catalog", name)
		}
	}

	for _, writeTool := range []string{
		"hubspot_create_contact",
		"hubspot_update_contact",
		"hubspot_create_company",
		"hubspot_create_deal",
		"hubspot_update_deal",
		"hubspot_create_association",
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

	srv, err := hubspotmcp.NewServer(client, hubspotmcp.WithEnableWriteTools(true))
	if err != nil {
		t.Fatalf("NewServer(WithEnableWriteTools(true)) error = %v", err)
	}

	cat := srv.Catalog()
	found := make(map[string]bool, len(cat.Tools))
	for _, tool := range cat.Tools {
		found[tool.Name] = true
	}

	for _, name := range []string{
		"hubspot_list_contacts",
		"hubspot_get_contact",
		"hubspot_list_deals",
		"hubspot_list_pipelines",
		"hubspot_create_contact",
		"hubspot_update_contact",
		"hubspot_create_company",
		"hubspot_create_deal",
		"hubspot_update_deal",
		"hubspot_create_association",
	} {
		if !found[name] {
			t.Errorf("expected tool %q in write-enabled catalog", name)
		}
	}
}

func TestCallTool_ReadAndWriteAgainstHTTPTest(t *testing.T) {
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if got := r.Header.Get("Authorization"); got != "Bearer "+testAccessToken {
			w.WriteHeader(http.StatusUnauthorized)
			_, _ = w.Write([]byte(`{"status":"error","message":"invalid token"}`))
			return
		}
		w.Header().Set("Content-Type", "application/json")
		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/crm/v3/objects/contacts":
			_, _ = w.Write([]byte(`{"results":[{"id":"101","properties":{"email":"alice@example.com","firstname":"Alice"}}]}`))
		case r.Method == http.MethodGet && r.URL.Path == "/crm/v3/objects/contacts/101":
			_, _ = w.Write([]byte(`{"id":"101","properties":{"email":"alice@example.com","firstname":"Alice"}}`))
		case r.Method == http.MethodGet && r.URL.Path == "/crm/v3/pipelines/deals":
			_, _ = w.Write([]byte(`{"results":[{"id":"default","label":"Sales Pipeline","stages":[{"id":"appointmentscheduled","label":"Appointment Scheduled"}]}]}`))
		case r.Method == http.MethodPost && r.URL.Path == "/crm/v3/objects/contacts":
			_, _ = w.Write([]byte(`{"id":"102","properties":{"email":"bob@example.com","firstname":"Bob"}}`))
		case r.Method == http.MethodPatch && r.URL.Path == "/crm/v3/objects/deals/501":
			_, _ = w.Write([]byte(`{"id":"501","properties":{"dealstage":"closedwon"}}`))
		case r.Method == http.MethodPut && r.URL.Path == "/crm/v4/objects/contacts/101/associations/default/companies/201":
			_, _ = w.Write([]byte(`{"status":"COMPLETE","results":[{"from":{"id":"101"},"to":{"id":"201"},"associationSpec":{"associationCategory":"HUBSPOT_DEFINED","associationTypeId":1}}]}`))
		default:
			http.NotFound(w, r)
		}
	})

	srv, err := hubspotmcp.NewServer(client, hubspotmcp.WithEnableWriteTools(true))
	if err != nil {
		t.Fatalf("NewServer() error = %v", err)
	}
	ctx := authCtx(auth.ScopeRead, auth.ScopeWrite)

	// Read: list contacts
	res, err := srv.CallTool(ctx, "hubspot_list_contacts", map[string]any{"limit": 10})
	if err != nil {
		t.Fatalf("CallTool(hubspot_list_contacts) error = %v", err)
	}
	if res.IsError {
		t.Fatalf("CallTool(hubspot_list_contacts) IsError = true: %s", extractText(t, res))
	}
	if txt := extractText(t, res); !strings.Contains(txt, "alice@example.com") {
		t.Errorf("expected contact email in output, got: %s", txt)
	}

	// Read: list pipelines
	pipeRes, err := srv.CallTool(ctx, "hubspot_list_pipelines", map[string]any{"object_type": "deals"})
	if err != nil {
		t.Fatalf("CallTool(hubspot_list_pipelines) error = %v", err)
	}
	if pipeRes.IsError {
		t.Fatalf("CallTool(hubspot_list_pipelines) IsError = true: %s", extractText(t, pipeRes))
	}
	if txt := extractText(t, pipeRes); !strings.Contains(txt, "Sales Pipeline") {
		t.Errorf("expected pipeline label in output, got: %s", txt)
	}

	// Write: create contact
	createRes, err := srv.CallTool(ctx, "hubspot_create_contact", map[string]any{
		"properties": map[string]any{
			"email":     "bob@example.com",
			"firstname": "Bob",
		},
	})
	if err != nil {
		t.Fatalf("CallTool(hubspot_create_contact) error = %v", err)
	}
	if createRes.IsError {
		t.Fatalf("CallTool(hubspot_create_contact) IsError = true: %s", extractText(t, createRes))
	}
	if txt := extractText(t, createRes); !strings.Contains(txt, "102") {
		t.Errorf("expected created contact ID 102 in output, got: %s", txt)
	}

	// Write: update deal
	dealRes, err := srv.CallTool(ctx, "hubspot_update_deal", map[string]any{
		"deal_id": "501",
		"properties": map[string]any{
			"dealstage": "closedwon",
		},
	})
	if err != nil {
		t.Fatalf("CallTool(hubspot_update_deal) error = %v", err)
	}
	if dealRes.IsError {
		t.Fatalf("CallTool(hubspot_update_deal) IsError = true: %s", extractText(t, dealRes))
	}

	// Write: create association
	assocRes, err := srv.CallTool(ctx, "hubspot_create_association", map[string]any{
		"from_object_type": "contacts",
		"from_object_id":   "101",
		"to_object_type":   "companies",
		"to_object_id":     "201",
	})
	if err != nil {
		t.Fatalf("CallTool(hubspot_create_association) error = %v", err)
	}
	if assocRes.IsError {
		t.Fatalf("CallTool(hubspot_create_association) IsError = true: %s", extractText(t, assocRes))
	}
}

func TestCallTool_HTTPErrorDoesNotLeakCredentials(t *testing.T) {
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusUnauthorized)
		_, _ = w.Write([]byte(`{"status":"error","message":"unauthorized for token ` + testAccessToken + `"}`))
	})

	srv, err := hubspotmcp.NewServer(client)
	if err != nil {
		t.Fatalf("NewServer() error = %v", err)
	}

	res, err := srv.CallTool(authCtx(auth.ScopeRead), "hubspot_list_contacts", map[string]any{})
	if err != nil {
		t.Fatalf("CallTool() unexpected transport error = %v", err)
	}
	if !res.IsError {
		t.Fatalf("expected IsError = true for HTTP 401")
	}

	txt := extractText(t, res)
	if strings.Contains(txt, testAccessToken) {
		t.Fatalf("access token leaked in error response: %s", txt)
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
	if err := hubspotmcp.RegisterTools(nil, client); err == nil {
		t.Errorf("RegisterTools(nil, client) expected error")
	}
	srv, err := hubspotmcp.NewServer(client)
	if err != nil {
		t.Fatalf("NewServer() error = %v", err)
	}
	if err := hubspotmcp.RegisterTools(srv, nil); err == nil {
		t.Errorf("RegisterTools(srv, nil) expected error")
	}
	if err := hubspotmcp.RegisterTools(srv, client); err != nil {
		t.Errorf("RegisterTools(srv, client) unexpected error = %v", err)
	}
}

func TestCallTool_Concurrency(t *testing.T) {
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"results":[{"id":"101","properties":{"email":"concurrent@example.com"}}]}`))
	})

	srv, err := hubspotmcp.NewServer(client)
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
			res, err := srv.CallTool(authCtx(auth.ScopeRead), "hubspot_list_contacts", map[string]any{"limit": 5})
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
