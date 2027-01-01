package mautictest

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"sync"

	"github.com/promovaweb/go-sdk/connectors/mautic"
)

// entitySpec describes a standard Mautic REST API v1 entity served by [Server].
type entitySpec struct {
	// singular is the JSON envelope key for single-entity responses.
	singular string
	// plural is the JSON envelope key for list and batch responses.
	plural string
}

// standardEntities maps REST v1 base path prefixes to their envelope keys.
var standardEntities = map[string]entitySpec{
	"/api/contacts":         {singular: "contact", plural: "contacts"},
	"/api/segments":         {singular: "list", plural: "lists"},
	"/api/campaigns":        {singular: "campaign", plural: "campaigns"},
	"/api/campaigns/events": {singular: "event", plural: "events"},
	"/api/emails":           {singular: "email", plural: "emails"},
	"/api/forms":            {singular: "form", plural: "forms"},
	"/api/companies":        {singular: "company", plural: "companies"},
	"/api/points":           {singular: "point", plural: "points"},
	"/api/points/triggers":  {singular: "trigger", plural: "triggers"},
	"/api/points/groups":    {singular: "pointGroup", plural: "pointGroups"},
	"/api/points/insights":  {singular: "pointInsight", plural: "pointInsights"},
	"/api/tags":             {singular: "tag", plural: "tags"},
	"/api/hooks":            {singular: "hook", plural: "hooks"},
	"/api/fields/contact":   {singular: "field", plural: "fields"},
	"/api/fields/company":   {singular: "field", plural: "fields"},
	"/api/notes":            {singular: "note", plural: "notes"},
	"/api/stages":           {singular: "stage", plural: "stages"},
	"/api/categories":       {singular: "category", plural: "categories"},
	"/api/devices":          {singular: "device", plural: "devices"},
	"/api/projects":         {singular: "project", plural: "projects"},
	"/api/assets":           {singular: "asset", plural: "assets"},
	"/api/pages":            {singular: "page", plural: "pages"},
	"/api/dynamiccontents":  {singular: "dynamicContent", plural: "dynamicContents"},
	"/api/smses":            {singular: "sms", plural: "smses"},
	"/api/reports":          {singular: "report", plural: "reports"},
	"/api/users":            {singular: "user", plural: "users"},
	"/api/roles":            {singular: "role", plural: "roles"},
	"/api/messages":         {singular: "message", plural: "messages"},
	"/api/notifications":    {singular: "notification", plural: "notifications"},
	"/api/focus":            {singular: "focus", plural: "focus"},
	"/api/tweets":           {singular: "tweet", plural: "tweets"},
}

// Server is a strict in-memory fake Mautic REST API v1 server for unit tests.
// It validates authentication, rejects credentials in query parameters, rejects
// unknown paths and disallowed HTTP methods, and serves all 363 REST v1 routes.
type Server struct {
	// httpServer is the backing httptest.Server.
	httpServer *httptest.Server
	// mu guards mutable server configuration and request records.
	mu sync.Mutex
	// username is the expected Basic Auth username (default "mautic-user").
	username string
	// password is the expected Basic Auth password (default "mautic-pass").
	password string
	// bearerToken is the accepted Bearer token (default "test-access-token").
	bearerToken string
	// mauticVersion is emitted in the Mautic-Version response header.
	mauticVersion string
	// requests records every HTTP "METHOD /path" handled by the server.
	requests []string
	// failNext holds a one-shot status code to inject on the next API request.
	failNext int
}

// NewServer starts a new strict in-memory fake Mautic server. Callers must
// call [Server.Close] when finished.
func NewServer() *Server {
	s := &Server{
		username:      "mautic-user",
		password:      "mautic-pass",
		bearerToken:   "test-access-token",
		mauticVersion: "7.3.0",
	}
	s.httpServer = httptest.NewServer(http.HandlerFunc(s.handle))
	return s
}

// URL returns the base URL of the fake Mautic server.
func (s *Server) URL() string {
	return s.httpServer.URL
}

// Close shuts down the fake Mautic server.
func (s *Server) Close() {
	s.httpServer.Close()
}

// Client constructs a [*mautic.Client] preconfigured to talk to s with valid
// Basic Auth credentials and any additional opts.
func (s *Server) Client(opts ...mautic.Option) (*mautic.Client, error) {
	base := []mautic.Option{
		mautic.WithBaseURL(s.httpServer.URL),
		mautic.WithAuth(mautic.BasicAuth(s.username, mautic.NewSecret(s.password))),
		mautic.WithHTTPClient(s.httpServer.Client()),
	}
	base = append(base, opts...)
	return mautic.NewClient(base...)
}

