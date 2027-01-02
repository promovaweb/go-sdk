package stripebilling

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/promovaweb/go-sdk/connectors/stripe"
	"github.com/promovaweb/go-sdk/core/tenant"
	"github.com/promovaweb/go-sdk/modules/billing"
)

func newTestGateway(t *testing.T, handler http.HandlerFunc, opts ...Option) *Gateway {
	t.Helper()
	srv := httptest.NewServer(handler)
	t.Cleanup(srv.Close)

	client, err := stripe.New(stripe.Config{
		APIKey:  "sk_test_1234567890",
		BaseURL: srv.URL,
	})
	if err != nil {
		t.Fatalf("stripe.New: %v", err)
	}

	gw, err := New(client, opts...)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	return gw
}

func signStripePayload(ts int64, payload []byte, secret string) string {
	sig := stripe.ComputeSignature(ts, payload, secret)
	return fmt.Sprintf("t=%d,v1=%s", ts, sig)
}

func TestNewAndName(t *testing.T) {
	if _, err := New(nil); err != ErrNilClient {
		t.Fatalf("expected ErrNilClient, got %v", err)
	}
	gw := newTestGateway(t, func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	})
	if got := gw.Name(); got != "stripe" {
		t.Fatalf("Name() = %q, want %q", got, "stripe")
	}
}

func TestGatewayEnsureCustomer(t *testing.T) {
	var created, updated, listed atomic.Int32
	gw := newTestGateway(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/v1/customers":
			listed.Add(1)
			email := r.URL.Query().Get("email")
			if email == "found@acme.test" {
				_ = json.NewEncoder(w).Encode(map[string]any{
					"object": "list",
					"data":   []map[string]any{{"id": "cus_found_1", "email": email}},
				})
				return
			}
			_ = json.NewEncoder(w).Encode(map[string]any{"object": "list", "data": []any{}})
		case r.Method == http.MethodPost && r.URL.Path == "/v1/customers":
			created.Add(1)
			_ = json.NewEncoder(w).Encode(map[string]any{"id": "cus_new_1"})
		case r.Method == http.MethodPost && strings.HasPrefix(r.URL.Path, "/v1/customers/"):
			updated.Add(1)
			id := strings.TrimPrefix(r.URL.Path, "/v1/customers/")
			_ = json.NewEncoder(w).Encode(map[string]any{"id": id})
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	})

	ctx := context.Background()

	// 1. Existing ID in GatewayCustomerIDs -> update directly
	id, err := gw.EnsureCustomer(ctx, billing.BillingProfile{
		Name:               "Acme Existing",
		Email:              "existing@acme.test",
		GatewayCustomerIDs: map[string]string{"stripe": "cus_existing_1"},
	})
	if err != nil || id != "cus_existing_1" {
		t.Fatalf("existing customer: id=%q err=%v", id, err)
	}

	// 2. Lookup by email -> found and updated
	id, err = gw.EnsureCustomer(ctx, billing.BillingProfile{
		Name:  "Acme Found",
		Email: "found@acme.test",
	})
	if err != nil || id != "cus_found_1" {
		t.Fatalf("found customer: id=%q err=%v", id, err)
	}

	// 3. Not found -> created
	id, err = gw.EnsureCustomer(ctx, billing.BillingProfile{
		Name:    "Acme New",
		Email:   "new@acme.test",
		Subject: billing.Subject{Kind: billing.SubjectAccount, ID: "acc_1"},
	})
	if err != nil || id != "cus_new_1" {
		t.Fatalf("new customer: id=%q err=%v", id, err)
	}

	if created.Load() != 1 || updated.Load() != 2 || listed.Load() != 2 {
		t.Fatalf("unexpected counts: created=%d updated=%d listed=%d", created.Load(), updated.Load(), listed.Load())
	}
}

