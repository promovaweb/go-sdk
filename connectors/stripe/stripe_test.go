package stripe_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/promovaweb/go-sdk/connectors/stripe"
)

func newTestClient(t *testing.T, handler http.HandlerFunc, opts ...func(*stripe.Config)) *stripe.Client {
	t.Helper()
	srv := httptest.NewServer(handler)
	t.Cleanup(srv.Close)

	cfg := stripe.Config{
		APIKey:  "sk_test_51FAKEKEY00000000000000",
		BaseURL: srv.URL,
	}
	for _, opt := range opts {
		opt(&cfg)
	}
	c, err := stripe.New(cfg)
	if err != nil {
		t.Fatalf("stripe.New failed: %v", err)
	}
	return c
}

func TestConfigValidation(t *testing.T) {
	if _, err := stripe.New(stripe.Config{}); !errors.Is(err, stripe.ErrMissingAPIKey) {
		t.Fatalf("expected ErrMissingAPIKey, got %v", err)
	}
	if _, err := stripe.New(stripe.Config{APIKey: "   "}); !errors.Is(err, stripe.ErrMissingAPIKey) {
		t.Fatalf("expected ErrMissingAPIKey for whitespace, got %v", err)
	}
	if _, err := stripe.New(stripe.Config{APIKey: "sk_test_123", BaseURL: "://bad"}); !errors.Is(err, stripe.ErrInvalidBaseURL) {
		t.Fatalf("expected ErrInvalidBaseURL, got %v", err)
	}

	var gotVersion, gotAuth string
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		gotVersion = r.Header.Get("Stripe-Version")
		gotAuth = r.Header.Get("Authorization")
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"id":"cus_1","object":"customer"}`))
	}, func(cfg *stripe.Config) {
		cfg.APIVersion = "2024-06-20"
		cfg.Timeout = 5 * time.Second
	})

	if _, err := c.GetCustomer(context.Background(), "cus_1"); err != nil {
		t.Fatalf("GetCustomer failed: %v", err)
	}
	if gotVersion != "2024-06-20" {
		t.Fatalf("expected Stripe-Version 2024-06-20, got %q", gotVersion)
	}
	if gotAuth != "Bearer sk_test_51FAKEKEY00000000000000" {
		t.Fatalf("unexpected Authorization header: %q", gotAuth)
	}
}

func TestCustomersCRUD(t *testing.T) {
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch {
		case r.Method == http.MethodPost && r.URL.Path == "/v1/customers":
			if err := r.ParseForm(); err != nil {
				t.Errorf("ParseForm: %v", err)
			}
			if r.FormValue("email") != "maria@example.com" || r.FormValue("metadata[tenant]") != "acme" {
				t.Errorf("unexpected form: %v", r.Form)
			}
			_ = json.NewEncoder(w).Encode(stripe.Customer{
				ID:       "cus_123",
				Object:   "customer",
				Email:    "maria@example.com",
				Name:     "Maria",
				Metadata: map[string]string{"tenant": "acme"},
			})
		case r.Method == http.MethodGet && r.URL.Path == "/v1/customers/cus_123":
			_ = json.NewEncoder(w).Encode(stripe.Customer{ID: "cus_123", Email: "maria@example.com"})
		case r.Method == http.MethodPost && r.URL.Path == "/v1/customers/cus_123":
			_ = r.ParseForm()
			if r.FormValue("name") != "Maria Silva" {
				t.Errorf("unexpected name: %q", r.FormValue("name"))
			}
			_ = json.NewEncoder(w).Encode(stripe.Customer{ID: "cus_123", Name: "Maria Silva"})
		case r.Method == http.MethodGet && r.URL.Path == "/v1/customers":
			if r.URL.Query().Get("email") != "maria@example.com" || r.URL.Query().Get("limit") != "10" {
				t.Errorf("unexpected query: %s", r.URL.RawQuery)
			}
			_ = json.NewEncoder(w).Encode(stripe.ListResponse[stripe.Customer]{
				Object: "list",
				Data:   []stripe.Customer{{ID: "cus_123", Email: "maria@example.com"}},
			})
		case r.Method == http.MethodDelete && r.URL.Path == "/v1/customers/cus_123":
			_ = json.NewEncoder(w).Encode(stripe.DeletedObject{ID: "cus_123", Object: "customer", Deleted: true})
		default:
			http.NotFound(w, r)
		}
	})

	ctx := context.Background()
	created, err := c.CreateCustomer(ctx, stripe.CreateCustomerParams{
		Email:    "maria@example.com",
		Name:     "Maria",
		Metadata: map[string]string{"tenant": "acme"},
	})
	if err != nil || created.ID != "cus_123" {
		t.Fatalf("CreateCustomer: %+v, %v", created, err)
	}

	got, err := c.GetCustomer(ctx, "cus_123")
	if err != nil || got.ID != "cus_123" {
		t.Fatalf("GetCustomer: %+v, %v", got, err)
	}

	updated, err := c.UpdateCustomer(ctx, "cus_123", stripe.UpdateCustomerParams{Name: "Maria Silva"})
	if err != nil || updated.Name != "Maria Silva" {
		t.Fatalf("UpdateCustomer: %+v, %v", updated, err)
	}

	list, err := c.ListCustomers(ctx, stripe.ListCustomersParams{
		ListParams: stripe.ListParams{Limit: 10},
		Email:      "maria@example.com",
	})
	if err != nil || len(list.Data) != 1 {
		t.Fatalf("ListCustomers: %+v, %v", list, err)
	}

	del, err := c.DeleteCustomer(ctx, "cus_123")
	if err != nil || !del.Deleted {
		t.Fatalf("DeleteCustomer: %+v, %v", del, err)
	}
}

func TestProductsAndPrices(t *testing.T) {
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch {
		case r.Method == http.MethodPost && r.URL.Path == "/v1/products":
			_ = r.ParseForm()
			if r.FormValue("name") != "Plano Pro" || r.FormValue("active") != "true" {
				t.Errorf("unexpected product form: %v", r.Form)
			}
			_ = json.NewEncoder(w).Encode(stripe.Product{ID: "prod_1", Name: "Plano Pro", Active: true})
		case r.Method == http.MethodGet && r.URL.Path == "/v1/products/prod_1":
			_ = json.NewEncoder(w).Encode(stripe.Product{ID: "prod_1", Name: "Plano Pro"})
		case r.Method == http.MethodGet && r.URL.Path == "/v1/products":
			_ = json.NewEncoder(w).Encode(stripe.ListResponse[stripe.Product]{
				Data: []stripe.Product{{ID: "prod_1"}},
			})
		case r.Method == http.MethodPost && r.URL.Path == "/v1/prices":
			_ = r.ParseForm()
			if r.FormValue("unit_amount") != "4990" || r.FormValue("currency") != "brl" || r.FormValue("recurring[interval]") != "month" {
				t.Errorf("unexpected price form: %v", r.Form)
			}
			_ = json.NewEncoder(w).Encode(stripe.Price{
				ID:         "price_1",
				Product:    "prod_1",
				Currency:   "brl",
				UnitAmount: 4990,
				Recurring:  &stripe.Recurring{Interval: "month", IntervalCount: 1},
			})
		case r.Method == http.MethodGet && r.URL.Path == "/v1/prices/price_1":
			_ = json.NewEncoder(w).Encode(stripe.Price{ID: "price_1", UnitAmount: 4990})
		case r.Method == http.MethodGet && r.URL.Path == "/v1/prices":
			if r.URL.Query().Get("product") != "prod_1" {
				t.Errorf("unexpected prices query: %s", r.URL.RawQuery)
			}
			_ = json.NewEncoder(w).Encode(stripe.ListResponse[stripe.Price]{
				Data: []stripe.Price{{ID: "price_1", UnitAmount: 4990}},
			})
		default:
			http.NotFound(w, r)
		}
	})

	ctx := context.Background()
	active := true
	prod, err := c.CreateProduct(ctx, stripe.CreateProductParams{Name: "Plano Pro", Active: &active})
	if err != nil || prod.ID != "prod_1" {
		t.Fatalf("CreateProduct: %+v, %v", prod, err)
	}
	if _, err := c.GetProduct(ctx, "prod_1"); err != nil {
		t.Fatalf("GetProduct: %v", err)
	}
	prods, err := c.ListProducts(ctx, stripe.ListProductsParams{Active: &active})
	if err != nil || len(prods.Data) != 1 {
		t.Fatalf("ListProducts: %+v, %v", prods, err)
	}

	price, err := c.CreatePrice(ctx, stripe.CreatePriceParams{
		Product:    "prod_1",
		Currency:   "brl",
		UnitAmount: 4990,
		Recurring:  &stripe.Recurring{Interval: "month", IntervalCount: 1},
	})
	if err != nil || price.UnitAmount != 4990 {
		t.Fatalf("CreatePrice: %+v, %v", price, err)
	}
	if _, err := c.GetPrice(ctx, "price_1"); err != nil {
		t.Fatalf("GetPrice: %v", err)
	}
	prices, err := c.ListPrices(ctx, stripe.ListPricesParams{Product: "prod_1"})
	if err != nil || len(prices.Data) != 1 {
		t.Fatalf("ListPrices: %+v, %v", prices, err)
	}
}

func TestCheckoutSessionsAndBillingPortal(t *testing.T) {
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch {
		case r.Method == http.MethodPost && r.URL.Path == "/v1/checkout/sessions":
			_ = r.ParseForm()
			mode := r.FormValue("mode")
			if mode == "subscription" && r.FormValue("subscription_data[trial_period_days]") != "14" {
				t.Errorf("expected trial_period_days=14, got %q", r.FormValue("subscription_data[trial_period_days]"))
			}
			if r.FormValue("line_items[0][price]") != "price_1" || r.FormValue("line_items[0][quantity]") != "1" {
				t.Errorf("unexpected line_items: %v", r.Form)
			}
			_ = json.NewEncoder(w).Encode(stripe.CheckoutSession{
				ID:          "cs_test_1",
				Mode:        mode,
				Customer:    r.FormValue("customer"),
				URL:         "https://checkout.stripe.com/c/pay/cs_test_1",
				AmountTotal: 4990,
			})
		case r.Method == http.MethodGet && r.URL.Path == "/v1/checkout/sessions/cs_test_1":
			_ = json.NewEncoder(w).Encode(stripe.CheckoutSession{ID: "cs_test_1", Status: "complete"})
		case r.Method == http.MethodPost && r.URL.Path == "/v1/billing_portal/sessions":
			_ = r.ParseForm()
			if r.FormValue("customer") != "cus_1" || r.FormValue("return_url") != "https://app.example.com/billing" {
				t.Errorf("unexpected portal form: %v", r.Form)
			}
			_ = json.NewEncoder(w).Encode(stripe.PortalSession{
				ID:        "bps_1",
				Customer:  "cus_1",
				ReturnURL: "https://app.example.com/billing",
				URL:       "https://billing.stripe.com/p/session/bps_1",
			})
		default:
			http.NotFound(w, r)
		}
	})

	ctx := context.Background()
	paySession, err := c.CreateCheckoutSession(ctx, stripe.CreateCheckoutSessionParams{
		Mode:       "payment",
		Customer:   "cus_1",
		LineItems:  []stripe.CheckoutLineItem{{Price: "price_1", Quantity: 1}},
		SuccessURL: "https://app.example.com/ok",
		CancelURL:  "https://app.example.com/cancel",
		Metadata:   map[string]string{"order": "ord_1"},
	})
	if err != nil || paySession.Mode != "payment" || paySession.AmountTotal != 4990 {
		t.Fatalf("CreateCheckoutSession payment: %+v, %v", paySession, err)
	}

	subSession, err := c.CreateCheckoutSession(ctx, stripe.CreateCheckoutSessionParams{
		Mode:            "subscription",
		Customer:        "cus_1",
		LineItems:       []stripe.CheckoutLineItem{{Price: "price_1", Quantity: 1}},
		SuccessURL:      "https://app.example.com/ok",
		CancelURL:       "https://app.example.com/cancel",
		TrialPeriodDays: 14,
	})
	if err != nil || subSession.Mode != "subscription" {
		t.Fatalf("CreateCheckoutSession subscription: %+v, %v", subSession, err)
	}

	gotSession, err := c.GetCheckoutSession(ctx, "cs_test_1")
	if err != nil || gotSession.Status != "complete" {
		t.Fatalf("GetCheckoutSession: %+v, %v", gotSession, err)
	}

	portal, err := c.CreatePortalSession(ctx, stripe.CreatePortalSessionParams{
		Customer:  "cus_1",
		ReturnURL: "https://app.example.com/billing",
	})
	if err != nil || portal.ID != "bps_1" {
		t.Fatalf("CreatePortalSession: %+v, %v", portal, err)
	}
}

func TestSubscriptionsLifecycle(t *testing.T) {
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch {
		case r.Method == http.MethodPost && r.URL.Path == "/v1/subscriptions":
			_ = r.ParseForm()
			if r.FormValue("customer") != "cus_1" || r.FormValue("items[0][price]") != "price_1" {
				t.Errorf("unexpected sub form: %v", r.Form)
			}
			_ = json.NewEncoder(w).Encode(stripe.Subscription{ID: "sub_1", Customer: "cus_1", Status: "active"})
		case r.Method == http.MethodGet && r.URL.Path == "/v1/subscriptions/sub_1":
			_ = json.NewEncoder(w).Encode(stripe.Subscription{ID: "sub_1", Status: "active"})
		case r.Method == http.MethodPost && r.URL.Path == "/v1/subscriptions/sub_1":
			_ = r.ParseForm()
			if r.FormValue("cancel_at_period_end") == "true" {
				_ = json.NewEncoder(w).Encode(stripe.Subscription{ID: "sub_1", Status: "active", CancelAtPeriodEnd: true})
				return
			}
			_ = json.NewEncoder(w).Encode(stripe.Subscription{ID: "sub_1", Status: "active", Metadata: map[string]string{"plan": "pro"}})
		case r.Method == http.MethodDelete && r.URL.Path == "/v1/subscriptions/sub_1":
			_ = json.NewEncoder(w).Encode(stripe.Subscription{ID: "sub_1", Status: "canceled"})
		case r.Method == http.MethodGet && r.URL.Path == "/v1/subscriptions":
			_ = json.NewEncoder(w).Encode(stripe.ListResponse[stripe.Subscription]{
				Data: []stripe.Subscription{{ID: "sub_1", Status: "active"}},
			})
		default:
			http.NotFound(w, r)
		}
	})

	ctx := context.Background()
	sub, err := c.CreateSubscription(ctx, stripe.CreateSubscriptionParams{
		Customer: "cus_1",
		Items:    []stripe.SubscriptionItem{{Price: "price_1", Quantity: 1}},
	})
	if err != nil || sub.ID != "sub_1" {
		t.Fatalf("CreateSubscription: %+v, %v", sub, err)
	}
	if _, err := c.GetSubscription(ctx, "sub_1"); err != nil {
		t.Fatalf("GetSubscription: %v", err)
	}
	updated, err := c.UpdateSubscription(ctx, "sub_1", stripe.UpdateSubscriptionParams{
		Metadata: map[string]string{"plan": "pro"},
	})
	if err != nil || updated.Metadata["plan"] != "pro" {
		t.Fatalf("UpdateSubscription: %+v, %v", updated, err)
	}

	atEnd, err := c.CancelSubscription(ctx, "sub_1", stripe.CancelSubscriptionParams{CancelAtPeriodEnd: true})
	if err != nil || !atEnd.CancelAtPeriodEnd {
		t.Fatalf("CancelSubscription at period end: %+v, %v", atEnd, err)
	}

	immediate, err := c.CancelSubscription(ctx, "sub_1", stripe.CancelSubscriptionParams{CancelAtPeriodEnd: false})
	if err != nil || immediate.Status != "canceled" {
		t.Fatalf("CancelSubscription immediate: %+v, %v", immediate, err)
	}

	list, err := c.ListSubscriptions(ctx, stripe.ListSubscriptionsParams{Customer: "cus_1"})
	if err != nil || len(list.Data) != 1 {
		t.Fatalf("ListSubscriptions: %+v, %v", list, err)
	}
}

func TestInvoicesPaymentIntentsRefundsCoupons(t *testing.T) {
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/v1/invoices/in_1":
			_ = json.NewEncoder(w).Encode(stripe.Invoice{ID: "in_1", Status: "open", AmountDue: 4990})
		case r.Method == http.MethodGet && r.URL.Path == "/v1/invoices":
			_ = json.NewEncoder(w).Encode(stripe.ListResponse[stripe.Invoice]{Data: []stripe.Invoice{{ID: "in_1"}}})
		case r.Method == http.MethodPost && r.URL.Path == "/v1/invoices/in_1/pay":
			_ = json.NewEncoder(w).Encode(stripe.Invoice{ID: "in_1", Status: "paid", AmountPaid: 4990})
		case r.Method == http.MethodPost && r.URL.Path == "/v1/invoices/in_1/void":
			_ = json.NewEncoder(w).Encode(stripe.Invoice{ID: "in_1", Status: "void"})
		case r.Method == http.MethodPost && r.URL.Path == "/v1/payment_intents":
			_ = r.ParseForm()
			if r.FormValue("amount") != "12500" || r.FormValue("currency") != "brl" {
				t.Errorf("unexpected payment_intent form: %v", r.Form)
			}
			_ = json.NewEncoder(w).Encode(stripe.PaymentIntent{ID: "pi_1", Amount: 12500, Currency: "brl", Status: "requires_payment_method"})
		case r.Method == http.MethodGet && r.URL.Path == "/v1/payment_intents/pi_1":
			_ = json.NewEncoder(w).Encode(stripe.PaymentIntent{ID: "pi_1", Amount: 12500, Status: "succeeded"})
		case r.Method == http.MethodPost && r.URL.Path == "/v1/refunds":
			_ = r.ParseForm()
			if r.FormValue("payment_intent") != "pi_1" || r.FormValue("amount") != "5000" {
				t.Errorf("unexpected refund form: %v", r.Form)
			}
			_ = json.NewEncoder(w).Encode(stripe.Refund{ID: "re_1", PaymentIntent: "pi_1", Amount: 5000, Status: "succeeded"})
		case r.Method == http.MethodGet && r.URL.Path == "/v1/refunds/re_1":
			_ = json.NewEncoder(w).Encode(stripe.Refund{ID: "re_1", Amount: 5000})
		case r.Method == http.MethodGet && r.URL.Path == "/v1/refunds":
			_ = json.NewEncoder(w).Encode(stripe.ListResponse[stripe.Refund]{Data: []stripe.Refund{{ID: "re_1"}}})
		case r.Method == http.MethodPost && r.URL.Path == "/v1/coupons":
			_ = r.ParseForm()
			if r.FormValue("duration") != "repeating" || r.FormValue("percent_off") != "20" {
				t.Errorf("unexpected coupon form: %v", r.Form)
			}
			_ = json.NewEncoder(w).Encode(stripe.Coupon{ID: "PROMO20", Duration: "repeating", PercentOff: 20, Valid: true})
		case r.Method == http.MethodGet && r.URL.Path == "/v1/coupons/PROMO20":
			_ = json.NewEncoder(w).Encode(stripe.Coupon{ID: "PROMO20", PercentOff: 20})
		case r.Method == http.MethodGet && r.URL.Path == "/v1/coupons":
			_ = json.NewEncoder(w).Encode(stripe.ListResponse[stripe.Coupon]{Data: []stripe.Coupon{{ID: "PROMO20"}}})
		default:
			http.NotFound(w, r)
		}
	})

	ctx := context.Background()
	if inv, err := c.GetInvoice(ctx, "in_1"); err != nil || inv.AmountDue != 4990 {
		t.Fatalf("GetInvoice: %+v, %v", inv, err)
	}
	if list, err := c.ListInvoices(ctx, stripe.ListInvoicesParams{Customer: "cus_1"}); err != nil || len(list.Data) != 1 {
		t.Fatalf("ListInvoices: %+v, %v", list, err)
	}
	if inv, err := c.PayInvoice(ctx, "in_1"); err != nil || inv.Status != "paid" {
		t.Fatalf("PayInvoice: %+v, %v", inv, err)
	}
	if inv, err := c.VoidInvoice(ctx, "in_1"); err != nil || inv.Status != "void" {
		t.Fatalf("VoidInvoice: %+v, %v", inv, err)
	}

	pi, err := c.CreatePaymentIntent(ctx, stripe.CreatePaymentIntentParams{
		Amount:   12500,
		Currency: "brl",
		Customer: "cus_1",
	})
	if err != nil || pi.Amount != 12500 {
		t.Fatalf("CreatePaymentIntent: %+v, %v", pi, err)
	}
	if gotPI, err := c.GetPaymentIntent(ctx, "pi_1"); err != nil || gotPI.Status != "succeeded" {
		t.Fatalf("GetPaymentIntent: %+v, %v", gotPI, err)
	}

	ref, err := c.CreateRefund(ctx, stripe.CreateRefundParams{
		PaymentIntent: "pi_1",
		Amount:        5000,
		Reason:        "requested_by_customer",
	})
	if err != nil || ref.Amount != 5000 {
		t.Fatalf("CreateRefund: %+v, %v", ref, err)
	}
	if _, err := c.GetRefund(ctx, "re_1"); err != nil {
		t.Fatalf("GetRefund: %v", err)
	}
	if refs, err := c.ListRefunds(ctx, stripe.ListRefundsParams{PaymentIntent: "pi_1"}); err != nil || len(refs.Data) != 1 {
		t.Fatalf("ListRefunds: %+v, %v", refs, err)
	}

	cpn, err := c.CreateCoupon(ctx, stripe.CreateCouponParams{
		ID:               "PROMO20",
		Duration:         "repeating",
		DurationInMonths: 3,
		PercentOff:       20,
	})
	if err != nil || cpn.PercentOff != 20 {
		t.Fatalf("CreateCoupon: %+v, %v", cpn, err)
	}
	if _, err := c.GetCoupon(ctx, "PROMO20"); err != nil {
		t.Fatalf("GetCoupon: %v", err)
	}
	if cpns, err := c.ListCoupons(ctx, stripe.ListCouponsParams{}); err != nil || len(cpns.Data) != 1 {
		t.Fatalf("ListCoupons: %+v, %v", cpns, err)
	}
}

func TestIdempotencyKeyHeader(t *testing.T) {
	var gotKey string
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		gotKey = r.Header.Get("Idempotency-Key")
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"id":"pi_idem","amount":1000}`))
	})

	ctx := stripe.WithIdempotencyKey(context.Background(), "order-2027-001")
	if _, err := c.CreatePaymentIntent(ctx, stripe.CreatePaymentIntentParams{Amount: 1000, Currency: "brl"}); err != nil {
		t.Fatalf("CreatePaymentIntent: %v", err)
	}
	if gotKey != "order-2027-001" {
		t.Fatalf("expected Idempotency-Key order-2027-001, got %q", gotKey)
	}
}

