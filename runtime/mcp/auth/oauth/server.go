package oauth

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/modelcontextprotocol/go-sdk/oauthex"
	"github.com/promovaweb/go-sdk/core/identity"
	sdkmcp "github.com/promovaweb/go-sdk/runtime/mcp"
	"github.com/promovaweb/go-sdk/runtime/mcp/auth"
)

const (
	// defaultAccessTokenTTL is the lifetime of an issued OAuth 2.1 access token.
	defaultAccessTokenTTL = time.Hour
	// defaultRefreshTokenTTL is the lifetime of an issued OAuth 2.1 refresh token.
	defaultRefreshTokenTTL = 30 * 24 * time.Hour
	// defaultMaxGrantLifetime is the absolute maximum lifetime of a grant across refreshes.
	defaultMaxGrantLifetime = 90 * 24 * time.Hour
	// defaultAuthCodeTTL is the lifetime of a single-use authorization code.
	defaultAuthCodeTTL = 60 * time.Second
	// defaultPendingTTL is the lifetime of a pending browser login/consent request.
	defaultPendingTTL = 10 * time.Minute
	// defaultSessionTTL is the lifetime of an embedded browser login session cookie.
	defaultSessionTTL = 12 * time.Hour
	// defaultMaxPendingAuthRequests caps pending login/consent requests in memory.
	defaultMaxPendingAuthRequests = 1000
	// defaultMaxRegisteredClients caps active dynamically registered clients.
	defaultMaxRegisteredClients = 500
	// defaultUnusedClientTTL expires dynamically registered clients that are never used.
	defaultUnusedClientTTL = 24 * time.Hour
	// defaultMaxConcurrentLogins bounds simultaneous Argon2id password checks (~64 MiB each).
	defaultMaxConcurrentLogins = 4
	// defaultLoginConcurrencyWait is how long a login waits for an Argon2id slot before returning 503.
	defaultLoginConcurrencyWait = 500 * time.Millisecond
	// defaultUserGlobalLoginLimit caps failed logins per username across all IPs in 15 minutes.
	defaultUserGlobalLoginLimit = 50
	// defaultTokenRateLimit caps /oauth/token calls per IP per minute.
	defaultTokenRateLimit = 60
	// defaultRevokeRateLimit caps /oauth/revoke calls per IP per minute.
	defaultRevokeRateLimit = 60
	// sessionCookieName is the name of the embedded OAuth login session cookie.
	sessionCookieName = "mcp_oauth_session"
	// flowCookieName binds a pending authorization request to the browser that started it.
	flowCookieName = "mcp_oauth_flow"
	// maxRegisterBodyBytes caps DCR JSON request bodies (16 KiB).
	maxRegisterBodyBytes = 16 * 1024
	// maxFormBodyBytes caps form-encoded bodies on /oauth/login, /consent, /token, /revoke (16 KiB).
	maxFormBodyBytes = 16 * 1024
)

// Authenticator integrates an existing host application's user login session
// into the OAuth 2.1 authorization flow (Mode 2).
//
// When Authenticate returns ok=true, the user proceeds directly to consent.
// When ok=false, the server redirects to loginRedirectURL (if non-empty) or
// returns 401 Unauthorized without falling back to the embedded password screen.
type Authenticator interface {
	// Authenticate resolves the logged-in user from the incoming HTTP request.
	Authenticate(r *http.Request) (subject, username string, ok bool, loginRedirectURL string)
}

// AuthenticatorFunc adapts a function into an Authenticator.
type AuthenticatorFunc func(r *http.Request) (subject, username string, ok bool, loginRedirectURL string)

// Authenticate calls f(r).
func (f AuthenticatorFunc) Authenticate(r *http.Request) (string, string, bool, string) {
	return f(r)
}

// ActorAuthenticator returns an Authenticator that bridges an authenticated
// go-sdk identity.Actor already attached to r.Context() (for example by a host
// application's session middleware in Termfy or Laravel Go) into OAuth Mode 2.
// When no authenticated actor is present, it redirects to loginRedirectURL (or
// returns 401 when loginRedirectURL is empty).
func ActorAuthenticator(loginRedirectURL string) Authenticator {
	return AuthenticatorFunc(func(r *http.Request) (string, string, bool, string) {
		actor, ok := identity.FromContext(r.Context())
		if !ok || !actor.IsAuthenticated() {
			return "", "", false, loginRedirectURL
		}
		display := strings.TrimSpace(actor.Name)
		if display == "" {
			display = strings.TrimSpace(actor.Email)
		}
		if display == "" {
			display = actor.ID
		}
		return actor.ID, display, true, ""
	})
}

// SessionHooks provides optional lifecycle callbacks for OAuth grants and
// sessions so host applications can audit or synchronize token state.
type SessionHooks struct {
	// OnGrantIssued is called after a new OAuth authorization grant is persisted.
	OnGrantIssued func(ctx context.Context, grant auth.GrantRecord)
	// OnGrantRevoked is called after an OAuth grant is revoked via /oauth/revoke.
	OnGrantRevoked func(ctx context.Context, grantID string)
}

// Config configures the embedded OAuth 2.1 Authorization Server.
type Config struct {
	// PublicURL is the fixed public base URL of this server (HTTPS required except loopback).
	PublicURL string
	// MCPPath is the protected MCP endpoint path (default "/mcp").
	MCPPath string
	// Store persists users, browser sessions, clients, authorization codes, and grants.
	Store auth.Store
	// ServerPermissions optionally restricts advertised and grantable scopes to
	// only the capabilities enabled on the MCP server.
	ServerPermissions *sdkmcp.Permissions
	// Branding customizes the embedded HTML login and consent screens.
	Branding sdkmcp.Branding
	// Texts customizes the UI labels (defaults to Portuguese).
	Texts Texts
	// Authenticator optionally bridges the host application's login session (Mode 2).
	Authenticator Authenticator
	// SessionHooks optionally observes OAuth grant issuance and revocation events.
	SessionHooks *SessionHooks
	// CIMD optionally overrides the Client ID Metadata Document resolver.
	CIMD *CIMDResolver
	// TrustedProxies lists proxy CIDR prefixes allowed to supply X-Forwarded-For for rate limiting.
	TrustedProxies []netip.Prefix
	// AccessTokenTTL overrides the default 1-hour access token lifetime.
	AccessTokenTTL time.Duration
	// RefreshTokenTTL overrides the default 30-day refresh token lifetime.
	RefreshTokenTTL time.Duration
	// MaxGrantLifetime overrides the default 90-day absolute grant lifetime across refreshes.
	MaxGrantLifetime time.Duration
	// AuthCodeTTL overrides the default 60-second authorization code lifetime.
	AuthCodeTTL time.Duration
	// MaxPendingRequests overrides the maximum simultaneous pending authorize requests (default 1000).
	MaxPendingRequests int
	// MaxRegisteredClients overrides the maximum dynamically registered clients (default 500).
	MaxRegisteredClients int
	// UnusedClientTTL overrides how long an unused dynamic client is kept (default 24 hours).
	UnusedClientTTL time.Duration
	// AuthorizeLimiter overrides the per-IP /oauth/authorize rate limiter (default 30/minute).
	AuthorizeLimiter *auth.RateLimiter
	// LoginLimiter overrides the short per-IP and per-(user, IP) login rate limiter (default 10/15m).
	LoginLimiter *auth.RateLimiter
	// UserLoginLimiter overrides the higher global per-username login rate limiter (default 50/15m).
	UserLoginLimiter *auth.RateLimiter
	// RegisterLimiter overrides the per-IP DCR rate limiter (default 20/hour).
	RegisterLimiter *auth.RateLimiter
	// TokenLimiter overrides the per-IP /oauth/token rate limiter (default 60/minute).
	TokenLimiter *auth.RateLimiter
	// RevokeLimiter overrides the per-IP /oauth/revoke rate limiter (default 60/minute).
	RevokeLimiter *auth.RateLimiter
	// MaxConcurrentLogins caps simultaneous Argon2id password verifications (default 4).
	MaxConcurrentLogins int
	// LoginConcurrencyWait sets how long /oauth/login waits for a verification slot before 503 (default 500ms).
	LoginConcurrencyWait time.Duration
	// Now overrides the UTC clock for deterministic tests.
	Now func() time.Time
}

