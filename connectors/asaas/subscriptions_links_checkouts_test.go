package asaas_test

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/promovaweb/go-sdk/connectors/asaas"
)

// sampleSubscriptionJSON is a representative Asaas SubscriptionGetResponseDTO payload.
const sampleSubscriptionJSON = `{
  "object": "subscription",
  "id": "sub_000000000001",
  "dateCreated": "2026-03-10",
  "customer": "cus_G7Dvo4iphUNk",
  "billingType": "PIX",
  "value": 99.90,
  "nextDueDate": "2026-07-10",
  "cycle": "MONTHLY",
  "description": "Plano Pro",
  "status": "ACTIVE",
  "deleted": false,
  "externalReference": "sub-ref-1"
}`

// TestSubscriptionsAllOperations verifies all 14 Assinaturas endpoints,
// including credit-card creation with trailing slash, streaming PDF payment
// book download, invoice settings CRUD, and invoice listing.
func TestSubscriptionsAllOperations(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	pdfBytes := []byte("%PDF-1.4\n%sub-book\n%%EOF\n")

	var ccWireBody []byte
	var gotBookQuery string
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		switch r.Method + " " + r.URL.Path {
		case "GET /v3/subscriptions":
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"object":"list","hasMore":false,"totalCount":1,"limit":10,"offset":0,"data":[` + sampleSubscriptionJSON + `]}`))
		case "POST /v3/subscriptions",
			"GET /v3/subscriptions/sub_1",
			"PUT /v3/subscriptions/sub_1":
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(sampleSubscriptionJSON))
		case "POST /v3/subscriptions/", "POST /v3/subscriptions/sub_1/updateCreditCard":
			ccWireBody, _ = io.ReadAll(r.Body)
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(sampleSubscriptionJSON))
		case "DELETE /v3/subscriptions/sub_1", "DELETE /v3/subscriptions/sub_1/invoiceSettings":
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"id":"sub_1","deleted":true}`))
		case "GET /v3/subscriptions/sub_1/payments":
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"object":"list","hasMore":false,"totalCount":1,"limit":10,"offset":0,"data":[` + samplePaymentJSON + `]}`))
		case "GET /v3/subscriptions/sub_1/paymentBook":
			gotBookQuery = r.URL.RawQuery
			w.Header().Set("Content-Type", "application/pdf")
			w.Header().Set("Content-Length", strconv.Itoa(len(pdfBytes)))
			_, _ = w.Write(pdfBytes)
		case "GET /v3/subscriptions/sub_1/invoices":
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"object":"list","hasMore":false,"totalCount":1,"limit":10,"offset":0,"data":[{"object":"invoice","id":"inv_1","status":"AUTHORIZED","value":99.90,"effectiveDate":"2026-07-10"}]}`))
		case "GET /v3/subscriptions/sub_1/invoiceSettings",
			"POST /v3/subscriptions/sub_1/invoiceSettings",
			"PUT /v3/subscriptions/sub_1/invoiceSettings":
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"municipalServiceCode":"1.01","municipalServiceName":"SaaS","receivedOnly":true,"taxes":{"retainIss":false,"iss":2.5,"cofins":3,"csll":1,"inss":0,"ir":1.5,"pis":0.65}}`))
		default:
			http.NotFound(w, r)
		}
	})

	sub, _, err := c.Subscriptions.Create(ctx, asaas.SubscriptionCreate{
		Customer:    "cus_G7Dvo4iphUNk",
		BillingType: asaas.BillingTypePix,
		Value:       mustBRL(t, 9990),
		NextDueDate: mustDate(t, "2026-07-10"),
		Cycle:       asaas.SubscriptionCycleMonthly,
	})
	if err != nil || sub.ID != "sub_000000000001" {
		t.Fatalf("Create: %+v %v", sub, err)
	}

	subCC := asaas.SubscriptionCreateWithCreditCard{
		Customer:        "cus_G7Dvo4iphUNk",
		BillingType:     asaas.BillingTypeCreditCard,
		Value:           mustBRL(t, 9990),
		NextDueDate:     mustDate(t, "2026-07-10"),
		Cycle:           asaas.SubscriptionCycleMonthly,
		CreditCardToken: new("tok_sub_secret_1"),
		RemoteIP:        "198.51.100.1",
	}
	if redJSON, _ := json.Marshal(subCC); strings.Contains(string(redJSON), "tok_sub_secret_1") {
		t.Fatalf("SubscriptionCreateWithCreditCard leaked token in JSON: %s", redJSON)
	}
	if _, _, ccErr := c.Subscriptions.CreateWithCreditCard(ctx, subCC); ccErr != nil {
		t.Fatalf("CreateWithCreditCard: %v", ccErr)
	}
	if !strings.Contains(string(ccWireBody), "tok_sub_secret_1") {
		t.Fatalf("CreateWithCreditCard wire missing real token: %s", ccWireBody)
	}

	if got, _, getErr := c.Subscriptions.Get(ctx, "sub_1"); getErr != nil || got.ID == "" {
		t.Fatalf("Get: %+v %v", got, getErr)
	}

	subCount := 0
	for item, iterErr := range c.Subscriptions.All(ctx, asaas.SubscriptionListOptions{
		Customer:       "cus_G7Dvo4iphUNk",
		Status:         asaas.SubscriptionStatusActive,
		IncludeDeleted: new(false),
	}) {
		if iterErr != nil || item.ID == "" {
			t.Fatalf("All: %+v %v", item, iterErr)
		}
		subCount++
	}
	if subCount != 1 {
		t.Fatalf("All count = %d, want 1", subCount)
	}

	st := asaas.SubscriptionStatusInactive
	if _, _, updErr := c.Subscriptions.Update(ctx, "sub_1", asaas.SubscriptionUpdate{Status: &st, UpdatePendingPayments: new(true)}); updErr != nil {
		t.Fatalf("Update: %v", updErr)
	}
	if _, _, updCCErr := c.Subscriptions.UpdateCreditCard(ctx, "sub_1", asaas.SubscriptionUpdateCreditCard{
		CreditCardToken: new("tok_sub_new_2"),
		RemoteIP:        "198.51.100.2",
	}); updCCErr != nil || !strings.Contains(string(ccWireBody), "tok_sub_new_2") {
		t.Fatalf("UpdateCreditCard: %v", updCCErr)
	}

	payCount := 0
	for p, iterErr := range c.Subscriptions.AllPayments(ctx, "sub_1", asaas.SubscriptionListPaymentsOptions{Status: asaas.PaymentStatusPending}) {
		if iterErr != nil || p.ID == "" {
			t.Fatalf("AllPayments: %+v %v", p, iterErr)
		}
		payCount++
	}
	if payCount != 1 {
		t.Fatalf("AllPayments count = %d, want 1", payCount)
	}

	var pdfBuf bytes.Buffer
	if _, _, pbErr := c.Subscriptions.PaymentBook(ctx, "sub_1", asaas.SubscriptionPaymentBookOptions{Month: 7, Year: 2026, Sort: "dueDate", Order: "asc"}, &pdfBuf); pbErr != nil || !bytes.Equal(pdfBuf.Bytes(), pdfBytes) {
		t.Fatalf("PaymentBook: %v", pbErr)
	}
	if !strings.Contains(gotBookQuery, "month=7") || !strings.Contains(gotBookQuery, "year=2026") {
		t.Fatalf("PaymentBook query = %q", gotBookQuery)
	}
	dest := filepath.Join(t.TempDir(), "sub-book.pdf")
	if _, _, saveErr := c.Subscriptions.SavePaymentBook(ctx, "sub_1", asaas.SubscriptionPaymentBookOptions{}, dest); saveErr != nil {
		t.Fatalf("SavePaymentBook: %v", saveErr)
	}
	if b, readErr := os.ReadFile(dest); readErr != nil || !bytes.Equal(b, pdfBytes) {
		t.Fatalf("saved subscription PDF mismatch: %v", readErr)
	}

	invCount := 0
	for inv, iterErr := range c.Subscriptions.AllInvoices(ctx, "sub_1", asaas.SubscriptionListInvoicesOptions{
		EffectiveDateFrom: mustDate(t, "2026-07-01"),
		EffectiveDateTo:   mustDate(t, "2026-07-31"),
		Status:            asaas.InvoiceStatusAuthorized,
	}) {
		if iterErr != nil || inv.ID != "inv_1" {
			t.Fatalf("AllInvoices: %+v %v", inv, iterErr)
		}
		invCount++
	}
	if invCount != 1 {
		t.Fatalf("AllInvoices count = %d, want 1", invCount)
	}

	taxes := &asaas.SubscriptionInvoiceTaxesInput{
		ISS: mustDecimal(t, "2.5"), COFINS: mustDecimal(t, "3"), CSLL: mustDecimal(t, "1"),
		INSS: mustDecimal(t, "0"), IR: mustDecimal(t, "1.5"), PIS: mustDecimal(t, "0.65"),
	}
	if cfg, _, cfgErr := c.Subscriptions.CreateInvoiceSettings(ctx, "sub_1", asaas.SubscriptionInvoiceSettingsCreate{Taxes: taxes}); cfgErr != nil || cfg.Taxes.PIS.String() != "0.65" {
		t.Fatalf("CreateInvoiceSettings: %+v %v", cfg, cfgErr)
	}
	if _, _, cfgErr := c.Subscriptions.GetInvoiceSettings(ctx, "sub_1"); cfgErr != nil {
		t.Fatalf("GetInvoiceSettings: %v", cfgErr)
	}
	if _, _, cfgErr := c.Subscriptions.UpdateInvoiceSettings(ctx, "sub_1", asaas.SubscriptionInvoiceSettingsUpdate{Taxes: taxes}); cfgErr != nil {
		t.Fatalf("UpdateInvoiceSettings: %v", cfgErr)
	}
	if del, _, delErr := c.Subscriptions.DeleteInvoiceSettings(ctx, "sub_1"); delErr != nil || !del.Deleted {
		t.Fatalf("DeleteInvoiceSettings: %+v %v", del, delErr)
	}
	if del, _, delErr := c.Subscriptions.Delete(ctx, "sub_1"); delErr != nil || !del.Deleted {
		t.Fatalf("Delete: %+v %v", del, delErr)
	}
}

// TestPaymentLinksAndCheckoutsAllOperations verifies all 11 Link de pagamentos
// endpoints (including multipart image upload) and both Checkout endpoints.
func TestPaymentLinksAndCheckoutsAllOperations(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	linkJSON := `{"id":"pl_1","name":"Curso Go","value":199.90,"active":true,"chargeType":"DETACHED","url":"https://www.asaas.com/c/pl_1","billingType":"PIX"}`
	imgJSON := `{"id":"img_1","main":true,"image":{"originalName":"capa.png","size":10,"extension":"png"}}`
	chkJSON := `{"id":"chk_1","link":"https://checkout.asaas.com/chk_1","status":"ACTIVE","billingTypes":["PIX"],"chargeTypes":["DETACHED"]}`

	var chkWireBody []byte
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.Method + " " + r.URL.Path {
		case "GET /v3/paymentLinks":
			_, _ = w.Write([]byte(`{"object":"list","hasMore":false,"totalCount":1,"limit":10,"offset":0,"data":[` + linkJSON + `]}`))
		case "POST /v3/paymentLinks",
			"GET /v3/paymentLinks/pl_1",
			"PUT /v3/paymentLinks/pl_1",
			"POST /v3/paymentLinks/pl_1/restore":
			_, _ = w.Write([]byte(linkJSON))
		case "DELETE /v3/paymentLinks/pl_1", "DELETE /v3/paymentLinks/pl_1/images/img_1":
			_, _ = w.Write([]byte(`{"id":"pl_1","deleted":true}`))
		case "GET /v3/paymentLinks/pl_1/images":
			_, _ = w.Write([]byte(`{"object":"list","hasMore":false,"totalCount":1,"limit":10,"offset":0,"data":[` + imgJSON + `]}`))
		case "POST /v3/paymentLinks/pl_1/images",
			"GET /v3/paymentLinks/pl_1/images/img_1",
			"PUT /v3/paymentLinks/pl_1/images/img_1/setAsMain":
			_, _ = w.Write([]byte(imgJSON))
		case "POST /v3/checkouts":
			chkWireBody, _ = io.ReadAll(r.Body)
			_, _ = w.Write([]byte(chkJSON))
		case "POST /v3/checkouts/chk_1/cancel":
			_, _ = w.Write([]byte(`{"id":"chk_1","status":"CANCELED"}`))
		default:
			http.NotFound(w, r)
		}
	})

	val := mustBRL(t, 19990)
	pl, _, err := c.PaymentLinks.Create(ctx, asaas.PaymentLinkCreate{
		Name:        "Curso Go",
		BillingType: asaas.BillingTypePix,
		ChargeType:  asaas.ChargeTypeDetached,
		Value:       &val,
	})
	if err != nil || pl.ID != "pl_1" {
		t.Fatalf("PaymentLinks.Create: %+v %v", pl, err)
	}
	if _, _, getErr := c.PaymentLinks.Get(ctx, "pl_1"); getErr != nil {
		t.Fatalf("PaymentLinks.Get: %v", getErr)
	}
	plCount := 0
	for item, iterErr := range c.PaymentLinks.All(ctx, asaas.PaymentLinkListOptions{Active: new(true), Name: "Curso"}) {
		if iterErr != nil || item.ID != "pl_1" {
			t.Fatalf("PaymentLinks.All: %+v %v", item, iterErr)
		}
		plCount++
	}
	if plCount != 1 {
		t.Fatalf("PaymentLinks.All count = %d", plCount)
	}
	if _, _, updErr := c.PaymentLinks.Update(ctx, "pl_1", asaas.PaymentLinkUpdate{Active: new(false)}); updErr != nil {
		t.Fatalf("PaymentLinks.Update: %v", updErr)
	}
	if _, _, delErr := c.PaymentLinks.Delete(ctx, "pl_1"); delErr != nil {
		t.Fatalf("PaymentLinks.Delete: %v", delErr)
	}
	if _, _, resErr := c.PaymentLinks.Restore(ctx, "pl_1"); resErr != nil {
		t.Fatalf("PaymentLinks.Restore: %v", resErr)
	}
	if _, _, upErr := c.PaymentLinks.UploadImage(ctx, "pl_1", asaas.PaymentLinkImageUpload{
		Main:  true,
		Image: asaas.UploadFileFromBytes("capa.png", []byte("png-bytes")),
	}); upErr != nil {
		t.Fatalf("PaymentLinks.UploadImage: %v", upErr)
	}
	if imgs, _, listErr := c.PaymentLinks.ListImages(ctx, "pl_1"); listErr != nil || len(imgs.Data) != 1 {
		t.Fatalf("PaymentLinks.ListImages: %+v %v", imgs, listErr)
	}
	if _, _, getErr := c.PaymentLinks.GetImage(ctx, "pl_1", "img_1"); getErr != nil {
		t.Fatalf("PaymentLinks.GetImage: %v", getErr)
	}
	if _, _, setErr := c.PaymentLinks.SetMainImage(ctx, "pl_1", "img_1"); setErr != nil {
		t.Fatalf("PaymentLinks.SetMainImage: %v", setErr)
	}
	if _, _, delErr := c.PaymentLinks.DeleteImage(ctx, "pl_1", "img_1"); delErr != nil {
		t.Fatalf("PaymentLinks.DeleteImage: %v", delErr)
	}

	// Checkout Create & Cancel (customerData redacts fmt/slog while keeping JSON intact).
	custData := &asaas.CheckoutCustomerData{Name: new("Maria Buyer"), CPFCNPJ: new("11144477735")}
	if strings.Contains(custData.String(), "11144477735") {
		t.Fatalf("CheckoutCustomerData leaked cpfCnpj in String(): %s", custData.String())
	}
	chk, _, chkErr := c.Checkouts.Create(ctx, asaas.CheckoutSessionCreate{
		BillingTypes: []asaas.BillingType{asaas.BillingTypePix},
		ChargeTypes:  []asaas.ChargeType{asaas.ChargeTypeDetached},
		Callback:     asaas.CheckoutCallback{SuccessURL: "https://example.com/ok", CancelURL: "https://example.com/cancel"},
		Items:        []asaas.CheckoutItem{{Name: "Item 1", Quantity: 1, Value: val, ImageBase64: "iVBORw=="}},
		CustomerData: custData,
	})
	if chkErr != nil || chk.ID != "chk_1" {
		t.Fatalf("Checkouts.Create: %+v %v", chk, chkErr)
	}
	if !strings.Contains(string(chkWireBody), "11144477735") {
		t.Fatalf("Checkouts.Create wire missing real cpfCnpj: %s", chkWireBody)
	}
	if canceled, _, canErr := c.Checkouts.Cancel(ctx, "chk_1"); canErr != nil || canceled.Status != asaas.CheckoutStatusCanceled {
		t.Fatalf("Checkouts.Cancel: %+v %v", canceled, canErr)
	}
}

// TestSubscriptionInvoiceSettingsRequiresTaxes proves that
// Subscriptions.CreateInvoiceSettings and UpdateInvoiceSettings reject nil
// Taxes locally (matching OpenAPI required: [taxes]).
func TestSubscriptionInvoiceSettingsRequiresTaxes(t *testing.T) {
	t.Parallel()

	called := false
	c := newTestClient(t, func(w http.ResponseWriter, _ *http.Request) {
		called = true
		w.WriteHeader(http.StatusOK)
	})
	ctx := context.Background()

	if _, _, err := c.Subscriptions.CreateInvoiceSettings(ctx, "sub_1", asaas.SubscriptionInvoiceSettingsCreate{}); err == nil {
		t.Error("CreateInvoiceSettings with nil Taxes: expected error, got nil")
	}
	if _, _, err := c.Subscriptions.UpdateInvoiceSettings(ctx, "sub_1", asaas.SubscriptionInvoiceSettingsUpdate{}); err == nil {
		t.Error("UpdateInvoiceSettings with nil Taxes: expected error, got nil")
	}
	if called {
		t.Fatal("server should not have been called when Taxes is nil")
	}
}
