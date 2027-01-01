package supabase

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"sort"
	"strings"
	"time"
	"unicode/utf8"
)

// Sentinel errors returned by [Client] operations and matched by [*APIError.Is].
var (
	// ErrBadRequest matches HTTP 400 Bad Request responses.
	ErrBadRequest = errors.New("supabase: bad request")
	// ErrUnauthorized matches HTTP 401 Unauthorized responses.
	ErrUnauthorized = errors.New("supabase: unauthorized")
	// ErrForbidden matches HTTP 403 Forbidden responses.
	ErrForbidden = errors.New("supabase: forbidden")
	// ErrNotFound matches HTTP 404 Not Found responses.
	ErrNotFound = errors.New("supabase: not found")
	// ErrConflict matches HTTP 409 Conflict responses.
	ErrConflict = errors.New("supabase: conflict")
	// ErrRateLimited matches HTTP 429 Too Many Requests responses.
	ErrRateLimited = errors.New("supabase: rate limited")
	// ErrServer matches HTTP 5xx server error responses.
	ErrServer = errors.New("supabase: server error")
	// ErrResponseTooLarge is returned when a response body exceeds the configured
	// maximum byte limit.
	ErrResponseTooLarge = errors.New("supabase: response body too large")
	// ErrWriteResponseUnreadable is returned when a write or side-effecting
	// request received a 2xx response from the server, but reading or decoding
	// the response body failed. Callers must not blindly retry the write.
	ErrWriteResponseUnreadable = errors.New("supabase: write accepted but response body was unreadable")
)

// Error response retention and formatting limits.
const (
	// maxErrorBodyBytes caps the portion of an error response body retained on
	// [*APIError.Body].
	maxErrorBodyBytes = 64 << 10
	// maxErrorItems caps the number of individual [ErrorItem] entries retained
	// from a multi-error response payload.
	maxErrorItems = 100
	// maxErrorStringBytes caps the length of the string returned by
	// [*APIError.Error] so oversized server messages never flood logs.
	maxErrorStringBytes = 512
	// maxErrorRequestIDBytes caps the request ID segment inside
	// [*APIError.Error].
	maxErrorRequestIDBytes = 128
	// maxErrorItemsInSummary caps how many items from [APIError.Errors] are
	// formatted in [*APIError.Error] before summarizing the remainder.
	maxErrorItemsInSummary = 3
	// minRedactedSecretLen is the minimum length a credential must have to be
	// replaced with [REDACTED] in error responses. Shorter strings are left
	// untouched so ordinary error messages are not corrupted.
	minRedactedSecretLen = 6
	// minRedactedValueLen is the minimum length a SQL statement or SQL parameter
	// value must have to be replaced with [REDACTED] in error responses.
	minRedactedValueLen = 3
)

// ErrorItem represents a single error entry returned in a multi-error API
// response payload.
type ErrorItem struct {
	// Code is the machine-readable error code for this item, if provided.
	Code string
	// Description is the human-readable description for this item, if provided.
	Description string
	// Field is the input field associated with this error, if provided.
	Field string
}

// APIError represents an HTTP error response returned by the Supabase API.
type APIError struct {
	// StatusCode is the HTTP status code returned by the server.
	StatusCode int
	// Code is the machine-readable error code parsed from the response body, if
	// any.
	Code string
	// Message is the human-readable error message parsed from the response body,
	// if any.
	Message string
	// Details holds additional error detail returned by PostgREST or Supabase
	// RPC endpoints, if any.
	Details string
	// Hint holds an actionable hint returned by PostgREST or Supabase RPC
	// endpoints, if any.
	Hint string
	// Errors holds individual error items parsed from a multi-error response
	// payload, when present.
	Errors []ErrorItem
	// RequestID is the server-assigned request identifier from response headers,
	// if present.
	RequestID string
	// RetryAfter is the parsed Retry-After duration, when provided by the server.
	RetryAfter time.Duration
	// RateLimit holds quota metadata parsed from RateLimit-* response headers.
	RateLimit RateLimit
	// Header is a cloned copy of the response headers with Set-Cookie removed.
	Header http.Header
	// Body holds up to 64 KiB of the raw response body for inspection.
	Body []byte
}

