package hotmart

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"sort"
	"strings"
)

// redactedValue is the placeholder emitted whenever a [Secret] is formatted,
// logged, or marshaled.
const redactedValue = "[REDACTED]"

// minRedactLen is the minimum raw secret length eligible for substring
// redaction in error payloads. Shorter values (such as a 2-character client_id
// like "id") are skipped so common English words like "invalid" are not
// corrupted into "inval[REDACTED]".
const minRedactLen = 6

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
	return "hotmart.Secret(" + redactedValue + ")"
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

// expandSecretVariants builds a deduplicated, longest-first list containing
// each secret of at least minRedactLen bytes in raw, query-escaped, and
// path-escaped forms. Values shorter than minRedactLen are skipped so short
// identifiers do not corrupt ordinary error messages.
func expandSecretVariants(secrets ...string) []string {
	seen := make(map[string]struct{}, len(secrets)*3)
	for _, raw := range secrets {
		if len(raw) < minRedactLen {
			continue
		}
		seen[raw] = struct{}{}
		seen[url.QueryEscape(raw)] = struct{}{}
		seen[url.PathEscape(raw)] = struct{}{}
	}
	out := make([]string, 0, len(seen))
	for v := range seen {
		out = append(out, v)
	}
	sort.Slice(out, func(i, j int) bool {
		if len(out[i]) != len(out[j]) {
			return len(out[i]) > len(out[j])
		}
		return out[i] < out[j]
	})
	return out
}

// redactString replaces all occurrences of variants in s with redactedValue.
func redactString(s string, variants []string) string {
	for _, v := range variants {
		s = strings.ReplaceAll(s, v, redactedValue)
	}
	return s
}

// redactBytes replaces all occurrences of variants in b with redactedValue.
func redactBytes(b []byte, variants []string) []byte {
	if len(b) == 0 {
		return b
	}
	red := []byte(redactedValue)
	out := b
	for _, v := range variants {
		out = bytes.ReplaceAll(out, []byte(v), red)
	}
	return out
}

// redactHeader redacts all secret variants from every value in h.
func redactHeader(h http.Header, variants []string) http.Header {
	if h == nil {
		return nil
	}
	for k, vals := range h {
		for i, val := range vals {
			vals[i] = redactString(val, variants)
		}
		h[k] = vals
	}
	return h
}

// redactAPIError scrubs all raw, query-escaped, and path-escaped forms of
// secrets from every retained field of apiErr.
func redactAPIError(apiErr *APIError, secrets ...string) {
	variants := expandSecretVariants(secrets...)
	if apiErr == nil || len(variants) == 0 {
		return
	}
	apiErr.Code = redactString(apiErr.Code, variants)
	apiErr.Message = redactString(apiErr.Message, variants)
	apiErr.ErrorURI = redactString(apiErr.ErrorURI, variants)
	apiErr.RequestID = redactString(apiErr.RequestID, variants)
	apiErr.Body = redactBytes(apiErr.Body, variants)
	apiErr.Header = redactHeader(apiErr.Header, variants)
	for i := range apiErr.Errors {
		apiErr.Errors[i].Code = redactString(apiErr.Errors[i].Code, variants)
		apiErr.Errors[i].Description = redactString(apiErr.Errors[i].Description, variants)
		apiErr.Errors[i].Field = redactString(apiErr.Errors[i].Field, variants)
	}
}

// redactWriteResponseError scrubs secret variants from a [*WriteResponseError]'s
// RequestID and underlying error message when they contain any secret.
func redactWriteResponseError(wrErr *WriteResponseError, secrets ...string) {
	variants := expandSecretVariants(secrets...)
	if wrErr == nil || len(variants) == 0 {
		return
	}
	wrErr.RequestID = redactString(wrErr.RequestID, variants)
	if wrErr.Err != nil {
		orig := wrErr.Err.Error()
		cleaned := redactString(orig, variants)
		if cleaned != orig {
			wrErr.Err = errors.New(cleaned)
		}
	}
}
