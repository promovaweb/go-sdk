package asaas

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
	ErrBadRequest = errors.New("asaas: bad request")
	// ErrUnauthorized matches HTTP 401 Unauthorized responses.
	ErrUnauthorized = errors.New("asaas: unauthorized")
	// ErrForbidden matches HTTP 403 Forbidden responses.
	ErrForbidden = errors.New("asaas: forbidden")
	// ErrNotFound matches HTTP 404 Not Found responses.
	ErrNotFound = errors.New("asaas: not found")
	// ErrConflict matches HTTP 409 Conflict responses.
	ErrConflict = errors.New("asaas: conflict")
	// ErrRateLimited matches HTTP 429 Too Many Requests responses.
	ErrRateLimited = errors.New("asaas: rate limited")
	// ErrServer matches HTTP 5xx server error responses.
	ErrServer = errors.New("asaas: server error")
	// ErrResponseTooLarge is returned when a response body exceeds the configured
	// maximum byte limit.
	ErrResponseTooLarge = errors.New("asaas: response body too large")
	// ErrEnvironmentMismatch is returned by [NewClient] when an API key carries
	// a documented environment prefix that contradicts the chosen [Environment].
	ErrEnvironmentMismatch = errors.New("asaas: api key prefix does not match environment")
	// ErrSandboxOnly is returned locally when a [SandboxService] method is
	// called on a [Client] configured for [Production].
	ErrSandboxOnly = errors.New("asaas: sandbox action is not allowed in production environment")
)

// ResponseDecodeError reports that the API returned a successful (2xx)
// response whose body could not be decoded into the expected Go type, for
// example because the API added a field with an unexpected type. The operation
// was accepted by the API: callers must not repeat a write (charge, refund, or
// transfer) blindly after this error. Query the resource first to learn its
// real state. Match it with [errors.As]. The raw body is kept, bounded, in
// [ResponseDecodeError.Body] for inspection and never appears in
// [ResponseDecodeError.Error], in logs, or in formatted output, so card
// numbers, card tokens, and holder data returned by the API never leak.
type ResponseDecodeError struct {
	// StatusCode is the HTTP status code of the successful response.
	StatusCode int
	// RequestID is the server-assigned request identifier, if present.
	RequestID string
	// Body holds up to 64 KiB of the raw response body for inspection.
	Body []byte
	// Err is the underlying JSON decoding error.
	Err error
}

// Error implements the error interface. It reports the status and request ID
// without the raw body or any credential or card data.
func (e *ResponseDecodeError) Error() string {
	msg := fmt.Sprintf("asaas: decode successful response (http %d): the API accepted the operation; do not repeat it blindly, query the resource first", e.StatusCode)
	if reqID := sanitizeErrorText(e.RequestID); reqID != "" {
		msg += " (request_id=" + truncateUTF8(reqID, maxErrorRequestIDBytes) + ")"
	}
	if e.Err != nil {
		msg += ": " + sanitizeErrorText(e.Err.Error())
	}
	return truncateUTF8(msg, maxErrorStringBytes)
}

// Unwrap exposes the underlying decoding error for [errors.Is] and
// [errors.As].
func (e *ResponseDecodeError) Unwrap() error { return e.Err }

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

// APIError represents an HTTP error response returned by the Asaas API.
type APIError struct {
	// StatusCode is the HTTP status code returned by the server.
	StatusCode int
	// Code is the machine-readable error code parsed from the response body, if
	// any.
	Code string
	// Message is the human-readable error message parsed from the response body,
	// if any. Note: this raw field is kept intact as returned by the API and may
	// echo sensitive input; use [*APIError.Error] for safe logging.
	Message string
	// Errors holds individual error items parsed from a multi-error response
	// payload, when present. Note: item descriptions are kept intact as returned
	// by the API and may echo sensitive input; use [*APIError.Error] for safe
	// logging.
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
	prefix := fmt.Sprintf("asaas: http %d", e.StatusCode)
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

// sanitizeErrorText replaces ASCII control bytes with single spaces, trims
// surrounding whitespace, and masks 13-to-19-digit sequences that pass the
// Luhn checksum so echoed card numbers never leak in error strings.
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
	return maskLuhnPANs(maskAPIKeys(strings.TrimSpace(b.String())))
}

// apiKeyCommonPrefix is the case-insensitive prefix shared by legacy and
// environment-scoped Asaas API keys ($aact_, $aact_prod_, $aact_hmlg_).
const apiKeyCommonPrefix = "$aact_"

// maskAPIKeys replaces any Asaas API key token prefixed with $aact_
// (case-insensitive), including Base64 characters (=, +, /), with
// redactedValue so echoed keys never leak in error strings.
func maskAPIKeys(s string) string {
	lower := strings.ToLower(s)
	idx := strings.Index(lower, apiKeyCommonPrefix)
	if idx < 0 {
		return s
	}
	var b strings.Builder
	b.Grow(len(s))
	pos := 0
	for idx >= 0 {
		start := pos + idx
		b.WriteString(s[pos:start])
		b.WriteString(redactedValue)
		end := start + len(apiKeyCommonPrefix)
		for end < len(s) && isAPIKeyChar(s[end]) {
			end++
		}
		pos = end
		idx = strings.Index(lower[pos:], apiKeyCommonPrefix)
	}
	b.WriteString(s[pos:])
	return b.String()
}

// isAPIKeyChar reports whether c can appear in an Asaas API key token
// (including Base64 '=', '+', '/', and v3 ':' / '_' / '-' separators).
func isAPIKeyChar(c byte) bool {
	if c <= 0x20 || c == 0x7f {
		return false
	}
	switch c {
	case '"', '\'', ',', ')', ']', '}', ';':
		return false
	default:
		return true
	}
}

