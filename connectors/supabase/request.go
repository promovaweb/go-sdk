package supabase

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"sort"
	"strings"
	"time"
)

// maxRedirects is the maximum number of same-origin redirects followed for a
// single request.
const maxRedirects = 5

// maxDrainBytes bounds how many unread bytes are drained from a response body
// before closing so HTTP keep-alive connections can be reused safely.
const maxDrainBytes int64 = 64 << 10

// errRedirectBlocked marks redirect policy rejections so retry logic does not
// retry them.
var errRedirectBlocked = errors.New("supabase: redirect blocked")

// Response holds metadata returned by an HTTP call to the Supabase API.
type Response struct {
	// StatusCode is the HTTP status code returned by the server.
	StatusCode int
	// Header is a copy of the HTTP response headers.
	Header http.Header
	// RequestID is the request identifier returned by the server, if present.
	RequestID string
	// RateLimit holds quota metadata parsed from RateLimit-* response headers.
	RateLimit RateLimit
}

// noRedirectKey is the context key disabling redirects for side-effecting
// requests (for example, a GET endpoint that triggers an action on the server).
type noRedirectKey struct{}

// withNoRedirect returns a child context that instructs checkSameOriginRedirect
// to refuse all redirects.
func withNoRedirect(ctx context.Context) context.Context {
	return context.WithValue(ctx, noRedirectKey{}, true)
}

// noRedirect reports whether redirects are disabled on ctx.
func noRedirect(ctx context.Context) bool {
	v, _ := ctx.Value(noRedirectKey{}).(bool)
	return v
}

// isWriteOperation reports whether ro mutates server state (POST, PUT, PATCH,
// DELETE, or a side-effecting GET).
func isWriteOperation(ro requestOptions) bool {
	if ro.sideEffecting {
		return true
	}
	switch ro.method {
	case http.MethodPost, http.MethodPut, http.MethodPatch, http.MethodDelete:
		return true
	default:
		return false
	}
}

// requestOptions holds per-call parameters for [transport.do].
type requestOptions struct {
	// method is the HTTP method (e.g. GET, POST).
	method string
	// pathSegments are the path segments appended to the base URL path.
	pathSegments []string
	// query holds optional query parameters.
	query url.Values
	// headers holds optional per-request headers such as Content-Profile.
	headers http.Header
	// body is an optional Go value to marshal as JSON via marshalWireJSON.
	body any
	// rawBody is an optional pre-encoded request body (for example,
	// application/x-www-form-urlencoded or ESZIP binary bytes).
	rawBody []byte
	// streamBody is an optional streaming request body used by [transport.doStream].
	streamBody io.Reader
	// contentType overrides the Content-Type header when rawBody or streamBody is set.
	contentType string
	// accept overrides the Accept header (defaults to "application/json").
	accept string
	// sideEffecting marks non-idempotent requests (such as a GET that triggers
	// an action) so the client never retries or follows redirects for them.
	sideEffecting bool
	// secrets holds sensitive credentials sent in the request so they are
	// scrubbed (>= 6 bytes) if echoed back in an error response.
	secrets []string
	// redactedValues holds SQL statements and SQL parameter values (>= 3 bytes)
	// that are scrubbed if echoed back in an error response.
	redactedValues []string
}

// do executes an HTTP request with retry, per-attempt timeout, authentication,
// response size limiting, JSON decoding into out, and debug logging.
func (c *transport) do(ctx context.Context, ro requestOptions, out any) (*Response, error) {
	return c.doRaw(ctx, ro, func(status int, body []byte) error {
		if out == nil {
			return nil
		}
		if status == http.StatusNoContent || len(bytes.TrimSpace(body)) == 0 {
			if isWriteOperation(ro) {
				return fmt.Errorf("%w: unexpected empty response body", ErrWriteResponseUnreadable)
			}
			return errors.New("supabase: unexpected empty response body")
		}
		if err := decodeJSON(bytes.NewReader(body), out); err != nil {
			if isWriteOperation(ro) {
				return fmt.Errorf("%w: decode response body: %w", ErrWriteResponseUnreadable, err)
			}
			return fmt.Errorf("supabase: decode response body: %w", err)
		}
		return nil
	})
}