func TestGatewayCheckoutPortalSubscriptionAndRefund(t *testing.T) {
	fixedNow := time.Date(2027, 1, 2, 12, 0, 0, 0, time.UTC)

	var (
		mu             sync.Mutex
		lastCheckout   string
		lastPortalRet  string
		lastCancelMode string
		lastRefundAmt  string
	)

	gw := newTestGateway(t, func(w http.ResponseWriter, r *http.Request) {
		_ = r.ParseForm()
		w.Header().Set("Content-Type", "application/json")

		switch {
		case r.Method == http.MethodPost && r.URL.Path == "/v1/products":
			_ = json.NewEncoder(w).Encode(map[string]any{"id": "prod_1"})
		case r.Method == http.MethodPost && r.URL.Path == "/v1/prices":
			_ = json.NewEncoder(w).Encode(map[string]any{"id": "price_1"})
		case r.Method == http.MethodPost && r.URL.Path == "/v1/checkout/sessions":
			mu.Lock()
			lastCheckout = r.Form.Get("mode")
			mu.Unlock()
			_ = json.NewEncoder(w).Encode(map[string]any{
				"id":  "cs_test_1",
				"url": "https://checkout.stripe.test/c/pay/cs_test_1",
			})
		case r.Method == http.MethodPost && r.URL.Path == "/v1/billing_portal/sessions":
			mu.Lock()
			lastPortalRet = r.Form.Get("return_url")
			mu.Unlock()
			_ = json.NewEncoder(w).Encode(map[string]any{
				"id":  "bps_test_1",
				"url": "https://billing.stripe.test/p/session/bps_test_1",
			})
		case r.Method == http.MethodPost && r.URL.Path == "/v1/subscriptions":
			_ = json.NewEncoder(w).Encode(map[string]any{"id": "sub_test_1", "status": "active"})
		case r.Method == http.MethodPost && r.URL.Path == "/v1/subscriptions/sub_test_1":
			mu.Lock()
			if r.Form.Get("cancel_at_period_end") == "true" {
				lastCancelMode = "period_end"
			}
			mu.Unlock()
			_ = json.NewEncoder(w).Encode(map[string]any{"id": "sub_test_1", "cancel_at_period_end": true})
		case r.Method == http.MethodDelete && r.URL.Path == "/v1/subscriptions/sub_test_1":
			mu.Lock()
			lastCancelMode = "immediate"
			mu.Unlock()
			_ = json.NewEncoder(w).Encode(map[string]any{"id": "sub_test_1", "status": "canceled"})
		case r.Method == http.MethodPost && r.URL.Path == "/v1/refunds":
			mu.Lock()
			lastRefundAmt = r.Form.Get("amount")
			mu.Unlock()
			_ = json.NewEncoder(w).Encode(map[string]any{"id": "re_test_1", "status": "succeeded"})
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	},
		WithSuccessURL("https://app.acme.test/success"),
		WithCancelURL("https://app.acme.test/cancel"),
		WithReturnURL("https://app.acme.test/billing"),
		WithGatewayClock(func() time.Time { return fixedNow }),
	)

	ctx := context.Background()

	// CreateCheckout payment mode
	chk, err := gw.CreateCheckout(ctx, billing.CheckoutRequest{
		CustomerID:  "cus_1",
		AmountCents: 9900,
		Currency:    "BRL",
		Description: "Plano Pro",
		InvoiceID:   "inv_1",
	})
	if err != nil {
		t.Fatalf("CreateCheckout payment: %v", err)
	}
	if chk.ExternalID != "cs_test_1" || chk.PaymentURL == "" {
		t.Fatalf("unexpected checkout result: %+v", chk)
	}
	if lastCheckout != "payment" {
		t.Fatalf("checkout mode = %q, want payment", lastCheckout)
	}

	// CreateCheckout subscription mode
	if _, err := gw.CreateCheckout(ctx, billing.CheckoutRequest{
		CustomerID:  "cus_1",
		AmountCents: 4900,
		Currency:    "BRL",
		Metadata:    map[string]string{"mode": "subscription"},
	}); err != nil {
		t.Fatalf("CreateCheckout subscription: %v", err)
	}
	if lastCheckout != "subscription" {
		t.Fatalf("checkout mode = %q, want subscription", lastCheckout)
	}

	// CreatePortalURL (uses default returnURL when empty)
	portalURL, err := gw.CreatePortalURL(ctx, "cus_1", "")
	if err != nil || portalURL == "" {
		t.Fatalf("CreatePortalURL: url=%q err=%v", portalURL, err)
	}
	if lastPortalRet != "https://app.acme.test/billing" {
		t.Fatalf("portal return_url = %q", lastPortalRet)
	}

	// CreateSubscription
	trialEnd := fixedNow.Add(7 * 24 * time.Hour)
	subRes, err := gw.CreateSubscription(ctx, billing.GatewaySubRequest{
		CustomerID:  "cus_1",
		PlanCode:    "pro-mensal",
		AmountCents: 9900,
		Currency:    "BRL",
		Interval:    billing.IntervalMonth,
		Quantity:    2,
		TrialEnd:    &trialEnd,
		CouponCode:  "WELCOME20",
	})
	if err != nil || subRes.ExternalID != "sub_test_1" {
		t.Fatalf("CreateSubscription: res=%+v err=%v", subRes, err)
	}

	// UpdateSubscription
	if err := gw.UpdateSubscription(ctx, "sub_test_1", billing.GatewaySubUpdate{
		PlanCode:    "enterprise",
		AmountCents: 29900,
		Quantity:    5,
	}); err != nil {
		t.Fatalf("UpdateSubscription: %v", err)
	}

	// CancelSubscription at period end & immediate
	if err := gw.CancelSubscription(ctx, "sub_test_1", true); err != nil {
		t.Fatalf("CancelSubscription(atPeriodEnd=true): %v", err)
	}
	if lastCancelMode != "period_end" {
		t.Fatalf("cancel mode = %q, want period_end", lastCancelMode)
	}
	if err := gw.CancelSubscription(ctx, "sub_test_1", false); err != nil {
		t.Fatalf("CancelSubscription(atPeriodEnd=false): %v", err)
	}
	if lastCancelMode != "immediate" {
		t.Fatalf("cancel mode = %q, want immediate", lastCancelMode)
	}

	// RefundPayment
	refID, err := gw.RefundPayment(ctx, "pi_test_1", 2500, "requested_by_customer")
	if err != nil || refID != "re_test_1" {
		t.Fatalf("RefundPayment: id=%q err=%v", refID, err)
	}
	if lastRefundAmt != "2500" {
		t.Fatalf("refund amount = %q, want 2500", lastRefundAmt)
	}
}

func TestWebhookHandlerSecurityAndLifecycle(t *testing.T) {
	const (
		webhookSecret = "whsec_test_secret_123"
		tenantID      = "acme"
	)
	fixedNow := time.Date(2027, 1, 2, 15, 0, 0, 0, time.UTC)

	store := billing.NewMemoryStore()
	svc := billing.NewService(store)
	svc.RegisterGateway(billing.NewManualGateway("manual"))

	ctx, err := tenant.WithTenant(context.Background(), tenantID)
	if err != nil {
		t.Fatalf("tenant.WithTenant: %v", err)
	}

	plan, err := svc.UpsertPlan(ctx, billing.Plan{
		Code:            "pro",
		Name:            "Pro",
		PriceCents:      10000,
		BillingInterval: billing.IntervalMonth,
		Active:          true,
	})
	if err != nil {
		t.Fatalf("UpsertPlan: %v", err)
	}

	sub, err := svc.Subscribe(ctx, billing.SubscribeRequest{
		Subject: billing.Subject{Kind: billing.SubjectAccount, ID: "acc_1"},
		PlanID:  plan.ID,
		Gateway: "manual",
	})
	if err != nil {
		t.Fatalf("Subscribe: %v", err)
	}

	inv, err := svc.GenerateInvoice(ctx, sub.ID)
	if err != nil {
		t.Fatalf("GenerateInvoice: %v", err)
	}

	handler := WebhookHandler(
		svc,
		WithWebhookSecret(webhookSecret),
		WithTolerance(5*time.Minute),
		WithClock(func() time.Time { return fixedNow }),
		WithTenantResolver(func(r *http.Request) (string, error) {
			return r.Header.Get("X-Tenant-ID"), nil
		}),
	)

	sendEvent := func(tHeader, sigHeader string, body []byte) *httptest.ResponseRecorder {
		req := httptest.NewRequest(http.MethodPost, "/webhooks/stripe", bytes.NewReader(body))
		if tHeader != "" {
			req.Header.Set("X-Tenant-ID", tHeader)
		}
		if sigHeader != "" {
			req.Header.Set(StripeSignatureHeader, sigHeader)
		}
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		return rec
	}

	paidPayload := []byte(fmt.Sprintf(`{"id":"evt_1","type":"invoice.paid","data":{"object":{"id":"in_stripe_1","metadata":{"invoice_id":%q}}}}`, inv.ID))

	// 1. Fail-closed without tenant -> 403
	rec := sendEvent("", signStripePayload(fixedNow.Unix(), paidPayload, webhookSecret), paidPayload)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("missing tenant status = %d, want 403", rec.Code)
	}

	// 2. Invalid signature -> 401
	rec = sendEvent(tenantID, "t=123,v1=deadbeef", paidPayload)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("invalid signature status = %d, want 401", rec.Code)
	}

	// 3. Expired timestamp -> 401
	expiredTS := fixedNow.Add(-10 * time.Minute).Unix()
	rec = sendEvent(tenantID, signStripePayload(expiredTS, paidPayload, webhookSecret), paidPayload)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("expired signature status = %d, want 401", rec.Code)
	}

	// 4. Valid invoice.paid + idempotent replay under concurrency (-race)
	validSig := signStripePayload(fixedNow.Unix(), paidPayload, webhookSecret)
	var wg sync.WaitGroup
	for range 8 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			r := sendEvent(tenantID, validSig, paidPayload)
			if r.Code != http.StatusOK {
				t.Errorf("concurrent invoice.paid status = %d, want 200", r.Code)
			}
		}()
	}
	wg.Wait()

	gotInv, err := store.GetInvoice(ctx, tenantID, inv.ID)
	if err != nil {
		t.Fatalf("GetInvoice: %v", err)
	}
	if gotInv.Status != billing.InvoicePaid {
		t.Fatalf("invoice status = %s, want %s", gotInv.Status, billing.InvoicePaid)
	}

	// 5. charge.refunded -> partial refund
	refundPayload := []byte(fmt.Sprintf(`{"id":"evt_2","type":"charge.refunded","data":{"object":{"id":"ch_1","payment_intent":"pi_1","amount":10000,"amount_refunded":4000,"metadata":{"invoice_id":%q}}}}`, inv.ID))
	rec = sendEvent(tenantID, signStripePayload(fixedNow.Unix(), refundPayload, webhookSecret), refundPayload)
	if rec.Code != http.StatusOK {
		t.Fatalf("charge.refunded status = %d, want 200", rec.Code)
	}

	// 6. checkout.session.completed on a second invoice
	inv2, err := svc.GenerateInvoice(ctx, sub.ID)
	if err != nil {
		t.Fatalf("GenerateInvoice 2: %v", err)
	}
	chkPayload := []byte(fmt.Sprintf(`{"id":"evt_3","type":"checkout.session.completed","data":{"object":{"id":"cs_1","payment_intent":"pi_2","metadata":{"invoice_id":%q}}}}`, inv2.ID))
	rec = sendEvent(tenantID, signStripePayload(fixedNow.Unix(), chkPayload, webhookSecret), chkPayload)
	if rec.Code != http.StatusOK {
		t.Fatalf("checkout.session.completed status = %d, want 200", rec.Code)
	}
	gotInv2, err := store.GetInvoice(ctx, tenantID, inv2.ID)
	if err != nil || gotInv2.Status != billing.InvoicePaid {
		t.Fatalf("inv2 status = %s, err = %v", gotInv2.Status, err)
	}

	// 7. invoice.payment_failed on a third invoice
	inv3, err := svc.GenerateInvoice(ctx, sub.ID)
	if err != nil {
		t.Fatalf("GenerateInvoice 3: %v", err)
	}
	failPayload := []byte(fmt.Sprintf(`{"id":"evt_4","type":"invoice.payment_failed","data":{"object":{"id":"in_fail_1","metadata":{"invoice_id":%q}}}}`, inv3.ID))
	rec = sendEvent(tenantID, signStripePayload(fixedNow.Unix(), failPayload, webhookSecret), failPayload)
	if rec.Code != http.StatusOK {
		t.Fatalf("invoice.payment_failed status = %d, want 200", rec.Code)
	}

	// 8. customer.subscription.deleted -> cancels subscription
	delPayload := []byte(fmt.Sprintf(`{"id":"evt_5","type":"customer.subscription.deleted","data":{"object":{"id":"sub_stripe_1","metadata":{"subscription_id":%q}}}}`, sub.ID))
	rec = sendEvent(tenantID, signStripePayload(fixedNow.Unix(), delPayload, webhookSecret), delPayload)
	if rec.Code != http.StatusOK {
		t.Fatalf("customer.subscription.deleted status = %d, want 200", rec.Code)
	}
	gotSub, err := store.GetSubscription(ctx, tenantID, sub.ID)
	if err != nil {
		t.Fatalf("GetSubscription: %v", err)
	}
	if gotSub.Status != billing.SubStatusCanceled {
		t.Fatalf("subscription status = %s, want %s", gotSub.Status, billing.SubStatusCanceled)
	}
}
