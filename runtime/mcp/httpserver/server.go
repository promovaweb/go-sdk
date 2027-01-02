package httpserver

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"sync"
	"time"

	mcpauth "github.com/modelcontextprotocol/go-sdk/auth"
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/modelcontextprotocol/go-sdk/oauthex"
	sdkmcp "github.com/promovaweb/go-sdk/runtime/mcp"
	"github.com/promovaweb/go-sdk/runtime/mcp/auth"
	"github.com/promovaweb/go-sdk/runtime/mcp/auth/oauth"
	"github.com/promovaweb/go-sdk/core/tenant"
)

const (
	// mcpSessionHeader is the MCP Streamable HTTP session identifier header.
	mcpSessionHeader = "Mcp-Session-Id"
	// defaultSessionTimeout is the default idle expiration for MCP HTTP sessions.
	defaultSessionTimeout = 30 * time.Minute
	// defaultMaxSessions caps how many active MCP HTTP session bindings are kept in memory.
	defaultMaxSessions = 4096
)

// sessionBinding ties an MCP HTTP session to the exact caller identity triplet
// (subject, clientID, auth method) and tracks its last activity time.
type sessionBinding struct {
	// subject is the owning authenticated user subject.
	subject string
	// clientID is the OAuth client or API key identifier that opened the session.
	clientID string
	// method is the authentication method used to open the session.
	method auth.Method
	// lastSeen is the last UTC timestamp when this session was accessed.
	lastSeen time.Time
}

// Config configures the mandatory-auth Streamable HTTP MCP handler.
type Config struct {
	// PublicURL is the fixed public base URL of this server (HTTPS required except loopback).
	PublicURL string
	// MCPPath is the Streamable HTTP endpoint path (default "/mcp").
	MCPPath string
	// OAuthServer optionally provides the embedded OAuth 2.1 authorization server (Modes 1 and 2).
	OAuthServer *oauth.Server
	// ExternalVerifier optionally validates Bearer tokens from an external OAuth/OIDC provider (Mode 3).
	ExternalVerifier auth.TokenVerifier
	// ExternalIssuer is the external authorization server issuer URL advertised in RFC 9728 metadata (Mode 3).
	ExternalIssuer string
	// EnableAPIKeys enables optional header-based API key authentication (disabled by default).
	EnableAPIKeys bool
	// APIKeyValidator validates header-based API keys when EnableAPIKeys is true.
	APIKeyValidator auth.APIKeyValidator
	// AllowedOrigins lists additional browser origins allowed to call the MCP endpoint.
	AllowedOrigins []string
	// SessionTimeout sets the idle expiration for MCP HTTP sessions (default 30 minutes).
	SessionTimeout time.Duration
	// MaxSessions caps tracked MCP HTTP session bindings in memory (default 4096).
	MaxSessions int
	// Stateless configures Streamable HTTP to run without server-side MCP sessions.
	Stateless bool
	// JSONResponse returns application/json instead of SSE streams when true.
	JSONResponse bool
	// TenantExtractor optionally extracts and validates a tenant ID from each MCP HTTP request.
	// If nil, any tenant already present in r.Context() (for example from tenant.Middleware) is preserved.
	TenantExtractor tenant.Extractor
	// RequireTenant rejects MCP HTTP requests that do not carry a valid tenant ID with HTTP 400.
	RequireTenant bool
	// Middleware optionally wraps the authenticated MCP handler in order (first is outermost).
	// Middleware runs after authentication, identity.Actor enrichment, and tenant validation.
	Middleware []func(http.Handler) http.Handler
	// OnSessionStart is optionally invoked when a new MCP HTTP session is bound to a caller.
	OnSessionStart func(ctx context.Context, sessionID string, id auth.Identity)
	// OnSessionEnd is optionally invoked when an MCP HTTP session is explicitly closed via DELETE.
	OnSessionEnd func(ctx context.Context, sessionID string)
	// Now overrides the UTC clock for deterministic tests.
	Now func() time.Time
}

