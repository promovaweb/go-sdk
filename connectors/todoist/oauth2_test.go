package todoist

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

// TestAuthorizeURLAndPKCE verifies PKCE generation, scope separators for
// console vs dynamic apps, access_level, and validation errors.
func TestAuthorizeURLAndPKCE(t *testing.T) {
	t.Parallel()

	pkce, err := GeneratePKCE()
	if err != nil || pkce.Verifier.IsZero() || pkce.Challenge == "" || pkce.Method != "S256" {
		t.Fatalf("GeneratePKCE() = (%+v, %v)", pkce, err)
	}

	// Console app uses comma-separated scopes.
	u1, err := AuthorizeURL(AuthorizeParams{
		ClientID:      "cid_1",
		Scopes:        []string{OAuthScopeDataRead, OAuthScopeDataDelete},
		State:         "st_1",
		RedirectURI:   "https://app.example/cb",
		AppType:       OAuthAppConsole,
		CodeChallenge: pkce.Challenge,
		AccessLevel:   OAuthAccessLevelReadOnly,
	})
	if err != nil {
		t.Fatalf("AuthorizeURL(console) error = %v", err)
	}
	parsed1, _ := url.Parse(u1)
	if parsed1.Query().Get("scope") != "data:read,data:delete" {
		t.Fatalf("console scope = %q, want comma-separated", parsed1.Query().Get("scope"))
	}
	if parsed1.Query().Get("code_challenge_method") != "S256" || parsed1.Query().Get("access_level") != "read_only" {
		t.Fatalf("unexpected query: %v", parsed1.Query())
	}

	// Dynamic / MCP app uses space-separated scopes.
	u2, err := AuthorizeURL(AuthorizeParams{
		ClientID: "cid_2",
		Scopes:   []string{OAuthScopeDataRead, OAuthScopeDataDelete},
		State:    "st_2",
		AppType:  OAuthAppDynamic,
	})
	if err != nil {
		t.Fatalf("AuthorizeURL(dynamic) error = %v", err)
	}
	parsed2, _ := url.Parse(u2)
	if parsed2.Query().Get("scope") != "data:read data:delete" {
		t.Fatalf("dynamic scope = %q, want space-separated", parsed2.Query().Get("scope"))
	}

	// Validation errors.
	badCases := []AuthorizeParams{
		{AuthorizeURL: "http://example.com/oauth", ClientID: "c", Scopes: []string{"data:read"}, State: "s"},
		{Scopes: []string{"data:read"}, State: "s"},
		{ClientID: "c", State: "s"},
		{ClientID: "c", Scopes: []string{"data:read"}},
		{ClientID: "c", Scopes: []string{"data:read"}, State: "s", AppType: "invalid"},
		{ClientID: "c", Scopes: []string{"data:read"}, State: "s", AccessLevel: "invalid"},
	}
	for i, p := range badCases {
		if _, err := AuthorizeURL(p); err == nil {
			t.Errorf("case %d: expected AuthorizeURL error", i)
		}
	}
}

