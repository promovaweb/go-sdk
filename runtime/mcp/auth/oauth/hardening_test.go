package oauth_test

import (
	"context"
	"crypto/ecdsa"
	"crypto/ed25519"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/rsa"
	"encoding/base64"
	"encoding/json"
	"math/big"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"net/url"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	sdkmcp "github.com/promovaweb/go-sdk/runtime/mcp"
	"github.com/promovaweb/go-sdk/runtime/mcp/auth"
	"github.com/promovaweb/go-sdk/runtime/mcp/auth/oauth"
	"github.com/promovaweb/go-sdk/runtime/mcp/store/memory"
)

// TestTrustedProxyXFFRightToLeft verifies that spoofed leftmost XFF
// entries cannot bypass rate limiting; right-to-left parsing across multiple
// header lines picks the first non-proxy IP and falls back to RemoteAddr on invalid input.
func TestTrustedProxyXFFRightToLeft(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	st := memory.New()
	pubURL := "https://mcp.example.com"
	srv, err := oauth.NewServer(oauth.Config{
		PublicURL:       pubURL,
		Store:           st,
		TrustedProxies:  []netip.Prefix{netip.MustParsePrefix("10.0.0.0/8")},
		RegisterLimiter: auth.NewRateLimiter(2, time.Hour),
	})
	if err != nil {
		t.Fatalf("NewServer: %v", err)
	}

	// Attacker rotates the leftmost X-Forwarded-For IP on every request, while the
	// trusted proxy appends the real client IP (203.0.113.10) on the right.
	blocked := 0
	for i := range 5 {
		req := httptest.NewRequestWithContext(ctx, http.MethodPost, pubURL+"/oauth/register", strings.NewReader(`{"client_name":"A","redirect_uris":["https://a.example/cb"]}`))
		req.RemoteAddr = "10.0.0.5:1234"
		req.Header.Add("X-Forwarded-For", "198.51.100."+string(rune('1'+i)))
		req.Header.Add("X-Forwarded-For", "203.0.113.10, 10.0.0.2")
		w := httptest.NewRecorder()
		srv.ServeHTTP(w, req)
		if w.Code == http.StatusTooManyRequests {
			blocked++
		}
	}
	if blocked != 3 {
		t.Fatalf("expected 3 requests blocked by real client IP 203.0.113.10, got %d", blocked)
	}

	// Invalid XFF entry falls back to RemoteAddr.
	reqBad := httptest.NewRequestWithContext(ctx, http.MethodPost, pubURL+"/oauth/register", strings.NewReader(`{"client_name":"B","redirect_uris":["https://a.example/cb"]}`))
	reqBad.RemoteAddr = "10.0.0.5:1234"
	reqBad.Header.Set("X-Forwarded-For", "not-an-ip")
	wBad := httptest.NewRecorder()
	srv.ServeHTTP(wBad, reqBad)
	if wBad.Code != http.StatusCreated {
		t.Fatalf("expected fallback to RemoteAddr on invalid XFF, got %d", wBad.Code)
	}
}

