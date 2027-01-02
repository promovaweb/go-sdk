package sdkmcp

import (
	"context"
	"net/http"
	"testing"
	"time"

	mcpauth "github.com/modelcontextprotocol/go-sdk/auth"
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/promovaweb/go-sdk/runtime/mcp/auth"
)

// TestPerRequestIdentityAndHTTPFailClosed verifies directly inside sdkmcp that
// per-request RequestExtra.TokenInfo always overrides session context, HTTP
// requests without TokenInfo are refused even when session ctx has an Identity,
// and confirmation tokens are bound to (subject, clientID).
func TestPerRequestIdentityAndHTTPFailClosed(t *testing.T) {
	t.Parallel()

	now := time.Date(2027, 1, 1, 12, 0, 0, 0, time.UTC)
	srv, err := New(
		WithBranding(Branding{Name: "test", Version: "0.1.0"}),
		AllowWrite(),
		AllowDelete(),
		WithClock(func() time.Time { return now }),
		WithModule(Module{
			Name: "m",
			Tools: []Tool{{
				Name:        "del",
				Description: "Delete item.",
				Default:     true,
				Permission:  PermissionDelete,
				Annotations: DestructiveAnnotations("Delete", false),
				Handler:     func(context.Context, ToolCall) (any, error) { return "ok", nil },
			}},
		}),
	)
	if err != nil {
		t.Fatalf("New: %v", err)
	}

	// Session context has write+delete identity, simulating an HTTP session opened with elevated scopes.
	sessionCtx := auth.ContextWithIdentity(context.Background(), auth.Identity{
		Subject: "u1", ClientID: "cli_1", Method: auth.MethodOAuth,
		Scopes: []string{auth.ScopeRead, auth.ScopeWrite, auth.ScopeDelete},
	})

	// 1. HTTP request (Extra.Header != nil) WITHOUT TokenInfo MUST be refused (never fall back to sessionCtx).
	noTokReq := &mcp.CallToolRequest{
		Extra: &mcp.RequestExtra{Header: http.Header{"Host": {"mcp.example"}}},
	}
	if _, authErr := srv.resolveCaller(sessionCtx, noTokReq); authErr == nil {
		t.Fatalf("expected HTTP request without TokenInfo to be refused")
	}

	// 2. TokenInfo with empty Subject is refused.
	emptySubReq := &mcp.CallToolRequest{
		Extra: &mcp.RequestExtra{
			Header:    http.Header{},
			TokenInfo: &mcpauth.TokenInfo{UserID: "", Scopes: []string{auth.ScopeRead}},
		},
	}
	if _, authErr := srv.resolveCaller(sessionCtx, emptySubReq); authErr == nil {
		t.Fatalf("expected empty subject TokenInfo to be refused")
	}

	// 3. Expired TokenInfo is refused.
	expReq := &mcp.CallToolRequest{
		Extra: &mcp.RequestExtra{
			Header: http.Header{},
			TokenInfo: &mcpauth.TokenInfo{
				UserID: "u1", Scopes: []string{auth.ScopeRead}, Expiration: now.Add(-time.Second),
				Extra: map[string]any{"client_id": "cli_1", "method": string(auth.MethodAPIKey)},
			},
		},
	}
	if _, authErr := srv.resolveCaller(sessionCtx, expReq); authErr == nil {
		t.Fatalf("expected expired TokenInfo to be refused")
	}

	// 4. Valid fallback TokenInfo (without sdkmcp_identity key) parses UserID, Scopes, client_id, and method.
	okReq := &mcp.CallToolRequest{
		Extra: &mcp.RequestExtra{
			Header: http.Header{},
			TokenInfo: &mcpauth.TokenInfo{
				UserID: "u2", Scopes: []string{auth.ScopeRead}, Expiration: now.Add(time.Hour),
				Extra: map[string]any{"client_id": "cli_2", "method": string(auth.MethodAPIKey)},
			},
		},
	}
	id, authErr := srv.resolveCaller(sessionCtx, okReq)
	if authErr != nil || id.Subject != "u2" || id.ClientID != "cli_2" || id.Method != auth.MethodAPIKey || len(id.Scopes) != 1 {
		t.Fatalf("unexpected fallback identity: %+v err=%v", id, authErr)
	}

	// 5. Middleware refuses prompts/list on HTTP without per-request TokenInfo.
	mw := srv.listToolsMiddleware()(func(_ context.Context, _ string, _ mcp.Request) (mcp.Result, error) {
		return &mcp.ListPromptsResult{}, nil
	})
	if _, pErr := mw(sessionCtx, "prompts/list", noTokReq); pErr == nil {
		t.Fatalf("expected prompts/list without TokenInfo on HTTP to be refused")
	}

	// 6. Pending confirmation token is bound to (subject, clientID): cli_2 cannot consume cli_1's token.
	tok := srv.confirms.issue("u1", "cli_1", "del", "", "h1", "p1")
	if srv.confirms.consume(tok, "u1", "cli_2", "del", "", "h1", "p1") != consumeInvalid {
		t.Fatalf("confirmation token issued to cli_1 must not be consumed by cli_2")
	}
}
