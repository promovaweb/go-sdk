package chatwoottest

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"sync"
	"testing"

	"github.com/promovaweb/go-sdk/connectors/chatwoot"
)

// Default fake tokens accepted by [NewServer] unless overridden by options.
const (
	// DefaultAPIToken is the default Application API token accepted by [Server].
	DefaultAPIToken = "cw_app_test_token" //nolint:gosec // test fixture token
	// DefaultPlatformToken is the default Platform API token accepted by [Server].
	DefaultPlatformToken = "cw_platform_test_token" //nolint:gosec // test fixture token
	// DefaultInboxIdentifier is the default Client API inbox_identifier accepted by [Server].
	DefaultInboxIdentifier = "inbox_pub_test"
)

// RecordedRequest captures a sanitized summary of an HTTP request received by
// [Server].
type RecordedRequest struct {
	// Method is the HTTP request method.
	Method string
	// Path is the request URL path.
	Path string
	// Query is the raw URL query string.
	Query string
	// ContentType is the request Content-Type header.
	ContentType string
	// AuthScheme is "bearer", "api_key", or "" depending on the auth header sent.
	AuthScheme string
}

// ServerOption configures a fake [Server] created by [NewServer].
type ServerOption func(*Server)

// WithAPIToken overrides the Application API token expected by [Server].
func WithAPIToken(token string) ServerOption {
	return func(s *Server) {
		if token != "" {
			s.apiToken = token
		}
	}
}

// WithPlatformToken overrides the Platform API token expected by [Server].
func WithPlatformToken(token string) ServerOption {
	return func(s *Server) {
		if token != "" {
			s.platformToken = token
		}
	}
}

// WithInboxIdentifier overrides the Client API inbox_identifier accepted by [Server].
func WithInboxIdentifier(id string) ServerOption {
	return func(s *Server) {
		if id != "" {
			s.inboxIdentifier = id
		}
	}
}

// queuedResponse represents a one-shot synthetic HTTP response queued via
// [Server.NextError], [Server.NextRateLimit], or [Server.NextMultiError].
type queuedResponse struct {
	// status is the HTTP status code to write.
	status int
	// headers are optional response headers to attach.
	headers http.Header
	// body is the raw response body bytes.
	body []byte
}

// Server is a strict in-memory fake Chatwoot API server supporting Application,
// Client, and Platform APIs with surface-level credential isolation.
type Server struct {
	// srv is the underlying httptest HTTP server.
	srv *httptest.Server
	// apiToken is the expected Application API token.
	apiToken string
	// platformToken is the expected Platform API token.
	platformToken string
	// inboxIdentifier is the expected Client API inbox_identifier.
	inboxIdentifier string

	// mu guards recorded requests and queued synthetic responses.
	mu sync.Mutex
	// requests records every request handled by the server.
	requests []RecordedRequest
	// queue holds one-shot synthetic responses consumed in FIFO order.
	queue []queuedResponse
}

// NewServer starts a strict in-memory fake Chatwoot server and registers
// automatic cleanup with t.Cleanup.
func NewServer(t testing.TB, opts ...ServerOption) *Server {
	t.Helper()
	s := &Server{
		apiToken:        DefaultAPIToken,
		platformToken:   DefaultPlatformToken,
		inboxIdentifier: DefaultInboxIdentifier,
	}
	for _, opt := range opts {
		if opt != nil {
			opt(s)
		}
	}
	s.srv = httptest.NewServer(http.HandlerFunc(s.serveHTTP))
	t.Cleanup(s.srv.Close)
	return s
}

// URL returns the base URL of the fake server (for example, "http://127.0.0.1:xxxxx").
func (s *Server) URL() string {
	return s.srv.URL
}

// Client returns an Application API [*chatwoot.Client] pointed at s with
// Bearer authentication using s's Application API token.
func (s *Server) Client(opts ...chatwoot.Option) (*chatwoot.Client, error) {
	baseOpts := []chatwoot.Option{
		chatwoot.WithBaseURL(s.srv.URL),
		chatwoot.WithBearerToken(chatwoot.NewSecret(s.apiToken)),
	}
	baseOpts = append(baseOpts, opts...)
	return chatwoot.NewClient(baseOpts...)
}

// PlatformClient returns a Platform API [*chatwoot.PlatformClient] pointed at s
// with Bearer authentication using s's Platform App token.
func (s *Server) PlatformClient(opts ...chatwoot.Option) (*chatwoot.PlatformClient, error) {
	baseOpts := []chatwoot.Option{
		chatwoot.WithBaseURL(s.srv.URL),
		chatwoot.WithBearerToken(chatwoot.NewSecret(s.platformToken)),
	}
	baseOpts = append(baseOpts, opts...)
	return chatwoot.NewPlatformClient(baseOpts...)
}

// PublicClient returns a Client API [*chatwoot.PublicClient] pointed at s with
// no credential headers.
func (s *Server) PublicClient(opts ...chatwoot.Option) (*chatwoot.PublicClient, error) {
	baseOpts := []chatwoot.Option{
		chatwoot.WithBaseURL(s.srv.URL),
	}
	baseOpts = append(baseOpts, opts...)
	return chatwoot.NewPublicClient(baseOpts...)
}

// Requests returns a snapshot of all requests received by the server so far.
func (s *Server) Requests() []RecordedRequest {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make([]RecordedRequest, len(s.requests))
	copy(out, s.requests)
	return out
}

// NextError queues a one-shot JSON error response {"error": message}.
func (s *Server) NextError(status int, message string) {
	body, _ := json.Marshal(map[string]string{"error": message})
	s.mu.Lock()
	s.queue = append(s.queue, queuedResponse{status: status, body: body})
	s.mu.Unlock()
}

// NextMultiError queues a one-shot Chatwoot validation error response with
// description and errors[].
func (s *Server) NextMultiError(status int, description string, items []chatwoot.ErrorItem) {
	rawItems := make([]map[string]string, 0, len(items))
	for _, it := range items {
		rawItems = append(rawItems, map[string]string{
			"field":   it.Field,
			"message": it.Description,
			"code":    it.Code,
		})
	}
	body, _ := json.Marshal(map[string]any{
		"description": description,
		"errors":      rawItems,
	})
	s.mu.Lock()
	s.queue = append(s.queue, queuedResponse{status: status, body: body})
	s.mu.Unlock()
}

