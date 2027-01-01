package orkesiotest

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/promovaweb/go-sdk/connectors/orkesio"
)

// Default test credentials accepted by [NewServer].
const (
	// DefaultToken is the default inbox token accepted by [Server].
	DefaultToken = "test-inbox-token"
	// DefaultInboxID is the default inbox ID accepted by [Server].
	DefaultInboxID = "inb_test_001"
	// DefaultAdminToken is the default admin token accepted by [Server].
	DefaultAdminToken = "test-admin-token"
)

// ServerOption configures a fake [Server] created by [NewServer].
type ServerOption func(*Server)

// WithToken overrides the inbox token expected by [Server].
func WithToken(token string) ServerOption {
	return func(s *Server) {
		if token != "" {
			s.token = token
		}
	}
}

// WithInboxID overrides the inbox ID expected by [Server].
func WithInboxID(inboxID string) ServerOption {
	return func(s *Server) {
		if inboxID != "" {
			s.inboxID = inboxID
		}
	}
}

// WithAdminToken overrides the admin token expected by [Server].
func WithAdminToken(token string) ServerOption {
	return func(s *Server) {
		if token != "" {
			s.adminToken = token
		}
	}
}

// WithSSEFrames configures raw SSE chunks written by GET /events.
func WithSSEFrames(frames ...string) ServerOption {
	return func(s *Server) {
		s.sseFrames = append([]string(nil), frames...)
	}
}

// RecordedRequest stores a single HTTP request observed by [Server].
type RecordedRequest struct {
	// Method is the HTTP method.
	Method string
	// Path is the URL path.
	Path string
	// Query is the raw URL query string.
	Query string
	// Header is a clone of the incoming HTTP headers.
	Header http.Header
	// Body is the raw request body bytes.
	Body []byte
}

// Server is a strict in-memory fake Orkesio API server. It enforces Orkesio
// authentication rules (rejecting Authorization: Bearer, query tokens, mixed
// admintoken/token headers, and missing inboxid), one_change_per_request
// constraints, and unknown paths.
type Server struct {
	// httpServer is the underlying httptest.Server.
	httpServer *httptest.Server
	// token is the expected inbox token.
	token string
	// inboxID is the expected inbox ID.
	inboxID string
	// adminToken is the expected admin token.
	adminToken string
	// sseFrames are written on GET /events.
	sseFrames []string
	// mu guards recorded requests and custom handlers.
	mu sync.Mutex
	// requests records every handled request for test assertions.
	requests []RecordedRequest
}

// NewServer starts a strict in-memory fake Orkesio API server registered for
// automatic cleanup with t.Cleanup when t is non-nil.
func NewServer(t testing.TB, opts ...ServerOption) *Server {
	s := &Server{
		token:      DefaultToken,
		inboxID:    DefaultInboxID,
		adminToken: DefaultAdminToken,
		sseFrames: []string{
			": connected\n\n",
			": ping\n\n",
			"id: evt_001\ndata: {\"id\":\"evt_001\",\"type\":\"message.received\",\"created_at\":\"2027-01-01T00:00:00.000Z\",\"inbox\":{\"id\":\"inb_test_001\",\"channel\":\"whatsapp_web\"},\"data\":{\"message\":{\"id\":\"msg_1\",\"type\":\"text\",\"text\":\"hi\"}}}\n\n",
		},
	}
	for _, opt := range opts {
		if opt != nil {
			opt(s)
		}
	}
	s.httpServer = httptest.NewServer(http.HandlerFunc(s.serveHTTP))
	if t != nil {
		t.Cleanup(s.Close)
	}
	return s
}

// URL returns the base URL of the fake server.
func (s *Server) URL() string {
	return s.httpServer.URL
}

// Close shuts down the fake server.
func (s *Server) Close() {
	s.httpServer.Close()
}

// Client returns an [*orkesio.Client] preconfigured to talk to s with its
// default inbox token, inbox ID, and admin token.
func (s *Server) Client(opts ...orkesio.Option) (*orkesio.Client, error) {
	base := []orkesio.Option{
		orkesio.WithBaseURL(s.URL()),
		orkesio.WithToken(orkesio.NewSecret(s.token)),
		orkesio.WithInboxID(s.inboxID),
		orkesio.WithAdminToken(orkesio.NewSecret(s.adminToken)),
	}
	base = append(base, opts...)
	return orkesio.NewClient(base...)
}

// Requests returns a snapshot of all HTTP requests received by s.
func (s *Server) Requests() []RecordedRequest {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make([]RecordedRequest, len(s.requests))
	copy(out, s.requests)
	return out
}

