package asaasbilling_test

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/promovaweb/go-sdk/connectors/asaas"
	"github.com/promovaweb/go-sdk/core/tenant"
	"github.com/promovaweb/go-sdk/modules/billing"
	asaasbilling "github.com/promovaweb/go-sdk/modules/billing/gateway/asaas"
)

func newTestClient(t *testing.T, baseURL, apiKey string) *asaas.Client {
	t.Helper()
	if apiKey == "" {
		apiKey = "$aact_hmlg_test_secret_token_0001"
	}
	client, err := asaas.NewClient(
		asaas.WithBaseURL(baseURL+"/v3"),
		asaas.WithAuth(asaas.APIKeyAuth(asaas.NewSecret(apiKey))),
		asaas.WithRetry(asaas.RetryPolicy{MaxAttempts: 1}),
	)
	if err != nil {
		t.Fatalf("asaas.NewClient: %v", err)
	}
	return client
}

func TestGatewayEnsureCustomer(t *testing.T) {
	var created, updated bool
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/v3/customers":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"object":     "list",
				"hasMore":    false,
				"totalCount": 0,
				"limit":      1,
				"offset":     0,
				"data":       []any{},
			})
		case r.Method == http.MethodPost && r.URL.Path == "/v3/customers":
			created = true
			_ = json.NewEncoder(w).Encode(map[string]any{
				"object":            "customer",
				"id":                "cus_0001",
				"name":              "Acme Ltda",
				"cpfCnpj":           "12345678000195",
				"externalReference": "account:acc_1",
			})
		case r.Method == http.MethodPut && r.URL.Path == "/v3/customers/cus_0001":
			updated = true
			_ = json.NewEncoder(w).Encode(map[string]any{
				"object":  "customer",
				"id":      "cus_0001",
				"name":    "Acme Ltda Atualizada",
				"cpfCnpj": "12345678000195",
			})
		default:
			http.Error(w, "unexpected route", http.StatusNotFound)
		}
	}))
	defer srv.Close()

	gw, err := asaasbilling.New(newTestClient(t, srv.URL, ""))
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	if gw.Name() != "asaas" {
		t.Fatalf("expected name asaas, got %q", gw.Name())
	}

	id, err := gw.EnsureCustomer(context.Background(), billing.BillingProfile{
		Subject: billing.Subject{Kind: billing.SubjectAccount, ID: "acc_1"},
		Name:    "Acme Ltda",
		TaxID:   "12345678000195",
		Email:   "financeiro@acme.local",
		Phone:   "11999990000",
	})
	if err != nil {
		t.Fatalf("EnsureCustomer create: %v", err)
	}
	if id != "cus_0001" || !created {
		t.Fatalf("expected cus_0001 created, got id=%q created=%v", id, created)
	}

	id2, err := gw.EnsureCustomer(context.Background(), billing.BillingProfile{
		Subject:            billing.Subject{Kind: billing.SubjectAccount, ID: "acc_1"},
		Name:               "Acme Ltda Atualizada",
		TaxID:              "12345678000195",
		GatewayCustomerIDs: map[string]string{"asaas": "cus_0001"},
	})
	if err != nil {
		t.Fatalf("EnsureCustomer update: %v", err)
	}
	if id2 != "cus_0001" || !updated {
		t.Fatalf("expected cus_0001 updated, got id=%q updated=%v", id2, updated)
	}
}