func TestAPIErrorRedactsAPIKey(t *testing.T) {
	const liveKey = "sk_live_SUPERSECRET987654321"
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Request-Id", "req_abc123")
		w.WriteHeader(http.StatusUnauthorized)
		fmt.Fprintf(w, `{"error":{"type":"authentication_error","code":"invalid_api_key","message":"Invalid API Key provided: %s and sk_test_OTHERSECRET999"}}`, liveKey)
	}, func(cfg *stripe.Config) {
		cfg.APIKey = liveKey
	})

	_, err := c.GetCustomer(context.Background(), "cus_1")
	if err == nil {
		t.Fatal("expected APIError, got nil")
	}
	var apiErr *stripe.APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected *stripe.APIError, got %T: %v", err, err)
	}
	if apiErr.StatusCode != http.StatusUnauthorized || apiErr.RequestID != "req_abc123" || apiErr.Code != "invalid_api_key" {
		t.Fatalf("unexpected APIError fields: %+v", apiErr)
	}
	errText := apiErr.Error()
	if strings.Contains(errText, "sk_live_") || strings.Contains(errText, "sk_test_") || strings.Contains(errText, "SUPERSECRET") {
		t.Fatalf("APIKey leaked in Error(): %s", errText)
	}
	if !strings.Contains(errText, "[REDACTED]") {
		t.Fatalf("expected [REDACTED] in Error(): %s", errText)
	}
}

