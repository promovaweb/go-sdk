package asaastest_test

import (
	"bytes"
	"context"
	"errors"
	"net/http"
	"testing"
	"time"

	"github.com/promovaweb/go-sdk/connectors/asaas"
	"github.com/promovaweb/go-sdk/connectors/asaas/asaastest"
)

// TestServerCustomersAndWebhook verifies the fake server's in-memory customer
// routes (Create, Get, List with filters, Update, Delete, Restore,
// ListNotifications), auth checks, custom handler overrides, request
// recording, and webhook header helper.
func TestServerCustomersAndWebhook(t *testing.T) {
	t.Parallel()

	srv := asaastest.NewServer(t,
		asaastest.WithAPIKey("sandbox_key_example"),
		asaastest.WithCustomers(asaas.Customer{
			ID:                "cus_000000000001",
			Name:              "Joao Souza",
			Email:             "joao@example.com",
			CPFCNPJ:           "12345678909",
			ExternalReference: "ref-1",
		}),
		asaastest.WithNotifications("cus_000000000001",
			asaas.CustomerNotification{
				ID:       "not_1",
				Customer: "cus_000000000001",
				Enabled:  true,
				Event:    asaas.NotificationEventPaymentCreated,
			},
		),
	)

	client, err := srv.Client()
	if err != nil {
		t.Fatalf("Client: %v", err)
	}
	ctx := context.Background()

	// Create with all optional fields.
	created, _, err := client.Customers.Create(ctx, asaas.CustomerCreate{
		Name:                 "Empresa Exemplo Ltda",
		CPFCNPJ:              "12345678000199",
		Email:                new("financeiro@example.com"),
		Phone:                new("1130001000"),
		MobilePhone:          new("11999990000"),
		Address:              new("Av. Paulista"),
		AddressNumber:        new("100"),
		Complement:           new("Sala 10"),
		Province:             new("Bela Vista"),
		PostalCode:           new("01310100"),
		ExternalReference:    new("ref-2"),
		NotificationDisabled: new(true),
		AdditionalEmails:     new("copia@example.com"),
		Observations:         new("Cliente VIP"),
		ForeignCustomer:      new(false),
	})
	if err != nil || created.PersonType != asaas.PersonTypeCompany {
		t.Fatalf("Create = (%+v, %v)", created, err)
	}

	// Create missing required fields fails locally before hitting the server.
	if _, _, createErr := client.Customers.Create(ctx, asaas.CustomerCreate{Name: "", CPFCNPJ: "123"}); createErr == nil {
		t.Fatal("Create missing name = nil, want local validation error")
	}
	if _, _, createErr := client.Customers.Create(ctx, asaas.CustomerCreate{Name: "Ana", CPFCNPJ: ""}); createErr == nil {
		t.Fatal("Create missing cpfCnpj = nil, want local validation error")
	}

	// Get existing and missing.
	got, _, err := client.Customers.Get(ctx, "cus_000000000001")
	if err != nil || got.Name != "Joao Souza" {
		t.Fatalf("Get = (%+v, %v)", got, err)
	}
	if _, _, getErr := client.Customers.Get(ctx, "cus_missing"); !errors.Is(getErr, asaas.ErrNotFound) {
		t.Fatalf("Get missing err = %v, want ErrNotFound", getErr)
	}

	// List with filters.
	page, _, err := client.Customers.List(ctx, asaas.CustomerListOptions{
		ListOptions:       asaas.ListOptions{Limit: 10, Offset: 0},
		Name:              "Joao",
		Email:             "joao@example.com",
		CPFCNPJ:           "12345678909",
		ExternalReference: "ref-1",
	})
	if err != nil || len(page.Data) != 1 {
		t.Fatalf("List filtered = (%+v, %v)", page, err)
	}

	// Update all optional fields and missing ID.
	updated, _, err := client.Customers.Update(ctx, created.ID, asaas.CustomerUpdate{
		Name:                 new("Empresa Atualizada"),
		CPFCNPJ:              new("12345678000199"),
		Email:                new("novo@example.com"),
		Phone:                new("1130002000"),
		MobilePhone:          new("11988880000"),
		Address:              new("Rua Augusta"),
		AddressNumber:        new("200"),
		Complement:           new("Andar 2"),
		Province:             new("Consolacao"),
		PostalCode:           new("01304000"),
		ExternalReference:    new("ref-2b"),
		NotificationDisabled: new(false),
		AdditionalEmails:     new("outro@example.com"),
		Observations:         new("Atualizado"),
		ForeignCustomer:      new(true),
	})
	if err != nil || updated.Name != "Empresa Atualizada" {
		t.Fatalf("Update = (%+v, %v)", updated, err)
	}
	if _, _, updErr := client.Customers.Update(ctx, "cus_missing", asaas.CustomerUpdate{Name: new("X")}); !errors.Is(updErr, asaas.ErrNotFound) {
		t.Fatalf("Update missing err = %v, want ErrNotFound", updErr)
	}

	// Delete & Restore (including missing IDs).
	delRes, _, err := client.Customers.Delete(ctx, created.ID)
	if err != nil || !delRes.Deleted {
		t.Fatalf("Delete = (%+v, %v)", delRes, err)
	}
	if _, _, delErr := client.Customers.Delete(ctx, "cus_missing"); !errors.Is(delErr, asaas.ErrNotFound) {
		t.Fatalf("Delete missing err = %v, want ErrNotFound", delErr)
	}
	restored, _, err := client.Customers.Restore(ctx, created.ID)
	if err != nil || restored.Deleted {
		t.Fatalf("Restore = (%+v, %v)", restored, err)
	}
	if _, _, restErr := client.Customers.Restore(ctx, "cus_missing"); !errors.Is(restErr, asaas.ErrNotFound) {
		t.Fatalf("Restore missing err = %v, want ErrNotFound", restErr)
	}

	// Notifications (existing and missing customer).
	notifs, _, err := client.Customers.ListNotifications(ctx, "cus_000000000001", asaas.ListOptions{Limit: 10, Offset: 0})
	if err != nil || len(notifs.Data) != 1 {
		t.Fatalf("ListNotifications = (%+v, %v)", notifs, err)
	}
	if _, _, notifErr := client.Customers.ListNotifications(ctx, "cus_missing", asaas.ListOptions{}); !errors.Is(notifErr, asaas.ErrNotFound) {
		t.Fatalf("ListNotifications missing err = %v, want ErrNotFound", notifErr)
	}

	// Wrong API key must fail with 401.
	badClient, err := srv.Client(asaas.WithAuth(asaas.APIKeyAuth(asaas.NewSecret("wrong_key"))))
	if err != nil {
		t.Fatalf("badClient: %v", err)
	}
	if _, _, authErr := badClient.Customers.Get(ctx, "cus_000000000001"); !errors.Is(authErr, asaas.ErrUnauthorized) {
		t.Fatalf("wrong key err = %v, want ErrUnauthorized", authErr)
	}

	// Custom handler overrides default route.
	srv.Handle("/v3/customers/cus_custom", http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusTooManyRequests)
	}))
	if _, _, rlErr := client.Customers.Get(ctx, "cus_custom"); !errors.Is(rlErr, asaas.ErrRateLimited) {
		t.Fatalf("custom handler err = %v, want ErrRateLimited", rlErr)
	}

	if len(srv.Requests()) == 0 {
		t.Fatal("expected recorded requests")
	}

	// WebhookHeaders produces a header accepted by WebhookVerifier.
	token := asaas.NewSecret("whsec_example_token_1234567890123456")
	v, err := asaas.NewWebhookVerifier(token)
	if err != nil {
		t.Fatalf("NewWebhookVerifier: %v", err)
	}
	ev, err := v.Parse([]byte(`{"id":"evt_1","event":"PAYMENT_RECEIVED"}`), asaastest.WebhookHeaders(token.Reveal()))
	if err != nil || ev.Event != "PAYMENT_RECEIVED" {
		t.Fatalf("Parse = (%+v, %v)", ev, err)
	}
}