// HasCode reports whether code matches [APIError.Code] or the [ErrorItem.Code]
// of any entry in [APIError.Errors]. It returns false when e is nil or code is
// empty.
func (e *APIError) HasCode(code string) bool {
	if e == nil || code == "" {
		return false
	}
	if e.Code == code {
		return true
	}
	for _, item := range e.Errors {
		if item.Code == code {
			return true
		}
	}
	return false
}

// Error implements the error interface. It formats status, code, message or
// item summaries, and request ID with bounded length and without exposing the
// raw response body or credentials.
func (e *APIError) Error() string {
	prefix := fmt.Sprintf("supabase: http %d", e.StatusCode)
	var suffix string
	if reqID := sanitizeErrorText(e.RequestID); reqID != "" {
		suffix = " (request_id=" + truncateUTF8(reqID, maxErrorRequestIDBytes) + ")"
	}

	detail := formatAPIErrorDetail(e)
	if len(prefix)+len(detail)+len(suffix) <= maxErrorStringBytes {
		return prefix + detail + suffix
	}

	budget := maxErrorStringBytes - len(prefix) - len(suffix)
	return prefix + truncateUTF8(detail, budget) + suffix
}

// formatAPIErrorDetail renders the code/message or multi-error summary portion
// of [*APIError.Error].
func formatAPIErrorDetail(e *APIError) string {
	if len(e.Errors) > 1 {
		shown := min(len(e.Errors), maxErrorItemsInSummary)
		parts := make([]string, 0, shown)
		for _, item := range e.Errors[:shown] {
			if s := formatErrorItem(item); s != "" {
				parts = append(parts, s)
			}
		}
		if len(parts) > 0 {
			out := ": " + strings.Join(parts, "; ")
			if rem := len(e.Errors) - shown; rem > 0 {
				out += fmt.Sprintf(" (+%d more)", rem)
			}
			return out
		}
	}

	var b strings.Builder
	if code := sanitizeErrorText(e.Code); code != "" {
		b.WriteString(" ")
		b.WriteString(code)
	}
	if msg := sanitizeErrorText(e.Message); msg != "" {
		b.WriteString(": ")
		b.WriteString(msg)
	}
	if b.Len() == 0 && len(e.Errors) == 1 {
		if s := formatErrorItem(e.Errors[0]); s != "" {
			b.WriteString(": ")
			b.WriteString(s)
		}
	}
	return b.String()
}

// formatErrorItem formats a single [ErrorItem] for summary display.
func formatErrorItem(item ErrorItem) string {
	code := sanitizeErrorText(item.Code)
	desc := sanitizeErrorText(item.Description)
	field := sanitizeErrorText(item.Field)

	var b strings.Builder
	if code != "" {
		b.WriteString(code)
	}
	if field != "" {
		if b.Len() > 0 {
			b.WriteString(" [")
			b.WriteString(field)
			b.WriteString("]")
		} else {
			b.WriteString(field)
		}
	}
	if desc != "" {
		if b.Len() > 0 {
			b.WriteString(": ")
		}
		b.WriteString(desc)
	}
	return b.String()
}

// sanitizeErrorText replaces ASCII control bytes with single spaces and trims
// surrounding whitespace so error strings stay single-line and log-safe.
func sanitizeErrorText(s string) string {
	s = strings.TrimSpace(s)
	if s == "" {
		return ""
	}
	var b strings.Builder
	b.Grow(len(s))
	prevSpace := false
	for i := 0; i < len(s); i++ {
		c := s[i]
		if c < 0x20 || c == 0x7f {
			if !prevSpace {
				b.WriteByte(' ')
				prevSpace = true
			}
			continue
		}
		b.WriteByte(c)
		prevSpace = c == ' '
	}
	return strings.TrimSpace(b.String())
}

// truncateUTF8 shortens s to at most maxBytes bytes on a UTF-8 rune boundary,
// appending "..." when truncation occurs and space permits.
func truncateUTF8(s string, maxBytes int) string {
	if maxBytes <= 0 {
		return ""
	}
	if len(s) <= maxBytes {
		return s
	}
	const ellipsis = "..."
	if maxBytes <= len(ellipsis) {
		return ellipsis[:maxBytes]
	}
	limit := maxBytes - len(ellipsis)
	n := 0
	for i, r := range s {
		size := utf8.RuneLen(r)
		if i+size > limit {
			break
		}
		n = i + size
	}
	return s[:n] + ellipsis
}

