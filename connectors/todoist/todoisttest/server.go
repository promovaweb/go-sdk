package todoisttest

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

	todoist "github.com/promovaweb/go-sdk/connectors/todoist"
)

// defaultTestToken is the bearer token attached to clients returned by
// [Server.Client] when no token is configured via [WithToken].
const defaultTestToken = "todoist_test_token_123456" //nolint:gosec // synthetic test token for local httptest server

// serverConfig holds optional settings for [NewServer].
type serverConfig struct {
	// token, when non-zero, requires matching Bearer authentication on requests
	// handled by the built-in API routes.
	token todoist.Secret
	// initialTasks seeds the in-memory task store.
	initialTasks []todoist.Task
	// initialProjects seeds the in-memory project store.
	initialProjects []todoist.Project
	// now supplies timestamps for created and updated records.
	now func() time.Time
	// rateLimit, when Present, attaches RateLimit-* headers to built-in responses.
	rateLimit todoist.RateLimit
}

// Option configures a fake [Server] created by [NewServer].
type Option func(*serverConfig)

// WithRateLimit configures [Server] to attach RateLimit-Limit,
// RateLimit-Remaining, and RateLimit-Reset headers to every built-in response.
func WithRateLimit(limit, remaining int, reset time.Duration) Option {
	return func(c *serverConfig) {
		c.rateLimit = todoist.RateLimit{
			Limit:     limit,
			Remaining: remaining,
			Reset:     reset,
			Present:   true,
		}
	}
}

// WithToken configures [Server] to require "Authorization: Bearer <token>" on
// built-in API routes and configures [Server.Client] with the same token.
func WithToken(token todoist.Secret) Option {
	return func(c *serverConfig) {
		c.token = token
	}
}

// WithTasks seeds the fake [Server] with initial [todoist.Task] records.
func WithTasks(tasks ...todoist.Task) Option {
	return func(c *serverConfig) {
		c.initialTasks = append(c.initialTasks, tasks...)
	}
}

// WithProjects seeds the fake [Server] with initial [todoist.Project] records.
func WithProjects(projects ...todoist.Project) Option {
	return func(c *serverConfig) {
		c.initialProjects = append(c.initialProjects, projects...)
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

// Server is a strict in-memory fake Todoist API v1 server backed by
// [httptest.Server]. It enforces Todoist API v1 protocol rules (strictly
// lowercase paths, rejecting tmp- optimistic IDs in REST routes, enforcing
// pagination limit <= 200, and Todoist JSON error envelopes) and is safe for
// concurrent use.
type Server struct {
	// tb is the test helper passed to [NewServer].
	tb testing.TB
	// srv is the underlying local HTTP test server.
	srv *httptest.Server
	// token is the optional Bearer token required on built-in API routes.
	token todoist.Secret
	// now supplies timestamps for in-memory mutations.
	now func() time.Time
	// rateLimit, when Present, is written as RateLimit-* headers.
	rateLimit todoist.RateLimit
	// reqSeq generates unique X-Request-Id values for responses.
	reqSeq atomic.Uint64

	// mu guards overrides, requests, tasks, projects, syncUUIDs, and counters.
	mu sync.RWMutex
	// overrides stores custom route handlers registered via [Server.Handle].
	overrides *http.ServeMux
	// hasOverrides reports whether any custom route has been registered.
	hasOverrides bool
	// requests stores recorded requests in arrival order.
	requests []RecordedRequest
	// tasks maps task ID to the stored [todoist.Task].
	tasks map[string]todoist.Task
	// projects maps project ID to the stored [todoist.Project].
	projects map[string]todoist.Project
	// nextID is the monotonic counter used to assign generated IDs.
	nextID int
}

// NewServer starts a local fake Todoist API v1 [Server] and registers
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
		tb:        t,
		token:     cfg.token,
		now:       cfg.now,
		rateLimit: cfg.rateLimit,
		overrides: http.NewServeMux(),
		tasks:     make(map[string]todoist.Task, len(cfg.initialTasks)),
		projects:  make(map[string]todoist.Project, len(cfg.initialProjects)),
	}
	for _, task := range cfg.initialTasks {
		if task.ID != "" {
			s.tasks[task.ID] = task
		}
	}
	for _, proj := range cfg.initialProjects {
		if proj.ID != "" {
			s.projects[proj.ID] = proj
		}
	}

	s.srv = httptest.NewServer(http.HandlerFunc(s.serveHTTP))
	t.Cleanup(s.Close)
	return s
}

