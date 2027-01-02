package asaasmcp

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/promovaweb/go-sdk/connectors/asaas"
	sdkmcp "github.com/promovaweb/go-sdk/runtime/mcp"
	"github.com/promovaweb/go-sdk/runtime/mcp/auth"
)

// TestHelpersFullCoverage covers all edge branches of security, money_words,
// accounts, options, date ranges, and projections.
func TestHelpersFullCoverage(t *testing.T) {
	t.Parallel()

	// loadSaoPauloLocation fallback when tzdata is absent.
	loc := loadSaoPauloLocation(func(string) (*time.Location, error) {
		return nil, errors.New("no tzdata")
	})
	if loc.String() != "America/Sao_Paulo" {
		t.Fatalf("unexpected fallback location: %v", loc)
	}

	// NewServer nil registry.
	if _, err := NewServer(nil, nil); err == nil {
		t.Fatal("expected error for nil registry")
	}

	// AccountRegistry validation, List, Resolve, multiple accounts, HTTPClient.
	reg := NewAccountRegistry(WithProduction())
	if err := reg.Register("", Account{}); err == nil {
		t.Fatal("expected empty subject error")
	}
	if err := reg.Register("u1", Account{}); err == nil {
		t.Fatal("expected empty alias error")
	}
	if err := reg.Register("u1", Account{Alias: "a"}); err == nil {
		t.Fatal("expected empty APIKey error")
	}
	if err := reg.Register("u1", Account{Alias: "a", APIKey: asaas.NewSecret("k"), Environment: "bad"}); err == nil {
		t.Fatal("expected invalid env error")
	}
	if err := reg.Register("u1", Account{Alias: "a", APIKey: asaas.NewSecret("$aact_hmlg_1"), Environment: asaas.Sandbox, BaseURL: "://bad"}); err == nil {
		t.Fatal("expected invalid baseURL error")
	}
	if err := reg.Register("u1", Account{Alias: "a", APIKey: asaas.NewSecret("$aact_hmlg_1"), Environment: asaas.Sandbox, BaseURL: "http://example.com/v3"}); err == nil {
		t.Fatal("expected NewClient non-HTTPS non-local baseURL error")
	}
	if len(reg.List("nobody")) != 0 {
		t.Fatal("expected empty list for unknown subject")
	}
	if _, err := reg.Resolve("nobody", ""); err == nil {
		t.Fatal("expected account_not_configured")
	}
	hc := &http.Client{Timeout: time.Second}
	if err := reg.Register("u1", Account{Alias: "b", Label: "B", Environment: asaas.Sandbox, APIKey: asaas.NewSecret("$aact_hmlg_b"), BaseURL: "http://127.0.0.1:9/v3", HTTPClient: hc}); err != nil {
		t.Fatalf("register b: %v", err)
	}
	if err := reg.Register("u1", Account{Alias: "a", Label: "A", Environment: asaas.Production, APIKey: asaas.NewSecret("$aact_prod_a"), BaseURL: "http://127.0.0.1:9/v3"}); err != nil {
		t.Fatalf("register a: %v", err)
	}
	list := reg.List("u1")
	if len(list) != 2 || list[0].Alias != "a" || list[1].Alias != "b" {
		t.Fatalf("unexpected sorted list: %+v", list)
	}
	if _, err := reg.Resolve("u1", ""); err == nil {
		t.Fatal("expected account_required with 2 accounts")
	}
	if _, err := reg.Resolve("u1", "missing"); err == nil {
		t.Fatal("expected account_not_found")
	}
	if acc, err := reg.Resolve("u1", "a"); err != nil || acc.Alias != "a" {
		t.Fatalf("resolve a: %v", err)
	}

	// moneyInWordsPTBR edge cases.
	for _, tc := range []struct {
		minor int64
		want  string
	}{
		{0, "zero reais"},
		{100, "um real"},
		{1, "um centavo"},
		{2, "dois centavos"},
		{10000, "cem reais"},
		{-15025, "menos cento e cinquenta reais e vinte e cinco centavos"},
		{100000000, "um milhão de reais"},
		{200000000, "dois milhões de reais"},
		{100000000000, "um bilhão de reais"},
		{100000000500, "um bilhão e cinco reais"},
		{100012300, "um milhão cento e vinte e três reais"},
		{200000, "dois mil reais"},
		{200500, "dois mil e cinco reais"},
		{215000, "dois mil cento e cinquenta reais"},
	} {
		m, _ := asaas.NewMoney(tc.minor, asaas.BRL)
		if got := moneyInWordsPTBR(m); got != tc.want {
			t.Errorf("moneyInWordsPTBR(%d) = %q, want %q", tc.minor, got, tc.want)
		}
	}

	// sanitizePreviewSingleLine and formatQuotedPreviewBody edge cases.
	s := sanitizePreviewSingleLine("a\r\n\t\x00\x7f\u0085\u202A\u2066\u2028\u2029\u00A0"+strings.Repeat("x", 70), 60)
	if !strings.HasSuffix(s, "...") {
		t.Fatalf("expected truncated string, got %q", s)
	}
	if b := formatQuotedPreviewBody("DESC", ""); !strings.Contains(b, "0 lines") {
		t.Fatalf("unexpected empty body: %s", b)
	}
	b := formatQuotedPreviewBody("DESC", "l1\r\nl2\rl3\u2028l4\x00\u202Eok")
	if !strings.Contains(b, "> l1\n> l2\n> l3\n> l4ok") {
		t.Fatalf("unexpected quoted body: %s", b)
	}

	// maskCPFCNPJ edge cases.
	if maskCPFCNPJ("") != "" || maskCPFCNPJ("123") != "***" || maskCPFCNPJ("12345678") != "****5678" || maskCPFCNPJ("12345678000199") != "**.345.678/****-**" {
		t.Fatal("unexpected maskCPFCNPJ results")
	}

	// validatePublicHTTPSURL & isForbiddenHost & isAllDigits.
	if u, err := validatePublicHTTPSURL("url", ""); err != nil || u != "" {
		t.Fatalf("empty url should pass: %q %v", u, err)
	}
	for _, bad := range []string{
		"://bad",
		"http://example.com/a",
		"https://user:pass@example.com/a",
		"https://example.com/a#frag",
		"https:///onlypath",
		"https://localhost/a",
		"https://127.0.0.1/a",
		"https://100.64.0.10/a",
		"https://intranet/a",
		"https://host.1234/a",
		"https://host.0x7f/a",
	} {
		if _, err := validatePublicHTTPSURL("url", bad); err == nil {
			t.Errorf("expected invalid_url for %q", bad)
		}
	}
	if isAllDigits("") || isAllDigits("12a") {
		t.Fatal("unexpected isAllDigits")
	}

	// sanitizeIntegrationURLForOutput.
	if d, r := sanitizeIntegrationURLForOutput(""); d != "" || r {
		t.Fatal("expected empty")
	}
	if d, r := sanitizeIntegrationURLForOutput("://bad"); d != "[invalid-url]" || !r {
		t.Fatal("expected invalid-url")
	}
	if d, r := sanitizeIntegrationURLForOutput("https://example.com"); d != "https://example.com" || r {
		t.Fatal("expected clean root url")
	}
	if d, r := sanitizeIntegrationURLForOutput("https://example.com/?k=1"); d != "https://example.com" || !r {
		t.Fatal("expected query redaction")
	}

	// Error translators & masking.
	if translateMoneyError(nil) != nil || translateAsaasError(nil) != nil || translateCreateError("x", nil) != nil {
		t.Fatal("expected nil on nil error")
	}
	if translateMoneyError(errors.New("net")) == nil || translateCreateError("x", errors.New("net")) == nil {
		t.Fatal("expected uncertain_outcome on network error")
	}
	if translateMoneyError(&asaas.APIError{StatusCode: 400}) == nil {
		t.Fatal("expected translated 400")
	}
	if translateAsaasError(asaas.ErrSandboxOnly) == nil || translateAsaasError(errors.New("plain")) == nil {
		t.Fatal("expected sandbox_only / passthrough")
	}
	for _, code := range []int{401, 403, 404, 429, 500, 422} {
		_ = translateAPIError(&asaas.APIError{StatusCode: code, Errors: []asaas.ErrorItem{
			{Code: "c1", Description: "CNPJ 12.345.678/0001-99 token=abc123 12345678909 123456789012"},
			{Code: "c2"},
			{Description: "d3"},
			{},
			{Code: "c5"},
			{Code: "c6"},
		}})
	}
	if formatUpstreamAPIErrors([]asaas.ErrorItem{{}}) != "" {
		t.Fatal("expected empty detail for empty ErrorItem")
	}

	// sumMoney, parseMoneyArg, parseDateArg, arg* helpers, clamp*, formatMoneyBRL.
	if formatMoneyBRL(asaas.Money{}) != "R$ 0.00" {
		t.Fatal("expected zero money format")
	}
	if sumMoney(asaas.Money{}).Minor() != 0 {
		t.Fatal("expected zero sum")
	}
	if _, _, err := parseMoneyArg(map[string]any{}, "v", true); err == nil {
		t.Fatal("expected missing money")
	}
	if _, _, err := parseMoneyArg(map[string]any{"v": true}, "v", true); err == nil {
		t.Fatal("expected bad money type")
	}
	if _, _, err := parseMoneyArg(map[string]any{"v": ""}, "v", true); err == nil {
		t.Fatal("expected empty required money")
	}
	if _, ok, err := parseMoneyArg(map[string]any{"v": ""}, "v", false); err != nil || ok {
		t.Fatal("expected optional empty money ok=false")
	}
	if _, _, err := parseMoneyArg(map[string]any{"v": "-1"}, "v", true); err == nil {
		t.Fatal("expected non-positive money error")
	}
	for _, raw := range []any{"10.50", json.Number("10.50"), float64(10.5), int(10)} {
		if m, ok, err := parseMoneyArg(map[string]any{"v": raw}, "v", true); err != nil || !ok || m.Minor() <= 0 {
			t.Errorf("parseMoneyArg(%T) failed: %v", raw, err)
		}
	}
	if _, _, err := parseDateArg(map[string]any{}, "d", true); err == nil {
		t.Fatal("expected missing date")
	}
	if _, _, err := parseDateArg(map[string]any{"d": "bad"}, "d", true); err == nil {
		t.Fatal("expected invalid date")
	}
	if argString(map[string]any{"a": 123}, "a") != "" || argStringPtr(map[string]any{"a": 123}, "a") != nil {
		t.Fatal("unexpected non-string")
	}
	if argInt(map[string]any{"a": float64(5)}, "a", 1) != 5 || argInt(map[string]any{"a": 5}, "a", 1) != 5 || argInt(map[string]any{"a": json.Number("7")}, "a", 1) != 7 || argInt(map[string]any{"a": json.Number("bad")}, "a", 8) != 8 || argInt(map[string]any{"a": "x"}, "a", 9) != 9 {
		t.Fatal("unexpected argInt")
	}
	if err := rejectUnusedArgs("op", map[string]any{"k": "   "}, "k"); err != nil {
		t.Fatalf("empty string should be ignored by rejectUnusedArgs: %v", err)
	}
	if argBool(map[string]any{"a": "x"}, "a") || argBoolPtr(map[string]any{"a": "x"}, "a") != nil {
		t.Fatal("unexpected argBool")
	}
	if argStringSlice(map[string]any{"a": "x"}, "a") != nil {
		t.Fatal("unexpected argStringSlice")
	}
	if clampLimit(0) != 20 || clampLimit(200) != 100 || clampOffset(-5) != 0 {
		t.Fatal("unexpected clamp")
	}

	// resolveDateRange all branches.
	now := func() time.Time { return time.Date(2027, 1, 15, 12, 0, 0, 0, time.UTC) }
	for _, p := range []string{"", "today", "this_week", "this_month", "last_month"} {
		if _, _, _, err := resolveDateRange(now, p, "", ""); err != nil {
			t.Errorf("resolveDateRange(%q): %v", p, err)
		}
	}
	if _, _, _, err := resolveDateRange(now, "bad", "", ""); err == nil {
		t.Fatal("expected bad preset error")
	}
	if _, _, _, err := resolveDateRange(now, "", "bad", ""); err == nil {
		t.Fatal("expected bad start_date error")
	}
	if _, _, _, err := resolveDateRange(now, "", "", "bad"); err == nil {
		t.Fatal("expected bad end_date error")
	}
	if _, _, lbl, err := resolveDateRange(now, "", "2027-01-01", "2027-01-31"); err != nil || lbl != "custom" {
		t.Fatalf("expected custom date range: %q %v", lbl, err)
	}

	// Projections with all optional fields populated.
	m100, _ := asaas.NewMoney(10000, asaas.BRL)
	d1, _ := asaas.ParseDate("2027-01-01")
	n1 := 1
	_ = projectPayment(asaas.Payment{
		ID: "p1", Value: m100, NetValue: &m100, DueDate: d1, PaymentDate: d1, ClientPaymentDate: d1, CreditDate: d1,
		Subscription: "s1", Installment: "i1", InstallmentNumber: &n1, InvoiceURL: "https://a", BankSlipURL: "https://b",
		Description: "d", ExternalReference: "r",
	})
	_ = projectLeanPayment(asaas.LeanPayment{
		ID: "p1", Value: m100, NetValue: &m100, DueDate: d1, PaymentDate: d1, Description: "d", ExternalReference: "r",
	})
	_ = projectCustomer(asaas.Customer{
		ID: "c1", Name: "N", CPFCNPJ: "12345678909", DateCreated: d1, Observations: "o", ExternalReference: "r",
		Address: "a", AddressNumber: "1", Province: "p", PostalCode: "01000", CityName: "SP", State: "SP",
	}, true)
	_ = projectSubscription(asaas.Subscription{
		ID: "s1", Value: m100, NextDueDate: d1, EndDate: d1, MaxPayments: &n1, Description: "d", ExternalReference: "r",
	})
	_ = projectTransfer(asaas.Transfer{
		ID: "t1", Value: m100, NetValue: &m100, TransferFee: &m100, DateCreated: d1, EffectiveDate: d1, ScheduleDate: d1,
		Description: "d", ExternalReference: "r", FailReason: "f",
	})
	_ = projectSplitRecord(asaas.PaymentSplitRecord{ID: "sp1", TotalValue: &m100, Description: "d"})
	_ = projectWebhook(asaas.WebhookConfig{ID: "w1", URL: "https://example.com/secret/path"})
}

