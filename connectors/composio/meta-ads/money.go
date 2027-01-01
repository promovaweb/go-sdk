package metaads

import (
	"fmt"
	"strconv"
	"strings"
)

// MetaCurrenciesDocURL is the official Meta Marketing API reference for
// supported currencies and currency offsets (minor units vs zero-decimal).
const MetaCurrenciesDocURL = "https://developers.facebook.com/docs/marketing-api/currencies"

// MaxSafeMoneyUnits is the largest integer (2^53 = 9007199254740992) that
// converts to JSON float64 without precision loss. Values above this limit are
// rejected with [ErrInvalidMoney].
const MaxSafeMoneyUnits int64 = 1 << 53

// metaCurrencyOffsets maps ISO-4217 currency codes supported by the Meta
// Marketing API to their currency_offset (1 for zero-decimal currencies, 100
// for two-decimal currencies). Unknown currencies are rejected with
// [ErrUnknownCurrency] rather than assuming 100.
//
// Reference: https://developers.facebook.com/docs/marketing-api/currencies
var metaCurrencyOffsets = map[string]int64{
	// Zero-decimal / offset-1 currencies in Meta Marketing API.
	"CLP": 1,
	"COP": 1,
	"CRC": 1,
	"HUF": 1,
	"IDR": 1,
	"ISK": 1,
	"JPY": 1,
	"KRW": 1,
	"PYG": 1,
	"TWD": 1,
	"VND": 1,

	// Two-decimal / offset-100 currencies in Meta Marketing API.
	"AED": 100,
	"ARS": 100,
	"AUD": 100,
	"BDT": 100,
	"BGN": 100,
	"BHD": 100,
	"BOB": 100,
	"BRL": 100,
	"CAD": 100,
	"CHF": 100,
	"CNY": 100,
	"CZK": 100,
	"DKK": 100,
	"DZD": 100,
	"EGP": 100,
	"EUR": 100,
	"GBP": 100,
	"GTQ": 100,
	"HKD": 100,
	"HNL": 100,
	"HRK": 100,
	"ILS": 100,
	"INR": 100,
	"IQD": 100,
	"JOD": 100,
	"KES": 100,
	"KWD": 100,
	"LKR": 100,
	"MAD": 100,
	"MOP": 100,
	"MXN": 100,
	"MYR": 100,
	"NGN": 100,
	"NIO": 100,
	"NOK": 100,
	"NZD": 100,
	"PEN": 100,
	"PHP": 100,
	"PKR": 100,
	"PLN": 100,
	"QAR": 100,
	"RON": 100,
	"RUB": 100,
	"SAR": 100,
	"SEK": 100,
	"SGD": 100,
	"THB": 100,
	"TRY": 100,
	"UAH": 100,
	"USD": 100,
	"UYU": 100,
	"VES": 100,
	"ZAR": 100,
}

// CurrencyOffset returns the Meta Marketing API currency offset (1 for
// zero-decimal currencies, 100 for standard two-decimal currencies).
// Unknown currencies return [ErrUnknownCurrency].
func CurrencyOffset(code string) (int64, error) {
	norm := strings.ToUpper(strings.TrimSpace(code))
	offset, ok := metaCurrencyOffsets[norm]
	if !ok {
		return 0, fmt.Errorf("%w: %q", ErrUnknownCurrency, norm)
	}
	return offset, nil
}

// Money represents a monetary budget or bid amount in the smallest unit
// (minor units) of a supported Meta Ads currency, avoiding floating-point
// rounding errors.
type Money struct {
	// MinorUnits is the positive integer amount in the currency's smallest
	// unit (for example, 5000 for BRL 50.00, or 2000 for JPY 2000).
	MinorUnits int64
	// Currency is the 3-letter ISO-4217 currency code (for example, "BRL",
	// "USD", or "JPY").
	Currency string
}

// NewMoney validates and constructs a [Money] value.
func NewMoney(minorUnits int64, currency string) (Money, error) {
	norm := strings.ToUpper(strings.TrimSpace(currency))
	if _, err := CurrencyOffset(norm); err != nil {
		return Money{}, err
	}
	if minorUnits <= 0 || minorUnits > MaxSafeMoneyUnits {
		return Money{}, fmt.Errorf("%w: got %d", ErrInvalidMoney, minorUnits)
	}
	return Money{
		MinorUnits: minorUnits,
		Currency:   norm,
	}, nil
}

// Validate checks that m has a known Meta Ads currency and a positive amount.
func (m Money) Validate() error {
	_, err := NewMoney(m.MinorUnits, m.Currency)
	return err
}

// Offset returns the Meta currency offset (1 or 100) for m.Currency.
func (m Money) Offset() (int64, error) {
	return CurrencyOffset(m.Currency)
}

// String formats m as a human-readable amount using integer arithmetic.
func (m Money) String() string {
	norm := strings.ToUpper(strings.TrimSpace(m.Currency))
	offset, err := CurrencyOffset(norm)
	if err != nil {
		return fmt.Sprintf("%s %d", norm, m.MinorUnits)
	}
	if offset == 1 {
		return fmt.Sprintf("%s %d", norm, m.MinorUnits)
	}
	sign := ""
	val := m.MinorUnits
	if val < 0 {
		sign = "-"
		val = -val
	}
	return fmt.Sprintf("%s %s%d.%02d", norm, sign, val/offset, val%offset)
}

// validateMoneyForAccount ensures m is valid and its currency matches
// accountCurrency.
func validateMoneyForAccount(m *Money, accountCurrency string) error {
	if m == nil {
		return nil
	}
	if err := m.Validate(); err != nil {
		return err
	}
	acctCur := strings.ToUpper(strings.TrimSpace(accountCurrency))
	if _, err := CurrencyOffset(acctCur); err != nil {
		return err
	}
	mCur := strings.ToUpper(strings.TrimSpace(m.Currency))
	if mCur != acctCur {
		return fmt.Errorf("%w: budget is %s, account currency is %s", ErrCurrencyMismatch, mCur, acctCur)
	}
	return nil
}

// parseOptionalMoneyString parses a Meta Graph API minor-unit integer string
// (such as "5000") into *Money without using float64. Empty or "0" returns nil.
func parseOptionalMoneyString(raw string, currency string) (*Money, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" || trimmed == "0" {
		return nil, nil
	}
	n, err := strconv.ParseInt(trimmed, 10, 64)
	if err != nil {
		return nil, fmt.Errorf("metaads: invalid budget integer %q: %w", trimmed, err)
	}
	if n <= 0 {
		return nil, nil
	}
	m := Money{
		MinorUnits: n,
		Currency:   strings.ToUpper(strings.TrimSpace(currency)),
	}
	return &m, nil
}
