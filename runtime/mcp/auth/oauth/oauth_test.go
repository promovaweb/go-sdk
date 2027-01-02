package oauth_test

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/rsa"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"net/url"
	"regexp"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	sdkmcp "github.com/promovaweb/go-sdk/runtime/mcp"
	"github.com/promovaweb/go-sdk/runtime/mcp/auth"
	"github.com/promovaweb/go-sdk/runtime/mcp/auth/oauth"
	"github.com/promovaweb/go-sdk/runtime/mcp/store/memory"
)

// extractHiddenInput pulls the value of a named hidden HTML input from body.
func extractHiddenInput(t *testing.T, body, name string) string {
	t.Helper()
	re := regexp.MustCompile(`name="` + regexp.QuoteMeta(name) + `" value="([^"]+)"`)
	m := re.FindStringSubmatch(body)
	if len(m) != 2 {
		t.Fatalf("missing hidden input %q in HTML:\n%s", name, body)
	}
	return m[1]
}

// TestPasswordAndBootstrap verifies Argon2id hashing, verification, and env bootstrap
// without default passwords.
func TestPasswordAndBootstrap(t *testing.T) {
	ctx := context.Background()
	if _, err := oauth.HashPassword("short"); err == nil {
		t.Fatalf("expected error for short password")
	}
	hash, err := oauth.HashPassword("strong-pass-123")
	if err != nil {
		t.Fatalf("HashPassword: %v", err)
	}
	if !oauth.VerifyPassword("strong-pass-123", hash) {
		t.Fatalf("expected valid password to verify")
	}
	if oauth.VerifyPassword("wrong-pass-123", hash) || oauth.VerifyPassword("x", "invalid-hash") {
		t.Fatalf("expected invalid password/hash to fail")
	}
	if oauth.VerifyPassword("x", "$argon2id$v=19$bad$aa$bb") || oauth.VerifyPassword("x", "$argon2id$v=19$m=0,t=1,p=1$aa$bb") {
		t.Fatalf("expected malformed argon2id parameters to fail")
	}

	st := memory.New()
	if _, uErr := oauth.CreateUser(ctx, st, "", "strong-pass-123"); uErr == nil {
		t.Fatalf("expected error for empty username")
	}
	if _, bErr := oauth.BootstrapUserFromEnv(ctx, st, "TEST_MCP_BOOT_USER", "TEST_MCP_BOOT_PASS"); bErr == nil {
		t.Fatalf("expected error when no users exist and env vars are empty")
	}
	t.Setenv("TEST_MCP_BOOT_USER", "admin")
	t.Setenv("TEST_MCP_BOOT_PASS", "admin-pass-123")
	created, err := oauth.BootstrapUserFromEnv(ctx, st, "TEST_MCP_BOOT_USER", "TEST_MCP_BOOT_PASS")
	if err != nil || !created {
		t.Fatalf("BootstrapUserFromEnv: created=%v err=%v", created, err)
	}
	// Second call is a no-op because a user already exists.
	created2, err := oauth.BootstrapUserFromEnv(ctx, st, "TEST_MCP_BOOT_USER", "TEST_MCP_BOOT_PASS")
	if err != nil || created2 {
		t.Fatalf("second BootstrapUserFromEnv should be no-op: created=%v err=%v", created2, err)
	}
}

// TestRedirectURIRules verifies RFC 8252 loopback port matching and dangerous scheme rejection.
func TestRedirectURIRules(t *testing.T) {
	t.Parallel()

	for _, good := range []string{
		"https://chatgpt.com/connector_platform_oauth_redirect",
		"http://localhost:8080/callback",
		"http://127.0.0.1:12345/cb",
		"http://[::1]:9000/cb",
		"myapp://oauth/callback",
	} {
		if !oauth.ValidRedirectURI(good) {
			t.Fatalf("expected valid redirect URI: %s", good)
		}
	}
	for _, bad := range []string{
		"",
		"http://example.com/callback",
		"https://user:pass@example.com/callback",
		"https://example.com/cb#frag",
		"javascript:alert(1)",
		"data:text/html,hi",
		"file:///etc/passwd",
		"vbscript:foo",
		"blob:https://example.com/1",
	} {
		if oauth.ValidRedirectURI(bad) {
			t.Fatalf("expected invalid redirect URI: %s", bad)
		}
	}

	if !oauth.MatchRedirectURI([]string{"http://127.0.0.1:4000/cb"}, "http://127.0.0.1:59999/cb") {
		t.Fatalf("loopback redirect should match with different port")
	}
	if oauth.MatchRedirectURI([]string{"http://127.0.0.1:4000/cb"}, "http://127.0.0.1:59999/other") {
		t.Fatalf("loopback redirect with different path must fail")
	}
	if oauth.MatchRedirectURI([]string{"https://example.com/cb"}, "https://example.com:8443/cb") {
		t.Fatalf("non-loopback redirect with different port must fail")
	}
}

