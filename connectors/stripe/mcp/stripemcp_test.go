package stripemcp_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/promovaweb/go-sdk/connectors/stripe"
	stripemcp "github.com/promovaweb/go-sdk/connectors/stripe/mcp"
	sdkmcp "github.com/promovaweb/go-sdk/runtime/mcp"
	"github.com/promovaweb/go-sdk/runtime/mcp/auth"
)

func authCtx(scopes ...string) context.Context {
	return auth.ContextWithIdentity(context.Background(), auth.Identity{
		Subject: "test-user",
		Scopes:  scopes,
	})
}

const testAPIKey = "sk_test_super_secret_stripe_key_987654321"

func newTestClient(t *testing.T, handler http.HandlerFunc) *stripe.Client {
	t.Helper()
	ts := httptest.NewServer(handler)
	t.Cleanup(ts.Close)

	client, err := stripe.New(stripe.Config{
		APIKey:  testAPIKey,
		BaseURL: ts.URL,
	})
	if err != nil {
		t.Fatalf("stripe.New() error = %v", err)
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

	srv, err := stripemcp.NewServer(client)
	if err != nil {
		t.Fatalf("NewServer() error = %v", err)
	}

	cat := srv.Catalog()
	if len(cat.Tools) < 10 {
		t.Fatalf("expected at least 10 read-only tools in catalog, got %d", len(cat.Tools))
	}

	found := make(map[string]bool, len(cat.Tools))
	for _, tool := range cat.Tools {
		if !strings.HasPrefix(tool.Name, "stripe_") {
			t.Errorf("tool %q missing stripe_ prefix", tool.Name)
		}
		if tool.Permission != sdkmcp.PermissionRead {
			t.Errorf("tool %q has permission %q in default read-only profile", tool.Name, tool.Permission)
		}
		found[tool.Name] = true
	}

	for _, readTool := range []string{
		"stripe_list_customers",
		"stripe_get_customer",
		"stripe_list_products",
		"stripe_get_product",
		"stripe_list_prices",
		"stripe_get_price",
		"stripe_list_subscriptions",
		"stripe_get_subscription",
		"stripe_list_invoices",
		"stripe_get_invoice",
		"stripe_list_refunds",
		"stripe_get_refund",
		"stripe_list_coupons",
		"stripe_get_coupon",
		"stripe_get_checkout_session",
		"stripe_get_payment_intent",
	} {
		if !found[readTool] {
			t.Errorf("missing expected read tool %q in catalog", readTool)
		}
	}

	for _, writeTool := range []string{
		"stripe_create_customer",
		"stripe_create_checkout_session",
		"stripe_create_portal_session",
		"stripe_cancel_subscription",
		"stripe_create_refund",
		"stripe_create_coupon",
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

	srv, err := stripemcp.NewServer(client, stripemcp.WithEnableWriteTools(true))
	if err != nil {
		t.Fatalf("NewServer(WithEnableWriteTools(true)) error = %v", err)
	}

	cat := srv.Catalog()
	found := make(map[string]bool, len(cat.Tools))
	for _, tool := range cat.Tools {
		found[tool.Name] = true
	}

	for _, name := range []string{
		"stripe_list_customers",
		"stripe_get_customer",
		"stripe_get_checkout_session",
		"stripe_get_payment_intent",
		"stripe_create_customer",
		"stripe_create_checkout_session",
		"stripe_create_portal_session",
		"stripe_cancel_subscription",
		"stripe_create_refund",
		"stripe_create_coupon",
	} {
		if !found[name] {
			t.Errorf("expected tool %q in write-enabled catalog", name)
		}
	}
}

func TestCallTool_ReadAndWriteAgainstHTTPTest(t *testing.T) {
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if got := r.Header.Get("Authorization"); got != "Bearer "+testAPIKey {
			w.WriteHeader(http.StatusUnauthorized)
			_, _ = w.Write([]byte(`{"error":{"type":"authentication_error","message":"invalid api key"}}`))
			return
		}
		w.Header().Set("Content-Type", "application/json")
		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/v1/customers":
			_, _ = w.Write([]byte(`{"object":"list","data":[{"id":"cus_1","email":"maria@example.com","name":"Maria"}],"has_more":false}`))
		case r.Method == http.MethodGet && r.URL.Path == "/v1/payment_intents/pi_1":
			_, _ = w.Write([]byte(`{"id":"pi_1","amount":4990,"currency":"brl","status":"succeeded"}`))
		case r.Method == http.MethodPost && r.URL.Path == "/v1/customers":
			_, _ = w.Write([]byte(`{"id":"cus_2","email":"joao@example.com","name":"Joao"}`))
		case r.Method == http.MethodPost && r.URL.Path == "/v1/checkout/sessions":
			_, _ = w.Write([]byte(`{"id":"cs_1","mode":"subscription","url":"https://checkout.stripe.com/c/pay/cs_1"}`))
		case r.Method == http.MethodPost && r.URL.Path == "/v1/billing_portal/sessions":
			_, _ = w.Write([]byte(`{"id":"bps_1","customer":"cus_1","url":"https://billing.stripe.com/p/session/bps_1"}`))
		case r.Method == http.MethodDelete && r.URL.Path == "/v1/subscriptions/sub_1":
			_, _ = w.Write([]byte(`{"id":"sub_1","status":"canceled"}`))
		case r.Method == http.MethodPost && r.URL.Path == "/v1/refunds":
			_, _ = w.Write([]byte(`{"id":"re_1","payment_intent":"pi_1","amount":4990,"status":"succeeded"}`))
		case r.Method == http.MethodPost && r.URL.Path == "/v1/coupons":
			_, _ = w.Write([]byte(`{"id":"PROMO20","duration":"once","percent_off":20,"valid":true}`))
		default:
			http.NotFound(w, r)
		}
	})

	srv, err := stripemcp.NewServer(client, stripemcp.WithEnableWriteTools(true))
	if err != nil {
		t.Fatalf("NewServer() error = %v", err)
	}
	ctx := authCtx(auth.ScopeRead, auth.ScopeWrite)

	// Read: list customers
	res, err := srv.CallTool(ctx, "stripe_list_customers", map[string]any{"limit": 10})
	if err != nil {
		t.Fatalf("CallTool(stripe_list_customers) error = %v", err)
	}
	if res.IsError {
		t.Fatalf("CallTool(stripe_list_customers) IsError = true: %s", extractText(t, res))
	}
	if txt := extractText(t, res); !strings.Contains(txt, "maria@example.com") {
		t.Errorf("expected customer email in output, got: %s", txt)
	}

	// Read: get payment intent
	piRes, err := srv.CallTool(ctx, "stripe_get_payment_intent", map[string]any{"payment_intent_id": "pi_1"})
	if err != nil {
		t.Fatalf("CallTool(stripe_get_payment_intent) error = %v", err)
	}
	if piRes.IsError {
		t.Fatalf("CallTool(stripe_get_payment_intent) IsError = true: %s", extractText(t, piRes))
	}
	if txt := extractText(t, piRes); !strings.Contains(txt, "pi_1") {
		t.Errorf("expected pi_1 in output, got: %s", txt)
	}

	// Write: create customer
	cusRes, err := srv.CallTool(ctx, "stripe_create_customer", map[string]any{
		"email":           "joao@example.com",
		"name":            "Joao",
		"idempotency_key": "idem-cus-2",
	})
	if err != nil {
		t.Fatalf("CallTool(stripe_create_customer) error = %v", err)
	}
	if cusRes.IsError {
		t.Fatalf("CallTool(stripe_create_customer) IsError = true: %s", extractText(t, cusRes))
	}
	if txt := extractText(t, cusRes); !strings.Contains(txt, "cus_2") {
		t.Errorf("expected cus_2 in output, got: %s", txt)
	}

	// Write: create checkout session
	csRes, err := srv.CallTool(ctx, "stripe_create_checkout_session", map[string]any{
		"mode":        "subscription",
		"customer":    "cus_1",
		"line_items":  []map[string]any{{"price": "price_1", "quantity": 1}},
		"success_url": "https://app.example.com/ok",
	})
	if err != nil {
		t.Fatalf("CallTool(stripe_create_checkout_session) error = %v", err)
	}
	if csRes.IsError {
		t.Fatalf("CallTool(stripe_create_checkout_session) IsError = true: %s", extractText(t, csRes))
	}

	// Write: create portal session
	portalRes, err := srv.CallTool(ctx, "stripe_create_portal_session", map[string]any{
		"customer":   "cus_1",
		"return_url": "https://app.example.com/account",
	})
	if err != nil {
		t.Fatalf("CallTool(stripe_create_portal_session) error = %v", err)
	}
	if portalRes.IsError {
		t.Fatalf("CallTool(stripe_create_portal_session) IsError = true: %s", extractText(t, portalRes))
	}

	// Write: cancel subscription
	subRes, err := srv.CallTool(ctx, "stripe_cancel_subscription", map[string]any{
		"subscription_id": "sub_1",
	})
	if err != nil {
		t.Fatalf("CallTool(stripe_cancel_subscription) error = %v", err)
	}
	if subRes.IsError {
		t.Fatalf("CallTool(stripe_cancel_subscription) IsError = true: %s", extractText(t, subRes))
	}

	// Write: create refund
	refRes, err := srv.CallTool(ctx, "stripe_create_refund", map[string]any{
		"payment_intent": "pi_1",
		"amount":         4990,
	})
	if err != nil {
		t.Fatalf("CallTool(stripe_create_refund) error = %v", err)
	}
	if refRes.IsError {
		t.Fatalf("CallTool(stripe_create_refund) IsError = true: %s", extractText(t, refRes))
	}

	// Write: create coupon
	coupRes, err := srv.CallTool(ctx, "stripe_create_coupon", map[string]any{
		"id":          "PROMO20",
		"duration":    "once",
		"percent_off": 20,
	})
	if err != nil {
		t.Fatalf("CallTool(stripe_create_coupon) error = %v", err)
	}
	if coupRes.IsError {
		t.Fatalf("CallTool(stripe_create_coupon) IsError = true: %s", extractText(t, coupRes))
	}
}