// pendingAuthRequest holds one in-flight authorization request between
// /oauth/authorize, /oauth/login, and /oauth/consent.
type pendingAuthRequest struct {
	// id is the opaque request identifier passed in hidden form fields.
	id string
	// csrfToken binds form submissions to this specific authorization request.
	csrfToken string
	// flowCookieHash binds this request to the browser cookie issued at /oauth/authorize.
	flowCookieHash string
	// clientID is the validated OAuth client identifier.
	clientID string
	// clientName is the sanitized display name shown on login and consent screens.
	clientName string
	// redirectURI is the exact validated callback URI.
	redirectURI string
	// state is the opaque client state echoed on redirect.
	state string
	// codeChallenge is the mandatory PKCE S256 challenge.
	codeChallenge string
	// resource is the RFC 8707 resource URL bound to the resulting grant.
	resource string
	// requestedScopes lists the validated scopes requested by the client.
	requestedScopes []string
	// expiresAt is the deadline for completing login and consent.
	expiresAt time.Time
}

// Server implements an OAuth 2.1 Authorization Server and Protected Resource
// metadata provider for go-sdk-mcp.
type Server struct {
	// publicURL is the normalized fixed base URL without trailing slash.
	publicURL string
	// publicOrigin is scheme://host of publicURL.
	publicOrigin string
	// isHTTPS reports whether publicURL uses https.
	isHTTPS bool
	// mcpPath is the normalized MCP endpoint path starting with "/".
	mcpPath string
	// resourceURL is publicURL + mcpPath.
	resourceURL string
	// store persists OAuth state.
	store auth.Store
	// supportedScopes lists the scopes this server may advertise and grant.
	supportedScopes []string
	// branding holds visual customization for HTML screens.
	branding sdkmcp.Branding
	// texts holds UI copy for HTML screens.
	texts Texts
	// authenticator optionally bridges an external application session.
	authenticator Authenticator
	// sessionHooks optionally observes OAuth grant issuance and revocation.
	sessionHooks *SessionHooks
	// cimd resolves Client ID Metadata Documents.
	cimd *CIMDResolver
	// trustedProxies lists CIDR ranges trusted for X-Forwarded-For.
	trustedProxies []netip.Prefix
	// accessTTL is the lifetime of issued access tokens.
	accessTTL time.Duration
	// refreshTTL is the lifetime of issued refresh tokens.
	refreshTTL time.Duration
	// maxGrantLifetime is the absolute lifetime ceiling of a grant across refreshes.
	maxGrantLifetime time.Duration
	// codeTTL is the lifetime of authorization codes.
	codeTTL time.Duration
	// maxPending caps concurrent pending authorize requests.
	maxPending int
	// maxRegisteredClients caps active dynamically registered clients.
	maxRegisteredClients int
	// unusedClientTTL expires unused dynamically registered clients.
	unusedClientTTL time.Duration
	// authorizeLimiter rate-limits /oauth/authorize per IP.
	authorizeLimiter *auth.RateLimiter
	// loginLimiter rate-limits login attempts per IP and per (username, IP).
	loginLimiter *auth.RateLimiter
	// userLoginLimiter applies a higher global per-username rate limit across IPs.
	userLoginLimiter *auth.RateLimiter
	// registerLimiter rate-limits dynamic client registrations.
	registerLimiter *auth.RateLimiter
	// tokenLimiter rate-limits /oauth/token per IP.
	tokenLimiter *auth.RateLimiter
	// revokeLimiter rate-limits /oauth/revoke per IP.
	revokeLimiter *auth.RateLimiter
	// loginSem bounds simultaneous Argon2id password verifications.
	loginSem chan struct{}
	// loginConcurrencyWait is the max wait for an Argon2id slot before 503.
	loginConcurrencyWait time.Duration
	// jtiCache prevents replay of private_key_jwt client assertions.
	jtiCache *jtiReplayCache
	// now returns the current UTC time.
	now func() time.Time
	// pendingMu guards pending requests.
	pendingMu sync.Mutex
	// pending maps request IDs to in-flight authorization requests.
	pending map[string]*pendingAuthRequest
}

// ValidatePublicURL verifies that raw is a valid HTTPS URL (or HTTP on loopback
// only), with no credentials, query, or fragment, and returns it normalized.
func ValidatePublicURL(raw string) (string, *url.URL, error) {
	trimmed := strings.TrimRight(strings.TrimSpace(raw), "/")
	if trimmed == "" {
		return "", nil, errors.New("oauth: PublicURL must not be empty")
	}
	u, err := url.Parse(trimmed)
	if err != nil || u.Host == "" || u.User != nil || u.RawQuery != "" || u.Fragment != "" {
		return "", nil, fmt.Errorf("oauth: invalid PublicURL %q", raw)
	}
	scheme := strings.ToLower(u.Scheme)
	if scheme != "https" && (scheme != "http" || !isLoopbackHost(u.Hostname())) {
		return "", nil, errors.New("oauth: PublicURL must use https (http is allowed only on loopback)")
	}
	return trimmed, u, nil
}

// scopesForPermissions derives the list of OAuth scopes enabled by perms.
func scopesForPermissions(perms *sdkmcp.Permissions) []string {
	if perms == nil {
		return []string{auth.ScopeRead, auth.ScopeWrite, auth.ScopeBulkWrite, auth.ScopeDelete, auth.ScopeBulkDelete}
	}
	var out []string
	if perms.Read {
		out = append(out, auth.ScopeRead)
	}
	if perms.Write {
		out = append(out, auth.ScopeWrite)
	}
	if perms.Write && perms.BulkWrite {
		out = append(out, auth.ScopeBulkWrite)
	}
	if perms.Delete {
		out = append(out, auth.ScopeDelete)
	}
	if perms.Delete && perms.BulkDestructive {
		out = append(out, auth.ScopeBulkDelete)
	}
	if len(out) == 0 {
		return []string{auth.ScopeRead}
	}
	return out
}