// serveHTTP validates strict Orkesio protocol rules and dispatches all 156 HTTP
// endpoints plus the temporary public media download route.
func (s *Server) serveHTTP(w http.ResponseWriter, r *http.Request) {
	body, _ := io.ReadAll(io.LimitReader(r.Body, 4<<20))
	s.mu.Lock()
	s.requests = append(s.requests, RecordedRequest{
		Method: r.Method,
		Path:   r.URL.Path,
		Query:  r.URL.RawQuery,
		Header: r.Header.Clone(),
		Body:   body,
	})
	s.mu.Unlock()

	// Temporary public media download endpoint: must receive NO auth headers.
	if r.Method == http.MethodGet && r.URL.Path == "/media/temp" {
		if r.Header.Get("token") != "" || r.Header.Get("inboxid") != "" || r.Header.Get("admintoken") != "" || r.Header.Get("Authorization") != "" {
			writeOrkesioError(w, http.StatusBadRequest, "invalid_request", "", "Temporary media URL must not receive authentication headers.")
			return
		}
		w.Header().Set("Content-Type", "image/jpeg")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("fake-jpeg-bytes"))
		return
	}

	// Reject Authorization: Bearer everywhere.
	if r.Header.Get("Authorization") != "" {
		writeOrkesioError(w, http.StatusUnauthorized, "unauthorized", "", "Never use Authorization: Bearer; use token or admintoken headers.")
		return
	}
	// Reject token in URL query string on non-SSE routes.
	if r.URL.Query().Has("token") && r.URL.Path != "/events" {
		writeOrkesioError(w, http.StatusUnauthorized, "unauthorized", "", "Token in query string is not allowed on this route.")
		return
	}

	mode, ok := classifyRouteAuth(r.Method, r.URL.Path)
	if !ok {
		if isIDInBodyViolation(r.Method, r.URL.Path) {
			writeOrkesioError(w, http.StatusBadRequest, "id_in_body", "", "Send resource ID in the request body instead of the URL path.")
			return
		}
		writeOrkesioError(w, http.StatusNotFound, "not_found", "", "Unknown route: "+r.Method+" "+r.URL.Path)
		return
	}

	if !s.checkAuth(w, r, mode) {
		return
	}

	if !checkOneChangePerRequest(w, r.Method, r.URL.Path, body) {
		return
	}

	if r.Method == http.MethodGet && r.URL.Path == "/events" {
		w.Header().Set("Content-Type", "text/event-stream")
		w.WriteHeader(http.StatusOK)
		flusher, _ := w.(http.Flusher)
		for _, frame := range s.sseFrames {
			_, _ = io.WriteString(w, frame)
			if flusher != nil {
				flusher.Flush()
			}
		}
		return
	}

	s.dispatchResponse(w, r)
}

// routeAuthMode classifies the required authentication mode of a route.
type routeAuthMode uint8

const (
	// routePublic requires no auth headers.
	routePublic routeAuthMode = iota
	// routeAdmin requires admintoken only.
	routeAdmin
	// routeTokenOnly requires token only.
	routeTokenOnly
	// routeInbox requires both token and inboxid.
	routeInbox
)

// checkAuth enforces the required authentication headers for mode.
func (s *Server) checkAuth(w http.ResponseWriter, r *http.Request, mode routeAuthMode) bool {
	tok := r.Header.Get("token")
	inboxID := r.Header.Get("inboxid")
	adminTok := r.Header.Get("admintoken")

	switch mode {
	case routePublic:
		if tok != "" || inboxID != "" || adminTok != "" {
			writeOrkesioError(w, http.StatusBadRequest, "invalid_request", "", "Public route must not receive authentication headers.")
			return false
		}
		return true
	case routeAdmin:
		if tok != "" || inboxID != "" {
			writeOrkesioError(w, http.StatusBadRequest, "invalid_request", "", "Admin route must not receive token or inboxid headers.")
			return false
		}
		if adminTok != s.adminToken {
			writeOrkesioError(w, http.StatusUnauthorized, "unauthorized", "", "Invalid admintoken.")
			return false
		}
		return true
	case routeTokenOnly:
		if adminTok != "" {
			writeOrkesioError(w, http.StatusBadRequest, "invalid_request", "", "Token route must not receive admintoken.")
			return false
		}
		if tok != s.token {
			writeOrkesioError(w, http.StatusUnauthorized, "unauthorized", "", "Invalid token.")
			return false
		}
		return true
	default: // routeInbox
		if adminTok != "" {
			writeOrkesioError(w, http.StatusBadRequest, "invalid_request", "", "Inbox route must not receive admintoken.")
			return false
		}
		if tok != s.token {
			writeOrkesioError(w, http.StatusUnauthorized, "unauthorized", "", "Invalid token.")
			return false
		}
		if inboxID == "" {
			writeOrkesioError(w, http.StatusBadRequest, "invalid_request", "inboxid", "Header inboxid is required.")
			return false
		}
		if inboxID != s.inboxID {
			writeOrkesioError(w, http.StatusForbidden, "forbidden", "inboxid", "Token cannot access inboxid.")
			return false
		}
		return true
	}
}

