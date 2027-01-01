package asaas_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/promovaweb/go-sdk/connectors/asaas"
)

// newTestClient creates an [*asaas.Client] pointed at handler with retries disabled.
func newTestClient(t *testing.T, handler http.HandlerFunc) *asaas.Client {
	t.Helper()
	srv := httptest.NewServer(handler)
	t.Cleanup(srv.Close)
	c, err := asaas.NewClient(
		asaas.WithBaseURL(srv.URL+"/v3"),
		asaas.WithAuth(asaas.APIKeyAuth(asaas.NewSecret("test_key"))),
		asaas.WithRetry(asaas.NoRetry()),
	)
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}
	return c
}

// mustBRL constructs a BRL [asaas.Money] from minor units or fails the test.
func mustBRL(t *testing.T, minor int64) asaas.Money {
	t.Helper()
	m, err := asaas.NewMoney(minor, asaas.BRL)
	if err != nil {
		t.Fatalf("NewMoney(%d, BRL): %v", minor, err)
	}
	return m
}

// mustDate parses YYYY-MM-DD or fails the test.
func mustDate(t *testing.T, s string) asaas.Date {
	t.Helper()
	d, err := asaas.ParseDate(s)
	if err != nil {
		t.Fatalf("ParseDate(%q): %v", s, err)
	}
	return d
}

// mustDecimal parses a decimal literal or fails the test.
func mustDecimal(t *testing.T, s string) asaas.Decimal {
	t.Helper()
	d, err := asaas.ParseDecimal(s)
	if err != nil {
		t.Fatalf("ParseDecimal(%q): %v", s, err)
	}
	return d
}

// samplePaymentJSON is a representative Asaas PaymentGetResponseDTO payload
// from the Asaas documentation.
const samplePaymentJSON = `{
  "object": "payment",
  "id": "pay_080225913252",
  "dateCreated": "2026-03-10",
  "customer": "cus_G7Dvo4iphUNk",
  "value": 129.90,
  "netValue": 124.90,
  "billingType": "PIX",
  "status": "PENDING",
  "dueDate": "2026-06-10",
  "originalDueDate": "2026-06-10",
  "invoiceUrl": "https://www.asaas.com/i/080225913252",
  "invoiceNumber": "00005101",
  "externalReference": "056984",
  "description": "Pedido 056984",
  "deleted": false,
  "anticipated": false,
  "anticipable": false,
  "postalService": false,
  "discount": {"value": 10.5, "dueDateLimitDays": 0, "type": "PERCENTAGE"},
  "fine": {"value": 1.5, "type": "PERCENTAGE"},
  "interest": {"value": 2.25},
  "split": [
    {
      "id": "fd41396a-7453-47d0-9411-c8543522591d",
      "walletId": "7bafd95a-e783-4a62-9be1-23999af742c6",
      "fixedValue": 20.32,
      "percentualValue": null,
      "totalValue": 20.32,
      "status": "PENDING"
    }
  ]
}`