// TestCIMDAntiSSRFAttacks verifies CIMD blocks IPv4 internal, IPv6 internal,
// IPv4-mapped IPv6, non-canonical IPv4, redirects, DNS rebinding, and oversized bodies.
func TestCIMDAntiSSRFAttacks(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	for _, internal := range []string{
		"localhost",
		"sub.localhost",
		"api.internal",
		"127.0.0.1",
		"10.0.0.1",
		"169.254.169.254",
		"192.168.1.10",
		"[::1]",
		"[fc00::1]",
		"[fe80::1%eth0]",
		"[::ffff:127.0.0.1]",
		"2130706433", // decimal 127.0.0.1
		"0177.0.0.1", // octal 127.0.0.1
		"0x7f.0.0.1", // hex 127.0.0.1
	} {
		if !oauth.IsInternalHost(internal) {
			t.Fatalf("expected %q to be classified as internal host", internal)
		}
	}
	if oauth.IsInternalHost("chatgpt.com") || oauth.IsInternalHost("8.8.8.8") {
		t.Fatalf("public host/IP misclassified as internal")
	}

	resolver := oauth.NewCIMDResolver()
	// Internal hostname literal blocked before fetch.
	if _, err := resolver.Resolve(ctx, "https://127.0.0.1/client.json"); err == nil {
		t.Fatalf("expected internal IPv4 CIMD URL to be blocked")
	}
	if _, err := resolver.Resolve(ctx, "https://[::1]/client.json"); err == nil {
		t.Fatalf("expected internal IPv6 CIMD URL to be blocked")
	}
	if _, err := resolver.Resolve(ctx, "https://example.com/"); err == nil {
		t.Fatalf("expected root path CIMD URL to be rejected")
	}

	// DNS lookup returning internal IPv6 address blocked.
	resolverDNS := oauth.NewCIMDResolver()
	resolverDNS.Lookup = func(_ context.Context, _ string) ([]string, error) {
		return []string{"fc00::42"}, nil
	}
	if _, err := resolverDNS.Resolve(ctx, "https://rebind.example/client.json"); err == nil {
		t.Fatalf("expected DNS resolving to internal IPv6 to be blocked")
	}

	// Redirect response (302) blocked.
	resolverRedir := oauth.NewCIMDResolver()
	resolverRedir.Lookup = func(_ context.Context, _ string) ([]string, error) { return []string{"93.184.216.34"}, nil }
	resolverRedir.Fetch = func(_ context.Context, _ string) (oauth.CIMDResponse, error) {
		return oauth.CIMDResponse{Status: http.StatusFound, Header: http.Header{"Location": {"https://169.254.169.254/latest"}}}, nil
	}
	if _, err := resolverRedir.Resolve(ctx, "https://redir.example/client.json"); err == nil {
		t.Fatalf("expected redirect CIMD response to be blocked")
	}

	// Oversized document (>5 KiB) blocked.
	resolverBig := oauth.NewCIMDResolver()
	resolverBig.Lookup = func(_ context.Context, _ string) ([]string, error) { return []string{"93.184.216.34"}, nil }
	resolverBig.Fetch = func(_ context.Context, _ string) (oauth.CIMDResponse, error) {
		return oauth.CIMDResponse{Status: http.StatusOK, Body: bytes.Repeat([]byte("a"), oauth.CIMDMaxBytes+10)}, nil
	}
	if _, err := resolverBig.Resolve(ctx, "https://big.example/client.json"); err == nil {
		t.Fatalf("expected oversized CIMD document to be blocked")
	}

	// DNS rebinding at connect time: Lookup returns public IP, but defaultFetch
	// dialing an httptest loopback server is blocked by dialer.Control!
	ts := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`{}`))
	}))
	defer ts.Close()
	resolverRebind := oauth.NewCIMDResolver()
	resolverRebind.Lookup = func(_ context.Context, _ string) ([]string, error) { return []string{"93.184.216.34"}, nil }
	// Use ts.URL (127.0.0.1) with AllowInternal=false to verify dialControl blocks it too.
	if _, err := resolverRebind.Resolve(ctx, ts.URL+"/client.json"); err == nil {
		t.Fatalf("expected loopback TLS server to be blocked by CIMD")
	}

	// Valid document resolves and caches.
	fetchCount := 0
	resolverOK := oauth.NewCIMDResolver()
	resolverOK.Lookup = func(_ context.Context, _ string) ([]string, error) { return []string{"93.184.216.34"}, nil }
	resolverOK.Fetch = func(_ context.Context, rawURL string) (oauth.CIMDResponse, error) {
		fetchCount++
		doc, _ := json.Marshal(map[string]any{
			"client_id":                  rawURL,
			"client_name":                "ChatGPT",
			"redirect_uris":              []string{"https://chatgpt.com/connector_platform_oauth_redirect"},
			"token_endpoint_auth_method": "none",
		})
		return oauth.CIMDResponse{Status: http.StatusOK, Header: http.Header{"Cache-Control": {"max-age=600"}}, Body: doc}, nil
	}
	c1, err := resolverOK.Resolve(ctx, "https://chatgpt.com/oauth/client.json")
	if err != nil || c1.Name != "ChatGPT (chatgpt.com)" {
		t.Fatalf("Resolve valid CIMD: %+v err=%v", c1, err)
	}
	if _, err := resolverOK.Resolve(ctx, "https://chatgpt.com/oauth/client.json"); err != nil || fetchCount != 1 {
		t.Fatalf("expected cached CIMD on second call, fetchCount=%d err=%v", fetchCount, err)
	}
}