// checkOneChangePerRequest enforces Orkesio's one_change_per_request rule on
// PATCH /groups, PATCH /newsletters, and PATCH /business-profiles/me.
func checkOneChangePerRequest(w http.ResponseWriter, method, path string, body []byte) bool {
	if method != http.MethodPatch {
		return true
	}
	var idKey string
	switch path {
	case "/groups":
		idKey = "group_id"
	case "/newsletters":
		idKey = "newsletter_id"
	case "/business-profiles/me":
		idKey = ""
	default:
		return true
	}
	var obj map[string]any
	if err := json.Unmarshal(body, &obj); err != nil {
		writeOrkesioError(w, http.StatusBadRequest, "invalid_request", "", "Malformed JSON body.")
		return false
	}
	changed := 0
	for k := range obj {
		if k != idKey {
			changed++
		}
	}
	if changed != 1 {
		writeOrkesioError(w, http.StatusBadRequest, "one_change_per_request", "", fmt.Sprintf("Expected 1 mutable field, got %d.", changed))
		return false
	}
	return true
}

// isIDInBodyViolation detects PATCH/POST/PUT calls that mistakenly place an ID
// in the URL path instead of the JSON body.
func isIDInBodyViolation(method, path string) bool {
	if method != http.MethodPatch && method != http.MethodPut {
		return false
	}
	parts := splitPath(path)
	if len(parts) != 2 {
		return false
	}
	switch parts[0] {
	case "messages", "chats", "webhooks", "leads", "groups", "campaigns", "newsletters", "replies":
		return true
	default:
		return false
	}
}

// splitPath splits a URL path into non-empty segments.
func splitPath(p string) []string {
	trimmed := strings.Trim(p, "/")
	if trimmed == "" {
		return nil
	}
	return strings.Split(trimmed, "/")
}

