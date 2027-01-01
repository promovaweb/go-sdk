package todoist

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
	"sort"
	"strings"
	"sync"
	"time"
)

// FileUpload describes a file to be streamed to a Todoist upload or import
// endpoint.
//
// Reader ownership: the caller remains responsible for closing Reader if it
// implements [io.Closer]. If the request context is canceled while a streaming
// upload is blocked in Reader.Read, the SDK returns promptly without waiting
// for Reader.Read to unblock; callers must not reuse Reader after cancellation.
type FileUpload struct {
	// FileName is the file name sent to Todoist (must not be empty or contain
	// control characters).
	FileName string
	// ContentType is the optional MIME media type (for example, "image/png" or
	// "text/csv"). Defaults to "application/octet-stream" when empty.
	ContentType string
	// Reader supplies the file bytes in a stream. Must not be nil.
	Reader io.Reader
}

// DownloadOptions configures per-call limits for streaming file downloads.
type DownloadOptions struct {
	// MaxBytes caps the number of bytes accepted from the download stream. Zero
	// allows an unbounded stream bounded only by idle timeout and context
	// cancellation.
	MaxBytes int64
}

// DownloadStream wraps a streaming HTTP download response body with idle
// timeout protection and optional per-call byte limit enforcement. Callers
// must call Close when done reading.
type DownloadStream struct {
	// body is the underlying HTTP response body.
	body io.ReadCloser
	// timer cancels the stream context when no bytes are read within
	// idleTimeout.
	timer *idleTimer
	// maxBytes caps total bytes read when positive.
	maxBytes int64
	// readBytes tracks total bytes returned to the caller so far.
	readBytes int64
	// closed guards idempotent Close.
	closed bool
}

// Read reads from the download stream, resetting the inactivity timer on every
// non-zero read and enforcing [DownloadOptions.MaxBytes] when configured.
func (d *DownloadStream) Read(p []byte) (int, error) {
	if d.maxBytes > 0 {
		remaining := d.maxBytes - d.readBytes
		if remaining <= 0 {
			var probe [1]byte
			n, err := d.body.Read(probe[:])
			if n > 0 {
				return 0, ErrResponseTooLarge
			}
			return 0, err
		}
		if int64(len(p)) > remaining {
			p = p[:remaining]
		}
	}
	n, err := d.body.Read(p)
	if n > 0 {
		d.readBytes += int64(n)
		d.timer.reset()
	}
	return n, err
}

// Close releases the underlying HTTP response body and stops the inactivity
// timer.
func (d *DownloadStream) Close() error {
	if d.closed {
		return nil
	}
	d.closed = true
	d.timer.stop()
	return d.body.Close()
}

// idleTimer cancels a context if no activity occurs within timeout.
type idleTimer struct {
	// timeout is the inactivity duration before cancel is invoked.
	timeout time.Duration
	// cancel cancels the associated streaming context.
	cancel context.CancelFunc
	// mu guards timer and stopped.
	mu sync.Mutex
	// timer triggers cancel upon expiration.
	timer *time.Timer
	// stopped prevents resets after stop.
	stopped bool
}

// newIdleTimer creates an [idleTimer] that calls cancel after timeout of
// inactivity.
func newIdleTimer(timeout time.Duration, cancel context.CancelFunc) *idleTimer {
	it := &idleTimer{
		timeout: timeout,
		cancel:  cancel,
	}
	it.timer = time.AfterFunc(timeout, cancel)
	return it
}

// reset postpones expiration by timeout if the timer has not been stopped.
func (it *idleTimer) reset() {
	it.mu.Lock()
	defer it.mu.Unlock()
	if !it.stopped {
		it.timer.Reset(it.timeout)
	}
}

// stop halts the timer and releases its resources.
func (it *idleTimer) stop() {
	it.mu.Lock()
	defer it.mu.Unlock()
	if !it.stopped {
		it.stopped = true
		it.timer.Stop()
	}
}

