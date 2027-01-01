package todoist

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"
)

// defaultTokenExpirySkew is how far before expiry a cached OAuth 2.0 token is
// proactively refreshed.
const defaultTokenExpirySkew = 30 * time.Second

// defaultTokenMaxResponseBytes caps the response body size read from the OAuth
// 2.0 token endpoint when not explicitly configured.
const defaultTokenMaxResponseBytes int64 = 1 << 20

// OAuthScope constants represent the official Todoist OAuth 2.0 permission
// scopes.
const (
	// OAuthScopeTaskAdd allows creating tasks only (no read or edit access).
	OAuthScopeTaskAdd = "task:add"
	// OAuthScopeDataRead grants read-only access to tasks, projects, labels,
	// and filters.
	OAuthScopeDataRead = "data:read"
	// OAuthScopeDataReadWrite grants read and write access (includes task:add
	// and data:read).
	OAuthScopeDataReadWrite = "data:read_write"
	// OAuthScopeDataDelete grants permission to delete tasks, labels, and
	// filters.
	OAuthScopeDataDelete = "data:delete"
	// OAuthScopeProjectDelete grants permission to delete projects.
	OAuthScopeProjectDelete = "project:delete"
	// OAuthScopeBackupsRead allows listing account backups without interactive
	// MFA.
	OAuthScopeBackupsRead = "backups:read"
)

// OAuthAppType identifies how the OAuth 2.0 application was registered with
// Todoist, which determines the scope separator used in authorization URLs.
type OAuthAppType string

// Supported Todoist OAuth 2.0 application registration types.
const (
	// OAuthAppConsole selects comma-separated scopes ("data:read,data:delete"),
	// required for apps created in the Todoist App Management Console.
	OAuthAppConsole OAuthAppType = "console"
	// OAuthAppDynamic selects space-separated scopes ("data:read data:delete"),
	// required by RFC 6749 for Dynamic Client Registration and MCP clients.
	OAuthAppDynamic OAuthAppType = "dynamic"
)

// OAuthAccessLevel controls the optional Todoist access_level parameter on the
// authorization URL.
type OAuthAccessLevel string

// Supported Todoist OAuth 2.0 access_level values.
const (
	// OAuthAccessLevelFull requests full access within the requested scopes.
	OAuthAccessLevelFull OAuthAccessLevel = "full"
	// OAuthAccessLevelReadOnly requests read-only access.
	OAuthAccessLevelReadOnly OAuthAccessLevel = "read_only"
)

// OAuthClientAuthMethod controls how client credentials are presented to
// POST /oauth/access_token.
type OAuthClientAuthMethod string

// Supported OAuth 2.0 client authentication methods.
const (
	// OAuthClientAuthPost sends client_id and client_secret in the form body.
	OAuthClientAuthPost OAuthClientAuthMethod = "client_secret_post"
	// OAuthClientAuthBasic sends client_id and client_secret in an HTTP Basic
	// Authorization header.
	OAuthClientAuthBasic OAuthClientAuthMethod = "client_secret_basic"
	// OAuthClientAuthNone omits client_secret for public clients using PKCE.
	OAuthClientAuthNone OAuthClientAuthMethod = "none"
)

// PKCE holds a Proof Key for Code Exchange (RFC 7636) verifier and its S256
// challenge pair.
type PKCE struct {
	// Verifier is the secret high-entropy PKCE code_verifier wrapped in
	// [Secret].
	Verifier Secret
	// Challenge is the base64url-encoded SHA-256 code_challenge.
	Challenge string
	// Method is the code_challenge_method ("S256").
	Method string
}

// GeneratePKCE generates a new RFC 7636 PKCE verifier and S256 challenge using
// cryptographically secure randomness.
func GeneratePKCE() (PKCE, error) {
	var raw [32]byte
	if _, err := randRead(raw[:]); err != nil {
		return PKCE{}, fmt.Errorf("todoist: generate pkce verifier: %w", err)
	}
	verifier := base64.RawURLEncoding.EncodeToString(raw[:])
	sum := sha256.Sum256([]byte(verifier))
	challenge := base64.RawURLEncoding.EncodeToString(sum[:])
	return PKCE{
		Verifier:  NewSecret(verifier),
		Challenge: challenge,
		Method:    "S256",
	}, nil
}

