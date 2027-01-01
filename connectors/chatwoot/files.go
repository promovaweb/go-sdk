package chatwoot

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"mime"
	"mime/multipart"
	"net/http"
	"net/textproto"
	"net/url"
	"strings"
	"sync"
	"time"
)

// DownloadOptions configures per-call limits for streaming file downloads.
type DownloadOptions struct {
	// MaxBytes caps the maximum number of bytes written for this download.
	// When <= 0, the client's configured maxResponseBytes is used.
	MaxBytes int64
}

// multipartField is a single text form field sent in a multipart/form-data body.
type multipartField struct {
	// name is the form field name.
	name string
	// value is the form field value.
	value string
}

// multipartFile is a single streamed file part sent in a multipart/form-data body.
type multipartFile struct {
	// fieldName is the form field name (for example, "attachments[]" or "avatar").
	fieldName string
	// attachment provides the filename, optional MIME type, and reader.
	attachment Attachment
}

// idleTimer manages an inactivity deadline that cancels a derived context only
// when no bytes are transferred for d, while always respecting the caller's
// parent context.
type idleTimer struct {
	// cancel cancels the derived context.
	cancel context.CancelFunc
	// mu guards timer state, stopped flag, and expired flag.
	mu sync.Mutex
	// timer fires when no activity occurs for d.
	timer *time.Timer
	// d is the inactivity duration.
	d time.Duration
	// stopped prevents resets after Stop.
	stopped bool
	// expired reports whether the inactivity timer fired before Stop.
	expired bool
}

// newIdleTimer creates an [idleTimer] and derived context from parent with
// inactivity timeout d.
func newIdleTimer(parent context.Context, d time.Duration) (context.Context, *idleTimer) {
	idleCtx, cancel := context.WithCancel(parent)
	it := &idleTimer{
		cancel: cancel,
		d:      d,
	}
	if d > 0 {
		it.timer = time.AfterFunc(d, func() {
			it.mu.Lock()
			if !it.stopped {
				it.expired = true
			}
			it.mu.Unlock()
			cancel()
		})
	}
	return idleCtx, it
}

// Touch resets the inactivity deadline when data makes progress.
func (it *idleTimer) Touch() {
	it.mu.Lock()
	defer it.mu.Unlock()
	if !it.stopped && it.timer != nil {
		it.timer.Reset(it.d)
	}
}

// Stop releases the timer and cancels the derived context.
func (it *idleTimer) Stop() {
	it.mu.Lock()
	it.stopped = true
	if it.timer != nil {
		it.timer.Stop()
	}
	it.mu.Unlock()
	it.cancel()
}

// timedOut reports whether the inactivity timer triggered cancellation.
func (it *idleTimer) timedOut() bool {
	it.mu.Lock()
	defer it.mu.Unlock()
	return it.expired
}

// activityReader wraps an io.ReadCloser and refreshes idleTimer on every read
// that transfers at least one byte.
type activityReader struct {
	// rc is the underlying stream.
	rc io.ReadCloser
	// idle is refreshed whenever n > 0 bytes are read.
	idle *idleTimer
}

// Read reads from rc and resets the inactivity timer on progress.
func (a *activityReader) Read(p []byte) (int, error) {
	n, err := a.rc.Read(p)
	if n > 0 {
		a.idle.Touch()
	}
	return n, err
}

// Close closes the underlying stream.
func (a *activityReader) Close() error {
	return a.rc.Close()
}

// validateAttachment validates filename and optional MIME content type before
// opening any network connection, preventing MIME header injection.
func validateAttachment(a Attachment) (string, error) {
	if strings.TrimSpace(a.Filename) == "" {
		return "", errors.New("chatwoot: attachment filename must not be empty")
	}
	if hasControlChar(a.Filename) {
		return "", errors.New("chatwoot: attachment filename must not contain control characters")
	}
	if a.Reader == nil {
		return "", errors.New("chatwoot: attachment reader must not be nil")
	}
	rawCT := strings.TrimSpace(a.ContentType)
	if rawCT == "" {
		return "application/octet-stream", nil
	}
	if hasControlChar(rawCT) {
		return "", errors.New("chatwoot: attachment content type must not contain control characters")
	}
	mediaType, params, err := mime.ParseMediaType(rawCT)
	if err != nil {
		return "", fmt.Errorf("chatwoot: invalid attachment content type: %w", err)
	}
	return mime.FormatMediaType(mediaType, params), nil
}

// hasControlChar reports whether s contains any ASCII control byte (0x00-0x1F or 0x7F).
func hasControlChar(s string) bool {
	for i := 0; i < len(s); i++ {
		if s[i] < 0x20 || s[i] == 0x7f {
			return true
		}
	}
	return false
}