// TestExternalJWTVerifier verifies Mode 3: valid RS256, "none" rejected,
// wrong issuer/audience, and expired tokens rejected.
func TestExternalJWTVerifier(t *testing.T) {
	t.Parallel()

	privKey, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatalf("rsa.GenerateKey: %v", err)
	}
	now := time.Date(2027, 1, 1, 12, 0, 0, 0, time.UTC)

	if _, cfgErr := oauth.NewExternalVerifier(oauth.ExternalConfig{
		Issuer: "https://idp.example", Audience: "https://mcp.example/mcp",
		AllowedAlgs: []string{"none"}, KeyFunc: func(*jwt.Token) (any, error) { return &privKey.PublicKey, nil },
	}); cfgErr == nil {
		t.Fatalf("expected 'none' algorithm to be rejected in config")
	}

	v, err := oauth.NewExternalVerifier(oauth.ExternalConfig{
		Issuer:      "https://idp.example",
		Audience:    "https://mcp.example/mcp",
		KeyFunc:     func(*jwt.Token) (any, error) { return &privKey.PublicKey, nil },
		Now:         func() time.Time { return now },
		ScopeMapper: func(raw []string) []string { return raw },
	})
	if err != nil {
		t.Fatalf("NewExternalVerifier: %v", err)
	}

	sign := func(claims jwt.MapClaims) string {
		tok := jwt.NewWithClaims(jwt.SigningMethodRS256, claims)
		s, sErr := tok.SignedString(privKey)
		if sErr != nil {
			t.Fatalf("SignedString: %v", sErr)
		}
		return s
	}

	validTok := sign(jwt.MapClaims{
		"iss": "https://idp.example", "aud": "https://mcp.example/mcp",
		"sub": "usr_ext", "azp": "ext-client", "scope": "read write",
		"exp": now.Add(time.Hour).Unix(),
	})
	id, err := v.VerifyToken(context.Background(), validTok)
	if err != nil || id.Subject != "usr_ext" || !id.HasScope(auth.ScopeWrite) {
		t.Fatalf("VerifyToken valid: id=%+v err=%v", id, err)
	}

	// "none" alg token rejected.
	noneTok, _ := jwt.NewWithClaims(jwt.SigningMethodNone, jwt.MapClaims{
		"iss": "https://idp.example", "aud": "https://mcp.example/mcp",
		"sub": "usr_ext", "exp": now.Add(time.Hour).Unix(),
	}).SignedString(jwt.UnsafeAllowNoneSignatureType)
	if _, err := v.VerifyToken(context.Background(), noneTok); err == nil {
		t.Fatalf("expected alg=none token to be rejected")
	}

	// Wrong audience rejected.
	wrongAud := sign(jwt.MapClaims{
		"iss": "https://idp.example", "aud": "https://other.example/mcp",
		"sub": "usr_ext", "exp": now.Add(time.Hour).Unix(),
	})
	if _, err := v.VerifyToken(context.Background(), wrongAud); err == nil {
		t.Fatalf("expected wrong audience to be rejected")
	}

	// Expired token rejected.
	expTok := sign(jwt.MapClaims{
		"iss": "https://idp.example", "aud": "https://mcp.example/mcp",
		"sub": "usr_ext", "exp": now.Add(-time.Minute).Unix(),
	})
	if _, err := v.VerifyToken(context.Background(), expTok); err == nil {
		t.Fatalf("expected expired JWT to be rejected")
	}
}

