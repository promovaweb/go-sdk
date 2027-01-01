package brevotest

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"sync"
	"testing"

	brevo "github.com/promovaweb/go-sdk/connectors/brevo"
)

// DefaultAPIKey is the default fake api-key accepted by [Server].
const DefaultAPIKey = "xkeysib-test-fake-key-000000" //nolint:gosec // synthetic test API key for in-memory fake server

// DefaultPartnerKey is the default fake partner-key accepted by [Server] on
// /corporate/* routes.
const DefaultPartnerKey = "xkeysib-test-partner-key-000000"

// RecordedRequest captures an HTTP request received by [Server].
type RecordedRequest struct {
	// Method is the HTTP method of the request.
	Method string
	// Path is the request URL path.
	Path string
	// RawQuery is the raw URL query string.
	RawQuery string
	// Header is a cloned copy of the request headers.
	Header http.Header
	// Body is a copy of the raw request body bytes.
	Body []byte
}

// Server is an in-memory fake Brevo API v3 HTTP server backed by
// [httptest.Server]. It never sends real emails, SMS, or WhatsApp messages.
type Server struct {
	// srv is the underlying httptest server.
	srv *httptest.Server
	// apiKey is the expected api-key header value.
	apiKey string
	// partnerKey is the expected partner-key header value on /corporate/* routes.
	partnerKey string

	// mu guards all mutable server state.
	mu sync.Mutex
	// handlers stores custom route overrides keyed by "METHOD /path".
	handlers map[string]http.HandlerFunc
	// requests records every HTTP request received by the server.
	requests []RecordedRequest
	// contacts stores in-memory fake contacts keyed by ID.
	contacts map[int64]brevo.Contact
	// nextContactID is the next numeric ID assigned to a created contact.
	nextContactID int64
	// idempotency stores previously seen transactional email idempotency keys.
	idempotency map[string]string
	// nextMsgSeq increments for each generated fake message ID.
	nextMsgSeq int64
}

// ServerOption configures a fake [Server] created by [NewServer].
type ServerOption func(*Server)

// WithAPIKey overrides the api-key header value expected by [Server].
func WithAPIKey(key string) ServerOption {
	return func(s *Server) {
		s.apiKey = key
	}
}

// WithPartnerKey overrides the partner-key header value expected by [Server] on
// /corporate/* routes.
func WithPartnerKey(key string) ServerOption {
	return func(s *Server) {
		s.partnerKey = key
	}
}

// NewServer starts a new in-memory fake Brevo API v3 [Server] and registers
// its shutdown via tb.Cleanup.
func NewServer(tb testing.TB, opts ...ServerOption) *Server {
	tb.Helper()
	s := &Server{
		apiKey:        DefaultAPIKey,
		partnerKey:    DefaultPartnerKey,
		handlers:      make(map[string]http.HandlerFunc),
		contacts:      make(map[int64]brevo.Contact),
		nextContactID: 1,
		idempotency:   make(map[string]string),
	}
	for _, opt := range opts {
		if opt != nil {
			opt(s)
		}
	}
	s.srv = httptest.NewServer(http.HandlerFunc(s.serveHTTP))
	tb.Cleanup(s.srv.Close)
	return s
}

// URL returns the base URL of the fake Brevo API v3 server (including /v3).
func (s *Server) URL() string {
	return s.srv.URL + "/v3"
}

// Client returns a [*brevo.Client] configured to talk to s with the server's
// fake API key, partner key, and [brevo.NoRetry]. Additional opts override
// these defaults.
func (s *Server) Client(tb testing.TB, opts ...brevo.Option) *brevo.Client {
	tb.Helper()
	baseOpts := []brevo.Option{
		brevo.WithBaseURL(s.URL()),
		brevo.WithAPIKey(brevo.NewSecret(s.apiKey)),
		brevo.WithPartnerKey(brevo.NewSecret(s.partnerKey)),
		brevo.WithRetry(brevo.NoRetry()),
	}
	baseOpts = append(baseOpts, opts...)
	c, _ := brevo.NewClient(baseOpts...)
	return c
}

// Handle registers a custom [http.HandlerFunc] for method and path (relative to
// /v3, for example "/account" or "/smtp/email").
func (s *Server) Handle(method, path string, fn http.HandlerFunc) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !strings.HasPrefix(path, "/v3") {
		path = "/v3" + path
	}
	s.handlers[strings.ToUpper(method)+" "+path] = fn
}

// Requests returns a snapshot of all HTTP requests received by s so far.
func (s *Server) Requests() []RecordedRequest {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make([]RecordedRequest, len(s.requests))
	copy(out, s.requests)
	return out
}