// NextRateLimit queues a one-shot 429 Too Many Requests response with
// Retry-After and JSON retry_after matching Chatwoot's Rack::Attack responder.
func (s *Server) NextRateLimit(retryAfterSeconds int) {
	h := make(http.Header)
	h.Set("Retry-After", strconv.Itoa(retryAfterSeconds))
	body, _ := json.Marshal(map[string]any{
		"error":       "Too many requests. Retry after " + strconv.Itoa(retryAfterSeconds) + " seconds.",
		"retry_after": retryAfterSeconds,
	})
	s.mu.Lock()
	s.queue = append(s.queue, queuedResponse{status: http.StatusTooManyRequests, headers: h, body: body})
	s.mu.Unlock()
}

// serveHTTP dispatches incoming requests with strict surface, authentication,
// path, method, and payload checks.
func (s *Server) serveHTTP(w http.ResponseWriter, r *http.Request) {
	token, scheme := extractToken(r)

	s.mu.Lock()
	s.requests = append(s.requests, RecordedRequest{
		Method:      r.Method,
		Path:        r.URL.Path,
		Query:       r.URL.RawQuery,
		ContentType: r.Header.Get("Content-Type"),
		AuthScheme:  scheme,
	})
	var queued *queuedResponse
	if len(s.queue) > 0 {
		q := s.queue[0]
		s.queue = s.queue[1:]
		queued = &q
	}
	s.mu.Unlock()

	if queued != nil {
		for k, vals := range queued.headers {
			for _, v := range vals {
				w.Header().Add(k, v)
			}
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(queued.status)
		_, _ = w.Write(queued.body)
		return
	}

	path := r.URL.Path
	switch {
	case strings.HasPrefix(path, "/api/v1/") || strings.HasPrefix(path, "/api/v2/"):
		if token == "" || token != s.apiToken {
			writeJSONError(w, http.StatusUnauthorized, "You need to sign in or sign up before continuing.")
			return
		}
		s.handleApplication(w, r)
	case strings.HasPrefix(path, "/platform/api/v1/"):
		if token == "" || token != s.platformToken {
			writeJSONError(w, http.StatusUnauthorized, "Non permissible resource")
			return
		}
		s.handlePlatform(w, r)
	case strings.HasPrefix(path, "/public/api/v1/"):
		if token != "" || r.Header.Get("Authorization") != "" || r.Header.Get(chatwoot.APIAccessTokenHeader) != "" {
			writeJSONError(w, http.StatusBadRequest, "Public API must not receive credential headers")
			return
		}
		s.handlePublic(w, r)
	default:
		writeJSONError(w, http.StatusNotFound, "Resource could not be found")
	}
}

// extractToken reads either Authorization: Bearer <token> or api_access_token.
func extractToken(r *http.Request) (string, string) {
	if auth := strings.TrimSpace(r.Header.Get("Authorization")); auth != "" {
		if tok, ok := strings.CutPrefix(auth, "Bearer "); ok {
			return strings.TrimSpace(tok), "bearer"
		}
	}
	if key := strings.TrimSpace(r.Header.Get(chatwoot.APIAccessTokenHeader)); key != "" {
		return key, "api_key"
	}
	return "", ""
}

// handleApplication routes and validates Application API requests.
func (s *Server) handleApplication(w http.ResponseWriter, r *http.Request) {
	segs := splitPath(r.URL.Path)

	// /api/v1/profile
	if len(segs) == 3 && segs[1] == "v1" && segs[2] == "profile" {
		switch r.Method {
		case http.MethodGet:
			writeJSON(w, http.StatusOK, map[string]any{
				"id": 1, "name": "Agent One", "email": "agent@example.com", "pubsub_token": "ps_tok",
				"accounts": []map[string]any{{"id": 1, "name": "Acme", "role": "administrator"}},
			})
		case http.MethodPut:
			if strings.HasPrefix(r.Header.Get("Content-Type"), "multipart/form-data") {
				r.Body = http.MaxBytesReader(w, r.Body, 4<<20)
				if err := r.ParseMultipartForm(4 << 20); err != nil { //nolint:gosec // body bounded by http.MaxBytesReader above
					writeJSONError(w, http.StatusBadRequest, "Invalid multipart body")
					return
				}
			} else if !validateOptionalJSONBody(w, r) {
				return
			}
			writeJSON(w, http.StatusOK, map[string]any{"id": 1, "name": "Agent Updated", "email": "agent@example.com"})
		default:
			writeJSONError(w, http.StatusMethodNotAllowed, "Method not allowed")
		}
		return
	}

	// /api/v2/accounts/{account_id}/...
	if len(segs) >= 5 && segs[1] == "v2" && segs[2] == "accounts" {
		if !isPositiveInt(segs[3]) {
			writeJSONError(w, http.StatusBadRequest, "Invalid account_id")
			return
		}
		s.handleReportsV2(w, r, segs[4:])
		return
	}

	// /api/v1/accounts/{account_id}[/...]
	if len(segs) < 4 || segs[1] != "v1" || segs[2] != "accounts" || !isPositiveInt(segs[3]) {
		writeJSONError(w, http.StatusNotFound, "Resource could not be found")
		return
	}
	sub := segs[4:]
	if len(sub) == 0 {
		switch r.Method {
		case http.MethodGet:
			writeJSON(w, http.StatusOK, map[string]any{"id": 1, "name": "Acme", "locale": "pt_BR"})
		case http.MethodPatch:
			if !validateJSONBody(w, r) {
				return
			}
			writeJSON(w, http.StatusOK, map[string]any{"id": 1, "name": "Acme Updated", "locale": "pt_BR"})
		default:
			writeJSONError(w, http.StatusMethodNotAllowed, "Method not allowed")
		}
		return
	}

	switch sub[0] {
	case "contacts":
		s.handleContacts(w, r, sub[1:])
	case "actions":
		if len(sub) == 2 && sub[1] == "contact_merge" && r.Method == http.MethodPost {
			if !validateJSONBody(w, r) {
				return
			}
			writeJSON(w, http.StatusOK, map[string]any{"id": 10, "name": "Merged Contact"})
			return
		}
		writeJSONError(w, http.StatusNotFound, "Resource could not be found")
	case "conversations":
		s.handleConversations(w, r, sub[1:])
	case "inboxes":
		s.handleInboxes(w, r, sub[1:])
	case "inbox_members":
		s.handleInboxMembers(w, r, sub[1:])
	case "branded_email_layout":
		s.handleBrandedEmailLayout(w, r, sub[1:])
	case "agents":
		s.handleCRUDList(w, r, sub[1:], map[string]any{"id": 2, "name": "Agent", "email": "a@example.com", "role": "agent"}, false)
	case "teams":
		s.handleTeams(w, r, sub[1:])
	case "labels":
		s.handleWrappedCRUD(w, r, sub[1:], map[string]any{"id": 3, "title": "vip", "color": "#1f93ff"})
	case "webhooks":
		s.handleWebhooks(w, r, sub[1:])
	case "agent_bots":
		s.handleCRUDList(w, r, sub[1:], map[string]any{"id": 4, "name": "Support Bot", "outgoing_url": "https://bot.example.com"}, true)
	case "canned_responses":
		s.handleCRUDList(w, r, sub[1:], map[string]any{"id": 5, "short_code": "hi", "content": "Hello!"}, false)
	case "custom_attribute_definitions":
		s.handleCRUDList(w, r, sub[1:], map[string]any{"id": 6, "attribute_key": "plan", "attribute_display_name": "Plan", "attribute_display_type": "text", "attribute_model": "contact_attribute"}, true)
	case "custom_filters":
		s.handleCRUDList(w, r, sub[1:], map[string]any{"id": 7, "name": "Open VIP", "filter_type": "conversation"}, true)
	case "automation_rules":
		s.handleWrappedCRUD(w, r, sub[1:], map[string]any{"id": 8, "name": "Auto Tag", "event_name": "conversation_created", "active": true})
	case "campaigns":
		if (r.Method == http.MethodPost || r.Method == http.MethodPatch) && !validateCampaignEnvelope(w, r) {
			return
		}
		s.handleCRUDListNoBodyCheck(w, r, sub[1:], map[string]any{"id": 9, "title": "Welcome", "message": "Hi", "enabled": true})
	case "integrations":
		s.handleIntegrations(w, r, sub[1:])
	case "reporting_events":
		if len(sub) == 1 && r.Method == http.MethodGet {
			writeJSON(w, http.StatusOK, []map[string]any{{"id": 1, "name": "first_response", "value": 42.5, "created_at": 1735689600}})
			return
		}
		writeJSONError(w, http.StatusNotFound, "Resource could not be found")
	case "data_exports":
		s.handleDataExports(w, r, sub[1:])
	case "portals":
		s.handlePortals(w, r, sub[1:])
	case "audit_logs":
		if len(sub) == 1 && r.Method == http.MethodGet {
			page := queryPage(r)
			items := []map[string]any{{"id": int64(page), "action": "update", "auditable_type": "Account", "created_at": 1735689600}}
			total := 1
			if r.URL.Query().Get("q") == "multi" {
				total = 30
			}
			writeJSON(w, http.StatusOK, map[string]any{"audit_logs": items, "current_page": page, "per_page": 15, "total_entries": total})
			return
		}
		writeJSONError(w, http.StatusNotFound, "Resource could not be found")
	default:
		writeJSONError(w, http.StatusNotFound, "Resource could not be found")
	}
}

// handleContacts handles /api/v1/accounts/{account_id}/contacts/...
func (s *Server) handleContacts(w http.ResponseWriter, r *http.Request, rest []string) {
	contactObj := map[string]any{"id": 10, "name": "Jane Doe", "email": "jane@example.com", "created_at": 1735689600}
	if len(rest) == 0 {
		switch r.Method {
		case http.MethodGet:
			page := queryPage(r)
			total := 1
			if r.URL.Query().Get("sort") == "multi" {
				total = 20
			}
			writeJSON(w, http.StatusOK, map[string]any{
				"meta":    map[string]any{"count": total, "current_page": strconv.Itoa(page)},
				"payload": []any{contactObj},
			})
		case http.MethodPost:
			if !validateJSONBody(w, r) {
				return
			}
			writeJSON(w, http.StatusOK, map[string]any{"payload": map[string]any{"contact": contactObj}})
		default:
			writeJSONError(w, http.StatusMethodNotAllowed, "Method not allowed")
		}
		return
	}
	switch rest[0] {
	case "search":
		if r.Method != http.MethodGet || strings.TrimSpace(r.URL.Query().Get("q")) == "" {
			writeJSONError(w, http.StatusBadRequest, "Missing q parameter")
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"meta": map[string]any{"count": 1, "current_page": 1}, "payload": []any{contactObj}})
		return
	case "filter":
		if r.Method != http.MethodPost || !validateJSONBody(w, r) {
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"meta": map[string]any{"count": 1, "current_page": queryPage(r)}, "payload": []any{contactObj}})
		return
	case "export":
		if r.Method != http.MethodPost || !validateOptionalJSONBody(w, r) {
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"id": 50, "status": "queued"})
		return
	}
	if !isPositiveInt(rest[0]) {
		writeJSONError(w, http.StatusNotFound, "Resource could not be found")
		return
	}
	if len(rest) == 1 {
		switch r.Method {
		case http.MethodGet:
			writeJSON(w, http.StatusOK, map[string]any{"payload": contactObj})
		case http.MethodPut:
			if !validateJSONBody(w, r) {
				return
			}
			writeJSON(w, http.StatusOK, map[string]any{"payload": contactObj})
		case http.MethodDelete:
			writeJSON(w, http.StatusOK, map[string]any{"deleted": true})
		default:
			writeJSONError(w, http.StatusMethodNotAllowed, "Method not allowed")
		}
		return
	}
	if len(rest) == 2 {
		switch rest[1] {
		case "conversations":
			writeJSON(w, http.StatusOK, map[string]any{"payload": []map[string]any{{"id": 100, "status": "open", "created_at": 1735689600}}})
			return
		case "contactable_inboxes":
			writeJSON(w, http.StatusOK, map[string]any{"payload": []map[string]any{{"source_id": "src_1"}}})
			return
		case "contact_inboxes":
			if r.Method == http.MethodPost && validateJSONBody(w, r) {
				writeJSON(w, http.StatusOK, map[string]any{"source_id": "src_1"})
			}
			return
		case "labels":
			if r.Method == http.MethodGet {
				writeJSON(w, http.StatusOK, map[string]any{"payload": []string{"vip"}})
				return
			}
			if r.Method == http.MethodPost && validateJSONBody(w, r) {
				writeJSON(w, http.StatusOK, map[string]any{"payload": []string{"vip", "priority"}})
				return
			}
		}
	}
	writeJSONError(w, http.StatusNotFound, "Resource could not be found")
}

