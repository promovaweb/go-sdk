package asaas

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"math/big"
	"strconv"
	"strings"
)

// Currency identifies a currency by its three-letter ISO 4217 code.
type Currency string

// Supported currencies and their minor-unit decimal places.
const (
	// BRL is the Brazilian real, with 2 decimal places.
	BRL Currency = "BRL"
	// USD is the United States dollar, with 2 decimal places.
	USD Currency = "USD"
	// EUR is the euro, with 2 decimal places.
	EUR Currency = "EUR"
	// GBP is the pound sterling, with 2 decimal places.
	GBP Currency = "GBP"
	// CHF is the Swiss franc, with 2 decimal places.
	CHF Currency = "CHF"
	// JPY is the Japanese yen, with 0 decimal places.
	JPY Currency = "JPY"
	// KRW is the South Korean won, with 0 decimal places.
	KRW Currency = "KRW"
	// KWD is the Kuwaiti dinar, with 3 decimal places.
	KWD Currency = "KWD"
	// BHD is the Bahraini dinar, with 3 decimal places.
	BHD Currency = "BHD"
	// OMR is the Omani rial, with 3 decimal places.
	OMR Currency = "OMR"
)

// DefaultCurrency is the default currency used when decoding a bare JSON
// number, JSON string, or text amount into a [Money] or [MoneyText] whose
// currency is empty. Asaas operates in Brazilian reais ([BRL]).
const DefaultCurrency Currency = BRL

// currencyDecimals maps each supported [Currency] to its decimal places.
var currencyDecimals = map[Currency]int{
	BRL: 2,
	USD: 2,
	EUR: 2,
	GBP: 2,
	CHF: 2,
	JPY: 0,
	KRW: 0,
	KWD: 3,
	BHD: 3,
	OMR: 3,
}

var (
	// ErrUnknownCurrency is returned when a currency code is not supported.
	ErrUnknownCurrency = errors.New("asaas: unknown currency")
	// ErrInvalidAmount is returned when a decimal amount cannot be parsed.
	ErrInvalidAmount = errors.New("asaas: invalid money amount")
	// ErrTooManyDecimals is returned when an amount has more non-zero decimal
	// places than the currency allows. The value is never rounded silently.
	ErrTooManyDecimals = errors.New("asaas: money amount has too many decimal places for the currency")
	// ErrOverflow is returned when an amount or result does not fit in int64
	// minor units.
	ErrOverflow = errors.New("asaas: money amount overflows int64 minor units")
	// ErrCurrencyMismatch is returned when an operation combines two values
	// in different currencies.
	ErrCurrencyMismatch = errors.New("asaas: money currency mismatch")
	// ErrInvalidSplit is returned when a split count is not positive.
	ErrInvalidSplit = errors.New("asaas: money split count must be positive")
)

// Decimals returns the number of minor-unit decimal places for c.
func (c Currency) Decimals() (int, error) {
	decimals, ok := currencyDecimals[c]
	if !ok {
		return 0, fmt.Errorf("%w: %q", ErrUnknownCurrency, string(c))
	}
	return decimals, nil
}

// Money is an exact monetary value stored as an integer count of the
// currency's minor unit (centavos for [BRL]), never as a float. The zero value
// has no currency and is not usable until built with [NewMoney] or
// [ParseMoney], or decoded from JSON (which defaults to [DefaultCurrency]).
type Money struct {
	// minor is the amount in the currency's minor unit (cents for BRL).
	minor int64
	// currency identifies the currency of minor.
	currency Currency
}

// NewMoney returns a [Money] worth minor minor units of currency.
func NewMoney(minor int64, currency Currency) (Money, error) {
	if _, err := currency.Decimals(); err != nil {
		return Money{}, err
	}
	return Money{minor: minor, currency: currency}, nil
}

// Minor returns the amount in the currency's minor unit.
func (m Money) Minor() int64 { return m.minor }

// Currency returns the currency of m.
func (m Money) Currency() Currency { return m.currency }

// IsZero reports whether m is exactly zero. Check [Money.Currency] to
// distinguish an initialized zero amount from an uninitialized zero value.
func (m Money) IsZero() bool { return m.minor == 0 }

// String returns the stable decimal text for m, such as "129.90" or "-0.01".
// It uses a dot, no grouping, and exactly the currency's decimal places, with
// no regional formatting. The zero value returns "".
func (m Money) String() string {
	decimals, err := m.currency.Decimals()
	if err != nil {
		return ""
	}
	return formatMinor(m.minor, decimals)
}

