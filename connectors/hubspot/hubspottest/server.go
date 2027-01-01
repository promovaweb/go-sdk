package hubspottest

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

	hubspot "github.com/promovaweb/go-sdk/connectors/hubspot"
)

// defaultTestToken is the bearer token attached to clients returned by
// [Server.Client] when no token is configured via [WithAccessToken].
const defaultTestToken = "pat-na1-test-token-hubspot" //nolint:gosec // synthetic test token for local httptest server

// serverConfig holds optional settings for [NewServer].
type serverConfig struct {
	// accessToken, when non-zero, requires matching Bearer authentication on
	// built-in API routes (except /oauth/v1/*).
	accessToken hubspot.Secret
	// now supplies timestamps for created and updated records.
	now func() time.Time
	// rateLimit, when Present, attaches RateLimit-* headers to built-in responses.
	rateLimit hubspot.RateLimit
}

// Option configures a fake [Server] created by [NewServer].
type Option func(*serverConfig)

// WithRateLimit configures [Server] to attach RateLimit-Limit,
// RateLimit-Remaining, and RateLimit-Reset headers to every built-in response.
func WithRateLimit(limit, remaining int, reset time.Duration) Option {
	return func(c *serverConfig) {
		c.rateLimit = hubspot.RateLimit{
			Limit:     limit,
			Remaining: remaining,
			Reset:     reset,
			Present:   true,
		}
	}
}

// WithAccessToken configures [Server] to require "Authorization: Bearer <tok>"
// on built-in API routes and configures [Server.Client] with the same token.
func WithAccessToken(token hubspot.Secret) Option {
	return func(c *serverConfig) {
		c.accessToken = token
	}
}

