package asaastest_test

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/promovaweb/go-sdk/connectors/asaas"
	"github.com/promovaweb/go-sdk/connectors/asaas/asaastest"
)

// doRaw sends an authenticated HTTP request directly to the fake server and
// returns the HTTP status code and response body.
func doRaw(t *testing.T, method, url, body string) (int, string) {
	t.Helper()
	var r io.Reader
	if body != "" {
		r = strings.NewReader(body)
	}
	req, err := http.NewRequestWithContext(t.Context(), method, url, r)
	if err != nil {
		t.Fatalf("NewRequest: %v", err)
	}
	req.Header.Set("access_token", "test_key")
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("Do(%s %s): %v", method, url, err)
	}
	defer func() { _ = resp.Body.Close() }()
	raw, _ := io.ReadAll(resp.Body)
	return resp.StatusCode, string(raw)
}

// TestFakeServerBehavioralCoverage exercises all validation, filtering,
// pagination, method-not-allowed, partial-refund, and internal-transfer paths
// of [asaastest.Server].
func TestFakeServerBehavioralCoverage(t *testing.T) {
	t.Parallel()

	due, _ := asaas.ParseDate("2027-02-01")
	val, _ := asaas.NewMoney(5000, asaas.BRL)
	srv := asaastest.NewServer(t,
		asaastest.WithAPIKey("test_key"),
		asaastest.WithCustomers(
			asaas.Customer{ID: "cus_1", Name: "Alice", Email: "alice@example.com", CPFCNPJ: "11111111111", ExternalReference: "ref1"},
			asaas.Customer{ID: "cus_2", Name: "Bob", Email: "bob@example.com", CPFCNPJ: "22222222222", ExternalReference: "ref2", Deleted: true},
		),
		asaastest.WithPayments(
			asaas.Payment{ID: "pay_1", Customer: "cus_1", BillingType: asaas.BillingTypePix, Status: asaas.PaymentStatusPending, Value: val, DueDate: due, ExternalReference: "pref1"},
			asaas.Payment{ID: "pay_2", Customer: "cus_2", BillingType: asaas.BillingTypeBoleto, Status: asaas.PaymentStatusReceived, Value: val, DueDate: due, ExternalReference: "pref2", Deleted: true},
		),
		asaastest.WithSubscriptions(
			asaas.Subscription{ID: "sub_1", Customer: "cus_1", BillingType: asaas.BillingTypePix, Status: asaas.SubscriptionStatusActive, Value: val, NextDueDate: due, Cycle: asaas.SubscriptionCycleMonthly, ExternalReference: "sref1"},
			asaas.Subscription{ID: "sub_2", Customer: "cus_2", BillingType: asaas.BillingTypeBoleto, Status: asaas.SubscriptionStatusInactive, Value: val, NextDueDate: due, Cycle: asaas.SubscriptionCycleMonthly, ExternalReference: "sref2", Deleted: true},
		),
	)
	base := srv.URL()

	// GET with body -> 403; unknown route -> 404.
	if st, _ := doRaw(t, http.MethodGet, base+"/customers", `{"x":1}`); st != http.StatusForbidden {
		t.Errorf("GET with body status = %d, want 403", st)
	}
	if st, _ := doRaw(t, http.MethodGet, base+"/unknown-route", ""); st != http.StatusNotFound {
		t.Errorf("unknown route status = %d, want 404", st)
	}

	// Customers: 405, pagination validation, filters, invalid JSON / missing fields, subroute 405.
	if st, _ := doRaw(t, http.MethodDelete, base+"/customers", ""); st != http.StatusMethodNotAllowed {
		t.Errorf("DELETE /customers status = %d, want 405", st)
	}
	if st, _ := doRaw(t, http.MethodGet, base+"/customers?limit=999", ""); st != http.StatusBadRequest {
		t.Errorf("GET /customers?limit=999 status = %d, want 400", st)
	}
	if st, _ := doRaw(t, http.MethodGet, base+"/customers?offset=-1", ""); st != http.StatusBadRequest {
		t.Errorf("GET /customers?offset=-1 status = %d, want 400", st)
	}
	if st, body := doRaw(t, http.MethodGet, base+"/customers?offset=0&name=Alice&email=alice@example.com&cpfCnpj=11111111111&externalReference=ref1", ""); st != http.StatusOK || !strings.Contains(body, "cus_1") {
		t.Errorf("GET /customers filtered = (%d, %s)", st, body)
	}
	// Trigger every filter mismatch continue branch on cus_1.
	for _, q := range []string{"name=Other", "email=other@example.com", "cpfCnpj=999", "externalReference=other"} {
		if st, body := doRaw(t, http.MethodGet, base+"/customers?"+q, ""); st != http.StatusOK || strings.Contains(body, "cus_1") {
			t.Errorf("GET /customers?%s should exclude cus_1: %s", q, body)
		}
	}
	for _, bad := range []string{`{bad`, `{"cpfCnpj":"123"}`, `{"name":"OnlyName"}`} {
		if st, _ := doRaw(t, http.MethodPost, base+"/customers", bad); st != http.StatusBadRequest {
			t.Errorf("POST /customers %s status = %d, want 400", bad, st)
		}
	}
	if st, _ := doRaw(t, http.MethodGet, base+"/customers/cus_1/restore", ""); st != http.StatusMethodNotAllowed {
		t.Errorf("GET /customers/cus_1/restore status = %d, want 405", st)
	}
	if st, _ := doRaw(t, http.MethodPost, base+"/customers/cus_1/notifications", ""); st != http.StatusMethodNotAllowed {
		t.Errorf("POST /customers/cus_1/notifications status = %d, want 405", st)
	}
	if st, _ := doRaw(t, http.MethodPatch, base+"/customers/cus_1", ""); st != http.StatusMethodNotAllowed {
		t.Errorf("PATCH /customers/cus_1 status = %d, want 405", st)
	}
	if st, _ := doRaw(t, http.MethodPut, base+"/customers/cus_1", `{bad`); st != http.StatusBadRequest {
		t.Errorf("PUT /customers/cus_1 invalid json status = %d, want 400", st)
	}

	// Payments: 405, pagination validation, filters, invalid JSON/fields, subroutes 405, partial refund.
	if st, _ := doRaw(t, http.MethodDelete, base+"/payments", ""); st != http.StatusMethodNotAllowed {
		t.Errorf("DELETE /payments status = %d, want 405", st)
	}
	if st, _ := doRaw(t, http.MethodGet, base+"/payments?limit=0", ""); st != http.StatusBadRequest {
		t.Errorf("GET /payments?limit=0 status = %d, want 400", st)
	}
	if st, _ := doRaw(t, http.MethodGet, base+"/payments?offset=-1", ""); st != http.StatusBadRequest {
		t.Errorf("GET /payments?offset=-1 status = %d, want 400", st)
	}
	if st, body := doRaw(t, http.MethodGet, base+"/payments?limit=10&offset=0", ""); st != http.StatusOK || !strings.Contains(body, "pay_1") {
		t.Errorf("GET /payments?limit=10&offset=0 = (%d, %s)", st, body)
	}
	for _, q := range []string{"customer=cus_other", "billingType=BOLETO", "status=CONFIRMED", "externalReference=other"} {
		if st, body := doRaw(t, http.MethodGet, base+"/payments?"+q, ""); st != http.StatusOK || strings.Contains(body, "pay_1") {
			t.Errorf("GET /payments?%s should exclude pay_1: %s", q, body)
		}
	}
	for _, bad := range []string{
		`{bad`,
		`{"billingType":"PIX","value":10,"dueDate":"2027-02-01"}`,
		`{"customer":"cus_1","billingType":"PIX","value":0,"dueDate":"2027-02-01"}`,
		`{"customer":"cus_1","billingType":"PIX","value":10}`,
	} {
		if st, _ := doRaw(t, http.MethodPost, base+"/payments", bad); st != http.StatusBadRequest {
			t.Errorf("POST /payments %s status = %d, want 400", bad, st)
		}
	}
	if st, _ := doRaw(t, http.MethodGet, base+"/payments/pay_1/refund", ""); st != http.StatusMethodNotAllowed {
		t.Errorf("GET /payments/pay_1/refund status = %d, want 405", st)
	}
	if st, _ := doRaw(t, http.MethodGet, base+"/payments/pay_1/receiveInCash", ""); st != http.StatusMethodNotAllowed {
		t.Errorf("GET /payments/pay_1/receiveInCash status = %d, want 405", st)
	}
	if st, _ := doRaw(t, http.MethodPatch, base+"/payments/pay_1", ""); st != http.StatusMethodNotAllowed {
		t.Errorf("PATCH /payments/pay_1 status = %d, want 405", st)
	}
	if st, _ := doRaw(t, http.MethodPost, base+"/payments/pay_1/receiveInCash", `{bad`); st != http.StatusBadRequest {
		t.Errorf("POST /payments/pay_1/receiveInCash invalid json status = %d, want 400", st)
	}
	if st, _ := doRaw(t, http.MethodPost, base+"/payments/pay_1/refund", `{bad`); st != http.StatusBadRequest {
		t.Errorf("POST /payments/pay_1/refund invalid json status = %d, want 400", st)
	}
	if st, body := doRaw(t, http.MethodPost, base+"/payments/pay_1/refund", `{"value":10.00}`); st != http.StatusOK || !strings.Contains(body, `"REFUNDED"`) {
		t.Errorf("POST /payments/pay_1/refund partial = (%d, %s)", st, body)
	}

	// Subscriptions: 405, filters, invalid JSON/fields, externalRef, description update.
	if st, _ := doRaw(t, http.MethodDelete, base+"/subscriptions", ""); st != http.StatusMethodNotAllowed {
		t.Errorf("DELETE /subscriptions status = %d, want 405", st)
	}
	for _, q := range []string{"customer=cus_other", "status=INACTIVE"} {
		if st, body := doRaw(t, http.MethodGet, base+"/subscriptions?"+q, ""); st != http.StatusOK || strings.Contains(body, "sub_1") {
			t.Errorf("GET /subscriptions?%s should exclude sub_1: %s", q, body)
		}
	}
	for _, bad := range []string{
		`{bad`,
		`{"customer":"cus_1","billingType":"INVALID","value":10,"nextDueDate":"2027-02-01","cycle":"MONTHLY"}`,
		`{"customer":"cus_1","billingType":"PIX","value":10,"cycle":"MONTHLY"}`,
		`{"customer":"cus_1","billingType":"PIX","value":10,"nextDueDate":"2027-02-01"}`,
	} {
		if st, _ := doRaw(t, http.MethodPost, base+"/subscriptions", bad); st != http.StatusBadRequest {
			t.Errorf("POST /subscriptions %s status = %d, want 400", bad, st)
		}
	}
	if st, body := doRaw(t, http.MethodPost, base+"/subscriptions", `{"customer":"cus_1","billingType":"PIX","value":10,"nextDueDate":"2027-02-01","cycle":"MONTHLY","externalReference":"my-ref"}`); st != http.StatusOK || !strings.Contains(body, `"my-ref"`) {
		t.Errorf("POST /subscriptions with externalRef = (%d, %s)", st, body)
	}
	if st, _ := doRaw(t, http.MethodPut, base+"/subscriptions/sub_1", `{bad`); st != http.StatusBadRequest {
		t.Errorf("PUT /subscriptions/sub_1 invalid json status = %d, want 400", st)
	}
	if st, body := doRaw(t, http.MethodPut, base+"/subscriptions/sub_1", `{"description":"nova desc"}`); st != http.StatusOK || !strings.Contains(body, `"nova desc"`) {
		t.Errorf("PUT /subscriptions/sub_1 description = (%d, %s)", st, body)
	}
	if st, _ := doRaw(t, http.MethodPatch, base+"/subscriptions/sub_1", ""); st != http.StatusMethodNotAllowed {
		t.Errorf("PATCH /subscriptions/sub_1 status = %d, want 405", st)
	}

	// Transfers: invalid JSON, internal transfer (walletId), 405, offset query.
	if st, _ := doRaw(t, http.MethodDelete, base+"/transfers", ""); st != http.StatusMethodNotAllowed {
		t.Errorf("DELETE /transfers status = %d, want 405", st)
	}
	if st, _ := doRaw(t, http.MethodPost, base+"/transfers", `{bad`); st != http.StatusBadRequest {
		t.Errorf("POST /transfers invalid json status = %d, want 400", st)
	}
	if st, body := doRaw(t, http.MethodPost, base+"/transfers", `{"value":25.00,"walletId":"wal_123"}`); st != http.StatusOK || !strings.Contains(body, `"INTERNAL"`) {
		t.Errorf("POST /transfers internal = (%d, %s)", st, body)
	}
	if st, body := doRaw(t, http.MethodGet, base+"/transfers?offset=0", ""); st != http.StatusOK || !strings.Contains(body, `"data"`) {
		t.Errorf("GET /transfers?offset=0 = (%d, %s)", st, body)
	}
	if st, _ := doRaw(t, http.MethodPatch, base+"/transfers/trf_1", ""); st != http.StatusMethodNotAllowed {
		t.Errorf("PATCH /transfers/trf_1 status = %d, want 405", st)
	}
	if st, _ := doRaw(t, http.MethodGet, base+"/transfers/trf_1/cancel", ""); st != http.StatusMethodNotAllowed {
		t.Errorf("GET /transfers/trf_1/cancel status = %d, want 405", st)
	}

	// Silence unused bytes/json import check via request inspection.
	var parsed map[string]any
	if err := json.NewDecoder(bytes.NewReader([]byte(`{"ok":true}`))).Decode(&parsed); err != nil {
		t.Fatal(err)
	}
}
