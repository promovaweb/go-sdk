package asaas_test

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/promovaweb/go-sdk/connectors/asaas"
)

// TestCreditCardsAllOperations verifies all 3 Cartão de crédito endpoints
// (Tokenize, GetPreAuthorizationConfig, UpdatePreAuthorizationConfig) and
// proves 500 on Tokenize makes only one HTTP call.
func TestCreditCardsAllOperations(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.Method + " " + r.URL.Path {
		case "POST /v3/creditCard/tokenizeCreditCard":
			_, _ = w.Write([]byte(`{"creditCardNumber":"8829","creditCardBrand":"VISA","creditCardToken":"tok_fictitious_a75a1d98"}`))
		case "GET /v3/creditCard/preAuthorization/config", "POST /v3/creditCard/preAuthorization/config":
			_, _ = w.Write([]byte(`{"daysToExpire":5}`))
		default:
			http.NotFound(w, r)
		}
	})

	tok, _, err := c.CreditCards.Tokenize(ctx, asaas.CreditCardTokenizeRequest{
		Customer: "cus_G7Dvo4iphUNk",
		CreditCard: asaas.CreditCard{
			HolderName:  "Jane Fictitious",
			Number:      "4000000000008829",
			ExpiryMonth: "12",
			ExpiryYear:  "2030",
			CCV:         "987",
		},
		CreditCardHolderInfo: asaas.CreditCardHolderInfo{
			Name:          "Jane Fictitious",
			Email:         "jane@example.com",
			CPFCNPJ:       "11144477735",
			PostalCode:    "01001000",
			AddressNumber: "100",
			Phone:         "1130001000",
		},
		RemoteIP: "198.51.100.25",
	})
	if err != nil {
		t.Fatalf("Tokenize: %v", err)
	}
	if tok.CreditCardNumber != "8829" || tok.CreditCardBrand != asaas.CreditCardBrandVisa || tok.CreditCardToken != "tok_fictitious_a75a1d98" {
		t.Fatalf("unexpected token response")
	}

	cfg, _, err := c.CreditCards.GetPreAuthorizationConfig(ctx)
	if err != nil || cfg.DaysToExpire != 5 {
		t.Fatalf("GetPreAuthorizationConfig: %+v %v", cfg, err)
	}
	upd, _, err := c.CreditCards.UpdatePreAuthorizationConfig(ctx, asaas.CreditCardPreAuthorizationConfig{DaysToExpire: 5})
	if err != nil || upd.DaysToExpire != 5 {
		t.Fatalf("UpdatePreAuthorizationConfig: %+v %v", upd, err)
	}

	// Prove 500 on Tokenize makes only 1 call.
	var calls atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer srv.Close()

	c500, err := asaas.NewClient(
		asaas.WithBaseURL(srv.URL+"/v3"),
		asaas.WithRetry(asaas.RetryPolicy{MaxAttempts: 3, MinDelay: time.Millisecond, MaxDelay: 5 * time.Millisecond}),
	)
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}
	_, _, err = c500.CreditCards.Tokenize(ctx, asaas.CreditCardTokenizeRequest{
		Customer:   "cus_1",
		CreditCard: asaas.CreditCard{Number: "4000000000008829"},
		RemoteIP:   "198.51.100.1",
	})
	if !errors.Is(err, asaas.ErrServer) || calls.Load() != 1 {
		t.Fatalf("Tokenize 500: err=%v calls=%d, want ErrServer and 1 call", err, calls.Load())
	}
}

// TestCreditCardRedaction proves that card numbers, CVVs, card tokens, and
// cardholder PII never appear in String(), GoString(), fmt formatting, or slog
// structured logs.
func TestCreditCardRedaction(t *testing.T) {
	t.Parallel()

	sensitive := []string{
		"4000000000008829",
		"987",
		"tok_secret_card_token_xyz",
		"Jane Secret Holder",
		"jane.secret@example.com",
		"11144477735",
	}

	card := asaas.CreditCard{
		HolderName:  "Jane Secret Holder",
		Number:      "4000000000008829",
		ExpiryMonth: "12",
		ExpiryYear:  "2030",
		CCV:         "987",
	}
	holder := asaas.CreditCardHolderInfo{
		Name:          "Jane Secret Holder",
		Email:         "jane.secret@example.com",
		CPFCNPJ:       "11144477735",
		PostalCode:    "01001000",
		AddressNumber: "100",
		Phone:         "1130001000",
	}
	info := asaas.CreditCardInfo{
		CreditCardNumber: "8829",
		CreditCardBrand:  asaas.CreditCardBrandVisa,
		CreditCardToken:  "tok_secret_card_token_xyz",
	}
	pCard := asaas.PaymentCard{
		HolderName:  "Jane Secret Holder",
		Number:      "4000000000008829",
		ExpiryMonth: "12",
		ExpiryYear:  "2030",
		CCV:         "987",
		Holder: &asaas.PaymentCardHolder{
			Name:       "Jane Secret Holder",
			Email:      "jane.secret@example.com",
			CPFCNPJ:    "11144477735",
			PostalCode: "01001000",
		},
	}

	values := []any{
		card,
		holder,
		info,
		pCard,
		*pCard.Holder,
		asaas.CreditCardTokenizeRequest{Customer: "cus_1", CreditCard: card, CreditCardHolderInfo: holder, RemoteIP: "198.51.100.1"},
		asaas.PaymentCreateWithCreditCard{Customer: "cus_1", CreditCard: &card, CreditCardHolderInfo: &holder, CreditCardToken: new("tok_secret_card_token_xyz")},
		asaas.PaymentPayWithCreditCard{CreditCard: &card, CreditCardHolderInfo: &holder, CreditCardToken: new("tok_secret_card_token_xyz")},
		asaas.PaymentPayWithCard{CardType: asaas.CardTransactionTypeCredit, Card: &pCard, CardToken: new("tok_secret_card_token_xyz")},
		asaas.InstallmentCreateWithCreditCard{Customer: "cus_1", CreditCard: &card, CreditCardHolderInfo: &holder, CreditCardToken: new("tok_secret_card_token_xyz")},
	}

	var logBuf bytes.Buffer
	logger := slog.New(slog.NewJSONHandler(&logBuf, &slog.HandlerOptions{
		ReplaceAttr: func(_ []string, a slog.Attr) slog.Attr {
			if a.Key == slog.TimeKey {
				return slog.Attr{}
			}
			return a
		},
	}))

	for i, v := range values {
		formatted := fmt.Sprintf("%v | %+v | %#v", v, v, v)
		logger.Info("check", "item", v)
		combined := formatted + "\n" + logBuf.String()
		for _, secret := range sensitive {
			if strings.Contains(combined, secret) {
				t.Fatalf("value[%d] (%T) leaked %q in output: %s", i, v, secret, combined)
			}
		}
	}
}
