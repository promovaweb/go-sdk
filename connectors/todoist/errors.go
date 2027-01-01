package todoist

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
)

// Sentinel errors returned by [Client] operations and matched by [*APIError.Is].
var (
	// ErrBadRequest matches HTTP 400 Bad Request responses.
	ErrBadRequest = errors.New("todoist: bad request")
	// ErrUnauthorized matches HTTP 401 Unauthorized responses.
	ErrUnauthorized = errors.New("todoist: unauthorized")
	// ErrForbidden matches HTTP 403 Forbidden responses.
	ErrForbidden = errors.New("todoist: forbidden")
	// ErrNotFound matches HTTP 404 Not Found responses.
	ErrNotFound = errors.New("todoist: not found")
	// ErrConflict matches HTTP 409 Conflict responses.
	ErrConflict = errors.New("todoist: conflict")
	// ErrUnprocessableEntity matches HTTP 422 Unprocessable Entity responses.
	ErrUnprocessableEntity = errors.New("todoist: unprocessable entity")
	// ErrRateLimited matches HTTP 429 Too Many Requests responses.
	ErrRateLimited = errors.New("todoist: rate limited")
	// ErrServer matches HTTP 5xx server error responses.
	ErrServer = errors.New("todoist: server error")
	// ErrResponseTooLarge is returned when a response body exceeds the configured
	// maximum byte limit.
	ErrResponseTooLarge = errors.New("todoist: response body too large")
	// ErrWriteResponseUnreadable is returned when a write or side-effecting
	// request received a 2xx response from the server, but reading or decoding
	// the response body failed. The server may have already applied the change;
	// callers must inspect state before retrying.
	ErrWriteResponseUnreadable = errors.New("todoist: write accepted by server but response body was unreadable; do not retry without verifying state")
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
	// minRedactedSecretLen is the minimum byte length of a secret redacted from
	// echoed API error responses so short tokens cannot corrupt ordinary messages.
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

// APIError represents an HTTP error response returned by the Todoist API or
// OAuth 2.0 token endpoint. Any active request credential of at least six bytes
// echoed by the server is replaced with "[REDACTED]" across all text fields and
// Body.
type APIError struct {
	// StatusCode is the HTTP status code returned by the server.
	StatusCode int
	// Code is the machine-readable error code parsed from the response body
	// (such as Todoist's numeric error_code or OAuth error code), if any.
	Code string
	// ErrorTag is the symbolic Todoist error tag (for example, "NOT_FOUND"), if
	// provided by the API.
	ErrorTag string
	// Message is the human-readable error message parsed from the response body,
	// if any.
	Message string
	// EventID is the Todoist error_extra.event_id correlation hash, if provided.
	EventID string
	// Errors holds individual error items parsed from a multi-error response
	// payload, when present.
	Errors []ErrorItem
	// RequestID is the server-assigned request identifier from response headers,
	// if present.
	RequestID string
	// RetryAfter is the parsed wait duration from Retry-After header or
	// Todoist's error_extra.retry_after field, when provided by the server.
	RetryAfter time.Duration
	// RateLimit holds quota metadata parsed from RateLimit-* response headers.
	RateLimit RateLimit
	// Header is a cloned copy of the response headers with Set-Cookie removed.
	Header http.Header
	// Body holds up to 64 KiB of the redacted raw response body for inspection.
	Body []byte
}

// HasCode reports whether code matches [APIError.Code], [APIError.ErrorTag],
// or the [ErrorItem.Code] of any entry in [APIError.Errors]. It returns false
// when e is nil or code is empty.
func (e *APIError) HasCode(code string) bool {
	if e == nil || code == "" {
		return false
	}
	if e.Code == code || e.ErrorTag == code {
		return true
	}
	for _, item := range e.Errors {
		if item.Code == code {
			return true
		}
	}
	return false
}

// Error implements the error interface. It formats status, tag/code, message
// or item summaries, and request ID with bounded length and without exposing
// raw credentials.
func (e *APIError) Error() string {
	prefix := fmt.Sprintf("todoist: http %d", e.StatusCode)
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
	code := sanitizeErrorText(e.ErrorTag)
	if code == "" {
		code = sanitizeErrorText(e.Code)
	}
	if code != "" {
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
	case ErrUnprocessableEntity:
		return e.StatusCode == http.StatusUnprocessableEntity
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
	return fmt.Errorf("todoist: request failed: %w", sanitized)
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

// todoistErrorPayload models Todoist API v1 and OAuth 2.0 JSON error bodies.
type todoistErrorPayload struct {
	// Error is the human-readable Todoist error message or OAuth error code.
	Error json.RawMessage `json:"error"`
	// ErrorDescription is the OAuth 2.0 RFC 6749 error description.
	ErrorDescription json.RawMessage `json:"error_description"`
	// ErrorCode is the numeric Todoist error code.
	ErrorCode json.RawMessage `json:"error_code"`
	// ErrorTag is the symbolic Todoist error tag (for example, "NOT_FOUND").
	ErrorTag json.RawMessage `json:"error_tag"`
	// ErrorExtra holds structured Todoist metadata such as retry_after and
	// event_id.
	ErrorExtra json.RawMessage `json:"error_extra"`
	// Code is a generic error code field.
	Code json.RawMessage `json:"code"`
	// Message is a generic human-readable message field.
	Message json.RawMessage `json:"message"`
	// Errors holds a list or field-keyed map of individual error items.
	Errors json.RawMessage `json:"errors"`
}

// todoistErrorExtra models known fields inside Todoist's error_extra object.
type todoistErrorExtra struct {
	// EventID is the server correlation hash.
	EventID json.RawMessage `json:"event_id"`
	// RetryAfter is the suggested wait in seconds.
	RetryAfter json.RawMessage `json:"retry_after"`
}

// apiErrorItemPayload models one object entry inside a JSON "errors" array.
type apiErrorItemPayload struct {
	// Code is the item-level machine-readable error code.
	Code json.RawMessage `json:"code"`
	// Description is the item-level human-readable error description.
	Description json.RawMessage `json:"description"`
	// Message is an alternative field name for the item-level description.
	Message json.RawMessage `json:"message"`
	// Field is the input field associated with this error, if any.
	Field json.RawMessage `json:"field"`
}

// buildAPIError is the single constructor path for [*APIError] across both API
// and OAuth token endpoints. It parses Todoist v1 error fields (including
// error_extra.retry_after), OAuth RFC 6749 fields, and redacts any active
// request secrets of at least six bytes from every text field and Body.
func buildAPIError(
	statusCode int,
	header http.Header,
	body []byte,
	requestID string,
	now time.Time,
	secrets []string,
) *APIError {
	replacer := buildSecretReplacer(secrets)
	redactedBody := truncateErrorBody(body)
	if replacer != nil && len(redactedBody) > 0 {
		redactedBody = []byte(replacer.Replace(string(redactedBody)))
	}

	apiErr := &APIError{
		StatusCode: statusCode,
		RequestID:  redactString(requestID, replacer),
		RateLimit:  parseRateLimit(header),
		Header:     cloneSafeHeaders(header),
		Body:       redactedBody,
	}
	if d, ok := parseRetryAfter(header.Get("Retry-After"), now); ok {
		apiErr.RetryAfter = d
	}

	var payload todoistErrorPayload
	if len(redactedBody) > 0 && json.Unmarshal(redactedBody, &payload) == nil {
		apiErr.Code = parseJSONCode(payload.ErrorCode)
		if apiErr.Code == "" {
			apiErr.Code = parseJSONCode(payload.Code)
		}
		apiErr.ErrorTag = parseJSONString(payload.ErrorTag)
		apiErr.Message = parseJSONString(payload.Message)

		errStr := parseJSONString(payload.Error)
		errDesc := parseJSONString(payload.ErrorDescription)
		if errDesc != "" {
			// OAuth 2.0 RFC 6749 format: {"error": "invalid_grant", "error_description": "..."}
			if apiErr.Code == "" {
				apiErr.Code = errStr
			}
			if apiErr.Message == "" {
				apiErr.Message = errDesc
			}
		} else if errStr != "" {
			// Todoist API v1 format: {"error": "Task not found", "error_code": 478, "error_tag": "NOT_FOUND"}
			if apiErr.Message == "" {
				apiErr.Message = errStr
			}
		}

		if len(bytes.TrimSpace(payload.ErrorExtra)) > 0 {
			var extra todoistErrorExtra
			if json.Unmarshal(payload.ErrorExtra, &extra) == nil {
				apiErr.EventID = parseJSONString(extra.EventID)
				if apiErr.RetryAfter == 0 {
					if d, ok := parseJSONRetryAfter(extra.RetryAfter); ok {
						apiErr.RetryAfter = d
					}
				}
			}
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

	// Ensure every text field is redacted even if JSON unescaping re-materialized
	// an escaped secret.
	if replacer != nil {
		apiErr.Code = replacer.Replace(apiErr.Code)
		apiErr.ErrorTag = replacer.Replace(apiErr.ErrorTag)
		apiErr.Message = replacer.Replace(apiErr.Message)
		apiErr.EventID = replacer.Replace(apiErr.EventID)
		for i := range apiErr.Errors {
			apiErr.Errors[i].Code = replacer.Replace(apiErr.Errors[i].Code)
			apiErr.Errors[i].Description = replacer.Replace(apiErr.Errors[i].Description)
			apiErr.Errors[i].Field = replacer.Replace(apiErr.Errors[i].Field)
		}
	}
	return apiErr
}

// buildSecretReplacer constructs a [*strings.Replacer] that replaces each
// secret of at least minRedactedSecretLen bytes (raw, URL-escaped, and raw
// base64/Basic encodings when present) with redactedValue, longest first.
func buildSecretReplacer(secrets []string) *strings.Replacer {
	if len(secrets) == 0 {
		return nil
	}
	seen := make(map[string]struct{}, len(secrets)*2)
	variants := make([]string, 0, len(secrets)*2)
	add := func(v string) {
		if _, ok := seen[v]; ok {
			return
		}
		seen[v] = struct{}{}
		variants = append(variants, v)
	}
	for _, s := range secrets {
		if len(s) < minRedactedSecretLen {
			continue
		}
		add(s)
		add(url.QueryEscape(s))
	}
	if len(variants) == 0 {
		return nil
	}
	// Sort longest first so longer composite tokens (such as Basic auth blobs)
	// are replaced before shorter substrings.
	sort.Slice(variants, func(i, j int) bool {
		if len(variants[i]) != len(variants[j]) {
			return len(variants[i]) > len(variants[j])
		}
		return variants[i] < variants[j]
	})
	pairs := make([]string, 0, len(variants)*2)
	for _, v := range variants {
		pairs = append(pairs, v, redactedValue)
	}
	return strings.NewReplacer(pairs...)
}

// redactString applies replacer to s when replacer is non-nil.
func redactString(s string, replacer *strings.Replacer) string {
	if replacer == nil || s == "" {
		return s
	}
	return replacer.Replace(s)
}

// collectRequestSecrets extracts sensitive credential values from req's
// Authorization header (Bearer token or Basic auth blob and password) plus any
// extra secrets supplied for the call.
func collectRequestSecrets(req *http.Request, extra []Secret) []string {
	var out []string
	if req != nil {
		auth := strings.TrimSpace(req.Header.Get("Authorization"))
		if rest, ok := cutSpacePrefixFold(auth, "Bearer"); ok && rest != "" {
			out = append(out, rest)
		} else if rest, ok := cutSpacePrefixFold(auth, "Basic"); ok && rest != "" {
			out = append(out, rest)
			if raw, err := base64.StdEncoding.DecodeString(rest); err == nil {
				if _, pass, hasColon := strings.Cut(string(raw), ":"); hasColon && pass != "" {
					out = append(out, pass)
				}
			}
		}
	}
	for _, s := range extra {
		if v := s.Reveal(); v != "" {
			out = append(out, v)
		}
	}
	return out
}

// cutSpacePrefixFold reports whether s begins with prefix (case-insensitive)
// followed by ASCII whitespace, returning the trimmed remainder.
func cutSpacePrefixFold(s, prefix string) (string, bool) {
	if len(s) <= len(prefix) {
		return "", false
	}
	if !strings.EqualFold(s[:len(prefix)], prefix) {
		return "", false
	}
	if s[len(prefix)] != ' ' && s[len(prefix)] != '\t' {
		return "", false
	}
	return strings.TrimSpace(s[len(prefix)+1:]), true
}

// parseJSONRetryAfter parses a JSON number or numeric string representing
// retry_after seconds inside Todoist's error_extra object.
func parseJSONRetryAfter(raw json.RawMessage) (time.Duration, bool) {
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null")) {
		return 0, false
	}
	if trimmed[0] == '"' {
		return parseDeltaSeconds(parseJSONString(trimmed))
	}
	dec := json.NewDecoder(bytes.NewReader(trimmed))
	dec.UseNumber()
	var num json.Number
	if dec.Decode(&num) != nil {
		return 0, false
	}
	if secs, err := strconv.ParseInt(num.String(), 10, 64); err == nil {
		if secs < 0 {
			return 0, false
		}
		if secs > (1<<63-1)/int64(time.Second) {
			return time.Duration(1<<63 - 1), true
		}
		return time.Duration(secs) * time.Second, true
	}
	return 0, false
}

// parseErrorItems parses a JSON "errors" value tolerantly, accepting an array
// of objects, an array of strings, or an object mapping field names to strings
// or string arrays.
func parseErrorItems(raw json.RawMessage) []ErrorItem {
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null")) {
		return nil
	}
	switch trimmed[0] {
	case '[':
		return parseErrorItemsArray(trimmed)
	case '{':
		return parseErrorItemsMap(trimmed)
	default:
		return nil
	}
}

// parseErrorItemsArray parses a JSON array of error objects or strings.
func parseErrorItemsArray(raw []byte) []ErrorItem {
	var elems []json.RawMessage
	if json.Unmarshal(raw, &elems) != nil || len(elems) == 0 {
		return nil
	}
	items := make([]ErrorItem, 0, min(len(elems), maxErrorItems))
	for _, elem := range elems {
		if len(items) >= maxErrorItems {
			break
		}
		trimmed := bytes.TrimSpace(elem)
		if s := parseJSONString(trimmed); s != "" {
			items = append(items, ErrorItem{Description: s})
			continue
		}
		if len(trimmed) == 0 || trimmed[0] != '{' {
			continue
		}
		var obj apiErrorItemPayload
		_ = json.Unmarshal(trimmed, &obj)
		code := parseJSONCode(obj.Code)
		desc := parseJSONString(obj.Description)
		if desc == "" {
			desc = parseJSONString(obj.Message)
		}
		field := parseJSONString(obj.Field)
		if code == "" && desc == "" && field == "" {
			continue
		}
		items = append(items, ErrorItem{
			Code:        code,
			Description: desc,
			Field:       field,
		})
	}
	if len(items) == 0 {
		return nil
	}
	return items
}

// parseErrorItemsMap parses a JSON object mapping field names to a string or a
// string array in deterministic sorted-key order.
func parseErrorItemsMap(raw []byte) []ErrorItem {
	var fields map[string]json.RawMessage
	if json.Unmarshal(raw, &fields) != nil || len(fields) == 0 {
		return nil
	}
	keys := make([]string, 0, len(fields))
	for k := range fields {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	var items []ErrorItem
	for _, field := range keys {
		if len(items) >= maxErrorItems {
			break
		}
		val := bytes.TrimSpace(fields[field])
		if s := parseJSONString(val); s != "" {
			items = append(items, ErrorItem{Field: field, Description: s})
			continue
		}
		if len(val) == 0 || val[0] != '[' {
			continue
		}
		var list []json.RawMessage
		_ = json.Unmarshal(val, &list)
		for _, entry := range list {
			if len(items) >= maxErrorItems {
				break
			}
			if s := parseJSONString(entry); s != "" {
				items = append(items, ErrorItem{Field: field, Description: s})
			}
		}
	}
	if len(items) == 0 {
		return nil
	}
	return items
}

// parseJSONString decodes a JSON string from raw, returning empty on any other
// JSON type or malformed input.
func parseJSONString(raw json.RawMessage) string {
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 || trimmed[0] != '"' {
		return ""
	}
	var s string
	if json.Unmarshal(trimmed, &s) != nil {
		return ""
	}
	return s
}

// parseJSONCode decodes a JSON string or JSON number as a string error code,
// returning empty on any other JSON type or malformed input.
func parseJSONCode(raw json.RawMessage) string {
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 {
		return ""
	}
	if trimmed[0] == '"' {
		return parseJSONString(trimmed)
	}
	if trimmed[0] == '-' || (trimmed[0] >= '0' && trimmed[0] <= '9') {
		dec := json.NewDecoder(bytes.NewReader(trimmed))
		dec.UseNumber()
		var num json.Number
		if dec.Decode(&num) == nil {
			return num.String()
		}
	}
	return ""
}

// truncateErrorBody returns a copy of body capped at maxErrorBodyBytes.
func truncateErrorBody(body []byte) []byte {
	if len(body) == 0 {
		return nil
	}
	n := len(body)
	if n > maxErrorBodyBytes {
		n = maxErrorBodyBytes
	}
	out := make([]byte, n)
	copy(out, body[:n])
	return out
}

// extractRequestID returns the server request identifier from standard headers.
func extractRequestID(h http.Header) string {
	if h == nil {
		return ""
	}
	if id := strings.TrimSpace(h.Get("X-Request-Id")); id != "" {
		return id
	}
	return strings.TrimSpace(h.Get("Request-Id"))
}
