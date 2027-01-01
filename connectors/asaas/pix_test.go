package asaas_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/promovaweb/go-sdk/connectors/asaas"
)

// TestPixAll25Operations verifies all 25 operations across Pix (8),
// Transações Pix (5), Pix Automático (7), and Pix Recorrente (5), plus
// redaction of Pix keys and counterparty documents, and single-call
// enforcement on PayQRCode for both HTTP 500 and connection drop.
func TestPixAll25Operations(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	keyJSON := `{"id":"key_1","key":"pix-secret@example.com","type":"EMAIL","status":"ACTIVE","canBeDeleted":true}`
	extKeyJSON := `{"key":"pix-secret@example.com","type":"EMAIL","ispb":"00000000","ispbName":"Banco Exemplo","owner":{"name":"Fulano Terceiro","cpfCnpj":"11144477735"}}`
	staticQRJSON := `{"id":"qr_1","payload":"000201","allowsMultiplePayments":true}`
	decodeJSON := `{"payload":"000201","type":"DYNAMIC","pixKey":"pix-secret@example.com","value":50.00,"totalValue":50.00,"canBePaid":true,"receiver":{"name":"Fulano Terceiro","cpfCnpj":"11144477735"}}`
	txJSON := `{"id":"tx_1","value":50.00,"status":"DONE","type":"DEBIT","addressKey":"pix-secret@example.com","externalAccount":{"name":"Fulano Terceiro","cpfCnpj":"11144477735","addressKey":"pix-secret@example.com"}}`
	authJSON := `{"id":"auth_1","status":"ACTIVE","customerId":"cus_1","contractId":"ctr_1","frequency":"MONTHLY","startDate":"2026-07-01"}`
	instrJSON := `{"id":"instr_1","dueDate":"2026-07-01","status":"SCHEDULED","paymentId":"pay_1"}`
	recJSON := `{"id":"rec_1","status":"SCHEDULED","value":100.00,"quantity":6,"startDate":"2026-07-01","externalAccount":{"name":"Fulano Terceiro","cpfCnpj":"11144477735","pixKey":"pix-secret@example.com"}}`
	recItemJSON := `{"id":"item_1","status":"SCHEDULED","scheduledDate":"2026-07-01","value":100.00,"recurrenceNumber":1,"quantity":6}`

	var lastBody []byte
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		lastBody, _ = io.ReadAll(r.Body)
		w.Header().Set("Content-Type", "application/json")
		switch r.Method + " " + r.URL.Path {
		case "GET /v3/pix/addressKeys":
			_, _ = w.Write([]byte(`{"data":[` + keyJSON + `]}`))
		case "POST /v3/pix/addressKeys", "GET /v3/pix/addressKeys/key_1", "DELETE /v3/pix/addressKeys/key_1":
			_, _ = w.Write([]byte(keyJSON))
		case "GET /v3/pix/addressKeys/external":
			_, _ = w.Write([]byte(extKeyJSON))
		case "GET /v3/pix/tokenBucket/addressKey":
			_, _ = w.Write([]byte(`{"capacity":100,"remaining":95}`))
		case "POST /v3/pix/qrCodes/static":
			_, _ = w.Write([]byte(staticQRJSON))
		case "DELETE /v3/pix/qrCodes/static/qr_1":
			_, _ = w.Write([]byte(`{"id":"qr_1","deleted":true}`))
		case "POST /v3/pix/qrCodes/decode":
			_, _ = w.Write([]byte(decodeJSON))
		case "POST /v3/pix/qrCodes/pay", "GET /v3/pix/transactions/tx_1", "POST /v3/pix/transactions/tx_1/cancel":
			_, _ = w.Write([]byte(txJSON))
		case "GET /v3/pix/transactions":
			_, _ = w.Write([]byte(`{"object":"list","hasMore":false,"totalCount":1,"limit":10,"offset":0,"data":[` + txJSON + `]}`))
		case "GET /v3/pix/automatic/authorizations":
			_, _ = w.Write([]byte(`{"object":"list","hasMore":false,"totalCount":1,"limit":10,"offset":0,"data":[` + authJSON + `]}`))
		case "POST /v3/pix/automatic/authorizations", "GET /v3/pix/automatic/authorizations/auth_1", "DELETE /v3/pix/automatic/authorizations/auth_1":
			_, _ = w.Write([]byte(authJSON))
		case "GET /v3/pix/automatic/paymentInstructions":
			_, _ = w.Write([]byte(`{"object":"list","hasMore":false,"totalCount":1,"limit":10,"offset":0,"data":[` + instrJSON + `]}`))
		case "GET /v3/pix/automatic/paymentInstructions/instr_1":
			_, _ = w.Write([]byte(instrJSON))
		case "POST /v3/pix/automatic/paymentInstructions/instr_1/retries":
			w.WriteHeader(http.StatusOK)
		case "GET /v3/pix/transactions/recurrings":
			_, _ = w.Write([]byte(`{"object":"list","hasMore":false,"totalCount":1,"limit":10,"offset":0,"data":[` + recJSON + `]}`))
		case "GET /v3/pix/transactions/recurrings/rec_1", "POST /v3/pix/transactions/recurrings/rec_1/cancel":
			_, _ = w.Write([]byte(recJSON))
		case "GET /v3/pix/transactions/recurrings/rec_1/items":
			_, _ = w.Write([]byte(`{"data":[` + recItemJSON + `]}`))
		case "POST /v3/pix/transactions/recurrings/items/item_1/cancel":
			_, _ = w.Write([]byte(recItemJSON))
		default:
			http.NotFound(w, r)
		}
	})

	// Pix (8)
	if keys, _, err := c.Pix.ListKeys(ctx, asaas.PixAddressKeyListOptions{Status: asaas.PixKeyStatusActive}); err != nil || len(keys.Data) != 1 {
		t.Fatalf("ListKeys: %v", err)
	}
	key, _, err := c.Pix.CreateKey(ctx, asaas.PixAddressKeyCreate{Type: asaas.PixKeyTypeEVP})
	if err != nil || key.ID != "key_1" {
		t.Fatalf("CreateKey: %v", err)
	}
	if _, _, getErr := c.Pix.GetKey(ctx, "key_1"); getErr != nil {
		t.Fatalf("GetKey: %v", getErr)
	}
	if _, _, delErr := c.Pix.DeleteKey(ctx, "key_1"); delErr != nil {
		t.Fatalf("DeleteKey: %v", delErr)
	}
	extKey, _, err := c.Pix.LookupExternalKey(ctx, asaas.PixKeyTypeEmail, "pix-secret@example.com")
	if err != nil || extKey.Owner == nil || extKey.Owner.CPFCNPJ != "11144477735" {
		t.Fatalf("LookupExternalKey: %v", err)
	}
	if tb, _, tbErr := c.Pix.TokenBucket(ctx); tbErr != nil || tb.Remaining != 95 {
		t.Fatalf("TokenBucket: %+v %v", tb, tbErr)
	}
	staticReq := asaas.PixStaticQRCodeCreate{AddressKey: new("pix-secret@example.com"), OutputFormat: new("ALL")}
	if _, _, qrErr := c.Pix.CreateStaticQRCode(ctx, staticReq); qrErr != nil || !strings.Contains(string(lastBody), "pix-secret@example.com") {
		t.Fatalf("CreateStaticQRCode: %v", qrErr)
	}
	if del, _, delErr := c.Pix.DeleteStaticQRCode(ctx, "qr_1"); delErr != nil || !del.Deleted {
		t.Fatalf("DeleteStaticQRCode: %+v %v", del, delErr)
	}

	// Transações Pix (5)
	dec, _, err := c.Pix.DecodeQRCode(ctx, asaas.PixQRCodeDecodeRequest{Payload: "000201"})
	if err != nil || !dec.CanBePaid {
		t.Fatalf("DecodeQRCode: %v", err)
	}
	tx, _, err := c.Pix.PayQRCode(ctx, asaas.PixQRCodePayRequest{
		QRCode: asaas.PixQRCodePayInput{Payload: "000201"},
		Value:  mustBRL(t, 5000),
	})
	if err != nil || tx.ID != "tx_1" {
		t.Fatalf("PayQRCode: %v", err)
	}
	txCount := 0
	for item, iterErr := range c.Pix.AllTransactions(ctx, asaas.PixTransactionListOptions{Status: asaas.PixTransactionStatusDone}) {
		if iterErr != nil || item.ID != "tx_1" {
			t.Fatalf("AllTransactions: %v", iterErr)
		}
		txCount++
	}
	if txCount != 1 {
		t.Fatalf("AllTransactions count = %d", txCount)
	}
	if _, _, getErr := c.Pix.GetTransaction(ctx, "tx_1"); getErr != nil {
		t.Fatalf("GetTransaction: %v", getErr)
	}
	if _, _, canErr := c.Pix.CancelTransaction(ctx, "tx_1"); canErr != nil {
		t.Fatalf("CancelTransaction: %v", canErr)
	}

	// Pix Automático (7)
	authReq := asaas.PixAutomaticAuthorizationCreate{
		Frequency:  "MONTHLY",
		ContractID: "ctr_1",
		StartDate:  mustDate(t, "2026-07-01"),
		CustomerID: "cus_1",
		ImmediateQRCode: asaas.PixAutomaticImmediateQRCodeRequest{
			ExpirationSeconds: 3600,
			OriginalValue:     mustBRL(t, 5000),
			PixKey:            new("pix-secret@example.com"),
		},
	}
	if _, _, aErr := c.Pix.Automatic.CreateAuthorization(ctx, authReq); aErr != nil || !strings.Contains(string(lastBody), "pix-secret@example.com") {
		t.Fatalf("CreateAuthorization: %v", aErr)
	}
	if _, _, aErr := c.Pix.Automatic.GetAuthorization(ctx, "auth_1"); aErr != nil {
		t.Fatalf("GetAuthorization: %v", aErr)
	}
	if _, _, aErr := c.Pix.Automatic.CancelAuthorization(ctx, "auth_1"); aErr != nil {
		t.Fatalf("CancelAuthorization: %v", aErr)
	}
	authCount := 0
	for a, iterErr := range c.Pix.Automatic.AllAuthorizations(ctx, asaas.PixAutomaticAuthorizationListOptions{CustomerID: "cus_1"}) {
		if iterErr != nil || a.ID != "auth_1" {
			t.Fatalf("AllAuthorizations: %v", iterErr)
		}
		authCount++
	}
	if authCount != 1 {
		t.Fatalf("AllAuthorizations count = %d", authCount)
	}
	instrCount := 0
	for ins, iterErr := range c.Pix.Automatic.AllPaymentInstructions(ctx, asaas.PixAutomaticInstructionListOptions{AuthorizationID: "auth_1"}) {
		if iterErr != nil || ins.ID != "instr_1" {
			t.Fatalf("AllPaymentInstructions: %v", iterErr)
		}
		instrCount++
	}
	if instrCount != 1 {
		t.Fatalf("AllPaymentInstructions count = %d", instrCount)
	}
	if _, _, iErr := c.Pix.Automatic.GetPaymentInstruction(ctx, "instr_1"); iErr != nil {
		t.Fatalf("GetPaymentInstruction: %v", iErr)
	}
	if _, rErr := c.Pix.Automatic.RetryPaymentInstruction(ctx, "instr_1", asaas.PixAutomaticInstructionRetryRequest{DueDate: mustDate(t, "2026-07-05")}); rErr != nil {
		t.Fatalf("RetryPaymentInstruction: %v", rErr)
	}

	// Pix Recorrente (5)
	recCount := 0
	for r, iterErr := range c.Pix.Recurring.All(ctx, asaas.PixRecurringListOptions{Status: "SCHEDULED"}) {
		if iterErr != nil || r.ID != "rec_1" {
			t.Fatalf("Recurring.All: %v", iterErr)
		}
		recCount++
	}
	if recCount != 1 {
		t.Fatalf("Recurring.All count = %d", recCount)
	}
	rec, _, err := c.Pix.Recurring.Get(ctx, "rec_1")
	if err != nil || rec.ID != "rec_1" {
		t.Fatalf("Recurring.Get: %v", err)
	}
	if _, _, rErr := c.Pix.Recurring.Cancel(ctx, "rec_1"); rErr != nil {
		t.Fatalf("Recurring.Cancel: %v", rErr)
	}
	if items, _, lErr := c.Pix.Recurring.ListItems(ctx, "rec_1", asaas.ListOptions{Limit: 10}); lErr != nil || len(items.Data) != 1 {
		t.Fatalf("Recurring.ListItems: %v", lErr)
	}
	if _, _, cErr := c.Pix.Recurring.CancelItem(ctx, "item_1"); cErr != nil {
		t.Fatalf("Recurring.CancelItem: %v", cErr)
	}

	// Redaction check across all sensitive Pix structs (fmt and slog redacted; JSON stays intact for persistence).
	secrets := []string{"pix-secret@example.com", "11144477735", "Fulano Terceiro"}
	for name, val := range map[string]any{
		"key":       key,
		"extKey":    extKey,
		"staticReq": staticReq,
		"dec":       dec,
		"tx":        tx,
		"authReq":   authReq,
		"recExt":    rec.ExternalAccount,
	} {
		var logBuf bytes.Buffer
		slog.New(slog.NewJSONHandler(&logBuf, nil)).Info("x", "v", val)
		combined := fmt.Sprintf("%v %+v %#v %d %x %s", val, val, val, val, val, logBuf.String())
		for _, sec := range secrets {
			if strings.Contains(combined, sec) {
				t.Fatalf("Pix %s leaked %q: %s", name, sec, combined)
			}
		}
	}
	// Verify JSON round-trip preserves PixTransaction fields.
	txBytes, err := json.Marshal(tx)
	if err != nil {
		t.Fatalf("Marshal PixTransaction: %v", err)
	}
	var txRoundTrip asaas.PixTransaction
	if err := json.Unmarshal(txBytes, &txRoundTrip); err != nil || txRoundTrip.ID != tx.ID || txRoundTrip.AddressKey != tx.AddressKey {
		t.Fatalf("PixTransaction round-trip failed: %+v %v", txRoundTrip, err)
	}
}