// Requests returns a copy of the recorded "METHOD /path" entries received by s.
func (s *Server) Requests() []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make([]string, len(s.requests))
	copy(out, s.requests)
	return out
}

// FailNext causes the next API request to return statusCode as a Mautic v1
// error payload.
func (s *Server) FailNext(statusCode int) {
	s.mu.Lock()
	s.failNext = statusCode
	s.mu.Unlock()
}

// handle routes incoming requests with strict auth, query, and method checks.
func (s *Server) handle(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Mautic-Version", s.mauticVersion)
	w.Header().Set("X-Request-Id", "req-mautictest-1")

	s.mu.Lock()
	s.requests = append(s.requests, r.Method+" "+r.URL.Path)
	injected := s.failNext
	if injected != 0 {
		s.failNext = 0
	}
	s.mu.Unlock()

	// Reject credentials passed in query string.
	if r.URL.Query().Get("access_token") != "" {
		writeMauticError(w, http.StatusBadRequest, "credentials must not be passed in query string", "invalid_request")
		return
	}

	if r.URL.Path == "/oauth/v2/token" {
		s.handleOAuthToken(w, r)
		return
	}

	if s.handleTrackingRoute(w, r) {
		return
	}

	if !s.checkAuth(r) {
		writeMauticError(w, http.StatusUnauthorized, "unauthorized", "access_denied")
		return
	}

	if injected != 0 {
		writeMauticError(w, injected, "injected failure", "injected_error")
		return
	}

	if s.handleCustomRoute(w, r) {
		return
	}
	if s.handleStandardEntity(w, r) {
		return
	}
	writeMauticError(w, http.StatusNotFound, "route not found: "+r.Method+" "+r.URL.Path, "not_found")
}

// checkAuth validates HTTP Basic or Bearer authentication headers.
func (s *Server) checkAuth(r *http.Request) bool {
	auth := r.Header.Get("Authorization")
	if strings.HasPrefix(auth, "Bearer ") {
		return strings.TrimPrefix(auth, "Bearer ") == s.bearerToken
	}
	if strings.HasPrefix(auth, "Basic ") {
		decoded, err := base64.StdEncoding.DecodeString(strings.TrimPrefix(auth, "Basic "))
		if err != nil {
			return false
		}
		return string(decoded) == s.username+":"+s.password
	}
	return false
}

// handleOAuthToken handles POST /oauth/v2/token for client_credentials,
// authorization_code, and refresh_token grants.
func (s *Server) handleOAuthToken(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeMauticError(w, http.StatusMethodNotAllowed, "method not allowed", "method_not_allowed")
		return
	}
	if err := r.ParseForm(); err != nil {
		writeOAuthError(w, http.StatusBadRequest, "invalid_request", "malformed form body")
		return
	}
	grant := r.FormValue("grant_type")
	switch grant {
	case "client_credentials":
		writeJSON(w, http.StatusOK, map[string]any{
			"access_token": s.bearerToken,
			"expires_in":   3600,
			"token_type":   "bearer",
			"scope":        "",
		})
	case "authorization_code", "refresh_token":
		writeJSON(w, http.StatusOK, map[string]any{
			"access_token":  s.bearerToken,
			"refresh_token": "rotated-refresh-token",
			"expires_in":    3600,
			"token_type":    "bearer",
			"scope":         "",
		})
	default:
		writeOAuthError(w, http.StatusBadRequest, "unsupported_grant_type", "unsupported grant type")
	}
}

