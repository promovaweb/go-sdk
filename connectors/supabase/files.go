package supabase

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

// DownloadOptions configures per-call limits for streaming downloads and
// Edge Function streaming responses.
type DownloadOptions struct {
	// MaxBytes caps the maximum number of bytes read from the stream. When <= 0,
	// the client's configured maxResponseBytes is used.
	MaxBytes int64
}

// MultipartFile describes a file streamed in a multipart/form-data upload such
// as [EdgeFunctionsService.Deploy].
type MultipartFile struct {
	// FieldName is the form field name (for example, "file").
	FieldName string
	// Filename is the filename sent in Content-Disposition. Must not be empty
	// or contain ASCII control characters.
	Filename string
	// ContentType is the optional MIME media type (defaults to
	// "application/octet-stream"). Must be a valid media type without control
	// characters.
	ContentType string
	// Reader streams the file bytes. Callers remain responsible for closing any
	// [io.Closer] reader and must not reuse a reader after context cancellation.
	Reader io.Reader
}

// multipartField is a text form field sent in a multipart/form-data body.
type multipartField struct {
	// name is the form field name.
	name string
	// value is the form field value.
	value string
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
// that transfers at least one byte, while enforcing an optional maxBytes cap.
type activityReader struct {
	// rc is the underlying stream.
	rc io.ReadCloser
	// idle is refreshed whenever n > 0 bytes are read.
	idle *idleTimer
	// maxBytes caps the total bytes read (0 disables the cap).
	maxBytes int64
	// readBytes tracks total bytes returned so far.
	readBytes int64
}

// Read reads from rc, enforces maxBytes, and resets the inactivity timer on progress.
func (a *activityReader) Read(p []byte) (int, error) {
	if a.maxBytes > 0 && a.readBytes >= a.maxBytes {
		var probe [1]byte
		n, err := a.rc.Read(probe[:])
		if n > 0 {
			return 0, ErrResponseTooLarge
		}
		if err != nil {
			return 0, err
		}
		return 0, io.EOF
	}
	if a.maxBytes > 0 {
		rem := a.maxBytes - a.readBytes
		if int64(len(p)) > rem {
			p = p[:rem]
		}
	}
	n, err := a.rc.Read(p)
	if n > 0 {
		a.readBytes += int64(n)
		a.idle.Touch()
	}
	if err != nil && a.idle.timedOut() {
		return n, context.DeadlineExceeded
	}
	return n, err
}

// Close stops the inactivity timer and closes the underlying stream.
func (a *activityReader) Close() error {
	a.idle.Stop()
	return a.rc.Close()
}

// validateMultipartFile validates filename, field name, reader, and optional
// MIME content type before opening any network connection, preventing MIME
// header injection.
func validateMultipartFile(f MultipartFile) (string, error) {
	if strings.TrimSpace(f.FieldName) == "" || hasControlChar(f.FieldName) {
		return "", errors.New("supabase: multipart field name is invalid")
	}
	if strings.TrimSpace(f.Filename) == "" {
		return "", errors.New("supabase: multipart filename must not be empty")
	}
	if hasControlChar(f.Filename) {
		return "", errors.New("supabase: multipart filename must not contain control characters")
	}
	if f.Reader == nil {
		return "", errors.New("supabase: multipart file reader must not be nil")
	}
	rawCT := strings.TrimSpace(f.ContentType)
	if rawCT == "" {
		return "application/octet-stream", nil
	}
	if hasControlChar(rawCT) {
		return "", errors.New("supabase: multipart content type must not contain control characters")
	}
	mediaType, params, err := mime.ParseMediaType(rawCT)
	if err != nil {
		return "", fmt.Errorf("supabase: invalid multipart content type: %w", err)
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
// file contents in memory and decodes the JSON response into out. It never
// retries automatically because writes are not idempotent.
//
// Inactivity during streaming is bounded by t.timeout (renewed on every byte
// transferred) in addition to caller ctx cancellation. If ctx is canceled while
// a file Reader is blocked, doMultipart returns promptly without waiting
// forever for the blocked reader; callers remain responsible for closing any
// io.Closer readers and must not reuse a reader after cancellation.
func (t *transport) doMultipart(
	ctx context.Context,
	method string,
	pathSegments []string,
	query url.Values,
	fields []multipartField,
	files []MultipartFile,
	out any,
) (*Response, error) {
	if ctx == nil {
		return nil, errors.New("supabase: context must not be nil")
	}
	validatedTypes := make([]string, len(files))
	for i, f := range files {
		ct, err := validateMultipartFile(f)
		if err != nil {
			return nil, err
		}
		validatedTypes[i] = ct
	}
	reqURL, err := buildRequestURL(t.baseURL, pathSegments, query)
	if err != nil {
		return nil, err
	}

	idleCtx, idle := newIdleTimer(ctx, t.timeout)
	defer idle.Stop()
	reqCtx := withNoRedirect(idleCtx)

	pr, pw := io.Pipe()
	mw := multipart.NewWriter(pw)
	contentType := mw.FormDataContentType()

	// Close the pipe writer as soon as reqCtx is canceled so HTTP transport
	// returns promptly even if a caller-supplied Reader is blocked forever.
	stopCancel := context.AfterFunc(reqCtx, func() {
		_ = pw.CloseWithError(reqCtx.Err())
	})
	defer stopCancel()

	go func() {
		writeErr := writeMultipartBody(mw, fields, files, validatedTypes, idle)
		closeErr := mw.Close()
		if writeErr != nil {
			_ = pw.CloseWithError(writeErr)
			return
		}
		_ = pw.CloseWithError(closeErr)
	}()

	req, err := http.NewRequestWithContext(reqCtx, method, reqURL.String(), pr)
	if err != nil {
		_ = pr.Close()
		return nil, fmt.Errorf("supabase: build request: %w", err)
	}
	req.URL.RawPath = reqURL.RawPath

	for k, vals := range t.headers {
		for _, v := range vals {
			req.Header.Add(k, v)
		}
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("Content-Type", contentType)
	req.Header.Set("User-Agent", t.userAgent)

	var authSecrets []string
	if t.auth != nil {
		beforeHeader := req.Header.Clone()
		beforeQuery := req.URL.Query()
		if authErr := t.auth.Authenticate(reqCtx, req); authErr != nil {
			_ = pr.Close()
			return nil, &authError{err: authErr}
		}
		authSecrets = extractAuthSecrets(req, beforeHeader, beforeQuery)
	}

	started := t.now()
	httpResp, err := t.httpClient.Do(req) //nolint:bodyclose // closed via drainAndClose
	if err != nil {
		_ = pr.Close()
		t.logAttempt(reqCtx, method, reqURL.Path, 0, t.now().Sub(started), 1, "")
		if idle.timedOut() {
			return nil, fmt.Errorf("supabase: multipart upload idle timeout: %w", context.DeadlineExceeded)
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
		body, readErr = readLimitedBody(httpResp.Body, t.maxResponseBytes)
	}
	duration := t.now().Sub(started)
	reqID := extractRequestID(httpResp.Header)
	t.logAttempt(reqCtx, method, reqURL.Path, httpResp.StatusCode, duration, 1, reqID)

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
		apiErr := parseAPIError(httpResp.StatusCode, httpResp.Header, body, reqID, t.now(), authSecrets...)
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

// writeMultipartBody streams form fields and files into mw, touching idle on
// every chunk copied.
func writeMultipartBody(
	mw *multipart.Writer,
	fields []multipartField,
	files []MultipartFile,
	validatedTypes []string,
	idle *idleTimer,
) error {
	for _, f := range fields {
		if err := mw.WriteField(f.name, f.value); err != nil {
			return err
		}
		idle.Touch()
	}
	buf := make([]byte, 32<<10)
	for i, f := range files {
		h := make(textproto.MIMEHeader)
		h.Set("Content-Disposition", multipart.FileContentDisposition(f.FieldName, f.Filename))
		h.Set("Content-Type", validatedTypes[i])
		part, err := mw.CreatePart(h)
		if err != nil {
			return err
		}
		for {
			n, rerr := f.Reader.Read(buf)
			if n > 0 {
				idle.Touch()
				if _, werr := part.Write(buf[:n]); werr != nil {
					return werr
				}
				idle.Touch()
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

// doStream executes an HTTP request and returns an open [io.ReadCloser]
// protected by an inactivity timer and a per-call byte limit. The caller MUST
// close the returned stream.
func (t *transport) doStream(
	ctx context.Context,
	ro requestOptions,
	opts *DownloadOptions,
) (io.ReadCloser, *Response, error) {
	if ctx == nil {
		return nil, nil, errors.New("supabase: context must not be nil")
	}
	reqURL, err := buildRequestURL(t.baseURL, ro.pathSegments, ro.query)
	if err != nil {
		return nil, nil, err
	}

	var bodyReader io.Reader
	var contentType string
	if ro.streamBody != nil {
		bodyReader = ro.streamBody
		contentType = ro.contentType
	} else if ro.rawBody != nil {
		bodyReader = bytes.NewReader(ro.rawBody)
		contentType = ro.contentType
	} else if ro.body != nil {
		data, bodySecrets, merr := marshalWireJSON(ro.body)
		if merr != nil {
			return nil, nil, fmt.Errorf("supabase: encode request body: %w", merr)
		}
		ro.secrets = append(ro.secrets, bodySecrets...)
		bodyReader = bytes.NewReader(data)
		contentType = "application/json"
	}

	idleCtx, idle := newIdleTimer(ctx, t.timeout)
	reqCtx := idleCtx
	if ro.sideEffecting || isWriteOperation(ro) {
		reqCtx = withNoRedirect(idleCtx)
	}

	req, err := http.NewRequestWithContext(reqCtx, ro.method, reqURL.String(), bodyReader)
	if err != nil {
		idle.Stop()
		return nil, nil, fmt.Errorf("supabase: build request: %w", err)
	}
	req.URL.RawPath = reqURL.RawPath

	for k, vals := range t.headers {
		for _, v := range vals {
			req.Header.Add(k, v)
		}
	}
	if ro.accept != "" {
		req.Header.Set("Accept", ro.accept)
	} else {
		req.Header.Set("Accept", "*/*")
	}
	req.Header.Set("User-Agent", t.userAgent)
	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}
	for k, vals := range ro.headers {
		for _, v := range vals {
			req.Header.Set(k, v)
		}
	}

	var authSecrets []string
	if t.auth != nil {
		beforeHeader := req.Header.Clone()
		beforeQuery := req.URL.Query()
		if authErr := t.auth.Authenticate(reqCtx, req); authErr != nil {
			idle.Stop()
			return nil, nil, &authError{err: authErr}
		}
		authSecrets = extractAuthSecrets(req, beforeHeader, beforeQuery)
	}

	started := t.now()
	httpResp, err := t.httpClient.Do(req) //nolint:bodyclose // caller owns returned ReadCloser
	if err != nil {
		idle.Stop()
		t.logAttempt(reqCtx, ro.method, reqURL.Path, 0, t.now().Sub(started), 1, "")
		if idle.timedOut() {
			return nil, nil, fmt.Errorf("supabase: stream request idle timeout: %w", context.DeadlineExceeded)
		}
		return nil, nil, sanitizeURLError(err)
	}
	duration := t.now().Sub(started)
	reqID := extractRequestID(httpResp.Header)
	t.logAttempt(reqCtx, ro.method, reqURL.Path, httpResp.StatusCode, duration, 1, reqID)

	rateLimit := parseRateLimit(httpResp.Header)
	respMeta := &Response{
		StatusCode: httpResp.StatusCode,
		Header:     httpResp.Header.Clone(),
		RequestID:  reqID,
		RateLimit:  rateLimit,
	}

	if httpResp.StatusCode < 200 || httpResp.StatusCode >= 300 {
		defer drainAndClose(httpResp.Body)
		defer idle.Stop()
		body, _ := io.ReadAll(io.LimitReader(httpResp.Body, maxErrorBodyBytes))
		callSecrets := append(authSecrets, ro.secrets...)
		apiErr := parseAPIError(httpResp.StatusCode, httpResp.Header, body, reqID, t.now(), callSecrets...)
		apiErr.RateLimit = rateLimit
		return nil, respMeta, apiErr
	}

	maxBytes := t.maxResponseBytes
	if opts != nil && opts.MaxBytes > 0 {
		maxBytes = opts.MaxBytes
	}
	idle.Touch()
	stream := &activityReader{
		rc:       httpResp.Body,
		idle:     idle,
		maxBytes: maxBytes,
	}
	return stream, respMeta, nil
}