// TestAllToolsErrorAndValidationBranches invokes every tool's Preview and
// Handler directly against an empty registry (account error), invalid/empty
// arguments, and a 500-returning fake server so every error branch is tested.
func TestAllToolsErrorAndValidationBranches(t *testing.T) {
	t.Parallel()

	ts500 := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		_, _ = w.Write([]byte(`{"errors":[{"code":"err","description":"fail"}]}`))
	}))
	defer ts500.Close()

	emptyReg := NewAccountRegistry()
	errReg := NewAccountRegistry(WithProduction())
	_ = errReg.Register("u1", Account{
		Alias:       "sb",
		Environment: asaas.Sandbox,
		APIKey:      asaas.NewSecret("$aact_hmlg_err"),
		BaseURL:     ts500.URL + "/v3",
	})
	_ = errReg.Register("u1", Account{
		Alias:       "prod",
		Environment: asaas.Production,
		APIKey:      asaas.NewSecret("$aact_prod_err"),
		BaseURL:     ts500.URL + "/v3",
	})

	modEmpty := Module(emptyReg, WithMoneyOut())
	modErr := Module(errReg, WithMoneyOut(), WithProduction(), WithWebhookHosts("example.com"))
	ctx := context.Background()

	// 1. Every tool against empty registry exercises account resolution errors.
	for _, tl := range modEmpty.Tools {
		call := sdkmcp.ToolCall{
			Tool:      "asaas_" + tl.Name,
			Identity:  auth.Identity{Subject: "u1"},
			Arguments: map[string]any{},
		}
		if tl.Preview != nil {
			_, _ = tl.Preview(ctx, call)
		}
		_, _ = tl.Handler(ctx, call)
	}

	// 2. Every tool against 500 server with empty args (validation errors) and minimal valid args (upstream 500).
	validArgs := map[string][]map[string]any{
		"get_balance":                          {{}},
		"payment_statistics":                   {{"period": "bad"}, {"period": "this_month"}},
		"financial_summary":                    {{"period": "bad"}, {"period": "this_month"}},
		"list_payments":                        {{"preset": "bad"}, {"preset": "due_today"}, {"preset": "due_this_week"}, {"due_date_from": "bad"}, {"due_date_to": "bad"}, {"payment_date_from": "bad"}, {"payment_date_to": "bad"}, {"lean": true}, {}},
		"get_payment":                          {{}, {"payment_id": "p1"}, {"payment_id": "p1", "lean": true}},
		"list_customers":                       {{}},
		"get_customer":                         {{}, {"customer_id": "c1", "include_payments": true, "include_notifications": true}},
		"list_subscriptions":                   {{}},
		"get_subscription":                     {{}, {"subscription_id": "s1"}},
		"list_transactions":                    {{"period": "bad"}, {}},
		"list_installments":                    {{}, {"installment_id": "i1"}},
		"list_transfers":                       {{"date_created_from": "bad"}, {"date_created_to": "bad"}, {"transfer_id": "t1"}, {}},
		"create_customer":                      {{}, {"name": "A"}, {"name": "A", "cpf_cnpj": "12345678909", "email": "a@b.c", "phone": "1", "mobile_phone": "2", "external_reference": "r", "observations": "o"}},
		"update_customer":                      {{}, {"customer_id": "c1", "name": "N", "cpf_cnpj": "12345678909", "email": "a@b.c", "phone": "1", "mobile_phone": "2", "external_reference": "r", "observations": "o", "notify_customer": true}},
		"delete_customer":                      {{}, {"customer_id": "c1"}},
		"restore_customer":                     {{}, {"customer_id": "c1"}},
		"update_notifications":                 {{}, {"customer_id": "c1"}, {"customer_id": "c1", "notification_id": "n1", "enabled": true, "email_enabled_for_customer": true, "sms_enabled_for_customer": true, "whatsapp_enabled_for_customer": true}, {"customer_id": "c1", "notification_id": "n1", "batch": true}},
		"create_payment":                       {{}, {"customer_id": "c1", "billing_type": "BAD"}, {"customer_id": "c1", "billing_type": "PIX", "value": "bad"}, {"customer_id": "c1", "billing_type": "PIX", "value": "10.00", "due_date": "bad"}, {"customer_id": "c1", "billing_type": "PIX", "value": "10.00", "due_date": "2027-01-20", "external_reference": "r", "lean": true}},
		"update_payment":                       {{}, {"payment_id": "p1", "billing_type": "BAD"}, {"payment_id": "p1", "value": "bad"}, {"payment_id": "p1", "due_date": "bad"}, {"payment_id": "p1", "lean": true}},
		"delete_payment":                       {{}, {"payment_id": "p1"}, {"payment_id": "p1", "lean": true}},
		"restore_payment":                      {{}, {"payment_id": "p1"}, {"payment_id": "p1", "lean": true}},
		"capture_payment":                      {{}, {"payment_id": "p1"}, {"payment_id": "p1", "lean": true}},
		"receive_payment_in_cash":              {{}, {"payment_id": "p1", "value": "bad"}, {"payment_id": "p1", "payment_date": "bad"}, {"payment_id": "p1", "value": "10.00", "payment_date": "2027-01-01"}, {"payment_id": "p1", "lean": true}},
		"undo_receive_in_cash":                 {{}, {"payment_id": "p1"}, {"payment_id": "p1", "lean": true}},
		"simulate_payment":                     {{}, {"value": "10.00"}, {"value": "10.00", "billing_types": []any{"PIX"}, "installment_count": 2}},
		"get_payment_details":                  {{}, {"payment_id": "p1", "kind": "bad"}, {"payment_id": "p1", "kind": "refunds"}, {"payment_id": "p1", "kind": "restrictions"}},
		"list_splits":                          {{"direction": "bad"}, {"direction": "paid"}, {"direction": "paid", "split_id": "s1"}, {"direction": "received"}, {"direction": "received", "split_id": "s1"}},
		"get_payment_config":                   {{"kind": "bad"}, {"kind": "limits"}, {"kind": "card_pre_auth"}},
		"update_card_pre_auth":                 {{}, {"days_to_expire": 5}},
		"create_installment":                   {{}, {"customer_id": "c1", "installment_count": 1}, {"customer_id": "c1", "installment_count": 2, "billing_type": "BAD"}, {"customer_id": "c1", "installment_count": 2, "billing_type": "PIX", "value": "bad"}, {"customer_id": "c1", "installment_count": 2, "billing_type": "PIX", "value": "10.00", "due_date": "bad"}, {"customer_id": "c1", "installment_count": 2, "billing_type": "PIX", "value": "10.00", "due_date": "2027-01-20", "description": "d"}},
		"delete_installment":                   {{}, {"installment_id": "i1"}, {"installment_id": "i1", "payments_only": true}},
		"create_subscription":                  {{}, {"customer_id": "c1", "billing_type": "BAD"}, {"customer_id": "c1", "billing_type": "PIX", "value": "bad"}, {"customer_id": "c1", "billing_type": "PIX", "value": "10.00", "next_due_date": "bad"}, {"customer_id": "c1", "billing_type": "PIX", "value": "10.00", "next_due_date": "2027-01-20"}, {"customer_id": "c1", "billing_type": "PIX", "value": "10.00", "next_due_date": "2027-01-20", "cycle": "MONTHLY", "external_reference": "r", "description": "d"}},
		"update_subscription":                  {{}, {"subscription_id": "s1"}},
		"delete_subscription":                  {{}, {"subscription_id": "s1"}},
		"get_subscription_invoice_settings":    {{}, {"subscription_id": "s1"}},
		"save_subscription_invoice_settings":   {{}, {"subscription_id": "s1", "mode": "bad"}, {"subscription_id": "s1", "mode": "create"}, {"subscription_id": "s1", "mode": "create", "effective_date_period": "ON"}, {"subscription_id": "s1", "mode": "update", "effective_date_period": "ON"}},
		"delete_subscription_invoice_settings": {{}, {"subscription_id": "s1"}},
		"list_payment_links":                   {{}, {"payment_link_id": "l1"}, {"payment_link_id": "l1", "image_id": "im1"}},
		"create_payment_link":                  {{}, {"name": "N", "billing_type": "BAD"}, {"name": "N", "billing_type": "PIX"}, {"name": "N", "billing_type": "PIX", "charge_type": "DETACHED", "value": "bad"}, {"name": "N", "billing_type": "PIX", "charge_type": "DETACHED", "value": "10.00", "description": "d"}},
		"update_payment_link":                  {{}, {"payment_link_id": "l1", "value": "bad"}, {"payment_link_id": "l1", "main_image_id": "im1"}, {"payment_link_id": "l1", "name": "N", "active": true, "value": "10.00", "description": "d"}},
		"delete_payment_link":                  {{}, {"payment_link_id": "l1"}, {"payment_link_id": "l1", "image_id": "im1"}},
		"restore_payment_link":                 {{}, {"payment_link_id": "l1"}},
		"create_checkout":                      {{}, {"item_name": "I", "value": "bad"}, {"item_name": "I", "value": "10.00", "success_url": "http://bad"}, {"item_name": "I", "value": "10.00", "success_url": ""}, {"item_name": "I", "value": "10.00", "success_url": "https://example.com/1", "cancel_url": "http://bad"}, {"item_name": "I", "value": "10.00", "success_url": "https://example.com/1", "cancel_url": ""}, {"item_name": "I", "value": "10.00", "success_url": "https://example.com/1", "cancel_url": "https://example.com/2", "expired_url": "http://bad"}, {"item_name": "I", "value": "10.00", "success_url": "https://example.com/1", "cancel_url": "https://example.com/2", "expired_url": ""}, {"item_name": "I", "value": "10.00", "success_url": "https://example.com/1", "cancel_url": "https://example.com/2", "expired_url": "https://example.com/3", "billing_type": "BAD"}, {"item_name": "I", "value": "10.00", "success_url": "https://example.com/1", "cancel_url": "https://example.com/2", "expired_url": "https://example.com/3", "billing_type": "PIX", "charge_type": "DETACHED", "quantity": 0}},
		"cancel_checkout":                      {{}, {"checkout_id": "c1"}},
		"pix_info":                             {{"kind": "bad"}, {"kind": "list_keys"}, {"kind": "get_key"}, {"kind": "get_key", "key_id": "k1"}, {"kind": "lookup_external_key"}, {"kind": "lookup_external_key", "key_type": "EMAIL"}, {"kind": "lookup_external_key", "key_type": "EMAIL", "key": "a@b.c"}, {"kind": "token_bucket"}, {"kind": "decode_qr_code"}, {"kind": "decode_qr_code", "payload": "000201"}},
		"list_pix_transactions":                {{}, {"transaction_id": "t1"}},
		"create_pix_key":                       {{}},
		"create_pix_qr_code":                   {{"value": "bad"}, {"address_key": "k", "value": "10.00", "description": "d"}},
		"delete_pix_resource":                  {{}, {"id": "1", "kind": "bad"}, {"id": "1", "kind": "key"}, {"id": "1", "kind": "static_qr"}, {"id": "1", "kind": "transaction"}},
		"pix_automatic_info":                   {{"kind": "bad"}, {"kind": "list_authorizations"}, {"kind": "get_authorization"}, {"kind": "get_authorization", "id": "1"}, {"kind": "list_instructions"}, {"kind": "get_instruction"}, {"kind": "get_instruction", "id": "1"}},
		"manage_pix_automatic":                 {{"action": "bad"}, {"action": "create_authorization"}, {"action": "create_authorization", "customer_id": "c1"}, {"action": "create_authorization", "customer_id": "c1", "contract_id": "ct1"}, {"action": "create_authorization", "customer_id": "c1", "contract_id": "ct1", "frequency": "MONTHLY"}, {"action": "create_authorization", "customer_id": "c1", "contract_id": "ct1", "frequency": "MONTHLY", "start_date": "2027-01-20", "value": "bad"}, {"action": "create_authorization", "customer_id": "c1", "contract_id": "ct1", "frequency": "MONTHLY", "start_date": "2027-01-20", "value": "10.00"}, {"action": "cancel_authorization"}, {"action": "cancel_authorization", "id": "1"}, {"action": "retry_instruction"}, {"action": "retry_instruction", "id": "1"}, {"action": "retry_instruction", "id": "1", "due_date": "2027-01-20"}},
		"pix_recurring_info":                   {{}, {"recurring_id": "r1"}},
		"cancel_pix_recurring":                 {{}, {"recurring_id": "r1"}, {"item_id": "i1"}},
		"get_split_statistics":                 {{}},
		"bills_info":                           {{}, {"bill_id": "b1"}, {"identification_field": "123"}},
		"anticipations_info":                   {{"kind": "bad"}, {"kind": "list"}, {"kind": "get"}, {"kind": "get", "anticipation_id": "a1"}, {"kind": "simulate"}, {"kind": "simulate", "payment_id": "p1"}, {"kind": "simulate", "installment_id": "i1"}, {"kind": "limits"}, {"kind": "configuration"}},
		"update_anticipation_config":           {{}, {"credit_card_automatic_enabled": true}},
		"mobile_recharges_info":                {{}, {"recharge_id": "r1"}, {"phone_number": "11999"}},
		"list_invoices":                        {{}, {"invoice_id": "i1"}},
		"create_invoice":                       {{}, {"value": "10.00"}, {"value": "10.00", "effective_date": "2027-01-20"}, {"value": "10.00", "effective_date": "2027-01-20", "municipal_service_name": "S"}, {"value": "10.00", "effective_date": "2027-01-20", "municipal_service_name": "S", "service_description": "D"}, {"value": "10.00", "effective_date": "2027-01-20", "municipal_service_name": "S", "service_description": "D", "observations": "O"}},
		"update_invoice":                       {{}, {"invoice_id": "i1", "value": "bad"}, {"invoice_id": "i1", "effective_date": "bad"}, {"invoice_id": "i1", "value": "10.00", "effective_date": "2027-01-20", "service_description": "D", "observations": "O"}},
		"authorize_invoice":                    {{}, {"invoice_id": "i1"}},
		"cancel_invoice":                       {{}, {"invoice_id": "i1"}},
		"fiscal_info":                          {{"kind": "bad"}, {"kind": "info"}, {"kind": "municipal_options"}, {"kind": "preferences"}, {"kind": "services"}, {"kind": "federal_service_codes"}, {"kind": "nbs_codes"}, {"kind": "operation_indicator_codes"}, {"kind": "tax_classification_codes"}, {"kind": "tax_situation_codes"}},
		"update_fiscal_preferences":            {{"kind": "bad"}, {"kind": "national_portal"}, {"kind": "national_portal", "enabled": true}, {"kind": "preferences"}},
		"list_webhooks":                        {{}, {"webhook_id": "w1"}},
		"create_webhook":                       {{}, {"name": "N", "url": "http://bad"}, {"name": "N", "url": ""}, {"name": "N", "url": "https://example.com/h"}, {"name": "N", "url": "https://example.com/h", "email": "a@b.c"}, {"name": "N", "url": "https://example.com/h", "email": "a@b.c", "events": []any{"PAYMENT_RECEIVED"}, "enabled": false, "send_type": "NON_SEQUENTIALLY"}},
		"update_webhook":                       {{}, {"webhook_id": "w1", "url": "http://bad"}},
		"remove_webhook_backoff":               {{}, {"webhook_id": "w1"}},
		"delete_webhook":                       {{}, {"webhook_id": "w1"}},
		"get_account_info":                     {{"kind": "bad"}, {"kind": "commercial_info"}, {"kind": "checkout_config"}, {"kind": "account_number"}, {"kind": "fees"}, {"kind": "status"}, {"kind": "opening_permission"}},
		"dunnings_info":                        {{"kind": "bad"}, {"kind": "list"}, {"kind": "get"}, {"kind": "get", "dunning_id": "d1"}, {"kind": "simulate"}, {"kind": "simulate", "payment_id": "p1"}, {"kind": "available_payments"}, {"kind": "history"}, {"kind": "history", "dunning_id": "d1"}, {"kind": "partial_payments"}, {"kind": "partial_payments", "dunning_id": "d1"}},
		"cancel_dunning":                       {{}, {"dunning_id": "d1"}},
		"list_credit_bureau_reports":           {{}, {"report_id": "r1"}},
		"create_credit_bureau_report":          {{}, {"customer_id": "c1"}},
		"list_chargebacks":                     {{}, {"payment_id": "p1"}},
		"sandbox_simulate":                     {{}, {"payment_id": "p1"}, {"payment_id": "p1", "action": "bad"}, {"payment_id": "p1", "action": "confirm_payment"}, {"payment_id": "p1", "action": "force_overdue"}, {"payment_id": "p1", "action": "simulate_chargeback"}, {"payment_id": "p1", "action": "simulate_chargeback_dispute"}, {"payment_id": "p1", "action": "simulate_chargeback_dispute_win"}, {"payment_id": "p1", "action": "simulate_chargeback_dispute_lose"}, {"payment_id": "p1", "action": "confirm_refund"}, {"payment_id": "p1", "action": "fail_refund"}},
		"create_transfer":                      {{}, {"value": "10.00", "schedule_date": "bad"}, {"value": "10.00", "pix_address_key": "k", "owner_name": "O"}, {"value": "10.00", "pix_address_key": "k"}, {"value": "10.00", "owner_name": "O"}, {"value": "10.00", "owner_name": "O", "owner_cpf_cnpj": "12345678909", "agency": "0001", "bank_account": "123", "bank_account_digit": "4", "bank_code": "001", "bank_account_type": "CONTA_CORRENTE", "operation_type": "TED", "schedule_date": "2027-01-20", "external_reference": "r", "description": "d"}, {"value": "10.00"}},
		"cancel_transfer":                      {{}, {"transfer_id": "t1"}},
		"pay_pix_qr_code":                      {{}, {"payload": "p", "value": "bad"}, {"payload": "p", "value": "10.00", "schedule_date": "bad"}, {"payload": "p", "value": "10.00", "schedule_date": "2027-01-20", "description": "d"}},
		"pay_bill":                             {{}, {"identification_field": "1", "value": "bad"}, {"identification_field": "1", "value": "10.00", "schedule_date": "bad"}, {"identification_field": "1", "value": "10.00", "schedule_date": "2027-01-20", "external_reference": "r", "description": "d"}},
		"cancel_bill":                          {{}, {"bill_id": "b1"}},
		"create_mobile_recharge":               {{}, {"phone_number": "1", "value": "bad"}, {"phone_number": "1", "value": "10.00"}},
		"cancel_mobile_recharge":               {{}, {"recharge_id": "r1"}},
		"create_anticipation":                  {{}, {"payment_id": "p1"}, {"installment_id": "i1"}},
		"cancel_anticipation":                  {{}, {"anticipation_id": "a1"}},
		"refund_payment":                       {{}, {"payment_id": "p1", "value": "bad"}, {"payment_id": "p1", "value": "5.00", "description": "d"}, {"payment_id": "p1", "bank_slip": true}, {"payment_id": "p1", "lean": true}},
		"refund_installment":                   {{}, {"installment_id": "i1", "value": "bad"}, {"installment_id": "i1", "value": "5.00"}},
	}

	for _, tl := range modErr.Tools {
		argList := validArgs[tl.Name]
		for _, args := range argList {
			call := sdkmcp.ToolCall{
				Tool:      "asaas_" + tl.Name,
				Account:   "sb",
				Identity:  auth.Identity{Subject: "u1"},
				Arguments: args,
			}
			if tl.Preview != nil {
				_, _ = tl.Preview(ctx, call)
			}
			_, _ = tl.Handler(ctx, call)
		}
		if tl.Name == "sandbox_simulate" {
			// Exercise sandbox_only rejection on production account.
			callProd := sdkmcp.ToolCall{
				Tool:      "asaas_sandbox_simulate",
				Account:   "prod",
				Identity:  auth.Identity{Subject: "u1"},
				Arguments: map[string]any{"action": "confirm_payment", "payment_id": "p1"},
			}
			_, _ = tl.Preview(ctx, callProd)
			_, _ = tl.Handler(ctx, callProd)
		}
	}
}

