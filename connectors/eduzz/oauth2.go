package eduzz

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"
)

// Default OAuth 2.0 endpoint URLs for the Eduzz API.
const (
	// DefaultAuthorizeURL is the Eduzz OAuth 2.0 browser authorization endpoint.
	DefaultAuthorizeURL = "https://accounts.eduzz.com/oauth/authorize"
	// DefaultTokenURL is the Eduzz OAuth 2.0 token exchange endpoint.
	DefaultTokenURL = "https://accounts-api.eduzz.com/oauth/token" //nolint:gosec // public OAuth token endpoint URL, not a credential
)

// defaultTokenExpirySkew is how far before expiry a cached OAuth 2.0 token is
// proactively refreshed.
const defaultTokenExpirySkew = 30 * time.Second

// defaultTokenMaxResponseBytes caps the response body size read from a token
// endpoint when MaxResponseBytes is zero.
const defaultTokenMaxResponseBytes int64 = 1 << 20

// ErrRedactedTokenInStore is returned when a [TokenStore] returns a token whose
// AccessToken equals "[REDACTED]". This typically happens when the store
// serializes [Token] directly with json.Marshal instead of persisting
// Token.AccessToken.Reveal() and reconstructing it with [NewSecret].
var ErrRedactedTokenInStore = errors.New("eduzz: token store returned redacted access token; persist Token.AccessToken.Reveal() and restore with NewSecret instead of json.Marshal(Token)")

// Token represents an OAuth 2.0 access token and its expiration timestamp.
//
// Because [Secret.MarshalJSON] always emits "[REDACTED]", do not serialize
// [Token] directly with encoding/json when implementing [TokenStore]. Persist
// Token.AccessToken.Reveal() in an encrypted, access-restricted store and
// reconstruct [Token.AccessToken] with [NewSecret] on load.
type Token struct {
	// AccessToken is the bearer token value wrapped in [Secret].
	AccessToken Secret `json:"accessToken,omitzero"`
	// Expiry is the instant after which the token should no longer be used. A
	// zero value indicates the token has no known expiration.
	Expiry time.Time `json:"expiry,omitzero"`
}

// TokenSource supplies OAuth 2.0 access tokens. Implementations shared with a
// [Client] must be safe for concurrent use.
type TokenSource interface {
	// Token returns a valid [Token], refreshing it if necessary.
	Token(ctx context.Context) (Token, error)
}

// TokenStore persists and loads OAuth 2.0 tokens across processes or servers.
// Eduzz allows only one active token per application: generating a new token
// immediately invalidates every previous token. Deployments with multiple
// workers or servers should share a [TokenStore] (for example backed by Redis
// or a database) so only one token is active at a time.
//
// Implementations must persist token.AccessToken.Reveal() (never
// json.Marshal(token), which writes "[REDACTED]") in encrypted storage with
// restricted access, and reconstruct the secret via [NewSecret] in Load.
type TokenStore interface {
	// Load returns the currently persisted token. It returns (Token{}, false, nil)
	// when no token is stored.
	Load(ctx context.Context) (Token, bool, error)
	// Save persists token so other processes can reuse it without minting a new
	// token.
	Save(ctx context.Context, token Token) error
}

// ClientCredentialsConfig configures an OAuth 2.0 client credentials
// [TokenSource] created by [ClientCredentials].
type ClientCredentialsConfig struct {
	// TokenURL is the OAuth 2.0 token endpoint URL. Defaults to
	// [DefaultTokenURL] when empty. Must use HTTPS, or HTTP only on loopback
	// addresses, with no userinfo, query, or fragment.
	TokenURL string
	// ClientID is the OAuth 2.0 client identifier from console.eduzz.com.
	ClientID string
	// ClientSecret is the OAuth 2.0 client secret wrapped in [Secret].
	ClientSecret Secret
	// Scopes is an optional list of OAuth 2.0 scopes to request.
	Scopes []string
	// Store is an optional shared [TokenStore] used to coordinate the single
	// active token allowed per Eduzz application across multiple servers. After
	// an HTTP 401, the client re-reads Store before minting a new token.
	Store TokenStore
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
	// Now returns the current time. Defaults to [time.Now] when nil.
	Now func() time.Time
}