// handleStandardEntity serves the 10 standard routes for any registered entity.
func (s *Server) handleStandardEntity(w http.ResponseWriter, r *http.Request) bool {
	// Match longest prefix first (e.g. /api/campaigns/events before /api/campaigns).
	var matchedPrefix string
	var spec entitySpec
	for prefix, sp := range standardEntities {
		if r.URL.Path == prefix || strings.HasPrefix(r.URL.Path, prefix+"/") {
			if len(prefix) > len(matchedPrefix) {
				matchedPrefix = prefix
				spec = sp
			}
		}
	}
	if matchedPrefix == "" {
		return false
	}

	rest := strings.TrimPrefix(r.URL.Path, matchedPrefix)
	switch {
	case rest == "" && r.Method == http.MethodGet:
		item := sampleEntity(spec.singular, 1)
		writeJSON(w, http.StatusOK, map[string]any{
			"total":     "1",
			spec.plural: map[string]any{"1": item},
		})
		return true

	case rest == "/new" && r.Method == http.MethodPost:
		if !validateJSONBody(w, r) {
			return true
		}
		writeJSON(w, http.StatusCreated, map[string]any{
			spec.singular: sampleEntity(spec.singular, 1),
		})
		return true

	case rest == "/batch/new" && r.Method == http.MethodPost:
		if !validateJSONArrayBody(w, r) {
			return true
		}
		writeJSON(w, http.StatusCreated, map[string]any{
			spec.plural:   []any{sampleEntity(spec.singular, 1)},
			"statusCodes": []int{http.StatusCreated},
		})
		return true

	case rest == "/batch/edit" && (r.Method == http.MethodPut || r.Method == http.MethodPatch):
		if !validateJSONArrayBody(w, r) {
			return true
		}
		writeJSON(w, http.StatusOK, map[string]any{
			spec.plural:   []any{sampleEntity(spec.singular, 1)},
			"statusCodes": []int{http.StatusOK},
		})
		return true

	case rest == "/batch/delete" && r.Method == http.MethodDelete:
		if strings.TrimSpace(r.URL.Query().Get("ids")) == "" {
			writeMauticError(w, http.StatusBadRequest, "missing ids query parameter", "invalid_request")
			return true
		}
		writeJSON(w, http.StatusOK, map[string]any{
			spec.plural:   []any{sampleEntity(spec.singular, 1)},
			"statusCodes": []int{http.StatusOK},
		})
		return true
	}

	parts := strings.Split(strings.TrimPrefix(rest, "/"), "/")
	id, err := strconv.Atoi(parts[0])
	if err != nil || id <= 0 {
		return false
	}

	switch {
	case len(parts) == 1 && r.Method == http.MethodGet:
		writeJSON(w, http.StatusOK, map[string]any{
			spec.singular: sampleEntity(spec.singular, id),
		})
		return true

	case len(parts) == 2 && parts[1] == "edit" && (r.Method == http.MethodPut || r.Method == http.MethodPatch):
		if !validateJSONBody(w, r) {
			return true
		}
		writeJSON(w, http.StatusOK, map[string]any{
			spec.singular: sampleEntity(spec.singular, id),
		})
		return true

	case len(parts) == 2 && parts[1] == "delete" && r.Method == http.MethodDelete:
		writeJSON(w, http.StatusOK, map[string]any{
			spec.singular: sampleEntity(spec.singular, id),
		})
		return true
	}

	return false
}