// NewServer validates cfg and builds an OAuth 2.1 Server.
func NewServer(cfg Config) (*Server, error) {
	pubURL, parsed, err := ValidatePublicURL(cfg.PublicURL)
	if err != nil {
		return nil, err
	}
	if cfg.Store == nil {
		return nil, errors.New("oauth: Store must not be nil")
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

	nowFn := cfg.Now
	if nowFn == nil {
		nowFn = func() time.Time { return time.Now().UTC() }
	}
	cimd := cfg.CIMD
	if cimd == nil {
		cimd = NewCIMDResolver()
	}
	accessTTL := cfg.AccessTokenTTL
	if accessTTL <= 0 {
		accessTTL = defaultAccessTokenTTL
	}
	refreshTTL := cfg.RefreshTokenTTL
	if refreshTTL <= 0 {
		refreshTTL = defaultRefreshTokenTTL
	}
	maxGrantLifetime := cfg.MaxGrantLifetime
	if maxGrantLifetime <= 0 {
		maxGrantLifetime = defaultMaxGrantLifetime
	}
	codeTTL := cfg.AuthCodeTTL
	if codeTTL <= 0 {
		codeTTL = defaultAuthCodeTTL
	}
	maxPending := cfg.MaxPendingRequests
	if maxPending <= 0 {
		maxPending = defaultMaxPendingAuthRequests
	}
	maxClients := cfg.MaxRegisteredClients
	if maxClients <= 0 {
		maxClients = defaultMaxRegisteredClients
	}
	unusedTTL := cfg.UnusedClientTTL
	if unusedTTL <= 0 {
		unusedTTL = defaultUnusedClientTTL
	}
	authorizeLimiter := cfg.AuthorizeLimiter
	if authorizeLimiter == nil {
		authorizeLimiter = auth.NewRateLimiter(30, time.Minute)
	}
	loginLimiter := cfg.LoginLimiter
	if loginLimiter == nil {
		loginLimiter = auth.NewRateLimiter(10, 15*time.Minute)
	}
	userLoginLimiter := cfg.UserLoginLimiter
	if userLoginLimiter == nil {
		userLoginLimiter = auth.NewRateLimiter(defaultUserGlobalLoginLimit, 15*time.Minute)
	}
	registerLimiter := cfg.RegisterLimiter
	if registerLimiter == nil {
		registerLimiter = auth.NewRateLimiter(20, time.Hour)
	}
	tokenLimiter := cfg.TokenLimiter
	if tokenLimiter == nil {
		tokenLimiter = auth.NewRateLimiter(defaultTokenRateLimit, time.Minute)
	}
	revokeLimiter := cfg.RevokeLimiter
	if revokeLimiter == nil {
		revokeLimiter = auth.NewRateLimiter(defaultRevokeRateLimit, time.Minute)
	}
	maxConcurrentLogins := cfg.MaxConcurrentLogins
	if maxConcurrentLogins <= 0 {
		maxConcurrentLogins = defaultMaxConcurrentLogins
	}
	loginWait := cfg.LoginConcurrencyWait
	if loginWait <= 0 {
		loginWait = defaultLoginConcurrencyWait
	}
	branding := cfg.Branding
	if branding.Name == "" {
		branding.Name = "MCP Server"
	}

	return &Server{
		publicURL:            pubURL,
		publicOrigin:         strings.ToLower(parsed.Scheme) + "://" + strings.ToLower(parsed.Host),
		isHTTPS:              strings.EqualFold(parsed.Scheme, "https"),
		mcpPath:              mcpPath,
		resourceURL:          pubURL + mcpPath,
		store:                cfg.Store,
		supportedScopes:      scopesForPermissions(cfg.ServerPermissions),
		branding:             branding,
		texts:                mergeTexts(cfg.Texts),
		authenticator:        cfg.Authenticator,
		sessionHooks:         cfg.SessionHooks,
		cimd:                 cimd,
		trustedProxies:       slices.Clone(cfg.TrustedProxies),
		accessTTL:            accessTTL,
		refreshTTL:           refreshTTL,
		maxGrantLifetime:     maxGrantLifetime,
		codeTTL:              codeTTL,
		maxPending:           maxPending,
		maxRegisteredClients: maxClients,
		unusedClientTTL:      unusedTTL,
		authorizeLimiter:     authorizeLimiter,
		loginLimiter:         loginLimiter,
		userLoginLimiter:     userLoginLimiter,
		registerLimiter:      registerLimiter,
		tokenLimiter:         tokenLimiter,
		revokeLimiter:        revokeLimiter,
		loginSem:             make(chan struct{}, maxConcurrentLogins),
		loginConcurrencyWait: loginWait,
		jtiCache:             newJTIReplayCache(),
		now:                  nowFn,
		pending:              make(map[string]*pendingAuthRequest),
	}, nil
}

// RegisterPreregisteredClient saves a fixed public or confidential OAuth client
// (for tools such as n8n in manual mode). Client secrets are stored only as SHA-256 hashes.
func (s *Server) RegisterPreregisteredClient(ctx context.Context, clientID, name, clientSecret string, redirectURIs []string, authMethod string) error {
	if strings.TrimSpace(clientID) == "" || strings.TrimSpace(name) == "" {
		return errors.New("oauth: clientID and name must not be empty")
	}
	if len(redirectURIs) == 0 {
		return errors.New("oauth: at least one redirect URI is required")
	}
	for _, uri := range redirectURIs {
		if !ValidRedirectURI(uri) {
			return fmt.Errorf("oauth: invalid redirect URI %q", uri)
		}
	}
	if authMethod == "" {
		if clientSecret != "" {
			authMethod = "client_secret_post"
		} else {
			authMethod = "none"
		}
	}
	var secretHash string
	if authMethod != "none" {
		if clientSecret == "" {
			return errors.New("oauth: confidential client requires a non-empty clientSecret")
		}
		secretHash = auth.SHA256Hex(clientSecret)
	}
	return s.store.SaveClient(ctx, auth.ClientRecord{
		ClientID:                clientID,
		Name:                    sanitizeClientName(name),
		SecretHash:              secretHash,
		RedirectURIs:            slices.Clone(redirectURIs),
		TokenEndpointAuthMethod: authMethod,
		CreatedAt:               s.now(),
	})
}

// ResourceURL returns the canonical RFC 8707 protected resource URL for the MCP endpoint.
func (s *Server) ResourceURL() string {
	return s.resourceURL
}

// ResourceMetadataURL returns the RFC 9728 protected resource metadata URL.
func (s *Server) ResourceMetadataURL() string {
	return s.publicURL + "/.well-known/oauth-protected-resource" + s.mcpPath
}

// WWWAuthenticateHeader builds the RFC 9728 WWW-Authenticate header value.
// When errCode is empty (no credential sent), it advertises scope instead of error.
func (s *Server) WWWAuthenticateHeader(errCode string) string {
	base := fmt.Sprintf(`Bearer resource_metadata="%s"`, s.ResourceMetadataURL())
	if errCode == "" {
		return base + `, scope="read"`
	}
	return base + fmt.Sprintf(`, error="%s"`, errCode)
}

// VerifyToken implements auth.TokenVerifier for OAuth 2.1 Bearer access tokens.
func (s *Server) VerifyToken(ctx context.Context, token string) (auth.Identity, error) {
	if strings.TrimSpace(token) == "" {
		return auth.Identity{}, auth.ErrUnauthorized
	}
	grant, err := s.store.GetGrantByAccessHash(ctx, auth.SHA256Hex(token))
	if err != nil {
		return auth.Identity{}, auth.ErrUnauthorized
	}
	now := s.now()
	if !grant.RevokedAt.IsZero() || !now.Before(grant.AccessExpiresAt) {
		return auth.Identity{}, auth.ErrUnauthorized
	}
	if !oauthex.MatchesResource([]string{grant.Resource}, s.resourceURL) {
		return auth.Identity{}, auth.ErrUnauthorized
	}
	return auth.Identity{
		Subject:   grant.Subject,
		ClientID:  grant.ClientID,
		Method:    auth.MethodOAuth,
		Scopes:    slices.Clone(grant.Scopes),
		ExpiresAt: grant.AccessExpiresAt,
	}, nil
}

// ProtectedResourceMetadata returns the RFC 9728 metadata document for the MCP resource.
func (s *Server) ProtectedResourceMetadata() *oauthex.ProtectedResourceMetadata {
	return &oauthex.ProtectedResourceMetadata{
		Resource:               s.resourceURL,
		AuthorizationServers:   []string{s.publicURL},
		ScopesSupported:        slices.Clone(s.supportedScopes),
		BearerMethodsSupported: []string{"header"},
	}
}

// Handler adapts Server into a standard net/http Handler for mounting on any
// HTTP router (such as http.ServeMux, Termfy server, or Laravel Go).
// Requests whose path does not match an OAuth or discovery endpoint receive 404.
func (s *Server) Handler() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if s.ServeHTTP(w, r) {
			return
		}
		writeOAuthJSON(w, http.StatusNotFound, map[string]string{
			"error":             "not_found",
			"error_description": "OAuth endpoint not found.",
		})
	})
}