// formatMinor renders minor with exactly decimals decimal places.
func formatMinor(minor int64, decimals int) string {
	negative := minor < 0
	// FormatInt handles math.MinInt64, so strip the sign instead of negating.
	digits := strconv.FormatInt(minor, 10)
	if negative {
		digits = digits[1:]
	}
	if decimals == 0 {
		if negative {
			return "-" + digits
		}
		return digits
	}
	if len(digits) <= decimals {
		digits = strings.Repeat("0", decimals-len(digits)+1) + digits
	}
	text := digits[:len(digits)-decimals] + "." + digits[len(digits)-decimals:]
	if negative {
		return "-" + text
	}
	return text
}

// ParseMoney parses an exact decimal amount for currency without using floats.
// It accepts an optional sign, digits with an optional fraction, and an
// optional decimal exponent (for example "0.1", "1e2", "-0.01", "129.90").
// Extra trailing zeros beyond the currency's places are accepted only when
// they carry no value; any other extra place returns [ErrTooManyDecimals]
// instead of rounding.
func ParseMoney(text string, currency Currency) (Money, error) {
	decimals, err := currency.Decimals()
	if err != nil {
		return Money{}, err
	}
	minor, err := parseDecimal(text, decimals)
	if err != nil {
		return Money{}, err
	}
	return Money{minor: minor, currency: currency}, nil
}

// parseDecimal converts a decimal string to minor units with decimals places.
func parseDecimal(text string, decimals int) (int64, error) {
	s := strings.TrimSpace(text)
	if s == "" {
		return 0, fmt.Errorf("%w: empty amount", ErrInvalidAmount)
	}
	negative := false
	if s[0] == '+' || s[0] == '-' {
		negative = s[0] == '-'
		s = s[1:]
	}
	if s == "" {
		return 0, fmt.Errorf("%w: %q", ErrInvalidAmount, text)
	}
	// Split off an optional exponent, as JSON numbers such as 1e2 require.
	exponent := 0
	mantissa := s
	if i := strings.IndexAny(s, "eE"); i >= 0 {
		mantissa = s[:i]
		expText := s[i+1:]
		if expText == "" || strings.ContainsAny(expText, "eE") {
			return 0, fmt.Errorf("%w: %q", ErrInvalidAmount, text)
		}
		parsed, err := strconv.Atoi(expText)
		if err != nil || parsed < -10000 || parsed > 10000 {
			return 0, fmt.Errorf("%w: exponent out of range in %q", ErrInvalidAmount, text)
		}
		exponent = parsed
	}
	intPart, fracPart, _ := strings.Cut(mantissa, ".")
	if strings.Contains(fracPart, ".") {
		return 0, fmt.Errorf("%w: %q", ErrInvalidAmount, text)
	}
	if intPart == "" && fracPart == "" {
		return 0, fmt.Errorf("%w: %q", ErrInvalidAmount, text)
	}
	if !isDigits(intPart) || !isDigits(fracPart) {
		return 0, fmt.Errorf("%w: %q", ErrInvalidAmount, text)
	}
	digits := intPart + fracPart
	// A zero mantissa is zero at any exponent.
	if strings.Trim(digits, "0") == "" {
		return 0, nil
	}
	// minor = digits * 10^(exponent - len(fracPart) + decimals).
	shift := exponent - len(fracPart) + decimals
	// digits is non-empty ASCII decimal digits, so SetString base 10 cannot fail.
	value, _ := new(big.Int).SetString(digits, 10)
	if shift >= 0 {
		if shift > 1000 {
			return 0, fmt.Errorf("%w: %q", ErrOverflow, text)
		}
		value.Mul(value, new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(shift)), nil))
	} else {
		divisor := new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(-shift)), nil)
		quotient, remainder := new(big.Int).QuoRem(value, divisor, new(big.Int))
		if remainder.Sign() != 0 {
			return 0, fmt.Errorf("%w: %q", ErrTooManyDecimals, text)
		}
		value = quotient
	}
	if negative {
		value.Neg(value)
	}
	if !value.IsInt64() {
		return 0, fmt.Errorf("%w: %q", ErrOverflow, text)
	}
	return value.Int64(), nil
}

// isDigits reports whether s is empty or holds only ASCII digits.
func isDigits(s string) bool {
	for i := 0; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return false
		}
	}
	return true
}

