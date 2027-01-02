package eduzzmcp_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	eduzz "github.com/promovaweb/go-sdk/connectors/eduzz"
	eduzzmcp "github.com/promovaweb/go-sdk/connectors/eduzz/mcp"
	sdkmcp "github.com/promovaweb/go-sdk/runtime/mcp"
	"github.com/promovaweb/go-sdk/runtime/mcp/auth"
)

func authCtx(scopes ...string) context.Context {
	return auth.ContextWithIdentity(context.Background(), auth.Identity{
		Subject: "test-user",
		Scopes:  scopes,
	})
}

const testBearerToken = "eduzz_test_super_secret_bearer_token_987654321"

func newTestClient(t *testing.T, handler http.HandlerFunc) *eduzz.Client {
	t.Helper()
	ts := httptest.NewServer(handler)
	t.Cleanup(ts.Close)

	client, err := eduzz.NewClient(
		eduzz.WithBaseURL(ts.URL),
		eduzz.WithAuth(eduzz.BearerAuth(eduzz.NewSecret(testBearerToken))),
	)
	if err != nil {
		t.Fatalf("eduzz.NewClient() error = %v", err)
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

	srv, err := eduzzmcp.NewServer(client)
	if err != nil {
		t.Fatalf("NewServer() error = %v", err)
	}

	cat := srv.Catalog()
	if len(cat.Tools) == 0 {
		t.Fatalf("expected read-only tools in catalog, got 0")
	}

	found := make(map[string]bool, len(cat.Tools))
	for _, tool := range cat.Tools {
		if !strings.HasPrefix(tool.Name, "eduzz_") {
			t.Errorf("tool %q missing eduzz_ prefix", tool.Name)
		}
		if tool.Permission != sdkmcp.PermissionRead {
			t.Errorf("tool %q has permission %q in default read-only profile", tool.Name, tool.Permission)
		}
		found[tool.Name] = true
	}

	for _, name := range []string{
		"eduzz_get_account",
		"eduzz_list_sales",
		"eduzz_get_sale",
		"eduzz_sales_summary",
		"eduzz_list_customers",
		"eduzz_get_customer_by_email",
		"eduzz_list_subscriptions",
		"eduzz_get_subscription",
		"eduzz_list_subscription_invoices",
		"eduzz_list_products",
	} {
		if !found[name] {
			t.Errorf("missing expected read tool %q in catalog", name)
		}
	}

	for _, writeTool := range []string{
		"eduzz_reactivate_subscription",
		"eduzz_change_recurring_date",
		"eduzz_send_card_change_email",
		"eduzz_add_additional_charge",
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

	srv, err := eduzzmcp.NewServer(client, eduzzmcp.WithEnableWriteTools(true))
	if err != nil {
		t.Fatalf("NewServer(WithEnableWriteTools(true)) error = %v", err)
	}

	cat := srv.Catalog()
	found := make(map[string]bool, len(cat.Tools))
	for _, tool := range cat.Tools {
		found[tool.Name] = true
	}

	for _, name := range []string{
		"eduzz_get_account",
		"eduzz_list_sales",
		"eduzz_list_products",
		"eduzz_reactivate_subscription",
		"eduzz_change_recurring_date",
		"eduzz_send_card_change_email",
		"eduzz_add_additional_charge",
	} {
		if !found[name] {
			t.Errorf("expected tool %q in write-enabled catalog", name)
		}
	}
}

func TestCallTool_ReadAndWriteAgainstHTTPTest(t *testing.T) {
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if got := r.Header.Get("Authorization"); got != "Bearer "+testBearerToken {
			w.WriteHeader(http.StatusUnauthorized)
			_, _ = w.Write([]byte(`{"message":"invalid bearer token"}`))
			return
		}
		w.Header().Set("Content-Type", "application/json")
		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/accounts/v1/me":
			_, _ = w.Write([]byte(`{"id":"usr_1","name":"Maria Silva","email":"maria@example.com"}`))
		case r.Method == http.MethodGet && r.URL.Path == "/myeduzz/v1/sales":
			_, _ = w.Write([]byte(`{"pages":1,"page":1,"itemsPerPage":10,"totalItems":1,"items":[{"id":"sale_1","status":"paid"}]}`))
		case r.Method == http.MethodGet && r.URL.Path == "/myeduzz/v1/products":
			_, _ = w.Write([]byte(`{"pages":1,"page":1,"itemsPerPage":10,"totalItems":1,"items":[{"id":"prod_1","name":"Curso Go"}]}`))
		case r.Method == http.MethodGet && r.URL.Path == "/myeduzz/v1/subscriptions/sub_1/invoices":
			_, _ = w.Write([]byte(`{"items":[{"id":"inv_1","subscriptionId":"sub_1","status":"paid"}]}`))
		case r.Method == http.MethodPost && r.URL.Path == "/myeduzz/v1/subscriptions/sub_1/reactivate":
			_, _ = w.Write([]byte(`{"message":"subscription reactivated"}`))
		case r.Method == http.MethodPut && r.URL.Path == "/myeduzz/v1/subscriptions/sub_1/recurring-date":
			_, _ = w.Write([]byte(`{"message":"recurring date updated"}`))
		case r.Method == http.MethodPut && r.URL.Path == "/myeduzz/v1/subscriptions/sub_1/send-card-change-email":
			w.WriteHeader(http.StatusNoContent)
		case r.Method == http.MethodPost && r.URL.Path == "/myeduzz/v1/subscriptions/additional-charges":
			_, _ = w.Write([]byte(`{"id":"chg_1","originKey":"ord_1","subscriptionId":"sub_1","status":"pending"}`))
		default:
			http.NotFound(w, r)
		}
	})

	srv, err := eduzzmcp.NewServer(client, eduzzmcp.WithEnableWriteTools(true))
	if err != nil {
		t.Fatalf("NewServer() error = %v", err)
	}
	ctx := authCtx(auth.ScopeRead, auth.ScopeWrite)

	// Read: get account
	accRes, err := srv.CallTool(ctx, "eduzz_get_account", map[string]any{})
	if err != nil {
		t.Fatalf("CallTool(eduzz_get_account) error = %v", err)
	}
	if accRes.IsError {
		t.Fatalf("CallTool(eduzz_get_account) IsError = true: %s", extractText(t, accRes))
	}
	if txt := extractText(t, accRes); !strings.Contains(txt, "Maria Silva") {
		t.Errorf("expected account name in output, got: %s", txt)
	}

	// Read: list sales
	salesRes, err := srv.CallTool(ctx, "eduzz_list_sales", map[string]any{
		"start_date": "2026-01-01",
		"end_date":   "2026-01-31",
		"page":       1,
	})
	if err != nil {
		t.Fatalf("CallTool(eduzz_list_sales) error = %v", err)
	}
	if salesRes.IsError {
		t.Fatalf("CallTool(eduzz_list_sales) IsError = true: %s", extractText(t, salesRes))
	}
	if txt := extractText(t, salesRes); !strings.Contains(txt, "sale_1") {
		t.Errorf("expected sale_1 in output, got: %s", txt)
	}

	// Read: list subscription invoices
	invRes, err := srv.CallTool(ctx, "eduzz_list_subscription_invoices", map[string]any{
		"subscription_id": "sub_1",
	})
	if err != nil {
		t.Fatalf("CallTool(eduzz_list_subscription_invoices) error = %v", err)
	}
	if invRes.IsError {
		t.Fatalf("CallTool(eduzz_list_subscription_invoices) IsError = true: %s", extractText(t, invRes))
	}
	if txt := extractText(t, invRes); !strings.Contains(txt, "inv_1") {
		t.Errorf("expected inv_1 in output, got: %s", txt)
	}

	// Write: reactivate subscription
	reactRes, err := srv.CallTool(ctx, "eduzz_reactivate_subscription", map[string]any{
		"subscription_id": "sub_1",
	})
	if err != nil {
		t.Fatalf("CallTool(eduzz_reactivate_subscription) error = %v", err)
	}
	if reactRes.IsError {
		t.Fatalf("CallTool(eduzz_reactivate_subscription) IsError = true: %s", extractText(t, reactRes))
	}

	// Write: change recurring date
	dateRes, err := srv.CallTool(ctx, "eduzz_change_recurring_date", map[string]any{
		"subscription_id": "sub_1",
		"due_date_day":    "15",
		"motive":          "Customer request",
	})
	if err != nil {
		t.Fatalf("CallTool(eduzz_change_recurring_date) error = %v", err)
	}
	if dateRes.IsError {
		t.Fatalf("CallTool(eduzz_change_recurring_date) IsError = true: %s", extractText(t, dateRes))
	}

	// Write: send card change email
	cardRes, err := srv.CallTool(ctx, "eduzz_send_card_change_email", map[string]any{
		"subscription_id": "sub_1",
	})
	if err != nil {
		t.Fatalf("CallTool(eduzz_send_card_change_email) error = %v", err)
	}
	if cardRes.IsError {
		t.Fatalf("CallTool(eduzz_send_card_change_email) IsError = true: %s", extractText(t, cardRes))
	}

	// Write: add additional charge
	chgRes, err := srv.CallTool(ctx, "eduzz_add_additional_charge", map[string]any{
		"subscription_id": "sub_1",
		"origin_key":      "ord_1",
		"reference_date":  "2026-02-01",
		"content_id":      "prod_1",
		"price": map[string]any{
			"currency": "BRL",
			"value":    "49.90",
		},
		"description": "Extra seat",
	})
	if err != nil {
		t.Fatalf("CallTool(eduzz_add_additional_charge) error = %v", err)
	}
	if chgRes.IsError {
		t.Fatalf("CallTool(eduzz_add_additional_charge) IsError = true: %s", extractText(t, chgRes))
	}
	if txt := extractText(t, chgRes); !strings.Contains(txt, "chg_1") {
		t.Errorf("expected chg_1 in output, got: %s", txt)
	}
}