// ServeHTTP dispatches OAuth 2.1 discovery, registration, authorization, login,
// consent, token, and revocation routes. Returns true if the request path matched.
func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) bool {
	switch p := r.URL.Path; p {
	case "/.well-known/oauth-protected-resource",
		"/.well-known/oauth-protected-resource" + s.mcpPath,
		s.mcpPath + "/.well-known/oauth-protected-resource":
		s.handleProtectedResourceMetadata(w, r)
		return true
	case "/.well-known/oauth-authorization-server",
		"/.well-known/openid-configuration":
		s.handleAuthServerMetadata(w, r)
		return true
	case "/oauth/register":
		s.handleRegister(w, r)
		return true
	case "/oauth/authorize":
		s.handleAuthorize(w, r)
		return true
	case "/oauth/login":
		s.handleLogin(w, r)
		return true
	case "/oauth/consent":
		s.handleConsent(w, r)
		return true
	case "/oauth/token":
		s.handleToken(w, r)
		return true
	case "/oauth/revoke":
		s.handleRevoke(w, r)
		return true
	default:
		return false
	}
}

// handleProtectedResourceMetadata serves RFC 9728 metadata with open CORS.
func (s *Server) handleProtectedResourceMetadata(w http.ResponseWriter, r *http.Request) {
	setDiscoveryCORS(w)
	if r.Method == http.MethodOptions {
		w.WriteHeader(http.StatusNoContent)
		return
	}
	if r.Method != http.MethodGet {
		writeOAuthJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "invalid_request"})
		return
	}
	writeOAuthJSON(w, http.StatusOK, s.ProtectedResourceMetadata())
}

// handleAuthServerMetadata serves RFC 8414 metadata (and the OIDC alias).
func (s *Server) handleAuthServerMetadata(w http.ResponseWriter, r *http.Request) {
	setDiscoveryCORS(w)
	if r.Method == http.MethodOptions {
		w.WriteHeader(http.StatusNoContent)
		return
	}
	if r.Method != http.MethodGet {
		writeOAuthJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "invalid_request"})
		return
	}
	meta := map[string]any{
		"issuer":                                           s.publicURL,
		"authorization_endpoint":                           s.publicURL + "/oauth/authorize",
		"token_endpoint":                                   s.publicURL + "/oauth/token",
		"registration_endpoint":                            s.publicURL + "/oauth/register",
		"revocation_endpoint":                              s.publicURL + "/oauth/revoke",
		"response_types_supported":                         []string{"code"},
		"grant_types_supported":                            []string{"authorization_code", "refresh_token"},
		"code_challenge_methods_supported":                 []string{"S256"},
		"token_endpoint_auth_methods_supported":            []string{"none", "client_secret_post", "client_secret_basic", "private_key_jwt"},
		"token_endpoint_auth_signing_alg_values_supported": []string{"RS256", "ES256", "EdDSA"},
		"scopes_supported":                                 slices.Clone(s.supportedScopes),
		"client_id_metadata_document_supported":            true,
		"authorization_response_iss_parameter_supported":   true,
	}
	writeOAuthJSON(w, http.StatusOK, meta)
}

// handleRegister implements RFC 7591 Dynamic Client Registration with per-IP
// rate limiting, total client cap, unused client expiration, and name sanitization.
func (s *Server) handleRegister(w http.ResponseWriter, r *http.Request) {
	setDiscoveryCORS(w)
	if r.Method == http.MethodOptions {
		w.WriteHeader(http.StatusNoContent)
		return
	}
	if r.Method != http.MethodPost {
		writeOAuthJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "invalid_request"})
		return
	}
	now := s.now()
	if wait := s.registerLimiter.Hit("dcr:"+s.clientIP(r), now); wait > 0 {
		w.Header().Set("Retry-After", fmt.Sprintf("%d", wait))
		writeOAuthJSON(w, http.StatusTooManyRequests, map[string]string{"error": "too_many_requests"})
		return
	}
	_ = s.store.PruneUnusedDynamicClients(r.Context(), now.Add(-s.unusedClientTTL))
	if count, err := s.store.CountDynamicClients(r.Context()); err == nil && count >= s.maxRegisteredClients {
		writeOAuthJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "temporarily_unavailable"})
		return
	}

	body, err := io.ReadAll(io.LimitReader(r.Body, maxRegisterBodyBytes+1))
	if err != nil || len(body) > maxRegisterBodyBytes {
		writeOAuthJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid_client_metadata"})
		return
	}
	var req struct {
		ClientName              string   `json:"client_name"`
		RedirectURIs            []string `json:"redirect_uris"`
		TokenEndpointAuthMethod string   `json:"token_endpoint_auth_method"`
	}
	if err := json.Unmarshal(body, &req); err != nil {
		writeOAuthJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid_client_metadata"})
		return
	}
	if len(req.RedirectURIs) == 0 || len(req.RedirectURIs) > cimdMaxRedirects {
		writeOAuthJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid_redirect_uri"})
		return
	}
	for _, uri := range req.RedirectURIs {
		if !ValidRedirectURI(uri) {
			writeOAuthJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid_redirect_uri"})
			return
		}
	}
	method := req.TokenEndpointAuthMethod
	if method == "" {
		method = "none"
	}
	if method != "none" && method != "client_secret_post" && method != "client_secret_basic" {
		writeOAuthJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid_client_metadata"})
		return
	}
	name := sanitizeClientName(req.ClientName)
	clientID := "cli_" + auth.RandomSecret(16)
	var rawSecret, secretHash string
	if method != "none" {
		rawSecret = auth.RandomSecret(32)
		secretHash = auth.SHA256Hex(rawSecret)
	}
	rec := auth.ClientRecord{
		ClientID:                clientID,
		Name:                    name,
		SecretHash:              secretHash,
		RedirectURIs:            slices.Clone(req.RedirectURIs),
		TokenEndpointAuthMethod: method,
		Dynamic:                 true,
		CreatedAt:               now,
	}
	if err := s.store.SaveClient(r.Context(), rec); err != nil {
		writeOAuthJSON(w, http.StatusInternalServerError, map[string]string{"error": "server_error"})
		return
	}
	resp := map[string]any{
		"client_id":                  clientID,
		"client_name":                name,
		"redirect_uris":              rec.RedirectURIs,
		"token_endpoint_auth_method": method,
		"grant_types":                []string{"authorization_code", "refresh_token"},
		"response_types":             []string{"code"},
	}
	if rawSecret != "" {
		resp["client_secret"] = rawSecret
	}
	writeOAuthJSON(w, http.StatusCreated, resp)
}