// Close shuts down the underlying [httptest.Server].
func (s *Server) Close() {
	s.srv.Close()
}

// URL returns the base URL of the fake server (for example,
// "http://127.0.0.1:12345").
func (s *Server) URL() string {
	return s.srv.URL
}

// Client constructs a [*todoist.Client] pointed at this [Server] with retries
// disabled by default. Additional opts are applied after the server defaults
// and may override them.
func (s *Server) Client(opts ...todoist.Option) *todoist.Client {
	s.tb.Helper()

	tok := s.token
	if tok.IsZero() {
		tok = todoist.NewSecret(defaultTestToken)
	}

	defaults := []todoist.Option{
		todoist.WithBaseURL(s.URL()),
		todoist.WithToken(tok),
		todoist.WithRetry(todoist.NoRetry()),
	}
	combined := make([]todoist.Option, 0, len(defaults)+len(opts))
	combined = append(combined, defaults...)
	combined = append(combined, opts...)

	c, err := todoist.NewClient(combined...)
	if err != nil {
		s.tb.Fatalf("todoisttest: NewClient() error = %v", err)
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

// AddTask inserts or replaces task in the in-memory task store.
func (s *Server) AddTask(task todoist.Task) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.tasks[task.ID] = task
}

// Task looks up a task by id in the in-memory store.
func (s *Server) Task(id string) (todoist.Task, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	task, ok := s.tasks[id]
	return task, ok
}

// AddProject inserts or replaces project in the in-memory project store.
func (s *Server) AddProject(project todoist.Project) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.projects[project.ID] = project
}

// Project looks up a project by id in the in-memory store.
func (s *Server) Project(id string) (todoist.Project, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	project, ok := s.projects[id]
	return project, ok
}

// serveHTTP records the incoming request, dispatches to custom handlers when
// matched, and otherwise enforces Todoist API v1 protocol rules and serves
// built-in routes.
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
			WriteTodoistError(w, http.StatusUnauthorized, 401, "AUTH_INVALID", "Invalid token", 0)
			return
		}
	}

	s.serveDefault(w, r, body)
}

// serveDefault routes built-in fake Todoist API v1 endpoints while enforcing
// strict Todoist protocol rules.
func (s *Server) serveDefault(w http.ResponseWriter, r *http.Request, body []byte) {
	path := r.URL.Path
	// Todoist API v1 requires strictly lowercase endpoint prefixes.
	if strings.HasPrefix(strings.ToLower(path), "/api/v1/") && !strings.HasPrefix(path, "/api/v1/") {
		WriteTodoistError(w, http.StatusNotFound, 404, "NOT_FOUND", "Endpoint not found", 0)
		return
	}

	rel, ok := strings.CutPrefix(path, "/api/v1")
	if !ok {
		WriteTodoistError(w, http.StatusNotFound, 404, "NOT_FOUND", "Endpoint not found", 0)
		return
	}

	// Reject optimistic client tmp- IDs in REST paths just like Todoist v1.
	for seg := range strings.SplitSeq(rel, "/") {
		if strings.HasPrefix(seg, "tmp-") {
			WriteTodoistError(w, http.StatusBadRequest, 400, "INVALID_ARGUMENT", "Non-base32 digit found", 0)
			return
		}
	}

	switch {
	case rel == "/tasks":
		switch r.Method {
		case http.MethodGet:
			s.handleListTasks(w, r)
		case http.MethodPost:
			s.handleCreateTask(w, body)
		default:
			WriteTodoistError(w, http.StatusMethodNotAllowed, 405, "METHOD_NOT_ALLOWED", "Method not allowed", 0)
		}
	case strings.HasPrefix(rel, "/tasks/"):
		s.routeTaskID(w, r, strings.TrimPrefix(rel, "/tasks/"), body)
	case rel == "/projects":
		switch r.Method {
		case http.MethodGet:
			s.handleListProjects(w, r)
		case http.MethodPost:
			s.handleCreateProject(w, body)
		default:
			WriteTodoistError(w, http.StatusMethodNotAllowed, 405, "METHOD_NOT_ALLOWED", "Method not allowed", 0)
		}
	case strings.HasPrefix(rel, "/projects/"):
		s.routeProjectID(w, r, strings.TrimPrefix(rel, "/projects/"), body)
	default:
		WriteTodoistError(w, http.StatusNotFound, 404, "NOT_FOUND", "Endpoint not found", 0)
	}
}