// Is reports whether target matches the sentinel error corresponding to
// [APIError.StatusCode].
func (e *APIError) Is(target error) bool {
	switch target {
	case ErrBadRequest:
		return e.StatusCode == http.StatusBadRequest
	case ErrUnauthorized:
		return e.StatusCode == http.StatusUnauthorized
	case ErrForbidden:
		return e.StatusCode == http.StatusForbidden
	case ErrNotFound:
		return e.StatusCode == http.StatusNotFound
	case ErrConflict:
		return e.StatusCode == http.StatusConflict
	case ErrRateLimited:
		return e.StatusCode == http.StatusTooManyRequests
	case ErrServer:
		return e.StatusCode >= 500 && e.StatusCode <= 599
	default:
		return false
	}
}

// sanitizeURLError strips userinfo, query parameters, and fragments from a
// [*url.Error] so credentials in URLs never leak in error messages, while
// preserving the underlying error chain for [errors.Is] and [errors.As].
func sanitizeURLError(err error) error {
	var urlErr *url.Error
	if !errors.As(err, &urlErr) {
		return err
	}
	sanitized := &url.Error{
		Op:  urlErr.Op,
		URL: stripURLSensitive(urlErr.URL),
		Err: urlErr.Err,
	}
	return fmt.Errorf("supabase: request failed: %w", sanitized)
}

// stripURLSensitive removes userinfo, query string, and fragment from rawURL.
func stripURLSensitive(rawURL string) string {
	u, err := url.Parse(rawURL)
	if err != nil {
		// Fall back to trimming everything from '?' or '#' if parsing fails.
		if idx := strings.IndexAny(rawURL, "?#"); idx >= 0 {
			return rawURL[:idx]
		}
		return rawURL
	}
	u.User = nil
	u.RawQuery = ""
	u.Fragment = ""
	return u.String()
}

// cloneSafeHeaders returns a clone of h with Set-Cookie removed.
func cloneSafeHeaders(h http.Header) http.Header {
	if h == nil {
		return nil
	}
	out := h.Clone()
	out.Del("Set-Cookie")
	return out
}

// jsonEscapeString returns s encoded as a JSON string body without the
// surrounding quotes (for example, escaping quotes, backslashes, and control
// characters) so JSON-escaped echoes in error bodies are also redacted.
func jsonEscapeString(s string) string {
	b, _ := json.Marshal(s)
	return string(b[1 : len(b)-1])
}

// buildSecretReplacer returns a [strings.Replacer] that substitutes every
// non-empty secret of at least [minRedactedSecretLen] bytes (raw, JSON-escaped,
// URL query- and path-escaped, and standard base64-encoded) with
// [redactedValue]. It returns nil when no secret qualifies.
func buildSecretReplacer(secrets []string) *strings.Replacer {
	return buildValueReplacer(secrets, minRedactedSecretLen)
}

// buildValueReplacer returns a [strings.Replacer] that substitutes every
// value of at least minLen bytes in raw, JSON-escaped, URL query/path-escaped,
// and standard base64-encoded forms with [redactedValue].
func buildValueReplacer(values []string, minLen int) *strings.Replacer {
	seen := make(map[string]struct{}, len(values)*5)
	var variants []string
	add := func(v string) {
		if _, dup := seen[v]; dup {
			return
		}
		seen[v] = struct{}{}
		variants = append(variants, v)
	}
	for _, raw := range values {
		if len(raw) < minLen {
			continue
		}
		add(raw)
		add(jsonEscapeString(raw))
		add(url.QueryEscape(raw))
		add(url.PathEscape(raw))
		add(base64.StdEncoding.EncodeToString([]byte(raw)))
	}
	if len(variants) == 0 {
		return nil
	}
	sort.Slice(variants, func(i, j int) bool {
		if len(variants[i]) != len(variants[j]) {
			return len(variants[i]) > len(variants[j])
		}
		return variants[i] < variants[j]
	})
	oldnew := make([]string, 0, len(variants)*2)
	for _, v := range variants {
		oldnew = append(oldnew, v, redactedValue)
	}
	return strings.NewReplacer(oldnew...)
}