// classifyRouteAuth matches (method, path) against all 156 HTTP operations in
// Orkesio API 3.1.8 and returns the required auth mode.
func classifyRouteAuth(method, path string) (routeAuthMode, bool) {
	parts := splitPath(path)
	key := method + " " + path

	// Public routes (3)
	switch key {
	case "GET /status", "GET /proxy-regions/countries", "GET /proxy-regions/cities":
		return routePublic, true
	}

	// Admin routes (11)
	switch key {
	case "GET /server/webhook", "PATCH /server/webhook", "DELETE /server/webhook",
		"GET /server/webhook/failures", "POST /server/webhook/resends",
		"GET /inbox/all", "POST /inbox/create", "PATCH /inbox/admin-fields",
		"POST /inbox/token/rotate", "POST /admin/restart", "POST /admin/token/rotate":
		return routeAdmin, true
	}

	// Token-only routes (7)
	switch key {
	case "GET /access/me", "GET /inbox/group", "GET /inbox/access", "POST /inbox/access":
		return routeTokenOnly, true
	}
	if len(parts) == 3 && parts[0] == "inbox" && parts[1] == "access" && (method == http.MethodPatch || method == http.MethodDelete) {
		return routeTokenOnly, true
	}
	if len(parts) == 5 && parts[0] == "inbox" && parts[1] == "access" && parts[3] == "token" && parts[4] == "rotate" && method == http.MethodPost {
		return routeTokenOnly, true
	}

	// Exact inbox routes
	switch key {
	case "GET /messages", "POST /messages", "PATCH /messages", "GET /messages/activity",
		"POST /messages/reactions", "POST /messages/pin", "POST /messages/read",
		"POST /messages/media", "POST /messages/reload", "PATCH /messages/payment",
		"GET /messages/queue", "DELETE /messages/queue", "GET /messages/queue/settings", "PATCH /messages/queue/settings",
		"GET /events",
		"GET /webhooks", "POST /webhooks", "PATCH /webhooks", "POST /webhooks/resends",
		"PATCH /inbox", "DELETE /inbox", "GET /inbox/status",
		"POST /inbox/group", "DELETE /inbox/group",
		"POST /inbox/connect", "POST /inbox/disconnect", "POST /inbox/reset",
		"GET /inbox/privacy", "PATCH /inbox/privacy", "GET /inbox/devices",
		"GET /inbox/history-sync", "GET /inbox/limits",
		"GET /inbox/proxy", "PATCH /inbox/proxy", "PATCH /inbox/profile",
		"GET /integrations/chatwoot", "PUT /integrations/chatwoot",
		"GET /chats", "PATCH /chats", "GET /chats/count", "POST /chats/resolve",
		"POST /chats/notes/refresh", "POST /chats/presence", "POST /chats/history-sync",
		"GET /blocks", "PUT /blocks",
		"GET /contacts/list", "PUT /contacts",
		"POST /numbers/check",
		"GET /leads/fields", "PATCH /leads/fields",
		"GET /leads/tags", "POST /leads/tags", "PATCH /leads/tags",
		"GET /leads", "PATCH /leads",
		"POST /labels", "PUT /labels", "GET /labels/list", "POST /labels/sync",
		"GET /groups", "POST /groups", "PATCH /groups",
		"POST /groups/participants", "POST /groups/invite-link/reset", "POST /groups/subgroups",
		"POST /group-invites/accept", "POST /groups/leave",
		"GET /status-posts", "POST /status-posts",
		"POST /calls", "POST /calls/reject", "POST /calls/token", "GET /calls/agents",
		"GET /replies", "POST /replies", "PATCH /replies",
		"GET /campaigns", "POST /campaigns", "PATCH /campaigns", "DELETE /campaigns", "GET /campaigns/stats",
		"GET /newsletters", "POST /newsletters", "PATCH /newsletters", "GET /newsletter-directory",
		"POST /newsletters/follow", "POST /newsletters/messages/viewed",
		"PATCH /newsletters/messages", "POST /newsletters/messages/reactions",
		"POST /newsletters/admins", "POST /newsletters/admins/accept", "POST /newsletters/owner",
		"PATCH /business-profiles/me", "GET /business-categories",
		"GET /catalog/products", "POST /catalog/products", "PATCH /catalog/products",
		"GET /catalog/collections", "POST /catalog/collections", "PATCH /catalog/collections":
		return routeInbox, true
	}

	// Parameterized inbox routes
	switch len(parts) {
	case 2:
		switch parts[0] {
		case "messages":
			if method == http.MethodDelete {
				return routeInbox, true
			}
		case "webhooks", "chats", "replies", "campaigns", "newsletters":
			if method == http.MethodGet || method == http.MethodDelete {
				return routeInbox, true
			}
		case "blocks", "contacts", "labels":
			if method == http.MethodDelete {
				return routeInbox, true
			}
		case "leads", "groups", "group-invites", "newsletter-invites", "business-profiles":
			if method == http.MethodGet {
				return routeInbox, true
			}
		}
	case 3:
		switch {
		case parts[0] == "messages" && parts[2] == "receipts" && method == http.MethodGet:
			return routeInbox, true
		case parts[0] == "webhooks" && parts[2] == "failures" && method == http.MethodGet:
			return routeInbox, true
		case parts[0] == "chats" && parts[2] == "picture" && method == http.MethodGet:
			return routeInbox, true
		case parts[0] == "leads" && parts[1] == "tags" && method == http.MethodDelete:
			return routeInbox, true
		case parts[0] == "campaigns" && parts[2] == "messages" && method == http.MethodGet:
			return routeInbox, true
		case parts[0] == "newsletters" && parts[2] == "follow" && method == http.MethodDelete:
			return routeInbox, true
		case parts[0] == "newsletters" && parts[2] == "live-updates" && method == http.MethodPost:
			return routeInbox, true
		case parts[0] == "newsletters" && parts[2] == "messages" && method == http.MethodGet:
			return routeInbox, true
		case parts[0] == "catalog" && parts[1] == "products" && (method == http.MethodGet || method == http.MethodDelete):
			return routeInbox, true
		case parts[0] == "catalog" && parts[1] == "collections" && method == http.MethodDelete:
			return routeInbox, true
		}
	case 4:
		switch {
		case parts[0] == "inbox" && parts[1] == "group" && parts[2] == "members" && method == http.MethodDelete:
			return routeInbox, true
		case parts[0] == "newsletters" && parts[2] == "messages" && method == http.MethodDelete:
			return routeInbox, true
		case parts[0] == "newsletters" && (parts[2] == "admins" || parts[2] == "admin-invites") && method == http.MethodDelete:
			return routeInbox, true
		}
	}

	return 0, false
}

