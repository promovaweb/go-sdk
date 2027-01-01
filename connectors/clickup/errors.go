package clickup

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"reflect"
	"sort"
	"strings"
	"time"
	"unicode/utf8"
)

// Sentinel errors returned by [Client] operations and matched by [*APIError.Is].
var (
	// ErrBadRequest matches HTTP 400 Bad Request responses.
	ErrBadRequest = errors.New("clickup: bad request")
	// ErrUnauthorized matches HTTP 401 Unauthorized responses.
	ErrUnauthorized = errors.New("clickup: unauthorized")
	// ErrForbidden matches HTTP 403 Forbidden responses.
	ErrForbidden = errors.New("clickup: forbidden")
	// ErrNotFound matches HTTP 404 Not Found responses.
	ErrNotFound = errors.New("clickup: not found")
	// ErrConflict matches HTTP 409 Conflict responses.
	ErrConflict = errors.New("clickup: conflict")
	// ErrRateLimited matches HTTP 429 Too Many Requests responses.
	ErrRateLimited = errors.New("clickup: rate limited")
	// ErrServer matches HTTP 5xx server error responses.
	ErrServer = errors.New("clickup: server error")
	// ErrResponseTooLarge is returned when a response body exceeds the configured
	// maximum byte limit.
	ErrResponseTooLarge = errors.New("clickup: response body too large")
	// ErrWriteResponseUnreadable is returned when a write or side-effecting
	// request (POST, PUT, PATCH, DELETE) received a 2xx response from the server,
	// but reading or decoding the response body failed or exceeded the limit.
	// The server accepted the operation; callers must not retry without checking
	// the remote state first.
	ErrWriteResponseUnreadable = errors.New("clickup: server accepted write operation, but response body was unreadable; do not retry without checking state first")
)

// Error response retention, redaction, and formatting limits.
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
	// maxErrorRequestIDBytes caps the request/trace ID segment inside
	// [*APIError.Error].
	maxErrorRequestIDBytes = 128
	// maxErrorItemsInSummary caps how many items from [APIError.Errors] are
	// formatted in [*APIError.Error] before summarizing the remainder.
	maxErrorItemsInSummary = 3
	// minRedactedSecretLen is the minimum length of a credential or Secret value
	// eligible for redaction in error payloads. Shorter values are left untouched
	// to avoid corrupting normal error messages.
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