// serveHTTP authenticates, records, and dispatches incoming requests.
func (s *Server) serveHTTP(w http.ResponseWriter, r *http.Request) {
	body, _ := io.ReadAll(r.Body)
	rec := RecordedRequest{
		Method:   r.Method,
		Path:     r.URL.Path,
		RawQuery: r.URL.RawQuery,
		Header:   r.Header.Clone(),
		Body:     body,
	}

	s.mu.Lock()
	s.requests = append(s.requests, rec)
	custom := s.handlers[r.Method+" "+r.URL.Path]
	s.mu.Unlock()

	if custom != nil {
		r.Body = io.NopCloser(strings.NewReader(string(body)))
		custom(w, r)
		return
	}

	if strings.HasPrefix(r.URL.Path, "/v3/corporate") {
		if r.Header.Get("partner-key") != s.partnerKey && r.Header.Get("api-key") != s.apiKey {
			writeBrevoError(w, http.StatusUnauthorized, "unauthorized", "Key not found")
			return
		}
	} else if r.Header.Get("api-key") != s.apiKey {
		writeBrevoError(w, http.StatusUnauthorized, "unauthorized", "Key not found")
		return
	}

	rel := strings.TrimPrefix(r.URL.Path, "/v3")
	switch {
	case r.Method == http.MethodGet && rel == "/account":
		writeJSON(w, http.StatusOK, map[string]any{
			"email":       "account@brevo.example",
			"firstName":   "Ada",
			"lastName":    "Lovelace",
			"companyName": "Example Co",
		})
	case r.Method == http.MethodPost && rel == "/smtp/email":
		s.handleSendEmail(w, body)
	case r.Method == http.MethodPost && rel == "/contacts":
		s.handleCreateContact(w, body)
	case r.Method == http.MethodGet && rel == "/contacts":
		s.handleListContacts(w)
	case strings.HasPrefix(rel, "/contacts/"):
		s.handleContactByID(w, r, strings.TrimPrefix(rel, "/contacts/"))
	default:
		writeBrevoError(w, http.StatusNotFound, "document_not_found", "Resource not found")
	}
}

// handleSendEmail handles POST /v3/smtp/email with idempotencyKey support.
func (s *Server) handleSendEmail(w http.ResponseWriter, body []byte) {
	var payload struct {
		Headers map[string]any `json:"headers"`
	}
	if err := json.Unmarshal(body, &payload); err != nil {
		writeBrevoError(w, http.StatusBadRequest, "invalid_parameter", "Malformed JSON")
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if key, ok := payload.Headers["idempotencyKey"].(string); ok && key != "" {
		if existing, found := s.idempotency[key]; found {
			writeJSON(w, http.StatusCreated, map[string]string{"messageId": existing})
			return
		}
		s.nextMsgSeq++
		msgID := fmt.Sprintf("<msg-%d@brevo.example>", s.nextMsgSeq)
		s.idempotency[key] = msgID
		writeJSON(w, http.StatusCreated, map[string]string{"messageId": msgID})
		return
	}
	s.nextMsgSeq++
	writeJSON(w, http.StatusCreated, map[string]string{
		"messageId": fmt.Sprintf("<msg-%d@brevo.example>", s.nextMsgSeq),
	})
}

// handleCreateContact handles POST /v3/contacts.
func (s *Server) handleCreateContact(w http.ResponseWriter, body []byte) {
	var payload struct {
		Email string `json:"email"`
	}
	if err := json.Unmarshal(body, &payload); err != nil || payload.Email == "" {
		writeBrevoError(w, http.StatusBadRequest, "invalid_parameter", "email is required")
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	id := s.nextContactID
	s.nextContactID++
	s.contacts[id] = brevo.Contact{
		ID:    id,
		Email: payload.Email,
	}
	writeJSON(w, http.StatusCreated, map[string]int64{"id": id})
}

// handleListContacts handles GET /v3/contacts.
func (s *Server) handleListContacts(w http.ResponseWriter) {
	s.mu.Lock()
	defer s.mu.Unlock()
	list := make([]brevo.Contact, 0, len(s.contacts))
	for _, c := range s.contacts {
		list = append(list, c)
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"contacts": list,
		"count":    len(list),
	})
}

// handleContactByID handles GET and DELETE /v3/contacts/{identifier}.
func (s *Server) handleContactByID(w http.ResponseWriter, r *http.Request, decoded string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	var foundID int64
	if id, err := strconv.ParseInt(decoded, 10, 64); err == nil {
		if _, ok := s.contacts[id]; ok {
			foundID = id
		}
	} else {
		for id, c := range s.contacts {
			if strings.EqualFold(c.Email, decoded) {
				foundID = id
				break
			}
		}
	}
	if foundID == 0 {
		writeBrevoError(w, http.StatusNotFound, "document_not_found", "Contact does not exist")
		return
	}
	switch r.Method {
	case http.MethodGet:
		writeJSON(w, http.StatusOK, s.contacts[foundID])
	case http.MethodDelete:
		delete(s.contacts, foundID)
		w.WriteHeader(http.StatusNoContent)
	default:
		writeBrevoError(w, http.StatusMethodNotAllowed, "method_not_allowed", "Method not allowed")
	}
}

// writeJSON encodes v as JSON with the given HTTP status code.
func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

// writeBrevoError writes a standard Brevo JSON error payload.
func writeBrevoError(w http.ResponseWriter, status int, code, message string) {
	writeJSON(w, status, map[string]string{
		"code":    code,
		"message": message,
	})
}
