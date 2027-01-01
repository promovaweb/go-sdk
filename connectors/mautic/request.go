package mautic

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
// single read-only request.
const maxRedirects = 5

// maxDrainBytes bounds how many unread bytes are drained from a response body
// before closing so HTTP keep-alive connections can be reused safely.
const maxDrainBytes int64 = 64 << 10

// errRedirectBlocked marks redirect policy rejections so retry logic does not
// retry them.
var errRedirectBlocked = errors.New("mautic: redirect blocked")

// noRedirectKey is the context key used to disable all HTTP redirects for
// write and side-effect requests.
type noRedirectKey struct{}

// withNoRedirect returns a derived context that instructs CheckRedirect to
// reject any redirect response.
func withNoRedirect(ctx context.Context) context.Context {
	return context.WithValue(ctx, noRedirectKey{}, true)
}

// Response holds metadata returned by an HTTP call to the Mautic API.
type Response struct {
	// StatusCode is the HTTP status code returned by the server.
	StatusCode int
	// Header is a copy of the HTTP response headers.
	Header http.Header
	// RequestID is the request identifier returned by the server, if present.
	RequestID string
	// ServerVersion is the Mautic semantic version from the Mautic-Version
	// response header, if present (for example, "7.3.0").
	ServerVersion string
	// RateLimit holds quota metadata parsed from RateLimit-* response headers.
	RateLimit RateLimit
}

// requestOptions holds per-call parameters for [Client.do].
type requestOptions struct {
	// method is the HTTP method (e.g. GET, POST).
	method string
	// pathSegments are the path segments appended to the base URL path.
	pathSegments []string
	// query holds optional query parameters.
	query url.Values
	// headers holds optional per-request headers.
	headers http.Header
	// body is an optional Go value to marshal as JSON.
	body any
	// sideEffect marks a GET endpoint that triggers a side effect (such as
	// sending an SMS) so retries and redirects are disabled and 2xx decode
	// failures return [*AcceptedWriteError].
	sideEffect bool
}

// do executes an HTTP request with retry, per-attempt timeout, authentication,
// response size limiting, JSON decoding into out, and debug logging.
func (c *Client) do(ctx context.Context, ro requestOptions, out any) (*Response, error) {
	if ctx == nil {
		return nil, errors.New("mautic: context must not be nil")
	}

	reqURL, err := buildRequestURL(c.baseURL, ro.pathSegments, ro.query)
	if err != nil {
		return nil, err
	}

	var bodyBytes []byte
	if ro.body != nil {
		bodyBytes, err = json.Marshal(ro.body)
		if err != nil {
			return nil, fmt.Errorf("mautic: encode request body: %w", err)
		}
	}

	maxAttempts := c.retry.MaxAttempts
	safeRead := isSafeToRetry(ro.method, ro.sideEffect)
	canRetry := maxAttempts > 1 && safeRead
	_, hasTokenInvalidator := c.auth.(tokenInvalidator)
	retried401 := false

	for attempt := 1; ; attempt++ {
		if err := ctx.Err(); err != nil {
			return nil, fmt.Errorf("mautic: request canceled: %w", err)
		}

		resp, apiErr, callErr := c.doAttempt(ctx, ro, reqURL, bodyBytes, attempt, out)
		if callErr == nil && apiErr == nil {
			return resp, nil
		}

		// After HTTP 401 with a refreshable token source, safe read-only GETs
		// retry once with a freshly fetched token. Writes never retry.
		if apiErr != nil && apiErr.StatusCode == http.StatusUnauthorized && safeRead && hasTokenInvalidator && !retried401 {
			retried401 = true
			continue
		}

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

		if deadline, ok := ctx.Deadline(); ok && c.now().Add(wait).After(deadline) {
			if apiErr != nil {
				return resp, apiErr
			}
			return resp, callErr
		}

		if err := waitRetry(ctx, wait); err != nil {
			return resp, fmt.Errorf("mautic: retry canceled: %w", err)
		}
	}
}