// doText executes an HTTP request and returns the response body as a string.
func (c *transport) doText(ctx context.Context, ro requestOptions) (string, *Response, error) {
	if ro.accept == "" {
		ro.accept = "text/plain"
	}
	var text string
	resp, err := c.doRaw(ctx, ro, func(_ int, body []byte) error {
		text = string(body)
		return nil
	})
	return text, resp, err
}

// doBytes executes an HTTP request and returns the raw response body bytes.
func (c *transport) doBytes(ctx context.Context, ro requestOptions) ([]byte, *Response, error) {
	if ro.accept == "" {
		ro.accept = "*/*"
	}
	var raw []byte
	resp, err := c.doRaw(ctx, ro, func(_ int, body []byte) error {
		raw = body
		return nil
	})
	return raw, resp, err
}

// doRaw executes an HTTP request with retry, timeout, auth, 401 refresh, and
// response size limiting, invoking decode on a 2xx response body.
func (c *transport) doRaw(
	ctx context.Context,
	ro requestOptions,
	decode func(status int, body []byte) error,
) (*Response, error) {
	if ctx == nil {
		return nil, errors.New("supabase: context must not be nil")
	}

	reqURL, err := buildRequestURL(c.baseURL, ro.pathSegments, ro.query)
	if err != nil {
		return nil, err
	}

	var bodyBytes []byte
	contentType := ro.contentType
	if ro.rawBody != nil {
		bodyBytes = ro.rawBody
	} else if ro.body != nil {
		var bodySecrets []string
		bodyBytes, bodySecrets, err = marshalWireJSON(ro.body)
		if err != nil {
			return nil, fmt.Errorf("supabase: encode request body: %w", err)
		}
		ro.secrets = append(ro.secrets, bodySecrets...)
		if contentType == "" {
			contentType = "application/json"
		}
	}

	maxAttempts := c.retry.MaxAttempts
	canRetry := maxAttempts > 1 && !ro.sideEffecting && isIdempotentRequest(ro.method, ro.headers)
	refreshed401 := false

	for attempt := 1; ; attempt++ {
		if err := ctx.Err(); err != nil {
			return nil, fmt.Errorf("supabase: request canceled: %w", err)
		}

		resp, apiErr, sentToken, callErr := c.doAttempt(ctx, ro, reqURL, bodyBytes, contentType, attempt, decode)
		if callErr == nil && apiErr == nil {
			return resp, nil
		}

		// On HTTP 401 with a caching token authenticator (such as OAuth 2.0),
		// discard the rejected token if it is still cached. Idempotent requests
		// retry once with a freshly fetched token; writes never retry automatically.
		if apiErr != nil && apiErr.StatusCode == http.StatusUnauthorized {
			if inv, ok := c.auth.(tokenInvalidator); ok {
				inv.invalidateToken(sentToken)
				if !refreshed401 && !isWriteOperation(ro) {
					refreshed401 = true
					continue
				}
			}
		}

		// Local authentication errors or non-retryable conditions stop immediately.
		if !canRetry || attempt >= maxAttempts {
			if apiErr != nil {
				return resp, apiErr
			}
			return resp, callErr
		}

		var wait time.Duration
		if apiErr != nil {
			if !isRetryableStatus(apiErr.StatusCode) {
				return resp, apiErr
			}
			switch {
			case apiErr.RetryAfter > 0:
				if c.retry.MaxDelay > 0 && apiErr.RetryAfter > c.retry.MaxDelay {
					return resp, apiErr
				}
				wait = apiErr.RetryAfter
			case apiErr.StatusCode == http.StatusTooManyRequests && apiErr.RateLimit.Reset > 0:
				if c.retry.MaxDelay > 0 && apiErr.RateLimit.Reset > c.retry.MaxDelay {
					return resp, apiErr
				}
				wait = apiErr.RateLimit.Reset
			default:
				wait = c.retry.backoffDelay(attempt)
			}
		} else {
			if !isRetryableError(ctx, callErr) {
				return resp, callErr
			}
			wait = c.retry.backoffDelay(attempt)
		}

		// If waiting would exceed the caller context deadline, return the error
		// immediately instead of sleeping until timeout.
		if deadline, ok := ctx.Deadline(); ok && c.now().Add(wait).After(deadline) {
			if apiErr != nil {
				return resp, apiErr
			}
			return resp, callErr
		}

		if err := waitRetry(ctx, wait); err != nil {
			return resp, fmt.Errorf("supabase: retry canceled: %w", err)
		}
	}
}