// resolveClient looks up clientID in the Store or resolves it via CIMD.
func (s *Server) resolveClient(ctx context.Context, clientID string) (auth.ClientRecord, error) {
	if IsCIMDClientID(clientID) {
		cimdClient, err := s.cimd.Resolve(ctx, clientID)
		if err != nil {
			return auth.ClientRecord{}, err
		}
		return auth.ClientRecord{
			ClientID:                cimdClient.ClientID,
			Name:                    cimdClient.Name,
			RedirectURIs:            cimdClient.RedirectURIs,
			TokenEndpointAuthMethod: cimdClient.TokenEndpointAuthMethod,
			JWKSURI:                 cimdClient.JWKSURI,
			JWKS:                    cimdClient.JWKS,
		}, nil
	}
	return s.store.GetClient(ctx, clientID)
}

// handleAuthorize validates an OAuth 2.1 authorization code request, rate-limits
// per IP, binds the pending request to a browser cookie, and sends the user to
// login (Mode 1), host login (Mode 2), or consent.
func (s *Server) handleAuthorize(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeOAuthJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "invalid_request"})
		return
	}
	now := s.now()
	if wait := s.authorizeLimiter.Hit("authz:"+s.clientIP(r), now); wait > 0 {
		w.Header().Set("Retry-After", fmt.Sprintf("%d", wait))
		writeOAuthJSON(w, http.StatusTooManyRequests, map[string]string{"error": "too_many_requests"})
		return
	}
	q := r.URL.Query()
	if q.Get("response_type") != "code" {
		writeOAuthJSON(w, http.StatusBadRequest, map[string]string{"error": "unsupported_response_type"})
		return
	}
	clientID := strings.TrimSpace(q.Get("client_id"))
	redirectURI := strings.TrimSpace(q.Get("redirect_uri"))
	client, err := s.resolveClient(r.Context(), clientID)
	if err != nil {
		writeOAuthJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid_client"})
		return
	}
	if !MatchRedirectURI(client.RedirectURIs, redirectURI) {
		writeOAuthJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid_redirect_uri"})
		return
	}
	if !IsCIMDClientID(client.ClientID) {
		_ = s.store.TouchClientLastUsed(r.Context(), client.ClientID, now)
	}

	state := q.Get("state")
	challenge := strings.TrimSpace(q.Get("code_challenge"))
	challengeMethod := strings.TrimSpace(q.Get("code_challenge_method"))
	if challengeMethod != "S256" || !auth.IsCodeChallenge(challenge) {
		s.redirectWithError(w, r, redirectURI, "invalid_request", "PKCE S256 code_challenge is required", state)
		return
	}

	resource := strings.TrimSpace(q.Get("resource"))
	if resource == "" {
		resource = s.resourceURL
	}
	if !oauthex.MatchesResource([]string{resource}, s.resourceURL) {
		s.redirectWithError(w, r, redirectURI, "invalid_target", "resource does not match this server", state)
		return
	}

	// Mode 2: host-application Authenticator bridge. Never fall back to embedded password screen.
	if s.authenticator != nil {
		_, username, ok, loginURL := s.authenticator.Authenticate(r)
		if !ok {
			if loginURL != "" {
				http.Redirect(w, r, loginURL, http.StatusFound) //nolint:gosec // loginURL comes from trusted host-application Authenticator
				return
			}
			writeOAuthJSON(w, http.StatusUnauthorized, map[string]string{"error": "access_denied"})
			return
		}
		pending, flowCookie, saved := s.createPending(client, redirectURI, state, challenge, q.Get("scope"), now)
		if !saved {
			writeOAuthJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "temporarily_unavailable"})
			return
		}
		s.setFlowCookie(w, flowCookie)
		s.renderConsentPage(w, pending, username)
		return
	}

	pending, flowCookie, saved := s.createPending(client, redirectURI, state, challenge, q.Get("scope"), now)
	if !saved {
		writeOAuthJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "temporarily_unavailable"})
		return
	}
	s.setFlowCookie(w, flowCookie)

	// Mode 1: check embedded browser session cookie.
	if sess, ok := s.currentBrowserSession(r); ok {
		s.renderConsentPage(w, pending, sess.Username)
		return
	}
	s.renderLoginPage(w, http.StatusOK, pending, "")
}

// createPending constructs and saves a browser-bound pending authorization request.
func (s *Server) createPending(client auth.ClientRecord, redirectURI, state, challenge, rawScope string, now time.Time) (*pendingAuthRequest, string, bool) {
	flowTok := auth.RandomSecret(24)
	pending := &pendingAuthRequest{
		id:              auth.RandomSecret(18),
		csrfToken:       auth.RandomSecret(24),
		flowCookieHash:  auth.SHA256Hex(flowTok),
		clientID:        client.ClientID,
		clientName:      client.Name,
		redirectURI:     redirectURI,
		state:           state,
		codeChallenge:   challenge,
		resource:        s.resourceURL,
		requestedScopes: s.parseRequestedScopes(rawScope),
		expiresAt:       now.Add(defaultPendingTTL),
	}
	if !s.savePending(pending) {
		return nil, "", false
	}
	return pending, flowTok, true
}

// setFlowCookie sets the HttpOnly browser-binding cookie for a pending OAuth flow.
func (s *Server) setFlowCookie(w http.ResponseWriter, flowTok string) {
	http.SetCookie(w, &http.Cookie{ //nolint:gosec // Secure is true on HTTPS and false only for loopback HTTP
		Name:     flowCookieName,
		Value:    flowTok,
		Path:     "/oauth/",
		HttpOnly: true,
		Secure:   s.isHTTPS,
		SameSite: http.SameSiteLaxMode,
		MaxAge:   int(defaultPendingTTL.Seconds()),
	})
}

// matchesFlowCookie verifies that the incoming request carries the browser cookie
// bound to pending at /oauth/authorize.
func matchesFlowCookie(r *http.Request, pending *pendingAuthRequest) bool {
	c, err := r.Cookie(flowCookieName)
	if err != nil || c == nil || c.Value == "" {
		return false
	}
	return auth.SafeEqual(auth.SHA256Hex(c.Value), pending.flowCookieHash)
}

