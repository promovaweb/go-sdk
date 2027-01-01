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
	"strings"
	"testing"

	"github.com/promovaweb/go-sdk/connectors/asaas"
)

// TestAmbiguous2xxResponsesReturnResponseDecodeError verifies that empty, null,
// missing-id, truncated, HTML, and invalid-decimal 2xx responses all return
// *ResponseDecodeError.
func TestAmbiguous2xxResponsesReturnResponseDecodeError(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	in := asaas.PaymentCreate{
		Customer:    "cus_1",
		BillingType: asaas.BillingTypePix,
		Value:       mustBRL(t, 1000),
		DueDate:     mustDate(t, "2027-01-10"),
	}

	cases := map[string]http.HandlerFunc{
		"empty": func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(http.StatusOK)
		},
		"null": func(w http.ResponseWriter, _ *http.Request) {
			_, _ = fmt.Fprint(w, "null")
		},
		"missing_id": func(w http.ResponseWriter, _ *http.Request) {
			_, _ = fmt.Fprint(w, "{}")
		},
		"truncated": func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("Content-Length", "999")
			_, _ = fmt.Fprint(w, `{"id":"pay_1"`)
		},
		"html": func(w http.ResponseWriter, _ *http.Request) {
			_, _ = fmt.Fprint(w, "<html>gateway</html>")
		},
		"invalid_money": func(w http.ResponseWriter, _ *http.Request) {
			_, _ = fmt.Fprint(w, `{"id":"pay_1","value":10.555}`)
		},
	}

	for name, h := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			c := newTestClient(t, h)
			p, _, err := c.Payments.Create(ctx, in)
			var decErr *asaas.ResponseDecodeError
			if !errors.As(err, &decErr) {
				t.Fatalf("%s: expected *ResponseDecodeError, got p=%+v err=%v", name, p, err)
			}
			if p.ID != "" {
				t.Fatalf("%s: expected empty p.ID on decode error, got %q", name, p.ID)
			}
		})
	}
}

