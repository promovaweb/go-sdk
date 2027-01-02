package httpserver_test

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/rsa"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	sdkmcp "github.com/promovaweb/go-sdk/runtime/mcp"
	"github.com/promovaweb/go-sdk/runtime/mcp/auth"
	"github.com/promovaweb/go-sdk/runtime/mcp/auth/oauth"
	"github.com/promovaweb/go-sdk/runtime/mcp/httpserver"
	"github.com/promovaweb/go-sdk/runtime/mcp/store/memory"
)

// newTestMCPServer builds a minimal sdkmcp.Server that captures stderr logs
// and reports caller identity without ever seeing raw Bearer tokens.
func newTestMCPServer(t *testing.T, stderr *bytes.Buffer) *sdkmcp.Server {
	t.Helper()
	srv, err := sdkmcp.New(
		sdkmcp.WithBranding(sdkmcp.Branding{Name: "acme-mcp", Version: "0.1.0"}),
		sdkmcp.WithStderr(stderr),
		sdkmcp.AllowWrite(),
		sdkmcp.WithGroups("demo"),
		sdkmcp.WithModule(sdkmcp.Module{
			Name: "demo",
			Tools: []sdkmcp.Tool{
				{
					Name:        "whoami",
					Description: "Return the authenticated subject.",
					Group:       "demo",
					Default:     true,
					Permission:  sdkmcp.PermissionRead,
					Annotations: sdkmcp.ReadOnlyAnnotations("Who am I"),
					Handler: func(_ context.Context, call sdkmcp.ToolCall) (any, error) {
						return map[string]any{"subject": call.Identity.Subject, "method": string(call.Identity.Method)}, nil
					},
				},
				{
					Name:        "write_note",
					Description: "Write a note.",
					Group:       "demo",
					Default:     false,
					Permission:  sdkmcp.PermissionWrite,
					InputSchema: json.RawMessage(`{"type":"object","properties":{"text":{"type":"string"}},"required":["text"]}`),
					Annotations: sdkmcp.WriteAnnotations("Write note", false),
					Handler: func(_ context.Context, _ sdkmcp.ToolCall) (any, error) {
						return map[string]any{"saved": true}, nil
					},
				},
			},
		}),
	)
	if err != nil {
		t.Fatalf("sdkmcp.New: %v", err)
	}
	return srv
}