// validateFileUpload validates f.FileName, f.ContentType (via
// [mime.ParseMediaType]), and f.Reader before starting any network I/O.
func validateFileUpload(f FileUpload) (string, error) {
	if f.Reader == nil {
		return "", errors.New("todoist: upload file reader must not be nil")
	}
	if strings.TrimSpace(f.FileName) == "" {
		return "", errors.New("todoist: upload file name must not be empty")
	}
	if hasControlChar(f.FileName) {
		return "", errors.New("todoist: upload file name must not contain control characters")
	}
	ct := strings.TrimSpace(f.ContentType)
	if ct == "" {
		return "application/octet-stream", nil
	}
	if hasControlChar(ct) {
		return "", errors.New("todoist: upload content type must not contain control characters")
	}
	mediaType, params, err := mime.ParseMediaType(ct)
	if err != nil {
		return "", fmt.Errorf("todoist: invalid upload content type: %w", err)
	}
	return mime.FormatMediaType(mediaType, params), nil
}

// hasControlChar reports whether s contains any ASCII control byte (0x00..0x1f
// or 0x7f).
func hasControlChar(s string) bool {
	for i := 0; i < len(s); i++ {
		if s[i] < 0x20 || s[i] == 0x7f {
			return true
		}
	}
	return false
}

// multipartUploadOptions describes a streaming multipart/form-data upload.
type multipartUploadOptions struct {
	// pathSegments are the URL path segments.
	pathSegments []string
	// query holds optional URL query parameters.
	query url.Values
	// fileField is the multipart form field name for the uploaded file.
	fileField string
	// file is the uploaded file stream and metadata.
	file FileUpload
	// fields holds optional non-file string form fields.
	fields map[string]string
	// fieldOrder optionally fixes form field order for deterministic output.
	fieldOrder []string
}

// writeMultipartBody writes form fields and the streamed file part into mw,
// resetting idle on every write.
func writeMultipartBody(mw *multipart.Writer, opts multipartUploadOptions, contentType string, idle *idleTimer) error {
	keys := make([]string, 0, len(opts.fields))
	for k := range opts.fields {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		if err := mw.WriteField(k, opts.fields[k]); err != nil {
			return err
		}
		idle.reset()
	}

	partHeader := make(textproto.MIMEHeader)
	partHeader.Set("Content-Disposition", multipart.FileContentDisposition(opts.fileField, opts.file.FileName))
	partHeader.Set("Content-Type", contentType)
	part, err := mw.CreatePart(partHeader)
	if err != nil {
		return err
	}

	buf := make([]byte, 32<<10)
	for {
		n, rerr := opts.file.Reader.Read(buf)
		if n > 0 {
			idle.reset()
			if _, werr := part.Write(buf[:n]); werr != nil {
				return werr
			}
			idle.reset()
		}
		if rerr != nil {
			if errors.Is(rerr, io.EOF) {
				break
			}
			return rerr
		}
	}
	return mw.Close()
}

