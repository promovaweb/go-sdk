package mautic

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
	"strings"
	"sync"
	"time"
)

// respTimeZero is a zero time passed to parseAPIError when parsing embedded
// batch item errors that do not carry Retry-After headers.
var respTimeZero time.Time

// UploadInput describes a file uploaded via multipart/form-data.
//
// If Body also implements [io.Closer], the caller remains responsible for
// closing it. If ctx is canceled while an upload is in progress, the upload
// function returns promptly without waiting for a blocked Body.Read to
// unblock; callers must not reuse Body after cancellation.
type UploadInput struct {
	// Filename is the filename reported in Content-Disposition. Control
	// characters (bytes < 0x20 or 0x7f) are rejected.
	Filename string
	// ContentType is the optional MIME media type validated with
	// [mime.ParseMediaType]. Defaults to "application/octet-stream" when empty.
	ContentType string
	// Body provides the file bytes to stream. Must not be nil.
	Body io.Reader
	// Fields holds optional extra multipart form fields (such as "subDir").
	Fields map[string]string
	// IdleTimeout bounds the maximum pause without transferring a byte during
	// the upload. Defaults to the client's [WithTimeout] duration when zero.
	IdleTimeout time.Duration
}

// DownloadOptions configures streaming downloads such as
// [CampaignsService.Export] and [ThemesService.Download].
type DownloadOptions struct {
	// MaxBytes caps the maximum number of bytes written to dst before returning
	// [ErrResponseTooLarge]. Zero uses the client's [WithMaxResponseBytes].
	MaxBytes int64
	// IdleTimeout bounds the maximum pause without receiving a byte during the
	// download. Defaults to the client's [WithTimeout] duration when zero.
	IdleTimeout time.Duration
}

// validateUploadInput checks Filename, ContentType, and Body before any network
// call is attempted, preventing multipart header injection.
func validateUploadInput(in UploadInput) (string, error) {
	if in.Body == nil {
		return "", errors.New("mautic: upload body must not be nil")
	}
	if strings.TrimSpace(in.Filename) == "" || hasControlChars(in.Filename) {
		return "", errors.New("mautic: upload filename must be non-empty and free of control characters")
	}
	ct := strings.TrimSpace(in.ContentType)
	if ct == "" {
		return "application/octet-stream", nil
	}
	if hasControlChars(ct) {
		return "", errors.New("mautic: upload content type must not contain control characters")
	}
	mediaType, params, err := mime.ParseMediaType(ct)
	if err != nil {
		return "", fmt.Errorf("mautic: invalid upload content type: %w", err)
	}
	return mime.FormatMediaType(mediaType, params), nil
}

// hasControlChars reports whether s contains ASCII control bytes (< 0x20 or 0x7f).
func hasControlChars(s string) bool {
	for i := 0; i < len(s); i++ {
		if s[i] < 0x20 || s[i] == 0x7f {
			return true
		}
	}
	return false
}

// idleWatcher cancels its derived context whenever no activity is reported for
// timeout duration.
type idleWatcher struct {
	// cancel cancels the derived request context.
	cancel context.CancelCauseFunc
	// mu guards timer and stopped.
	mu sync.Mutex
	// timer fires when idle duration elapses without reset.
	timer *time.Timer
	// timeout is the idle duration.
	timeout time.Duration
	// stopped prevents resets after Stop.
	stopped bool
}

// newIdleWatcher creates a context derived from parent that cancels with
// [context.DeadlineExceeded] if Touch is not called within timeout.
func newIdleWatcher(parent context.Context, timeout time.Duration) (context.Context, *idleWatcher) {
	ctx, cancel := context.WithCancelCause(parent)
	w := &idleWatcher{
		cancel:  cancel,
		timeout: timeout,
	}
	w.timer = time.AfterFunc(timeout, func() {
		cancel(context.DeadlineExceeded)
	})
	return ctx, w
}

// Touch resets the idle deadline.
func (w *idleWatcher) Touch() {
	w.mu.Lock()
	if !w.stopped {
		w.timer.Reset(w.timeout)
	}
	w.mu.Unlock()
}

// Stop releases the timer and cancels the derived context.
func (w *idleWatcher) Stop() {
	w.mu.Lock()
	w.stopped = true
	w.timer.Stop()
	w.mu.Unlock()
	w.cancel(nil)
}

// idleReader wraps an [io.Reader] and calls watcher.Touch on every byte read.
type idleReader struct {
	// r is the underlying reader.
	r io.Reader
	// watcher is notified whenever n > 0 bytes are read.
	watcher *idleWatcher
}

// Read delegates to r.Read and resets the idle timer when progress is made.
func (ir *idleReader) Read(p []byte) (int, error) {
	n, err := ir.r.Read(p)
	if n > 0 {
		ir.watcher.Touch()
	}
	return n, err
}

