package composiotest

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	composio "github.com/promovaweb/go-sdk/connectors/composio"
)

// defaultTestAPIKey is the synthetic project API key attached to clients
// returned by [Server.Client] when no key is configured via [WithAPIKey].
const defaultTestAPIKey = "ak_test_composio_123456" //nolint:gosec // synthetic test API key for local httptest server

// ToolHandler handles a simulated POST /api/v3.1/tools/execute/{tool_slug}
// call on [Server].
type ToolHandler func(slug string, req composio.ToolExecuteRequest) composio.ToolExecuteResponse

// serverConfig holds optional settings for [NewServer].
type serverConfig struct {
	// apiKey requires matching x-api-key on ApiKeyAuth routes when non-zero.
	apiKey composio.Secret
	// orgAPIKey requires matching x-org-api-key on OrgApiKeyAuth routes when non-zero.
	orgAPIKey composio.Secret
	// userAPIKey requires matching x-user-api-key on UserApiKeyAuth routes when non-zero.
	userAPIKey composio.Secret
	// rateLimit, when Present, attaches RateLimit-* headers to built-in responses.
	rateLimit composio.RateLimit
}

// Option configures a fake [Server] created by [NewServer].
type Option func(*serverConfig)

// WithRateLimit configures [Server] to attach RateLimit-Limit,
// RateLimit-Remaining, and RateLimit-Reset headers to every built-in response.
func WithRateLimit(limit, remaining int, reset time.Duration) Option {
	return func(c *serverConfig) {
		c.rateLimit = composio.RateLimit{
			Limit:     limit,
			Remaining: remaining,
			Reset:     reset,
			Present:   true,
		}
	}
}

// WithAPIKey configures [Server] to require x-api-key on built-in API routes
// and configures [Server.Client] with the same key.
func WithAPIKey(key composio.Secret) Option {
	return func(c *serverConfig) {
		c.apiKey = key
	}
}

// WithOrgAPIKey configures [Server] to require x-org-api-key on organization
// routes and configures [Server.Client] with the same key.
func WithOrgAPIKey(key composio.Secret) Option {
	return func(c *serverConfig) {
		c.orgAPIKey = key
	}
}

// WithUserAPIKey configures [Server] to require x-user-api-key on user routes
// and configures [Server.Client] with the same key.
func WithUserAPIKey(key composio.Secret) Option {
	return func(c *serverConfig) {
		c.userAPIKey = key
	}
}

// RecordedRequest is an immutable snapshot of an HTTP request received by
// [Server].
type RecordedRequest struct {
	// Method is the HTTP request method.
	Method string
	// Path is the request URL path without query parameters.
	Path string
	// Query is a cloned copy of the request URL query parameters.
	Query url.Values
	// Header is a cloned copy of the request HTTP headers.
	Header http.Header
	// Body is a copied slice of the raw request body bytes.
	Body []byte
}

// Server is an in-memory fake Composio Platform API v3.1 server backed by
// [httptest.Server]. All methods are safe for concurrent use.
type Server struct {
	// tb is the test helper passed to [NewServer].
	tb testing.TB
	// srv is the underlying local HTTP test server.
	srv *httptest.Server
	// apiKey is the optional project API key required on built-in routes.
	apiKey composio.Secret
	// orgAPIKey is the optional organization API key.
	orgAPIKey composio.Secret
	// userAPIKey is the optional user API key.
	userAPIKey composio.Secret
	// rateLimit, when Present, is written as RateLimit-* headers on built-in responses.
	rateLimit composio.RateLimit
	// reqSeq generates unique X-Request-Id values for responses.
	reqSeq atomic.Uint64

	// mu guards overrides, toolHandlers, requests, and uploadedBytes.
	mu sync.RWMutex
	// overrides stores custom route handlers registered via [Server.Handle].
	overrides *http.ServeMux
	// hasOverrides reports whether any custom route has been registered.
	hasOverrides bool
	// toolHandlers maps tool slug to its simulated [ToolHandler].
	toolHandlers map[string]ToolHandler
	// requests stores recorded requests in arrival order.
	requests []RecordedRequest
	// uploadedBytes records bytes received at the built-in presigned upload route.
	uploadedBytes map[string][]byte
}

// NewServer starts a local fake Composio API [Server] and registers
// [Server.Close] with t.Cleanup.
func NewServer(t testing.TB, opts ...Option) *Server {
	t.Helper()

	var cfg serverConfig
	for _, opt := range opts {
		if opt != nil {
			opt(&cfg)
		}
	}

	s := &Server{
		tb:            t,
		apiKey:        cfg.apiKey,
		orgAPIKey:     cfg.orgAPIKey,
		userAPIKey:    cfg.userAPIKey,
		rateLimit:     cfg.rateLimit,
		overrides:     http.NewServeMux(),
		toolHandlers:  make(map[string]ToolHandler),
		uploadedBytes: make(map[string][]byte),
	}

	s.srv = httptest.NewServer(http.HandlerFunc(s.serveHTTP))
	t.Cleanup(s.Close)
	return s
}

