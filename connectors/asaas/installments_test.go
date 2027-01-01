package asaas_test

import (
	"bytes"
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"sync/atomic"
	"testing"
	"time"

	"github.com/promovaweb/go-sdk/connectors/asaas"
)

// sampleInstallmentJSON is a representative InstallmentGetResponseDTO payload.
const sampleInstallmentJSON = `{
  "object": "installment",
  "id": "2765d086-c7c5-5cca-898a-4262d212587c",
  "value": 360.00,
  "netValue": 312.12,
  "paymentValue": 30.00,
  "installmentCount": 12,
  "billingType": "BOLETO",
  "description": "Pedido 056984",
  "expirationDay": 10,
  "dateCreated": "2026-01-19",
  "customer": "cus_000000001645",
  "deleted": false
}`

// TestInstallmentsAllOperations verifies all 10 Parcelamentos endpoints,
// streaming PDF download (PaymentBook / SavePaymentBook), and 500 single-call
// enforcement.
func TestInstallmentsAllOperations(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	pdfBytes := []byte("%PDF-1.4\n%payment-book-content\n%%EOF\n")

	var gotPaymentBookQuery string
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		switch r.Method + " " + r.URL.Path {
		case "GET /v3/installments":
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"object":"list","hasMore":false,"totalCount":1,"limit":10,"offset":0,"data":[` + sampleInstallmentJSON + `]}`))
		case "POST /v3/installments",
			"POST /v3/installments/",
			"GET /v3/installments/inst_1",
			"POST /v3/installments/inst_1/refund":
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(sampleInstallmentJSON))
		case "DELETE /v3/installments/inst_1":
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"id":"inst_1","deleted":true}`))
		case "GET /v3/installments/inst_1/payments":
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"object":"list","hasMore":false,"totalCount":1,"limit":10,"offset":0,"data":[` + samplePaymentJSON + `]}`))
		case "DELETE /v3/installments/inst_1/payments":
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"id":"inst_1","deleted":true,"deletedPayments":[{"id":"pay_1","deleted":true,"installmentNumber":1},{"id":"pay_2","deleted":true,"installmentNumber":"2"}]}`))
		case "GET /v3/installments/inst_1/paymentBook":
			gotPaymentBookQuery = r.URL.RawQuery
			w.Header().Set("Content-Type", "application/pdf")
			w.Header().Set("Content-Disposition", `attachment; filename="carne_inst_1.pdf"`)
			w.Header().Set("Content-Length", strconv.Itoa(len(pdfBytes)))
			_, _ = w.Write(pdfBytes)
		case "PUT /v3/installments/inst_1/splits":
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"splits":[{"id":"sp_1","walletId":"wal_1","percentualValue":15.5,"status":"PENDING","installmentNumber":1}]}`))
		default:
			http.NotFound(w, r)
		}
	})

	totalVal := mustBRL(t, 36000)
	inst, _, err := c.Installments.Create(ctx, asaas.InstallmentCreate{
		InstallmentCount: 12,
		Customer:         "cus_000000001645",
		TotalValue:       &totalVal,
		BillingType:      asaas.BillingTypeBoleto,
		DueDate:          mustDate(t, "2026-02-10"),
	})
	if err != nil || inst.Value.Minor() != 36000 || inst.NetValue.Minor() != 31212 {
		t.Fatalf("Create: %+v %v", inst, err)
	}

	if _, _, ccErr := c.Installments.CreateWithCreditCard(ctx, asaas.InstallmentCreateWithCreditCard{
		InstallmentCount: 3,
		Customer:         "cus_000000001645",
		TotalValue:       &totalVal,
		BillingType:      asaas.BillingTypeCreditCard,
		DueDate:          mustDate(t, "2026-02-10"),
		CreditCardToken:  new("tok_1"),
		RemoteIP:         "198.51.100.1",
	}); ccErr != nil {
		t.Fatalf("CreateWithCreditCard: %v", ccErr)
	}

	if got, _, getErr := c.Installments.Get(ctx, "inst_1"); getErr != nil || got.InstallmentCount != 12 {
		t.Fatalf("Get: %+v %v", got, getErr)
	}

	instCount := 0
	for item, err := range c.Installments.All(ctx, asaas.ListOptions{Limit: 10}) {
		if err != nil || item.ID == "" {
			t.Fatalf("All: %+v %v", item, err)
		}
		instCount++
	}
	if instCount != 1 {
		t.Fatalf("All count = %d, want 1", instCount)
	}

	payCount := 0
	for p, err := range c.Installments.AllPayments(ctx, "inst_1", asaas.InstallmentListPaymentsOptions{Status: asaas.PaymentStatusPending}) {
		if err != nil || p.ID == "" {
			t.Fatalf("AllPayments: %+v %v", p, err)
		}
		payCount++
	}
	if payCount != 1 {
		t.Fatalf("AllPayments count = %d, want 1", payCount)
	}

	delPays, _, err := c.Installments.DeletePayments(ctx, "inst_1")
	if err != nil || !delPays.Deleted || len(delPays.DeletedPayments) != 2 || delPays.DeletedPayments[0].InstallmentNumber != 1 || delPays.DeletedPayments[1].InstallmentNumber != 2 {
		t.Fatalf("DeletePayments: %+v %v", delPays, err)
	}

	delInst, _, err := c.Installments.Delete(ctx, "inst_1")
	if err != nil || !delInst.Deleted {
		t.Fatalf("Delete: %+v %v", delInst, err)
	}

	var buf bytes.Buffer
	meta, _, err := c.Installments.PaymentBook(ctx, "inst_1", asaas.InstallmentPaymentBookOptions{
		Sort:  "dueDate",
		Order: "asc",
	}, &buf)
	if err != nil {
		t.Fatalf("PaymentBook: %v", err)
	}
	if !bytes.Equal(buf.Bytes(), pdfBytes) || meta.Filename != "carne_inst_1.pdf" || meta.ContentType != "application/pdf" {
		t.Fatalf("PaymentBook meta=%+v bytes=%q", meta, buf.Bytes())
	}
	if gotPaymentBookQuery != "order=asc&sort=dueDate" {
		t.Fatalf("PaymentBook query = %q", gotPaymentBookQuery)
	}

	destPDF := filepath.Join(t.TempDir(), "carne.pdf")
	saveMeta, _, err := c.Installments.SavePaymentBook(ctx, "inst_1", asaas.InstallmentPaymentBookOptions{}, destPDF)
	if err != nil || saveMeta.BytesWritten != int64(len(pdfBytes)) {
		t.Fatalf("SavePaymentBook: %+v %v", saveMeta, err)
	}
	savedBytes, err := os.ReadFile(destPDF)
	if err != nil || !bytes.Equal(savedBytes, pdfBytes) {
		t.Fatalf("saved PDF mismatch: %q %v", savedBytes, err)
	}

	pct := mustDecimal(t, "15.5")
	updSplits, _, err := c.Installments.UpdateSplits(ctx, "inst_1", asaas.InstallmentUpdateSplitsRequest{
		Splits: []asaas.InstallmentSplitRequest{
			{WalletID: "wal_1", PercentualValue: &pct, InstallmentNumber: new(1)},
		},
	})
	if err != nil || len(updSplits.Splits) != 1 || updSplits.Splits[0].PercentualValue.String() != "15.5" {
		t.Fatalf("UpdateSplits: %+v %v", updSplits, err)
	}

	refVal := mustBRL(t, 5000)
	if _, _, err := c.Installments.Refund(ctx, "inst_1", asaas.InstallmentRefundRequest{Value: &refVal}); err != nil {
		t.Fatalf("Refund: %v", err)
	}
}

// TestPaymentBookDownloadSafety verifies size limit enforcement, API error
// handling without creating files, 204/206 rejection, and unsafe filename
// validation.
func TestPaymentBookDownloadSafety(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	t.Run("exceeds_max_bytes", func(t *testing.T) {
		t.Parallel()
		c := newTestClient(t, func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("Content-Type", "application/pdf")
			_, _ = w.Write(bytes.Repeat([]byte("A"), 200))
		})
		var buf bytes.Buffer
		_, _, err := c.Installments.PaymentBook(ctx, "inst_1", asaas.InstallmentPaymentBookOptions{
			Download: asaas.DownloadOptions{MaxBytes: 100},
		}, &buf)
		if !errors.Is(err, asaas.ErrFileTooLarge) {
			t.Fatalf("err = %v, want ErrFileTooLarge", err)
		}
	})

	t.Run("api_error_does_not_create_file", func(t *testing.T) {
		t.Parallel()
		c := newTestClient(t, func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusNotFound)
			_, _ = w.Write([]byte(`{"errors":[{"code":"not_found","description":"Parcelamento não encontrado"}]}`))
		})
		dest := filepath.Join(t.TempDir(), "should_not_exist.pdf")
		_, _, err := c.Installments.SavePaymentBook(ctx, "inst_missing", asaas.InstallmentPaymentBookOptions{}, dest)
		if !errors.Is(err, asaas.ErrNotFound) {
			t.Fatalf("err = %v, want ErrNotFound", err)
		}
		if _, statErr := os.Stat(dest); !os.IsNotExist(statErr) {
			t.Fatalf("expected no file on API error, stat=%v", statErr)
		}
	})

	t.Run("204_and_206_rejected", func(t *testing.T) {
		t.Parallel()
		c204 := newTestClient(t, func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(http.StatusNoContent)
		})
		var buf bytes.Buffer
		if _, _, err := c204.Installments.PaymentBook(ctx, "inst_1", asaas.InstallmentPaymentBookOptions{}, &buf); !errors.Is(err, asaas.ErrNoContent) {
			t.Fatalf("204 err = %v, want ErrNoContent", err)
		}

		c206 := newTestClient(t, func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(http.StatusPartialContent)
		})
		if _, _, err := c206.Installments.PaymentBook(ctx, "inst_1", asaas.InstallmentPaymentBookOptions{}, &buf); !errors.Is(err, asaas.ErrUnexpectedPartialContent) {
			t.Fatalf("206 err = %v, want ErrUnexpectedPartialContent", err)
		}
	})

	t.Run("unsafe_filenames_rejected", func(t *testing.T) {
		t.Parallel()
		for _, bad := range []string{"", ".bashrc", "../evil.pdf", "a/b.pdf", "CON.pdf", "COM1.txt", "NUL .pdf", "bad\x00name.pdf"} {
			if _, err := asaas.ValidateFilename(bad); !errors.Is(err, asaas.ErrUnsafeFilename) {
				t.Fatalf("ValidateFilename(%q) err = %v, want ErrUnsafeFilename", bad, err)
			}
		}
	})

	t.Run("installment_500_single_call", func(t *testing.T) {
		t.Parallel()
		var calls atomic.Int32
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			calls.Add(1)
			w.WriteHeader(http.StatusInternalServerError)
		}))
		defer srv.Close()

		c, err := asaas.NewClient(
			asaas.WithBaseURL(srv.URL+"/v3"),
			asaas.WithRetry(asaas.RetryPolicy{MaxAttempts: 3, MinDelay: time.Millisecond, MaxDelay: 5 * time.Millisecond}),
		)
		if err != nil {
			t.Fatalf("NewClient: %v", err)
		}
		_, _, err = c.Installments.Refund(ctx, "inst_1", asaas.InstallmentRefundRequest{})
		if !errors.Is(err, asaas.ErrServer) || calls.Load() != 1 {
			t.Fatalf("Installments.Refund 500: err=%v calls=%d, want ErrServer and 1 call", err, calls.Load())
		}
	})
}