// handleCustomRoute serves all 63 custom REST v1 routes outside standard CRUD.
func (s *Server) handleCustomRoute(w http.ResponseWriter, r *http.Request) bool {
	p := r.URL.Path
	m := r.Method

	switch {
	// Contacts custom routes
	case m == http.MethodGet && p == "/api/contacts/activity":
		writeJSON(w, http.StatusOK, sampleActivityResponse())
		return true
	case m == http.MethodGet && p == "/api/contacts/list/owners":
		writeJSON(w, http.StatusOK, []any{sampleEntity("user", 1)})
		return true
	case m == http.MethodGet && p == "/api/contacts/list/fields":
		writeJSON(w, http.StatusOK, []any{sampleEntity("field", 1)})
		return true
	case m == http.MethodGet && p == "/api/contacts/list/segments":
		writeJSON(w, http.StatusOK, []any{sampleEntity("list", 1)})
		return true
	case strings.HasPrefix(p, "/api/contacts/"):
		return s.handleContactsCustom(w, r, strings.Split(strings.TrimPrefix(p, "/api/contacts/"), "/"))

	// Segments custom routes
	case strings.HasPrefix(p, "/api/segments/") && m == http.MethodPost:
		parts := strings.Split(strings.TrimPrefix(p, "/api/segments/"), "/")
		if len(parts) == 4 && parts[1] == "contact" && (parts[3] == "add" || parts[3] == "remove") {
			writeJSON(w, http.StatusOK, map[string]any{"success": true})
			return true
		}
		if len(parts) == 3 && parts[1] == "contacts" && parts[2] == "add" {
			if !validateJSONBody(w, r) {
				return true
			}
			writeJSON(w, http.StatusOK, map[string]any{"success": true, "details": map[string]any{"1": true}})
			return true
		}

	// Campaigns custom routes
	case strings.HasPrefix(p, "/api/campaigns/"):
		return s.handleCampaignsCustom(w, r, strings.Split(strings.TrimPrefix(p, "/api/campaigns/"), "/"))

	// Emails custom routes
	case strings.HasPrefix(p, "/api/emails/") && m == http.MethodPost:
		parts := strings.Split(strings.TrimPrefix(p, "/api/emails/"), "/")
		if len(parts) == 4 && parts[1] == "contact" && parts[3] == "send" {
			writeJSON(w, http.StatusOK, map[string]any{"success": true})
			return true
		}
		if len(parts) == 2 && parts[1] == "send" {
			writeJSON(w, http.StatusOK, map[string]any{"success": true, "sentCount": 10, "failedRecipients": 0})
			return true
		}
		if len(parts) == 2 && parts[0] == "reply" {
			writeJSON(w, http.StatusOK, map[string]any{"success": true})
			return true
		}

	// Forms custom routes
	case strings.HasPrefix(p, "/api/forms/"):
		return s.handleFormsCustom(w, r, strings.Split(strings.TrimPrefix(p, "/api/forms/"), "/"))

	// Companies custom routes
	case strings.HasPrefix(p, "/api/companies/") && m == http.MethodPost:
		parts := strings.Split(strings.TrimPrefix(p, "/api/companies/"), "/")
		if len(parts) == 4 && parts[1] == "contact" && (parts[3] == "add" || parts[3] == "remove") {
			writeJSON(w, http.StatusOK, map[string]any{"success": true})
			return true
		}
		if len(parts) == 2 && parts[0] == "batch" && parts[1] == "addcontacts" {
			if !validateJSONArrayBody(w, r) {
				return true
			}
			writeJSON(w, http.StatusOK, map[string]any{"success": true})
			return true
		}

	// Points custom routes
	case m == http.MethodGet && p == "/api/points/actions/types":
		writeJSON(w, http.StatusOK, map[string]any{"types": map[string]string{"email.open": "Opens an email"}})
		return true
	case m == http.MethodGet && p == "/api/points/triggers/events/types":
		writeJSON(w, http.StatusOK, map[string]any{"types": map[string]string{"email.send": "Send an email"}})
		return true
	case m == http.MethodDelete && strings.HasPrefix(p, "/api/points/triggers/") && strings.HasSuffix(p, "/events/delete"):
		if len(r.URL.Query()["events[]"]) == 0 {
			writeMauticError(w, http.StatusBadRequest, "missing events[] query parameter", "invalid_request")
			return true
		}
		writeJSON(w, http.StatusOK, map[string]any{"trigger": sampleEntity("trigger", 1)})
		return true

	// Webhooks custom route
	case m == http.MethodGet && p == "/api/hooks/triggers":
		writeJSON(w, http.StatusOK, map[string]any{"triggers": map[string]any{"mautic.lead_post_save_new": map[string]string{"label": "Contact Identified"}}})
		return true

	// Stages custom routes
	case strings.HasPrefix(p, "/api/stages/") && m == http.MethodPost:
		parts := strings.Split(strings.TrimPrefix(p, "/api/stages/"), "/")
		if len(parts) == 4 && parts[1] == "contact" && (parts[3] == "add" || parts[3] == "remove") {
			writeJSON(w, http.StatusOK, map[string]any{"success": true})
			return true
		}

	// SMS custom route (GET with side effect!)
	case m == http.MethodGet && strings.HasPrefix(p, "/api/smses/"):
		parts := strings.Split(strings.TrimPrefix(p, "/api/smses/"), "/")
		if len(parts) == 4 && parts[1] == "contact" && parts[3] == "send" {
			writeJSON(w, http.StatusOK, map[string]any{"success": true, "status": "Sent", "result": map[string]any{"sid": "SM123"}})
			return true
		}

	// Stats routes
	case m == http.MethodGet && p == "/api/stats":
		writeJSON(w, http.StatusOK, map[string]any{"availableTables": []string{"email_stats"}, "tableColumns": map[string][]string{"email_stats": {"id", "email_id"}}})
		return true
	case m == http.MethodGet && strings.HasPrefix(p, "/api/stats/"):
		writeJSON(w, http.StatusOK, map[string]any{"total": 1, "stats": []map[string]any{{"id": 1}}})
		return true

	// Users custom routes
	case m == http.MethodGet && p == "/api/users/self":
		writeJSON(w, http.StatusOK, sampleEntity("user", 1))
		return true
	case m == http.MethodGet && p == "/api/users/list/roles":
		writeJSON(w, http.StatusOK, []any{sampleEntity("role", 1)})
		return true
	case m == http.MethodPost && strings.HasPrefix(p, "/api/users/") && strings.HasSuffix(p, "/permissioncheck"):
		if !validateJSONBody(w, r) {
			return true
		}
		writeJSON(w, http.StatusOK, map[string]any{"permissions": map[string]bool{"lead:leads:viewown": true}})
		return true

	// Files routes
	case strings.HasPrefix(p, "/api/files/"):
		return s.handleFilesCustom(w, r, strings.Split(strings.TrimPrefix(p, "/api/files/"), "/"))

	// Themes routes
	case p == "/api/themes" && m == http.MethodGet:
		writeJSON(w, http.StatusOK, map[string]any{"themes": map[string]any{"blank": map[string]any{"name": "Blank", "author": "Mautic", "authorUrl": "https://mautic.org", "features": []string{"email"}}}})
		return true
	case p == "/api/themes/new" && m == http.MethodPost:
		if _, err := r.MultipartReader(); err != nil {
			writeMauticError(w, http.StatusBadRequest, "expected multipart upload", "invalid_request")
			return true
		}
		_, _ = io.Copy(io.Discard, r.Body)
		writeJSON(w, http.StatusCreated, map[string]any{"success": true})
		return true
	case strings.HasPrefix(p, "/api/themes/"):
		parts := strings.Split(strings.TrimPrefix(p, "/api/themes/"), "/")
		if len(parts) == 1 && m == http.MethodGet {
			w.Header().Set("Content-Type", "application/zip")
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte("PK\x03\x04fake-theme-zip"))
			return true
		}
		if len(parts) == 2 && parts[1] == "delete" && m == http.MethodDelete {
			writeJSON(w, http.StatusOK, map[string]any{"success": true})
			return true
		}

	// Dashboard routes
	case m == http.MethodGet && p == "/api/data":
		writeJSON(w, http.StatusOK, map[string]any{"types": map[string]any{"Lead": map[string]string{"created.leads.in.time": "Created contacts in time"}}})
		return true
	case m == http.MethodGet && strings.HasPrefix(p, "/api/data/"):
		writeJSON(w, http.StatusOK, map[string]any{"cached": false, "execution_time": 0.01, "success": true, "data": map[string]any{"labels": []string{"2027-01-01"}}})
		return true

	// Focus custom route
	case m == http.MethodPost && strings.HasPrefix(p, "/api/focus/") && strings.HasSuffix(p, "/js"):
		writeJSON(w, http.StatusOK, map[string]any{"js": "console.log('focus');"})
		return true
	}

	return false
}

