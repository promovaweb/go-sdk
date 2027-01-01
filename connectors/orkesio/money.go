package orkesio

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"
)

// Millies represents a non-negative monetary amount expressed in thousandths
// of the currency unit (for example, 19990 represents 19.99 BRL), matching the
// Orkesio WhatsApp catalog contract where prices are encoded as digit strings.
type Millies int64

// NewMillies validates and returns a [Millies] value from an integer number of
// thousandths. Negative values are rejected.
func NewMillies(thousandths int64) (Millies, error) {
	if thousandths < 0 {
		return 0, errors.New("orkesio: millies amount must be non-negative")
	}
	return Millies(thousandths), nil
}

// ParseMillies parses a string of 1 to 18 ASCII digits representing thousandths
// of a currency unit (for example, "19990" for 19.99).
func ParseMillies(s string) (Millies, error) {
	if len(s) == 0 || len(s) > 18 {
		return 0, fmt.Errorf("orkesio: invalid millies string %q", s)
	}
	// 1 to 18 ASCII digits is at most 10^18-1 < math.MaxInt64, so accumulation
	// cannot overflow int64.
	var v int64
	for i := 0; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return 0, fmt.Errorf("orkesio: invalid millies string %q", s)
		}
		v = v*10 + int64(s[i]-'0')
	}
	return Millies(v), nil
}

// String returns the canonical digit-string representation of m.
func (m Millies) String() string {
	return strconv.FormatInt(int64(m), 10)
}

// MarshalJSON encodes m as a JSON digit string (for example, "19990").
func (m Millies) MarshalJSON() ([]byte, error) {
	if m < 0 {
		return nil, errors.New("orkesio: millies amount must be non-negative")
	}
	return json.Marshal(m.String())
}

// UnmarshalJSON decodes a JSON digit string (or non-negative JSON integer) into
// m without using floating-point arithmetic. Per encoding/json conventions,
// JSON null is a no-op and leaves the existing value of *m unchanged.
func (m *Millies) UnmarshalJSON(data []byte) error {
	trimmed := bytes.TrimSpace(data)
	if len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null")) {
		return nil
	}
	if trimmed[0] == '"' {
		var s string
		if err := json.Unmarshal(trimmed, &s); err != nil {
			return fmt.Errorf("orkesio: decode millies: %w", err)
		}
		parsed, err := ParseMillies(s)
		if err != nil {
			return err
		}
		*m = parsed
		return nil
	}
	parsed, err := ParseMillies(string(trimmed))
	if err != nil {
		return err
	}
	*m = parsed
	return nil
}

// DecimalAmount represents a non-negative decimal payment amount serialized as
// a valid RFC 8259 JSON number (without leading zeros or float64 precision
// loss), used in payment messages separately from catalog [Millies].
type DecimalAmount string

// ParseDecimalAmount validates s as a non-negative JSON number string (for
// example, "0", "0.50", "49.90", or "100"; leading zeros such as "007.5" are
// rejected) and returns a [DecimalAmount].
func ParseDecimalAmount(s string) (DecimalAmount, error) {
	trimmed := strings.TrimSpace(s)
	if !isValidDecimalAmount(trimmed) {
		return "", fmt.Errorf("orkesio: invalid decimal amount %q", s)
	}
	return DecimalAmount(trimmed), nil
}

// String returns the decimal representation of d.
func (d DecimalAmount) String() string {
	return string(d)
}

// IsZero reports whether d is empty or numerically equal to zero (such as "0"
// or "0.00").
func (d DecimalAmount) IsZero() bool {
	s := strings.TrimSpace(string(d))
	if s == "" {
		return true
	}
	for i := 0; i < len(s); i++ {
		if s[i] != '0' && s[i] != '.' {
			return false
		}
	}
	return true
}

// MarshalJSON encodes d as a JSON number token without converting through
// float64.
func (d DecimalAmount) MarshalJSON() ([]byte, error) {
	s := strings.TrimSpace(string(d))
	if !isValidDecimalAmount(s) {
		return nil, fmt.Errorf("orkesio: invalid decimal amount %q", string(d))
	}
	return []byte(s), nil
}

// UnmarshalJSON decodes a JSON number or numeric string into d without using
// float64. Per encoding/json conventions, JSON null is a no-op and leaves the
// existing value of *d unchanged.
func (d *DecimalAmount) UnmarshalJSON(data []byte) error {
	trimmed := bytes.TrimSpace(data)
	if len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null")) {
		return nil
	}
	var raw string
	if trimmed[0] == '"' {
		if err := json.Unmarshal(trimmed, &raw); err != nil {
			return fmt.Errorf("orkesio: decode decimal amount: %w", err)
		}
	} else {
		raw = string(trimmed)
	}
	parsed, err := ParseDecimalAmount(raw)
	if err != nil {
		return err
	}
	*d = parsed
	return nil
}

// isValidDecimalAmount reports whether s conforms to the non-negative RFC 8259
// JSON number grammar without exponent: ^(0|[1-9]\d*)(\.\d+)?$.
func isValidDecimalAmount(s string) bool {
	if s == "" {
		return false
	}
	intPart, fracPart, hasDot := strings.Cut(s, ".")
	if intPart == "" {
		return false
	}
	// Reject leading zeros on multi-digit integer parts (e.g. "00", "007").
	if len(intPart) > 1 && intPart[0] == '0' {
		return false
	}
	for i := 0; i < len(intPart); i++ {
		if intPart[i] < '0' || intPart[i] > '9' {
			return false
		}
	}
	if hasDot {
		if fracPart == "" {
			return false
		}
		for i := 0; i < len(fracPart); i++ {
			if fracPart[i] < '0' || fracPart[i] > '9' {
				return false
			}
		}
	}
	return true
}
