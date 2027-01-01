package orkesio

import (
	"encoding/base64"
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
	ErrBadRequest = errors.New("orkesio: bad request")
	// ErrUnauthorized matches HTTP 401 Unauthorized responses.
	ErrUnauthorized = errors.New("orkesio: unauthorized")
	// ErrForbidden matches HTTP 403 Forbidden responses.
	ErrForbidden = errors.New("orkesio: forbidden")
	// ErrNotFound matches HTTP 404 Not Found responses.
	ErrNotFound = errors.New("orkesio: not found")
	// ErrConflict matches HTTP 409 Conflict responses.
	ErrConflict = errors.New("orkesio: conflict")
	// ErrRateLimited matches HTTP 429 Too Many Requests responses.
	ErrRateLimited = errors.New("orkesio: rate limited")
	// ErrNotImplemented matches HTTP 501 Not Implemented responses (for example,
	// unsupported_for_channel).
	ErrNotImplemented = errors.New("orkesio: unsupported for channel")
	// ErrDisconnected matches HTTP 503 Service Unavailable responses with code
	// "disconnected".
	ErrDisconnected = errors.New("orkesio: inbox disconnected")
	// ErrServer matches HTTP 5xx server error responses.
	ErrServer = errors.New("orkesio: server error")
	// ErrResponseTooLarge is returned when a response body exceeds the configured
	// maximum byte limit.
	ErrResponseTooLarge = errors.New("orkesio: response body too large")
	// ErrWriteResponseUnreadable matches [*WriteResponseError] when a write
	// request (POST, PUT, PATCH, DELETE) received a 2xx status from the server
	// but its response body could not be read or decoded. Callers must not retry
	// blindly without querying the resource first.
	ErrWriteResponseUnreadable = errors.New("orkesio: write accepted by server but response was unreadable; verify before retrying")
)

// WriteResponseError reports that a mutating request (POST, PUT, PATCH,
// DELETE) succeeded with a 2xx HTTP status, but reading or decoding the
// response body failed. Callers must NOT retry automatically because the server
// already accepted the operation. Use [errors.Is] with
// [ErrWriteResponseUnreadable] to detect this condition and [errors.Unwrap] to
// inspect the underlying cause.
type WriteResponseError struct {
	// Method is the HTTP write method (POST, PUT, PATCH, or DELETE).
	Method string
	// StatusCode is the 2xx HTTP status code returned by the server.
	StatusCode int
	// RequestID is the server request identifier from response headers, if any.
	RequestID string
	// Err is the underlying read, size-limit, empty-body, or JSON decode error.
	Err error
}

// Error implements the error interface.
func (e *WriteResponseError) Error() string {
	var b strings.Builder
	fmt.Fprintf(&b, "orkesio: %s accepted with http %d but response was unreadable (do not retry without verifying)", e.Method, e.StatusCode)
	if reqID := sanitizeErrorText(e.RequestID); reqID != "" {
		b.WriteString(" (request_id=")
		b.WriteString(truncateUTF8(reqID, maxErrorRequestIDBytes))
		b.WriteString(")")
	}
	if e.Err != nil {
		b.WriteString(": ")
		b.WriteString(sanitizeErrorText(e.Err.Error()))
	}
	return b.String()
}

// Unwrap returns the underlying read or decode error.
func (e *WriteResponseError) Unwrap() error {
	return e.Err
}

// Is allows matching [*WriteResponseError] with [ErrWriteResponseUnreadable].
func (e *WriteResponseError) Is(target error) bool {
	return target == ErrWriteResponseUnreadable
}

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

// APIError represents an HTTP error response returned by the Orkesio API.
type APIError struct {
	// StatusCode is the HTTP status code returned by the server.
	StatusCode int
	// Code is the machine-readable error code parsed from the response body, if
	// any.
	Code string
	// Message is the human-readable error message parsed from the response body,
	// if any.
	Message string
	// Field is the input field reported by the Orkesio API for validation errors,
	// if present (for example, "inboxid" or "choices[1].title").
	Field string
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
	prefix := fmt.Sprintf("orkesio: http %d", e.StatusCode)
	var suffix string
	if reqID := sanitizeErrorText(e.RequestID); reqID != "" {
		suffix = " (request_id=" + truncateUTF8(reqID, maxErrorRequestIDBytes) + ")"
	}

	detail := formatAPIErrorDetail(e)
	if len(prefix)+len(detail)+len(suffix) <= maxErrorStringBytes {
		return prefix + detail + suffix
	}

	// len(prefix) <= 34 and len(suffix) <= 79 while maxErrorStringBytes is 512,
	// so budget is always positive.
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
	if field := sanitizeErrorText(e.Field); field != "" {
		b.WriteString(" [")
		b.WriteString(field)
		b.WriteString("]")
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
	case ErrNotImplemented:
		return e.StatusCode == http.StatusNotImplemented
	case ErrDisconnected:
		return e.StatusCode == http.StatusServiceUnavailable && e.Code == "disconnected"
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
	return fmt.Errorf("orkesio: request failed: %w", sanitized)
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

// buildSecretReplacer returns a [strings.Replacer] that substitutes every
// non-empty secret of at least [minRedactedSecretLen] bytes (raw, URL query-
// and path-escaped, and standard base64-encoded) with [redactedValue]. It
// returns nil when no secret qualifies.
func buildSecretReplacer(secrets []string) *strings.Replacer {
	seen := make(map[string]struct{}, len(secrets)*4)
	var variants []string
	add := func(v string) {
		if _, dup := seen[v]; dup {
			return
		}
		seen[v] = struct{}{}
		variants = append(variants, v)
	}
	for _, raw := range secrets {
		if len(raw) < minRedactedSecretLen {
			continue
		}
		add(raw)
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
// fields and the retained response body of apiErr.
func redactAPIError(apiErr *APIError, secrets []string) {
	replacer := buildSecretReplacer(secrets)
	if replacer == nil {
		return
	}
	apiErr.Code = replacer.Replace(apiErr.Code)
	apiErr.Message = replacer.Replace(apiErr.Message)
	apiErr.Field = replacer.Replace(apiErr.Field)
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
