package mautic

import (
	"bytes"
	"context"
	"crypto/hmac"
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

// defaultTokenMaxResponseBytes caps the response body size read from a token
// endpoint when MaxResponseBytes is zero.
const defaultTokenMaxResponseBytes int64 = 1 << 20

// Token represents an OAuth 2.0 token set returned by Mautic.
type Token struct {
	// AccessToken is the bearer token value wrapped in [Secret].
	AccessToken Secret
	// RefreshToken is the rotating refresh token returned by authorization_code
	// and refresh_token grants, wrapped in [Secret].
	RefreshToken Secret
	// TokenType is the token type reported by the server (usually "bearer").
	TokenType string
	// Scope is the optional OAuth 2.0 scope string reported by the server.
	Scope string
	// Expiry is the instant after which the token should no longer be used. A
	// zero value indicates the token has no known expiration.
	Expiry time.Time
}

// TokenCallback is invoked whenever an OAuth 2.0 [TokenSource] obtains a new
// or rotated [Token], allowing callers to persist updated tokens.
type TokenCallback func(Token)

// TokenSource supplies OAuth 2.0 access tokens. Implementations shared with a
// [Client] must be safe for concurrent use.
type TokenSource interface {
	// Token returns a valid [Token], refreshing it if necessary.
	Token(ctx context.Context) (Token, error)
}

// ClientCredentialsConfig configures an OAuth 2.0 client credentials
// [TokenSource] created by [ClientCredentials].
type ClientCredentialsConfig struct {
	// TokenURL is the OAuth 2.0 token endpoint URL (for example,
	// "https://mautic.example.com/oauth/v2/token").
	TokenURL string
	// ClientID is the OAuth 2.0 client identifier.
	ClientID string
	// ClientSecret is the OAuth 2.0 client secret wrapped in [Secret].
	ClientSecret Secret
	// Scopes is an optional list of OAuth 2.0 scopes to request.
	Scopes []string
	// AuthInHeader sends client_id and client_secret using HTTP Basic Auth
	// instead of the form body when true. Mautic accepts form body by default.
	AuthInHeader bool
	// AllowInsecureHTTP allows plain HTTP token URLs on non-loopback hosts.
	AllowInsecureHTTP bool
	// HTTPClient is an optional HTTP client used for token requests. It is
	// copied before use and never mutated.
	HTTPClient *http.Client
	// Timeout is the maximum duration for each token endpoint request. Defaults
	// to 30 seconds when zero.
	Timeout time.Duration
	// ExpirySkew is how early before expiry a cached token is refreshed.
	// Defaults to 30 seconds when zero.
	ExpirySkew time.Duration
	// MaxResponseBytes caps the token response body size. Defaults to 1 MiB when
	// zero.
	MaxResponseBytes int64
	// OnToken is called synchronously whenever a fresh token is fetched.
	OnToken TokenCallback
	// Now returns the current time. Defaults to [time.Now] when nil.
	Now func() time.Time
}

// ClientCredentials returns a concurrent-safe [TokenSource] that fetches and
// caches OAuth 2.0 tokens using the client_credentials grant. Only one refresh
// runs at a time; concurrent callers wait while respecting their own contexts,
// and canceling one caller does not abort the refresh for others.
func ClientCredentials(cfg ClientCredentialsConfig) (TokenSource, error) {
	parsedURL, err := parseTokenEndpointURL(cfg.TokenURL, cfg.AllowInsecureHTTP)
	if err != nil {
		return nil, err
	}
	if strings.TrimSpace(cfg.ClientID) == "" {
		return nil, errors.New("mautic: oauth2 client id is empty")
	}
	if cfg.ClientSecret.IsZero() {
		return nil, errors.New("mautic: oauth2 client secret is empty")
	}
	timeout, skew, maxBytes, nowFn, err := normalizeOAuthTiming(cfg.Timeout, cfg.ExpirySkew, cfg.MaxResponseBytes, cfg.Now)
	if err != nil {
		return nil, err
	}

	scopes := make([]string, len(cfg.Scopes))
	copy(scopes, cfg.Scopes)

	return &oauthTokenSource{
		tokenURL:         parsedURL.String(),
		clientID:         cfg.ClientID,
		clientSecret:     cfg.ClientSecret,
		scopes:           scopes,
		authInHeader:     cfg.AuthInHeader,
		grantType:        "client_credentials",
		httpClient:       cloneHTTPClient(cfg.HTTPClient),
		timeout:          timeout,
		skew:             skew,
		maxResponseBytes: maxBytes,
		onToken:          cfg.OnToken,
		now:              nowFn,
		newRequest:       http.NewRequestWithContext,
	}, nil
}

// AuthorizationCodeConfig configures the OAuth 2.0 authorization code flow
// helpers [AuthorizationCodeURL] and [ExchangeAuthorizationCode].
type AuthorizationCodeConfig struct {
	// AuthorizeURL is the Mautic authorize endpoint URL (for example,
	// "https://mautic.example.com/oauth/v2/authorize").
	AuthorizeURL string
	// TokenURL is the Mautic token endpoint URL (for example,
	// "https://mautic.example.com/oauth/v2/token").
	TokenURL string
	// ClientID is the OAuth 2.0 client identifier.
	ClientID string
	// ClientSecret is the OAuth 2.0 client secret wrapped in [Secret].
	ClientSecret Secret
	// RedirectURI is the registered callback URL.
	RedirectURI string
	// Scopes is an optional list of scopes.
	Scopes []string
	// AuthInHeader sends client credentials in the Authorization header instead
	// of the form body when exchanging the code.
	AuthInHeader bool
	// AllowInsecureHTTP allows plain HTTP endpoint URLs on non-loopback hosts.
	AllowInsecureHTTP bool
	// HTTPClient is an optional HTTP client used for token exchange.
	HTTPClient *http.Client
	// Timeout bounds the token exchange HTTP request. Defaults to 30 seconds.
	Timeout time.Duration
	// MaxResponseBytes caps the token response body size. Defaults to 1 MiB.
	MaxResponseBytes int64
	// Now returns the current time. Defaults to [time.Now].
	Now func() time.Time
}

// AuthorizationCodeURL builds the Mautic OAuth 2.0 authorization URL. A
// non-empty CSRF state value is required.
func AuthorizationCodeURL(cfg AuthorizationCodeConfig, state string) (string, error) {
	parsedURL, err := parseTokenEndpointURL(cfg.AuthorizeURL, cfg.AllowInsecureHTTP)
	if err != nil {
		return "", fmt.Errorf("mautic: invalid authorize url: %w", err)
	}
	if strings.TrimSpace(cfg.ClientID) == "" {
		return "", errors.New("mautic: oauth2 client id is empty")
	}
	if strings.TrimSpace(cfg.RedirectURI) == "" {
		return "", errors.New("mautic: oauth2 redirect uri is empty")
	}
	if strings.TrimSpace(state) == "" {
		return "", errors.New("mautic: oauth2 state is required")
	}
	q := url.Values{}
	q.Set("grant_type", "authorization_code")
	q.Set("client_id", cfg.ClientID)
	q.Set("redirect_uri", cfg.RedirectURI)
	q.Set("response_type", "code")
	q.Set("state", state)
	if len(cfg.Scopes) > 0 {
		q.Set("scope", strings.Join(cfg.Scopes, " "))
	}
	parsedURL.RawQuery = q.Encode()
	return parsedURL.String(), nil
}

// ExchangeAuthorizationCode exchanges an OAuth 2.0 authorization code for an
// access token and refresh token at [AuthorizationCodeConfig.TokenURL].
func ExchangeAuthorizationCode(ctx context.Context, cfg AuthorizationCodeConfig, code string) (Token, error) {
	if ctx == nil {
		return Token{}, errors.New("mautic: context must not be nil")
	}
	parsedURL, err := parseTokenEndpointURL(cfg.TokenURL, cfg.AllowInsecureHTTP)
	if err != nil {
		return Token{}, err
	}
	if strings.TrimSpace(cfg.ClientID) == "" {
		return Token{}, errors.New("mautic: oauth2 client id is empty")
	}
	if cfg.ClientSecret.IsZero() {
		return Token{}, errors.New("mautic: oauth2 client secret is empty")
	}
	if strings.TrimSpace(cfg.RedirectURI) == "" {
		return Token{}, errors.New("mautic: oauth2 redirect uri is empty")
	}
	if strings.TrimSpace(code) == "" {
		return Token{}, errors.New("mautic: oauth2 authorization code is empty")
	}
	timeout, _, maxBytes, nowFn, err := normalizeOAuthTiming(cfg.Timeout, 0, cfg.MaxResponseBytes, cfg.Now)
	if err != nil {
		return Token{}, err
	}

	reqCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	form := url.Values{}
	form.Set("grant_type", "authorization_code")
	form.Set("code", code)
	form.Set("redirect_uri", cfg.RedirectURI)
	return postOAuthToken(reqCtx, cloneHTTPClient(cfg.HTTPClient), http.NewRequestWithContext, parsedURL.String(), cfg.ClientID, cfg.ClientSecret, cfg.AuthInHeader, form, maxBytes, nowFn)
}

// RefreshTokenConfig configures an OAuth 2.0 refresh token [TokenSource]
// created by [RefreshTokenSource].
type RefreshTokenConfig struct {
	// TokenURL is the OAuth 2.0 token endpoint URL.
	TokenURL string
	// ClientID is the OAuth 2.0 client identifier.
	ClientID string
	// ClientSecret is the OAuth 2.0 client secret wrapped in [Secret].
	ClientSecret Secret
	// InitialToken is the starting token set. It must contain either a valid
	// AccessToken or a RefreshToken.
	InitialToken Token
	// RedirectURI is optional; included if configured on the Mautic client.
	RedirectURI string
	// AuthInHeader sends client credentials in HTTP Basic Auth instead of the
	// form body when true.
	AuthInHeader bool
	// AllowInsecureHTTP allows plain HTTP token URLs on non-loopback hosts.
	AllowInsecureHTTP bool
	// HTTPClient is an optional HTTP client used for token refresh requests.
	HTTPClient *http.Client
	// Timeout bounds each refresh HTTP request. Defaults to 30 seconds.
	Timeout time.Duration
	// ExpirySkew is how early before expiry a cached token is refreshed.
	// Defaults to 30 seconds.
	ExpirySkew time.Duration
	// MaxResponseBytes caps the token response body size. Defaults to 1 MiB.
	MaxResponseBytes int64
	// OnToken is called whenever a refresh succeeds, delivering the rotated
	// access and refresh tokens to the caller.
	OnToken TokenCallback
	// Now returns the current time. Defaults to [time.Now].
	Now func() time.Time
}

// RefreshTokenSource returns a concurrent-safe [TokenSource] that caches
// [RefreshTokenConfig.InitialToken] and refreshes it using the refresh_token
// grant when expired, applying refresh token rotation automatically and
// delivering each new token to [RefreshTokenConfig.OnToken].
func RefreshTokenSource(cfg RefreshTokenConfig) (TokenSource, error) {
	parsedURL, err := parseTokenEndpointURL(cfg.TokenURL, cfg.AllowInsecureHTTP)
	if err != nil {
		return nil, err
	}
	if strings.TrimSpace(cfg.ClientID) == "" {
		return nil, errors.New("mautic: oauth2 client id is empty")
	}
	if cfg.ClientSecret.IsZero() {
		return nil, errors.New("mautic: oauth2 client secret is empty")
	}
	if cfg.InitialToken.AccessToken.IsZero() && cfg.InitialToken.RefreshToken.IsZero() {
		return nil, errors.New("mautic: oauth2 initial token must include access_token or refresh_token")
	}
	timeout, skew, maxBytes, nowFn, err := normalizeOAuthTiming(cfg.Timeout, cfg.ExpirySkew, cfg.MaxResponseBytes, cfg.Now)
	if err != nil {
		return nil, err
	}

	return &oauthTokenSource{
		tokenURL:         parsedURL.String(),
		clientID:         cfg.ClientID,
		clientSecret:     cfg.ClientSecret,
		redirectURI:      cfg.RedirectURI,
		authInHeader:     cfg.AuthInHeader,
		grantType:        "refresh_token",
		httpClient:       cloneHTTPClient(cfg.HTTPClient),
		timeout:          timeout,
		skew:             skew,
		maxResponseBytes: maxBytes,
		onToken:          cfg.OnToken,
		now:              nowFn,
		newRequest:       http.NewRequestWithContext,
		token:            cfg.InitialToken,
	}, nil
}

// parseTokenEndpointURL validates an OAuth 2.0 endpoint URL without stripping
// any path suffix.
func parseTokenEndpointURL(rawURL string, allowInsecure bool) (*url.URL, error) {
	trimmed := strings.TrimSpace(rawURL)
	if trimmed == "" {
		return nil, errors.New("mautic: invalid token url: url must not be empty")
	}
	u, err := url.Parse(trimmed)
	if err != nil {
		return nil, errors.New("mautic: invalid token url: url is malformed")
	}
	scheme := strings.ToLower(u.Scheme)
	if scheme != "https" && scheme != "http" {
		return nil, fmt.Errorf("mautic: invalid token url: unsupported url scheme %q", u.Scheme)
	}
	host := u.Hostname()
	if host == "" {
		return nil, errors.New("mautic: invalid token url: url must include a host")
	}
	if scheme == "http" && !allowInsecure && !isLoopbackHost(host) {
		return nil, errors.New("mautic: invalid token url: insecure http url is only allowed for loopback hosts")
	}
	if u.User != nil {
		return nil, errors.New("mautic: invalid token url: url must not contain userinfo")
	}
	if u.RawQuery != "" || strings.Contains(trimmed, "?") {
		return nil, errors.New("mautic: invalid token url: url must not contain a query string")
	}
	if u.Fragment != "" || strings.Contains(trimmed, "#") {
		return nil, errors.New("mautic: invalid token url: url must not contain a fragment")
	}
	u.Scheme = scheme
	return u, nil
}

// normalizeOAuthTiming validates and defaults OAuth 2.0 timing and limit settings.
func normalizeOAuthTiming(
	timeout time.Duration,
	skew time.Duration,
	maxBytes int64,
	nowFn func() time.Time,
) (time.Duration, time.Duration, int64, func() time.Time, error) {
	if timeout < 0 {
		return 0, 0, 0, nil, errors.New("mautic: oauth2 timeout must be positive")
	}
	if skew < 0 {
		return 0, 0, 0, nil, errors.New("mautic: oauth2 expiry skew must be non-negative")
	}
	if maxBytes < 0 {
		return 0, 0, 0, nil, errors.New("mautic: oauth2 max response bytes must be positive")
	}
	if timeout == 0 {
		timeout = defaultTimeout
	}
	if skew == 0 {
		skew = defaultTokenExpirySkew
	}
	if maxBytes == 0 {
		maxBytes = defaultTokenMaxResponseBytes
	}
	if nowFn == nil {
		nowFn = time.Now
	}
	return timeout, skew, maxBytes, nowFn, nil
}

// tokenCall tracks an in-flight OAuth 2.0 token refresh shared by concurrent
// callers.
type tokenCall struct {
	// done is closed once token and err have been populated.
	done chan struct{}
	// token holds the refreshed token on success.
	token Token
	// err holds the refresh error on failure.
	err error
}

// oauthTokenSource implements [TokenSource] with caching, single-flight
// refresh, refresh token rotation, and token callback notifications.
type oauthTokenSource struct {
	// tokenURL is the validated OAuth 2.0 token endpoint URL.
	tokenURL string
	// clientID is the OAuth 2.0 client identifier.
	clientID string
	// clientSecret is the OAuth 2.0 client secret.
	clientSecret Secret
	// scopes is the optional list of requested scopes.
	scopes []string
	// redirectURI is the optional redirect URI for refresh_token grants.
	redirectURI string
	// authInHeader controls whether client credentials use Basic Auth header.
	authInHeader bool
	// grantType is either "client_credentials" or "refresh_token".
	grantType string
	// httpClient is the private HTTP client copy used for token requests.
	httpClient *http.Client
	// timeout bounds each token endpoint HTTP request.
	timeout time.Duration
	// skew is the safety margin subtracted from token expiry.
	skew time.Duration
	// maxResponseBytes limits the bytes read from the token response body.
	maxResponseBytes int64
	// onToken is invoked whenever a new token is fetched.
	onToken TokenCallback
	// now supplies the current time for expiry checks.
	now func() time.Time
	// newRequest builds an *http.Request; defaults to http.NewRequestWithContext.
	newRequest func(ctx context.Context, method, url string, body io.Reader) (*http.Request, error)

	// mu guards token and inFlight.
	mu sync.Mutex
	// token is the most recently cached token.
	token Token
	// inFlight points to the active refresh call, if any.
	inFlight *tokenCall
}

// Token returns a cached token if valid, or joins a single in-flight refresh.
func (s *oauthTokenSource) Token(ctx context.Context) (Token, error) {
	if ctx == nil {
		return Token{}, errors.New("mautic: context must not be nil")
	}
	if err := ctx.Err(); err != nil {
		return Token{}, fmt.Errorf("mautic: token context canceled: %w", err)
	}

	s.mu.Lock()
	if s.isTokenValidLocked(s.token) {
		tok := s.token
		s.mu.Unlock()
		return tok, nil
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
		return Token{}, fmt.Errorf("mautic: waiting for token: %w", ctx.Err())
	case <-call.done:
		return call.token, call.err
	}
}

// invalidateToken discards the cached access token if and only if it still
// matches tok, while preserving any refresh token so a late 401 from an older
// request cannot wipe out a newer token refreshed concurrently.
func (s *oauthTokenSource) invalidateToken(tok Secret) {
	if tok.IsZero() {
		return
	}
	s.mu.Lock()
	if !s.token.AccessToken.IsZero() && hmac.Equal([]byte(s.token.AccessToken.Reveal()), []byte(tok.Reveal())) {
		s.token.AccessToken = Secret{}
		s.token.Expiry = time.Time{}
	}
	s.mu.Unlock()
}

// isTokenValidLocked reports whether tok has a non-empty AccessToken and is
// not within the refresh skew window. Caller must hold s.mu.
func (s *oauthTokenSource) isTokenValidLocked(tok Token) bool {
	if tok.AccessToken.IsZero() {
		return false
	}
	if tok.Expiry.IsZero() {
		return true
	}
	return s.now().Add(s.skew).Before(tok.Expiry)
}

// refresh executes a single OAuth 2.0 token request using a detached bounded
// context so that canceling one waiting caller does not fail other waiters.
func (s *oauthTokenSource) refresh(call *tokenCall, currentRefresh Secret) {
	fetchCtx, cancel := context.WithTimeout(context.Background(), s.timeout)
	defer cancel()

	tok, err := s.fetchToken(fetchCtx, currentRefresh)

	if err == nil && s.grantType == "refresh_token" && tok.RefreshToken.IsZero() {
		// Preserve existing refresh token if the server did not rotate it.
		tok.RefreshToken = currentRefresh
	}

	s.mu.Lock()
	if err == nil {
		s.token = tok
	}
	s.inFlight = nil
	s.mu.Unlock()

	if err == nil && s.onToken != nil {
		s.onToken(tok)
	}

	call.token = tok
	call.err = err
	close(call.done)
}

// oauthTokenResponse models the JSON body returned by an OAuth 2.0 token
// endpoint.
type oauthTokenResponse struct {
	// AccessToken is the issued bearer token string.
	AccessToken string `json:"access_token"`
	// RefreshToken is the issued or rotated refresh token string.
	RefreshToken string `json:"refresh_token"`
	// TokenType is the token type (usually "bearer").
	TokenType string `json:"token_type"`
	// Scope is the granted scope string.
	Scope string `json:"scope"`
	// ExpiresIn is the token lifetime in seconds.
	ExpiresIn int64 `json:"expires_in"`
	// Error is the OAuth 2.0 error code when the token request fails.
	Error string `json:"error"`
	// ErrorDescription is the human-readable OAuth 2.0 error description.
	ErrorDescription string `json:"error_description"`
}

// fetchToken builds the grant-specific form body and executes the token request.
func (s *oauthTokenSource) fetchToken(ctx context.Context, currentRefresh Secret) (Token, error) {
	form := url.Values{}
	form.Set("grant_type", s.grantType)
	if s.grantType == "refresh_token" {
		if currentRefresh.IsZero() {
			return Token{}, errors.New("mautic: oauth2 refresh token is empty")
		}
		form.Set("refresh_token", currentRefresh.Reveal())
		if s.redirectURI != "" {
			form.Set("redirect_uri", s.redirectURI)
		}
	} else if len(s.scopes) > 0 {
		form.Set("scope", strings.Join(s.scopes, " "))
	}

	return postOAuthToken(ctx, s.httpClient, s.newRequest, s.tokenURL, s.clientID, s.clientSecret, s.authInHeader, form, s.maxResponseBytes, s.now)
}

// postOAuthToken executes a POST request to tokenURL and parses the OAuth 2.0
// token response or error payload.
func postOAuthToken(
	ctx context.Context,
	hc *http.Client,
	newReq func(context.Context, string, string, io.Reader) (*http.Request, error),
	tokenURL string,
	clientID string,
	clientSecret Secret,
	authInHeader bool,
	form url.Values,
	maxBytes int64,
	nowFn func() time.Time,
) (Token, error) {
	if !authInHeader {
		form.Set("client_id", clientID)
		form.Set("client_secret", clientSecret.Reveal())
	}

	req, err := newReq(ctx, http.MethodPost, tokenURL, strings.NewReader(form.Encode()))
	if err != nil {
		return Token{}, fmt.Errorf("mautic: build token request: %w", err)
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Accept", "application/json")
	if authInHeader {
		req.SetBasicAuth(url.QueryEscape(clientID), url.QueryEscape(clientSecret.Reveal()))
	}

	started := nowFn()
	resp, err := hc.Do(req) //nolint:bodyclose // closed via drainAndClose
	if err != nil {
		return Token{}, sanitizeURLError(err)
	}
	defer drainAndClose(resp.Body)

	body, err := readLimitedBody(resp.Body, maxBytes)
	if err != nil {
		return Token{}, err
	}

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		apiErr := parseAPIError(resp.StatusCode, resp.Header, body, extractRequestID(resp.Header), nowFn())
		secrets := collectRequestSecrets(req, nil)
		secrets = append(secrets, clientSecret.Reveal(), form.Get("refresh_token"), form.Get("password"))
		if clientID != "" && !clientSecret.IsZero() {
			rawBasic := base64.StdEncoding.EncodeToString([]byte(clientID + ":" + clientSecret.Reveal()))
			encBasic := base64.StdEncoding.EncodeToString([]byte(url.QueryEscape(clientID) + ":" + url.QueryEscape(clientSecret.Reveal())))
			secrets = append(secrets, rawBasic, encBasic, "Basic "+rawBasic, "Basic "+encBasic)
		}
		redactAPIError(apiErr, secrets...)
		return Token{}, apiErr
	}

	var payload oauthTokenResponse
	if err := decodeJSON(bytes.NewReader(body), &payload); err != nil {
		return Token{}, fmt.Errorf("mautic: decode token response: %w", err)
	}
	if payload.AccessToken == "" {
		return Token{}, errors.New("mautic: token response missing access_token")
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
