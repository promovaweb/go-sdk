package chatwootmcp_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/promovaweb/go-sdk/connectors/chatwoot"
	chatwootmcp "github.com/promovaweb/go-sdk/connectors/chatwoot/mcp"
	"github.com/promovaweb/go-sdk/runtime/mcp/auth"
)

func authCtx() context.Context {
	return auth.ContextWithIdentity(context.Background(), auth.Identity{
		Subject: "test-user",
		Scopes:  []string{"read", "write"},
	})
}

const testSecretToken = "cw_test_super_secret_token_987654321"

func newTestClient(t *testing.T, handler http.Handler) (*chatwoot.Client, *httptest.Server) {
	t.Helper()
	ts := httptest.NewServer(handler)
	t.Cleanup(ts.Close)

	client, err := chatwoot.NewClient(
		chatwoot.WithBaseURL(ts.URL),
		chatwoot.WithAllowInsecureHTTP(),
		chatwoot.WithBearerToken(chatwoot.NewSecret(testSecretToken)),
	)
	if err != nil {
		t.Fatalf("chatwoot.NewClient: %v", err)
	}
	return client, ts
}

func resultText(t *testing.T, res *mcp.CallToolResult) string {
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

func TestNewServerNilClient(t *testing.T) {
	if _, err := chatwootmcp.NewServer(nil); err == nil {
		t.Fatal("expected error for nil client")
	}
	if err := chatwootmcp.RegisterTools(nil, nil); err == nil {
		t.Fatal("expected error for nil server and client")
	}
}

func TestReadOnlyDefaultProfile(t *testing.T) {
	client, _ := newTestClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{}`))
	}))

	srv, err := chatwootmcp.NewServer(client)
	if err != nil {
		t.Fatalf("NewServer: %v", err)
	}

	cat := srv.Catalog()
	if len(cat.Tools) == 0 {
		t.Fatal("expected read-only tools in catalog")
	}

	names := make(map[string]bool, len(cat.Tools))
	for _, tool := range cat.Tools {
		names[tool.Name] = true
		if !strings.HasPrefix(tool.Name, "chatwoot_") {
			t.Errorf("tool %q missing chatwoot_ prefix", tool.Name)
		}
		if tool.Annotations == nil || !tool.Annotations.ReadOnlyHint {
			t.Errorf("default profile tool %q must have ReadOnlyHint=true", tool.Name)
		}
	}

	for _, writeTool := range []string{
		"chatwoot_contacts_create",
		"chatwoot_conversations_create",
		"chatwoot_conversations_toggle_status",
		"chatwoot_conversations_assign",
		"chatwoot_messages_create",
	} {
		if names[writeTool] {
			t.Errorf("write tool %q must not be exposed in default read-only profile", writeTool)
		}
		if _, err := srv.CallTool(context.Background(), writeTool, map[string]any{"account_id": 1}); err == nil {
			t.Errorf("calling unregistered write tool %q should return an error", writeTool)
		}
	}
}

func TestWriteEnabledProfileAndExecution(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/v1/profile", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"id":7,"name":"Ana","email":"ana@example.com","account_id":1}`))
	})
	mux.HandleFunc("GET /api/v1/accounts/1", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"id":1,"name":"Acme Support","locale":"pt_BR"}`))
	})
	mux.HandleFunc("GET /api/v1/accounts/1/contacts", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"meta":{"count":1,"current_page":"1"},"payload":[{"id":42,"name":"Joao","email":"joao@example.com"}]}`))
	})
	mux.HandleFunc("GET /api/v1/accounts/1/conversations/100/messages", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"payload":[{"id":501,"content":"Oi","message_type":0,"conversation_id":100}]}`))
	})
	mux.HandleFunc("POST /api/v1/accounts/1/contacts", func(w http.ResponseWriter, r *http.Request) {
		var body map[string]any
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"payload":{"contact":{"id":99,"name":"Maria","email":"maria@example.com"}}}`))
	})
	mux.HandleFunc("POST /api/v1/accounts/1/conversations/100/messages", func(w http.ResponseWriter, r *http.Request) {
		var body map[string]any
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"id":502,"content":"Nota interna","message_type":1,"private":true,"conversation_id":100}`))
	})
	mux.HandleFunc("POST /api/v1/accounts/1/conversations/100/toggle_status", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"payload":{"success":true,"current_status":"resolved","conversation_id":100,"account_id":1}}`))
	})

	client, _ := newTestClient(t, mux)
	srv, err := chatwootmcp.NewServer(client, chatwootmcp.WithEnableWriteTools(true))
	if err != nil {
		t.Fatalf("NewServer: %v", err)
	}

	cat := srv.Catalog()
	names := make(map[string]bool, len(cat.Tools))
	for _, tool := range cat.Tools {
		names[tool.Name] = true
	}
	for _, expected := range []string{
		"chatwoot_profile_get",
		"chatwoot_account_get",
		"chatwoot_contacts_list",
		"chatwoot_messages_list",
		"chatwoot_contacts_create",
		"chatwoot_conversations_toggle_status",
		"chatwoot_messages_create",
	} {
		if !names[expected] {
			t.Errorf("expected tool %q in catalog", expected)
		}
	}

	ctx := authCtx()

	// Read execution
	res, err := srv.CallTool(ctx, "chatwoot_profile_get", nil)
	if err != nil {
		t.Fatalf("chatwoot_profile_get: %v", err)
	}
	if res.IsError {
		t.Fatalf("unexpected tool error: %s", resultText(t, res))
	}
	if !strings.Contains(resultText(t, res), "ana@example.com") {
		t.Errorf("expected profile email in result, got %s", resultText(t, res))
	}

	res, err = srv.CallTool(ctx, "chatwoot_contacts_list", map[string]any{"account_id": 1, "page": 1})
	if err != nil || res.IsError {
		t.Fatalf("chatwoot_contacts_list failed: err=%v text=%s", err, resultText(t, res))
	}
	if !strings.Contains(resultText(t, res), "joao@example.com") {
		t.Errorf("expected contact email in result, got %s", resultText(t, res))
	}

	// Write execution: create contact
	res, err = srv.CallTool(ctx, "chatwoot_contacts_create", map[string]any{
		"account_id": 1,
		"inbox_id":   2,
		"name":       "Maria",
		"email":      "maria@example.com",
	})
	if err != nil || res.IsError {
		t.Fatalf("chatwoot_contacts_create failed: err=%v text=%s", err, resultText(t, res))
	}
	if !strings.Contains(resultText(t, res), "maria@example.com") {
		t.Errorf("expected created contact in result, got %s", resultText(t, res))
	}

	// Write execution: create private note message
	res, err = srv.CallTool(ctx, "chatwoot_messages_create", map[string]any{
		"account_id":      1,
		"conversation_id": 100,
		"content":         "Nota interna",
		"private":         true,
	})
	if err != nil || res.IsError {
		t.Fatalf("chatwoot_messages_create failed: err=%v text=%s", err, resultText(t, res))
	}
	if !strings.Contains(resultText(t, res), "Nota interna") {
		t.Errorf("expected message content in result, got %s", resultText(t, res))
	}

	// Write execution: toggle status
	res, err = srv.CallTool(ctx, "chatwoot_conversations_toggle_status", map[string]any{
		"account_id":      1,
		"conversation_id": 100,
		"status":          "resolved",
	})
	if err != nil || res.IsError {
		t.Fatalf("chatwoot_conversations_toggle_status failed: err=%v text=%s", err, resultText(t, res))
	}
	if !strings.Contains(resultText(t, res), "resolved") {
		t.Errorf("expected resolved status in result, got %s", resultText(t, res))
	}
}

