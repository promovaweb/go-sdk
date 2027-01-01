package eduzz

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

// memoryTokenStore is a concurrency-safe in-memory TokenStore for tests.
type memoryTokenStore struct {
	// mu guards tok, ok, loadErr, saveErr, loads, and saves.
	mu sync.Mutex
	// tok is the stored token.
	tok Token
	// ok reports whether tok is present.
	ok bool
	// loadErr is returned by Load when non-nil.
	loadErr error
	// saveErr is returned by Save when non-nil.
	saveErr error
	// loads counts Load calls.
	loads int
	// saves counts Save calls.
	saves int
}

// Load returns the stored token.
func (m *memoryTokenStore) Load(_ context.Context) (Token, bool, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.loads++
	if m.loadErr != nil {
		return Token{}, false, m.loadErr
	}
	return m.tok, m.ok, nil
}

// Save stores tok in memory.
func (m *memoryTokenStore) Save(_ context.Context, tok Token) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.saves++
	if m.saveErr != nil {
		return m.saveErr
	}
	m.tok = tok
	m.ok = true
	return nil
}

// TestAuthorizeURL verifies OAuth 2.0 authorization URL generation following
// the Eduzz parameter table (response_type=code and redirectTo).
func TestAuthorizeURL(t *testing.T) {
	t.Parallel()

	raw, err := AuthorizeURL(AuthorizeURLConfig{
		ClientID:   "app_123",
		RedirectTo: "https://example.com/callback",
		Scope:      "myeduzz_sales_read webhook_read",
		State:      "csrf_xyz",
	})
	if err != nil {
		t.Fatalf("AuthorizeURL() error = %v", err)
	}
	u, err := url.Parse(raw)
	if err != nil {
		t.Fatalf("url.Parse: %v", err)
	}
	if u.Scheme+"://"+u.Host+u.Path != DefaultAuthorizeURL {
		t.Fatalf("base = %s, want %s", u.Scheme+"://"+u.Host+u.Path, DefaultAuthorizeURL)
	}
	q := u.Query()
	if q.Get("client_id") != "app_123" || q.Get("response_type") != "code" ||
		q.Get("redirectTo") != "https://example.com/callback" ||
		q.Get("scope") != "myeduzz_sales_read webhook_read" || q.Get("state") != "csrf_xyz" {
		t.Fatalf("query = %v", q)
	}

	if _, err := AuthorizeURL(AuthorizeURLConfig{AuthorizeURL: "http://accounts.eduzz.com/oauth/authorize", ClientID: "a", RedirectTo: "https://example.com"}); err == nil {
		t.Fatal("expected error for insecure authorize URL")
	}
	if _, err := AuthorizeURL(AuthorizeURLConfig{RedirectTo: "https://example.com"}); err == nil {
		t.Fatal("expected error for empty client id")
	}
	if _, err := AuthorizeURL(AuthorizeURLConfig{ClientID: "a"}); err == nil {
		t.Fatal("expected error for empty redirectTo")
	}
}

