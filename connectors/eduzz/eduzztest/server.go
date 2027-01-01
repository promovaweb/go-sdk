package eduzztest

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	eduzz "github.com/promovaweb/go-sdk/connectors/eduzz"
)

// defaultTestToken is the bearer token attached to clients returned by
// [Server.Client] when no token is configured via [WithBearerToken].
const defaultTestToken = "eduzz_test_token_123456" //nolint:gosec // synthetic test token for local httptest server

// serverConfig holds optional settings for [NewServer].
type serverConfig struct {
	// token, when non-zero, requires matching Bearer authentication on requests
	// handled by built-in API routes.
	token eduzz.Secret
	// basePath is an optional URL path prefix for built-in API routes.
	basePath string
	// initialProducts seeds the in-memory MyEduzz product store.
	initialProducts []eduzz.Product
	// accountUser is returned by GET /accounts/v1/me.
	accountUser eduzz.AccountUser
	// rateLimit, when Present, attaches RateLimit-* headers to built-in responses.
	rateLimit eduzz.RateLimit
}

// Option configures a fake [Server] created by [NewServer].
type Option func(*serverConfig)

// WithRateLimit configures [Server] to attach RateLimit-Limit,
// RateLimit-Remaining, and RateLimit-Reset headers to every built-in response.
func WithRateLimit(limit, remaining int, reset time.Duration) Option {
	return func(c *serverConfig) {
		c.rateLimit = eduzz.RateLimit{
			Limit:     limit,
			Remaining: remaining,
			Reset:     reset,
			Present:   true,
		}
	}
}

// WithBearerToken configures [Server] to require "Authorization: Bearer <token>"
// on built-in API routes and configures [Server.Client] with the same token.
func WithBearerToken(token eduzz.Secret) Option {
	return func(c *serverConfig) {
		c.token = token
	}
}

// WithProducts seeds the fake [Server] with initial [eduzz.Product] records.
func WithProducts(products ...eduzz.Product) Option {
	return func(c *serverConfig) {
		c.initialProducts = append(c.initialProducts, products...)
	}
}

// WithAccountUser sets the [eduzz.AccountUser] returned by GET /accounts/v1/me.
func WithAccountUser(user eduzz.AccountUser) Option {
	return func(c *serverConfig) {
		c.accountUser = user
	}
}