func TestHTTPErrorPropagationWithoutLeakingCredentials(t *testing.T) {
	client, _ := newTestClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusUnauthorized)
		// Deliberately echo the token in the upstream error body to verify redaction.
		_, _ = w.Write([]byte(`{"error":"invalid token ` + testSecretToken + `"}`))
	}))

	srv, err := chatwootmcp.NewServer(client)
	if err != nil {
		t.Fatalf("NewServer: %v", err)
	}

	res, err := srv.CallTool(authCtx(), "chatwoot_profile_get", nil)
	if err != nil {
		t.Fatalf("CallTool returned transport error instead of tool error: %v", err)
	}
	if !res.IsError {
		t.Fatal("expected IsError=true on HTTP 401")
	}
	text := resultText(t, res)
	if strings.Contains(text, testSecretToken) {
		t.Fatalf("tool error leaked secret token: %s", text)
	}
	if !strings.Contains(text, "upstream_unauthorized") {
		t.Errorf("expected upstream_unauthorized code, got %s", text)
	}
}

func TestConcurrentCalls(t *testing.T) {
	client, _ := newTestClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"id":1,"name":"Acme"}`))
	}))

	srv, err := chatwootmcp.NewServer(client)
	if err != nil {
		t.Fatalf("NewServer: %v", err)
	}

	const workers = 16
	var wg sync.WaitGroup
	errs := make(chan error, workers)
	for range workers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			res, err := srv.CallTool(authCtx(), "chatwoot_account_get", map[string]any{"account_id": 1})
			if err != nil {
				errs <- err
				return
			}
			if res.IsError {
				errs <- context.Canceled
			}
		}()
	}
	wg.Wait()
	close(errs)

	for err := range errs {
		t.Fatalf("concurrent call failed: %v", err)
	}
}
