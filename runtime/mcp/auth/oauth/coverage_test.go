package oauth

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/rsa"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	sdkmcp "github.com/promovaweb/go-sdk/runtime/mcp"
	"github.com/promovaweb/go-sdk/runtime/mcp/auth"
	"github.com/promovaweb/go-sdk/runtime/mcp/store/memory"
)

// failingStore wraps memory.Store to inject persistence errors in tests.
type failingStore struct {
	// Store embeds the backing in-memory store.
	*memory.Store
	// failErr is the error returned by intercepted write operations.
	failErr error
}

// CountUsers returns failErr when set.
func (f *failingStore) CountUsers(ctx context.Context) (int, error) {
	if f.failErr != nil {
		return 0, f.failErr
	}
	return f.Store.CountUsers(ctx)
}

// SaveClient returns failErr when set.
func (f *failingStore) SaveClient(ctx context.Context, c auth.ClientRecord) error {
	if f.failErr != nil {
		return f.failErr
	}
	return f.Store.SaveClient(ctx, c)
}

// SaveSession returns failErr when set.
func (f *failingStore) SaveSession(ctx context.Context, s auth.BrowserSessionRecord) error {
	if f.failErr != nil {
		return f.failErr
	}
	return f.Store.SaveSession(ctx, s)
}

// SaveAuthCode returns failErr when set.
func (f *failingStore) SaveAuthCode(ctx context.Context, c auth.CodeRecord) error {
	if f.failErr != nil {
		return f.failErr
	}
	return f.Store.SaveAuthCode(ctx, c)
}

// SaveGrant returns failErr when set.
func (f *failingStore) SaveGrant(ctx context.Context, g auth.GrantRecord) error {
	if f.failErr != nil {
		return f.failErr
	}
	return f.Store.SaveGrant(ctx, g)
}