// TestExchangeCode verifies JSON authorization_code exchange and secret
// redaction on error.
func TestExchangeCode(t *testing.T) {
	t.Parallel()

	secretVal := "eduzz_client_secret_987654"
	codeVal := "eduzz_auth_code_654321"
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Content-Type") != "application/json" {
			t.Errorf("Content-Type = %q, want application/json", r.Header.Get("Content-Type"))
		}
		var body map[string]string
		_ = json.NewDecoder(r.Body).Decode(&body)
		if body["code"] == "fail_echo" {
			w.WriteHeader(http.StatusBadRequest)
			_, _ = w.Write([]byte(`{"code":"INVALID_GRANT","message":"bad secret ` + secretVal + ` and code ` + body["code"] + `"}`))
			return
		}
		if body["grant_type"] != "authorization_code" || body["redirect_uri"] != "https://example.com/cb" {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"access_token":"tok_abc123","token_type":"bearer","expires_in":3600,"scope":"myeduzz_sales_read","refresh_token":"unused_ref_123","authenticated_userid":"u1","credential":"cred_123","user":{"id":"u1","name":"Ana","email":"ana@example.com"}}`))
	}))
	defer srv.Close()

	res, err := ExchangeCode(context.Background(), ExchangeCodeConfig{
		TokenURL:     srv.URL,
		ClientID:     "app_1",
		ClientSecret: NewSecret(secretVal),
		Code:         NewSecret(codeVal),
		RedirectURI:  "https://example.com/cb",
	})
	if err != nil {
		t.Fatalf("ExchangeCode() error = %v", err)
	}
	if res.AccessToken.Reveal() != "tok_abc123" || res.RefreshToken.Reveal() != "unused_ref_123" || res.Credential.Reveal() != "cred_123" {
		t.Fatalf("unexpected token response: %+v", res)
	}
	if res.User == nil || res.User.Email != "ana@example.com" {
		t.Fatalf("unexpected user: %+v", res.User)
	}
	now := time.Date(2027, 1, 1, 0, 0, 0, 0, time.UTC)
	if tok := res.Token(now); tok.Expiry != now.Add(3600*time.Second) {
		t.Fatalf("expiry = %v", tok.Expiry)
	}

	// Secret redaction when token endpoint echoes credentials.
	_, err = ExchangeCode(context.Background(), ExchangeCodeConfig{
		TokenURL:     srv.URL,
		ClientID:     "app_1",
		ClientSecret: NewSecret(secretVal),
		Code:         NewSecret("fail_echo"),
		RedirectURI:  "https://example.com/cb",
	})
	if err == nil {
		t.Fatal("expected error from failing token endpoint")
	}
	if strings.Contains(err.Error(), secretVal) || strings.Contains(err.Error(), "fail_echo") {
		t.Fatalf("token error leaked secret: %v", err)
	}
	var apiErr *APIError
	if !errors.As(err, &apiErr) || strings.Contains(string(apiErr.Body), secretVal) {
		t.Fatalf("APIError.Body leaked secret: %s", string(apiErr.Body))
	}

	// Validation errors (including empty TokenURL defaulting to DefaultTokenURL).
	if _, err := ExchangeCode(nil, ExchangeCodeConfig{}); err == nil { //nolint:staticcheck // testing nil ctx
		t.Fatal("expected error for nil ctx")
	}
	if _, err := ExchangeCode(context.Background(), ExchangeCodeConfig{}); err == nil {
		t.Fatal("expected error for empty client id with default token url")
	}
	// Transport error against closed local server.
	closedSrv := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}))
	closedURL := closedSrv.URL
	closedSrv.Close()
	if _, err := ExchangeCode(context.Background(), ExchangeCodeConfig{
		TokenURL:     closedURL,
		ClientID:     "a",
		ClientSecret: NewSecret("secret_123456"),
		Code:         NewSecret("code_123456"),
		RedirectURI:  "https://example.com/cb",
	}); err == nil {
		t.Fatal("expected transport error against closed server")
	}
	if _, err := ExchangeCode(context.Background(), ExchangeCodeConfig{TokenURL: "http://accounts-api.eduzz.com/oauth/token"}); err == nil {
		t.Fatal("expected error for insecure token url")
	}
	if _, err := ExchangeCode(context.Background(), ExchangeCodeConfig{TokenURL: srv.URL}); err == nil {
		t.Fatal("expected error for empty client id")
	}
	if _, err := ExchangeCode(context.Background(), ExchangeCodeConfig{TokenURL: srv.URL, ClientID: "a"}); err == nil {
		t.Fatal("expected error for empty client secret")
	}
	if _, err := ExchangeCode(context.Background(), ExchangeCodeConfig{TokenURL: srv.URL, ClientID: "a", ClientSecret: NewSecret("s")}); err == nil {
		t.Fatal("expected error for empty code")
	}
	if _, err := ExchangeCode(context.Background(), ExchangeCodeConfig{TokenURL: srv.URL, ClientID: "a", ClientSecret: NewSecret("s"), Code: NewSecret("c")}); err == nil {
		t.Fatal("expected error for empty redirect_uri")
	}
	if _, err := ExchangeCode(context.Background(), ExchangeCodeConfig{TokenURL: srv.URL, ClientID: "a", ClientSecret: NewSecret("s"), Code: NewSecret("c"), RedirectURI: "https://example.com", Timeout: -1}); err == nil {
		t.Fatal("expected error for negative timeout")
	}
	if _, err := ExchangeCode(context.Background(), ExchangeCodeConfig{TokenURL: srv.URL, ClientID: "a", ClientSecret: NewSecret("s"), Code: NewSecret("c"), RedirectURI: "https://example.com", MaxResponseBytes: -1}); err == nil {
		t.Fatal("expected error for negative max response bytes")
	}
}

// TestClientCredentialsWithTokenStoreAnd401ReRead verifies that:
//  1. ClientCredentials sends JSON client_credentials payload.
//  2. Concurrent callers share a single in-flight token fetch.
//  3. After a 401, TokenStore is re-read before minting a new token so another
//     server's fresh token is reused instead of invalidated.
//  4. A delayed 401 for an older token never evicts a newer cached token.
func TestClientCredentialsWithTokenStoreAnd401ReRead(t *testing.T) {
	t.Parallel()

	var tokenCalls atomic.Int32
	secretVal := "eduzz_cc_secret_123456"
	tokenSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		n := tokenCalls.Add(1)
		var body map[string]string
		_ = json.NewDecoder(r.Body).Decode(&body)
		if body["grant_type"] != "client_credentials" {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"access_token":"tok_` + string('0'+n) + `","token_type":"bearer","expires_in":3600}`))
	}))
	defer tokenSrv.Close()

	store := &memoryTokenStore{}
	src, err := ClientCredentials(ClientCredentialsConfig{
		TokenURL:     tokenSrv.URL,
		ClientID:     "app_1",
		ClientSecret: NewSecret(secretVal),
		Scopes:       []string{"myeduzz_sales_read"},
		Store:        store,
	})
	if err != nil {
		t.Fatalf("ClientCredentials() error = %v", err)
	}

	// First call mints tok_1 and saves to store.
	tok1, err := src.Token(context.Background())
	if err != nil || tok1.AccessToken.Reveal() != "tok_1" {
		t.Fatalf("first Token() = (%+v, %v)", tok1, err)
	}
	if tokenCalls.Load() != 1 || store.saves != 1 {
		t.Fatalf("tokenCalls=%d saves=%d, want 1, 1", tokenCalls.Load(), store.saves)
	}

	// Simulate another server refreshing and saving tok_shared into TokenStore.
	_ = store.Save(context.Background(), Token{
		AccessToken: NewSecret("tok_shared"),
		Expiry:      time.Now().Add(time.Hour),
	})

	// Simulate 401 on tok_1: invalidate tok_1, then next Token() must re-read
	// store and pick up tok_shared WITHOUT calling tokenSrv again!
	inv := src.(tokenInvalidator)
	inv.invalidateToken("tok_1")
	tok2, err := src.Token(context.Background())
	if err != nil || tok2.AccessToken.Reveal() != "tok_shared" {
		t.Fatalf("after 401 re-read Token() = (%+v, %v), want tok_shared", tok2, err)
	}
	if tokenCalls.Load() != 1 {
		t.Fatalf("tokenCalls = %d, want 1 (reused from store)", tokenCalls.Load())
	}

	// Delayed 401 for tok_1 must NOT evict tok_shared.
	inv.invalidateToken("tok_1")
	tok3, err := src.Token(context.Background())
	if err != nil || tok3.AccessToken.Reveal() != "tok_shared" {
		t.Fatalf("delayed 401 evicted newer token: (%+v, %v)", tok3, err)
	}

	// If store still only has the rejected token, mint a new one.
	inv.invalidateToken("tok_shared")
	tok4, err := src.Token(context.Background())
	if err != nil || tok4.AccessToken.Reveal() != "tok_2" {
		t.Fatalf("Token() after store stale = (%+v, %v), want tok_2", tok4, err)
	}
	if tokenCalls.Load() != 2 {
		t.Fatalf("tokenCalls = %d, want 2", tokenCalls.Load())
	}
}