// Close shuts down the underlying [httptest.Server]. It is safe to call
// multiple times.
func (s *Server) Close() {
	s.srv.Close()
}

// URL returns the base URL of the fake server (for example,
// "http://127.0.0.1:12345").
func (s *Server) URL() string {
	return s.srv.URL
}

// PresignedURL returns a synthetic presigned upload URL served by this [Server]
// that rejects any request carrying Composio API key headers.
func (s *Server) PresignedURL(key string) string {
	return s.srv.URL + "/presigned/" + url.PathEscape(key) + "?X-Amz-Signature=sig_test_secret_123456"
}

// Uploaded returns the bytes uploaded to the presigned route for key.
func (s *Server) Uploaded(key string) ([]byte, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	b, ok := s.uploadedBytes[key]
	return bytes.Clone(b), ok
}

// Client constructs a [*composio.Client] pointed at this [Server] with retries
// disabled by default. Additional opts are applied after the server defaults
// and may override them.
func (s *Server) Client(opts ...composio.Option) *composio.Client {
	s.tb.Helper()

	key := s.apiKey
	if key.IsZero() {
		key = composio.NewSecret(defaultTestAPIKey)
	}

	defaults := []composio.Option{
		composio.WithBaseURL(s.URL()),
		composio.WithAPIKey(key),
		composio.WithRetry(composio.NoRetry()),
	}
	if !s.orgAPIKey.IsZero() {
		defaults = append(defaults, composio.WithOrgAPIKey(s.orgAPIKey))
	}
	if !s.userAPIKey.IsZero() {
		defaults = append(defaults, composio.WithUserAPIKey(s.userAPIKey))
	}

	combined := make([]composio.Option, 0, len(defaults)+len(opts))
	combined = append(combined, defaults...)
	combined = append(combined, opts...)

	c, err := composio.NewClient(combined...)
	if err != nil {
		s.tb.Fatalf("composiotest: NewClient() error = %v", err)
	}
	return c
}

// Handle registers handler for pattern using [http.ServeMux] pattern syntax.
// Registered handlers take precedence over built-in fake API routes.
func (s *Server) Handle(pattern string, handler http.Handler) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.overrides.Handle(pattern, handler)
	s.hasOverrides = true
}

// HandleFunc registers fn for pattern using [http.ServeMux] pattern syntax.
func (s *Server) HandleFunc(pattern string, fn http.HandlerFunc) {
	s.Handle(pattern, fn)
}

// HandleTool registers fn to handle POST /api/v3.1/tools/execute/{slug}.
func (s *Server) HandleTool(slug string, fn ToolHandler) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.toolHandlers[slug] = fn
}

// Requests returns deep copies of all HTTP requests received by [Server] in
// arrival order.
func (s *Server) Requests() []RecordedRequest {
	s.mu.RLock()
	defer s.mu.RUnlock()

	out := make([]RecordedRequest, len(s.requests))
	for i, req := range s.requests {
		out[i] = cloneRecordedRequest(req)
	}
	return out
}

// ResetRequests clears all recorded requests from [Server].
func (s *Server) ResetRequests() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.requests = nil
}

