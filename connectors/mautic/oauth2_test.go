package mautic

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"
)

// TestOAuth2SingleFlightAndRotation verifies single-flight refresh, isolated
// cancellation, refresh token rotation, and OnToken delivery.
func TestOAuth2SingleFlightAndRotation(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var calls atomic.Int32
		block := make(chan struct{})
		started := make(chan struct{}, 1)

		rt := roundTripFunc(func(req *http.Request) (*http.Response, error) {
			n := calls.Add(1)
			if n == 1 {
				select {
				case started <- struct{}{}:
				default:
				}
				<-block
			}
			body := `{"access_token":"tok-` + strconv.Itoa(int(n)) + `","refresh_token":"ref-` + strconv.Itoa(int(n)) + `","expires_in":120,"token_type":"bearer","scope":""}`
			return &http.Response{
				StatusCode: http.StatusOK,
				Header:     http.Header{"Content-Type": {"application/json"}},
				Body:       ioNopCloser(body),
			}, nil
		})

		var mu sync.Mutex
		var delivered []string
		ts, err := RefreshTokenSource(RefreshTokenConfig{
			TokenURL:     "https://mautic.example/oauth/v2/token",
			ClientID:     "cid",
			ClientSecret: NewSecret("csec"),
			InitialToken: Token{RefreshToken: NewSecret("ref-0")},
			RedirectURI:  "https://app.example/cb",
			HTTPClient:   &http.Client{Transport: rt},
			ExpirySkew:   10 * time.Second,
			OnToken: func(tok Token) {
				mu.Lock()
				delivered = append(delivered, tok.AccessToken.Reveal()+":"+tok.RefreshToken.Reveal())
				mu.Unlock()
			},
		})
		if err != nil {
			t.Fatalf("RefreshTokenSource: %v", err)
		}

		// Two concurrent callers: cancel caller 1 while refresh is in flight;
		// caller 2 must still receive the refreshed token and only 1 HTTP call runs.
		ctx1, cancel1 := context.WithCancel(context.Background())
		errCh1 := make(chan error, 1)
		go func() {
			_, tokErr := ts.Token(ctx1)
			errCh1 <- tokErr
		}()
		<-started

		tokCh2 := make(chan Token, 1)
		errCh2 := make(chan error, 1)
		go func() {
			tok, tokErr := ts.Token(context.Background())
			tokCh2 <- tok
			errCh2 <- tokErr
		}()
		synctest.Wait()

		cancel1()
		if waitErr := <-errCh1; !errors.Is(waitErr, context.Canceled) {
			t.Fatalf("caller1 err = %v, want context.Canceled", waitErr)
		}

		close(block)
		if waitErr := <-errCh2; waitErr != nil {
			t.Fatalf("caller2 err = %v", waitErr)
		}
		tok := <-tokCh2
		if tok.AccessToken.Reveal() != "tok-1" || tok.RefreshToken.Reveal() != "ref-1" {
			t.Fatalf("unexpected token: access=%q refresh=%q", tok.AccessToken.Reveal(), tok.RefreshToken.Reveal())
		}
		if calls.Load() != 1 {
			t.Fatalf("calls = %d, want 1", calls.Load())
		}

		// Cached token is reused before skew window.
		tokCached, err := ts.Token(context.Background())
		if err != nil || tokCached.AccessToken.Reveal() != "tok-1" || calls.Load() != 1 {
			t.Fatalf("expected cached token, got %q calls=%d err=%v", tokCached.AccessToken.Reveal(), calls.Load(), err)
		}

		// Advance fake clock past expiry skew (115s of 120s with 10s skew) -> triggers rotation.
		time.Sleep(115 * time.Second)
		tok2, err := ts.Token(context.Background())
		if err != nil {
			t.Fatalf("rotated token err: %v", err)
		}
		if tok2.AccessToken.Reveal() != "tok-2" || tok2.RefreshToken.Reveal() != "ref-2" {
			t.Fatalf("unexpected rotated token: access=%q refresh=%q", tok2.AccessToken.Reveal(), tok2.RefreshToken.Reveal())
		}
		if calls.Load() != 2 {
			t.Fatalf("calls = %d, want 2", calls.Load())
		}

		mu.Lock()
		gotDelivered := append([]string(nil), delivered...)
		mu.Unlock()
		if len(gotDelivered) != 2 || gotDelivered[0] != "tok-1:ref-1" || gotDelivered[1] != "tok-2:ref-2" {
			t.Fatalf("OnToken delivered = %v", gotDelivered)
		}
	})
}