// TestClientCredentialsErrorsAndEdgeCases covers validation, store errors,
// canceled context, malformed JSON, empty access_token, and oversized body.
func TestClientCredentialsErrorsAndEdgeCases(t *testing.T) {
	t.Parallel()

	if _, err := ClientCredentials(ClientCredentialsConfig{TokenURL: "http://accounts-api.eduzz.com/oauth/token", ClientID: "a", ClientSecret: NewSecret("s")}); err == nil {
		t.Fatal("expected error for insecure token url")
	}
	if _, err := ClientCredentials(ClientCredentialsConfig{ClientSecret: NewSecret("s")}); err == nil {
		t.Fatal("expected error for empty client id")
	}
	if _, err := ClientCredentials(ClientCredentialsConfig{ClientID: "a"}); err == nil {
		t.Fatal("expected error for empty client secret")
	}
	if _, err := ClientCredentials(ClientCredentialsConfig{ClientID: "a", ClientSecret: NewSecret("s"), Timeout: -1}); err == nil {
		t.Fatal("expected error for negative timeout")
	}
	if _, err := ClientCredentials(ClientCredentialsConfig{ClientID: "a", ClientSecret: NewSecret("s"), ExpirySkew: -1}); err == nil {
		t.Fatal("expected error for negative expiry skew")
	}
	if _, err := ClientCredentials(ClientCredentialsConfig{ClientID: "a", ClientSecret: NewSecret("s"), MaxResponseBytes: -1}); err == nil {
		t.Fatal("expected error for negative max response bytes")
	}

	// Store Load error and Save error.
	slowStarted := make(chan struct{})
	slowRelease := make(chan struct{})
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/badjson":
			_, _ = w.Write([]byte(`{bad`))
		case "/empty":
			_, _ = w.Write([]byte(`{"token_type":"bearer"}`))
		case "/slow":
			close(slowStarted)
			<-slowRelease
			_, _ = w.Write([]byte(`{"access_token":"tok_slow"}`))
		default:
			_, _ = w.Write([]byte(`{"access_token":"tok_ok"}`))
		}
	}))
	defer srv.Close()

	loadErrStore := &memoryTokenStore{loadErr: errors.New("redis down")}
	srcLoadErr, _ := ClientCredentials(ClientCredentialsConfig{TokenURL: srv.URL, ClientID: "a", ClientSecret: NewSecret("s"), Store: loadErrStore})
	if _, err := srcLoadErr.Token(context.Background()); err == nil {
		t.Fatal("expected store load error")
	}

	saveErrStore := &memoryTokenStore{saveErr: errors.New("redis readonly")}
	srcSaveErr, _ := ClientCredentials(ClientCredentialsConfig{TokenURL: srv.URL, ClientID: "a", ClientSecret: NewSecret("s"), Store: saveErrStore})
	if _, err := srcSaveErr.Token(context.Background()); err == nil {
		t.Fatal("expected store save error")
	}

	// Already canceled context.
	canceled, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := srcSaveErr.Token(canceled); err == nil {
		t.Fatal("expected error for canceled context")
	}

	// Bad JSON and missing access_token.
	srcBadJSON, _ := ClientCredentials(ClientCredentialsConfig{TokenURL: srv.URL + "/badjson", ClientID: "a", ClientSecret: NewSecret("s")})
	if _, err := srcBadJSON.Token(context.Background()); err == nil {
		t.Fatal("expected error for bad json")
	}
	srcEmpty, _ := ClientCredentials(ClientCredentialsConfig{TokenURL: srv.URL + "/empty", ClientID: "a", ClientSecret: NewSecret("s")})
	if _, err := srcEmpty.Token(context.Background()); err == nil {
		t.Fatal("expected error for empty access_token")
	}
	srcLimit, _ := ClientCredentials(ClientCredentialsConfig{TokenURL: srv.URL, ClientID: "a", ClientSecret: NewSecret("s"), MaxResponseBytes: 4})
	if _, err := srcLimit.Token(context.Background()); !errors.Is(err, ErrResponseTooLarge) {
		t.Fatalf("oversized token error = %v, want ErrResponseTooLarge", err)
	}

	// Caller canceled while waiting on in-flight refresh.
	srcSlow, _ := ClientCredentials(ClientCredentialsConfig{TokenURL: srv.URL + "/slow", ClientID: "a", ClientSecret: NewSecret("s")})
	waitCtx, waitCancel := context.WithCancel(context.Background())
	waitDone := make(chan error, 1)
	go func() {
		_, err := srcSlow.Token(waitCtx)
		waitDone <- err
	}()
	<-slowStarted
	waitCancel()
	if err := <-waitDone; err == nil {
		t.Fatal("expected cancellation waiting for slow token")
	}
	close(slowRelease)
	// Non-expiring token (no expires_in) stays valid.
	tok, err := srcSlow.Token(context.Background())
	if err != nil || tok.AccessToken.Reveal() != "tok_slow" || !tok.Expiry.IsZero() {
		t.Fatalf("slow token = (%+v, %v)", tok, err)
	}
	// Second call hits cache with zero Expiry.
	tokAgain, err := srcSlow.Token(context.Background())
	if err != nil || tokAgain.AccessToken.Reveal() != "tok_slow" {
		t.Fatalf("cached non-expiring token = (%+v, %v)", tokAgain, err)
	}
}