// Token represents an OAuth 2.0 access token, optional rotating refresh token,
// granted scope, and expiration timestamp.
type Token struct {
	// AccessToken is the bearer token value wrapped in [Secret].
	AccessToken Secret
	// RefreshToken is the rotating refresh token wrapped in [Secret], when
	// issued by Todoist.
	RefreshToken Secret
	// TokenType is the token type returned by the server (typically "Bearer").
	TokenType string
	// Scope is the effective scope granted by the user (which may be narrower
	// than requested if the user restricted consent to read_only).
	Scope string
	// Expiry is the instant after which the access token should be refreshed. A
	// zero value indicates no known expiration (legacy non-expiring token).
	Expiry time.Time
}

// TokenSource supplies OAuth 2.0 access tokens. Implementations shared with a
// [Client] must be safe for concurrent use.
type TokenSource interface {
	// Token returns a valid [Token], refreshing it if necessary.
	Token(ctx context.Context) (Token, error)
}

// AuthorizeParams configures a Todoist OAuth 2.0 browser authorization URL
// built by [AuthorizeURL].
type AuthorizeParams struct {
	// AuthorizeURL overrides the authorization endpoint URL. Defaults to
	// "https://app.todoist.com/oauth/authorize" when empty.
	AuthorizeURL string
	// ClientID is the OAuth 2.0 client identifier (required).
	ClientID string
	// Scopes is the non-empty list of requested Todoist scopes (required).
	Scopes []string
	// State is the opaque CSRF protection token (required).
	State string
	// RedirectURI is the optional OAuth redirect URI.
	RedirectURI string
	// AppType selects comma-separated ([OAuthAppConsole], default) or
	// space-separated ([OAuthAppDynamic]) scopes.
	AppType OAuthAppType
	// CodeChallenge is the optional PKCE S256 challenge.
	CodeChallenge string
	// AccessLevel optionally requests "full" or "read_only" access.
	AccessLevel OAuthAccessLevel
}

// AuthorizeURL builds a validated Todoist OAuth 2.0 authorization URL with
// state, optional PKCE S256 challenge, and the scope separator required by
// params.AppType.
func AuthorizeURL(params AuthorizeParams) (string, error) {
	rawBase := strings.TrimSpace(params.AuthorizeURL)
	if rawBase == "" {
		rawBase = defaultAuthorizeURL
	}
	u, err := parseAndValidateBaseURL(rawBase)
	if err != nil {
		return "", fmt.Errorf("todoist: invalid authorize url: %w", err)
	}
	if strings.TrimSpace(params.ClientID) == "" {
		return "", errors.New("todoist: oauth2 client id is required")
	}
	if len(params.Scopes) == 0 {
		return "", errors.New("todoist: oauth2 scopes must not be empty")
	}
	if strings.TrimSpace(params.State) == "" {
		return "", errors.New("todoist: oauth2 state is required")
	}

	sep := ","
	switch params.AppType {
	case "", OAuthAppConsole:
		sep = ","
	case OAuthAppDynamic:
		sep = " "
	default:
		return "", fmt.Errorf("todoist: unknown oauth2 app type %q", params.AppType)
	}

	q := url.Values{}
	q.Set("client_id", params.ClientID)
	q.Set("scope", strings.Join(params.Scopes, sep))
	q.Set("state", params.State)
	q.Set("response_type", "code")
	if strings.TrimSpace(params.RedirectURI) != "" {
		q.Set("redirect_uri", params.RedirectURI)
	}
	if strings.TrimSpace(params.CodeChallenge) != "" {
		q.Set("code_challenge", params.CodeChallenge)
		q.Set("code_challenge_method", "S256")
	}
	if params.AccessLevel != "" {
		if params.AccessLevel != OAuthAccessLevelFull && params.AccessLevel != OAuthAccessLevelReadOnly {
			return "", fmt.Errorf("todoist: unknown oauth2 access level %q", params.AccessLevel)
		}
		q.Set("access_level", string(params.AccessLevel))
	}
	u.RawQuery = q.Encode()
	return u.String(), nil
}

