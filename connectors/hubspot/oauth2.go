package hubspot

import (
	"bytes"
	"context"
	"errors"
	"fmt"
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
// endpoint when [RefreshTokenConfig.MaxResponseBytes] is zero.
const defaultTokenMaxResponseBytes int64 = 1 << 20

// defaultOAuthTokenURL is HubSpot's production OAuth 2.0 token endpoint URL.
const defaultOAuthTokenURL = defaultBaseURL + "/oauth/v1/token"

// ErrRedactedToken is returned when a [TokenStore] returns a token whose
// AccessToken or RefreshToken equals the redacted placeholder "[REDACTED]",
// which usually happens when a [Token] struct was serialized with json.Marshal
// directly instead of calling [Secret.Reveal] and [NewSecret].
var ErrRedactedToken = errors.New("hubspot: token store returned redacted placeholder instead of raw token (use Secret.Reveal when saving and NewSecret when loading)")

// Token represents a HubSpot OAuth 2.0 access token, optional refresh token,
// and expiration timestamp.
//
// Because [Secret] marshals to "[REDACTED]" in JSON, custom [TokenStore]
// implementations must serialize tok.AccessToken.Reveal() and
// tok.RefreshToken.Reveal() into an encrypted backing store and reconstruct
// them with [NewSecret] on load.
type Token struct {
	// AccessToken is the bearer token value wrapped in [Secret].
	AccessToken Secret `json:"access_token,omitzero"`
	// RefreshToken is the refresh token value wrapped in [Secret].
	RefreshToken Secret `json:"refresh_token,omitzero"`
	// TokenType is the token type returned by HubSpot (typically "bearer").
	TokenType string `json:"token_type,omitzero"`
	// Expiry is the instant after which AccessToken should no longer be used. A
	// zero value indicates the token has no known expiration.
	Expiry time.Time `json:"expiry,omitzero"`
}

// TokenSource supplies OAuth 2.0 access tokens. Implementations shared with a
// [Client] must be safe for concurrent use.
type TokenSource interface {
	// Token returns a valid [Token], refreshing it if necessary.
	Token(ctx context.Context) (Token, error)
}

// TokenStore persists and loads OAuth 2.0 [Token] values across refreshes or
// processes. Implementations must never serialize [Token] directly with
// json.Marshal because [Secret] marshals to "[REDACTED]"; instead, extract raw
// strings with [Secret.Reveal], store them encrypted, and rebuild them with
// [NewSecret].
type TokenStore interface {
	// Load retrieves the currently stored [Token]. Returning a zero [Token]
	// with a nil error signals that no token has been stored yet.
	Load(ctx context.Context) (Token, error)
	// Save persists tok after a successful refresh.
	Save(ctx context.Context, tok Token) error
}

// MemoryTokenStore is a concurrency-safe in-memory [TokenStore] useful for
// single-process services and tests.
type MemoryTokenStore struct {
	// mu guards tok.
	mu sync.RWMutex
	// tok is the stored token.
	tok Token
}

// NewMemoryTokenStore returns a [MemoryTokenStore] seeded with initial.
func NewMemoryTokenStore(initial Token) *MemoryTokenStore {
	return &MemoryTokenStore{tok: initial}
}

// Load returns the currently stored [Token].
func (s *MemoryTokenStore) Load(ctx context.Context) (Token, error) {
	if err := ctx.Err(); err != nil {
		return Token{}, err
	}
	s.mu.RLock()
	tok := s.tok
	s.mu.RUnlock()
	return tok, nil
}

// Save stores tok in memory.
func (s *MemoryTokenStore) Save(ctx context.Context, tok Token) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	s.mu.Lock()
	s.tok = tok
	s.mu.Unlock()
	return nil
}

