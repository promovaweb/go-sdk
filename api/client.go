package api

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

const (
	defaultTimeout          = 30 * time.Second
	defaultMaxRetries       = 3
	defaultRetryBaseDelay   = 200 * time.Millisecond
	defaultMaxRetryDelay    = 30 * time.Second
	defaultMaxResponseBytes = 10 << 20 // 10 MiB
	defaultUserAgent        = "promovaweb-go-sdk-api/1.0"
)

// Client is a reusable HTTP REST client built exclusively on the Go standard library.
// It is safe for concurrent use by multiple goroutines once constructed.
type Client struct {
	baseURL          *url.URL
	httpClient       *http.Client
	userAgent        string
	bearerToken      Secret
	headers          http.Header
	maxRetries       int
	retryBaseDelay   time.Duration
	timeout          time.Duration
	hasTimeout       bool
	maxResponseBytes int64
	validationErr    error
}

// Option configures a Client during construction via NewClient.
type Option func(*Client)

// WithHTTPClient sets the underlying *http.Client used to perform requests.
// The provided client is shallow-copied so the caller's instance is never mutated.
func WithHTTPClient(hc *http.Client) Option {
	return func(c *Client) {
		if hc != nil {
			cp := *hc
			c.httpClient = &cp
		}
	}
}

// WithUserAgent sets the User-Agent header sent on every request.
func WithUserAgent(userAgent string) Option {
	return func(c *Client) {
		c.userAgent = userAgent
	}
}

// WithBearerToken configures a Bearer token sent in the Authorization header.
// The token is automatically redacted from returned error messages and bodies.
func WithBearerToken(token Secret) Option {
	return func(c *Client) {
		c.bearerToken = token
	}
}

// WithHeader adds a default HTTP header sent on every request.
func WithHeader(key, value string) Option {
	return func(c *Client) {
		if strings.TrimSpace(key) == "" {
			return
		}
		c.headers.Set(key, value)
	}
}

// WithMaxRetries sets the maximum number of automatic retry attempts for
// idempotent read methods (GET and HEAD). Write methods never retry.
func WithMaxRetries(n int) Option {
	return func(c *Client) {
		if n < 0 {
			c.validationErr = errors.New("api: max retries must be >= 0")
			return
		}
		c.maxRetries = n
	}
}

// WithRetryBaseDelay sets the initial delay for exponential backoff between retries.
func WithRetryBaseDelay(d time.Duration) Option {
	return func(c *Client) {
		if d < 0 {
			c.validationErr = errors.New("api: retry base delay must be >= 0")
			return
		}
		c.retryBaseDelay = d
	}
}

// WithTimeout sets the timeout on the underlying HTTP client.
func WithTimeout(d time.Duration) Option {
	return func(c *Client) {
		if d < 0 {
			c.validationErr = errors.New("api: timeout must be >= 0")
			return
		}
		c.timeout = d
		c.hasTimeout = true
	}
}

// WithMaxResponseBytes sets the maximum number of bytes read from an HTTP response body.
func WithMaxResponseBytes(n int64) Option {
	return func(c *Client) {
		if n <= 0 {
			c.validationErr = errors.New("api: max response bytes must be > 0")
			return
		}
		c.maxResponseBytes = n
	}
}

// NewClient creates a new REST API client targeting baseURL.
func NewClient(baseURL string, opts ...Option) (*Client, error) {
	trimmed := strings.TrimSpace(baseURL)
	if trimmed == "" {
		return nil, errors.New("api: base URL is required")
	}

	parsed, err := url.Parse(trimmed)
	if err != nil {
		return nil, fmt.Errorf("api: invalid base URL: %w", err)
	}
	if (parsed.Scheme != "http" && parsed.Scheme != "https") || parsed.Host == "" {
		return nil, errors.New("api: base URL must include http or https scheme and host")
	}
	parsed.Path = strings.TrimRight(parsed.Path, "/")

	c := &Client{
		baseURL:          parsed,
		httpClient:       &http.Client{Timeout: defaultTimeout},
		userAgent:        defaultUserAgent,
		headers:          make(http.Header),
		maxRetries:       defaultMaxRetries,
		retryBaseDelay:   defaultRetryBaseDelay,
		timeout:          defaultTimeout,
		maxResponseBytes: defaultMaxResponseBytes,
	}

	for _, opt := range opts {
		if opt != nil {
			opt(c)
		}
	}

	if c.validationErr != nil {
		return nil, c.validationErr
	}

	if c.hasTimeout {
		c.httpClient.Timeout = c.timeout
	}

	// Enforce no-redirect policy for all non-read mutations (POST, PUT, PATCH, DELETE)
	// while preserving any caller-supplied CheckRedirect for GET and HEAD.
	userCheckRedirect := c.httpClient.CheckRedirect
	c.httpClient.CheckRedirect = func(req *http.Request, via []*http.Request) error {
		if len(via) > 0 && !isRetryableMethod(via[0].Method) {
			return http.ErrUseLastResponse
		}
		if userCheckRedirect != nil {
			return userCheckRedirect(req, via)
		}
		if len(via) >= 10 {
			return errors.New("stopped after 10 redirects")
		}
		return nil
	}

	return c, nil
}

