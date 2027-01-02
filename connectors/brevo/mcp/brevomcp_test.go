package brevomcp_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	brevo "github.com/promovaweb/go-sdk/connectors/brevo"
	brevomcp "github.com/promovaweb/go-sdk/connectors/brevo/mcp"
	sdkmcp "github.com/promovaweb/go-sdk/runtime/mcp"
	"github.com/promovaweb/go-sdk/runtime/mcp/auth"
)

func authCtx(scopes ...string) context.Context {
	return auth.ContextWithIdentity(context.Background(), auth.Identity{
		Subject: "test-user",
		Scopes:  scopes,
	})
}

const testAPIKey = "xkeysib-test-super-secret-api-key-987654321"

func newTestClient(t *testing.T, handler http.HandlerFunc) *brevo.Client {
	t.Helper()
	ts := httptest.NewServer(handler)
	t.Cleanup(ts.Close)

	client, err := brevo.NewClient(
		brevo.WithBaseURL(ts.URL),
		brevo.WithAPIKey(brevo.NewSecret(testAPIKey)),
		brevo.WithRetry(brevo.NoRetry()),
	)
	if err != nil {
		t.Fatalf("brevo.NewClient() error = %v", err)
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

	srv, err := brevomcp.NewServer(client)
	if err != nil {
		t.Fatalf("NewServer() error = %v", err)
	}

	cat := srv.Catalog()
	if len(cat.Tools) == 0 {
		t.Fatalf("expected read-only tools in catalog, got 0")
	}

	found := make(map[string]bool, len(cat.Tools))
	for _, tool := range cat.Tools {
		if !strings.HasPrefix(tool.Name, "brevo_") {
			t.Errorf("tool %q missing brevo_ prefix", tool.Name)
		}
		if tool.Permission != sdkmcp.PermissionRead {
			t.Errorf("tool %q has permission %q in default read-only profile", tool.Name, tool.Permission)
		}
		found[tool.Name] = true
	}

	for _, readTool := range []string{
		"brevo_get_account",
		"brevo_list_contacts",
		"brevo_get_contact",
		"brevo_list_lists",
		"brevo_get_list",
		"brevo_list_folders",
		"brevo_list_templates",
		"brevo_get_template",
		"brevo_list_email_campaigns",
		"brevo_get_email_campaign",
		"brevo_list_senders",
	} {
		if !found[readTool] {
			t.Errorf("missing expected read tool %q in catalog", readTool)
		}
	}

	for _, writeTool := range []string{
		"brevo_create_contact",
		"brevo_update_contact",
		"brevo_add_contacts_to_list",
		"brevo_remove_contacts_from_list",
		"brevo_create_list",
		"brevo_send_transactional_email",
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

	srv, err := brevomcp.NewServer(client, brevomcp.WithEnableWriteTools(true))
	if err != nil {
		t.Fatalf("NewServer(WithEnableWriteTools(true)) error = %v", err)
	}

	cat := srv.Catalog()
	found := make(map[string]bool, len(cat.Tools))
	for _, tool := range cat.Tools {
		found[tool.Name] = true
	}

	for _, name := range []string{
		"brevo_get_account",
		"brevo_list_contacts",
		"brevo_create_contact",
		"brevo_update_contact",
		"brevo_add_contacts_to_list",
		"brevo_remove_contacts_from_list",
		"brevo_create_list",
		"brevo_send_transactional_email",
	} {
		if !found[name] {
			t.Errorf("expected tool %q in write-enabled catalog", name)
		}
	}
}

func TestCallTool_ReadAndWriteAgainstHTTPTest(t *testing.T) {
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if got := r.Header.Get("api-key"); got != testAPIKey {
			w.WriteHeader(http.StatusUnauthorized)
			_, _ = w.Write([]byte(`{"code":"unauthorized","message":"invalid api key"}`))
			return
		}
		w.Header().Set("Content-Type", "application/json")
		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/account":
			_, _ = w.Write([]byte(`{"email":"ops@example.com","companyName":"Promovaweb"}`))
		case r.Method == http.MethodGet && r.URL.Path == "/contacts":
			_, _ = w.Write([]byte(`{"contacts":[{"id":1,"email":"alice@example.com"}],"count":1}`))
		case r.Method == http.MethodGet && r.URL.Path == "/senders":
			_, _ = w.Write([]byte(`{"senders":[{"id":10,"name":"Support","email":"support@example.com","active":true}]}`))
		case r.Method == http.MethodPost && r.URL.Path == "/contacts":
			w.WriteHeader(http.StatusCreated)
			_, _ = w.Write([]byte(`{"id":42}`))
		case r.Method == http.MethodPost && r.URL.Path == "/contacts/lists/5/contacts/add":
			w.WriteHeader(http.StatusCreated)
			_, _ = w.Write([]byte(`{"contacts":{"success":["alice@example.com"],"failure":[]}}`))
		case r.Method == http.MethodPost && r.URL.Path == "/smtp/email":
			w.WriteHeader(http.StatusCreated)
			_, _ = w.Write([]byte(`{"messageId":"<msg-123@example.com>"}`))
		default:
			http.NotFound(w, r)
		}
	})

	srv, err := brevomcp.NewServer(client, brevomcp.WithEnableWriteTools(true))
	if err != nil {
		t.Fatalf("NewServer() error = %v", err)
	}
	ctx := authCtx(auth.ScopeRead, auth.ScopeWrite)

	// Read: get account
	accRes, err := srv.CallTool(ctx, "brevo_get_account", map[string]any{})
	if err != nil {
		t.Fatalf("CallTool(brevo_get_account) error = %v", err)
	}
	if accRes.IsError {
		t.Fatalf("CallTool(brevo_get_account) IsError = true: %s", extractText(t, accRes))
	}
	if txt := extractText(t, accRes); !strings.Contains(txt, "Promovaweb") {
		t.Errorf("expected companyName in output, got: %s", txt)
	}

	// Read: list contacts
	contactsRes, err := srv.CallTool(ctx, "brevo_list_contacts", map[string]any{"limit": 10})
	if err != nil {
		t.Fatalf("CallTool(brevo_list_contacts) error = %v", err)
	}
	if contactsRes.IsError {
		t.Fatalf("CallTool(brevo_list_contacts) IsError = true: %s", extractText(t, contactsRes))
	}
	if txt := extractText(t, contactsRes); !strings.Contains(txt, "alice@example.com") {
		t.Errorf("expected contact email in output, got: %s", txt)
	}

	// Read: list senders
	sendersRes, err := srv.CallTool(ctx, "brevo_list_senders", map[string]any{})
	if err != nil {
		t.Fatalf("CallTool(brevo_list_senders) error = %v", err)
	}
	if sendersRes.IsError {
		t.Fatalf("CallTool(brevo_list_senders) IsError = true: %s", extractText(t, sendersRes))
	}

	// Write: create contact
	createRes, err := srv.CallTool(ctx, "brevo_create_contact", map[string]any{
		"email":    "bob@example.com",
		"list_ids": []int64{5},
	})
	if err != nil {
		t.Fatalf("CallTool(brevo_create_contact) error = %v", err)
	}
	if createRes.IsError {
		t.Fatalf("CallTool(brevo_create_contact) IsError = true: %s", extractText(t, createRes))
	}
	if txt := extractText(t, createRes); !strings.Contains(txt, "42") {
		t.Errorf("expected contact id 42 in output, got: %s", txt)
	}

	// Write: add contacts to list
	addRes, err := srv.CallTool(ctx, "brevo_add_contacts_to_list", map[string]any{
		"list_id": 5,
		"emails":  []string{"alice@example.com"},
	})
	if err != nil {
		t.Fatalf("CallTool(brevo_add_contacts_to_list) error = %v", err)
	}
	if addRes.IsError {
		t.Fatalf("CallTool(brevo_add_contacts_to_list) IsError = true: %s", extractText(t, addRes))
	}

	// Write: send transactional email
	sendRes, err := srv.CallTool(ctx, "brevo_send_transactional_email", map[string]any{
		"sender_email": "support@example.com",
		"sender_name":  "Support",
		"to":           []map[string]any{{"email": "alice@example.com", "name": "Alice"}},
		"subject":      "Hello",
		"html_content": "<p>Welcome!</p>",
	})
	if err != nil {
		t.Fatalf("CallTool(brevo_send_transactional_email) error = %v", err)
	}
	if sendRes.IsError {
		t.Fatalf("CallTool(brevo_send_transactional_email) IsError = true: %s", extractText(t, sendRes))
	}
	if txt := extractText(t, sendRes); !strings.Contains(txt, "msg-123@example.com") {
		t.Errorf("expected messageId in output, got: %s", txt)
	}
}