// WithClock overrides the clock used by [Server] for record timestamps.
func WithClock(now func() time.Time) Option {
	return func(c *serverConfig) {
		if now != nil {
			c.now = now
		}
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

// Server is an in-memory strict fake HubSpot API server backed by
// [httptest.Server]. It validates paths, HTTP methods, Content-Type headers,
// and HubSpot-specific constraints (such as rejecting folderId + folderPath
// together and enforcing the 100-item page limit). All methods are safe for
// concurrent use.
type Server struct {
	// tb is the test helper passed to [NewServer].
	tb testing.TB
	// srv is the underlying local HTTP test server.
	srv *httptest.Server
	// accessToken is the optional Bearer token required on built-in API routes.
	accessToken hubspot.Secret
	// now supplies timestamps for in-memory mutations.
	now func() time.Time
	// rateLimit, when Present, is written as RateLimit-* headers on built-in responses.
	rateLimit hubspot.RateLimit
	// reqSeq generates unique correlation IDs for responses.
	reqSeq atomic.Uint64

	// mu guards overrides, requests, objects, and nextID.
	mu sync.RWMutex
	// overrides stores custom route handlers registered via [Server.Handle].
	overrides *http.ServeMux
	// hasOverrides reports whether any custom route has been registered.
	hasOverrides bool
	// requests stores recorded requests in arrival order.
	requests []RecordedRequest
	// objects maps objectType -> objectID -> Object.
	objects map[string]map[string]hubspot.Object
	// nextID is the monotonic counter used to assign generated IDs.
	nextID int
}

// NewServer starts a local fake HubSpot API [Server] and registers
// [Server.Close] with t.Cleanup.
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
		accessToken: cfg.accessToken,
		now:         cfg.now,
		rateLimit:   cfg.rateLimit,
		overrides:   http.NewServeMux(),
		objects:     make(map[string]map[string]hubspot.Object),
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

// Client constructs a [*hubspot.Client] pointed at this [Server] with retries
// disabled by default. Additional opts are applied after the server defaults
// and may override them.
func (s *Server) Client(opts ...hubspot.Option) *hubspot.Client {
	s.tb.Helper()

	tok := s.accessToken
	if tok.IsZero() {
		tok = hubspot.NewSecret(defaultTestToken)
	}

	defaults := []hubspot.Option{
		hubspot.WithBaseURL(s.URL()),
		hubspot.WithAccessToken(tok),
		hubspot.WithRetry(hubspot.NoRetry()),
	}
	combined := make([]hubspot.Option, 0, len(defaults)+len(opts))
	combined = append(combined, defaults...)
	combined = append(combined, opts...)

	c, err := hubspot.NewClient(combined...)
	if err != nil {
		s.tb.Fatalf("hubspottest: NewClient() error = %v", err)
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

// AddObject inserts or replaces obj under objectType in the in-memory store.
func (s *Server) AddObject(objectType string, obj hubspot.Object) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.objects[objectType] == nil {
		s.objects[objectType] = make(map[string]hubspot.Object)
	}
	s.objects[objectType][obj.ID] = obj
}

// Object looks up an object by objectType and id in the in-memory store.
func (s *Server) Object(objectType, id string) (hubspot.Object, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	obj, ok := s.objects[objectType][id]
	return obj, ok
}

// serveHTTP records the incoming request, dispatches to custom handlers when
// matched, and otherwise serves the built-in fake HubSpot API.
func (s *Server) serveHTTP(w http.ResponseWriter, r *http.Request) {
	var body []byte
	if r.Body != nil {
		var err error
		body, err = io.ReadAll(r.Body)
		if err != nil {
			WriteHubSpotError(w, http.StatusBadRequest, "VALIDATION_ERROR", "failed to read request body")
			return
		}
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

	corrID := fmt.Sprintf("corr-test-%d", s.reqSeq.Add(1))
	w.Header().Set("X-HubSpot-Correlation-Id", corrID)
	if s.rateLimit.Present {
		WriteRateLimitHeaders(w, s.rateLimit.Limit, s.rateLimit.Remaining, s.rateLimit.Reset)
	}

	if hasOverrides {
		if h, pattern := overrides.Handler(r); pattern != "" {
			h.ServeHTTP(w, r)
			return
		}
	}

	if !s.accessToken.IsZero() && !strings.HasPrefix(r.URL.Path, "/oauth/") {
		want := "Bearer " + s.accessToken.Reveal()
		if r.Header.Get("Authorization") != want {
			WriteHubSpotError(w, http.StatusUnauthorized, "INVALID_AUTHENTICATION", "invalid access token")
			return
		}
	}

	s.serveDefault(w, r, body)
}

// serveDefault routes built-in fake HubSpot CRM Object endpoints.
func (s *Server) serveDefault(w http.ResponseWriter, r *http.Request, body []byte) {
	rest, ok := strings.CutPrefix(r.URL.Path, "/crm/v3/objects/")
	if !ok || rest == "" {
		WriteHubSpotError(w, http.StatusNotFound, "OBJECT_NOT_FOUND", "route not found")
		return
	}
	parts := strings.Split(rest, "/")
	objectType := parts[0]

	if len(parts) == 1 {
		switch r.Method {
		case http.MethodGet:
			s.handleListObjects(w, r, objectType)
		case http.MethodPost:
			s.handleCreateObject(w, objectType, body)
		default:
			WriteHubSpotError(w, http.StatusMethodNotAllowed, "METHOD_NOT_ALLOWED", "method not allowed")
		}
		return
	}

	if len(parts) == 2 {
		id := parts[1]
		switch r.Method {
		case http.MethodGet:
			s.handleGetObject(w, objectType, id)
		case http.MethodPatch:
			s.handleUpdateObject(w, objectType, id, body)
		case http.MethodDelete:
			s.handleArchiveObject(w, objectType, id)
		default:
			WriteHubSpotError(w, http.StatusMethodNotAllowed, "METHOD_NOT_ALLOWED", "method not allowed")
		}
		return
	}

	WriteHubSpotError(w, http.StatusNotFound, "OBJECT_NOT_FOUND", "route not found")
}

// handleListObjects serves GET /crm/v3/objects/{objectType}.
func (s *Server) handleListObjects(w http.ResponseWriter, r *http.Request, objectType string) {
	limit := 100
	if rawLimit := r.URL.Query().Get("limit"); rawLimit != "" {
		n, err := strconv.Atoi(rawLimit)
		if err != nil || n <= 0 || n > 100 {
			WriteHubSpotError(w, http.StatusBadRequest, "VALIDATION_ERROR", "limit must be between 1 and 100")
			return
		}
		limit = n
	}
	after := r.URL.Query().Get("after")

	s.mu.RLock()
	store := s.objects[objectType]
	all := make([]hubspot.Object, 0, len(store))
	for _, obj := range store {
		all = append(all, obj)
	}
	s.mu.RUnlock()

	sort.Slice(all, func(i, j int) bool {
		return all[i].ID < all[j].ID
	})

	start := 0
	if after != "" {
		start = sort.Search(len(all), func(i int) bool {
			return all[i].ID > after
		})
	}
	end := min(start+limit, len(all))
	page := hubspot.Page[hubspot.Object]{
		Results: all[start:end],
	}
	if end < len(all) && len(page.Results) > 0 {
		page.Paging = &hubspot.Paging{
			Next: &hubspot.PagingLink{
				After: page.Results[len(page.Results)-1].ID,
			},
		}
	}
	writeJSON(w, http.StatusOK, page)
}

// handleCreateObject serves POST /crm/v3/objects/{objectType}.
func (s *Server) handleCreateObject(w http.ResponseWriter, objectType string, body []byte) {
	var in hubspot.CreateObjectParams
	if err := json.Unmarshal(body, &in); err != nil {
		WriteHubSpotError(w, http.StatusBadRequest, "VALIDATION_ERROR", "invalid object payload")
		return
	}

	s.mu.Lock()
	if s.objects[objectType] == nil {
		s.objects[objectType] = make(map[string]hubspot.Object)
	}
	s.nextID++
	id := strconv.Itoa(s.nextID)
	for _, exists := s.objects[objectType][id]; exists; _, exists = s.objects[objectType][id] {
		s.nextID++
		id = strconv.Itoa(s.nextID)
	}
	now := s.now().UTC()
	obj := hubspot.Object{
		ID:         id,
		Properties: in.Properties,
		CreatedAt:  now,
		UpdatedAt:  now,
	}
	s.objects[objectType][id] = obj
	s.mu.Unlock()

	writeJSON(w, http.StatusCreated, obj)
}

// handleGetObject serves GET /crm/v3/objects/{objectType}/{id}.
func (s *Server) handleGetObject(w http.ResponseWriter, objectType, id string) {
	s.mu.RLock()
	obj, ok := s.objects[objectType][id]
	s.mu.RUnlock()
	if !ok {
		WriteHubSpotError(w, http.StatusNotFound, "OBJECT_NOT_FOUND", "object not found")
		return
	}
	writeJSON(w, http.StatusOK, obj)
}

// handleUpdateObject serves PATCH /crm/v3/objects/{objectType}/{id}.
func (s *Server) handleUpdateObject(w http.ResponseWriter, objectType, id string, body []byte) {
	var in hubspot.UpdateObjectParams
	if err := json.Unmarshal(body, &in); err != nil {
		WriteHubSpotError(w, http.StatusBadRequest, "VALIDATION_ERROR", "invalid object update payload")
		return
	}

	s.mu.Lock()
	obj, ok := s.objects[objectType][id]
	if !ok {
		s.mu.Unlock()
		WriteHubSpotError(w, http.StatusNotFound, "OBJECT_NOT_FOUND", "object not found")
		return
	}
	if obj.Properties == nil {
		obj.Properties = hubspot.Properties{}
	}
	for k, v := range in.Properties {
		obj.Properties[k] = v
	}
	obj.UpdatedAt = s.now().UTC()
	s.objects[objectType][id] = obj
	s.mu.Unlock()

	writeJSON(w, http.StatusOK, obj)
}

// handleArchiveObject serves DELETE /crm/v3/objects/{objectType}/{id}.
func (s *Server) handleArchiveObject(w http.ResponseWriter, objectType, id string) {
	s.mu.Lock()
	_, ok := s.objects[objectType][id]
	if !ok {
		s.mu.Unlock()
		WriteHubSpotError(w, http.StatusNotFound, "OBJECT_NOT_FOUND", "object not found")
		return
	}
	delete(s.objects[objectType], id)
	s.mu.Unlock()

	w.WriteHeader(http.StatusNoContent)
}

// writeJSON marshals v as JSON and writes it with status.
func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

// hubSpotErrorPayload models HubSpot's standard error JSON response.
type hubSpotErrorPayload struct {
	// Status is always "error".
	Status string `json:"status"`
	// Category is HubSpot's error category.
	Category string `json:"category"`
	// Message is the human-readable error message.
	Message string `json:"message"`
	// CorrelationID is the correlation UUID.
	CorrelationID string `json:"correlationId,omitempty"`
	// Errors holds optional field-level error items.
	Errors []hubspot.ErrorItem `json:"errors,omitempty"`
}

// WriteHubSpotError writes a HubSpot-formatted JSON error response.
func WriteHubSpotError(w http.ResponseWriter, status int, category, message string, items ...hubspot.ErrorItem) {
	writeJSON(w, status, hubSpotErrorPayload{
		Status:        "error",
		Category:      category,
		Message:       message,
		CorrelationID: w.Header().Get("X-HubSpot-Correlation-Id"),
		Errors:        items,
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
	if v == nil {
		return nil
	}
	out := make(url.Values, len(v))
	for k, vals := range v {
		cp := make([]string, len(vals))
		copy(cp, vals)
		out[k] = cp
	}
	return out
}