// ExchangeCodeParams configures an OAuth 2.0 authorization_code exchange via
// [ExchangeCode].
type ExchangeCodeParams struct {
	// TokenURL overrides the OAuth 2.0 token endpoint URL. Defaults to
	// "https://api.todoist.com/oauth/access_token" when empty.
	TokenURL string
	// ClientID is the OAuth 2.0 client identifier (required).
	ClientID string
	// ClientSecret is the OAuth 2.0 client secret wrapped in [Secret]. Required
	// unless AuthMethod is [OAuthClientAuthNone].
	ClientSecret Secret
	// AuthMethod selects how client credentials are sent. Defaults to
	// [OAuthClientAuthPost].
	AuthMethod OAuthClientAuthMethod
	// Code is the authorization code returned by Todoist (required).
	Code Secret
	// RedirectURI is the redirect URI used in the authorization request, if any.
	RedirectURI string
	// CodeVerifier is the PKCE verifier paired with the authorization challenge,
	// if PKCE was used.
	CodeVerifier Secret
	// HTTPClient is an optional HTTP client copied before use.
	HTTPClient *http.Client
	// Timeout caps the token exchange request. Defaults to 30 seconds.
	Timeout time.Duration
	// MaxResponseBytes caps the response body size. Defaults to 1 MiB.
	MaxResponseBytes int64
	// Now supplies the current time for expiry calculation. Defaults to
	// [time.Now].
	Now func() time.Time
}

// ExchangeCode exchanges an OAuth 2.0 authorization code for an access token
// (and rotating refresh token, when enabled on the app) at
// POST /oauth/access_token.
func ExchangeCode(ctx context.Context, params ExchangeCodeParams) (Token, error) {
	if ctx == nil {
		return Token{}, errors.New("todoist: context must not be nil")
	}
	tokenURL, err := resolveTokenURL(params.TokenURL)
	if err != nil {
		return Token{}, err
	}
	if strings.TrimSpace(params.ClientID) == "" {
		return Token{}, errors.New("todoist: oauth2 client id is required")
	}
	if params.Code.IsZero() {
		return Token{}, errors.New("todoist: oauth2 authorization code is required")
	}
	method, err := normalizeClientAuthMethod(params.AuthMethod, params.ClientSecret)
	if err != nil {
		return Token{}, err
	}
	timeout, maxBytes, nowFn, err := normalizeTokenHTTPConfig(params.Timeout, params.MaxResponseBytes, params.Now)
	if err != nil {
		return Token{}, err
	}

	form := url.Values{}
	form.Set("grant_type", "authorization_code")
	form.Set("code", params.Code.Reveal())
	if strings.TrimSpace(params.RedirectURI) != "" {
		form.Set("redirect_uri", params.RedirectURI)
	}
	if !params.CodeVerifier.IsZero() {
		form.Set("code_verifier", params.CodeVerifier.Reveal())
	}

	secrets := []Secret{params.Code, params.ClientSecret, params.CodeVerifier}
	return postOAuthToken(ctx, oauthTokenCall{
		tokenURL:         tokenURL,
		clientID:         params.ClientID,
		clientSecret:     params.ClientSecret,
		authMethod:       method,
		form:             form,
		httpClient:       cloneHTTPClient(params.HTTPClient),
		timeout:          timeout,
		maxResponseBytes: maxBytes,
		now:              nowFn,
		secrets:          secrets,
	})
}

// RefreshTokenConfig configures a concurrent-safe rotating OAuth 2.0
// [TokenSource] created by [RefreshTokenSource].
type RefreshTokenConfig struct {
	// TokenURL overrides the OAuth 2.0 token endpoint URL. Defaults to
	// "https://api.todoist.com/oauth/access_token" when empty.
	TokenURL string
	// ClientID is the OAuth 2.0 client identifier (required).
	ClientID string
	// ClientSecret is the OAuth 2.0 client secret wrapped in [Secret]. Required
	// unless AuthMethod is [OAuthClientAuthNone].
	ClientSecret Secret
	// AuthMethod selects how client credentials are sent. Defaults to
	// [OAuthClientAuthPost].
	AuthMethod OAuthClientAuthMethod
	// InitialToken is the starting OAuth 2.0 token (containing at least an
	// AccessToken or a RefreshToken).
	InitialToken Token
	// OnTokenRefresh is called with the newly rotated [Token] after every
	// successful refresh so the caller can persist the new refresh token.
	OnTokenRefresh func(Token)
	// HTTPClient is an optional HTTP client copied before use.
	HTTPClient *http.Client
	// Timeout is the maximum duration for each refresh request. Defaults to 30s.
	Timeout time.Duration
	// ExpirySkew is how early before expiry a cached token is proactively
	// refreshed. Defaults to 30s.
	ExpirySkew time.Duration
	// MaxResponseBytes caps the token response body size. Defaults to 1 MiB.
	MaxResponseBytes int64
	// Now returns the current time. Defaults to [time.Now].
	Now func() time.Time
}