// Handler serves MCP Streamable HTTP and OAuth discovery/authorization endpoints
// with mandatory authentication, strict CORS, and per-(subject, client, method)
// MCP session isolation.
type Handler struct {
	// publicURL is the normalized fixed base URL.
	publicURL string
	// expectedHost is the lowercase host:port (or host) parsed from PublicURL.
	expectedHost string
	// mcpPath is the normalized MCP endpoint path.
	mcpPath string
	// oauthServer handles embedded OAuth 2.1 endpoints when configured.
	oauthServer *oauth.Server
	// tokenVerifier validates OAuth 2.1 Bearer tokens.
	tokenVerifier auth.TokenVerifier
	// externalMetadata holds RFC 9728 metadata when running in external issuer mode.
	externalMetadata *oauthex.ProtectedResourceMetadata
	// enableAPIKeys controls whether header-based API keys are accepted.
	enableAPIKeys bool
	// apiKeyValidator validates header-based API keys.
	apiKeyValidator auth.APIKeyValidator
	// allowedOrigins holds explicitly allowed browser Origin values.
	allowedOrigins map[string]bool
	// streamHandler is the official MCP StreamableHTTPHandler.
	streamHandler http.Handler
	// tenantExtractor optionally resolves a tenant ID from incoming HTTP requests.
	tenantExtractor tenant.Extractor
	// requireTenant enforces fail-closed tenant presence on MCP HTTP requests.
	requireTenant bool
	// onSessionStart optionally observes newly bound MCP HTTP sessions.
	onSessionStart func(ctx context.Context, sessionID string, id auth.Identity)
	// onSessionEnd optionally observes closed MCP HTTP sessions.
	onSessionEnd func(ctx context.Context, sessionID string)
	// sessionTimeout is the idle timeout for tracked sessions.
	sessionTimeout time.Duration
	// maxSessions caps tracked sessions in memory.
	maxSessions int
	// now returns the current UTC time.
	now func() time.Time
	// sessionMu guards sessions.
	sessionMu sync.Mutex
	// sessions maps Mcp-Session-Id to its sessionBinding.
	sessions map[string]sessionBinding
}