// TestSensitiveRedactionAllVerbsJSONAndWire verifies that card, holder, and
// token data never leak in fmt (%v, %+v, %#v, %s, %q, %x, %d), slog JSON/Text,
// slices, or wrapper structs, while the HTTP API still receives the real fields.
func TestSensitiveRedactionAllVerbsJSONAndWire(t *testing.T) {
	t.Parallel()

	card := asaas.CreditCard{
		HolderName:  "ZTITULAR",
		Number:      "4111222233334444",
		ExpiryMonth: "12",
		ExpiryYear:  "2031",
		CCV:         "987",
	}
	hi := asaas.CreditCardHolderInfo{
		Name:          "ZTITULAR",
		Email:         "zz@example.com",
		CPFCNPJ:       "24971563792",
		Phone:         "4738010919",
		PostalCode:    "89223005",
		AddressNumber: "100",
	}
	pc := asaas.PaymentCard{
		HolderName:  "ZTITULAR",
		Number:      "4111222233334444",
		ExpiryMonth: "12",
		ExpiryYear:  "2031",
		CCV:         "987",
		Holder: &asaas.PaymentCardHolder{
			Name:       "ZTITULAR",
			Email:      "zz@example.com",
			CPFCNPJ:    "24971563792",
			PostalCode: "89223005",
		},
	}
	tok := "tok_secreto"
	cc := asaas.PaymentCreateWithCreditCard{
		Customer:             "cus_1",
		BillingType:          asaas.BillingTypeCreditCard,
		Value:                mustBRL(t, 1000),
		DueDate:              mustDate(t, "2027-01-10"),
		CreditCard:           &card,
		CreditCardHolderInfo: &hi,
		CreditCardToken:      &tok,
		RemoteIP:             "198.51.100.1",
	}
	pw := asaas.PaymentPayWithCreditCard{CreditCard: &card, CreditCardHolderInfo: &hi, CreditCardToken: &tok}
	tr := asaas.CreditCardTokenizeRequest{Customer: "cus_1", CreditCard: card, CreditCardHolderInfo: hi, RemoteIP: "198.51.100.1"}
	ic := asaas.InstallmentCreateWithCreditCard{
		InstallmentCount:     3,
		Customer:             "cus_1",
		BillingType:          asaas.BillingTypeCreditCard,
		DueDate:              mustDate(t, "2027-01-10"),
		CreditCard:           &card,
		CreditCardHolderInfo: &hi,
		CreditCardToken:      &tok,
		RemoteIP:             "198.51.100.1",
	}
	inf := asaas.CreditCardInfo{CreditCardNumber: "4444", CreditCardBrand: asaas.CreditCardBrandVisa, CreditCardToken: tok}
	pwc := asaas.PaymentPayWithCard{CardType: asaas.CardTransactionTypeCredit, Card: &pc, CardToken: &tok}

	secrets := []string{"4111222233334444", "987", "ZTITULAR", "24971563792", "tok_secreto", "34313131323232"}
	responseSubjects := map[string]any{
		"info": inf,
		"pay":  asaas.Payment{ID: "pay_1", CreditCard: &inf},
		"bill": asaas.PaymentBillingInfo{CreditCard: &inf},
	}
	cardInputSubjects := map[string]any{
		"card":        card,
		"*card":       &card,
		"[]card":      []asaas.CreditCard{card},
		"holder":      hi,
		"PaymentCard": pc,
		"cc":          cc,
		"*cc":         &cc,
		"pw":          pw,
		"tok":         tr,
		"ic":          ic,
		"pwc":         pwc,
		"wrap": struct {
			A asaas.PaymentCreateWithCreditCard
		}{cc},
	}

	noTime := &slog.HandlerOptions{
		ReplaceAttr: func(_ []string, a slog.Attr) slog.Attr {
			if a.Key == slog.TimeKey {
				return slog.Attr{}
			}
			return a
		},
	}

	for name, val := range cardInputSubjects {
		var logBuf bytes.Buffer
		slog.New(slog.NewJSONHandler(&logBuf, noTime)).Info("x", "v", val)
		slog.New(slog.NewTextHandler(&logBuf, noTime)).Info("x", "v", val)
		jsonBytes, _ := json.Marshal(val)
		outputs := map[string]string{
			"%v":   fmt.Sprintf("%v", val),
			"%+v":  fmt.Sprintf("%+v", val),
			"%#v":  fmt.Sprintf("%#v", val),
			"%s":   fmt.Sprintf("%s", val),
			"%q":   fmt.Sprintf("%q", val),
			"%x":   fmt.Sprintf("%x", val),
			"%d":   fmt.Sprintf("%d", val),
			"slog": logBuf.String(),
			"json": string(jsonBytes),
		}
		for kind, out := range outputs {
			for _, sec := range secrets {
				if strings.Contains(out, sec) {
					t.Fatalf("leak in %s via %s: found %q in %s", name, kind, sec, out)
				}
			}
		}
	}
	for name, val := range responseSubjects {
		var logBuf bytes.Buffer
		if name == "info" {
			slog.New(slog.NewJSONHandler(&logBuf, noTime)).Info("x", "v", val)
		}
		slog.New(slog.NewTextHandler(&logBuf, noTime)).Info("x", "v", val)
		outputs := map[string]string{
			"%v":   fmt.Sprintf("%v", val),
			"%+v":  fmt.Sprintf("%+v", val),
			"%#v":  fmt.Sprintf("%#v", val),
			"%s":   fmt.Sprintf("%s", val),
			"%q":   fmt.Sprintf("%q", val),
			"%x":   fmt.Sprintf("%x", val),
			"%d":   fmt.Sprintf("%d", val),
			"slog": logBuf.String(),
		}
		for kind, out := range outputs {
			for _, sec := range secrets {
				if strings.Contains(out, sec) {
					t.Fatalf("leak in response %s via %s: found %q in %s", name, kind, sec, out)
				}
			}
		}
	}

	// Prove the API actually receives the real unredacted card/holder/token fields.
	var wireBody []byte
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		wireBody, _ = io.ReadAll(r.Body)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(samplePaymentJSON))
	})
	if _, _, err := c.Payments.CreateWithCreditCard(context.Background(), cc); err != nil {
		t.Fatalf("CreateWithCreditCard wire check: %v", err)
	}
	wire := string(wireBody)
	for _, mustSend := range []string{"4111222233334444", "987", "ZTITULAR", "24971563792", "tok_secreto"} {
		if !strings.Contains(wire, mustSend) {
			t.Fatalf("API wire payload missing real value %q: %s", mustSend, wire)
		}
	}
}

