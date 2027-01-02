package asaasmcp_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/promovaweb/go-sdk/connectors/asaas"
	asaasmcp "github.com/promovaweb/go-sdk/connectors/asaas/mcp"
	sdkmcp "github.com/promovaweb/go-sdk/runtime/mcp"
	"github.com/promovaweb/go-sdk/runtime/mcp/mcptest"
)

// mustCallErr calls a tool expecting an MCP tool error and returns its JSON
// representation so tests can assert on error codes and configuration hints.
func mustCallErr(t *testing.T, h *mcptest.Harness, name string, args map[string]any) string {
	t.Helper()
	res := mustCall(t, h, name, args)
	if !res.IsError {
		t.Fatalf("%s unexpectedly succeeded: %+v", name, res)
	}
	raw, _ := json.Marshal(decodeToolJSON(t, res))
	return string(raw)
}

// TestWebhookHostsAllowlist verifies that create_webhook and URL updates in
// update_webhook require exact HTTPS hosts configured via WithWebhookHosts,
// rejecting unconfigured servers, subdomains, other hosts, HTTP, and userinfo.
func TestWebhookHostsAllowlist(t *testing.T) {
	t.Parallel()

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch {
		case r.Method == http.MethodPost && r.URL.Path == "/v3/webhooks":
			_, _ = w.Write([]byte(`{"id":"wh_1","name":"Hook","url":"https://hooks.example.com/asaas","email":"a@b.com","enabled":true,"hasAuthToken":true,"sendType":"SEQUENTIALLY","events":["PAYMENT_RECEIVED"]}`))
		case r.Method == http.MethodGet && r.URL.Path == "/v3/webhooks/wh_1":
			_, _ = w.Write([]byte(`{"id":"wh_1","name":"Hook","url":"https://hooks.example.com/asaas","email":"a@b.com","enabled":true,"hasAuthToken":true,"sendType":"SEQUENTIALLY","events":["PAYMENT_RECEIVED"]}`))
		case r.Method == http.MethodPut && r.URL.Path == "/v3/webhooks/wh_1":
			_, _ = w.Write([]byte(`{"id":"wh_1","name":"Hook","url":"https://hooks.example.com/v2","email":"a@b.com","enabled":true,"hasAuthToken":true,"sendType":"SEQUENTIALLY","events":["PAYMENT_RECEIVED"]}`))
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer ts.Close()

	// Without WithWebhookHosts, create_webhook and URL updates are refused.
	reg := asaasmcp.NewAccountRegistry()
	_ = reg.Register("local", newTestAccount("sb", "SB", asaas.Sandbox, ts))
	srvNoHosts, err := asaasmcp.NewServer(reg, []sdkmcp.Option{
		sdkmcp.AllowWrite(),
		sdkmcp.WithGroups("integrations"),
	})
	if err != nil {
		t.Fatalf("NewServer(no hosts): %v", err)
	}
	hNo := mustHarness(t, srvNoHosts)

	res := mustCallErr(t, hNo, "asaas_create_webhook", map[string]any{
		"name": "Hook", "url": "https://hooks.example.com/asaas", "email": "a@b.com", "events": []any{"PAYMENT_RECEIVED"},
	})
	if !strings.Contains(res, "WithWebhookHosts") {
		t.Fatalf("expected WithWebhookHosts configuration hint, got: %s", res)
	}

	resUp := mustCallErr(t, hNo, "asaas_update_webhook", map[string]any{
		"webhook_id": "wh_1", "url": "https://hooks.example.com/v2",
	})
	if !strings.Contains(resUp, "WithWebhookHosts") {
		t.Fatalf("expected WithWebhookHosts hint on update_webhook URL change, got: %s", resUp)
	}

	// Updating non-URL fields works without WithWebhookHosts.
	prevNoURL := decodeToolJSON(t, mustCall(t, hNo, "asaas_update_webhook", map[string]any{
		"webhook_id": "wh_1", "name": "Hook Renamed",
	}))
	if prevNoURL["confirm_token"] == "" {
		t.Fatalf("expected preview confirm_token for non-URL update, got: %v", prevNoURL)
	}

	// With WithWebhookHosts("hooks.example.com."), exact host is allowed while
	// other hosts, subdomains, userinfo, and plain HTTP are rejected.
	srvAllowed, err := asaasmcp.NewServer(reg, []sdkmcp.Option{
		sdkmcp.AllowWrite(),
		sdkmcp.WithGroups("integrations"),
	}, asaasmcp.WithWebhookHosts("  HOOKS.EXAMPLE.COM. ", ""))
	if err != nil {
		t.Fatalf("NewServer(with hosts): %v", err)
	}
	hOK := mustHarness(t, srvAllowed)

	for _, badURL := range []string{
		"https://evil.example.com/asaas",
		"https://sub.hooks.example.com/asaas",
		"https://user:pass@hooks.example.com/asaas",
		"http://hooks.example.com/asaas",
	} {
		errText := mustCallErr(t, hOK, "asaas_create_webhook", map[string]any{
			"name": "Hook", "url": badURL, "email": "a@b.com", "events": []any{"PAYMENT_RECEIVED"},
		})
		if errText == "" {
			t.Fatalf("expected error for disallowed webhook url %q", badURL)
		}
	}

	prevOK := decodeToolJSON(t, mustCall(t, hOK, "asaas_create_webhook", map[string]any{
		"name": "Hook", "url": "https://hooks.example.com/asaas", "email": "a@b.com", "events": []any{"PAYMENT_RECEIVED"},
	}))
	created := decodeToolJSON(t, mustCall(t, hOK, "asaas_create_webhook", map[string]any{
		"name": "Hook", "url": "https://hooks.example.com/asaas", "email": "a@b.com", "events": []any{"PAYMENT_RECEIVED"},
		"confirm_token": prevOK["confirm_token"],
	}))
	if created["webhook"] == nil {
		t.Fatalf("expected webhook in response, got: %v", created)
	}
}

// TestFinancialSummaryIncompleteWhenTotalExceedsFetched verifies that
// asaas_financial_summary marks complete=false when Asaas reports totalCount
// larger than the items returned even with hasMore=false.
func TestFinancialSummaryIncompleteWhenTotalExceedsFetched(t *testing.T) {
	t.Parallel()

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/v3/finance/balance":
			_, _ = w.Write([]byte(`{"balance":1000.00}`))
		case "/v3/payments":
			if r.URL.Query().Get("status") == "RECEIVED" {
				_, _ = w.Write([]byte(`{"hasMore":false,"totalCount":5,"limit":100,"offset":0,"data":[{"id":"pay_1","value":100.00,"netValue":98.00}]}`))
				return
			}
			_, _ = w.Write([]byte(`{"hasMore":false,"totalCount":0,"limit":100,"offset":0,"data":[]}`))
		case "/v3/finance/payment/statistics":
			_, _ = w.Write([]byte(`{"quantity":0,"value":0,"netValue":0}`))
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer ts.Close()

	reg := asaasmcp.NewAccountRegistry()
	_ = reg.Register("local", newTestAccount("sb", "SB", asaas.Sandbox, ts))
	srv, err := asaasmcp.NewServer(reg, nil)
	if err != nil {
		t.Fatalf("NewServer: %v", err)
	}
	h := mustHarness(t, srv)

	out := decodeToolJSON(t, mustCall(t, h, "asaas_financial_summary", map[string]any{"period": "this_month"}))
	if out["complete"] != false {
		t.Fatalf("expected complete=false when totalCount > fetched, got: %v", out["complete"])
	}
	rec := out["received"].(map[string]any)
	if rec["complete"] != false {
		t.Fatalf("expected received.complete=false, got: %v", rec)
	}
	if !strings.Contains(rec["warning"].(string), "1 of 5") {
		t.Fatalf("expected warning mentioning 1 of 5, got: %v", rec["warning"])
	}
}

// TestPreviewChangedRejectsStaleConfirmation proves that mutating upstream
// Asaas state between preview and confirmation causes go-sdk-mcp v0.3.0 to
// return preview_changed and never execute the write or money-out handler.
func TestPreviewChangedRejectsStaleConfirmation(t *testing.T) {
	t.Parallel()

	var balance atomic.Int64
	balance.Store(5000)
	var payValue atomic.Int64
	payValue.Store(100)
	var hookName atomic.Value
	hookName.Store("Hook Original")
	var transferCalls atomic.Int32
	var refundCalls atomic.Int32
	var hookUpdateCalls atomic.Int32
	var hookDeleteCalls atomic.Int32

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/v3/finance/balance":
			_ = json.NewEncoder(w).Encode(map[string]any{"balance": float64(balance.Load())})
		case r.Method == http.MethodPost && r.URL.Path == "/v3/transfers":
			transferCalls.Add(1)
			_, _ = w.Write([]byte(`{"id":"tr_1","value":100.00,"status":"PENDING"}`))
		case r.Method == http.MethodGet && r.URL.Path == "/v3/customers/cus_1":
			_, _ = w.Write([]byte(`{"id":"cus_1","name":"Maria Silva","cpfCnpj":"12345678909"}`))
		case r.Method == http.MethodGet && r.URL.Path == "/v3/payments/pay_1":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"id": "pay_1", "customer": "cus_1", "status": "RECEIVED",
				"billingType": "PIX", "value": float64(payValue.Load()), "dueDate": "2027-01-10",
			})
		case r.Method == http.MethodPost && r.URL.Path == "/v3/payments/pay_1/refund":
			refundCalls.Add(1)
			_, _ = w.Write([]byte(`{"id":"pay_1","status":"REFUNDED"}`))
		case r.Method == http.MethodGet && r.URL.Path == "/v3/webhooks/wh_1":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"id": "wh_1", "name": hookName.Load().(string), "url": "https://hooks.example.com/a",
				"enabled": true, "interrupted": false, "hasAuthToken": true,
			})
		case r.Method == http.MethodPut && r.URL.Path == "/v3/webhooks/wh_1":
			hookUpdateCalls.Add(1)
			_, _ = w.Write([]byte(`{"id":"wh_1","name":"Updated","url":"https://hooks.example.com/a","enabled":true,"hasAuthToken":true}`))
		case r.Method == http.MethodDelete && r.URL.Path == "/v3/webhooks/wh_1":
			hookDeleteCalls.Add(1)
			_, _ = w.Write([]byte(`{"id":"wh_1","deleted":true}`))
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer ts.Close()

	reg := asaasmcp.NewAccountRegistry()
	_ = reg.Register("local", newTestAccount("sb", "SB", asaas.Sandbox, ts))
	srv, err := asaasmcp.NewServer(reg, []sdkmcp.Option{
		sdkmcp.WithPermissions(sdkmcp.Permissions{Read: true, Write: true, Delete: true}),
		sdkmcp.WithGroups("money_out", "integrations"),
	}, asaasmcp.WithMoneyOut(), asaasmcp.WithWebhookHosts("hooks.example.com"))
	if err != nil {
		t.Fatalf("NewServer: %v", err)
	}
	ctx := context.Background()

	mcptest.AssertRejectsChangedPreview(ctx, t, srv, mcptest.ChangedPreviewConfig{
		Tool: "asaas_create_transfer",
		Arguments: map[string]any{
			"value":                "100.00",
			"pix_address_key":      "pix@example.com",
			"pix_address_key_type": "EMAIL",
		},
		Mutate: func() {
			balance.Store(200)
		},
		VerifyNotExecuted: func() {
			if transferCalls.Load() != 0 {
				t.Fatalf("transfer executed despite changed preview: %d", transferCalls.Load())
			}
		},
	})

	mcptest.AssertRejectsChangedPreview(ctx, t, srv, mcptest.ChangedPreviewConfig{
		Tool:      "asaas_refund_payment",
		Arguments: map[string]any{"payment_id": "pay_1"},
		Mutate: func() {
			payValue.Store(5000)
		},
		VerifyNotExecuted: func() {
			if refundCalls.Load() != 0 {
				t.Fatalf("refund executed despite changed preview: %d", refundCalls.Load())
			}
		},
	})

	mcptest.AssertRejectsChangedPreview(ctx, t, srv, mcptest.ChangedPreviewConfig{
		Tool:      "asaas_update_webhook",
		Arguments: map[string]any{"webhook_id": "wh_1", "enabled": false},
		Mutate: func() {
			hookName.Store("Hook Changed Externally")
		},
		VerifyNotExecuted: func() {
			if hookUpdateCalls.Load() != 0 {
				t.Fatalf("update_webhook executed despite changed preview: %d", hookUpdateCalls.Load())
			}
		},
	})

	mcptest.AssertRejectsChangedPreview(ctx, t, srv, mcptest.ChangedPreviewConfig{
		Tool:      "asaas_delete_webhook",
		Arguments: map[string]any{"webhook_id": "wh_1"},
		Mutate: func() {
			hookName.Store("Hook Renamed Before Delete")
		},
		VerifyNotExecuted: func() {
			if hookDeleteCalls.Load() != 0 {
				t.Fatalf("delete_webhook executed despite changed preview: %d", hookDeleteCalls.Load())
			}
		},
	})
}
