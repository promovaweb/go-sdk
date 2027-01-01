package n8n

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// WebhooksService triggers n8n Webhook nodes on production (/webhook/{path}),
// test (/webhook-test/{path}), and Wait-node (/webhook-waiting/{executionId})
// endpoints.
//
// Webhook calls NEVER send the client's Public API key (X-N8N-API-KEY) or
// default Public API headers; each call uses its own [WebhookAuth]. Webhook
// calls trigger workflow executions and are NEVER retried automatically.
type WebhooksService struct {
	// client is the owning SDK client.
	client *Client
}

// WebhookAuth configures per-call authentication for an n8n Webhook node.
// Use [WebhookAuthNone], [WebhookAuthBasic], [WebhookAuthHeader], or
// [WebhookAuthBearer].
type WebhookAuth struct {
	// apply attaches credentials to req.
	apply func(req *http.Request) error
}

// WebhookAuthNone leaves the webhook request unauthenticated (matching a
// Webhook node with Authentication = None).
func WebhookAuthNone() WebhookAuth {
	return WebhookAuth{}
}

// WebhookAuthBasic authenticates a webhook call with HTTP Basic Auth.
func WebhookAuthBasic(username string, password Secret) WebhookAuth {
	return WebhookAuth{
		apply: func(req *http.Request) error {
			if username == "" && password.IsZero() {
				return errors.New("n8n: webhook basic auth credentials are empty")
			}
			req.SetBasicAuth(username, password.Reveal())
			return nil
		},
	}
}

// WebhookAuthHeader authenticates a webhook call using a custom header name
// and [Secret] value (matching n8n Webhook Header Auth).
func WebhookAuthHeader(name string, value Secret) WebhookAuth {
	return WebhookAuth{
		apply: func(req *http.Request) error {
			if !isValidHeaderName(name) {
				return fmt.Errorf("n8n: invalid webhook auth header name %q", name)
			}
			if value.IsZero() {
				return errors.New("n8n: webhook auth header value is empty")
			}
			req.Header.Set(name, value.Reveal())
			return nil
		},
	}
}

// WebhookAuthBearer authenticates a webhook call with "Authorization: Bearer
// <token>" (matching n8n Webhook JWT Auth or n8n User Auth).
func WebhookAuthBearer(token Secret) WebhookAuth {
	return WebhookAuth{
		apply: func(req *http.Request) error {
			if token.IsZero() {
				return errors.New("n8n: webhook bearer token is empty")
			}
			req.Header.Set("Authorization", "Bearer "+token.Reveal())
			return nil
		},
	}
}

// WebhookRequest configures an outbound call to an n8n Webhook node.
// Set at most one of JSON, Form, RawBody, or MultipartFields/MultipartFiles.
type WebhookRequest struct {
	// Method is the HTTP method to send (defaults to POST when empty).
	Method string
	// Query holds optional URL query parameters.
	Query url.Values
	// Headers holds optional custom HTTP headers for this webhook call.
	Headers http.Header
	// Auth configures per-call webhook authentication (never uses X-N8N-API-KEY).
	Auth WebhookAuth
	// JSON marshals a Go value as an application/json request body.
	JSON any
	// Form encodes form fields as application/x-www-form-urlencoded.
	Form url.Values
	// RawBody sends raw bytes with RawContentType (default application/octet-stream).
	RawBody []byte
	// RawContentType sets the Content-Type header when RawBody is used.
	RawContentType string
	// MultipartFields holds text form fields for multipart/form-data requests.
	MultipartFields map[string]string
	// MultipartFiles holds streamed file attachments for multipart/form-data requests.
	MultipartFiles []MultipartFile
	// MaxResponseBytes caps the buffered response body size in [WebhooksService.Call],
	// [WebhooksService.CallTest], and [WebhooksService.CallWaiting] (defaults to
	// the client's maxResponseBytes).
	MaxResponseBytes int64
	// IdleTimeout sets the per-read inactivity timeout for streaming uploads and
	// responses (defaults to 30s).
	IdleTimeout time.Duration
}

// WebhookResponse holds the buffered response returned by an n8n Webhook node
// (JSON, text, or binary).
type WebhookResponse struct {
	// StatusCode is the HTTP status code returned by the webhook.
	StatusCode int
	// Header is a cloned copy of the response HTTP headers.
	Header http.Header
	// ContentType is the response Content-Type header value.
	ContentType string
	// Body holds the raw response bytes (JSON, text, or binary).
	Body []byte
}

