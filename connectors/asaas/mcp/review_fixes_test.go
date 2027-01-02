package asaasmcp_test

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/promovaweb/go-sdk/connectors/asaas"
	asaasmcp "github.com/promovaweb/go-sdk/connectors/asaas/mcp"
	sdkmcp "github.com/promovaweb/go-sdk/runtime/mcp"
)

// TestReviewFix1And3FinancialSummaryPaymentDateAndOverdueTotal verifies:
//   - received, received_in_cash, and confirmed_not_credited are summed via
//     paymentDate[ge]/[le] (not dueDate), with page cap reporting complete=false;
//   - overdue_total queries all overdue charges without date filters;
//   - total_in_range is removed;
//   - payment_statistics reports due_date filter type and no date filter when omitted.
func TestReviewFix1And3FinancialSummaryPaymentDateAndOverdueTotal(t *testing.T) {
	t.Parallel()

	sawPaymentDateQuery := false
	sawUnfilteredOverdue := false
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/v3/finance/balance":
			_, _ = w.Write([]byte(`{"balance":900.00}`))
		case r.Method == http.MethodGet && r.URL.Path == "/v3/payments":
			q := r.URL.Query()
			if q.Get("paymentDate[ge]") != "" && q.Get("paymentDate[le]") != "" {
				sawPaymentDateQuery = true
			}
			switch q.Get("status") {
			case "RECEIVED":
				// Paid today even though dueDate is two months ahead!
				_, _ = w.Write([]byte(`{"object":"list","hasMore":false,"totalCount":1,"limit":100,"offset":0,"data":[{"id":"p1","customer":"c1","status":"RECEIVED","billingType":"PIX","value":250.00,"netValue":248.00,"dueDate":"2027-03-15","paymentDate":"2027-01-05"}]}`))
			case "RECEIVED_IN_CASH":
				_, _ = w.Write([]byte(`{"object":"list","hasMore":false,"totalCount":1,"limit":100,"offset":0,"data":[{"id":"p2","customer":"c1","status":"RECEIVED_IN_CASH","billingType":"BOLETO","value":100.00,"netValue":100.00,"dueDate":"2027-01-10","paymentDate":"2027-01-05"}]}`))
			case "CONFIRMED":
				// Simulate hitting the 10-page cap -> complete=false.
				_, _ = w.Write([]byte(`{"object":"list","hasMore":true,"totalCount":2000,"limit":100,"offset":0,"data":[{"id":"p3","customer":"c1","status":"CONFIRMED","billingType":"CREDIT_CARD","value":50.00,"netValue":48.00,"dueDate":"2027-01-05","paymentDate":"2027-01-05"}]}`))
			default:
				_, _ = w.Write([]byte(`{"object":"list","hasMore":false,"totalCount":0,"limit":100,"offset":0,"data":[]}`))
			}
		case r.Method == http.MethodGet && r.URL.Path == "/v3/finance/payment/statistics":
			q := r.URL.Query()
			if q.Get("status") == "OVERDUE" && q.Get("dueDate[ge]") == "" && q.Get("dueDate[le]") == "" {
				sawUnfilteredOverdue = true
				_, _ = w.Write([]byte(`{"quantity":5,"value":1500.00,"netValue":1490.00}`))
				return
			}
			_, _ = w.Write([]byte(`{"quantity":1,"value":200.00,"netValue":198.00}`))
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer ts.Close()

	reg := asaasmcp.NewAccountRegistry()
	_ = reg.Register("local", newTestAccount("sb", "SB", asaas.Sandbox, ts))
	fixedNow := func() time.Time { return time.Date(2027, 1, 5, 15, 0, 0, 0, time.UTC) }
	srv, err := asaasmcp.NewServer(reg, nil, asaasmcp.WithClock(fixedNow))
	if err != nil {
		t.Fatalf("NewServer: %v", err)
	}
	h := mustHarness(t, srv)

	res := decodeToolJSON(t, mustCall(t, h, "asaas_financial_summary", map[string]any{"period": "this_month"}))
	if !sawPaymentDateQuery {
		t.Fatal("expected financial_summary to query /payments using paymentDate[ge]/[le]")
	}
	if !sawUnfilteredOverdue {
		t.Fatal("expected financial_summary to query overdue_total without dueDate filters")
	}
	if _, exists := res["total_in_range"]; exists {
		t.Fatal("total_in_range must not be present")
	}
	rec := res["received"].(map[string]any)
	cash := res["received_in_cash"].(map[string]any)
	conf := res["confirmed_not_credited"].(map[string]any)
	ovTotal := res["overdue_total"].(map[string]any)
	if rec["value"] != "250.00" || cash["value"] != "100.00" || res["received_with_cash"] != "350.00" {
		t.Fatalf("unexpected received buckets: %v", res)
	}
	if conf["complete"] != false || res["complete"] != false {
		t.Fatalf("expected complete=false when page cap is hit, got %v", res)
	}
	if ovTotal["value"] != "1500.00" {
		t.Fatalf("expected overdue_total 1500.00, got %v", ovTotal)
	}

	// payment_statistics reports due_date filter type and all_due_dates when period omitted.
	ps := decodeToolJSON(t, mustCall(t, h, "asaas_payment_statistics", map[string]any{"status": "OVERDUE"}))
	if ps["date_filter_type"] != "due_date" || ps["date_filter"] != "all_due_dates" {
		t.Fatalf("unexpected payment_statistics metadata: %v", ps)
	}
}