func TestGatewayCreateCheckoutPixAndBoleto(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch {
		case r.Method == http.MethodPost && r.URL.Path == "/v3/payments":
			var body map[string]any
			_ = json.NewDecoder(r.Body).Decode(&body)
			bt, _ := body["billingType"].(string)
			id := "pay_pix_1"
			if bt == "BOLETO" {
				id = "pay_bol_1"
			}
			_ = json.NewEncoder(w).Encode(map[string]any{
				"object":      "payment",
				"id":          id,
				"customer":    body["customer"],
				"billingType": bt,
				"value":       body["value"],
				"status":      "PENDING",
				"invoiceUrl":  "https://sandbox.asaas.local/i/" + id,
			})
		case r.Method == http.MethodGet && r.URL.Path == "/v3/payments/pay_pix_1/pixQrCode":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"encodedImage":   "iVBORw0KGgoAAAANSUhEUg==",
				"payload":        "00020126580014BR.GOV.BCB.PIX0136pay_pix_1",
				"expirationDate": "2027-01-05 23:59:59",
			})
		case r.Method == http.MethodGet && r.URL.Path == "/v3/payments/pay_bol_1/identificationField":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"identificationField": "23793.38128 60000.000003 00000.000400 1 84340000019990",
				"nossoNumero":         "0000000400",
				"barCode":             "23791843400000199903381260000000000000000040",
			})
		default:
			http.Error(w, "unexpected route", http.StatusNotFound)
		}
	}))
	defer srv.Close()

	fixedNow := func() time.Time { return time.Date(2027, 1, 2, 12, 0, 0, 0, time.UTC) }
	gw, err := asaasbilling.New(
		newTestClient(t, srv.URL, ""),
		asaasbilling.WithDefaultBillingType("PIX"),
		asaasbilling.WithClock(fixedNow),
	)
	if err != nil {
		t.Fatalf("New: %v", err)
	}

	pixRes, err := gw.CreateCheckout(context.Background(), billing.CheckoutRequest{
		CustomerID:  "cus_0001",
		AmountCents: 19990,
		Currency:    "BRL",
		Description: "Plano Pro",
		InvoiceID:   "inv_1",
	})
	if err != nil {
		t.Fatalf("CreateCheckout PIX: %v", err)
	}
	if pixRes.ExternalID != "pay_pix_1" || pixRes.PixPayload == "" || pixRes.PixQRCode == "" {
		t.Fatalf("unexpected PIX checkout result: %+v", pixRes)
	}

	bolRes, err := gw.CreateCheckout(context.Background(), billing.CheckoutRequest{
		CustomerID:  "cus_0001",
		AmountCents: 19990,
		Currency:    "BRL",
		Description: "Plano Pro Boleto",
		InvoiceID:   "inv_2",
		Metadata:    map[string]string{"billing_type": "BOLETO"},
	})
	if err != nil {
		t.Fatalf("CreateCheckout Boleto: %v", err)
	}
	if bolRes.ExternalID != "pay_bol_1" || bolRes.BoletoLine == "" || bolRes.PaymentURL == "" {
		t.Fatalf("unexpected Boleto checkout result: %+v", bolRes)
	}
}

func TestGatewaySubscriptionsAndRefund(t *testing.T) {
	var cycles []string
	var updated, deleted, inactivated, refunded bool

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch {
		case r.Method == http.MethodPost && r.URL.Path == "/v3/subscriptions":
			var body map[string]any
			_ = json.NewDecoder(r.Body).Decode(&body)
			cycle, _ := body["cycle"].(string)
			cycles = append(cycles, cycle)
			_ = json.NewEncoder(w).Encode(map[string]any{
				"object":      "subscription",
				"id":          "sub_" + strings.ToLower(cycle),
				"customer":    body["customer"],
				"billingType": body["billingType"],
				"value":       body["value"],
				"cycle":       cycle,
				"status":      "ACTIVE",
			})
		case r.Method == http.MethodPut && r.URL.Path == "/v3/subscriptions/sub_monthly":
			var body map[string]any
			_ = json.NewDecoder(r.Body).Decode(&body)
			if body["status"] == "INACTIVE" {
				inactivated = true
			} else {
				updated = true
			}
			_ = json.NewEncoder(w).Encode(map[string]any{
				"object": "subscription",
				"id":     "sub_monthly",
				"status": "ACTIVE",
			})
		case r.Method == http.MethodDelete && r.URL.Path == "/v3/subscriptions/sub_yearly":
			deleted = true
			_ = json.NewEncoder(w).Encode(map[string]any{
				"id":      "sub_yearly",
				"deleted": true,
			})
		case r.Method == http.MethodPost && r.URL.Path == "/v3/payments/pay_1/refund":
			refunded = true
			_ = json.NewEncoder(w).Encode(map[string]any{
				"object": "payment",
				"id":     "pay_1",
				"status": "REFUNDED",
				"value":  50.00,
			})
		default:
			http.Error(w, "unexpected route", http.StatusNotFound)
		}
	}))
	defer srv.Close()

	gw, err := asaasbilling.New(newTestClient(t, srv.URL, ""))
	if err != nil {
		t.Fatalf("New: %v", err)
	}

	subMonth, err := gw.CreateSubscription(context.Background(), billing.GatewaySubRequest{
		CustomerID:  "cus_0001",
		PlanCode:    "pro-mensal",
		AmountCents: 9900,
		Currency:    "BRL",
		Interval:    billing.IntervalMonth,
		Quantity:    1,
	})
	if err != nil || subMonth.ExternalID != "sub_monthly" {
		t.Fatalf("CreateSubscription monthly: id=%q err=%v", subMonth.ExternalID, err)
	}

	subYear, err := gw.CreateSubscription(context.Background(), billing.GatewaySubRequest{
		CustomerID:  "cus_0001",
		PlanCode:    "pro-anual",
		AmountCents: 99000,
		Currency:    "BRL",
		Interval:    billing.IntervalYear,
		Quantity:    1,
	})
	if err != nil || subYear.ExternalID != "sub_yearly" {
		t.Fatalf("CreateSubscription yearly: id=%q err=%v", subYear.ExternalID, err)
	}
	if len(cycles) != 2 || cycles[0] != "MONTHLY" || cycles[1] != "YEARLY" {
		t.Fatalf("unexpected cycles: %v", cycles)
	}

	if err := gw.UpdateSubscription(context.Background(), "sub_monthly", billing.GatewaySubUpdate{
		PlanCode:    "pro-plus",
		AmountCents: 14900,
	}); err != nil || !updated {
		t.Fatalf("UpdateSubscription: updated=%v err=%v", updated, err)
	}

	if err := gw.CancelSubscription(context.Background(), "sub_monthly", true); err != nil || !inactivated {
		t.Fatalf("CancelSubscription atPeriodEnd: inactivated=%v err=%v", inactivated, err)
	}
	if err := gw.CancelSubscription(context.Background(), "sub_yearly", false); err != nil || !deleted {
		t.Fatalf("CancelSubscription immediate: deleted=%v err=%v", deleted, err)
	}

	refID, err := gw.RefundPayment(context.Background(), "pay_1", 5000, "solicitado pelo cliente")
	if err != nil || refID != "pay_1" || !refunded {
		t.Fatalf("RefundPayment: refID=%q refunded=%v err=%v", refID, refunded, err)
	}
}

