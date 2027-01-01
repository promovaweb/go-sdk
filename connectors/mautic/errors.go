package mautic

import (
	"encoding/base64"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
)

// minRedactedSecretLen is the minimum length (in bytes) of a secret that is
// replaced with [redactedValue] inside error payloads. Shorter secrets are not
// substituted so short tokens cannot corrupt ordinary error messages.
const minRedactedSecretLen = 6

// Sentinel errors returned by [Client] operations and matched by [*APIError.Is]
// or [*AcceptedWriteError.Is].
var (
	// ErrBadRequest matches HTTP 400 Bad Request responses.
	ErrBadRequest = errors.New("mautic: bad request")
	// ErrUnauthorized matches HTTP 401 Unauthorized responses.
	ErrUnauthorized = errors.New("mautic: unauthorized")
	// ErrForbidden matches HTTP 403 Forbidden responses.
	ErrForbidden = errors.New("mautic: forbidden")
	// ErrNotFound matches HTTP 404 Not Found responses.
	ErrNotFound = errors.New("mautic: not found")
	// ErrConflict matches HTTP 409 Conflict responses.
	ErrConflict = errors.New("mautic: conflict")
	// ErrRateLimited matches HTTP 429 Too Many Requests responses.
	ErrRateLimited = errors.New("mautic: rate limited")
	// ErrServer matches HTTP 5xx server error responses.
	ErrServer = errors.New("mautic: server error")
	// ErrResponseTooLarge is returned when a response body exceeds the configured
	// maximum byte limit.
	ErrResponseTooLarge = errors.New("mautic: response body too large")
	// ErrAcceptedWriteResponse matches [*AcceptedWriteError], returned when the
	// server responded with a 2xx status to a write or side-effect request but
	// the response body could not be read or decoded. Callers must verify the
	// resource state before retrying to avoid duplicate side effects.
	ErrAcceptedWriteResponse = errors.New("mautic: write accepted by server but response could not be read or decoded; verify state before retrying")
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

// AcceptedWriteError is returned when the server accepted a write request
// (POST, PUT, PATCH, DELETE) or a side-effect GET (such as
// [SMSesService.SendToContact]) with a 2xx status code, but the response body
// was empty, truncated, exceeded the byte limit, or failed JSON decoding.
// Callers should inspect the returned [*Response] and verify state on the
// server before retrying.
type AcceptedWriteError struct {
	// StatusCode is the 2xx HTTP status code returned by the server.
	StatusCode int
	// RequestID is the server-assigned request identifier, if present.
	RequestID string
	// Err is the underlying read, size-limit, or decode error.
	Err error
}

// Error implements the error interface.
func (e *AcceptedWriteError) Error() string {
	var b strings.Builder
	fmt.Fprintf(&b, "mautic: http %d write accepted but response unreadable (do not retry blindly)", e.StatusCode)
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
func (e *AcceptedWriteError) Unwrap() error {
	return e.Err
}

// Is reports whether target is [ErrAcceptedWriteResponse].
func (e *AcceptedWriteError) Is(target error) bool {
	return target == ErrAcceptedWriteResponse
}

// ErrorItem represents a single error entry returned in a multi-error API
// response payload.
type ErrorItem struct {
	// Code is the machine-readable error code or Mautic error type for this item.
	Code string
	// Description is the human-readable description for this item, if provided.
	Description string
	// Field is the input field associated with this error, if provided.
	Field string
}

// APIError represents an HTTP error response returned by the Mautic API.
type APIError struct {
	// StatusCode is the HTTP status code returned by the server.
	StatusCode int
	// Code is the machine-readable error code parsed from the response body, if
	// any.
	Code string
	// Message is the human-readable error message parsed from the response body,
	// if any.
	Message string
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
	prefix := fmt.Sprintf("mautic: http %d", e.StatusCode)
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
	if code := sanitizeErrorText(e.Code); code != "" && code != strconv.Itoa(e.StatusCode) {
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

// effectiveStatusCode returns [APIError.StatusCode], or the numeric body error
// code (400..599) when the server returned a 2xx HTTP status with an embedded
// errors payload.
func (e *APIError) effectiveStatusCode() int {
	if e.StatusCode >= 200 && e.StatusCode < 300 {
		if n, err := strconv.Atoi(e.Code); err == nil && n >= 400 && n <= 599 {
			return n
		}
	}
	return e.StatusCode
}

// Is reports whether target matches the sentinel error corresponding to
// [APIError.StatusCode] (or the numeric body error code on HTTP 2xx embedded
// error payloads).
func (e *APIError) Is(target error) bool {
	code := e.effectiveStatusCode()
	switch target {
	case ErrBadRequest:
		return code == http.StatusBadRequest
	case ErrUnauthorized:
		return code == http.StatusUnauthorized
	case ErrForbidden:
		return code == http.StatusForbidden
	case ErrNotFound:
		return code == http.StatusNotFound
	case ErrConflict:
		return code == http.StatusConflict
	case ErrRateLimited:
		return code == http.StatusTooManyRequests
	case ErrServer:
		return code >= 500 && code <= 599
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
	return fmt.Errorf("mautic: request failed: %w", sanitized)
}

// stripURLSensitive removes userinfo, query string, and fragment from rawURL.
func stripURLSensitive(rawURL string) string {
	u, err := url.Parse(rawURL)
	if err != nil {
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

// collectRequestSecrets gathers sensitive credentials sent on req (from the
// Authorization header, including Basic password/base64 and Bearer token) and
// any [Secret] fields contained in body.
func collectRequestSecrets(req *http.Request, body any) []string {
	var secrets []string
	if req != nil {
		auth := strings.TrimSpace(req.Header.Get("Authorization"))
		switch {
		case strings.HasPrefix(auth, "Basic "):
			b64 := strings.TrimSpace(strings.TrimPrefix(auth, "Basic "))
			secrets = append(secrets, auth, b64)
			if decoded, err := base64.StdEncoding.DecodeString(b64); err == nil {
				if _, pass, ok := strings.Cut(string(decoded), ":"); ok {
					secrets = append(secrets, pass)
				}
			}
		case strings.HasPrefix(auth, "Bearer "):
			tok := strings.TrimSpace(strings.TrimPrefix(auth, "Bearer "))
			secrets = append(secrets, auth, tok)
		}
	}
	if body != nil {
		extractSecretsReflect(reflect.ValueOf(body), &secrets)
	}
	return secrets
}

// secretReflectType is the cached [reflect.Type] of [Secret].
var secretReflectType = reflect.TypeFor[Secret]()

// extractSecretsReflect recursively walks v and appends revealed [Secret]
// values to *out.
func extractSecretsReflect(v reflect.Value, out *[]string) {
	if !v.IsValid() {
		return
	}
	if v.Type() == secretReflectType {
		if sec, ok := v.Interface().(Secret); ok && !sec.IsZero() {
			*out = append(*out, sec.Reveal())
		}
		return
	}
	switch v.Kind() {
	case reflect.Pointer, reflect.Interface:
		if !v.IsNil() {
			extractSecretsReflect(v.Elem(), out)
		}
	case reflect.Struct:
		for i := range v.NumField() {
			if v.Field(i).CanInterface() {
				extractSecretsReflect(v.Field(i), out)
			}
		}
	case reflect.Slice, reflect.Array:
		for i := range v.Len() {
			extractSecretsReflect(v.Index(i), out)
		}
	case reflect.Map:
		iter := v.MapRange()
		for iter.Next() {
			extractSecretsReflect(iter.Value(), out)
		}
	}
}

// redactAPIError scrubs raw, URL-encoded, and Base64-encoded variants of every
// secret (of at least minRedactedSecretLen bytes) from Code, Message, Errors,
// Body, and Header stored on apiErr, and strips Authorization headers.
// redactAPIError scrubs any secret >= minRedactedSecretLen (raw, URL-escaped,
// or Base64-encoded) from apiErr.
func redactAPIError(apiErr *APIError, secrets ...string) {
	redactAPIErrorWithMinLen(apiErr, minRedactedSecretLen, secrets...)
}

// redactAPIErrorWithMinLen scrubs any value of at least minLen bytes (raw,
// URL-escaped, or Base64-encoded) from every text, body, and header field on
// apiErr, replacing longer needles first so shorter substrings do not leave
// partial matches behind.
func redactAPIErrorWithMinLen(apiErr *APIError, minLen int, secrets ...string) {
	if apiErr == nil {
		return
	}
	var needles []string
	seen := make(map[string]struct{})
	addNeedle := func(s string) {
		if _, exists := seen[s]; exists {
			return
		}
		seen[s] = struct{}{}
		needles = append(needles, s)
	}

	for _, raw := range secrets {
		if len(raw) < minLen {
			continue
		}
		addNeedle(raw)
		addNeedle(url.QueryEscape(raw))
		addNeedle(url.PathEscape(raw))
		addNeedle(base64.StdEncoding.EncodeToString([]byte(raw)))
	}
	slices.SortFunc(needles, func(a, b string) int {
		return len(b) - len(a)
	})

	scrub := func(s string) string {
		for _, n := range needles {
			s = strings.ReplaceAll(s, n, redactedValue)
		}
		return s
	}

	apiErr.Code = scrub(apiErr.Code)
	apiErr.Message = scrub(apiErr.Message)
	for i := range apiErr.Errors {
		apiErr.Errors[i].Code = scrub(apiErr.Errors[i].Code)
		apiErr.Errors[i].Description = scrub(apiErr.Errors[i].Description)
		apiErr.Errors[i].Field = scrub(apiErr.Errors[i].Field)
	}
	if len(apiErr.Body) > 0 {
		apiErr.Body = []byte(scrub(string(apiErr.Body)))
	}
	if apiErr.Header != nil {
		apiErr.Header.Del("Authorization")
		apiErr.Header.Del("Proxy-Authorization")
		for k, vals := range apiErr.Header {
			for i, v := range vals {
				vals[i] = scrub(v)
			}
			apiErr.Header[k] = vals
		}
	}
}