// TestPaymentsCoreOperations verifies all 20 Cobranças endpoints and both
// Estornos endpoints for method, path, query, request body, and response decoding.
func TestPaymentsCoreOperations(t *testing.T) {
	t.Parallel()

	ctx := context.Background()

	t.Run("create_and_create_with_credit_card", func(t *testing.T) {
		t.Parallel()
		var gotMethod, gotPath string
		var gotBody []byte
		c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
			gotMethod = r.Method
			gotPath = r.URL.Path
			gotBody, _ = io.ReadAll(r.Body)
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(samplePaymentJSON))
		})

		discVal := mustDecimal(t, "10.5")
		discType := asaas.DiscountTypePercentage
		p, resp, err := c.Payments.Create(ctx, asaas.PaymentCreate{
			Customer:          "cus_G7Dvo4iphUNk",
			BillingType:       asaas.BillingTypePix,
			Value:             mustBRL(t, 12990),
			DueDate:           mustDate(t, "2026-06-10"),
			Description:       new("Pedido 056984"),
			ExternalReference: new("056984"),
			PostalService:     new(false),
			Discount:          &asaas.PaymentDiscount{Value: &discVal, DueDateLimitDays: new(0), Type: &discType},
		})
		if err != nil {
			t.Fatalf("Create: %v", err)
		}
		if resp.StatusCode != http.StatusOK || gotMethod != http.MethodPost || gotPath != "/v3/payments" {
			t.Fatalf("Create got %s %s (%d)", gotMethod, gotPath, resp.StatusCode)
		}
		if p.ID != "pay_080225913252" || p.Value.Minor() != 12990 || p.NetValue == nil || p.NetValue.Minor() != 12490 {
			t.Fatalf("Create decoded = %+v", p)
		}
		if p.Discount == nil || p.Discount.Value == nil || p.Discount.Value.String() != "10.5" {
			t.Fatalf("Discount = %+v", p.Discount)
		}
		if len(p.Split) != 1 || p.Split[0].FixedValue == nil || p.Split[0].FixedValue.Minor() != 2032 {
			t.Fatalf("Split = %+v", p.Split)
		}
		var sent map[string]any
		if unmarshalErr := json.Unmarshal(gotBody, &sent); unmarshalErr != nil {
			t.Fatalf("unmarshal body: %v", unmarshalErr)
		}
		if _, ok := sent["postalService"]; !ok {
			t.Fatal("expected explicit false postalService in body")
		}

		// CreateWithCreditCard must send trailing slash POST /v3/payments/.
		_, _, err = c.Payments.CreateWithCreditCard(ctx, asaas.PaymentCreateWithCreditCard{
			Customer:        "cus_G7Dvo4iphUNk",
			BillingType:     asaas.BillingTypeCreditCard,
			Value:           mustBRL(t, 12990),
			DueDate:         mustDate(t, "2026-06-10"),
			CreditCardToken: new("tok_fictitious_001"),
			AuthorizeOnly:   new(true),
			RemoteIP:        "198.51.100.10",
		})
		if err != nil {
			t.Fatalf("CreateWithCreditCard: %v", err)
		}
		if gotMethod != http.MethodPost || gotPath != "/v3/payments/" {
			t.Fatalf("CreateWithCreditCard got %s %s, want POST /v3/payments/", gotMethod, gotPath)
		}
	})

	t.Run("get_update_delete_restore", func(t *testing.T) {
		t.Parallel()
		var gotMethod, gotPath string
		c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
			gotMethod = r.Method
			gotPath = r.URL.Path
			w.Header().Set("Content-Type", "application/json")
			if r.Method == http.MethodDelete {
				_, _ = w.Write([]byte(`{"id":"pay_080225913252","deleted":true}`))
				return
			}
			_, _ = w.Write([]byte(samplePaymentJSON))
		})

		got, _, err := c.Payments.Get(ctx, "pay_080225913252")
		if err != nil || gotMethod != http.MethodGet || gotPath != "/v3/payments/pay_080225913252" || got.ID != "pay_080225913252" {
			t.Fatalf("Get: (%+v, %v) %s %s", got, err, gotMethod, gotPath)
		}

		upd, _, err := c.Payments.Update(ctx, "pay_080225913252", asaas.PaymentUpdate{
			BillingType: asaas.BillingTypeBoleto,
			Value:       mustBRL(t, 15000),
			DueDate:     mustDate(t, "2026-07-01"),
			Description: new("Updated"),
		})
		if err != nil || gotMethod != http.MethodPut || gotPath != "/v3/payments/pay_080225913252" || upd.ID == "" {
			t.Fatalf("Update: (%+v, %v) %s %s", upd, err, gotMethod, gotPath)
		}

		del, _, err := c.Payments.Delete(ctx, "pay_080225913252")
		if err != nil || gotMethod != http.MethodDelete || gotPath != "/v3/payments/pay_080225913252" || !del.Deleted {
			t.Fatalf("Delete: (%+v, %v) %s %s", del, err, gotMethod, gotPath)
		}

		res, _, err := c.Payments.Restore(ctx, "pay_080225913252")
		if err != nil || gotMethod != http.MethodPost || gotPath != "/v3/payments/pay_080225913252/restore" || res.ID == "" {
			t.Fatalf("Restore: (%+v, %v) %s %s", res, err, gotMethod, gotPath)
		}
	})

	t.Run("list_and_all_with_date_ranges", func(t *testing.T) {
		t.Parallel()
		var gotQuery string
		calls := 0
		c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
			calls++
			if calls == 1 {
				gotQuery = r.URL.RawQuery
			}
			w.Header().Set("Content-Type", "application/json")
			if r.URL.Query().Get("offset") == "0" || r.URL.Query().Get("offset") == "" {
				_, _ = w.Write([]byte(`{"object":"list","hasMore":true,"totalCount":2,"limit":1,"offset":0,"data":[` + samplePaymentJSON + `]}`))
				return
			}
			_, _ = w.Write([]byte(`{"object":"list","hasMore":false,"totalCount":2,"limit":1,"offset":1,"data":[` + samplePaymentJSON + `]}`))
		})

		opts := asaas.PaymentListOptions{
			ListOptions:     asaas.ListOptions{Limit: 1},
			Customer:        "cus_G7Dvo4iphUNk",
			BillingType:     asaas.BillingTypePix,
			Status:          asaas.PaymentStatusPending,
			Anticipated:     new(false),
			Anticipable:     new(true),
			DateCreatedFrom: mustDate(t, "2026-01-01"),
			DateCreatedTo:   mustDate(t, "2026-12-31"),
			DueDateFrom:     mustDate(t, "2026-06-01"),
			DueDateTo:       mustDate(t, "2026-06-30"),
		}
		var count int
		for p, err := range c.Payments.All(ctx, opts) {
			if err != nil {
				t.Fatalf("All: %v", err)
			}
			if p.ID != "pay_080225913252" {
				t.Fatalf("unexpected id %q", p.ID)
			}
			count++
		}
		if count != 2 {
			t.Fatalf("All yielded %d items, want 2", count)
		}
		for _, want := range []string{
			"customer=cus_G7Dvo4iphUNk",
			"billingType=PIX",
			"status=PENDING",
			"anticipated=false",
			"anticipable=true",
			"dateCreated%5Bge%5D=2026-01-01",
			"dateCreated%5Ble%5D=2026-12-31",
			"dueDate%5Bge%5D=2026-06-01",
			"dueDate%5Ble%5D=2026-06-30",
		} {
			if !strings.Contains(gotQuery, want) {
				t.Fatalf("query %q missing %q", gotQuery, want)
			}
		}
	})

	t.Run("info_endpoints_status_boleto_pix_billing_viewing_limits_simulate", func(t *testing.T) {
		t.Parallel()
		c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			switch r.Method + " " + r.URL.Path {
			case "GET /v3/payments/pay_1/status":
				_, _ = w.Write([]byte(`{"status":"CONFIRMED"}`))
			case "GET /v3/payments/pay_1/identificationField":
				_, _ = w.Write([]byte(`{"identificationField":"00190000090275928800021932978170187890000005000","nossoNumero":"6543","barCode":"00191878900000050000000002759288002193297817"}`))
			case "GET /v3/payments/pay_1/pixQrCode":
				_, _ = w.Write([]byte(`{"encodedImage":"iVBORw0KGgo=","payload":"000201010212","expirationDate":"2026-06-24 23:59:59","description":"Churrasco"}`))
			case "GET /v3/payments/pay_1/billingInfo":
				_, _ = w.Write([]byte(`{"pix":{"payload":"000201"},"bankSlip":{"nossoNumero":"6543","bankSlipUrl":"https://www.asaas.com/b/pdf/1"}}`))
			case "GET /v3/payments/pay_1/viewingInfo":
				_, _ = w.Write([]byte(`{"invoiceViewedDate":"2026-06-10 11:00:00","boletoViewedDate":"2026-06-10 11:05:00"}`))
			case "GET /v3/payments/limits":
				_, _ = w.Write([]byte(`{"creation":{"daily":{"limit":100,"used":5,"wasReached":false}}}`))
			case "POST /v3/payments/simulate":
				_, _ = w.Write([]byte(`{"value":100,"creditCard":{"netValue":97.02,"feePercentage":2.49,"operationFee":0.49,"installment":{"paymentNetValue":48.51,"paymentValue":50}},"bankSlip":{"netValue":99.01,"feeValue":0.99},"pix":{"netValue":99.01,"feeValue":0.99,"feePercentage":null}}`))
			default:
				http.NotFound(w, r)
			}
		})

		st, _, err := c.Payments.Status(ctx, "pay_1")
		if err != nil || st.Status != asaas.PaymentStatusConfirmed {
			t.Fatalf("Status: %+v %v", st, err)
		}
		idf, _, err := c.Payments.IdentificationField(ctx, "pay_1")
		if err != nil || idf.NossoNumero != "6543" {
			t.Fatalf("IdentificationField: %+v %v", idf, err)
		}
		pix, _, err := c.Payments.PixQRCode(ctx, "pay_1")
		if err != nil || pix.Payload != "000201010212" {
			t.Fatalf("PixQRCode: %+v %v", pix, err)
		}
		bi, _, err := c.Payments.BillingInfo(ctx, "pay_1")
		if err != nil || bi.Pix == nil || bi.BankSlip == nil || bi.BankSlip.NossoNumero != "6543" {
			t.Fatalf("BillingInfo: %+v %v", bi, err)
		}
		vi, _, err := c.Payments.ViewingInfo(ctx, "pay_1")
		if err != nil || vi.InvoiceViewedDate != "2026-06-10 11:00:00" {
			t.Fatalf("ViewingInfo: %+v %v", vi, err)
		}
		lim, _, err := c.Payments.Limits(ctx)
		if err != nil || lim.Creation.Daily.Limit != 100 || lim.Creation.Daily.Used != 5 {
			t.Fatalf("Limits: %+v %v", lim, err)
		}
		sim, _, err := c.Payments.Simulate(ctx, asaas.PaymentSimulateRequest{
			Value:            mustBRL(t, 10000),
			InstallmentCount: new(2),
			BillingTypes:     []asaas.BillingType{asaas.BillingTypeCreditCard, asaas.BillingTypeBoleto, asaas.BillingTypePix},
		})
		if err != nil || sim.CreditCard == nil || sim.CreditCard.FeePercentage.String() != "2.49" || sim.CreditCard.OperationFee.Minor() != 49 {
			t.Fatalf("Simulate: %+v %v", sim, err)
		}
	})

	t.Run("actions_pay_capture_cash_refund_and_bankslip_refund", func(t *testing.T) {
		t.Parallel()
		c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			switch r.Method + " " + r.URL.Path {
			case "POST /v3/payments/pay_1/payWithCreditCard",
				"POST /v3/payments/pay_1/payWithCard",
				"POST /v3/payments/pay_1/captureAuthorizedPayment",
				"POST /v3/payments/pay_1/receiveInCash",
				"POST /v3/payments/pay_1/undoReceivedInCash",
				"POST /v3/payments/pay_1/refund":
				_, _ = w.Write([]byte(samplePaymentJSON))
			case "GET /v3/payments/pay_1/refunds":
				_, _ = w.Write([]byte(`{"object":"list","hasMore":false,"totalCount":1,"limit":10,"offset":0,"data":[{"dateCreated":"2026-10-18 10:19:06","status":"DONE","value":40,"refundedSplits":[{"id":"sp_1","value":10,"done":true}]}]}`))
			case "POST /v3/payments/pay_1/bankSlip/refund":
				_, _ = w.Write([]byte(`{"requestUrl":"https://sandbox.asaas.com/solicitar-estorno/37ij5mdxwo1234"}`))
			default:
				http.NotFound(w, r)
			}
		})

		if _, _, err := c.Payments.PayWithCreditCard(ctx, "pay_1", asaas.PaymentPayWithCreditCard{CreditCardToken: new("tok_1")}); err != nil {
			t.Fatalf("PayWithCreditCard: %v", err)
		}
		if _, _, err := c.Payments.PayWithCard(ctx, "pay_1", asaas.PaymentPayWithCard{CardType: asaas.CardTransactionTypeCredit, CardToken: new("tok_1")}); err != nil {
			t.Fatalf("PayWithCard: %v", err)
		}
		if _, _, err := c.Payments.CaptureAuthorized(ctx, "pay_1"); err != nil {
			t.Fatalf("CaptureAuthorized: %v", err)
		}
		payDate := mustDate(t, "2026-05-30")
		payVal := mustBRL(t, 12990)
		if _, _, err := c.Payments.ReceiveInCash(ctx, "pay_1", asaas.PaymentReceiveInCash{PaymentDate: &payDate, Value: &payVal, NotifyCustomer: new(false)}); err != nil {
			t.Fatalf("ReceiveInCash: %v", err)
		}
		if _, _, err := c.Payments.UndoReceivedInCash(ctx, "pay_1"); err != nil {
			t.Fatalf("UndoReceivedInCash: %v", err)
		}
		refVal := mustBRL(t, 500)
		if _, _, err := c.Payments.Refund(ctx, "pay_1", asaas.PaymentRefundRequest{
			Value:       &refVal,
			Description: new("Partial refund"),
			SplitRefunds: []asaas.PaymentRefundSplitRequest{
				{ID: "sp_1", Value: mustBRL(t, 250)},
			},
		}); err != nil {
			t.Fatalf("Refund: %v", err)
		}
		refunds, _, err := c.Payments.ListRefunds(ctx, "pay_1")
		if err != nil || len(refunds.Data) != 1 || refunds.Data[0].Value.Minor() != 4000 {
			t.Fatalf("ListRefunds: %+v %v", refunds, err)
		}
		bsr, _, err := c.Payments.RefundBankSlip(ctx, "pay_1")
		if err != nil || !strings.Contains(bsr.RequestURL, "solicitar-estorno") {
			t.Fatalf("RefundBankSlip: %+v %v", bsr, err)
		}
	})
}

