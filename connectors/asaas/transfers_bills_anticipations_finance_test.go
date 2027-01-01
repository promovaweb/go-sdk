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

// TestTransfersBillsAnticipationsFinanceAllOperations verifies all 22
// operations across Transferências (5), Pagamento de contas (5),
// Antecipações (8), Informações financeiras (3), and Extrato (1), plus
// redaction of bank accounts, Pix keys, and third-party beneficiary documents.
func TestTransfersBillsAnticipationsFinanceAllOperations(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	transferJSON := `{"object":"transfer","id":"tr_1","type":"BANK_ACCOUNT","value":250.00,"netValue":250.00,"status":"DONE","operationType":"PIX","bankAccount":{"ownerName":"Terceiro Banco","cpfCnpj":"11144477735","agency":"0001","account":"998877","accountDigit":"5","pixAddressKey":"terceiro@example.com"}}`
	billJSON := `{"object":"bill","id":"bill_1","status":"PENDING","value":120.50,"identificationField":"00190000090275928800021932978170187890000005000","canBeCancelled":true}`
	billSimJSON := `{"minimumScheduleDate":"2026-07-01","fee":0.00,"bankSlipInfo":{"identificationField":"0019","value":120.50,"beneficiaryName":"Beneficiario Secreto","beneficiaryCpfCnpj":"11144477735"}}`
	antJSON := `{"object":"anticipation","id":"ant_1","payment":"pay_1","status":"PENDING","value":500.00,"netValue":485.00,"fee":15.00,"anticipationDays":15}`
	finTxJSON := `{"object":"financialTransaction","id":"ftx_1","value":129.90,"balance":1500.00,"type":"PAYMENT_RECEIVED","date":"2026-07-01","description":"Recebimento"}`

	var lastBody []byte
	var lastPath string
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		lastBody, _ = io.ReadAll(r.Body)
		lastPath = r.URL.Path
		w.Header().Set("Content-Type", "application/json")
		switch r.Method + " " + r.URL.Path {
		case "GET /v3/transfers":
			_, _ = w.Write([]byte(`{"object":"list","hasMore":false,"totalCount":1,"limit":10,"offset":0,"data":[` + transferJSON + `]}`))
		case "POST /v3/transfers", "POST /v3/transfers/", "GET /v3/transfers/tr_1", "DELETE /v3/transfers/tr_1/cancel":
			_, _ = w.Write([]byte(transferJSON))
		case "GET /v3/bill":
			_, _ = w.Write([]byte(`{"object":"list","hasMore":false,"totalCount":1,"limit":10,"offset":0,"data":[` + billJSON + `]}`))
		case "POST /v3/bill", "GET /v3/bill/bill_1", "POST /v3/bill/bill_1/cancel":
			_, _ = w.Write([]byte(billJSON))
		case "POST /v3/bill/simulate":
			_, _ = w.Write([]byte(billSimJSON))
		case "GET /v3/anticipations":
			_, _ = w.Write([]byte(`{"object":"list","hasMore":false,"totalCount":1,"limit":10,"offset":0,"data":[` + antJSON + `]}`))
		case "POST /v3/anticipations", "GET /v3/anticipations/ant_1", "POST /v3/anticipations/ant_1/cancel":
			_, _ = w.Write([]byte(antJSON))
		case "POST /v3/anticipations/simulate":
			_, _ = w.Write([]byte(`{"payment":"pay_1","value":500.00,"netValue":485.00,"fee":15.00,"anticipationDays":15,"isDocumentationRequired":false}`))
		case "GET /v3/anticipations/limits":
			_, _ = w.Write([]byte(`{"creditCard":{"total":10000.00,"available":8000.00},"bankSlip":{"total":5000.00,"available":5000.00}}`))
		case "GET /v3/anticipations/configurations", "PUT /v3/anticipations/configurations":
			_, _ = w.Write([]byte(`{"creditCardAutomaticEnabled":true}`))
		case "GET /v3/finance/balance":
			_, _ = w.Write([]byte(`{"balance":2540.75}`))
		case "GET /v3/finance/payment/statistics":
			_, _ = w.Write([]byte(`{"quantity":12,"value":1200.00,"netValue":1150.00}`))
		case "GET /v3/finance/split/statistics":
			_, _ = w.Write([]byte(`{"income":300.00,"value":150.00}`))
		case "GET /v3/financialTransactions":
			_, _ = w.Write([]byte(`{"object":"list","hasMore":false,"totalCount":1,"limit":10,"offset":0,"data":[` + finTxJSON + `]}`))
		default:
			http.NotFound(w, r)
		}
	})

	// Transfers (5)
	trReq := asaas.TransferCreate{
		Value: mustBRL(t, 25000),
		BankAccount: &asaas.TransferBankAccountRequest{
			Bank:         &asaas.TransferBankInput{Code: "001"},
			OwnerName:    "Terceiro Banco",
			CPFCNPJ:      "11144477735",
			Agency:       "0001",
			Account:      "998877",
			AccountDigit: "5",
		},
		PixAddressKey: new("terceiro@example.com"),
	}
	tr, _, err := c.Transfers.Create(ctx, trReq)
	if err != nil || tr.ID != "tr_1" || !strings.Contains(string(lastBody), "998877") || !strings.Contains(string(lastBody), "terceiro@example.com") {
		t.Fatalf("Transfers.Create: %v body=%s", err, lastBody)
	}
	if _, _, intErr := c.Transfers.CreateInternal(ctx, asaas.TransferInternalCreate{Value: mustBRL(t, 10000), WalletID: "wal_1"}); intErr != nil || lastPath != "/v3/transfers/" {
		t.Fatalf("Transfers.CreateInternal: err=%v path=%q", intErr, lastPath)
	}
	if _, _, getErr := c.Transfers.Get(ctx, "tr_1"); getErr != nil {
		t.Fatalf("Transfers.Get: %v", getErr)
	}
	trCount := 0
	for item, iterErr := range c.Transfers.All(ctx, asaas.TransferListOptions{DateCreatedFrom: mustDate(t, "2026-07-01")}) {
		if iterErr != nil || item.ID != "tr_1" {
			t.Fatalf("Transfers.All: %v", iterErr)
		}
		trCount++
	}
	if trCount != 1 {
		t.Fatalf("Transfers.All count = %d", trCount)
	}
	if _, _, canErr := c.Transfers.Cancel(ctx, "tr_1"); canErr != nil {
		t.Fatalf("Transfers.Cancel: %v", canErr)
	}

	// Bills (5)
	if b, _, bErr := c.Bills.Create(ctx, asaas.BillCreate{IdentificationField: "00190000090275928800021932978170187890000005000"}); bErr != nil || b.ID != "bill_1" {
		t.Fatalf("Bills.Create: %+v %v", b, bErr)
	}
	if _, _, bErr := c.Bills.Get(ctx, "bill_1"); bErr != nil {
		t.Fatalf("Bills.Get: %v", bErr)
	}
	billCount := 0
	for b, iterErr := range c.Bills.All(ctx, asaas.BillListOptions{Status: asaas.BillStatusPending}) {
		if iterErr != nil || b.ID != "bill_1" {
			t.Fatalf("Bills.All: %v", iterErr)
		}
		billCount++
	}
	if billCount != 1 {
		t.Fatalf("Bills.All count = %d", billCount)
	}
	simBill, _, err := c.Bills.Simulate(ctx, asaas.BillSimulateRequest{IdentificationField: new("0019")})
	if err != nil || simBill.BankSlipInfo == nil || simBill.BankSlipInfo.BeneficiaryCPFCNPJ != "11144477735" {
		t.Fatalf("Bills.Simulate: %v", err)
	}
	if _, _, bErr := c.Bills.Cancel(ctx, "bill_1"); bErr != nil {
		t.Fatalf("Bills.Cancel: %v", bErr)
	}

	// Anticipations (8)
	if ant, _, aErr := c.Anticipations.Create(ctx, asaas.AnticipationCreate{
		Payment:   "pay_1",
		Documents: []asaas.UploadFile{asaas.UploadFileFromBytes("nf.pdf", []byte("%PDF-1.4"))},
	}); aErr != nil || ant.ID != "ant_1" {
		t.Fatalf("Anticipations.Create: %+v %v", ant, aErr)
	}
	if _, _, aErr := c.Anticipations.Get(ctx, "ant_1"); aErr != nil {
		t.Fatalf("Anticipations.Get: %v", aErr)
	}
	antCount := 0
	for a, iterErr := range c.Anticipations.All(ctx, asaas.AnticipationListOptions{Status: asaas.AnticipationStatusPending}) {
		if iterErr != nil || a.ID != "ant_1" {
			t.Fatalf("Anticipations.All: %v", iterErr)
		}
		antCount++
	}
	if antCount != 1 {
		t.Fatalf("Anticipations.All count = %d", antCount)
	}
	if simAnt, _, aErr := c.Anticipations.Simulate(ctx, asaas.AnticipationSimulateRequest{Payment: new("pay_1")}); aErr != nil || simAnt.Fee.Minor() != 1500 {
		t.Fatalf("Anticipations.Simulate: %+v %v", simAnt, aErr)
	}
	if _, _, aErr := c.Anticipations.Cancel(ctx, "ant_1"); aErr != nil {
		t.Fatalf("Anticipations.Cancel: %v", aErr)
	}
	if lim, _, aErr := c.Anticipations.Limits(ctx); aErr != nil || lim.CreditCard.Available.Minor() != 800000 {
		t.Fatalf("Anticipations.Limits: %+v %v", lim, aErr)
	}
	if cfg, _, aErr := c.Anticipations.GetConfiguration(ctx); aErr != nil || !cfg.CreditCardAutomaticEnabled {
		t.Fatalf("Anticipations.GetConfiguration: %+v %v", cfg, aErr)
	}
	if cfg, _, aErr := c.Anticipations.UpdateConfiguration(ctx, asaas.AnticipationConfiguration{CreditCardAutomaticEnabled: true}); aErr != nil || !cfg.CreditCardAutomaticEnabled {
		t.Fatalf("Anticipations.UpdateConfiguration: %+v %v", cfg, aErr)
	}

	// Finance (3) + Extrato (1)
	if bal, _, fErr := c.Finance.Balance(ctx); fErr != nil || bal.Balance.Minor() != 254075 {
		t.Fatalf("Finance.Balance: %+v %v", bal, fErr)
	}
	if pst, _, fErr := c.Finance.PaymentStatistics(ctx, asaas.PaymentStatisticsOptions{Status: asaas.PaymentStatusReceived, Anticipated: new(false)}); fErr != nil || pst.Quantity != 12 {
		t.Fatalf("Finance.PaymentStatistics: %+v %v", pst, fErr)
	}
	if sst, _, fErr := c.Finance.SplitStatistics(ctx); fErr != nil || sst.Income.Minor() != 30000 {
		t.Fatalf("Finance.SplitStatistics: %+v %v", sst, fErr)
	}
	ftxCount := 0
	for ft, iterErr := range c.Finance.AllTransactions(ctx, asaas.FinancialTransactionListOptions{
		StartDate:  mustDate(t, "2026-07-01"),
		FinishDate: mustDate(t, "2026-07-31"),
		Order:      "asc",
	}) {
		if iterErr != nil || ft.ID != "ftx_1" {
			t.Fatalf("Finance.AllTransactions: %v", iterErr)
		}
		ftxCount++
	}
	if ftxCount != 1 {
		t.Fatalf("Finance.AllTransactions count = %d", ftxCount)
	}

	// Redaction checks for bank account, Pix key, and third-party beneficiary document (fmt and slog redacted; JSON stays intact).
	secrets := []string{"Terceiro Banco", "11144477735", "998877", "terceiro@example.com", "Beneficiario Secreto"}
	for name, val := range map[string]any{
		"trReq":        trReq,
		"trBankReq":    trReq.BankAccount,
		"trBankResp":   tr.BankAccount,
		"billSlipInfo": simBill.BankSlipInfo,
	} {
		var logBuf bytes.Buffer
		slog.New(slog.NewJSONHandler(&logBuf, nil)).Info("x", "v", val)
		combined := fmt.Sprintf("%v %+v %#v %d %x %s", val, val, val, val, val, logBuf.String())
		for _, sec := range secrets {
			if strings.Contains(combined, sec) {
				t.Fatalf("%s leaked %q: %s", name, sec, combined)
			}
		}
	}
	// Verify JSON round-trip preserves Transfer fields.
	trBytes, err := json.Marshal(tr)
	if err != nil {
		t.Fatalf("Marshal Transfer: %v", err)
	}
	var trRoundTrip asaas.Transfer
	if err := json.Unmarshal(trBytes, &trRoundTrip); err != nil || trRoundTrip.ID != tr.ID || trRoundTrip.BankAccount == nil || trRoundTrip.BankAccount.Account != "998877" {
		t.Fatalf("Transfer round-trip failed: %+v %v", trRoundTrip, err)
	}
}