func TestVerifyWebhookSignature(t *testing.T) {
	const secret = "whsec_test_secret_123"
	payload := []byte(`{"id":"evt_1","type":"checkout.session.completed","created":1700000000,"livemode":false,"data":{"object":{"id":"cs_1"}}}`)
	now := time.Unix(1700000100, 0)
	ts := now.Unix()

	validSig := stripe.ComputeSignature(ts, payload, secret)

	// 1. Assinatura válida
	header := fmt.Sprintf("t=%d,v1=%s", ts, validSig)
	evt, err := stripe.VerifyWebhookSignature(payload, header, secret, 0, now)
	if err != nil {
		t.Fatalf("expected valid webhook, got error: %v", err)
	}
	if evt.ID != "evt_1" || evt.Type != "checkout.session.completed" {
		t.Fatalf("unexpected event: %+v", evt)
	}

	// 2. Assinatura inválida
	badHeader := fmt.Sprintf("t=%d,v1=deadbeef", ts)
	if _, err := stripe.VerifyWebhookSignature(payload, badHeader, secret, 0, now); !errors.Is(err, stripe.ErrInvalidSignature) {
		t.Fatalf("expected ErrInvalidSignature, got %v", err)
	}

	// 3. Timestamp expirado (> 5m padrão)
	oldTS := now.Add(-6 * time.Minute).Unix()
	oldSig := stripe.ComputeSignature(oldTS, payload, secret)
	expiredHeader := fmt.Sprintf("t=%d,v1=%s", oldTS, oldSig)
	if _, err := stripe.VerifyWebhookSignature(payload, expiredHeader, secret, 0, now); !errors.Is(err, stripe.ErrTimestampExpired) {
		t.Fatalf("expected ErrTimestampExpired, got %v", err)
	}

	// 4. Múltiplos v1 (rotação de segredo)
	multiHeader := fmt.Sprintf("t=%d,v1=00000000,v1=%s,v0=ignored", ts, validSig)
	evt, err = stripe.VerifyWebhookSignature(payload, multiHeader, secret, 5*time.Minute, now)
	if err != nil || evt.ID != "evt_1" {
		t.Fatalf("expected valid multi-v1 webhook, got %+v, %v", evt, err)
	}
}

func TestConcurrencyUnderRace(t *testing.T) {
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"id":"cus_concurrent","object":"customer"}`))
	})

	const workers = 20
	var wg sync.WaitGroup
	errCh := make(chan error, workers)

	for i := range workers {
		wg.Add(1)
		go func(n int) {
			defer wg.Done()
			ctx := stripe.WithIdempotencyKey(context.Background(), fmt.Sprintf("key-%d", n))
			_, err := c.GetCustomer(ctx, "cus_concurrent")
			if err != nil {
				errCh <- err
			}
		}(i)
	}
	wg.Wait()
	close(errCh)

	for err := range errCh {
		t.Fatalf("concurrent request failed: %v", err)
	}
}
