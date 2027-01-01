package brevo

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime"
	"mime/multipart"
	"net/http"
	"net/textproto"
	"net/url"
	"reflect"
	"strconv"
	"strings"
	"sync"
	"time"
)

// rawMessageType is the cached reflect.Type of [json.RawMessage].
var rawMessageType = reflect.TypeFor[json.RawMessage]()

// jsonEscapeInner returns the JSON-escaped inner representation of s (without
// surrounding quotes) when it differs from s, so secrets and personal data
// echoed inside JSON error strings are also redacted.
func jsonEscapeInner(s string) string {
	b, _ := json.Marshal(s)
	inner := string(b[1 : len(b)-1])
	if inner == s {
		return ""
	}
	return inner
}

// isOpenMapFieldName reports whether a Go field or JSON key name holds a
// free-form map whose string and numeric values (of length >= 3) must be
// redacted if echoed back by the server in an error response.
func isOpenMapFieldName(name string) bool {
	switch strings.ToLower(strings.TrimSpace(name)) {
	case "attributes", "params", "contact_properties", "event_properties",
		"customdata", "custom_data", "metainfo", "meta_info", "metadata",
		"properties", "jsonbody", "filebody", "values", "fields", "extra":
		return true
	default:
		return false
	}
}

// isPIIFieldName reports whether a Go field or JSON key name holds personal or
// message content that must not leak into error messages.
func isPIIFieldName(name string) bool {
	lower := strings.ToLower(strings.TrimSpace(name))
	switch lower {
	case "email", "emails", "replyto", "reply_to", "phone", "sms", "whatsapp",
		"landline", "name", "firstname", "first_name", "lastname", "last_name",
		"fullname", "full_name", "extid", "ext_id", "subject", "htmlcontent",
		"html_content", "textcontent", "text_content", "content", "message",
		"body", "text", "recipient", "recipients", "sender", "address",
		"document", "cpf", "cnpj", "contactnumbers", "contact_numbers",
		"filebody", "fileurl", "jsonbody":
		return true
	}
	for _, sub := range []string{"email", "phone", "whatsapp", "firstname", "lastname", "htmlcontent", "textcontent", "extid", "ext_id"} {
		if strings.Contains(lower, sub) {
			return true
		}
	}
	return false
}

// marshalRequestBody encodes v as JSON for transmission to the Brevo API and
// returns all sensitive credentials (Secrets) and personal/open-map values
// found in v so they can be scrubbed if echoed by the server in an error
// response. It preserves all caller types and delegates encoding to
// [json.Marshal] on a copy where only [Secret] values have their unexported
// wire flag enabled, leaving the caller's value untouched.
func marshalRequestBody(v any) ([]byte, []string, []string, error) {
	if v == nil {
		return nil, nil, nil, nil
	}
	rv := reflect.ValueOf(v)
	var secrets, pii []string
	active := make(map[visitKey]bool)
	cloned, changed, err := cloneForWire(rv, active, &secrets)
	if err != nil {
		return nil, nil, nil, err
	}
	collectPII(rv, "", false, &pii)
	if !changed {
		b, mErr := json.Marshal(v)
		return b, secrets, pii, mErr
	}
	b, mErr := json.Marshal(cloned.Interface())
	return b, secrets, pii, mErr
}