// Add returns m + other, requiring the same currency and checking overflow.
func (m Money) Add(other Money) (Money, error) {
	if err := m.checkCompatible(other); err != nil {
		return Money{}, err
	}
	if (other.minor > 0 && m.minor > math.MaxInt64-other.minor) ||
		(other.minor < 0 && m.minor < math.MinInt64-other.minor) {
		return Money{}, fmt.Errorf("%w: %s + %s", ErrOverflow, m.String(), other.String())
	}
	return Money{minor: m.minor + other.minor, currency: m.currency}, nil
}

// Sub returns m - other, requiring the same currency and checking overflow.
func (m Money) Sub(other Money) (Money, error) {
	if err := m.checkCompatible(other); err != nil {
		return Money{}, err
	}
	if (other.minor < 0 && m.minor > math.MaxInt64+other.minor) ||
		(other.minor > 0 && m.minor < math.MinInt64+other.minor) {
		return Money{}, fmt.Errorf("%w: %s - %s", ErrOverflow, m.String(), other.String())
	}
	return Money{minor: m.minor - other.minor, currency: m.currency}, nil
}

// Neg returns -m, or [ErrOverflow] when m is [math.MinInt64] minor units
// (whose positive value does not fit in int64).
func (m Money) Neg() (Money, error) {
	if _, err := m.currency.Decimals(); err != nil {
		return Money{}, err
	}
	if m.minor == math.MinInt64 {
		return Money{}, fmt.Errorf("%w: negate %s", ErrOverflow, m.String())
	}
	return Money{minor: -m.minor, currency: m.currency}, nil
}

// Compare returns -1, 0, or 1 as m is less than, equal to, or greater than
// other. Different currencies return [ErrCurrencyMismatch].
func (m Money) Compare(other Money) (int, error) {
	if err := m.checkCompatible(other); err != nil {
		return 0, err
	}
	switch {
	case m.minor < other.minor:
		return -1, nil
	case m.minor > other.minor:
		return 1, nil
	default:
		return 0, nil
	}
}

// checkCompatible validates that m and other share a supported currency.
func (m Money) checkCompatible(other Money) error {
	if _, err := m.currency.Decimals(); err != nil {
		return err
	}
	if m.currency != other.currency {
		return fmt.Errorf("%w: %s and %s", ErrCurrencyMismatch, m.currency, other.currency)
	}
	return nil
}

// Split divides m into n parts whose sum is exactly m, distributing the
// remainder one minor unit at a time to the first parts. For example,
// BRL 100.00 split in 3 returns 33.34, 33.33, and 33.33, losing no cent.
// Negative amounts mirror the distribution with negative parts.
func (m Money) Split(n int) ([]Money, error) {
	if n <= 0 {
		return nil, fmt.Errorf("%w: %d", ErrInvalidSplit, n)
	}
	if _, err := m.currency.Decimals(); err != nil {
		return nil, err
	}
	quotient := m.minor / int64(n)
	remainder := m.minor % int64(n)
	step := int64(0)
	if remainder > 0 {
		step = 1
	} else if remainder < 0 {
		step = -1
		remainder = -remainder
	}
	parts := make([]Money, n)
	for i := range parts {
		part := quotient
		if int64(i) < remainder {
			part += step
		}
		parts[i] = Money{minor: part, currency: m.currency}
	}
	return parts, nil
}

// MarshalJSON encodes m as a JSON decimal number, such as 129.90, without
// passing through a float. The zero value encodes as null.
func (m Money) MarshalJSON() ([]byte, error) {
	if m.currency == "" {
		return []byte("null"), nil
	}
	if _, err := m.currency.Decimals(); err != nil {
		return nil, err
	}
	return []byte(m.String()), nil
}

// UnmarshalJSON decodes a JSON decimal number (such as 129.90 or 1e2) or a
// JSON string (such as "129.90") into m, without passing through a float.
// Precedence for the currency is: an object {"amount":129.90,"currency":"BRL"}
// always wins, then a currency already set on m, then [DefaultCurrency].
// Following standard encoding/json convention, JSON null is a no-op: it leaves
// m unchanged and returns nil. On a fresh value field, null leaves the empty
// zero value (Currency() == "") without inventing a currency, keeping it
// distinct from an explicit zero amount (such as 0.00 BRL). Use *Money when
// pointer-level optionality is preferred.
func (m *Money) UnmarshalJSON(data []byte) error {
	return m.unmarshalJSON(data, DefaultCurrency)
}