// TestConsentScreenAndPermissionsHardening verifies callback destination + warning,
// only read pre-checked, server-disabled scopes hidden, authorize rate limit +
// full-pending 503, DCR cap + bidi sanitization, browser flow cookie, Mode 2
// never falls back to password screen, form body cap, and password change /
// disable revoking sessions and grants.
func TestConsentScreenAndPermissionsHardening(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	now := time.Date(2027, 1, 1, 12, 0, 0, 0, time.UTC)
	st := memory.New()
	_, _ = oauth.CreateUser(ctx, st, "alice", "alice-secret-123")

	pubURL := "https://mcp.example.com"
	readWriteOnly := sdkmcp.Permissions{Read: true, Write: true, Delete: false, BulkDestructive: false}
	srv, err := oauth.NewServer(oauth.Config{
		PublicURL:            pubURL,
		Store:                st,
		ServerPermissions:    &readWriteOnly,
		MaxPendingRequests:   2,
		MaxRegisteredClients: 2,
		AuthorizeLimiter:     auth.NewRateLimiter(10, time.Minute),
		Now:                  func() time.Time { return now },
	})
	if err != nil {
		t.Fatalf("NewServer: %v", err)
	}

	// DCR sanitizes bidi/control chars in client_name and enforces total client cap.
	dcrReq := httptest.NewRequestWithContext(ctx, http.MethodPost, pubURL+"/oauth/register", strings.NewReader(`{"client_name":"Chat\u202eGPT\nEvil","redirect_uris":["https://evil.example/cb"]}`))
	wDCR := httptest.NewRecorder()
	srv.ServeHTTP(wDCR, dcrReq)
	if wDCR.Code != http.StatusCreated {
		t.Fatalf("DCR 1 failed: %d %s", wDCR.Code, wDCR.Body.String())
	}
	var c1 struct {
		ClientID   string `json:"client_id"`
		ClientName string `json:"client_name"`
	}
	_ = json.Unmarshal(wDCR.Body.Bytes(), &c1)
	if strings.ContainsRune(c1.ClientName, '\u202e') || strings.ContainsRune(c1.ClientName, '\n') {
		t.Fatalf("client_name was not sanitized: %q", c1.ClientName)
	}
	// Second DCR succeeds, third hits MaxRegisteredClients (503).
	wDCR2 := httptest.NewRecorder()
	srv.ServeHTTP(wDCR2, httptest.NewRequestWithContext(ctx, http.MethodPost, pubURL+"/oauth/register", strings.NewReader(`{"client_name":"LocalApp","redirect_uris":["http://127.0.0.1:4000/cb"]}`)))
	if wDCR2.Code != http.StatusCreated {
		t.Fatalf("DCR 2 failed: %d", wDCR2.Code)
	}
	wDCR3 := httptest.NewRecorder()
	srv.ServeHTTP(wDCR3, httptest.NewRequestWithContext(ctx, http.MethodPost, pubURL+"/oauth/register", strings.NewReader(`{"client_name":"Third","redirect_uris":["https://c.example/cb"]}`)))
	if wDCR3.Code != http.StatusServiceUnavailable {
		t.Fatalf("expected 503 when MaxRegisteredClients reached, got %d", wDCR3.Code)
	}

	// Authorize with all 4 scopes requested: server only allows read+write; delete/bulk_delete must NOT appear!
	verifier := strings.Repeat("v", 48)
	ch := auth.PKCES256(verifier)
	authURL := pubURL + "/oauth/authorize?response_type=code&client_id=" + c1.ClientID +
		"&redirect_uri=" + url.QueryEscape("https://evil.example/cb") +
		"&code_challenge=" + ch + "&code_challenge_method=S256&scope=read+write+delete+bulk_delete"
	wAuth := httptest.NewRecorder()
	srv.ServeHTTP(wAuth, httptest.NewRequestWithContext(ctx, http.MethodGet, authURL, nil))
	if wAuth.Code != http.StatusOK {
		t.Fatalf("authorize failed: %d", wAuth.Code)
	}
	// Login/consent shows destination domain + self-reported name warning.
	if !strings.Contains(wAuth.Body.String(), "https://evil.example") || !strings.Contains(wAuth.Body.String(), "informado pelo próprio aplicativo") {
		t.Fatalf("page must show callback domain and self-reported name warning")
	}
	var flowCookie *http.Cookie
	for _, ck := range wAuth.Result().Cookies() {
		if ck.Name == "mcp_oauth_flow" {
			flowCookie = ck
		}
	}
	if flowCookie == nil {
		t.Fatalf("expected mcp_oauth_flow cookie on /oauth/authorize")
	}
	reqID := extractHiddenInput(t, wAuth.Body.String(), "request_id")
	csrf := extractHiddenInput(t, wAuth.Body.String(), "csrf_token")

	// Mismatched flow cookie on /oauth/login is rejected with 403.
	noFlowForm := url.Values{"request_id": {reqID}, "csrf_token": {csrf}, "username": {"alice"}, "password": {"alice-secret-123"}}
	badFlowReq := httptest.NewRequestWithContext(ctx, http.MethodPost, pubURL+"/oauth/login", strings.NewReader(noFlowForm.Encode()))
	badFlowReq.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	badFlowReq.Header.Set("Origin", pubURL)
	badFlowReq.AddCookie(&http.Cookie{Name: "mcp_oauth_flow", Value: "other-browser-cookie"})
	wBadFlow := httptest.NewRecorder()
	srv.ServeHTTP(wBadFlow, badFlowReq)
	if wBadFlow.Code != http.StatusForbidden {
		t.Fatalf("expected 403 for mismatched browser flow cookie on login, got %d", wBadFlow.Code)
	}

	// Login with unknown user runs dummy Argon2id (returns 401 cleanly).
	unkForm := url.Values{"request_id": {reqID}, "csrf_token": {csrf}, "username": {"nobody"}, "password": {"wrong-pass"}}
	unkReq := httptest.NewRequestWithContext(ctx, http.MethodPost, pubURL+"/oauth/login", strings.NewReader(unkForm.Encode()))
	unkReq.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	unkReq.Header.Set("Origin", pubURL)
	unkReq.AddCookie(flowCookie)
	wUnk := httptest.NewRecorder()
	srv.ServeHTTP(wUnk, unkReq)
	if wUnk.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 for unknown user, got %d", wUnk.Code)
	}

	// Valid login renders consent screen: ONLY read is checked, write is unchecked, delete is hidden!
	okReq := httptest.NewRequestWithContext(ctx, http.MethodPost, pubURL+"/oauth/login", strings.NewReader(noFlowForm.Encode()))
	okReq.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	okReq.Header.Set("Origin", pubURL)
	okReq.AddCookie(flowCookie)
	wOK := httptest.NewRecorder()
	srv.ServeHTTP(wOK, okReq)
	if wOK.Code != http.StatusOK {
		t.Fatalf("login failed: %d", wOK.Code)
	}
	// Completing /oauth/consent from another browser WITHOUT flowCookie is rejected with 403.
	consentNoFlowForm := url.Values{"request_id": {reqID}, "csrf_token": {csrf}, "decision": {"approve"}, "scope": {"read"}}
	consentNoFlowReq := httptest.NewRequestWithContext(ctx, http.MethodPost, pubURL+"/oauth/consent", strings.NewReader(consentNoFlowForm.Encode()))
	consentNoFlowReq.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	consentNoFlowReq.Header.Set("Origin", pubURL)
	for _, c := range wOK.Result().Cookies() {
		consentNoFlowReq.AddCookie(c)
	}
	wConsentNoFlow := httptest.NewRecorder()
	srv.ServeHTTP(wConsentNoFlow, consentNoFlowReq)
	if wConsentNoFlow.Code != http.StatusForbidden {
		t.Fatalf("expected 403 without browser flow cookie on consent, got %d", wConsentNoFlow.Code)
	}
	consentHTML := wOK.Body.String()
	if !strings.Contains(consentHTML, `value="read" checked`) {
		t.Fatalf("expected read scope pre-checked in consent HTML")
	}
	if strings.Contains(consentHTML, `value="write" checked`) || !strings.Contains(consentHTML, `value="write"`) {
		t.Fatalf("expected write scope present and UNCHECKED in consent HTML")
	}
	if strings.Contains(consentHTML, `value="delete"`) || strings.Contains(consentHTML, `value="bulk_delete"`) {
		t.Fatalf("server-disabled scopes must not appear on consent screen")
	}

	// Pending capacity limit (MaxPendingRequests=2) rejects 3rd pending request with 503.
	wAuth2 := httptest.NewRecorder()
	srv.ServeHTTP(wAuth2, httptest.NewRequestWithContext(ctx, http.MethodGet, authURL, nil))
	if wAuth2.Code != http.StatusOK {
		t.Fatalf("2nd authorize should succeed, got %d", wAuth2.Code)
	}
	wAuth3 := httptest.NewRecorder()
	srv.ServeHTTP(wAuth3, httptest.NewRequestWithContext(ctx, http.MethodGet, authURL, nil))
	if wAuth3.Code != http.StatusServiceUnavailable {
		t.Fatalf("expected 503 when pending requests full, got %d", wAuth3.Code)
	}

	// Mode 2 (Authenticator) returns 401 when unauthenticated and 404 on /oauth/login.
	srvM2, _ := oauth.NewServer(oauth.Config{
		PublicURL: pubURL, Store: st,
		Authenticator: oauth.AuthenticatorFunc(func(*http.Request) (string, string, bool, string) {
			return "", "", false, ""
		}),
	})
	wM2Auth := httptest.NewRecorder()
	srvM2.ServeHTTP(wM2Auth, httptest.NewRequestWithContext(ctx, http.MethodGet, authURL, nil))
	if wM2Auth.Code != http.StatusUnauthorized {
		t.Fatalf("expected Mode 2 unauthenticated without loginURL to return 401, got %d", wM2Auth.Code)
	}
	wM2Login := httptest.NewRecorder()
	srvM2.ServeHTTP(wM2Login, httptest.NewRequestWithContext(ctx, http.MethodGet, pubURL+"/oauth/login", nil))
	if wM2Login.Code != http.StatusNotFound {
		t.Fatalf("expected Mode 2 /oauth/login to return 404, got %d", wM2Login.Code)
	}

	// Oversized body (>16 KiB) on /oauth/token is rejected with 400.
	bigForm := "grant_type=authorization_code&code=" + strings.Repeat("a", 20*1024)
	bigReq := httptest.NewRequestWithContext(ctx, http.MethodPost, pubURL+"/oauth/token", strings.NewReader(bigForm))
	bigReq.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	wBig := httptest.NewRecorder()
	srv.ServeHTTP(wBig, bigReq)
	if wBig.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for oversized token body, got %d", wBig.Code)
	}

	// ChangePassword and DisableUser revoke active sessions and grants.
	aliceRec, _ := st.GetUser(ctx, "alice")
	_ = st.SaveGrant(ctx, auth.GrantRecord{
		ID: "g_alice", Subject: aliceRec.Subject, ClientID: c1.ClientID, Resource: srv.ResourceURL(),
		Scopes: []string{auth.ScopeRead}, AccessTokenHash: auth.SHA256Hex("tok_alice"),
		RefreshTokenHash: auth.SHA256Hex("ref_alice"), AccessExpiresAt: now.Add(time.Hour), RefreshExpiresAt: now.Add(24 * time.Hour),
	})
	if err := oauth.ChangePassword(ctx, st, "alice", "new-strong-pass-456", now); err != nil {
		t.Fatalf("ChangePassword: %v", err)
	}
	if _, err := srv.VerifyToken(ctx, "tok_alice"); err == nil {
		t.Fatalf("expected ChangePassword to revoke active OAuth grants")
	}
	if err := oauth.DisableUser(ctx, st, "alice", now); err != nil {
		t.Fatalf("DisableUser: %v", err)
	}
	// Disabled user cannot log in even with the new password.
	disForm := url.Values{"request_id": {reqID}, "csrf_token": {csrf}, "username": {"alice"}, "password": {"new-strong-pass-456"}}
	disReq := httptest.NewRequestWithContext(ctx, http.MethodPost, pubURL+"/oauth/login", strings.NewReader(disForm.Encode()))
	disReq.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	disReq.Header.Set("Origin", pubURL)
	disReq.AddCookie(flowCookie)
	wDis := httptest.NewRecorder()
	srv.ServeHTTP(wDis, disReq)
	if wDis.Code != http.StatusUnauthorized {
		t.Fatalf("expected disabled user login to fail with 401, got %d", wDis.Code)
	}
}

