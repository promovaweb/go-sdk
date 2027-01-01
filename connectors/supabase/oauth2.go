package supabase

import (
	"bytes"
	"context"
	"encoding/base64"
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
// endpoint when [ClientCredentialsConfig.MaxResponseBytes] is zero.
const defaultTokenMaxResponseBytes int64 = 1 << 20

// Token represents an OAuth 2.0 access token and its expiration timestamp.
type Token struct {
	// AccessToken is the bearer token value wrapped in [Secret].
	AccessToken Secret
	// Expiry is the instant after which the token should no longer be used. A
	// zero value indicates the token has no known expiration.
	Expiry time.Time
}

// TokenSource supplies OAuth 2.0 access tokens. Implementations shared with a
// [Client] must be safe for concurrent use.
type TokenSource interface {
	// Token returns a valid [Token], refreshing it if necessary.
	Token(ctx context.Context) (Token, error)
}

// ClientCredentialsConfig configures an OAuth 2.0 client credentials
// [TokenSource] created by [ClientCredentials].
type ClientCredentialsConfig struct {
	// TokenURL is the OAuth 2.0 token endpoint URL. It must use HTTPS, or HTTP
	// only on loopback addresses, and must not contain userinfo, query, or
	// fragment components.
	TokenURL string
	// ClientID is the OAuth 2.0 client identifier.
	ClientID string
	// ClientSecret is the OAuth 2.0 client secret wrapped in [Secret].
	ClientSecret Secret
	// Scopes is an optional list of OAuth 2.0 scopes to request.
	Scopes []string
	// AuthInBody sends client_id and client_secret in the form body instead of
	// an HTTP Basic Authorization header when true.
	AuthInBody bool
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
// caches OAuth 2.0 tokens using the client_credentials grant. Only one refresh
// runs at a time; concurrent callers wait while respecting their own contexts,
// and canceling one caller does not abort the refresh for others.
func ClientCredentials(cfg ClientCredentialsConfig) (TokenSource, error) {
	parsedURL, err := parseAndValidateBaseURL(cfg.TokenURL)
	if err != nil {
		return nil, fmt.Errorf("supabase: invalid token url: %w", err)
	}
	if strings.TrimSpace(cfg.ClientID) == "" {
		return nil, errors.New("supabase: oauth2 client id is empty")
	}
	if cfg.ClientSecret.IsZero() {
		return nil, errors.New("supabase: oauth2 client secret is empty")
	}
	if cfg.Timeout < 0 {
		return nil, errors.New("supabase: oauth2 timeout must be positive")
	}
	if cfg.ExpirySkew < 0 {
		return nil, errors.New("supabase: oauth2 expiry skew must be non-negative")
	}
	if cfg.MaxResponseBytes < 0 {
		return nil, errors.New("supabase: oauth2 max response bytes must be positive")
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
		authInBody:       cfg.AuthInBody,
		httpClient:       hc,
		timeout:          timeout,
		skew:             skew,
		maxResponseBytes: maxBytes,
		now:              nowFn,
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

// clientCredentialsSource implements [TokenSource] with caching and
// single-flight refresh.
type clientCredentialsSource struct {
	// tokenURL is the validated OAuth 2.0 token endpoint URL.
	tokenURL string
	// clientID is the OAuth 2.0 client identifier.
	clientID string
	// clientSecret is the OAuth 2.0 client secret.
	clientSecret Secret
	// scopes is the optional list of requested scopes.
	scopes []string
	// authInBody controls whether client credentials are sent in the form body.
	authInBody bool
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

// Token returns a cached token if valid, or joins a single in-flight refresh.
func (s *clientCredentialsSource) Token(ctx context.Context) (Token, error) {
	if err := ctx.Err(); err != nil {
		return Token{}, fmt.Errorf("supabase: token context canceled: %w", err)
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
		return Token{}, fmt.Errorf("supabase: waiting for token: %w", ctx.Err())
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
	}
	s.mu.Unlock()
}

// isTokenValidLocked reports whether tok is non-empty and not within the
// refresh skew window. Caller must hold s.mu.
func (s *clientCredentialsSource) isTokenValidLocked(tok Token) bool {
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
func (s *clientCredentialsSource) refresh(call *tokenCall) {
	fetchCtx, cancel := context.WithTimeout(context.Background(), s.timeout)
	defer cancel()

	tok, err := s.fetchToken(fetchCtx)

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

// oauthTokenResponse models the JSON body returned by an OAuth 2.0 token
// endpoint.
type oauthTokenResponse struct {
	// AccessToken is the issued bearer token string.
	AccessToken string `json:"access_token"`
	// ExpiresIn is the token lifetime in seconds.
	ExpiresIn int64 `json:"expires_in"`
	// Error is the OAuth 2.0 error code when the token request fails.
	Error string `json:"error"`
	// ErrorDescription is the human-readable OAuth 2.0 error description.
	ErrorDescription string `json:"error_description"`
}

// fetchToken performs the HTTP POST against the token endpoint and parses the
// resulting [Token].
func (s *clientCredentialsSource) fetchToken(ctx context.Context) (Token, error) {
	form := url.Values{}
	form.Set("grant_type", "client_credentials")
	if len(s.scopes) > 0 {
		form.Set("scope", strings.Join(s.scopes, " "))
	}
	if s.authInBody {
		form.Set("client_id", s.clientID)
		form.Set("client_secret", s.clientSecret.Reveal())
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, s.tokenURL, strings.NewReader(form.Encode()))
	if err != nil {
		return Token{}, fmt.Errorf("supabase: build token request: %w", err)
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Accept", "application/json")
	if !s.authInBody {
		// RFC 6749 section 2.3.1 requires form encoding before Basic encoding.
		req.SetBasicAuth(url.QueryEscape(s.clientID), url.QueryEscape(s.clientSecret.Reveal()))
	}

	started := s.now()
	resp, err := s.httpClient.Do(req) //nolint:bodyclose // closed via drainAndClose
	if err != nil {
		return Token{}, sanitizeURLError(err)
	}
	defer drainAndClose(resp.Body)

	body, err := readLimitedBody(resp.Body, s.maxResponseBytes)
	if err != nil {
		return Token{}, err
	}

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		rawSecret := s.clientSecret.Reveal()
		secrets := []string{rawSecret}
		if !s.authInBody {
			basicRaw := url.QueryEscape(s.clientID) + ":" + url.QueryEscape(rawSecret)
			secrets = append(secrets, basicRaw, base64.StdEncoding.EncodeToString([]byte(basicRaw)))
		}
		apiErr := parseAPIError(resp.StatusCode, resp.Header, body, extractRequestID(resp.Header), s.now(), secrets...)
		return Token{}, apiErr
	}

	var payload oauthTokenResponse
	if err := decodeJSON(bytes.NewReader(body), &payload); err != nil {
		return Token{}, fmt.Errorf("supabase: decode token response: %w", err)
	}
	if payload.AccessToken == "" {
		return Token{}, errors.New("supabase: token response missing access_token")
	}

	tok := Token{
		AccessToken: NewSecret(payload.AccessToken),
	}
	if payload.ExpiresIn > 0 {
		tok.Expiry = started.Add(time.Duration(payload.ExpiresIn) * time.Second)
	}
	return tok, nil
}
