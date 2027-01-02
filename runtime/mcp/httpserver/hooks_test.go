package httpserver_test

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/promovaweb/go-sdk/core/identity"
	sdkmcp "github.com/promovaweb/go-sdk/runtime/mcp"
	"github.com/promovaweb/go-sdk/runtime/mcp/auth"
	"github.com/promovaweb/go-sdk/runtime/mcp/auth/oauth"
	"github.com/promovaweb/go-sdk/runtime/mcp/httpserver"
	"github.com/promovaweb/go-sdk/runtime/mcp/store/memory"
	"github.com/promovaweb/go-sdk/core/tenant"
)

type hookStaticVerifier struct {
	id auth.Identity
}

func (v hookStaticVerifier) VerifyToken(_ context.Context, token string) (auth.Identity, error) {
	if token != "valid-token" {
		return auth.Identity{}, auth.ErrUnauthorized
	}
	return v.id, nil
}

func TestHTTPServerTenantMiddlewareAndRegisterRoutes(t *testing.T) {
	t.Parallel()

	var mwActorID string
	var mwTenantID string
	var toolActorID string
	var toolTenantID string

	srv, err := sdkmcp.New(
		sdkmcp.WithBranding(sdkmcp.Branding{Name: "hooks-mcp", Version: "0.2.0"}),
		sdkmcp.WithModule(sdkmcp.Module{
			Name: "ctx",
			Tools: []sdkmcp.Tool{
				{
					Name:        "inspect",
					Description: "Inspects identity and tenant in HTTP tool call",
					Default:     true,
					Permission:  sdkmcp.PermissionRead,
					Annotations: sdkmcp.ReadOnlyAnnotations("Inspect"),
					Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
						a, _ := identity.FromContext(ctx)
						tid, _ := tenant.FromContext(ctx)
						toolActorID = a.ID
						toolTenantID = tid
						return map[string]any{
							"actor":  a.ID,
							"tenant": call.TenantID,
						}, nil
					},
				},
			},
		}),
	)
	if err != nil {
		t.Fatalf("sdkmcp.New: %v", err)
	}

	h, err := httpserver.New(srv, httpserver.Config{
		PublicURL: "http://127.0.0.1:8080",
		MCPPath:   "/mcp",
		ExternalVerifier: hookStaticVerifier{
			id: auth.Identity{
				Subject:  "sub-http-1",
				ClientID: "cli-1",
				Method:   auth.MethodOAuth,
				Scopes:   []string{auth.ScopeRead},
			},
		},
		ExternalIssuer:  "https://issuer.example.com",
		Stateless:       true,
		JSONResponse:    true,
		TenantExtractor: tenant.HeaderExtractor("X-Tenant-ID"),
		RequireTenant:   true,
		Middleware: []func(http.Handler) http.Handler{
			func(next http.Handler) http.Handler {
				return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					a, _ := identity.FromContext(r.Context())
					tid, _ := tenant.FromContext(r.Context())
					mwActorID = a.ID
					mwTenantID = tid
					w.Header().Set("X-MCP-Hook", "applied")
					next.ServeHTTP(w, r)
				})
			},
		},
	})
	if err != nil {
		t.Fatalf("httpserver.New: %v", err)
	}

	mux := http.NewServeMux()
	h.RegisterRoutes(mux)

	// 1. Protected resource metadata is reachable via RegisterRoutes.
	metaReq := httptest.NewRequest(http.MethodGet, "http://127.0.0.1:8080/.well-known/oauth-protected-resource/mcp", nil)
	metaRec := httptest.NewRecorder()
	mux.ServeHTTP(metaRec, metaReq)
	if metaRec.Code != http.StatusOK {
		t.Fatalf("expected 200 for metadata, got %d: %s", metaRec.Code, metaRec.Body.String())
	}

	// 2. Missing X-Tenant-ID fails closed with 400.
	initBody := []byte(`{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"ctx_inspect","arguments":{}}}`)
	missingReq := httptest.NewRequest(http.MethodPost, "http://127.0.0.1:8080/mcp", bytes.NewReader(initBody))
	missingReq.Header.Set("Authorization", "Bearer valid-token")
	missingReq.Header.Set("Content-Type", "application/json")
	missingReq.Header.Set("Accept", "application/json, text/event-stream")
	missingRec := httptest.NewRecorder()
	mux.ServeHTTP(missingRec, missingReq)
	if missingRec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for missing tenant, got %d: %s", missingRec.Code, missingRec.Body.String())
	}

	// 3. Invalid X-Tenant-ID fails closed with 400.
	invalidReq := httptest.NewRequest(http.MethodPost, "http://127.0.0.1:8080/mcp", bytes.NewReader(initBody))
	invalidReq.Header.Set("Authorization", "Bearer valid-token")
	invalidReq.Header.Set("Content-Type", "application/json")
	invalidReq.Header.Set("Accept", "application/json, text/event-stream")
	invalidReq.Header.Set("X-Tenant-ID", "../evil")
	invalidRec := httptest.NewRecorder()
	mux.ServeHTTP(invalidRec, invalidReq)
	if invalidRec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for invalid tenant, got %d: %s", invalidRec.Code, invalidRec.Body.String())
	}

	// 4. Valid X-Tenant-ID runs middleware and propagates actor + tenant into the tool handler.
	okReq := httptest.NewRequest(http.MethodPost, "http://127.0.0.1:8080/mcp", bytes.NewReader(initBody))
	okReq.Header.Set("Authorization", "Bearer valid-token")
	okReq.Header.Set("Content-Type", "application/json")
	okReq.Header.Set("Accept", "application/json, text/event-stream")
	okReq.Header.Set("X-Tenant-ID", "org-acme")
	okRec := httptest.NewRecorder()
	mux.ServeHTTP(okRec, okReq)
	if okRec.Code != http.StatusOK {
		t.Fatalf("expected 200 for valid MCP call, got %d: %s", okRec.Code, okRec.Body.String())
	}
	if okRec.Header().Get("X-MCP-Hook") != "applied" {
		t.Fatalf("expected middleware header X-MCP-Hook=applied")
	}
	if mwActorID != "sub-http-1" || mwTenantID != "org-acme" {
		t.Fatalf("middleware context mismatch: actor=%q tenant=%q", mwActorID, mwTenantID)
	}
	if toolActorID != "sub-http-1" || toolTenantID != "org-acme" {
		t.Fatalf("tool context mismatch: actor=%q tenant=%q", toolActorID, toolTenantID)
	}
}