// doAttempt performs a single HTTP attempt with its own per-attempt timeout
// context covering both round-trip and response body read.
func (c *transport) doAttempt(
	callerCtx context.Context,
	ro requestOptions,
	reqURL *url.URL,
	bodyBytes []byte,
	contentType string,
	attempt int,
	decode func(status int, body []byte) error,
) (*Response, *APIError, string, error) {
	attemptCtx, cancel := context.WithTimeout(callerCtx, c.timeout)
	defer cancel()
	if isWriteOperation(ro) {
		attemptCtx = withNoRedirect(attemptCtx)
	}

	// Clone URL so Authenticator (e.g. APIKeyQuery) does not mutate shared state
	// across attempts.
	u := *reqURL
	var bodyReader io.Reader
	if bodyBytes != nil {
		bodyReader = bytes.NewReader(bodyBytes)
	}

	req, err := http.NewRequestWithContext(attemptCtx, ro.method, u.String(), bodyReader)
	if err != nil {
		return nil, nil, "", fmt.Errorf("supabase: build request: %w", err)
	}
	// Preserve escaped RawPath for segments containing encoded slashes.
	req.URL.RawPath = u.RawPath

	for k, vals := range c.headers {
		for _, v := range vals {
			req.Header.Add(k, v)
		}
	}
	if ro.accept != "" {
		req.Header.Set("Accept", ro.accept)
	} else {
		req.Header.Set("Accept", "application/json")
	}
	req.Header.Set("User-Agent", c.userAgent)
	if bodyBytes != nil {
		if contentType != "" {
			req.Header.Set("Content-Type", contentType)
		}
		req.GetBody = func() (io.ReadCloser, error) {
			return io.NopCloser(bytes.NewReader(bodyBytes)), nil
		}
	}
	for k, vals := range ro.headers {
		for _, v := range vals {
			req.Header.Set(k, v)
		}
	}

	var authSecrets []string
	var sentToken string
	if c.auth != nil {
		beforeHeader := req.Header.Clone()
		beforeQuery := req.URL.Query()
		if authErr := c.auth.Authenticate(attemptCtx, req); authErr != nil {
			return nil, nil, "", &authError{err: authErr}
		}
		authSecrets = extractAuthSecrets(req, beforeHeader, beforeQuery)
		if auth := req.Header.Get("Authorization"); len(auth) > len("Bearer ") && strings.EqualFold(auth[:len("Bearer ")], "Bearer ") {
			sentToken = strings.TrimSpace(auth[len("Bearer "):])
		}
	}

	started := c.now()
	httpResp, err := c.httpClient.Do(req) //nolint:bodyclose // closed via drainAndClose
	if err != nil {
		c.logAttempt(attemptCtx, ro.method, u.Path, 0, c.now().Sub(started), attempt, "")
		return nil, nil, sentToken, sanitizeURLError(err)
	}
	defer drainAndClose(httpResp.Body)

	failed := httpResp.StatusCode < 200 || httpResp.StatusCode >= 300
	var body []byte
	var readErr error
	if failed {
		// The status matters more than the body: keep what was read and ignore
		// size and read errors.
		body, _ = io.ReadAll(io.LimitReader(httpResp.Body, maxErrorBodyBytes))
	} else {
		body, readErr = readLimitedBody(httpResp.Body, c.maxResponseBytes)
	}
	duration := c.now().Sub(started)
	reqID := extractRequestID(httpResp.Header)
	c.logAttempt(attemptCtx, ro.method, u.Path, httpResp.StatusCode, duration, attempt, reqID)

	rateLimit := parseRateLimit(httpResp.Header)
	respMeta := &Response{
		StatusCode: httpResp.StatusCode,
		Header:     httpResp.Header.Clone(),
		RequestID:  reqID,
		RateLimit:  rateLimit,
	}

	if readErr != nil {
		if !failed && isWriteOperation(ro) {
			return respMeta, nil, sentToken, fmt.Errorf("%w: %w", ErrWriteResponseUnreadable, readErr)
		}
		return respMeta, nil, sentToken, readErr
	}

	if failed {
		callSecrets := append(authSecrets, ro.secrets...)
		apiErr := parseAPIError(httpResp.StatusCode, httpResp.Header, body, reqID, c.now(), callSecrets...)
		if len(ro.redactedValues) > 0 {
			redactAPIErrorWithMinLen(apiErr, ro.redactedValues, minRedactedValueLen)
		}
		apiErr.RateLimit = rateLimit
		return respMeta, apiErr, sentToken, nil
	}

	if decode != nil {
		if err := decode(httpResp.StatusCode, body); err != nil {
			return respMeta, nil, sentToken, err
		}
	}

	return respMeta, nil, sentToken, nil
}