// doMultipartUpload streams a multipart/form-data POST request with idle
// timeout, strict header sanitization, no redirects, no automatic retry, and
// [*AcceptedWriteError] on unreadable 2xx responses. Canceling ctx returns
// immediately even if in.Body.Read is blocked.
func (c *Client) doMultipartUpload(
	ctx context.Context,
	pathSegments []string,
	in UploadInput,
	out any,
) (*Response, error) {
	if ctx == nil {
		return nil, errors.New("mautic: context must not be nil")
	}
	if in.IdleTimeout < 0 {
		return nil, errors.New("mautic: upload idle timeout must be positive")
	}
	contentType, err := validateUploadInput(in)
	if err != nil {
		return nil, err
	}
	for k, v := range in.Fields {
		if strings.TrimSpace(k) == "" || hasControlChars(k) || hasControlChars(v) {
			return nil, fmt.Errorf("mautic: invalid upload form field %q", k)
		}
	}

	reqURL, err := buildRequestURL(c.baseURL, pathSegments, nil)
	if err != nil {
		return nil, err
	}

	idleTimeout := in.IdleTimeout
	if idleTimeout == 0 {
		idleTimeout = c.timeout
	}
	reqCtx, watcher := newIdleWatcher(withNoRedirect(ctx), idleTimeout)
	defer watcher.Stop()

	pr, pw := io.Pipe()
	mw := multipart.NewWriter(pw)
	boundaryContentType := mw.FormDataContentType()

	// Unblock net/http's writeLoop immediately with the context cause when the
	// request context or idle watcher cancels, even if in.Body.Read remains blocked.
	stopCancel := context.AfterFunc(reqCtx, func() {
		_ = pw.CloseWithError(context.Cause(reqCtx))
	})
	defer stopCancel()

	// Stream multipart body in a goroutine; on context cancellation, closing pr
	// unblocks any blocked pw.Write, and HTTP client returns promptly without
	// waiting for a stuck in.Body.Read.
	go func() {
		var writeErr error
		defer func() {
			if closeErr := mw.Close(); closeErr != nil && writeErr == nil {
				writeErr = closeErr
			}
			_ = pw.CloseWithError(writeErr)
		}()

		for k, v := range in.Fields {
			if fieldErr := mw.WriteField(k, v); fieldErr != nil {
				writeErr = fieldErr
				return
			}
		}

		h := make(textproto.MIMEHeader)
		h.Set("Content-Disposition", multipart.FileContentDisposition("file", in.Filename))
		h.Set("Content-Type", contentType)
		part, partErr := mw.CreatePart(h)
		if partErr != nil {
			writeErr = partErr
			return
		}
		if _, copyErr := io.Copy(part, &idleReader{r: in.Body, watcher: watcher}); copyErr != nil {
			writeErr = copyErr
		}
	}()

	req, err := c.newRequest(reqCtx, http.MethodPost, reqURL.String(), pr)
	if err != nil {
		_ = pr.Close()
		return nil, fmt.Errorf("mautic: build upload request: %w", err)
	}
	req.URL.RawPath = reqURL.RawPath
	c.applyDefaultHeaders(req, nil, false)
	req.Header.Set("Content-Type", boundaryContentType)

	if c.auth != nil {
		if authErr := c.auth.Authenticate(reqCtx, req); authErr != nil {
			_ = pr.Close()
			return nil, &authError{err: authErr}
		}
	}

	started := c.now()
	httpResp, err := c.httpClient.Do(req) //nolint:bodyclose // closed via drainAndClose
	_ = pr.Close()
	if err != nil {
		c.logAttempt(reqCtx, http.MethodPost, reqURL.Path, 0, c.now().Sub(started), 1, "")
		if cause := context.Cause(reqCtx); cause != nil && errors.Is(err, context.Canceled) {
			return nil, fmt.Errorf("mautic: upload failed: %w", cause)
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
		body, readErr = readLimitedBody(&idleReader{r: httpResp.Body, watcher: watcher}, c.maxResponseBytes)
	}
	reqID := extractRequestID(httpResp.Header)
	c.logAttempt(reqCtx, http.MethodPost, reqURL.Path, httpResp.StatusCode, c.now().Sub(started), 1, reqID)

	respMeta := &Response{
		StatusCode:    httpResp.StatusCode,
		Header:        httpResp.Header.Clone(),
		RequestID:     reqID,
		ServerVersion: strings.TrimSpace(httpResp.Header.Get("Mautic-Version")),
		RateLimit:     parseRateLimit(httpResp.Header),
	}

	if readErr != nil {
		return respMeta, &AcceptedWriteError{StatusCode: respMeta.StatusCode, RequestID: respMeta.RequestID, Err: readErr}
	}
	if failed {
		if httpResp.StatusCode == http.StatusUnauthorized {
			if inv, ok := c.auth.(tokenInvalidator); ok {
				inv.invalidateToken(bearerTokenFromRequest(req))
			}
		}
		apiErr := parseAPIError(httpResp.StatusCode, httpResp.Header, body, reqID, c.now())
		redactAPIError(apiErr, collectRequestSecrets(req, nil)...)
		return respMeta, apiErr
	}
	if out == nil {
		return respMeta, nil
	}
	if len(bytes.TrimSpace(body)) == 0 {
		return respMeta, &AcceptedWriteError{
			StatusCode: respMeta.StatusCode,
			RequestID:  respMeta.RequestID,
			Err:        errors.New("mautic: unexpected empty response body"),
		}
	}
	if err := decodeJSON(bytes.NewReader(body), out); err != nil {
		return respMeta, &AcceptedWriteError{
			StatusCode: respMeta.StatusCode,
			RequestID:  respMeta.RequestID,
			Err:        fmt.Errorf("mautic: decode response body: %w", err),
		}
	}
	return respMeta, nil
}

// doStreamDownload streams a binary GET response into dst using an idle
// timeout that resets on every received byte and a per-call byte limit.
func (c *Client) doStreamDownload(
	ctx context.Context,
	pathSegments []string,
	dst io.Writer,
	opts DownloadOptions,
) (int64, *Response, error) {
	if ctx == nil {
		return 0, nil, errors.New("mautic: context must not be nil")
	}
	if dst == nil {
		return 0, nil, errors.New("mautic: download writer must not be nil")
	}
	if opts.MaxBytes < 0 {
		return 0, nil, errors.New("mautic: download max bytes must be positive")
	}
	if opts.IdleTimeout < 0 {
		return 0, nil, errors.New("mautic: download idle timeout must be positive")
	}

	reqURL, err := buildRequestURL(c.baseURL, pathSegments, nil)
	if err != nil {
		return 0, nil, err
	}

	maxBytes := opts.MaxBytes
	if maxBytes == 0 {
		maxBytes = c.maxResponseBytes
	}
	idleTimeout := opts.IdleTimeout
	if idleTimeout == 0 {
		idleTimeout = c.timeout
	}

	reqCtx, watcher := newIdleWatcher(ctx, idleTimeout)
	defer watcher.Stop()

	req, err := c.newRequest(reqCtx, http.MethodGet, reqURL.String(), nil)
	if err != nil {
		return 0, nil, fmt.Errorf("mautic: build download request: %w", err)
	}
	req.URL.RawPath = reqURL.RawPath
	c.applyDefaultHeaders(req, nil, false)
	req.Header.Set("Accept", "*/*")

	if c.auth != nil {
		if authErr := c.auth.Authenticate(reqCtx, req); authErr != nil {
			return 0, nil, &authError{err: authErr}
		}
	}

	started := c.now()
	httpResp, err := c.httpClient.Do(req) //nolint:bodyclose // closed via drainAndClose
	if err != nil {
		c.logAttempt(reqCtx, http.MethodGet, reqURL.Path, 0, c.now().Sub(started), 1, "")
		if cause := context.Cause(reqCtx); cause != nil && errors.Is(err, context.Canceled) {
			return 0, nil, fmt.Errorf("mautic: download failed: %w", cause)
		}
		return 0, nil, sanitizeURLError(err)
	}
	defer drainAndClose(httpResp.Body)

	reqID := extractRequestID(httpResp.Header)
	respMeta := &Response{
		StatusCode:    httpResp.StatusCode,
		Header:        httpResp.Header.Clone(),
		RequestID:     reqID,
		ServerVersion: strings.TrimSpace(httpResp.Header.Get("Mautic-Version")),
		RateLimit:     parseRateLimit(httpResp.Header),
	}

	if httpResp.StatusCode < 200 || httpResp.StatusCode >= 300 {
		if httpResp.StatusCode == http.StatusUnauthorized {
			if inv, ok := c.auth.(tokenInvalidator); ok {
				inv.invalidateToken(bearerTokenFromRequest(req))
			}
		}
		body, _ := io.ReadAll(io.LimitReader(httpResp.Body, maxErrorBodyBytes))
		c.logAttempt(reqCtx, http.MethodGet, reqURL.Path, httpResp.StatusCode, c.now().Sub(started), 1, reqID)
		apiErr := parseAPIError(httpResp.StatusCode, httpResp.Header, body, reqID, c.now())
		redactAPIError(apiErr, collectRequestSecrets(req, nil)...)
		return 0, respMeta, apiErr
	}

	lr := io.LimitReader(&idleReader{r: httpResp.Body, watcher: watcher}, maxBytes+1)
	written, copyErr := io.Copy(dst, lr)
	c.logAttempt(reqCtx, http.MethodGet, reqURL.Path, httpResp.StatusCode, c.now().Sub(started), 1, reqID)
	if copyErr != nil {
		if cause := context.Cause(reqCtx); cause != nil && errors.Is(copyErr, context.Canceled) {
			return written, respMeta, fmt.Errorf("mautic: download stream failed: %w", cause)
		}
		return written, respMeta, fmt.Errorf("mautic: copy download body: %w", copyErr)
	}
	if written > maxBytes {
		return maxBytes, respMeta, ErrResponseTooLarge
	}
	return written, respMeta, nil
}