// handleContactsCustom handles custom subroutes under /api/contacts/.
func (s *Server) handleContactsCustom(w http.ResponseWriter, r *http.Request, parts []string) bool {
	if len(parts) < 2 {
		return false
	}
	id, err := strconv.Atoi(parts[0])
	if err != nil || id <= 0 {
		return false
	}
	m := r.Method
	switch {
	case m == http.MethodPost && len(parts) == 4 && parts[1] == "dnc" && (parts[3] == "add" || parts[3] == "remove"):
		writeJSON(w, http.StatusOK, map[string]any{"contact": sampleEntity("contact", id)})
		return true
	case m == http.MethodPost && len(parts) == 3 && parts[1] == "utm" && parts[2] == "add":
		if !validateJSONBody(w, r) {
			return true
		}
		writeJSON(w, http.StatusOK, map[string]any{"contact": sampleEntity("contact", id)})
		return true
	case m == http.MethodPost && len(parts) == 4 && parts[1] == "utm" && parts[3] == "remove":
		writeJSON(w, http.StatusOK, map[string]any{"contact": sampleEntity("contact", id)})
		return true
	case m == http.MethodPost && len(parts) == 4 && parts[1] == "points":
		writeJSON(w, http.StatusOK, map[string]any{"success": true})
		return true
	case m == http.MethodGet && len(parts) == 3 && parts[1] == "points" && parts[2] == "groups":
		writeJSON(w, http.StatusOK, map[string]any{"total": 1, "groupScores": []any{map[string]any{"score": 15, "group": sampleEntity("pointGroup", 1)}}})
		return true
	case m == http.MethodGet && len(parts) == 4 && parts[1] == "points" && parts[2] == "groups":
		writeJSON(w, http.StatusOK, map[string]any{"groupScore": map[string]any{"score": 15, "group": sampleEntity("pointGroup", 1)}})
		return true
	case m == http.MethodPost && len(parts) == 6 && parts[1] == "points" && parts[2] == "groups":
		writeJSON(w, http.StatusOK, map[string]any{"groupScore": map[string]any{"score": 20, "group": sampleEntity("pointGroup", 1)}})
		return true
	case m == http.MethodGet && len(parts) == 2 && parts[1] == "activity":
		writeJSON(w, http.StatusOK, sampleActivityResponse())
		return true
	case m == http.MethodGet && len(parts) == 2 && parts[1] == "notes":
		writeJSON(w, http.StatusOK, map[string]any{"total": 1, "notes": []any{sampleEntity("note", 1)}})
		return true
	case m == http.MethodGet && len(parts) == 2 && parts[1] == "segments":
		writeJSON(w, http.StatusOK, map[string]any{"total": 1, "lists": map[string]any{"1": sampleEntity("list", 1)}})
		return true
	case m == http.MethodGet && len(parts) == 2 && parts[1] == "campaigns":
		writeJSON(w, http.StatusOK, map[string]any{"total": 1, "campaigns": map[string]any{"1": sampleEntity("campaign", 1)}})
		return true
	case m == http.MethodGet && len(parts) == 2 && parts[1] == "companies":
		writeJSON(w, http.StatusOK, map[string]any{"total": 1, "companies": []any{sampleEntity("company", 1)}})
		return true
	case m == http.MethodGet && len(parts) == 2 && parts[1] == "devices":
		writeJSON(w, http.StatusOK, map[string]any{"total": 1, "devices": []any{sampleEntity("device", 1)}})
		return true
	}
	return false
}