// TestRateLimitHelpers verifies asaastest.WithRateLimit and
// asaastest.WriteRateLimitHeaders.
func TestRateLimitHelpers(t *testing.T) {
	t.Parallel()

	srv := asaastest.NewServer(t,
		asaastest.WithRateLimit(asaas.RateLimit{
			Limit:     100,
			Remaining: 42,
			Reset:     30 * time.Second,
		}),
		asaastest.WithCustomers(asaas.Customer{ID: "cus_rl", Name: "Maria", CPFCNPJ: "12345678909"}),
	)
	client, err := srv.Client()
	if err != nil {
		t.Fatalf("Client: %v", err)
	}

	_, resp, err := client.Customers.Get(context.Background(), "cus_rl")
	if err != nil {
		t.Fatalf("Get: %v", err)
	}
	if !resp.RateLimit.Present || resp.RateLimit.Limit != 100 || resp.RateLimit.Remaining != 42 || resp.RateLimit.Reset != 30*time.Second {
		t.Fatalf("RateLimit = %+v", resp.RateLimit)
	}
}

// TestWriteErrorsHelper verifies asaastest.WriteErrors emits multi-item Asaas
// errors[] payloads parsed by APIError.
func TestWriteErrorsHelper(t *testing.T) {
	t.Parallel()

	srv := asaastest.NewServer(t)
	srv.Handle("/v3/customers/cus_err", http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		asaastest.WriteErrors(w, http.StatusBadRequest,
			asaas.ErrorItem{Code: "invalid_value", Description: "O campo value deve ser informado"},
			asaas.ErrorItem{Code: "invalid_dueDate", Description: "A data de vencimento nao pode ser inferior a hoje"},
		)
	}))
	client, err := srv.Client()
	if err != nil {
		t.Fatalf("Client: %v", err)
	}

	_, _, err = client.Customers.Get(context.Background(), "cus_err")
	var apiErr *asaas.APIError
	if !errors.Is(err, asaas.ErrBadRequest) || !errors.As(err, &apiErr) {
		t.Fatalf("err = %v, want *APIError matching ErrBadRequest", err)
	}
	if len(apiErr.Errors) != 2 || !apiErr.HasCode("invalid_dueDate") {
		t.Fatalf("apiErr.Errors = %+v", apiErr.Errors)
	}
}