// routeTaskID dispatches /api/v1/tasks/{task_id} and its sub-actions.
func (s *Server) routeTaskID(w http.ResponseWriter, r *http.Request, tail string, body []byte) {
	id, action, hasAction := strings.Cut(tail, "/")
	if !hasAction {
		switch r.Method {
		case http.MethodGet:
			s.handleGetTask(w, id)
		case http.MethodPost:
			s.handleUpdateTask(w, id, body)
		case http.MethodDelete:
			s.handleDeleteTask(w, id)
		default:
			WriteTodoistError(w, http.StatusMethodNotAllowed, 405, "METHOD_NOT_ALLOWED", "Method not allowed", 0)
		}
		return
	}
	if r.Method == http.MethodPost && (action == "close" || action == "reopen") {
		s.handleCloseReopenTask(w, id, action == "close")
		return
	}
	WriteTodoistError(w, http.StatusNotFound, 404, "NOT_FOUND", "Endpoint not found", 0)
}

// routeProjectID dispatches /api/v1/projects/{project_id}.
func (s *Server) routeProjectID(w http.ResponseWriter, r *http.Request, id string, body []byte) {
	if strings.Contains(id, "/") {
		WriteTodoistError(w, http.StatusNotFound, 404, "NOT_FOUND", "Endpoint not found", 0)
		return
	}
	switch r.Method {
	case http.MethodGet:
		s.handleGetProject(w, id)
	case http.MethodPost:
		s.handleUpdateProject(w, id, body)
	case http.MethodDelete:
		s.handleDeleteProject(w, id)
	default:
		WriteTodoistError(w, http.StatusMethodNotAllowed, 405, "METHOD_NOT_ALLOWED", "Method not allowed", 0)
	}
}

// parseLimit validates the Todoist v1 pagination limit (1..200, default 50).
func parseLimit(r *http.Request) (int, bool) {
	raw := r.URL.Query().Get("limit")
	if raw == "" {
		return 50, true
	}
	n, err := strconv.Atoi(raw)
	if err != nil || n <= 0 || n > 200 {
		return 0, false
	}
	return n, true
}

// handleListTasks serves GET /api/v1/tasks with cursor pagination.
func (s *Server) handleListTasks(w http.ResponseWriter, r *http.Request) {
	limit, ok := parseLimit(r)
	if !ok {
		WriteTodoistError(w, http.StatusBadRequest, 400, "INVALID_ARGUMENT", "limit must be between 1 and 200", 0)
		return
	}
	cursor := r.URL.Query().Get("cursor")
	projectID := r.URL.Query().Get("project_id")

	s.mu.RLock()
	all := make([]todoist.Task, 0, len(s.tasks))
	for _, task := range s.tasks {
		if projectID != "" && task.ProjectID != projectID {
			continue
		}
		all = append(all, task)
	}
	s.mu.RUnlock()

	sort.Slice(all, func(i, j int) bool { return all[i].ID < all[j].ID })
	start := 0
	if cursor != "" {
		start = sort.Search(len(all), func(i int) bool { return all[i].ID > cursor })
	}
	end := min(start+limit, len(all))
	page := todoist.Page[todoist.Task]{Results: all[start:end]}
	if end < len(all) && len(page.Results) > 0 {
		page.NextCursor = page.Results[len(page.Results)-1].ID
	}
	writeJSON(w, http.StatusOK, page)
}

// handleCreateTask serves POST /api/v1/tasks.
func (s *Server) handleCreateTask(w http.ResponseWriter, body []byte) {
	var in todoist.TaskCreate
	if err := json.Unmarshal(body, &in); err != nil || strings.TrimSpace(in.Content) == "" {
		WriteTodoistError(w, http.StatusBadRequest, 400, "INVALID_ARGUMENT", "invalid task payload", 0)
		return
	}
	s.mu.Lock()
	s.nextID++
	id := fmt.Sprintf("6task%04d", s.nextID)
	for _, exists := s.tasks[id]; exists; _, exists = s.tasks[id] {
		s.nextID++
		id = fmt.Sprintf("6task%04d", s.nextID)
	}
	prio := todoist.Priority4
	if in.Priority != nil {
		prio = *in.Priority
	}
	now := s.now().UTC().Format(time.RFC3339)
	task := todoist.Task{
		ID:          id,
		ProjectID:   in.ProjectID,
		SectionID:   in.SectionID,
		ParentID:    in.ParentID,
		Content:     in.Content,
		Description: in.Description,
		Priority:    prio,
		Labels:      in.Labels,
		AddedAt:     now,
		UpdatedAt:   now,
	}
	s.tasks[id] = task
	s.mu.Unlock()
	writeJSON(w, http.StatusOK, task)
}

