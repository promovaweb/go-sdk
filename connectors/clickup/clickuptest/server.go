package clickuptest

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	clickup "github.com/promovaweb/go-sdk/connectors/clickup"
)

// DefaultPersonalToken is the Personal API Token accepted by [NewServer] by
// default ("Authorization: pk_test_default_token_123456").
const DefaultPersonalToken = "pk_test_default_token_123456"

// DefaultOAuthToken is the OAuth 2.0 Bearer token accepted by [NewServer] by
// default ("Authorization: Bearer oauth_test_default_token_123456").
const DefaultOAuthToken = "oauth_test_default_token_123456" //nolint:gosec // fake token for in-memory test server

// RecordedRequest captures an HTTP request received by [Server].
type RecordedRequest struct {
	// Method is the HTTP method (e.g. GET, POST).
	Method string
	// Path is the request URL path.
	Path string
	// RawQuery is the raw URL query string.
	RawQuery string
	// Header is a cloned copy of the incoming HTTP headers.
	Header http.Header
	// Body is a copy of the raw request body bytes.
	Body []byte
}

// routeSpec describes one documented ClickUp API route enforced by [Server].
type routeSpec struct {
	// method is the HTTP method.
	method string
	// pattern is the full API path template (e.g. "/api/v2/team").
	pattern string
	// segments are the split path segments of pattern.
	segments []string
	// multipart reports whether the endpoint expects multipart/form-data.
	multipart bool
	// skipAuth reports whether the endpoint does not require Authorization.
	skipAuth bool
	// hasBody reports whether a JSON request body may be validated.
	hasBody bool
	// hasResp reports whether the endpoint returns a JSON object by default.
	hasResp bool
	// status is the default 2xx HTTP status code.
	status int
}

// Server is a strict in-memory fake ClickUp API v2 and v3 server for tests.
// It validates authentication headers, documented paths and HTTP methods, JSON
// and multipart payloads, and rejects undocumented routes with 404/405.
type Server struct {
	// PersonalToken is the expected Personal API Token (no Bearer prefix).
	PersonalToken string
	// OAuthToken is the expected OAuth 2.0 token (with Bearer prefix).
	OAuthToken string

	// srv is the underlying httptest.Server.
	srv *httptest.Server
	// mu guards overrides and requests.
	mu sync.Mutex
	// overrides maps "METHOD /exact/path" to custom test handlers.
	overrides map[string]http.HandlerFunc
	// requests records every HTTP request received by the server.
	requests []RecordedRequest
}

// NewServer starts a strict fake ClickUp API server registered for cleanup on
// tb. It accepts [DefaultPersonalToken] (no Bearer) and [DefaultOAuthToken]
// (with Bearer) by default.
func NewServer(tb testing.TB) *Server {
	tb.Helper()
	s := &Server{
		PersonalToken: DefaultPersonalToken,
		OAuthToken:    DefaultOAuthToken,
		overrides:     make(map[string]http.HandlerFunc),
	}
	s.srv = httptest.NewServer(http.HandlerFunc(s.serveHTTP))
	tb.Cleanup(s.srv.Close)
	return s
}

// URL returns the base URL of the fake server (e.g. "http://127.0.0.1:xxxxx").
func (s *Server) URL() string {
	return s.srv.URL
}

// Client returns a [*clickup.Client] pointed at s, authenticated with
// [Server.PersonalToken] and configured with [clickup.NoRetry] by default.
// Additional opts override the defaults.
func (s *Server) Client(tb testing.TB, opts ...clickup.Option) *clickup.Client {
	tb.Helper()
	baseOpts := []clickup.Option{
		clickup.WithBaseURL(s.URL()),
		clickup.WithPersonalToken(clickup.NewSecret(s.PersonalToken)),
		clickup.WithRetry(clickup.NoRetry()),
	}
	baseOpts = append(baseOpts, opts...)
	c, err := clickup.NewClient(baseOpts...)
	if err != nil {
		tb.Fatalf("clickuptest.Server.Client: %v", err)
	}
	return c
}

// Handle registers a custom handler for exact method and path (for example,
// "GET", "/api/v2/team"), overriding the default strict response.
func (s *Server) Handle(method, path string, h http.HandlerFunc) {
	s.mu.Lock()
	s.overrides[strings.ToUpper(method)+" "+path] = h
	s.mu.Unlock()
}

// Requests returns a snapshot copy of all HTTP requests received by s.
func (s *Server) Requests() []RecordedRequest {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make([]RecordedRequest, len(s.requests))
	copy(out, s.requests)
	return out
}