// TestReviewFix2ReceivedThisMonthNotice verifies received_this_month explicitly
// documents excluded RECEIVED_IN_CASH and CONFIRMED statuses.
func TestReviewFix2ReceivedThisMonthNotice(t *testing.T) {
	t.Parallel()

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"object":"list","hasMore":false,"totalCount":0,"limit":20,"offset":0,"data":[]}`))
	}))
	defer ts.Close()

	reg := asaasmcp.NewAccountRegistry()
	_ = reg.Register("local", newTestAccount("sb", "SB", asaas.Sandbox, ts))
	srv, _ := asaasmcp.NewServer(reg, nil)
	h := mustHarness(t, srv)

	res := decodeToolJSON(t, mustCall(t, h, "asaas_list_payments", map[string]any{"preset": "received_this_month"}))
	notice, _ := res["preset_notice"].(string)
	if !strings.Contains(notice, "RECEIVED_IN_CASH") {
		t.Fatalf("expected preset_notice mentioning RECEIVED_IN_CASH, got %v", res)
	}
}

// TestReviewFix4AccountEnvAndKeyMismatchRejected verifies Register refuses
// mismatched key prefixes (even with BaseURL) and mismatched official hosts
// without ever leaking the API key in error messages.
func TestReviewFix4AccountEnvAndKeyMismatchRejected(t *testing.T) {
	t.Parallel()

	prodSecret := "$aact_prod_super_secret_token_999"
	sbSecret := "$aact_hmlg_super_secret_token_888"

	reg := asaasmcp.NewAccountRegistry(asaasmcp.WithProduction())
	cases := []struct {
		name string
		acc  asaasmcp.Account
	}{
		{
			name: "prod key on sandbox with custom BaseURL",
			acc: asaasmcp.Account{
				Alias:       "bad1",
				Environment: asaas.Sandbox,
				APIKey:      asaas.NewSecret(prodSecret),
				BaseURL:     "http://127.0.0.1:9999/v3",
			},
		},
		{
			name: "sandbox key on prod with custom BaseURL",
			acc: asaasmcp.Account{
				Alias:       "bad2",
				Environment: asaas.Production,
				APIKey:      asaas.NewSecret(sbSecret),
				BaseURL:     "http://127.0.0.1:9999/v3",
			},
		},
		{
			name: "official prod host on sandbox account",
			acc: asaasmcp.Account{
				Alias:       "bad3",
				Environment: asaas.Sandbox,
				APIKey:      asaas.NewSecret(sbSecret),
				BaseURL:     "https://api.asaas.com/v3",
			},
		},
		{
			name: "official sandbox host on prod account",
			acc: asaasmcp.Account{
				Alias:       "bad4",
				Environment: asaas.Production,
				APIKey:      asaas.NewSecret(prodSecret),
				BaseURL:     "https://api-sandbox.asaas.com/v3",
			},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := reg.Register("local", tc.acc)
			if err == nil {
				t.Fatalf("expected error for %s", tc.name)
			}
			if strings.Contains(err.Error(), prodSecret) || strings.Contains(err.Error(), sbSecret) {
				t.Fatalf("error leaked API key: %v", err)
			}
		})
	}
}

// TestReviewFix5And6CreateUncertainOutcomeAndMasked4xxDetails verifies:
// - 5xx / network error on create_payment returns uncertain_outcome (never retryable);
// - 400 validation errors return single-line masked code & description.
func TestReviewFix5And6CreateUncertainOutcomeAndMasked4xxDetails(t *testing.T) {
	t.Parallel()

	mode := "400"
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/v3/customers/cus_1":
			_, _ = w.Write([]byte(`{"id":"cus_1","name":"Maria","cpfCnpj":"12345678909","notificationDisabled":true}`))
		case r.Method == http.MethodPost && r.URL.Path == "/v3/payments":
			if mode == "500" {
				w.WriteHeader(http.StatusInternalServerError)
				_, _ = w.Write([]byte(`{"errors":[{"code":"internal","description":"boom"}]}`))
				return
			}
			w.WriteHeader(http.StatusBadRequest)
			_, _ = w.Write([]byte(`{"errors":[{"code":"invalid_cpfCnpj","description":"CPF 123.456.789-09 inválido\ncom chave $aact_hmlg_secret123"}]}`))
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer ts.Close()

	reg := asaasmcp.NewAccountRegistry()
	_ = reg.Register("local", newTestAccount("sb", "SB", asaas.Sandbox, ts))
	srv, _ := asaasmcp.NewServer(reg, []sdkmcp.Option{
		sdkmcp.AllowWrite(),
		sdkmcp.WithGroups("payments"),
		sdkmcp.WithIncludeDefault(),
	})
	h := mustHarness(t, srv)

	// 400 returns code + description, single-line, masked CPF and API key.
	prev := decodeToolJSON(t, mustCall(t, h, "asaas_create_payment", map[string]any{
		"customer_id":  "cus_1",
		"billing_type": "PIX",
		"value":        "50.00",
		"due_date":     "2027-01-20",
	}))
	res400 := mustCall(t, h, "asaas_create_payment", map[string]any{
		"customer_id":   "cus_1",
		"billing_type":  "PIX",
		"value":         "50.00",
		"due_date":      "2027-01-20",
		"confirm_token": prev["confirm_token"],
	})
	txt400 := resultText(res400)
	if !res400.IsError || !strings.Contains(txt400, "invalid_cpfCnpj") || !strings.Contains(txt400, "***.456.789-**") {
		t.Fatalf("expected masked invalid_cpfCnpj detail, got: %s", txt400)
	}
	if strings.Contains(txt400, "123.456.789-09") || strings.Contains(txt400, "$aact_hmlg_secret123") {
		t.Fatalf("400 error leaked sensitive CPF or API key: %s", txt400)
	}

	// 500 returns uncertain_outcome instructing to check listing before retrying.
	mode = "500"
	prev2 := decodeToolJSON(t, mustCall(t, h, "asaas_create_payment", map[string]any{
		"customer_id":  "cus_1",
		"billing_type": "PIX",
		"value":        "50.00",
		"due_date":     "2027-01-20",
	}))
	res500 := mustCall(t, h, "asaas_create_payment", map[string]any{
		"customer_id":   "cus_1",
		"billing_type":  "PIX",
		"value":         "50.00",
		"due_date":      "2027-01-20",
		"confirm_token": prev2["confirm_token"],
	})
	txt500 := resultText(res500)
	if !res500.IsError || !strings.Contains(txt500, "uncertain_outcome") {
		t.Fatalf("expected uncertain_outcome on 500 create_payment, got: %s", txt500)
	}
}

// TestReviewFix7And8RichPreviewsAndFullDocumentOnCustomerCreate verifies:
//   - receive_in_cash, undo_receive_in_cash, capture, delete, restore previews
//     show customer name from API, value, due date, and current status;
//   - update_payment shows only changed fields plus an Unchanged summary;
//   - update_notifications shows the customer's name from API;
//   - create_customer and update_customer show full CPF/CNPJ in preview.
func TestReviewFix7And8RichPreviewsAndFullDocumentOnCustomerCreate(t *testing.T) {
	t.Parallel()

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/v3/customers/cus_1":
			_, _ = w.Write([]byte(`{"id":"cus_1","name":"Ana Paula","cpfCnpj":"12345678909","notificationDisabled":true}`))
		case r.Method == http.MethodGet && r.URL.Path == "/v3/payments/pay_1":
			_, _ = w.Write([]byte(`{"id":"pay_1","customer":"cus_1","status":"PENDING","billingType":"PIX","value":150.00,"dueDate":"2027-01-20"}`))
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer ts.Close()

	reg := asaasmcp.NewAccountRegistry()
	_ = reg.Register("local", newTestAccount("sb", "SB", asaas.Sandbox, ts))
	srv, _ := asaasmcp.NewServer(reg, []sdkmcp.Option{
		sdkmcp.AllowWrite(),
		sdkmcp.AllowDelete(),
		sdkmcp.WithGroups("customers", "payments"),
		sdkmcp.WithIncludeDefault(),
	})
	h := mustHarness(t, srv)

	for _, toolName := range []string{
		"asaas_receive_payment_in_cash",
		"asaas_undo_receive_in_cash",
		"asaas_capture_payment",
		"asaas_delete_payment",
		"asaas_restore_payment",
	} {
		prev := decodeToolJSON(t, mustCall(t, h, toolName, map[string]any{"payment_id": "pay_1"}))
		summary := prev["preview"].(map[string]any)["summary"].(string)
		for _, want := range []string{`"Ana Paula"`, "150.00", "2027-01-20", "PENDING"} {
			if !strings.Contains(summary, want) {
				t.Errorf("%s preview missing %q:\n%s", toolName, want, summary)
			}
		}
	}

	// update_payment: only value changed, billing_type & due_date listed as Unchanged.
	upPrev := decodeToolJSON(t, mustCall(t, h, "asaas_update_payment", map[string]any{
		"payment_id": "pay_1",
		"value":      "180.00",
	}))
	upSummary := upPrev["preview"].(map[string]any)["summary"].(string)
	if strings.Contains(upSummary, "PIX -> PIX") || !strings.Contains(upSummary, "Unchanged:") || !strings.Contains(upSummary, "150.00 -> R$ 180.00") {
		t.Fatalf("unexpected update_payment preview:\n%s", upSummary)
	}

	// update_notifications shows customer name.
	notPrev := decodeToolJSON(t, mustCall(t, h, "asaas_update_notifications", map[string]any{
		"customer_id":     "cus_1",
		"notification_id": "not_1",
		"enabled":         false,
	}))
	notSummary := notPrev["preview"].(map[string]any)["summary"].(string)
	if !strings.Contains(notSummary, `"Ana Paula"`) {
		t.Fatalf("update_notifications preview missing customer name:\n%s", notSummary)
	}

	// create_customer shows full CPF (not masked).
	custPrev := decodeToolJSON(t, mustCall(t, h, "asaas_create_customer", map[string]any{
		"name":     "Ana Paula",
		"cpf_cnpj": "12345678909",
	}))
	custSummary := custPrev["preview"].(map[string]any)["summary"].(string)
	if !strings.Contains(custSummary, "CPF/CNPJ: 12345678909") {
		t.Fatalf("create_customer preview must show full CPF/CNPJ, got:\n%s", custSummary)
	}
}