// handleGetTask serves GET /api/v1/tasks/{task_id}.
func (s *Server) handleGetTask(w http.ResponseWriter, id string) {
	s.mu.RLock()
	task, ok := s.tasks[id]
	s.mu.RUnlock()
	if !ok {
		WriteTodoistError(w, http.StatusNotFound, 478, "NOT_FOUND", "Task not found", 0)
		return
	}
	writeJSON(w, http.StatusOK, task)
}

// handleUpdateTask serves POST /api/v1/tasks/{task_id}.
func (s *Server) handleUpdateTask(w http.ResponseWriter, id string, body []byte) {
	var in todoist.TaskUpdate
	if err := json.Unmarshal(body, &in); err != nil {
		WriteTodoistError(w, http.StatusBadRequest, 400, "INVALID_ARGUMENT", "invalid task update payload", 0)
		return
	}
	s.mu.Lock()
	task, ok := s.tasks[id]
	if !ok {
		s.mu.Unlock()
		WriteTodoistError(w, http.StatusNotFound, 478, "NOT_FOUND", "Task not found", 0)
		return
	}
	if v, ok := in.Content.Value(); ok {
		task.Content = v
	}
	if in.Description.IsNull() {
		task.Description = ""
	} else if v, ok := in.Description.Value(); ok {
		task.Description = v
	}
	if v, ok := in.Priority.Value(); ok {
		task.Priority = v
	}
	task.UpdatedAt = s.now().UTC().Format(time.RFC3339)
	s.tasks[id] = task
	s.mu.Unlock()
	writeJSON(w, http.StatusOK, task)
}

// handleDeleteTask serves DELETE /api/v1/tasks/{task_id}.
func (s *Server) handleDeleteTask(w http.ResponseWriter, id string) {
	s.mu.Lock()
	_, ok := s.tasks[id]
	if !ok {
		s.mu.Unlock()
		WriteTodoistError(w, http.StatusNotFound, 478, "NOT_FOUND", "Task not found", 0)
		return
	}
	delete(s.tasks, id)
	s.mu.Unlock()
	w.WriteHeader(http.StatusNoContent)
}

// handleCloseReopenTask serves POST /api/v1/tasks/{task_id}/close and /reopen.
func (s *Server) handleCloseReopenTask(w http.ResponseWriter, id string, checked bool) {
	s.mu.Lock()
	task, ok := s.tasks[id]
	if !ok {
		s.mu.Unlock()
		WriteTodoistError(w, http.StatusNotFound, 478, "NOT_FOUND", "Task not found", 0)
		return
	}
	task.Checked = checked
	s.tasks[id] = task
	s.mu.Unlock()
	w.WriteHeader(http.StatusNoContent)
}

// handleListProjects serves GET /api/v1/projects with cursor pagination.
func (s *Server) handleListProjects(w http.ResponseWriter, r *http.Request) {
	limit, ok := parseLimit(r)
	if !ok {
		WriteTodoistError(w, http.StatusBadRequest, 400, "INVALID_ARGUMENT", "limit must be between 1 and 200", 0)
		return
	}
	cursor := r.URL.Query().Get("cursor")
	s.mu.RLock()
	all := make([]todoist.Project, 0, len(s.projects))
	for _, p := range s.projects {
		all = append(all, p)
	}
	s.mu.RUnlock()

	sort.Slice(all, func(i, j int) bool { return all[i].ID < all[j].ID })
	start := 0
	if cursor != "" {
		start = sort.Search(len(all), func(i int) bool { return all[i].ID > cursor })
	}
	end := min(start+limit, len(all))
	page := todoist.Page[todoist.Project]{Results: all[start:end]}
	if end < len(all) && len(page.Results) > 0 {
		page.NextCursor = page.Results[len(page.Results)-1].ID
	}
	writeJSON(w, http.StatusOK, page)
}