// handleConversations handles /api/v1/accounts/{account_id}/conversations/...
func (s *Server) handleConversations(w http.ResponseWriter, r *http.Request, rest []string) {
	convObj := map[string]any{"id": 100, "account_id": 1, "inbox_id": 1, "status": "open", "created_at": 1735689600}
	if len(rest) == 0 {
		switch r.Method {
		case http.MethodGet:
			total := 1
			if r.URL.Query().Get("q") == "multi" {
				total = 30
			}
			writeJSON(w, http.StatusOK, map[string]any{
				"data": map[string]any{
					"meta":    map[string]any{"mine_count": 1, "assigned_count": 1, "unassigned_count": 0, "all_count": total},
					"payload": []any{convObj},
				},
			})
		case http.MethodPost:
			if !validateJSONBody(w, r) {
				return
			}
			writeJSON(w, http.StatusOK, convObj)
		default:
			writeJSONError(w, http.StatusMethodNotAllowed, "Method not allowed")
		}
		return
	}
	switch rest[0] {
	case "meta":
		writeJSON(w, http.StatusOK, map[string]any{"meta": map[string]any{"mine_count": 2, "assigned_count": 3, "unassigned_count": 1, "all_count": 4}})
		return
	case "filter":
		if r.Method != http.MethodPost || !validateJSONBody(w, r) {
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"meta": map[string]any{"all_count": 1}, "payload": []any{convObj}})
		return
	}
	if !isPositiveInt(rest[0]) {
		writeJSONError(w, http.StatusNotFound, "Resource could not be found")
		return
	}
	if len(rest) == 1 {
		switch r.Method {
		case http.MethodGet:
			writeJSON(w, http.StatusOK, convObj)
		case http.MethodPatch:
			if !validateJSONBody(w, r) {
				return
			}
			writeJSON(w, http.StatusOK, convObj)
		default:
			writeJSONError(w, http.StatusMethodNotAllowed, "Method not allowed")
		}
		return
	}
	switch rest[1] {
	case "messages":
		s.handleMessages(w, r, rest[2:])
	case "assignments":
		if r.Method == http.MethodPost && validateJSONBody(w, r) {
			writeJSON(w, http.StatusOK, map[string]any{"id": 2, "name": "Agent"})
		}
	case "toggle_status":
		if r.Method == http.MethodPost && validateJSONBody(w, r) {
			writeJSON(w, http.StatusOK, map[string]any{"payload": map[string]any{"success": true, "current_status": "resolved", "conversation_id": 100, "account_id": 1}})
		}
	case "toggle_priority", "toggle_typing_status":
		if r.Method == http.MethodPost && validateJSONBody(w, r) {
			w.WriteHeader(http.StatusOK)
		}
	case "update_last_seen":
		if r.Method == http.MethodPost {
			writeJSON(w, http.StatusOK, convObj)
		}
	case "labels":
		if r.Method == http.MethodGet {
			writeJSON(w, http.StatusOK, map[string]any{"payload": []string{"support"}})
		} else if r.Method == http.MethodPost && validateJSONBody(w, r) {
			writeJSON(w, http.StatusOK, map[string]any{"payload": []string{"support", "urgent"}})
		}
	case "custom_attributes", "destroy_custom_attributes":
		if r.Method == http.MethodPost && validateJSONBody(w, r) {
			writeJSON(w, http.StatusOK, map[string]any{"custom_attributes": map[string]any{"plan": "pro"}})
		}
	case "reporting_events":
		writeJSON(w, http.StatusOK, []map[string]any{{"id": 1, "name": "first_response", "value": 12.0, "created_at": 1735689600}})
	default:
		writeJSONError(w, http.StatusNotFound, "Resource could not be found")
	}
}