// dispatchResponse writes a realistic JSON response matching the Orkesio 3.1.8
// contract for any validated route.
func (s *Server) dispatchResponse(w http.ResponseWriter, r *http.Request) {
	parts := splitPath(r.URL.Path)
	key := r.Method + " " + r.URL.Path

	// 204 No Content routes
	switch {
	case key == "DELETE /server/webhook",
		key == "POST /messages/reload",
		key == "POST /chats/presence",
		key == "PUT /contacts",
		key == "POST /groups/leave",
		key == "POST /calls/reject",
		key == "POST /newsletters/follow",
		key == "POST /newsletters/messages/viewed",
		key == "POST /newsletters/messages/reactions",
		key == "POST /newsletters/admins",
		key == "POST /newsletters/admins/accept",
		key == "POST /newsletters/owner":
		w.WriteHeader(http.StatusNoContent)
		return
	case r.Method == http.MethodDelete && len(parts) == 2 && ((parts[0] == "messages" && parts[1] != "queue") || parts[0] == "webhooks" || parts[0] == "chats" || parts[0] == "contacts" || parts[0] == "labels" || parts[0] == "replies" || parts[0] == "campaigns" || parts[0] == "newsletters"):
		w.WriteHeader(http.StatusNoContent)
		return
	case r.Method == http.MethodDelete && len(parts) == 3 && ((parts[0] == "inbox" && parts[1] == "access") || (parts[0] == "leads" && parts[1] == "tags") || (parts[0] == "newsletters" && parts[2] == "follow") || (parts[0] == "catalog" && (parts[1] == "products" || parts[1] == "collections"))):
		w.WriteHeader(http.StatusNoContent)
		return
	case r.Method == http.MethodDelete && len(parts) == 4 && parts[0] == "newsletters" && (parts[2] == "messages" || parts[2] == "admins" || parts[2] == "admin-invites"):
		w.WriteHeader(http.StatusNoContent)
		return
	}

	// Cursor-paginated list routes (2 pages when cursor == "", final page when cursor == "page2")
	nextCursor := ""
	if r.URL.Query().Get("cursor") == "" {
		nextCursor = "page2"
	}

	payload := any(map[string]any{"ok": true})
	switch {
	case key == "GET /messages":
		payload = map[string]any{"messages": []map[string]any{{"id": "msg_1", "type": "text", "text": "hello", "status": "delivered"}}, "next_cursor": nextCursor}
	case key == "POST /messages":
		payload = map[string]any{"id": "msg_queued_1", "type": "text", "text": "hello", "status": "queued"}
	case key == "PATCH /messages", key == "POST /messages/reactions", key == "POST /messages/pin":
		payload = map[string]any{"id": "msg_1", "type": "text", "text": "updated"}
	case key == "GET /messages/activity":
		payload = map[string]any{"generated_at": "2027-01-01T00:00:00.000Z"}
	case key == "POST /messages/read":
		payload = map[string]any{"results": []any{}}
	case key == "POST /messages/media":
		payload = map[string]any{"url": s.URL() + "/media/temp", "mime_type": "image/jpeg"}
	case r.Method == http.MethodGet && len(parts) == 3 && parts[0] == "messages" && parts[2] == "receipts":
		payload = map[string]any{"receipts": []any{}, "source": "whatsapp", "next_cursor": nextCursor}
	case key == "PATCH /messages/payment":
		payload = map[string]any{"message_id": "msg_pay_1", "status": "paid", "paid": true}
	case key == "GET /messages/queue":
		payload = map[string]any{"status": "running", "pending": 0, "accepting": true, "session_ready": true}
	case key == "DELETE /messages/queue":
		payload = map[string]any{"canceled": 2}
	case key == "GET /messages/queue/settings", key == "PATCH /messages/queue/settings":
		payload = map[string]any{"delay_min_seconds": 1, "delay_max_seconds": 3}
	case key == "GET /webhooks":
		payload = map[string]any{"webhooks": []map[string]any{{"id": "wh_1", "url": "https://example.com/hook", "enabled": true}}}
	case key == "POST /webhooks":
		writeJSON(w, http.StatusCreated, map[string]any{"id": "wh_1", "url": "https://example.com/hook", "enabled": true, "secret": "whsec_dGVzdHNlY3JldGtleTEyMzQ1Njc4OTAxMjM0NTY="}) //nolint:gosec // synthetic test fixture secret
		return
	case key == "PATCH /webhooks", key == "GET /server/webhook", key == "PATCH /server/webhook",
		(r.Method == http.MethodGet && len(parts) == 2 && parts[0] == "webhooks"):
		payload = map[string]any{"id": "wh_1", "url": "https://example.com/hook", "enabled": true}
	case key == "GET /server/webhook/failures",
		(r.Method == http.MethodGet && len(parts) == 3 && parts[0] == "webhooks" && parts[2] == "failures"):
		payload = map[string]any{"failures": []map[string]any{{"id": "evt_1", "event_type": "message.received", "status_code": 500}}, "next_cursor": nextCursor}
	case key == "POST /webhooks/resends", key == "POST /server/webhook/resends":
		payload = map[string]any{"pending": 1}
	case key == "GET /inbox/all":
		payload = map[string]any{"inboxes": []map[string]any{{"id": s.inboxID, "name": "Main", "status": "connected"}}}
	case key == "POST /inbox/create", key == "PATCH /inbox/admin-fields", key == "PATCH /inbox",
		key == "GET /inbox/status", key == "POST /inbox/connect", key == "POST /inbox/disconnect",
		key == "PATCH /inbox/profile":
		payload = map[string]any{"id": s.inboxID, "name": "Main", "status": "connected", "channel": "whatsapp_web"}
	case key == "DELETE /inbox":
		payload = map[string]any{"status": "deleted"}
	case key == "POST /inbox/reset":
		payload = map[string]any{"status": "resetting", "retry_after_seconds": 5}
	case key == "POST /inbox/token/rotate":
		payload = map[string]any{"token": "new-inbox-token", "rotated_at": "2027-01-01T00:00:00.000Z"}
	case key == "GET /status":
		payload = map[string]any{
			"info":  "Server health check completed",
			"build": map[string]any{"version": "3.1.8", "revision": "abc123", "date": "2027-01-01"},
			"instance_counts": map[string]any{
				"total": 1, "connected": 1, "reconnecting": 0, "connecting": 0,
				"queued_reconnect": 0, "disconnected": 0, "hibernated": 0, "other": 0,
				"observed_at": "2027-01-01T00:00:00Z",
			},
			"status": map[string]any{
				"server_status": "running", "total_instances": 1,
				"last_check": "2027-01-01T00:00:00Z", "dc": "br-sp", "node": "n1",
			},
		}
	case key == "POST /admin/restart":
		payload = map[string]any{"success": true, "message": "restarting", "delay_ms": 1000}
	case key == "POST /admin/token/rotate":
		payload = map[string]any{"success": true, "admin_token": "new-admin-token"}
	case key == "GET /inbox/group", key == "POST /inbox/group", key == "DELETE /inbox/group",
		(r.Method == http.MethodDelete && len(parts) == 4 && parts[0] == "inbox" && parts[1] == "group"):
		payload = map[string]any{"id": "grp_inb_1", "members": []map[string]any{{"inbox_id": s.inboxID}}}
	case key == "GET /inbox/access":
		payload = map[string]any{"items": []map[string]any{{"id": "acc_1", "name": "Bot", "level": "send"}}}
	case key == "POST /inbox/access",
		(len(parts) == 3 && parts[0] == "inbox" && parts[1] == "access" && r.Method == http.MethodPatch),
		(len(parts) == 5 && parts[0] == "inbox" && parts[1] == "access" && parts[3] == "token"):
		payload = map[string]any{"id": "acc_1", "name": "Bot", "level": "send", "token": "acc_secret_1", "token_last4": "et_1"}
	case key == "GET /access/me":
		payload = map[string]any{"name": "Main", "level": "owner", "inbox_id": s.inboxID, "principal": true, "inboxes": []map[string]any{{"id": s.inboxID}}}
	case key == "GET /inbox/privacy", key == "PATCH /inbox/privacy":
		payload = map[string]any{"last_seen": "contacts", "read_receipts": "all"}
	case key == "GET /inbox/devices":
		payload = map[string]any{"account_id": "5511999990000@s.whatsapp.net", "devices": []any{}}
	case key == "GET /inbox/history-sync":
		payload = map[string]any{"progress": 100, "processing_complete": true}
	case key == "GET /inbox/limits":
		payload = map[string]any{"can_start_chats": true}
	case key == "GET /inbox/proxy", key == "PATCH /inbox/proxy":
		payload = map[string]any{"mode": "residential", "effective_mode": "residential"}
	case key == "GET /proxy-regions/countries":
		payload = map[string]any{"countries": []any{map[string]any{"value": "br", "label": "Brazil"}}}
	case key == "GET /proxy-regions/cities":
		payload = map[string]any{"country": "br", "state": "sp", "cities": []any{map[string]any{"value": "saopaulo", "label": "São Paulo", "state": "sp", "state_label": "São Paulo", "raw_city": "sao_paulo"}}}
	case key == "GET /integrations/chatwoot", key == "PUT /integrations/chatwoot":
		payload = map[string]any{"enabled": true, "url": "https://chatwoot.example.com", "account_id": 1}
	case key == "GET /chats":
		payload = map[string]any{"chats": []map[string]any{{"id": "5511999990001@s.whatsapp.net", "type": "direct", "name": "Alice"}}, "next_cursor": nextCursor}
	case key == "GET /chats/count":
		payload = map[string]any{
			"total_chats":      map[string]any{"total": 10, "unread": 2},
			"open_chats":       map[string]any{"total": 4, "unread": 1},
			"archived_chats":   map[string]any{"total": 2, "unread": 0},
			"group_chats":      map[string]any{"total": 3, "unread": 1},
			"blocked_chats":    map[string]any{"total": 1, "unread": 0},
			"label_counts":     []any{map[string]any{"id": "lbl_1", "name": "VIP", "total": 2, "unread": 1}},
			"attendant_counts": []any{map[string]any{"id": "att_1", "name": "Ana", "total": 3, "unread": 0}},
			"tag_counts":       []any{map[string]any{"name": "hot", "total": 2, "unread": 1}},
		}
	case key == "PATCH /chats", (r.Method == http.MethodGet && len(parts) == 2 && parts[0] == "chats"):
		payload = map[string]any{"id": "5511999990001@s.whatsapp.net", "type": "direct", "name": "Alice"}
	case key == "POST /chats/resolve":
		payload = map[string]any{"resolved": 1}
	case r.Method == http.MethodGet && len(parts) == 3 && parts[0] == "chats" && parts[2] == "picture":
		payload = map[string]any{"url": "https://cdn.example.com/pic.jpg"}
	case key == "POST /chats/notes/refresh":
		payload = map[string]any{"source": "whatsapp"}
	case key == "POST /chats/history-sync":
		payload = map[string]any{"request_id": "hs_1", "status": "completed", "has_more": false}
	case key == "GET /blocks", key == "PUT /blocks", (r.Method == http.MethodDelete && len(parts) == 2 && parts[0] == "blocks"):
		payload = map[string]any{"blocks": []any{"5511999990002@s.whatsapp.net"}}
	case key == "GET /contacts/list":
		payload = map[string]any{"contacts": []map[string]any{{"id": "5511999990001@s.whatsapp.net", "name": "Alice"}}, "next_cursor": nextCursor}
	case key == "POST /numbers/check":
		payload = map[string]any{"results": []map[string]any{{"query": "5511999990001", "jid": "5511999990001@s.whatsapp.net", "exists": true}}}
	case key == "GET /leads/fields", key == "PATCH /leads/fields":
		payload = map[string]any{"fields": []any{map[string]any{"key": "field01", "name": "Company"}}}
	case key == "GET /leads/tags":
		payload = map[string]any{"tags": []map[string]any{{"id": "tag_1", "name": "VIP"}}}
	case key == "POST /leads/tags", key == "PATCH /leads/tags":
		payload = map[string]any{"id": "tag_1", "name": "VIP"}
	case key == "GET /leads":
		payload = map[string]any{"leads": []map[string]any{{"id": "lead_1", "name": "Alice"}}, "next_cursor": nextCursor}
	case key == "PATCH /leads", (r.Method == http.MethodGet && len(parts) == 2 && parts[0] == "leads"):
		payload = map[string]any{"id": "lead_1", "name": "Alice"}
	case key == "GET /labels/list":
		payload = map[string]any{"labels": []map[string]any{{"id": "lbl_1", "name": "Priority"}}}
	case key == "POST /labels", key == "PUT /labels":
		payload = map[string]any{"id": "lbl_1", "name": "Priority"}
	case key == "POST /labels/sync":
		payload = map[string]any{"status": "synced", "full": true}
	case key == "GET /groups":
		payload = map[string]any{"groups": []map[string]any{{"id": "120363000000000001@g.us", "name": "Team"}}, "next_cursor": nextCursor}
	case key == "POST /groups":
		payload = map[string]any{"group": map[string]any{"id": "120363000000000001@g.us", "name": "Team"}}
	case key == "PATCH /groups", key == "POST /group-invites/accept",
		(r.Method == http.MethodGet && len(parts) == 2 && (parts[0] == "groups" || parts[0] == "group-invites")):
		payload = map[string]any{"id": "120363000000000001@g.us", "name": "Team", "is_admin": true, "is_member": true}
	case key == "POST /groups/participants":
		payload = map[string]any{"results": []any{}, "needs_refresh": false}
	case key == "POST /groups/invite-link/reset":
		payload = map[string]any{"invite_link": "https://chat.whatsapp.com/example"}
	case key == "POST /groups/subgroups":
		payload = map[string]any{"results": []any{}}
	case key == "GET /status-posts":
		payload = map[string]any{"status_posts": []map[string]any{{"id": "st_1", "type": "text", "text": "Update"}}, "next_cursor": nextCursor}
	case key == "POST /status-posts":
		payload = map[string]any{"message": map[string]any{"id": "st_1", "type": "text", "text": "Update"}}
	case key == "POST /calls":
		payload = map[string]any{"call": map[string]any{"id": "call_1"}}
	case key == "POST /calls/token":
		payload = map[string]any{"token": "call_tok_1", "url": "wss://example.orkesio.dev/calls/agent?token=call_tok_1"}
	case key == "GET /calls/agents":
		payload = map[string]any{"items": []any{}}
	case key == "GET /replies":
		payload = map[string]any{"replies": []map[string]any{{"id": "rep_1", "shortcut": "/hi"}}, "next_cursor": nextCursor}
	case key == "POST /replies", key == "PATCH /replies", (r.Method == http.MethodGet && len(parts) == 2 && parts[0] == "replies"):
		payload = map[string]any{"id": "rep_1", "shortcut": "/hi"}
	case key == "GET /campaigns":
		payload = map[string]any{"campaigns": []map[string]any{{"id": "cmp_1", "name": "Launch", "status": "scheduled"}}, "next_cursor": nextCursor}
	case key == "GET /campaigns/stats":
		payload = map[string]any{"status": "idle", "messages_processed": 10}
	case key == "POST /campaigns", key == "PATCH /campaigns", (r.Method == http.MethodGet && len(parts) == 2 && parts[0] == "campaigns"):
		payload = map[string]any{"id": "cmp_1", "name": "Launch", "status": "scheduled"}
	case key == "DELETE /campaigns":
		payload = map[string]any{"deleted_messages": 5, "deleted_campaigns": 1}
	case r.Method == http.MethodGet && len(parts) == 3 && parts[0] == "campaigns" && parts[2] == "messages":
		payload = map[string]any{"messages": []any{map[string]any{"id": "cm_1"}}, "next_cursor": nextCursor}
	case key == "GET /newsletters":
		payload = map[string]any{"newsletters": []map[string]any{{"id": "120363000000000002@newsletter", "name": "News"}}}
	case key == "GET /newsletter-directory":
		payload = map[string]any{"newsletters": []map[string]any{{"id": "120363000000000002@newsletter", "name": "News"}}, "next_cursor": nextCursor}
	case key == "POST /newsletters", key == "PATCH /newsletters",
		(r.Method == http.MethodGet && len(parts) == 2 && (parts[0] == "newsletters" || parts[0] == "newsletter-invites")):
		payload = map[string]any{"id": "120363000000000002@newsletter", "name": "News"}
	case r.Method == http.MethodPost && len(parts) == 3 && parts[0] == "newsletters" && parts[2] == "live-updates":
		payload = map[string]any{"expires_in": 300}
	case r.Method == http.MethodGet && len(parts) == 3 && parts[0] == "newsletters" && parts[2] == "messages":
		payload = map[string]any{"messages": []map[string]any{{"id": "np_1", "server_id": 1}}, "next_cursor": nextCursor}
	case key == "PATCH /newsletters/messages":
		payload = map[string]any{"id": "np_1", "server_id": 1}
	case key == "PATCH /business-profiles/me", (r.Method == http.MethodGet && len(parts) == 2 && parts[0] == "business-profiles"):
		payload = map[string]any{"id": "biz_1", "description": "Store"}
	case key == "GET /business-categories":
		payload = map[string]any{"categories": []any{map[string]any{"id": "cat_1", "name": "Software"}}}
	case key == "GET /catalog/products":
		payload = map[string]any{"products": []map[string]any{{"id": "prod_1", "name": "Plan", "price": "19990", "currency": "BRL"}}, "next_cursor": nextCursor}
	case key == "POST /catalog/products", key == "PATCH /catalog/products",
		(r.Method == http.MethodGet && len(parts) == 3 && parts[0] == "catalog" && parts[1] == "products"):
		payload = map[string]any{"id": "prod_1", "name": "Plan", "price": "19990", "currency": "BRL"}
	case key == "GET /catalog/collections":
		payload = map[string]any{"collections": []map[string]any{{"id": "col_1", "name": "Featured"}}, "next_cursor": nextCursor}
	case key == "POST /catalog/collections", key == "PATCH /catalog/collections":
		payload = map[string]any{"id": "col_1", "name": "Featured", "review_status": "approved"}
	}

	writeJSON(w, http.StatusOK, payload)
}

// writeJSON writes v encoded as JSON with statusCode.
func writeJSON(w http.ResponseWriter, statusCode int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	_ = json.NewEncoder(w).Encode(v)
}

// writeOrkesioError writes an Orkesio {error, message, field} JSON error.
func writeOrkesioError(w http.ResponseWriter, statusCode int, code, field, msg string) {
	out := map[string]string{"error": code, "message": msg}
	if field != "" {
		out["field"] = field
	}
	writeJSON(w, statusCode, out)
}
