package asaas

import (
	"bytes"
	"errors"
	"fmt"
	"math/big"
	"strconv"
	"strings"
)

// maxDecimalExponent caps accepted scientific-notation exponents so adversarial
// inputs such as 1e999999999 cannot trigger unbounded big.Rat allocations.
const maxDecimalExponent = 1000

// ErrInvalidDecimal is returned when text is not a valid exact decimal.
var ErrInvalidDecimal = errors.New("asaas: invalid decimal")

// Decimal is an exact decimal number with no currency, used for percentages,
// rates, and other fractional values the Asaas API documents with more than
// two decimal places. It never passes through float64: the received text is
// preserved exactly, so "2.500" stays "2.500". The zero value holds no text
// and is not a valid decimal; check it with [Decimal.IsZero] on the parsed
// value or keep the field as *Decimal to distinguish absence.
type Decimal struct {
	// text is the exact decimal text as received or parsed.
	text string
}

// ParseDecimal parses an exact decimal amount without using floats. It
// accepts an optional sign, digits with an optional fraction, and an optional
// decimal exponent (for example "0.1", "2.5", "10", "1e-2"). The text is
// preserved exactly as given (after trimming spaces) for [Decimal.String].
func ParseDecimal(text string) (Decimal, error) {
	trimmed := strings.TrimSpace(text)
	if err := validateDecimalText(trimmed); err != nil {
		return Decimal{}, err
	}
	return Decimal{text: trimmed}, nil
}

// validateDecimalText checks that s is a plain decimal literal.
func validateDecimalText(s string) error {
	if s == "" {
		return fmt.Errorf("%w: empty decimal", ErrInvalidDecimal)
	}
	// big.Rat accepts fractions like "1/2"; reject anything Rat accepts that
	// is not a plain decimal literal.
	if strings.ContainsAny(s, "/_ ") {
		return fmt.Errorf("%w: %q", ErrInvalidDecimal, s)
	}
	// Validate syntax and bound exponent before passing to big.Rat.SetString.
	body := s
	if strings.HasPrefix(body, "+") || strings.HasPrefix(body, "-") {
		body = body[1:]
	}
	mantissa := body
	if i := strings.IndexAny(body, "eE"); i >= 0 {
		mantissa = body[:i]
		expRaw := body[i+1:]
		expDigits := expRaw
		if strings.HasPrefix(expDigits, "+") || strings.HasPrefix(expDigits, "-") {
			expDigits = expDigits[1:]
		}
		if expDigits == "" || !isDigits(expDigits) {
			return fmt.Errorf("%w: %q", ErrInvalidDecimal, s)
		}
		expVal, err := strconv.Atoi(expRaw)
		if err != nil || expVal > maxDecimalExponent || expVal < -maxDecimalExponent {
			return fmt.Errorf("%w: exponent out of range in %q", ErrInvalidDecimal, s)
		}
	}
	intPart, fracPart, hasDot := strings.Cut(mantissa, ".")
	if hasDot && strings.Contains(fracPart, ".") {
		return fmt.Errorf("%w: %q", ErrInvalidDecimal, s)
	}
	if intPart == "" && fracPart == "" {
		return fmt.Errorf("%w: %q", ErrInvalidDecimal, s)
	}
	if !isDigits(intPart) || !isDigits(fracPart) {
		return fmt.Errorf("%w: %q", ErrInvalidDecimal, s)
	}
	return nil
}

// String returns the exact decimal text, such as "2.5" or "2.500". The zero
// value returns "".
func (d Decimal) String() string { return d.text }

// IsZero reports whether d holds no value (the zero value) or holds an exact
// zero such as "0" or "0.00".
func (d Decimal) IsZero() bool {
	if d.text == "" {
		return true
	}
	r, ok := new(big.Rat).SetString(d.text)
	return ok && r.Sign() == 0
}

// Equal reports whether d and other hold the same numeric value, ignoring
// trailing zeros and exponent form ("2.5" equals "2.50").
func (d Decimal) Equal(other Decimal) bool {
	if d.text == "" || other.text == "" {
		return d.text == other.text
	}
	a, okA := new(big.Rat).SetString(d.text)
	b, okB := new(big.Rat).SetString(other.text)
	return okA && okB && a.Cmp(b) == 0
}

// Compare returns -1, 0, or 1 as d is less than, equal to, or greater than
// other. A zero-value Decimal sorts before every valid decimal.
func (d Decimal) Compare(other Decimal) int {
	if d.text == "" || other.text == "" {
		switch d.text {
		case other.text:
			return 0
		case "":
			return -1
		default:
			return 1
		}
	}
	a, _ := new(big.Rat).SetString(d.text)
	b, _ := new(big.Rat).SetString(other.text)
	return a.Cmp(b)
}

// MarshalJSON encodes d as a JSON number with its exact text, such as 2.5.
// The zero value encodes as null.
func (d Decimal) MarshalJSON() ([]byte, error) {
	if d.text == "" {
		return []byte("null"), nil
	}
	if err := validateDecimalText(d.text); err != nil {
		return nil, err
	}
	return []byte(canonicalJSONNumber(d.text)), nil
}

// canonicalJSONNumber formats a validated decimal literal so it is always a
// RFC 8259 compliant JSON number (no leading '+', no leading zeros on multi-digit
// integer parts, and a leading '0' before a leading decimal point).
func canonicalJSONNumber(s string) string {
	neg := false
	switch {
	case strings.HasPrefix(s, "+"):
		s = s[1:]
	case strings.HasPrefix(s, "-"):
		neg = true
		s = s[1:]
	}
	mantissa := s
	expPart := ""
	if i := strings.IndexAny(s, "eE"); i >= 0 {
		mantissa = s[:i]
		expPart = s[i:]
	}
	intPart, fracPart, hasDot := strings.Cut(mantissa, ".")
	intPart = strings.TrimLeft(intPart, "0")
	if intPart == "" {
		intPart = "0"
	}
	var b strings.Builder
	if neg {
		b.WriteByte('-')
	}
	b.WriteString(intPart)
	if hasDot && fracPart != "" {
		b.WriteByte('.')
		b.WriteString(fracPart)
	}
	b.WriteString(expPart)
	return b.String()
}

// UnmarshalJSON decodes a JSON number or string into d, preserving the exact
// received text without passing through a float. Following standard
// encoding/json convention, JSON null is a no-op (leaves d unchanged and
// returns nil; on a fresh value field, d remains the empty zero value). Use
// *Decimal when the caller must distinguish an absent or null field from an
// explicit zero value.
func (d *Decimal) UnmarshalJSON(data []byte) error {
	trimmed := bytes.TrimSpace(data)
	if bytes.Equal(trimmed, []byte("null")) {
		return nil
	}
	text, err := jsonScalarText(trimmed)
	if err != nil {
		// jsonScalarText reports money errors; translate to decimal errors.
		return fmt.Errorf("%w: %s", ErrInvalidDecimal, strings.TrimSpace(string(trimmed)))
	}
	parsed, err := ParseDecimal(text)
	if err != nil {
		return err
	}
	*d = parsed
	return nil
}

// MarshalText encodes d as its exact decimal text.
func (d Decimal) MarshalText() ([]byte, error) { return []byte(d.text), nil }

// UnmarshalText decodes text produced by [Decimal.MarshalText]. Empty text
// decodes to the zero value.
func (d *Decimal) UnmarshalText(text []byte) error {
	if len(text) == 0 {
		*d = Decimal{}
		return nil
	}
	parsed, err := ParseDecimal(string(text))
	if err != nil {
		return err
	}
	*d = parsed
	return nil
}