// doMultipartUpload streams a multipart/form-data POST request with an
// inactivity timeout that resets on every byte copied. If ctx is canceled while
// file.Reader is blocked, doMultipartUpload closes the pipe and returns
// promptly without deadlocking on the background writer goroutine.
func (c *Client) doMultipartUpload(ctx context.Context, opts multipartUploadOptions, out any) (*Response, error) {
	if ctx == nil {
		return nil, errors.New("todoist: context must not be nil")
	}
	contentType, err := validateFileUpload(opts.file)
	if err != nil {
		return nil, err
	}
	reqURL, err := buildRequestURL(c.baseURL, opts.pathSegments, opts.query)
	if err != nil {
		return nil, err
	}

	streamCtx, cancel := context.WithCancel(withNoRedirect(ctx))
	idle := newIdleTimer(c.idleTimeout, cancel)
	defer func() {
		idle.stop()
		cancel()
	}()

	pr, pw := io.Pipe()
	mw := multipart.NewWriter(pw)
	boundaryContentType := mw.FormDataContentType()

	// Unblock net/http's writeLoop immediately when streamCtx is canceled or
	// expires due to inactivity, even if opts.file.Reader.Read remains blocked.
	stopCancel := context.AfterFunc(streamCtx, func() {
		_ = pr.CloseWithError(streamCtx.Err())
	})
	defer stopCancel()

	req, _ := http.NewRequestWithContext(streamCtx, http.MethodPost, reqURL.String(), pr)
	req.URL.RawPath = reqURL.RawPath
	for k, vals := range c.headers {
		for _, v := range vals {
			req.Header.Add(k, v)
		}
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", c.userAgent)
	req.Header.Set("Content-Type", boundaryContentType)

	if c.auth != nil {
		if authErr := c.auth.Authenticate(streamCtx, req); authErr != nil {
			_ = pr.Close()
			return nil, &authError{err: authErr}
		}
	}

	// Stream multipart parts in a background goroutine after authentication
	// succeeds. If streamCtx is canceled while opts.file.Reader.Read blocks,
	// closing pr unblocks the HTTP client immediately without waiting on it.
	writerDone := make(chan struct{})
	go func() {
		defer close(writerDone)
		if werr := writeMultipartBody(mw, opts, contentType, idle); werr != nil {
			_ = pw.CloseWithError(werr)
			return
		}
		_ = pw.Close()
	}()

	secrets := collectRequestSecrets(req, nil)
	started := c.now()
	httpResp, err := c.httpClient.Do(req) //nolint:bodyclose // closed via drainAndClose
	if err != nil {
		_ = pr.Close()
		if streamCtx.Err() == nil {
			<-writerDone
		}
		c.logAttempt(streamCtx, http.MethodPost, reqURL.Path, 0, c.now().Sub(started), 1, "")
		if ctx.Err() != nil {
			return nil, fmt.Errorf("todoist: upload canceled: %w", ctx.Err())
		}
		return nil, sanitizeURLError(err)
	}
	defer drainAndClose(httpResp.Body)

	return c.finishUploadResponse(streamCtx, reqURL.Path, started, httpResp, secrets, out)
}

// doRawUpload streams a raw binary POST body with Content-Type and X-File-Name
// headers using an inactivity timeout that resets on every byte transferred.
func (c *Client) doRawUpload(ctx context.Context, pathSegments []string, file FileUpload, out any) (*Response, error) {
	if ctx == nil {
		return nil, errors.New("todoist: context must not be nil")
	}
	contentType, err := validateFileUpload(file)
	if err != nil {
		return nil, err
	}
	reqURL, err := buildRequestURL(c.baseURL, pathSegments, nil)
	if err != nil {
		return nil, err
	}

	streamCtx, cancel := context.WithCancel(withNoRedirect(ctx))
	idle := newIdleTimer(c.idleTimeout, cancel)
	defer func() {
		idle.stop()
		cancel()
	}()

	pr, pw := io.Pipe()
	// Unblock net/http's writeLoop immediately when streamCtx is canceled or
	// expires due to inactivity, even if file.Reader.Read remains blocked.
	stopCancel := context.AfterFunc(streamCtx, func() {
		_ = pr.CloseWithError(streamCtx.Err())
	})
	defer stopCancel()

	req, _ := http.NewRequestWithContext(streamCtx, http.MethodPost, reqURL.String(), pr)
	req.URL.RawPath = reqURL.RawPath
	for k, vals := range c.headers {
		for _, v := range vals {
			req.Header.Add(k, v)
		}
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", c.userAgent)
	req.Header.Set("Content-Type", contentType)
	req.Header.Set("X-File-Name", file.FileName)

	if c.auth != nil {
		if authErr := c.auth.Authenticate(streamCtx, req); authErr != nil {
			_ = pr.Close()
			return nil, &authError{err: authErr}
		}
	}

	writerDone := make(chan struct{})
	go func() {
		defer close(writerDone)
		_, copyErr := io.Copy(pw, &idleResetReader{r: file.Reader, idle: idle})
		_ = pw.CloseWithError(copyErr)
	}()

	secrets := collectRequestSecrets(req, nil)
	started := c.now()
	httpResp, err := c.httpClient.Do(req) //nolint:bodyclose // closed via drainAndClose
	if err != nil {
		_ = pr.Close()
		if streamCtx.Err() == nil {
			<-writerDone
		}
		c.logAttempt(streamCtx, http.MethodPost, reqURL.Path, 0, c.now().Sub(started), 1, "")
		if ctx.Err() != nil {
			return nil, fmt.Errorf("todoist: upload canceled: %w", ctx.Err())
		}
		return nil, sanitizeURLError(err)
	}
	defer drainAndClose(httpResp.Body)

	return c.finishUploadResponse(streamCtx, reqURL.Path, started, httpResp, secrets, out)
}

// idleResetReader resets idle whenever bytes are read from r.
type idleResetReader struct {
	// r is the underlying reader.
	r io.Reader
	// idle is reset on every non-zero read.
	idle *idleTimer
}

// Read delegates to r.Read and resets the idle timer on progress.
func (ir *idleResetReader) Read(p []byte) (int, error) {
	n, err := ir.r.Read(p)
	if n > 0 {
		ir.idle.reset()
	}
	return n, err
}

// finishUploadResponse parses an upload HTTP response with size limits, secret
// redaction, and [ErrWriteResponseUnreadable] protection.
func (c *Client) finishUploadResponse(
	ctx context.Context,
	path string,
	started time.Time,
	httpResp *http.Response,
	secrets []string,
	out any,
) (*Response, error) {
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
	c.logAttempt(ctx, http.MethodPost, path, httpResp.StatusCode, duration, 1, reqID)

	rateLimit := parseRateLimit(httpResp.Header)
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
		apiErr := buildAPIError(httpResp.StatusCode, httpResp.Header, body, reqID, c.now(), secrets)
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

// doStreamDownload performs a streaming GET download protected by an
// inactivity timeout and optional per-call MaxBytes limit.
func (c *Client) doStreamDownload(
	ctx context.Context,
	pathSegments []string,
	query url.Values,
	accept string,
	opts DownloadOptions,
) (*DownloadStream, *Response, error) {
	if ctx == nil {
		return nil, nil, errors.New("todoist: context must not be nil")
	}
	if opts.MaxBytes < 0 {
		return nil, nil, errors.New("todoist: download max bytes must be non-negative")
	}
	reqURL, err := buildRequestURL(c.baseURL, pathSegments, query)
	if err != nil {
		return nil, nil, err
	}

	streamCtx, cancel := context.WithCancel(ctx)
	idle := newIdleTimer(c.idleTimeout, cancel)

	req, _ := http.NewRequestWithContext(streamCtx, http.MethodGet, reqURL.String(), nil)
	req.URL.RawPath = reqURL.RawPath
	for k, vals := range c.headers {
		for _, v := range vals {
			req.Header.Add(k, v)
		}
	}
	if accept != "" {
		req.Header.Set("Accept", accept)
	}
	req.Header.Set("User-Agent", c.userAgent)

	if c.auth != nil {
		if authErr := c.auth.Authenticate(streamCtx, req); authErr != nil {
			idle.stop()
			cancel()
			return nil, nil, &authError{err: authErr}
		}
	}

	secrets := collectRequestSecrets(req, nil)
	started := c.now()
	httpResp, err := c.httpClient.Do(req) //nolint:bodyclose // caller closes returned DownloadStream
	if err != nil {
		idle.stop()
		cancel()
		c.logAttempt(streamCtx, http.MethodGet, reqURL.Path, 0, c.now().Sub(started), 1, "")
		return nil, nil, sanitizeURLError(err)
	}

	duration := c.now().Sub(started)
	reqID := extractRequestID(httpResp.Header)
	c.logAttempt(streamCtx, http.MethodGet, reqURL.Path, httpResp.StatusCode, duration, 1, reqID)

	rateLimit := parseRateLimit(httpResp.Header)
	respMeta := &Response{
		StatusCode: httpResp.StatusCode,
		Header:     httpResp.Header.Clone(),
		RequestID:  reqID,
		RateLimit:  rateLimit,
	}

	if httpResp.StatusCode < 200 || httpResp.StatusCode >= 300 {
		body, _ := io.ReadAll(io.LimitReader(httpResp.Body, maxErrorBodyBytes))
		drainAndClose(httpResp.Body)
		idle.stop()
		cancel()
		apiErr := buildAPIError(httpResp.StatusCode, httpResp.Header, body, reqID, c.now(), secrets)
		apiErr.RateLimit = rateLimit
		return nil, respMeta, apiErr
	}

	idle.reset()
	stream := &DownloadStream{
		body:     httpResp.Body,
		timer:    idle,
		maxBytes: opts.MaxBytes,
	}
	return stream, respMeta, nil
}