// redactAPIError scrubs every qualifying credential in secrets from all text
// fields, headers, and the retained response body of apiErr.
func redactAPIError(apiErr *APIError, secrets []string) {
	redactAPIErrorWithMinLen(apiErr, secrets, minRedactedSecretLen)
}

// redactAPIErrorWithMinLen scrubs every value of at least minLen bytes in
// values from all text fields, headers, and the retained response body of
// apiErr.
func redactAPIErrorWithMinLen(apiErr *APIError, values []string, minLen int) {
	replacer := buildValueReplacer(values, minLen)
	if replacer == nil {
		return
	}
	apiErr.Code = replacer.Replace(apiErr.Code)
	apiErr.Message = replacer.Replace(apiErr.Message)
	apiErr.Details = replacer.Replace(apiErr.Details)
	apiErr.Hint = replacer.Replace(apiErr.Hint)
	apiErr.RequestID = replacer.Replace(apiErr.RequestID)
	for i := range apiErr.Errors {
		apiErr.Errors[i].Code = replacer.Replace(apiErr.Errors[i].Code)
		apiErr.Errors[i].Description = replacer.Replace(apiErr.Errors[i].Description)
		apiErr.Errors[i].Field = replacer.Replace(apiErr.Errors[i].Field)
	}
	for _, vals := range apiErr.Header {
		for i, v := range vals {
			vals[i] = replacer.Replace(v)
		}
	}
	if len(apiErr.Body) > 0 {
		apiErr.Body = []byte(replacer.Replace(string(apiErr.Body)))
	}
}

// extractSQLRedactions collects the SQL statement and every string or numeric
// value (of at least [minRedactedValueLen] bytes) inside params so they are
// redacted if echoed back by the server in an error response.
func extractSQLRedactions(sql string, params []json.RawMessage) []string {
	var out []string
	if s := strings.TrimSpace(sql); s != "" {
		out = append(out, s)
	}
	for _, raw := range params {
		trimmed := bytes.TrimSpace(raw)
		if len(trimmed) == 0 {
			continue
		}
		dec := json.NewDecoder(bytes.NewReader(trimmed))
		dec.UseNumber()
		var v any
		if err := dec.Decode(&v); err != nil {
			continue
		}
		collectRedactedJSONValues(v, &out)
	}
	return out
}

// collectRedactedJSONValues recursively appends strings and json.Numbers of at
// least [minRedactedValueLen] bytes from v into out.
func collectRedactedJSONValues(v any, out *[]string) {
	switch val := v.(type) {
	case string:
		if len(val) >= minRedactedValueLen {
			*out = append(*out, val)
		}
	case json.Number:
		if s := val.String(); len(s) >= minRedactedValueLen {
			*out = append(*out, s)
		}
	case []any:
		for _, elem := range val {
			collectRedactedJSONValues(elem, out)
		}
	case map[string]any:
		for _, elem := range val {
			collectRedactedJSONValues(elem, out)
		}
	}
}

// extractAuthSecrets inspects headers and query parameters added or changed by
// an [Authenticator] and returns the raw credential strings to redact if echoed
// back on error.
func extractAuthSecrets(req *http.Request, beforeHeader http.Header, beforeQuery url.Values) []string {
	var out []string
	for k, vals := range req.Header {
		prev := beforeHeader.Values(k)
		for _, v := range vals {
			if containsString(prev, v) {
				continue
			}
			out = append(out, v)
			if tok, ok := strings.CutPrefix(v, "Bearer "); ok {
				out = append(out, strings.TrimSpace(tok))
			} else if b64, ok := strings.CutPrefix(v, "Basic "); ok {
				tok := strings.TrimSpace(b64)
				out = append(out, tok)
				if dec, err := base64.StdEncoding.DecodeString(tok); err == nil {
					s := string(dec)
					out = append(out, s)
					if _, pass, hasColon := strings.Cut(s, ":"); hasColon {
						out = append(out, pass)
					}
				}
			}
		}
	}
	if req.URL != nil && req.URL.RawQuery != "" {
		for k, vals := range req.URL.Query() {
			prev := beforeQuery[k]
			for _, v := range vals {
				if !containsString(prev, v) {
					out = append(out, v)
				}
			}
		}
	}
	return out
}

// containsString reports whether target is present in slice.
func containsString(slice []string, target string) bool {
	for _, s := range slice {
		if s == target {
			return true
		}
	}
	return false
}
