package oauth

import (
	"context"
	"crypto/rand"
	"crypto/rsa"
	"encoding/base64"
	"encoding/json"
	"math/big"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/promovaweb/go-sdk/runtime/mcp/auth"
	"github.com/promovaweb/go-sdk/runtime/mcp/store/memory"
)

// TestPrivateKeyJWTAndMetadata verifies ChatGPT-style CIMD client authentication
// with token_endpoint_auth_method="private_key_jwt", SSRF-hardened jwks_uri,
// inline jwks, RFC 7523 iss/sub/aud/exp/jti validation, JTI replay rejection,
// and metadata advertisement.
func TestPrivateKeyJWTAndMetadata(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	now := time.Date(2027, 1, 1, 12, 0, 0, 0, time.UTC)
	privKey, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatalf("rsa.GenerateKey: %v", err)
	}
	nB64 := base64.RawURLEncoding.EncodeToString(privKey.N.Bytes())
	eB64 := base64.RawURLEncoding.EncodeToString(big.NewInt(int64(privKey.E)).Bytes())
	jwksBody, _ := json.Marshal(map[string]any{
		"keys": []map[string]any{
			{"kty": "RSA", "use": "sig", "kid": "chatgpt-k1", "n": nB64, "e": eB64},
			{"kty": "RSA", "use": "enc", "kid": "ignored", "n": nB64, "e": eB64},
		},
	})

	cimd := NewCIMDResolver()
	cimd.Lookup = func(_ context.Context, _ string) ([]string, error) { return []string{"93.184.216.34"}, nil }
	clientURL := "https://chatgpt.com/oauth/client.json"
	jwksURL := "https://chatgpt.com/oauth/jwks.json"
	cimd.Fetch = func(_ context.Context, rawURL string) (CIMDResponse, error) {
		switch rawURL {
		case clientURL:
			doc, _ := json.Marshal(map[string]any{
				"client_id":                  clientURL,
				"client_name":                "ChatGPT",
				"redirect_uris":              []string{"https://chatgpt.com/connector_platform_oauth_redirect"},
				"token_endpoint_auth_method": "private_key_jwt",
				"jwks_uri":                   jwksURL,
			})
			return CIMDResponse{Status: http.StatusOK, Body: doc}, nil
		case jwksURL:
			return CIMDResponse{Status: http.StatusOK, Body: jwksBody}, nil
		default:
			return CIMDResponse{Status: http.StatusNotFound}, nil
		}
	}

	st := memory.New()
	pubURL := "https://mcp.example.com"
	srv, err := NewServer(Config{
		PublicURL: pubURL,
		Store:     st,
		CIMD:      cimd,
		Now:       func() time.Time { return now },
	})
	if err != nil {
		t.Fatalf("NewServer: %v", err)
	}

	// Metadata must advertise private_key_jwt and signing algorithms.
	wMeta := httptest.NewRecorder()
	srv.ServeHTTP(wMeta, httptest.NewRequestWithContext(ctx, http.MethodGet, pubURL+"/.well-known/oauth-authorization-server", nil))
	if !strings.Contains(wMeta.Body.String(), `"private_key_jwt"`) || !strings.Contains(wMeta.Body.String(), `"token_endpoint_auth_signing_alg_values_supported"`) {
		t.Fatalf("expected private_key_jwt advertised in metadata: %s", wMeta.Body.String())
	}

	// CIMD private_key_jwt without jwks_uri or jwks is rejected at parse time.
	if _, pErr := ParseCIMDDocument(clientURL, map[string]any{
		"client_id": clientURL, "client_name": "Bad",
		"redirect_uris": []any{"https://chatgpt.com/cb"}, "token_endpoint_auth_method": "private_key_jwt",
	}); pErr == nil {
		t.Fatalf("expected private_key_jwt without jwks_uri/jwks to be rejected")
	}
	if _, pErr := ParseCIMDDocument(clientURL, map[string]any{
		"client_id": clientURL, "client_name": "Bad",
		"redirect_uris": []any{"https://chatgpt.com/cb"}, "jwks_uri": "http://evil.com/jwks",
	}); pErr == nil {
		t.Fatalf("expected non-HTTPS jwks_uri to be rejected")
	}
	if _, pErr := ParseCIMDDocument(clientURL, map[string]any{
		"client_id": clientURL, "client_name": "Bad",
		"redirect_uris": []any{"https://chatgpt.com/cb"}, "jwks": "not-object",
	}); pErr == nil {
		t.Fatalf("expected non-object jwks to be rejected")
	}
	if okInline, pErr := ParseCIMDDocument(clientURL, map[string]any{
		"client_id": clientURL, "client_name": "Inline",
		"redirect_uris": []any{"https://chatgpt.com/cb"}, "token_endpoint_auth_method": "private_key_jwt",
		"jwks": map[string]any{"keys": []any{}},
	}); pErr != nil || len(okInline.JWKS) == 0 {
		t.Fatalf("expected inline jwks parse to succeed: %+v err=%v", okInline, pErr)
	}

	// Issue a valid auth code for ChatGPT CIMD client.
	verifier := strings.Repeat("p", 48)
	issueCode := func(code string) {
		_ = st.SaveAuthCode(ctx, auth.CodeRecord{
			CodeHash: auth.SHA256Hex(code), ClientID: clientURL, Subject: "u1",
			RedirectURI:   "https://chatgpt.com/connector_platform_oauth_redirect",
			CodeChallenge: auth.PKCES256(verifier), Resource: srv.resourceURL,
			Scopes: []string{auth.ScopeRead}, ExpiresAt: now.Add(time.Minute),
		})
	}
	signAssertion := func(kid, iss, sub, aud, jti string, exp time.Time) string {
		tok := jwt.NewWithClaims(jwt.SigningMethodRS256, jwt.RegisteredClaims{
			Issuer:    iss,
			Subject:   sub,
			Audience:  jwt.ClaimStrings{aud},
			ID:        jti,
			ExpiresAt: jwt.NewNumericDate(exp),
		})
		if kid != "" {
			tok.Header["kid"] = kid
		}
		s, sErr := tok.SignedString(privKey)
		if sErr != nil {
			t.Fatalf("SignedString: %v", sErr)
		}
		return s
	}

	// Valid private_key_jwt exchange (even omitting client_id form param per RFC 7523 §2.2).
	issueCode("code-ok")
	goodAssertion := signAssertion("chatgpt-k1", clientURL, clientURL, pubURL+"/oauth/token", "jti-1", now.Add(2*time.Minute))
	form := url.Values{
		"grant_type":            {"authorization_code"},
		"code":                  {"code-ok"},
		"redirect_uri":          {"https://chatgpt.com/connector_platform_oauth_redirect"},
		"code_verifier":         {verifier},
		"client_assertion_type": {clientAssertionTypeJWT},
		"client_assertion":      {goodAssertion},
	}
	req := httptest.NewRequestWithContext(ctx, http.MethodPost, pubURL+"/oauth/token", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	w := httptest.NewRecorder()
	srv.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200 for valid private_key_jwt, got %d %s", w.Code, w.Body.String())
	}

	// Replaying the SAME jti MUST be rejected with 401!
	issueCode("code-replay")
	form.Set("code", "code-replay")
	reqReplay := httptest.NewRequestWithContext(ctx, http.MethodPost, pubURL+"/oauth/token", strings.NewReader(form.Encode()))
	reqReplay.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	wReplay := httptest.NewRecorder()
	srv.ServeHTTP(wReplay, reqReplay)
	if wReplay.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 for replayed JTI, got %d", wReplay.Code)
	}

	// Invalid assertions: wrong aud, wrong iss, empty jti, expired, unknown kid.
	for _, bad := range []string{
		signAssertion("chatgpt-k1", clientURL, clientURL, "https://other.example/oauth/token", "jti-a", now.Add(time.Minute)),
		signAssertion("chatgpt-k1", "https://evil.example", clientURL, pubURL+"/oauth/token", "jti-b", now.Add(time.Minute)),
		signAssertion("chatgpt-k1", clientURL, clientURL, pubURL+"/oauth/token", "", now.Add(time.Minute)),
		signAssertion("chatgpt-k1", clientURL, clientURL, pubURL+"/oauth/token", "jti-c", now.Add(-time.Minute)),
		signAssertion("wrong-kid", clientURL, clientURL, pubURL+"/oauth/token", "jti-d", now.Add(time.Minute)),
	} {
		f := url.Values{
			"grant_type":            {"authorization_code"},
			"client_id":             {clientURL},
			"code":                  {"code-replay"},
			"redirect_uri":          {"https://chatgpt.com/connector_platform_oauth_redirect"},
			"code_verifier":         {verifier},
			"client_assertion_type": {clientAssertionTypeJWT},
			"client_assertion":      {bad},
		}
		rBad := httptest.NewRequestWithContext(ctx, http.MethodPost, pubURL+"/oauth/token", strings.NewReader(f.Encode()))
		rBad.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		wBad := httptest.NewRecorder()
		srv.ServeHTTP(wBad, rBad)
		if wBad.Code != http.StatusUnauthorized {
			t.Fatalf("expected 401 for invalid private_key_jwt assertion, got %d", wBad.Code)
		}
	}

	// Wrong client_assertion_type for private_key_jwt is rejected with 401.
	badTypeForm := url.Values{
		"grant_type": {"authorization_code"}, "client_id": {clientURL}, "code": {"code-replay"},
		"client_assertion_type": {"urn:wrong"}, "client_assertion": {goodAssertion},
	}
	rBadType := httptest.NewRequestWithContext(ctx, http.MethodPost, pubURL+"/oauth/token", strings.NewReader(badTypeForm.Encode()))
	rBadType.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	wBadType := httptest.NewRecorder()
	srv.ServeHTTP(wBadType, rBadType)
	if wBadType.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 for wrong client_assertion_type, got %d", wBadType.Code)
	}

	// Inline jwks + omitted kid (single-key fallback) works cleanly.
	inlineClient := auth.ClientRecord{ClientID: "https://inline.example/c.json", JWKS: jwksBody}
	inlineAssertion := signAssertion("", inlineClient.ClientID, inlineClient.ClientID, pubURL, "jti-inline", now.Add(time.Minute))
	if !srv.verifyPrivateKeyJWT(ctx, inlineClient, inlineAssertion) {
		t.Fatalf("expected inline jwks with single key fallback to succeed")
	}
	// 1) 30-second clock skew leeway on exp/nbf/iat, keeping jti until exp + 30s.
	skewTok := jwt.NewWithClaims(jwt.SigningMethodRS256, jwt.RegisteredClaims{
		Issuer:    inlineClient.ClientID,
		Subject:   inlineClient.ClientID,
		Audience:  jwt.ClaimStrings{pubURL},
		ID:        "jti-skew",
		NotBefore: jwt.NewNumericDate(now.Add(20 * time.Second)),
		IssuedAt:  jwt.NewNumericDate(now.Add(20 * time.Second)),
		ExpiresAt: jwt.NewNumericDate(now.Add(-15 * time.Second)),
	})
	skewStr, _ := skewTok.SignedString(privKey)
	if !srv.verifyPrivateKeyJWT(ctx, inlineClient, skewStr) {
		t.Fatalf("expected assertion within 30s clock skew leeway to succeed")
	}
	// Replaying jti-skew while inside exp + 30s window MUST fail!
	if srv.verifyPrivateKeyJWT(ctx, inlineClient, skewStr) {
		t.Fatalf("expected jti replay within exp+30s leeway window to fail")
	}
	// 2) Assertion with exp > 10 minutes ahead MUST be rejected.
	longExpAssertion := signAssertion("", inlineClient.ClientID, inlineClient.ClientID, pubURL, "jti-long", now.Add(11*time.Minute))
	if srv.verifyPrivateKeyJWT(ctx, inlineClient, longExpAssertion) {
		t.Fatalf("expected assertion with exp > 10m ahead to be rejected")
	}
	// Edge cases for verifyPrivateKeyJWT, extractAssertionClientID, parseClientJWKS.
	if srv.verifyPrivateKeyJWT(ctx, inlineClient, "") ||
		srv.verifyPrivateKeyJWT(ctx, auth.ClientRecord{ClientID: "x"}, "tok") ||
		srv.verifyPrivateKeyJWT(ctx, auth.ClientRecord{ClientID: "x", JWKS: []byte("{")}, "tok") ||
		srv.verifyPrivateKeyJWT(ctx, auth.ClientRecord{ClientID: "x", JWKSURI: "https://127.0.0.1/jwks.json"}, "tok") {
		t.Fatalf("expected verifyPrivateKeyJWT edge failures")
	}
	if extractAssertionClientID("not-a-jwt") != "" {
		t.Fatalf("expected empty clientID for malformed JWT")
	}
	// 3) JTI cache fail-closed on per-client and global limits (never evicting active entries),
	// while a full client does NOT starve another client.
	jc := &jtiReplayCache{maxTotal: 3, maxPerClient: 2, seen: make(map[string]map[string]time.Time)}
	if !jc.markIfUnused("c1", "j1", now.Add(time.Minute), now) || !jc.markIfUnused("c1", "j2", now.Add(time.Minute), now) {
		t.Fatalf("expected c1 first 2 JTIs to succeed")
	}
	if jc.markIfUnused("c1", "j3", now.Add(time.Minute), now) {
		t.Fatalf("expected c1 3rd JTI to fail closed at per-client cap")
	}
	// c1 being full must NOT block c2!
	if !jc.markIfUnused("c2", "j1", now.Add(time.Minute), now) {
		t.Fatalf("expected c2 to succeed while c1 is at per-client cap")
	}
	// Global cap (3) now reached -> c3 fails closed.
	if jc.markIfUnused("c3", "j1", now.Add(time.Minute), now) {
		t.Fatalf("expected c3 to fail closed at global cap")
	}
	// After expiration, expired entries are pruned and new entries succeed again.
	if !jc.markIfUnused("c3", "j1", now.Add(3*time.Minute), now.Add(2*time.Minute)) {
		t.Fatalf("expected c3 to succeed after previous JTIs expired")
	}
}