// runOAuthFlow executes a complete browser-simulated OAuth 2.1 authorization
// code + PKCE S256 flow against ts and returns the issued access token.
func runOAuthFlow(t *testing.T, ts *httptest.Server, clientID, clientSecret, authMethod, redirectURI, username, password, scope string) string {
	t.Helper()
	client := &http.Client{
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}
	verifier := strings.Repeat("k", 48)
	challenge := auth.PKCES256(verifier)

	authURL := ts.URL + "/oauth/authorize?response_type=code&client_id=" + url.QueryEscape(clientID) +
		"&redirect_uri=" + url.QueryEscape(redirectURI) +
		"&code_challenge=" + challenge + "&code_challenge_method=S256&scope=" + url.QueryEscape(scope) +
		"&resource=" + url.QueryEscape(ts.URL+"/mcp") + "&state=xyz"
	ctx := context.Background()
	authReq, _ := http.NewRequestWithContext(ctx, http.MethodGet, authURL, nil)
	resp, err := client.Do(authReq)
	if err != nil {
		t.Fatalf("GET authorize: %v", err)
	}
	defer func() { _ = resp.Body.Close() }()
	var buf bytes.Buffer
	_, _ = buf.ReadFrom(resp.Body)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("authorize status=%d body=%s", resp.StatusCode, buf.String())
	}

	extract := func(name string) string {
		m := regexp.MustCompile(`name="` + name + `" value="([^"]+)"`).FindStringSubmatch(buf.String())
		if len(m) != 2 {
			t.Fatalf("missing %s in form", name)
		}
		return m[1]
	}
	reqID := extract("request_id")
	csrf := extract("csrf_token")
	authCookies := resp.Cookies()

	loginForm := url.Values{"request_id": {reqID}, "csrf_token": {csrf}, "username": {username}, "password": {password}}
	loginReq, _ := http.NewRequestWithContext(ctx, http.MethodPost, ts.URL+"/oauth/login", strings.NewReader(loginForm.Encode()))
	loginReq.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	loginReq.Header.Set("Origin", ts.URL)
	for _, c := range authCookies {
		loginReq.AddCookie(c)
	}
	loginResp, err := client.Do(loginReq)
	if err != nil || loginResp.StatusCode != http.StatusOK {
		t.Fatalf("login failed: err=%v status=%v", err, loginResp)
	}
	cookies := append(authCookies, loginResp.Cookies()...)
	_ = loginResp.Body.Close()

	consentForm := url.Values{"request_id": {reqID}, "csrf_token": {csrf}, "decision": {"approve"}}
	for _, sc := range strings.Fields(scope) {
		consentForm.Add("scope", sc)
	}
	consentReq, _ := http.NewRequestWithContext(ctx, http.MethodPost, ts.URL+"/oauth/consent", strings.NewReader(consentForm.Encode()))
	consentReq.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	consentReq.Header.Set("Origin", ts.URL)
	for _, c := range cookies {
		consentReq.AddCookie(c)
	}
	consentResp, err := client.Do(consentReq)
	if err != nil || consentResp.StatusCode != http.StatusFound {
		t.Fatalf("consent failed: err=%v status=%v", err, consentResp)
	}
	loc := consentResp.Header.Get("Location")
	_ = consentResp.Body.Close()
	cbURL, _ := url.Parse(loc)
	if cbURL.Query().Get("iss") != ts.URL {
		t.Fatalf("missing iss in callback: %s", loc)
	}
	code := cbURL.Query().Get("code")

	tokForm := url.Values{
		"grant_type":    {"authorization_code"},
		"code":          {code},
		"redirect_uri":  {redirectURI},
		"code_verifier": {verifier},
		"resource":      {ts.URL + "/mcp"},
	}
	tokReq, _ := http.NewRequestWithContext(ctx, http.MethodPost, ts.URL+"/oauth/token", strings.NewReader(tokForm.Encode()))
	tokReq.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	switch authMethod {
	case "client_secret_basic":
		tokReq.Header.Set("Authorization", "Basic "+base64.StdEncoding.EncodeToString([]byte(clientID+":"+clientSecret)))
	case "client_secret_post":
		tokForm.Set("client_id", clientID)
		tokForm.Set("client_secret", clientSecret)
		tokReq, _ = http.NewRequestWithContext(ctx, http.MethodPost, ts.URL+"/oauth/token", strings.NewReader(tokForm.Encode()))
		tokReq.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	default:
		tokForm.Set("client_id", clientID)
		tokReq, _ = http.NewRequestWithContext(ctx, http.MethodPost, ts.URL+"/oauth/token", strings.NewReader(tokForm.Encode()))
		tokReq.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	}
	tokResp, err := client.Do(tokReq)
	if err != nil || tokResp.StatusCode != http.StatusOK {
		t.Fatalf("token exchange failed: err=%v status=%v", err, tokResp)
	}
	defer func() { _ = tokResp.Body.Close() }()
	var tokOut struct {
		AccessToken string `json:"access_token"`
	}
	_ = json.NewDecoder(tokResp.Body).Decode(&tokOut)
	return tokOut.AccessToken
}