// TestPaymentDocumentsAndSplits verifies all 5 Documentos de cobranças
// endpoints (including streaming multipart upload) and all 4 Splits endpoints.
func TestPaymentDocumentsAndSplits(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	t.Run("documents_crud_and_multipart_upload", func(t *testing.T) {
		t.Parallel()
		var gotAvail, gotType, gotFileName string
		var gotFileBytes []byte

		c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			docJSON := `{"object":"paymentDocument","id":"doc_1","name":"Nota Fiscal.pdf","type":"INVOICE","availableAfterPayment":true,"deleted":false,"file":{"publicId":"pub_1","originalName":"Nota Fiscal.pdf","size":12,"extension":"pdf"}}`
			switch r.Method + " " + r.URL.Path {
			case "GET /v3/payments/pay_1/documents":
				_, _ = w.Write([]byte(`{"object":"list","hasMore":false,"totalCount":1,"limit":10,"offset":0,"data":[` + docJSON + `]}`))
			case "POST /v3/payments/pay_1/documents":
				mr, err := r.MultipartReader()
				if err != nil {
					http.Error(w, err.Error(), http.StatusBadRequest)
					return
				}
				for {
					part, partErr := mr.NextPart()
					if errors.Is(partErr, io.EOF) {
						break
					}
					if partErr != nil {
						http.Error(w, partErr.Error(), http.StatusBadRequest)
						return
					}
					data, _ := io.ReadAll(part)
					switch part.FormName() {
					case "availableAfterPayment":
						gotAvail = string(data)
					case "type":
						gotType = string(data)
					case "file":
						gotFileName = part.FileName()
						gotFileBytes = data
					}
				}
				_, _ = w.Write([]byte(docJSON))
			case "GET /v3/payments/pay_1/documents/doc_1", "PUT /v3/payments/pay_1/documents/doc_1":
				_, _ = w.Write([]byte(docJSON))
			case "DELETE /v3/payments/pay_1/documents/doc_1":
				_, _ = w.Write([]byte(`{"id":"doc_1","deleted":true}`))
			default:
				http.NotFound(w, r)
			}
		})

		// Upload from bytes with accents in filename.
		uploaded, _, err := c.Payments.UploadDocument(ctx, "pay_1", asaas.PaymentDocumentUpload{
			AvailableAfterPayment: true,
			Type:                  asaas.PaymentDocumentTypeInvoice,
			File:                  asaas.UploadFileFromBytes("Nota_Fiscal_Serviço.pdf", []byte("%PDF-1.4\ntest")),
		})
		if err != nil {
			t.Fatalf("UploadDocument: %v", err)
		}
		if uploaded.ID != "doc_1" || gotAvail != "true" || gotType != "INVOICE" || !bytes.Equal(gotFileBytes, []byte("%PDF-1.4\ntest")) {
			t.Fatalf("UploadDocument mismatch: avail=%q type=%q file=%q bytes=%q", gotAvail, gotType, gotFileName, gotFileBytes)
		}

		// Upload from path on disk.
		tmpFile := filepath.Join(t.TempDir(), "contract.pdf")
		if writeErr := os.WriteFile(tmpFile, []byte("%PDF-1.4\ndisk"), 0o600); writeErr != nil {
			t.Fatalf("write temp file: %v", writeErr)
		}
		pathFile, err := asaas.UploadFileFromPath(tmpFile)
		if err != nil {
			t.Fatalf("UploadFileFromPath: %v", err)
		}
		if _, _, upErr := c.Payments.UploadDocument(ctx, "pay_1", asaas.PaymentDocumentUpload{
			AvailableAfterPayment: false,
			Type:                  asaas.PaymentDocumentTypeContract,
			File:                  pathFile,
		}); upErr != nil {
			t.Fatalf("UploadDocument from path: %v", upErr)
		}

		// Upload from single-use reader.
		readerFile := asaas.UploadFileFromReader("stream.txt", strings.NewReader("hello stream"), -1)
		if _, _, upErr := c.Payments.UploadDocument(ctx, "pay_1", asaas.PaymentDocumentUpload{
			AvailableAfterPayment: true,
			Type:                  asaas.PaymentDocumentTypeOther,
			File:                  readerFile,
		}); upErr != nil {
			t.Fatalf("UploadDocument from reader: %v", upErr)
		}

		docs, _, err := c.Payments.ListDocuments(ctx, "pay_1")
		if err != nil || len(docs.Data) != 1 {
			t.Fatalf("ListDocuments: %+v %v", docs, err)
		}
		doc, _, err := c.Payments.GetDocument(ctx, "pay_1", "doc_1")
		if err != nil || doc.File == nil || doc.File.PublicID != "pub_1" {
			t.Fatalf("GetDocument: %+v %v", doc, err)
		}
		upd, _, err := c.Payments.UpdateDocument(ctx, "pay_1", "doc_1", asaas.PaymentDocumentUpdate{
			AvailableAfterPayment: false,
			Type:                  asaas.PaymentDocumentTypeDocument,
		})
		if err != nil || upd.ID != "doc_1" {
			t.Fatalf("UpdateDocument: %+v %v", upd, err)
		}
		del, _, err := c.Payments.DeleteDocument(ctx, "pay_1", "doc_1")
		if err != nil || !del.Deleted {
			t.Fatalf("DeleteDocument: %+v %v", del, err)
		}
	})

	t.Run("splits_paid_and_received", func(t *testing.T) {
		t.Parallel()
		splitJSON := `{"id":"sp_1","walletId":"wal_1","fixedValue":20.32,"percentualValue":null,"totalValue":20.32,"status":"DONE","creditDate":"2026-03-11","payment":{"id":"pay_1","confirmedDate":"2026-03-11","invoiceNumber":"00110291"}}`
		var gotQueries []string
		c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
			if r.URL.RawQuery != "" {
				gotQueries = append(gotQueries, r.URL.Path+"?"+r.URL.RawQuery)
			}
			w.Header().Set("Content-Type", "application/json")
			switch r.URL.Path {
			case "/v3/payments/splits/paid", "/v3/payments/splits/received":
				_, _ = w.Write([]byte(`{"object":"list","hasMore":false,"totalCount":1,"limit":10,"offset":0,"data":[` + splitJSON + `]}`))
			case "/v3/payments/splits/paid/sp_1", "/v3/payments/splits/received/sp_1":
				_, _ = w.Write([]byte(splitJSON))
			default:
				http.NotFound(w, r)
			}
		})

		splitOpts := asaas.SplitListOptions{
			PaymentID:                "pay_1",
			Status:                   asaas.SplitStatusDone,
			PaymentConfirmedDateFrom: mustDate(t, "2026-03-01"),
			PaymentConfirmedDateTo:   mustDate(t, "2026-03-31"),
			CreditDateFrom:           mustDate(t, "2026-03-01"),
			CreditDateTo:             mustDate(t, "2026-03-31"),
		}
		var paidCount, recCount int
		for sp, err := range c.Payments.AllPaidSplits(ctx, splitOpts) {
			if err != nil || sp.TotalValue.Minor() != 2032 {
				t.Fatalf("AllPaidSplits: %+v %v", sp, err)
			}
			paidCount++
		}
		for sp, err := range c.Payments.AllReceivedSplits(ctx, splitOpts) {
			if err != nil || sp.ID != "sp_1" {
				t.Fatalf("AllReceivedSplits: %+v %v", sp, err)
			}
			recCount++
		}
		if paidCount != 1 || recCount != 1 {
			t.Fatalf("counts paid=%d received=%d, want 1 each", paidCount, recCount)
		}
		if sp, _, err := c.Payments.GetPaidSplit(ctx, "sp_1"); err != nil || sp.ID != "sp_1" {
			t.Fatalf("GetPaidSplit: %+v %v", sp, err)
		}
		if sp, _, err := c.Payments.GetReceivedSplit(ctx, "sp_1"); err != nil || sp.ID != "sp_1" {
			t.Fatalf("GetReceivedSplit: %+v %v", sp, err)
		}
		if len(gotQueries) < 2 || !strings.Contains(gotQueries[0], "creditDate%5Bge%5D=2026-03-01") {
			t.Fatalf("unexpected split queries: %v", gotQueries)
		}
	})
}

