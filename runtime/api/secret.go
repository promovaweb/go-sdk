package api

import "encoding/json"

const redactedValue = "[REDACTED]"

// Secret holds a sensitive string value such as an API key or bearer token.
// Its String, GoString, MarshalText, and MarshalJSON methods always emit
// "[REDACTED]" to prevent accidental leakage in logs, error messages, or
// serialized payloads. Call Value to access the underlying plaintext.
type Secret string

// Value returns the underlying plaintext secret value.
func (s Secret) Value() string {
	return string(s)
}

// String implements fmt.Stringer and always returns "[REDACTED]".
func (s Secret) String() string {
	return redactedValue
}

// GoString implements fmt.GoStringer and always returns "[REDACTED]".
func (s Secret) GoString() string {
	return redactedValue
}

// MarshalText implements encoding.TextMarshaler and always returns "[REDACTED]".
func (s Secret) MarshalText() ([]byte, error) {
	return []byte(redactedValue), nil
}

// MarshalJSON implements json.Marshaler and always returns the JSON string "[REDACTED]".
func (s Secret) MarshalJSON() ([]byte, error) {
	return json.Marshal(redactedValue)
}