// Get sends an HTTP GET request to path and optionally decodes the JSON response into out.
func (c *Client) Get(ctx context.Context, path string, out any) error {
	return c.Do(ctx, http.MethodGet, path, nil, out)
}

// Post sends an HTTP POST request with an optional JSON body and decodes the response into out.
func (c *Client) Post(ctx context.Context, path string, body, out any) error {
	return c.Do(ctx, http.MethodPost, path, body, out)
}

// Put sends an HTTP PUT request with an optional JSON body and decodes the response into out.
func (c *Client) Put(ctx context.Context, path string, body, out any) error {
	return c.Do(ctx, http.MethodPut, path, body, out)
}

// Patch sends an HTTP PATCH request with an optional JSON body and decodes the response into out.
func (c *Client) Patch(ctx context.Context, path string, body, out any) error {
	return c.Do(ctx, http.MethodPatch, path, body, out)
}

// Delete sends an HTTP DELETE request to path and optionally decodes the JSON response into out.
func (c *Client) Delete(ctx context.Context, path string, out any) error {
	return c.Do(ctx, http.MethodDelete, path, nil, out)
}

// Do executes an HTTP request with optional JSON request encoding and optional JSON
// response decoding. Automatic retries with exponential backoff and Retry-After
// support apply exclusively to GET and HEAD requests.
func (c *Client) Do(ctx context.Context, method, path string, body, out any) error {
	if ctx == nil {
		ctx = context.Background()
	}

	targetURL, err := c.resolveURL(path)
	if err != nil {
		return c.redactError(err)
	}

	var payload []byte
	if body != nil {
		payload, err = json.Marshal(body)
		if err != nil {
			return c.redactError(fmt.Errorf("api: encode request body: %w", err))
		}
	}

	maxAttempts := 1
	if isRetryableMethod(method) {
		maxAttempts += c.maxRetries
	}

	var lastErr error
	for attempt := 0; attempt < maxAttempts; attempt++ {
		if err := ctx.Err(); err != nil {
			return c.redactError(err)
		}

		var bodyReader io.Reader
		if payload != nil {
			bodyReader = bytes.NewReader(payload)
		}

		req, err := http.NewRequestWithContext(ctx, method, targetURL, bodyReader)
		if err != nil {
			return c.redactError(fmt.Errorf("api: build request: %w", err))
		}

		c.applyHeaders(req, payload != nil)

		resp, err := c.httpClient.Do(req)
		if err != nil {
			lastErr = c.redactError(err)
			if attempt+1 < maxAttempts && ctx.Err() == nil && isRetryableMethod(method) {
				if waitErr := sleepContext(ctx, c.backoffDelay(attempt, 0)); waitErr != nil {
					return c.redactError(waitErr)
				}
				continue
			}
			return lastErr
		}

		if resp.StatusCode >= http.StatusOK && resp.StatusCode < http.StatusMultipleChoices {
			err := c.decodeSuccess(resp, out)
			return c.redactError(err)
		}

		apiErr := c.parseAPIError(resp)
		lastErr = apiErr

		if attempt+1 < maxAttempts && isRetryableMethod(method) && isRetryableStatus(resp.StatusCode) {
			delay := c.backoffDelay(attempt, apiErr.RetryAfter)
			if waitErr := sleepContext(ctx, delay); waitErr != nil {
				return c.redactError(waitErr)
			}
			continue
		}

		return lastErr
	}

	return lastErr
}

func (c *Client) resolveURL(path string) (string, error) {
	if path == "" {
		return c.baseURL.String(), nil
	}

	ref, err := url.Parse(path)
	if err != nil {
		return "", fmt.Errorf("api: invalid request path: %w", err)
	}
	if ref.Scheme != "" || ref.Host != "" {
		return "", errors.New("api: request path must be relative")
	}

	resolved := *c.baseURL
	relPath := ref.Path
	if relPath != "" {
		if !strings.HasPrefix(relPath, "/") {
			relPath = "/" + relPath
		}
		resolved.Path = c.baseURL.Path + relPath
	}

	if ref.RawQuery != "" {
		if resolved.RawQuery != "" {
			resolved.RawQuery = resolved.RawQuery + "&" + ref.RawQuery
		} else {
			resolved.RawQuery = ref.RawQuery
		}
	}
	resolved.Fragment = ref.Fragment
	return resolved.String(), nil
}

func (c *Client) applyHeaders(req *http.Request, hasBody bool) {
	for k, vals := range c.headers {
		for _, v := range vals {
			req.Header.Add(k, v)
		}
	}
	if c.userAgent != "" && req.Header.Get("User-Agent") == "" {
		req.Header.Set("User-Agent", c.userAgent)
	}
	if req.Header.Get("Accept") == "" {
		req.Header.Set("Accept", "application/json")
	}
	if hasBody && req.Header.Get("Content-Type") == "" {
		req.Header.Set("Content-Type", "application/json")
	}
	if token := c.bearerToken.Value(); token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
}

