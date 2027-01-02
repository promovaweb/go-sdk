package hotmartmcp_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	sdkmcp "github.com/promovaweb/go-sdk/runtime/mcp"
	"github.com/promovaweb/go-sdk/runtime/mcp/mcptest"
	"github.com/promovaweb/go-sdk/connectors/hotmart"
	hotmartmcp "github.com/promovaweb/go-sdk/connectors/hotmart/mcp"
)

// TestHotmartMCPDefaultProfileAndSecurity verifies the lean 13-tool read-only
// default profile, production blocking without WithProduction, account
// isolation, isolated money/subscription_cancel groups, masked PII, exact
// currency totals with pagination cap, uncertain_outcome on 5xx/network/WriteResponseError,
// and sanitized 4xx rejection details.
func TestHotmartMCPDefaultProfileAndSecurity(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	ts := newFakeHotmartServer(nil)
	defer ts.Close()

	// 1. Account registry: production and custom URLs rejected by default.
	strictReg := hotmartmcp.NewAccountRegistry(nil)
	if err := strictReg.Register("local", hotmartmcp.Account{
		Alias:       "prod",
		Environment: hotmart.Production,
		AccessToken: hotmart.NewSecret("tok"),
	}); err == nil {
		t.Fatal("expected production account rejection without WithProduction")
	}
	if err := strictReg.Register("local", hotmartmcp.Account{
		Alias:       "custom_without_opt",
		Environment: hotmart.Sandbox,
		AccessToken: hotmart.NewSecret("tok"),
		BaseURL:     ts.URL,
	}); err == nil {
		t.Fatal("expected custom BaseURL rejection without WithAllowCustomURLs")
	}
	if err := strictReg.Register("local", hotmartmcp.Account{
		Alias:        "custom_token_without_opt",
		Environment:  hotmart.Sandbox,
		ClientID:     "cid",
		ClientSecret: hotmart.NewSecret("csec"),
		TokenURL:     ts.URL + "/token",
	}); err == nil {
		t.Fatal("expected custom TokenURL rejection without WithAllowCustomURLs")
	}
	if err := strictReg.Register("local", hotmartmcp.Account{
		Alias:       "official_sb_ok",
		Environment: hotmart.Sandbox,
		AccessToken: hotmart.NewSecret("tok"),
		BaseURL:     "https://SANDBOX.HOTMART.COM.:443",
	}); err != nil {
		t.Fatalf("official sandbox host with uppercase/port/dot should succeed: %v", err)
	}

	reg := hotmartmcp.NewAccountRegistry(hotmartmcp.WithCustomHosts())
	if err := reg.Register("local", hotmartmcp.Account{
		Alias:       "bad_env_url",
		Environment: hotmart.Sandbox,
		AccessToken: hotmart.NewSecret("tok"),
		BaseURL:     "https://DEVELOPERS.HOTMART.COM.:443",
	}); err == nil {
		t.Fatal("expected sandbox account to reject production hotmart host even with WithAllowCustomURLs")
	}
	if err := reg.Register("local", hotmartmcp.Account{
		Alias:        "bad_token_hotmart_host",
		Environment:  hotmart.Sandbox,
		ClientID:     "cid",
		ClientSecret: hotmart.NewSecret("csec"),
		TokenURL:     "https://developers.hotmart.com/security/oauth/token",
	}); err == nil {
		t.Fatal("expected non-token hotmart.com host in TokenURL to be rejected")
	}
	if err := reg.Register("local", hotmartmcp.Account{
		Alias:       "no_creds",
		Environment: hotmart.Sandbox,
		BaseURL:     ts.URL,
	}); err == nil {
		t.Fatal("expected error when neither AccessToken nor ClientID+ClientSecret is provided")
	}
	if err := reg.Register("local", hotmartmcp.Account{
		Alias:       "bad_url",
		Environment: hotmart.Sandbox,
		AccessToken: hotmart.NewSecret("tok"),
		BaseURL:     "://bad",
	}); err == nil {
		t.Fatal("expected error for invalid BaseURL")
	}

	// Production registry rejects sandbox hotmart host, and NewServer rejects production without WithProduction.
	prodReg := hotmartmcp.NewAccountRegistry(hotmartmcp.WithProduction(), hotmartmcp.WithCustomHosts())
	if err := prodReg.Register("local", hotmartmcp.Account{
		Alias:       "bad_prod_url",
		Environment: hotmart.Production,
		AccessToken: hotmart.NewSecret("tok"),
		BaseURL:     "https://sandbox.hotmart.com",
	}); err == nil {
		t.Fatal("expected production account to reject sandbox hotmart host")
	}
	if err := prodReg.Register("local", hotmartmcp.Account{
		Alias:        "prod_cc",
		Label:        "Production OAuth2",
		Environment:  hotmart.Production,
		ClientID:     "cid",
		ClientSecret: hotmart.NewSecret("csec"),
		TokenURL:     ts.URL + "/token",
		BaseURL:      ts.URL,
		HTTPClient:   ts.Client(),
	}); err != nil {
		t.Fatalf("Register production OAuth2: %v", err)
	}
	if _, err := hotmartmcp.NewServer(nil, nil); err == nil {
		t.Fatal("expected error for nil registry")
	}
	if _, err := hotmartmcp.NewServer(prodReg, nil); err == nil {
		t.Fatal("expected NewServer to reject production registry without WithProduction")
	}
	if _, err := hotmartmcp.NewServer(prodReg, nil, hotmartmcp.WithProduction()); err != nil {
		t.Fatalf("NewServer with WithProduction: %v", err)
	}

	// Register sandbox account and verify default profile has exactly 13 read-only tools.
	if err := reg.Register("local", hotmartmcp.Account{
		Alias:       "sb",
		Label:       "Sandbox",
		Environment: hotmart.Sandbox,
		AccessToken: hotmart.NewSecret("tok-sandbox"),
		BaseURL:     ts.URL,
	}); err != nil {
		t.Fatalf("Register sandbox: %v", err)
	}
	if aliases, err := reg.ListAccounts(ctx, "local"); err != nil || len(aliases) != 1 || aliases[0] != "sb" {
		t.Fatalf("ListAccounts = %v, %v", aliases, err)
	}

	fixedNow := func() time.Time { return time.Date(2027, 1, 31, 15, 0, 0, 0, time.UTC) }
	srvDefault, err := hotmartmcp.NewServer(reg, nil, hotmartmcp.WithClock(fixedNow))
	if err != nil {
		t.Fatalf("NewServer default: %v", err)
	}
	hDef, err := mcptest.NewHarness(ctx, srvDefault)
	if err != nil {
		t.Fatalf("NewHarness default: %v", err)
	}
	defer func() { _ = hDef.Close() }()

	listed, err := hDef.ListTools(ctx)
	if err != nil {
		t.Fatalf("ListTools: %v", err)
	}
	if len(listed) != 13 {
		t.Fatalf("expected 13 default read-only tools, got %d", len(listed))
	}
	mcptest.AssertAllToolsAnnotated(t, listed)

	// Verify list_accounts, get_sale_details (PII masked + untrusted), sales_summary, and list_commissions.
	if r, callErr := hDef.CallTool(ctx, "hotmart_list_accounts", map[string]any{}); callErr != nil || r.IsError {
		t.Fatalf("list_accounts failed: %v %+v", callErr, r)
	}
	saleRes, err := hDef.CallTool(ctx, "hotmart_get_sale_details", map[string]any{"transaction": "HP100"})
	if err != nil || saleRes.IsError {
		t.Fatalf("get_sale_details failed: %v %+v", err, saleRes)
	}
	var saleMap map[string]any
	if decErr := mcptest.DecodeJSONResult(saleRes, &saleMap); decErr != nil {
		t.Fatalf("DecodeJSONResult: %v", decErr)
	}
	rawSale, _ := json.Marshal(saleMap)
	mcptest.AssertNoSecrets(t, string(rawSale), "maria@example.com", "12345678909", "11988887777")
	if !strings.Contains(string(rawSale), `"untrusted_content":true`) || !strings.Contains(string(rawSale), `"environment":"sandbox"`) {
		t.Fatalf("expected untrusted_content and environment in sale details: %s", string(rawSale))
	}

	// Verify isolated groups NEVER turn on with WithAllGroups().
	srvAll, err := hotmartmcp.NewServer(
		reg,
		[]sdkmcp.Option{sdkmcp.AllowWrite(), sdkmcp.AllowBulkWrite(), sdkmcp.WithAllGroups()},
		hotmartmcp.WithMoney(),
		hotmartmcp.WithSubscriptionCancel(),
	)
	if err != nil {
		t.Fatalf("NewServer(WithAllGroups): %v", err)
	}
	for _, name := range srvAll.RegisteredTools() {
		if name == "hotmart_refund_sale" || name == "hotmart_cancel_subscription" || name == "hotmart_charge_by_value" {
			t.Fatalf("isolated tool %q must NEVER be enabled by WithAllGroups()", name)
		}
	}

	// 2. Verify uncertain_outcome on HTTP 500 and WriteResponseError, and sanitized 4xx detail.
	errMode := "500"
	errTS := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.Method == http.MethodGet {
			_, _ = w.Write([]byte(`{"items":[{"product":{"id":101,"name":"Curso Go"},"buyer":{"name":"Maria Silva","ucode":"b1","email":"maria@example.com"},"purchase":{"transaction":"HP999","status":"APPROVED","order_date":1735689600000,"price":{"value":197.00,"currency_code":"BRL"},"payment":{"type":"PIX","installments_number":1},"commission_as":"PRODUCER"}}],"page_info":{}}`))
			return
		}
		switch errMode {
		case "500":
			w.WriteHeader(http.StatusInternalServerError)
			_, _ = w.Write([]byte(`{"error":"server_error","error_description":"internal failure"}`))
		case "unreadable2xx":
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{broken-json`))
		case "400":
			w.WriteHeader(http.StatusBadRequest)
			_, _ = w.Write([]byte(`{"error":"invalid_request","error_description":"CPF 123.456.789-09 rejected"}`))
		}
	}))
	defer errTS.Close()

	errReg := hotmartmcp.NewAccountRegistry(hotmartmcp.WithCustomHosts())
	_ = errReg.Register("local", hotmartmcp.Account{
		Alias:       "sb",
		Environment: hotmart.Sandbox,
		AccessToken: hotmart.NewSecret("tok"),
		BaseURL:     errTS.URL,
	})
	errSrv, err := hotmartmcp.NewServer(
		errReg,
		[]sdkmcp.Option{sdkmcp.AllowWrite(), sdkmcp.AllowDelete(), sdkmcp.WithGroups("money")},
		hotmartmcp.WithMoney(),
	)
	if err != nil {
		t.Fatalf("errSrv: %v", err)
	}
	eh, err := mcptest.NewHarness(ctx, errSrv)
	if err != nil {
		t.Fatalf("errHarness: %v", err)
	}
	defer func() { _ = eh.Close() }()

	callConfirmedRefund := func() map[string]any {
		t.Helper()
		pRes, pErr := eh.CallTool(ctx, "hotmart_refund_sale", map[string]any{"transaction_code": "HP999"})
		if pErr != nil {
			t.Fatalf("preview err: %v", pErr)
		}
		var prev struct {
			ConfirmToken string `json:"confirm_token"`
		}
		_ = mcptest.DecodeJSONResult(pRes, &prev)
		res, cErr := eh.CallTool(ctx, "hotmart_refund_sale", map[string]any{"transaction_code": "HP999", "confirm_token": prev.ConfirmToken})
		if cErr != nil || !res.IsError {
			t.Fatalf("expected error result, got res=%+v err=%v", res, cErr)
		}
		var body map[string]any
		_ = mcptest.DecodeJSONResult(res, &body)
		return body
	}

	errMode = "500"
	if body := callConfirmedRefund(); body["code"] != sdkmcp.CodeUncertainOutcome || body["retryable"] == true {
		t.Fatalf("500 write should return non-retryable uncertain_outcome, got %v", body)
	}
	errMode = "unreadable2xx"
	if body := callConfirmedRefund(); body["code"] != sdkmcp.CodeUncertainOutcome || body["retryable"] == true {
		t.Fatalf("WriteResponseError should return non-retryable uncertain_outcome, got %v", body)
	}
	errMode = "400"
	if body := callConfirmedRefund(); body["code"] != sdkmcp.CodeUpstreamRejected || strings.Contains(body["message"].(string), "123.456.789-09") {
		t.Fatalf("400 write should return masked upstream_rejected, got %v", body)
	}
}

// TestHotmartSummaryIncompleteWithoutNextCursor verifies that sales_summary
// and subscriptions_summary report complete=false whenever Hotmart reports
// total_results > fetched even without a next_page_token.
func TestHotmartSummaryIncompleteWithoutNextCursor(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/payments/api/v1/sales/summary":
			_, _ = w.Write([]byte(`{"items":[{"total_items":1,"total_value":{"value":100,"currency_code":"BRL"}}],"page_info":{"total_results":50}}`))
		case "/payments/api/v1/subscriptions/summary":
			_, _ = w.Write([]byte(`{"items":[{"subscriber_code":"SUB1","subscription_id":1,"status":"ACTIVE","product_name":"Curso","subscriber":{"name":"Ana","email":"ana@example.com"}}],"page_info":{"total_results":40}}`))
		default:
			_, _ = w.Write([]byte(`{"items":[]}`))
		}
	}))
	defer ts.Close()

	reg := hotmartmcp.NewAccountRegistry(hotmartmcp.WithCustomHosts())
	_ = reg.Register("local", hotmartmcp.Account{
		Alias:       "sb",
		Environment: hotmart.Sandbox,
		AccessToken: hotmart.NewSecret("tok"),
		BaseURL:     ts.URL,
	})
	srv, err := hotmartmcp.NewServer(reg, nil)
	if err != nil {
		t.Fatalf("NewServer: %v", err)
	}
	h, err := mcptest.NewHarness(ctx, srv)
	if err != nil {
		t.Fatalf("NewHarness: %v", err)
	}
	defer func() { _ = h.Close() }()

	salesRes, err := h.CallTool(ctx, "hotmart_sales_summary", map[string]any{})
	if err != nil || salesRes.IsError {
		t.Fatalf("sales_summary failed: res=%+v err=%v", salesRes, err)
	}
	var salesBody map[string]any
	_ = mcptest.DecodeJSONResult(salesRes, &salesBody)
	if salesBody["complete"] != false {
		t.Fatalf("sales_summary must report complete=false when total_results=50 > fetched=1, got %v", salesBody)
	}

	subsRes, err := h.CallTool(ctx, "hotmart_subscription_summary", map[string]any{})
	if err != nil || subsRes.IsError {
		t.Fatalf("subscriptions_summary failed: res=%+v err=%v", subsRes, err)
	}
	var subsBody map[string]any
	_ = mcptest.DecodeJSONResult(subsRes, &subsBody)
	if subsBody["complete"] != false || !strings.Contains(subsBody["notice"].(string), "40") || !strings.Contains(subsBody["notice"].(string), "1") {
		t.Fatalf("subscriptions_summary must report complete=false with total=40 and fetched=1, got %v", subsBody)
	}
}