// handleMessages handles /api/v1/accounts/{account_id}/conversations/{conversation_id}/messages/...
func (s *Server) handleMessages(w http.ResponseWriter, r *http.Request, rest []string) {
	msgObj := map[string]any{"id": 500, "content": "Hello", "message_type": 1, "created_at": 1735689600}
	if len(rest) == 0 {
		switch r.Method {
		case http.MethodGet:
			writeJSON(w, http.StatusOK, map[string]any{"meta": map[string]any{}, "payload": []any{msgObj}})
		case http.MethodPost:
			if strings.HasPrefix(r.Header.Get("Content-Type"), "multipart/form-data") {
				r.Body = http.MaxBytesReader(w, r.Body, 4<<20)
				if err := r.ParseMultipartForm(4 << 20); err != nil { //nolint:gosec // body bounded by http.MaxBytesReader above
					writeJSONError(w, http.StatusBadRequest, "Invalid multipart body")
					return
				}
				writeJSON(w, http.StatusOK, map[string]any{
					"id": 501, "content": r.FormValue("content"), "message_type": "outgoing",
					"attachments": []map[string]any{{"id": 1, "file_type": "file", "data_url": "https://cdn.example.com/file.txt"}},
					"created_at":  "2027-01-01T00:00:00Z",
				})
				return
			}
			if !validateJSONBody(w, r) {
				return
			}
			writeJSON(w, http.StatusOK, msgObj)
		default:
			writeJSONError(w, http.StatusMethodNotAllowed, "Method not allowed")
		}
		return
	}
	if len(rest) == 1 && isPositiveInt(rest[0]) {
		switch r.Method {
		case http.MethodPatch:
			if !validateJSONBody(w, r) {
				return
			}
			writeJSON(w, http.StatusOK, msgObj)
		case http.MethodDelete:
			writeJSON(w, http.StatusOK, map[string]any{"deleted": true})
		default:
			writeJSONError(w, http.StatusMethodNotAllowed, "Method not allowed")
		}
		return
	}
	writeJSONError(w, http.StatusNotFound, "Resource could not be found")
}