// RefreshTokenSource returns a concurrent-safe [TokenSource] (also
// implementing [TokenInvalidator]) that caches the active Todoist OAuth 2.0
// access token and performs single-flight rotating refresh_token exchanges
// whenever the token expires or is invalidated after HTTP 401.
func RefreshTokenSource(cfg RefreshTokenConfig) (TokenSource, error) {
	tokenURL, err := resolveTokenURL(cfg.TokenURL)
	if err != nil {
		return nil, err
	}
	if strings.TrimSpace(cfg.ClientID) == "" {
		return nil, errors.New("todoist: oauth2 client id is required")
	}
	if cfg.InitialToken.AccessToken.IsZero() && cfg.InitialToken.RefreshToken.IsZero() {
		return nil, errors.New("todoist: oauth2 initial token requires access_token or refresh_token")
	}
	method, err := normalizeClientAuthMethod(cfg.AuthMethod, cfg.ClientSecret)
	if err != nil {
		return nil, err
	}
	if cfg.ExpirySkew < 0 {
		return nil, errors.New("todoist: oauth2 expiry skew must be non-negative")
	}
	timeout, maxBytes, nowFn, err := normalizeTokenHTTPConfig(cfg.Timeout, cfg.MaxResponseBytes, cfg.Now)
	if err != nil {
		return nil, err
	}
	skew := cfg.ExpirySkew
	if skew == 0 {
		skew = defaultTokenExpirySkew
	}

	return &refreshTokenSource{
		tokenURL:         tokenURL,
		clientID:         cfg.ClientID,
		clientSecret:     cfg.ClientSecret,
		authMethod:       method,
		onTokenRefresh:   cfg.OnTokenRefresh,
		httpClient:       cloneHTTPClient(cfg.HTTPClient),
		timeout:          timeout,
		skew:             skew,
		maxResponseBytes: maxBytes,
		now:              nowFn,
		token:            cfg.InitialToken,
	}, nil
}

// tokenCall tracks an in-flight single-flight OAuth 2.0 refresh.
type tokenCall struct {
	// done is closed once token and err have been populated.
	done chan struct{}
	// token holds the refreshed token on success.
	token Token
	// err holds the refresh error on failure.
	err error
}

// refreshTokenSource implements [TokenSource] and [TokenInvalidator] with
// single-flight rotating refresh token exchanges.
type refreshTokenSource struct {
	// tokenURL is the validated OAuth 2.0 token endpoint URL.
	tokenURL string
	// clientID is the OAuth 2.0 client identifier.
	clientID string
	// clientSecret is the OAuth 2.0 client secret.
	clientSecret Secret
	// authMethod controls how client credentials are sent.
	authMethod OAuthClientAuthMethod
	// onTokenRefresh notifies the caller whenever a new token is obtained.
	onTokenRefresh func(Token)
	// httpClient is the private HTTP client copy used for token refreshes.
	httpClient *http.Client
	// timeout bounds each token refresh HTTP request.
	timeout time.Duration
	// skew is the proactive refresh margin before expiry.
	skew time.Duration
	// maxResponseBytes caps the token response body size.
	maxResponseBytes int64
	// now supplies the current time.
	now func() time.Time

	// mu guards token and inFlight.
	mu sync.Mutex
	// token is the active cached token.
	token Token
	// inFlight tracks an active single-flight refresh, if any.
	inFlight *tokenCall
}

// Token returns the cached token if valid, or joins a single in-flight refresh
// using the current rotating refresh token.
func (s *refreshTokenSource) Token(ctx context.Context) (Token, error) {
	if ctx == nil {
		return Token{}, errors.New("todoist: context must not be nil")
	}
	if err := ctx.Err(); err != nil {
		return Token{}, fmt.Errorf("todoist: token context canceled: %w", err)
	}

	s.mu.Lock()
	if s.isTokenValidLocked(s.token) {
		tok := s.token
		s.mu.Unlock()
		return tok, nil
	}
	if s.token.RefreshToken.IsZero() {
		s.mu.Unlock()
		return Token{}, errors.New("todoist: oauth2 access token expired and no refresh_token is available")
	}
	call := s.inFlight
	if call == nil {
		refreshTok := s.token.RefreshToken
		call = &tokenCall{done: make(chan struct{})}
		s.inFlight = call
		go s.refresh(call, refreshTok) //nolint:gosec,contextcheck // detached bounded context prevents one canceled caller from failing concurrent waiters
	}
	s.mu.Unlock()

	select {
	case <-ctx.Done():
		return Token{}, fmt.Errorf("todoist: waiting for token: %w", ctx.Err())
	case <-call.done:
		return call.token, call.err
	}
}