// TestExchangeCodeAndAuthMethods exercises client_secret_post,
// client_secret_basic, none (PKCE), error redaction, and validation.
func TestExchangeCodeAndAuthMethods(t *testing.T) {
	t.Parallel()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = r.ParseForm()
		switch r.FormValue("code") {
		case "echo_err":
			w.WriteHeader(http.StatusBadRequest)
			_, _ = w.Write([]byte(`{"error":"invalid_grant","error_description":"bad secret sec_echo_123456 and code echo_err"}`))
			return
		case "missing_tok":
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"token_type":"Bearer"}`))
			return
		case "bad_json":
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{bad`))
			return
		case "too_big":
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(strings.Repeat("x", 2048)))
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"access_token":  "acc_new_123456",
			"refresh_token": "ref_new_123456",
			"token_type":    "Bearer",
			"scope":         "data:read",
			"expires_in":    3600,
		})
	}))
	defer srv.Close()
	ctx := context.Background()

	for _, method := range []OAuthClientAuthMethod{OAuthClientAuthPost, OAuthClientAuthBasic, OAuthClientAuthNone} {
		tok, err := ExchangeCode(ctx, ExchangeCodeParams{
			TokenURL:     srv.URL,
			ClientID:     "cid",
			ClientSecret: NewSecret("sec_echo_123456"),
			AuthMethod:   method,
			Code:         NewSecret("good_code_123456"),
			RedirectURI:  "https://app.example/cb",
			CodeVerifier: NewSecret("verifier_123456"),
		})
		if err != nil || tok.AccessToken.Reveal() != "acc_new_123456" || tok.RefreshToken.Reveal() != "ref_new_123456" {
			t.Fatalf("ExchangeCode(%s) = (%+v, %v)", method, tok, err)
		}
	}

	// Echoed client_secret and code must be redacted from APIError (S6 Part A).
	_, err := ExchangeCode(ctx, ExchangeCodeParams{
		TokenURL:     srv.URL,
		ClientID:     "cid",
		ClientSecret: NewSecret("sec_echo_123456"),
		Code:         NewSecret("echo_err"),
	})
	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected *APIError, got %v", err)
	}
	if strings.Contains(apiErr.Message, "sec_echo_123456") || strings.Contains(string(apiErr.Body), "sec_echo_123456") {
		t.Fatalf("client_secret leaked in OAuth APIError: msg=%q body=%q", apiErr.Message, string(apiErr.Body))
	}
	if strings.Contains(apiErr.Message, "echo_err") {
		t.Fatalf("authorization code leaked in OAuth APIError: msg=%q", apiErr.Message)
	}

	// Missing access_token, bad JSON, oversized body.
	if _, err := ExchangeCode(ctx, ExchangeCodeParams{TokenURL: srv.URL, ClientID: "cid", ClientSecret: NewSecret("sec_123456"), Code: NewSecret("missing_tok")}); err == nil {
		t.Fatal("expected missing access_token error")
	}
	if _, err := ExchangeCode(ctx, ExchangeCodeParams{TokenURL: srv.URL, ClientID: "cid", ClientSecret: NewSecret("sec_123456"), Code: NewSecret("bad_json")}); err == nil {
		t.Fatal("expected decode error")
	}
	if _, err := ExchangeCode(ctx, ExchangeCodeParams{TokenURL: srv.URL, ClientID: "cid", ClientSecret: NewSecret("sec_123456"), Code: NewSecret("too_big"), MaxResponseBytes: 64}); !errors.Is(err, ErrResponseTooLarge) {
		t.Fatalf("oversized token resp = %v, want ErrResponseTooLarge", err)
	}

	// Validation errors.
	if _, err := ExchangeCode(nil, ExchangeCodeParams{}); err == nil { //nolint:staticcheck // test nil ctx
		t.Fatal("expected nil ctx error")
	}
	if _, err := ExchangeCode(ctx, ExchangeCodeParams{TokenURL: "http://example.com/tok"}); err == nil {
		t.Fatal("expected invalid token url error")
	}
	if _, err := ExchangeCode(ctx, ExchangeCodeParams{TokenURL: srv.URL}); err == nil {
		t.Fatal("expected missing client_id error")
	}
	if _, err := ExchangeCode(ctx, ExchangeCodeParams{TokenURL: srv.URL, ClientID: "cid"}); err == nil {
		t.Fatal("expected missing code error")
	}
	if _, err := ExchangeCode(ctx, ExchangeCodeParams{TokenURL: srv.URL, ClientID: "cid", Code: NewSecret("c"), AuthMethod: "bogus"}); err == nil {
		t.Fatal("expected unknown auth method error")
	}
	if _, err := ExchangeCode(ctx, ExchangeCodeParams{TokenURL: srv.URL, ClientID: "cid", Code: NewSecret("c")}); err == nil {
		t.Fatal("expected missing client_secret error")
	}
	if _, err := ExchangeCode(ctx, ExchangeCodeParams{TokenURL: srv.URL, ClientID: "cid", ClientSecret: NewSecret("s"), Code: NewSecret("c"), Timeout: -1}); err == nil {
		t.Fatal("expected negative timeout error")
	}
	if _, err := ExchangeCode(ctx, ExchangeCodeParams{TokenURL: srv.URL, ClientID: "cid", ClientSecret: NewSecret("s"), Code: NewSecret("c"), MaxResponseBytes: -1}); err == nil {
		t.Fatal("expected negative max bytes error")
	}
}