// handleCampaignsCustom handles custom subroutes under /api/campaigns/.
func (s *Server) handleCampaignsCustom(w http.ResponseWriter, r *http.Request, parts []string) bool {
	m := r.Method
	switch {
	case m == http.MethodGet && len(parts) == 2 && parts[1] == "contacts":
		writeJSON(w, http.StatusOK, map[string]any{"total": 1, "contacts": []any{sampleEntity("contact", 1)}})
		return true
	case m == http.MethodPost && len(parts) == 4 && parts[1] == "contact" && (parts[3] == "add" || parts[3] == "remove"):
		writeJSON(w, http.StatusOK, map[string]any{"success": true})
		return true
	case m == http.MethodPost && len(parts) == 2 && parts[0] == "clone":
		writeJSON(w, http.StatusOK, map[string]any{"campaign": sampleEntity("campaign", 2)})
		return true
	case m == http.MethodGet && len(parts) == 2 && parts[0] == "export":
		w.Header().Set("Content-Type", "application/zip")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("PK\x03\x04fake-campaign-export"))
		return true
	case m == http.MethodPost && len(parts) == 1 && parts[0] == "import":
		if _, err := r.MultipartReader(); err != nil {
			writeMauticError(w, http.StatusBadRequest, "expected multipart upload", "invalid_request")
			return true
		}
		_, _ = io.Copy(io.Discard, r.Body)
		writeJSON(w, http.StatusOK, map[string]any{"success": true})
		return true
	case m == http.MethodGet && len(parts) == 3 && parts[0] == "events" && parts[1] == "contact":
		writeJSON(w, http.StatusOK, map[string]any{"total": 1, "events": []any{sampleEntity("event", 1)}})
		return true
	case m == http.MethodGet && len(parts) == 4 && parts[1] == "events" && parts[2] == "contact":
		writeJSON(w, http.StatusOK, map[string]any{"total": 1, "events": []any{sampleEntity("event", 1)}})
		return true
	case m == http.MethodPut && len(parts) == 5 && parts[0] == "events" && parts[2] == "contact" && parts[4] == "edit":
		if !validateJSONBody(w, r) {
			return true
		}
		writeJSON(w, http.StatusOK, map[string]any{"event": sampleEntity("event", 1)})
		return true
	}
	return false
}