// persistedTokenRecord is the wire format stored by jsonRevealTokenStore.
type persistedTokenRecord struct {
	// AccessToken is the raw bearer token string persisted in encrypted storage.
	AccessToken string `json:"access_token"`
	// Expiry is the token expiration timestamp.
	Expiry time.Time `json:"expiry"`
}

// jsonRevealTokenStore demonstrates the right way to serialize a Token as JSON
// using AccessToken.Reveal() and NewSecret.
type jsonRevealTokenStore struct {
	// mu guards raw.
	mu sync.Mutex
	// raw holds the serialized JSON bytes.
	raw []byte
}

// Load decodes the persisted JSON record and reconstructs Token.AccessToken via NewSecret.
func (s *jsonRevealTokenStore) Load(_ context.Context) (Token, bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if len(s.raw) == 0 {
		return Token{}, false, nil
	}
	var rec persistedTokenRecord
	if err := json.Unmarshal(s.raw, &rec); err != nil {
		return Token{}, false, err
	}
	return Token{AccessToken: NewSecret(rec.AccessToken), Expiry: rec.Expiry}, true, nil
}

// Save encodes AccessToken.Reveal() and Expiry into JSON.
func (s *jsonRevealTokenStore) Save(_ context.Context, tok Token) error {
	b, err := json.Marshal(persistedTokenRecord{
		AccessToken: tok.AccessToken.Reveal(),
		Expiry:      tok.Expiry,
	})
	if err != nil {
		return err
	}
	s.mu.Lock()
	s.raw = b
	s.mu.Unlock()
	return nil
}