// doAttempt performs a single HTTP attempt with its own per-attempt timeout
// context covering both round-trip and response body read.
func (c *Client) doAttempt(
	callerCtx context.Context,
	ro requestOptions,
	reqURL *url.URL,
	bodyBytes []byte,
	attempt int,
	out any,
) (*Response, *APIError, error) {
	writeLike := isWriteOrSideEffect(ro.method, ro.sideEffect)
	baseCtx := callerCtx
	if writeLike {
		baseCtx = withNoRedirect(baseCtx)
	}
	attemptCtx, cancel := context.WithTimeout(baseCtx, c.timeout)
	defer cancel()

	u := *reqURL
	var bodyReader io.Reader
	if bodyBytes != nil {
		bodyReader = bytes.NewReader(bodyBytes)
	}

	req, err := c.newRequest(attemptCtx, ro.method, u.String(), bodyReader)
	if err != nil {
		return nil, nil, fmt.Errorf("mautic: build request: %w", err)
	}
	req.URL.RawPath = u.RawPath

	c.applyDefaultHeaders(req, ro.headers, bodyBytes != nil)
	if bodyBytes != nil {
		req.GetBody = func() (io.ReadCloser, error) {
			return io.NopCloser(bytes.NewReader(bodyBytes)), nil
		}
	}

	if c.auth != nil {
		if authErr := c.auth.Authenticate(attemptCtx, req); authErr != nil {
			return nil, nil, &authError{err: authErr}
		}
	}

	started := c.now()
	httpResp, err := c.httpClient.Do(req) //nolint:bodyclose // closed via drainAndClose
	if err != nil {
		c.logAttempt(attemptCtx, ro.method, u.Path, 0, c.now().Sub(started), attempt, "")
		return nil, nil, sanitizeURLError(err)
	}
	defer drainAndClose(httpResp.Body)

	failed := httpResp.StatusCode < 200 || httpResp.StatusCode >= 300
	var body []byte
	var readErr error
	if failed {
		body, _ = io.ReadAll(io.LimitReader(httpResp.Body, maxErrorBodyBytes))
	} else {
		body, readErr = readLimitedBody(httpResp.Body, c.maxResponseBytes)
	}
	duration := c.now().Sub(started)
	reqID := extractRequestID(httpResp.Header)
	c.logAttempt(attemptCtx, ro.method, u.Path, httpResp.StatusCode, duration, attempt, reqID)

	rateLimit := parseRateLimit(httpResp.Header)
	respMeta := &Response{
		StatusCode:    httpResp.StatusCode,
		Header:        httpResp.Header.Clone(),
		RequestID:     reqID,
		ServerVersion: strings.TrimSpace(httpResp.Header.Get("Mautic-Version")),
		RateLimit:     rateLimit,
	}

	if readErr != nil {
		if writeLike {
			return respMeta, nil, &AcceptedWriteError{
				StatusCode: respMeta.StatusCode,
				RequestID:  respMeta.RequestID,
				Err:        readErr,
			}
		}
		return respMeta, nil, readErr
	}

	if failed {
		if httpResp.StatusCode == http.StatusUnauthorized {
			if inv, ok := c.auth.(tokenInvalidator); ok {
				inv.invalidateToken(bearerTokenFromRequest(req))
			}
		}
		apiErr := parseAPIError(httpResp.StatusCode, httpResp.Header, body, reqID, c.now())
		apiErr.RateLimit = rateLimit
		redactAPIError(apiErr, collectRequestSecrets(req, ro.body)...)
		return respMeta, apiErr, nil
	}

	if out == nil {
		return respMeta, nil, nil
	}

	if httpResp.StatusCode == http.StatusNoContent || len(bytes.TrimSpace(body)) == 0 {
		emptyErr := errors.New("mautic: unexpected empty response body")
		if writeLike {
			return respMeta, nil, &AcceptedWriteError{
				StatusCode: respMeta.StatusCode,
				RequestID:  respMeta.RequestID,
				Err:        emptyErr,
			}
		}
		return respMeta, nil, emptyErr
	}

	if embeddedErr := detectEmbedded2xxError(body, httpResp.StatusCode, httpResp.Header, reqID, c.now()); embeddedErr != nil {
		embeddedErr.RateLimit = rateLimit
		redactAPIError(embeddedErr, collectRequestSecrets(req, ro.body)...)
		if writeLike {
			return respMeta, nil, &AcceptedWriteError{
				StatusCode: respMeta.StatusCode,
				RequestID:  respMeta.RequestID,
				Err:        embeddedErr,
			}
		}
		return respMeta, embeddedErr, nil
	}

	if err := decodeJSON(bytes.NewReader(body), out); err != nil {
		decErr := fmt.Errorf("mautic: decode response body: %w", err)
		if writeLike {
			return respMeta, nil, &AcceptedWriteError{
				StatusCode: respMeta.StatusCode,
				RequestID:  respMeta.RequestID,
				Err:        decErr,
			}
		}
		return respMeta, nil, decErr
	}

	return respMeta, nil, nil
}