// authError wraps a local [Authenticator] failure so retry logic never retries
// local credential errors.
type authError struct {
	// err is the underlying error returned by [Authenticator.Authenticate].
	err error
}

// Error implements the error interface.
func (e *authError) Error() string {
	return "supabase: authenticate request: " + strings.TrimPrefix(e.err.Error(), "supabase: ")
}

// Unwrap exposes the underlying authentication error for [errors.Is] and
// [errors.As].
func (e *authError) Unwrap() error {
	return e.err
}

// logAttempt emits a Debug-level log entry when a logger is configured. It
// never logs headers, request or response bodies, or query parameters.
func (c *transport) logAttempt(
	ctx context.Context,
	method string,
	path string,
	status int,
	duration time.Duration,
	attempt int,
	requestID string,
) {
	if c.logger == nil {
		return
	}
	c.logger.LogAttrs(ctx, slog.LevelDebug, "supabase http request",
		slog.String("method", method),
		slog.String("path", path),
		slog.Int("status", status),
		slog.Duration("duration", duration),
		slog.Int("attempt", attempt),
		slog.String("request_id", requestID),
	)
}

// cloneHTTPClient returns a private copy of src (or a new client using a clone
// of [http.DefaultTransport]) with Timeout cleared and safe redirect handling
// installed. It never mutates src or [http.DefaultClient].
func cloneHTTPClient(src *http.Client) *http.Client {
	var hc http.Client
	if src != nil {
		hc = *src
	} else {
		hc.Transport = defaultTransport()
	}
	// Per-attempt timeouts are enforced via context so body reads are covered.
	hc.Timeout = 0
	hc.CheckRedirect = checkSameOriginRedirect
	return &hc
}

// defaultTransport clones [http.DefaultTransport] when possible so the client
// never shares mutable transport state with other packages.
func defaultTransport() http.RoundTripper {
	if dt, ok := http.DefaultTransport.(*http.Transport); ok && dt != nil {
		return dt.Clone()
	}
	return &http.Transport{}
}