// collectPII walks rv to record personal data and open-map strings and numbers
// (length >= 3) into *pii. When insideOpenMap is true, every nested string and
// number at any depth is collected into *pii.
func collectPII(rv reflect.Value, fieldName string, insideOpenMap bool, pii *[]string) {
	if rv.Type() == secretType {
		return
	}
	capture := insideOpenMap || isPIIFieldName(fieldName)
	if rv.Type() == rawMessageType {
		if raw := rv.Interface().(json.RawMessage); len(raw) > 0 && capture {
			var decoded any
			if json.Unmarshal(raw, &decoded) == nil && decoded != nil {
				collectPII(reflect.ValueOf(decoded), fieldName, true, pii)
			}
		}
		return
	}
	switch rv.Kind() {
	case reflect.Pointer, reflect.Interface:
		if rv.IsNil() {
			return
		}
		collectPII(rv.Elem(), fieldName, insideOpenMap, pii)
	case reflect.String:
		if capture {
			if s := strings.TrimSpace(rv.String()); len(s) >= minRedactedPIILen {
				*pii = append(*pii, s)
			}
		}
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		if capture {
			if s := strconv.FormatInt(rv.Int(), 10); len(s) >= minRedactedPIILen {
				*pii = append(*pii, s)
			}
		}
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		if capture {
			if s := strconv.FormatUint(rv.Uint(), 10); len(s) >= minRedactedPIILen {
				*pii = append(*pii, s)
			}
		}
	case reflect.Float32, reflect.Float64:
		if capture {
			if s := strconv.FormatFloat(rv.Float(), 'f', -1, 64); len(s) >= minRedactedPIILen {
				*pii = append(*pii, s)
			}
		}
	case reflect.Slice, reflect.Array:
		for i := range rv.Len() {
			collectPII(rv.Index(i), fieldName, insideOpenMap, pii)
		}
	case reflect.Map:
		childOpen := insideOpenMap || isOpenMapFieldName(fieldName)
		iter := rv.MapRange()
		for iter.Next() {
			keyName := fieldName
			if iter.Key().Kind() == reflect.String {
				keyName = iter.Key().String()
			}
			collectPII(iter.Value(), keyName, childOpen, pii)
		}
	case reflect.Struct:
		rt := rv.Type()
		for i := range rt.NumField() {
			sf := rt.Field(i)
			if !sf.IsExported() {
				continue
			}
			jsonName, _, _ := strings.Cut(sf.Tag.Get("json"), ",")
			name := sf.Name
			if jsonName != "" && jsonName != "-" {
				name = jsonName
			}
			childOpen := insideOpenMap || isOpenMapFieldName(name)
			collectPII(rv.Field(i), name, childOpen, pii)
		}
	}
}

// collectPathQueryPII extracts personal identifiers (emails, phone numbers,
// names) from path segments and query parameters so they are redacted if
// echoed in an API error response.
func collectPathQueryPII(pathSegments []string, query url.Values) []string {
	var out []string
	for _, seg := range pathSegments {
		if strings.Contains(seg, "@") || (len(seg) >= minRedactedPIILen && strings.HasPrefix(seg, "+")) {
			out = append(out, seg)
		}
	}
	for k, vals := range query {
		if !isPIIFieldName(k) {
			continue
		}
		for _, v := range vals {
			if len(v) >= minRedactedPIILen {
				out = append(out, v)
			}
		}
	}
	return out
}

// idleTimeoutCancel cancels a context if no activity is signaled within idle.
type idleTimeoutCancel struct {
	// cancel terminates the derived context.
	cancel context.CancelFunc
	// mu guards timer and stopped against concurrent Touch and Stop calls.
	mu sync.Mutex
	// timer fires when idle duration elapses without a reset.
	timer *time.Timer
	// idle is the inactivity timeout duration.
	idle time.Duration
	// stopped prevents Touch from re-arming timer after Stop.
	stopped bool
}

// newIdleTimeoutContext returns a context that is canceled after idle elapses
// without calling Touch, along with the controller.
func newIdleTimeoutContext(parent context.Context, idle time.Duration) (context.Context, *idleTimeoutCancel) {
	ctx, cancel := context.WithCancel(parent)
	ctrl := &idleTimeoutCancel{
		cancel: cancel,
		idle:   idle,
	}
	ctrl.timer = time.AfterFunc(idle, cancel)
	return ctx, ctrl
}

// Touch resets the idle timer to fire idle duration from now.
func (c *idleTimeoutCancel) Touch() {
	c.mu.Lock()
	if !c.stopped {
		c.timer.Reset(c.idle)
	}
	c.mu.Unlock()
}

// Stop releases the timer and cancels the derived context.
func (c *idleTimeoutCancel) Stop() {
	c.mu.Lock()
	c.stopped = true
	c.timer.Stop()
	c.mu.Unlock()
	c.cancel()
}

// activityReader wraps an io.Reader and calls touch after every non-zero Read.
type activityReader struct {
	// r is the underlying reader.
	r io.Reader
	// touch resets the idle timeout.
	touch func()
}