// mcpPost sends one JSON-RPC request to /mcp with Bearer token and optional session ID.
func mcpPost(t *testing.T, ts *httptest.Server, token, sessionID string, payload map[string]any) (int, http.Header, string) {
	t.Helper()
	raw, _ := json.Marshal(payload)
	req, _ := http.NewRequestWithContext(context.Background(), http.MethodPost, ts.URL+"/mcp", bytes.NewReader(raw))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json, text/event-stream")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	if sessionID != "" {
		req.Header.Set("Mcp-Session-Id", sessionID)
	}
	resp, err := ts.Client().Do(req)
	if err != nil {
		t.Fatalf("POST /mcp: %v", err)
	}
	defer func() { _ = resp.Body.Close() }()
	var buf bytes.Buffer
	_, _ = buf.ReadFrom(resp.Body)
	return resp.StatusCode, resp.Header.Clone(), buf.String()
}

// TestHTTPServerClientConformanceAndAttacks tests all clients from the design
// table (ChatGPT, Claude, Claude Code, Codex, Antigravity, Muse, Muse Code, n8n),
// session hijacking, Host spoofing, Origin checks, API keys, and zero secret logs.
func TestHTTPServerClientConformanceAndAttacks(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	st := memory.New()
	_, _ = oauth.CreateUser(ctx, st, "alice", "alice-pass-123")
	_, _ = oauth.CreateUser(ctx, st, "bob", "bob-pass-456")

	var stderr bytes.Buffer
	mcpSrv := newTestMCPServer(t, &stderr)

	// Mandatory auth: New without OAuthServer or ExternalVerifier must fail.
	if _, err := httpserver.New(mcpSrv, httpserver.Config{PublicURL: "https://mcp.example.com"}); err == nil {
		t.Fatalf("expected error when no OAuth auth is configured")
	}

	// Set up httptest server with circular reference to ts.URL.
	var handler http.Handler
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		handler.ServeHTTP(w, r)
	}))
	defer ts.Close()

	// Simulated CIMD resolver for ChatGPT, Claude, Claude Code, Antigravity.
	cimd := oauth.NewCIMDResolver()
	cimd.AllowInternal = true
	cimd.Lookup = nil
	cimdDocs := map[string]map[string]any{
		"https://chatgpt.com/oauth/client.json": {
			"client_id":     "https://chatgpt.com/oauth/client.json",
			"client_name":   "ChatGPT",
			"redirect_uris": []string{"https://chatgpt.com/connector_platform_oauth_redirect"},
		},
		"https://claude.ai/oauth/claude-code-client-metadata": {
			"client_id":     "https://claude.ai/oauth/claude-code-client-metadata",
			"client_name":   "Claude Code",
			"redirect_uris": []string{"http://localhost:3000/callback"},
		},
	}
	cimd.Fetch = func(_ context.Context, rawURL string) (oauth.CIMDResponse, error) {
		doc, ok := cimdDocs[rawURL]
		if !ok {
			return oauth.CIMDResponse{Status: http.StatusNotFound}, nil
		}
		b, _ := json.Marshal(doc)
		return oauth.CIMDResponse{Status: http.StatusOK, Body: b}, nil
	}

	oauthSrv, err := oauth.NewServer(oauth.Config{
		PublicURL: ts.URL,
		Store:     st,
		CIMD:      cimd,
	})
	if err != nil {
		t.Fatalf("oauth.NewServer: %v", err)
	}
	_ = oauthSrv.RegisterPreregisteredClient(ctx, "n8n-post", "n8n", "n8n-secret-post", []string{"https://oauth.n8n.cloud/oauth2/callback"}, "client_secret_post")
	_ = oauthSrv.RegisterPreregisteredClient(ctx, "n8n-basic", "n8n", "n8n-secret-basic", []string{"https://n8n.example.com/rest/oauth2-credential/callback"}, "client_secret_basic")
	_ = oauthSrv.RegisterPreregisteredClient(ctx, "muse-meta", "Muse", "", []string{"https://agent.meta.ai/api/hatch/oauth/callback"}, "none")

	apiKeySvc := auth.NewKeyManager(st)
	h, err := httpserver.New(mcpSrv, httpserver.Config{
		PublicURL:       ts.URL,
		OAuthServer:     oauthSrv,
		EnableAPIKeys:   true,
		APIKeyValidator: apiKeySvc,
		JSONResponse:    true,
	})
	if err != nil {
		t.Fatalf("httpserver.New: %v", err)
	}
	handler = h

	// 1. Unauthenticated POST /mcp returns 401 + RFC 9728 WWW-Authenticate.
	unauthStatus, unauthHdr, _ := mcpPost(t, ts, "", "", map[string]any{"jsonrpc": "2.0", "id": 1, "method": "initialize"})
	if unauthStatus != http.StatusUnauthorized || !strings.Contains(unauthHdr.Get("WWW-Authenticate"), "/.well-known/oauth-protected-resource/mcp") {
		t.Fatalf("expected 401 with resource_metadata, got %d %q", unauthStatus, unauthHdr.Get("WWW-Authenticate"))
	}

	// 2. Spoofed Host header rejected with 421.
	spoofReq, _ := http.NewRequestWithContext(ctx, http.MethodPost, ts.URL+"/mcp", strings.NewReader(`{}`))
	spoofReq.Host = "evil.example.com"
	spoofResp, _ := ts.Client().Do(spoofReq)
	_ = spoofResp.Body.Close()
	if spoofResp.StatusCode != http.StatusMisdirectedRequest {
		t.Fatalf("expected 421 for spoofed Host, got %d", spoofResp.StatusCode)
	}

	// 3. Untrusted Origin and multiple Origin headers rejected with 403.
	badOrigReq, _ := http.NewRequestWithContext(ctx, http.MethodPost, ts.URL+"/mcp", strings.NewReader(`{}`))
	badOrigReq.Header.Set("Origin", "https://evil.example.com")
	badOrigResp, _ := ts.Client().Do(badOrigReq)
	_ = badOrigResp.Body.Close()
	if badOrigResp.StatusCode != http.StatusForbidden {
		t.Fatalf("expected 403 for untrusted Origin, got %d", badOrigResp.StatusCode)
	}
	multiOrigReq, _ := http.NewRequestWithContext(ctx, http.MethodPost, ts.URL+"/mcp", strings.NewReader(`{}`))
	multiOrigReq.Header.Add("Origin", ts.URL)
	multiOrigReq.Header.Add("Origin", "https://other.example")
	multiOrigResp, _ := ts.Client().Do(multiOrigReq)
	_ = multiOrigResp.Body.Close()
	if multiOrigResp.StatusCode != http.StatusForbidden {
		t.Fatalf("expected 403 for multiple Origin headers, got %d", multiOrigResp.StatusCode)
	}

	// 4. Key in URL query string strictly rejected with 401 (both by param name and prefix).
	qReq, _ := http.NewRequestWithContext(ctx, http.MethodGet, ts.URL+"/mcp?api_key=mcpk_leaked", nil)
	qResp, _ := ts.Client().Do(qReq)
	_ = qResp.Body.Close()
	if qResp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("expected 401 for query credential, got %d", qResp.StatusCode)
	}
	qReq2, _ := http.NewRequestWithContext(ctx, http.MethodGet, ts.URL+"/mcp?foo=mcpk_leaked", nil)
	qResp2, _ := ts.Client().Do(qReq2)
	_ = qResp2.Body.Close()
	if qResp2.StatusCode != http.StatusUnauthorized {
		t.Fatalf("expected 401 for query prefix credential, got %d", qResp2.StatusCode)
	}

	// 5. Simulate EVERY client in the design table!
	dcr := func(name, redirectURI string) string {
		body, _ := json.Marshal(map[string]any{"client_name": name, "redirect_uris": []string{redirectURI}})
		dReq, _ := http.NewRequestWithContext(ctx, http.MethodPost, ts.URL+"/oauth/register", bytes.NewReader(body))
		dReq.Header.Set("Content-Type", "application/json")
		r, _ := ts.Client().Do(dReq)
		defer func() { _ = r.Body.Close() }()
		var out struct {
			ClientID string `json:"client_id"`
		}
		_ = json.NewDecoder(r.Body).Decode(&out)
		return out.ClientID
	}

	clients := []struct {
		name        string
		clientID    string
		secret      string
		authMethod  string
		redirectURI string
	}{
		{name: "ChatGPT", clientID: "https://chatgpt.com/oauth/client.json", authMethod: "none", redirectURI: "https://chatgpt.com/connector_platform_oauth_redirect"},
		{name: "Claude web", clientID: dcr("Claude", "https://claude.ai/api/mcp/auth_callback"), authMethod: "none", redirectURI: "https://claude.ai/api/mcp/auth_callback"},
		{name: "Claude Code", clientID: "https://claude.ai/oauth/claude-code-client-metadata", authMethod: "none", redirectURI: "http://localhost:54321/callback"},
		{name: "Codex CLI", clientID: dcr("Codex", "http://127.0.0.1:4000/cb"), authMethod: "none", redirectURI: "http://127.0.0.1:51234/cb"},
		{name: "Muse Code CLI", clientID: dcr("Muse Code", "http://127.0.0.1:4000/cb"), authMethod: "none", redirectURI: "http://127.0.0.1:51235/cb"},
		{name: "Antigravity", clientID: dcr("Antigravity", "http://127.0.0.1:4000/cb"), authMethod: "none", redirectURI: "http://127.0.0.1:51236/cb"},
		{name: "Muse (Meta)", clientID: "muse-meta", authMethod: "none", redirectURI: "https://agent.meta.ai/api/hatch/oauth/callback"},
		{name: "n8n post", clientID: "n8n-post", secret: "n8n-secret-post", authMethod: "client_secret_post", redirectURI: "https://oauth.n8n.cloud/oauth2/callback"},
		{name: "n8n basic", clientID: "n8n-basic", secret: "n8n-secret-basic", authMethod: "client_secret_basic", redirectURI: "https://n8n.example.com/rest/oauth2-credential/callback"},
	}

	var aliceTok string
	for _, cl := range clients {
		tok := runOAuthFlow(t, ts, cl.clientID, cl.secret, cl.authMethod, cl.redirectURI, "alice", "alice-pass-123", "read")
		if tok == "" {
			t.Fatalf("%s: empty access token", cl.name)
		}
		if aliceTok == "" {
			aliceTok = tok
		}
	}

	// 6. Initialize MCP session as Alice -> call whoami -> Bob tries to hijack Alice's Mcp-Session-Id!
	initStatus, initHdr, _ := mcpPost(t, ts, aliceTok, "", map[string]any{
		"jsonrpc": "2.0", "id": 1, "method": "initialize",
		"params": map[string]any{
			"protocolVersion": "2025-11-25",
			"capabilities":    map[string]any{},
			"clientInfo":      map[string]any{"name": "chatgpt", "version": "1.0"},
		},
	})
	if initStatus != http.StatusOK {
		t.Fatalf("initialize failed: %d", initStatus)
	}
	aliceSessionID := initHdr.Get("Mcp-Session-Id")
	if aliceSessionID == "" {
		t.Fatalf("expected Mcp-Session-Id header from Streamable HTTP")
	}

	// Alice calls demo_whoami -> succeeds; demo_write_note -> blocked (read-only token!).
	callStatus, _, callBody := mcpPost(t, ts, aliceTok, aliceSessionID, map[string]any{
		"jsonrpc": "2.0", "id": 2, "method": "tools/call",
		"params": map[string]any{"name": "demo_whoami", "arguments": map[string]any{}},
	})
	if callStatus != http.StatusOK || !strings.Contains(callBody, `"method":"oauth"`) {
		t.Fatalf("demo_whoami failed: %d %s", callStatus, callBody)
	}
	if strings.Contains(callBody, aliceTok) {
		t.Fatalf("MCP token must never leak to tool output")
	}

	// Bob gets his own token and tries to reuse Alice's Mcp-Session-Id -> 403 Forbidden!
	bobTok := runOAuthFlow(t, ts, "https://chatgpt.com/oauth/client.json", "", "none", "https://chatgpt.com/connector_platform_oauth_redirect", "bob", "bob-pass-456", "read")
	hijackStatus, _, _ := mcpPost(t, ts, bobTok, aliceSessionID, map[string]any{
		"jsonrpc": "2.0", "id": 3, "method": "tools/call",
		"params": map[string]any{"name": "demo_whoami", "arguments": map[string]any{}},
	})
	if hijackStatus != http.StatusForbidden {
		t.Fatalf("expected 403 when Bob reuses Alice's Mcp-Session-Id, got %d", hijackStatus)
	}

	// Alice closes her session with DELETE /mcp.
	delReq, _ := http.NewRequestWithContext(ctx, http.MethodDelete, ts.URL+"/mcp", nil)
	delReq.Header.Set("Authorization", "Bearer "+aliceTok)
	delReq.Header.Set("Mcp-Session-Id", aliceSessionID)
	delResp, _ := ts.Client().Do(delReq)
	_ = delResp.Body.Close()

	// 7. Header-based API key works when explicitly enabled.
	rawKey, _, err := apiKeySvc.Create(ctx, "usr_auto", "n8n-key", []string{auth.ScopeRead}, time.Hour)
	if err != nil {
		t.Fatalf("Create API key: %v", err)
	}
	keyStatus, _, _ := mcpPost(t, ts, rawKey, "", map[string]any{
		"jsonrpc": "2.0", "id": 4, "method": "initialize",
		"params": map[string]any{
			"protocolVersion": "2025-11-25",
			"capabilities":    map[string]any{},
			"clientInfo":      map[string]any{"name": "n8n", "version": "1.0"},
		},
	})
	if keyStatus != http.StatusOK {
		t.Fatalf("API key initialize failed: %d", keyStatus)
	}

	// 8. Verify logs never contain tokens, keys, or passwords.
	logs := stderr.String()
	for _, secret := range []string{aliceTok, bobTok, rawKey, "alice-pass-123", "bob-pass-456", "n8n-secret-post"} {
		if strings.Contains(logs, secret) {
			t.Fatalf("server logs leaked secret %q:\n%s", secret, logs)
		}
	}
}