// Invalidate discards the cached access token when it still matches
// failedToken, preserving the rotating refresh token so the next call refreshes.
func (s *refreshTokenSource) Invalidate(failedToken string) {
	if failedToken == "" {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.token.AccessToken.Reveal() == failedToken {
		s.token.AccessToken = Secret{}
		s.token.Expiry = time.Time{}
	}
}

// isTokenValidLocked reports whether tok has a non-empty access token that is
// not within the proactive refresh skew window. Caller must hold s.mu.
func (s *refreshTokenSource) isTokenValidLocked(tok Token) bool {
	if tok.AccessToken.IsZero() {
		return false
	}
	if tok.Expiry.IsZero() {
		return true
	}
	return s.now().Add(s.skew).Before(tok.Expiry)
}

// refresh executes a single rotating refresh_token grant and notifies
// onTokenRefresh on success.
func (s *refreshTokenSource) refresh(call *tokenCall, refreshTok Secret) {
	fetchCtx, cancel := context.WithTimeout(context.Background(), s.timeout)
	defer cancel()

	form := url.Values{}
	form.Set("grant_type", "refresh_token")
	form.Set("refresh_token", refreshTok.Reveal())

	tok, err := postOAuthToken(fetchCtx, oauthTokenCall{
		tokenURL:         s.tokenURL,
		clientID:         s.clientID,
		clientSecret:     s.clientSecret,
		authMethod:       s.authMethod,
		form:             form,
		httpClient:       s.httpClient,
		timeout:          s.timeout,
		maxResponseBytes: s.maxResponseBytes,
		now:              s.now,
		secrets:          []Secret{refreshTok, s.clientSecret},
	})

	var notify func(Token)
	s.mu.Lock()
	if err == nil {
		// Keep previous refresh token only if server omitted a rotated one.
		if tok.RefreshToken.IsZero() {
			tok.RefreshToken = refreshTok
		}
		s.token = tok
		notify = s.onTokenRefresh
	}
	s.inFlight = nil
	s.mu.Unlock()

	if notify != nil {
		notify(tok)
	}
	call.token = tok
	call.err = err
	close(call.done)
}

// oauthTokenCall bundles parameters for postOAuthToken.
type oauthTokenCall struct {
	// tokenURL is the OAuth 2.0 token endpoint URL.
	tokenURL string
	// clientID is the OAuth 2.0 client identifier.
	clientID string
	// clientSecret is the OAuth 2.0 client secret.
	clientSecret Secret
	// authMethod selects how client credentials are sent.
	authMethod OAuthClientAuthMethod
	// form holds the application/x-www-form-urlencoded grant parameters.
	form url.Values
	// httpClient is the private HTTP client used for the request.
	httpClient *http.Client
	// timeout bounds the HTTP request.
	timeout time.Duration
	// maxResponseBytes caps the response body size.
	maxResponseBytes int64
	// now supplies the current time.
	now func() time.Time
	// secrets lists request secrets to redact if echoed in an error response.
	secrets []Secret
}

// oauthTokenResponse models the JSON body returned by POST /oauth/access_token.
type oauthTokenResponse struct {
	// AccessToken is the issued bearer token string.
	AccessToken string `json:"access_token"`
	// RefreshToken is the optional rotating refresh token string.
	RefreshToken string `json:"refresh_token"`
	// TokenType is the token type (typically "Bearer").
	TokenType string `json:"token_type"`
	// Scope is the granted scope string.
	Scope string `json:"scope"`
	// ExpiresIn is the token lifetime in seconds.
	ExpiresIn int64 `json:"expires_in"`
}

// postOAuthToken sends a form-encoded POST request to the OAuth 2.0 token
// endpoint and decodes a [Token], using buildAPIError so echoed secrets are
// redacted on error.
func postOAuthToken(ctx context.Context, call oauthTokenCall) (Token, error) {
	reqCtx, cancel := context.WithTimeout(withNoRedirect(ctx), call.timeout)
	defer cancel()

	switch call.authMethod {
	case OAuthClientAuthPost:
		call.form.Set("client_id", call.clientID)
		call.form.Set("client_secret", call.clientSecret.Reveal())
	case OAuthClientAuthNone:
		call.form.Set("client_id", call.clientID)
	}

	req, _ := http.NewRequestWithContext(reqCtx, http.MethodPost, call.tokenURL, strings.NewReader(call.form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Accept", "application/json")
	if call.authMethod == OAuthClientAuthBasic {
		req.SetBasicAuth(url.QueryEscape(call.clientID), url.QueryEscape(call.clientSecret.Reveal()))
	}

	secrets := collectRequestSecrets(req, call.secrets)
	started := call.now()
	resp, err := call.httpClient.Do(req) //nolint:bodyclose // closed via drainAndClose
	if err != nil {
		return Token{}, sanitizeURLError(err)
	}
	defer drainAndClose(resp.Body)

	failed := resp.StatusCode < 200 || resp.StatusCode >= 300
	var body []byte
	var readErr error
	if failed {
		body, _ = io.ReadAll(io.LimitReader(resp.Body, maxErrorBodyBytes))
	} else {
		body, readErr = readLimitedBody(resp.Body, call.maxResponseBytes)
	}
	if readErr != nil {
		return Token{}, readErr
	}
	if failed {
		return Token{}, buildAPIError(resp.StatusCode, resp.Header, body, extractRequestID(resp.Header), call.now(), secrets)
	}

	var payload oauthTokenResponse
	if err := decodeJSON(bytes.NewReader(body), &payload); err != nil {
		return Token{}, fmt.Errorf("todoist: decode token response: %w", err)
	}
	if payload.AccessToken == "" {
		return Token{}, errors.New("todoist: token response missing access_token")
	}

	tok := Token{
		AccessToken: NewSecret(payload.AccessToken),
		TokenType:   payload.TokenType,
		Scope:       payload.Scope,
	}
	if payload.RefreshToken != "" {
		tok.RefreshToken = NewSecret(payload.RefreshToken)
	}
	if payload.ExpiresIn > 0 {
		tok.Expiry = started.Add(time.Duration(payload.ExpiresIn) * time.Second)
	}
	return tok, nil
}

// resolveTokenURL validates rawURL or defaults to defaultTokenURL.
func resolveTokenURL(rawURL string) (string, error) {
	if strings.TrimSpace(rawURL) == "" {
		rawURL = defaultTokenURL
	}
	parsed, err := parseAndValidateBaseURL(rawURL)
	if err != nil {
		return "", fmt.Errorf("todoist: invalid token url: %w", err)
	}
	return parsed.String(), nil
}

// normalizeClientAuthMethod validates authMethod and checks that clientSecret
// is present when required.
func normalizeClientAuthMethod(method OAuthClientAuthMethod, clientSecret Secret) (OAuthClientAuthMethod, error) {
	if method == "" {
		method = OAuthClientAuthPost
	}
	switch method {
	case OAuthClientAuthPost, OAuthClientAuthBasic:
		if clientSecret.IsZero() {
			return "", errors.New("todoist: oauth2 client secret is required")
		}
		return method, nil
	case OAuthClientAuthNone:
		return method, nil
	default:
		return "", fmt.Errorf("todoist: unknown oauth2 client auth method %q", method)
	}
}

// normalizeTokenHTTPConfig validates and defaults timeout, maxResponseBytes,
// and nowFn for OAuth 2.0 token requests.
func normalizeTokenHTTPConfig(timeout time.Duration, maxBytes int64, nowFn func() time.Time) (time.Duration, int64, func() time.Time, error) {
	if timeout < 0 {
		return 0, 0, nil, errors.New("todoist: oauth2 timeout must be positive")
	}
	if maxBytes < 0 {
		return 0, 0, nil, errors.New("todoist: oauth2 max response bytes must be positive")
	}
	if timeout == 0 {
		timeout = defaultTimeout
	}
	if maxBytes == 0 {
		maxBytes = defaultTokenMaxResponseBytes
	}
	if nowFn == nil {
		nowFn = time.Now
	}
	return timeout, maxBytes, nowFn, nil
}