// TestMoneyMovingOperationsNeverRetryOn500OrDrop proves that Transfer,
// InternalTransfer, Bill payment, and Anticipation each make exactly ONE HTTP
// call on HTTP 500 and on a dropped connection.
func TestMoneyMovingOperationsNeverRetryOn500OrDrop(t *testing.T) {
	t.Parallel()
	policy := asaas.RetryPolicy{MaxAttempts: 4, MinDelay: time.Millisecond, MaxDelay: 5 * time.Millisecond}
	ctx := context.Background()

	runMode := func(t *testing.T, mode string, handler func(*atomic.Int32) http.HandlerFunc) {
		t.Helper()
		var calls atomic.Int32
		srv := httptest.NewServer(handler(&calls))
		defer srv.Close()

		c, err := asaas.NewClient(asaas.WithBaseURL(srv.URL+"/v3"), asaas.WithRetry(policy))
		if err != nil {
			t.Fatalf("NewClient: %v", err)
		}

		ops := []struct {
			name string
			fn   func() error
		}{
			{"Transfers.Create", func() error {
				_, _, e := c.Transfers.Create(ctx, asaas.TransferCreate{Value: mustBRL(t, 1000)})
				return e
			}},
			{"Transfers.CreateInternal", func() error {
				_, _, e := c.Transfers.CreateInternal(ctx, asaas.TransferInternalCreate{Value: mustBRL(t, 1000), WalletID: "wal_1"})
				return e
			}},
			{"Bills.Create", func() error {
				_, _, e := c.Bills.Create(ctx, asaas.BillCreate{IdentificationField: "00190000"})
				return e
			}},
			{"Anticipations.Create", func() error {
				_, _, e := c.Anticipations.Create(ctx, asaas.AnticipationCreate{Payment: "pay_1"})
				return e
			}},
		}

		for _, op := range ops {
			calls.Store(0)
			opErr := op.fn()
			if opErr == nil {
				t.Fatalf("%s (%s): expected error, got nil", op.name, mode)
			}
			if mode == "500" && !errors.Is(opErr, asaas.ErrServer) {
				t.Fatalf("%s (500): err = %v, want ErrServer", op.name, opErr)
			}
			if got := calls.Load(); got != 1 {
				t.Fatalf("%s (%s): calls = %d, want 1", op.name, mode, got)
			}
		}
	}

	t.Run("500", func(t *testing.T) {
		t.Parallel()
		runMode(t, "500", func(calls *atomic.Int32) http.HandlerFunc {
			return func(w http.ResponseWriter, _ *http.Request) {
				calls.Add(1)
				w.WriteHeader(http.StatusInternalServerError)
			}
		})
	})

	t.Run("connection_drop", func(t *testing.T) {
		t.Parallel()
		runMode(t, "connection_drop", func(calls *atomic.Int32) http.HandlerFunc {
			return func(w http.ResponseWriter, _ *http.Request) {
				calls.Add(1)
				if hj, ok := w.(http.Hijacker); ok {
					conn, _, err := hj.Hijack()
					if err == nil {
						_ = conn.Close()
					}
				}
			}
		})
	})
}