// handleInboxes handles /api/v1/accounts/{account_id}/inboxes/...
func (s *Server) handleInboxes(w http.ResponseWriter, r *http.Request, rest []string) {
	inboxObj := map[string]any{"id": 1, "name": "WhatsApp", "channel_type": "Channel::Api", "inbox_identifier": s.inboxIdentifier}
	if len(rest) == 0 {
		switch r.Method {
		case http.MethodGet:
			writeJSON(w, http.StatusOK, map[string]any{"payload": []any{inboxObj}})
		case http.MethodPost:
			if validateJSONBody(w, r) {
				writeJSON(w, http.StatusOK, inboxObj)
			}
		default:
			writeJSONError(w, http.StatusMethodNotAllowed, "Method not allowed")
		}
		return
	}
	if !isPositiveInt(rest[0]) {
		writeJSONError(w, http.StatusNotFound, "Resource could not be found")
		return
	}
	if len(rest) == 1 {
		switch r.Method {
		case http.MethodGet:
			writeJSON(w, http.StatusOK, inboxObj)
		case http.MethodPatch:
			if validateJSONBody(w, r) {
				writeJSON(w, http.StatusOK, inboxObj)
			}
		default:
			writeJSONError(w, http.StatusMethodNotAllowed, "Method not allowed")
		}
		return
	}
	if len(rest) == 2 {
		switch rest[1] {
		case "agent_bot":
			writeJSON(w, http.StatusOK, map[string]any{"agent_bot": map[string]any{"id": 4, "name": "Bot"}})
			return
		case "set_agent_bot":
			if r.Method == http.MethodPost && validateJSONBody(w, r) {
				w.WriteHeader(http.StatusNoContent)
			}
			return
		case "message_templates":
			writeJSON(w, http.StatusOK, map[string]any{"message_templates": []map[string]any{{"name": "welcome"}}})
			return
		}
	}
	writeJSONError(w, http.StatusNotFound, "Resource could not be found")
}

// handleInboxMembers handles /api/v1/accounts/{account_id}/inbox_members[/inbox_id].
func (s *Server) handleInboxMembers(w http.ResponseWriter, r *http.Request, rest []string) {
	agents := []map[string]any{{"id": 2, "name": "Agent"}}
	if len(rest) == 1 && isPositiveInt(rest[0]) && r.Method == http.MethodGet {
		writeJSON(w, http.StatusOK, map[string]any{"payload": agents})
		return
	}
	if len(rest) == 0 {
		switch r.Method {
		case http.MethodPost, http.MethodPatch:
			if validateJSONBody(w, r) {
				writeJSON(w, http.StatusOK, map[string]any{"payload": agents})
			}
		case http.MethodDelete:
			if validateJSONBody(w, r) {
				w.WriteHeader(http.StatusOK)
			}
		default:
			writeJSONError(w, http.StatusMethodNotAllowed, "Method not allowed")
		}
		return
	}
	writeJSONError(w, http.StatusNotFound, "Resource could not be found")
}

// handleBrandedEmailLayout handles /api/v1/accounts/{account_id}/branded_email_layout.
func (s *Server) handleBrandedEmailLayout(w http.ResponseWriter, r *http.Request, rest []string) {
	if len(rest) != 0 {
		writeJSONError(w, http.StatusNotFound, "Resource could not be found")
		return
	}
	switch r.Method {
	case http.MethodGet:
		writeJSON(w, http.StatusOK, map[string]any{"enabled": true, "brand_name": "Acme"})
	case http.MethodPatch:
		if validateJSONBody(w, r) {
			writeJSON(w, http.StatusOK, map[string]any{"enabled": true, "brand_name": "Acme Updated"})
		}
	default:
		writeJSONError(w, http.StatusMethodNotAllowed, "Method not allowed")
	}
}

// handleTeams handles /api/v1/accounts/{account_id}/teams/...
func (s *Server) handleTeams(w http.ResponseWriter, r *http.Request, rest []string) {
	teamObj := map[string]any{"id": 11, "name": "Sales", "allow_auto_assign": true}
	if len(rest) == 2 && isPositiveInt(rest[0]) && rest[1] == "team_members" {
		agents := []map[string]any{{"id": 2, "name": "Agent"}}
		switch r.Method {
		case http.MethodGet:
			writeJSON(w, http.StatusOK, agents)
		case http.MethodPost, http.MethodPatch:
			if validateJSONBody(w, r) {
				writeJSON(w, http.StatusOK, agents)
			}
		case http.MethodDelete:
			if validateJSONBody(w, r) {
				w.WriteHeader(http.StatusOK)
			}
		default:
			writeJSONError(w, http.StatusMethodNotAllowed, "Method not allowed")
		}
		return
	}
	s.handleCRUDList(w, r, rest, teamObj, true)
}

// handleWebhooks handles /api/v1/accounts/{account_id}/webhooks[/webhook_id].
func (s *Server) handleWebhooks(w http.ResponseWriter, r *http.Request, rest []string) {
	wh := map[string]any{"id": 12, "url": "https://hooks.example.com/cw", "subscriptions": []string{"message_created"}}
	if len(rest) == 0 {
		switch r.Method {
		case http.MethodGet:
			writeJSON(w, http.StatusOK, map[string]any{"payload": map[string]any{"webhooks": []any{wh}}})
		case http.MethodPost:
			if validateJSONBody(w, r) {
				writeJSON(w, http.StatusOK, map[string]any{"payload": map[string]any{"webhook": wh}})
			}
		default:
			writeJSONError(w, http.StatusMethodNotAllowed, "Method not allowed")
		}
		return
	}
	if len(rest) == 1 && isPositiveInt(rest[0]) {
		switch r.Method {
		case http.MethodPatch:
			if validateJSONBody(w, r) {
				writeJSON(w, http.StatusOK, map[string]any{"payload": map[string]any{"webhook": wh}})
			}
		case http.MethodDelete:
			w.WriteHeader(http.StatusOK)
		default:
			writeJSONError(w, http.StatusMethodNotAllowed, "Method not allowed")
		}
		return
	}
	writeJSONError(w, http.StatusNotFound, "Resource could not be found")
}

// handleIntegrations handles /api/v1/accounts/{account_id}/integrations/...
func (s *Server) handleIntegrations(w http.ResponseWriter, r *http.Request, rest []string) {
	if len(rest) == 1 && rest[0] == "apps" && r.Method == http.MethodGet {
		writeJSON(w, http.StatusOK, map[string]any{"payload": []map[string]any{{"id": "slack", "name": "Slack", "enabled": true}}})
		return
	}
	if len(rest) == 1 && rest[0] == "hooks" && r.Method == http.MethodPost {
		if validateJSONBody(w, r) {
			writeJSON(w, http.StatusOK, map[string]any{"id": 20, "app_id": "dialogflow"})
		}
		return
	}
	if len(rest) == 2 && rest[0] == "hooks" && isPositiveInt(rest[1]) {
		switch r.Method {
		case http.MethodPatch:
			if validateJSONBody(w, r) {
				writeJSON(w, http.StatusOK, map[string]any{"id": 20, "app_id": "dialogflow"})
			}
		case http.MethodDelete:
			w.WriteHeader(http.StatusOK)
		default:
			writeJSONError(w, http.StatusMethodNotAllowed, "Method not allowed")
		}
		return
	}
	writeJSONError(w, http.StatusNotFound, "Resource could not be found")
}