// TestServerPaymentsLifecycle verifies the fake server's in-memory payment
// flow: create, get, list, receive in cash, refund, and delete.
func TestServerPaymentsLifecycle(t *testing.T) {
	t.Parallel()

	due, err := asaas.ParseDate("2026-08-15")
	if err != nil {
		t.Fatalf("ParseDate: %v", err)
	}
	val, err := asaas.NewMoney(19990, asaas.BRL)
	if err != nil {
		t.Fatalf("NewMoney: %v", err)
	}

	srv := asaastest.NewServer(t,
		asaastest.WithPayments(asaas.Payment{
			ID:          "pay_seed_1",
			Customer:    "cus_seed",
			BillingType: asaas.BillingTypeBoleto,
			Value:       val,
			DueDate:     due,
			Status:      asaas.PaymentStatusPending,
		}),
	)
	client, err := srv.Client()
	if err != nil {
		t.Fatalf("Client: %v", err)
	}
	ctx := context.Background()

	// Create.
	created, _, err := client.Payments.Create(ctx, asaas.PaymentCreate{
		Customer:          "cus_001",
		BillingType:       asaas.BillingTypePix,
		Value:             val,
		DueDate:           due,
		Description:       new("Plano mensal"),
		ExternalReference: new("order-42"),
		PostalService:     new(false),
	})
	if err != nil || created.ID == "" || created.Status != asaas.PaymentStatusPending {
		t.Fatalf("Create = (%+v, %v)", created, err)
	}

	// Get.
	got, _, err := client.Payments.Get(ctx, created.ID)
	if err != nil || got.ExternalReference != "order-42" {
		t.Fatalf("Get = (%+v, %v)", got, err)
	}

	// List.
	page, _, err := client.Payments.List(ctx, asaas.PaymentListOptions{
		Customer:          "cus_001",
		BillingType:       asaas.BillingTypePix,
		Status:            asaas.PaymentStatusPending,
		ExternalReference: "order-42",
	})
	if err != nil || page.TotalCount != 1 || page.Data[0].ID != created.ID {
		t.Fatalf("List = (%+v, %v)", page, err)
	}

	// Receive in cash.
	received, _, err := client.Payments.ReceiveInCash(ctx, created.ID, asaas.PaymentReceiveInCash{
		PaymentDate:    &due,
		Value:          &val,
		NotifyCustomer: new(false),
	})
	if err != nil || received.Status != asaas.PaymentStatusReceivedInCash {
		t.Fatalf("ReceiveInCash = (%+v, %v)", received, err)
	}

	// Refund.
	refunded, _, err := client.Payments.Refund(ctx, created.ID, asaas.PaymentRefundRequest{
		Description: new("Solicitado pelo cliente"),
	})
	if err != nil || refunded.Status != asaas.PaymentStatusRefunded || len(refunded.Refunds) != 1 {
		t.Fatalf("Refund = (%+v, %v)", refunded, err)
	}

	// Delete.
	del, _, err := client.Payments.Delete(ctx, "pay_seed_1")
	if err != nil || !del.Deleted {
		t.Fatalf("Delete = (%+v, %v)", del, err)
	}

	// Error paths: missing payment IDs and invalid creation payloads.
	if _, _, err := client.Payments.Get(ctx, "pay_missing"); !errors.Is(err, asaas.ErrNotFound) {
		t.Fatalf("Get missing err = %v, want ErrNotFound", err)
	}
	if _, _, err := client.Payments.Delete(ctx, "pay_missing"); !errors.Is(err, asaas.ErrNotFound) {
		t.Fatalf("Delete missing err = %v, want ErrNotFound", err)
	}
	if _, _, err := client.Payments.ReceiveInCash(ctx, "pay_missing", asaas.PaymentReceiveInCash{}); !errors.Is(err, asaas.ErrNotFound) {
		t.Fatalf("ReceiveInCash missing err = %v, want ErrNotFound", err)
	}
	if _, _, err := client.Payments.Refund(ctx, "pay_missing", asaas.PaymentRefundRequest{}); !errors.Is(err, asaas.ErrNotFound) {
		t.Fatalf("Refund missing err = %v, want ErrNotFound", err)
	}
	if _, _, err := client.Payments.Create(ctx, asaas.PaymentCreate{Customer: "", BillingType: asaas.BillingTypePix, Value: val, DueDate: due}); err == nil {
		t.Fatal("Create missing customer = nil, want local validation error")
	}
	if _, _, err := client.Payments.Create(ctx, asaas.PaymentCreate{Customer: "cus_1", BillingType: "", Value: val, DueDate: due}); err == nil {
		t.Fatal("Create missing billingType = nil, want local validation error")
	}
	if _, _, err := client.Payments.Create(ctx, asaas.PaymentCreate{Customer: "cus_1", BillingType: asaas.BillingTypePix, Value: val}); err == nil {
		t.Fatal("Create missing dueDate = nil, want local validation error")
	}
}