// TestOAuth2ClientCredentialsAndAuthCode verifies client credentials,
// authorization code URL generation, code exchange, and refresh fallback.
func TestOAuth2ClientCredentialsAndAuthCode(t *testing.T) {
	var lastForm url.Values
	var lastAuthHeader string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = r.ParseForm()
		lastForm = r.PostForm
		lastAuthHeader = r.Header.Get("Authorization")
		w.Header().Set("Content-Type", "application/json")
		switch r.FormValue("code") {
		case "bad-status":
			w.WriteHeader(http.StatusBadRequest)
			_ = json.NewEncoder(w).Encode(map[string]string{"error": "invalid_grant", "error_description": "expired code"})
		case "bad-json":
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte("{bad"))
		case "missing-token":
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{"expires_in":60}`))
		case "no-refresh":
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{"access_token":"at-only","expires_in":60}`))
		default:
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{"access_token":"at-123","refresh_token":"rt-456","expires_in":3600,"token_type":"bearer","scope":""}`))
		}
	}))
	defer srv.Close()

	// ClientCredentials with AuthInHeader + Scopes + OnToken.
	var gotCallback Token
	cc, err := ClientCredentials(ClientCredentialsConfig{
		TokenURL:     srv.URL + "/oauth/v2/token",
		ClientID:     "my-id",
		ClientSecret: NewSecret("my-sec"),
		Scopes:       []string{"api"},
		AuthInHeader: true,
		OnToken:      func(tok Token) { gotCallback = tok },
	})
	if err != nil {
		t.Fatalf("ClientCredentials: %v", err)
	}
	tok, err := cc.Token(context.Background())
	if err != nil || tok.AccessToken.Reveal() != "at-123" || gotCallback.AccessToken.Reveal() != "at-123" {
		t.Fatalf("cc.Token = (%q, %v)", tok.AccessToken.Reveal(), err)
	}
	if !strings.HasPrefix(lastAuthHeader, "Basic ") || lastForm.Get("scope") != "api" {
		t.Fatalf("unexpected header=%q form=%v", lastAuthHeader, lastForm)
	}

	// Nil and canceled context checks.
	if _, tokErr := cc.Token(nil); tokErr == nil { //nolint:staticcheck // testing nil ctx guard
		t.Fatal("expected error for nil ctx")
	}
	cctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, tokErr := cc.Token(cctx); tokErr == nil {
		t.Fatal("expected error for canceled ctx")
	}

	// AuthorizationCodeURL requires state and builds expected URL.
	authCfg := AuthorizationCodeConfig{
		AuthorizeURL: srv.URL + "/oauth/v2/authorize",
		TokenURL:     srv.URL + "/oauth/v2/token",
		ClientID:     "cid",
		ClientSecret: NewSecret("csec"),
		RedirectURI:  "https://app.example/callback",
		Scopes:       []string{"s1"},
	}
	uStr, err := AuthorizationCodeURL(authCfg, "csrf-state-1")
	if err != nil {
		t.Fatalf("AuthorizationCodeURL: %v", err)
	}
	u, err := url.Parse(uStr)
	if err != nil || u.Query().Get("state") != "csrf-state-1" || u.Query().Get("response_type") != "code" || u.Query().Get("scope") != "s1" {
		t.Fatalf("unexpected authorize url: %s", uStr)
	}

	// ExchangeAuthorizationCode success & error cases.
	exTok, err := ExchangeAuthorizationCode(context.Background(), authCfg, "good-code")
	if err != nil || exTok.AccessToken.Reveal() != "at-123" || exTok.RefreshToken.Reveal() != "rt-456" {
		t.Fatalf("ExchangeAuthorizationCode = (%+v, %v)", exTok, err)
	}
	if _, exErr := ExchangeAuthorizationCode(context.Background(), authCfg, "bad-status"); !errors.Is(exErr, ErrBadRequest) {
		t.Fatalf("bad-status err = %v, want ErrBadRequest", exErr)
	}
	if _, exErr := ExchangeAuthorizationCode(context.Background(), authCfg, "bad-json"); exErr == nil {
		t.Fatal("expected decode error")
	}
	if _, exErr := ExchangeAuthorizationCode(context.Background(), authCfg, "missing-token"); exErr == nil {
		t.Fatal("expected missing access_token error")
	}

	// RefreshTokenSource preserves existing refresh token when server omits rotated refresh_token.
	rtPreserve, err := RefreshTokenSource(RefreshTokenConfig{
		TokenURL:     srv.URL + "/oauth/v2/token",
		ClientID:     "cid",
		ClientSecret: NewSecret("csec"),
		InitialToken: Token{RefreshToken: NewSecret("keep-me")},
		HTTPClient: &http.Client{Transport: roundTripFunc(func(_ *http.Request) (*http.Response, error) {
			return &http.Response{
				StatusCode: http.StatusOK,
				Header:     http.Header{"Content-Type": {"application/json"}},
				Body:       ioNopCloser(`{"access_token":"new-at"}`),
			}, nil
		})},
	})
	if err != nil {
		t.Fatalf("RefreshTokenSource preserve: %v", err)
	}
	ptok, err := rtPreserve.Token(context.Background())
	if err != nil || ptok.RefreshToken.Reveal() != "keep-me" {
		t.Fatalf("expected preserved refresh token, got %q err=%v", ptok.RefreshToken.Reveal(), err)
	}
	// Non-expiring token (Expiry.IsZero()) stays valid.
	ptok2, err := rtPreserve.Token(context.Background())
	if err != nil || ptok2.AccessToken.Reveal() != "new-at" {
		t.Fatalf("expected cached non-expiring token: %v", err)
	}

	// RefreshTokenSource with expired AccessToken and empty RefreshToken fails cleanly.
	rtNoRef, err := RefreshTokenSource(RefreshTokenConfig{
		TokenURL:     srv.URL + "/oauth/v2/token",
		ClientID:     "cid",
		ClientSecret: NewSecret("csec"),
		InitialToken: Token{AccessToken: NewSecret("old"), Expiry: time.Now().Add(-time.Hour)},
	})
	if err != nil {
		t.Fatalf("rtNoRef: %v", err)
	}
	if _, err := rtNoRef.Token(context.Background()); err == nil {
		t.Fatal("expected error when refresh token is empty")
	}
}

// TestOAuth2ValidationErrors verifies configuration validation for OAuth 2.0 helpers.
func TestOAuth2ValidationErrors(t *testing.T) {
	// Token endpoint URL validation.
	for _, badURL := range []string{"", "://bad", "ftp://h/t", "https:///nohost", "http://example.com/t", "https://u:p@example.com/t", "https://example.com/t?a=1", "https://example.com/t#f"} {
		if _, err := parseTokenEndpointURL(badURL, false); err == nil {
			t.Errorf("parseTokenEndpointURL(%q) = nil, want error", badURL)
		}
	}
	if _, err := parseTokenEndpointURL("http://mautic.internal/oauth/v2/token", true); err != nil {
		t.Fatalf("allowInsecure token URL failed: %v", err)
	}

	// ClientCredentials validation.
	if _, err := ClientCredentials(ClientCredentialsConfig{}); err == nil {
		t.Fatal("expected error for empty URL")
	}
	if _, err := ClientCredentials(ClientCredentialsConfig{TokenURL: "https://m.example/t"}); err == nil {
		t.Fatal("expected error for empty client id")
	}
	if _, err := ClientCredentials(ClientCredentialsConfig{TokenURL: "https://m.example/t", ClientID: "id"}); err == nil {
		t.Fatal("expected error for empty client secret")
	}
	if _, err := ClientCredentials(ClientCredentialsConfig{TokenURL: "https://m.example/t", ClientID: "id", ClientSecret: NewSecret("s"), Timeout: -1}); err == nil {
		t.Fatal("expected error for negative timeout")
	}
	if _, err := ClientCredentials(ClientCredentialsConfig{TokenURL: "https://m.example/t", ClientID: "id", ClientSecret: NewSecret("s"), ExpirySkew: -1}); err == nil {
		t.Fatal("expected error for negative skew")
	}
	if _, err := ClientCredentials(ClientCredentialsConfig{TokenURL: "https://m.example/t", ClientID: "id", ClientSecret: NewSecret("s"), MaxResponseBytes: -1}); err == nil {
		t.Fatal("expected error for negative max bytes")
	}

	// AuthorizationCodeURL validation.
	if _, err := AuthorizationCodeURL(AuthorizationCodeConfig{}, "s"); err == nil {
		t.Fatal("expected error for empty authorize url")
	}
	if _, err := AuthorizationCodeURL(AuthorizationCodeConfig{AuthorizeURL: "https://m.example/a"}, "s"); err == nil {
		t.Fatal("expected error for empty client id")
	}
	if _, err := AuthorizationCodeURL(AuthorizationCodeConfig{AuthorizeURL: "https://m.example/a", ClientID: "c"}, "s"); err == nil {
		t.Fatal("expected error for empty redirect uri")
	}
	if _, err := AuthorizationCodeURL(AuthorizationCodeConfig{AuthorizeURL: "https://m.example/a", ClientID: "c", RedirectURI: "https://app/cb"}, ""); err == nil {
		t.Fatal("expected error for empty state")
	}

	// ExchangeAuthorizationCode validation.
	if _, err := ExchangeAuthorizationCode(nil, AuthorizationCodeConfig{}, "c"); err == nil { //nolint:staticcheck // testing nil ctx
		t.Fatal("expected error for nil ctx")
	}
	if _, err := ExchangeAuthorizationCode(context.Background(), AuthorizationCodeConfig{}, "c"); err == nil {
		t.Fatal("expected error for bad token url")
	}
	if _, err := ExchangeAuthorizationCode(context.Background(), AuthorizationCodeConfig{TokenURL: "https://m.example/t"}, "c"); err == nil {
		t.Fatal("expected error for empty client id")
	}
	if _, err := ExchangeAuthorizationCode(context.Background(), AuthorizationCodeConfig{TokenURL: "https://m.example/t", ClientID: "c"}, "c"); err == nil {
		t.Fatal("expected error for empty client secret")
	}
	if _, err := ExchangeAuthorizationCode(context.Background(), AuthorizationCodeConfig{TokenURL: "https://m.example/t", ClientID: "c", ClientSecret: NewSecret("s")}, "c"); err == nil {
		t.Fatal("expected error for empty redirect uri")
	}
	if _, err := ExchangeAuthorizationCode(context.Background(), AuthorizationCodeConfig{TokenURL: "https://m.example/t", ClientID: "c", ClientSecret: NewSecret("s"), RedirectURI: "https://app/cb"}, ""); err == nil {
		t.Fatal("expected error for empty code")
	}
	if _, err := ExchangeAuthorizationCode(context.Background(), AuthorizationCodeConfig{TokenURL: "https://m.example/t", ClientID: "c", ClientSecret: NewSecret("s"), RedirectURI: "https://app/cb", Timeout: -1}, "code"); err == nil {
		t.Fatal("expected error for negative timeout")
	}

	// RefreshTokenSource validation.
	if _, err := RefreshTokenSource(RefreshTokenConfig{}); err == nil {
		t.Fatal("expected error for bad url")
	}
	if _, err := RefreshTokenSource(RefreshTokenConfig{TokenURL: "https://m.example/t"}); err == nil {
		t.Fatal("expected error for empty client id")
	}
	if _, err := RefreshTokenSource(RefreshTokenConfig{TokenURL: "https://m.example/t", ClientID: "c"}); err == nil {
		t.Fatal("expected error for empty client secret")
	}
	if _, err := RefreshTokenSource(RefreshTokenConfig{TokenURL: "https://m.example/t", ClientID: "c", ClientSecret: NewSecret("s")}); err == nil {
		t.Fatal("expected error for empty initial token")
	}
	if _, err := RefreshTokenSource(RefreshTokenConfig{TokenURL: "https://m.example/t", ClientID: "c", ClientSecret: NewSecret("s"), InitialToken: Token{RefreshToken: NewSecret("r")}, Timeout: -1}); err == nil {
		t.Fatal("expected error for negative timeout")
	}

	// postOAuthToken network failure & response too large.
	hcErr := &http.Client{Transport: roundTripFunc(func(_ *http.Request) (*http.Response, error) {
		return nil, errors.New("dial failed")
	})}
	if _, err := ExchangeAuthorizationCode(context.Background(), AuthorizationCodeConfig{
		TokenURL: "https://m.example/t", ClientID: "c", ClientSecret: NewSecret("s"), RedirectURI: "https://app/cb", HTTPClient: hcErr,
	}, "code"); err == nil {
		t.Fatal("expected transport error")
	}

	hcBig := &http.Client{Transport: roundTripFunc(func(_ *http.Request) (*http.Response, error) {
		return &http.Response{StatusCode: http.StatusOK, Header: http.Header{}, Body: ioNopCloser(strings.Repeat("a", 64))}, nil
	})}
	if _, err := ExchangeAuthorizationCode(context.Background(), AuthorizationCodeConfig{
		TokenURL: "https://m.example/t", ClientID: "c", ClientSecret: NewSecret("s"), RedirectURI: "https://app/cb", HTTPClient: hcBig, MaxResponseBytes: 10,
	}, "code"); !errors.Is(err, ErrResponseTooLarge) {
		t.Fatalf("err = %v, want ErrResponseTooLarge", err)
	}
}

// TestOAuth2TokenErrorRedactionAnd401Invalidation verifies secret scrubbing
// in token endpoint errors and token cache invalidation after HTTP 401.
func TestOAuth2TokenErrorRedactionAnd401Invalidation(t *testing.T) {
	// Secret and refresh token containing characters that change under URL encoding.
	const rawSecret = "sec+ret/with&chars=1 2%"
	const rawRefresh = "ref+resh/tok&en=9 8%"
	encSecret := url.QueryEscape(rawSecret)
	encRefresh := url.QueryEscape(rawRefresh)
	pathEncSecret := url.PathEscape(rawSecret)

	// Echo raw, query-encoded, path-encoded, and Basic auth values in code, message, errors, body, and headers.
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		authHdr := r.Header.Get("Authorization")
		w.Header().Set("X-Debug-Echo", "raw="+rawSecret+" enc="+encSecret+" ref="+encRefresh+" auth="+authHdr)
		w.Header().Set("Authorization", authHdr)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		_ = json.NewEncoder(w).Encode(map[string]any{
			"error":             "invalid_" + rawSecret + "_" + encSecret,
			"error_description": "failed with " + rawRefresh + " " + encRefresh + " " + pathEncSecret + " " + authHdr,
			"errors": []map[string]any{
				{"code": rawSecret, "message": encRefresh, "field": pathEncSecret},
			},
		})
	}))
	defer srv.Close()

	ts, err := RefreshTokenSource(RefreshTokenConfig{
		TokenURL:     srv.URL + "/oauth/v2/token",
		ClientID:     "client+id",
		ClientSecret: NewSecret(rawSecret),
		InitialToken: Token{RefreshToken: NewSecret(rawRefresh)},
		AuthInHeader: true,
	})
	if err != nil {
		t.Fatalf("RefreshTokenSource: %v", err)
	}
	_, err = ts.Token(context.Background())
	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected *APIError, got %v", err)
	}

	// Verify none of the raw or encoded secrets appear anywhere in apiErr.
	haystacks := []string{
		apiErr.Error(),
		apiErr.Code,
		apiErr.Message,
		string(apiErr.Body),
		apiErr.Header.Get("X-Debug-Echo"),
		apiErr.Header.Get("Authorization"),
	}
	for _, item := range apiErr.Errors {
		haystacks = append(haystacks, item.Code, item.Description, item.Field)
	}
	for _, needle := range []string{rawSecret, encSecret, pathEncSecret, rawRefresh, encRefresh} {
		for _, hay := range haystacks {
			if strings.Contains(hay, needle) {
				t.Fatalf("secret variant %q leaked in %q", needle, hay)
			}
		}
	}

	// 401 response on an API call invalidates the cached OAuth2 token so the next call refreshes.
	var tokenFetches atomic.Int32
	var apiCalls atomic.Int32
	apiSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/oauth/v2/token" {
			n := tokenFetches.Add(1)
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"access_token":"tok-` + strconv.Itoa(int(n)) + `","expires_in":3600}`))
			return
		}
		if apiCalls.Add(1) == 1 {
			w.WriteHeader(http.StatusUnauthorized)
			_, _ = w.Write([]byte(`{"errors":[{"code":401,"message":"expired"}]}`))
			return
		}
		if r.Header.Get("Authorization") != "Bearer tok-2" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"id":1,"username":"admin"}`))
	}))
	defer apiSrv.Close()

	cc, err := ClientCredentials(ClientCredentialsConfig{
		TokenURL:     apiSrv.URL + "/oauth/v2/token",
		ClientID:     "cid",
		ClientSecret: NewSecret("csec"),
	})
	if err != nil {
		t.Fatal(err)
	}
	client, err := NewClient(WithBaseURL(apiSrv.URL), WithAuth(TokenAuth(cc)), WithRetry(NoRetry()))
	if err != nil {
		t.Fatal(err)
	}

	// First call gets 401 -> cached tok-1 is discarded and safe GET retries once with tok-2.
	u, _, err := client.Users.Self(context.Background())
	if err != nil || u.Username != "admin" {
		t.Fatalf("Users.Self after 401 refresh = (%+v, %v), want admin", u, err)
	}
	if tokenFetches.Load() != 2 {
		t.Fatalf("tokenFetches = %d, want 2 after 401 invalidation", tokenFetches.Load())
	}
}

// TestLate401DoesNotDiscardNewToken verifies that a delayed HTTP 401 response
// from a request carrying an older token does not invalidate a newer token
// refreshed concurrently by another request (matching provas/S6-kit.go.txt).
func TestLate401DoesNotDiscardNewToken(t *testing.T) {
	var tokenFetches atomic.Int32
	tokenSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		k := tokenFetches.Add(1)
		w.Header().Set("Content-Type", "application/json")
		_, _ = fmt.Fprintf(w, `{"access_token":"tok-%d-xxxx","token_type":"Bearer","expires_in":3600}`, k)
	}))
	defer tokenSrv.Close()

	slowRelease := make(chan struct{})
	slowArrived := make(chan struct{})
	apiSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") == "Bearer tok-1-xxxx" {
			if r.URL.Path == "/api/contacts/1" {
				close(slowArrived)
				<-slowRelease
			}
			w.WriteHeader(http.StatusUnauthorized)
			_, _ = io.WriteString(w, `{"errors":[{"code":401,"message":"expired"}]}`)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, `{"contact":{"id":1}}`)
	}))
	defer apiSrv.Close()

	src, err := ClientCredentials(ClientCredentialsConfig{
		TokenURL:     tokenSrv.URL,
		ClientID:     "cid",
		ClientSecret: NewSecret("segredo-123"),
	})
	if err != nil {
		t.Fatal(err)
	}
	client, err := NewClient(WithBaseURL(apiSrv.URL), WithAuth(TokenAuth(src)), WithRetry(NoRetry()))
	if err != nil {
		t.Fatal(err)
	}

	slowDone := make(chan error, 1)
	go func() {
		_, _, callErr := client.Contacts.Get(context.Background(), 1)
		slowDone <- callErr
	}()

	<-slowArrived
	if _, _, err := client.Contacts.Get(context.Background(), 2); err != nil {
		t.Fatalf("fast GET failed: %v", err)
	}
	close(slowRelease)
	if err := <-slowDone; err != nil {
		t.Fatalf("slow GET after retry failed: %v", err)
	}
	if _, _, err := client.Contacts.Get(context.Background(), 3); err != nil {
		t.Fatalf("follow-up GET failed: %v", err)
	}
	if got := tokenFetches.Load(); got != 2 {
		t.Fatalf("new token was discarded by late 401: %d token fetches, want 2", got)
	}

	// Cover zero-token guard and non-Bearer request helper directly.
	src.(*oauthTokenSource).invalidateToken(Secret{})
	reqNoBearer, _ := http.NewRequestWithContext(context.Background(), http.MethodGet, "https://mautic.example", nil)
	if !bearerTokenFromRequest(reqNoBearer).IsZero() {
		t.Fatal("expected zero Secret when Authorization is absent")
	}
}
