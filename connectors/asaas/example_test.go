package asaas_test

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"

	"github.com/promovaweb/go-sdk/connectors/asaas"
)

// ExampleNewClient demonstrates creating an Asaas client configured with an
// API key, application name, and concurrency cap, then fetching a customer.
func ExampleNewClient() {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"object":"customer","id":"cus_000000000001","name":"Maria Silva","cpfCnpj":"12345678909","personType":"FISICA","dateCreated":"2026-12-31"}`))
	}))
	defer srv.Close()

	client, err := asaas.NewClient(
		asaas.WithBaseURL(srv.URL+"/v3"),
		asaas.WithAuth(asaas.APIKeyAuth(asaas.NewSecret("$aact_hmlg_sandbox_key_example"))),
		asaas.WithEnvironment(asaas.Sandbox),
		asaas.WithApplicationName("my-billing-app/1.0"),
		asaas.WithMaxConcurrentGETs(asaas.DefaultMaxConcurrentGETs),
	)
	if err != nil {
		panic(err)
	}

	customer, _, err := client.Customers.Get(context.Background(), "cus_000000000001")
	if err != nil {
		panic(err)
	}
	fmt.Println(customer.Name, customer.PersonType)
	// Output: Maria Silva FISICA
}

// ExamplePaymentsService_Create_pix demonstrates creating a Pix charge and
// retrieving its copy-and-paste QR Code payload.
func ExamplePaymentsService_Create_pix() {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/v3/payments":
			_, _ = w.Write([]byte(`{"object":"payment","id":"pay_001","customer":"cus_001","billingType":"PIX","value":129.90,"dueDate":"2027-01-15","status":"PENDING"}`))
		case "/v3/payments/pay_001/pixQrCode":
			_, _ = w.Write([]byte(`{"encodedImage":"base64png","payload":"00020126330014BR.GOV.BCB.PIX","expirationDate":"2027-01-15 23:59:59"}`))
		}
	}))
	defer srv.Close()

	client, _ := asaas.NewClient(
		asaas.WithBaseURL(srv.URL+"/v3"),
		asaas.WithEnvironment(asaas.Sandbox),
		asaas.WithAuth(asaas.APIKeyAuth(asaas.NewSecret("$aact_hmlg_example"))),
	)
	amount, _ := asaas.NewMoney(12990, asaas.BRL)
	due, _ := asaas.ParseDate("2027-01-15")
	ref := "order-2027-001"

	pay, _, err := client.Payments.Create(context.Background(), asaas.PaymentCreate{
		Customer:          "cus_001",
		BillingType:       asaas.BillingTypePix,
		Value:             amount,
		DueDate:           due,
		ExternalReference: &ref,
	})
	if err != nil {
		panic(err)
	}
	qr, _, err := client.Payments.PixQRCode(context.Background(), pay.ID)
	if err != nil {
		panic(err)
	}
	fmt.Println(pay.ID, pay.Value.String(), qr.Payload)
	// Output: pay_001 129.90 00020126330014BR.GOV.BCB.PIX
}

// ExamplePaymentsService_Create_boleto demonstrates creating a bank slip
// (boleto) charge and fetching its digitable line.
func ExamplePaymentsService_Create_boleto() {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/v3/payments":
			_, _ = w.Write([]byte(`{"object":"payment","id":"pay_002","customer":"cus_001","billingType":"BOLETO","value":250.00,"dueDate":"2027-01-20","status":"PENDING"}`))
		case "/v3/payments/pay_002/identificationField":
			_, _ = w.Write([]byte(`{"identificationField":"23790000000000000000000000000000000000000000","nossoNumero":"123456","barCode":"23791234"}`))
		}
	}))
	defer srv.Close()

	client, _ := asaas.NewClient(
		asaas.WithBaseURL(srv.URL+"/v3"),
		asaas.WithEnvironment(asaas.Sandbox),
		asaas.WithAuth(asaas.APIKeyAuth(asaas.NewSecret("$aact_hmlg_example"))),
	)
	amount, _ := asaas.NewMoney(25000, asaas.BRL)
	due, _ := asaas.ParseDate("2027-01-20")

	pay, _, err := client.Payments.Create(context.Background(), asaas.PaymentCreate{
		Customer:    "cus_001",
		BillingType: asaas.BillingTypeBoleto,
		Value:       amount,
		DueDate:     due,
	})
	if err != nil {
		panic(err)
	}
	field, _, err := client.Payments.IdentificationField(context.Background(), pay.ID)
	if err != nil {
		panic(err)
	}
	fmt.Println(pay.ID, field.NossoNumero)
	// Output: pay_002 123456
}

// ExamplePaymentsService_CreateWithCreditCard demonstrates charging a
// previously tokenized credit card.
func ExamplePaymentsService_CreateWithCreditCard() {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"object":"payment","id":"pay_003","customer":"cus_001","billingType":"CREDIT_CARD","value":199.00,"dueDate":"2027-01-10","status":"CONFIRMED"}`))
	}))
	defer srv.Close()

	client, _ := asaas.NewClient(
		asaas.WithBaseURL(srv.URL+"/v3"),
		asaas.WithEnvironment(asaas.Sandbox),
		asaas.WithAuth(asaas.APIKeyAuth(asaas.NewSecret("$aact_hmlg_example"))),
	)
	amount, _ := asaas.NewMoney(19900, asaas.BRL)
	due, _ := asaas.ParseDate("2027-01-10")
	cardToken := "tok_credit_card_example"

	pay, _, err := client.Payments.CreateWithCreditCard(context.Background(), asaas.PaymentCreateWithCreditCard{
		Customer:        "cus_001",
		BillingType:     asaas.BillingTypeCreditCard,
		Value:           amount,
		DueDate:         due,
		CreditCardToken: &cardToken,
		RemoteIP:        "203.0.113.10",
	})
	if err != nil {
		panic(err)
	}
	fmt.Println(pay.ID, pay.Status)
	// Output: pay_003 CONFIRMED
}