// APIError represents an HTTP error response returned by the ClickUp v2, v3,
// or OIDC API. Any credential or [Secret] value of at least 6 characters sent
// in the failing call is replaced with "[REDACTED]" across all text fields and
// Body.
type APIError struct {
	// StatusCode is the HTTP status code returned by the server.
	StatusCode int
	// Code is the machine-readable error code parsed from the response body
	// (ECODE in v2, error in OIDC, or code in structured errors), if any.
	Code string
	// Message is the human-readable error message parsed from the response body
	// (err in v2, message in v3, or error_description in OIDC), if any.
	Message string
	// TraceID is the trace identifier returned by ClickUp API v3 errors, if any.
	TraceID string
	// Errors holds individual error items parsed from a multi-error response
	// payload, when present.
	Errors []ErrorItem
	// RequestID is the server-assigned request identifier from response headers
	// (or TraceID when headers omit a request ID), if present.
	RequestID string
	// RetryAfter is the parsed Retry-After duration, when provided by the server.
	RetryAfter time.Duration
	// RateLimit holds quota metadata parsed from X-RateLimit-* response headers.
	RateLimit RateLimit
	// Header is a cloned copy of the response headers with Set-Cookie removed.
	Header http.Header
	// Body holds up to 64 KiB of the redacted raw response body for inspection.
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
// item summaries, and request/trace ID with bounded length and without exposing
// the raw response body or credentials.
func (e *APIError) Error() string {
	prefix := fmt.Sprintf("clickup: http %d", e.StatusCode)
	var suffix string
	id := e.RequestID
	if id == "" {
		id = e.TraceID
	}
	if reqID := sanitizeErrorText(id); reqID != "" {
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
	return fmt.Errorf("clickup: request failed: %w", sanitized)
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

// apiErrorPayload models ClickUp v2, v3, OIDC, and generic JSON error response
// shapes. Every field is kept as raw JSON so a single field with an unexpected
// type never prevents parsing the remaining fields.
type apiErrorPayload struct {
	// Err is the ClickUp API v2 human-readable error message ("err").
	Err json.RawMessage `json:"err"`
	// ECODE is the ClickUp API v2 machine-readable error code ("ECODE").
	ECODE json.RawMessage `json:"ECODE"`
	// Code is a generic machine-readable error code ("code").
	Code json.RawMessage `json:"code"`
	// Message is the ClickUp API v3 or generic error message ("message").
	Message json.RawMessage `json:"message"`
	// TraceID is the ClickUp API v3 trace identifier ("trace_id").
	TraceID json.RawMessage `json:"trace_id"`
	// Error holds an OIDC error code string or a nested error object.
	Error json.RawMessage `json:"error"`
	// ErrorDescription is the OIDC error description ("error_description").
	ErrorDescription json.RawMessage `json:"error_description"`
	// Errors holds a list or field-keyed map of individual error items.
	Errors json.RawMessage `json:"errors"`
}

// apiErrorDetail models a nested "error" JSON object.
type apiErrorDetail struct {
	// Code is the nested machine-readable error code (string or number).
	Code json.RawMessage `json:"code"`
	// Message is the nested human-readable error message.
	Message json.RawMessage `json:"message"`
	// Description is an alternative field name for the nested error message.
	Description json.RawMessage `json:"description"`
}

// apiErrorItemPayload models one object entry inside a JSON "errors" array.
type apiErrorItemPayload struct {
	// Code is the item-level machine-readable error code (string or number).
	Code json.RawMessage `json:"code"`
	// Description is the item-level human-readable error description.
	Description json.RawMessage `json:"description"`
	// Message is an alternative field name for the item-level description.
	Message json.RawMessage `json:"message"`
	// Field is the input field associated with this error, if any.
	Field json.RawMessage `json:"field"`
}

// parseAPIError is the single path for constructing an [*APIError] from a
// non-2xx HTTP response. It parses ClickUp v2, v3, and OIDC error envelopes
// and redacts every credential in secrets (raw, URL-encoded, and base64 when
// applicable) from all text fields and Body.
func parseAPIError(
	statusCode int,
	header http.Header,
	body []byte,
	requestID string,
	now time.Time,
	secrets []string,
) *APIError {
	patterns := expandSecretPatterns(secrets)
	redactedBody := redactBytes(truncateErrorBody(body), patterns)

	apiErr := &APIError{
		StatusCode: statusCode,
		RequestID:  redactString(requestID, patterns),
		RateLimit:  parseRateLimit(header, now),
		Header:     cloneSafeHeaders(header),
		Body:       redactedBody,
	}
	if d, ok := parseRetryAfter(header.Get("Retry-After"), now); ok {
		apiErr.RetryAfter = d
	}

	var payload apiErrorPayload
	if len(body) > 0 && json.Unmarshal(body, &payload) == nil {
		// v2 format: {"err": "...", "ECODE": "..."}
		apiErr.Code = parseJSONCode(payload.ECODE)
		apiErr.Message = parseJSONString(payload.Err)
		// v3 format: {"status": ..., "message": "...", "trace_id": "..."}
		if apiErr.Code == "" {
			apiErr.Code = parseJSONCode(payload.Code)
		}
		if apiErr.Message == "" {
			apiErr.Message = parseJSONString(payload.Message)
		}
		apiErr.TraceID = parseJSONString(payload.TraceID)
		// OIDC format: {"error": "...", "error_description": "..."}
		parseNestedErrorField(payload.Error, apiErr)
		if apiErr.Message == "" {
			apiErr.Message = parseJSONString(payload.ErrorDescription)
		}

		if items := parseErrorItems(payload.Errors); len(items) > 0 {
			apiErr.Errors = items
			if apiErr.Code == "" {
				apiErr.Code = items[0].Code
			}
			if apiErr.Message == "" {
				apiErr.Message = items[0].Description
			}
		}
	}

	apiErr.Code = redactString(apiErr.Code, patterns)
	apiErr.Message = redactString(apiErr.Message, patterns)
	apiErr.TraceID = redactString(apiErr.TraceID, patterns)
	for i := range apiErr.Errors {
		apiErr.Errors[i].Code = redactString(apiErr.Errors[i].Code, patterns)
		apiErr.Errors[i].Description = redactString(apiErr.Errors[i].Description, patterns)
		apiErr.Errors[i].Field = redactString(apiErr.Errors[i].Field, patterns)
	}
	if apiErr.RequestID == "" && apiErr.TraceID != "" {
		apiErr.RequestID = apiErr.TraceID
	}
	return apiErr
}

// expandSecretPatterns expands raw secret strings (>= minRedactedSecretLen)
// into unique redaction patterns covering raw, URL-encoded, and Base64 forms,
// sorted longest-first so longer encodings are replaced before substrings.
func expandSecretPatterns(secrets []string) []string {
	if len(secrets) == 0 {
		return nil
	}
	seen := make(map[string]struct{}, len(secrets)*4)
	add := func(s string) {
		seen[s] = struct{}{}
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
	if len(seen) == 0 {
		return nil
	}
	out := make([]string, 0, len(seen))
	for p := range seen {
		out = append(out, p)
	}
	sort.Slice(out, func(i, j int) bool {
		if len(out[i]) != len(out[j]) {
			return len(out[i]) > len(out[j])
		}
		return out[i] < out[j]
	})
	return out
}

// redactString replaces all occurrences of patterns in s with redactedValue.
func redactString(s string, patterns []string) string {
	if s == "" || len(patterns) == 0 {
		return s
	}
	for _, p := range patterns {
		s = strings.ReplaceAll(s, p, redactedValue)
	}
	return s
}

// redactBytes replaces all occurrences of patterns in b with redactedValue.
func redactBytes(b []byte, patterns []string) []byte {
	if len(b) == 0 || len(patterns) == 0 {
		return b
	}
	out := b
	for _, p := range patterns {
		out = bytes.ReplaceAll(out, []byte(p), []byte(redactedValue))
	}
	return out
}

// collectRequestSecrets inspects auth, req headers, and a request body value
// to collect raw secret strings eligible for error redaction.
func collectRequestSecrets(auth Authenticator, req *http.Request, body any) []string {
	var out []string
	if sr, ok := auth.(secretRevealer); ok {
		out = append(out, sr.activeSecrets()...)
	}
	if req != nil {
		if authHdr := strings.TrimSpace(req.Header.Get("Authorization")); authHdr != "" {
			out = append(out, authHdr)
			if scheme, rest, ok := strings.Cut(authHdr, " "); ok && rest != "" {
				out = append(out, rest)
				if strings.EqualFold(scheme, "Basic") {
					if decoded, err := base64.StdEncoding.DecodeString(rest); err == nil {
						out = append(out, string(decoded))
						if _, pass, hasColon := strings.Cut(string(decoded), ":"); hasColon && pass != "" {
							out = append(out, pass)
						}
					}
				}
			}
		}
	}
	if body != nil {
		collectStructSecrets(reflect.ValueOf(body), &out, 0)
	}
	return out
}

// secretReflectType is the reflect.Type of [Secret].
var secretReflectType = reflect.TypeFor[Secret]()

// collectStructSecrets recursively walks v and appends any non-empty [Secret]
// values to out.
func collectStructSecrets(v reflect.Value, out *[]string, depth int) {
	if !v.IsValid() || depth > 8 {
		return
	}
	if v.Type() == secretReflectType {
		if s := v.Interface().(Secret); !s.IsZero() {
			*out = append(*out, s.Reveal())
		}
		return
	}
	switch v.Kind() {
	case reflect.Pointer, reflect.Interface:
		if !v.IsNil() {
			collectStructSecrets(v.Elem(), out, depth+1)
		}
	case reflect.Struct:
		for i := range v.NumField() {
			f := v.Field(i)
			if v.Type().Field(i).IsExported() {
				collectStructSecrets(f, out, depth+1)
			}
		}
	case reflect.Slice, reflect.Array:
		for i := range v.Len() {
			collectStructSecrets(v.Index(i), out, depth+1)
		}
	case reflect.Map:
		iter := v.MapRange()
		for iter.Next() {
			collectStructSecrets(iter.Value(), out, depth+1)
		}
	}
}
