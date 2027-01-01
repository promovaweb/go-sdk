package supabasetest

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"time"

	supabase "github.com/promovaweb/go-sdk/connectors/supabase"
)

// Server is a strict in-memory fake Supabase HTTP server supporting the
// Management API, Supabase Queues (pgmq_public), and Edge Functions.
type Server struct {
	// srv is the underlying httptest server.
	srv *httptest.Server

	// mu protects all mutable server state.
	mu sync.Mutex
	// managementToken is the expected Bearer token for /v1/* endpoints.
	managementToken string
	// apiKey is the expected apikey header for /rest/v1/rpc/* and /functions/v1/*.
	apiKey string
	// userToken, when non-empty, is the expected Bearer JWT for project endpoints.
	userToken string
	// projects stores fake Management API projects keyed by ref.
	projects map[string]supabase.ProjectWithDatabaseResponse
	// queues stores in-memory pgmq_public queues keyed by queue name.
	queues map[string]*fakeQueue
	// nextMsgID is the monotonically increasing queue message ID counter.
	nextMsgID int64
	// funcHandlers stores custom Edge Function handlers keyed by slug.
	funcHandlers map[string]http.HandlerFunc
	// customHandler, when set, handles requests before built-in routes.
	customHandler http.HandlerFunc
	// now supplies the server clock for deterministic queue visibility timeouts.
	now func() time.Time
}

// fakeQueue stores active and archived messages for a single in-memory queue.
type fakeQueue struct {
	// messages holds active queue entries.
	messages []*fakeQueueMessage
	// archived holds archived message IDs.
	archived map[int64]bool
}

// fakeQueueMessage is an internal queue message record.
type fakeQueueMessage struct {
	// msgID is the unique message identifier.
	msgID int64
	// readCt counts how many times the message was read.
	readCt int64
	// enqueuedAt is the enqueue timestamp.
	enqueuedAt time.Time
	// vt is the visibility timeout timestamp.
	vt time.Time
	// message is the raw JSON payload.
	message json.RawMessage
}

// Option configures a fake [Server].
type Option func(*Server)

// WithManagementToken sets the expected Management API Bearer token.
func WithManagementToken(token string) Option {
	return func(s *Server) { s.managementToken = token }
}

// WithAPIKey sets the expected project apikey header for Queues and Functions.
func WithAPIKey(key string) Option {
	return func(s *Server) { s.apiKey = key }
}

// WithUserToken sets the expected user JWT in Authorization: Bearer for project
// endpoints.
func WithUserToken(jwt string) Option {
	return func(s *Server) { s.userToken = jwt }
}

// WithClock overrides the server clock used for queue visibility timeouts.
func WithClock(now func() time.Time) Option {
	return func(s *Server) {
		if now != nil {
			s.now = now
		}
	}
}

// NewServer starts a new in-memory fake Supabase [Server]. Call [Server.Close]
// when done.
func NewServer(opts ...Option) *Server {
	s := &Server{ //nolint:gosec // fake test server default credentials
		managementToken: "sbp_test_management_token",
		apiKey:          "sb_secret_test_project_key",
		projects:        make(map[string]supabase.ProjectWithDatabaseResponse),
		queues:          make(map[string]*fakeQueue),
		funcHandlers:    make(map[string]http.HandlerFunc),
		now:             time.Now,
	}
	for _, opt := range opts {
		if opt != nil {
			opt(s)
		}
	}
	s.srv = httptest.NewServer(http.HandlerFunc(s.serveHTTP))
	return s
}

// URL returns the base URL of the fake server.
func (s *Server) URL() string {
	return s.srv.URL
}

// Close shuts down the fake server.
func (s *Server) Close() {
	s.srv.Close()
}

// SeedProject inserts or updates a project in the fake Management API store.
func (s *Server) SeedProject(p supabase.ProjectWithDatabaseResponse) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.projects[p.ID] = p
}

// HandleFunction registers a handler for /functions/v1/{slug}.
func (s *Server) HandleFunction(slug string, h http.HandlerFunc) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.funcHandlers[slug] = h
}

// SetHandler installs a custom handler evaluated before built-in routes.
// Pass nil to clear it.
func (s *Server) SetHandler(h http.HandlerFunc) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.customHandler = h
}