// TestPixPayQRCodeNeverRetriesOn500OrDrop proves that PayQRCode moves money
// and executes at most one HTTP attempt on HTTP 500 or connection drop.
func TestPixPayQRCodeNeverRetriesOn500OrDrop(t *testing.T) {
	t.Parallel()
	policy := asaas.RetryPolicy{MaxAttempts: 4, MinDelay: time.Millisecond, MaxDelay: 5 * time.Millisecond}
	req := asaas.PixQRCodePayRequest{QRCode: asaas.PixQRCodePayInput{Payload: "000201"}, Value: mustBRL(t, 2500)}

	t.Run("500", func(t *testing.T) {
		t.Parallel()
		var calls atomic.Int32
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			calls.Add(1)
			w.WriteHeader(http.StatusInternalServerError)
		}))
		defer srv.Close()
		c, _ := asaas.NewClient(asaas.WithBaseURL(srv.URL+"/v3"), asaas.WithRetry(policy))
		_, _, err := c.Pix.PayQRCode(context.Background(), req)
		if !errors.Is(err, asaas.ErrServer) || calls.Load() != 1 {
			t.Fatalf("PayQRCode 500: err=%v calls=%d", err, calls.Load())
		}
	})

	t.Run("connection_drop", func(t *testing.T) {
		t.Parallel()
		var calls atomic.Int32
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			calls.Add(1)
			if hj, ok := w.(http.Hijacker); ok {
				conn, _, err := hj.Hijack()
				if err == nil {
					_ = conn.Close()
				}
			}
		}))
		defer srv.Close()
		c, _ := asaas.NewClient(asaas.WithBaseURL(srv.URL+"/v3"), asaas.WithRetry(policy))
		_, _, err := c.Pix.PayQRCode(context.Background(), req)
		if err == nil || calls.Load() != 1 {
			t.Fatalf("PayQRCode drop: err=%v calls=%d", err, calls.Load())
		}
	})
}