// New validates cfg and builds a mandatory-auth Streamable HTTP Handler for srv.
//
// Either cfg.OAuthServer (Modes 1/2) or cfg.ExternalVerifier + cfg.ExternalIssuer
// (Mode 3) MUST be provided. There is no unauthenticated HTTP mode.
func New(srv *sdkmcp.Server, cfg Config) (*Handler, error) {
	if srv == nil {
		return nil, errors.New("httpserver: server must not be nil")
	}
	pubURL, parsed, err := oauth.ValidatePublicURL(cfg.PublicURL)
	if err != nil {
		return nil, err
	}
	mcpPath := strings.TrimSpace(cfg.MCPPath)
	if mcpPath == "" {
		mcpPath = "/mcp"
	}
	if !strings.HasPrefix(mcpPath, "/") {
		mcpPath = "/" + mcpPath
	}
	mcpPath = strings.TrimRight(mcpPath, "/")
	if mcpPath == "" {
		mcpPath = "/mcp"
	}

	var verifier auth.TokenVerifier
	var extMeta *oauthex.ProtectedResourceMetadata
	switch {
	case cfg.OAuthServer != nil:
		verifier = cfg.OAuthServer
	case cfg.ExternalVerifier != nil:
		if strings.TrimSpace(cfg.ExternalIssuer) == "" {
			return nil, errors.New("httpserver: ExternalIssuer is required when using ExternalVerifier")
		}
		verifier = cfg.ExternalVerifier
		extMeta = &oauthex.ProtectedResourceMetadata{
			Resource:               pubURL + mcpPath,
			AuthorizationServers:   []string{strings.TrimRight(strings.TrimSpace(cfg.ExternalIssuer), "/")},
			ScopesSupported:        []string{auth.ScopeRead, auth.ScopeWrite, auth.ScopeBulkWrite, auth.ScopeDelete, auth.ScopeBulkDelete},
			BearerMethodsSupported: []string{"header"},
		}
	default:
		return nil, errors.New("httpserver: OAuth authentication is mandatory (set OAuthServer or ExternalVerifier)")
	}

	if cfg.EnableAPIKeys && cfg.APIKeyValidator == nil {
		return nil, errors.New("httpserver: APIKeyValidator is required when EnableAPIKeys is true")
	}

	sessionTimeout := cfg.SessionTimeout
	if sessionTimeout <= 0 {
		sessionTimeout = defaultSessionTimeout
	}
	maxSessions := cfg.MaxSessions
	if maxSessions <= 0 {
		maxSessions = defaultMaxSessions
	}
	nowFn := cfg.Now
	if nowFn == nil {
		nowFn = func() time.Time { return time.Now().UTC() }
	}

	allowedOrigins := map[string]bool{
		strings.ToLower(parsed.Scheme) + "://" + strings.ToLower(parsed.Host): true,
	}
	for _, orig := range cfg.AllowedOrigins {
		if clean := strings.ToLower(strings.TrimRight(strings.TrimSpace(orig), "/")); clean != "" {
			allowedOrigins[clean] = true
		}
	}

	baseStream := mcp.NewStreamableHTTPHandler(
		func(_ *http.Request) *mcp.Server { return srv.MCPServer() },
		&mcp.StreamableHTTPOptions{
			Stateless:      cfg.Stateless,
			JSONResponse:   cfg.JSONResponse,
			SessionTimeout: sessionTimeout,
		},
	)
	// Attach per-request TokenInfo via the official SDK middleware so every
	// JSON-RPC call inside a persistent MCP session receives the current HTTP
	// request's identity and scopes in RequestExtra.TokenInfo (never frozen at initialize).
	streamHandler := mcpauth.RequireBearerToken(tokenInfoFromIdentityCtx, nil)(baseStream)
	for i := len(cfg.Middleware) - 1; i >= 0; i-- {
		if cfg.Middleware[i] != nil {
			streamHandler = cfg.Middleware[i](streamHandler)
		}
	}

	return &Handler{
		publicURL:        pubURL,
		expectedHost:     strings.ToLower(parsed.Host),
		mcpPath:          mcpPath,
		oauthServer:      cfg.OAuthServer,
		tokenVerifier:    verifier,
		externalMetadata: extMeta,
		enableAPIKeys:    cfg.EnableAPIKeys,
		apiKeyValidator:  cfg.APIKeyValidator,
		allowedOrigins:   allowedOrigins,
		streamHandler:    streamHandler,
		tenantExtractor:  cfg.TenantExtractor,
		requireTenant:    cfg.RequireTenant,
		onSessionStart:   cfg.OnSessionStart,
		onSessionEnd:     cfg.OnSessionEnd,
		sessionTimeout:   sessionTimeout,
		maxSessions:      maxSessions,
		now:              nowFn,
		sessions:         make(map[string]sessionBinding),
	}, nil
}

// tokenInfoFromIdentityCtx converts the authenticated auth.Identity already
// verified on the current HTTP request into an official MCP SDK TokenInfo so
// StreamableHTTPHandler populates RequestExtra.TokenInfo on every JSON-RPC call.
func tokenInfoFromIdentityCtx(ctx context.Context, _ string, _ *http.Request) (*mcpauth.TokenInfo, error) {
	id, ok := auth.IdentityFromContext(ctx)
	if !ok {
		return nil, mcpauth.ErrInvalidToken
	}
	exp := id.ExpiresAt
	if exp.IsZero() || !exp.After(time.Now()) {
		exp = time.Now().Add(time.Hour)
	}
	return &mcpauth.TokenInfo{
		UserID:     id.Subject,
		Scopes:     slices.Clone(id.Scopes),
		Expiration: exp,
		Extra: map[string]any{
			"sdkmcp_identity": id,
			"client_id":       id.ClientID,
			"method":          string(id.Method),
			"tenant_id":       id.TenantID,
		},
	}, nil
}