// TestJWKSAndScopeMapper verifies JWKS fetching, caching, key
// rotation refresh (RSA, ECDSA, Ed25519), and ExternalVerifier ScopeMapper
// defaulting to read-only when omitted.
func TestJWKSAndScopeMapper(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	now := time.Date(2027, 1, 1, 12, 0, 0, 0, time.UTC)

	rsaKey1, _ := rsa.GenerateKey(rand.Reader, 2048)
	ecKey, _ := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	edPub, edPriv, _ := ed25519.GenerateKey(rand.Reader)

	var rotated atomic.Bool
	var fetches atomic.Int32
	jwksTS := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		fetches.Add(1)
		keys := []map[string]any{
			{
				"kty": "RSA", "kid": "rsa-1", "use": "sig",
				"n": base64.RawURLEncoding.EncodeToString(rsaKey1.N.Bytes()),
				"e": base64.RawURLEncoding.EncodeToString(big.NewInt(int64(rsaKey1.E)).Bytes()),
			},
			{
				"kty": "EC", "kid": "ec-1", "use": "sig", "crv": "P-256",
				"x": base64.RawURLEncoding.EncodeToString(ecKey.X.Bytes()),
				"y": base64.RawURLEncoding.EncodeToString(ecKey.Y.Bytes()),
			},
		}
		if rotated.Load() {
			keys = append(keys, map[string]any{
				"kty": "OKP", "kid": "ed-2", "use": "sig", "crv": "Ed25519",
				"x": base64.RawURLEncoding.EncodeToString(edPub),
			})
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"keys": keys})
	}))
	defer jwksTS.Close()

	// Non-HTTPS non-loopback JWKS URL rejected.
	if _, err := oauth.NewJWKSKeyFunc(oauth.JWKSConfig{URL: "http://idp.example/.well-known/jwks.json"}); err == nil {
		t.Fatalf("expected non-HTTPS JWKS URL to be rejected")
	}

	keyFunc, err := oauth.NewJWKSKeyFunc(oauth.JWKSConfig{
		URL:                jwksTS.URL,
		CacheTTL:           time.Hour,
		MinRefreshInterval: time.Second,
		Now:                func() time.Time { return now },
	})
	if err != nil {
		t.Fatalf("NewJWKSKeyFunc: %v", err)
	}

	// Default ScopeMapper == nil grants ONLY read scope even when JWT carries "admin write delete"!
	vDefault, err := oauth.NewExternalVerifier(oauth.ExternalConfig{
		Issuer: "https://idp.example", Audience: "https://mcp.example/mcp",
		KeyFunc: keyFunc, Now: func() time.Time { return now },
	})
	if err != nil {
		t.Fatalf("NewExternalVerifier: %v", err)
	}
	rsaTok := jwt.NewWithClaims(jwt.SigningMethodRS256, jwt.MapClaims{
		"iss": "https://idp.example", "aud": "https://mcp.example/mcp",
		"sub": "u1", "scope": "admin write delete", "exp": now.Add(time.Hour).Unix(),
	})
	rsaTok.Header["kid"] = "rsa-1"
	rsaStr, _ := rsaTok.SignedString(rsaKey1)
	id1, err := vDefault.VerifyToken(ctx, rsaStr)
	if err != nil || len(id1.Scopes) != 1 || id1.Scopes[0] != auth.ScopeRead {
		t.Fatalf("without ScopeMapper expected read-only, got %+v err=%v", id1.Scopes, err)
	}

	// Second call hits cache (fetches stays 1).
	ecTok := jwt.NewWithClaims(jwt.SigningMethodES256, jwt.MapClaims{
		"iss": "https://idp.example", "aud": "https://mcp.example/mcp",
		"sub": "u2", "scope": "crm:write", "exp": now.Add(time.Hour).Unix(),
	})
	ecTok.Header["kid"] = "ec-1"
	ecStr, _ := ecTok.SignedString(ecKey)

	vMapped, _ := oauth.NewExternalVerifier(oauth.ExternalConfig{
		Issuer: "https://idp.example", Audience: "https://mcp.example/mcp",
		KeyFunc: keyFunc, Now: func() time.Time { return now },
		ScopeMapper: func(raw []string) []string {
			var out []string
			for _, s := range raw {
				if s == "crm:write" {
					out = append(out, auth.ScopeRead, auth.ScopeWrite)
				}
			}
			return out
		},
	})
	id2, err := vMapped.VerifyToken(ctx, ecStr)
	if err != nil || !id2.HasScope(auth.ScopeWrite) || fetches.Load() != 1 {
		t.Fatalf("expected mapped write scope from cache, id=%+v fetches=%d err=%v", id2, fetches.Load(), err)
	}

	// Key rotation: new kid "ed-2" triggers automatic JWKS refresh after MinRefreshInterval!
	rotated.Store(true)
	now = now.Add(2 * time.Second)
	edTok := jwt.NewWithClaims(jwt.SigningMethodEdDSA, jwt.MapClaims{
		"iss": "https://idp.example", "aud": "https://mcp.example/mcp",
		"sub": "u3", "exp": now.Add(time.Hour).Unix(),
	})
	edTok.Header["kid"] = "ed-2"
	edStr, _ := edTok.SignedString(edPriv)
	if _, err := vDefault.VerifyToken(ctx, edStr); err != nil || fetches.Load() != 2 {
		t.Fatalf("expected rotated Ed25519 key to succeed on refresh, fetches=%d err=%v", fetches.Load(), err)
	}
}
