package composio

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
)

// redactedValue is the placeholder emitted whenever a [Secret] is formatted,
// logged, or marshaled.
const redactedValue = "[REDACTED]"

// Secret wraps a sensitive credential string so that formatting, logging, and
// text or JSON marshaling always emit a redacted placeholder instead of the
// underlying value. The zero value is an empty secret; struct fields holding
// optional secrets should use json:"...,omitzero" so zero values are omitted
// instead of marshaled as "[REDACTED]". Two secrets with the same content are
// not equal under ==; compare revealed values in constant time.
type Secret struct {
	// value points to the raw credential. fmt cannot call methods on values held
	// in unexported fields, so it prints them by reflection; behind a pointer it
	// prints an address instead of the credential.
	value *string
	// wire enables MarshalJSON and MarshalText to emit the raw credential on
	// internal wire copies created by marshalRequestBody. String, GoString,
	// Format, and LogValue always redact regardless of wire.
	wire bool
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
	return "composio.Secret(" + redactedValue + ")"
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

// MarshalText implements [encoding.TextMarshaler] and emits the redacted
// placeholder unless s is an internal wire copy created for HTTP transmission.
func (s Secret) MarshalText() ([]byte, error) {
	if s.wire {
		return []byte(s.Reveal()), nil
	}
	return []byte(redactedValue), nil
}

// MarshalJSON implements [json.Marshaler] and encodes the redacted placeholder
// unless s is an internal wire copy created for HTTP transmission.
func (s Secret) MarshalJSON() ([]byte, error) {
	if s.wire {
		return json.Marshal(s.Reveal())
	}
	return json.Marshal(redactedValue)
}

// UnmarshalJSON decodes a JSON string or null into s. Following the Go
// encoding/json convention, JSON null is a no-op that leaves s untouched. An
// empty JSON string "" decodes to the zero secret; any non-string token
// returns an error without exposing the raw input.
func (s *Secret) UnmarshalJSON(data []byte) error {
	trimmed := bytes.TrimSpace(data)
	if bytes.Equal(trimmed, []byte("null")) {
		return nil
	}
	var raw string
	if err := json.Unmarshal(trimmed, &raw); err != nil {
		return errors.New("composio: secret must be a JSON string or null")
	}
	if raw == "" {
		*s = Secret{}
		return nil
	}
	*s = NewSecret(raw)
	return nil
}