// handleLogin processes GET/POST on /oauth/login for the embedded HTML login flow.
// Disabled (404) when running in Mode 2 (host-application Authenticator).
func (s *Server) handleLogin(w http.ResponseWriter, r *http.Request) {
	if s.authenticator != nil {
		writeOAuthJSON(w, http.StatusNotFound, map[string]string{"error": "invalid_request"})
		return
	}
	if r.Method == http.MethodGet {
		req := s.getPending(strings.TrimSpace(r.URL.Query().Get("request_id")))
		if req == nil || !matchesFlowCookie(r, req) {
			writeOAuthJSON(w, http.StatusNotFound, map[string]string{"error": "invalid_request"})
			return
		}
		s.renderLoginPage(w, http.StatusOK, req, "")
		return
	}
	if r.Method != http.MethodPost {
		writeOAuthJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "invalid_request"})
		return
	}
	if !s.assertSameOrigin(r) {
		writeOAuthJSON(w, http.StatusForbidden, map[string]string{"error": "access_denied"})
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, maxFormBodyBytes)
	if err := r.ParseForm(); err != nil {
		writeOAuthJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid_request"})
		return
	}
	reqID := strings.TrimSpace(r.FormValue("request_id"))
	csrf := strings.TrimSpace(r.FormValue("csrf_token"))
	username := strings.ToLower(strings.TrimSpace(r.FormValue("username")))
	password := r.FormValue("password")

	pending := s.getPending(reqID)
	if pending == nil {
		writeOAuthJSON(w, http.StatusNotFound, map[string]string{"error": "invalid_request"})
		return
	}
	if !auth.SafeEqual(csrf, pending.csrfToken) {
		writeOAuthJSON(w, http.StatusForbidden, map[string]string{"error": "access_denied"})
		return
	}
	// If a flow cookie is present on /oauth/login, it must match the pending flow.
	// Completion at /oauth/consent strictly requires the matching flow cookie.
	if c, err := r.Cookie(flowCookieName); err == nil && c != nil && !matchesFlowCookie(r, pending) {
		writeOAuthJSON(w, http.StatusForbidden, map[string]string{"error": "access_denied"})
		return
	}

	now := s.now()
	ip := s.clientIP(r)
	ipKey := "login:ip:" + ip
	userIPKey := "login:userip:" + username + ":" + ip
	userGlobalKey := "login:user:" + username
	wait := s.loginLimiter.Hit(ipKey, now)
	if username != "" {
		wait = max(wait, s.loginLimiter.Hit(userIPKey, now))
		wait = max(wait, s.userLoginLimiter.Hit(userGlobalKey, now))
	}
	if wait > 0 {
		w.Header().Set("Retry-After", fmt.Sprintf("%d", wait))
		s.renderLoginPage(w, http.StatusTooManyRequests, pending, s.texts.RateLimited)
		return
	}

	// Bound simultaneous Argon2id password checks (~64 MiB each) for both
	// existing and non-existent users so concurrent logins cannot exhaust memory.
	releaseLogin, acquired := s.acquireLoginSlot(r.Context())
	if !acquired {
		w.Header().Set("Retry-After", "1")
		writeOAuthJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "temporarily_unavailable"})
		return
	}
	defer releaseLogin()

	user, err := s.store.GetUser(r.Context(), username)
	if err != nil {
		// Run Argon2id against a dummy hash with identical parameters to avoid user-existence timing leaks.
		_ = VerifyPassword(password, getDummyPasswordHash())
		s.renderLoginPage(w, http.StatusUnauthorized, pending, s.texts.InvalidCredentials)
		return
	}
	passOK := VerifyPassword(password, user.PasswordHash)
	if !passOK || user.Disabled {
		s.renderLoginPage(w, http.StatusUnauthorized, pending, s.texts.InvalidCredentials)
		return
	}
	// Reset only the (username, IP) key; never reset the IP-wide rate limit on success.
	s.loginLimiter.Reset(userIPKey)

	sessToken := auth.RandomSecret(32)
	sessRec := auth.BrowserSessionRecord{
		TokenHash: auth.SHA256Hex(sessToken),
		Subject:   user.Subject,
		Username:  user.Username,
		ExpiresAt: now.Add(defaultSessionTTL),
	}
	if err := s.store.SaveSession(r.Context(), sessRec); err != nil {
		writeOAuthJSON(w, http.StatusInternalServerError, map[string]string{"error": "server_error"})
		return
	}
	http.SetCookie(w, &http.Cookie{ //nolint:gosec // Secure is true on HTTPS and false only for loopback HTTP
		Name:     sessionCookieName,
		Value:    sessToken,
		Path:     "/oauth/",
		HttpOnly: true,
		Secure:   s.isHTTPS,
		SameSite: http.SameSiteLaxMode,
		MaxAge:   int(defaultSessionTTL.Seconds()),
	})
	s.renderConsentPage(w, pending, user.Username)
}

// handleConsent processes POST /oauth/consent, honoring the subset of scopes
// chosen by the user and redirecting back with code, state, and iss (RFC 9207).
func (s *Server) handleConsent(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeOAuthJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "invalid_request"})
		return
	}
	if !s.assertSameOrigin(r) {
		writeOAuthJSON(w, http.StatusForbidden, map[string]string{"error": "access_denied"})
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, maxFormBodyBytes)
	if err := r.ParseForm(); err != nil {
		writeOAuthJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid_request"})
		return
	}
	reqID := strings.TrimSpace(r.FormValue("request_id"))
	csrf := strings.TrimSpace(r.FormValue("csrf_token"))

	pending := s.getPending(reqID)
	if pending == nil {
		writeOAuthJSON(w, http.StatusNotFound, map[string]string{"error": "invalid_request"})
		return
	}
	if !matchesFlowCookie(r, pending) || !auth.SafeEqual(csrf, pending.csrfToken) {
		writeOAuthJSON(w, http.StatusForbidden, map[string]string{"error": "access_denied"})
		return
	}

	var subject string
	if s.authenticator != nil {
		sub, _, ok, _ := s.authenticator.Authenticate(r)
		if !ok {
			writeOAuthJSON(w, http.StatusUnauthorized, map[string]string{"error": "access_denied"})
			return
		}
		subject = sub
	} else {
		sess, ok := s.currentBrowserSession(r)
		if !ok {
			s.renderLoginPage(w, http.StatusUnauthorized, pending, "")
			return
		}
		subject = sess.Subject
	}

	s.deletePending(reqID)
	if r.FormValue("decision") != "approve" {
		s.redirectWithError(w, r, pending.redirectURI, "access_denied", "user denied authorization", pending.state)
		return
	}

	chosen := r.Form["scope"]
	granted := make([]string, 0, len(chosen))
	for _, sc := range chosen {
		if slices.Contains(pending.requestedScopes, sc) && !slices.Contains(granted, sc) {
			granted = append(granted, sc)
		}
	}
	if len(granted) == 0 {
		s.redirectWithError(w, r, pending.redirectURI, "access_denied", "no scopes granted", pending.state)
		return
	}

	rawCode := auth.RandomSecret(32)
	codeRec := auth.CodeRecord{
		CodeHash:      auth.SHA256Hex(rawCode),
		ClientID:      pending.clientID,
		Subject:       subject,
		RedirectURI:   pending.redirectURI,
		CodeChallenge: pending.codeChallenge,
		Resource:      pending.resource,
		Scopes:        granted,
		ExpiresAt:     s.now().Add(s.codeTTL),
	}
	if err := s.store.SaveAuthCode(r.Context(), codeRec); err != nil {
		writeOAuthJSON(w, http.StatusInternalServerError, map[string]string{"error": "server_error"})
		return
	}

	dest, _ := url.Parse(pending.redirectURI)
	q := dest.Query()
	q.Set("code", rawCode)
	q.Set("iss", s.publicURL)
	if pending.state != "" {
		q.Set("state", pending.state)
	}
	dest.RawQuery = q.Encode()
	http.Redirect(w, r, dest.String(), http.StatusFound) //nolint:gosec // redirectURI was validated by MatchRedirectURI against registered client URIs
}

// handleToken implements POST /oauth/token for authorization_code and refresh_token grants.
func (s *Server) handleToken(w http.ResponseWriter, r *http.Request) {
	setDiscoveryCORS(w)
	if r.Method == http.MethodOptions {
		w.WriteHeader(http.StatusNoContent)
		return
	}
	if r.Method != http.MethodPost {
		writeOAuthJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "invalid_request"})
		return
	}
	if wait := s.tokenLimiter.Hit("token:"+s.clientIP(r), s.now()); wait > 0 {
		w.Header().Set("Retry-After", fmt.Sprintf("%d", wait))
		writeOAuthJSON(w, http.StatusTooManyRequests, map[string]string{"error": "too_many_requests"})
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, maxFormBodyBytes)
	if err := r.ParseForm(); err != nil {
		writeOAuthJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid_request"})
		return
	}
	grantType := r.FormValue("grant_type")
	switch grantType {
	case "authorization_code":
		s.handleAuthCodeGrant(w, r)
	case "refresh_token":
		s.handleRefreshTokenGrant(w, r)
	default:
		writeOAuthJSON(w, http.StatusBadRequest, map[string]string{"error": "unsupported_grant_type"})
	}
}