// ManagementClient returns a [*supabase.ManagementClient] pointed at s.
func (s *Server) ManagementClient(opts ...supabase.ManagementOption) (*supabase.ManagementClient, error) {
	base := []supabase.ManagementOption{
		supabase.WithBaseURL(s.URL()),
		supabase.WithAccessToken(supabase.NewSecret(s.managementToken)),
	}
	return supabase.NewManagementClient(append(base, opts...)...)
}

// QueuesClient returns a [*supabase.QueuesClient] pointed at s.
func (s *Server) QueuesClient(opts ...supabase.ProjectOption) (*supabase.QueuesClient, error) {
	base := []supabase.ProjectOption{
		supabase.WithProjectURL(s.URL()),
		supabase.WithAPIKey(supabase.NewSecret(s.apiKey)),
	}
	if s.userToken != "" {
		base = append(base, supabase.WithUserToken(supabase.NewSecret(s.userToken)))
	}
	return supabase.NewQueuesClient(append(base, opts...)...)
}

// FunctionsClient returns a [*supabase.FunctionsClient] pointed at s.
func (s *Server) FunctionsClient(opts ...supabase.ProjectOption) (*supabase.FunctionsClient, error) {
	base := []supabase.ProjectOption{
		supabase.WithProjectURL(s.URL()),
		supabase.WithAPIKey(supabase.NewSecret(s.apiKey)),
	}
	if s.userToken != "" {
		base = append(base, supabase.WithUserToken(supabase.NewSecret(s.userToken)))
	}
	return supabase.NewFunctionsClient(append(base, opts...)...)
}

// serveHTTP dispatches incoming requests across the three fake API surfaces.
func (s *Server) serveHTTP(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	custom := s.customHandler
	s.mu.Unlock()
	if custom != nil {
		custom(w, r)
		return
	}

	switch {
	case strings.HasPrefix(r.URL.Path, "/v1/"):
		s.serveManagement(w, r)
	case strings.HasPrefix(r.URL.Path, "/rest/v1/rpc/"):
		s.serveQueues(w, r)
	case strings.HasPrefix(r.URL.Path, "/functions/v1/"):
		s.serveFunctions(w, r)
	default:
		writeJSONError(w, http.StatusNotFound, "not_found", "unknown route")
	}
}

// serveManagement handles strict Management API requests.
func (s *Server) serveManagement(w http.ResponseWriter, r *http.Request) {
	auth := r.Header.Get("Authorization")
	if auth != "Bearer "+s.managementToken {
		writeJSONError(w, http.StatusUnauthorized, "unauthorized", "invalid management token")
		return
	}
	if r.Header.Get("apikey") != "" {
		writeJSONError(w, http.StatusBadRequest, "bad_request", "project apikey header must not be sent to management api")
		return
	}

	switch {
	case r.Method == http.MethodGet && r.URL.Path == "/v1/projects":
		s.mu.Lock()
		list := make([]supabase.ProjectWithDatabaseResponse, 0, len(s.projects))
		for _, p := range s.projects {
			list = append(list, p)
		}
		s.mu.Unlock()
		writeJSON(w, http.StatusOK, list)
	case r.Method == http.MethodGet && strings.HasPrefix(r.URL.Path, "/v1/projects/") && strings.Count(r.URL.Path, "/") == 3:
		ref := strings.TrimPrefix(r.URL.Path, "/v1/projects/")
		s.mu.Lock()
		p, ok := s.projects[ref]
		s.mu.Unlock()
		if !ok {
			writeJSONError(w, http.StatusNotFound, "not_found", "project not found")
			return
		}
		writeJSON(w, http.StatusOK, p)
	case r.Method == http.MethodDelete && strings.HasPrefix(r.URL.Path, "/v1/projects/") && strings.Count(r.URL.Path, "/") == 3:
		ref := strings.TrimPrefix(r.URL.Path, "/v1/projects/")
		s.mu.Lock()
		p, ok := s.projects[ref]
		delete(s.projects, ref)
		s.mu.Unlock()
		if !ok {
			writeJSONError(w, http.StatusNotFound, "not_found", "project not found")
			return
		}
		writeJSON(w, http.StatusOK, supabase.ProjectRefResponse{Ref: p.ID, Name: p.Name})
	default:
		writeJSONError(w, http.StatusNotFound, "not_found", "management route not stubbed")
	}
}