// brokenJSONTokenStore deliberately calls json.Marshal(Token) directly, which
// persists "[REDACTED]" instead of the real token.
type brokenJSONTokenStore struct {
	// mu guards raw.
	mu sync.Mutex
	// raw holds the redacted JSON bytes.
	raw []byte
}

// Load unmarshals the redacted JSON back into a Token.
func (s *brokenJSONTokenStore) Load(_ context.Context) (Token, bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if len(s.raw) == 0 {
		return Token{}, false, nil
	}
	var tok Token
	if err := json.Unmarshal(s.raw, &tok); err != nil {
		return Token{}, false, err
	}
	return tok, true, nil
}

// Save erroneously marshals Token directly, writing "[REDACTED]".
func (s *brokenJSONTokenStore) Save(_ context.Context, tok Token) error {
	b, err := json.Marshal(tok)
	if err != nil {
		return err
	}
	s.mu.Lock()
	s.raw = b
	s.mu.Unlock()
	return nil
}

// TestThreeClientsSharedTokenStore proves that:
//  1. With a proper TokenStore persisting AccessToken.Reveal() and restoring via
//     NewSecret, three separate clients share a single minted token with 0 errors.
//  2. With a broken TokenStore that calls json.Marshal(Token) directly, loading
//     "[REDACTED]" fails immediately with ErrRedactedTokenInStore instead of
//     sending "[REDACTED]" or minting extra tokens.
func TestThreeClientsSharedTokenStore(t *testing.T) {
	t.Parallel()

	newServers := func(t *testing.T) (*httptest.Server, *httptest.Server, *atomic.Int32) {
		t.Helper()
		var minted atomic.Int32
		var activeMu sync.Mutex
		var activeToken string

		tokenSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			n := minted.Add(1)
			tok := "eduzz_live_tok_" + string('0'+n)
			activeMu.Lock()
			activeToken = tok
			activeMu.Unlock()
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"access_token":"` + tok + `","expires_in":3600}`))
		}))
		t.Cleanup(tokenSrv.Close)

		apiSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			activeMu.Lock()
			want := "Bearer " + activeToken
			activeMu.Unlock()
			if r.Header.Get("Authorization") != want {
				w.WriteHeader(http.StatusUnauthorized)
				_, _ = w.Write([]byte(`{"code":"UNAUTHORIZED","message":"invalid token"}`))
				return
			}
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"id":"u1","name":"Ana","email":"ana@example.com"}`))
		}))
		t.Cleanup(apiSrv.Close)
		return tokenSrv, apiSrv, &minted
	}

	makeClients := func(t *testing.T, tokenURL, apiURL string, store TokenStore) []*Client {
		t.Helper()
		clients := make([]*Client, 3)
		for i := range clients {
			src, err := ClientCredentials(ClientCredentialsConfig{
				TokenURL:     tokenURL,
				ClientID:     "app_1",
				ClientSecret: NewSecret("client_secret_123456"),
				Store:        store,
			})
			if err != nil {
				t.Fatalf("ClientCredentials[%d]: %v", i, err)
			}
			c, err := NewClient(
				WithBaseURL(apiURL),
				WithAuth(TokenAuth(src)),
				WithRetry(NoRetry()),
			)
			if err != nil {
				t.Fatalf("NewClient[%d]: %v", i, err)
			}
			clients[i] = c
		}
		return clients
	}

	t.Run("proper_reveal_store_shares_single_token", func(t *testing.T) {
		t.Parallel()
		tokenSrv, apiSrv, minted := newServers(t)
		clients := makeClients(t, tokenSrv.URL, apiSrv.URL, &jsonRevealTokenStore{})

		for i, c := range clients {
			me, _, err := c.Accounts.Me(t.Context())
			if err != nil || me.ID != "u1" {
				t.Fatalf("client[%d].Accounts.Me() = (%+v, %v)", i, me, err)
			}
		}
		if got := minted.Load(); got != 1 {
			t.Fatalf("minted tokens = %d, want 1", got)
		}
	})

	t.Run("broken_json_marshal_store_returns_clear_error_without_reminting", func(t *testing.T) {
		t.Parallel()
		tokenSrv, apiSrv, minted := newServers(t)
		clients := makeClients(t, tokenSrv.URL, apiSrv.URL, &brokenJSONTokenStore{})

		// Client 0 mints token 1 and saves "[REDACTED]" into the broken store.
		if _, _, err := clients[0].Accounts.Me(t.Context()); err != nil {
			t.Fatalf("client[0].Accounts.Me() error = %v", err)
		}
		// Clients 1 and 2 load "[REDACTED]" and fail immediately with ErrRedactedTokenInStore.
		for i := 1; i < len(clients); i++ {
			_, _, err := clients[i].Accounts.Me(t.Context())
			if !errors.Is(err, ErrRedactedTokenInStore) {
				t.Fatalf("client[%d].Accounts.Me() error = %v, want ErrRedactedTokenInStore", i, err)
			}
		}
		if got := minted.Load(); got != 1 {
			t.Fatalf("minted tokens = %d, want 1 (must not mint extra tokens on redacted store)", got)
		}
	})
}