// acquireLoginSlot waits up to s.loginConcurrencyWait for an Argon2id slot.
func (s *Server) acquireLoginSlot(ctx context.Context) (func(), bool) {
	select {
	case s.loginSem <- struct{}{}:
		return func() { <-s.loginSem }, true
	default:
	}
	timer := time.NewTimer(s.loginConcurrencyWait)
	defer timer.Stop()
	select {
	case s.loginSem <- struct{}{}:
		return func() { <-s.loginSem }, true
	case <-timer.C:
		return nil, false
	case <-ctx.Done():
		return nil, false
	}
}

// authenticateTokenClient verifies client_id and client credentials via HTTP Basic
// (RFC 6749 §2.3.1 form-URL-decoded), POST body, or private_key_jwt (RFC 7523).
func (s *Server) authenticateTokenClient(r *http.Request) (auth.ClientRecord, bool) {
	var clientID, clientSecret string
	var usedBasic bool
	assertionType := strings.TrimSpace(r.FormValue("client_assertion_type"))
	assertion := strings.TrimSpace(r.FormValue("client_assertion"))

	if authHdr := r.Header.Get("Authorization"); strings.HasPrefix(authHdr, "Basic ") {
		decoded, err := base64.StdEncoding.DecodeString(strings.TrimPrefix(authHdr, "Basic "))
		if err != nil {
			return auth.ClientRecord{}, false
		}
		parts := strings.SplitN(string(decoded), ":", 2)
		if len(parts) != 2 {
			return auth.ClientRecord{}, false
		}
		decID, errID := url.QueryUnescape(parts[0])
		decSec, errSec := url.QueryUnescape(parts[1])
		if errID != nil || errSec != nil {
			return auth.ClientRecord{}, false
		}
		clientID = decID
		clientSecret = decSec
		usedBasic = true
	} else {
		clientID = strings.TrimSpace(r.FormValue("client_id"))
		clientSecret = r.FormValue("client_secret")
		if clientID == "" && assertionType == clientAssertionTypeJWT && assertion != "" {
			clientID = extractAssertionClientID(assertion)
		}
	}
	client, err := s.resolveClient(r.Context(), clientID)
	if err != nil {
		return auth.ClientRecord{}, false
	}
	switch client.TokenEndpointAuthMethod {
	case "none":
		return client, !usedBasic && clientSecret == ""
	case "client_secret_basic":
		return client, usedBasic && clientSecret != "" && auth.SafeEqual(auth.SHA256Hex(clientSecret), client.SecretHash)
	case "client_secret_post":
		return client, !usedBasic && clientSecret != "" && auth.SafeEqual(auth.SHA256Hex(clientSecret), client.SecretHash)
	case "private_key_jwt":
		if usedBasic || clientSecret != "" || assertionType != clientAssertionTypeJWT {
			return auth.ClientRecord{}, false
		}
		return client, s.verifyPrivateKeyJWT(r.Context(), client, assertion)
	default:
		return auth.ClientRecord{}, false
	}
}

// handleAuthCodeGrant exchanges a single-use authorization code + PKCE verifier
// for an access token and refresh token.
func (s *Server) handleAuthCodeGrant(w http.ResponseWriter, r *http.Request) {
	client, ok := s.authenticateTokenClient(r)
	if !ok {
		writeOAuthJSON(w, http.StatusUnauthorized, map[string]string{"error": "invalid_client"})
		return
	}
	code := strings.TrimSpace(r.FormValue("code"))
	verifier := strings.TrimSpace(r.FormValue("code_verifier"))
	redirectURI := strings.TrimSpace(r.FormValue("redirect_uri"))
	resource := strings.TrimSpace(r.FormValue("resource"))
	if code == "" || !auth.IsCodeVerifier(verifier) {
		writeOAuthJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid_grant"})
		return
	}

	now := s.now()
	codeHash := auth.SHA256Hex(code)
	codeRec, err := s.store.ConsumeAuthCode(r.Context(), codeHash, now)
	if err != nil {
		writeOAuthJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid_grant"})
		return
	}
	if codeRec.ClientID != client.ClientID || codeRec.RedirectURI != redirectURI {
		writeOAuthJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid_grant"})
		return
	}
	if resource != "" && !oauthex.MatchesResource([]string{resource}, codeRec.Resource) {
		writeOAuthJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid_target"})
		return
	}
	if !auth.SafeEqual(auth.PKCES256(verifier), codeRec.CodeChallenge) {
		writeOAuthJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid_grant"})
		return
	}

	grantID := auth.RandomSecret(16)
	accessTok := auth.RandomSecret(32)
	refreshTok := auth.RandomSecret(32)
	grant := auth.GrantRecord{
		ID:               "gnt_" + grantID,
		AuthCodeHash:     codeHash,
		Subject:          codeRec.Subject,
		ClientID:         client.ClientID,
		Resource:         codeRec.Resource,
		Scopes:           slices.Clone(codeRec.Scopes),
		AccessTokenHash:  auth.SHA256Hex(accessTok),
		RefreshTokenHash: auth.SHA256Hex(refreshTok),
		AccessExpiresAt:  now.Add(s.accessTTL),
		RefreshExpiresAt: now.Add(s.refreshTTL),
		MaxExpiresAt:     now.Add(s.maxGrantLifetime),
	}
	if err := s.store.SaveGrant(r.Context(), grant); err != nil {
		writeOAuthJSON(w, http.StatusInternalServerError, map[string]string{"error": "server_error"})
		return
	}
	if s.sessionHooks != nil && s.sessionHooks.OnGrantIssued != nil {
		s.sessionHooks.OnGrantIssued(r.Context(), grant)
	}
	writeOAuthJSON(w, http.StatusOK, map[string]any{
		"access_token":  accessTok,
		"token_type":    "Bearer",
		"expires_in":    int(s.accessTTL.Seconds()),
		"refresh_token": refreshTok,
		"scope":         strings.Join(grant.Scopes, " "),
	})
}

// handleRefreshTokenGrant atomically validates client, resource, scope narrowing,
// and max lifetime inside the store transaction before rotating the refresh token.
func (s *Server) handleRefreshTokenGrant(w http.ResponseWriter, r *http.Request) {
	client, ok := s.authenticateTokenClient(r)
	if !ok {
		writeOAuthJSON(w, http.StatusUnauthorized, map[string]string{"error": "invalid_client"})
		return
	}
	refreshTok := strings.TrimSpace(r.FormValue("refresh_token"))
	if refreshTok == "" {
		writeOAuthJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid_grant"})
		return
	}
	var reqScopes []string
	if rawScope := strings.TrimSpace(r.FormValue("scope")); rawScope != "" {
		reqScopes = strings.Fields(rawScope)
	}
	resource := strings.TrimSpace(r.FormValue("resource"))
	if resource != "" && !oauthex.MatchesResource([]string{resource}, s.resourceURL) {
		writeOAuthJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid_target"})
		return
	}

	now := s.now()
	newAccess := auth.RandomSecret(32)
	newRefresh := auth.RandomSecret(32)
	grant, reused, err := s.store.RotateGrant(r.Context(), auth.RotateParams{
		OldRefreshHash:   auth.SHA256Hex(refreshTok),
		ClientID:         client.ClientID,
		Resource:         resource,
		RequestedScopes:  reqScopes,
		NewAccessHash:    auth.SHA256Hex(newAccess),
		NewRefreshHash:   auth.SHA256Hex(newRefresh),
		AccessExpiresAt:  now.Add(s.accessTTL),
		RefreshExpiresAt: now.Add(s.refreshTTL),
		Now:              now,
	})
	if errors.Is(err, auth.ErrForbidden) {
		writeOAuthJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid_scope"})
		return
	}
	if err != nil || reused {
		writeOAuthJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid_grant"})
		return
	}
	writeOAuthJSON(w, http.StatusOK, map[string]any{
		"access_token":  newAccess,
		"token_type":    "Bearer",
		"expires_in":    int(s.accessTTL.Seconds()),
		"refresh_token": newRefresh,
		"scope":         strings.Join(grant.Scopes, " "),
	})
}

