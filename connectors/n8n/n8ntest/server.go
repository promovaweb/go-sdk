package n8ntest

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

	n8n "github.com/promovaweb/go-sdk/connectors/n8n"
)

// defaultTestAPIKey is the synthetic API key attached to clients returned by
// [Server.Client] when no key is configured via [WithAPIKey].
const defaultTestAPIKey = "n8n_api_test_key_123456" //nolint:gosec // synthetic test API key for local httptest server

// serverConfig holds optional settings for [NewServer].
type serverConfig struct {
	// apiKey, when non-zero, requires matching X-N8N-API-KEY authentication on
	// Public API routes under /api/v1.
	apiKey n8n.Secret
	// basePath is an optional reverse-proxy subpath (for example, "/n8n").
	basePath string
	// initialWorkflows seeds the in-memory workflow store.
	initialWorkflows []n8n.Workflow
	// now supplies timestamps for created and updated records.
	now func() time.Time
	// rateLimit, when Present, attaches RateLimit-* headers to built-in responses.
	rateLimit n8n.RateLimit
}

// Option configures a fake [Server] created by [NewServer].
type Option func(*serverConfig)

// WithRateLimit configures [Server] to attach RateLimit-Limit,
// RateLimit-Remaining, and RateLimit-Reset headers to every built-in response.
func WithRateLimit(limit, remaining int, reset time.Duration) Option {
	return func(c *serverConfig) {
		c.rateLimit = n8n.RateLimit{
			Limit:     limit,
			Remaining: remaining,
			Reset:     reset,
			Present:   true,
		}
	}
}

// WithAPIKey configures [Server] to require "X-N8N-API-KEY: <key>" on built-in
// Public API routes and configures [Server.Client] with the same key.
func WithAPIKey(key n8n.Secret) Option {
	return func(c *serverConfig) {
		c.apiKey = key
	}
}

// WithWorkflows seeds the fake [Server] with initial [n8n.Workflow] records.
func WithWorkflows(workflows ...n8n.Workflow) Option {
	return func(c *serverConfig) {
		c.initialWorkflows = append(c.initialWorkflows, workflows...)
	}
}

// WithClock overrides the clock used by [Server] for workflow timestamps.
func WithClock(now func() time.Time) Option {
	return func(c *serverConfig) {
		if now != nil {
			c.now = now
		}
	}
}

// WithBasePath sets an optional reverse-proxy subpath (for example, "/n8n")
// mounted ahead of /api/v1 and /webhook.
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

// Server is an in-memory fake n8n instance backed by [httptest.Server].
// All methods are safe for concurrent use.
type Server struct {
	// tb is the test helper passed to [NewServer].
	tb testing.TB
	// srv is the underlying local HTTP test server.
	srv *httptest.Server
	// basePath is the optional subpath prefix (for example, "/n8n").
	basePath string
	// apiKey is the optional X-N8N-API-KEY required on /api/v1 routes.
	apiKey n8n.Secret
	// now supplies timestamps for in-memory workflow mutations.
	now func() time.Time
	// rateLimit, when Present, is written as RateLimit-* headers on built-in responses.
	rateLimit n8n.RateLimit
	// reqSeq generates unique X-Request-Id values for responses.
	reqSeq atomic.Uint64

	// mu guards overrides, requests, workflows, idempotency, and nextWFID.
	mu sync.RWMutex
	// overrides stores custom route handlers registered via [Server.Handle].
	overrides *http.ServeMux
	// hasOverrides reports whether any custom route has been registered.
	hasOverrides bool
	// requests stores recorded requests in arrival order.
	requests []RecordedRequest
	// workflows maps workflow ID to the stored [n8n.Workflow].
	workflows map[string]n8n.Workflow
	// idempotency maps Idempotency-Key values to previously created workflow IDs.
	idempotency map[string]string
	// nextWFID is the monotonic counter used to assign generated workflow IDs.
	nextWFID int
}