// MCPPath returns the normalized Streamable HTTP MCP endpoint path (default "/mcp").
func (h *Handler) MCPPath() string {
	return h.mcpPath
}

// MCPHandler returns an http.Handler serving only the authenticated MCP
// Streamable HTTP endpoint (with Host validation, strict CORS, mandatory auth,
// tenant/identity propagation, session isolation, and configured Middleware).
// Use this to mount the MCP endpoint on any existing net/http router.
func (h *Handler) MCPHandler() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !h.validHost(r.Host) {
			writeJSONError(w, http.StatusMisdirectedRequest, "invalid_host", "The Host header does not match the configured PublicURL.")
			return
		}
		h.serveMCP(w, r)
	})
}

// OAuthHandler returns an http.Handler serving the OAuth 2.1 authorization and
// RFC 9728 / RFC 8414 discovery endpoints (or external protected resource
// metadata in Mode 3), with Host validation.
func (h *Handler) OAuthHandler() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !h.validHost(r.Host) {
			writeJSONError(w, http.StatusMisdirectedRequest, "invalid_host", "The Host header does not match the configured PublicURL.")
			return
		}
		if h.oauthServer != nil {
			if h.oauthServer.ServeHTTP(w, r) {
				return
			}
		} else if h.handleExternalProtectedResource(w, r) {
			return
		}
		writeJSONError(w, http.StatusNotFound, "not_found", "Endpoint not found.")
	})
}

// RegisterRoutes mounts all MCP and OAuth discovery/authorization endpoints
// onto mux so Handler integrates cleanly into an existing http.ServeMux.
func (h *Handler) RegisterRoutes(mux *http.ServeMux) {
	if mux == nil {
		return
	}
	oauthHandler := h.OAuthHandler()
	mux.Handle("/.well-known/oauth-protected-resource", oauthHandler)
	mux.Handle("/.well-known/oauth-protected-resource"+h.mcpPath, oauthHandler)
	mux.Handle(h.mcpPath+"/.well-known/oauth-protected-resource", oauthHandler)
	if h.oauthServer != nil {
		mux.Handle("/.well-known/oauth-authorization-server", oauthHandler)
		mux.Handle("/.well-known/openid-configuration", oauthHandler)
		mux.Handle("/oauth/register", oauthHandler)
		mux.Handle("/oauth/authorize", oauthHandler)
		mux.Handle("/oauth/login", oauthHandler)
		mux.Handle("/oauth/consent", oauthHandler)
		mux.Handle("/oauth/token", oauthHandler)
		mux.Handle("/oauth/revoke", oauthHandler)
	}
	mux.Handle(h.mcpPath, h.MCPHandler())
}

// ServeHTTP enforces Host validation, dispatches OAuth endpoints, enforces
// strict CORS and mandatory Bearer/API-key authentication, binds MCP sessions
// to (subject, clientID, method) before headers leave, and delegates to Streamable HTTP.
func (h *Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if !h.validHost(r.Host) {
		writeJSONError(w, http.StatusMisdirectedRequest, "invalid_host", "The Host header does not match the configured PublicURL.")
		return
	}

	if h.oauthServer != nil {
		if h.oauthServer.ServeHTTP(w, r) {
			return
		}
	} else if h.handleExternalProtectedResource(w, r) {
		return
	}

	if r.URL.Path != h.mcpPath {
		writeJSONError(w, http.StatusNotFound, "not_found", "Endpoint not found.")
		return
	}

	h.serveMCP(w, r)
}