// Text returns the response body as a string.
func (r *WebhookResponse) Text() string {
	if r == nil {
		return ""
	}
	return string(r.Body)
}

// DecodeJSON decodes the webhook response body as JSON into dst.
func (r *WebhookResponse) DecodeJSON(dst any) error {
	if r == nil || len(bytes.TrimSpace(r.Body)) == 0 {
		return errors.New("n8n: webhook response body is empty")
	}
	return decodeJSON(bytes.NewReader(r.Body), dst)
}

// WebhookStream holds a live streaming response returned by
// [WebhooksService.CallRaw], [WebhooksService.CallTestRaw], or
// [WebhooksService.CallWaitingRaw]. Callers MUST close Body when done.
type WebhookStream struct {
	// StatusCode is the HTTP status code returned by the webhook.
	StatusCode int
	// Header is a cloned copy of the response HTTP headers.
	Header http.Header
	// ContentType is the response Content-Type header value.
	ContentType string
	// Body streams the response bytes with the configured inactivity timeout.
	Body io.ReadCloser
}

// Close closes the underlying stream body.
func (s *WebhookStream) Close() error {
	if s == nil || s.Body == nil {
		return nil
	}
	return s.Body.Close()
}

// webhookTestNotRegisteredError wraps an [*APIError] with
// [ErrWebhookNotRegistered] for HTTP 404 responses on /webhook-test/....
type webhookTestNotRegisteredError struct {
	// apiErr is the underlying 404 API error.
	apiErr *APIError
}

// Error implements the error interface.
func (e *webhookTestNotRegisteredError) Error() string {
	return fmt.Sprintf("%s (%s)", ErrWebhookNotRegistered.Error(), e.apiErr.Error())
}

// Unwrap allows [errors.Is] and [errors.As] to match both
// [ErrWebhookNotRegistered] and the underlying [*APIError] (including
// [ErrNotFound]).
func (e *webhookTestNotRegisteredError) Unwrap() []error {
	return []error{ErrWebhookNotRegistered, e.apiErr}
}

// Call triggers a production webhook at <webhookBaseURL>/<webhookPath>/<path>.
// Because this executes a workflow, it is never retried automatically and
// never sends X-N8N-API-KEY.
func (s *WebhooksService) Call(ctx context.Context, path string, in WebhookRequest) (*WebhookResponse, error) {
	return s.callBuffered(ctx, s.client.webhookPath, path, in, false)
}

// CallProduction is an alias for [WebhooksService.Call].
func (s *WebhooksService) CallProduction(ctx context.Context, path string, in WebhookRequest) (*WebhookResponse, error) {
	return s.Call(ctx, path, in)
}

// CallTest triggers a test webhook at <webhookBaseURL>/<webhookTestPath>/<path>.
// If the n8n editor is not actively listening for a test event (roughly a 120s
// window), n8n returns HTTP 404 and CallTest returns an error matching both
// [ErrWebhookNotRegistered] and [ErrNotFound]. Never retried automatically and
// never sends X-N8N-API-KEY.
func (s *WebhooksService) CallTest(ctx context.Context, path string, in WebhookRequest) (*WebhookResponse, error) {
	return s.callBuffered(ctx, s.client.webhookTestPath, path, in, true)
}

// CallWaiting resumes a Wait node webhook at
// <webhookBaseURL>/<webhookWaitingPath>/<executionID>. Never retried
// automatically and never sends X-N8N-API-KEY.
func (s *WebhooksService) CallWaiting(ctx context.Context, executionID string, in WebhookRequest) (*WebhookResponse, error) {
	return s.callBuffered(ctx, s.client.webhookWaitingPath, executionID, in, false)
}

// CallRaw triggers a production webhook and returns the live [WebhookStream]
// for binary or chunked/SSE streaming responses. Callers must close the
// returned stream. Never retried automatically and never sends X-N8N-API-KEY.
func (s *WebhooksService) CallRaw(ctx context.Context, path string, in WebhookRequest) (*WebhookStream, error) {
	return s.callStream(ctx, s.client.webhookPath, path, in, false)
}