func (c *Client) decodeSuccess(resp *http.Response, out any) error {
	defer func() {
		_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 4096))
		_ = resp.Body.Close()
	}()

	if out == nil || resp.StatusCode == http.StatusNoContent {
		return nil
	}

	data, truncated, err := readBounded(resp.Body, c.maxResponseBytes)
	if err != nil {
		return fmt.Errorf("api: read response body: %w", err)
	}
	if truncated {
		return fmt.Errorf("api: response body exceeds limit of %d bytes", c.maxResponseBytes)
	}
	if len(bytes.TrimSpace(data)) == 0 {
		return nil
	}
	if err := json.Unmarshal(data, out); err != nil {
		return fmt.Errorf("api: decode response body: %w", err)
	}
	return nil
}

func (c *Client) parseAPIError(resp *http.Response) *APIError {
	defer func() {
		_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 4096))
		_ = resp.Body.Close()
	}()

	data, _, _ := readBounded(resp.Body, c.maxResponseBytes)

	apiErr := &APIError{
		StatusCode: resp.StatusCode,
		RequestID:  extractRequestID(resp.Header),
		RetryAfter: parseRetryAfter(resp.Header.Get("Retry-After")),
		Body:       c.redactString(strings.TrimSpace(string(data))),
	}

	if len(data) > 0 {
		code, message := extractErrorFields(data)
		apiErr.Code = c.redactString(code)
		apiErr.Message = c.redactString(message)
	}

	return apiErr
}

func (c *Client) backoffDelay(attempt int, retryAfter time.Duration) time.Duration {
	if retryAfter > 0 {
		return retryAfter
	}
	if c.retryBaseDelay <= 0 {
		return 0
	}
	delay := c.retryBaseDelay << attempt
	if delay <= 0 || delay > defaultMaxRetryDelay {
		return defaultMaxRetryDelay
	}
	return delay
}

func (c *Client) secrets() []string {
	var list []string
	if tok := c.bearerToken.Value(); tok != "" {
		list = append(list, tok)
	}
	if auth := c.headers.Get("Authorization"); auth != "" {
		list = append(list, auth)
		if after, ok := strings.CutPrefix(auth, "Bearer "); ok && after != "" {
			list = append(list, after)
		}
	}
	return list
}

func (c *Client) redactString(s string) string {
	if s == "" {
		return s
	}
	for _, secret := range c.secrets() {
		if secret != "" {
			s = strings.ReplaceAll(s, secret, redactedValue)
		}
	}
	return s
}

func (c *Client) redactError(err error) error {
	if err == nil {
		return nil
	}
	if _, ok := err.(*APIError); ok {
		return err
	}
	msg := err.Error()
	redacted := c.redactString(msg)
	if redacted == msg {
		return err
	}
	return &redactedError{msg: redacted, cause: err}
}

type redactedError struct {
	msg   string
	cause error
}

func (e *redactedError) Error() string {
	return e.msg
}

func (e *redactedError) Unwrap() error {
	return e.cause
}

func isRetryableMethod(method string) bool {
	return method == http.MethodGet || method == http.MethodHead
}

func isRetryableStatus(code int) bool {
	return code == http.StatusTooManyRequests || (code >= http.StatusInternalServerError && code <= 599)
}

func readBounded(r io.Reader, limit int64) ([]byte, bool, error) {
	data, err := io.ReadAll(io.LimitReader(r, limit+1))
	if err != nil {
		return nil, false, err
	}
	if int64(len(data)) > limit {
		return data[:limit], true, nil
	}
	return data, false, nil
}

func extractRequestID(h http.Header) string {
	for _, key := range []string{"X-Request-Id", "Request-Id", "X-Correlation-Id"} {
		if v := strings.TrimSpace(h.Get(key)); v != "" {
			return v
		}
	}
	return ""
}

func extractErrorFields(data []byte) (code, message string) {
	var envelope struct {
		Code    string `json:"code"`
		Message string `json:"message"`
		Error   any    `json:"error"`
	}
	if err := json.Unmarshal(data, &envelope); err != nil {
		return "", ""
	}
	code = envelope.Code
	message = envelope.Message

	switch v := envelope.Error.(type) {
	case string:
		if message == "" {
			message = v
		}
	case map[string]any:
		if code == "" {
			if s, ok := v["code"].(string); ok {
				code = s
			}
		}
		if message == "" {
			if s, ok := v["message"].(string); ok {
				message = s
			}
		}
	}
	return code, message
}

func parseRetryAfter(val string) time.Duration {
	val = strings.TrimSpace(val)
	if val == "" {
		return 0
	}
	if secs, err := strconv.Atoi(val); err == nil {
		if secs <= 0 {
			return 0
		}
		return time.Duration(secs) * time.Second
	}
	if t, err := http.ParseTime(val); err == nil {
		d := time.Until(t)
		if d > 0 {
			return d
		}
	}
	return 0
}

func sleepContext(ctx context.Context, d time.Duration) error {
	if d <= 0 {
		return ctx.Err()
	}
	timer := time.NewTimer(d)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}