func TestGatewayCredentialRedactionOn401(t *testing.T) {
	secretKey := "$aact_hmlg_super_secret_key_99999"
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusUnauthorized)
		_ = json.NewEncoder(w).Encode(map[string]any{
			"errors": []map[string]string{
				{"code": "invalid_access_token", "description": "token " + secretKey + " is invalid"},
			},
		})
	}))
	defer srv.Close()

	gw, err := asaasbilling.New(newTestClient(t, srv.URL, secretKey))
	if err != nil {
		t.Fatalf("New: %v", err)
	}

	_, err = gw.EnsureCustomer(context.Background(), billing.BillingProfile{
		Subject: billing.Subject{Kind: billing.SubjectAccount, ID: "acc_sec"},
		Name:    "Teste Seguranca",
		TaxID:   "12345678000195",
	})
	if err == nil {
		t.Fatal("expected error on 401")
	}
	if strings.Contains(err.Error(), secretKey) {
		t.Fatalf("API key leaked in error message: %v", err)
	}
}

func TestWebhookHandler(t *testing.T) {
	store := billing.NewMemoryStore()
	svc := billing.NewService(store)
	svc.RegisterGateway(billing.NewManualGateway("asaas"))

	ctx, err := tenant.WithTenant(context.Background(), "acme")
	if err != nil {
		t.Fatalf("WithTenant: %v", err)
	}

	plan, err := svc.UpsertPlan(ctx, billing.Plan{
		Code:            "pro",
		Name:            "Pro",
		PriceCents:      9900,
		BillingInterval: billing.IntervalMonth,
		Active:          true,
	})
	if err != nil {
		t.Fatalf("UpsertPlan: %v", err)
	}

	subj := billing.Subject{Kind: billing.SubjectAccount, ID: "acc_1"}
	sub, err := svc.Subscribe(ctx, billing.SubscribeRequest{
		Subject: subj,
		PlanID:  plan.ID,
		Gateway: "asaas",
	})
	if err != nil {
		t.Fatalf("Subscribe: %v", err)
	}

	inv, err := svc.GenerateInvoice(ctx, sub.ID)
	if err != nil {
		t.Fatalf("GenerateInvoice: %v", err)
	}

	const whToken = "whsec_test_12345"
	handler := asaasbilling.WebhookHandler(
		svc,
		asaasbilling.WithWebhookToken(whToken),
		asaasbilling.WithTenantResolver(func(r *http.Request) (string, error) {
			return r.Header.Get("X-Tenant-ID"), nil
		}),
	)

	sendWebhook := func(token, tenantID string, payload map[string]any) *httptest.ResponseRecorder {
		raw, _ := json.Marshal(payload)
		req := httptest.NewRequest(http.MethodPost, "/webhooks/asaas", bytes.NewReader(raw))
		req.Header.Set("Content-Type", "application/json")
		if token != "" {
			req.Header.Set(asaas.WebhookTokenHeader, token)
		}
		if tenantID != "" {
			req.Header.Set("X-Tenant-ID", tenantID)
		}
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		return rec
	}

	// 1. Token inválido -> 401
	if rec := sendWebhook("wrong", "acme", map[string]any{"event": "PAYMENT_CONFIRMED"}); rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 on invalid token, got %d", rec.Code)
	}

	// 2. Fail-closed sem tenant -> 403
	if rec := sendWebhook(whToken, "", map[string]any{"event": "PAYMENT_CONFIRMED"}); rec.Code != http.StatusForbidden {
		t.Fatalf("expected 403 without tenant, got %d", rec.Code)
	}

	// 3. PAYMENT_CONFIRMED idempotente (2x)
	confirmPayload := map[string]any{
		"id":    "evt_1",
		"event": "PAYMENT_CONFIRMED",
		"payment": map[string]any{
			"id":                "pay_ext_1",
			"externalReference": inv.ID,
			"value":             99.00,
			"status":            "CONFIRMED",
		},
	}
	for i := 0; i < 2; i++ {
		if rec := sendWebhook(whToken, "acme", confirmPayload); rec.Code != http.StatusOK {
			t.Fatalf("attempt %d: expected 200, got %d (%s)", i+1, rec.Code, rec.Body.String())
		}
	}
	gotInv, err := store.GetInvoice(ctx, "acme", inv.ID)
	if err != nil || gotInv.Status != billing.InvoicePaid {
		t.Fatalf("expected invoice paid, got status=%q err=%v", gotInv.Status, err)
	}

	// 4. PAYMENT_OVERDUE -> past_due
	overduePayload := map[string]any{
		"id":    "evt_2",
		"event": "PAYMENT_OVERDUE",
		"payment": map[string]any{
			"id":                "pay_ext_1",
			"externalReference": inv.ID,
			"value":             99.00,
			"status":            "OVERDUE",
		},
	}
	if rec := sendWebhook(whToken, "acme", overduePayload); rec.Code != http.StatusOK {
		t.Fatalf("expected 200 on PAYMENT_OVERDUE, got %d", rec.Code)
	}
	gotSub, err := store.GetSubscription(ctx, "acme", sub.ID)
	if err != nil || gotSub.Status != billing.SubStatusPastDue {
		t.Fatalf("expected subscription past_due, got status=%q err=%v", gotSub.Status, err)
	}

	// 5. PAYMENT_REFUNDED
	refundPayload := map[string]any{
		"id":    "evt_3",
		"event": "PAYMENT_REFUNDED",
		"payment": map[string]any{
			"id":                "pay_ext_1",
			"externalReference": inv.ID,
			"value":             99.00,
			"status":            "REFUNDED",
		},
	}
	if rec := sendWebhook(whToken, "acme", refundPayload); rec.Code != http.StatusOK {
		t.Fatalf("expected 200 on PAYMENT_REFUNDED, got %d (%s)", rec.Code, rec.Body.String())
	}
	gotInv, err = store.GetInvoice(ctx, "acme", inv.ID)
	if err != nil || gotInv.Status != billing.InvoiceRefunded {
		t.Fatalf("expected invoice refunded, got status=%q err=%v", gotInv.Status, err)
	}

	// 6. SUBSCRIPTION_DELETED
	subDelPayload := map[string]any{
		"id":    "evt_4",
		"event": "SUBSCRIPTION_DELETED",
		"subscription": map[string]any{
			"id":                "sub_ext_1",
			"externalReference": sub.ID,
		},
	}
	if rec := sendWebhook(whToken, "acme", subDelPayload); rec.Code != http.StatusOK {
		t.Fatalf("expected 200 on SUBSCRIPTION_DELETED, got %d", rec.Code)
	}
	gotSub, err = store.GetSubscription(ctx, "acme", sub.ID)
	if err != nil || gotSub.Status != billing.SubStatusCanceled {
		t.Fatalf("expected subscription canceled, got status=%q err=%v", gotSub.Status, err)
	}
}

func TestGatewayConcurrency(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch {
		case r.Method == http.MethodPost && r.URL.Path == "/v3/payments":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"object":      "payment",
				"id":          "pay_conc",
				"billingType": "PIX",
				"value":       10.00,
				"invoiceUrl":  "https://sandbox.asaas.local/i/pay_conc",
			})
		case r.Method == http.MethodGet && r.URL.Path == "/v3/payments/pay_conc/pixQrCode":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"encodedImage": "img",
				"payload":      "pix-payload",
			})
		default:
			http.Error(w, "not found", http.StatusNotFound)
		}
	}))
	defer srv.Close()

	gw, err := asaasbilling.New(newTestClient(t, srv.URL, ""))
	if err != nil {
		t.Fatalf("New: %v", err)
	}

	var wg sync.WaitGroup
	for i := 0; i < 16; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			res, err := gw.CreateCheckout(context.Background(), billing.CheckoutRequest{
				CustomerID:  "cus_conc",
				AmountCents: 1000,
				Currency:    "BRL",
			})
			if err != nil || res.ExternalID != "pay_conc" {
				t.Errorf("concurrent CreateCheckout failed: res=%+v err=%v", res, err)
			}
		}()
	}
	wg.Wait()
}