// CallTestRaw triggers a test webhook and returns the live [WebhookStream].
// Callers must close the returned stream.
func (s *WebhooksService) CallTestRaw(ctx context.Context, path string, in WebhookRequest) (*WebhookStream, error) {
	return s.callStream(ctx, s.client.webhookTestPath, path, in, true)
}

// CallWaitingRaw triggers a waiting webhook and returns the live
// [WebhookStream]. Callers must close the returned stream.
func (s *WebhooksService) CallWaitingRaw(ctx context.Context, executionID string, in WebhookRequest) (*WebhookStream, error) {
	return s.callStream(ctx, s.client.webhookWaitingPath, executionID, in, false)
}

// callBuffered executes a webhook call and buffers the response up to
// MaxResponseBytes with IdleTimeout enforcement.
func (s *WebhooksService) callBuffered(
	ctx context.Context,
	prefix string,
	path string,
	in WebhookRequest,
	isTest bool,
) (*WebhookResponse, error) {
	stream, err := s.callStream(ctx, prefix, path, in, isTest)
	if err != nil {
		return nil, err
	}
	defer func() { _ = stream.Close() }()

	limit := in.MaxResponseBytes
	if limit <= 0 {
		limit = s.client.maxResponseBytes
	}
	data, err := readLimitedBody(stream.Body, limit)
	if err != nil {
		return nil, err
	}
	return &WebhookResponse{
		StatusCode:  stream.StatusCode,
		Header:      stream.Header,
		ContentType: stream.ContentType,
		Body:        data,
	}, nil
}

// callStream builds and sends a webhook HTTP request without Public API
// credentials and returns the response body wrapped with an inactivity timer.
func (s *WebhooksService) callStream(
	ctx context.Context,
	prefix string,
	path string,
	in WebhookRequest,
	isTest bool,
) (*WebhookStream, error) {
	if ctx == nil {
		return nil, errors.New("n8n: context must not be nil")
	}
	method := strings.ToUpper(strings.TrimSpace(in.Method))
	if method == "" {
		method = http.MethodPost
	}
	if !isValidHeaderName(method) {
		return nil, fmt.Errorf("n8n: invalid webhook HTTP method %q", in.Method)
	}

	segments, err := buildWebhookSegments(prefix, path)
	if err != nil {
		return nil, err
	}
	reqURL, _ := buildRequestURL(s.client.webhookBaseURL, segments, in.Query)

	idle := in.IdleTimeout
	if idle <= 0 {
		idle = defaultStreamIdleTimeout
	}

	bodyReader, contentType, bodySecrets, closeReqBody, err := prepareWebhookBody(ctx, in, idle)
	if err != nil {
		return nil, err
	}
	if closeReqBody != nil {
		defer closeReqBody()
	}

	// Disable redirects on webhook calls so triggers never silently replay.
	reqCtx := withNoRedirect(ctx)
	req, _ := http.NewRequestWithContext(reqCtx, method, reqURL.String(), bodyReader)
	req.URL.RawPath = reqURL.RawPath
	req.Header.Set("User-Agent", s.client.userAgent)
	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}
	for k, vals := range in.Headers {
		if !isValidHeaderName(k) {
			return nil, fmt.Errorf("n8n: invalid webhook header name %q", k)
		}
		for _, v := range vals {
			if !isValidHeaderValue(v) {
				return nil, fmt.Errorf("n8n: invalid webhook header value for %q", k)
			}
			req.Header.Add(k, v)
		}
	}

	var authSecrets []string
	if in.Auth.apply != nil {
		beforeHeader := req.Header.Clone()
		beforeQuery := req.URL.Query()
		if authErr := in.Auth.apply(req); authErr != nil {
			return nil, authErr
		}
		authSecrets = extractAuthSecrets(req, beforeHeader, beforeQuery)
	}

	started := s.client.now()
	httpResp, err := s.client.httpClient.Do(req) //nolint:bodyclose // caller closes stream.Body on success
	if err != nil {
		s.client.logAttempt(ctx, method, reqURL.Path, 0, s.client.now().Sub(started), 1, "")
		return nil, sanitizeURLError(err)
	}
	reqID := extractRequestID(httpResp.Header)
	s.client.logAttempt(ctx, method, reqURL.Path, httpResp.StatusCode, s.client.now().Sub(started), 1, reqID)

	if httpResp.StatusCode < 200 || httpResp.StatusCode >= 300 {
		defer drainAndClose(httpResp.Body)
		errBody, _ := io.ReadAll(io.LimitReader(httpResp.Body, maxErrorBodyBytes))
		callSecrets := append(authSecrets, bodySecrets...)
		apiErr := parseAPIError(httpResp.StatusCode, httpResp.Header, errBody, reqID, s.client.now(), callSecrets...)
		if isTest && httpResp.StatusCode == http.StatusNotFound {
			return nil, &webhookTestNotRegisteredError{apiErr: apiErr}
		}
		return nil, apiErr
	}

	wrappedBody := &streamReadCloser{
		reader: &idleReader{
			r:           httpResp.Body,
			ctx:         ctx,
			idleTimeout: idle,
		},
		closer: httpResp.Body,
	}
	return &WebhookStream{
		StatusCode:  httpResp.StatusCode,
		Header:      cloneSafeHeaders(httpResp.Header),
		ContentType: httpResp.Header.Get("Content-Type"),
		Body:        wrappedBody,
	}, nil
}