// WithBasePath overrides the optional URL path prefix for built-in API routes.
func WithBasePath(prefix string) Option {
	return func(c *serverConfig) {
		if prefix != "" && !strings.HasPrefix(prefix, "/") {
			prefix = "/" + prefix
		}
		c.basePath = strings.TrimRight(prefix, "/")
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

// Server is an in-memory fake Eduzz API server backed by [httptest.Server].
// All methods are safe for concurrent use.
type Server struct {
	// tb is the test helper passed to [NewServer].
	tb testing.TB
	// srv is the underlying local HTTP test server.
	srv *httptest.Server
	// basePath is the configured URL path prefix (default "").
	basePath string
	// token is the optional Bearer token required on built-in API routes.
	token eduzz.Secret
	// accountUser is returned by GET /accounts/v1/me.
	accountUser eduzz.AccountUser
	// rateLimit, when Present, is written as RateLimit-* headers on built-in responses.
	rateLimit eduzz.RateLimit
	// reqSeq generates unique X-Request-Id values for responses.
	reqSeq atomic.Uint64

	// mu guards overrides, requests, and products.
	mu sync.RWMutex
	// overrides stores custom route handlers registered via [Server.Handle].
	overrides *http.ServeMux
	// hasOverrides reports whether any custom route has been registered.
	hasOverrides bool
	// requests stores recorded requests in arrival order.
	requests []RecordedRequest
	// products maps product ID to the stored [eduzz.Product].
	products map[string]eduzz.Product
}

// NewServer starts a local fake Eduzz API [Server] and registers [Server.Close]
// with t.Cleanup.
func NewServer(t testing.TB, opts ...Option) *Server {
	t.Helper()

	cfg := serverConfig{
		accountUser: eduzz.AccountUser{
			ID:    "00000000-0000-4000-8000-000000000001",
			Name:  "Test Producer",
			Email: "producer@example.com",
		},
	}
	for _, opt := range opts {
		if opt != nil {
			opt(&cfg)
		}
	}

	s := &Server{
		tb:          t,
		basePath:    cfg.basePath,
		token:       cfg.token,
		accountUser: cfg.accountUser,
		rateLimit:   cfg.rateLimit,
		overrides:   http.NewServeMux(),
		products:    make(map[string]eduzz.Product, len(cfg.initialProducts)),
	}
	for _, prod := range cfg.initialProducts {
		if prod.ID != "" {
			s.products[prod.ID] = prod
		}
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

// URL returns the base URL of the fake server including its configured path
// prefix.
func (s *Server) URL() string {
	return s.srv.URL + s.basePath
}

// Client constructs an [*eduzz.Client] pointed at this [Server] with retries
// disabled by default. Additional opts are applied after the server defaults
// and may override them.
func (s *Server) Client(opts ...eduzz.Option) *eduzz.Client {
	s.tb.Helper()

	tok := s.token
	if tok.IsZero() {
		tok = eduzz.NewSecret(defaultTestToken)
	}

	defaults := []eduzz.Option{
		eduzz.WithBaseURL(s.URL()),
		eduzz.WithAuth(eduzz.BearerAuth(tok)),
		eduzz.WithRetry(eduzz.NoRetry()),
	}
	combined := make([]eduzz.Option, 0, len(defaults)+len(opts))
	combined = append(combined, defaults...)
	combined = append(combined, opts...)

	c, err := eduzz.NewClient(combined...)
	if err != nil {
		s.tb.Fatalf("eduzztest: NewClient() error = %v", err)
	}
	return c
}

// Handle registers handler for pattern using [http.ServeMux] pattern syntax.
// Registered handlers take precedence over the built-in fake API routes.
func (s *Server) Handle(pattern string, handler http.Handler) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.overrides.Handle(pattern, handler)
	s.hasOverrides = true
}

// HandleFunc registers fn for pattern using [http.ServeMux] pattern syntax.
// Registered handlers take precedence over the built-in fake API routes.
func (s *Server) HandleFunc(pattern string, fn http.HandlerFunc) {
	s.Handle(pattern, fn)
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

// AddProduct inserts or replaces prod in the in-memory product store.
func (s *Server) AddProduct(prod eduzz.Product) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.products[prod.ID] = prod
}

// Product looks up a product by id in the in-memory store.
func (s *Server) Product(id string) (eduzz.Product, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	prod, ok := s.products[id]
	return prod, ok
}

// serveHTTP records the incoming request, dispatches to custom handlers when
// matched, and otherwise serves the built-in fake Eduzz API.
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

	if !s.token.IsZero() {
		want := "Bearer " + s.token.Reveal()
		if r.Header.Get("Authorization") != want {
			writeJSONError(w, http.StatusUnauthorized, "UNAUTHORIZED", "invalid bearer token")
			return
		}
	}

	s.serveDefault(w, r)
}

// serveDefault routes built-in fake Eduzz API endpoints under s.basePath.
func (s *Server) serveDefault(w http.ResponseWriter, r *http.Request) {
	relPath := r.URL.Path
	if s.basePath != "" {
		if !strings.HasPrefix(relPath, s.basePath) {
			writeJSONError(w, http.StatusNotFound, "NOT_FOUND", "route not found")
			return
		}
		relPath = strings.TrimPrefix(relPath, s.basePath)
	}

	switch {
	case relPath == "/accounts/v1/me" && r.Method == http.MethodGet:
		writeJSON(w, http.StatusOK, s.accountUser)
	case relPath == "/myeduzz/v1/products" && r.Method == http.MethodGet:
		s.handleListProducts(w, r)
	case strings.HasPrefix(relPath, "/myeduzz/v1/products/") && r.Method == http.MethodGet:
		id := strings.TrimPrefix(relPath, "/myeduzz/v1/products/")
		if id != "" && !strings.Contains(id, "/") {
			s.handleGetProduct(w, id)
			return
		}
		writeJSONError(w, http.StatusNotFound, "NOT_FOUND", "route not found")
	default:
		writeJSONError(w, http.StatusNotFound, "NOT_FOUND", "route not found")
	}
}

// handleGetProduct serves GET /myeduzz/v1/products/{id}.
func (s *Server) handleGetProduct(w http.ResponseWriter, id string) {
	s.mu.RLock()
	prod, ok := s.products[id]
	s.mu.RUnlock()

	if !ok {
		writeJSONError(w, http.StatusNotFound, "NOT_FOUND", "product not found")
		return
	}
	writeJSON(w, http.StatusOK, prod)
}

// handleListProducts serves GET /myeduzz/v1/products with page and itemsPerPage pagination.
func (s *Server) handleListProducts(w http.ResponseWriter, r *http.Request) {
	pageNum := 1
	if rawPage := r.URL.Query().Get("page"); rawPage != "" {
		n, err := strconv.Atoi(rawPage)
		if err != nil || n <= 0 {
			writeJSONError(w, http.StatusBadRequest, "INVALID_PAGE", "page must be a positive integer")
			return
		}
		pageNum = n
	}
	perPage := 10
	if rawPerPage := r.URL.Query().Get("itemsPerPage"); rawPerPage != "" {
		n, err := strconv.Atoi(rawPerPage)
		if err != nil || n <= 0 {
			writeJSONError(w, http.StatusBadRequest, "INVALID_ITEMS_PER_PAGE", "itemsPerPage must be a positive integer")
			return
		}
		perPage = n
	}

	s.mu.RLock()
	all := make([]eduzz.Product, 0, len(s.products))
	for _, prod := range s.products {
		all = append(all, prod)
	}
	s.mu.RUnlock()

	sort.Slice(all, func(i, j int) bool {
		return all[i].ID < all[j].ID
	})

	total := len(all)
	totalPages := 1
	if total > 0 {
		totalPages = (total + perPage - 1) / perPage
	}
	start := (pageNum - 1) * perPage
	if start > total {
		start = total
	}
	end := min(start+perPage, total)

	writeJSON(w, http.StatusOK, eduzz.Page[eduzz.Product]{
		Pages:        totalPages,
		Page:         pageNum,
		ItemsPerPage: perPage,
		TotalItems:   total,
		Items:        all[start:end],
	})
}

// writeJSON marshals v as JSON and writes it with status.
func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

// apiErrorPayload is the Eduzz JSON error format returned by the fake server.
type apiErrorPayload struct {
	// Code is the machine-readable error code.
	Code string `json:"code"`
	// Message is the human-readable error message.
	Message string `json:"message"`
}

// writeJSONError writes a JSON error payload compatible with [*eduzz.APIError].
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
	// Message is the item-level human-readable description.
	Message string `json:"message,omitempty"`
	// Field is the input field associated with the item.
	Field string `json:"field,omitempty"`
}

// multiErrorPayload models the JSON envelope written by [WriteErrors].
type multiErrorPayload struct {
	// Errors holds the serialized error items.
	Errors []multiErrorItemPayload `json:"errors"`
}

// WriteErrors writes a JSON multi-error response with HTTP status and items
// compatible with [*eduzz.APIError.Errors].
func WriteErrors(w http.ResponseWriter, status int, items ...eduzz.ErrorItem) {
	payload := multiErrorPayload{
		Errors: make([]multiErrorItemPayload, 0, len(items)),
	}
	for _, item := range items {
		payload.Errors = append(payload.Errors, multiErrorItemPayload{
			Code:    item.Code,
			Message: item.Description,
			Field:   item.Field,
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