// ClientCredentials returns a concurrent-safe [TokenSource] that fetches and
// caches OAuth 2.0 tokens from the Eduzz token endpoint using the
// client_credentials grant (JSON body). Only one refresh runs at a time;
// concurrent callers wait while respecting their own contexts, and canceling
// one caller does not abort the refresh for others.
//
// Because Eduzz allows only one active token per application, generating a new
// token invalidates all previous tokens. Provide [ClientCredentialsConfig.Store]
// when running multiple processes or replicas.
func ClientCredentials(cfg ClientCredentialsConfig) (TokenSource, error) {
	rawTokenURL := strings.TrimSpace(cfg.TokenURL)
	if rawTokenURL == "" {
		rawTokenURL = DefaultTokenURL
	}
	parsedURL, err := parseAndValidateBaseURL(rawTokenURL)
	if err != nil {
		return nil, fmt.Errorf("eduzz: invalid token url: %w", err)
	}
	if strings.TrimSpace(cfg.ClientID) == "" {
		return nil, errors.New("eduzz: oauth2 client id is empty")
	}
	if cfg.ClientSecret.IsZero() {
		return nil, errors.New("eduzz: oauth2 client secret is empty")
	}
	if cfg.Timeout < 0 {
		return nil, errors.New("eduzz: oauth2 timeout must be positive")
	}
	if cfg.ExpirySkew < 0 {
		return nil, errors.New("eduzz: oauth2 expiry skew must be non-negative")
	}
	if cfg.MaxResponseBytes < 0 {
		return nil, errors.New("eduzz: oauth2 max response bytes must be positive")
	}

	timeout := cfg.Timeout
	if timeout == 0 {
		timeout = defaultTimeout
	}
	skew := cfg.ExpirySkew
	if skew == 0 {
		skew = defaultTokenExpirySkew
	}
	maxBytes := cfg.MaxResponseBytes
	if maxBytes == 0 {
		maxBytes = defaultTokenMaxResponseBytes
	}
	nowFn := cfg.Now
	if nowFn == nil {
		nowFn = time.Now
	}

	hc := cloneHTTPClient(cfg.HTTPClient)
	scopes := make([]string, len(cfg.Scopes))
	copy(scopes, cfg.Scopes)

	return &clientCredentialsSource{
		tokenURL:         parsedURL.String(),
		clientID:         cfg.ClientID,
		clientSecret:     cfg.ClientSecret,
		scopes:           scopes,
		store:            cfg.Store,
		httpClient:       hc,
		timeout:          timeout,
		skew:             skew,
		maxResponseBytes: maxBytes,
		now:              nowFn,
	}, nil
}

// AuthorizeURLConfig configures the Eduzz OAuth 2.0 browser authorization URL
// built by [AuthorizeURL].
type AuthorizeURLConfig struct {
	// AuthorizeURL overrides [DefaultAuthorizeURL] when non-empty.
	AuthorizeURL string
	// ClientID is the OAuth 2.0 client identifier.
	ClientID string
	// RedirectTo is the callback URL registered in console.eduzz.com (sent as
	// the "redirectTo" query parameter per the Eduzz parameter table).
	RedirectTo string
	// Scope is an optional space-separated scope list.
	Scope string
	// State is an optional opaque CSRF state parameter echoed back on redirect.
	State string
}

// AuthorizeURL builds the Eduzz OAuth 2.0 authorization URL for the
// authorization_code flow. It follows the official parameter table using
// response_type=code and redirectTo.
func AuthorizeURL(cfg AuthorizeURLConfig) (string, error) {
	rawBase := strings.TrimSpace(cfg.AuthorizeURL)
	if rawBase == "" {
		rawBase = DefaultAuthorizeURL
	}
	u, err := parseAndValidateBaseURL(rawBase)
	if err != nil {
		return "", fmt.Errorf("eduzz: invalid authorize url: %w", err)
	}
	if strings.TrimSpace(cfg.ClientID) == "" {
		return "", errors.New("eduzz: oauth2 client id is empty")
	}
	if strings.TrimSpace(cfg.RedirectTo) == "" {
		return "", errors.New("eduzz: oauth2 redirectTo is empty")
	}
	q := url.Values{}
	q.Set("client_id", cfg.ClientID)
	q.Set("response_type", "code")
	q.Set("redirectTo", cfg.RedirectTo)
	if cfg.Scope != "" {
		q.Set("scope", cfg.Scope)
	}
	if cfg.State != "" {
		q.Set("state", cfg.State)
	}
	u.RawQuery = q.Encode()
	return u.String(), nil
}