// TestRateLimitsLoginMemoryAndBasicEncoding verifies /oauth/token and
// /oauth/revoke rate limits, CIMD fetch budget, Argon2id concurrency semaphore
// (503 for both existing & missing users), successful login NOT resetting IP
// limiter, combined (user,IP) vs high global user limiter preventing account
// lockout DoS, and RFC 6749 §2.3.1 form-URL-decoded client_secret_basic.
func TestRateLimitsLoginMemoryAndBasicEncoding(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	now := time.Date(2027, 1, 1, 12, 0, 0, 0, time.UTC)
	st := memory.New()
	_, _ = CreateUser(ctx, st, "alice", "alice-secret-123")
	_, _ = CreateUser(ctx, st, "bob", "bob-secret-456")

	pubURL := "https://mcp.example.com"
	srv, err := NewServer(Config{
		PublicURL:            pubURL,
		Store:                st,
		LoginLimiter:         auth.NewRateLimiter(2, 15*time.Minute),
		UserLoginLimiter:     auth.NewRateLimiter(10, 15*time.Minute),
		TokenLimiter:         auth.NewRateLimiter(1, time.Minute),
		RevokeLimiter:        auth.NewRateLimiter(1, time.Minute),
		MaxConcurrentLogins:  1,
		LoginConcurrencyWait: 10 * time.Millisecond,
		Now:                  func() time.Time { return now },
	})
	if err != nil {
		t.Fatalf("NewServer: %v", err)
	}

	// /oauth/token and /oauth/revoke rate limits return 429 on 2nd call from same IP.
	for _, ep := range []string{"/oauth/token", "/oauth/revoke"} {
		r1 := httptest.NewRequestWithContext(ctx, http.MethodPost, pubURL+ep, strings.NewReader("grant_type=x"))
		r1.RemoteAddr = "203.0.113.10:1234"
		r1.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		srv.ServeHTTP(httptest.NewRecorder(), r1)

		r2 := httptest.NewRequestWithContext(ctx, http.MethodPost, pubURL+ep, strings.NewReader("grant_type=x"))
		r2.RemoteAddr = "203.0.113.10:1234"
		r2.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		w2 := httptest.NewRecorder()
		srv.ServeHTTP(w2, r2)
		if w2.Code != http.StatusTooManyRequests {
			t.Fatalf("expected 429 on %s rate limit, got %d", ep, w2.Code)
		}
	}

	// CIMD fetch concurrency cap and per-minute budget + FetchJWKS SSRF & cache paths.
	cimd := NewCIMDResolver()
	cimd.FetchLimiter = auth.NewRateLimiter(1, time.Minute)
	cimd.Lookup = func(_ context.Context, _ string) ([]string, error) { return []string{"93.184.216.34"}, nil }
	cimd.Fetch = func(_ context.Context, _ string) (CIMDResponse, error) {
		return CIMDResponse{Status: http.StatusOK, Body: []byte(`{"keys":[]}`)}, nil
	}
	if _, jErr := cimd.FetchJWKS(ctx, "https://a.example/jwks.json"); jErr != nil {
		t.Fatalf("first FetchJWKS failed: %v", jErr)
	}
	// Cache hit succeeds even when per-minute budget is exhausted.
	if _, jErr := cimd.FetchJWKS(ctx, "https://a.example/jwks.json"); jErr != nil {
		t.Fatalf("cached FetchJWKS should succeed: %v", jErr)
	}
	// Uncached second URL hits per-minute fetch limit.
	if _, jErr := cimd.FetchJWKS(ctx, "https://b.example/jwks.json"); jErr == nil {
		t.Fatalf("expected per-minute CIMD fetch limit error")
	}
	if _, jErr := cimd.Resolve(ctx, "https://c.example/client.json"); jErr == nil {
		t.Fatalf("expected per-minute CIMD resolve limit error")
	}
	// Concurrency cap hit when fetchSem is full.
	cimdSem := NewCIMDResolver()
	cimdSem.fetchSem = make(chan struct{}, 1)
	cimdSem.fetchSem <- struct{}{}
	if _, sErr := cimdSem.acquireFetchBudget(now); sErr == nil {
		t.Fatalf("expected concurrent fetch limit error")
	}
	<-cimdSem.fetchSem
	cimdSem.fetchSem = nil
	if rel, sErr := cimdSem.acquireFetchBudget(now); sErr != nil {
		t.Fatalf("expected nil fetchSem to succeed: %v", sErr)
	} else {
		rel()
	}
	// FetchJWKS SSRF, bad URL, DNS error, internal DNS, fetch error, HTTP 500, and cache clear.
	cimdErr := NewCIMDResolver()
	if _, e := cimdErr.FetchJWKS(ctx, "http://a.example/jwks.json"); e == nil {
		t.Fatalf("expected non-HTTPS FetchJWKS error")
	}
	if _, e := cimdErr.FetchJWKS(ctx, "https://127.0.0.1/jwks.json"); e == nil {
		t.Fatalf("expected internal host FetchJWKS error")
	}
	cimdErr.Lookup = func(_ context.Context, _ string) ([]string, error) { return nil, auth.ErrNotFound }
	if _, e := cimdErr.FetchJWKS(ctx, "https://dns.example/jwks.json"); e == nil {
		t.Fatalf("expected DNS fail FetchJWKS error")
	}
	cimdErr.Lookup = func(_ context.Context, _ string) ([]string, error) { return []string{"127.0.0.1"}, nil }
	if _, e := cimdErr.FetchJWKS(ctx, "https://rebind.example/jwks.json"); e == nil {
		t.Fatalf("expected internal DNS FetchJWKS error")
	}
	cimdErr.Lookup = func(_ context.Context, _ string) ([]string, error) { return []string{"93.184.216.34"}, nil }
	cimdErr.Fetch = func(_ context.Context, _ string) (CIMDResponse, error) { return CIMDResponse{}, auth.ErrUnauthorized }
	if _, e := cimdErr.FetchJWKS(ctx, "https://net.example/jwks.json"); e == nil {
		t.Fatalf("expected network fail FetchJWKS error")
	}
	cimdErr.Fetch = func(_ context.Context, _ string) (CIMDResponse, error) {
		return CIMDResponse{Status: http.StatusInternalServerError}, nil
	}
	if _, e := cimdErr.FetchJWKS(ctx, "https://500.example/jwks.json"); e == nil {
		t.Fatalf("expected HTTP 500 FetchJWKS error")
	}
	cimdErr.Fetch = func(_ context.Context, _ string) (CIMDResponse, error) {
		return CIMDResponse{Status: http.StatusOK, Body: []byte(`{"keys":[]}`)}, nil
	}
	for i := range cimdMaxEntries {
		cimdErr.jwksCache["https://k.example/"+string(rune(i/100+65))+string(rune(i%100+65))] = cimdJWKSEntry{}
	}
	if _, e := cimdErr.FetchJWKS(ctx, "https://fresh.example/jwks.json"); e != nil {
		t.Fatalf("expected FetchJWKS after cache clear to succeed: %v", e)
	}

	// Argon2id concurrency semaphore returns 503 when full (for both existing & non-existent users).
	srv.savePending(&pendingAuthRequest{
		id: "p_sem", csrfToken: "c_sem", flowCookieHash: auth.SHA256Hex("f_sem"),
		clientID: "c", redirectURI: "https://a.com/cb", requestedScopes: []string{auth.ScopeRead},
		expiresAt: now.Add(time.Hour),
	})
	srv.loginSem <- struct{}{} // occupy the single slot
	semReq := httptest.NewRequestWithContext(ctx, http.MethodPost, pubURL+"/oauth/login", strings.NewReader("request_id=p_sem&csrf_token=c_sem&username=nobody&password=bad"))
	semReq.RemoteAddr = "198.51.100.1:1234"
	semReq.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	semReq.Header.Set("Origin", pubURL)
	wSem := httptest.NewRecorder()
	srv.ServeHTTP(wSem, semReq)
	if wSem.Code != http.StatusServiceUnavailable {
		t.Fatalf("expected 503 when Argon2id semaphore is full, got %d", wSem.Code)
	}
	// Context cancellation while waiting for slot also returns false.
	cancelCtx, cancel := context.WithCancel(ctx)
	cancel()
	if _, ok := srv.acquireLoginSlot(cancelCtx); ok {
		t.Fatalf("expected acquireLoginSlot to fail on cancelled context")
	}
	<-srv.loginSem // free the slot before the deterministic wait test
	// Releasing slot while waiting succeeds deterministically without sleep.
	synctest.Test(t, func(t *testing.T) {
		prevWait := srv.loginConcurrencyWait
		prevSem := srv.loginSem
		srv.loginConcurrencyWait = 5 * time.Second
		srv.loginSem = make(chan struct{}, 1)
		srv.loginSem <- struct{}{}
		defer func() {
			srv.loginConcurrencyWait = prevWait
			srv.loginSem = prevSem
		}()

		got := make(chan func(), 1)
		go func() {
			rel, ok := srv.acquireLoginSlot(ctx)
			if !ok {
				got <- nil
				return
			}
			got <- rel
		}()
		synctest.Wait()
		<-srv.loginSem
		rel := <-got
		if rel == nil {
			t.Fatalf("expected acquireLoginSlot to succeed once slot freed")
		}
		rel()
	})

	// Successful login MUST NOT reset the IP rate limiter.
	// LoginLimiter allows 2 attempts per IP. Attempt 1: bob succeeds. Attempt 2: alice fails.
	// Attempt 3 from same IP MUST be rate-limited (429) — bob's success did NOT reset the IP counter!
	doLogin := func(ip, user, pass string) int {
		r := httptest.NewRequestWithContext(ctx, http.MethodPost, pubURL+"/oauth/login", strings.NewReader(url.Values{
			"request_id": {"p_sem"}, "csrf_token": {"c_sem"}, "username": {user}, "password": {pass},
		}.Encode()))
		r.RemoteAddr = ip + ":5555"
		r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		r.Header.Set("Origin", pubURL)
		w := httptest.NewRecorder()
		srv.ServeHTTP(w, r)
		return w.Code
	}
	if code := doLogin("198.51.100.20", "bob", "bob-secret-456"); code != http.StatusOK {
		t.Fatalf("bob valid login failed: %d", code)
	}
	if code := doLogin("198.51.100.20", "alice", "wrong"); code != http.StatusUnauthorized {
		t.Fatalf("alice wrong password expected 401, got %d", code)
	}
	if code := doLogin("198.51.100.20", "alice", "wrong2"); code != http.StatusTooManyRequests {
		t.Fatalf("expected 429 because bob's login must NOT reset IP limiter, got %d", code)
	}

	// Attacker failing alice from IP B does NOT lock out alice from her own IP A.
	if code := doLogin("198.51.100.30", "alice", "wrong1"); code != http.StatusUnauthorized {
		t.Fatalf("attacker attempt 1: %d", code)
	}
	if code := doLogin("198.51.100.30", "alice", "wrong2"); code != http.StatusUnauthorized {
		t.Fatalf("attacker attempt 2: %d", code)
	}
	if code := doLogin("198.51.100.30", "alice", "wrong3"); code != http.StatusTooManyRequests {
		t.Fatalf("attacker IP must be blocked: %d", code)
	}
	if code := doLogin("198.51.100.40", "alice", "alice-secret-123"); code != http.StatusOK {
		t.Fatalf("alice from her own IP must NOT be locked out by attacker IP, got %d", code)
	}

	// client_secret_basic decodes form-URL-encoded special characters (RFC 6749 §2.3.1).
	specialID := "cli+a/b:c%d"
	specialSec := "sec+1/2=3:4%5 end"
	if err := srv.RegisterPreregisteredClient(ctx, specialID, "Special", specialSec, []string{"https://a.com/cb"}, "client_secret_basic"); err != nil {
		t.Fatalf("RegisterPreregisteredClient special: %v", err)
	}
	encPair := url.QueryEscape(specialID) + ":" + url.QueryEscape(specialSec)
	basicReq := httptest.NewRequestWithContext(ctx, http.MethodPost, pubURL+"/oauth/token", nil)
	basicReq.Header.Set("Authorization", "Basic "+base64.StdEncoding.EncodeToString([]byte(encPair)))
	if cli, ok := srv.authenticateTokenClient(basicReq); !ok || cli.ClientID != specialID {
		t.Fatalf("expected RFC 6749 §2.3.1 form-URL-decoded Basic auth to succeed, got ok=%v cli=%+v", ok, cli)
	}
	badEscReq := httptest.NewRequestWithContext(ctx, http.MethodPost, pubURL+"/oauth/token", nil)
	badEscReq.Header.Set("Authorization", "Basic "+base64.StdEncoding.EncodeToString([]byte("%ZZ:sec")))
	if _, ok := srv.authenticateTokenClient(badEscReq); ok {
		t.Fatalf("expected invalid percent-encoding in Basic auth to fail")
	}
}