// digitGroup marks one contiguous run of ASCII digits inside a string.
type digitGroup struct {
	// start is the inclusive byte offset of the first digit.
	start int
	// end is the exclusive byte offset after the last digit.
	end int
}

// maskLuhnPANs replaces any 13-to-19-digit Luhn-valid sequence (contiguous or
// spanning groups separated by single spaces or hyphens, starting and ending
// on group boundaries) with redactedValue. Within contiguous runs longer than
// 19 digits, 13-to-19-digit windows are also evaluated so embedded PANs never
// leak.
func maskLuhnPANs(s string) string {
	var b strings.Builder
	i := 0
	n := len(s)
	changed := false

	appendLiteral := func(start, end int) {
		if changed {
			b.WriteString(s[start:end])
		}
	}
	appendRedacted := func(prefixEnd int) {
		if !changed {
			b.Grow(len(s))
			b.WriteString(s[:prefixEnd])
			changed = true
		}
		b.WriteString(redactedValue)
	}

	for i < n {
		if s[i] < '0' || s[i] > '9' {
			appendLiteral(i, i+1)
			i++
			continue
		}

		// Collect a maximal run of digit groups separated by single ' ' or '-'.
		var groups []digitGroup
		for i < n && s[i] >= '0' && s[i] <= '9' {
			gStart := i
			for i < n && s[i] >= '0' && s[i] <= '9' {
				i++
			}
			groups = append(groups, digitGroup{start: gStart, end: i})
			if i+1 < n && (s[i] == '-' || s[i] == ' ') && s[i+1] >= '0' && s[i+1] <= '9' {
				i++
				continue
			}
			break
		}

		// Process the collected digit groups.
		for gi := 0; gi < len(groups); {
			if gi > 0 {
				appendLiteral(groups[gi-1].end, groups[gi].start)
			}
			// Try longest group-boundary span [gi..gj] with 13..19 digits passing Luhn.
			matchedEnd := -1
			for gj := len(groups) - 1; gj >= gi; gj-- {
				digits := concatGroupDigits(s, groups[gi:gj+1])
				if len(digits) >= 13 && len(digits) <= 19 && isValidLuhn(digits) {
					matchedEnd = gj
					break
				}
			}
			if matchedEnd >= 0 {
				appendRedacted(groups[gi].start)
				gi = matchedEnd + 1
				continue
			}

			// Single contiguous group > 19 digits: evaluate 13..19-digit windows.
			g := groups[gi]
			if g.end-g.start > 19 {
				masked, ok := maskContiguousLongDigits(s[g.start:g.end])
				if ok {
					if !changed {
						b.Grow(len(s))
						b.WriteString(s[:g.start])
						changed = true
					}
					b.WriteString(masked)
					gi++
					continue
				}
			}
			appendLiteral(g.start, g.end)
			gi++
		}
	}

	if !changed {
		return s
	}
	return b.String()
}

// concatGroupDigits concatenates the digit bytes of groups from s.
func concatGroupDigits(s string, groups []digitGroup) string {
	if len(groups) == 1 {
		return s[groups[0].start:groups[0].end]
	}
	total := 0
	for _, g := range groups {
		total += g.end - g.start
	}
	if total > 19 {
		return ""
	}
	var buf [19]byte
	pos := 0
	for _, g := range groups {
		pos += copy(buf[pos:], s[g.start:g.end])
	}
	return string(buf[:pos])
}

// maskContiguousLongDigits scans a contiguous digit run longer than 19 digits
// for any 13-to-19-digit Luhn-valid window and masks each match.
func maskContiguousLongDigits(digits string) (string, bool) {
	var b strings.Builder
	n := len(digits)
	changed := false
	for i := 0; i < n; {
		matchedLen := 0
		maxW := min(19, n-i)
		for w := maxW; w >= 13; w-- {
			if isValidLuhn(digits[i : i+w]) {
				matchedLen = w
				break
			}
		}
		if matchedLen > 0 {
			if !changed {
				b.Grow(n)
				b.WriteString(digits[:i])
				changed = true
			}
			b.WriteString(redactedValue)
			i += matchedLen
			continue
		}
		if changed {
			b.WriteByte(digits[i])
		}
		i++
	}
	if !changed {
		return digits, false
	}
	return b.String(), true
}

// isValidLuhn reports whether digits (all ASCII '0'-'9') satisfies the Luhn
// checksum algorithm.
func isValidLuhn(digits string) bool {
	sum := 0
	alt := false
	for i := len(digits) - 1; i >= 0; i-- {
		d := int(digits[i] - '0')
		if alt {
			d *= 2
			if d > 9 {
				d -= 9
			}
		}
		sum += d
		alt = !alt
	}
	return sum%10 == 0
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
	return fmt.Errorf("asaas: request failed: %w", sanitized)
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
// fields, headers, and the retained response body of apiErr.
func redactAPIError(apiErr *APIError, secrets []string) {
	replacer := buildSecretReplacer(secrets)
	if replacer == nil {
		return
	}
	apiErr.Code = replacer.Replace(apiErr.Code)
	apiErr.Message = replacer.Replace(apiErr.Message)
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

// extractAuthSecrets inspects headers added or changed by an [Authenticator]
// and returns the raw credential strings to redact if echoed back on error.
func extractAuthSecrets(req *http.Request, before http.Header) []string {
	var out []string
	for k, vals := range req.Header {
		prev := before.Values(k)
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