// checkProjectAuth validates apikey and optional Authorization headers on
// project Data APIs (Queues and Edge Functions).
func (s *Server) checkProjectAuth(w http.ResponseWriter, r *http.Request) bool {
	if r.Header.Get("apikey") != s.apiKey {
		writeJSONError(w, http.StatusUnauthorized, "unauthorized", "invalid apikey")
		return false
	}
	auth := r.Header.Get("Authorization")
	if strings.HasPrefix(auth, "Bearer sb_secret_") || strings.HasPrefix(auth, "Bearer sb_publishable_") || strings.HasPrefix(auth, "Bearer sbp_") {
		writeJSONError(w, http.StatusUnauthorized, "unauthorized", "api keys and management tokens must not be sent in Authorization")
		return false
	}
	if s.userToken != "" && auth != "Bearer "+s.userToken {
		writeJSONError(w, http.StatusUnauthorized, "unauthorized", "invalid user token")
		return false
	}
	return true
}

// serveQueues implements strict pgmq_public RPC semantics in memory.
func (s *Server) serveQueues(w http.ResponseWriter, r *http.Request) {
	if !s.checkProjectAuth(w, r) {
		return
	}
	if r.Method != http.MethodPost {
		writeJSONError(w, http.StatusMethodNotAllowed, "method_not_allowed", "only POST is allowed")
		return
	}
	if r.Header.Get("Content-Profile") != "pgmq_public" || r.Header.Get("Accept-Profile") != "pgmq_public" {
		writeJSONError(w, http.StatusNotAcceptable, "PGRST106", "pgmq_public profile header required")
		return
	}

	fn := strings.TrimPrefix(r.URL.Path, "/rest/v1/rpc/")
	body, _ := io.ReadAll(r.Body)

	s.mu.Lock()
	defer s.mu.Unlock()
	now := s.now().UTC()

	switch fn {
	case "send":
		var req struct {
			QueueName    string          `json:"queue_name"`
			Message      json.RawMessage `json:"message"`
			SleepSeconds int             `json:"sleep_seconds"`
		}
		if err := json.Unmarshal(body, &req); err != nil || req.QueueName == "" {
			writeJSONError(w, http.StatusBadRequest, "PGRST102", "invalid send payload")
			return
		}
		q := s.getOrCreateQueue(req.QueueName)
		s.nextMsgID++
		id := s.nextMsgID
		q.messages = append(q.messages, &fakeQueueMessage{
			msgID:      id,
			enqueuedAt: now,
			vt:         now.Add(time.Duration(req.SleepSeconds) * time.Second),
			message:    req.Message,
		})
		writeJSON(w, http.StatusOK, id)
	case "send_batch":
		var req struct {
			QueueName    string            `json:"queue_name"`
			Messages     []json.RawMessage `json:"messages"`
			SleepSeconds int               `json:"sleep_seconds"`
		}
		if err := json.Unmarshal(body, &req); err != nil || req.QueueName == "" || len(req.Messages) == 0 {
			writeJSONError(w, http.StatusBadRequest, "PGRST102", "invalid send_batch payload")
			return
		}
		q := s.getOrCreateQueue(req.QueueName)
		ids := make([]int64, 0, len(req.Messages))
		for _, msg := range req.Messages {
			s.nextMsgID++
			id := s.nextMsgID
			q.messages = append(q.messages, &fakeQueueMessage{
				msgID:      id,
				enqueuedAt: now,
				vt:         now.Add(time.Duration(req.SleepSeconds) * time.Second),
				message:    msg,
			})
			ids = append(ids, id)
		}
		writeJSON(w, http.StatusOK, ids)
	case "read":
		var req struct {
			QueueName    string `json:"queue_name"`
			SleepSeconds int    `json:"sleep_seconds"`
			N            int    `json:"n"`
		}
		if err := json.Unmarshal(body, &req); err != nil || req.QueueName == "" || req.N < 1 {
			writeJSONError(w, http.StatusBadRequest, "PGRST102", "invalid read payload")
			return
		}
		q := s.getOrCreateQueue(req.QueueName)
		out := make([]supabase.QueueMessage[json.RawMessage], 0, req.N)
		for _, m := range q.messages {
			if len(out) >= req.N {
				break
			}
			if !m.vt.After(now) {
				m.readCt++
				m.vt = now.Add(time.Duration(req.SleepSeconds) * time.Second)
				out = append(out, supabase.QueueMessage[json.RawMessage]{
					MsgID:      m.msgID,
					ReadCt:     m.readCt,
					EnqueuedAt: m.enqueuedAt,
					VT:         m.vt,
					Message:    m.message,
				})
			}
		}
		writeJSON(w, http.StatusOK, out)
	case "pop":
		var req struct {
			QueueName string `json:"queue_name"`
		}
		if err := json.Unmarshal(body, &req); err != nil || req.QueueName == "" {
			writeJSONError(w, http.StatusBadRequest, "PGRST102", "invalid pop payload")
			return
		}
		q := s.getOrCreateQueue(req.QueueName)
		out := make([]supabase.QueueMessage[json.RawMessage], 0, 1)
		for i, m := range q.messages {
			if !m.vt.After(now) {
				m.readCt++
				out = append(out, supabase.QueueMessage[json.RawMessage]{
					MsgID:      m.msgID,
					ReadCt:     m.readCt,
					EnqueuedAt: m.enqueuedAt,
					VT:         m.vt,
					Message:    m.message,
				})
				q.messages = append(q.messages[:i], q.messages[i+1:]...)
				break
			}
		}
		writeJSON(w, http.StatusOK, out)
	case "archive":
		var req struct {
			QueueName string `json:"queue_name"`
			MessageID int64  `json:"message_id"`
		}
		if err := json.Unmarshal(body, &req); err != nil || req.QueueName == "" {
			writeJSONError(w, http.StatusBadRequest, "PGRST102", "invalid archive payload")
			return
		}
		q := s.getOrCreateQueue(req.QueueName)
		found := false
		for i, m := range q.messages {
			if m.msgID == req.MessageID {
				q.messages = append(q.messages[:i], q.messages[i+1:]...)
				q.archived[m.msgID] = true
				found = true
				break
			}
		}
		writeJSON(w, http.StatusOK, found)
	case "delete":
		var req struct {
			QueueName string `json:"queue_name"`
			MessageID int64  `json:"message_id"`
		}
		if err := json.Unmarshal(body, &req); err != nil || req.QueueName == "" {
			writeJSONError(w, http.StatusBadRequest, "PGRST102", "invalid delete payload")
			return
		}
		q := s.getOrCreateQueue(req.QueueName)
		found := false
		for i, m := range q.messages {
			if m.msgID == req.MessageID {
				q.messages = append(q.messages[:i], q.messages[i+1:]...)
				found = true
				break
			}
		}
		writeJSON(w, http.StatusOK, found)
	default:
		writeJSONError(w, http.StatusNotFound, "PGRST202", fmt.Sprintf("unknown rpc function %q", fn))
	}
}

// getOrCreateQueue returns the named fakeQueue, creating it if absent.
func (s *Server) getOrCreateQueue(name string) *fakeQueue {
	q, ok := s.queues[name]
	if !ok {
		q = &fakeQueue{archived: make(map[int64]bool)}
		s.queues[name] = q
	}
	return q
}

// serveFunctions dispatches Edge Function invocations to registered handlers.
func (s *Server) serveFunctions(w http.ResponseWriter, r *http.Request) {
	if !s.checkProjectAuth(w, r) {
		return
	}
	slug := strings.TrimPrefix(r.URL.Path, "/functions/v1/")
	s.mu.Lock()
	h, ok := s.funcHandlers[slug]
	s.mu.Unlock()
	if !ok {
		writeJSONError(w, http.StatusNotFound, "NOT_FOUND", "edge function not found")
		return
	}
	h(w, r)
}

// writeJSON encodes v as JSON with the given HTTP status code.
func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

// writeJSONError writes a JSON error payload with code and message.
func writeJSONError(w http.ResponseWriter, status int, code, msg string) {
	writeJSON(w, status, map[string]string{
		"code":    code,
		"message": msg,
	})
}