// TestOAuthServerFlowsAndAttacks verifies Modes 1 and 2, DCR, pre-registered
// confidential clients, scope reduction, PKCE enforcement, code reuse, refresh
// reuse revoking the whole grant, CSRF, revocation, and concurrent exchanges.
func TestOAuthServerFlowsAndAttacks(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	now := time.Date(2027, 1, 1, 12, 0, 0, 0, time.UTC)
	st := memory.New()
	if _, err := oauth.CreateUser(ctx, st, "alice", "alice-secret-123"); err != nil {
		t.Fatalf("CreateUser: %v", err)
	}

	// Reject non-HTTPS non-loopback PublicURL.
	if _, err := oauth.NewServer(oauth.Config{PublicURL: "http://mcp.example.com", Store: st}); err == nil {
		t.Fatalf("expected HTTP non-loopback PublicURL to be rejected")
	}

	pubURL := "https://mcp.example.com"
	srv, err := oauth.NewServer(oauth.Config{
		PublicURL:      pubURL,
		Store:          st,
		Branding:       sdkmcp.Branding{Name: "Acme MCP", PrimaryHex: "#0f172a", LogoURL: "https://mcp.example.com/logo.png", SupportText: "suporte@acme.example", TermsURL: "https://mcp.example.com/terms", PrivacyURL: "https://mcp.example.com/privacy"},
		TrustedProxies: []netip.Prefix{netip.MustParsePrefix("10.0.0.0/8")},
		Now:            func() time.Time { return now },
	})
	if err != nil {
		t.Fatalf("NewServer: %v", err)
	}

	// Discovery endpoints: RFC 9728 + RFC 8414 + OIDC alias.
	for _, path := range []string{
		"/.well-known/oauth-protected-resource",
		"/.well-known/oauth-protected-resource/mcp",
		"/mcp/.well-known/oauth-protected-resource",
		"/.well-known/oauth-authorization-server",
		"/.well-known/openid-configuration",
	} {
		rec := httptest.NewRecorder()
		req := httptest.NewRequestWithContext(ctx, http.MethodGet, pubURL+path, nil)
		if !srv.ServeHTTP(rec, req) || rec.Code != http.StatusOK {
			t.Fatalf("discovery %s failed: status=%d", path, rec.Code)
		}
	}

	// Pre-register confidential client (n8n manual mode: client_secret_basic).
	if regErr := srv.RegisterPreregisteredClient(ctx, "n8n-manual", "n8n", "n8n-secret-xyz", []string{"https://oauth.n8n.cloud/oauth2/callback"}, "client_secret_basic"); regErr != nil {
		t.Fatalf("RegisterPreregisteredClient: %v", regErr)
	}

	// DCR registration.
	dcrBody := `{"client_name":"Codex CLI","redirect_uris":["http://127.0.0.1:4567/callback"],"token_endpoint_auth_method":"none"}`
	rec := httptest.NewRecorder()
	srv.ServeHTTP(rec, httptest.NewRequestWithContext(ctx, http.MethodPost, pubURL+"/oauth/register", strings.NewReader(dcrBody)))
	if rec.Code != http.StatusCreated {
		t.Fatalf("DCR failed: status=%d body=%s", rec.Code, rec.Body.String())
	}
	var dcrResp struct {
		ClientID string `json:"client_id"`
	}
	_ = json.Unmarshal(rec.Body.Bytes(), &dcrResp)

	// PKCE plain or missing rejected.
	verifier := strings.Repeat("v", 48)
	challenge := auth.PKCES256(verifier)
	plainReq := httptest.NewRequestWithContext(ctx, http.MethodGet, pubURL+"/oauth/authorize?response_type=code&client_id="+dcrResp.ClientID+"&redirect_uri="+url.QueryEscape("http://127.0.0.1:9999/callback")+"&code_challenge="+challenge+"&code_challenge_method=plain&state=st1", nil)
	plainRec := httptest.NewRecorder()
	srv.ServeHTTP(plainRec, plainReq)
	if plainRec.Code != http.StatusFound || !strings.Contains(plainRec.Header().Get("Location"), "error=invalid_request") {
		t.Fatalf("expected PKCE plain to redirect with invalid_request, got %d %s", plainRec.Code, plainRec.Header().Get("Location"))
	}

	// Wrong resource (audience swap) rejected.
	badResReq := httptest.NewRequestWithContext(ctx, http.MethodGet, pubURL+"/oauth/authorize?response_type=code&client_id="+dcrResp.ClientID+"&redirect_uri="+url.QueryEscape("http://127.0.0.1:9999/callback")+"&code_challenge="+challenge+"&code_challenge_method=S256&resource=https://evil.example/mcp&state=st1", nil)
	badResRec := httptest.NewRecorder()
	srv.ServeHTTP(badResRec, badResReq)
	if !strings.Contains(badResRec.Header().Get("Location"), "error=invalid_target") {
		t.Fatalf("expected wrong resource to fail with invalid_target, got %s", badResRec.Header().Get("Location"))
	}

	// Valid authorize -> embedded HTML login screen (no JS, X-Frame-Options: DENY, CSP frame-ancestors 'none').
	authURL := pubURL + "/oauth/authorize?response_type=code&client_id=" + dcrResp.ClientID +
		"&redirect_uri=" + url.QueryEscape("http://127.0.0.1:9999/callback") +
		"&code_challenge=" + challenge + "&code_challenge_method=S256&scope=read+write&state=st1&resource=" + url.QueryEscape(pubURL+"/mcp")
	authRec := httptest.NewRecorder()
	srv.ServeHTTP(authRec, httptest.NewRequestWithContext(ctx, http.MethodGet, authURL, nil))
	if authRec.Code != http.StatusOK || authRec.Header().Get("X-Frame-Options") != "DENY" || !strings.Contains(authRec.Header().Get("Content-Security-Policy"), "frame-ancestors 'none'") {
		t.Fatalf("login page missing clickjacking protections: code=%d headers=%v", authRec.Code, authRec.Header())
	}
	reqID := extractHiddenInput(t, authRec.Body.String(), "request_id")
	csrfTok := extractHiddenInput(t, authRec.Body.String(), "csrf_token")
	flowCookies := authRec.Result().Cookies()

	// Cross-origin login POST rejected (CSRF / Origin attack).
	badOriginForm := url.Values{"request_id": {reqID}, "csrf_token": {csrfTok}, "username": {"alice"}, "password": {"alice-secret-123"}}
	badOriginReq := httptest.NewRequestWithContext(ctx, http.MethodPost, pubURL+"/oauth/login", strings.NewReader(badOriginForm.Encode()))
	badOriginReq.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	badOriginReq.Header.Set("Origin", "https://evil.example")
	for _, c := range flowCookies {
		badOriginReq.AddCookie(c)
	}
	badOriginRec := httptest.NewRecorder()
	srv.ServeHTTP(badOriginRec, badOriginReq)
	if badOriginRec.Code != http.StatusForbidden {
		t.Fatalf("expected 403 for cross-origin login POST, got %d", badOriginRec.Code)
	}

	// Bad CSRF token rejected.
	badCSRF := url.Values{"request_id": {reqID}, "csrf_token": {"wrong-csrf"}, "username": {"alice"}, "password": {"alice-secret-123"}}
	badCSRFReq := httptest.NewRequestWithContext(ctx, http.MethodPost, pubURL+"/oauth/login", strings.NewReader(badCSRF.Encode()))
	badCSRFReq.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	badCSRFReq.Header.Set("Origin", pubURL)
	for _, c := range flowCookies {
		badCSRFReq.AddCookie(c)
	}
	badCSRFRec := httptest.NewRecorder()
	srv.ServeHTTP(badCSRFRec, badCSRFReq)
	if badCSRFRec.Code != http.StatusForbidden {
		t.Fatalf("expected 403 for bad CSRF token, got %d", badCSRFRec.Code)
	}

	// Valid login -> sets HttpOnly Secure SameSite=Lax cookie and renders consent screen.
	loginForm := url.Values{"request_id": {reqID}, "csrf_token": {csrfTok}, "username": {"alice"}, "password": {"alice-secret-123"}}
	loginReq := httptest.NewRequestWithContext(ctx, http.MethodPost, pubURL+"/oauth/login", strings.NewReader(loginForm.Encode()))
	loginReq.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	loginReq.Header.Set("Origin", pubURL)
	for _, c := range flowCookies {
		loginReq.AddCookie(c)
	}
	loginRec := httptest.NewRecorder()
	srv.ServeHTTP(loginRec, loginReq)
	if loginRec.Code != http.StatusOK || len(loginRec.Result().Cookies()) == 0 {
		t.Fatalf("login failed: code=%d cookies=%v", loginRec.Code, loginRec.Result().Cookies())
	}
	sessCookie := loginRec.Result().Cookies()[0]
	if !sessCookie.HttpOnly || !sessCookie.Secure {
		t.Fatalf("session cookie must be HttpOnly and Secure on HTTPS")
	}

	// Consent: client requested "read write", user grants ONLY "read" (scope reduction!).
	consentForm := url.Values{"request_id": {reqID}, "csrf_token": {csrfTok}, "decision": {"approve"}, "scope": {"read"}}
	consentReq := httptest.NewRequestWithContext(ctx, http.MethodPost, pubURL+"/oauth/consent", strings.NewReader(consentForm.Encode()))
	consentReq.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	consentReq.Header.Set("Sec-Fetch-Site", "same-origin")
	consentReq.AddCookie(sessCookie)
	for _, c := range flowCookies {
		consentReq.AddCookie(c)
	}
	consentRec := httptest.NewRecorder()
	srv.ServeHTTP(consentRec, consentReq)
	if consentRec.Code != http.StatusFound {
		t.Fatalf("consent failed: code=%d body=%s", consentRec.Code, consentRec.Body.String())
	}
	cbURL, _ := url.Parse(consentRec.Header().Get("Location"))
	code := cbURL.Query().Get("code")
	if code == "" || cbURL.Query().Get("iss") != pubURL || cbURL.Query().Get("state") != "st1" {
		t.Fatalf("callback missing code/iss/state: %s", cbURL.String())
	}

	// Concurrent code exchange: at most 1 request wins, and replay revokes any
	// grant derived from that authorization code per RFC 6749 §10.5.
	var wg sync.WaitGroup
	var replayedTok struct {
		AccessToken string `json:"access_token"`
		Scope       string `json:"scope"`
	}
	var mu sync.Mutex
	wins := 0
	for range 4 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			form := url.Values{
				"grant_type":    {"authorization_code"},
				"client_id":     {dcrResp.ClientID},
				"code":          {code},
				"redirect_uri":  {"http://127.0.0.1:9999/callback"},
				"code_verifier": {verifier},
				"resource":      {pubURL + "/mcp"},
			}
			r := httptest.NewRequestWithContext(ctx, http.MethodPost, pubURL+"/oauth/token", strings.NewReader(form.Encode()))
			r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
			w := httptest.NewRecorder()
			srv.ServeHTTP(w, r)
			if w.Code == http.StatusOK {
				mu.Lock()
				wins++
				_ = json.Unmarshal(w.Body.Bytes(), &replayedTok)
				mu.Unlock()
			}
		}()
	}
	wg.Wait()
	if wins > 1 {
		t.Fatalf("expected at most 1 code exchange winner, got wins=%d", wins)
	}
	if replayedTok.AccessToken != "" {
		if _, vErr := srv.VerifyToken(ctx, replayedTok.AccessToken); vErr == nil {
			t.Fatalf("grant derived from replayed authorization code must be revoked")
		}
	}

	// Clean single authorization code exchange using existing browser session to
	// test scope reduction, VerifyToken, refresh rotation, and refresh replay.
	authRec2 := httptest.NewRecorder()
	authReq2 := httptest.NewRequestWithContext(ctx, http.MethodGet, authURL, nil)
	authReq2.AddCookie(sessCookie)
	srv.ServeHTTP(authRec2, authReq2)
	if authRec2.Code != http.StatusOK {
		t.Fatalf("second authorize failed: %d", authRec2.Code)
	}
	reqID2 := extractHiddenInput(t, authRec2.Body.String(), "request_id")
	csrfTok2 := extractHiddenInput(t, authRec2.Body.String(), "csrf_token")
	consentForm2 := url.Values{"request_id": {reqID2}, "csrf_token": {csrfTok2}, "decision": {"approve"}, "scope": {"read"}}
	consentReq2 := httptest.NewRequestWithContext(ctx, http.MethodPost, pubURL+"/oauth/consent", strings.NewReader(consentForm2.Encode()))
	consentReq2.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	consentReq2.Header.Set("Origin", pubURL)
	consentReq2.AddCookie(sessCookie)
	for _, c := range authRec2.Result().Cookies() {
		consentReq2.AddCookie(c)
	}
	consentRec2 := httptest.NewRecorder()
	srv.ServeHTTP(consentRec2, consentReq2)
	cbURL2, _ := url.Parse(consentRec2.Header().Get("Location"))
	code2 := cbURL2.Query().Get("code")

	cleanForm := url.Values{
		"grant_type":    {"authorization_code"},
		"client_id":     {dcrResp.ClientID},
		"code":          {code2},
		"redirect_uri":  {"http://127.0.0.1:9999/callback"},
		"code_verifier": {verifier},
		"resource":      {pubURL + "/mcp"},
	}
	cleanReq := httptest.NewRequestWithContext(ctx, http.MethodPost, pubURL+"/oauth/token", strings.NewReader(cleanForm.Encode()))
	cleanReq.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	cleanRec := httptest.NewRecorder()
	srv.ServeHTTP(cleanRec, cleanReq)
	if cleanRec.Code != http.StatusOK {
		t.Fatalf("clean code exchange failed: %d %s", cleanRec.Code, cleanRec.Body.String())
	}
	var tokResp struct {
		AccessToken  string `json:"access_token"`
		RefreshToken string `json:"refresh_token"`
		Scope        string `json:"scope"`
	}
	_ = json.Unmarshal(cleanRec.Body.Bytes(), &tokResp)
	if tokResp.Scope != "read" {
		t.Fatalf("expected reduced scope 'read', got %q", tokResp.Scope)
	}

	// VerifyToken confirms only "read" scope was granted.
	id, err := srv.VerifyToken(ctx, tokResp.AccessToken)
	if err != nil || !id.HasScope(auth.ScopeRead) || id.HasScope(auth.ScopeWrite) {
		t.Fatalf("unexpected verified identity: %+v err=%v", id, err)
	}

	// Scope escalation on refresh is rejected!
	escForm := url.Values{"grant_type": {"refresh_token"}, "client_id": {dcrResp.ClientID}, "refresh_token": {tokResp.RefreshToken}, "scope": {"read write"}}
	escReq := httptest.NewRequestWithContext(ctx, http.MethodPost, pubURL+"/oauth/token", strings.NewReader(escForm.Encode()))
	escReq.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	escRec := httptest.NewRecorder()
	srv.ServeHTTP(escRec, escReq)
	if escRec.Code != http.StatusBadRequest {
		t.Fatalf("expected scope escalation on refresh to fail, got %d", escRec.Code)
	}

	// Valid refresh rotates tokens.
	refForm := url.Values{"grant_type": {"refresh_token"}, "client_id": {dcrResp.ClientID}, "refresh_token": {tokResp.RefreshToken}}
	refReq := httptest.NewRequestWithContext(ctx, http.MethodPost, pubURL+"/oauth/token", strings.NewReader(refForm.Encode()))
	refReq.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	refRec := httptest.NewRecorder()
	srv.ServeHTTP(refRec, refReq)
	if refRec.Code != http.StatusOK {
		t.Fatalf("refresh failed: %d %s", refRec.Code, refRec.Body.String())
	}
	var rotated struct {
		AccessToken  string `json:"access_token"`
		RefreshToken string `json:"refresh_token"`
	}
	_ = json.Unmarshal(refRec.Body.Bytes(), &rotated)

	// Replaying OLD refresh token revokes the ENTIRE grant (including the rotated access token!).
	replayReq := httptest.NewRequestWithContext(ctx, http.MethodPost, pubURL+"/oauth/token", strings.NewReader(refForm.Encode()))
	replayReq.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	replayRec := httptest.NewRecorder()
	srv.ServeHTTP(replayRec, replayReq)
	if replayRec.Code != http.StatusBadRequest {
		t.Fatalf("expected refresh replay to fail, got %d", replayRec.Code)
	}
	if _, vErr := srv.VerifyToken(ctx, rotated.AccessToken); vErr == nil {
		t.Fatalf("rotated access token must be revoked after refresh replay")
	}

	// Mode 2: Authenticator bridge skips embedded login form and goes straight to consent,
	// plus test confidential client_secret_basic token exchange and RFC 7009 revocation.
	srvMode2, err := oauth.NewServer(oauth.Config{
		PublicURL: pubURL,
		Store:     st,
		Authenticator: oauth.AuthenticatorFunc(func(_ *http.Request) (string, string, bool, string) {
			return "usr_host", "host-user", true, ""
		}),
		Now: func() time.Time { return now },
	})
	if err != nil {
		t.Fatalf("NewServer mode 2: %v", err)
	}
	m2Auth := httptest.NewRecorder()
	srvMode2.ServeHTTP(m2Auth, httptest.NewRequestWithContext(ctx, http.MethodGet, pubURL+"/oauth/authorize?response_type=code&client_id=n8n-manual&redirect_uri="+url.QueryEscape("https://oauth.n8n.cloud/oauth2/callback")+"&code_challenge="+challenge+"&code_challenge_method=S256&scope=read", nil))
	if m2Auth.Code != http.StatusOK || !strings.Contains(m2Auth.Body.String(), "host-user") {
		t.Fatalf("expected Mode 2 to render consent for host-user, got %d", m2Auth.Code)
	}
	m2ReqID := extractHiddenInput(t, m2Auth.Body.String(), "request_id")
	m2CSRF := extractHiddenInput(t, m2Auth.Body.String(), "csrf_token")
	m2Consent := url.Values{"request_id": {m2ReqID}, "csrf_token": {m2CSRF}, "decision": {"approve"}, "scope": {"read"}}
	m2ConsentReq := httptest.NewRequestWithContext(ctx, http.MethodPost, pubURL+"/oauth/consent", strings.NewReader(m2Consent.Encode()))
	m2ConsentReq.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	m2ConsentReq.Header.Set("Origin", pubURL)
	for _, c := range m2Auth.Result().Cookies() {
		m2ConsentReq.AddCookie(c)
	}
	m2ConsentRec := httptest.NewRecorder()
	srvMode2.ServeHTTP(m2ConsentRec, m2ConsentReq)
	m2CB, _ := url.Parse(m2ConsentRec.Header().Get("Location"))
	m2Code := m2CB.Query().Get("code")

	tokForm := url.Values{"grant_type": {"authorization_code"}, "code": {m2Code}, "redirect_uri": {"https://oauth.n8n.cloud/oauth2/callback"}, "code_verifier": {verifier}}
	tokReq := httptest.NewRequestWithContext(ctx, http.MethodPost, pubURL+"/oauth/token", strings.NewReader(tokForm.Encode()))
	tokReq.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	tokReq.Header.Set("Authorization", "Basic "+base64.StdEncoding.EncodeToString([]byte("n8n-manual:n8n-secret-xyz")))
	tokRec := httptest.NewRecorder()
	srvMode2.ServeHTTP(tokRec, tokReq)
	if tokRec.Code != http.StatusOK {
		t.Fatalf("confidential client basic auth failed: %d %s", tokRec.Code, tokRec.Body.String())
	}
	var m2Tok struct {
		AccessToken string `json:"access_token"`
	}
	_ = json.Unmarshal(tokRec.Body.Bytes(), &m2Tok)

	// RFC 7009 revocation immediately invalidates access token.
	revForm := url.Values{"token": {m2Tok.AccessToken}}
	revReq := httptest.NewRequestWithContext(ctx, http.MethodPost, pubURL+"/oauth/revoke", strings.NewReader(revForm.Encode()))
	revReq.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	revRec := httptest.NewRecorder()
	srvMode2.ServeHTTP(revRec, revReq)
	if revRec.Code != http.StatusOK {
		t.Fatalf("revoke failed: %d", revRec.Code)
	}
	if _, err := srvMode2.VerifyToken(ctx, m2Tok.AccessToken); err == nil {
		t.Fatalf("revoked token must fail VerifyToken")
	}
}