func TestCallTool_HTTPErrorDoesNotLeakCredentials(t *testing.T) {
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusUnauthorized)
		_, _ = w.Write([]byte(`{"code":"unauthorized","message":"invalid key ` + testAPIKey + `"}`))
	})

	srv, err := brevomcp.NewServer(client)
	if err != nil {
		t.Fatalf("NewServer() error = %v", err)
	}

	res, err := srv.CallTool(authCtx(auth.ScopeRead), "brevo_get_account", map[string]any{})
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
	if err := brevomcp.RegisterTools(nil, client); err == nil {
		t.Errorf("RegisterTools(nil, client) expected error")
	}
	srv, err := brevomcp.NewServer(client)
	if err != nil {
		t.Fatalf("NewServer() error = %v", err)
	}
	if err := brevomcp.RegisterTools(srv, nil); err == nil {
		t.Errorf("RegisterTools(srv, nil) expected error")
	}
	if err := brevomcp.RegisterTools(srv, client); err != nil {
		t.Errorf("RegisterTools(srv, client) unexpected error = %v", err)
	}
}

func TestCallTool_Concurrency(t *testing.T) {
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"contacts":[{"id":1,"email":"concurrent@example.com"}],"count":1}`))
	})

	srv, err := brevomcp.NewServer(client)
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
			res, err := srv.CallTool(authCtx(auth.ScopeRead), "brevo_list_contacts", map[string]any{"limit": 5})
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