// handleCreateProject serves POST /api/v1/projects.
func (s *Server) handleCreateProject(w http.ResponseWriter, body []byte) {
	var in todoist.ProjectCreate
	if err := json.Unmarshal(body, &in); err != nil || strings.TrimSpace(in.Name) == "" {
		WriteTodoistError(w, http.StatusBadRequest, 400, "INVALID_ARGUMENT", "invalid project payload", 0)
		return
	}
	s.mu.Lock()
	s.nextID++
	id := fmt.Sprintf("6proj%04d", s.nextID)
	for _, exists := s.projects[id]; exists; _, exists = s.projects[id] {
		s.nextID++
		id = fmt.Sprintf("6proj%04d", s.nextID)
	}
	proj := todoist.Project{
		ID:          id,
		Name:        in.Name,
		Description: in.Description,
		Color:       string(in.Color),
		ViewStyle:   string(in.ViewStyle),
		CreatedAt:   s.now().UTC().Format(time.RFC3339),
	}
	s.projects[id] = proj
	s.mu.Unlock()
	writeJSON(w, http.StatusOK, proj)
}

// handleGetProject serves GET /api/v1/projects/{project_id}.
func (s *Server) handleGetProject(w http.ResponseWriter, id string) {
	s.mu.RLock()
	proj, ok := s.projects[id]
	s.mu.RUnlock()
	if !ok {
		WriteTodoistError(w, http.StatusNotFound, 478, "NOT_FOUND", "Project not found", 0)
		return
	}
	writeJSON(w, http.StatusOK, proj)
}

// handleUpdateProject serves POST /api/v1/projects/{project_id}.
func (s *Server) handleUpdateProject(w http.ResponseWriter, id string, body []byte) {
	var in todoist.ProjectUpdate
	if err := json.Unmarshal(body, &in); err != nil {
		WriteTodoistError(w, http.StatusBadRequest, 400, "INVALID_ARGUMENT", "invalid project update payload", 0)
		return
	}
	s.mu.Lock()
	proj, ok := s.projects[id]
	if !ok {
		s.mu.Unlock()
		WriteTodoistError(w, http.StatusNotFound, 478, "NOT_FOUND", "Project not found", 0)
		return
	}
	if v, ok := in.Name.Value(); ok {
		proj.Name = v
	}
	s.projects[id] = proj
	s.mu.Unlock()
	writeJSON(w, http.StatusOK, proj)
}

// handleDeleteProject serves DELETE /api/v1/projects/{project_id}.
func (s *Server) handleDeleteProject(w http.ResponseWriter, id string) {
	s.mu.Lock()
	_, ok := s.projects[id]
	if !ok {
		s.mu.Unlock()
		WriteTodoistError(w, http.StatusNotFound, 478, "NOT_FOUND", "Project not found", 0)
		return
	}
	delete(s.projects, id)
	s.mu.Unlock()
	w.WriteHeader(http.StatusNoContent)
}

// writeJSON marshals v as JSON and writes it with status.
func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

// todoistErrorBody models the Todoist API v1 JSON error envelope.
type todoistErrorBody struct {
	// Error is the human-readable error message.
	Error string `json:"error"`
	// ErrorCode is the numeric Todoist error code.
	ErrorCode int `json:"error_code"`
	// ErrorTag is the symbolic Todoist error tag.
	ErrorTag string `json:"error_tag"`
	// HTTPCode is the HTTP status code.
	HTTPCode int `json:"http_code"`
	// ErrorExtra holds optional retry_after metadata.
	ErrorExtra map[string]any `json:"error_extra,omitempty"`
}

// WriteTodoistError writes a Todoist API v1 JSON error envelope to w. When
// retryAfterSeconds > 0, it includes error_extra.retry_after.
func WriteTodoistError(w http.ResponseWriter, status, code int, tag, message string, retryAfterSeconds int) {
	body := todoistErrorBody{
		Error:     message,
		ErrorCode: code,
		ErrorTag:  tag,
		HTTPCode:  status,
	}
	if retryAfterSeconds > 0 {
		body.ErrorExtra = map[string]any{
			"event_id":    "evt_test",
			"retry_after": retryAfterSeconds,
		}
	}
	writeJSON(w, status, body)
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

// multiErrorItemPayload models one item inside a multi-error JSON payload.
type multiErrorItemPayload struct {
	// Code is the item-level error code.
	Code string `json:"code,omitempty"`
	// Description is the item-level description.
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
// compatible with [*todoist.APIError.Errors].
func WriteErrors(w http.ResponseWriter, status int, items ...todoist.ErrorItem) {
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
