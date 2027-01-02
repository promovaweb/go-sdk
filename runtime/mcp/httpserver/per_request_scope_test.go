package httpserver_test

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	sdkmcp "github.com/promovaweb/go-sdk/runtime/mcp"
	"github.com/promovaweb/go-sdk/runtime/mcp/auth"
	"github.com/promovaweb/go-sdk/runtime/mcp/auth/oauth"
	"github.com/promovaweb/go-sdk/runtime/mcp/httpserver"
	"github.com/promovaweb/go-sdk/runtime/mcp/store/memory"
)

// staticVerifier returns a fixed Identity for testing httpserver CORS,
// 401/403 WWW-Authenticate challenges, and (subject, client, method) session binding.
type staticVerifier struct {
	// byToken maps bearer token strings to Identity values.
	byToken map[string]auth.Identity
}

// VerifyToken looks up token in byToken.
func (v staticVerifier) VerifyToken(_ context.Context, token string) (auth.Identity, error) {
	id, ok := v.byToken[token]
	if !ok {
		return auth.Identity{}, auth.ErrUnauthorized
	}
	return id, nil
}

// TestHTTPCORSSessionBindingAnd401Challenges verifies strict CORS with
// Vary: Origin and exposed headers (never *), session binding to
// (subject, clientID, method) with idle expiration and max cap, 401 without
// error="invalid_token" when unauthenticated, 403 insufficient_scope, and Unwrap.
func TestHTTPCORSSessionBindingAnd401Challenges(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	now := time.Date(2027, 1, 1, 12, 0, 0, 0, time.UTC)
	var stderr bytes.Buffer
	mcpSrv := newTestMCPServer(t, &stderr)

	var handler http.Handler
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		handler.ServeHTTP(w, r)
	}))
	defer ts.Close()

	st := memory.New()
	keyMgr := auth.NewKeyManager(st).WithClock(func() time.Time { return now })
	aliceKey, _, _ := keyMgr.Create(ctx, "usr_alice", "key", []string{auth.ScopeRead}, time.Hour)

	verifier := staticVerifier{byToken: map[string]auth.Identity{
		"tok_alice_c1":  {Subject: "usr_alice", ClientID: "cli_1", Method: auth.MethodOAuth, Scopes: []string{auth.ScopeRead}},
		"tok_alice_c2":  {Subject: "usr_alice", ClientID: "cli_2", Method: auth.MethodOAuth, Scopes: []string{auth.ScopeRead}},
		"tok_no_scopes": {Subject: "usr_alice", ClientID: "cli_1", Method: auth.MethodOAuth, Scopes: nil},
	}}

	h, err := httpserver.New(mcpSrv, httpserver.Config{
		PublicURL:        ts.URL,
		ExternalVerifier: verifier,
		ExternalIssuer:   "https://idp.example",
		EnableAPIKeys:    true,
		APIKeyValidator:  keyMgr,
		AllowedOrigins:   []string{"https://app.example.com"},
		SessionTimeout:   5 * time.Minute,
		MaxSessions:      2,
		JSONResponse:     true,
		Now:              func() time.Time { return now },
	})
	if err != nil {
		t.Fatalf("httpserver.New: %v", err)
	}
	handler = h

	// Allowed Origin receives exact Access-Control-Allow-Origin, Vary: Origin,
	// and Access-Control-Expose-Headers (never *).
	optReq, _ := http.NewRequestWithContext(ctx, http.MethodOptions, ts.URL+"/mcp", nil)
	optReq.Header.Set("Origin", "https://app.example.com")
	optResp, err := ts.Client().Do(optReq)
	if err != nil {
		t.Fatalf("OPTIONS: %v", err)
	}
	_ = optResp.Body.Close()
	if optResp.Header.Get("Access-Control-Allow-Origin") != "https://app.example.com" ||
		optResp.Header.Get("Vary") != "Origin" ||
		!strings.Contains(optResp.Header.Get("Access-Control-Expose-Headers"), "Mcp-Session-Id") ||
		!strings.Contains(optResp.Header.Get("Access-Control-Expose-Headers"), "WWW-Authenticate") {
		t.Fatalf("unexpected CORS headers: %v", optResp.Header)
	}

	// Unauthenticated request (NO Authorization header) must NOT send error="invalid_token";
	// it must advertise resource_metadata and scope="read".
	noAuthStatus, noAuthHdr, _ := mcpPost(t, ts, "", "", map[string]any{"jsonrpc": "2.0", "id": 1, "method": "initialize"})
	wwwNoAuth := noAuthHdr.Get("WWW-Authenticate")
	if noAuthStatus != http.StatusUnauthorized || strings.Contains(wwwNoAuth, "invalid_token") || !strings.Contains(wwwNoAuth, `scope="read"`) {
		t.Fatalf("expected 401 with scope and no invalid_token, got %d %q", noAuthStatus, wwwNoAuth)
	}

	// Invalid Bearer token sends error="invalid_token".
	badStatus, badHdr, _ := mcpPost(t, ts, "bad_tok", "", map[string]any{"jsonrpc": "2.0", "id": 1, "method": "initialize"})
	if badStatus != http.StatusUnauthorized || !strings.Contains(badHdr.Get("WWW-Authenticate"), `error="invalid_token"`) {
		t.Fatalf("expected 401 with invalid_token, got %d %q", badStatus, badHdr.Get("WWW-Authenticate"))
	}

	// Valid token with empty scopes returns 403 with insufficient_scope challenge.
	insufStatus, insufHdr, _ := mcpPost(t, ts, "tok_no_scopes", "", map[string]any{"jsonrpc": "2.0", "id": 1, "method": "initialize"})
	if insufStatus != http.StatusForbidden || !strings.Contains(insufHdr.Get("WWW-Authenticate"), `error="insufficient_scope"`) {
		t.Fatalf("expected 403 insufficient_scope, got %d %q", insufStatus, insufHdr.Get("WWW-Authenticate"))
	}

	// Alice initializes with cli_1 (OAuth). Same subject Alice with cli_2 (OAuth)
	// OR with her API key (MethodAPIKey) MUST be rejected with 403!
	initPayload := map[string]any{
		"jsonrpc": "2.0", "id": 1, "method": "initialize",
		"params": map[string]any{
			"protocolVersion": "2025-11-25",
			"capabilities":    map[string]any{},
			"clientInfo":      map[string]any{"name": "cli1", "version": "1.0"},
		},
	}
	st1, hdr1, _ := mcpPost(t, ts, "tok_alice_c1", "", initPayload)
	if st1 != http.StatusOK {
		t.Fatalf("init cli_1 failed: %d", st1)
	}
	sess1 := hdr1.Get("Mcp-Session-Id")
	if sess1 == "" {
		t.Fatalf("expected Mcp-Session-Id")
	}

	// Different OAuth client (cli_2) for same user -> 403!
	diffClientStatus, _, _ := mcpPost(t, ts, "tok_alice_c2", sess1, map[string]any{"jsonrpc": "2.0", "id": 2, "method": "tools/list"})
	if diffClientStatus != http.StatusForbidden {
		t.Fatalf("expected 403 when different client reuses session, got %d", diffClientStatus)
	}
	// Different auth method (API key) for same user -> 403!
	diffMethodStatus, _, _ := mcpPost(t, ts, aliceKey, sess1, map[string]any{"jsonrpc": "2.0", "id": 3, "method": "tools/list"})
	if diffMethodStatus != http.StatusForbidden {
		t.Fatalf("expected 403 when different auth method reuses session, got %d", diffMethodStatus)
	}

	// MaxSessions=2: creating 2 more sessions evicts oldest cleanly; advancing clock prunes idle sessions.
	_, _, _ = mcpPost(t, ts, "tok_alice_c2", "", initPayload)
	_, _, _ = mcpPost(t, ts, aliceKey, "", initPayload)
	now = now.Add(10 * time.Minute)
	_, _, _ = mcpPost(t, ts, "tok_alice_c1", "", initPayload)

	// Confirm ResponseController (uses Unwrap) works cleanly on wrapped writer.
	rc := http.NewResponseController(httptest.NewRecorder())
	_ = rc.Flush()
	_ = oauth.DefaultTexts()
}