// TestTransferRequestRedactsJSON proves that TransferCreate and
// TransferBankAccountRequest redact sensitive fields in public json.Marshal
// while Transfers.Create sends the unredacted wire payload.
func TestTransferRequestRedactsJSON(t *testing.T) {
	t.Parallel()

	const (
		secretCPF     = "11144477735"
		secretAccount = "99887766"
		secretPixKey  = "pix-secret@example.com"
	)

	req := asaas.TransferCreate{
		Value:         mustBRL(t, 25000),
		PixAddressKey: new(secretPixKey),
		BankAccount: &asaas.TransferBankAccountRequest{
			OwnerName:    "Ana Maria",
			CPFCNPJ:      secretCPF,
			Agency:       "0001",
			Account:      secretAccount,
			AccountDigit: "5",
		},
	}

	for _, tc := range []struct {
		name string
		val  any
	}{
		{"TransferCreate", req},
		{"TransferBankAccountRequest", *req.BankAccount},
	} {
		raw, err := json.Marshal(tc.val)
		if err != nil {
			t.Fatalf("json.Marshal(%s): %v", tc.name, err)
		}
		for _, secret := range []string{secretCPF, secretAccount, secretPixKey} {
			if strings.Contains(string(raw), secret) {
				t.Errorf("json.Marshal(%s) leaked %q: %s", tc.name, secret, raw)
			}
		}
	}

	var gotBody []byte
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		gotBody, _ = io.ReadAll(r.Body)
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, `{"object":"transfer","id":"tr_1","value":250.00,"status":"PENDING"}`)
	})
	if _, _, err := c.Transfers.Create(context.Background(), req); err != nil {
		t.Fatalf("Transfers.Create: %v", err)
	}
	for _, want := range []string{secretCPF, secretAccount, secretPixKey} {
		if !strings.Contains(string(gotBody), want) {
			t.Errorf("wire body missing %q: %s", want, gotBody)
		}
	}
}