// TestServerSubscriptionsAndTransfers verifies the fake server's in-memory
// subscription and transfer lifecycles.
func TestServerSubscriptionsAndTransfers(t *testing.T) {
	t.Parallel()

	due, _ := asaas.ParseDate("2026-09-01")
	val, _ := asaas.NewMoney(9990, asaas.BRL)
	srv := asaastest.NewServer(t,
		asaastest.WithSubscriptions(asaas.Subscription{ID: "sub_seed", Customer: "cus_1", Value: val, Status: asaas.SubscriptionStatusActive}),
		asaastest.WithTransfers(asaas.Transfer{ID: "tr_seed", Value: val, Status: asaas.TransferStatusDone}),
	)
	client, err := srv.Client()
	if err != nil {
		t.Fatalf("Client: %v", err)
	}
	ctx := context.Background()

	// Subscription flow: create, get, list, update, delete.
	sub, _, err := client.Subscriptions.Create(ctx, asaas.SubscriptionCreate{
		Customer:    "cus_1",
		BillingType: asaas.BillingTypePix,
		Value:       val,
		NextDueDate: due,
		Cycle:       asaas.SubscriptionCycleMonthly,
		Description: new("Plano mensal"),
	})
	if err != nil || sub.ID == "" {
		t.Fatalf("Subscriptions.Create: %+v %v", sub, err)
	}
	if got, _, gErr := client.Subscriptions.Get(ctx, sub.ID); gErr != nil || got.ID != sub.ID {
		t.Fatalf("Subscriptions.Get: %+v %v", got, gErr)
	}
	if page, _, lErr := client.Subscriptions.List(ctx, asaas.SubscriptionListOptions{Customer: "cus_1"}); lErr != nil || page.TotalCount != 2 {
		t.Fatalf("Subscriptions.List: %+v %v", page, lErr)
	}
	inactive := asaas.SubscriptionStatusInactive
	if upd, _, uErr := client.Subscriptions.Update(ctx, sub.ID, asaas.SubscriptionUpdate{Status: &inactive}); uErr != nil || upd.Status != asaas.SubscriptionStatusInactive {
		t.Fatalf("Subscriptions.Update: %+v %v", upd, uErr)
	}
	if del, _, dErr := client.Subscriptions.Delete(ctx, sub.ID); dErr != nil || !del.Deleted {
		t.Fatalf("Subscriptions.Delete: %+v %v", del, dErr)
	}

	// Transfer flow: create, get, list, cancel.
	tr, _, err := client.Transfers.Create(ctx, asaas.TransferCreate{
		Value:             val,
		PixAddressKey:     new("dest@example.com"),
		ExternalReference: new("tr-ref-1"),
	})
	if err != nil || tr.ID == "" {
		t.Fatalf("Transfers.Create: %+v %v", tr, err)
	}
	if got, _, gErr := client.Transfers.Get(ctx, tr.ID); gErr != nil || got.ExternalReference != "tr-ref-1" {
		t.Fatalf("Transfers.Get: %+v %v", got, gErr)
	}
	if page, _, lErr := client.Transfers.List(ctx, asaas.TransferListOptions{}); lErr != nil || page.TotalCount != 2 {
		t.Fatalf("Transfers.List: %+v %v", page, lErr)
	}
	if canceled, _, cErr := client.Transfers.Cancel(ctx, tr.ID); cErr != nil || canceled.Status != asaas.TransferStatusCancelled {
		t.Fatalf("Transfers.Cancel: %+v %v", canceled, cErr)
	}

	// Missing IDs return 404.
	if _, _, err := client.Subscriptions.Get(ctx, "sub_missing"); !errors.Is(err, asaas.ErrNotFound) {
		t.Fatalf("Subscriptions.Get missing = %v", err)
	}
	if _, _, err := client.Subscriptions.Update(ctx, "sub_missing", asaas.SubscriptionUpdate{}); !errors.Is(err, asaas.ErrNotFound) {
		t.Fatalf("Subscriptions.Update missing = %v", err)
	}
	if _, _, err := client.Subscriptions.Delete(ctx, "sub_missing"); !errors.Is(err, asaas.ErrNotFound) {
		t.Fatalf("Subscriptions.Delete missing = %v", err)
	}
	if _, _, err := client.Transfers.Get(ctx, "tr_missing"); !errors.Is(err, asaas.ErrNotFound) {
		t.Fatalf("Transfers.Get missing = %v", err)
	}
	if _, _, err := client.Transfers.Cancel(ctx, "tr_missing"); !errors.Is(err, asaas.ErrNotFound) {
		t.Fatalf("Transfers.Cancel missing = %v", err)
	}
}