// doMultipart streams a multipart/form-data write request without buffering
// attachment contents in memory and decodes the JSON response into out. It
// never retries automatically because writes are not idempotent.
//
// Inactivity during streaming is bounded by c.timeout (renewed on every byte
// transferred) in addition to caller ctx cancellation. If ctx is canceled while
// an Attachment.Reader is blocked, doMultipart returns promptly without waiting
// forever for the blocked reader; callers remain responsible for closing any
// io.Closer readers and must not reuse a reader after cancellation.
func (c *transport) doMultipart(
	ctx context.Context,
	method string,
	pathSegments []string,
	fields []multipartField,
	files []multipartFile,
	out any,
) (*Response, error) {
	if ctx == nil {
		return nil, errors.New("chatwoot: context must not be nil")
	}
	validatedTypes := make([]string, len(files))
	for i, f := range files {
		ct, err := validateAttachment(f.attachment)
		if err != nil {
			return nil, err
		}
		validatedTypes[i] = ct
	}

	reqURL, err := buildRequestURL(c.baseURL, pathSegments, nil)
	if err != nil {
		return nil, err
	}

	idleCtx, idle := newIdleTimer(ctx, c.timeout)
	defer idle.Stop()

	pr, pw := io.Pipe()
	mw := multipart.NewWriter(pw)
	contentType := mw.FormDataContentType()

	// Unblock net/http's writeLoop immediately when the request context or idle
	// timer fires, even if Attachment.Reader is blocked and never returns.
	stopCancel := context.AfterFunc(idleCtx, func() {
		_ = pr.CloseWithError(idleCtx.Err())
	})
	defer stopCancel()

	writerDone := make(chan struct{})
	go func() {
		defer close(writerDone)
		writeErr := writeMultipartBody(mw, fields, files, validatedTypes)
		if closeErr := mw.Close(); writeErr == nil {
			writeErr = closeErr
		}
		_ = pw.CloseWithError(writeErr)
	}()
	// Unblock pw.Write on early return, and wait for the writer goroutine unless
	// the request context is already canceled (in which case a stalled Reader
	// must not prevent returning control promptly).
	defer func() {
		_ = pr.Close()
		select {
		case <-writerDone:
		case <-idleCtx.Done():
		}
	}()

	u := *reqURL
	bodyStream := &activityReader{rc: pr, idle: idle}
	req, err := http.NewRequestWithContext(idleCtx, method, u.String(), bodyStream)
	if err != nil {
		return nil, fmt.Errorf("chatwoot: build multipart request: %w", err)
	}
	req.URL.RawPath = u.RawPath

	for k, vals := range c.headers {
		for _, v := range vals {
			req.Header.Add(k, v)
		}
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("Content-Type", contentType)
	req.Header.Set("User-Agent", c.userAgent)

	var authSecrets []string
	if c.auth != nil {
		before := req.Header.Clone()
		if authErr := c.auth.Authenticate(idleCtx, req); authErr != nil {
			return nil, &authError{err: authErr}
		}
		authSecrets = extractAuthSecrets(req, before)
	}

	started := c.now()
	httpResp, err := c.httpClient.Do(req) //nolint:bodyclose // closed via drainAndClose
	if err != nil {
		c.logAttempt(idleCtx, method, u.Path, 0, c.now().Sub(started), 1, "")
		if idle.timedOut() && ctx.Err() == nil {
			return nil, fmt.Errorf("chatwoot: multipart stream idle timeout: %w", context.DeadlineExceeded)
		}
		return nil, sanitizeURLError(err)
	}
	defer drainAndClose(httpResp.Body)

	failed := httpResp.StatusCode < 200 || httpResp.StatusCode >= 300
	var body []byte
	var readErr error
	if failed {
		body, _ = io.ReadAll(io.LimitReader(httpResp.Body, maxErrorBodyBytes))
	} else {
		body, readErr = readLimitedBody(&activityReader{rc: httpResp.Body, idle: idle}, c.maxResponseBytes)
	}

	duration := c.now().Sub(started)
	reqID := extractRequestID(httpResp.Header)
	c.logAttempt(idleCtx, method, u.Path, httpResp.StatusCode, duration, 1, reqID)

	rateLimit := parseRateLimit(httpResp.Header)
	respMeta := &Response{
		StatusCode: httpResp.StatusCode,
		Header:     httpResp.Header.Clone(),
		RequestID:  reqID,
		RateLimit:  rateLimit,
	}
	if readErr != nil {
		return respMeta, &WriteResponseError{
			StatusCode: httpResp.StatusCode,
			RequestID:  reqID,
			Err:        readErr,
		}
	}
	if failed {
		apiErr := parseAPIError(httpResp.StatusCode, httpResp.Header, body, reqID, c.now(), authSecrets...)
		apiErr.RateLimit = rateLimit
		return respMeta, apiErr
	}
	if out == nil {
		return respMeta, nil
	}
	if httpResp.StatusCode == http.StatusNoContent || len(bytes.TrimSpace(body)) == 0 {
		return respMeta, &WriteResponseError{
			StatusCode: httpResp.StatusCode,
			RequestID:  reqID,
			Err:        errors.New("chatwoot: unexpected empty response body"),
		}
	}
	if err := decodeJSON(bytes.NewReader(body), out); err != nil {
		return respMeta, &WriteResponseError{
			StatusCode: httpResp.StatusCode,
			RequestID:  reqID,
			Err:        fmt.Errorf("chatwoot: decode response body: %w", err),
		}
	}
	return respMeta, nil
}

// writeMultipartBody streams form fields and attachment readers into mw using
// [multipart.FileContentDisposition] and validated MIME content types.
func writeMultipartBody(mw *multipart.Writer, fields []multipartField, files []multipartFile, contentTypes []string) error {
	for _, f := range fields {
		if err := mw.WriteField(f.name, f.value); err != nil {
			return err
		}
	}
	for i, f := range files {
		h := make(textproto.MIMEHeader)
		h.Set("Content-Disposition", multipart.FileContentDisposition(f.fieldName, f.attachment.Filename))
		h.Set("Content-Type", contentTypes[i])
		part, err := mw.CreatePart(h)
		if err != nil {
			return err
		}
		if _, err := io.Copy(part, f.attachment.Reader); err != nil {
			return err
		}
	}
	return nil
}

// doDownload streams a GET response body into dst without buffering the full
// file in memory. Inactivity is bounded by c.timeout (renewed on every byte
// received) in addition to caller ctx cancellation. maxBytes overrides
// c.maxResponseBytes when > 0. On non-2xx responses it returns [*APIError] and
// writes nothing to dst.
func (c *transport) doDownload(
	ctx context.Context,
	pathSegments []string,
	query url.Values,
	accept string,
	dst io.Writer,
	maxBytes int64,
) (*Response, error) {
	if ctx == nil {
		return nil, errors.New("chatwoot: context must not be nil")
	}
	if dst == nil {
		return nil, errors.New("chatwoot: download writer must not be nil")
	}
	limit := c.maxResponseBytes
	if maxBytes > 0 {
		limit = maxBytes
	}

	reqURL, err := buildRequestURL(c.baseURL, pathSegments, query)
	if err != nil {
		return nil, err
	}

	idleCtx, idle := newIdleTimer(ctx, c.timeout)
	defer idle.Stop()

	u := *reqURL
	req, err := http.NewRequestWithContext(idleCtx, http.MethodGet, u.String(), nil)
	if err != nil {
		return nil, fmt.Errorf("chatwoot: build download request: %w", err)
	}
	req.URL.RawPath = u.RawPath

	for k, vals := range c.headers {
		for _, v := range vals {
			req.Header.Add(k, v)
		}
	}
	if accept != "" {
		req.Header.Set("Accept", accept)
	}
	req.Header.Set("User-Agent", c.userAgent)

	var authSecrets []string
	if c.auth != nil {
		before := req.Header.Clone()
		if authErr := c.auth.Authenticate(idleCtx, req); authErr != nil {
			return nil, &authError{err: authErr}
		}
		authSecrets = extractAuthSecrets(req, before)
	}

	started := c.now()
	httpResp, err := c.httpClient.Do(req) //nolint:bodyclose // closed via drainAndClose
	if err != nil {
		c.logAttempt(idleCtx, http.MethodGet, u.Path, 0, c.now().Sub(started), 1, "")
		return nil, sanitizeURLError(err)
	}
	defer drainAndClose(httpResp.Body)

	reqID := extractRequestID(httpResp.Header)
	rateLimit := parseRateLimit(httpResp.Header)
	respMeta := &Response{
		StatusCode: httpResp.StatusCode,
		Header:     httpResp.Header.Clone(),
		RequestID:  reqID,
		RateLimit:  rateLimit,
	}

	if httpResp.StatusCode < 200 || httpResp.StatusCode >= 300 {
		body, _ := io.ReadAll(io.LimitReader(httpResp.Body, maxErrorBodyBytes))
		c.logAttempt(idleCtx, http.MethodGet, u.Path, httpResp.StatusCode, c.now().Sub(started), 1, reqID)
		apiErr := parseAPIError(httpResp.StatusCode, httpResp.Header, body, reqID, c.now(), authSecrets...)
		apiErr.RateLimit = rateLimit
		return respMeta, apiErr
	}

	stream := &activityReader{rc: httpResp.Body, idle: idle}
	written, copyErr := io.Copy(dst, io.LimitReader(stream, limit+1))
	c.logAttempt(idleCtx, http.MethodGet, u.Path, httpResp.StatusCode, c.now().Sub(started), 1, reqID)
	if copyErr != nil {
		if idle.timedOut() && ctx.Err() == nil {
			return respMeta, fmt.Errorf("chatwoot: download stream idle timeout: %w", context.DeadlineExceeded)
		}
		return respMeta, fmt.Errorf("chatwoot: copy download body: %w", copyErr)
	}
	if written > limit {
		return respMeta, ErrResponseTooLarge
	}
	return respMeta, nil
}