// serveMCP handles CORS, auth, tenant/identity enrichment, session binding,
// and Streamable HTTP dispatch for the MCP endpoint.
func (h *Handler) serveMCP(w http.ResponseWriter, r *http.Request) {
	w.Header().Add("Vary", "Origin")
	origin, originOK := h.checkOrigin(r)
	if !originOK {
		writeJSONError(w, http.StatusForbidden, "invalid_origin", "The Origin header is not allowed.")
		return
	}
	if origin != "" {
		w.Header().Set("Access-Control-Allow-Origin", origin)
		w.Header().Set("Access-Control-Expose-Headers", "Mcp-Session-Id, WWW-Authenticate")
	}

	if r.Method == http.MethodOptions {
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Authorization, Content-Type, Mcp-Session-Id, Mcp-Protocol-Version, X-Tenant-ID")
		w.WriteHeader(http.StatusNoContent)
		return
	}

	// Keys or tokens in the URL query string are strictly refused.
	if hasQueryCredential(r.URL) {
		h.writeUnauthorized(w, true)
		return
	}

	id, hadCredential, ok := h.authenticateRequest(r)
	if !ok {
		h.writeUnauthorized(w, hadCredential)
		return
	}

	// If the caller holds valid credentials with no effective scopes at all,
	// return 403 insufficient_scope per the MCP authorization specification.
	if len(id.Scopes) == 0 {
		h.writeInsufficientScope(w, auth.ScopeRead)
		return
	}

	// Resolve optional or required tenant ID from TenantExtractor or outer context.
	ctx := r.Context()
	if h.tenantExtractor != nil {
		tid, err := h.tenantExtractor(r)
		if err != nil {
			if !errors.Is(err, tenant.ErrMissingTenant) {
				writeJSONError(w, http.StatusBadRequest, "invalid_tenant", err.Error())
				return
			}
			if h.requireTenant {
				if existing, ok := tenant.FromContext(ctx); ok {
					id.TenantID = existing
				} else {
					writeJSONError(w, http.StatusBadRequest, "missing_tenant", err.Error())
					return
				}
			}
		} else {
			derived, err := tenant.WithTenant(ctx, tid)
			if err != nil {
				writeJSONError(w, http.StatusBadRequest, "invalid_tenant", err.Error())
				return
			}
			ctx = derived
			id.TenantID = tid
		}
	} else if existing, ok := tenant.FromContext(ctx); ok {
		id.TenantID = existing
	} else if h.requireTenant && strings.TrimSpace(id.TenantID) == "" {
		writeJSONError(w, http.StatusBadRequest, "missing_tenant", tenant.ErrMissingTenant.Error())
		return
	}

	// Enforce Mcp-Session-Id binding to (subject, clientID, method) and idle expiry.
	sessionID := strings.TrimSpace(r.Header.Get(mcpSessionHeader))
	if sessionID != "" {
		if !h.checkSessionOwnership(sessionID, id) {
			writeJSONError(w, http.StatusForbidden, "forbidden_session", "This MCP session is not valid for this caller.")
			return
		}
	}

	ctx = auth.EnrichContext(ctx, id)
	ctx = sdkmcp.ContextWithTransport(ctx, "http")
	authedReq := r.WithContext(ctx)

	recWriter := &sessionCaptureWriter{
		ResponseWriter: w,
		onWriteHeader: func(hdr http.Header) {
			if sessionID != "" {
				return
			}
			if createdID := strings.TrimSpace(hdr.Get(mcpSessionHeader)); createdID != "" {
				h.bindSession(createdID, id)
				if h.onSessionStart != nil {
					h.onSessionStart(ctx, createdID, id)
				}
			}
		},
	}
	h.streamHandler.ServeHTTP(recWriter, authedReq)

	if r.Method == http.MethodDelete && sessionID != "" {
		h.unbindSession(sessionID)
		if h.onSessionEnd != nil {
			h.onSessionEnd(ctx, sessionID)
		}
	}
}

// handleExternalProtectedResource serves RFC 9728 metadata in external issuer mode.
func (h *Handler) handleExternalProtectedResource(w http.ResponseWriter, r *http.Request) bool {
	p := r.URL.Path
	if p != "/.well-known/oauth-protected-resource" &&
		p != "/.well-known/oauth-protected-resource"+h.mcpPath &&
		p != h.mcpPath+"/.well-known/oauth-protected-resource" {
		return false
	}
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(h.externalMetadata)
	return true
}