// TestPaymentsMutating500SingleCall proves that Create, CreateWithCreditCard,
// CaptureAuthorized, PayWithCreditCard, PayWithCard, Refund, and RefundBankSlip
// generate exactly ONE HTTP call when the server returns HTTP 500, even with a
// retry policy configured.
func TestPaymentsMutating500SingleCall(t *testing.T) {
	t.Parallel()

	var calls atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer srv.Close()

	c, err := asaas.NewClient(
		asaas.WithBaseURL(srv.URL+"/v3"),
		asaas.WithRetry(asaas.RetryPolicy{
			MaxAttempts: 4,
			MinDelay:    time.Millisecond,
			MaxDelay:    5 * time.Millisecond,
		}),
	)
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}

	ctx := context.Background()
	cases := []struct {
		name string
		fn   func() error
	}{
		{"Create", func() error {
			_, _, e := c.Payments.Create(ctx, asaas.PaymentCreate{Customer: "cus_1", BillingType: asaas.BillingTypePix, Value: mustBRL(t, 1000), DueDate: mustDate(t, "2026-06-10")})
			return e
		}},
		{"CreateWithCreditCard", func() error {
			_, _, e := c.Payments.CreateWithCreditCard(ctx, asaas.PaymentCreateWithCreditCard{Customer: "cus_1", BillingType: asaas.BillingTypeCreditCard, Value: mustBRL(t, 1000), DueDate: mustDate(t, "2026-06-10"), RemoteIP: "198.51.100.1"})
			return e
		}},
		{"CaptureAuthorized", func() error {
			_, _, e := c.Payments.CaptureAuthorized(ctx, "pay_1")
			return e
		}},
		{"PayWithCreditCard", func() error {
			_, _, e := c.Payments.PayWithCreditCard(ctx, "pay_1", asaas.PaymentPayWithCreditCard{CreditCardToken: new("tok_1")})
			return e
		}},
		{"PayWithCard", func() error {
			_, _, e := c.Payments.PayWithCard(ctx, "pay_1", asaas.PaymentPayWithCard{CardType: asaas.CardTransactionTypeCredit, CardToken: new("tok_1")})
			return e
		}},
		{"Refund", func() error {
			_, _, e := c.Payments.Refund(ctx, "pay_1", asaas.PaymentRefundRequest{})
			return e
		}},
		{"RefundBankSlip", func() error {
			_, _, e := c.Payments.RefundBankSlip(ctx, "pay_1")
			return e
		}},
	}

	for _, tc := range cases {
		calls.Store(0)
		err := tc.fn()
		if !errors.Is(err, asaas.ErrServer) {
			t.Fatalf("%s err = %v, want ErrServer", tc.name, err)
		}
		if got := calls.Load(); got != 1 {
			t.Fatalf("%s calls = %d, want 1", tc.name, got)
		}
	}
}