func TestCallTool_HTTPErrorDoesNotLeakCredentials(t *testing.T) {
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusUnauthorized)
		_, _ = w.Write([]byte(`{"error":{"type":"authentication_error","message":"Invalid API Key provided: ` + testAPIKey + `"}}`))
	})

	srv, err := stripemcp.NewServer(client)
	if err != nil {
		t.Fatalf("NewServer() error = %v", err)
	}

	res, err := srv.CallTool(authCtx(auth.ScopeRead), "stripe_list_customers", map[string]any{})
	if err != nil {
		t.Fatalf("CallTool() unexpected transport error = %v", err)
	}
	if !res.IsError {
		t.Fatalf("expected IsError = true for HTTP 401")
	}

	txt := extractText(t, res)
	if strings.Contains(txt, testAPIKey) || strings.Contains(txt, "sk_test_") {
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
	if err := stripemcp.RegisterTools(nil, client); err == nil {
		t.Errorf("RegisterTools(nil, client) expected error")
	}
	srv, err := stripemcp.NewServer(client)
	if err != nil {
		t.Fatalf("NewServer() error = %v", err)
	}
	if err := stripemcp.RegisterTools(srv, nil); err == nil {
		t.Errorf("RegisterTools(srv, nil) expected error")
	}
	if err := stripemcp.RegisterTools(srv, client); err != nil {
		t.Errorf("RegisterTools(srv, client) unexpected error = %v", err)
	}
}

func TestCallTool_Concurrency(t *testing.T) {
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"object":"list","data":[{"id":"cus_1","email":"concurrent@example.com"}],"has_more":false}`))
	})

	srv, err := stripemcp.NewServer(client)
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
			res, err := srv.CallTool(authCtx(auth.ScopeRead), "stripe_list_customers", map[string]any{"limit": 5})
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
