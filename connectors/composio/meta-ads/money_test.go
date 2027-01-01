package metaads

import (
	"errors"
	"testing"
)

// TestCurrencyOffsetAndMoney verifies zero-decimal currencies, two-decimal
// currencies, rejection of unknown currencies (never defaulting to 100), and
// Money formatting without float64.
func TestCurrencyOffsetAndMoney(t *testing.T) {
	// Zero-decimal currencies (offset = 1).
	for _, code := range []string{"JPY", "jpy", " KRW ", "CLP", "COP", "CRC", "HUF", "IDR", "ISK", "PYG", "TWD", "VND"} {
		off, err := CurrencyOffset(code)
		if err != nil {
			t.Fatalf("CurrencyOffset(%q): %v", code, err)
		}
		if off != 1 {
			t.Fatalf("CurrencyOffset(%q) = %d, want 1", code, off)
		}
	}

	// Standard two-decimal currencies (offset = 100).
	for _, code := range []string{"BRL", "USD", "EUR", "GBP", "MXN"} {
		off, err := CurrencyOffset(code)
		if err != nil {
			t.Fatalf("CurrencyOffset(%q): %v", code, err)
		}
		if off != 100 {
			t.Fatalf("CurrencyOffset(%q) = %d, want 100", code, off)
		}
	}

	// Unknown currency MUST be rejected, never assumed to be 100.
	for _, bad := range []string{"", "ZZZ", "BTC", "INVALID"} {
		if _, err := CurrencyOffset(bad); !errors.Is(err, ErrUnknownCurrency) {
			t.Fatalf("CurrencyOffset(%q) = %v, want ErrUnknownCurrency", bad, err)
		}
	}

	// NewMoney validation.
	if _, err := NewMoney(0, "BRL"); !errors.Is(err, ErrInvalidMoney) {
		t.Fatalf("expected ErrInvalidMoney for 0, got %v", err)
	}
	if _, err := NewMoney(-100, "BRL"); !errors.Is(err, ErrInvalidMoney) {
		t.Fatalf("expected ErrInvalidMoney for negative, got %v", err)
	}
	if _, err := NewMoney(MaxSafeMoneyUnits, "JPY"); err != nil {
		t.Fatalf("expected MaxSafeMoneyUnits (2^53) to be accepted, got %v", err)
	}
	if _, err := NewMoney(MaxSafeMoneyUnits+1, "JPY"); !errors.Is(err, ErrInvalidMoney) {
		t.Fatalf("expected ErrInvalidMoney above 2^53, got %v", err)
	}
	if _, err := NewMoney(500, "ZZZ"); !errors.Is(err, ErrUnknownCurrency) {
		t.Fatalf("expected ErrUnknownCurrency, got %v", err)
	}

	brl, err := NewMoney(5050, "brl")
	if err != nil {
		t.Fatalf("NewMoney BRL: %v", err)
	}
	if brl.String() != "BRL 50.50" {
		t.Fatalf("BRL String() = %q, want BRL 50.50", brl.String())
	}
	if off, offErr := brl.Offset(); offErr != nil || off != 100 {
		t.Fatalf("BRL Offset() = %d, %v", off, offErr)
	}

	jpy, err := NewMoney(2000, "JPY")
	if err != nil {
		t.Fatalf("NewMoney JPY: %v", err)
	}
	if jpy.String() != "JPY 2000" {
		t.Fatalf("JPY String() = %q, want JPY 2000", jpy.String())
	}

	// Negative/unknown Money.String formatting edge cases.
	if got := (Money{MinorUnits: -505, Currency: "USD"}).String(); got != "USD -5.05" {
		t.Fatalf("negative USD String() = %q", got)
	}
	if got := (Money{MinorUnits: 100, Currency: "ZZZ"}).String(); got != "ZZZ 100" {
		t.Fatalf("unknown Money String() = %q", got)
	}

	// validateMoneyForAccount checks.
	if vErr := validateMoneyForAccount(nil, "BRL"); vErr != nil {
		t.Fatalf("nil money should succeed: %v", vErr)
	}
	badMoney := Money{MinorUnits: 0, Currency: "BRL"}
	if vErr := validateMoneyForAccount(&badMoney, "BRL"); !errors.Is(vErr, ErrInvalidMoney) {
		t.Fatalf("expected ErrInvalidMoney, got %v", vErr)
	}
	if vErr := validateMoneyForAccount(&brl, "ZZZ"); !errors.Is(vErr, ErrUnknownCurrency) {
		t.Fatalf("expected ErrUnknownCurrency for account, got %v", vErr)
	}
	if vErr := validateMoneyForAccount(&brl, "USD"); !errors.Is(vErr, ErrCurrencyMismatch) {
		t.Fatalf("expected ErrCurrencyMismatch, got %v", vErr)
	}
	if vErr := validateMoneyForAccount(&brl, "BRL"); vErr != nil {
		t.Fatalf("matching currency should succeed: %v", vErr)
	}

	// parseOptionalMoneyString checks.
	if m, pErr := parseOptionalMoneyString("", "BRL"); pErr != nil || m != nil {
		t.Fatalf("empty budget = %v, %v", m, pErr)
	}
	if m, pErr := parseOptionalMoneyString("0", "BRL"); pErr != nil || m != nil {
		t.Fatalf("zero budget = %v, %v", m, pErr)
	}
	if m, pErr := parseOptionalMoneyString("-5", "BRL"); pErr != nil || m != nil {
		t.Fatalf("negative budget = %v, %v", m, pErr)
	}
	if _, pErr := parseOptionalMoneyString("abc", "BRL"); pErr == nil {
		t.Fatal("expected error for non-integer budget")
	}
	m, err := parseOptionalMoneyString("12500", "BRL")
	if err != nil || m == nil || m.MinorUnits != 12500 || m.Currency != "BRL" {
		t.Fatalf("parsed budget = %#v, %v", m, err)
	}
}