// TestServerRejectsInvalidPayloads proves that the fake server rejects
// malformed or invalid requests that the real Asaas API rejects.
func TestServerRejectsInvalidPayloads(t *testing.T) {
	t.Parallel()

	val, err := asaas.NewMoney(10000, asaas.BRL)
	if err != nil {
		t.Fatalf("NewMoney: %v", err)
	}
	due, err := asaas.ParseDate("2027-01-15")
	if err != nil {
		t.Fatalf("ParseDate: %v", err)
	}

	srv := asaastest.NewServer(t,
		asaastest.WithCustomers(asaas.Customer{ID: "cus_1", Name: "Ana", CPFCNPJ: "11144477735"}),
		asaastest.WithPayments(asaas.Payment{
			ID:          "pay_1",
			Customer:    "cus_1",
			BillingType: asaas.BillingTypePix,
			Value:       val,
			DueDate:     due,
			Status:      asaas.PaymentStatusReceived,
		}),
	)

	hc := &http.Client{}
	postJSON := func(path, body string) int {
		t.Helper()
		req, reqErr := http.NewRequestWithContext(context.Background(), http.MethodPost, srv.URL()+path, bytes.NewBufferString(body))
		if reqErr != nil {
			t.Fatalf("NewRequest POST %s: %v", path, reqErr)
		}
		req.Header.Set("Content-Type", "application/json")
		resp, doErr := hc.Do(req)
		if doErr != nil {
			t.Fatalf("POST %s: %v", path, doErr)
		}
		defer func() { _ = resp.Body.Close() }()
		return resp.StatusCode
	}
	get := func(path string) int {
		t.Helper()
		req, reqErr := http.NewRequestWithContext(context.Background(), http.MethodGet, srv.URL()+path, nil)
		if reqErr != nil {
			t.Fatalf("NewRequest GET %s: %v", path, reqErr)
		}
		resp, doErr := hc.Do(req)
		if doErr != nil {
			t.Fatalf("GET %s: %v", path, doErr)
		}
		defer func() { _ = resp.Body.Close() }()
		return resp.StatusCode
	}

	cases := []struct {
		name string
		code int
	}{
		{"payment invalid billingType", postJSON("/payments", `{"customer":"cus_1","billingType":"BITCOIN","value":100.00,"dueDate":"2027-01-15"}`)},
		{"refund negative value", postJSON("/payments/pay_1/refund", `{"value":-10.00}`)},
		{"refund exceeding payment value", postJSON("/payments/pay_1/refund", `{"value":500.00}`)},
		{"receiveInCash zero value", postJSON("/payments/pay_1/receiveInCash", `{"value":0}`)},
		{"subscription missing required fields", postJSON("/subscriptions", `{}`)},
		{"subscription zero value", postJSON("/subscriptions", `{"customer":"cus_1","billingType":"PIX","value":0,"nextDueDate":"2027-01-15","cycle":"MONTHLY"}`)},
		{"transfer zero value", postJSON("/transfers", `{"value":0,"pixAddressKey":"pix@example.com"}`)},
		{"transfer external missing destination", postJSON("/transfers", `{"value":50.00}`)},
		{"transfer internal missing walletId", postJSON("/transfers/", `{"value":50.00}`)},
		{"subscriptions invalid limit", get("/subscriptions?limit=500")},
		{"subscriptions negative offset", get("/subscriptions?offset=-1")},
		{"transfers invalid limit", get("/transfers?limit=0")},
		{"notifications invalid limit", get("/customers/cus_1/notifications?limit=200")},
	}

	for _, tc := range cases {
		if tc.code != http.StatusBadRequest {
			t.Errorf("%s: got status %d, want 400", tc.name, tc.code)
		}
	}
}