// TestAPIErrorMasksLuhnPANAndKeepsRawFields proves that 13-to-19-digit Luhn
// sequences are masked in Error() while raw Message/Errors remain intact.
func TestAPIErrorMasksLuhnPANAndKeepsRawFields(t *testing.T) {
	t.Parallel()

	// 4111111111111111 passes Luhn; 4111222233334444 does not (let's test both!).
	luhnPAN := "4111111111111111"
	nonLuhnID := "1234567890123456"
	c := newTestClient(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		_, _ = fmt.Fprintf(w, `{"errors":[{"code":"invalid_creditCard","description":"Cartao %s invalido ref %s"}]}`, luhnPAN, nonLuhnID)
	})

	_, _, err := c.Payments.Get(context.Background(), "pay_1")
	var apiErr *asaas.APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected *APIError, got %v", err)
	}
	if strings.Contains(apiErr.Error(), luhnPAN) {
		t.Fatalf("Error() leaked Luhn PAN: %s", apiErr.Error())
	}
	if !strings.Contains(apiErr.Error(), "[REDACTED]") {
		t.Fatalf("Error() should contain [REDACTED]: %s", apiErr.Error())
	}
	if !strings.Contains(apiErr.Error(), nonLuhnID) {
		t.Fatalf("Error() should preserve non-Luhn numeric ID %s: %s", nonLuhnID, apiErr.Error())
	}
	if !strings.Contains(apiErr.Message, luhnPAN) {
		t.Fatalf("raw Message should remain intact: %s", apiErr.Message)
	}
}

// TestRequiredFieldValidationAndNoNullValue verifies local validation before
// HTTP dispatch and proves PaymentCreate never marshals `"value": null`.
func TestRequiredFieldValidationAndNoNullValue(t *testing.T) {
	t.Parallel()

	called := false
	c := newTestClient(t, func(w http.ResponseWriter, _ *http.Request) {
		called = true
		w.WriteHeader(http.StatusOK)
	})
	ctx := context.Background()

	// PaymentCreate without Value must never emit `"value": null`.
	raw, err := json.Marshal(asaas.PaymentCreate{
		Customer:    "cus_1",
		BillingType: asaas.BillingTypePix,
		DueDate:     mustDate(t, "2027-01-10"),
	})
	if err != nil {
		t.Fatalf("Marshal PaymentCreate: %v", err)
	}
	if strings.Contains(string(raw), `"value":null`) || strings.Contains(string(raw), `"value": null`) {
		t.Fatalf("PaymentCreate emitted null value: %s", raw)
	}

	// Missing required fields fail locally before sending any HTTP request.
	if _, _, err := c.Payments.Create(ctx, asaas.PaymentCreate{Customer: "cus_1", BillingType: asaas.BillingTypePix}); err == nil || !strings.Contains(err.Error(), "value") {
		t.Fatalf("expected error naming value, got %v", err)
	}
	if _, _, err := c.Payments.Create(ctx, asaas.PaymentCreate{Customer: "cus_1", BillingType: asaas.BillingTypePix, Value: mustBRL(t, 1000)}); err == nil || !strings.Contains(err.Error(), "dueDate") {
		t.Fatalf("expected error naming dueDate, got %v", err)
	}
	if _, _, err := c.Installments.Create(ctx, asaas.InstallmentCreate{InstallmentCount: 3, Customer: "cus_1", BillingType: asaas.BillingTypeBoleto, DueDate: mustDate(t, "2027-01-10")}); err == nil || !strings.Contains(err.Error(), "value") {
		t.Fatalf("expected error naming value/totalValue, got %v", err)
	}
	if _, _, err := c.Customers.Create(ctx, asaas.CustomerCreate{Name: "Ana"}); err == nil || !strings.Contains(err.Error(), "cpfCnpj") {
		t.Fatalf("expected error naming cpfCnpj, got %v", err)
	}
	if called {
		t.Fatal("server should not have been called when required fields are missing")
	}

	// Huge exponents must fail immediately without hanging.
	for _, s := range []string{"1.5e-999999999", "1e999999999", "1.000000000000000000001e-50000000"} {
		var m asaas.Money
		if err := json.Unmarshal([]byte(s), &m); err == nil {
			t.Fatalf("Money accepted huge exponent %s", s)
		}
		var d asaas.Decimal
		if err := json.Unmarshal([]byte(s), &d); err == nil {
			t.Fatalf("Decimal accepted huge exponent %s", s)
		}
	}
}