// handleFormsCustom handles custom subroutes under /api/forms/.
func (s *Server) handleFormsCustom(w http.ResponseWriter, r *http.Request, parts []string) bool {
	m := r.Method
	switch {
	case m == http.MethodGet && len(parts) == 2 && parts[1] == "submissions":
		writeJSON(w, http.StatusOK, map[string]any{"total": 1, "submissions": []any{sampleSubmission(1)}})
		return true
	case m == http.MethodGet && len(parts) == 3 && parts[1] == "submissions":
		writeJSON(w, http.StatusOK, map[string]any{"submission": sampleSubmission(1)})
		return true
	case m == http.MethodGet && len(parts) == 4 && parts[1] == "submissions" && parts[2] == "contact":
		writeJSON(w, http.StatusOK, map[string]any{"total": 1, "submissions": []any{sampleSubmission(1)}})
		return true
	case m == http.MethodDelete && len(parts) == 3 && parts[1] == "fields" && parts[2] == "delete":
		if len(r.URL.Query()["fields[]"]) == 0 {
			writeMauticError(w, http.StatusBadRequest, "missing fields[]", "invalid_request")
			return true
		}
		writeJSON(w, http.StatusOK, map[string]any{"form": sampleEntity("form", 1)})
		return true
	case m == http.MethodDelete && len(parts) == 3 && parts[1] == "actions" && parts[2] == "delete":
		if len(r.URL.Query()["actions[]"]) == 0 {
			writeMauticError(w, http.StatusBadRequest, "missing actions[]", "invalid_request")
			return true
		}
		writeJSON(w, http.StatusOK, map[string]any{"form": sampleEntity("form", 1)})
		return true
	}
	return false
}

// handleFilesCustom handles routes under /api/files/{dir}.
func (s *Server) handleFilesCustom(w http.ResponseWriter, r *http.Request, parts []string) bool {
	if len(parts) == 0 || (parts[0] != "images" && parts[0] != "assets") {
		return false
	}
	switch {
	case r.Method == http.MethodGet && len(parts) == 1:
		writeJSON(w, http.StatusOK, map[string]any{"files": []string{"logo.png"}})
		return true
	case r.Method == http.MethodPost && len(parts) == 2 && parts[1] == "new":
		mr, err := r.MultipartReader()
		if err != nil {
			writeMauticError(w, http.StatusBadRequest, "expected multipart upload", "invalid_request")
			return true
		}
		filename := "uploaded.bin"
		for {
			part, pErr := mr.NextPart()
			if pErr == io.EOF {
				break
			}
			if pErr != nil {
				writeMauticError(w, http.StatusBadRequest, "malformed multipart upload", "invalid_request")
				return true
			}
			if part.FileName() != "" {
				filename = part.FileName()
			}
			_, _ = io.Copy(io.Discard, part)
		}
		writeJSON(w, http.StatusCreated, map[string]any{"file": map[string]string{"name": filename, "link": "https://mautic.example/media/" + filename}})
		return true
	case r.Method == http.MethodDelete && len(parts) == 3 && parts[2] == "delete":
		writeJSON(w, http.StatusOK, map[string]any{"success": true})
		return true
	}
	return false
}

// validateJSONBody checks that r.Body contains a valid JSON object.
func validateJSONBody(w http.ResponseWriter, r *http.Request) bool {
	var obj map[string]any
	if err := json.NewDecoder(r.Body).Decode(&obj); err != nil {
		writeMauticError(w, http.StatusBadRequest, "invalid JSON object", "invalid_request")
		return false
	}
	return true
}

// validateJSONArrayBody checks that r.Body contains a valid JSON array.
func validateJSONArrayBody(w http.ResponseWriter, r *http.Request) bool {
	var arr []any
	if err := json.NewDecoder(r.Body).Decode(&arr); err != nil {
		writeMauticError(w, http.StatusBadRequest, "invalid JSON array", "invalid_request")
		return false
	}
	return true
}

// writeJSON serializes v as JSON with statusCode.
func writeJSON(w http.ResponseWriter, statusCode int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	_ = json.NewEncoder(w).Encode(v)
}

// writeMauticError writes a Mautic REST v1 plural error JSON response.
func writeMauticError(w http.ResponseWriter, statusCode int, msg, errType string) {
	writeJSON(w, statusCode, map[string]any{
		"errors": []map[string]any{
			{"code": statusCode, "message": msg, "type": errType},
		},
	})
}

// writeOAuthError writes an OAuth 2.0 error JSON response.
func writeOAuthError(w http.ResponseWriter, statusCode int, code, desc string) {
	writeJSON(w, statusCode, map[string]any{
		"error":             code,
		"error_description": desc,
	})
}

