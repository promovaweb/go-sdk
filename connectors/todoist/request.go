package todoist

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
var errRedirectBlocked = errors.New("todoist: redirect blocked")

// Response holds metadata returned by an HTTP call to the Todoist API.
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

// noRedirectKey is the context key disabling redirects for write and
// side-effecting requests.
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
	// rawBody is an optional pre-encoded request body (for example,
	// application/x-www-form-urlencoded or text/csv).
	rawBody []byte
	// contentType overrides the Content-Type header when rawBody is set.
	contentType string
	// accept overrides the Accept header when non-empty.
	accept string
	// sideEffecting marks non-idempotent requests (such as a GET that triggers
	// an action) so the client never retries or follows redirects for them.
	sideEffecting bool
	// retryable marks a POST request as explicitly safe to retry (used only for
	// /api/v1/sync batches whose commands all carry a stable client UUID).
	retryable bool
	// skipAuth omits client-level authentication for endpoints that authenticate
	// via client credentials in the request body or query.
	skipAuth bool
	// secrets lists request secrets (such as body or query secrets) that must be
	// redacted if echoed in an API error response.
	secrets []Secret
}

// do executes an HTTP request with retry, per-attempt timeout, authentication,
// 401 token invalidation, response size limiting, JSON decoding into out, and
// debug logging.
func (c *Client) do(ctx context.Context, ro requestOptions, out any) (*Response, error) {
	if ctx == nil {
		return nil, errors.New("todoist: context must not be nil")
	}

	reqURL, err := buildRequestURL(c.baseURL, ro.pathSegments, ro.query)
	if err != nil {
		return nil, err
	}

	bodyBytes := ro.rawBody
	contentType := ro.contentType
	if ro.body != nil {
		bodyBytes, err = json.Marshal(ro.body)
		if err != nil {
			return nil, fmt.Errorf("todoist: encode request body: %w", err)
		}
		if contentType == "" {
			contentType = "application/json"
		}
	}

	maxAttempts := c.retry.MaxAttempts
	canRetry := maxAttempts > 1 && isRetryableRequest(ro)
	authRefreshed := false

	for attempt := 1; ; attempt++ {
		if err := ctx.Err(); err != nil {
			return nil, fmt.Errorf("todoist: request canceled: %w", err)
		}

		resp, apiErr, usedToken, callErr := c.doAttempt(ctx, ro, reqURL, bodyBytes, contentType, attempt, out)
		if callErr == nil && apiErr == nil {
			return resp, nil
		}

		// On HTTP 401, invalidate any cached OAuth2 token. Safe GET requests
		// retry once with a fresh token; writes never retry automatically.
		if apiErr != nil && apiErr.StatusCode == http.StatusUnauthorized && !ro.skipAuth {
			if inv, ok := c.auth.(tokenInvalidator); ok && usedToken != "" {
				inv.invalidateToken(usedToken)
				if !authRefreshed && ro.method == http.MethodGet && !ro.sideEffecting {
					authRefreshed = true
					continue
				}
			}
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
			return resp, fmt.Errorf("todoist: retry canceled: %w", err)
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
	contentType string,
	attempt int,
	out any,
) (*Response, *APIError, string, error) {
	attemptCtx, cancel := context.WithTimeout(callerCtx, c.timeout)
	defer cancel()
	if isWriteOperation(ro) {
		attemptCtx = withNoRedirect(attemptCtx)
	}

	u := *reqURL
	var bodyReader io.Reader
	if bodyBytes != nil {
		bodyReader = bytes.NewReader(bodyBytes)
	}

	req, err := http.NewRequestWithContext(attemptCtx, ro.method, u.String(), bodyReader)
	if err != nil {
		return nil, nil, "", fmt.Errorf("todoist: build request: %w", err)
	}
	req.URL.RawPath = u.RawPath

	for k, vals := range c.headers {
		for _, v := range vals {
			req.Header.Add(k, v)
		}
	}
	accept := ro.accept
	if accept == "" {
		accept = "application/json"
	}
	req.Header.Set("Accept", accept)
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

	if !ro.skipAuth && c.auth != nil {
		if authErr := c.auth.Authenticate(attemptCtx, req); authErr != nil {
			return nil, nil, "", &authError{err: authErr}
		}
	}

	usedToken, _ := cutSpacePrefixFold(strings.TrimSpace(req.Header.Get("Authorization")), "Bearer")
	secrets := collectRequestSecrets(req, ro.secrets)

	started := c.now()
	httpResp, err := c.httpClient.Do(req) //nolint:bodyclose // closed via drainAndClose
	if err != nil {
		c.logAttempt(attemptCtx, ro.method, u.Path, 0, c.now().Sub(started), attempt, "")
		return nil, nil, usedToken, sanitizeURLError(err)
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
		StatusCode: httpResp.StatusCode,
		Header:     httpResp.Header.Clone(),
		RequestID:  reqID,
		RateLimit:  rateLimit,
	}

	if readErr != nil {
		if isWriteOperation(ro) {
			return respMeta, nil, usedToken, fmt.Errorf("%w: %w", ErrWriteResponseUnreadable, readErr)
		}
		return respMeta, nil, usedToken, readErr
	}

	if failed {
		apiErr := buildAPIError(httpResp.StatusCode, httpResp.Header, body, reqID, c.now(), secrets)
		apiErr.RateLimit = rateLimit
		return respMeta, apiErr, usedToken, nil
	}

	if out == nil {
		return respMeta, nil, usedToken, nil
	}

	if httpResp.StatusCode == http.StatusNoContent || len(bytes.TrimSpace(body)) == 0 {
		if isWriteOperation(ro) {
			return respMeta, nil, usedToken, fmt.Errorf("%w: unexpected empty response body", ErrWriteResponseUnreadable)
		}
		return respMeta, nil, usedToken, errors.New("todoist: unexpected empty response body")
	}

	if err := decodeJSON(bytes.NewReader(body), out); err != nil {
		if isWriteOperation(ro) {
			return respMeta, nil, usedToken, fmt.Errorf("%w: decode response body: %w", ErrWriteResponseUnreadable, err)
		}
		return respMeta, nil, usedToken, fmt.Errorf("todoist: decode response body: %w", err)
	}

	return respMeta, nil, usedToken, nil
}

// authError wraps a local [Authenticator] failure so retry logic never retries
// local credential errors.
type authError struct {
	// err is the underlying error returned by [Authenticator.Authenticate].
	err error
}

// Error implements the error interface.
func (e *authError) Error() string {
	return "todoist: authenticate request: " + strings.TrimPrefix(e.err.Error(), "todoist: ")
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
	c.logger.LogAttrs(ctx, slog.LevelDebug, "todoist http request",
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

// checkSameOriginRedirect enforces the redirect policy: no redirects for write
// or side-effecting requests, at most 5 same-origin redirects for read-only
// requests, and no silent downgrade of methods with a request body to GET.
func checkSameOriginRedirect(req *http.Request, via []*http.Request) error {
	if noRedirect(req.Context()) {
		return fmt.Errorf("%w: redirects disabled for write or side-effecting request", errRedirectBlocked)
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
	prevMethod := via[len(via)-1].Method
	if methodHasBody(prevMethod) && req.Method == http.MethodGet {
		return fmt.Errorf("%w: refusing redirect that changes %s to GET", errRedirectBlocked, prevMethod)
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

// methodHasBody reports whether method typically carries a request body that
// must not be silently dropped by a redirect to GET.
func methodHasBody(method string) bool {
	switch method {
	case http.MethodPost, http.MethodPut, http.MethodPatch:
		return true
	default:
		return false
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
		return fmt.Errorf("todoist: invalid path segment %q", seg)
	}
	return nil
}

// readLimitedBody reads up to limit bytes from r. If r contains more than limit
// bytes, it returns [ErrResponseTooLarge].
func readLimitedBody(r io.Reader, limit int64) ([]byte, error) {
	data, err := io.ReadAll(io.LimitReader(r, limit+1))
	if err != nil {
		return nil, fmt.Errorf("todoist: read response body: %w", err)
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

// decodeJSON decodes a single JSON value into dst, accepting unknown fields
// while rejecting any trailing non-whitespace tokens.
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