// TestAllSensitiveTypesMethodsAndValidators exercises String, GoString, Format,
// LogValue, and MarshalJSON on every redacted type plus local validation errors
// across all A3 services.
func TestAllSensitiveTypesMethodsAndValidators(t *testing.T) {
	t.Parallel()

	type redactedLog interface {
		fmt.Stringer
		fmt.GoStringer
		fmt.Formatter
		slog.LogValuer
	}

	cardJSONRedacted := []json.Marshaler{
		asaas.CreditCard{Number: "4111222233334444"},
		asaas.CreditCardHolderInfo{CPFCNPJ: "11144477735"},
		asaas.PaymentCard{Number: "4111222233334444"},
		asaas.PaymentCardHolder{CPFCNPJ: "11144477735"},
		asaas.CreditCardTokenizeRequest{Customer: "cus_1"},
		asaas.PaymentCreateWithCreditCard{Customer: "cus_1"},
		asaas.PaymentPayWithCreditCard{},
		asaas.PaymentPayWithCard{},
		asaas.InstallmentCreateWithCreditCard{Customer: "cus_1"},
		asaas.SubscriptionCreateWithCreditCard{Customer: "cus_1"},
		asaas.SubscriptionUpdateCreditCard{},
	}
	for _, m := range cardJSONRedacted {
		b, err := m.MarshalJSON()
		if err != nil || string(b) != `"[REDACTED]"` {
			t.Fatalf("%T failed MarshalJSON redaction: %s %v", m, b, err)
		}
	}

	items := []redactedLog{
		asaas.CreditCard{Number: "4111222233334444"},
		asaas.CreditCardHolderInfo{CPFCNPJ: "11144477735"},
		asaas.CreditCardInfo{CreditCardToken: "tok_secret"},
		asaas.PaymentCard{Number: "4111222233334444"},
		asaas.PaymentCardHolder{CPFCNPJ: "11144477735"},
		asaas.CreditCardTokenizeRequest{Customer: "cus_1"},
		asaas.PaymentCreateWithCreditCard{Customer: "cus_1"},
		asaas.PaymentPayWithCreditCard{},
		asaas.PaymentPayWithCard{},
		asaas.InstallmentCreateWithCreditCard{Customer: "cus_1"},
		asaas.SubscriptionCreateWithCreditCard{Customer: "cus_1"},
		asaas.SubscriptionUpdateCreditCard{},
		asaas.CheckoutCustomerData{CPFCNPJ: new("11144477735")},
		asaas.PixAddressKey{Key: "pix@example.com"},
		asaas.PixExternalKeyOwner{CPFCNPJ: "11144477735"},
		asaas.PixExternalKey{Key: "pix@example.com"},
		asaas.PixStaticQRCodeCreate{AddressKey: new("pix@example.com")},
		asaas.PixQRCodeParty{CPFCNPJ: "11144477735"},
		asaas.PixQRCodeDecodeResult{PixKey: "pix@example.com"},
		asaas.PixTransactionExternalAccount{CPFCNPJ: "11144477735"},
		asaas.PixTransaction{AddressKey: "pix@example.com"},
		asaas.PixAutomaticImmediateQRCodeRequest{PixKey: new("pix@example.com")},
		asaas.PixAutomaticAuthorizationCreate{},
		asaas.PixRecurringExternalAccount{PixKey: "pix@example.com"},
		asaas.TransferBankAccount{Account: "998877"},
		asaas.TransferInternalAccount{Account: "998877"},
		asaas.TransferBankAccountRequest{Account: "998877"},
		asaas.TransferCreate{PixAddressKey: new("pix@example.com")},
		asaas.BillBankSlipInfo{BeneficiaryCPFCNPJ: "11144477735"},
	}

	for _, it := range items {
		if it.String() != "[REDACTED]" || !strings.Contains(it.GoString(), "[REDACTED]") {
			t.Fatalf("%T failed String/GoString redaction", it)
		}
		if fmt.Sprintf("%x", it) != "[REDACTED]" {
			t.Fatalf("%T failed Format redaction", it)
		}
		if it.LogValue().String() != "[REDACTED]" {
			t.Fatalf("%T failed LogValue redaction", it)
		}
	}

	// Local validation errors across A3 services (must fail without HTTP calls).
	c := newTestClient(t, func(w http.ResponseWriter, _ *http.Request) {
		t.Error("unexpected HTTP call on invalid input")
		w.WriteHeader(http.StatusInternalServerError)
	})
	ctx := context.Background()
	val := mustBRL(t, 1000)
	due := mustDate(t, "2027-01-10")

	invalidCalls := []error{
		func() error { _, _, e := c.Subscriptions.Create(ctx, asaas.SubscriptionCreate{}); return e }(),
		func() error {
			_, _, e := c.Subscriptions.Create(ctx, asaas.SubscriptionCreate{Customer: "c"})
			return e
		}(),
		func() error {
			_, _, e := c.Subscriptions.Create(ctx, asaas.SubscriptionCreate{Customer: "c", BillingType: asaas.BillingTypePix})
			return e
		}(),
		func() error {
			_, _, e := c.Subscriptions.Create(ctx, asaas.SubscriptionCreate{Customer: "c", BillingType: asaas.BillingTypePix, Value: val})
			return e
		}(),
		func() error {
			_, _, e := c.Subscriptions.Create(ctx, asaas.SubscriptionCreate{Customer: "c", BillingType: asaas.BillingTypePix, Value: val, NextDueDate: due})
			return e
		}(),
		func() error {
			_, _, e := c.Subscriptions.CreateWithCreditCard(ctx, asaas.SubscriptionCreateWithCreditCard{Customer: "c", BillingType: asaas.BillingTypeCreditCard, Value: val, NextDueDate: due, Cycle: asaas.SubscriptionCycleMonthly})
			return e
		}(),
		func() error {
			_, _, e := c.Subscriptions.UpdateCreditCard(ctx, "sub_1", asaas.SubscriptionUpdateCreditCard{})
			return e
		}(),
		func() error { _, _, e := c.PaymentLinks.Create(ctx, asaas.PaymentLinkCreate{}); return e }(),
		func() error { _, _, e := c.PaymentLinks.Create(ctx, asaas.PaymentLinkCreate{Name: "x"}); return e }(),
		func() error {
			_, _, e := c.PaymentLinks.Create(ctx, asaas.PaymentLinkCreate{Name: "x", BillingType: asaas.BillingTypePix})
			return e
		}(),
		func() error { _, _, e := c.Checkouts.Create(ctx, asaas.CheckoutSessionCreate{}); return e }(),
		func() error {
			_, _, e := c.Checkouts.Create(ctx, asaas.CheckoutSessionCreate{BillingTypes: []asaas.BillingType{asaas.BillingTypePix}})
			return e
		}(),
		func() error {
			_, _, e := c.Checkouts.Create(ctx, asaas.CheckoutSessionCreate{BillingTypes: []asaas.BillingType{asaas.BillingTypePix}, ChargeTypes: []asaas.ChargeType{asaas.ChargeTypeDetached}})
			return e
		}(),
		func() error { _, _, e := c.Pix.CreateKey(ctx, asaas.PixAddressKeyCreate{}); return e }(),
		func() error { _, _, e := c.Pix.LookupExternalKey(ctx, "", ""); return e }(),
		func() error { _, _, e := c.Pix.DecodeQRCode(ctx, asaas.PixQRCodeDecodeRequest{}); return e }(),
		func() error { _, _, e := c.Pix.PayQRCode(ctx, asaas.PixQRCodePayRequest{}); return e }(),
		func() error {
			_, _, e := c.Pix.PayQRCode(ctx, asaas.PixQRCodePayRequest{QRCode: asaas.PixQRCodePayInput{Payload: "000201"}})
			return e
		}(),
		func() error {
			_, e := c.Pix.Automatic.RetryPaymentInstruction(ctx, "i_1", asaas.PixAutomaticInstructionRetryRequest{})
			return e
		}(),
		func() error { _, _, e := c.Transfers.Create(ctx, asaas.TransferCreate{}); return e }(),
		func() error { _, _, e := c.Transfers.CreateInternal(ctx, asaas.TransferInternalCreate{}); return e }(),
		func() error {
			_, _, e := c.Transfers.CreateInternal(ctx, asaas.TransferInternalCreate{Value: val})
			return e
		}(),
		func() error { _, _, e := c.Bills.Create(ctx, asaas.BillCreate{}); return e }(),
		func() error { _, _, e := c.Anticipations.Create(ctx, asaas.AnticipationCreate{}); return e }(),
	}

	for i, err := range invalidCalls {
		if err == nil {
			t.Fatalf("invalidCalls[%d] returned nil, want validation error", i)
		}
	}
}