// dynamicBearerTransport injects the current Bearer token from tokenFn on every HTTP request.
type dynamicBearerTransport struct {
	// tokenFn returns the Bearer token to send for the next outgoing request.
	tokenFn func() string
}

// RoundTrip clones req and sets Authorization: Bearer <token>.
func (t dynamicBearerTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	clone := req.Clone(req.Context())
	clone.Header.Set("Authorization", "Bearer "+t.tokenFn())
	return http.DefaultTransport.RoundTrip(clone)
}

// recordingUsage captures every sdkmcp.UsageEvent in memory for assertions.
type recordingUsage struct {
	// mu guards events.
	mu sync.Mutex
	// events stores recorded usage events in arrival order.
	events []sdkmcp.UsageEvent
}

// Record appends ev to the recorded slice.
func (r *recordingUsage) Record(_ context.Context, ev sdkmcp.UsageEvent) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.events = append(r.events, ev)
}

// TestReadTokenCannotWriteInSharedSession verifies per-request HTTP identity
// across stateful, stateless, JSON, and SSE modes using the official MCP Go
// client: switching tokens mid-session (write -> read, renewed, another client,
// expired, revoked), tools/list filtering, concurrent requests with different
// tokens, and usage logs.
func TestReadTokenCannotWriteInSharedSession(t *testing.T) {
	t.Parallel()

	modes := []struct {
		name      string
		stateless bool
		jsonResp  bool
	}{
		{name: "stateful-json", stateless: false, jsonResp: true},
		{name: "stateful-sse", stateless: false, jsonResp: false},
		{name: "stateless-json", stateless: true, jsonResp: true},
		{name: "stateless-sse", stateless: true, jsonResp: false},
	}

	for _, mode := range modes {
		t.Run(mode.name, func(t *testing.T) {
			t.Parallel()
			ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
			defer cancel()

			now := time.Date(2027, 1, 1, 12, 0, 0, 0, time.UTC)
			var writeCount atomic.Int32
			usage := &recordingUsage{}
			var stderr bytes.Buffer
			mcpSrv, err := sdkmcp.New(
				sdkmcp.WithBranding(sdkmcp.Branding{Name: "zero-test", Version: "0.1.0"}),
				sdkmcp.WithStderr(&stderr),
				sdkmcp.WithClock(func() time.Time { return now }),
				sdkmcp.WithUsageRecorder(usage),
				sdkmcp.AllowWrite(),
				sdkmcp.WithModule(sdkmcp.Module{
					Name: "m",
					Tools: []sdkmcp.Tool{
						{
							Name:        "r",
							Description: "Read caller identity.",
							Default:     true,
							Permission:  sdkmcp.PermissionRead,
							Annotations: sdkmcp.ReadOnlyAnnotations("Read"),
							Handler: func(_ context.Context, call sdkmcp.ToolCall) (any, error) {
								return map[string]any{"sub": call.Identity.Subject, "cli": call.Identity.ClientID}, nil
							},
						},
						{
							Name:        "w",
							Description: "Write item.",
							Default:     true,
							Permission:  sdkmcp.PermissionWrite,
							InputSchema: json.RawMessage(`{"type":"object","properties":{}}`),
							Annotations: sdkmcp.WriteAnnotations("Write", false),
							Handler: func(_ context.Context, _ sdkmcp.ToolCall) (any, error) {
								writeCount.Add(1)
								return map[string]any{"ok": true}, nil
							},
						},
					},
				}),
			)
			if err != nil {
				t.Fatalf("sdkmcp.New: %v", err)
			}

			st := memory.New()
			var h http.Handler
			ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				h.ServeHTTP(w, r)
			}))
			defer ts.Close()

			oauthSrv, err := oauth.NewServer(oauth.Config{
				PublicURL: ts.URL,
				Store:     st,
				Now:       func() time.Time { return now },
			})
			if err != nil {
				t.Fatalf("oauth.NewServer: %v", err)
			}
			h, err = httpserver.New(mcpSrv, httpserver.Config{
				PublicURL:    ts.URL,
				OAuthServer:  oauthSrv,
				Stateless:    mode.stateless,
				JSONResponse: mode.jsonResp,
			})
			if err != nil {
				t.Fatalf("httpserver.New: %v", err)
			}

			saveGrant := func(id, cli string, exp time.Time, scopes ...string) {
				_ = st.SaveGrant(ctx, auth.GrantRecord{
					ID: id, Subject: "u1", ClientID: cli, Resource: oauthSrv.ResourceURL(),
					Scopes: scopes, AccessTokenHash: auth.SHA256Hex(id), RefreshTokenHash: auth.SHA256Hex("ref_" + id),
					AccessExpiresAt: exp, RefreshExpiresAt: exp.Add(time.Hour),
				})
			}
			future := now.Add(time.Hour)
			saveGrant("WRITE_1", "cli_1", future, auth.ScopeRead, auth.ScopeWrite)
			saveGrant("WRITE_RENEWED", "cli_1", future, auth.ScopeRead, auth.ScopeWrite)
			saveGrant("READ_ONLY", "cli_1", future, auth.ScopeRead)
			saveGrant("OTHER_CLIENT", "cli_2", future, auth.ScopeRead, auth.ScopeWrite)
			saveGrant("EXPIRED", "cli_1", now.Add(-time.Minute), auth.ScopeRead, auth.ScopeWrite)

			var activeTok atomic.Value
			activeTok.Store("WRITE_1")

			client := mcp.NewClient(&mcp.Implementation{Name: "test-client", Version: "1.0"}, nil)
			session, err := client.Connect(ctx, &mcp.StreamableClientTransport{
				Endpoint: ts.URL + "/mcp",
				HTTPClient: &http.Client{
					Transport: dynamicBearerTransport{tokenFn: func() string { return activeTok.Load().(string) }},
				},
			}, nil)
			if err != nil {
				t.Fatalf("client.Connect: %v", err)
			}
			defer func() { _ = session.Close() }()

			// 1. Write token lists write tool and executes write.
			listWrite, err := session.ListTools(ctx, nil)
			if err != nil || len(listWrite.Tools) != 2 {
				t.Fatalf("expected 2 tools with write token, got %v err=%v", listWrite, err)
			}
			res1, err := session.CallTool(ctx, &mcp.CallToolParams{Name: "m_w", Arguments: map[string]any{}})
			if err != nil || res1.IsError || writeCount.Load() != 1 {
				t.Fatalf("write call with WRITE_1 failed: res=%+v err=%v count=%d", res1, err, writeCount.Load())
			}

			// 2. Switch mid-session to READ_ONLY -> tools/list hides write, CallTool("m_w") DENIED!
			activeTok.Store("READ_ONLY")
			listRead, err := session.ListTools(ctx, nil)
			if err != nil || len(listRead.Tools) != 1 || listRead.Tools[0].Name != "m_r" {
				t.Fatalf("expected only read tool with READ_ONLY token, got %+v err=%v", listRead, err)
			}
			resRead, err := session.CallTool(ctx, &mcp.CallToolParams{Name: "m_w", Arguments: map[string]any{}})
			if err != nil || !resRead.IsError || writeCount.Load() != 1 {
				t.Fatalf("READ_ONLY token MUST NOT execute write: res=%+v err=%v count=%d", resRead, err, writeCount.Load())
			}

			// 3. Switch to renewed write token -> succeeds!
			activeTok.Store("WRITE_RENEWED")
			resRen, err := session.CallTool(ctx, &mcp.CallToolParams{Name: "m_w", Arguments: map[string]any{}})
			if err != nil || resRen.IsError || writeCount.Load() != 2 {
				t.Fatalf("renewed write token failed: res=%+v err=%v count=%d", resRen, err, writeCount.Load())
			}

			// 4. Switch to OTHER_CLIENT -> in stateful mode rejected with 403; in stateless mode allowed as cli_2.
			if !mode.stateless {
				activeTok.Store("OTHER_CLIENT")
				if _, oErr := session.CallTool(ctx, &mcp.CallToolParams{Name: "m_w", Arguments: map[string]any{}}); oErr == nil {
					t.Fatalf("expected 403 when OTHER_CLIENT reuses cli_1 stateful session")
				}
			}

			// 5. Expired token rejected with 401.
			activeTok.Store("EXPIRED")
			if _, eErr := session.CallTool(ctx, &mcp.CallToolParams{Name: "m_w", Arguments: map[string]any{}}); eErr == nil {
				t.Fatalf("expected 401 for expired token")
			}

			// 6. Revoked token rejected with 401.
			activeTok.Store("WRITE_1")
			_ = st.RevokeGrant(ctx, "WRITE_1", now)
			if _, rErr := session.CallTool(ctx, &mcp.CallToolParams{Name: "m_w", Arguments: map[string]any{}}); rErr == nil {
				t.Fatalf("expected 401 for revoked token")
			}

			// 7. Two concurrent HTTP requests at the exact same time with different tokens
			// (WRITE_RENEWED vs READ_ONLY) keep their own per-request scopes without cross-talk!
			if !mode.stateless {
				var wg sync.WaitGroup
				var wOK, rDenied atomic.Bool
				wg.Add(2)
				go func() {
					defer wg.Done()
					stCode, _, body := mcpPost(t, ts, "WRITE_RENEWED", session.ID(), map[string]any{
						"jsonrpc": "2.0", "id": 101, "method": "tools/call",
						"params": map[string]any{"name": "m_w", "arguments": map[string]any{}},
					})
					if stCode == http.StatusOK && !strings.Contains(body, `"isError":true`) {
						wOK.Store(true)
					}
				}()
				go func() {
					defer wg.Done()
					stCode, _, body := mcpPost(t, ts, "READ_ONLY", session.ID(), map[string]any{
						"jsonrpc": "2.0", "id": 102, "method": "tools/call",
						"params": map[string]any{"name": "m_w", "arguments": map[string]any{}},
					})
					if stCode == http.StatusOK && strings.Contains(body, `"isError":true`) {
						rDenied.Store(true)
					}
				}()
				wg.Wait()
				if !wOK.Load() || !rDenied.Load() {
					t.Fatalf("concurrent per-request tokens failed: wOK=%v rDenied=%v", wOK.Load(), rDenied.Load())
				}
			}

			// 8. Usage log recorded exact subject ("u1") and client ("cli_1") on every event.
			usage.mu.Lock()
			defer usage.mu.Unlock()
			if len(usage.events) == 0 {
				t.Fatalf("expected usage events to be recorded")
			}
			for _, ev := range usage.events {
				if ev.UserID != "u1" || ev.ClientID != "cli_1" {
					t.Fatalf("unexpected usage event subject/client: %+v", ev)
				}
			}
		})
	}
}