// serveHTTP handles incoming HTTP requests with strict route, auth, and
// payload validation.
func (s *Server) serveHTTP(w http.ResponseWriter, r *http.Request) {
	body, _ := io.ReadAll(r.Body)
	r.Body = io.NopCloser(strings.NewReader(string(body)))

	s.mu.Lock()
	s.requests = append(s.requests, RecordedRequest{
		Method:   r.Method,
		Path:     r.URL.Path,
		RawQuery: r.URL.RawQuery,
		Header:   r.Header.Clone(),
		Body:     body,
	})
	override := s.overrides[r.Method+" "+r.URL.Path]
	s.mu.Unlock()

	if override != nil {
		override(w, r)
		return
	}

	segs := splitPath(r.URL.Path)
	var matched *routeSpec
	pathMatched := false
	for i := range documentedRoutes {
		rt := &documentedRoutes[i]
		if matchSegments(rt.segments, segs) {
			pathMatched = true
			if rt.method == r.Method {
				matched = rt
				break
			}
		}
	}

	if matched == nil {
		if pathMatched {
			writeClickUpError(w, r.URL.Path, http.StatusMethodNotAllowed, "METHOD_NOT_ALLOWED", "method not allowed")
			return
		}
		writeClickUpError(w, r.URL.Path, http.StatusNotFound, "ITEM_015", "route not found")
		return
	}

	if !matched.skipAuth && !s.checkAuth(r.Header.Get("Authorization")) {
		writeClickUpError(w, r.URL.Path, http.StatusUnauthorized, "OAUTH_019", "Oauth token not found")
		return
	}

	if matched.multipart {
		ct := r.Header.Get("Content-Type")
		if !strings.HasPrefix(ct, "multipart/form-data") {
			writeClickUpError(w, r.URL.Path, http.StatusBadRequest, "ATTACH_001", "expected multipart/form-data")
			return
		}
		if err := r.ParseMultipartForm(4 << 20); err != nil {
			writeClickUpError(w, r.URL.Path, http.StatusBadRequest, "ATTACH_002", "invalid multipart form")
			return
		}
	} else if matched.hasBody && len(strings.TrimSpace(string(body))) > 0 {
		ct := r.Header.Get("Content-Type")
		if !strings.HasPrefix(ct, "application/json") {
			writeClickUpError(w, r.URL.Path, http.StatusBadRequest, "JSON_001", "expected application/json")
			return
		}
		if !json.Valid(body) {
			writeClickUpError(w, r.URL.Path, http.StatusBadRequest, "JSON_002", "invalid JSON body")
			return
		}
	}

	w.Header().Set("X-RateLimit-Limit", "100")
	w.Header().Set("X-RateLimit-Remaining", "99")
	w.Header().Set("X-RateLimit-Reset", "1893456000")
	w.Header().Set("X-Request-Id", "req_test_1")

	if !matched.hasResp || matched.status == http.StatusNoContent {
		w.WriteHeader(matched.status)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(matched.status)
	if strings.HasSuffix(matched.pattern, "/page_listing") || (matched.method == http.MethodGet && strings.HasSuffix(matched.pattern, "/pages")) {
		_, _ = w.Write([]byte(`[]`))
		return
	}
	_, _ = w.Write([]byte(`{}`))
}

// checkAuth validates that auth matches either the raw PersonalToken (without
// Bearer) or "Bearer " + OAuthToken.
func (s *Server) checkAuth(auth string) bool {
	if auth == "" {
		return false
	}
	if s.PersonalToken != "" && auth == s.PersonalToken {
		return true
	}
	if s.OAuthToken != "" && auth == "Bearer "+s.OAuthToken {
		return true
	}
	return false
}

// writeClickUpError writes a v2 or v3 formatted ClickUp JSON error response.
func writeClickUpError(w http.ResponseWriter, path string, status int, code, msg string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if strings.HasPrefix(path, "/api/v3/") {
		_ = json.NewEncoder(w).Encode(map[string]any{
			"status":   status,
			"message":  msg,
			"trace_id": "tr_test_1",
		})
		return
	}
	_ = json.NewEncoder(w).Encode(map[string]any{
		"err":   msg,
		"ECODE": code,
	})
}

// splitPath splits a URL path into non-empty segments.
func splitPath(p string) []string {
	trimmed := strings.Trim(p, "/")
	if trimmed == "" {
		return nil
	}
	return strings.Split(trimmed, "/")
}

// matchSegments reports whether pattern matches segs, treating "{...}" as a
// single wildcard segment.
func matchSegments(pattern, segs []string) bool {
	if len(pattern) != len(segs) {
		return false
	}
	for i := range pattern {
		if strings.HasPrefix(pattern[i], "{") && strings.HasSuffix(pattern[i], "}") {
			continue
		}
		if pattern[i] != segs[i] {
			return false
		}
	}
	return true
}

// documentedRoutes lists all 211 ClickUp API v2 and v3 routes enforced by [Server].
var documentedRoutes = []routeSpec{
	{method: "GET", pattern: "/api/v2/group", segments: []string{"api", "v2", "group"}, multipart: false, skipAuth: false, hasBody: false, hasResp: true, status: 200},
	{method: "GET", pattern: "/api/v2/team", segments: []string{"api", "v2", "team"}, multipart: false, skipAuth: false, hasBody: false, hasResp: true, status: 200},
	{method: "GET", pattern: "/api/v2/user", segments: []string{"api", "v2", "user"}, multipart: false, skipAuth: false, hasBody: false, hasResp: true, status: 200},
	{method: "POST", pattern: "/api/v2/oauth/token", segments: []string{"api", "v2", "oauth", "token"}, multipart: false, skipAuth: true, hasBody: true, hasResp: true, status: 200},
	{method: "GET", pattern: "/api/v3/users/userinfo", segments: []string{"api", "v3", "users", "userinfo"}, multipart: false, skipAuth: false, hasBody: false, hasResp: true, status: 200},
	{method: "POST", pattern: "/api/v3/users/userinfo", segments: []string{"api", "v3", "users", "userinfo"}, multipart: false, skipAuth: false, hasBody: false, hasResp: true, status: 200},
	{method: "DELETE", pattern: "/api/v2/checklist/{checklist_id}", segments: []string{"api", "v2", "checklist", "{checklist_id}"}, multipart: false, skipAuth: false, hasBody: false, hasResp: false, status: 200},
	{method: "PUT", pattern: "/api/v2/checklist/{checklist_id}", segments: []string{"api", "v2", "checklist", "{checklist_id}"}, multipart: false, skipAuth: false, hasBody: true, hasResp: true, status: 200},
	{method: "DELETE", pattern: "/api/v2/comment/{comment_id}", segments: []string{"api", "v2", "comment", "{comment_id}"}, multipart: false, skipAuth: false, hasBody: false, hasResp: false, status: 200},
	{method: "PUT", pattern: "/api/v2/comment/{comment_id}", segments: []string{"api", "v2", "comment", "{comment_id}"}, multipart: false, skipAuth: false, hasBody: true, hasResp: false, status: 200},
	{method: "DELETE", pattern: "/api/v2/folder/{folder_id}", segments: []string{"api", "v2", "folder", "{folder_id}"}, multipart: false, skipAuth: false, hasBody: false, hasResp: false, status: 200},
	{method: "GET", pattern: "/api/v2/folder/{folder_id}", segments: []string{"api", "v2", "folder", "{folder_id}"}, multipart: false, skipAuth: false, hasBody: false, hasResp: true, status: 200},
	{method: "PUT", pattern: "/api/v2/folder/{folder_id}", segments: []string{"api", "v2", "folder", "{folder_id}"}, multipart: false, skipAuth: false, hasBody: true, hasResp: true, status: 200},
	{method: "DELETE", pattern: "/api/v2/goal/{goal_id}", segments: []string{"api", "v2", "goal", "{goal_id}"}, multipart: false, skipAuth: false, hasBody: false, hasResp: false, status: 200},
	{method: "GET", pattern: "/api/v2/goal/{goal_id}", segments: []string{"api", "v2", "goal", "{goal_id}"}, multipart: false, skipAuth: false, hasBody: false, hasResp: true, status: 200},
	{method: "PUT", pattern: "/api/v2/goal/{goal_id}", segments: []string{"api", "v2", "goal", "{goal_id}"}, multipart: false, skipAuth: false, hasBody: true, hasResp: true, status: 200},
	{method: "DELETE", pattern: "/api/v2/group/{group_id}", segments: []string{"api", "v2", "group", "{group_id}"}, multipart: false, skipAuth: false, hasBody: false, hasResp: false, status: 200},
	{method: "PUT", pattern: "/api/v2/group/{group_id}", segments: []string{"api", "v2", "group", "{group_id}"}, multipart: false, skipAuth: false, hasBody: true, hasResp: true, status: 200},
	{method: "DELETE", pattern: "/api/v2/key_result/{key_result_id}", segments: []string{"api", "v2", "key_result", "{key_result_id}"}, multipart: false, skipAuth: false, hasBody: false, hasResp: false, status: 200},
	{method: "PUT", pattern: "/api/v2/key_result/{key_result_id}", segments: []string{"api", "v2", "key_result", "{key_result_id}"}, multipart: false, skipAuth: false, hasBody: true, hasResp: true, status: 200},
	{method: "DELETE", pattern: "/api/v2/list/{list_id}", segments: []string{"api", "v2", "list", "{list_id}"}, multipart: false, skipAuth: false, hasBody: false, hasResp: false, status: 200},
	{method: "GET", pattern: "/api/v2/list/{list_id}", segments: []string{"api", "v2", "list", "{list_id}"}, multipart: false, skipAuth: false, hasBody: false, hasResp: true, status: 200},
	{method: "PUT", pattern: "/api/v2/list/{list_id}", segments: []string{"api", "v2", "list", "{list_id}"}, multipart: false, skipAuth: false, hasBody: true, hasResp: true, status: 200},
	{method: "DELETE", pattern: "/api/v2/space/{space_id}", segments: []string{"api", "v2", "space", "{space_id}"}, multipart: false, skipAuth: false, hasBody: false, hasResp: false, status: 200},
	{method: "GET", pattern: "/api/v2/space/{space_id}", segments: []string{"api", "v2", "space", "{space_id}"}, multipart: false, skipAuth: false, hasBody: false, hasResp: true, status: 200},
	{method: "PUT", pattern: "/api/v2/space/{space_id}", segments: []string{"api", "v2", "space", "{space_id}"}, multipart: false, skipAuth: false, hasBody: true, hasResp: true, status: 200},
	{method: "DELETE", pattern: "/api/v2/task/{task_id}", segments: []string{"api", "v2", "task", "{task_id}"}, multipart: false, skipAuth: false, hasBody: false, hasResp: false, status: 204},
	{method: "GET", pattern: "/api/v2/task/{task_id}", segments: []string{"api", "v2", "task", "{task_id}"}, multipart: false, skipAuth: false, hasBody: false, hasResp: true, status: 200},
	{method: "PUT", pattern: "/api/v2/task/{task_id}", segments: []string{"api", "v2", "task", "{task_id}"}, multipart: false, skipAuth: false, hasBody: true, hasResp: true, status: 200},
	{method: "DELETE", pattern: "/api/v2/view/{view_id}", segments: []string{"api", "v2", "view", "{view_id}"}, multipart: false, skipAuth: false, hasBody: false, hasResp: false, status: 200},
	{method: "GET", pattern: "/api/v2/view/{view_id}", segments: []string{"api", "v2", "view", "{view_id}"}, multipart: false, skipAuth: false, hasBody: false, hasResp: true, status: 200},
	{method: "PUT", pattern: "/api/v2/view/{view_id}", segments: []string{"api", "v2", "view", "{view_id}"}, multipart: false, skipAuth: false, hasBody: true, hasResp: true, status: 200},
	{method: "DELETE", pattern: "/api/v2/webhook/{webhook_id}", segments: []string{"api", "v2", "webhook", "{webhook_id}"}, multipart: false, skipAuth: false, hasBody: false, hasResp: false, status: 200},
	{method: "PUT", pattern: "/api/v2/webhook/{webhook_id}", segments: []string{"api", "v2", "webhook", "{webhook_id}"}, multipart: false, skipAuth: false, hasBody: true, hasResp: true, status: 200},
	{method: "GET", pattern: "/api/v2/task/bulk_time_in_status/task_ids", segments: []string{"api", "v2", "task", "bulk_time_in_status", "task_ids"}, multipart: false, skipAuth: false, hasBody: false, hasResp: true, status: 200},
	{method: "GET", pattern: "/api/v3/utils/oidc/jwks", segments: []string{"api", "v3", "utils", "oidc", "jwks"}, multipart: false, skipAuth: true, hasBody: false, hasResp: true, status: 200},
	{method: "POST", pattern: "/api/v2/checklist/{checklist_id}/checklist_item", segments: []string{"api", "v2", "checklist", "{checklist_id}", "checklist_item"}, multipart: false, skipAuth: false, hasBody: true, hasResp: true, status: 200},
	{method: "GET", pattern: "/api/v2/comment/{comment_id}/reply", segments: []string{"api", "v2", "comment", "{comment_id}", "reply"}, multipart: false, skipAuth: false, hasBody: false, hasResp: true, status: 200},
	{method: "POST", pattern: "/api/v2/comment/{comment_id}/reply", segments: []string{"api", "v2", "comment", "{comment_id}", "reply"}, multipart: false, skipAuth: false, hasBody: true, hasResp: true, status: 200},
	{method: "GET", pattern: "/api/v2/folder/{folder_id}/field", segments: []string{"api", "v2", "folder", "{folder_id}", "field"}, multipart: false, skipAuth: false, hasBody: false, hasResp: true, status: 200},
	{method: "GET", pattern: "/api/v2/folder/{folder_id}/list", segments: []string{"api", "v2", "folder", "{folder_id}", "list"}, multipart: false, skipAuth: false, hasBody: false, hasResp: true, status: 200},
	{method: "POST", pattern: "/api/v2/folder/{folder_id}/list", segments: []string{"api", "v2", "folder", "{folder_id}", "list"}, multipart: false, skipAuth: false, hasBody: true, hasResp: true, status: 200},
	{method: "PUT", pattern: "/api/v2/folder/{folder_id}/position", segments: []string{"api", "v2", "folder", "{folder_id}", "position"}, multipart: false, skipAuth: false, hasBody: true, hasResp: true, status: 200},
	{method: "GET", pattern: "/api/v2/folder/{folder_id}/view", segments: []string{"api", "v2", "folder", "{folder_id}", "view"}, multipart: false, skipAuth: false, hasBody: false, hasResp: true, status: 200},
	{method: "POST", pattern: "/api/v2/folder/{folder_id}/view", segments: []string{"api", "v2", "folder", "{folder_id}", "view"}, multipart: false, skipAuth: false, hasBody: true, hasResp: true, status: 200},
	{method: "POST", pattern: "/api/v2/goal/{goal_id}/key_result", segments: []string{"api", "v2", "goal", "{goal_id}", "key_result"}, multipart: false, skipAuth: false, hasBody: true, hasResp: true, status: 200},
	{method: "GET", pattern: "/api/v2/list/{list_id}/comment", segments: []string{"api", "v2", "list", "{list_id}", "comment"}, multipart: false, skipAuth: false, hasBody: false, hasResp: true, status: 200},
	{method: "POST", pattern: "/api/v2/list/{list_id}/comment", segments: []string{"api", "v2", "list", "{list_id}", "comment"}, multipart: false, skipAuth: false, hasBody: true, hasResp: true, status: 200},
	{method: "GET", pattern: "/api/v2/list/{list_id}/field", segments: []string{"api", "v2", "list", "{list_id}", "field"}, multipart: false, skipAuth: false, hasBody: false, hasResp: true, status: 200},
	{method: "GET", pattern: "/api/v2/list/{list_id}/member", segments: []string{"api", "v2", "list", "{list_id}", "member"}, multipart: false, skipAuth: false, hasBody: false, hasResp: true, status: 200},
	{method: "GET", pattern: "/api/v2/list/{list_id}/task", segments: []string{"api", "v2", "list", "{list_id}", "task"}, multipart: false, skipAuth: false, hasBody: false, hasResp: true, status: 200},
	{method: "POST", pattern: "/api/v2/list/{list_id}/task", segments: []string{"api", "v2", "list", "{list_id}", "task"}, multipart: false, skipAuth: false, hasBody: true, hasResp: true, status: 200},
	{method: "GET", pattern: "/api/v2/list/{list_id}/view", segments: []string{"api", "v2", "list", "{list_id}", "view"}, multipart: false, skipAuth: false, hasBody: false, hasResp: true, status: 200},
	{method: "POST", pattern: "/api/v2/list/{list_id}/view", segments: []string{"api", "v2", "list", "{list_id}", "view"}, multipart: false, skipAuth: false, hasBody: true, hasResp: true, status: 200},
	{method: "GET", pattern: "/api/v2/space/{space_id}/field", segments: []string{"api", "v2", "space", "{space_id}", "field"}, multipart: false, skipAuth: false, hasBody: false, hasResp: true, status: 200},
	{method: "GET", pattern: "/api/v2/space/{space_id}/folder", segments: []string{"api", "v2", "space", "{space_id}", "folder"}, multipart: false, skipAuth: false, hasBody: false, hasResp: true, status: 200},
	{method: "POST", pattern: "/api/v2/space/{space_id}/folder", segments: []string{"api", "v2", "space", "{space_id}", "folder"}, multipart: false, skipAuth: false, hasBody: true, hasResp: true, status: 200},
	{method: "GET", pattern: "/api/v2/space/{space_id}/list", segments: []string{"api", "v2", "space", "{space_id}", "list"}, multipart: false, skipAuth: false, hasBody: false, hasResp: true, status: 200},
	{method: "POST", pattern: "/api/v2/space/{space_id}/list", segments: []string{"api", "v2", "space", "{space_id}", "list"}, multipart: false, skipAuth: false, hasBody: true, hasResp: true, status: 200},
	{method: "GET", pattern: "/api/v2/space/{space_id}/tag", segments: []string{"api", "v2", "space", "{space_id}", "tag"}, multipart: false, skipAuth: false, hasBody: false, hasResp: true, status: 200},
	{method: "POST", pattern: "/api/v2/space/{space_id}/tag", segments: []string{"api", "v2", "space", "{space_id}", "tag"}, multipart: false, skipAuth: false, hasBody: true, hasResp: false, status: 200},
	{method: "GET", pattern: "/api/v2/space/{space_id}/view", segments: []string{"api", "v2", "space", "{space_id}", "view"}, multipart: false, skipAuth: false, hasBody: false, hasResp: true, status: 200},
	{method: "POST", pattern: "/api/v2/space/{space_id}/view", segments: []string{"api", "v2", "space", "{space_id}", "view"}, multipart: false, skipAuth: false, hasBody: true, hasResp: true, status: 200},
	{method: "POST", pattern: "/api/v2/task/{task_id}/attachment", segments: []string{"api", "v2", "task", "{task_id}", "attachment"}, multipart: true, skipAuth: false, hasBody: false, hasResp: true, status: 200},
	{method: "POST", pattern: "/api/v2/task/{task_id}/checklist", segments: []string{"api", "v2", "task", "{task_id}", "checklist"}, multipart: false, skipAuth: false, hasBody: true, hasResp: true, status: 200},
	{method: "GET", pattern: "/api/v2/task/{task_id}/comment", segments: []string{"api", "v2", "task", "{task_id}", "comment"}, multipart: false, skipAuth: false, hasBody: false, hasResp: true, status: 200},
	{method: "POST", pattern: "/api/v2/task/{task_id}/comment", segments: []string{"api", "v2", "task", "{task_id}", "comment"}, multipart: false, skipAuth: false, hasBody: true, hasResp: true, status: 200},
	{method: "DELETE", pattern: "/api/v2/task/{task_id}/dependency", segments: []string{"api", "v2", "task", "{task_id}", "dependency"}, multipart: false, skipAuth: false, hasBody: false, hasResp: false, status: 200},
	{method: "POST", pattern: "/api/v2/task/{task_id}/dependency", segments: []string{"api", "v2", "task", "{task_id}", "dependency"}, multipart: false, skipAuth: false, hasBody: true, hasResp: false, status: 200},
	{method: "GET", pattern: "/api/v2/task/{task_id}/member", segments: []string{"api", "v2", "task", "{task_id}", "member"}, multipart: false, skipAuth: false, hasBody: false, hasResp: true, status: 200},
	{method: "POST", pattern: "/api/v2/task/{task_id}/merge", segments: []string{"api", "v2", "task", "{task_id}", "merge"}, multipart: false, skipAuth: false, hasBody: true, hasResp: true, status: 200},
	{method: "GET", pattern: "/api/v2/task/{task_id}/time", segments: []string{"api", "v2", "task", "{task_id}", "time"}, multipart: false, skipAuth: false, hasBody: false, hasResp: true, status: 200},
	{method: "POST", pattern: "/api/v2/task/{task_id}/time", segments: []string{"api", "v2", "task", "{task_id}", "time"}, multipart: false, skipAuth: false, hasBody: true, hasResp: true, status: 200},
	{method: "GET", pattern: "/api/v2/task/{task_id}/time_in_status", segments: []string{"api", "v2", "task", "{task_id}", "time_in_status"}, multipart: false, skipAuth: false, hasBody: false, hasResp: true, status: 200},
	{method: "GET", pattern: "/api/v2/team/{team_Id}/task", segments: []string{"api", "v2", "team", "{team_Id}", "task"}, multipart: false, skipAuth: false, hasBody: false, hasResp: true, status: 200},
	{method: "GET", pattern: "/api/v2/team/{team_Id}/time_entries", segments: []string{"api", "v2", "team", "{team_Id}", "time_entries"}, multipart: false, skipAuth: false, hasBody: false, hasResp: true, status: 200},
	{method: "POST", pattern: "/api/v2/team/{team_Id}/time_entries", segments: []string{"api", "v2", "team", "{team_Id}", "time_entries"}, multipart: false, skipAuth: false, hasBody: true, hasResp: true, status: 200},
	{method: "GET", pattern: "/api/v2/team/{team_id}/custom_item", segments: []string{"api", "v2", "team", "{team_id}", "custom_item"}, multipart: false, skipAuth: false, hasBody: false, hasResp: true, status: 200},
	{method: "GET", pattern: "/api/v2/team/{team_id}/customroles", segments: []string{"api", "v2", "team", "{team_id}", "customroles"}, multipart: false, skipAuth: false, hasBody: false, hasResp: true, status: 200},
	{method: "GET", pattern: "/api/v2/team/{team_id}/field", segments: []string{"api", "v2", "team", "{team_id}", "field"}, multipart: false, skipAuth: false, hasBody: false, hasResp: true, status: 200},
	{method: "GET", pattern: "/api/v2/team/{team_id}/folder_template", segments: []string{"api", "v2", "team", "{team_id}", "folder_template"}, multipart: false, skipAuth: false, hasBody: false, hasResp: true, status: 200},
	{method: "GET", pattern: "/api/v2/team/{team_id}/goal", segments: []string{"api", "v2", "team", "{team_id}", "goal"}, multipart: false, skipAuth: false, hasBody: false, hasResp: true, status: 200},
	{method: "POST", pattern: "/api/v2/team/{team_id}/goal", segments: []string{"api", "v2", "team", "{team_id}", "goal"}, multipart: false, skipAuth: false, hasBody: true, hasResp: true, status: 200},
	{method: "POST", pattern: "/api/v2/team/{team_id}/group", segments: []string{"api", "v2", "team", "{team_id}", "group"}, multipart: false, skipAuth: false, hasBody: true, hasResp: true, status: 200},
	{method: "POST", pattern: "/api/v2/team/{team_id}/guest", segments: []string{"api", "v2", "team", "{team_id}", "guest"}, multipart: false, skipAuth: false, hasBody: true, hasResp: true, status: 200},
	{method: "GET", pattern: "/api/v2/team/{team_id}/list_template", segments: []string{"api", "v2", "team", "{team_id}", "list_template"}, multipart: false, skipAuth: false, hasBody: false, hasResp: true, status: 200},
	{method: "GET", pattern: "/api/v2/team/{team_id}/plan", segments: []string{"api", "v2", "team", "{team_id}", "plan"}, multipart: false, skipAuth: false, hasBody: false, hasResp: true, status: 200},
	{method: "GET", pattern: "/api/v2/team/{team_id}/seats", segments: []string{"api", "v2", "team", "{team_id}", "seats"}, multipart: false, skipAuth: false, hasBody: false, hasResp: true, status: 200},
	{method: "GET", pattern: "/api/v2/team/{team_id}/shared", segments: []string{"api", "v2", "team", "{team_id}", "shared"}, multipart: false, skipAuth: false, hasBody: false, hasResp: true, status: 200},
	{method: "GET", pattern: "/api/v2/team/{team_id}/space", segments: []string{"api", "v2", "team", "{team_id}", "space"}, multipart: false, skipAuth: false, hasBody: false, hasResp: true, status: 200},
	{method: "POST", pattern: "/api/v2/team/{team_id}/space", segments: []string{"api", "v2", "team", "{team_id}", "space"}, multipart: false, skipAuth: false, hasBody: true, hasResp: true, status: 200},
	{method: "GET", pattern: "/api/v2/team/{team_id}/taskTemplate", segments: []string{"api", "v2", "team", "{team_id}", "taskTemplate"}, multipart: false, skipAuth: false, hasBody: false, hasResp: true, status: 200},
	{method: "POST", pattern: "/api/v2/team/{team_id}/user", segments: []string{"api", "v2", "team", "{team_id}", "user"}, multipart: false, skipAuth: false, hasBody: true, hasResp: true, status: 200},
	{method: "GET", pattern: "/api/v2/team/{team_id}/view", segments: []string{"api", "v2", "team", "{team_id}", "view"}, multipart: false, skipAuth: false, hasBody: false, hasResp: true, status: 200},
	{method: "POST", pattern: "/api/v2/team/{team_id}/view", segments: []string{"api", "v2", "team", "{team_id}", "view"}, multipart: false, skipAuth: false, hasBody: true, hasResp: true, status: 200},
	{method: "GET", pattern: "/api/v2/team/{team_id}/webhook", segments: []string{"api", "v2", "team", "{team_id}", "webhook"}, multipart: false, skipAuth: false, hasBody: false, hasResp: true, status: 200},
	{method: "POST", pattern: "/api/v2/team/{team_id}/webhook", segments: []string{"api", "v2", "team", "{team_id}", "webhook"}, multipart: false, skipAuth: false, hasBody: true, hasResp: true, status: 200},
	{method: "GET", pattern: "/api/v2/view/{view_id}/comment", segments: []string{"api", "v2", "view", "{view_id}", "comment"}, multipart: false, skipAuth: false, hasBody: false, hasResp: true, status: 200},
	{method: "POST", pattern: "/api/v2/view/{view_id}/comment", segments: []string{"api", "v2", "view", "{view_id}", "comment"}, multipart: false, skipAuth: false, hasBody: true, hasResp: true, status: 200},
	{method: "GET", pattern: "/api/v2/view/{view_id}/task", segments: []string{"api", "v2", "view", "{view_id}", "task"}, multipart: false, skipAuth: false, hasBody: false, hasResp: true, status: 200},
	{method: "GET", pattern: "/api/v3/workspaces/{workspace_id}/ai_credit_usage", segments: []string{"api", "v3", "workspaces", "{workspace_id}", "ai_credit_usage"}, multipart: false, skipAuth: false, hasBody: false, hasResp: true, status: 200},
	{method: "POST", pattern: "/api/v3/workspaces/{workspace_id}/auditlogs", segments: []string{"api", "v3", "workspaces", "{workspace_id}", "auditlogs"}, multipart: false, skipAuth: false, hasBody: true, hasResp: true, status: 200},
	{method: "GET", pattern: "/api/v3/workspaces/{workspace_id}/docs", segments: []string{"api", "v3", "workspaces", "{workspace_id}", "docs"}, multipart: false, skipAuth: false, hasBody: false, hasResp: true, status: 200},
	{method: "POST", pattern: "/api/v3/workspaces/{workspace_id}/docs", segments: []string{"api", "v3", "workspaces", "{workspace_id}", "docs"}, multipart: false, skipAuth: false, hasBody: true, hasResp: true, status: 201},
	{method: "GET", pattern: "/api/v3/workspaces/{workspace_id}/people_fields", segments: []string{"api", "v3", "workspaces", "{workspace_id}", "people_fields"}, multipart: false, skipAuth: false, hasBody: false, hasResp: true, status: 200},
	{method: "POST", pattern: "/api/v2/team/{team_Id}/time_entries/start", segments: []string{"api", "v2", "team", "{team_Id}", "time_entries", "start"}, multipart: false, skipAuth: false, hasBody: true, hasResp: true, status: 200},
	{method: "GET", pattern: "/api/v2/team/{team_id}/time_entries/current", segments: []string{"api", "v2", "team", "{team_id}", "time_entries", "current"}, multipart: false, skipAuth: false, hasBody: false, hasResp: true, status: 200},
	{method: "POST", pattern: "/api/v2/team/{team_id}/time_entries/stop", segments: []string{"api", "v2", "team", "{team_id}", "time_entries", "stop"}, multipart: false, skipAuth: false, hasBody: false, hasResp: true, status: 200},
	{method: "DELETE", pattern: "/api/v2/team/{team_id}/time_entries/tags", segments: []string{"api", "v2", "team", "{team_id}", "time_entries", "tags"}, multipart: false, skipAuth: false, hasBody: true, hasResp: false, status: 200},
	{method: "GET", pattern: "/api/v2/team/{team_id}/time_entries/tags", segments: []string{"api", "v2", "team", "{team_id}", "time_entries", "tags"}, multipart: false, skipAuth: false, hasBody: false, hasResp: true, status: 200},
	{method: "POST", pattern: "/api/v2/team/{team_id}/time_entries/tags", segments: []string{"api", "v2", "team", "{team_id}", "time_entries", "tags"}, multipart: false, skipAuth: false, hasBody: true, hasResp: false, status: 200},
	{method: "PUT", pattern: "/api/v2/team/{team_id}/time_entries/tags", segments: []string{"api", "v2", "team", "{team_id}", "time_entries", "tags"}, multipart: false, skipAuth: false, hasBody: true, hasResp: false, status: 200},
	{method: "GET", pattern: "/api/v3/workspaces/{workspace_id}/ai/skills", segments: []string{"api", "v3", "workspaces", "{workspace_id}", "ai", "skills"}, multipart: false, skipAuth: false, hasBody: false, hasResp: true, status: 200},
	{method: "POST", pattern: "/api/v3/workspaces/{workspace_id}/ai/skills", segments: []string{"api", "v3", "workspaces", "{workspace_id}", "ai", "skills"}, multipart: false, skipAuth: false, hasBody: true, hasResp: true, status: 201},
	{method: "GET", pattern: "/api/v3/workspaces/{workspace_id}/ai_credit_usage/rows", segments: []string{"api", "v3", "workspaces", "{workspace_id}", "ai_credit_usage", "rows"}, multipart: false, skipAuth: false, hasBody: false, hasResp: true, status: 200},
	{method: "GET", pattern: "/api/v3/workspaces/{workspace_id}/chat/channels", segments: []string{"api", "v3", "workspaces", "{workspace_id}", "chat", "channels"}, multipart: false, skipAuth: false, hasBody: false, hasResp: true, status: 200},
	{method: "POST", pattern: "/api/v3/workspaces/{workspace_id}/chat/channels", segments: []string{"api", "v3", "workspaces", "{workspace_id}", "chat", "channels"}, multipart: false, skipAuth: false, hasBody: true, hasResp: true, status: 201},
	{method: "GET", pattern: "/api/v3/workspaces/{workspace_id}/chat/scheduled_messages", segments: []string{"api", "v3", "workspaces", "{workspace_id}", "chat", "scheduled_messages"}, multipart: false, skipAuth: false, hasBody: false, hasResp: true, status: 200},
	{method: "DELETE", pattern: "/api/v2/checklist/{checklist_id}/checklist_item/{checklist_item_id}", segments: []string{"api", "v2", "checklist", "{checklist_id}", "checklist_item", "{checklist_item_id}"}, multipart: false, skipAuth: false, hasBody: false, hasResp: false, status: 200},
	{method: "PUT", pattern: "/api/v2/checklist/{checklist_id}/checklist_item/{checklist_item_id}", segments: []string{"api", "v2", "checklist", "{checklist_id}", "checklist_item", "{checklist_item_id}"}, multipart: false, skipAuth: false, hasBody: true, hasResp: true, status: 200},
	{method: "DELETE", pattern: "/api/v2/folder/{folder_id}/guest/{guest_id}", segments: []string{"api", "v2", "folder", "{folder_id}", "guest", "{guest_id}"}, multipart: false, skipAuth: false, hasBody: false, hasResp: true, status: 200},
	{method: "POST", pattern: "/api/v2/folder/{folder_id}/guest/{guest_id}", segments: []string{"api", "v2", "folder", "{folder_id}", "guest", "{guest_id}"}, multipart: false, skipAuth: false, hasBody: true, hasResp: true, status: 200},
	{method: "POST", pattern: "/api/v2/folder/{folder_id}/list_template/{template_id}", segments: []string{"api", "v2", "folder", "{folder_id}", "list_template", "{template_id}"}, multipart: false, skipAuth: false, hasBody: true, hasResp: true, status: 200},
	{method: "DELETE", pattern: "/api/v2/list/{list_id}/guest/{guest_id}", segments: []string{"api", "v2", "list", "{list_id}", "guest", "{guest_id}"}, multipart: false, skipAuth: false, hasBody: false, hasResp: true, status: 200},
	{method: "POST", pattern: "/api/v2/list/{list_id}/guest/{guest_id}", segments: []string{"api", "v2", "list", "{list_id}", "guest", "{guest_id}"}, multipart: false, skipAuth: false, hasBody: true, hasResp: true, status: 200},
	{method: "DELETE", pattern: "/api/v2/list/{list_id}/task/{task_id}", segments: []string{"api", "v2", "list", "{list_id}", "task", "{task_id}"}, multipart: false, skipAuth: false, hasBody: false, hasResp: false, status: 200},
	{method: "POST", pattern: "/api/v2/list/{list_id}/task/{task_id}", segments: []string{"api", "v2", "list", "{list_id}", "task", "{task_id}"}, multipart: false, skipAuth: false, hasBody: false, hasResp: false, status: 200},
	{method: "POST", pattern: "/api/v2/list/{list_id}/taskTemplate/{template_id}", segments: []string{"api", "v2", "list", "{list_id}", "taskTemplate", "{template_id}"}, multipart: false, skipAuth: false, hasBody: true, hasResp: true, status: 200},
	{method: "POST", pattern: "/api/v2/space/{space_id}/folder_template/{template_id}", segments: []string{"api", "v2", "space", "{space_id}", "folder_template", "{template_id}"}, multipart: false, skipAuth: false, hasBody: true, hasResp: true, status: 200},
	{method: "POST", pattern: "/api/v2/space/{space_id}/list_template/{template_id}", segments: []string{"api", "v2", "space", "{space_id}", "list_template", "{template_id}"}, multipart: false, skipAuth: false, hasBody: true, hasResp: true, status: 200},
	{method: "DELETE", pattern: "/api/v2/space/{space_id}/tag/{tag_name}", segments: []string{"api", "v2", "space", "{space_id}", "tag", "{tag_name}"}, multipart: false, skipAuth: false, hasBody: true, hasResp: false, status: 200},
	{method: "PUT", pattern: "/api/v2/space/{space_id}/tag/{tag_name}", segments: []string{"api", "v2", "space", "{space_id}", "tag", "{tag_name}"}, multipart: false, skipAuth: false, hasBody: true, hasResp: true, status: 200},
	{method: "DELETE", pattern: "/api/v2/task/{task_id}/field/{field_id}", segments: []string{"api", "v2", "task", "{task_id}", "field", "{field_id}"}, multipart: false, skipAuth: false, hasBody: false, hasResp: false, status: 200},
	{method: "POST", pattern: "/api/v2/task/{task_id}/field/{field_id}", segments: []string{"api", "v2", "task", "{task_id}", "field", "{field_id}"}, multipart: false, skipAuth: false, hasBody: true, hasResp: false, status: 200},
	{method: "DELETE", pattern: "/api/v2/task/{task_id}/guest/{guest_id}", segments: []string{"api", "v2", "task", "{task_id}", "guest", "{guest_id}"}, multipart: false, skipAuth: false, hasBody: false, hasResp: true, status: 200},
	{method: "POST", pattern: "/api/v2/task/{task_id}/guest/{guest_id}", segments: []string{"api", "v2", "task", "{task_id}", "guest", "{guest_id}"}, multipart: false, skipAuth: false, hasBody: true, hasResp: true, status: 200},
	{method: "DELETE", pattern: "/api/v2/task/{task_id}/link/{links_to}", segments: []string{"api", "v2", "task", "{task_id}", "link", "{links_to}"}, multipart: false, skipAuth: false, hasBody: false, hasResp: true, status: 200},
	{method: "POST", pattern: "/api/v2/task/{task_id}/link/{links_to}", segments: []string{"api", "v2", "task", "{task_id}", "link", "{links_to}"}, multipart: false, skipAuth: false, hasBody: false, hasResp: true, status: 200},
	{method: "DELETE", pattern: "/api/v2/task/{task_id}/tag/{tag_name}", segments: []string{"api", "v2", "task", "{task_id}", "tag", "{tag_name}"}, multipart: false, skipAuth: false, hasBody: false, hasResp: false, status: 200},
	{method: "POST", pattern: "/api/v2/task/{task_id}/tag/{tag_name}", segments: []string{"api", "v2", "task", "{task_id}", "tag", "{tag_name}"}, multipart: false, skipAuth: false, hasBody: false, hasResp: false, status: 200},
	{method: "DELETE", pattern: "/api/v2/task/{task_id}/time/{interval_id}", segments: []string{"api", "v2", "task", "{task_id}", "time", "{interval_id}"}, multipart: false, skipAuth: false, hasBody: false, hasResp: false, status: 200},
	{method: "PUT", pattern: "/api/v2/task/{task_id}/time/{interval_id}", segments: []string{"api", "v2", "task", "{task_id}", "time", "{interval_id}"}, multipart: false, skipAuth: false, hasBody: true, hasResp: false, status: 200},
	{method: "DELETE", pattern: "/api/v2/team/{team_id}/guest/{guest_id}", segments: []string{"api", "v2", "team", "{team_id}", "guest", "{guest_id}"}, multipart: false, skipAuth: false, hasBody: false, hasResp: true, status: 200},
	{method: "GET", pattern: "/api/v2/team/{team_id}/guest/{guest_id}", segments: []string{"api", "v2", "team", "{team_id}", "guest", "{guest_id}"}, multipart: false, skipAuth: false, hasBody: false, hasResp: true, status: 200},
	{method: "PUT", pattern: "/api/v2/team/{team_id}/guest/{guest_id}", segments: []string{"api", "v2", "team", "{team_id}", "guest", "{guest_id}"}, multipart: false, skipAuth: false, hasBody: true, hasResp: true, status: 200},
	{method: "DELETE", pattern: "/api/v2/team/{team_id}/time_entries/{timer_id}", segments: []string{"api", "v2", "team", "{team_id}", "time_entries", "{timer_id}"}, multipart: false, skipAuth: false, hasBody: false, hasResp: true, status: 200},
	{method: "GET", pattern: "/api/v2/team/{team_id}/time_entries/{timer_id}", segments: []string{"api", "v2", "team", "{team_id}", "time_entries", "{timer_id}"}, multipart: false, skipAuth: false, hasBody: false, hasResp: true, status: 200},
	{method: "PUT", pattern: "/api/v2/team/{team_id}/time_entries/{timer_id}", segments: []string{"api", "v2", "team", "{team_id}", "time_entries", "{timer_id}"}, multipart: false, skipAuth: false, hasBody: true, hasResp: true, status: 200},
	{method: "DELETE", pattern: "/api/v2/team/{team_id}/user/{user_id}", segments: []string{"api", "v2", "team", "{team_id}", "user", "{user_id}"}, multipart: false, skipAuth: false, hasBody: false, hasResp: true, status: 200},
	{method: "GET", pattern: "/api/v2/team/{team_id}/user/{user_id}", segments: []string{"api", "v2", "team", "{team_id}", "user", "{user_id}"}, multipart: false, skipAuth: false, hasBody: false, hasResp: true, status: 200},
	{method: "PUT", pattern: "/api/v2/team/{team_id}/user/{user_id}", segments: []string{"api", "v2", "team", "{team_id}", "user", "{user_id}"}, multipart: false, skipAuth: false, hasBody: true, hasResp: true, status: 200},
	{method: "DELETE", pattern: "/api/v3/workspaces/{workspace_id}/attachments/{attachment_id}", segments: []string{"api", "v3", "workspaces", "{workspace_id}", "attachments", "{attachment_id}"}, multipart: false, skipAuth: false, hasBody: false, hasResp: false, status: 204},
	{method: "GET", pattern: "/api/v3/workspaces/{workspace_id}/docs/{doc_id}", segments: []string{"api", "v3", "workspaces", "{workspace_id}", "docs", "{doc_id}"}, multipart: false, skipAuth: false, hasBody: false, hasResp: true, status: 200},
	{method: "POST", pattern: "/api/v3/workspaces/{workspace_id}/chat/channels/direct_message", segments: []string{"api", "v3", "workspaces", "{workspace_id}", "chat", "channels", "direct_message"}, multipart: false, skipAuth: false, hasBody: true, hasResp: true, status: 200},
	{method: "POST", pattern: "/api/v3/workspaces/{workspace_id}/chat/channels/location", segments: []string{"api", "v3", "workspaces", "{workspace_id}", "chat", "channels", "location"}, multipart: false, skipAuth: false, hasBody: true, hasResp: true, status: 200},
	{method: "POST", pattern: "/api/v3/workspaces/{workspace_id}/users/people_field_values/search", segments: []string{"api", "v3", "workspaces", "{workspace_id}", "users", "people_field_values", "search"}, multipart: false, skipAuth: false, hasBody: true, hasResp: true, status: 200},
	{method: "GET", pattern: "/api/v2/team/{team_id}/time_entries/{timer_id}/history", segments: []string{"api", "v2", "team", "{team_id}", "time_entries", "{timer_id}", "history"}, multipart: false, skipAuth: false, hasBody: false, hasResp: true, status: 200},
	{method: "DELETE", pattern: "/api/v3/workspaces/{workspace_id}/ai/skills/{skill_id}", segments: []string{"api", "v3", "workspaces", "{workspace_id}", "ai", "skills", "{skill_id}"}, multipart: false, skipAuth: false, hasBody: false, hasResp: false, status: 204},
	{method: "GET", pattern: "/api/v3/workspaces/{workspace_id}/ai/skills/{skill_id}", segments: []string{"api", "v3", "workspaces", "{workspace_id}", "ai", "skills", "{skill_id}"}, multipart: false, skipAuth: false, hasBody: false, hasResp: true, status: 200},
	{method: "PATCH", pattern: "/api/v3/workspaces/{workspace_id}/ai/skills/{skill_id}", segments: []string{"api", "v3", "workspaces", "{workspace_id}", "ai", "skills", "{skill_id}"}, multipart: false, skipAuth: false, hasBody: true, hasResp: true, status: 200},
	{method: "DELETE", pattern: "/api/v3/workspaces/{workspace_id}/chat/channels/{channel_id}", segments: []string{"api", "v3", "workspaces", "{workspace_id}", "chat", "channels", "{channel_id}"}, multipart: false, skipAuth: false, hasBody: false, hasResp: false, status: 204},
	{method: "GET", pattern: "/api/v3/workspaces/{workspace_id}/chat/channels/{channel_id}", segments: []string{"api", "v3", "workspaces", "{workspace_id}", "chat", "channels", "{channel_id}"}, multipart: false, skipAuth: false, hasBody: false, hasResp: true, status: 200},
	{method: "PATCH", pattern: "/api/v3/workspaces/{workspace_id}/chat/channels/{channel_id}", segments: []string{"api", "v3", "workspaces", "{workspace_id}", "chat", "channels", "{channel_id}"}, multipart: false, skipAuth: false, hasBody: true, hasResp: true, status: 200},
	{method: "DELETE", pattern: "/api/v3/workspaces/{workspace_id}/chat/messages/{message_id}", segments: []string{"api", "v3", "workspaces", "{workspace_id}", "chat", "messages", "{message_id}"}, multipart: false, skipAuth: false, hasBody: false, hasResp: false, status: 204},
	{method: "GET", pattern: "/api/v3/workspaces/{workspace_id}/chat/messages/{message_id}", segments: []string{"api", "v3", "workspaces", "{workspace_id}", "chat", "messages", "{message_id}"}, multipart: false, skipAuth: false, hasBody: false, hasResp: true, status: 200},
	{method: "PATCH", pattern: "/api/v3/workspaces/{workspace_id}/chat/messages/{message_id}", segments: []string{"api", "v3", "workspaces", "{workspace_id}", "chat", "messages", "{message_id}"}, multipart: false, skipAuth: false, hasBody: true, hasResp: true, status: 200},
	{method: "DELETE", pattern: "/api/v3/workspaces/{workspace_id}/chat/scheduled_messages/{scheduled_message_id}", segments: []string{"api", "v3", "workspaces", "{workspace_id}", "chat", "scheduled_messages", "{scheduled_message_id}"}, multipart: false, skipAuth: false, hasBody: false, hasResp: false, status: 204},
	{method: "GET", pattern: "/api/v3/workspaces/{workspace_id}/chat/scheduled_messages/{scheduled_message_id}", segments: []string{"api", "v3", "workspaces", "{workspace_id}", "chat", "scheduled_messages", "{scheduled_message_id}"}, multipart: false, skipAuth: false, hasBody: false, hasResp: true, status: 200},
	{method: "PATCH", pattern: "/api/v3/workspaces/{workspace_id}/chat/scheduled_messages/{scheduled_message_id}", segments: []string{"api", "v3", "workspaces", "{workspace_id}", "chat", "scheduled_messages", "{scheduled_message_id}"}, multipart: false, skipAuth: false, hasBody: true, hasResp: true, status: 200},
	{method: "GET", pattern: "/api/v3/workspaces/{workspace_id}/docs/{doc_id}/page_listing", segments: []string{"api", "v3", "workspaces", "{workspace_id}", "docs", "{doc_id}", "page_listing"}, multipart: false, skipAuth: false, hasBody: false, hasResp: true, status: 200},
	{method: "GET", pattern: "/api/v3/workspaces/{workspace_id}/docs/{doc_id}/pages", segments: []string{"api", "v3", "workspaces", "{workspace_id}", "docs", "{doc_id}", "pages"}, multipart: false, skipAuth: false, hasBody: false, hasResp: true, status: 200},
	{method: "POST", pattern: "/api/v3/workspaces/{workspace_id}/docs/{doc_id}/pages", segments: []string{"api", "v3", "workspaces", "{workspace_id}", "docs", "{doc_id}", "pages"}, multipart: false, skipAuth: false, hasBody: true, hasResp: true, status: 201},
	{method: "GET", pattern: "/api/v3/workspaces/{workspace_id}/tasks/{task_id}/group_watchers", segments: []string{"api", "v3", "workspaces", "{workspace_id}", "tasks", "{task_id}", "group_watchers"}, multipart: false, skipAuth: false, hasBody: false, hasResp: true, status: 200},
	{method: "GET", pattern: "/api/v3/workspaces/{workspace_id}/tasks/{task_id}/lists", segments: []string{"api", "v3", "workspaces", "{workspace_id}", "tasks", "{task_id}", "lists"}, multipart: false, skipAuth: false, hasBody: false, hasResp: true, status: 200},
	{method: "GET", pattern: "/api/v3/workspaces/{workspace_id}/tasks/{task_id}/point_estimates", segments: []string{"api", "v3", "workspaces", "{workspace_id}", "tasks", "{task_id}", "point_estimates"}, multipart: false, skipAuth: false, hasBody: false, hasResp: true, status: 200},
	{method: "GET", pattern: "/api/v3/workspaces/{workspace_id}/tasks/{task_id}/tags", segments: []string{"api", "v3", "workspaces", "{workspace_id}", "tasks", "{task_id}", "tags"}, multipart: false, skipAuth: false, hasBody: false, hasResp: true, status: 200},
	{method: "GET", pattern: "/api/v3/workspaces/{workspace_id}/tasks/{task_id}/time_estimates_by_user", segments: []string{"api", "v3", "workspaces", "{workspace_id}", "tasks", "{task_id}", "time_estimates_by_user"}, multipart: false, skipAuth: false, hasBody: false, hasResp: true, status: 200},
	{method: "PATCH", pattern: "/api/v3/workspaces/{workspace_id}/tasks/{task_id}/time_estimates_by_user", segments: []string{"api", "v3", "workspaces", "{workspace_id}", "tasks", "{task_id}", "time_estimates_by_user"}, multipart: false, skipAuth: false, hasBody: true, hasResp: true, status: 200},
	{method: "PUT", pattern: "/api/v3/workspaces/{workspace_id}/tasks/{task_id}/time_estimates_by_user", segments: []string{"api", "v3", "workspaces", "{workspace_id}", "tasks", "{task_id}", "time_estimates_by_user"}, multipart: false, skipAuth: false, hasBody: true, hasResp: true, status: 200},
	{method: "GET", pattern: "/api/v3/workspaces/{workspace_id}/users/{user_id}/people_field_values", segments: []string{"api", "v3", "workspaces", "{workspace_id}", "users", "{user_id}", "people_field_values"}, multipart: false, skipAuth: false, hasBody: false, hasResp: true, status: 200},
	{method: "PATCH", pattern: "/api/v3/workspaces/{workspace_id}/users/{user_id}/people_field_values", segments: []string{"api", "v3", "workspaces", "{workspace_id}", "users", "{user_id}", "people_field_values"}, multipart: false, skipAuth: false, hasBody: true, hasResp: true, status: 200},
	{method: "GET", pattern: "/api/v3/workspaces/{workspace_id}/users/{user_id}/personal_priorities", segments: []string{"api", "v3", "workspaces", "{workspace_id}", "users", "{user_id}", "personal_priorities"}, multipart: false, skipAuth: false, hasBody: false, hasResp: true, status: 200},
	{method: "GET", pattern: "/api/v3/workspaces/{workspace_id}/{entity_type}/{entity_id}/acls", segments: []string{"api", "v3", "workspaces", "{workspace_id}", "{entity_type}", "{entity_id}", "acls"}, multipart: false, skipAuth: false, hasBody: false, hasResp: true, status: 200},
	{method: "PATCH", pattern: "/api/v3/workspaces/{workspace_id}/{entity_type}/{entity_id}/acls", segments: []string{"api", "v3", "workspaces", "{workspace_id}", "{entity_type}", "{entity_id}", "acls"}, multipart: false, skipAuth: false, hasBody: true, hasResp: false, status: 200},
	{method: "GET", pattern: "/api/v3/workspaces/{workspace_id}/{entity_type}/{entity_id}/attachments", segments: []string{"api", "v3", "workspaces", "{workspace_id}", "{entity_type}", "{entity_id}", "attachments"}, multipart: false, skipAuth: false, hasBody: false, hasResp: true, status: 200},
	{method: "POST", pattern: "/api/v3/workspaces/{workspace_id}/{entity_type}/{entity_id}/attachments", segments: []string{"api", "v3", "workspaces", "{workspace_id}", "{entity_type}", "{entity_id}", "attachments"}, multipart: true, skipAuth: false, hasBody: false, hasResp: true, status: 200},
	{method: "GET", pattern: "/api/v3/workspaces/{workspace_id}/chat/channels/{channel_id}/followers", segments: []string{"api", "v3", "workspaces", "{workspace_id}", "chat", "channels", "{channel_id}", "followers"}, multipart: false, skipAuth: false, hasBody: false, hasResp: true, status: 200},
	{method: "GET", pattern: "/api/v3/workspaces/{workspace_id}/chat/channels/{channel_id}/members", segments: []string{"api", "v3", "workspaces", "{workspace_id}", "chat", "channels", "{channel_id}", "members"}, multipart: false, skipAuth: false, hasBody: false, hasResp: true, status: 200},
	{method: "GET", pattern: "/api/v3/workspaces/{workspace_id}/chat/channels/{channel_id}/messages", segments: []string{"api", "v3", "workspaces", "{workspace_id}", "chat", "channels", "{channel_id}", "messages"}, multipart: false, skipAuth: false, hasBody: false, hasResp: true, status: 200},
	{method: "POST", pattern: "/api/v3/workspaces/{workspace_id}/chat/channels/{channel_id}/messages", segments: []string{"api", "v3", "workspaces", "{workspace_id}", "chat", "channels", "{channel_id}", "messages"}, multipart: false, skipAuth: false, hasBody: true, hasResp: true, status: 201},
	{method: "GET", pattern: "/api/v3/workspaces/{workspace_id}/chat/channels/{channel_id}/scheduled_messages", segments: []string{"api", "v3", "workspaces", "{workspace_id}", "chat", "channels", "{channel_id}", "scheduled_messages"}, multipart: false, skipAuth: false, hasBody: false, hasResp: true, status: 200},
	{method: "POST", pattern: "/api/v3/workspaces/{workspace_id}/chat/channels/{channel_id}/scheduled_messages", segments: []string{"api", "v3", "workspaces", "{workspace_id}", "chat", "channels", "{channel_id}", "scheduled_messages"}, multipart: false, skipAuth: false, hasBody: true, hasResp: true, status: 201},
	{method: "GET", pattern: "/api/v3/workspaces/{workspace_id}/chat/messages/{message_id}/reactions", segments: []string{"api", "v3", "workspaces", "{workspace_id}", "chat", "messages", "{message_id}", "reactions"}, multipart: false, skipAuth: false, hasBody: false, hasResp: true, status: 200},
	{method: "POST", pattern: "/api/v3/workspaces/{workspace_id}/chat/messages/{message_id}/reactions", segments: []string{"api", "v3", "workspaces", "{workspace_id}", "chat", "messages", "{message_id}", "reactions"}, multipart: false, skipAuth: false, hasBody: true, hasResp: true, status: 201},
	{method: "GET", pattern: "/api/v3/workspaces/{workspace_id}/chat/messages/{message_id}/replies", segments: []string{"api", "v3", "workspaces", "{workspace_id}", "chat", "messages", "{message_id}", "replies"}, multipart: false, skipAuth: false, hasBody: false, hasResp: true, status: 200},
	{method: "POST", pattern: "/api/v3/workspaces/{workspace_id}/chat/messages/{message_id}/replies", segments: []string{"api", "v3", "workspaces", "{workspace_id}", "chat", "messages", "{message_id}", "replies"}, multipart: false, skipAuth: false, hasBody: true, hasResp: true, status: 201},
	{method: "GET", pattern: "/api/v3/workspaces/{workspace_id}/chat/messages/{message_id}/tagged_users", segments: []string{"api", "v3", "workspaces", "{workspace_id}", "chat", "messages", "{message_id}", "tagged_users"}, multipart: false, skipAuth: false, hasBody: false, hasResp: true, status: 200},
	{method: "GET", pattern: "/api/v3/workspaces/{workspace_id}/comments/types/{comment_type}/subtypes", segments: []string{"api", "v3", "workspaces", "{workspace_id}", "comments", "types", "{comment_type}", "subtypes"}, multipart: false, skipAuth: false, hasBody: false, hasResp: true, status: 200},
	{method: "DELETE", pattern: "/api/v3/workspaces/{workspace_id}/docs/{doc_id}/pages/{page_id}", segments: []string{"api", "v3", "workspaces", "{workspace_id}", "docs", "{doc_id}", "pages", "{page_id}"}, multipart: false, skipAuth: false, hasBody: false, hasResp: false, status: 204},
	{method: "GET", pattern: "/api/v3/workspaces/{workspace_id}/docs/{doc_id}/pages/{page_id}", segments: []string{"api", "v3", "workspaces", "{workspace_id}", "docs", "{doc_id}", "pages", "{page_id}"}, multipart: false, skipAuth: false, hasBody: false, hasResp: true, status: 200},
	{method: "PUT", pattern: "/api/v3/workspaces/{workspace_id}/docs/{doc_id}/pages/{page_id}", segments: []string{"api", "v3", "workspaces", "{workspace_id}", "docs", "{doc_id}", "pages", "{page_id}"}, multipart: false, skipAuth: false, hasBody: true, hasResp: false, status: 200},
	{method: "PUT", pattern: "/api/v3/workspaces/{workspace_id}/tasks/{task_id}/home_list/{list_id}", segments: []string{"api", "v3", "workspaces", "{workspace_id}", "tasks", "{task_id}", "home_list", "{list_id}"}, multipart: false, skipAuth: false, hasBody: true, hasResp: true, status: 200},
	{method: "DELETE", pattern: "/api/v3/workspaces/{workspace_id}/users/{user_id}/personal_priorities/{task_id}", segments: []string{"api", "v3", "workspaces", "{workspace_id}", "users", "{user_id}", "personal_priorities", "{task_id}"}, multipart: false, skipAuth: false, hasBody: false, hasResp: false, status: 204},
	{method: "PATCH", pattern: "/api/v3/workspaces/{workspace_id}/users/{user_id}/personal_priorities/{task_id}", segments: []string{"api", "v3", "workspaces", "{workspace_id}", "users", "{user_id}", "personal_priorities", "{task_id}"}, multipart: false, skipAuth: false, hasBody: true, hasResp: false, status: 204},
	{method: "PUT", pattern: "/api/v3/workspaces/{workspace_id}/users/{user_id}/personal_priorities/{task_id}", segments: []string{"api", "v3", "workspaces", "{workspace_id}", "users", "{user_id}", "personal_priorities", "{task_id}"}, multipart: false, skipAuth: false, hasBody: true, hasResp: false, status: 204},
	{method: "GET", pattern: "/api/v3/workspaces/{workspace_id}/{entity_type}/{entity_id}/acls/effective", segments: []string{"api", "v3", "workspaces", "{workspace_id}", "{entity_type}", "{entity_id}", "acls", "effective"}, multipart: false, skipAuth: false, hasBody: false, hasResp: true, status: 200},
	{method: "GET", pattern: "/api/v3/workspaces/{workspace_id}/{entity_type}/{entity_id}/acls/entries", segments: []string{"api", "v3", "workspaces", "{workspace_id}", "{entity_type}", "{entity_id}", "acls", "entries"}, multipart: false, skipAuth: false, hasBody: false, hasResp: true, status: 200},
	{method: "DELETE", pattern: "/api/v3/workspaces/{workspace_id}/chat/channels/{channel_id}/followers/{user_id}", segments: []string{"api", "v3", "workspaces", "{workspace_id}", "chat", "channels", "{channel_id}", "followers", "{user_id}"}, multipart: false, skipAuth: false, hasBody: false, hasResp: false, status: 204},
	{method: "POST", pattern: "/api/v3/workspaces/{workspace_id}/chat/channels/{channel_id}/followers/{user_id}", segments: []string{"api", "v3", "workspaces", "{workspace_id}", "chat", "channels", "{channel_id}", "followers", "{user_id}"}, multipart: false, skipAuth: false, hasBody: false, hasResp: false, status: 204},
	{method: "DELETE", pattern: "/api/v3/workspaces/{workspace_id}/chat/messages/{message_id}/reactions/{reaction}", segments: []string{"api", "v3", "workspaces", "{workspace_id}", "chat", "messages", "{message_id}", "reactions", "{reaction}"}, multipart: false, skipAuth: false, hasBody: false, hasResp: false, status: 204},
	{method: "GET", pattern: "/api/v3/workspaces/{workspace_id}/{entity_type}/{entity_id}/acls/effective/entries", segments: []string{"api", "v3", "workspaces", "{workspace_id}", "{entity_type}", "{entity_id}", "acls", "effective", "entries"}, multipart: false, skipAuth: false, hasBody: false, hasResp: true, status: 200},
}