// TestNonBRLCurrencyRejected proves that passing non-BRL Money to Asaas write
// endpoints fails locally with ErrCurrencyMismatch instead of silently sending
// the numeric value as BRL.
func TestNonBRLCurrencyRejected(t *testing.T) {
	t.Parallel()

	called := false
	c := newTestClient(t, func(w http.ResponseWriter, _ *http.Request) {
		called = true
		w.WriteHeader(http.StatusOK)
	})
	ctx := context.Background()

	usd, err := asaas.NewMoney(10000, asaas.USD)
	if err != nil {
		t.Fatalf("NewMoney USD: %v", err)
	}
	jpy, err := asaas.NewMoney(5000, asaas.JPY)
	if err != nil {
		t.Fatalf("NewMoney JPY: %v", err)
	}
	due := mustDate(t, "2027-01-15")

	if _, _, err := c.Payments.Create(ctx, asaas.PaymentCreate{
		Customer:    "cus_1",
		BillingType: asaas.BillingTypePix,
		Value:       usd,
		DueDate:     due,
	}); !errors.Is(err, asaas.ErrCurrencyMismatch) {
		t.Errorf("Payments.Create with USD: got %v, want ErrCurrencyMismatch", err)
	}

	if _, _, err := c.Transfers.Create(ctx, asaas.TransferCreate{
		Value:         usd,
		PixAddressKey: new("pix@example.com"),
	}); !errors.Is(err, asaas.ErrCurrencyMismatch) {
		t.Errorf("Transfers.Create with USD: got %v, want ErrCurrencyMismatch", err)
	}

	if _, _, err := c.Pix.PayQRCode(ctx, asaas.PixQRCodePayRequest{
		QRCode: asaas.PixQRCodePayInput{Payload: "000201"},
		Value:  jpy,
	}); !errors.Is(err, asaas.ErrCurrencyMismatch) {
		t.Errorf("Pix.PayQRCode with JPY: got %v, want ErrCurrencyMismatch", err)
	}

	if _, _, err := c.Payments.Refund(ctx, "pay_1", asaas.PaymentRefundRequest{
		Value: &usd,
	}); !errors.Is(err, asaas.ErrCurrencyMismatch) {
		t.Errorf("Payments.Refund with USD: got %v, want ErrCurrencyMismatch", err)
	}

	if called {
		t.Fatal("server should not have been called with non-BRL currency")
	}
}

