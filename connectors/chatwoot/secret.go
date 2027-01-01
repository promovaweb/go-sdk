package chatwoot

import (
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
)

// redactedValue is the placeholder emitted whenever a [Secret] is formatted,
// logged, or marshaled.
const redactedValue = "[REDACTED]"

// Secret wraps a sensitive credential string so that formatting, logging, and
// text or JSON marshaling always emit a redacted placeholder instead of the
// underlying value. The zero value is an empty secret. Two secrets with the same
// content are not equal under ==; compare revealed values in constant time.
type Secret struct {
	// value points to the raw credential. fmt cannot call methods on values held
	// in unexported fields, so it prints them by reflection; behind a pointer it
	// prints an address instead of the credential.
	value *string
}

// NewSecret returns a [Secret] containing value.
func NewSecret(value string) Secret {
	return Secret{value: &value}
}

// Reveal returns the raw underlying credential string. Callers must avoid
// logging or persisting the returned value.
func (s Secret) Reveal() string {
	if s.value == nil {
		return ""
	}
	return *s.value
}

// IsZero reports whether the secret holds an empty value.
func (s Secret) IsZero() bool {
	return s.Reveal() == ""
}

// String implements [fmt.Stringer] and always returns a redacted placeholder.
func (s Secret) String() string {
	return redactedValue
}

// GoString implements [fmt.GoStringer] and always returns a redacted
// representation.
func (s Secret) GoString() string {
	return "chatwoot.Secret(" + redactedValue + ")"
}

// Format implements [fmt.Formatter] so every formatting verb, including %v,
// %+v, %#v, %s, %q, and %x, emits a redacted value rather than the raw secret.
func (s Secret) Format(state fmt.State, verb rune) {
	switch verb {
	case 'q':
		_, _ = fmt.Fprintf(state, "%q", redactedValue)
	case 'v':
		if state.Flag('#') {
			_, _ = io.WriteString(state, s.GoString())
			return
		}
		_, _ = io.WriteString(state, redactedValue)
	default:
		_, _ = io.WriteString(state, redactedValue)
	}
}

// LogValue implements [slog.LogValuer] and always returns a redacted string
// attribute.
func (s Secret) LogValue() slog.Value {
	return slog.StringValue(redactedValue)
}

// MarshalText implements [encoding.TextMarshaler] and always emits the redacted
// placeholder.
func (s Secret) MarshalText() ([]byte, error) {
	return []byte(redactedValue), nil
}

// MarshalJSON implements [json.Marshaler] and always encodes the redacted
// placeholder as a JSON string.
func (s Secret) MarshalJSON() ([]byte, error) {
	return json.Marshal(redactedValue)
}

// UnmarshalJSON implements [json.Unmarshaler] so credential fields returned by
// API responses (such as access_token, pubsub_token, or webhook secret) decode
// directly into a protected [Secret] without exposing the value on marshaling
// or logging.
func (s *Secret) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		s.value = nil
		return nil
	}
	var raw string
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}
	if raw == "" {
		s.value = nil
		return nil
	}
	s.value = &raw
	return nil
}