// ExampleSubscriptionsService_Create demonstrates creating a monthly recurring
// subscription.
func ExampleSubscriptionsService_Create() {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"object":"subscription","id":"sub_001","customer":"cus_001","billingType":"PIX","value":99.90,"nextDueDate":"2027-02-01","cycle":"MONTHLY","status":"ACTIVE"}`))
	}))
	defer srv.Close()

	client, _ := asaas.NewClient(
		asaas.WithBaseURL(srv.URL+"/v3"),
		asaas.WithEnvironment(asaas.Sandbox),
		asaas.WithAuth(asaas.APIKeyAuth(asaas.NewSecret("$aact_hmlg_example"))),
	)
	amount, _ := asaas.NewMoney(9990, asaas.BRL)
	nextDue, _ := asaas.ParseDate("2027-02-01")

	sub, _, err := client.Subscriptions.Create(context.Background(), asaas.SubscriptionCreate{
		Customer:    "cus_001",
		BillingType: asaas.BillingTypePix,
		Value:       amount,
		NextDueDate: nextDue,
		Cycle:       asaas.SubscriptionCycleMonthly,
	})
	if err != nil {
		panic(err)
	}
	fmt.Println(sub.ID, sub.Cycle, sub.Status)
	// Output: sub_001 MONTHLY ACTIVE
}

// ExampleTransfersService_Create demonstrates initiating a Pix transfer.
func ExampleTransfersService_Create() {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"object":"transfer","id":"tr_001","value":50.00,"status":"PENDING","operationType":"PIX"}`))
	}))
	defer srv.Close()

	client, _ := asaas.NewClient(
		asaas.WithBaseURL(srv.URL+"/v3"),
		asaas.WithEnvironment(asaas.Sandbox),
		asaas.WithAuth(asaas.APIKeyAuth(asaas.NewSecret("$aact_hmlg_example"))),
	)
	amount, _ := asaas.NewMoney(5000, asaas.BRL)
	pixKey := "financeiro@example.com"
	keyType := asaas.PixKeyTypeEmail

	tr, _, err := client.Transfers.Create(context.Background(), asaas.TransferCreate{
		Value:             amount,
		PixAddressKey:     &pixKey,
		PixAddressKeyType: &keyType,
	})
	if err != nil {
		panic(err)
	}
	fmt.Println(tr.ID, tr.OperationType, tr.Status)
	// Output: tr_001 PIX PENDING
}

// ExampleNewWebhookVerifier demonstrates verifying an incoming Asaas webhook
// request using the asaas-access-token header and decoding the typed payment.
func ExampleNewWebhookVerifier() {
	secret := asaas.NewSecret("whsec_example_token_32_characters_long")
	verifier, err := asaas.NewWebhookVerifier(secret)
	if err != nil {
		panic(err)
	}

	headers := make(http.Header)
	headers.Set(asaas.WebhookTokenHeader, secret.Reveal())
	payload := []byte(`{"id":"evt_001","event":"PAYMENT_RECEIVED","dateCreated":"2026-12-31 10:00:00","payment":{"id":"pay_001","value":129.90}}`)

	event, err := verifier.Parse(payload, headers)
	if err != nil {
		panic(err)
	}
	if event.Event == asaas.WebhookEventPaymentReceived {
		payment, err := event.Payment()
		if err != nil {
			panic(err)
		}
		fmt.Println(event.ID, event.Event, payment.ID, payment.Value.String())
	}
	// Output: evt_001 PAYMENT_RECEIVED pay_001 129.90
}
