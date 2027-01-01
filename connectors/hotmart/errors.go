package hotmart

import (
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"
	"unicode/utf8"
)

// Sentinel errors returned by [Client] operations and matched by [*APIError.Is]
// or [*WriteResponseError.Is].
var (
	// ErrBadRequest matches HTTP 400 Bad Request responses.
	ErrBadRequest = errors.New("hotmart: bad request")
	// ErrUnauthorized matches HTTP 401 Unauthorized responses.
	ErrUnauthorized = errors.New("hotmart: unauthorized")
	// ErrForbidden matches HTTP 403 Forbidden responses.
	ErrForbidden = errors.New("hotmart: forbidden")
	// ErrNotFound matches HTTP 404 Not Found responses.
	ErrNotFound = errors.New("hotmart: not found")
	// ErrConflict matches HTTP 409 Conflict responses.
	ErrConflict = errors.New("hotmart: conflict")
	// ErrRateLimited matches HTTP 429 Too Many Requests responses.
	ErrRateLimited = errors.New("hotmart: rate limited")
	// ErrServer matches HTTP 5xx server error responses.
	ErrServer = errors.New("hotmart: server error")
	// ErrResponseTooLarge is returned when a response body exceeds the configured
	// maximum byte limit.
	ErrResponseTooLarge = errors.New("hotmart: response body too large")
	// ErrWriteResponseUnreadable is returned (wrapped in [*WriteResponseError])
	// when a write request (POST, PUT, PATCH, DELETE) received a 2xx HTTP status
	// from the server, meaning the operation was accepted, but the response body
	// was empty, truncated, malformed, failed to read, or exceeded the size
	// limit. Callers must inspect server state before retrying to avoid
	// duplicate charges, refunds, or notifications.
	ErrWriteResponseUnreadable = errors.New("hotmart: server accepted write request but response body was unreadable; check state before retrying")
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
)

// WriteResponseError is returned when a write request (POST, PUT, PATCH,
// DELETE) received a 2xx status code from the Hotmart API, indicating the
// server accepted the mutation, but reading or decoding the response body
// failed. It matches [ErrWriteResponseUnreadable] via [errors.Is] and unwraps
// to the underlying read or decode cause.
type WriteResponseError struct {
	// StatusCode is the 2xx HTTP status code returned by the server.
	StatusCode int
	// RequestID is the server-assigned request identifier, if present.
	RequestID string
	// Err is the underlying read, size-limit, or JSON decode error.
	Err error
}

// Error implements the error interface.
func (e *WriteResponseError) Error() string {
	var b strings.Builder
	fmt.Fprintf(&b, "hotmart: write accepted with http %d but response was unreadable (do not retry without checking state): %v", e.StatusCode, e.Err)
	if reqID := sanitizeErrorText(e.RequestID); reqID != "" {
		b.WriteString(" (request_id=")
		b.WriteString(truncateUTF8(reqID, maxErrorRequestIDBytes))
		b.WriteString(")")
	}
	return b.String()
}

// Unwrap returns the underlying read or decode error.
func (e *WriteResponseError) Unwrap() error {
	return e.Err
}

// Is reports whether target is [ErrWriteResponseUnreadable].
func (e *WriteResponseError) Is(target error) bool {
	return target == ErrWriteResponseUnreadable
}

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

// APIError represents an HTTP error response returned by the Hotmart API.
type APIError struct {
	// StatusCode is the HTTP status code returned by the server.
	StatusCode int
	// Code is the machine-readable error code parsed from the response body
	// (such as "invalid_token", "too_many_requests", or "internal_server_error").
	Code string
	// Message is the human-readable error message parsed from the response body
	// (Hotmart "error_description" or "message").
	Message string
	// ErrorURI is the documentation URL returned by Hotmart in "error_uri", if
	// any.
	ErrorURI string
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
	prefix := fmt.Sprintf("hotmart: http %d", e.StatusCode)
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
	return fmt.Errorf("hotmart: request failed: %w", sanitized)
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