// authenticateRequest validates the Authorization Bearer header against the
// OAuth TokenVerifier or, when explicitly enabled, the APIKeyValidator.
// hadCredential reports whether the request presented any Authorization header.
func (h *Handler) authenticateRequest(r *http.Request) (id auth.Identity, hadCredential bool, ok bool) {
	vals := r.Header.Values("Authorization")
	if len(vals) == 0 {
		return auth.Identity{}, false, false
	}
	if len(vals) != 1 {
		return auth.Identity{}, true, false
	}
	raw := strings.TrimSpace(vals[0])
	if len(raw) <= 7 || !strings.EqualFold(raw[:7], "Bearer ") {
		return auth.Identity{}, true, false
	}
	token := strings.TrimSpace(raw[7:])

	if strings.HasPrefix(token, auth.APIKeyPrefix) {
		if !h.enableAPIKeys {
			return auth.Identity{}, true, false
		}
		authed, err := h.apiKeyValidator.ValidateAPIKey(r.Context(), token)
		if err != nil {
			return auth.Identity{}, true, false
		}
		return authed, true, true
	}

	authed, err := h.tokenVerifier.VerifyToken(r.Context(), token)
	if err != nil {
		return auth.Identity{}, true, false
	}
	return authed, true, true
}

// validHost checks that the request Host matches the fixed PublicURL host.
func (h *Handler) validHost(host string) bool {
	return strings.EqualFold(strings.TrimSpace(host), h.expectedHost)
}

// checkOrigin validates the Origin header when present. Returns the normalized
// allowed origin (or "" if no Origin header was sent) and whether it is allowed.
func (h *Handler) checkOrigin(r *http.Request) (string, bool) {
	origins := r.Header.Values("Origin")
	if len(origins) == 0 {
		return "", true
	}
	if len(origins) > 1 {
		return "", false
	}
	raw := strings.TrimRight(strings.TrimSpace(origins[0]), "/")
	if !h.allowedOrigins[strings.ToLower(raw)] {
		return "", false
	}
	return raw, true
}

// writeUnauthorized writes a 401 Unauthorized response with RFC 9728 WWW-Authenticate.
// When hadCredential is false, it omits error="invalid_token" and advertises scope="read".
func (h *Handler) writeUnauthorized(w http.ResponseWriter, hadCredential bool) {
	metaURL := h.publicURL + "/.well-known/oauth-protected-resource" + h.mcpPath
	if hadCredential {
		w.Header().Set("WWW-Authenticate", fmt.Sprintf(`Bearer resource_metadata="%s", error="invalid_token"`, metaURL))
	} else {
		w.Header().Set("WWW-Authenticate", fmt.Sprintf(`Bearer resource_metadata="%s", scope="read"`, metaURL))
	}
	writeJSONError(w, http.StatusUnauthorized, "unauthorized", "Authenticate with OAuth 2.1 before accessing this MCP server.")
}

// writeInsufficientScope writes a 403 Forbidden response with RFC 6750 / MCP
// insufficient_scope challenge so the client can request step-up authorization.
func (h *Handler) writeInsufficientScope(w http.ResponseWriter, requiredScope string) {
	metaURL := h.publicURL + "/.well-known/oauth-protected-resource" + h.mcpPath
	w.Header().Set("WWW-Authenticate", fmt.Sprintf(`Bearer error="insufficient_scope", scope="%s", resource_metadata="%s"`, requiredScope, metaURL))
	writeJSONError(w, http.StatusForbidden, "insufficient_scope", "The presented credential does not grant the required scope.")
}

// bindSession records sessionID bound to (subject, clientID, method), pruning
// idle sessions and evicting the least recently used session if at capacity.
func (h *Handler) bindSession(sessionID string, id auth.Identity) {
	now := h.now()
	h.sessionMu.Lock()
	defer h.sessionMu.Unlock()
	h.pruneSessionsLocked(now)
	if len(h.sessions) >= h.maxSessions {
		h.evictOldestSessionLocked()
	}
	h.sessions[sessionID] = sessionBinding{
		subject:  id.Subject,
		clientID: id.ClientID,
		method:   id.Method,
		lastSeen: now,
	}
}