// Read delegates to r and touches the idle timer when bytes are read.
func (a *activityReader) Read(p []byte) (int, error) {
	n, err := a.r.Read(p)
	if n > 0 && a.touch != nil {
		a.touch()
	}
	return n, err
}

// validateUploadFile checks that file is non-nil, has a valid filename and
// Body, and validates ContentType with [mime.ParseMediaType] while rejecting
// all ASCII control characters to prevent multipart header injection.
func validateUploadFile(file UploadFile) (string, error) {
	if file.Body == nil {
		return "", errors.New("brevo: upload file body must not be nil")
	}
	if strings.TrimSpace(file.Filename) == "" || hasControlChar(file.Filename) {
		return "", errors.New("brevo: invalid upload filename")
	}
	ct := strings.TrimSpace(file.ContentType)
	if ct == "" {
		return "application/octet-stream", nil
	}
	if hasControlChar(ct) {
		return "", errors.New("brevo: invalid upload content type")
	}
	mediaType, params, err := mime.ParseMediaType(ct)
	if err != nil {
		return "", fmt.Errorf("brevo: invalid upload content type: %w", err)
	}
	return mime.FormatMediaType(mediaType, params), nil
}

// hasControlChar reports whether s contains any ASCII control byte (< 0x20 or
// 0x7f), including CR and LF.
func hasControlChar(s string) bool {
	for i := 0; i < len(s); i++ {
		if s[i] < 0x20 || s[i] == 0x7f {
			return true
		}
	}
	return false
}