// TestInternalOAuthEdgeCases covers remaining defensive branches across cimd,
// password, redirect, external verifier, html, and server.
func TestInternalOAuthEdgeCases(t *testing.T) {
	ctx := context.Background()

	// CIMDError, isInternalAddr, isNonCanonicalIPv4, IsCIMDClientID, cimdTTL, ParseCIMDDocument.
	if (&CIMDError{Message: "x"}).Error() != "x" {
		t.Fatalf("unexpected CIMDError.Error()")
	}
	if !isInternalAddr(netip.MustParseAddr("::ffff:127.0.0.1")) {
		t.Fatalf("expected mapped loopback to be internal")
	}
	if !isInternalAddr(netip.MustParseAddr("198.18.0.1")) {
		t.Fatalf("expected benchmark prefix to be internal")
	}
	if isNonCanonicalIPv4("1.2.3.4.5") || isNonCanonicalIPv4("1..2") {
		t.Fatalf("unexpected non-canonical IPv4 match")
	}
	if IsCIMDClientID("https://a.com/x#f") || IsCIMDClientID("https://a.com/../x") || IsCIMDClientID("https://[::1") {
		t.Fatalf("expected invalid CIMD client ID")
	}
	if cimdTTL("no-store") != cimdMinTTL || cimdTTL("max-age=5") != cimdMinTTL || cimdTTL("max-age=9999999") != cimdMaxTTL || cimdTTL("public") != cimdDefaultTTL || cimdTTL("max-age=999999999999999999999") != cimdDefaultTTL {
		t.Fatalf("unexpected cimdTTL values")
	}
	for _, badDoc := range []any{
		"not-an-object",
		map[string]any{"client_id": "other"},
		map[string]any{"client_id": "https://a.example/c.json", "client_name": "  "},
		map[string]any{"client_id": "https://a.example/c.json", "client_name": "A", "redirect_uris": []any{}},
		map[string]any{"client_id": "https://a.example/c.json", "client_name": "A", "redirect_uris": []any{"javascript:x"}},
		map[string]any{"client_id": "https://a.example/c.json", "client_name": "A", "redirect_uris": []any{"https://a.example/cb"}, "token_endpoint_auth_method": "client_secret_post"},
		map[string]any{"client_id": "https://a.example/c.json", "client_name": "A", "redirect_uris": []any{"https://a.example/cb"}, "client_secret": "nope"},
	} {
		if _, err := ParseCIMDDocument("https://a.example/c.json", badDoc); err == nil {
			t.Fatalf("expected ParseCIMDDocument error for %+v", badDoc)
		}
	}

	// dialControl and defaultFetch against local httptest server (with AllowInternal=true and false).
	r := NewCIMDResolver()
	if err := r.dialControl("tcp", "bad-addr", nil); err == nil {
		t.Fatalf("expected split host/port error")
	}
	if err := r.dialControl("tcp", "127.0.0.1:443", nil); err == nil {
		t.Fatalf("expected internal address blocked by dialControl")
	}
	if err := r.dialControl("tcp", "93.184.216.34:443", nil); err != nil {
		t.Fatalf("expected public address allowed by dialControl: %v", err)
	}

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		switch req.URL.Path {
		case "/big":
			_, _ = w.Write(bytes.Repeat([]byte("a"), CIMDJWKSMaxBytes+5))
		case "/ok":
			_, _ = w.Write([]byte(`{"ok":true}`))
		case "/badjson":
			_, _ = w.Write([]byte(`{`))
		case "/err":
			w.WriteHeader(http.StatusInternalServerError)
		}
	}))
	defer ts.Close()
	r.AllowInternal = true
	if _, err := r.defaultFetch(ctx, "://bad"); err == nil {
		t.Fatalf("expected bad URL error")
	}
	if _, err := r.defaultFetch(ctx, ts.URL+"/big"); err == nil {
		t.Fatalf("expected oversized body error")
	}
	if resp, err := r.defaultFetch(ctx, ts.URL+"/ok"); err != nil || resp.Status != http.StatusOK {
		t.Fatalf("defaultFetch /ok: %+v err=%v", resp, err)
	}

	// Negative cache hit, lookup failure, fetch error, HTTP 500, invalid JSON, cache eviction.
	r2 := NewCIMDResolver()
	r2.Lookup = func(_ context.Context, _ string) ([]string, error) { return nil, errors.New("dns fail") }
	if _, err := r2.Resolve(ctx, "https://dnsfail.example/c.json"); err == nil {
		t.Fatalf("expected DNS failure")
	}
	// Second call hits negative cache.
	if _, err := r2.Resolve(ctx, "https://dnsfail.example/c.json"); err == nil {
		t.Fatalf("expected cached DNS failure")
	}
	r2.Lookup = func(_ context.Context, _ string) ([]string, error) { return []string{"93.184.216.34"}, nil }
	r2.Fetch = func(_ context.Context, _ string) (CIMDResponse, error) { return CIMDResponse{}, errors.New("net err") }
	if _, err := r2.Resolve(ctx, "https://neterr.example/c.json"); err == nil {
		t.Fatalf("expected fetch error")
	}
	r2.Fetch = func(_ context.Context, _ string) (CIMDResponse, error) {
		return CIMDResponse{}, &CIMDError{Message: "custom"}
	}
	if _, err := r2.Resolve(ctx, "https://customerr.example/c.json"); err == nil {
		t.Fatalf("expected custom CIMD error")
	}
	r2.Fetch = func(_ context.Context, _ string) (CIMDResponse, error) {
		return CIMDResponse{Status: http.StatusInternalServerError}, nil
	}
	if _, err := r2.Resolve(ctx, "https://http500.example/c.json"); err == nil {
		t.Fatalf("expected HTTP 500 error")
	}
	r2.Fetch = func(_ context.Context, _ string) (CIMDResponse, error) {
		return CIMDResponse{Status: http.StatusOK, Body: []byte("{")}, nil
	}
	if _, err := r2.Resolve(ctx, "https://badjson.example/c.json"); err == nil {
		t.Fatalf("expected invalid JSON error")
	}
	r2.Fetch = func(_ context.Context, _ string) (CIMDResponse, error) {
		return CIMDResponse{Status: http.StatusOK, Body: []byte(`{"client_id":"wrong"}`)}, nil
	}
	if _, err := r2.Resolve(ctx, "https://baddoc.example/c.json"); err == nil {
		t.Fatalf("expected ParseCIMDDocument error")
	}
	// Cache update + overflow eviction in storeLocked.
	for i := range cimdMaxEntries + 2 {
		r2.storeLocked("https://c.example/"+string(rune(i/100+65))+string(rune(i%100+65)), cimdCacheEntry{})
	}
	r2.storeLocked("https://c.example/AA", cimdCacheEntry{})

	// Password edge cases & BootstrapUserFromEnv store error.
	if VerifyPassword("x", "$argon2id$v=19$m=abc,t=1,p=1$aa$bb") || VerifyPassword("x", "$argon2id$v=19$m=65536,t=3,p=300$aa$bb") || VerifyPassword("x", "$argon2id$v=19$m=65536,t=3,p=4$!!!$bb") || VerifyPassword("x", "$argon2id$v=19$m=65536,t=3,p=4$YWJj$!!!") {
		t.Fatalf("expected invalid argon2id hashes to fail")
	}
	fs := &failingStore{Store: memory.New(), failErr: errors.New("db down")}
	if _, err := BootstrapUserFromEnv(ctx, fs, "U", "P"); err == nil {
		t.Fatalf("expected CountUsers error")
	}

	// Redirect URI edge cases.
	if ValidRedirectURI("://bad") || MatchRedirectURI([]string{"://bad"}, "http://127.0.0.1:9/cb") || MatchRedirectURI([]string{"https://a.com/cb"}, "://bad") {
		t.Fatalf("expected redirect edge cases to return false")
	}

	// ExternalVerifier edge cases.
	priv, _ := rsa.GenerateKey(rand.Reader, 2048)
	kf := func(*jwt.Token) (any, error) { return &priv.PublicKey, nil }
	if _, err := NewExternalVerifier(ExternalConfig{}); err == nil {
		t.Fatalf("expected error for empty issuer")
	}
	if _, err := NewExternalVerifier(ExternalConfig{Issuer: "https://i"}); err == nil {
		t.Fatalf("expected error for empty audience")
	}
	if _, err := NewExternalVerifier(ExternalConfig{Issuer: "https://i", Audience: "a"}); err == nil {
		t.Fatalf("expected error for nil KeyFunc")
	}
	ev, _ := NewExternalVerifier(ExternalConfig{Issuer: "https://i", Audience: "a", KeyFunc: kf})
	if _, err := ev.VerifyToken(ctx, ""); err == nil {
		t.Fatalf("expected error for empty token")
	}
	noSub, _ := jwt.NewWithClaims(jwt.SigningMethodRS256, jwt.MapClaims{
		"iss": "https://i", "aud": "a", "exp": time.Now().Add(time.Hour).Unix(),
		"scp": []any{"read", "write"},
	}).SignedString(priv)
	if _, err := ev.VerifyToken(ctx, noSub); err == nil {
		t.Fatalf("expected error for missing subject")
	}
	if sc := extractJWTScopes(jwt.MapClaims{"scp": "read write"}); len(sc) != 2 {
		t.Fatalf("expected string scp extraction, got %v", sc)
	}
	if sc := extractJWTScopes(jwt.MapClaims{"scp": []any{"read", "read"}}); len(sc) != 1 {
		t.Fatalf("expected deduped slice scp extraction, got %v", sc)
	}

	// HTML helpers.
	if safeColor("#zzzzzz") != "#0f172a" || safeColor("red") != "#0f172a" || originOfURI("://bad") != "" {
		t.Fatalf("unexpected html helper output")
	}

	// Server helpers, validation, error paths, and edge cases.
	now := time.Date(2027, 1, 1, 12, 0, 0, 0, time.UTC)
	st := memory.New()
	_, _ = CreateUser(ctx, st, "alice", "alice-pass-123")
	if _, err := NewServer(Config{PublicURL: "", Store: st}); err == nil {
		t.Fatalf("expected empty PublicURL error")
	}
	if _, err := NewServer(Config{PublicURL: "https://mcp.example.com", Store: nil}); err == nil {
		t.Fatalf("expected nil Store error")
	}
	srv, err := NewServer(Config{
		PublicURL:       "https://mcp.example.com",
		MCPPath:         "custom/",
		Store:           st,
		TrustedProxies:  []netip.Prefix{netip.MustParsePrefix("10.0.0.0/8")},
		LoginLimiter:    auth.NewRateLimiter(1, time.Minute),
		RegisterLimiter: auth.NewRateLimiter(1, time.Minute),
		Now:             func() time.Time { return now },
	})
	if err != nil {
		t.Fatalf("NewServer: %v", err)
	}
	if srv.ResourceURL() != "https://mcp.example.com/custom" ||
		srv.ResourceMetadataURL() != "https://mcp.example.com/.well-known/oauth-protected-resource/custom" ||
		!strings.Contains(srv.WWWAuthenticateHeader("invalid_token"), "invalid_token") ||
		!strings.Contains(srv.WWWAuthenticateHeader(""), "resource_metadata=") {
		t.Fatalf("unexpected ResourceURL/WWWAuthenticateHeader")
	}

	// RegisterPreregisteredClient validation errors.
	for _, bad := range []struct {
		id, name, sec, method string
		uris                  []string
	}{
		{"", "n", "", "none", []string{"https://a.com/cb"}},
		{"c", "n", "", "none", nil},
		{"c", "n", "", "none", []string{"javascript:x"}},
		{"c", "n", "", "client_secret_post", []string{"https://a.com/cb"}},
	} {
		if regErr := srv.RegisterPreregisteredClient(ctx, bad.id, bad.name, bad.sec, bad.uris, bad.method); regErr == nil {
			t.Fatalf("expected RegisterPreregisteredClient error for %+v", bad)
		}
	}
	_ = srv.RegisterPreregisteredClient(ctx, "pub1", "Pub", "", []string{"https://a.com/cb"}, "")
	_ = srv.RegisterPreregisteredClient(ctx, "conf1", "Conf", "sec123", []string{"https://a.com/cb"}, "")

	// Discovery OPTIONS & MethodNotAllowed + unknown route returns false.
	for _, path := range []string{"/.well-known/oauth-protected-resource", "/.well-known/oauth-authorization-server", "/oauth/register", "/oauth/token", "/oauth/revoke"} {
		w := httptest.NewRecorder()
		srv.ServeHTTP(w, httptest.NewRequestWithContext(ctx, http.MethodOptions, "https://mcp.example.com"+path, nil))
		if w.Code != http.StatusNoContent {
			t.Fatalf("OPTIONS %s: got %d", path, w.Code)
		}
		w2 := httptest.NewRecorder()
		srv.ServeHTTP(w2, httptest.NewRequestWithContext(ctx, http.MethodPut, "https://mcp.example.com"+path, nil))
		if w2.Code != http.StatusMethodNotAllowed {
			t.Fatalf("PUT %s: got %d", path, w2.Code)
		}
	}
	if srv.ServeHTTP(httptest.NewRecorder(), httptest.NewRequestWithContext(ctx, http.MethodGet, "https://mcp.example.com/unknown", nil)) {
		t.Fatalf("unknown route should return false")
	}

	// DCR error branches + rate limit + client_secret_post issuance.
	for _, body := range []string{
		"{",
		`{"redirect_uris":[]}`,
		`{"redirect_uris":["javascript:x"]}`,
		`{"redirect_uris":["https://a.com/cb"],"token_endpoint_auth_method":"weird"}`,
	} {
		w := httptest.NewRecorder()
		rReq := httptest.NewRequestWithContext(ctx, http.MethodPost, "https://mcp.example.com/oauth/register", strings.NewReader(body))
		rReq.RemoteAddr = "10.0.0.1:1234"
		rReq.Header.Set("X-Forwarded-For", "203.0.113.5")
		srv.registerLimiter.Reset("dcr:203.0.113.5")
		srv.ServeHTTP(w, rReq)
		if w.Code != http.StatusBadRequest {
			t.Fatalf("DCR bad body %s: got %d", body, w.Code)
		}
	}
	// Rate limit hit on DCR.
	wRL := httptest.NewRecorder()
	rlReq := httptest.NewRequestWithContext(ctx, http.MethodPost, "https://mcp.example.com/oauth/register", strings.NewReader(`{"redirect_uris":["https://a.com/cb"],"token_endpoint_auth_method":"client_secret_post"}`))
	rlReq.RemoteAddr = "10.0.0.1:1234"
	rlReq.Header.Set("X-Forwarded-For", "203.0.113.5")
	srv.ServeHTTP(wRL, rlReq)
	if wRL.Code != http.StatusTooManyRequests {
		t.Fatalf("expected 429 on DCR rate limit, got %d", wRL.Code)
	}

	// Authorize error branches: method, response_type, invalid client, invalid redirect, Mode 2 redirect to loginURL.
	wM := httptest.NewRecorder()
	srv.ServeHTTP(wM, httptest.NewRequestWithContext(ctx, http.MethodPost, "https://mcp.example.com/oauth/authorize", nil))
	if wM.Code != http.StatusMethodNotAllowed {
		t.Fatalf("expected 405")
	}
	wRT := httptest.NewRecorder()
	srv.ServeHTTP(wRT, httptest.NewRequestWithContext(ctx, http.MethodGet, "https://mcp.example.com/oauth/authorize?response_type=token", nil))
	if wRT.Code != http.StatusBadRequest {
		t.Fatalf("expected 400")
	}
	wIC := httptest.NewRecorder()
	srv.ServeHTTP(wIC, httptest.NewRequestWithContext(ctx, http.MethodGet, "https://mcp.example.com/oauth/authorize?response_type=code&client_id=unknown", nil))
	if wIC.Code != http.StatusBadRequest {
		t.Fatalf("expected 400")
	}
	wIR := httptest.NewRecorder()
	srv.ServeHTTP(wIR, httptest.NewRequestWithContext(ctx, http.MethodGet, "https://mcp.example.com/oauth/authorize?response_type=code&client_id=pub1&redirect_uri=https://evil.com/cb", nil))
	if wIR.Code != http.StatusBadRequest {
		t.Fatalf("expected 400")
	}

	// Login GET/PUT/wrong password/rate limit + Consent deny/no scopes/no session + Revoke refresh.
	wLG := httptest.NewRecorder()
	srv.ServeHTTP(wLG, httptest.NewRequestWithContext(ctx, http.MethodGet, "https://mcp.example.com/oauth/login?request_id=missing", nil))
	if wLG.Code != http.StatusNotFound {
		t.Fatalf("expected 404")
	}
	wLP := httptest.NewRecorder()
	srv.ServeHTTP(wLP, httptest.NewRequestWithContext(ctx, http.MethodPut, "https://mcp.example.com/oauth/login", nil))
	if wLP.Code != http.StatusMethodNotAllowed {
		t.Fatalf("expected 405")
	}

	pending := &pendingAuthRequest{
		id: "p1", csrfToken: "c1", flowCookieHash: auth.SHA256Hex("flow1"), clientID: "pub1", clientName: "Pub",
		redirectURI: "https://a.com/cb", state: "s", codeChallenge: auth.PKCES256(strings.Repeat("v", 48)),
		resource: srv.resourceURL, requestedScopes: []string{auth.ScopeRead}, expiresAt: now.Add(time.Hour),
	}
	srv.savePending(pending)

	wLG2 := httptest.NewRecorder()
	lg2Req := httptest.NewRequestWithContext(ctx, http.MethodGet, "https://mcp.example.com/oauth/login?request_id=p1", nil)
	lg2Req.AddCookie(&http.Cookie{Name: flowCookieName, Value: "flow1"})
	srv.ServeHTTP(wLG2, lg2Req)
	if wLG2.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", wLG2.Code)
	}
	// Wrong password -> 401, second attempt -> 429 rate limited.
	badPassForm := url.Values{"request_id": {"p1"}, "csrf_token": {"c1"}, "username": {"alice"}, "password": {"wrong-pass"}}
	bpReq := httptest.NewRequestWithContext(ctx, http.MethodPost, "https://mcp.example.com/oauth/login", strings.NewReader(badPassForm.Encode()))
	bpReq.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	bpReq.Header.Set("Origin", "https://mcp.example.com")
	bpReq.AddCookie(&http.Cookie{Name: flowCookieName, Value: "flow1"})
	wBP := httptest.NewRecorder()
	srv.ServeHTTP(wBP, bpReq)
	if wBP.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 for wrong password, got %d", wBP.Code)
	}
	bpReq2 := httptest.NewRequestWithContext(ctx, http.MethodPost, "https://mcp.example.com/oauth/login", strings.NewReader(badPassForm.Encode()))
	bpReq2.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	bpReq2.Header.Set("Origin", "https://mcp.example.com")
	bpReq2.AddCookie(&http.Cookie{Name: flowCookieName, Value: "flow1"})
	wBP2 := httptest.NewRecorder()
	srv.ServeHTTP(wBP2, bpReq2)
	if wBP2.Code != http.StatusTooManyRequests {
		t.Fatalf("expected 429 on login rate limit, got %d", wBP2.Code)
	}

	// Consent without session -> 401; with session + deny -> redirect access_denied.
	cForm := url.Values{"request_id": {"p1"}, "csrf_token": {"c1"}, "decision": {"deny"}}
	cReq := httptest.NewRequestWithContext(ctx, http.MethodPost, "https://mcp.example.com/oauth/consent", strings.NewReader(cForm.Encode()))
	cReq.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	cReq.Header.Set("Origin", "https://mcp.example.com")
	cReq.AddCookie(&http.Cookie{Name: flowCookieName, Value: "flow1"})
	wC1 := httptest.NewRecorder()
	srv.ServeHTTP(wC1, cReq)
	if wC1.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 consent without session, got %d", wC1.Code)
	}

	// Token unsupported grant_type + VerifyToken empty/wrong resource.
	wUG := httptest.NewRecorder()
	ugReq := httptest.NewRequestWithContext(ctx, http.MethodPost, "https://mcp.example.com/oauth/token", strings.NewReader("grant_type=client_credentials"))
	ugReq.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	srv.ServeHTTP(wUG, ugReq)
	if wUG.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 unsupported_grant_type")
	}
	if _, vtErr := srv.VerifyToken(ctx, ""); vtErr == nil {
		t.Fatalf("expected empty token error")
	}

	// Multiple Origin headers rejected by assertSameOrigin.
	moReq := httptest.NewRequestWithContext(ctx, http.MethodPost, "https://mcp.example.com/oauth/login", nil)
	moReq.Header.Add("Origin", "https://mcp.example.com")
	moReq.Header.Add("Origin", "https://evil.example")
	if srv.assertSameOrigin(moReq) {
		t.Fatalf("expected multiple Origin headers to fail assertSameOrigin")
	}

	// Pending capacity rejection without evicting active users.
	for i := range defaultMaxPendingAuthRequests {
		srv.savePending(&pendingAuthRequest{id: "id-" + string(rune(i/100+65)) + string(rune(i%100+65)), expiresAt: now.Add(time.Hour)})
	}
	if srv.savePending(&pendingAuthRequest{id: "id-overflow", expiresAt: now.Add(time.Hour)}) {
		t.Fatalf("expected savePending to reject when full")
	}
	// Reset pending map for subsequent tests in this function.
	srv.pendingMu.Lock()
	clear(srv.pending)
	srv.pendingMu.Unlock()
	if srv.getPending("") != nil {
		t.Fatalf("expected nil for empty pending id")
	}

	// Cover remaining branches: CIMD storeLocked duplicate update, redirect/content-length/error,
	// CreateUser bad password & conflict, BootstrapUserFromEnv bad password, MatchRedirectURI empty,
	// ValidatePublicURL bad URL, NewServer slash MCPPath, VerifyToken resource mismatch,
	// Mode 2 loginRedirectURL, existing browser session on authorize, consent errors/deny/no-scope,
	// token grant errors (basic auth decode, bad verifier, bad redirect, bad resource, wrong client on refresh),
	// revoke refresh token, clientIP without port, expired pending cleanup, and failingStore writes.
	r2.storeLocked("https://c.example/dup", cimdCacheEntry{})
	r2.storeLocked("https://c.example/dup", cimdCacheEntry{})
	if _, lErr := NewCIMDResolver().Lookup(ctx, "localhost"); lErr != nil {
		t.Logf("localhost lookup returned: %v", lErr)
	}
	closedTS := httptest.NewServer(nil)
	closedTS.Close()
	if _, fErr := r.defaultFetch(ctx, closedTS.URL+"/nope"); fErr == nil {
		t.Fatalf("expected connection refused")
	}
	clTS := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		switch req.URL.Path {
		case "/redir":
			http.Redirect(w, req, "/ok", http.StatusFound)
		case "/trunc":
			w.Header().Set("Content-Length", "100")
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte("short"))
		default:
			w.Header().Set("Content-Length", "999999")
			w.WriteHeader(http.StatusOK)
		}
	}))
	defer clTS.Close()
	if _, clErr := r.defaultFetch(ctx, clTS.URL+"/cl"); clErr == nil {
		t.Fatalf("expected Content-Length > 5 KiB error")
	}
	if _, trErr := r.defaultFetch(ctx, clTS.URL+"/trunc"); trErr == nil {
		t.Fatalf("expected unexpected EOF error on truncated body")
	}
	if rdResp, rdErr := r.defaultFetch(ctx, clTS.URL+"/redir"); rdErr != nil || rdResp.Status != http.StatusFound {
		t.Fatalf("expected non-followed redirect 302, got %+v err=%v", rdResp, rdErr)
	}

	if _, cuErr := CreateUser(ctx, st, "bob", "short"); cuErr == nil {
		t.Fatalf("expected short password error")
	}
	if _, cuErr := CreateUser(ctx, st, "alice", "alice-pass-123"); cuErr == nil {
		t.Fatalf("expected duplicate user conflict")
	}
	stEmpty := memory.New()
	t.Setenv("TEST_WEAK_U", "weak")
	t.Setenv("TEST_WEAK_P", "123")
	if _, bErr := BootstrapUserFromEnv(ctx, stEmpty, "TEST_WEAK_U", "TEST_WEAK_P"); bErr == nil {
		t.Fatalf("expected weak password bootstrap error")
	}

	if MatchRedirectURI([]string{"https://a.com/cb"}, "") {
		t.Fatalf("empty redirect must not match")
	}
	if _, _, vErr := ValidatePublicURL("https://user:pass@mcp.example.com"); vErr == nil {
		t.Fatalf("expected userinfo PublicURL error")
	}
	if _, nsErr := NewServer(Config{PublicURL: "https://mcp.example.com", MCPPath: "/", Store: st}); nsErr != nil {
		t.Fatalf("NewServer root MCPPath: %v", nsErr)
	}

	// VerifyToken with wrong resource on grant.
	_ = st.SaveGrant(ctx, auth.GrantRecord{
		ID: "g_wrong_res", Subject: "s1", ClientID: "pub1", Resource: "https://other.example/mcp",
		Scopes: []string{auth.ScopeRead}, AccessTokenHash: auth.SHA256Hex("tok_wrong_res"),
		RefreshTokenHash: auth.SHA256Hex("ref_wrong_res"),
		AccessExpiresAt:  now.Add(time.Hour), RefreshExpiresAt: now.Add(24 * time.Hour),
	})
	if _, vErr := srv.VerifyToken(ctx, "tok_wrong_res"); vErr == nil {
		t.Fatalf("expected wrong resource grant to fail VerifyToken")
	}
	if _, vErr := srv.VerifyToken(ctx, "tok_unknown"); vErr == nil {
		t.Fatalf("expected unknown token to fail VerifyToken")
	}

	// Revoke via refresh token.
	revRefReq := httptest.NewRequestWithContext(ctx, http.MethodPost, "https://mcp.example.com/oauth/revoke", strings.NewReader("token=ref_wrong_res"))
	revRefReq.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	wRR := httptest.NewRecorder()
	srv.ServeHTTP(wRR, revRefReq)
	if wRR.Code != http.StatusOK {
		t.Fatalf("revoke refresh failed: %d", wRR.Code)
	}

	// Mode 2 redirect to loginURL + existing session skip-login + consent deny/no-scope/errors.
	srvRedir, _ := NewServer(Config{
		PublicURL: "https://mcp.example.com", Store: st,
		Authenticator: AuthenticatorFunc(func(*http.Request) (string, string, bool, string) {
			return "", "", false, "https://app.example/login"
		}),
		Now: func() time.Time { return now },
	})
	ch := auth.PKCES256(strings.Repeat("v", 48))
	wM2 := httptest.NewRecorder()
	srvRedir.ServeHTTP(wM2, httptest.NewRequestWithContext(ctx, http.MethodGet, "https://mcp.example.com/oauth/authorize?response_type=code&client_id=pub1&redirect_uri="+url.QueryEscape("https://a.com/cb")+"&code_challenge="+ch+"&code_challenge_method=S256", nil))
	if wM2.Code != http.StatusFound || wM2.Header().Get("Location") != "https://app.example/login" {
		t.Fatalf("expected redirect to loginURL, got %d %s", wM2.Code, wM2.Header().Get("Location"))
	}

	// Existing browser session skips login on authorize.
	_ = st.SaveSession(ctx, auth.BrowserSessionRecord{TokenHash: auth.SHA256Hex("sess_ok"), Subject: "s1", Username: "alice", ExpiresAt: now.Add(time.Hour)})
	authWithSess := httptest.NewRequestWithContext(ctx, http.MethodGet, "https://mcp.example.com/oauth/authorize?response_type=code&client_id=pub1&redirect_uri="+url.QueryEscape("https://a.com/cb")+"&code_challenge="+ch+"&code_challenge_method=S256&scope=read", nil)
	authWithSess.AddCookie(&http.Cookie{Name: sessionCookieName, Value: "sess_ok"})
	wAS := httptest.NewRecorder()
	srv.ServeHTTP(wAS, authWithSess)
	if wAS.Code != http.StatusOK {
		t.Fatalf("expected consent page for existing session, got %d", wAS.Code)
	}

	// Consent method, origin, missing pending, bad CSRF, deny, and no scopes granted.
	wCM := httptest.NewRecorder()
	srv.ServeHTTP(wCM, httptest.NewRequestWithContext(ctx, http.MethodGet, "https://mcp.example.com/oauth/consent", nil))
	if wCM.Code != http.StatusMethodNotAllowed {
		t.Fatalf("expected 405")
	}
	wCO := httptest.NewRecorder()
	srv.ServeHTTP(wCO, httptest.NewRequestWithContext(ctx, http.MethodPost, "https://mcp.example.com/oauth/consent", nil))
	if wCO.Code != http.StatusForbidden {
		t.Fatalf("expected 403")
	}
	cMiss := httptest.NewRequestWithContext(ctx, http.MethodPost, "https://mcp.example.com/oauth/consent", strings.NewReader("request_id=nope&csrf_token=x"))
	cMiss.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	cMiss.Header.Set("Origin", "https://mcp.example.com")
	wCMiss := httptest.NewRecorder()
	srv.ServeHTTP(wCMiss, cMiss)
	if wCMiss.Code != http.StatusNotFound {
		t.Fatalf("expected 404")
	}
	srv.savePending(&pendingAuthRequest{id: "p_deny", csrfToken: "c_deny", flowCookieHash: auth.SHA256Hex("fd"), clientID: "pub1", redirectURI: "https://a.com/cb", requestedScopes: []string{auth.ScopeRead}, expiresAt: now.Add(time.Hour)})
	cBadCSRF := httptest.NewRequestWithContext(ctx, http.MethodPost, "https://mcp.example.com/oauth/consent", strings.NewReader("request_id=p_deny&csrf_token=wrong"))
	cBadCSRF.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	cBadCSRF.Header.Set("Origin", "https://mcp.example.com")
	cBadCSRF.AddCookie(&http.Cookie{Name: flowCookieName, Value: "fd"})
	wCBad := httptest.NewRecorder()
	srv.ServeHTTP(wCBad, cBadCSRF)
	if wCBad.Code != http.StatusForbidden {
		t.Fatalf("expected 403")
	}
	cDeny := httptest.NewRequestWithContext(ctx, http.MethodPost, "https://mcp.example.com/oauth/consent", strings.NewReader("request_id=p_deny&csrf_token=c_deny&decision=deny"))
	cDeny.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	cDeny.Header.Set("Origin", "https://mcp.example.com")
	cDeny.AddCookie(&http.Cookie{Name: sessionCookieName, Value: "sess_ok"})
	cDeny.AddCookie(&http.Cookie{Name: flowCookieName, Value: "fd"})
	wCDeny := httptest.NewRecorder()
	srv.ServeHTTP(wCDeny, cDeny)
	if wCDeny.Code != http.StatusFound || !strings.Contains(wCDeny.Header().Get("Location"), "access_denied") {
		t.Fatalf("expected access_denied redirect")
	}
	srv.savePending(&pendingAuthRequest{id: "p_empty", csrfToken: "c_empty", flowCookieHash: auth.SHA256Hex("fe"), clientID: "pub1", redirectURI: "https://a.com/cb", requestedScopes: []string{auth.ScopeRead}, expiresAt: now.Add(time.Hour)})
	cNoScope := httptest.NewRequestWithContext(ctx, http.MethodPost, "https://mcp.example.com/oauth/consent", strings.NewReader("request_id=p_empty&csrf_token=c_empty&decision=approve"))
	cNoScope.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	cNoScope.Header.Set("Origin", "https://mcp.example.com")
	cNoScope.AddCookie(&http.Cookie{Name: sessionCookieName, Value: "sess_ok"})
	cNoScope.AddCookie(&http.Cookie{Name: flowCookieName, Value: "fe"})
	wCNo := httptest.NewRecorder()
	srv.ServeHTTP(wCNo, cNoScope)
	if wCNo.Code != http.StatusFound || !strings.Contains(wCNo.Header().Get("Location"), "access_denied") {
		t.Fatalf("expected access_denied when no scopes selected")
	}

	// Token endpoint error branches: invalid Basic auth, unknown client, bad verifier, wrong redirect, wrong resource, wrong PKCE, wrong client on refresh.
	for _, tc := range []struct {
		authHdr string
		form    url.Values
		want    int
	}{
		{"Basic !!!", url.Values{"grant_type": {"authorization_code"}}, http.StatusUnauthorized},
		{"Basic dXNlcm9ubHk=", url.Values{"grant_type": {"authorization_code"}}, http.StatusUnauthorized},
		{"", url.Values{"grant_type": {"authorization_code"}, "client_id": {"unknown"}}, http.StatusUnauthorized},
		{"", url.Values{"grant_type": {"authorization_code"}, "client_id": {"pub1"}, "code": {""}, "code_verifier": {"short"}}, http.StatusBadRequest},
		{"", url.Values{"grant_type": {"refresh_token"}, "client_id": {"unknown"}}, http.StatusUnauthorized},
		{"", url.Values{"grant_type": {"refresh_token"}, "client_id": {"pub1"}, "refresh_token": {""}}, http.StatusBadRequest},
	} {
		tr := httptest.NewRequestWithContext(ctx, http.MethodPost, "https://mcp.example.com/oauth/token", strings.NewReader(tc.form.Encode()))
		tr.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		if tc.authHdr != "" {
			tr.Header.Set("Authorization", tc.authHdr)
		}
		tw := httptest.NewRecorder()
		srv.ServeHTTP(tw, tr)
		if tw.Code != tc.want {
			t.Fatalf("token error case %+v: got %d, want %d", tc.form, tw.Code, tc.want)
		}
	}

	// Code exchange with mismatched redirect, resource, and verifier.
	verifier := strings.Repeat("z", 48)
	for _, tc := range []struct {
		code, redir, res, ver string
	}{
		{"c_redir", "https://wrong.com/cb", "", verifier},
		{"c_res", "https://a.com/cb", "https://other.example/mcp", verifier},
		{"c_pkce", "https://a.com/cb", "", strings.Repeat("y", 48)},
	} {
		_ = st.SaveAuthCode(ctx, auth.CodeRecord{
			CodeHash: auth.SHA256Hex(tc.code), ClientID: "pub1", Subject: "s1",
			RedirectURI: "https://a.com/cb", CodeChallenge: auth.PKCES256(verifier),
			Resource: srv.resourceURL, Scopes: []string{auth.ScopeRead}, ExpiresAt: now.Add(time.Minute),
		})
		f := url.Values{"grant_type": {"authorization_code"}, "client_id": {"pub1"}, "code": {tc.code}, "redirect_uri": {tc.redir}, "code_verifier": {tc.ver}, "resource": {tc.res}}
		tr := httptest.NewRequestWithContext(ctx, http.MethodPost, "https://mcp.example.com/oauth/token", strings.NewReader(f.Encode()))
		tr.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		tw := httptest.NewRecorder()
		srv.ServeHTTP(tw, tr)
		if tw.Code != http.StatusBadRequest {
			t.Fatalf("expected 400 for %s, got %d", tc.code, tw.Code)
		}
	}

	// Refresh by wrong client revokes grant.
	_ = st.SaveGrant(ctx, auth.GrantRecord{
		ID: "g_other_cli", Subject: "s1", ClientID: "conf1", Resource: srv.resourceURL,
		Scopes: []string{auth.ScopeRead}, AccessTokenHash: auth.SHA256Hex("a_oc"), RefreshTokenHash: auth.SHA256Hex("r_oc"),
		AccessExpiresAt: now.Add(time.Hour), RefreshExpiresAt: now.Add(24 * time.Hour),
	})
	rfWrong := httptest.NewRequestWithContext(ctx, http.MethodPost, "https://mcp.example.com/oauth/token", strings.NewReader("grant_type=refresh_token&client_id=pub1&refresh_token=r_oc"))
	rfWrong.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	wRW := httptest.NewRecorder()
	srv.ServeHTTP(wRW, rfWrong)
	if wRW.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for wrong client refresh, got %d", wRW.Code)
	}

	// clientIP without port + expired pending prune + unknown scope fallback + failingStore writes.
	noPortReq := httptest.NewRequestWithContext(ctx, http.MethodGet, "https://mcp.example.com/", nil)
	noPortReq.RemoteAddr = "203.0.113.9"
	if srv.clientIP(noPortReq) != "203.0.113.9" {
		t.Fatalf("unexpected clientIP without port")
	}
	srv.savePending(&pendingAuthRequest{id: "expired_p", expiresAt: now.Add(-time.Minute)})
	srv.savePending(&pendingAuthRequest{id: "fresh_p", expiresAt: now.Add(time.Hour)})
	if sc := srv.parseRequestedScopes("unknown_only"); len(sc) != 1 || sc[0] != auth.ScopeRead {
		t.Fatalf("expected default read scope, got %v", sc)
	}
	srv.renderConsentPage(httptest.NewRecorder(), &pendingAuthRequest{id: "x", requestedScopes: []string{"custom_scope"}}, "alice")

	// Failing store paths on DCR, login SaveSession, consent SaveAuthCode, token SaveGrant.
	fs2 := &failingStore{Store: st, failErr: errors.New("write failed")}
	srvFail, _ := NewServer(Config{PublicURL: "https://mcp.example.com", Store: fs2, Now: func() time.Time { return now }})
	wFD := httptest.NewRecorder()
	srvFail.ServeHTTP(wFD, httptest.NewRequestWithContext(ctx, http.MethodPost, "https://mcp.example.com/oauth/register", strings.NewReader(`{"redirect_uris":["https://a.com/cb"]}`)))
	if wFD.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500 on DCR SaveClient failure, got %d", wFD.Code)
	}
	srvFail.savePending(&pendingAuthRequest{id: "fp1", csrfToken: "fc1", flowCookieHash: auth.SHA256Hex("ff1"), clientID: "pub1", redirectURI: "https://a.com/cb", requestedScopes: []string{auth.ScopeRead}, expiresAt: now.Add(time.Hour)})
	flReq := httptest.NewRequestWithContext(ctx, http.MethodPost, "https://mcp.example.com/oauth/login", strings.NewReader("request_id=fp1&csrf_token=fc1&username=alice&password=alice-pass-123"))
	flReq.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	flReq.Header.Set("Origin", "https://mcp.example.com")
	flReq.AddCookie(&http.Cookie{Name: flowCookieName, Value: "ff1"})
	wFL := httptest.NewRecorder()
	srvFail.ServeHTTP(wFL, flReq)
	if wFL.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500 on login SaveSession failure, got %d", wFL.Code)
	}
	fcReq := httptest.NewRequestWithContext(ctx, http.MethodPost, "https://mcp.example.com/oauth/consent", strings.NewReader("request_id=fp1&csrf_token=fc1&decision=approve&scope=read"))
	fcReq.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	fcReq.Header.Set("Origin", "https://mcp.example.com")
	fcReq.AddCookie(&http.Cookie{Name: sessionCookieName, Value: "sess_ok"})
	fcReq.AddCookie(&http.Cookie{Name: flowCookieName, Value: "ff1"})
	wFC := httptest.NewRecorder()
	srvFail.ServeHTTP(wFC, fcReq)
	if wFC.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500 on consent SaveAuthCode failure, got %d", wFC.Code)
	}
	_ = st.SaveAuthCode(ctx, auth.CodeRecord{
		CodeHash: auth.SHA256Hex("c_fail_grant"), ClientID: "pub1", Subject: "s1",
		RedirectURI: "https://a.com/cb", CodeChallenge: auth.PKCES256(verifier),
		Resource: srvFail.resourceURL, Scopes: []string{auth.ScopeRead}, ExpiresAt: now.Add(time.Minute),
	})
	ftReq := httptest.NewRequestWithContext(ctx, http.MethodPost, "https://mcp.example.com/oauth/token", strings.NewReader(url.Values{
		"grant_type": {"authorization_code"}, "client_id": {"pub1"}, "code": {"c_fail_grant"}, "redirect_uri": {"https://a.com/cb"}, "code_verifier": {verifier},
	}.Encode()))
	ftReq.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	wFT := httptest.NewRecorder()
	srvFail.ServeHTTP(wFT, ftReq)
	if wFT.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500 on token SaveGrant failure, got %d", wFT.Code)
	}

	// Cover remaining server.go lines: DCR >16KiB, DCR confidential client_secret,
	// CIMD resolve failure in authorize, ParseForm errors on login/consent/token/revoke,
	// login missing pending & user rate limit > IP rate limit, unknown client auth method,
	// and invalid browser session cookie.
	srv.registerLimiter.Reset("dcr:192.0.2.1")
	bigDCR := httptest.NewRequestWithContext(ctx, http.MethodPost, "https://mcp.example.com/oauth/register", strings.NewReader(strings.Repeat("a", maxRegisterBodyBytes+10)))
	bigDCR.RemoteAddr = "192.0.2.1:1234"
	wBig := httptest.NewRecorder()
	srv.ServeHTTP(wBig, bigDCR)
	if wBig.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for oversized DCR, got %d", wBig.Code)
	}
	srv.registerLimiter.Reset("dcr:192.0.2.1")
	confDCR := httptest.NewRequestWithContext(ctx, http.MethodPost, "https://mcp.example.com/oauth/register", strings.NewReader(`{"redirect_uris":["https://a.com/cb"],"token_endpoint_auth_method":"client_secret_post"}`))
	confDCR.RemoteAddr = "192.0.2.1:1234"
	wConf := httptest.NewRecorder()
	srv.ServeHTTP(wConf, confDCR)
	if wConf.Code != http.StatusCreated || !strings.Contains(wConf.Body.String(), `"client_secret"`) {
		t.Fatalf("expected 201 with client_secret, got %d %s", wConf.Code, wConf.Body.String())
	}

	wCIMDFail := httptest.NewRecorder()
	srv.ServeHTTP(wCIMDFail, httptest.NewRequestWithContext(ctx, http.MethodGet, "https://mcp.example.com/oauth/authorize?response_type=code&client_id=https://127.0.0.1/c.json&redirect_uri=https://a.com/cb", nil))
	if wCIMDFail.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for blocked CIMD in authorize, got %d", wCIMDFail.Code)
	}

	for _, ep := range []string{"/oauth/login", "/oauth/consent", "/oauth/token", "/oauth/revoke"} {
		badFormReq := httptest.NewRequestWithContext(ctx, http.MethodPost, "https://mcp.example.com"+ep, strings.NewReader("a=%ZZ"))
		badFormReq.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		badFormReq.Header.Set("Origin", "https://mcp.example.com")
		wBF := httptest.NewRecorder()
		srv.ServeHTTP(wBF, badFormReq)
		if wBF.Code != http.StatusBadRequest {
			t.Fatalf("expected 400 for malformed form on %s, got %d", ep, wBF.Code)
		}
	}

	missLogin := httptest.NewRequestWithContext(ctx, http.MethodPost, "https://mcp.example.com/oauth/login", strings.NewReader("request_id=nope&csrf_token=x"))
	missLogin.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	missLogin.Header.Set("Origin", "https://mcp.example.com")
	wML := httptest.NewRecorder()
	srv.ServeHTTP(wML, missLogin)
	if wML.Code != http.StatusNotFound {
		t.Fatalf("expected 404 for missing login request_id, got %d", wML.Code)
	}

	// Hit login from a fresh IP against a strict global UserLoginLimiter (userGlobalKey wait > IP wait).
	srvGlobalRL, _ := NewServer(Config{
		PublicURL:        "https://mcp.example.com",
		Store:            st,
		LoginLimiter:     auth.NewRateLimiter(10, time.Minute),
		UserLoginLimiter: auth.NewRateLimiter(1, time.Minute),
		Now:              func() time.Time { return now },
	})
	srvGlobalRL.savePending(&pendingAuthRequest{id: "p_rl", csrfToken: "c_rl", flowCookieHash: auth.SHA256Hex("frl"), clientID: "pub1", redirectURI: "https://a.com/cb", requestedScopes: []string{auth.ScopeRead}, expiresAt: now.Add(time.Hour)})
	uRL1 := httptest.NewRequestWithContext(ctx, http.MethodPost, "https://mcp.example.com/oauth/login", strings.NewReader("request_id=p_rl&csrf_token=c_rl&username=alice&password=bad"))
	uRL1.RemoteAddr = "198.51.100.77:9999"
	uRL1.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	uRL1.Header.Set("Origin", "https://mcp.example.com")
	uRL1.AddCookie(&http.Cookie{Name: flowCookieName, Value: "frl"})
	srvGlobalRL.ServeHTTP(httptest.NewRecorder(), uRL1)

	uRL := httptest.NewRequestWithContext(ctx, http.MethodPost, "https://mcp.example.com/oauth/login", strings.NewReader("request_id=p_rl&csrf_token=c_rl&username=alice&password=bad"))
	uRL.RemoteAddr = "198.51.100.78:9999"
	uRL.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	uRL.Header.Set("Origin", "https://mcp.example.com")
	uRL.AddCookie(&http.Cookie{Name: flowCookieName, Value: "frl"})
	wURL := httptest.NewRecorder()
	srvGlobalRL.ServeHTTP(wURL, uRL)
	if wURL.Code != http.StatusTooManyRequests {
		t.Fatalf("expected 429 from global user rate limiter, got %d", wURL.Code)
	}

	// Unknown TokenEndpointAuthMethod in authenticateTokenClient.
	_ = st.SaveClient(ctx, auth.ClientRecord{ClientID: "weird_auth", Name: "W", RedirectURIs: []string{"https://a.com/cb"}, TokenEndpointAuthMethod: "unknown_method"})
	wWA := httptest.NewRecorder()
	waReq := httptest.NewRequestWithContext(ctx, http.MethodPost, "https://mcp.example.com/oauth/token", strings.NewReader("grant_type=authorization_code&client_id=weird_auth"))
	waReq.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	srv.ServeHTTP(wWA, waReq)
	if wWA.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 for unsupported auth method, got %d", wWA.Code)
	}

	// Unknown browser session cookie returns false.
	badCookieReq := httptest.NewRequestWithContext(ctx, http.MethodGet, "https://mcp.example.com/", nil)
	badCookieReq.AddCookie(&http.Cookie{Name: sessionCookieName, Value: "unknown_cookie"})
	if _, ok := srv.currentBrowserSession(badCookieReq); ok {
		t.Fatalf("expected false for unknown browser session cookie")
	}

	// Cover additional OAuth hardening edge cases: html bidi/describeCallbackDestination, scopesForPermissions,
	// password ChangePassword/DisableUser errors, jwks edge cases, server clientIP/rate-limit/refresh-resource/mode2-consent.
	if !isBidiOrControl(0x061c) || !isBidiOrControl(0x2066) {
		t.Fatalf("expected bidi control runes to be detected")
	}
	if got := sanitizeClientName("\x00\u202e   "); got != "MCP Client" {
		t.Fatalf("expected fallback MCP Client, got %q", got)
	}
	if got := sanitizeClientName(strings.Repeat("a", maxClientNameRunes+10)); len(got) != maxClientNameRunes {
		t.Fatalf("expected client name capped at %d, got %d", maxClientNameRunes, len(got))
	}
	if describeCallbackDestination("://bad", DefaultTexts()) != "" || !strings.Contains(describeCallbackDestination("myapp:callback", DefaultTexts()), "myapp:") {
		t.Fatalf("unexpected describeCallbackDestination output")
	}

	if sc := scopesForPermissions(&sdkmcp.Permissions{Read: true, Write: true, Delete: true, BulkDestructive: true}); len(sc) != 4 {
		t.Fatalf("expected 4 scopes, got %v", sc)
	}
	if sc := scopesForPermissions(&sdkmcp.Permissions{}); len(sc) != 1 || sc[0] != auth.ScopeRead {
		t.Fatalf("expected default read scope, got %v", sc)
	}

	// ChangePassword & DisableUser error paths.
	if cpErr := ChangePassword(ctx, st, "missing", "new-pass-1234", now); cpErr == nil {
		t.Fatalf("expected error for missing user")
	}
	if cpErr := ChangePassword(ctx, st, "alice", "short", now); cpErr == nil {
		t.Fatalf("expected error for short password")
	}
	if duErr := DisableUser(ctx, st, "missing", now); duErr == nil {
		t.Fatalf("expected error for missing user")
	}
	fsUser := &failingUserStore{Store: memory.New()}
	bobRec, _ := CreateUser(ctx, fsUser.Store, "bob", "bob-secret-123")
	_, _, _ = auth.NewKeyManager(fsUser.Store).WithClock(func() time.Time { return now }).Create(ctx, bobRec.Subject, "bob-key", []string{auth.ScopeRead}, time.Hour)
	fsUser.failUpdatePass = true
	if cpErr := ChangePassword(ctx, fsUser, "bob", "bob-new-secret-123", now); cpErr == nil {
		t.Fatalf("expected UpdateUserPassword error")
	}
	fsUser.failUpdatePass = false
	fsUser.failRevokeSess = true
	if cpErr := ChangePassword(ctx, fsUser, "bob", "bob-new-secret-123", now); cpErr == nil {
		t.Fatalf("expected RevokeUserSessions error on ChangePassword")
	}
	if duErr := DisableUser(ctx, fsUser, "bob", now); duErr == nil {
		t.Fatalf("expected RevokeUserSessions error on DisableUser")
	}
	fsUser.failRevokeSess = false
	fsUser.failRevokeGrants = true
	if duErr := DisableUser(ctx, fsUser, "bob", now); duErr == nil {
		t.Fatalf("expected RevokeUserGrants error on DisableUser")
	}
	fsUser.failRevokeGrants = false
	fsUser.failListKeys = true
	if duErr := DisableUser(ctx, fsUser, "bob", now); duErr == nil {
		t.Fatalf("expected ListAPIKeys error on DisableUser")
	}
	fsUser.failListKeys = false
	fsUser.failRevokeKey = true
	if duErr := DisableUser(ctx, fsUser, "bob", now); duErr == nil {
		t.Fatalf("expected RevokeAPIKey error on DisableUser")
	}
	fsUser.failRevokeKey = false
	if duErr := DisableUser(ctx, fsUser, "bob", now); duErr != nil {
		t.Fatalf("expected DisableUser with API key revocation to succeed, got %v", duErr)
	}
	fsUser.failDisable = true
	if duErr := DisableUser(ctx, fsUser, "bob", now); duErr == nil {
		t.Fatalf("expected SetUserDisabled error")
	}

	// clientIP with trusted proxy and no XFF or all-trusted XFF.
	noXFFReq := httptest.NewRequestWithContext(ctx, http.MethodGet, "https://mcp.example.com/", nil)
	noXFFReq.RemoteAddr = "10.0.0.5:1234"
	if srv.clientIP(noXFFReq) != "10.0.0.5" {
		t.Fatalf("expected proxy IP when no XFF")
	}
	allTrustedReq := httptest.NewRequestWithContext(ctx, http.MethodGet, "https://mcp.example.com/", nil)
	allTrustedReq.RemoteAddr = "10.0.0.5:1234"
	allTrustedReq.Header.Set("X-Forwarded-For", "10.0.0.1, 10.0.0.2")
	if srv.clientIP(allTrustedReq) != "10.0.0.5" {
		t.Fatalf("expected proxy IP when all XFF entries are trusted proxies")
	}

	// Authorize rate limit (429), Mode 2 pending full (503), Mode 2 consent unauthenticated (401), refresh wrong resource (400).
	srvRL, _ := NewServer(Config{
		PublicURL:        "https://mcp.example.com",
		Store:            st,
		AuthorizeLimiter: auth.NewRateLimiter(1, time.Minute),
		Now:              func() time.Time { return now },
	})
	authzURL := "https://mcp.example.com/oauth/authorize?response_type=code&client_id=pub1&redirect_uri=" + url.QueryEscape("https://a.com/cb") + "&code_challenge=" + ch + "&code_challenge_method=S256"
	srvRL.ServeHTTP(httptest.NewRecorder(), httptest.NewRequestWithContext(ctx, http.MethodGet, authzURL, nil))
	wAuthz429 := httptest.NewRecorder()
	srvRL.ServeHTTP(wAuthz429, httptest.NewRequestWithContext(ctx, http.MethodGet, authzURL, nil))
	if wAuthz429.Code != http.StatusTooManyRequests {
		t.Fatalf("expected 429 on authorize rate limit, got %d", wAuthz429.Code)
	}

	authed := true
	srvM2Full, _ := NewServer(Config{
		PublicURL: "https://mcp.example.com",
		Store:     st,
		Authenticator: AuthenticatorFunc(func(*http.Request) (string, string, bool, string) {
			if authed {
				return "s1", "alice", true, ""
			}
			return "", "", false, ""
		}),
		MaxPendingRequests: 1,
		Now:                func() time.Time { return now },
	})
	wM2OK := httptest.NewRecorder()
	srvM2Full.ServeHTTP(wM2OK, httptest.NewRequestWithContext(ctx, http.MethodGet, authzURL, nil))
	if wM2OK.Code != http.StatusOK {
		t.Fatalf("expected 200 on first Mode 2 authorize, got %d", wM2OK.Code)
	}
	wM2Full := httptest.NewRecorder()
	srvM2Full.ServeHTTP(wM2Full, httptest.NewRequestWithContext(ctx, http.MethodGet, authzURL, nil))
	if wM2Full.Code != http.StatusServiceUnavailable {
		t.Fatalf("expected 503 on full Mode 2 pending, got %d", wM2Full.Code)
	}
	// Mode 2 consent when host auth returns false -> 401.
	authed = false
	srvM2Full.pendingMu.Lock()
	var m2ID, m2CSRF string
	for k, v := range srvM2Full.pending {
		m2ID, m2CSRF = k, v.csrfToken
	}
	srvM2Full.pendingMu.Unlock()
	m2ConsReq := httptest.NewRequestWithContext(ctx, http.MethodPost, "https://mcp.example.com/oauth/consent", strings.NewReader("request_id="+m2ID+"&csrf_token="+m2CSRF+"&decision=approve&scope=read"))
	m2ConsReq.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	m2ConsReq.Header.Set("Origin", "https://mcp.example.com")
	for _, c := range wM2OK.Result().Cookies() {
		m2ConsReq.AddCookie(c)
	}
	wM2Cons := httptest.NewRecorder()
	srvM2Full.ServeHTTP(wM2Cons, m2ConsReq)
	if wM2Cons.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 on Mode 2 consent when host auth fails, got %d", wM2Cons.Code)
	}

	// Refresh with wrong resource -> 400 invalid_target.
	rfRes := httptest.NewRequestWithContext(ctx, http.MethodPost, "https://mcp.example.com/oauth/token", strings.NewReader("grant_type=refresh_token&client_id=pub1&refresh_token=any&resource=https://evil.example/mcp"))
	rfRes.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	wRFRes := httptest.NewRecorder()
	srv.ServeHTTP(wRFRes, rfRes)
	if wRFRes.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 invalid_target on refresh wrong resource, got %d", wRFRes.Code)
	}

	// JWKS edge cases: invalid URL, defaults, missing kid, cooldown unknown kid, refresh errors, bad JWK keys.
	if _, jErr := NewJWKSKeyFunc(JWKSConfig{URL: "http://evil.example/jwks.json"}); jErr == nil {
		t.Fatalf("expected error for non-HTTPS JWKS URL")
	}
	var jwksMode string
	jwksTS := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch jwksMode {
		case "redir":
			http.Redirect(w, r, "/other", http.StatusFound)
		case "500":
			w.WriteHeader(http.StatusInternalServerError)
		case "big":
			_, _ = w.Write(bytes.Repeat([]byte("a"), 200))
		case "badjson":
			_, _ = w.Write([]byte("{"))
		case "trunc":
			w.Header().Set("Content-Length", "100")
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte("short"))
		default:
			_, _ = w.Write([]byte(`{"keys":[{"kid":"","kty":"RSA"},{"kid":"enc","use":"enc","kty":"RSA"},{"kid":"ok","kty":"OKP","crv":"Ed25519","x":"AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA"}]}`))
		}
	}))
	defer jwksTS.Close()

	// Default config values + missing kid + unknown kid; cooldown tested with fixed clock.
	kfDef, jDefErr := NewJWKSKeyFunc(JWKSConfig{URL: jwksTS.URL + "/jwks.json"})
	if jDefErr != nil {
		t.Fatalf("NewJWKSKeyFunc default: %v", jDefErr)
	}
	if _, kErr := kfDef(&jwt.Token{Header: map[string]any{}}); kErr == nil {
		t.Fatalf("expected missing kid error")
	}
	if _, kErr := kfDef(&jwt.Token{Header: map[string]any{"kid": "unknown1"}}); kErr == nil {
		t.Fatalf("expected unknown kid error after refresh")
	}
	kfCool, jCoolErr := NewJWKSKeyFunc(JWKSConfig{
		URL: jwksTS.URL + "/jwks.json",
		Now: func() time.Time { return now },
	})
	if jCoolErr != nil {
		t.Fatalf("NewJWKSKeyFunc deterministic cooldown: %v", jCoolErr)
	}
	if _, kErr := kfCool(&jwt.Token{Header: map[string]any{"kid": "unknown1"}}); kErr == nil {
		t.Fatalf("expected unknown kid error after refresh")
	}
	// Second unknown kid hits minRefresh cooldown without re-fetching.
	if _, kErr := kfCool(&jwt.Token{Header: map[string]any{"kid": "unknown2"}}); kErr == nil {
		t.Fatalf("expected unknown kid error during cooldown")
	}

	// Refresh error branches: redirect, 500, oversized, bad JSON, truncated body, connection refused.
	for _, mode := range []string{"redir", "500", "big", "badjson", "trunc"} {
		jwksMode = mode
		kfErr, _ := NewJWKSKeyFunc(JWKSConfig{URL: jwksTS.URL + "/jwks.json", MaxBytes: 64, Now: func() time.Time { return now }})
		if _, err := kfErr(&jwt.Token{Header: map[string]any{"kid": "k1"}}); err == nil {
			t.Fatalf("expected error for jwksMode=%s", mode)
		}
	}
	kfConn, _ := NewJWKSKeyFunc(JWKSConfig{URL: closedTS.URL + "/jwks.json", Now: func() time.Time { return now }})
	if _, err := kfConn(&jwt.Token{Header: map[string]any{"kid": "k1"}}); err == nil {
		t.Fatalf("expected connection error for closed port")
	}
	// Force http.NewRequestWithContext error via invalid URL in jwksCache directly.
	badCache := &jwksCache{url: "://bad", client: &http.Client{Timeout: time.Second}, now: func() time.Time { return now }, keys: map[string]any{}}
	if err := badCache.refresh(); err == nil {
		t.Fatalf("expected NewRequestWithContext error")
	}

	// parseJWKPublicKey edge cases: bad RSA, P-384, P-521, unknown curve, bad EC coords/point, bad OKP, unknown kty.
	for _, badKey := range []jwkKey{
		{Kty: "RSA", N: "!!!", E: "AQAB"},
		{Kty: "RSA", N: "AA", E: "AQ"},
		{Kty: "EC", Crv: "P-384", X: "!!!", Y: "AA"},
		{Kty: "EC", Crv: "P-521", X: "AA", Y: "AA"},
		{Kty: "EC", Crv: "secp256k1", X: "AA", Y: "AA"},
		{Kty: "OKP", Crv: "X25519", X: "AA"},
		{Kty: "OKP", Crv: "Ed25519", X: "short"},
		{Kty: "oct"},
	} {
		if _, ok := parseJWKPublicKey(badKey); ok {
			t.Fatalf("expected parseJWKPublicKey to reject %+v", badKey)
		}
	}

	_ = sdkmcp.Branding{}
}