// TestRefundAndReceiveInCashValidatePositiveValue proves that Refund and
// ReceiveInCash reject zero or negative optional amounts locally.
func TestRefundAndReceiveInCashValidatePositiveValue(t *testing.T) {
	t.Parallel()

	called := false
	c := newTestClient(t, func(w http.ResponseWriter, _ *http.Request) {
		called = true
		w.WriteHeader(http.StatusOK)
	})
	ctx := context.Background()

	zeroBRL := mustBRL(t, 0)
	negBRL := mustBRL(t, -500)

	if _, _, err := c.Payments.Refund(ctx, "pay_1", asaas.PaymentRefundRequest{Value: &zeroBRL}); err == nil {
		t.Error("Payments.Refund with zero value: expected error, got nil")
	}
	if _, _, err := c.Payments.Refund(ctx, "pay_1", asaas.PaymentRefundRequest{Value: &negBRL}); err == nil {
		t.Error("Payments.Refund with negative value: expected error, got nil")
	}
	if _, _, err := c.Payments.Refund(ctx, "pay_1", asaas.PaymentRefundRequest{
		SplitRefunds: []asaas.PaymentRefundSplitRequest{{ID: "sp_1", Value: negBRL}},
	}); err == nil {
		t.Error("Payments.Refund with negative split value: expected error, got nil")
	}
	if _, _, err := c.Payments.ReceiveInCash(ctx, "pay_1", asaas.PaymentReceiveInCash{Value: &zeroBRL}); err == nil {
		t.Error("Payments.ReceiveInCash with zero value: expected error, got nil")
	}
	if _, _, err := c.Payments.ReceiveInCash(ctx, "pay_1", asaas.PaymentReceiveInCash{Value: &negBRL}); err == nil {
		t.Error("Payments.ReceiveInCash with negative value: expected error, got nil")
	}
	if called {
		t.Fatal("server should not have been called with non-positive amounts")
	}
}