func TestOAuthActorAuthenticatorAndHandler(t *testing.T) {
	t.Parallel()

	authFn := oauth.ActorAuthenticator("/login")

	// Unauthenticated request redirects to /login.
	reqUnauth := httptest.NewRequest(http.MethodGet, "http://127.0.0.1:8080/oauth/authorize", nil)
	if _, _, ok, redir := authFn.Authenticate(reqUnauth); ok || redir != "/login" {
		t.Fatalf("expected unauthenticated redirect to /login, got ok=%v redir=%q", ok, redir)
	}

	// Authenticated actor resolves directly.
	ctx := identity.WithActor(context.Background(), identity.Actor{
		ID:    "usr-7",
		Type:  identity.TypeUser,
		Name:  "Ada Lovelace",
		Email: "ada@example.com",
	})
	reqAuthed := httptest.NewRequest(http.MethodGet, "http://127.0.0.1:8080/oauth/authorize", nil).WithContext(ctx)
	sub, name, ok, redir := authFn.Authenticate(reqAuthed)
	if !ok || sub != "usr-7" || name != "Ada Lovelace" || redir != "" {
		t.Fatalf("unexpected ActorAuthenticator result: sub=%q name=%q ok=%v redir=%q", sub, name, ok, redir)
	}

	// oauth.Server.Handler() returns a standard http.Handler.
	oauthSrv, err := oauth.NewServer(oauth.Config{
		PublicURL:     "http://127.0.0.1:8080",
		Store:         memory.New(),
		Authenticator: authFn,
	})
	if err != nil {
		t.Fatalf("oauth.New: %v", err)
	}
	rec := httptest.NewRecorder()
	oauthSrv.Handler().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "http://127.0.0.1:8080/.well-known/oauth-authorization-server", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 from oauth Handler(), got %d", rec.Code)
	}
	var meta map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &meta); err != nil || meta["issuer"] != "http://127.0.0.1:8080" {
		t.Fatalf("unexpected OAuth metadata: %s", rec.Body.String())
	}

	notFoundRec := httptest.NewRecorder()
	oauthSrv.Handler().ServeHTTP(notFoundRec, httptest.NewRequest(http.MethodGet, "http://127.0.0.1:8080/does-not-exist", nil))
	if notFoundRec.Code != http.StatusNotFound {
		t.Fatalf("expected 404 for unknown OAuth route, got %d", notFoundRec.Code)
	}
}