// handleDataExports handles /api/v1/accounts/{account_id}/data_exports/...
func (s *Server) handleDataExports(w http.ResponseWriter, r *http.Request, rest []string) {
	exp := map[string]any{"id": 50, "status": "completed", "created_at": 1735689600}
	if len(rest) == 0 {
		switch r.Method {
		case http.MethodGet:
			writeJSON(w, http.StatusOK, map[string]any{"payload": []any{exp}})
		case http.MethodPost:
			if validateOptionalJSONBody(w, r) {
				writeJSON(w, http.StatusOK, exp)
			}
		default:
			writeJSONError(w, http.StatusMethodNotAllowed, "Method not allowed")
		}
		return
	}
	if len(rest) == 1 && rest[0] == "preview" && r.Method == http.MethodPost {
		if validateOptionalJSONBody(w, r) {
			writeJSON(w, http.StatusOK, map[string]any{"file_format": "csv", "rows": []map[string]any{{"conversation_display_id": 1}}})
		}
		return
	}
	if !isPositiveInt(rest[0]) {
		writeJSONError(w, http.StatusNotFound, "Resource could not be found")
		return
	}
	if len(rest) == 1 && r.Method == http.MethodGet {
		writeJSON(w, http.StatusOK, exp)
		return
	}
	if len(rest) == 2 {
		switch rest[1] {
		case "download":
			if r.Method == http.MethodGet {
				writeJSON(w, http.StatusOK, map[string]any{"download_url": "https://cdn.example.com/exports/50.csv"})
				return
			}
		case "retry", "rerun":
			if r.Method == http.MethodPost {
				writeJSON(w, http.StatusOK, exp)
				return
			}
		}
	}
	writeJSONError(w, http.StatusNotFound, "Resource could not be found")
}

// handlePortals handles /api/v1/accounts/{account_id}/portals/...
func (s *Server) handlePortals(w http.ResponseWriter, r *http.Request, rest []string) {
	portal := map[string]any{"id": 30, "name": "Docs", "slug": "docs"}
	if len(rest) == 0 {
		switch r.Method {
		case http.MethodGet:
			writeJSON(w, http.StatusOK, map[string]any{"payload": []any{portal}})
		case http.MethodPost:
			if validateJSONBody(w, r) {
				writeJSON(w, http.StatusOK, portal)
			}
		default:
			writeJSONError(w, http.StatusMethodNotAllowed, "Method not allowed")
		}
		return
	}
	if len(rest) == 1 {
		switch r.Method {
		case http.MethodGet:
			writeJSON(w, http.StatusOK, portal)
		case http.MethodPatch:
			if validateJSONBody(w, r) {
				writeJSON(w, http.StatusOK, portal)
			}
		default:
			writeJSONError(w, http.StatusMethodNotAllowed, "Method not allowed")
		}
		return
	}
	if len(rest) == 2 && r.Method == http.MethodPost && validateJSONBody(w, r) {
		switch rest[1] {
		case "articles":
			writeJSON(w, http.StatusOK, map[string]any{"payload": map[string]any{"id": 31, "title": "Getting Started", "slug": "getting-started"}})
			return
		case "categories":
			writeJSON(w, http.StatusOK, map[string]any{"payload": map[string]any{"id": 32, "name": "Guides", "slug": "guides"}})
			return
		}
	}
	writeJSONError(w, http.StatusNotFound, "Resource could not be found")
}

// handleReportsV2 handles /api/v2/accounts/{account_id}/reports... and summary_reports/...
func (s *Server) handleReportsV2(w http.ResponseWriter, r *http.Request, rest []string) {
	if r.Method != http.MethodGet || len(rest) == 0 {
		writeJSONError(w, http.StatusNotFound, "Resource could not be found")
		return
	}
	if rest[0] == "reports" {
		if len(rest) == 1 {
			writeJSON(w, http.StatusOK, []map[string]any{{"value": 5, "timestamp": 1735689600}})
			return
		}
		if len(rest) == 2 {
			switch rest[1] {
			case "summary":
				writeJSON(w, http.StatusOK, map[string]any{"conversations_count": 10, "resolutions_count": 8})
				return
			case "conversations":
				writeJSON(w, http.StatusOK, map[string]any{"open": 3, "unattended": 1})
				return
			case "conversations_summary":
				w.Header().Set("Content-Type", "text/csv")
				w.WriteHeader(http.StatusOK)
				_, _ = w.Write([]byte("metric,value\nconversations,10\n"))
				return
			case "inbox_label_matrix":
				writeJSON(w, http.StatusOK, map[string]any{
					"inboxes": []map[string]any{{"id": 1, "name": "WhatsApp"}},
					"labels":  []map[string]any{{"id": 3, "title": "vip"}},
					"matrix":  [][]int{{5}},
				})
				return
			case "first_response_time_distribution", "outgoing_messages_count":
				writeJSON(w, http.StatusOK, map[string]any{"ok": true})
				return
			}
		}
	}
	if rest[0] == "summary_reports" && len(rest) == 2 {
		switch rest[1] {
		case "agent", "channel", "inbox", "team":
			writeJSON(w, http.StatusOK, []map[string]any{{"id": 1, "conversations_count": 5}})
			return
		}
	}
	writeJSONError(w, http.StatusNotFound, "Resource could not be found")
}