// serveHTTP records the incoming request, dispatches to custom handlers when
// matched, and otherwise serves the built-in fake Composio Platform API v3.1.
func (s *Server) serveHTTP(w http.ResponseWriter, r *http.Request) {
	var body []byte
	if r.Body != nil {
		body, _ = io.ReadAll(r.Body)
		r.Body = io.NopCloser(bytes.NewReader(body))
	}

	recorded := RecordedRequest{
		Method: r.Method,
		Path:   r.URL.Path,
		Query:  cloneValues(r.URL.Query()),
		Header: r.Header.Clone(),
		Body:   bytes.Clone(body),
	}

	s.mu.Lock()
	s.requests = append(s.requests, recorded)
	hasOverrides := s.hasOverrides
	overrides := s.overrides
	s.mu.Unlock()

	reqID := fmt.Sprintf("req_test_%d", s.reqSeq.Add(1))
	w.Header().Set("X-Request-Id", reqID)
	if s.rateLimit.Present {
		WriteRateLimitHeaders(w, s.rateLimit.Limit, s.rateLimit.Remaining, s.rateLimit.Reset)
	}

	if hasOverrides {
		if h, pattern := overrides.Handler(r); pattern != "" {
			h.ServeHTTP(w, r)
			return
		}
	}

	// Built-in presigned upload route: strictly forbids any Composio API key header.
	if key, ok := strings.CutPrefix(r.URL.Path, "/presigned/"); ok && r.Method == http.MethodPut {
		if r.Header.Get(composio.HeaderAPIKey) != "" ||
			r.Header.Get(composio.HeaderOrgAPIKey) != "" ||
			r.Header.Get(composio.HeaderUserAPIKey) != "" ||
			r.Header.Get("Authorization") != "" {
			writeJSONError(w, http.StatusBadRequest, "forbidden_header", "presigned upload must not include API keys")
			return
		}
		s.mu.Lock()
		s.uploadedBytes[key] = bytes.Clone(body)
		s.mu.Unlock()
		w.WriteHeader(http.StatusOK)
		return
	}

	if !s.apiKey.IsZero() && r.Header.Get(composio.HeaderAPIKey) != s.apiKey.Reveal() {
		writeJSONError(w, http.StatusUnauthorized, "unauthorized", "invalid x-api-key")
		return
	}

	// Built-in tool execution route: POST /api/v3.1/tools/execute/{tool_slug}
	if slug, ok := strings.CutPrefix(r.URL.Path, "/api/v3.1/tools/execute/"); ok &&
		slug != "" && !strings.Contains(slug, "/") && r.Method == http.MethodPost {
		var req composio.ToolExecuteRequest
		if err := json.Unmarshal(body, &req); err != nil {
			writeJSONError(w, http.StatusBadRequest, "invalid_json", "invalid tool execute payload")
			return
		}
		s.mu.RLock()
		h := s.toolHandlers[slug]
		s.mu.RUnlock()
		if h == nil {
			writeJSONError(w, http.StatusNotFound, "tool_not_found", "no handler registered for tool "+slug)
			return
		}
		writeJSON(w, http.StatusOK, h(slug, req))
		return
	}

	writeJSONError(w, http.StatusNotFound, "not_found", "route not found")
}

// writeJSON marshals v as JSON and writes it with status.
func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

// apiErrorPayload is the JSON error format returned by the fake API server.
type apiErrorPayload struct {
	// Code is the machine-readable error code.
	Code string `json:"code"`
	// Message is the human-readable error message.
	Message string `json:"message"`
}

// writeJSONError writes a JSON error payload compatible with [*composio.APIError].
func writeJSONError(w http.ResponseWriter, status int, code, message string) {
	writeJSON(w, status, apiErrorPayload{
		Code:    code,
		Message: message,
	})
}

// WriteRateLimitHeaders writes RateLimit-Limit, RateLimit-Remaining, and
// RateLimit-Reset (in whole seconds) headers to w.
func WriteRateLimitHeaders(w http.ResponseWriter, limit, remaining int, reset time.Duration) {
	if limit >= 0 {
		w.Header().Set("RateLimit-Limit", strconv.Itoa(limit))
	}
	if remaining >= 0 {
		w.Header().Set("RateLimit-Remaining", strconv.Itoa(remaining))
	}
	if reset >= 0 {
		secs := int64(reset / time.Second)
		w.Header().Set("RateLimit-Reset", strconv.FormatInt(secs, 10))
	}
}

// multiErrorItemPayload models one item inside a multi-error JSON payload
// written by [WriteErrors].
type multiErrorItemPayload struct {
	// Code is the item-level error code.
	Code string `json:"code,omitempty"`
	// Description is the item-level human-readable description.
	Description string `json:"description,omitempty"`
	// Field is the input field associated with the item.
	Field string `json:"field,omitempty"`
}

// multiErrorPayload models the JSON envelope written by [WriteErrors].
type multiErrorPayload struct {
	// Errors holds the serialized error items.
	Errors []multiErrorItemPayload `json:"errors"`
}

// WriteErrors writes a JSON multi-error response with HTTP status and items
// compatible with [*composio.APIError.Errors].
func WriteErrors(w http.ResponseWriter, status int, items ...composio.ErrorItem) {
	payload := multiErrorPayload{
		Errors: make([]multiErrorItemPayload, 0, len(items)),
	}
	for _, item := range items {
		payload.Errors = append(payload.Errors, multiErrorItemPayload{
			Code:        item.Code,
			Description: item.Description,
			Field:       item.Field,
		})
	}
	writeJSON(w, status, payload)
}

// cloneRecordedRequest returns a deep copy of req.
func cloneRecordedRequest(req RecordedRequest) RecordedRequest {
	return RecordedRequest{
		Method: req.Method,
		Path:   req.Path,
		Query:  cloneValues(req.Query),
		Header: req.Header.Clone(),
		Body:   bytes.Clone(req.Body),
	}
}

// cloneValues returns a deep copy of v.
func cloneValues(v url.Values) url.Values {
	out := make(url.Values, len(v))
	for k, vals := range v {
		cp := make([]string, len(vals))
		copy(cp, vals)
		out[k] = cp
	}
	return out
}
