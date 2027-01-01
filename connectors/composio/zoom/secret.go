package zoom

import (
	"fmt"
	"net/url"
	"regexp"
	"strings"
)

// redactedPlaceholder is the safe replacement used when formatting sensitive
// Zoom values such as host start URLs, meeting passcodes, and download tokens.
const redactedPlaceholder = "[REDACTED]"

// ProtectedValue holds a sensitive Zoom credential or capability URL (such as
// a host start_url, meeting passcode, or cloud-recording download token).
//
// Formatting a ProtectedValue with %v, %+v, %#v, %s, or %q never exposes the
// underlying value. Callers must opt in explicitly via [ProtectedValue.Value].
type ProtectedValue struct {
	// value stores the raw sensitive string.
	value string
}

// NewProtectedValue wraps v in a [ProtectedValue].
func NewProtectedValue(v string) ProtectedValue {
	return ProtectedValue{value: v}
}

// Value returns the underlying sensitive string.
func (p ProtectedValue) Value() string {
	return p.value
}

// IsZero reports whether the protected value is empty.
func (p ProtectedValue) IsZero() bool {
	return p.value == ""
}

// String implements [fmt.Stringer] without disclosing the secret.
func (p ProtectedValue) String() string {
	if p.value == "" {
		return ""
	}
	return redactedPlaceholder
}

// GoString implements [fmt.GoStringer] without disclosing the secret.
func (p ProtectedValue) GoString() string {
	if p.value == "" {
		return `zoom.ProtectedValue("")`
	}
	return "zoom.ProtectedValue(" + redactedPlaceholder + ")"
}

// Format implements [fmt.Formatter] so %v, %+v, %#v, %s, and %q never leak the
// underlying secret.
func (p ProtectedValue) Format(state fmt.State, verb rune) {
	switch verb {
	case 'v':
		if state.Flag('#') {
			_, _ = fmt.Fprint(state, p.GoString())
			return
		}
		_, _ = fmt.Fprint(state, p.String())
	case 'q':
		_, _ = fmt.Fprintf(state, "%q", p.String())
	default:
		_, _ = fmt.Fprint(state, p.String())
	}
}

// MarshalText implements [encoding.TextMarshaler] without disclosing the secret.
func (p ProtectedValue) MarshalText() ([]byte, error) {
	return []byte(p.String()), nil
}

// EncodeZoomUUID applies Zoom's double-URL-encoding rule when id starts with
// "/" or contains "//". Numeric meeting IDs and UUIDs without those sequences
// are returned trimmed and unchanged.
func EncodeZoomUUID(id string) string {
	trimmed := strings.TrimSpace(id)
	if strings.HasPrefix(trimmed, "/") || strings.Contains(trimmed, "//") {
		return url.QueryEscape(url.QueryEscape(trimmed))
	}
	return trimmed
}

var (
	// querySecretPattern masks sensitive Zoom query parameters (pwd, zak, access_token)
	// in URLs and free-form error text.
	querySecretPattern = regexp.MustCompile(`(?i)([?&](?:pwd|zak|access_token)=)[^&\s"'<>}]+`)
	// startURLPattern masks full Zoom host start URLs (/s/...) that grant host access.
	startURLPattern = regexp.MustCompile(`(?i)https?://[^\s"'<>}]*zoom\.us/s/[^\s"'<>}]+`)
	// jsonSecretFieldPattern masks Zoom secret JSON fields even in truncated or malformed payloads.
	jsonSecretFieldPattern = regexp.MustCompile(`(?i)("(?:start_url|password|encrypted_password|h323_password|pstn_password|download_access_token|zak|pwd)"\s*:\s*")([^"\\]*(?:\\.[^"\\]*)*)("?)`)
)

// maskJoinURL masks embedded passcodes (pwd=) and ZAK tokens (zak=) in a Zoom
// join URL while keeping the host and meeting path readable.
func maskJoinURL(rawURL string) string {
	if rawURL == "" {
		return ""
	}
	return querySecretPattern.ReplaceAllString(rawURL, "${1}"+redactedPlaceholder)
}

// redactZoomSecrets scrubs host start URLs, embedded join passcodes, ZAK
// tokens, meeting passwords, and download tokens from error messages and log
// strings, including malformed JSON responses.
func redactZoomSecrets(s string) string {
	if s == "" {
		return ""
	}
	out := startURLPattern.ReplaceAllString(s, redactedPlaceholder)
	out = querySecretPattern.ReplaceAllString(out, "${1}"+redactedPlaceholder)
	out = jsonSecretFieldPattern.ReplaceAllString(out, "${1}"+redactedPlaceholder+"${3}")
	return out
}