// handlePlatform handles /platform/api/v1/...
func (s *Server) handlePlatform(w http.ResponseWriter, r *http.Request) {
	segs := splitPath(r.URL.Path)
	if len(segs) < 4 {
		writeJSONError(w, http.StatusNotFound, "Resource could not be found")
		return
	}
	rest := segs[3:]
	switch rest[0] {
	case "accounts":
		if len(rest) == 1 && r.Method == http.MethodPost {
			if validateJSONBody(w, r) {
				writeJSON(w, http.StatusOK, map[string]any{"id": 1, "name": "Tenant A"})
			}
			return
		}
		if len(rest) >= 2 && isPositiveInt(rest[1]) {
			if len(rest) == 2 {
				switch r.Method {
				case http.MethodGet:
					writeJSON(w, http.StatusOK, map[string]any{"id": 1, "name": "Tenant A"})
				case http.MethodPatch:
					if validateJSONBody(w, r) {
						writeJSON(w, http.StatusOK, map[string]any{"id": 1, "name": "Tenant B"})
					}
				case http.MethodDelete:
					w.WriteHeader(http.StatusOK)
				default:
					writeJSONError(w, http.StatusMethodNotAllowed, "Method not allowed")
				}
				return
			}
			if len(rest) == 3 && rest[2] == "account_users" {
				switch r.Method {
				case http.MethodGet:
					writeJSON(w, http.StatusOK, []map[string]any{{"account_id": 1, "user_id": 2, "role": "administrator"}})
				case http.MethodPost:
					if validateJSONBody(w, r) {
						writeJSON(w, http.StatusOK, map[string]any{"account_id": 1, "user_id": 2, "role": "administrator"})
					}
				case http.MethodDelete:
					if validateJSONBody(w, r) {
						w.WriteHeader(http.StatusOK)
					}
				default:
					writeJSONError(w, http.StatusMethodNotAllowed, "Method not allowed")
				}
				return
			}
		}
	case "users":
		if len(rest) == 1 && r.Method == http.MethodPost {
			if validateJSONBody(w, r) {
				writeJSON(w, http.StatusOK, map[string]any{"id": 2, "name": "User", "email": "u@example.com", "access_token": "u_tok"})
			}
			return
		}
		if len(rest) >= 2 && isPositiveInt(rest[1]) {
			if len(rest) == 2 {
				switch r.Method {
				case http.MethodGet:
					writeJSON(w, http.StatusOK, map[string]any{"id": 2, "name": "User", "email": "u@example.com"})
				case http.MethodPatch:
					if validateJSONBody(w, r) {
						writeJSON(w, http.StatusOK, map[string]any{"id": 2, "name": "User Updated", "email": "u@example.com"})
					}
				case http.MethodDelete:
					w.WriteHeader(http.StatusOK)
				default:
					writeJSONError(w, http.StatusMethodNotAllowed, "Method not allowed")
				}
				return
			}
			if len(rest) == 3 && rest[2] == "login" && r.Method == http.MethodGet {
				writeJSON(w, http.StatusOK, map[string]any{"url": "https://chat.example.com/app/login?sso_auth_token=tok"})
				return
			}
			if len(rest) == 3 && rest[2] == "token" && r.Method == http.MethodPost {
				writeJSON(w, http.StatusOK, map[string]any{"access_token": "u_tok_new"})
				return
			}
		}
	case "agent_bots":
		s.handleCRUDList(w, r, rest[1:], map[string]any{"id": 4, "name": "Platform Bot"}, true)
		return
	}
	writeJSONError(w, http.StatusNotFound, "Resource could not be found")
}

// handlePublic handles /public/api/v1/inboxes/{inbox_identifier}/...
func (s *Server) handlePublic(w http.ResponseWriter, r *http.Request) {
	segs := splitPath(r.URL.Path)
	if len(segs) < 5 || segs[3] != "inboxes" {
		writeJSONError(w, http.StatusNotFound, "Resource could not be found")
		return
	}
	if segs[4] != s.inboxIdentifier {
		writeJSONError(w, http.StatusNotFound, "Inbox not found")
		return
	}
	rest := segs[5:]
	if len(rest) == 0 && r.Method == http.MethodGet {
		writeJSON(w, http.StatusOK, map[string]any{"name": "Public Inbox", "timezone": "UTC"})
		return
	}
	if len(rest) < 1 || rest[0] != "contacts" {
		writeJSONError(w, http.StatusNotFound, "Resource could not be found")
		return
	}
	if len(rest) == 1 && r.Method == http.MethodPost {
		if validateOptionalJSONBody(w, r) {
			writeJSON(w, http.StatusOK, map[string]any{"id": 70, "source_id": "src_pub_1", "name": "Visitor", "pubsub_token": "ps_pub"})
		}
		return
	}
	if len(rest) < 2 {
		writeJSONError(w, http.StatusNotFound, "Resource could not be found")
		return
	}
	if len(rest) == 2 {
		switch r.Method {
		case http.MethodGet:
			writeJSON(w, http.StatusOK, map[string]any{"id": 70, "source_id": rest[1], "name": "Visitor"})
		case http.MethodPatch:
			if validateJSONBody(w, r) {
				writeJSON(w, http.StatusOK, map[string]any{"id": 70, "source_id": rest[1], "name": "Visitor Updated"})
			}
		default:
			writeJSONError(w, http.StatusMethodNotAllowed, "Method not allowed")
		}
		return
	}
	if rest[2] != "conversations" {
		writeJSONError(w, http.StatusNotFound, "Resource could not be found")
		return
	}
	conv := map[string]any{"id": 200, "inbox_id": 1, "status": "open", "created_at": 1735689600}
	if len(rest) == 3 {
		switch r.Method {
		case http.MethodGet:
			writeJSON(w, http.StatusOK, []any{conv})
		case http.MethodPost:
			if validateOptionalJSONBody(w, r) {
				writeJSON(w, http.StatusOK, conv)
			}
		default:
			writeJSONError(w, http.StatusMethodNotAllowed, "Method not allowed")
		}
		return
	}
	if !isPositiveInt(rest[3]) {
		writeJSONError(w, http.StatusNotFound, "Resource could not be found")
		return
	}
	if len(rest) == 4 && r.Method == http.MethodGet {
		writeJSON(w, http.StatusOK, conv)
		return
	}
	if len(rest) == 5 {
		switch rest[4] {
		case "toggle_status":
			if r.Method == http.MethodPost {
				writeJSON(w, http.StatusOK, map[string]any{"id": 200, "status": "resolved"})
				return
			}
		case "toggle_typing":
			if r.Method == http.MethodPost {
				w.WriteHeader(http.StatusOK)
				return
			}
		case "update_last_seen":
			if r.Method == http.MethodPost {
				w.WriteHeader(http.StatusOK)
				return
			}
		case "messages":
			msg := map[string]any{"id": 600, "content": "Hi from visitor", "message_type": 0, "created_at": 1735689600}
			if r.Method == http.MethodGet {
				writeJSON(w, http.StatusOK, []any{msg})
				return
			}
			if r.Method == http.MethodPost && validateJSONBody(w, r) {
				writeJSON(w, http.StatusOK, msg)
				return
			}
		}
	}
	if len(rest) == 6 && rest[4] == "messages" && isPositiveInt(rest[5]) && r.Method == http.MethodPatch {
		if validateJSONBody(w, r) {
			writeJSON(w, http.StatusOK, map[string]any{"id": 600, "content": "Updated"})
		}
		return
	}
	writeJSONError(w, http.StatusNotFound, "Resource could not be found")
}