// applyDefaultHeaders populates static client headers, standard Accept and
// User-Agent headers, optional JSON Content-Type, and per-request headers.
func (c *Client) applyDefaultHeaders(req *http.Request, extra http.Header, hasJSONBody bool) {
	for k, vals := range c.headers {
		for _, v := range vals {
			req.Header.Add(k, v)
		}
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", c.userAgent)
	if hasJSONBody {
		req.Header.Set("Content-Type", "application/json")
	}
	for k, vals := range extra {
		for _, v := range vals {
			req.Header.Set(k, v)
		}
	}
}

// authError wraps a local [Authenticator] failure so retry logic never retries
// local credential errors.
type authError struct {
	// err is the underlying error returned by [Authenticator.Authenticate].
	err error
}

// Error implements the error interface.
func (e *authError) Error() string {
	return "mautic: authenticate request: " + strings.TrimPrefix(e.err.Error(), "mautic: ")
}

// Unwrap exposes the underlying authentication error for [errors.Is] and
// [errors.As].
func (e *authError) Unwrap() error {
	return e.err
}

// logAttempt emits a Debug-level log entry when a logger is configured. It
// never logs headers, request or response bodies, or query parameters.
func (c *Client) logAttempt(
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
	c.logger.LogAttrs(ctx, slog.LevelDebug, "mautic http request",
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

// checkSameOriginRedirect enforces the redirect policy: writes and side-effect
// requests never follow redirects; safe reads follow at most 5 strictly
// same-origin redirects (scheme, host, and effective port) so credentials are
// never forwarded to another address.
func checkSameOriginRedirect(req *http.Request, via []*http.Request) error {
	if v, ok := req.Context().Value(noRedirectKey{}).(bool); ok && v {
		return fmt.Errorf("%w: redirects are disabled for write and side-effect requests", errRedirectBlocked)
	}
	if len(via) > 0 && isWriteOrSideEffect(via[0].Method, false) {
		return fmt.Errorf("%w: redirects are disabled for %s requests", errRedirectBlocked, via[0].Method)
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
		return fmt.Errorf("mautic: invalid path segment %q", seg)
	}
	return nil
}

// readLimitedBody reads up to limit bytes from r. If r contains more than limit
// bytes, it returns [ErrResponseTooLarge].
func readLimitedBody(r io.Reader, limit int64) ([]byte, error) {
	data, err := io.ReadAll(io.LimitReader(r, limit+1))
	if err != nil {
		return nil, fmt.Errorf("mautic: read response body: %w", err)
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

// apiErrorPayload models all three Mautic error formats:
//  1. Mautic REST v1 plural: {"errors": [{"code": 403, "message": "...", "type": "...", "details": {...}}]}
//  2. OAuth 2.0: {"error": "invalid_grant", "error_description": "..."}
//  3. Legacy singular / RFC 7807: {"error": {"code": 403, "message": "..."}} or {"type": "...", "title": "...", "detail": "..."}
type apiErrorPayload struct {
	// Code is a top-level machine-readable error code (string or number).
	Code json.RawMessage `json:"code"`
	// Message is a top-level human-readable error message.
	Message json.RawMessage `json:"message"`
	// Error holds a nested error object or an OAuth 2.0 error code string.
	Error json.RawMessage `json:"error"`
	// ErrorDescription holds the OAuth 2.0 human-readable error description.
	ErrorDescription json.RawMessage `json:"error_description"`
	// Errors holds a list or field-keyed map of individual error items.
	Errors json.RawMessage `json:"errors"`
	// Type holds an RFC 7807 problem type URI or code.
	Type json.RawMessage `json:"type"`
	// Title holds an RFC 7807 short summary.
	Title json.RawMessage `json:"title"`
	// Detail holds an RFC 7807 detailed explanation.
	Detail json.RawMessage `json:"detail"`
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
	// Type is the Mautic v1 item-level error type string (e.g. "api_disabled").
	Type json.RawMessage `json:"type"`
	// Description is the item-level human-readable error description.
	Description json.RawMessage `json:"description"`
	// Message is the Mautic v1 item-level message.
	Message json.RawMessage `json:"message"`
	// Field is the input field associated with this error, if any.
	Field json.RawMessage `json:"field"`
}

// parseAPIError constructs an [*APIError] from a non-2xx HTTP response across
// all three Mautic error formats.
func parseAPIError(
	statusCode int,
	header http.Header,
	body []byte,
	requestID string,
	now time.Time,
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
		parseNestedErrorField(payload.Error, apiErr)

		if desc := parseJSONString(payload.ErrorDescription); desc != "" && apiErr.Message == "" {
			apiErr.Message = desc
		}
		if t := parseJSONString(payload.Type); t != "" && apiErr.Code == "" {
			apiErr.Code = t
		}
		if detail := parseJSONString(payload.Detail); detail != "" && apiErr.Message == "" {
			apiErr.Message = detail
		}
		if title := parseJSONString(payload.Title); title != "" && apiErr.Message == "" {
			apiErr.Message = title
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
	return apiErr
}

// parseNestedErrorField extracts Code and Message from a top-level "error"
// JSON value, accepting either a plain string or a nested object.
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
		if trimmed[0] != '{' {
			continue
		}
		var obj apiErrorItemPayload
		_ = json.Unmarshal(trimmed, &obj)
		code := parseJSONString(obj.Type)
		if code == "" {
			code = parseJSONCode(obj.Code)
		}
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

// detectEmbedded2xxError checks whether a 2xx JSON body actually contains a
// Mautic error-only payload (for example, HTTP 200 with
// {"errors":[{"code":500,"message":"x"}]} and no result data). Partial-success
// batch responses (which carry "statusCodes" or entity keys) return nil so
// [BatchResult] preserves partial results.
func detectEmbedded2xxError(
	body []byte,
	httpStatus int,
	header http.Header,
	requestID string,
	now time.Time,
) *APIError {
	trimmed := bytes.TrimSpace(body)
	if len(trimmed) == 0 || trimmed[0] != '{' {
		return nil
	}
	var top map[string]json.RawMessage
	if unmarshalErr := json.Unmarshal(trimmed, &top); unmarshalErr != nil {
		//nolint:nilerr // non-JSON 2xx bodies are decoded by the caller, not treated as embedded API errors.
		return nil
	}
	errRaw, hasErrors := top["errors"]
	if !hasErrors {
		return nil
	}
	if _, hasStatusCodes := top["statusCodes"]; hasStatusCodes {
		return nil
	}
	for k := range top {
		if k != "errors" && k != "total" {
			return nil
		}
	}
	items := parseErrorItems(errRaw)
	if len(items) == 0 {
		return nil
	}
	return parseAPIError(httpStatus, header, body, requestID, now)
}