func TestCallTool_HTTPErrorDoesNotLeakCredentials(t *testing.T) {
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusUnauthorized)
		_, _ = w.Write([]byte(`{"message":"unauthorized for token ` + testBearerToken + `"}`))
	})

	srv, err := eduzzmcp.NewServer(client)
	if err != nil {
		t.Fatalf("NewServer() error = %v", err)
	}

	res, err := srv.CallTool(authCtx(auth.ScopeRead), "eduzz_get_account", map[string]any{})
	if err != nil {
		t.Fatalf("CallTool() unexpected transport error = %v", err)
	}
	if !res.IsError {
		t.Fatalf("expected IsError = true for HTTP 401")
	}

	txt := extractText(t, res)
	if strings.Contains(txt, testBearerToken) {
		t.Fatalf("bearer token leaked in error response: %s", txt)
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
	if err := eduzzmcp.RegisterTools(nil, client); err == nil {
		t.Errorf("RegisterTools(nil, client) expected error")
	}
	srv, err := eduzzmcp.NewServer(client)
	if err != nil {
		t.Fatalf("NewServer() error = %v", err)
	}
	if err := eduzzmcp.RegisterTools(srv, nil); err == nil {
		t.Errorf("RegisterTools(srv, nil) expected error")
	}
	if err := eduzzmcp.RegisterTools(srv, client); err != nil {
		t.Errorf("RegisterTools(srv, client) unexpected error = %v", err)
	}
}

func TestCallTool_Concurrency(t *testing.T) {
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"pages":1,"page":1,"itemsPerPage":10,"totalItems":1,"items":[{"id":"prod_1","name":"Concurrent Product"}]}`))
	})

	srv, err := eduzzmcp.NewServer(client)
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
			res, err := srv.CallTool(authCtx(auth.ScopeRead), "eduzz_list_products", map[string]any{"page": 1})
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