// ExchangeCodeConfig configures an OAuth 2.0 authorization_code token exchange
// performed by [ExchangeCode].
type ExchangeCodeConfig struct {
	// TokenURL overrides [DefaultTokenURL] when non-empty.
	TokenURL string
	// ClientID is the OAuth 2.0 client identifier.
	ClientID string
	// ClientSecret is the OAuth 2.0 client secret wrapped in [Secret].
	ClientSecret Secret
	// Code is the authorization code received at the redirect callback wrapped
	// in [Secret].
	Code Secret
	// RedirectURI is the callback URI (sent as "redirect_uri" in the token
	// request JSON body per the Eduzz parameter table).
	RedirectURI string
	// HTTPClient is an optional HTTP client used for the token exchange. It is
	// copied before use and never mutated.
	HTTPClient *http.Client
	// Timeout bounds the token exchange HTTP call. Defaults to 30 seconds.
	Timeout time.Duration
	// MaxResponseBytes caps the token response body size. Defaults to 1 MiB.
	MaxResponseBytes int64
	// Now supplies the current time. Defaults to [time.Now].
	Now func() time.Time
}

// OAuthTokenUser represents the user summary returned by the Eduzz OAuth 2.0
// token endpoint.
type OAuthTokenUser struct {
	// ID is the Eduzz user identifier.
	ID string `json:"id"`
	// EduzzID is the legacy numeric or string Eduzz user ID when provided.
	EduzzID string `json:"eduzzId,omitempty"`
	// Name is the user display name.
	Name string `json:"name,omitempty"`
	// Email is the user email address.
	Email string `json:"email,omitempty"`
	// Picture is the user profile picture URL, if provided.
	Picture string `json:"picture,omitempty"`
}

// OAuthTokenResponse represents the JSON payload returned by
// POST https://accounts-api.eduzz.com/oauth/token.
type OAuthTokenResponse struct {
	// AccessToken is the issued bearer token wrapped in [Secret].
	AccessToken Secret `json:"access_token,omitzero"`
	// TokenType is the OAuth token type (typically "bearer").
	TokenType string `json:"token_type,omitempty"`
	// ExpiresIn is the token lifetime in seconds, if provided.
	ExpiresIn int64 `json:"expires_in,omitempty"`
	// Scope is the granted scope list, if provided.
	Scope string `json:"scope,omitempty"`
	// RefreshToken is returned by Eduzz for compatibility but documented as
	// unused; wrapped in [Secret] so it never leaks.
	RefreshToken Secret `json:"refresh_token,omitzero"`
	// AuthenticatedUserID is the authenticated Eduzz user ID when returned.
	AuthenticatedUserID string `json:"authenticated_userid,omitempty"`
	// Credential is the credential identifier returned by authorization_code
	// exchanges wrapped in [Secret].
	Credential Secret `json:"credential,omitzero"`
	// User holds the user object returned by client_credentials or
	// authorization_code exchanges, when present.
	User *OAuthTokenUser `json:"user,omitzero"`
}

// Token converts r into a [Token] using now to compute [Token.Expiry] when
// [OAuthTokenResponse.ExpiresIn] is positive.
func (r OAuthTokenResponse) Token(now time.Time) Token {
	tok := Token{AccessToken: r.AccessToken}
	if r.ExpiresIn > 0 {
		tok.Expiry = now.Add(time.Duration(r.ExpiresIn) * time.Second)
	}
	return tok
}