// unmarshalJSON decodes data using fallback when m has no currency set.
func (m *Money) unmarshalJSON(data []byte, fallback Currency) error {
	trimmed := bytes.TrimSpace(data)
	if bytes.Equal(trimmed, []byte("null")) {
		return nil
	}
	if len(trimmed) > 0 && trimmed[0] == '{' {
		return m.unmarshalObject(trimmed)
	}
	currency := m.currency
	if currency == "" {
		currency = fallback
	}
	if _, err := currency.Decimals(); err != nil {
		return fmt.Errorf("%w: set the currency or DefaultCurrency before decoding a bare amount", ErrUnknownCurrency)
	}
	text, err := jsonScalarText(trimmed)
	if err != nil {
		return err
	}
	parsed, err := parseMoneyForDecode(text, currency)
	if err != nil {
		return err
	}
	*m = parsed
	return nil
}

// parseMoneyForDecode parses text like [ParseMoney] but tolerates binary
// floating-point noise on JSON decoding: when the exact minor-unit value sits
// closer than 1e-6 (in major units) to the nearest minor unit, it rounds to
// that unit. True extra precision such as "10.555" in BRL still returns
// [ErrTooManyDecimals]. [ParseMoney] itself stays exact and never rounds.
func parseMoneyForDecode(text string, currency Currency) (Money, error) {
	parsed, err := ParseMoney(text, currency)
	if err == nil {
		return parsed, nil
	}
	if !errors.Is(err, ErrTooManyDecimals) {
		return Money{}, err
	}
	decimals, _ := currency.Decimals()
	minor, ok := roundDecimalNoise(text, decimals)
	if !ok {
		return Money{}, err
	}
	return Money{minor: minor, currency: currency}, nil
}

// roundDecimalNoise returns the nearest minor-unit count for text when the
// exact value is within 1e-6 major units of it, reporting false otherwise.
func roundDecimalNoise(text string, decimals int) (int64, bool) {
	s := strings.TrimSpace(text)
	negative := false
	if strings.HasPrefix(s, "+") || strings.HasPrefix(s, "-") {
		negative = s[0] == '-'
		s = s[1:]
	}
	exponent := 0
	mantissa := s
	if i := strings.IndexAny(s, "eE"); i >= 0 {
		mantissa = s[:i]
		parsed, err := strconv.Atoi(s[i+1:])
		if err != nil || parsed > maxDecimalExponent || parsed < -maxDecimalExponent {
			return 0, false
		}
		exponent = parsed
	}
	intPart, fracPart, _ := strings.Cut(mantissa, ".")
	if !isDigits(intPart) || !isDigits(fracPart) {
		return 0, false
	}
	digits := intPart + fracPart
	if strings.Trim(digits, "0") == "" {
		return 0, true
	}
	// digits is non-empty ASCII decimal digits, so SetString base 10 cannot fail.
	intVal, _ := new(big.Int).SetString(digits, 10)
	// minorRat = digits * 10^(exponent - len(fracPart) + decimals).
	// roundDecimalNoise is only called after ErrTooManyDecimals, so shift < 0.
	shift := exponent - len(fracPart) + decimals
	minorRat := new(big.Rat).SetInt(intVal)
	div := new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(-shift)), nil)
	minorRat.Quo(minorRat, new(big.Rat).SetInt(div))
	// Nearest integer (half rounds away from zero; noise is never near half).
	num := new(big.Int).Set(minorRat.Num())
	den := minorRat.Denom()
	quotient, remainder := new(big.Int).QuoRem(num, den, new(big.Int))
	// remainder/den in [0,1); compare with 1/2.
	twiceRem := new(big.Int).Mul(remainder, big.NewInt(2))
	nearest := new(big.Int).Set(quotient)
	diffNum := new(big.Int).Set(remainder)
	diffDen := new(big.Int).Set(den)
	if twiceRem.Cmp(den) >= 0 {
		nearest.Add(nearest, big.NewInt(1))
		diffNum.Sub(den, remainder)
	}
	// diffMajor = (diffNum/diffDen) / 10^decimals < 1/1_000_000
	// <=> diffNum * 1_000_000 < diffDen * 10^decimals.
	lhs := new(big.Int).Mul(diffNum, big.NewInt(1_000_000))
	rhs := new(big.Int).Mul(diffDen, new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(decimals)), nil))
	if lhs.Cmp(rhs) >= 0 {
		return 0, false
	}
	if negative {
		nearest.Neg(nearest)
	}
	if !nearest.IsInt64() {
		return 0, false
	}
	return nearest.Int64(), true
}