// checkSameOriginRedirect enforces the redirect policy: at most 5 redirects,
// strictly same origin (scheme, host, and effective port), and no silent
// downgrade of methods with a request body to GET.
func checkSameOriginRedirect(req *http.Request, via []*http.Request) error {
	if noRedirect(req.Context()) {
		return fmt.Errorf("%w: redirects disabled for side-effecting request", errRedirectBlocked)
	}
	if len(via) > maxRedirects {
		return fmt.Errorf("%w: stopped after %d redirects", errRedirectBlocked, maxRedirects)
	}
	if len(via) == 0 {
		return nil
	}
	if !sameOrigin(via[0].URL, req.URL) {
		return fmt.Errorf("%w: cross-origin redirect not allowed", errRedirectBlocked)
	}
	return nil
}

// sameOrigin reports whether a and b have the same scheme, host, and effective
// port.
func sameOrigin(a, b *url.URL) bool {
	if a == nil || b == nil {
		return false
	}
	schemeA := strings.ToLower(a.Scheme)
	schemeB := strings.ToLower(b.Scheme)
	if schemeA != schemeB {
		return false
	}
	if !strings.EqualFold(a.Hostname(), b.Hostname()) {
		return false
	}
	return effectivePort(schemeA, a.Port()) == effectivePort(schemeB, b.Port())
}

// effectivePort returns port if non-empty, or the default port for scheme.
func effectivePort(scheme, port string) string {
	if port != "" {
		return port
	}
	switch scheme {
	case "https":
		return "443"
	case "http":
		return "80"
	default:
		return ""
	}
}

// buildRequestURL joins base with escaped pathSegments, preserving any path
// prefix on base, and attaches query parameters.
func buildRequestURL(base *url.URL, pathSegments []string, query url.Values) (*url.URL, error) {
	u := *base
	basePath := strings.TrimRight(base.Path, "/")
	baseRawPath := strings.TrimRight(base.EscapedPath(), "/")

	decodedParts := make([]string, 0, len(pathSegments)+1)
	escapedParts := make([]string, 0, len(pathSegments)+1)
	if basePath != "" {
		decodedParts = append(decodedParts, basePath)
		escapedParts = append(escapedParts, baseRawPath)
	}

	for _, seg := range pathSegments {
		if err := validatePathSegment(seg); err != nil {
			return nil, err
		}
		decodedParts = append(decodedParts, seg)
		escapedParts = append(escapedParts, url.PathEscape(seg))
	}

	if len(decodedParts) == 0 {
		u.Path = "/"
		u.RawPath = ""
	} else {
		path := strings.Join(decodedParts, "/")
		rawPath := strings.Join(escapedParts, "/")
		if !strings.HasPrefix(path, "/") {
			path = "/" + path
		}
		if !strings.HasPrefix(rawPath, "/") {
			rawPath = "/" + rawPath
		}
		u.Path = path
		if rawPath != u.EscapedPath() {
			u.RawPath = rawPath
		} else {
			u.RawPath = ""
		}
	}

	if len(query) > 0 {
		u.RawQuery = query.Encode()
	} else {
		u.RawQuery = ""
	}
	return &u, nil
}

// validatePathSegment rejects empty, ".", and ".." path segments before any
// HTTP request is sent.
func validatePathSegment(seg string) error {
	if seg == "" || seg == "." || seg == ".." {
		return fmt.Errorf("supabase: invalid path segment %q", seg)
	}
	return nil
}

// readLimitedBody reads up to limit bytes from r. If r contains more than limit
// bytes, it returns [ErrResponseTooLarge].
func readLimitedBody(r io.Reader, limit int64) ([]byte, error) {
	data, err := io.ReadAll(io.LimitReader(r, limit+1))
	if err != nil {
		return nil, fmt.Errorf("supabase: read response body: %w", err)
	}
	if int64(len(data)) > limit {
		return nil, ErrResponseTooLarge
	}
	return data, nil
}

// drainAndClose drains up to maxDrainBytes from rc and closes it so underlying
// TCP connections can be reused without risking unbounded reads.
func drainAndClose(rc io.ReadCloser) {
	_, _ = io.CopyN(io.Discard, rc, maxDrainBytes)
	_ = rc.Close()
}

