package clickup

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"mime"
	"mime/multipart"
	"net/http"
	"net/textproto"
	"net/url"
	"sort"
	"strings"
	"sync"
	"time"
)

// maxRedirects is the maximum number of same-origin redirects followed for a
// single read request. Write requests never follow redirects.
const maxRedirects = 5

// maxDrainBytes bounds how many unread bytes are drained from a response body
// before closing so HTTP keep-alive connections can be reused safely.
const maxDrainBytes int64 = 64 << 10

// MaxAttachmentBytes is the ClickUp documented maximum attachment upload size
// (1 GiB).
const MaxAttachmentBytes int64 = 1 << 30

// maxAttachmentBytes is the effective per-file attachment size limit,
// overridable in tests.
var maxAttachmentBytes = MaxAttachmentBytes

// errRedirectBlocked marks redirect policy rejections so retry logic does not
// retry them.
var errRedirectBlocked = errors.New("clickup: redirect blocked")

// Response holds metadata returned by an HTTP call to the ClickUp API.
type Response struct {
	// StatusCode is the HTTP status code returned by the server.
	StatusCode int
	// Header is a copy of the HTTP response headers.
	Header http.Header
	// RequestID is the request identifier returned by the server, if present.
	RequestID string
	// RateLimit holds quota metadata parsed from X-RateLimit-* response headers.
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
// or DELETE).
func isWriteOperation(ro requestOptions) bool {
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
	// body is an optional Go value to marshal as JSON.
	body any
	// skipAuth omits the configured Authenticator (used by OAuth token exchange
	// and public OIDC JWKS endpoints).
	skipAuth bool
}

// multipartFilePart describes one streamed file part in a multipart/form-data
// upload.
type multipartFilePart struct {
	// fieldName is the multipart form field name (for example, "attachment").
	fieldName string
	// filename is the file name sent in Content-Disposition. Control characters
	// are rejected.
	filename string
	// contentType is the optional MIME media type validated via
	// mime.ParseMediaType. Empty defaults to "application/octet-stream".
	contentType string
	// reader streams the file content. If reader also implements io.Closer, the
	// caller remains responsible for closing it. Do not reuse reader after
	// canceling the context.
	reader io.Reader
}

// multipartOptions holds parameters for [Client.doMultipart].
type multipartOptions struct {
	// pathSegments are the path segments appended to the base URL path.
	pathSegments []string
	// query holds optional query parameters.
	query url.Values
	// fields holds optional plain text form fields.
	fields map[string]string
	// files holds the streamed file parts to include in the multipart request.
	files []multipartFilePart
}

// do executes an HTTP request with retry (GET and HEAD only), per-attempt
// timeout, authentication, response size limiting, JSON decoding into out,
// secret redaction on errors, and debug logging.
func (c *Client) do(ctx context.Context, ro requestOptions, out any) (*Response, error) {
	if ctx == nil {
		return nil, errors.New("clickup: context must not be nil")
	}

	reqURL, err := buildRequestURL(c.baseURL, ro.pathSegments, ro.query)
	if err != nil {
		return nil, err
	}

	var bodyBytes []byte
	if ro.body != nil {
		bodyBytes, err = json.Marshal(ro.body)
		if err != nil {
			return nil, fmt.Errorf("clickup: encode request body: %w", err)
		}
	}

	maxAttempts := c.retry.MaxAttempts
	canRetry := maxAttempts > 1 && isRetryableMethod(ro.method)

	for attempt := 1; ; attempt++ {
		if err := ctx.Err(); err != nil {
			return nil, fmt.Errorf("clickup: request canceled: %w", err)
		}

		resp, apiErr, callErr := c.doAttempt(ctx, ro, reqURL, bodyBytes, attempt, out)
		if callErr == nil && apiErr == nil {
			return resp, nil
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
			return resp, fmt.Errorf("clickup: retry canceled: %w", err)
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
		return nil, nil, fmt.Errorf("clickup: build request: %w", err)
	}
	req.URL.RawPath = u.RawPath

	for k, vals := range c.headers {
		for _, v := range vals {
			req.Header.Add(k, v)
		}
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", c.userAgent)
	if bodyBytes != nil {
		req.Header.Set("Content-Type", "application/json")
		req.GetBody = func() (io.ReadCloser, error) {
			return io.NopCloser(bytes.NewReader(bodyBytes)), nil
		}
	}

	if c.auth != nil && !ro.skipAuth {
		if authErr := c.auth.Authenticate(attemptCtx, req); authErr != nil {
			return nil, nil, &authError{err: authErr}
		}
	}

	started := c.now()
	httpResp, err := c.httpClient.Do(req) //nolint:bodyclose // closed explicitly below
	if err != nil {
		c.logAttempt(attemptCtx, ro.method, u.Path, 0, c.now().Sub(started), attempt, "")
		return nil, nil, sanitizeURLError(err)
	}

	failed := httpResp.StatusCode < 200 || httpResp.StatusCode >= 300
	var body []byte
	var readErr error
	if failed {
		body = readBoundedWithTimeout(httpResp.Body, maxErrorBodyBytes, c.errorReadTimeout, cancel)
		_ = httpResp.Body.Close()
	} else {
		body, readErr = readLimitedBody(httpResp.Body, c.maxResponseBytes)
		if readErr != nil {
			_ = httpResp.Body.Close()
		} else {
			drainAndCloseBounded(httpResp.Body, c.errorReadTimeout, cancel)
		}
	}
	duration := c.now().Sub(started)
	secrets := collectRequestSecrets(c.auth, req, ro.body)
	reqID := redactString(extractRequestID(httpResp.Header), expandSecretPatterns(secrets))
	c.logAttempt(attemptCtx, ro.method, u.Path, httpResp.StatusCode, duration, attempt, reqID)

	now := c.now()
	rateLimit := parseRateLimit(httpResp.Header, now)
	respMeta := &Response{
		StatusCode: httpResp.StatusCode,
		Header:     httpResp.Header.Clone(),
		RequestID:  reqID,
		RateLimit:  rateLimit,
	}

	if readErr != nil {
		if !failed && isWriteOperation(ro) {
			return respMeta, nil, fmt.Errorf("%w: %w", ErrWriteResponseUnreadable, readErr)
		}
		return respMeta, nil, readErr
	}

	if failed {
		apiErr := parseAPIError(httpResp.StatusCode, httpResp.Header, body, reqID, now, secrets)
		apiErr.RateLimit = rateLimit
		return respMeta, apiErr, nil
	}

	if out == nil {
		return respMeta, nil, nil
	}

	if httpResp.StatusCode == http.StatusNoContent || len(bytes.TrimSpace(body)) == 0 {
		if isWriteOperation(ro) {
			return respMeta, nil, fmt.Errorf("%w: unexpected empty response body", ErrWriteResponseUnreadable)
		}
		return respMeta, nil, errors.New("clickup: unexpected empty response body")
	}

	if err := decodeJSON(bytes.NewReader(body), out); err != nil {
		if isWriteOperation(ro) {
			return respMeta, nil, fmt.Errorf("%w: decode response body: %w", ErrWriteResponseUnreadable, err)
		}
		return respMeta, nil, fmt.Errorf("clickup: decode response body: %w", err)
	}

	return respMeta, nil, nil
}

// doMultipart streams a multipart/form-data POST request (supporting files up
// to 1 GB) using an inactivity timeout that resets on every byte transferred
// instead of a fixed total timeout. It validates filenames and MIME types to
// prevent header injection, never retries, never follows redirects, and returns
// promptly when ctx is canceled even if a caller-supplied io.Reader blocks.
func (c *Client) doMultipart(ctx context.Context, mo multipartOptions, out any) (*Response, error) {
	if ctx == nil {
		return nil, errors.New("clickup: context must not be nil")
	}
	if len(mo.files) == 0 {
		return nil, errors.New("clickup: at least one file is required")
	}
	for _, f := range mo.files {
		if err := validateMultipartFilePart(f); err != nil {
			return nil, err
		}
	}

	reqURL, err := buildRequestURL(c.baseURL, mo.pathSegments, mo.query)
	if err != nil {
		return nil, err
	}

	// Build a cancelable context controlled by caller ctx and the inactivity
	// watchdog timer.
	uploadCtx, cancelUpload := context.WithCancel(withNoRedirect(ctx))
	defer cancelUpload()

	idleTimeout := c.uploadIdleTimeout
	idleTimer := time.AfterFunc(idleTimeout, cancelUpload)
	defer idleTimer.Stop()
	resetIdle := func() {
		idleTimer.Reset(idleTimeout)
	}

	pr, pw := io.Pipe()
	mw := multipart.NewWriter(pw)
	contentType := mw.FormDataContentType()

	// Stream multipart parts in a goroutine. Closing pr on cancellation unblocks
	// pw.Write; if a caller's reader blocks forever, doMultipart returns promptly
	// without waiting for this goroutine.
	var writeErrMu sync.Mutex
	var writeErr error
	setWriteErr := func(e error) {
		writeErrMu.Lock()
		if writeErr == nil {
			writeErr = e
		}
		writeErrMu.Unlock()
	}

	go func() {
		if werr := writeMultipartPayload(mw, mo.fields, mo.files, resetIdle); werr != nil {
			setWriteErr(werr)
			_ = pw.CloseWithError(werr)
			return
		}
		if closeErr := mw.Close(); closeErr != nil {
			setWriteErr(closeErr)
			_ = pw.CloseWithError(closeErr)
			return
		}
		_ = pw.Close()
	}()

	// Ensure pipe closes when uploadCtx is canceled so HTTP transport stops
	// reading immediately even if the caller's file reader is stalled.
	stopCancel := context.AfterFunc(uploadCtx, func() {
		_ = pr.CloseWithError(uploadCtx.Err())
	})
	defer stopCancel()

	req, _ := http.NewRequestWithContext(uploadCtx, http.MethodPost, reqURL.String(), pr)
	req.URL.RawPath = reqURL.RawPath

	for k, vals := range c.headers {
		for _, v := range vals {
			req.Header.Add(k, v)
		}
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("Content-Type", contentType)
	req.Header.Set("User-Agent", c.userAgent)

	if c.auth != nil {
		if authErr := c.auth.Authenticate(uploadCtx, req); authErr != nil {
			_ = pr.Close()
			return nil, &authError{err: authErr}
		}
	}

	started := c.now()
	httpResp, err := c.httpClient.Do(req) //nolint:bodyclose // closed explicitly below
	if err != nil {
		_ = pr.Close()
		c.logAttempt(uploadCtx, http.MethodPost, reqURL.Path, 0, c.now().Sub(started), 1, "")
		writeErrMu.Lock()
		we := writeErr
		writeErrMu.Unlock()
		if we != nil && uploadCtx.Err() == nil {
			return nil, fmt.Errorf("clickup: stream multipart body: %w", we)
		}
		return nil, sanitizeURLError(err)
	}

	resetIdle()
	failed := httpResp.StatusCode < 200 || httpResp.StatusCode >= 300
	var body []byte
	var readErr error
	if failed {
		body = readBoundedWithTimeout(httpResp.Body, maxErrorBodyBytes, c.errorReadTimeout, cancelUpload)
		_ = httpResp.Body.Close()
	} else {
		body, readErr = readLimitedBody(httpResp.Body, c.maxResponseBytes)
		if readErr != nil {
			_ = httpResp.Body.Close()
		} else {
			drainAndCloseBounded(httpResp.Body, c.errorReadTimeout, cancelUpload)
		}
	}
	duration := c.now().Sub(started)
	secrets := collectRequestSecrets(c.auth, req, nil)
	reqID := redactString(extractRequestID(httpResp.Header), expandSecretPatterns(secrets))
	c.logAttempt(uploadCtx, http.MethodPost, reqURL.Path, httpResp.StatusCode, duration, 1, reqID)

	now := c.now()
	rateLimit := parseRateLimit(httpResp.Header, now)
	respMeta := &Response{
		StatusCode: httpResp.StatusCode,
		Header:     httpResp.Header.Clone(),
		RequestID:  reqID,
		RateLimit:  rateLimit,
	}

	if readErr != nil {
		return respMeta, fmt.Errorf("%w: %w", ErrWriteResponseUnreadable, readErr)
	}

	if failed {
		apiErr := parseAPIError(httpResp.StatusCode, httpResp.Header, body, reqID, now, secrets)
		apiErr.RateLimit = rateLimit
		return respMeta, apiErr
	}

	if out == nil {
		return respMeta, nil
	}

	if httpResp.StatusCode == http.StatusNoContent || len(bytes.TrimSpace(body)) == 0 {
		return respMeta, fmt.Errorf("%w: unexpected empty response body", ErrWriteResponseUnreadable)
	}

	if err := decodeJSON(bytes.NewReader(body), out); err != nil {
		return respMeta, fmt.Errorf("%w: decode response body: %w", ErrWriteResponseUnreadable, err)
	}
	return respMeta, nil
}

// validateMultipartFilePart validates a single file upload part to prevent
// header injection via filename or Content-Type.
func validateMultipartFilePart(f multipartFilePart) error {
	if strings.TrimSpace(f.fieldName) == "" || hasControlChar(f.fieldName) {
		return errors.New("clickup: invalid multipart field name")
	}
	if strings.TrimSpace(f.filename) == "" || hasControlChar(f.filename) {
		return errors.New("clickup: invalid attachment filename")
	}
	if f.reader == nil {
		return errors.New("clickup: attachment reader must not be nil")
	}
	if f.contentType != "" {
		if hasControlChar(f.contentType) {
			return errors.New("clickup: invalid attachment content type")
		}
		if _, _, err := mime.ParseMediaType(f.contentType); err != nil {
			return fmt.Errorf("clickup: invalid attachment content type: %w", err)
		}
	}
	return nil
}

// writeMultipartPayload writes form fields and streamed file parts to mw,
// invoking onProgress after each copied chunk to reset the inactivity timer.
func writeMultipartPayload(
	mw *multipart.Writer,
	fields map[string]string,
	files []multipartFilePart,
	onProgress func(),
) error {
	if len(fields) > 0 {
		keys := make([]string, 0, len(fields))
		for k := range fields {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		for _, k := range keys {
			if err := mw.WriteField(k, fields[k]); err != nil {
				return err
			}
			onProgress()
		}
	}
	buf := make([]byte, 32<<10)
	for _, f := range files {
		ct := f.contentType
		if ct == "" {
			ct = "application/octet-stream"
		}
		h := make(textproto.MIMEHeader)
		h.Set("Content-Disposition", multipart.FileContentDisposition(f.fieldName, f.filename))
		h.Set("Content-Type", ct)
		part, err := mw.CreatePart(h)
		if err != nil {
			return err
		}
		var written int64
		for {
			n, rerr := f.reader.Read(buf)
			if n > 0 {
				onProgress()
				written += int64(n)
				if written > maxAttachmentBytes {
					return fmt.Errorf("clickup: attachment exceeds maximum size of %d bytes", maxAttachmentBytes)
				}
				if _, werr := part.Write(buf[:n]); werr != nil {
					return werr
				}
				onProgress()
			}
			if rerr == io.EOF {
				break
			}
			if rerr != nil {
				return rerr
			}
		}
	}
	return nil
}

// hasControlChar reports whether s contains any ASCII control byte (0x00-0x1f
// or 0x7f), including CR and LF.
func hasControlChar(s string) bool {
	for i := 0; i < len(s); i++ {
		if s[i] < 0x20 || s[i] == 0x7f {
			return true
		}
	}
	return false
}

// readBoundedWithTimeout reads up to limit bytes from r, invoking cancel if the
// read exceeds timeout so a stalled error response never hangs the caller.
func readBoundedWithTimeout(r io.Reader, limit int64, timeout time.Duration, cancel context.CancelFunc) []byte {
	timer := time.AfterFunc(timeout, cancel)
	defer timer.Stop()
	data, _ := io.ReadAll(io.LimitReader(r, limit))
	return data
}

// drainAndCloseBounded drains up to maxDrainBytes from rc with a bounded
// timeout before closing so a stalled server cannot hang connection cleanup.
func drainAndCloseBounded(rc io.ReadCloser, timeout time.Duration, cancel context.CancelFunc) {
	timer := time.AfterFunc(timeout, cancel)
	defer timer.Stop()
	_, _ = io.CopyN(io.Discard, rc, maxDrainBytes)
	_ = rc.Close()
}

// authError wraps a local [Authenticator] failure so retry logic never retries
// local credential errors.
type authError struct {
	// err is the underlying error returned by [Authenticator.Authenticate].
	err error
}

// Error implements the error interface.
func (e *authError) Error() string {
	return "clickup: authenticate request: " + strings.TrimPrefix(e.err.Error(), "clickup: ")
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
	c.logger.LogAttrs(ctx, slog.LevelDebug, "clickup http request",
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

// checkSameOriginRedirect enforces the redirect policy: no redirects on write
// or side-effecting requests, at most 5 redirects on reads, strictly same
// origin (scheme, host, and effective port), and no silent downgrade of methods
// with a request body to GET.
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
		return fmt.Errorf("clickup: invalid path segment %q", seg)
	}
	return nil
}

// readLimitedBody reads up to limit bytes from r. If r contains more than limit
// bytes, it returns [ErrResponseTooLarge].
func readLimitedBody(r io.Reader, limit int64) ([]byte, error) {
	data, err := io.ReadAll(io.LimitReader(r, limit+1))
	if err != nil {
		return nil, fmt.Errorf("clickup: read response body: %w", err)
	}
	if int64(len(data)) > limit {
		return nil, ErrResponseTooLarge
	}
	return data, nil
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

// v2Path builds path segments for ClickUp API v2 endpoints ("/api/v2/...").
func v2Path(segments ...string) []string {
	out := make([]string, 0, len(segments)+2)
	out = append(out, "api", "v2")
	out = append(out, segments...)
	return out
}

// v3Path builds path segments for ClickUp API v3 endpoints ("/api/v3/...").
func v3Path(segments ...string) []string {
	out := make([]string, 0, len(segments)+2)
	out = append(out, "api", "v3")
	out = append(out, segments...)
	return out
}