// handleCRUDListNoBodyCheck handles standard array-response CRUD resources
// when the caller already validated the request body.
func (s *Server) handleCRUDListNoBodyCheck(w http.ResponseWriter, r *http.Request, rest []string, item map[string]any) {
	if len(rest) == 0 {
		switch r.Method {
		case http.MethodGet:
			writeJSON(w, http.StatusOK, []any{item})
		case http.MethodPost:
			writeJSON(w, http.StatusOK, item)
		default:
			writeJSONError(w, http.StatusMethodNotAllowed, "Method not allowed")
		}
		return
	}
	if len(rest) == 1 && isPositiveInt(rest[0]) {
		switch r.Method {
		case http.MethodGet:
			writeJSON(w, http.StatusOK, item)
		case http.MethodPatch:
			writeJSON(w, http.StatusOK, item)
		case http.MethodDelete:
			w.WriteHeader(http.StatusOK)
		default:
			writeJSONError(w, http.StatusMethodNotAllowed, "Method not allowed")
		}
		return
	}
	writeJSONError(w, http.StatusNotFound, "Resource could not be found")
}

// validateCampaignEnvelope verifies that POST/PATCH /campaigns sends the
// required top-level {"campaign": {...}} object.
func validateCampaignEnvelope(w http.ResponseWriter, r *http.Request) bool {
	data, err := io.ReadAll(io.LimitReader(r.Body, 1<<20))
	if err != nil {
		writeJSONError(w, http.StatusBadRequest, "Invalid JSON body")
		return false
	}
	var env map[string]json.RawMessage
	if err := json.Unmarshal(data, &env); err != nil || len(env["campaign"]) == 0 {
		writeJSONError(w, http.StatusBadRequest, "Campaign request must wrap fields under 'campaign'")
		return false
	}
	return true
}

// handleCRUDList handles standard array-response CRUD resources.
func (s *Server) handleCRUDList(w http.ResponseWriter, r *http.Request, rest []string, item map[string]any, allowGetOne bool) {
	if len(rest) == 0 {
		switch r.Method {
		case http.MethodGet:
			writeJSON(w, http.StatusOK, []any{item})
		case http.MethodPost:
			if validateJSONBody(w, r) {
				writeJSON(w, http.StatusOK, item)
			}
		default:
			writeJSONError(w, http.StatusMethodNotAllowed, "Method not allowed")
		}
		return
	}
	if len(rest) == 1 && isPositiveInt(rest[0]) {
		switch r.Method {
		case http.MethodGet:
			if !allowGetOne {
				writeJSONError(w, http.StatusMethodNotAllowed, "Method not allowed")
				return
			}
			writeJSON(w, http.StatusOK, item)
		case http.MethodPatch:
			if validateJSONBody(w, r) {
				writeJSON(w, http.StatusOK, item)
			}
		case http.MethodDelete:
			w.WriteHeader(http.StatusOK)
		default:
			writeJSONError(w, http.StatusMethodNotAllowed, "Method not allowed")
		}
		return
	}
	writeJSONError(w, http.StatusNotFound, "Resource could not be found")
}

// handleWrappedCRUD handles CRUD resources whose responses are wrapped in {"payload": ...}.
func (s *Server) handleWrappedCRUD(w http.ResponseWriter, r *http.Request, rest []string, item map[string]any) {
	if len(rest) == 0 {
		switch r.Method {
		case http.MethodGet:
			writeJSON(w, http.StatusOK, map[string]any{"payload": []any{item}})
		case http.MethodPost:
			if validateJSONBody(w, r) {
				writeJSON(w, http.StatusOK, map[string]any{"payload": item})
			}
		default:
			writeJSONError(w, http.StatusMethodNotAllowed, "Method not allowed")
		}
		return
	}
	if len(rest) == 1 && isPositiveInt(rest[0]) {
		switch r.Method {
		case http.MethodGet:
			writeJSON(w, http.StatusOK, map[string]any{"payload": item})
		case http.MethodPatch:
			if validateJSONBody(w, r) {
				writeJSON(w, http.StatusOK, map[string]any{"payload": item})
			}
		case http.MethodDelete:
			w.WriteHeader(http.StatusOK)
		default:
			writeJSONError(w, http.StatusMethodNotAllowed, "Method not allowed")
		}
		return
	}
	writeJSONError(w, http.StatusNotFound, "Resource could not be found")
}

// splitPath splits a URL path into non-empty segments.
func splitPath(p string) []string {
	trimmed := strings.Trim(p, "/")
	if trimmed == "" {
		return nil
	}
	return strings.Split(trimmed, "/")
}

// isPositiveInt reports whether seg is a positive decimal integer.
func isPositiveInt(seg string) bool {
	n, err := strconv.ParseInt(seg, 10, 64)
	return err == nil && n > 0
}

// queryPage returns the 1-based page parameter from r, defaulting to 1.
func queryPage(r *http.Request) int {
	if p, err := strconv.Atoi(r.URL.Query().Get("page")); err == nil && p > 0 {
		return p
	}
	return 1
}

// validateJSONBody verifies that r carries a valid non-empty JSON body.
func validateJSONBody(w http.ResponseWriter, r *http.Request) bool {
	data, err := io.ReadAll(io.LimitReader(r.Body, 1<<20))
	if err != nil || len(strings.TrimSpace(string(data))) == 0 || !json.Valid(data) {
		writeJSONError(w, http.StatusBadRequest, "Invalid JSON body")
		return false
	}
	return true
}

// validateOptionalJSONBody verifies that if r has a body, it is valid JSON.
func validateOptionalJSONBody(w http.ResponseWriter, r *http.Request) bool {
	data, err := io.ReadAll(io.LimitReader(r.Body, 1<<20))
	if err != nil {
		writeJSONError(w, http.StatusBadRequest, "Invalid body")
		return false
	}
	if len(strings.TrimSpace(string(data))) > 0 && !json.Valid(data) {
		writeJSONError(w, http.StatusBadRequest, "Invalid JSON body")
		return false
	}
	return true
}

// writeJSON encodes v as JSON with status code.
func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

// writeJSONError writes a Chatwoot-shaped JSON error response.
func writeJSONError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}