// decodeJSON decodes a single JSON value into dst, accepting unknown
// fields while rejecting any trailing non-whitespace tokens.
func decodeJSON(r io.Reader, dst any) error {
	dec := json.NewDecoder(r)
	if err := dec.Decode(dst); err != nil {
		return err
	}
	var trailing any
	if err := dec.Decode(&trailing); err != io.EOF {
		if err == nil {
			return errors.New("unexpected trailing data after JSON value")
		}
		return fmt.Errorf("trailing data after JSON value: %w", err)
	}
	return nil
}

// apiErrorPayload models common JSON error response shapes returned by the API.
// Every field is kept as raw JSON so a single field with an unexpected type
// never prevents parsing the remaining fields.
type apiErrorPayload struct {
	// Code is a top-level machine-readable error code (string or number).
	Code json.RawMessage `json:"code"`
	// Message is a top-level human-readable error message.
	Message json.RawMessage `json:"message"`
	// Details holds PostgREST error details.
	Details json.RawMessage `json:"details"`
	// Hint holds PostgREST error hint.
	Hint json.RawMessage `json:"hint"`
	// ErrorDescription is the OAuth 2.0 error_description field.
	ErrorDescription json.RawMessage `json:"error_description"`
	// Error holds a nested error object or a plain error code string.
	Error json.RawMessage `json:"error"`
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

// parseAPIError constructs an [*APIError] from a non-2xx HTTP response and
// redacts any echoed credentials passed in secrets.
func parseAPIError(
	statusCode int,
	header http.Header,
	body []byte,
	requestID string,
	now time.Time,
	secrets ...string,
) *APIError {
	apiErr := &APIError{
		StatusCode: statusCode,
		RequestID:  requestID,
		RateLimit:  parseRateLimit(header),
		Header:     cloneSafeHeaders(header),
		Body:       truncateErrorBody(body),
	}
	if d, ok := parseRetryAfter(header.Get("Retry-After"), now); ok {
		apiErr.RetryAfter = d
	}

	var payload apiErrorPayload
	if len(body) > 0 && json.Unmarshal(body, &payload) == nil {
		apiErr.Code = parseJSONCode(payload.Code)
		apiErr.Message = parseJSONString(payload.Message)
		apiErr.Details = parseJSONString(payload.Details)
		apiErr.Hint = parseJSONString(payload.Hint)
		if apiErr.Message == "" {
			apiErr.Message = parseJSONString(payload.ErrorDescription)
		}
		parseNestedErrorField(payload.Error, apiErr)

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
	redactAPIError(apiErr, secrets)
	return apiErr
}

// parseNestedErrorField extracts Code and Message from a top-level "error"
// JSON value, accepting either a plain string (used as Code when absent) or a
// nested object.
func parseNestedErrorField(raw json.RawMessage, apiErr *APIError) {
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null")) {
		return
	}
	if s := parseJSONString(trimmed); s != "" {
		if apiErr.Code == "" {
			apiErr.Code = s
		}
		return
	}
	if trimmed[0] != '{' {
		return
	}
	var detail apiErrorDetail
	_ = json.Unmarshal(trimmed, &detail)
	if apiErr.Code == "" {
		apiErr.Code = parseJSONCode(detail.Code)
	}
	if apiErr.Message == "" {
		apiErr.Message = parseJSONString(detail.Message)
	}
	if apiErr.Message == "" {
		apiErr.Message = parseJSONString(detail.Description)
	}
}

// parseErrorItems parses a JSON "errors" value tolerantly, accepting an array
// of objects, an array of strings, or an object mapping field names to strings
// or string arrays. Invalid items or fields are skipped without affecting
// remaining entries, and the result is capped at maxErrorItems.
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
		if trimmed[0] != '{' {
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
		if val[0] != '[' {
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