// ExchangeCode exchanges an OAuth 2.0 authorization code for an access token at
// POST https://accounts-api.eduzz.com/oauth/token. Because minting a new token
// invalidates previous tokens for the same user/app, this call never retries
// automatically.
func ExchangeCode(ctx context.Context, cfg ExchangeCodeConfig) (OAuthTokenResponse, error) {
	if ctx == nil {
		return OAuthTokenResponse{}, errors.New("eduzz: context must not be nil")
	}
	rawTokenURL := strings.TrimSpace(cfg.TokenURL)
	if rawTokenURL == "" {
		rawTokenURL = DefaultTokenURL
	}
	parsedURL, err := parseAndValidateBaseURL(rawTokenURL)
	if err != nil {
		return OAuthTokenResponse{}, fmt.Errorf("eduzz: invalid token url: %w", err)
	}
	if strings.TrimSpace(cfg.ClientID) == "" {
		return OAuthTokenResponse{}, errors.New("eduzz: oauth2 client id is empty")
	}
	if cfg.ClientSecret.IsZero() {
		return OAuthTokenResponse{}, errors.New("eduzz: oauth2 client secret is empty")
	}
	if cfg.Code.IsZero() {
		return OAuthTokenResponse{}, errors.New("eduzz: oauth2 code is empty")
	}
	if strings.TrimSpace(cfg.RedirectURI) == "" {
		return OAuthTokenResponse{}, errors.New("eduzz: oauth2 redirect_uri is empty")
	}
	if cfg.Timeout < 0 {
		return OAuthTokenResponse{}, errors.New("eduzz: oauth2 timeout must be positive")
	}
	if cfg.MaxResponseBytes < 0 {
		return OAuthTokenResponse{}, errors.New("eduzz: oauth2 max response bytes must be positive")
	}

	timeout := cfg.Timeout
	if timeout == 0 {
		timeout = defaultTimeout
	}
	maxBytes := cfg.MaxResponseBytes
	if maxBytes == 0 {
		maxBytes = defaultTokenMaxResponseBytes
	}
	nowFn := cfg.Now
	if nowFn == nil {
		nowFn = time.Now
	}

	bodyMap := map[string]string{
		"grant_type":    "authorization_code",
		"client_id":     cfg.ClientID,
		"client_secret": cfg.ClientSecret.Reveal(),
		"code":          cfg.Code.Reveal(),
		"redirect_uri":  cfg.RedirectURI,
	}
	return postOAuthToken(ctx, cloneHTTPClient(cfg.HTTPClient), parsedURL.String(), timeout, maxBytes, nowFn, bodyMap, cfg.ClientSecret.Reveal(), cfg.Code.Reveal())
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

// clientCredentialsSource implements [TokenSource] with caching, optional
// [TokenStore] coordination, and single-flight refresh.
type clientCredentialsSource struct {
	// tokenURL is the validated OAuth 2.0 token endpoint URL.
	tokenURL string
	// clientID is the OAuth 2.0 client identifier.
	clientID string
	// clientSecret is the OAuth 2.0 client secret.
	clientSecret Secret
	// scopes is the optional list of requested scopes.
	scopes []string
	// store is the optional shared TokenStore.
	store TokenStore
	// httpClient is the private HTTP client copy used for token requests.
	httpClient *http.Client
	// timeout bounds each token endpoint HTTP request.
	timeout time.Duration
	// skew is the safety margin subtracted from token expiry.
	skew time.Duration
	// maxResponseBytes limits the bytes read from the token response body.
	maxResponseBytes int64
	// now supplies the current time for expiry checks.
	now func() time.Time

	// mu guards token, lastRejected, and inFlight.
	mu sync.Mutex
	// token is the most recently cached token.
	token Token
	// lastRejected records the most recently 401-rejected token so refresh does
	// not blindly reuse the same stale token from store.
	lastRejected string
	// inFlight points to the active refresh call, if any.
	inFlight *tokenCall
}

// Token returns a cached token if valid, or joins a single in-flight refresh.
func (s *clientCredentialsSource) Token(ctx context.Context) (Token, error) {
	if err := ctx.Err(); err != nil {
		return Token{}, fmt.Errorf("eduzz: token context canceled: %w", err)
	}

	s.mu.Lock()
	if s.isTokenValid(s.token) {
		tok := s.token
		s.mu.Unlock()
		return tok, nil
	}
	call := s.inFlight
	if call == nil {
		rejected := s.lastRejected
		call = &tokenCall{done: make(chan struct{})}
		s.inFlight = call
		go s.refresh(call, rejected) //nolint:gosec,contextcheck // detached bounded context prevents one canceled caller from failing concurrent waiters
	}
	s.mu.Unlock()

	select {
	case <-ctx.Done():
		return Token{}, fmt.Errorf("eduzz: waiting for token: %w", ctx.Err())
	case <-call.done:
		return call.token, call.err
	}
}

// invalidateToken discards the cached OAuth 2.0 token only when it still
// matches rejected, so a delayed HTTP 401 from an older attempt never evicts
// a newer token already fetched by a concurrent caller.
func (s *clientCredentialsSource) invalidateToken(rejected string) {
	s.mu.Lock()
	if rejected != "" && s.token.AccessToken.Reveal() == rejected {
		s.token = Token{}
		s.lastRejected = rejected
	}
	s.mu.Unlock()
}

// refresh executes a single OAuth 2.0 token lookup/refresh using a detached
// bounded context. When a [TokenStore] is configured, it first re-reads the
// store so another server's fresh token is reused instead of minting a new one
// and invalidating it.
func (s *clientCredentialsSource) refresh(call *tokenCall, rejected string) {
	fetchCtx, cancel := context.WithTimeout(context.Background(), s.timeout)
	defer cancel()

	var tok Token
	var err error
	reusedFromStore := false

	if s.store != nil {
		stored, ok, loadErr := s.store.Load(fetchCtx)
		switch {
		case loadErr != nil:
			err = fmt.Errorf("eduzz: load token from store: %w", loadErr)
		case ok && stored.AccessToken.Reveal() == redactedValue:
			err = ErrRedactedTokenInStore
		case ok && s.isTokenValid(stored) && stored.AccessToken.Reveal() != rejected:
			tok = stored
			reusedFromStore = true
		}
	}

	if err == nil && !reusedFromStore {
		tok, err = s.fetchToken(fetchCtx)
		if err == nil && s.store != nil {
			if saveErr := s.store.Save(fetchCtx, tok); saveErr != nil {
				err = fmt.Errorf("eduzz: save token to store: %w", saveErr)
			}
		}
	}

	s.mu.Lock()
	if err == nil {
		s.token = tok
		if tok.AccessToken.Reveal() != s.lastRejected {
			s.lastRejected = ""
		}
	}
	s.inFlight = nil
	s.mu.Unlock()

	call.token = tok
	call.err = err
	close(call.done)
}

// isTokenValid reports whether tok is non-empty and outside the expiry skew.
func (s *clientCredentialsSource) isTokenValid(tok Token) bool {
	if tok.AccessToken.IsZero() {
		return false
	}
	if tok.Expiry.IsZero() {
		return true
	}
	return s.now().Add(s.skew).Before(tok.Expiry)
}

// fetchToken performs the JSON HTTP POST against the Eduzz token endpoint.
func (s *clientCredentialsSource) fetchToken(ctx context.Context) (Token, error) {
	started := s.now()
	bodyMap := map[string]string{
		"grant_type":    "client_credentials",
		"client_id":     s.clientID,
		"client_secret": s.clientSecret.Reveal(),
	}
	if len(s.scopes) > 0 {
		bodyMap["scope"] = strings.Join(s.scopes, " ")
	}
	resp, err := postOAuthToken(ctx, s.httpClient, s.tokenURL, s.timeout, s.maxResponseBytes, s.now, bodyMap, s.clientSecret.Reveal())
	if err != nil {
		return Token{}, err
	}
	return resp.Token(started), nil
}

// postOAuthToken sends a JSON POST to tokenURL, redacts secrets on error, and
// decodes the resulting [OAuthTokenResponse].
func postOAuthToken(
	ctx context.Context,
	hc *http.Client,
	tokenURL string,
	timeout time.Duration,
	maxBytes int64,
	nowFn func() time.Time,
	bodyMap map[string]string,
	secrets ...string,
) (OAuthTokenResponse, error) {
	callCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	rawBody, _ := json.Marshal(bodyMap)
	req, _ := http.NewRequestWithContext(callCtx, http.MethodPost, tokenURL, bytes.NewReader(rawBody))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")

	resp, err := hc.Do(req) //nolint:bodyclose // closed via drainAndClose
	if err != nil {
		return OAuthTokenResponse{}, sanitizeURLError(err)
	}
	defer drainAndClose(resp.Body)

	body, err := readLimitedBody(resp.Body, maxBytes)
	if err != nil {
		return OAuthTokenResponse{}, err
	}

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		apiErr := parseAPIError(resp.StatusCode, resp.Header, body, extractRequestID(resp.Header), nowFn(), secrets...)
		return OAuthTokenResponse{}, apiErr
	}

	var payload OAuthTokenResponse
	if err := decodeJSON(bytes.NewReader(body), &payload); err != nil {
		return OAuthTokenResponse{}, fmt.Errorf("eduzz: decode token response: %w", err)
	}
	if payload.AccessToken.IsZero() {
		return OAuthTokenResponse{}, errors.New("eduzz: token response missing access_token")
	}
	return payload, nil
}
