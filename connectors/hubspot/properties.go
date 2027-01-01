package hubspot

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"math/big"
	"strconv"
	"strings"
	"time"
)

// Decimal represents an exact base-10 numeric value without floating-point
// rounding error. Use it for HubSpot currency amounts and numeric properties
// instead of float64.
type Decimal struct {
	// raw holds the validated canonical decimal text.
	raw string
}

// ParseDecimal validates and parses s as a base-10 decimal number (optional
// leading '+' or '-', digits, optional fractional part). It rejects NaN, Inf,
// scientific notation, and whitespace-only strings.
func ParseDecimal(s string) (Decimal, error) {
	trimmed := strings.TrimSpace(s)
	if trimmed == "" {
		return Decimal{}, errors.New("hubspot: decimal value is empty")
	}
	if !isValidDecimalText(trimmed) {
		return Decimal{}, fmt.Errorf("hubspot: invalid decimal value %q", s)
	}
	return Decimal{raw: trimmed}, nil
}

// isValidDecimalText reports whether s is a valid plain base-10 decimal string.
func isValidDecimalText(s string) bool {
	if s[0] == '+' || s[0] == '-' {
		s = s[1:]
	}
	if s == "" {
		return false
	}
	digits := 0
	dot := false
	for i := 0; i < len(s); i++ {
		c := s[i]
		if c >= '0' && c <= '9' {
			digits++
			continue
		}
		if c == '.' && !dot {
			dot = true
			continue
		}
		return false
	}
	return digits > 0
}

// String returns the raw decimal string representation.
func (d Decimal) String() string {
	return d.raw
}

// IsZero reports whether d has not been set.
func (d Decimal) IsZero() bool {
	return d.raw == ""
}

// Rat returns d as an exact [*big.Rat]. It returns nil when d is zero/unset.
func (d Decimal) Rat() *big.Rat {
	if d.raw == "" {
		return nil
	}
	r, _ := new(big.Rat).SetString(d.raw)
	return r
}

// MarshalJSON encodes d as a JSON string, or null when unset.
func (d Decimal) MarshalJSON() ([]byte, error) {
	if d.raw == "" {
		return []byte("null"), nil
	}
	return json.Marshal(d.raw)
}

// UnmarshalJSON decodes a JSON string, JSON number, or null into d.
func (d *Decimal) UnmarshalJSON(data []byte) error {
	trimmed := bytes.TrimSpace(data)
	if bytes.Equal(trimmed, []byte("null")) {
		return nil
	}
	if len(trimmed) > 0 && trimmed[0] == '"' {
		var s string
		if err := json.Unmarshal(trimmed, &s); err != nil {
			return fmt.Errorf("hubspot: decode decimal: %w", err)
		}
		if strings.TrimSpace(s) == "" {
			*d = Decimal{}
			return nil
		}
		parsed, err := ParseDecimal(s)
		if err != nil {
			return err
		}
		*d = parsed
		return nil
	}
	dec := json.NewDecoder(bytes.NewReader(trimmed))
	dec.UseNumber()
	var num json.Number
	if err := dec.Decode(&num); err != nil {
		return fmt.Errorf("hubspot: decode decimal: %w", err)
	}
	parsed, err := ParseDecimal(num.String())
	if err != nil {
		return err
	}
	*d = parsed
	return nil
}

// Properties holds HubSpot CRM object properties as returned and accepted by
// the API. HubSpot encodes every property value as a JSON string (or null);
// typed helper methods parse strings, exact decimals, integers, booleans, and
// timestamps without discarding the original raw text.
type Properties map[string]*string

// NewProperties constructs a [Properties] map from plain string key-value
// pairs.
func NewProperties(values map[string]string) Properties {
	if len(values) == 0 {
		return Properties{}
	}
	out := make(Properties, len(values))
	for k, v := range values {
		val := v
		out[k] = &val
	}
	return out
}

// Set assigns a string value for key.
func (p Properties) Set(key, value string) {
	v := value
	p[key] = &v
}

// SetNull sets key to JSON null, which clears the property on HubSpot updates.
func (p Properties) SetNull(key string) {
	p[key] = nil
}

// SetBool assigns "true" or "false" for key.
func (p Properties) SetBool(key string, v bool) {
	p.Set(key, strconv.FormatBool(v))
}

// SetDecimal assigns the canonical decimal text of d for key.
func (p Properties) SetDecimal(key string, d Decimal) {
	p.Set(key, d.String())
}

// SetTime assigns t formatted as RFC 3339 UTC for key.
func (p Properties) SetTime(key string, t time.Time) {
	p.Set(key, t.UTC().Format(time.RFC3339))
}

// Raw returns the raw string value for key and reports whether the key is
// present with a non-nil value. An empty string returns ("", true).
func (p Properties) Raw(key string) (string, bool) {
	if p == nil {
		return "", false
	}
	ptr, ok := p[key]
	if !ok || ptr == nil {
		return "", false
	}
	return *ptr, true
}

// String returns the string value for key and reports whether it is present
// and non-empty.
func (p Properties) String(key string) (string, bool) {
	raw, ok := p.Raw(key)
	if !ok || raw == "" {
		return "", false
	}
	return raw, true
}

// Decimal parses the property at key as an exact [Decimal] without float64.
// Missing, null, or empty values return (Decimal{}, false, nil).
func (p Properties) Decimal(key string) (Decimal, bool, error) {
	raw, ok := p.String(key)
	if !ok {
		return Decimal{}, false, nil
	}
	d, err := ParseDecimal(raw)
	if err != nil {
		return Decimal{}, true, fmt.Errorf("hubspot: property %q: %w", key, err)
	}
	return d, true, nil
}

// Int64 parses the property at key as a base-10 64-bit integer. Missing, null,
// or empty values return (0, false, nil).
func (p Properties) Int64(key string) (int64, bool, error) {
	raw, ok := p.String(key)
	if !ok {
		return 0, false, nil
	}
	n, err := strconv.ParseInt(strings.TrimSpace(raw), 10, 64)
	if err != nil {
		return 0, true, fmt.Errorf("hubspot: property %q: invalid integer %q", key, raw)
	}
	return n, true, nil
}

// Bool parses the property at key as a boolean ("true"/"false", case-
// insensitive). Missing, null, or empty values return (false, false, nil).
func (p Properties) Bool(key string) (bool, bool, error) {
	raw, ok := p.String(key)
	if !ok {
		return false, false, nil
	}
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "true":
		return true, true, nil
	case "false":
		return false, true, nil
	default:
		return false, true, fmt.Errorf("hubspot: property %q: invalid boolean %q", key, raw)
	}
}

// Time parses the property at key as a timestamp. It accepts RFC 3339 /
// RFC 3339 Nano strings, YYYY-MM-DD date strings, and Unix millisecond integer
// strings (HubSpot's standard encoding for datetime properties). Missing, null,
// or empty values return (time.Time{}, false, nil).
func (p Properties) Time(key string) (time.Time, bool, error) {
	raw, ok := p.String(key)
	if !ok {
		return time.Time{}, false, nil
	}
	trimmed := strings.TrimSpace(raw)
	if ms, err := strconv.ParseInt(trimmed, 10, 64); err == nil {
		return time.UnixMilli(ms).UTC(), true, nil
	}
	if t, err := time.Parse(time.RFC3339Nano, trimmed); err == nil {
		return t.UTC(), true, nil
	}
	if t, err := time.Parse(time.DateOnly, trimmed); err == nil {
		return t.UTC(), true, nil
	}
	return time.Time{}, true, fmt.Errorf("hubspot: property %q: invalid timestamp %q", key, raw)
}