// failingUserStore injects granular failures for user credential lifecycle methods.
type failingUserStore struct {
	// Store embeds the backing in-memory store.
	*memory.Store
	// failUpdatePass forces UpdateUserPassword to fail.
	failUpdatePass bool
	// failDisable forces SetUserDisabled to fail.
	failDisable bool
	// failRevokeSess forces RevokeUserSessions to fail.
	failRevokeSess bool
	// failRevokeGrants forces RevokeUserGrants to fail.
	failRevokeGrants bool
	// failListKeys forces ListAPIKeys to fail.
	failListKeys bool
	// failRevokeKey forces RevokeAPIKey to fail.
	failRevokeKey bool
}

// UpdateUserPassword returns an error when failUpdatePass is true.
func (f *failingUserStore) UpdateUserPassword(ctx context.Context, username, passwordHash string) error {
	if f.failUpdatePass {
		return errors.New("update pass failed")
	}
	return f.Store.UpdateUserPassword(ctx, username, passwordHash)
}

// SetUserDisabled returns an error when failDisable is true.
func (f *failingUserStore) SetUserDisabled(ctx context.Context, username string, disabled bool) error {
	if f.failDisable {
		return errors.New("disable failed")
	}
	return f.Store.SetUserDisabled(ctx, username, disabled)
}

// RevokeUserSessions returns an error when failRevokeSess is true.
func (f *failingUserStore) RevokeUserSessions(ctx context.Context, subject string) error {
	if f.failRevokeSess {
		return errors.New("revoke sessions failed")
	}
	return f.Store.RevokeUserSessions(ctx, subject)
}

// RevokeUserGrants returns an error when failRevokeGrants is true.
func (f *failingUserStore) RevokeUserGrants(ctx context.Context, subject string, now time.Time) error {
	if f.failRevokeGrants {
		return errors.New("revoke grants failed")
	}
	return f.Store.RevokeUserGrants(ctx, subject, now)
}

// ListAPIKeys returns an error when failListKeys is true.
func (f *failingUserStore) ListAPIKeys(ctx context.Context, subject string) ([]auth.APIKeyRecord, error) {
	if f.failListKeys {
		return nil, errors.New("list keys failed")
	}
	return f.Store.ListAPIKeys(ctx, subject)
}

// RevokeAPIKey returns an error when failRevokeKey is true.
func (f *failingUserStore) RevokeAPIKey(ctx context.Context, id string, now time.Time) error {
	if f.failRevokeKey {
		return errors.New("revoke key failed")
	}
	return f.Store.RevokeAPIKey(ctx, id, now)
}