// unmarshalObject decodes the {"amount":...,"currency":"..."} object form.
func (m *Money) unmarshalObject(data []byte) error {
	// objectPayload keeps Amount raw so numbers never pass through a float.
	type objectPayload struct {
		// Amount is the raw JSON amount, a number or a string.
		Amount json.RawMessage `json:"amount"`
		// Currency is the three-letter currency code.
		Currency Currency `json:"currency"`
	}
	var payload objectPayload
	if err := json.Unmarshal(data, &payload); err != nil {
		return fmt.Errorf("%w: %s", ErrInvalidAmount, err.Error())
	}
	if len(payload.Amount) == 0 {
		return fmt.Errorf("%w: object has no amount", ErrInvalidAmount)
	}
	text, err := jsonScalarText(bytes.TrimSpace(payload.Amount))
	if err != nil {
		return err
	}
	parsed, err := parseMoneyForDecode(text, payload.Currency)
	if err != nil {
		return err
	}
	*m = parsed
	return nil
}

// jsonScalarText returns the decimal text of a JSON number or string token.
func jsonScalarText(data []byte) (string, error) {
	if len(data) > 0 && data[0] == '"' {
		var text string
		if err := json.Unmarshal(data, &text); err != nil {
			return "", fmt.Errorf("%w: %s", ErrInvalidAmount, err.Error())
		}
		return text, nil
	}
	// Reject booleans, arrays, and other non-number tokens up front.
	if len(data) == 0 || (data[0] != '-' && (data[0] < '0' || data[0] > '9')) {
		return "", fmt.Errorf("%w: %s", ErrInvalidAmount, string(data))
	}
	return string(data), nil
}

// MarshalText encodes m as its stable decimal text, for query and form values.
func (m Money) MarshalText() ([]byte, error) {
	if _, err := m.currency.Decimals(); err != nil {
		return nil, err
	}
	return []byte(m.String()), nil
}

// UnmarshalText decodes text produced by [Money.MarshalText] into m, using
// the currency already set on m or falling back to [DefaultCurrency].
func (m *Money) UnmarshalText(text []byte) error {
	return m.unmarshalText(text, DefaultCurrency)
}

// unmarshalText decodes text using fallback when m has no currency set.
func (m *Money) unmarshalText(text []byte, fallback Currency) error {
	currency := m.currency
	if currency == "" {
		currency = fallback
	}
	if _, err := currency.Decimals(); err != nil {
		return fmt.Errorf("%w: set the currency or DefaultCurrency before decoding text", ErrUnknownCurrency)
	}
	parsed, err := ParseMoney(string(text), currency)
	if err != nil {
		return err
	}
	*m = parsed
	return nil
}

// MoneyText is a [Money] that encodes in JSON as a string, such as "129.90",
// for endpoints that quote amounts. Use [Money] (a JSON number) for standard
// Asaas monetary fields.
type MoneyText Money

// Money returns t as a [Money].
func (t MoneyText) Money() Money { return Money(t) }

// MoneyText returns m wrapped as a [MoneyText] for JSON string encoding.
func (m Money) MoneyText() MoneyText { return MoneyText(m) }

// String returns the stable decimal text for t.
func (t MoneyText) String() string { return Money(t).String() }

// MarshalJSON encodes t as a JSON string, such as "129.90".
func (t MoneyText) MarshalJSON() ([]byte, error) {
	value := Money(t)
	if _, err := value.currency.Decimals(); err != nil {
		return nil, err
	}
	return json.Marshal(value.String())
}

// UnmarshalJSON decodes a JSON string or number into t, using the currency
// already set on t, [DefaultCurrency], or the object form like
// [Money.UnmarshalJSON].
func (t *MoneyText) UnmarshalJSON(data []byte) error {
	return t.unmarshalJSON(data, DefaultCurrency)
}

// unmarshalJSON decodes data into t using fallback when t has no currency set.
func (t *MoneyText) unmarshalJSON(data []byte, fallback Currency) error {
	value := Money(*t)
	if err := value.unmarshalJSON(data, fallback); err != nil {
		return err
	}
	*t = MoneyText(value)
	return nil
}

// MarshalText encodes t as its stable decimal text.
func (t MoneyText) MarshalText() ([]byte, error) {
	return Money(t).MarshalText()
}

// UnmarshalText decodes decimal text into t, using the currency already set on
// t or falling back to [DefaultCurrency].
func (t *MoneyText) UnmarshalText(text []byte) error {
	return t.unmarshalText(text, DefaultCurrency)
}

// unmarshalText decodes text into t using fallback when t has no currency set.
func (t *MoneyText) unmarshalText(text []byte, fallback Currency) error {
	value := Money(*t)
	if err := value.unmarshalText(text, fallback); err != nil {
		return err
	}
	*t = MoneyText(value)
	return nil
}