// TestRefreshTokenSourceRotationSingleFlightAnd401Discard verifies:
// - Single-flight concurrent refresh (only 1 HTTP call for N goroutines)
// - Rotating refresh_token persisted via OnTokenRefresh callback
// - Legacy non-expiring token works without refresh
// - 401 discards cached token: GET retries once with fresh token, POST does NOT retry
func TestRefreshTokenSourceRotationSingleFlightAnd401Discard(t *testing.T) {
	t.Parallel()

	var refreshCalls atomic.Int32
	gate := make(chan struct{})
	tokenSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		<-gate
		n := refreshCalls.Add(1)
		_ = r.ParseForm()
		w.Header().Set("Content-Type", "application/json")
		resp := map[string]any{
			"access_token": "acc_v" + string('0'+n) + "_123456",
			"token_type":   "Bearer",
			"expires_in":   3600,
		}
		if n == 1 {
			resp["refresh_token"] = "ref_rotated_123456"
		}
		_ = json.NewEncoder(w).Encode(resp)
	}))
	defer tokenSrv.Close()

	var callbackTokens []Token
	var cbMu sync.Mutex
	now := time.Date(2027, 1, 1, 10, 0, 0, 0, time.UTC)

	src, err := RefreshTokenSource(RefreshTokenConfig{
		TokenURL:     tokenSrv.URL,
		ClientID:     "cid",
		ClientSecret: NewSecret("csec_123456"),
		InitialToken: Token{RefreshToken: NewSecret("ref_initial_123456")},
		Now:          func() time.Time { return now },
		OnTokenRefresh: func(tok Token) {
			cbMu.Lock()
			callbackTokens = append(callbackTokens, tok)
			cbMu.Unlock()
		},
	})
	if err != nil {
		t.Fatal(err)
	}

	// Single-flight: 4 concurrent callers trigger only 1 refresh; canceled waiter returns promptly.
	baseCtx := t.Context()
	canceledCtx, cancelWaiter := context.WithCancel(baseCtx)
	var wg sync.WaitGroup
	errs := make([]error, 4)
	for i := range 4 {
		wg.Add(1)
		go func(idx int, callCtx context.Context) {
			defer wg.Done()
			_, errs[idx] = src.Token(callCtx)
		}(i, func() context.Context {
			if i == 3 {
				return canceledCtx
			}
			return baseCtx
		}())
	}
	cancelWaiter()
	close(gate)
	wg.Wait()

	if refreshCalls.Load() != 1 {
		t.Fatalf("expected 1 single-flight refresh, got %d", refreshCalls.Load())
	}
	for i := range 3 {
		if errs[i] != nil {
			t.Fatalf("caller %d error = %v", i, errs[i])
		}
	}
	cbMu.Lock()
	if len(callbackTokens) != 1 || callbackTokens[0].RefreshToken.Reveal() != "ref_rotated_123456" {
		t.Fatalf("OnTokenRefresh got %+v", callbackTokens)
	}
	cbMu.Unlock()

	// Cached token returned without refreshing again.
	tok, err := src.Token(context.Background())
	if err != nil || tok.AccessToken.Reveal() != "acc_v1_123456" || refreshCalls.Load() != 1 {
		t.Fatalf("cached Token() = (%+v, %v), calls=%d", tok, err, refreshCalls.Load())
	}

	// 401 discard behavior: GET retries once with refreshed token; POST never retries.
	var getCalls, postCalls atomic.Int32
	apiSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet {
			if getCalls.Add(1) == 1 {
				w.WriteHeader(http.StatusUnauthorized)
				_, _ = w.Write([]byte(`{"error":"expired"}`))
				return
			}
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"id":"t1","content":"ok"}`))
			return
		}
		postCalls.Add(1)
		w.WriteHeader(http.StatusUnauthorized)
		_, _ = w.Write([]byte(`{"error":"expired"}`))
	}))
	defer apiSrv.Close()

	client, err := NewClient(WithBaseURL(apiSrv.URL), WithOAuth2(src), WithRetry(NoRetry()))
	if err != nil {
		t.Fatal(err)
	}
	task, _, err := client.Tasks.Get(context.Background(), "t1")
	if err != nil || task.ID != "t1" || getCalls.Load() != 2 || refreshCalls.Load() != 2 {
		t.Fatalf("GET after 401 = (%+v, %v), getCalls=%d refreshCalls=%d", task, err, getCalls.Load(), refreshCalls.Load())
	}
	// POST receives 401, invalidates token, but MUST NOT retry.
	if _, _, postErr := client.Tasks.Create(context.Background(), TaskCreate{Content: "x"}); !errors.Is(postErr, ErrUnauthorized) || postCalls.Load() != 1 {
		t.Fatalf("POST after 401 = (%v, postCalls=%d), want ErrUnauthorized and 1 call", postErr, postCalls.Load())
	}

	// Legacy non-expiring token (zero Expiry, no RefreshToken).
	legacy, err := RefreshTokenSource(RefreshTokenConfig{
		ClientID:     "cid",
		ClientSecret: NewSecret("csec_123456"),
		InitialToken: Token{AccessToken: NewSecret("legacy_tok_123456")},
	})
	if err != nil {
		t.Fatal(err)
	}
	ltok, err := legacy.Token(context.Background())
	if err != nil || ltok.AccessToken.Reveal() != "legacy_tok_123456" {
		t.Fatalf("legacy Token() = (%+v, %v)", ltok, err)
	}
	// Invalidate empty is no-op; invalidating matching token without refresh_token fails next Token().
	inv := legacy.(TokenInvalidator)
	inv.Invalidate("")
	inv.Invalidate("legacy_tok_123456")
	if _, err := legacy.Token(context.Background()); err == nil {
		t.Fatal("expected error when no refresh_token is available after invalidation")
	}

	// Nil / canceled ctx and config validation errors.
	if _, err := src.Token(nil); err == nil { //nolint:staticcheck // test nil ctx
		t.Fatal("expected nil ctx error")
	}
	if _, err := src.Token(canceledCtx); err == nil {
		t.Fatal("expected canceled ctx error")
	}
	badCfgs := []RefreshTokenConfig{
		{TokenURL: "http://example.com/tok", ClientID: "c", ClientSecret: NewSecret("s"), InitialToken: Token{AccessToken: NewSecret("a")}},
		{ClientSecret: NewSecret("s"), InitialToken: Token{AccessToken: NewSecret("a")}},
		{ClientID: "c", ClientSecret: NewSecret("s")},
		{ClientID: "c", InitialToken: Token{AccessToken: NewSecret("a")}},
		{ClientID: "c", ClientSecret: NewSecret("s"), InitialToken: Token{AccessToken: NewSecret("a")}, ExpirySkew: -1},
		{ClientID: "c", ClientSecret: NewSecret("s"), InitialToken: Token{AccessToken: NewSecret("a")}, Timeout: -1},
	}
	for i, cfg := range badCfgs {
		if _, err := RefreshTokenSource(cfg); err == nil {
			t.Errorf("badCfg %d: expected validation error", i)
		}
	}
}