// checkSessionOwnership verifies that sessionID belongs to (subject, clientID, method)
// and has not expired due to inactivity. Unknown sessions pass through to the
// underlying StreamableHTTPHandler so it returns its standard 404/session-expired error.
func (h *Handler) checkSessionOwnership(sessionID string, id auth.Identity) bool {
	now := h.now()
	h.sessionMu.Lock()
	defer h.sessionMu.Unlock()
	h.pruneSessionsLocked(now)
	b, exists := h.sessions[sessionID]
	if !exists {
		return true
	}
	if b.subject != id.Subject || b.clientID != id.ClientID || b.method != id.Method {
		return false
	}
	b.lastSeen = now
	h.sessions[sessionID] = b
	return true
}

// unbindSession removes sessionID from the ownership table.
func (h *Handler) unbindSession(sessionID string) {
	h.sessionMu.Lock()
	defer h.sessionMu.Unlock()
	delete(h.sessions, sessionID)
}

// pruneSessionsLocked removes sessions idle longer than h.sessionTimeout while h.sessionMu is held.
func (h *Handler) pruneSessionsLocked(now time.Time) {
	cutoff := now.Add(-h.sessionTimeout)
	for id, b := range h.sessions {
		if !b.lastSeen.After(cutoff) {
			delete(h.sessions, id)
		}
	}
}

// evictOldestSessionLocked deletes the least recently seen session while h.sessionMu is held.
func (h *Handler) evictOldestSessionLocked() {
	var oldestID string
	var oldestTime time.Time
	first := true
	for id, b := range h.sessions {
		if first || b.lastSeen.Before(oldestTime) {
			oldestID = id
			oldestTime = b.lastSeen
			first = false
		}
	}
	delete(h.sessions, oldestID)
}

// hasQueryCredential detects credentials passed in URL query parameters.
func hasQueryCredential(u *url.URL) bool {
	if u == nil || u.RawQuery == "" {
		return false
	}
	for k, vals := range u.Query() {
		lk := strings.ToLower(k)
		if lk == "key" || lk == "api_key" || lk == "token" || lk == "access_token" || lk == "authorization" {
			return true
		}
		for _, v := range vals {
			if strings.HasPrefix(strings.TrimSpace(v), auth.APIKeyPrefix) {
				return true
			}
		}
	}
	return false
}

// writeJSONError writes a JSON error response with Cache-Control: no-store.
func writeJSONError(w http.ResponseWriter, status int, code, message string) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]string{
		"error":             code,
		"error_description": message,
	})
}

// sessionCaptureWriter wraps http.ResponseWriter to record Mcp-Session-Id
// before headers leave the server while preserving http.Flusher and Unwrap.
type sessionCaptureWriter struct {
	// ResponseWriter is the underlying response writer.
	http.ResponseWriter
	// onWriteHeader runs once right before headers are committed to the wire.
	onWriteHeader func(http.Header)
	// wroteHeader ensures onWriteHeader runs at most once.
	wroteHeader bool
}

// WriteHeader invokes onWriteHeader before committing the status code and headers.
func (w *sessionCaptureWriter) WriteHeader(status int) {
	if !w.wroteHeader {
		w.wroteHeader = true
		if w.onWriteHeader != nil {
			w.onWriteHeader(w.Header())
		}
	}
	w.ResponseWriter.WriteHeader(status)
}

// Write commits headers via WriteHeader on first write, then delegates to ResponseWriter.
func (w *sessionCaptureWriter) Write(p []byte) (int, error) {
	if !w.wroteHeader {
		w.WriteHeader(http.StatusOK)
	}
	return w.ResponseWriter.Write(p)
}

// Flush forwards flushing to the underlying writer when it implements http.Flusher.
func (w *sessionCaptureWriter) Flush() {
	if flusher, ok := w.ResponseWriter.(http.Flusher); ok {
		flusher.Flush()
	}
}

// Unwrap returns the underlying http.ResponseWriter for http.ResponseController compatibility.
func (w *sessionCaptureWriter) Unwrap() http.ResponseWriter {
	return w.ResponseWriter
}