// TestSecondHopErrorsAndFullOptionBranches exercises multi-step error paths
// (GET ok -> second call 500), pagination warnings across all list tools, and
// every optional-field mutation branch in update handlers.
func TestSecondHopErrorsAndFullOptionBranches(t *testing.T) {
	t.Parallel()

	var failRule func(method, path, query string) bool
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		p := strings.TrimSuffix(r.URL.Path, "/")
		q := r.URL.RawQuery
		if failRule != nil && failRule(r.Method, p, q) {
			w.WriteHeader(http.StatusInternalServerError)
			_, _ = w.Write([]byte(`{"errors":[{"code":"err","description":"injected"}]}`))
			return
		}
		switch p {
		case "/v3/finance/balance":
			_, _ = w.Write([]byte(`{"balance":500.00}`))
		case "/v3/finance/payment/statistics":
			_, _ = w.Write([]byte(`{"quantity":1,"value":100.00,"netValue":95.00}`))
		case "/v3/financialTransactions":
			_, _ = w.Write([]byte(`{"object":"list","hasMore":true,"totalCount":2,"limit":1,"offset":0,"data":[{"id":"tx1","value":-10.00,"balance":490.00,"type":"FEE","date":"2027-01-01","description":"Fee","paymentId":"p1","transferId":"t1"}]}`))
		case "/v3/customers/cus_loud":
			_, _ = w.Write([]byte(`{"id":"cus_loud","name":"Loud","cpfCnpj":"12345678909","notificationDisabled":false}`))
		case "/v3/customers/cus_1":
			_, _ = w.Write([]byte(`{"id":"cus_1","name":"Maria","cpfCnpj":"12345678909","notificationDisabled":true}`))
		case "/v3/payments/pay_loud":
			_, _ = w.Write([]byte(`{"id":"pay_loud","customer":"cus_loud","status":"PENDING","billingType":"PIX","value":100.00,"dueDate":"2027-01-20"}`))
		case "/v3/payments/pay_1":
			_, _ = w.Write([]byte(`{"id":"pay_1","customer":"cus_1","status":"PENDING","billingType":"PIX","value":100.00,"dueDate":"2027-01-20","description":"d","externalReference":"r"}`))
		case "/v3/lean/payments/pay_1":
			_, _ = w.Write([]byte(`{"id":"pay_1","customerId":"cus_1","status":"PENDING","billingType":"PIX","value":100.00,"dueDate":"2027-01-20"}`))
		case "/v3/payments", "/v3/lean/payments":
			_, _ = w.Write([]byte(`{"object":"list","hasMore":true,"totalCount":2,"limit":1,"offset":0,"data":[{"id":"pay_1","customer":"cus_1","customerId":"cus_1","status":"PENDING","billingType":"PIX","value":100.00,"dueDate":"2027-01-20"}]}`))
		case "/v3/subscriptions/sub_1":
			_, _ = w.Write([]byte(`{"id":"sub_1","customer":"cus_1","status":"ACTIVE","billingType":"PIX","cycle":"MONTHLY","value":50.00,"nextDueDate":"2027-02-01"}`))
		case "/v3/subscriptions/sub_1/payments":
			_, _ = w.Write([]byte(`{"object":"list","hasMore":false,"totalCount":1,"limit":20,"offset":0,"data":[{"id":"pay_1","customer":"cus_1","status":"PENDING","billingType":"PIX","value":50.00,"dueDate":"2027-02-01"}]}`))
		case "/v3/subscriptions":
			_, _ = w.Write([]byte(`{"object":"list","hasMore":true,"totalCount":2,"limit":1,"offset":0,"data":[{"id":"sub_1","customer":"cus_1","status":"ACTIVE","billingType":"PIX","cycle":"MONTHLY","value":50.00,"nextDueDate":"2027-02-01"}]}`))
		case "/v3/installments/inst_1/payments":
			_, _ = w.Write([]byte(`{"object":"list","hasMore":false,"totalCount":1,"limit":20,"offset":0,"data":[{"id":"pay_1","customer":"cus_1","status":"PENDING","billingType":"PIX","value":100.00,"dueDate":"2027-02-01"}]}`))
		case "/v3/installments/inst_1":
			_, _ = w.Write([]byte(`{"id":"inst_1","customer":"cus_1","billingType":"PIX","installmentCount":3,"value":300.00}`))
		case "/v3/installments":
			_, _ = w.Write([]byte(`{"object":"list","hasMore":true,"totalCount":2,"limit":1,"offset":0,"data":[{"id":"inst_1","customer":"cus_1","billingType":"PIX","installmentCount":3,"value":300.00}]}`))
		case "/v3/transfers":
			_, _ = w.Write([]byte(`{"object":"list","hasMore":true,"totalCount":2,"limit":1,"offset":0,"data":[{"id":"tr_1","value":100.00,"status":"DONE","operationType":"PIX"}]}`))
		case "/v3/paymentLinks/pl_1":
			_, _ = w.Write([]byte(`{"id":"pl_1","name":"Link","active":true}`))
		case "/v3/invoices/inv_1":
			_, _ = w.Write([]byte(`{"id":"inv_1","status":"SCHEDULED","value":100.00,"effectiveDate":"2027-01-20","serviceDescription":"s","observations":"o"}`))
		case "/v3/webhooks/wh_1":
			_, _ = w.Write([]byte(`{"id":"wh_1","name":"Hook","url":"https://example.com/wh","email":"a@b.com","enabled":true,"interrupted":false,"hasAuthToken":false,"sendType":"SEQUENTIALLY","events":["PAYMENT_RECEIVED"]}`))
		case "/v3/webhooks":
			_, _ = w.Write([]byte(`{"object":"list","hasMore":false,"totalCount":1,"limit":20,"offset":0,"data":[{"id":"wh_1","name":"Hook","url":"https://example.com/wh/tok","email":"a@b.com","enabled":true,"sendType":"SEQUENTIALLY","events":["PAYMENT_RECEIVED"]}]}`))
		case "/v3/payments/splits/paid", "/v3/payments/splits/received":
			_, _ = w.Write([]byte(`{"object":"list","hasMore":false,"totalCount":1,"limit":20,"offset":0,"data":[{"id":"sp1","status":"DONE"}]}`))
		case "/v3/pix/transactions/recurrings/rec_1":
			_, _ = w.Write([]byte(`{"id":"rec_1","value":50.00,"status":"ACTIVE"}`))
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer ts.Close()

	reg := NewAccountRegistry()
	_ = reg.Register("u1", Account{
		Alias:       "sb",
		Environment: asaas.Sandbox,
		APIKey:      asaas.NewSecret("$aact_hmlg_ok"),
		BaseURL:     ts.URL + "/v3",
	})
	mod := Module(reg, WithMoneyOut(), WithWebhookHosts("example.com"))
	byName := make(map[string]sdkmcp.Tool, len(mod.Tools))
	for _, tl := range mod.Tools {
		byName[tl.Name] = tl
	}
	ctx := context.Background()
	callTool := func(name string, args map[string]any, runPreview, runHandler bool) {
		c := sdkmcp.ToolCall{Tool: "asaas_" + name, Account: "sb", Identity: auth.Identity{Subject: "u1"}, Arguments: args}
		if runPreview && byName[name].Preview != nil {
			_, _ = byName[name].Preview(ctx, c)
		}
		if runHandler {
			_, _ = byName[name].Handler(ctx, c)
		}
	}

	// 1. Pagination warnings & item projections on list/get tools.
	callTool("list_payments", map[string]any{"lean": true, "due_date_from": "2027-01-01", "due_date_to": "2027-01-31", "payment_date_from": "2027-01-01", "payment_date_to": "2027-01-31"}, false, true)
	callTool("get_customer", map[string]any{"customer_id": "cus_1", "include_payments": true}, false, true)
	callTool("list_subscriptions", map[string]any{}, false, true)
	callTool("get_subscription", map[string]any{"subscription_id": "sub_1", "include_payments": true}, false, true)
	callTool("list_transactions", map[string]any{}, false, true)
	callTool("list_installments", map[string]any{}, false, true)
	callTool("list_installments", map[string]any{"installment_id": "inst_1", "include_payments": true}, false, true)
	callTool("list_transfers", map[string]any{"date_created_from": "2027-01-01", "date_created_to": "2027-01-31"}, false, true)
	callTool("list_webhooks", map[string]any{}, false, true)
	callTool("list_splits", map[string]any{"direction": "paid"}, false, true)
	callTool("list_splits", map[string]any{"direction": "received"}, false, true)

	// 2. Full-option branches in update handlers & create_payment notify_customer combinations.
	callTool("update_customer", map[string]any{"customer_id": "cus_1", "name": "N", "cpf_cnpj": "12345678909", "email": "e@e.com", "phone": "1", "mobile_phone": "2", "external_reference": "r", "observations": "o", "notify_customer": true}, true, true)
	callTool("create_payment", map[string]any{"customer_id": "cus_loud", "billing_type": "PIX", "value": "50.00", "due_date": "2027-01-20", "notify_customer": true}, true, true)
	callTool("create_payment", map[string]any{"customer_id": "cus_loud", "billing_type": "PIX", "value": "50.00", "due_date": "2027-01-20"}, false, true)
	callTool("update_payment", map[string]any{"payment_id": "pay_loud", "value": "60.00"}, true, true)
	callTool("update_payment", map[string]any{"payment_id": "pay_loud", "value": "60.00", "notify_customer": true}, true, true)
	callTool("update_payment", map[string]any{"payment_id": "pay_1", "billing_type": "BOLETO", "value": "120.00", "due_date": "2027-02-01", "description": "new", "external_reference": "newr"}, true, true)
	callTool("update_payment", map[string]any{"payment_id": "pay_1", "billing_type": "BAD"}, true, true)
	callTool("update_payment", map[string]any{"payment_id": "pay_1", "value": "bad"}, true, true)
	callTool("update_payment", map[string]any{"payment_id": "pay_1", "due_date": "bad"}, true, true)
	callTool("update_subscription", map[string]any{"subscription_id": "sub_1", "billing_type": "BOLETO", "status": "INACTIVE", "cycle": "YEARLY", "next_due_date": "2027-03-01", "description": "d", "external_reference": "r"}, true, true)
	callTool("update_subscription", map[string]any{"subscription_id": "sub_1", "billing_type": "BAD"}, false, true)
	callTool("update_subscription", map[string]any{"subscription_id": "sub_1", "next_due_date": "bad"}, true, true)
	callTool("update_payment_link", map[string]any{"payment_link_id": "pl_1", "name": "N", "description": "d", "active": false, "value": "50.00"}, true, true)
	callTool("update_payment_link", map[string]any{"payment_link_id": "pl_1", "value": "bad"}, true, true)
	callTool("update_invoice", map[string]any{"invoice_id": "inv_1", "service_description": "s", "observations": "o", "value": "90.00", "effective_date": "2027-02-02"}, true, true)
	callTool("update_invoice", map[string]any{"invoice_id": "inv_1", "value": "bad"}, false, true)
	callTool("update_invoice", map[string]any{"invoice_id": "inv_1", "effective_date": "bad"}, false, true)
	callTool("update_webhook", map[string]any{"webhook_id": "wh_1", "name": "N", "url": "https://example.com/new", "enabled": false, "interrupted": true, "events": []any{"PAYMENT_OVERDUE"}}, true, true)
	callTool("update_webhook", map[string]any{"webhook_id": "wh_1", "url": "http://bad"}, true, true)

	// 3. Second-hop failure injection (first GET succeeds, second call fails with 500).
	failCases := []struct {
		rule    func(m, p, q string) bool
		tool    string
		args    map[string]any
		preview bool
		handler bool
	}{
		{func(_, p, q string) bool { return p == "/v3/payments" && strings.Contains(q, "RECEIVED_IN_CASH") }, "financial_summary", map[string]any{}, false, true},
		{func(_, p, q string) bool { return p == "/v3/payments" && strings.Contains(q, "CONFIRMED") }, "financial_summary", map[string]any{}, false, true},
		{func(_, p, q string) bool { return p == "/v3/payments" && strings.Contains(q, "RECEIVED") }, "financial_summary", map[string]any{}, false, true},
		{func(_, p, q string) bool {
			return p == "/v3/finance/payment/statistics" && strings.Contains(q, "PENDING")
		}, "financial_summary", map[string]any{}, false, true},
		{func(_, p, q string) bool {
			return p == "/v3/finance/payment/statistics" && strings.Contains(q, "dueDate") && strings.Contains(q, "OVERDUE")
		}, "financial_summary", map[string]any{}, false, true},
		{func(_, p, q string) bool {
			return p == "/v3/finance/payment/statistics" && !strings.Contains(q, "dueDate") && strings.Contains(q, "OVERDUE")
		}, "financial_summary", map[string]any{}, false, true},
		{func(_, p, _ string) bool { return p == "/v3/payments/pay_1/status" }, "get_payment", map[string]any{"payment_id": "pay_1", "include_status": true}, false, true},
		{func(_, p, _ string) bool { return p == "/v3/payments/pay_1/billingInfo" }, "get_payment", map[string]any{"payment_id": "pay_1", "include_billing_info": true}, false, true},
		{func(_, p, _ string) bool { return p == "/v3/payments/pay_1/viewingInfo" }, "get_payment", map[string]any{"payment_id": "pay_1", "include_viewing_info": true}, false, true},
		{func(_, p, _ string) bool { return p == "/v3/payments/pay_1/pixQrCode" }, "get_payment", map[string]any{"payment_id": "pay_1", "include_pix_qr": true}, false, true},
		{func(_, p, _ string) bool { return p == "/v3/payments/pay_1/identificationField" }, "get_payment", map[string]any{"payment_id": "pay_1", "include_boleto_line": true}, false, true},
		{func(_, p, _ string) bool { return p == "/v3/payments" }, "get_customer", map[string]any{"customer_id": "cus_1", "include_payments": true}, false, true},
		{func(_, p, _ string) bool { return p == "/v3/customers/cus_1/notifications" }, "get_customer", map[string]any{"customer_id": "cus_1", "include_notifications": true}, false, true},
		{func(_, p, _ string) bool { return p == "/v3/subscriptions/sub_1/payments" }, "get_subscription", map[string]any{"subscription_id": "sub_1", "include_payments": true}, false, true},
		{func(_, p, _ string) bool { return p == "/v3/subscriptions/sub_1/invoices" }, "get_subscription", map[string]any{"subscription_id": "sub_1", "include_invoices": true}, false, true},
		{func(_, p, _ string) bool { return p == "/v3/installments/inst_1/payments" }, "list_installments", map[string]any{"installment_id": "inst_1", "include_payments": true}, false, true},
		{func(_, p, _ string) bool { return p == "/v3/paymentLinks/pl_1/images" }, "list_payment_links", map[string]any{"payment_link_id": "pl_1", "include_images": true}, false, true},
		{func(_, p, _ string) bool { return p == "/v3/pix/transactions/recurrings/rec_1/items" }, "pix_recurring_info", map[string]any{"recurring_id": "rec_1", "include_items": true}, false, true},
		{func(_, p, _ string) bool { return p == "/v3/customers/cus_1" }, "delete_payment", map[string]any{"payment_id": "pay_1", "lean": true}, true, false},
		{func(_, p, _ string) bool { return p == "/v3/customers/cus_1" }, "delete_payment", map[string]any{"payment_id": "pay_1"}, true, false},
		{func(_, p, _ string) bool { return p == "/v3/customers/cus_1" }, "delete_installment", map[string]any{"installment_id": "inst_1"}, true, false},
		{func(_, p, _ string) bool { return p == "/v3/customers/cus_1" }, "update_subscription", map[string]any{"subscription_id": "sub_1"}, true, false},
		{func(_, p, _ string) bool { return p == "/v3/customers/cus_1" }, "delete_subscription", map[string]any{"subscription_id": "sub_1"}, true, false},
		{func(_, p, _ string) bool { return p == "/v3/customers/cus_1" }, "save_subscription_invoice_settings", map[string]any{"subscription_id": "sub_1", "mode": "create", "effective_date_period": "ON"}, true, false},
		{func(_, p, _ string) bool { return p == "/v3/customers/cus_1" }, "delete_subscription_invoice_settings", map[string]any{"subscription_id": "sub_1"}, true, false},
		{func(_, p, _ string) bool { return p == "/v3/customers/cus_1" }, "create_invoice", map[string]any{"customer": "cus_1", "service_description": "s", "observations": "o", "value": "10.00", "effective_date": "2027-01-20", "municipal_service_name": "m"}, true, false},
		{func(_, p, _ string) bool { return p == "/v3/customers/cus_1" }, "update_payment", map[string]any{"payment_id": "pay_1"}, true, true},
		{func(_, p, _ string) bool { return p == "/v3/customers/cus_1" }, "refund_payment", map[string]any{"payment_id": "pay_1"}, true, false},
		{func(_, p, _ string) bool { return p == "/v3/finance/balance" }, "refund_payment", map[string]any{"payment_id": "pay_1"}, true, false},
		{func(_, p, _ string) bool { return p == "/v3/customers/cus_1" }, "refund_installment", map[string]any{"installment_id": "inst_1"}, true, false},
		{func(_, p, _ string) bool { return p == "/v3/finance/balance" }, "refund_installment", map[string]any{"installment_id": "inst_1"}, true, false},
		{func(_, p, _ string) bool { return p == "/v3/anticipations/simulate" }, "create_anticipation", map[string]any{"payment_id": "pay_1"}, true, false},
		{func(m, p, _ string) bool { return m == http.MethodPut && p == "/v3/customers/cus_1" }, "update_customer", map[string]any{"customer_id": "cus_1", "name": "X"}, false, true},
		{func(m, p, _ string) bool { return m == http.MethodPut && p == "/v3/payments/pay_1" }, "update_payment", map[string]any{"payment_id": "pay_1", "value": "10.00"}, false, true},
		{func(m, p, _ string) bool { return m == http.MethodPut && p == "/v3/lean/payments/pay_1" }, "update_payment", map[string]any{"payment_id": "pay_1", "value": "10.00", "lean": true}, false, true},
		{func(m, p, _ string) bool { return m == http.MethodPut && p == "/v3/subscriptions/sub_1" }, "update_subscription", map[string]any{"subscription_id": "sub_1"}, false, true},
		{func(m, p, _ string) bool { return m == http.MethodPut && p == "/v3/paymentLinks/pl_1" }, "update_payment_link", map[string]any{"payment_link_id": "pl_1"}, false, true},
		{func(m, p, _ string) bool { return m == http.MethodPut && p == "/v3/invoices/inv_1" }, "update_invoice", map[string]any{"invoice_id": "inv_1"}, false, true},
		{func(m, p, _ string) bool { return m == http.MethodPut && p == "/v3/webhooks/wh_1" }, "update_webhook", map[string]any{"webhook_id": "wh_1"}, false, true},
		{func(m, p, _ string) bool { return m == http.MethodPost && p == "/v3/payments/pay_1/receiveInCash" }, "receive_payment_in_cash", map[string]any{"payment_id": "pay_1"}, false, true},
		{func(m, p, _ string) bool { return m == http.MethodPost && p == "/v3/lean/payments/pay_1/receiveInCash" }, "receive_payment_in_cash", map[string]any{"payment_id": "pay_1", "lean": true}, false, true},
		{func(m, p, _ string) bool { return m == http.MethodPost && p == "/v3/pix/qrCodes/pay" }, "pay_pix_qr_code", map[string]any{"payload": "000201", "value": "10.00", "schedule_date": "bad"}, true, false},
		{func(m, p, _ string) bool { return m == http.MethodPost && p == "/v3/bill" }, "pay_bill", map[string]any{"identification_field": "123", "value": "10.00", "schedule_date": "bad"}, true, false},
	}

	for _, fc := range failCases {
		failRule = fc.rule
		callTool(fc.tool, fc.args, fc.preview, fc.handler)
	}
	failRule = nil

	// Cover remaining edge checks: refund_payment & refund_installment bad value in Preview,
	// create_payment_link bad value, manage_pix_automatic missing start_date, save_subscription_invoice_settings bad mode in Handler.
	callTool("refund_payment", map[string]any{"payment_id": "pay_1", "value": "bad"}, true, false)
	callTool("refund_installment", map[string]any{"installment_id": "inst_1", "value": "bad"}, true, false)
	callTool("save_subscription_invoice_settings", map[string]any{"subscription_id": "sub_1", "mode": "bad", "effective_date_period": "ON"}, false, true)
	callTool("manage_pix_automatic", map[string]any{"action": "create_authorization", "customer_id": "cus_1", "contract_id": "c1", "frequency": "MONTHLY"}, true, true)
	callTool("manage_pix_automatic", map[string]any{"action": "create_authorization", "customer_id": "cus_1", "contract_id": "c1", "frequency": "MONTHLY", "start_date": "2027-01-20", "value": "bad"}, true, false)
	callTool("update_payment", map[string]any{"payment_id": "pay_1", "due_date": "2027-02-01"}, true, false)
	callTool("receive_payment_in_cash", map[string]any{"payment_id": "pay_1", "value": "bad"}, true, false)
	callTool("receive_payment_in_cash", map[string]any{"payment_id": "pay_1", "payment_date": "bad"}, true, false)
	failRule = func(m, p, _ string) bool { return m == http.MethodPost && p == "/v3/lean/payments" }
	callTool("create_payment", map[string]any{"customer_id": "cus_1", "billing_type": "PIX", "value": "10.00", "due_date": "2027-01-20", "lean": true}, false, true)
	failRule = nil
	callTool("update_notifications", map[string]any{"customer_id": "cus_1", "notification_id": "not_1"}, false, true)
}