// RefreshTokenConfig configures an OAuth 2.0 refresh-token [TokenSource]
// created by [NewRefreshTokenSource].
type RefreshTokenConfig struct {
	// TokenURL is the HubSpot OAuth 2.0 token endpoint URL. Defaults to
	// https://api.hubapi.com/oauth/v1/token when empty.
	TokenURL string
	// ClientID is the HubSpot OAuth app client identifier.
	ClientID string
	// ClientSecret is the HubSpot OAuth app client secret wrapped in [Secret].
	ClientSecret Secret
	// RefreshToken is the initial OAuth refresh token wrapped in [Secret].
	// Optional when Store already holds a refresh token.
	RefreshToken Secret
	// InitialToken optionally seeds the cache with an existing access token.
	InitialToken Token
	// Store optionally persists refreshed tokens across processes or restarts.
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

// NewRefreshTokenSource returns a concurrent-safe [TokenSource] that refreshes
// HubSpot OAuth 2.0 access tokens using grant_type=refresh_token. Only one
// refresh runs at a time; concurrent callers wait while respecting their own
// contexts, and canceling one caller does not abort the refresh for others.
func NewRefreshTokenSource(cfg RefreshTokenConfig) (TokenSource, error) {
	tokenURL := strings.TrimSpace(cfg.TokenURL)
	if tokenURL == "" {
		tokenURL = defaultOAuthTokenURL
	}
	parsedURL, err := parseAndValidateBaseURL(tokenURL)
	if err != nil {
		return nil, fmt.Errorf("hubspot: invalid token url: %w", err)
	}
	if strings.TrimSpace(cfg.ClientID) == "" {
		return nil, errors.New("hubspot: oauth2 client id is empty")
	}
	if cfg.ClientSecret.IsZero() {
		return nil, errors.New("hubspot: oauth2 client secret is empty")
	}
	if cfg.RefreshToken.IsZero() && cfg.InitialToken.RefreshToken.IsZero() && cfg.Store == nil {
		return nil, errors.New("hubspot: oauth2 refresh token or token store is required")
	}
	if cfg.Timeout < 0 {
		return nil, errors.New("hubspot: oauth2 timeout must be positive")
	}
	if cfg.ExpirySkew < 0 {
		return nil, errors.New("hubspot: oauth2 expiry skew must be non-negative")
	}
	if cfg.MaxResponseBytes < 0 {
		return nil, errors.New("hubspot: oauth2 max response bytes must be positive")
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

	initial := cfg.InitialToken
	if initial.RefreshToken.IsZero() && !cfg.RefreshToken.IsZero() {
		initial.RefreshToken = cfg.RefreshToken
	}

	return &refreshTokenSource{
		tokenURL:         parsedURL.String(),
		clientID:         cfg.ClientID,
		clientSecret:     cfg.ClientSecret,
		store:            cfg.Store,
		httpClient:       cloneHTTPClient(cfg.HTTPClient),
		timeout:          timeout,
		skew:             skew,
		maxResponseBytes: maxBytes,
		now:              nowFn,
		token:            initial,
	}, nil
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

// refreshTokenSource implements [TokenSource] with caching, optional
// [TokenStore] persistence, and single-flight refresh.
type refreshTokenSource struct {
	// tokenURL is the validated OAuth 2.0 token endpoint URL.
	tokenURL string
	// clientID is the OAuth 2.0 client identifier.
	clientID string
	// clientSecret is the OAuth 2.0 client secret.
	clientSecret Secret
	// store optionally persists and loads tokens.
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

	// mu guards token and inFlight.
	mu sync.Mutex
	// token is the most recently cached token.
	token Token
	// inFlight points to the active refresh call, if any.
	inFlight *tokenCall
}

// Token returns a cached token if valid, loads from [TokenStore] if
// configured, or joins a single in-flight refresh.
func (s *refreshTokenSource) Token(ctx context.Context) (Token, error) {
	if err := ctx.Err(); err != nil {
		return Token{}, fmt.Errorf("hubspot: token context canceled: %w", err)
	}

	s.mu.Lock()
	if s.isTokenValidLocked(s.token) {
		tok := s.token
		s.mu.Unlock()
		return tok, nil
	}
	call := s.inFlight
	if call == nil {
		call = &tokenCall{done: make(chan struct{})}
		s.inFlight = call
		go s.refresh(call) //nolint:gosec,contextcheck // detached bounded context prevents one canceled caller from failing concurrent waiters
	}
	s.mu.Unlock()

	select {
	case <-ctx.Done():
		return Token{}, fmt.Errorf("hubspot: waiting for token: %w", ctx.Err())
	case <-call.done:
		return call.token, call.err
	}
}

// invalidateToken discards the cached access token only when it still matches
// rejected, so a delayed HTTP 401 from an older attempt never evicts a newer
// token already fetched by a concurrent caller. The refresh token is preserved.
func (s *refreshTokenSource) invalidateToken(rejected string) {
	s.mu.Lock()
	if rejected != "" && s.token.AccessToken.Reveal() == rejected {
		s.token.AccessToken = Secret{}
		s.token.Expiry = time.Time{}
	}
	s.mu.Unlock()
}

// isTokenValidLocked reports whether tok has a non-empty, non-redacted access
// token outside the refresh skew window. Caller must hold s.mu.
func (s *refreshTokenSource) isTokenValidLocked(tok Token) bool {
	raw := tok.AccessToken.Reveal()
	if raw == "" || raw == redactedValue {
		return false
	}
	if tok.Expiry.IsZero() {
		return true
	}
	return s.now().Add(s.skew).Before(tok.Expiry)
}

// validateStoredToken rejects tokens whose Secret values equal "[REDACTED]".
func validateStoredToken(tok Token) error {
	if tok.AccessToken.Reveal() == redactedValue || tok.RefreshToken.Reveal() == redactedValue {
		return ErrRedactedToken
	}
	return nil
}

// refresh executes a single OAuth 2.0 refresh cycle using a detached bounded
// context so that canceling one waiting caller does not fail other waiters.
func (s *refreshTokenSource) refresh(call *tokenCall) {
	fetchCtx, cancel := context.WithTimeout(context.Background(), s.timeout)
	defer cancel()

	tok, err := s.loadOrFetch(fetchCtx)

	s.mu.Lock()
	if err == nil {
		s.token = tok
	}
	s.inFlight = nil
	s.mu.Unlock()

	call.token = tok
	call.err = err
	close(call.done)
}

// loadOrFetch checks the optional [TokenStore] for a fresher valid token
// before hitting the HubSpot OAuth token endpoint.
func (s *refreshTokenSource) loadOrFetch(ctx context.Context) (Token, error) {
	s.mu.Lock()
	refreshTok := s.token.RefreshToken
	s.mu.Unlock()

	if s.store != nil {
		loaded, err := s.store.Load(ctx)
		if err != nil {
			return Token{}, fmt.Errorf("hubspot: load token from store: %w", err)
		}
		if err := validateStoredToken(loaded); err != nil {
			return Token{}, err
		}
		if !loaded.RefreshToken.IsZero() {
			refreshTok = loaded.RefreshToken
		}
		s.mu.Lock()
		valid := s.isTokenValidLocked(loaded)
		s.mu.Unlock()
		if valid {
			if loaded.RefreshToken.IsZero() {
				loaded.RefreshToken = refreshTok
			}
			return loaded, nil
		}
	}

	if refreshTok.IsZero() {
		return Token{}, errors.New("hubspot: oauth2 refresh token is empty")
	}

	tok, err := s.fetchRefreshToken(ctx, refreshTok)
	if err != nil {
		return Token{}, err
	}
	if tok.RefreshToken.IsZero() {
		tok.RefreshToken = refreshTok
	}
	if s.store != nil {
		if err := s.store.Save(ctx, tok); err != nil {
			return Token{}, fmt.Errorf("hubspot: save token to store: %w", err)
		}
	}
	return tok, nil
}

// oauthTokenPayload models the JSON body returned by HubSpot's /oauth/v1/token.
type oauthTokenPayload struct {
	// AccessToken is the issued bearer token string.
	AccessToken string `json:"access_token"`
	// RefreshToken is the refresh token string.
	RefreshToken string `json:"refresh_token"`
	// TokenType is the OAuth token type ("bearer").
	TokenType string `json:"token_type"`
	// ExpiresIn is the token lifetime in seconds.
	ExpiresIn int64 `json:"expires_in"`
}

// fetchRefreshToken performs the HTTP POST against HubSpot's token endpoint
// with grant_type=refresh_token.
func (s *refreshTokenSource) fetchRefreshToken(ctx context.Context, refreshTok Secret) (Token, error) {
	form := url.Values{}
	form.Set("grant_type", "refresh_token")
	form.Set("client_id", s.clientID)
	form.Set("client_secret", s.clientSecret.Reveal())
	form.Set("refresh_token", refreshTok.Reveal())

	// tokenURL is validated in NewRefreshTokenSource and method is constant POST.
	req, _ := http.NewRequestWithContext(withNoRedirect(ctx), http.MethodPost, s.tokenURL, strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Accept", "application/json")

	secrets := []string{s.clientSecret.Reveal(), refreshTok.Reveal()}
	started := s.now()
	resp, err := s.httpClient.Do(req) //nolint:bodyclose // closed via drainAndClose
	if err != nil {
		return Token{}, sanitizeURLError(err, secrets...)
	}
	defer drainAndClose(resp.Body)

	body, err := readLimitedBody(resp.Body, s.maxResponseBytes)
	if err != nil {
		return Token{}, err
	}

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		apiErr := parseAPIError(resp.StatusCode, resp.Header, body, extractRequestID(resp.Header), s.now(), secrets...)
		return Token{}, apiErr
	}

	var payload oauthTokenPayload
	if err := decodeJSON(bytes.NewReader(body), &payload); err != nil {
		return Token{}, fmt.Errorf("hubspot: decode token response: %w", err)
	}
	if payload.AccessToken == "" {
		return Token{}, errors.New("hubspot: token response missing access_token")
	}

	tok := Token{
		AccessToken: NewSecret(payload.AccessToken),
		TokenType:   payload.TokenType,
	}
	if payload.RefreshToken != "" {
		tok.RefreshToken = NewSecret(payload.RefreshToken)
	}
	if payload.ExpiresIn > 0 {
		tok.Expiry = started.Add(time.Duration(payload.ExpiresIn) * time.Second)
	}
	return tok, nil
}