// sampleEntity builds a representative Mautic entity JSON map for singularKey.
func sampleEntity(singularKey string, id int) map[string]any {
	now := "2027-01-01T12:00:00+00:00"
	cat := map[string]any{"id": 1, "title": "General", "alias": "general", "color": "ffffff", "bundle": "global"}
	switch singularKey {
	case "contact":
		return map[string]any{
			"id": id, "isPublished": true, "dateAdded": now, "dateModified": now, "points": 10, "color": "ff0000",
			"fields": map[string]any{
				"core": map[string]any{"email": map[string]any{"id": 1, "label": "Email", "alias": "email", "type": "email", "group": "core", "object": "lead", "value": "ada@example.com"}},
				"all":  map[string]any{"email": "ada@example.com", "custom_plan": "pro"},
			},
			"owner":       map[string]any{"id": 1, "username": "admin", "firstName": "Admin", "lastName": "User", "email": "admin@example.com"},
			"ipAddresses": []map[string]any{{"id": 1, "ipAddress": "127.0.0.1", "ipDetails": map[string]any{}}},
			"tags":        []map[string]any{{"id": 1, "tag": "vip"}},
			"stage":       map[string]any{"id": 1, "name": "Lead", "weight": 10},
		}
	case "hook":
		return map[string]any{
			"id": id, "name": "CRM Hook", "webhookUrl": "https://hooks.example/mautic",
			"secret": "whsec-sample", "isPublished": true, "triggers": []string{"mautic.lead_post_save_new"},
			"category": cat, "dateAdded": now, "dateModified": now,
		}
	case "user":
		return map[string]any{
			"id": id, "username": "admin", "firstName": "Ada", "lastName": "Lovelace",
			"email": "ada@example.com", "isPublished": true,
			"role": map[string]any{"id": 1, "name": "Administrator", "isAdmin": true, "isPublished": true},
		}
	case "role":
		return map[string]any{"id": id, "name": "Administrator", "isAdmin": true, "isPublished": true}
	case "tag":
		return map[string]any{"id": id, "tag": "vip", "description": "VIP contacts"}
	case "category":
		return map[string]any{"id": id, "title": "General", "alias": "general", "bundle": "global", "isPublished": true}
	case "field":
		return map[string]any{"id": id, "label": "Plan", "alias": "custom_plan", "type": "text", "group": "core", "object": "lead", "isPublished": true}
	case "note":
		return map[string]any{"id": id, "lead": map[string]any{"id": 1, "firstName": "Ada", "email": "ada@example.com"}, "type": "general", "text": "Called customer", "dateTime": now}
	case "asset":
		return map[string]any{"id": id, "title": "Guide PDF", "alias": "guide-pdf", "storageLocation": "local", "isPublished": true, "category": cat}
	case "page":
		return map[string]any{"id": id, "title": "Landing", "alias": "landing", "isPublished": true, "category": cat}
	case "device":
		return map[string]any{"id": id, "device": "desktop", "deviceOsName": "Linux", "dateAdded": now}
	case "sms":
		return map[string]any{"id": id, "name": "Welcome SMS", "message": "Hello!", "smsType": "template", "isPublished": true, "category": cat}
	case "email":
		return map[string]any{"id": id, "name": "Welcome", "subject": "Hello", "emailType": "template", "isPublished": true, "lists": []map[string]any{{"id": 1, "name": "VIP", "alias": "vip"}}, "category": cat}
	case "campaign":
		return map[string]any{"id": id, "name": "Onboarding", "isPublished": true, "forms": []map[string]any{{"id": 1, "name": "Signup", "alias": "signup"}}, "lists": []map[string]any{{"id": 1, "name": "VIP", "alias": "vip"}}, "category": cat}
	default:
		return map[string]any{
			"id": id, "name": fmt.Sprintf("%s-%d", singularKey, id), "isPublished": true,
			"dateAdded": now, "dateModified": now,
		}
	}
}

// sampleSubmission builds a representative FormSubmission JSON map.
func sampleSubmission(id int) map[string]any {
	return map[string]any{
		"id":            id,
		"dateSubmitted": "2027-01-01T12:00:00+00:00",
		"referer":       "https://example.com/signup",
		"form":          map[string]any{"id": 1, "name": "Signup", "alias": "signup"},
		"lead":          map[string]any{"id": 1, "firstName": "Ada", "lastName": "Lovelace", "email": "ada@example.com"},
		"ipAddress":     map[string]any{"id": 1, "ipAddress": "127.0.0.1"},
		"results":       map[string]any{"email": "ada@example.com"},
	}
}

// sampleActivityResponse builds a representative contact activity response map.
func sampleActivityResponse() map[string]any {
	return map[string]any{
		"total": 1,
		"events": []map[string]any{
			{"event": "email.read", "eventId": "ev-1", "eventType": "Email Read", "eventLabel": "Welcome", "timestamp": "2027-01-01T12:00:00+00:00", "contactId": 1, "details": map[string]any{}},
		},
		"types":   map[string]string{"email.read": "Email Read"},
		"filters": map[string]any{},
	}
}