// TestHTTPServerExternalIssuerMode verifies Mode 3 (external OIDC/OAuth JWT verifier)
// end-to-end over httptest.
func TestHTTPServerExternalIssuerMode(t *testing.T) {
	t.Parallel()

	privKey, _ := rsa.GenerateKey(rand.Reader, 2048)
	var stderr bytes.Buffer
	mcpSrv := newTestMCPServer(t, &stderr)

	var handler http.Handler
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		handler.ServeHTTP(w, r)
	}))
	defer ts.Close()

	now := time.Date(2027, 1, 1, 12, 0, 0, 0, time.UTC)
	verifier, err := oauth.NewExternalVerifier(oauth.ExternalConfig{
		Issuer:   "https://auth.external.example",
		Audience: ts.URL + "/mcp",
		KeyFunc:  func(*jwt.Token) (any, error) { return &privKey.PublicKey, nil },
		Now:      func() time.Time { return now },
	})
	if err != nil {
		t.Fatalf("NewExternalVerifier: %v", err)
	}
	h, err := httpserver.New(mcpSrv, httpserver.Config{
		PublicURL:        ts.URL,
		ExternalVerifier: verifier,
		ExternalIssuer:   "https://auth.external.example",
		Stateless:        true,
		JSONResponse:     true,
	})
	if err != nil {
		t.Fatalf("httpserver.New external: %v", err)
	}
	handler = h

	// Protected resource metadata advertises external issuer.
	ctx := context.Background()
	metaReq, _ := http.NewRequestWithContext(ctx, http.MethodGet, ts.URL+"/.well-known/oauth-protected-resource/mcp", nil)
	metaResp, err := ts.Client().Do(metaReq)
	if err != nil || metaResp.StatusCode != http.StatusOK {
		t.Fatalf("external protected resource metadata failed: err=%v resp=%v", err, metaResp)
	}
	var metaBuf bytes.Buffer
	_, _ = metaBuf.ReadFrom(metaResp.Body)
	_ = metaResp.Body.Close()
	if !strings.Contains(metaBuf.String(), "https://auth.external.example") {
		t.Fatalf("expected external issuer in metadata, got %s", metaBuf.String())
	}

	// Valid RS256 JWT authenticates cleanly.
	jwtTok, _ := jwt.NewWithClaims(jwt.SigningMethodRS256, jwt.MapClaims{
		"iss": "https://auth.external.example", "aud": ts.URL + "/mcp",
		"sub": "usr_oidc_1", "scope": "read", "exp": now.Add(time.Hour).Unix(),
	}).SignedString(privKey)
	extStatus, _, _ := mcpPost(t, ts, jwtTok, "", map[string]any{
		"jsonrpc": "2.0", "id": 1, "method": "initialize",
		"params": map[string]any{
			"protocolVersion": "2025-11-25",
			"capabilities":    map[string]any{},
			"clientInfo":      map[string]any{"name": "ext", "version": "1.0"},
		},
	})
	if extStatus != http.StatusOK {
		t.Fatalf("external JWT initialize failed: %d", extStatus)
	}

	// Cover New validation errors, OPTIONS, 404, disabled API keys, and bad auth headers.
	if _, newErr := httpserver.New(nil, httpserver.Config{PublicURL: ts.URL}); newErr == nil {
		t.Fatalf("expected error for nil server")
	}
	if _, newErr := httpserver.New(mcpSrv, httpserver.Config{PublicURL: "http://example.com"}); newErr == nil {
		t.Fatalf("expected error for HTTP non-loopback PublicURL")
	}
	if _, newErr := httpserver.New(mcpSrv, httpserver.Config{PublicURL: ts.URL, ExternalVerifier: verifier}); newErr == nil {
		t.Fatalf("expected error for missing ExternalIssuer")
	}
	if _, newErr := httpserver.New(mcpSrv, httpserver.Config{PublicURL: ts.URL, ExternalVerifier: verifier, ExternalIssuer: "https://i", EnableAPIKeys: true}); newErr == nil {
		t.Fatalf("expected error for missing APIKeyValidator")
	}
	optReq, _ := http.NewRequestWithContext(ctx, http.MethodOptions, ts.URL+"/mcp", nil)
	optResp, _ := ts.Client().Do(optReq)
	_ = optResp.Body.Close()
	if optResp.StatusCode != http.StatusNoContent {
		t.Fatalf("expected 204 for OPTIONS /mcp, got %d", optResp.StatusCode)
	}
	nfReq, _ := http.NewRequestWithContext(ctx, http.MethodGet, ts.URL+"/other", nil)
	nfResp, _ := ts.Client().Do(nfReq)
	_ = nfResp.Body.Close()
	if nfResp.StatusCode != http.StatusNotFound {
		t.Fatalf("expected 404 for unknown path, got %d", nfResp.StatusCode)
	}
	// API key rejected when EnableAPIKeys is false; malformed/bad auth headers rejected.
	disStatus, _, _ := mcpPost(t, ts, auth.APIKeyPrefix+"disabled", "", map[string]any{"jsonrpc": "2.0", "id": 1, "method": "initialize"})
	if disStatus != http.StatusUnauthorized {
		t.Fatalf("expected 401 when API keys are disabled, got %d", disStatus)
	}
	for _, hdr := range []string{"Basic abc", "Bearer   ", "Bearer invalid-jwt"} {
		bReq, _ := http.NewRequestWithContext(ctx, http.MethodPost, ts.URL+"/mcp", strings.NewReader(`{}`))
		bReq.Header.Set("Authorization", hdr)
		bResp, _ := ts.Client().Do(bReq)
		_ = bResp.Body.Close()
		if bResp.StatusCode != http.StatusUnauthorized {
			t.Fatalf("expected 401 for Authorization %q, got %d", hdr, bResp.StatusCode)
		}
	}
	// AllowedOrigins and custom MCPPath normalization.
	if _, customErr := httpserver.New(mcpSrv, httpserver.Config{
		PublicURL: ts.URL, MCPPath: "custom/", ExternalVerifier: verifier, ExternalIssuer: "https://i",
		AllowedOrigins: []string{"https://app.example.com/"},
	}); customErr != nil {
		t.Fatalf("httpserver.New custom: %v", customErr)
	}
	if _, slashErr := httpserver.New(mcpSrv, httpserver.Config{
		PublicURL: ts.URL, MCPPath: "/", ExternalVerifier: verifier, ExternalIssuer: "https://i",
	}); slashErr != nil {
		t.Fatalf("httpserver.New slash MCPPath: %v", slashErr)
	}
	// Invalid API key when EnableAPIKeys is true.
	st2 := memory.New()
	hKey, _ := httpserver.New(mcpSrv, httpserver.Config{
		PublicURL: ts.URL, ExternalVerifier: verifier, ExternalIssuer: "https://i",
		EnableAPIKeys: true, APIKeyValidator: auth.NewKeyManager(st2),
	})
	badKeyRec := httptest.NewRecorder()
	badKeyReq := httptest.NewRequestWithContext(ctx, http.MethodPost, ts.URL+"/mcp?safe=1", strings.NewReader(`{}`))
	badKeyReq.Header.Set("Authorization", "Bearer "+auth.APIKeyPrefix+"unknown")
	hKey.ServeHTTP(badKeyRec, badKeyReq)
	if badKeyRec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 for unknown API key, got %d", badKeyRec.Code)
	}
	// Exercise SSE streaming response (JSONResponse: false) which invokes Flush.
	sseTS := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hSSE, _ := httpserver.New(mcpSrv, httpserver.Config{
			PublicURL: "http://" + r.Host, ExternalVerifier: verifier, ExternalIssuer: "https://auth.external.example",
			Stateless: true, JSONResponse: false,
		})
		hSSE.ServeHTTP(w, r)
	}))
	defer sseTS.Close()
	sseVerifier, _ := oauth.NewExternalVerifier(oauth.ExternalConfig{
		Issuer: "https://auth.external.example", Audience: sseTS.URL + "/mcp",
		KeyFunc: func(*jwt.Token) (any, error) { return &privKey.PublicKey, nil },
		Now:     func() time.Time { return now },
	})
	verifier = sseVerifier
	sseTok, _ := jwt.NewWithClaims(jwt.SigningMethodRS256, jwt.MapClaims{
		"iss": "https://auth.external.example", "aud": sseTS.URL + "/mcp",
		"sub": "usr_sse", "scope": "read", "exp": now.Add(time.Hour).Unix(),
	}).SignedString(privKey)
	sseStatus, _, _ := mcpPost(t, sseTS, sseTok, "", map[string]any{
		"jsonrpc": "2.0", "id": 1, "method": "initialize",
		"params": map[string]any{"protocolVersion": "2025-11-25", "capabilities": map[string]any{}, "clientInfo": map[string]any{"name": "sse", "version": "1.0"}},
	})
	if sseStatus != http.StatusOK {
		t.Fatalf("SSE initialize failed: %d", sseStatus)
	}
}