// doMultipart streams a multipart/form-data POST request without retries or
// redirects, using an idle timeout that resets on every transferred chunk and
// returning promptly when ctx is canceled even if file.Body blocks.
func (c *Client) doMultipart(
	ctx context.Context,
	pathSegments []string,
	fields map[string]string,
	file UploadFile,
	out any,
) (*Response, error) {
	if ctx == nil {
		return nil, errors.New("brevo: context must not be nil")
	}
	contentType, err := validateUploadFile(file)
	if err != nil {
		return nil, err
	}
	reqURL, err := buildRequestURL(c.baseURL, pathSegments, nil)
	if err != nil {
		return nil, err
	}

	reqCtx, idle := newIdleTimeoutContext(withNoRedirect(ctx), c.timeout)
	defer idle.Stop()

	pr, pw := io.Pipe()
	mw := multipart.NewWriter(pw)
	formContentType := mw.FormDataContentType()

	// Close the read side of the pipe with the context error as soon as reqCtx
	// is canceled or hits the idle timeout, so http.Transport's writeLoop
	// unblocks immediately even when file.Body never returns from Read.
	stopCancel := context.AfterFunc(reqCtx, func() {
		_ = pr.CloseWithError(reqCtx.Err())
	})
	defer stopCancel()

	go func() {
		var werr error
		defer func() {
			_ = mw.Close()
			_ = pw.CloseWithError(werr)
		}()
		for k, v := range fields {
			_ = mw.WriteField(k, v)
		}
		h := make(textproto.MIMEHeader)
		h.Set("Content-Disposition", multipart.FileContentDisposition("file", file.Filename))
		h.Set("Content-Type", contentType)
		part, err := mw.CreatePart(h)
		if err != nil {
			werr = err
			return
		}
		_, werr = io.Copy(part, &activityReader{r: file.Body, touch: idle.Touch})
	}()

	req, _ := http.NewRequestWithContext(reqCtx, http.MethodPost, reqURL.String(), pr)
	req.URL.RawPath = reqURL.RawPath
	for k, vals := range c.headers {
		for _, v := range vals {
			req.Header.Add(k, v)
		}
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", c.userAgent)
	req.Header.Set("Content-Type", formContentType)

	var authSecrets []string
	if c.auth != nil {
		beforeHeader := req.Header.Clone()
		beforeQuery := req.URL.Query()
		if authErr := c.auth.Authenticate(reqCtx, req); authErr != nil {
			_ = pr.Close()
			return nil, &authError{err: authErr}
		}
		authSecrets = extractAuthSecrets(req, beforeHeader, beforeQuery)
	}

	started := c.now()
	httpResp, doErr := c.httpClient.Do(req) //nolint:bodyclose // closed via drainAndClose
	_ = pr.Close()
	if doErr != nil {
		c.logAttempt(reqCtx, http.MethodPost, reqURL.Path, 0, c.now().Sub(started), 1, "")
		return nil, sanitizeURLError(doErr)
	}
	defer drainAndClose(httpResp.Body)

	failed := httpResp.StatusCode < 200 || httpResp.StatusCode >= 300
	var body []byte
	var readErr error
	if failed {
		body, _ = io.ReadAll(io.LimitReader(httpResp.Body, maxErrorBodyBytes))
	} else {
		body, readErr = readLimitedBody(&activityReader{r: httpResp.Body, touch: idle.Touch}, c.maxResponseBytes)
	}
	reqID := extractRequestID(httpResp.Header)
	c.logAttempt(reqCtx, http.MethodPost, reqURL.Path, httpResp.StatusCode, c.now().Sub(started), 1, reqID)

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
		apiErr := parseAPIError(httpResp.StatusCode, httpResp.Header, body, reqID, c.now(), authSecrets...)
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

// doDownload streams a binary GET response into dst with an idle timeout that
// resets on every chunk read and a per-call maximum byte limit.
func (c *Client) doDownload(
	ctx context.Context,
	pathSegments []string,
	opts *DownloadOptions,
	dst io.Writer,
) (*Response, error) {
	if ctx == nil {
		return nil, errors.New("brevo: context must not be nil")
	}
	if dst == nil {
		return nil, errors.New("brevo: download writer must not be nil")
	}
	limit := c.maxResponseBytes
	if opts != nil && opts.MaxBytes > 0 {
		limit = opts.MaxBytes
	}
	reqURL, err := buildRequestURL(c.baseURL, pathSegments, nil)
	if err != nil {
		return nil, err
	}

	reqCtx, idle := newIdleTimeoutContext(ctx, c.timeout)
	defer idle.Stop()

	req, _ := http.NewRequestWithContext(reqCtx, http.MethodGet, reqURL.String(), nil)
	req.URL.RawPath = reqURL.RawPath
	for k, vals := range c.headers {
		for _, v := range vals {
			req.Header.Add(k, v)
		}
	}
	req.Header.Set("User-Agent", c.userAgent)

	var authSecrets []string
	if c.auth != nil {
		beforeHeader := req.Header.Clone()
		beforeQuery := req.URL.Query()
		if authErr := c.auth.Authenticate(reqCtx, req); authErr != nil {
			return nil, &authError{err: authErr}
		}
		authSecrets = extractAuthSecrets(req, beforeHeader, beforeQuery)
	}

	started := c.now()
	httpResp, doErr := c.httpClient.Do(req) //nolint:bodyclose // closed via drainAndClose
	if doErr != nil {
		c.logAttempt(reqCtx, http.MethodGet, reqURL.Path, 0, c.now().Sub(started), 1, "")
		return nil, sanitizeURLError(doErr)
	}
	defer drainAndClose(httpResp.Body)

	reqID := extractRequestID(httpResp.Header)
	c.logAttempt(reqCtx, http.MethodGet, reqURL.Path, httpResp.StatusCode, c.now().Sub(started), 1, reqID)

	rateLimit := parseRateLimit(httpResp.Header)
	respMeta := &Response{
		StatusCode: httpResp.StatusCode,
		Header:     httpResp.Header.Clone(),
		RequestID:  reqID,
		RateLimit:  rateLimit,
	}

	if httpResp.StatusCode < 200 || httpResp.StatusCode >= 300 {
		body, _ := io.ReadAll(io.LimitReader(httpResp.Body, maxErrorBodyBytes))
		apiErr := parseAPIError(httpResp.StatusCode, httpResp.Header, body, reqID, c.now(), authSecrets...)
		apiErr.RateLimit = rateLimit
		return respMeta, apiErr
	}

	ar := &activityReader{r: httpResp.Body, touch: idle.Touch}
	n, copyErr := io.Copy(dst, io.LimitReader(ar, limit+1))
	if copyErr != nil {
		return respMeta, fmt.Errorf("brevo: download response body: %w", copyErr)
	}
	if n > limit {
		return respMeta, ErrResponseTooLarge
	}
	return respMeta, nil
}
