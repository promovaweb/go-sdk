package hubspot

import (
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

// Sentinel errors returned by [Client] operations and matched by [*APIError.Is]
// or [*PartialBatchError.Is].
var (
	// ErrBadRequest matches HTTP 400 Bad Request responses.
	ErrBadRequest = errors.New("hubspot: bad request")
	// ErrUnauthorized matches HTTP 401 Unauthorized responses.
	ErrUnauthorized = errors.New("hubspot: unauthorized")
	// ErrForbidden matches HTTP 403 Forbidden responses.
	ErrForbidden = errors.New("hubspot: forbidden")
	// ErrNotFound matches HTTP 404 Not Found responses.
	ErrNotFound = errors.New("hubspot: not found")
	// ErrConflict matches HTTP 409 Conflict responses.
	ErrConflict = errors.New("hubspot: conflict")
	// ErrRateLimited matches HTTP 429 Too Many Requests responses.
	ErrRateLimited = errors.New("hubspot: rate limited")
	// ErrServer matches HTTP 5xx server error responses.
	ErrServer = errors.New("hubspot: server error")
	// ErrResponseTooLarge is returned when a response body exceeds the configured
	// maximum byte limit.
	ErrResponseTooLarge = errors.New("hubspot: response body too large")
	// ErrWriteResponseUnreadable is returned when a write or side-effecting
	// request received a 2xx response from the server, but reading or decoding
	// the response body failed. Callers must not blindly retry the write.
	ErrWriteResponseUnreadable = errors.New("hubspot: write accepted but response body was unreadable")
	// ErrPartialSuccess matches [*PartialBatchError] when a batch operation
	// returns HTTP 207 Multi-Status with one or more item failures alongside
	// successful results.
	ErrPartialSuccess = errors.New("hubspot: batch operation partially succeeded")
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
	// minRedactedSecretLen is the minimum length a credential or personal datum
	// must have to be replaced with [REDACTED] in error responses. Shorter
	// strings are left untouched so ordinary error messages are not corrupted.
	minRedactedSecretLen = 6
)

// ErrorItem represents a single error entry returned in a HubSpot error
// response payload.
type ErrorItem struct {
	// Code is the machine-readable error code for this item, if provided.
	Code string `json:"code,omitzero"`
	// Description is the human-readable description for this item, if provided.
	Description string `json:"message,omitzero"`
	// Field is the input field ("in") associated with this error, if provided.
	Field string `json:"in,omitzero"`
	// SubCategory is the HubSpot error sub-category for this item, if provided.
	SubCategory string `json:"subCategory,omitzero"`
	// Context holds additional key-value context returned by HubSpot.
	Context map[string][]string `json:"context,omitzero"`
}

// APIError represents an HTTP error response returned by the HubSpot API.
type APIError struct {
	// StatusCode is the HTTP status code returned by the server.
	StatusCode int
	// Code is the machine-readable error code (or HubSpot category) parsed from
	// the response body, if any.
	Code string
	// Category is the HubSpot error category (for example, "VALIDATION_ERROR"),
	// if present.
	Category string
	// SubCategory is the HubSpot error sub-category, if present.
	SubCategory string
	// CorrelationID is the HubSpot correlationId returned in the error body or
	// response headers, if present.
	CorrelationID string
	// Message is the human-readable error message parsed from the response body,
	// if any.
	Message string
	// Errors holds individual error items parsed from a multi-error response
	// payload, when present.
	Errors []ErrorItem
	// RequestID is the server-assigned request identifier from response headers
	// or body correlationId, if present.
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

// BatchError represents a single failure entry returned inside a HubSpot HTTP
// 207 Multi-Status batch response.
type BatchError struct {
	// ID is the optional identifier associated with this error.
	ID string `json:"id,omitzero"`
	// Status is the error status string (typically "error").
	Status string `json:"status,omitzero"`
	// Category is the HubSpot error category.
	Category string `json:"category,omitzero"`
	// SubCategory holds the optional HubSpot sub-category payload.
	SubCategory json.RawMessage `json:"subCategory,omitzero"`
	// Message is the human-readable error message.
	Message string `json:"message,omitzero"`
	// Context holds additional key-value lists describing the failed inputs.
	Context map[string][]string `json:"context,omitzero"`
	// Links holds documentation links returned by HubSpot.
	Links map[string]string `json:"links,omitzero"`
	// Errors holds nested field-level error details.
	Errors []ErrorItem `json:"errors,omitzero"`
}

// BatchResult holds the decoded envelope returned by HubSpot batch operations
// (HTTP 200, 201, or 207 Multi-Status). Results contains only the items the
// server actually returned; the SDK never synthesizes entries for omitted
// inputs.
type BatchResult[T any] struct {
	// Status is the batch execution status ("COMPLETE", "PENDING", etc.).
	Status string `json:"status"`
	// Results holds the successfully processed items returned by HubSpot.
	Results []T `json:"results"`
	// NumErrors is the number of failed items reported on HTTP 207 responses.
	NumErrors int `json:"numErrors,omitzero"`
	// Errors holds per-item failure details returned on HTTP 207 responses.
	Errors []BatchError `json:"errors,omitzero"`
	// RequestedAt is the timestamp when the batch was requested, if present.
	RequestedAt time.Time `json:"requestedAt,omitzero"`
	// StartedAt is the timestamp when HubSpot started executing the batch.
	StartedAt time.Time `json:"startedAt,omitzero"`
	// CompletedAt is the timestamp when HubSpot finished executing the batch.
	CompletedAt time.Time `json:"completedAt,omitzero"`
	// Links holds optional related URLs returned by HubSpot.
	Links map[string]string `json:"links,omitzero"`
}

// PartialBatchError is returned alongside a populated [BatchResult] when a
// HubSpot batch endpoint responds with HTTP 207 Multi-Status. Callers can test
// for it with [errors.Is](err, [ErrPartialSuccess]) and inspect both the
// returned results and [PartialBatchError.Errors].
type PartialBatchError struct {
	// StatusCode is the HTTP status code (207).
	StatusCode int
	// Status is the batch status field returned by HubSpot.
	Status string
	// NumErrors is the error count reported by HubSpot.
	NumErrors int
	// Errors holds the individual batch errors returned by HubSpot.
	Errors []BatchError
	// RequestID is the server request or correlation ID, if present.
	RequestID string
}

// Error implements the error interface.
func (e *PartialBatchError) Error() string {
	n := e.NumErrors
	if n == 0 {
		n = len(e.Errors)
	}
	msg := fmt.Sprintf("hubspot: http %d batch partial success (%d errors)", e.StatusCode, n)
	if len(e.Errors) > 0 {
		if first := sanitizeErrorText(e.Errors[0].Message); first != "" {
			msg += ": " + truncateUTF8(first, 200)
		}
	}
	if reqID := sanitizeErrorText(e.RequestID); reqID != "" {
		msg += " (request_id=" + truncateUTF8(reqID, maxErrorRequestIDBytes) + ")"
	}
	return msg
}

// Is reports whether target is [ErrPartialSuccess].
func (e *PartialBatchError) Is(target error) bool {
	return target == ErrPartialSuccess
}

// HasCode reports whether code matches [APIError.Code], [APIError.Category],
// or the [ErrorItem.Code] of any entry in [APIError.Errors]. It returns false
// when e is nil or code is empty.
func (e *APIError) HasCode(code string) bool {
	if e == nil || code == "" {
		return false
	}
	if e.Code == code || e.Category == code {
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
	prefix := fmt.Sprintf("hubspot: http %d", e.StatusCode)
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

// sanitizeURLError strips userinfo, query parameters, fragments, and any
// qualifying secrets or customer values from a [*url.Error] so credentials and
// customer identifiers in URLs or paths never leak in error messages, while
// preserving the underlying error chain for [errors.Is] and [errors.As].
func sanitizeURLError(err error, secrets ...string) error {
	var urlErr *url.Error
	if !errors.As(err, &urlErr) {
		return err
	}
	cleanURL := stripURLSensitive(urlErr.URL)
	if replacer := buildSecretReplacer(secrets); replacer != nil {
		cleanURL = replacer.Replace(cleanURL)
	}
	sanitized := &url.Error{
		Op:  urlErr.Op,
		URL: cleanURL,
		Err: urlErr.Err,
	}
	return fmt.Errorf("hubspot: request failed: %w", sanitized)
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

// jsonEscapeInner returns the JSON-encoded representation of s without the
// surrounding quotes, matching how Go's encoding/json escapes quotes,
// newlines, backslashes, and HTML characters inside JSON string literals.
func jsonEscapeInner(s string) string {
	b, _ := json.Marshal(s)
	return string(b[1 : len(b)-1])
}

// buildSecretReplacer returns a [strings.Replacer] that substitutes every
// non-empty secret of at least [minRedactedSecretLen] bytes (raw, URL query-
// and path-escaped, JSON-escaped, double-JSON-escaped, and standard
// base64-encoded) with [redactedValue]. It returns nil when no secret
// qualifies.
func buildSecretReplacer(secrets []string) *strings.Replacer {
	seen := make(map[string]struct{}, len(secrets)*6)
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
		j1 := jsonEscapeInner(raw)
		add(j1)
		add(jsonEscapeInner(j1))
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

// scrubCustomerText redacts customer data values from s. Values with at least
// [minRedactedSecretLen] bytes are replaced via longReplacer (raw, URL-escaped,
// JSON-escaped, and double-JSON-escaped). Shorter values are replaced only when
// they appear as exact JSON string values or standalone word-bounded tokens so
// property names, error categories, and HTTP codes remain readable.
func scrubCustomerText(s string, longReplacer *strings.Replacer, shortValues []string) string {
	if s == "" {
		return s
	}
	if longReplacer != nil {
		s = longReplacer.Replace(s)
	}
	for _, raw := range shortValues {
		j1 := jsonEscapeInner(raw)
		j2 := jsonEscapeInner(j1)
		// Replace JSON-encoded string values (single- and double-escaped).
		for _, v := range uniqueNonEmpty(raw, j1, j2) {
			s = replaceJSONStringValue(s, v)
			s = replaceWholeWord(s, v)
		}
	}
	return s
}

// uniqueNonEmpty returns the distinct non-empty strings from vals in order.
func uniqueNonEmpty(vals ...string) []string {
	var out []string
	for _, v := range vals {
		if v == "" || containsString(out, v) {
			continue
		}
		out = append(out, v)
	}
	return out
}

// replaceJSONStringValue replaces JSON string value occurrences of v (both
// `:"v"` and `:\"v\"` when nested inside a JSON-encoded string) with
// [redactedValue], leaving JSON property keys untouched.
func replaceJSONStringValue(s, v string) string {
	// Direct JSON value after ':' (with optional space).
	s = strings.ReplaceAll(s, `:"`+v+`"`, `:"`+redactedValue+`"`)
	s = strings.ReplaceAll(s, `: "`+v+`"`, `: "`+redactedValue+`"`)
	// Nested JSON-in-JSON value after ':' with escaped quotes.
	s = strings.ReplaceAll(s, `:\"`+v+`\"`, `:\"`+redactedValue+`\"`)
	s = strings.ReplaceAll(s, `: \"`+v+`\"`, `: \"`+redactedValue+`\"`)
	return s
}

// replaceWholeWord replaces standalone occurrences of v in s where neither
// adjacent byte is an ASCII alphanumeric character or underscore.
func replaceWholeWord(s, v string) string {
	var b strings.Builder
	b.Grow(len(s))
	i := 0
	for {
		idx := strings.Index(s[i:], v)
		if idx < 0 {
			b.WriteString(s[i:])
			return b.String()
		}
		pos := i + idx
		end := pos + len(v)
		prevOK := pos == 0 || !isWordByte(s[pos-1])
		nextOK := end == len(s) || !isWordByte(s[end])
		if prevOK && nextOK {
			b.WriteString(s[i:pos])
			b.WriteString(redactedValue)
		} else {
			b.WriteString(s[i:end])
		}
		i = end
	}
}

// isWordByte reports whether c is an ASCII letter, digit, or underscore.
func isWordByte(c byte) bool {
	return (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9') || c == '_'
}

// splitCustomerValues partitions customer values into long (>= 6 bytes,
// suitable for direct replacer scrubbing) and short (1..5 bytes, scrubbed only
// at JSON-value and word boundaries).
func splitCustomerValues(values []string) (*strings.Replacer, []string) {
	var longVals []string
	var shortVals []string
	seenShort := make(map[string]struct{})
	for _, v := range values {
		if v == "" {
			continue
		}
		if len(v) >= minRedactedSecretLen {
			longVals = append(longVals, v)
			continue
		}
		if _, dup := seenShort[v]; !dup {
			seenShort[v] = struct{}{}
			shortVals = append(shortVals, v)
		}
	}
	sort.Slice(shortVals, func(i, j int) bool {
		if len(shortVals[i]) != len(shortVals[j]) {
			return len(shortVals[i]) > len(shortVals[j])
		}
		return shortVals[i] < shortVals[j]
	})
	return buildSecretReplacer(longVals), shortVals
}

// redactAPIError scrubs every qualifying credential in secrets from all fields
// of apiErr, and scrubs customerValues from message, body, error descriptions,
// and error contexts while preserving error codes, categories, and property
// names.
func redactAPIError(apiErr *APIError, secrets []string, customerValues ...string) {
	if replacer := buildSecretReplacer(secrets); replacer != nil {
		apiErr.Code = replacer.Replace(apiErr.Code)
		apiErr.Category = replacer.Replace(apiErr.Category)
		apiErr.SubCategory = replacer.Replace(apiErr.SubCategory)
		apiErr.CorrelationID = replacer.Replace(apiErr.CorrelationID)
		apiErr.Message = replacer.Replace(apiErr.Message)
		apiErr.RequestID = replacer.Replace(apiErr.RequestID)
		for i := range apiErr.Errors {
			apiErr.Errors[i].Code = replacer.Replace(apiErr.Errors[i].Code)
			apiErr.Errors[i].Description = replacer.Replace(apiErr.Errors[i].Description)
			apiErr.Errors[i].Field = replacer.Replace(apiErr.Errors[i].Field)
			apiErr.Errors[i].SubCategory = replacer.Replace(apiErr.Errors[i].SubCategory)
			for k, vals := range apiErr.Errors[i].Context {
				for j, v := range vals {
					vals[j] = replacer.Replace(v)
				}
				apiErr.Errors[i].Context[k] = vals
			}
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

	longCust, shortCust := splitCustomerValues(customerValues)
	if longCust == nil && len(shortCust) == 0 {
		return
	}
	apiErr.Message = scrubCustomerText(apiErr.Message, longCust, shortCust)
	for i := range apiErr.Errors {
		apiErr.Errors[i].Description = scrubCustomerText(apiErr.Errors[i].Description, longCust, shortCust)
		for k, vals := range apiErr.Errors[i].Context {
			for j, v := range vals {
				vals[j] = scrubCustomerText(v, longCust, shortCust)
			}
			apiErr.Errors[i].Context[k] = vals
		}
	}
	if len(apiErr.Body) > 0 {
		apiErr.Body = []byte(scrubCustomerText(string(apiErr.Body), longCust, shortCust))
	}
}

// redactBatchErrors scrubs qualifying secrets and customer data from batch
// error entries returned in HTTP 207 responses.
func redactBatchErrors(errs []BatchError, secrets, customerValues []string) {
	secReplacer := buildSecretReplacer(secrets)
	longCust, shortCust := splitCustomerValues(customerValues)
	if secReplacer == nil && longCust == nil && len(shortCust) == 0 {
		return
	}
	scrub := func(s string) string {
		if secReplacer != nil {
			s = secReplacer.Replace(s)
		}
		return scrubCustomerText(s, longCust, shortCust)
	}
	for i := range errs {
		be := &errs[i]
		be.Message = scrub(be.Message)
		if secReplacer != nil {
			be.Category = secReplacer.Replace(be.Category)
		}
		for k, vals := range be.Context {
			for j, v := range vals {
				vals[j] = scrub(v)
			}
			be.Context[k] = vals
		}
		for j := range be.Errors {
			be.Errors[j].Description = scrub(be.Errors[j].Description)
			if secReplacer != nil {
				be.Errors[j].Field = secReplacer.Replace(be.Errors[j].Field)
			}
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

// extractBodyRedactionValues walks a request body value and returns two
// slices: secrets (any [Secret] fields) and customerValues (every value inside
// [Properties], search Query/Value/HighValue/Values, IDProperty-keyed
// identifiers, and file names/paths) so echoed errors never expose customer
// data regardless of custom HubSpot property names.
func extractBodyRedactionValues(body any) (secrets []string, customerValues []string) {
	if body == nil {
		return nil, nil
	}
	appendProps := func(p Properties) {
		for _, v := range p {
			if v != nil && *v != "" {
				customerValues = append(customerValues, *v)
			}
		}
	}
	switch v := body.(type) {
	case CreateObjectParams:
		appendProps(v.Properties)
	case UpdateObjectParams:
		appendProps(v.Properties)
	case BatchCreateObjectsParams:
		for _, in := range v.Inputs {
			appendProps(in.Properties)
		}
	case BatchReadObjectsParams:
		if v.IDProperty != "" {
			for _, in := range v.Inputs {
				if in.ID != "" {
					customerValues = append(customerValues, in.ID)
				}
			}
		}
	case BatchUpdateObjectsParams:
		for _, in := range v.Inputs {
			appendProps(in.Properties)
			if in.IDProperty != "" && in.ID != "" {
				customerValues = append(customerValues, in.ID)
			}
		}
	case BatchUpsertObjectsParams:
		for _, in := range v.Inputs {
			appendProps(in.Properties)
			if in.IDProperty != "" && in.ID != "" {
				customerValues = append(customerValues, in.ID)
			}
		}
	case SearchObjectsParams:
		if v.Query != "" {
			customerValues = append(customerValues, v.Query)
		}
		for _, fg := range v.FilterGroups {
			for _, f := range fg.Filters {
				if f.Value != "" {
					customerValues = append(customerValues, f.Value)
				}
				if f.HighValue != "" {
					customerValues = append(customerValues, f.HighValue)
				}
				for _, fv := range f.Values {
					if fv != "" {
						customerValues = append(customerValues, fv)
					}
				}
			}
		}
	case GDPRDeleteParams:
		if v.IDProperty != "" && v.ObjectID != "" {
			customerValues = append(customerValues, v.ObjectID)
		}
	case UpdateFileParams:
		if v.Name != nil && *v.Name != "" {
			customerValues = append(customerValues, *v.Name)
		}
		if v.ParentFolderPath != nil && *v.ParentFolderPath != "" {
			customerValues = append(customerValues, *v.ParentFolderPath)
		}
	default:
		collectSecretFields(reflect.ValueOf(body), &secrets, 0)
	}
	return secrets, customerValues
}

// collectSecretFields recursively extracts any [Secret] field values from v up
// to a bounded depth.
func collectSecretFields(v reflect.Value, out *[]string, depth int) {
	if !v.IsValid() || depth > 6 {
		return
	}
	if v.Kind() == reflect.Interface || v.Kind() == reflect.Pointer {
		if v.IsNil() {
			return
		}
		collectSecretFields(v.Elem(), out, depth+1)
		return
	}
	if v.Type() == reflect.TypeFor[Secret]() {
		if raw := v.Interface().(Secret).Reveal(); raw != "" {
			*out = append(*out, raw)
		}
		return
	}
	switch v.Kind() {
	case reflect.Slice, reflect.Array:
		for i := range v.Len() {
			collectSecretFields(v.Index(i), out, depth+1)
		}
	case reflect.Struct:
		t := v.Type()
		for i := range t.NumField() {
			if t.Field(i).IsExported() {
				collectSecretFields(v.Field(i), out, depth+1)
			}
		}
	}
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
