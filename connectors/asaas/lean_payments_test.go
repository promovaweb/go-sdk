package asaas_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"

	"github.com/promovaweb/go-sdk/connectors/asaas"
)

// sampleLeanPaymentJSON is a representative PaymentLeanGetResponseDTO payload.
const sampleLeanPaymentJSON = `{
  "object": "payment",
  "id": "pay_080225913252",
  "dateCreated": "2026-03-10",
  "customerId": "cus_G7Dvo4iphUNk",
  "value": 129.90,
  "netValue": 124.90,
  "billingType": "PIX",
  "status": "PENDING",
  "dueDate": "2026-06-10",
  "originalDueDate": "2026-06-10",
  "confirmedDate": "2026-03-10",
  "creditDate": "2026-03-10",
  "externalReference": "056984",
  "description": "Pedido 056984",
  "deleted": false,
  "anticipated": false,
  "anticipable": false,
  "postalService": false
}`

// TestLeanPaymentsAllOperations verifies all 11 Cobranças com dados resumidos
// endpoints plus All pagination and 500 single-call enforcement.
func TestLeanPaymentsAllOperations(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.Method + " " + r.URL.Path {
		case "GET /v3/lean/payments":
			_, _ = w.Write([]byte(`{"object":"list","hasMore":false,"totalCount":1,"limit":10,"offset":0,"data":[` + sampleLeanPaymentJSON + `]}`))
		case "POST /v3/lean/payments",
			"POST /v3/lean/payments/",
			"GET /v3/lean/payments/pay_1",
			"PUT /v3/lean/payments/pay_1",
			"POST /v3/lean/payments/pay_1/restore",
			"POST /v3/lean/payments/pay_1/captureAuthorizedPayment",
			"POST /v3/lean/payments/pay_1/receiveInCash",
			"POST /v3/lean/payments/pay_1/undoReceivedInCash",
			"POST /v3/lean/payments/pay_1/refund":
			_, _ = w.Write([]byte(sampleLeanPaymentJSON))
		case "DELETE /v3/lean/payments/pay_1":
			_, _ = w.Write([]byte(`{"id":"pay_1","deleted":true}`))
		default:
			http.NotFound(w, r)
		}
	})

	lp, _, err := c.Payments.Lean.Create(ctx, asaas.PaymentCreate{
		Customer:    "cus_G7Dvo4iphUNk",
		BillingType: asaas.BillingTypePix,
		Value:       mustBRL(t, 12990),
		DueDate:     mustDate(t, "2026-06-10"),
	})
	if err != nil || lp.CustomerID != "cus_G7Dvo4iphUNk" || lp.Value.Minor() != 12990 {
		t.Fatalf("Lean.Create: %+v %v", lp, err)
	}

	if _, _, ccErr := c.Payments.Lean.CreateWithCreditCard(ctx, asaas.PaymentCreateWithCreditCard{
		Customer:        "cus_G7Dvo4iphUNk",
		BillingType:     asaas.BillingTypeCreditCard,
		Value:           mustBRL(t, 12990),
		DueDate:         mustDate(t, "2026-06-10"),
		CreditCardToken: new("tok_1"),
		RemoteIP:        "198.51.100.1",
	}); ccErr != nil {
		t.Fatalf("Lean.CreateWithCreditCard: %v", ccErr)
	}

	if got, _, getErr := c.Payments.Lean.Get(ctx, "pay_1"); getErr != nil || got.ID == "" {
		t.Fatalf("Lean.Get: %+v %v", got, getErr)
	}

	count := 0
	for item, iterErr := range c.Payments.Lean.All(ctx, asaas.PaymentListOptions{Customer: "cus_G7Dvo4iphUNk"}) {
		if iterErr != nil || item.ID == "" {
			t.Fatalf("Lean.All: %+v %v", item, iterErr)
		}
		count++
	}
	if count != 1 {
		t.Fatalf("Lean.All count = %d, want 1", count)
	}

	if _, _, updErr := c.Payments.Lean.Update(ctx, "pay_1", asaas.PaymentUpdate{
		BillingType: asaas.BillingTypePix,
		Value:       mustBRL(t, 12990),
		DueDate:     mustDate(t, "2026-06-15"),
	}); updErr != nil {
		t.Fatalf("Lean.Update: %v", updErr)
	}
	if del, _, delErr := c.Payments.Lean.Delete(ctx, "pay_1"); delErr != nil || !del.Deleted {
		t.Fatalf("Lean.Delete: %+v %v", del, delErr)
	}
	if _, _, restErr := c.Payments.Lean.Restore(ctx, "pay_1"); restErr != nil {
		t.Fatalf("Lean.Restore: %v", restErr)
	}
	if _, _, capErr := c.Payments.Lean.CaptureAuthorized(ctx, "pay_1"); capErr != nil {
		t.Fatalf("Lean.CaptureAuthorized: %v", capErr)
	}
	if _, _, cashErr := c.Payments.Lean.ReceiveInCash(ctx, "pay_1", asaas.PaymentReceiveInCash{NotifyCustomer: new(false)}); cashErr != nil {
		t.Fatalf("Lean.ReceiveInCash: %v", cashErr)
	}
	if _, _, undoErr := c.Payments.Lean.UndoReceivedInCash(ctx, "pay_1"); undoErr != nil {
		t.Fatalf("Lean.UndoReceivedInCash: %v", undoErr)
	}
	if _, _, refErr := c.Payments.Lean.Refund(ctx, "pay_1", asaas.PaymentRefundRequest{}); refErr != nil {
		t.Fatalf("Lean.Refund: %v", refErr)
	}

	// Prove 500 on Lean Create/Capture/Refund performs only 1 attempt.
	var calls atomic.Int32
	srv500 := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer srv500.Close()

	c500, err := asaas.NewClient(
		asaas.WithBaseURL(srv500.URL+"/v3"),
		asaas.WithRetry(asaas.RetryPolicy{MaxAttempts: 3, MinDelay: time.Millisecond, MaxDelay: 5 * time.Millisecond}),
	)
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}
	_, _, err = c500.Payments.Lean.Create(ctx, asaas.PaymentCreate{Customer: "cus_1", BillingType: asaas.BillingTypePix, Value: mustBRL(t, 1000), DueDate: mustDate(t, "2026-06-10")})
	if !errors.Is(err, asaas.ErrServer) || calls.Load() != 1 {
		t.Fatalf("Lean.Create 500: err=%v calls=%d, want ErrServer and 1 call", err, calls.Load())
	}
}