// handleRevoke implements RFC 7009 token revocation for access or refresh tokens.
func (s *Server) handleRevoke(w http.ResponseWriter, r *http.Request) {
	setDiscoveryCORS(w)
	if r.Method == http.MethodOptions {
		w.WriteHeader(http.StatusNoContent)
		return
	}
	if r.Method != http.MethodPost {
		writeOAuthJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "invalid_request"})
		return
	}
	if wait := s.revokeLimiter.Hit("revoke:"+s.clientIP(r), s.now()); wait > 0 {
		w.Header().Set("Retry-After", fmt.Sprintf("%d", wait))
		writeOAuthJSON(w, http.StatusTooManyRequests, map[string]string{"error": "too_many_requests"})
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, maxFormBodyBytes)
	if err := r.ParseForm(); err != nil {
		writeOAuthJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid_request"})
		return
	}
	tok := strings.TrimSpace(r.FormValue("token"))
	if tok != "" {
		hash := auth.SHA256Hex(tok)
		now := s.now()
		if grant, err := s.store.GetGrantByAccessHash(r.Context(), hash); err == nil {
			if revokeErr := s.store.RevokeGrant(r.Context(), grant.ID, now); revokeErr == nil && s.sessionHooks != nil && s.sessionHooks.OnGrantRevoked != nil {
				s.sessionHooks.OnGrantRevoked(r.Context(), grant.ID)
			}
		} else if grant, err := s.store.GetGrantByRefreshHash(r.Context(), hash); err == nil {
			if revokeErr := s.store.RevokeGrant(r.Context(), grant.ID, now); revokeErr == nil && s.sessionHooks != nil && s.sessionHooks.OnGrantRevoked != nil {
				s.sessionHooks.OnGrantRevoked(r.Context(), grant.ID)
			}
		}
	}
	w.WriteHeader(http.StatusOK)
}

// currentBrowserSession validates the embedded login session cookie if present.
func (s *Server) currentBrowserSession(r *http.Request) (auth.BrowserSessionRecord, bool) {
	c, err := r.Cookie(sessionCookieName)
	if err != nil || c == nil || c.Value == "" {
		return auth.BrowserSessionRecord{}, false
	}
	sess, err := s.store.GetSessionByHash(r.Context(), auth.SHA256Hex(c.Value))
	if err != nil || !s.now().Before(sess.ExpiresAt) {
		return auth.BrowserSessionRecord{}, false
	}
	return sess, true
}

// assertSameOrigin enforces that browser form POSTs originate from s.publicOrigin.
func (s *Server) assertSameOrigin(r *http.Request) bool {
	origins := r.Header.Values("Origin")
	if len(origins) == 1 {
		v := strings.TrimSpace(origins[0])
		if v != "" && !strings.EqualFold(v, "null") {
			return strings.EqualFold(v, s.publicOrigin)
		}
	} else if len(origins) > 1 {
		return false
	}
	return strings.EqualFold(strings.TrimSpace(r.Header.Get("Sec-Fetch-Site")), "same-origin")
}

// clientIP extracts the client IP for rate limiting. When RemoteAddr belongs to
// TrustedProxies, it joins all X-Forwarded-For header lines and walks from right
// to left, returning the first valid IP that is not a trusted proxy; any invalid
// entry immediately falls back to RemoteAddr.
func (s *Server) clientIP(r *http.Request) string {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		host = r.RemoteAddr
	}
	host = strings.TrimSpace(host)
	remoteAddr, parseErr := netip.ParseAddr(host)
	if parseErr != nil || !s.isTrustedProxy(remoteAddr) {
		return host
	}
	xffHeaders := r.Header.Values("X-Forwarded-For")
	if len(xffHeaders) == 0 {
		return host
	}
	var parts []string
	for _, line := range xffHeaders {
		for _, item := range strings.Split(line, ",") {
			parts = append(parts, strings.TrimSpace(item))
		}
	}
	for i := len(parts) - 1; i >= 0; i-- {
		addr, err := netip.ParseAddr(parts[i])
		if err != nil {
			return host
		}
		if !s.isTrustedProxy(addr) {
			return addr.String()
		}
	}
	return host
}

// isTrustedProxy reports whether addr is inside any configured TrustedProxies CIDR.
func (s *Server) isTrustedProxy(addr netip.Addr) bool {
	for _, p := range s.trustedProxies {
		if p.Contains(addr) {
			return true
		}
	}
	return false
}

// savePending stores a pending authorization request, pruning expired entries first.
// When full, it rejects the new request (returns false) instead of evicting active users.
func (s *Server) savePending(req *pendingAuthRequest) bool {
	now := s.now()
	s.pendingMu.Lock()
	defer s.pendingMu.Unlock()
	for id, p := range s.pending {
		if !now.Before(p.expiresAt) {
			delete(s.pending, id)
		}
	}
	if len(s.pending) >= s.maxPending {
		return false
	}
	s.pending[req.id] = req
	return true
}

// getPending retrieves an unexpired pending authorization request by id.
func (s *Server) getPending(id string) *pendingAuthRequest {
	if id == "" {
		return nil
	}
	now := s.now()
	s.pendingMu.Lock()
	defer s.pendingMu.Unlock()
	p, ok := s.pending[id]
	if !ok || !now.Before(p.expiresAt) {
		delete(s.pending, id)
		return nil
	}
	return p
}

// deletePending removes a completed or denied pending authorization request.
func (s *Server) deletePending(id string) {
	s.pendingMu.Lock()
	defer s.pendingMu.Unlock()
	delete(s.pending, id)
}

// redirectWithError redirects back to redirectURI with error, error_description,
// state, and iss (RFC 9207).
func (s *Server) redirectWithError(w http.ResponseWriter, r *http.Request, redirectURI, errCode, desc, state string) {
	dest, _ := url.Parse(redirectURI)
	q := dest.Query()
	q.Set("error", errCode)
	q.Set("error_description", desc)
	q.Set("iss", s.publicURL)
	if state != "" {
		q.Set("state", state)
	}
	dest.RawQuery = q.Encode()
	http.Redirect(w, r, dest.String(), http.StatusFound) //nolint:gosec // redirectURI was validated by MatchRedirectURI against registered client URIs
}

// parseRequestedScopes parses a space-separated OAuth scope list, restricting
// to scopes enabled on this server and defaulting to ["read"].
func (s *Server) parseRequestedScopes(raw string) []string {
	var out []string
	for _, sc := range strings.Fields(raw) {
		if slices.Contains(s.supportedScopes, sc) && !slices.Contains(out, sc) {
			out = append(out, sc)
		}
	}
	if len(out) == 0 {
		return []string{auth.ScopeRead}
	}
	return out
}

// setDiscoveryCORS sets open CORS headers required by browser-based MCP clients
// fetching OAuth metadata and exchanging tokens.
func setDiscoveryCORS(w http.ResponseWriter) {
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Authorization, Content-Type")
}

// writeOAuthJSON encodes payload as JSON with Cache-Control: no-store.
func writeOAuthJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}