// NewServer starts a local fake n8n [Server] and registers [Server.Close] with
// t.Cleanup.
func NewServer(t testing.TB, opts ...Option) *Server {
	t.Helper()

	cfg := serverConfig{
		now: time.Now,
	}
	for _, opt := range opts {
		if opt != nil {
			opt(&cfg)
		}
	}

	s := &Server{
		tb:          t,
		basePath:    cfg.basePath,
		apiKey:      cfg.apiKey,
		now:         cfg.now,
		rateLimit:   cfg.rateLimit,
		overrides:   http.NewServeMux(),
		workflows:   make(map[string]n8n.Workflow, len(cfg.initialWorkflows)),
		idempotency: make(map[string]string),
	}
	for _, wf := range cfg.initialWorkflows {
		if wf.ID != "" {
			s.workflows[wf.ID] = wf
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

// URL returns the base URL of the fake n8n instance including any configured
// subpath (for example, "http://127.0.0.1:12345" or "http://127.0.0.1:12345/n8n").
func (s *Server) URL() string {
	return s.srv.URL + s.basePath
}

// Client constructs an [*n8n.Client] pointed at this [Server] with retries
// disabled by default. Additional opts are applied after the server defaults
// and may override them.
func (s *Server) Client(opts ...n8n.Option) *n8n.Client {
	s.tb.Helper()

	key := s.apiKey
	if key.IsZero() {
		key = n8n.NewSecret(defaultTestAPIKey)
	}

	defaults := []n8n.Option{
		n8n.WithBaseURL(s.URL()),
		n8n.WithAPIKey(key),
		n8n.WithRetry(n8n.NoRetry()),
	}
	combined := make([]n8n.Option, 0, len(defaults)+len(opts))
	combined = append(combined, defaults...)
	combined = append(combined, opts...)

	c, err := n8n.NewClient(combined...)
	if err != nil {
		s.tb.Fatalf("n8ntest: NewClient() error = %v", err)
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

// AddWorkflow inserts or replaces wf in the in-memory workflow store.
func (s *Server) AddWorkflow(wf n8n.Workflow) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.workflows[wf.ID] = wf
}

// Workflow looks up a workflow by id in the in-memory store.
func (s *Server) Workflow(id string) (n8n.Workflow, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	wf, ok := s.workflows[id]
	return wf, ok
}

// serveHTTP records the incoming request, dispatches to custom handlers when
// matched, and otherwise serves the built-in fake n8n API.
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

	s.serveDefault(w, r, body)
}

// serveDefault routes built-in fake n8n Public API endpoints under
// <basePath>/api/v1.
func (s *Server) serveDefault(w http.ResponseWriter, r *http.Request, body []byte) {
	apiPrefix := s.basePath + "/api/v1"
	if !strings.HasPrefix(r.URL.Path, apiPrefix+"/") && r.URL.Path != apiPrefix {
		writeJSONError(w, http.StatusNotFound, "not_found", "route not found")
		return
	}

	if !s.apiKey.IsZero() {
		if r.Header.Get("X-N8N-API-KEY") != s.apiKey.Reveal() {
			writeJSONError(w, http.StatusUnauthorized, "unauthorized", "Unauthorized")
			return
		}
	}

	relPath := strings.TrimPrefix(r.URL.Path, apiPrefix)

	if relPath == "/workflows" {
		switch r.Method {
		case http.MethodGet:
			s.handleListWorkflows(w, r)
		case http.MethodPost:
			s.handleCreateWorkflow(w, r, body)
		default:
			writeJSONError(w, http.StatusMethodNotAllowed, "method_not_allowed", "method not allowed")
		}
		return
	}

	if rest, ok := strings.CutPrefix(relPath, "/workflows/"); ok && rest != "" {
		if id, isPub := strings.CutSuffix(rest, "/publish"); isPub && !strings.Contains(id, "/") {
			if r.Method == http.MethodPost {
				s.handleSetWorkflowActive(w, id, true)
				return
			}
			writeJSONError(w, http.StatusMethodNotAllowed, "method_not_allowed", "method not allowed")
			return
		}
		if id, isUnpub := strings.CutSuffix(rest, "/unpublish"); isUnpub && !strings.Contains(id, "/") {
			if r.Method == http.MethodPost {
				s.handleSetWorkflowActive(w, id, false)
				return
			}
			writeJSONError(w, http.StatusMethodNotAllowed, "method_not_allowed", "method not allowed")
			return
		}
		if !strings.Contains(rest, "/") {
			switch r.Method {
			case http.MethodGet:
				s.handleGetWorkflow(w, rest)
			case http.MethodPut:
				s.handleUpdateWorkflow(w, rest, body)
			case http.MethodDelete:
				s.handleDeleteWorkflow(w, rest)
			default:
				writeJSONError(w, http.StatusMethodNotAllowed, "method_not_allowed", "method not allowed")
			}
			return
		}
	}

	writeJSONError(w, http.StatusNotFound, "not_found", "route not found")
}

// handleGetWorkflow serves GET /api/v1/workflows/{id}.
func (s *Server) handleGetWorkflow(w http.ResponseWriter, id string) {
	s.mu.RLock()
	wf, ok := s.workflows[id]
	s.mu.RUnlock()

	if !ok {
		writeJSONError(w, http.StatusNotFound, "not_found", "workflow not found")
		return
	}
	writeJSON(w, http.StatusOK, wf)
}

// handleListWorkflows serves GET /api/v1/workflows with cursor and limit
// pagination matching n8n's {"data":[...],"nextCursor":"..."} envelope.
func (s *Server) handleListWorkflows(w http.ResponseWriter, r *http.Request) {
	limit := 100
	if rawLimit := r.URL.Query().Get("limit"); rawLimit != "" {
		n, err := strconv.Atoi(rawLimit)
		if err != nil || n <= 0 || n > 250 {
			writeJSONError(w, http.StatusBadRequest, "invalid_limit", "limit must be between 1 and 250")
			return
		}
		limit = n
	}
	cursor := r.URL.Query().Get("cursor")

	s.mu.RLock()
	all := make([]n8n.Workflow, 0, len(s.workflows))
	for _, wf := range s.workflows {
		all = append(all, wf)
	}
	s.mu.RUnlock()

	sort.Slice(all, func(i, j int) bool {
		return all[i].ID < all[j].ID
	})

	start := 0
	if cursor != "" {
		start = sort.Search(len(all), func(i int) bool {
			return all[i].ID > cursor
		})
	}

	end := min(start+limit, len(all))
	page := n8n.Page[n8n.Workflow]{
		Data: all[start:end],
	}
	if end < len(all) && len(page.Data) > 0 {
		page.NextCursor = page.Data[len(page.Data)-1].ID
	}
	writeJSON(w, http.StatusOK, page)
}

// handleCreateWorkflow serves POST /api/v1/workflows with Idempotency-Key support.
func (s *Server) handleCreateWorkflow(w http.ResponseWriter, r *http.Request, body []byte) {
	var in n8n.Workflow
	if err := json.Unmarshal(body, &in); err != nil {
		writeJSONError(w, http.StatusBadRequest, "invalid_json", "invalid workflow payload")
		return
	}

	idemKey := strings.TrimSpace(r.Header.Get("Idempotency-Key"))

	s.mu.Lock()
	if idemKey != "" {
		if existingID, ok := s.idempotency[idemKey]; ok {
			if existing, exists := s.workflows[existingID]; exists {
				s.mu.Unlock()
				writeJSON(w, http.StatusOK, existing)
				return
			}
		}
	}

	s.nextWFID++
	id := fmt.Sprintf("wf_%04d", s.nextWFID)
	for _, exists := s.workflows[id]; exists; _, exists = s.workflows[id] {
		s.nextWFID++
		id = fmt.Sprintf("wf_%04d", s.nextWFID)
	}

	now := s.now().UTC()
	in.ID = id
	in.CreatedAt = &now
	in.UpdatedAt = &now
	s.workflows[id] = in
	if idemKey != "" {
		s.idempotency[idemKey] = id
	}
	s.mu.Unlock()

	writeJSON(w, http.StatusCreated, in)
}

// handleUpdateWorkflow serves PUT /api/v1/workflows/{id}.
func (s *Server) handleUpdateWorkflow(w http.ResponseWriter, id string, body []byte) {
	var in n8n.Workflow
	if err := json.Unmarshal(body, &in); err != nil {
		writeJSONError(w, http.StatusBadRequest, "invalid_json", "invalid workflow payload")
		return
	}

	s.mu.Lock()
	existing, ok := s.workflows[id]
	if !ok {
		s.mu.Unlock()
		writeJSONError(w, http.StatusNotFound, "not_found", "workflow not found")
		return
	}
	now := s.now().UTC()
	in.ID = id
	in.CreatedAt = existing.CreatedAt
	in.UpdatedAt = &now
	s.workflows[id] = in
	s.mu.Unlock()

	writeJSON(w, http.StatusOK, in)
}

// handleSetWorkflowActive serves POST /api/v1/workflows/{id}/publish and /unpublish.
func (s *Server) handleSetWorkflowActive(w http.ResponseWriter, id string, active bool) {
	s.mu.Lock()
	wf, ok := s.workflows[id]
	if !ok {
		s.mu.Unlock()
		writeJSONError(w, http.StatusNotFound, "not_found", "workflow not found")
		return
	}
	now := s.now().UTC()
	wf.Active = active
	wf.UpdatedAt = &now
	s.workflows[id] = wf
	s.mu.Unlock()

	writeJSON(w, http.StatusOK, wf)
}

// handleDeleteWorkflow serves DELETE /api/v1/workflows/{id}.
func (s *Server) handleDeleteWorkflow(w http.ResponseWriter, id string) {
	s.mu.Lock()
	wf, ok := s.workflows[id]
	if !ok {
		s.mu.Unlock()
		writeJSONError(w, http.StatusNotFound, "not_found", "workflow not found")
		return
	}
	delete(s.workflows, id)
	s.mu.Unlock()

	writeJSON(w, http.StatusOK, wf)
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

// writeJSONError writes a JSON error payload compatible with [*n8n.APIError].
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
// compatible with [*n8n.APIError.Errors].
func WriteErrors(w http.ResponseWriter, status int, items ...n8n.ErrorItem) {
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