// streamReadCloser combines an [idleReader] with the underlying response
// [io.ReadCloser] so callers can stream with per-read inactivity deadlines and
// close the response cleanly.
type streamReadCloser struct {
	// reader enforces context cancellation and per-read inactivity timeout.
	reader io.Reader
	// closer is the underlying HTTP response body.
	closer io.ReadCloser
}

// Read delegates to reader.
func (s *streamReadCloser) Read(p []byte) (int, error) {
	return s.reader.Read(p)
}

// Close closes the underlying HTTP response body without draining unbounded
// streaming data.
func (s *streamReadCloser) Close() error {
	return s.closer.Close()
}

// buildWebhookSegments splits prefix and path into validated URL path segments.
func buildWebhookSegments(prefix, path string) ([]string, error) {
	trimmed := strings.Trim(strings.TrimSpace(path), "/")
	if trimmed == "" {
		return nil, errors.New("n8n: webhook path must not be empty")
	}
	if strings.ContainsAny(trimmed, "?#\\") {
		return nil, errors.New("n8n: webhook path contains invalid characters")
	}
	segs := append([]string(nil), strings.Split(prefix, "/")...)
	for _, seg := range strings.Split(trimmed, "/") {
		if err := validatePathSegment(seg); err != nil {
			return nil, err
		}
		segs = append(segs, seg)
	}
	return segs, nil
}

// prepareWebhookBody selects and encodes the webhook request body according to
// in, rejecting ambiguous combinations where more than one body source is set.
func prepareWebhookBody(
	ctx context.Context,
	in WebhookRequest,
	idle time.Duration,
) (io.Reader, string, []string, func(), error) {
	hasJSON := in.JSON != nil
	hasForm := len(in.Form) > 0
	hasRaw := len(in.RawBody) > 0
	hasMultipart := len(in.MultipartFields) > 0 || len(in.MultipartFiles) > 0

	count := 0
	for _, b := range []bool{hasJSON, hasForm, hasRaw, hasMultipart} {
		if b {
			count++
		}
	}
	if count > 1 {
		return nil, "", nil, nil, errors.New("n8n: webhook request must specify at most one body type (JSON, Form, RawBody, or Multipart)")
	}
	switch {
	case hasJSON:
		b, secrets, err := encodeRequestBody(in.JSON)
		if err != nil {
			return nil, "", nil, nil, fmt.Errorf("n8n: encode webhook json body: %w", err)
		}
		return bytes.NewReader(b), "application/json", secrets, nil, nil
	case hasForm:
		return strings.NewReader(in.Form.Encode()), "application/x-www-form-urlencoded", nil, nil, nil
	case hasRaw:
		ct := strings.TrimSpace(in.RawContentType)
		if ct == "" {
			ct = "application/octet-stream"
		}
		if !isValidHeaderValue(ct) {
			return nil, "", nil, nil, errors.New("n8n: invalid webhook raw content type")
		}
		return bytes.NewReader(in.RawBody), ct, nil, nil, nil
	case hasMultipart:
		ct, rc, err := buildMultipartStream(ctx, in.MultipartFields, in.MultipartFiles, idle)
		if err != nil {
			return nil, "", nil, nil, err
		}
		return rc, ct, nil, func() { _ = rc.Close() }, nil
	default:
		return nil, "", nil, nil, nil
	}
}
