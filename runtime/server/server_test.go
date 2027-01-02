package server_test

import (
	"bytes"
	"compress/gzip"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/promovaweb/go-sdk/core/identity"
	sdkmcp "github.com/promovaweb/go-sdk/runtime/mcp"
	"github.com/promovaweb/go-sdk/runtime/mcp/auth"
	"github.com/promovaweb/go-sdk/runtime/mcp/httpserver"
	"github.com/promovaweb/go-sdk/runtime/server"
	"github.com/promovaweb/go-sdk/core/tenant"
)

type staticTokenVerifier struct {
	token string
	id    auth.Identity
}

func (v staticTokenVerifier) VerifyToken(_ context.Context, token string) (auth.Identity, error) {
	if token != v.token {
		return auth.Identity{}, auth.ErrUnauthorized
	}
	return v.id, nil
}

func newTestMCPServer(t *testing.T, deletedID *string) *sdkmcp.Server {
	t.Helper()

	srv, err := sdkmcp.New(
		sdkmcp.WithBranding(sdkmcp.Branding{
			Name:    "demo-sdk",
			Version: "0.2.0",
		}),
		sdkmcp.AllowWrite(),
		sdkmcp.AllowDelete(),
		sdkmcp.WithModule(sdkmcp.Module{
			Name: "items",
			Tools: []sdkmcp.Tool{
				{
					Name:        "whoami",
					Description: "Returns caller actor and tenant from context.",
					Default:     true,
					Permission:  sdkmcp.PermissionRead,
					Annotations: sdkmcp.ReadOnlyAnnotations("Who Am I"),
					InputSchema: json.RawMessage(`{"type":"object","properties":{"echo":{"type":"string"}}}`),
					Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
						actor, _ := identity.FromContext(ctx)
						tid, _ := tenant.FromContext(ctx)
						echoVal, _ := call.Arguments["echo"].(string)
						return map[string]any{
							"actor_id":    actor.ID,
							"tenant_id":   tid,
							"call_tenant": call.TenantID,
							"echo":        echoVal,
						}, nil
					},
				},
				{
					Name:        "delete",
					Description: "Deletes an item after preview confirmation.",
					Default:     true,
					Permission:  sdkmcp.PermissionDelete,
					Annotations: sdkmcp.DestructiveAnnotations("Delete Item", false),
					InputSchema: json.RawMessage(`{"type":"object","required":["id"],"properties":{"id":{"type":"string"}}}`),
					Handler: func(_ context.Context, call sdkmcp.ToolCall) (any, error) {
						idVal, _ := call.Arguments["id"].(string)
						if deletedID != nil {
							*deletedID = idVal
						}
						return map[string]any{
							"deleted": idVal,
						}, nil
					},
				},
			},
		}),
	)
	if err != nil {
		t.Fatalf("sdkmcp.New: %v", err)
	}

	if err := srv.AddResource(sdkmcp.Resource{
		URI:         "demo://info",
		Name:        "info",
		Description: "Static info resource",
		MIMEType:    "text/plain",
		Handler: func(_ context.Context, req *mcp.ReadResourceRequest) (*mcp.ReadResourceResult, error) {
			return &mcp.ReadResourceResult{
				Contents: []*mcp.ResourceContents{
					{URI: req.Params.URI, MIMEType: "text/plain", Text: "hello"},
				},
			}, nil
		},
	}); err != nil {
		t.Fatalf("AddResource: %v", err)
	}

	if err := srv.AddPrompt(sdkmcp.Prompt{
		Name:        "summarize",
		Description: "Summarize items",
		Handler: func(_ context.Context, _ *mcp.GetPromptRequest) (*mcp.GetPromptResult, error) {
			return &mcp.GetPromptResult{
				Messages: []*mcp.PromptMessage{
					{Role: "user", Content: &mcp.TextContent{Text: "Summarize"}},
				},
			}, nil
		},
	}); err != nil {
		t.Fatalf("AddPrompt: %v", err)
	}

	return srv
}

func newTestSPAFS() fstest.MapFS {
	return fstest.MapFS{
		"index.html": &fstest.MapFile{
			Data: []byte(`<!doctype html><html><head><title>App</title><script>window.__BOOT__=1;</script></head><body><div id="root"></div></body></html>`),
		},
		"assets/app.deadbeef.js": &fstest.MapFile{
			Data: []byte(`console.log("hello from bundle");`),
		},
		"robots.txt": &fstest.MapFile{
			Data: []byte("User-agent: *\nDisallow:\n"),
		},
	}
}

func TestStatusHealthzAndOpenAPI(t *testing.T) {
	t.Parallel()

	mcpSrv := newTestMCPServer(t, nil)
	fixedNow := time.Date(2027, 1, 1, 12, 0, 0, 0, time.UTC)

	srv, err := server.New(server.Config{
		PublicURL:   "https://api.example.com",
		Description: "Demo HTTP server",
		MCPServer:   mcpSrv,
		WebFS:       newTestSPAFS(),
		Now:         func() time.Time { return fixedNow },
		StatusProvider: func(_ context.Context) (any, error) {
			return map[string]any{"region": "sa-east-1"}, nil
		},
	})
	if err != nil {
		t.Fatalf("server.New: %v", err)
	}

	// 1. GET /healthz
	rec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "https://api.example.com/healthz", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 for /healthz, got %d: %s", rec.Code, rec.Body.String())
	}
	if rec.Header().Get("X-Content-Type-Options") != "nosniff" {
		t.Fatalf("expected security header X-Content-Type-Options=nosniff")
	}
	var health server.HealthResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &health); err != nil {
		t.Fatalf("decode /healthz: %v", err)
	}
	if !health.OK || health.Name != "demo-sdk" || health.Version != "0.2.0" {
		t.Fatalf("unexpected /healthz payload: %+v", health)
	}

	// 2. GET /api/v1/status
	statusRec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(statusRec, httptest.NewRequest(http.MethodGet, "https://api.example.com/api/v1/status", nil))
	if statusRec.Code != http.StatusOK {
		t.Fatalf("expected 200 for /api/v1/status, got %d: %s", statusRec.Code, statusRec.Body.String())
	}
	var status server.StatusResponse
	if err := json.Unmarshal(statusRec.Body.Bytes(), &status); err != nil {
		t.Fatalf("decode /api/v1/status: %v", err)
	}
	if !status.OK || status.Name != "demo-sdk" || status.PublicURL != "https://api.example.com" || !status.SPAMounted || status.MCPMounted {
		t.Fatalf("unexpected /api/v1/status payload: %+v", status)
	}
	if status.StartedAt != "2027-01-01T12:00:00Z" {
		t.Fatalf("unexpected started_at: %q", status.StartedAt)
	}
	if status.Counts.Tools != 2 || status.Counts.Resources != 1 || status.Counts.Prompts != 1 {
		t.Fatalf("unexpected catalog counts: %+v", status.Counts)
	}
	extra, ok := status.Extra.(map[string]any)
	if !ok || extra["region"] != "sa-east-1" {
		t.Fatalf("unexpected status extra: %#v", status.Extra)
	}

	// 3. GET /api/v1/openapi.json
	oaRec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(oaRec, httptest.NewRequest(http.MethodGet, "https://api.example.com/api/v1/openapi.json", nil))
	if oaRec.Code != http.StatusOK {
		t.Fatalf("expected 200 for /api/v1/openapi.json, got %d: %s", oaRec.Code, oaRec.Body.String())
	}
	var doc map[string]any
	if err := json.Unmarshal(oaRec.Body.Bytes(), &doc); err != nil {
		t.Fatalf("decode openapi: %v", err)
	}
	if doc["openapi"] != "3.1.0" {
		t.Fatalf("expected openapi 3.1.0, got %v", doc["openapi"])
	}
	paths, ok := doc["paths"].(map[string]any)
	if !ok {
		t.Fatalf("expected paths object in openapi")
	}
	for _, expectedPath := range []string{
		"/healthz",
		"/api/v1/status",
		"/api/v1/openapi.json",
		"/api/v1/tools",
		"/api/v1/mcp",
		"/api/v1/tools/items_whoami",
		"/api/v1/tools/items_delete",
	} {
		if _, exists := paths[expectedPath]; !exists {
			t.Fatalf("expected path %q in openapi document", expectedPath)
		}
	}
	delOp := paths["/api/v1/tools/items_delete"].(map[string]any)["post"].(map[string]any)
	if delOp["x-mcp-permission"] != string(sdkmcp.PermissionDelete) {
		t.Fatalf("expected x-mcp-permission=delete, got %v", delOp["x-mcp-permission"])
	}
	if delOp["x-mcp-requires-confirmation"] != true {
		t.Fatalf("expected x-mcp-requires-confirmation=true, got %v", delOp["x-mcp-requires-confirmation"])
	}
}

func TestToolsListCallToolIdentityAndTenantPropagation(t *testing.T) {
	t.Parallel()

	var deletedID string
	mcpSrv := newTestMCPServer(t, &deletedID)

	srv, err := server.New(server.Config{
		MCPServer:       mcpSrv,
		TenantExtractor: tenant.HeaderExtractor("X-Tenant-ID"),
		RequireTenant:   true,
		MaxBodyBytes:    1024,
		Authenticator: func(r *http.Request) (identity.Actor, error) {
			switch r.Header.Get("Authorization") {
			case "Bearer reader-token":
				return identity.Actor{
					ID:     "usr-reader",
					Type:   identity.TypeUser,
					Scopes: []string{auth.ScopeRead},
				}, nil
			case "Bearer admin-token":
				return identity.Actor{
					ID:     "usr-admin",
					Type:   identity.TypeUser,
					Scopes: []string{auth.ScopeRead, auth.ScopeDelete},
				}, nil
			default:
				return identity.Anonymous(), errors.New("invalid token")
			}
		},
	})
	if err != nil {
		t.Fatalf("server.New: %v", err)
	}

	// 1. Unauthenticated GET /api/v1/tools fails closed with 401.
	rec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "http://127.0.0.1:8080/api/v1/tools", nil))
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 without auth, got %d: %s", rec.Code, rec.Body.String())
	}

	// 2. Authenticated without X-Tenant-ID fails closed with 400.
	noTenantReq := httptest.NewRequest(http.MethodGet, "http://127.0.0.1:8080/api/v1/tools", nil)
	noTenantReq.Header.Set("Authorization", "Bearer reader-token")
	noTenantRec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(noTenantRec, noTenantReq)
	if noTenantRec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 without tenant, got %d: %s", noTenantRec.Code, noTenantRec.Body.String())
	}

	// 3. Invalid tenant fails closed even on /api/v1/status.
	badTenantReq := httptest.NewRequest(http.MethodGet, "http://127.0.0.1:8080/api/v1/status", nil)
	badTenantReq.Header.Set("X-Tenant-ID", "../evil")
	badTenantRec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(badTenantRec, badTenantReq)
	if badTenantRec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for invalid tenant on status, got %d: %s", badTenantRec.Code, badTenantRec.Body.String())
	}

	// 4. Valid GET /api/v1/tools returns tool descriptors from Catalog().
	listReq := httptest.NewRequest(http.MethodGet, "http://127.0.0.1:8080/api/v1/tools", nil)
	listReq.Header.Set("Authorization", "Bearer reader-token")
	listReq.Header.Set("X-Tenant-ID", "acme-corp")
	listRec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(listRec, listReq)
	if listRec.Code != http.StatusOK {
		t.Fatalf("expected 200 for /api/v1/tools, got %d: %s", listRec.Code, listRec.Body.String())
	}
	var tools []sdkmcp.ToolDescriptor
	if err := json.Unmarshal(listRec.Body.Bytes(), &tools); err != nil {
		t.Fatalf("decode /api/v1/tools: %v", err)
	}
	if len(tools) != 2 || tools[0].Name != "items_whoami" || tools[1].Name != "items_delete" {
		t.Fatalf("unexpected tools list: %+v", tools)
	}

	// 5. Valid POST /api/v1/tools/items_whoami invokes CallTool in-process with identity & tenant.
	callReq := httptest.NewRequest(http.MethodPost, "http://127.0.0.1:8080/api/v1/tools/items_whoami", strings.NewReader(`{"echo":"ping"}`))
	callReq.Header.Set("Authorization", "Bearer reader-token")
	callReq.Header.Set("X-Tenant-ID", "acme-corp")
	callReq.Header.Set("Content-Type", "application/json")
	callRec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(callRec, callReq)
	if callRec.Code != http.StatusOK {
		t.Fatalf("expected 200 for tool call, got %d: %s", callRec.Code, callRec.Body.String())
	}
	var callResp server.ToolCallResponse
	if err := json.Unmarshal(callRec.Body.Bytes(), &callResp); err != nil {
		t.Fatalf("decode tool response: %v", err)
	}
	if callResp.IsError {
		t.Fatalf("unexpected tool error: %+v", callResp)
	}
	data, ok := callResp.Data.(map[string]any)
	if !ok {
		t.Fatalf("expected map Data, got %T", callResp.Data)
	}
	if data["actor_id"] != "usr-reader" || data["tenant_id"] != "acme-corp" || data["call_tenant"] != "acme-corp" || data["echo"] != "ping" {
		t.Fatalf("unexpected tool call data: %+v", data)
	}

	// 6. Preview -> confirm_token -> execute flow on destructive tool.
	prevReq := httptest.NewRequest(http.MethodPost, "http://127.0.0.1:8080/api/v1/tools/items_delete", strings.NewReader(`{"id":"item-9"}`))
	prevReq.Header.Set("Authorization", "Bearer admin-token")
	prevReq.Header.Set("X-Tenant-ID", "acme-corp")
	prevRec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(prevRec, prevReq)
	if prevRec.Code != http.StatusOK {
		t.Fatalf("expected 200 for delete preview, got %d: %s", prevRec.Code, prevRec.Body.String())
	}
	var prevResp server.ToolCallResponse
	if err := json.Unmarshal(prevRec.Body.Bytes(), &prevResp); err != nil {
		t.Fatalf("decode preview response: %v", err)
	}
	if prevResp.IsError {
		t.Fatalf("expected preview without error, got %+v", prevResp)
	}
	token, _ := prevResp.Data.(map[string]any)["confirm_token"].(string)
	if token == "" || deletedID != "" {
		t.Fatalf("expected confirm_token and no deletion yet, token=%q deletedID=%q", token, deletedID)
	}

	confirmBody, _ := json.Marshal(map[string]any{"id": "item-9", "confirm_token": token})
	confirmReq := httptest.NewRequest(http.MethodPost, "http://127.0.0.1:8080/api/v1/tools/items_delete", bytes.NewReader(confirmBody))
	confirmReq.Header.Set("Authorization", "Bearer admin-token")
	confirmReq.Header.Set("X-Tenant-ID", "acme-corp")
	confirmRec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(confirmRec, confirmReq)
	if confirmRec.Code != http.StatusOK {
		t.Fatalf("expected 200 for confirmed delete, got %d: %s", confirmRec.Code, confirmRec.Body.String())
	}
	if deletedID != "item-9" {
		t.Fatalf("expected deletedID=item-9, got %q", deletedID)
	}

	// 7. Unknown tool returns 404.
	notFoundReq := httptest.NewRequest(http.MethodPost, "http://127.0.0.1:8080/api/v1/tools/does_not_exist", strings.NewReader(`{}`))
	notFoundReq.Header.Set("Authorization", "Bearer reader-token")
	notFoundReq.Header.Set("X-Tenant-ID", "acme-corp")
	notFoundRec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(notFoundRec, notFoundReq)
	if notFoundRec.Code != http.StatusNotFound {
		t.Fatalf("expected 404 for unknown tool, got %d: %s", notFoundRec.Code, notFoundRec.Body.String())
	}

	// 8. Invalid JSON body returns 400.
	badJSONReq := httptest.NewRequest(http.MethodPost, "http://127.0.0.1:8080/api/v1/tools/items_whoami", strings.NewReader(`["not-an-object"]`))
	badJSONReq.Header.Set("Authorization", "Bearer reader-token")
	badJSONReq.Header.Set("X-Tenant-ID", "acme-corp")
	badJSONRec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(badJSONRec, badJSONReq)
	if badJSONRec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for non-object JSON, got %d: %s", badJSONRec.Code, badJSONRec.Body.String())
	}

	// 9. Oversized body returns 413.
	bigBody := `{"echo":"` + strings.Repeat("a", 2048) + `"}`
	bigReq := httptest.NewRequest(http.MethodPost, "http://127.0.0.1:8080/api/v1/tools/items_whoami", strings.NewReader(bigBody))
	bigReq.Header.Set("Authorization", "Bearer reader-token")
	bigReq.Header.Set("X-Tenant-ID", "acme-corp")
	bigRec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(bigRec, bigReq)
	if bigRec.Code != http.StatusRequestEntityTooLarge {
		t.Fatalf("expected 413 for oversized body, got %d: %s", bigRec.Code, bigRec.Body.String())
	}

	// 10. Wrong method on tool endpoint returns 405.
	wrongMethodReq := httptest.NewRequest(http.MethodGet, "http://127.0.0.1:8080/api/v1/tools/items_whoami", nil)
	wrongMethodRec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(wrongMethodRec, wrongMethodReq)
	if wrongMethodRec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("expected 405 for GET tool call, got %d", wrongMethodRec.Code)
	}
}

func TestSPAFallbackAndBackendIsolation(t *testing.T) {
	t.Parallel()

	srv, err := server.New(server.Config{
		WebFS: newTestSPAFS(),
	})
	if err != nil {
		t.Fatalf("server.New: %v", err)
	}

	// 1. Root serves index.html with inline script SHA-256 CSP and no-store.
	rootRec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(rootRec, httptest.NewRequest(http.MethodGet, "http://127.0.0.1:8080/", nil))
	if rootRec.Code != http.StatusOK {
		t.Fatalf("expected 200 for /, got %d", rootRec.Code)
	}
	if !strings.Contains(rootRec.Body.String(), `<div id="root"></div>`) {
		t.Fatalf("expected index.html body, got %q", rootRec.Body.String())
	}
	if rootRec.Header().Get("Cache-Control") != "no-store" {
		t.Fatalf("expected Cache-Control: no-store, got %q", rootRec.Header().Get("Cache-Control"))
	}
	if !strings.Contains(rootRec.Header().Get("Content-Security-Policy"), "'sha256-") {
		t.Fatalf("expected inline script sha256 hash in CSP, got %q", rootRec.Header().Get("Content-Security-Policy"))
	}

	// 2. Client-side route falls back to index.html.
	routeRec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(routeRec, httptest.NewRequest(http.MethodGet, "http://127.0.0.1:8080/dashboard/settings", nil))
	if routeRec.Code != http.StatusOK || !strings.Contains(routeRec.Body.String(), `<div id="root"></div>`) {
		t.Fatalf("expected SPA fallback for client route, got %d: %s", routeRec.Code, routeRec.Body.String())
	}

	// 3. Hashed asset under /assets/ gets immutable caching and supports gzip + ETag.
	assetReq := httptest.NewRequest(http.MethodGet, "http://127.0.0.1:8080/assets/app.deadbeef.js", nil)
	assetReq.Header.Set("Accept-Encoding", "gzip")
	assetRec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(assetRec, assetReq)
	if assetRec.Code != http.StatusOK {
		t.Fatalf("expected 200 for asset, got %d", assetRec.Code)
	}
	if assetRec.Header().Get("Cache-Control") != server.ImmutableCacheControl {
		t.Fatalf("expected immutable cache-control, got %q", assetRec.Header().Get("Cache-Control"))
	}
	if assetRec.Header().Get("Content-Encoding") != "gzip" {
		t.Fatalf("expected gzip encoding, got %q", assetRec.Header().Get("Content-Encoding"))
	}
	gzr, err := gzip.NewReader(assetRec.Body)
	if err != nil {
		t.Fatalf("gzip.NewReader: %v", err)
	}
	decoded, err := io.ReadAll(gzr)
	if err != nil {
		t.Fatalf("read gzip: %v", err)
	}
	if string(decoded) != `console.log("hello from bundle");` {
		t.Fatalf("unexpected decoded asset body: %q", string(decoded))
	}

	// ETag 304 check.
	etag := assetRec.Header().Get("ETag")
	notModReq := httptest.NewRequest(http.MethodGet, "http://127.0.0.1:8080/assets/app.deadbeef.js", nil)
	notModReq.Header.Set("If-None-Match", etag)
	notModRec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(notModRec, notModReq)
	if notModRec.Code != http.StatusNotModified {
		t.Fatalf("expected 304 Not Modified, got %d", notModRec.Code)
	}

	// 4. Missing /assets/* returns 404, never index.html.
	missAssetRec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(missAssetRec, httptest.NewRequest(http.MethodGet, "http://127.0.0.1:8080/assets/missing.js", nil))
	if missAssetRec.Code != http.StatusNotFound {
		t.Fatalf("expected 404 for missing asset, got %d", missAssetRec.Code)
	}

	// 5. Unknown backend paths (/api/*, /mcp, /.well-known/*) never fall back to index.html.
	for _, p := range []string{"/api/v1/does-not-exist", "/api/other", "/mcp", "/.well-known/unknown"} {
		rec := httptest.NewRecorder()
		srv.Handler().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "http://127.0.0.1:8080"+p, nil))
		if rec.Code != http.StatusNotFound {
			t.Fatalf("expected 404 for backend path %s, got %d", p, rec.Code)
		}
		if strings.Contains(rec.Body.String(), "<html") {
			t.Fatalf("backend path %s must not serve index.html", p)
		}
	}
}

func TestMCPHTTPMountAndOuterMiddleware(t *testing.T) {
	t.Parallel()

	mcpSrv := newTestMCPServer(t, nil)

	srv, err := server.New(server.Config{
		PublicURL: "http://127.0.0.1:8080",
		MCPServer: mcpSrv,
		MCPHTTPConfig: &httpserver.Config{
			PublicURL: "http://127.0.0.1:8080",
			MCPPath:   "/mcp",
			ExternalVerifier: staticTokenVerifier{
				token: "mcp-secret",
				id: auth.Identity{
					Subject:  "sub-mcp-1",
					ClientID: "cli-mcp",
					Method:   auth.MethodOAuth,
					Scopes:   []string{auth.ScopeRead},
				},
			},
			ExternalIssuer:  "https://issuer.example.com",
			Stateless:       true,
			JSONResponse:    true,
			TenantExtractor: tenant.HeaderExtractor("X-Tenant-ID"),
			RequireTenant:   true,
		},
		WebFS: newTestSPAFS(),
	})
	if err != nil {
		t.Fatalf("server.New: %v", err)
	}

	// 1. OAuth protected resource metadata is reachable.
	metaRec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(metaRec, httptest.NewRequest(http.MethodGet, "http://127.0.0.1:8080/.well-known/oauth-protected-resource/mcp", nil))
	if metaRec.Code != http.StatusOK {
		t.Fatalf("expected 200 for protected resource metadata, got %d: %s", metaRec.Code, metaRec.Body.String())
	}

	// 2. Unauthenticated POST /mcp returns 401.
	body := []byte(`{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"items_whoami","arguments":{"echo":"mcp"}}}`)
	unauthReq := httptest.NewRequest(http.MethodPost, "http://127.0.0.1:8080/mcp", bytes.NewReader(body))
	unauthReq.Header.Set("Content-Type", "application/json")
	unauthReq.Header.Set("Accept", "application/json, text/event-stream")
	unauthRec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(unauthRec, unauthReq)
	if unauthRec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 for unauthenticated /mcp, got %d: %s", unauthRec.Code, unauthRec.Body.String())
	}

	// 3. Authenticated POST /mcp with X-Tenant-ID succeeds.
	okReq := httptest.NewRequest(http.MethodPost, "http://127.0.0.1:8080/mcp", bytes.NewReader(body))
	okReq.Header.Set("Authorization", "Bearer mcp-secret")
	okReq.Header.Set("X-Tenant-ID", "org-mcp")
	okReq.Header.Set("Content-Type", "application/json")
	okReq.Header.Set("Accept", "application/json, text/event-stream")
	okRec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(okRec, okReq)
	if okRec.Code != http.StatusOK {
		t.Fatalf("expected 200 for authenticated /mcp, got %d: %s", okRec.Code, okRec.Body.String())
	}
	if !strings.Contains(okRec.Body.String(), "sub-mcp-1") || !strings.Contains(okRec.Body.String(), "org-mcp") {
		t.Fatalf("expected actor and tenant in MCP response, got: %s", okRec.Body.String())
	}

	// 4. Status reports MCPMounted=true and MCPPath="/mcp".
	statusRec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(statusRec, httptest.NewRequest(http.MethodGet, "http://127.0.0.1:8080/api/v1/status", nil))
	var status server.StatusResponse
	if err := json.Unmarshal(statusRec.Body.Bytes(), &status); err != nil {
		t.Fatalf("decode status: %v", err)
	}
	if !status.MCPMounted || status.MCPPath != "/mcp" {
		t.Fatalf("expected MCPMounted=true and MCPPath=/mcp, got %+v", status)
	}
}

func TestOuterIdentityAndTenantMiddleware(t *testing.T) {
	t.Parallel()

	mcpSrv := newTestMCPServer(t, nil)

	srv, err := server.New(server.Config{
		MCPServer:     mcpSrv,
		RequireAuth:   true,
		RequireTenant: true,
		Middleware: []func(http.Handler) http.Handler{
			tenant.Middleware(tenant.HeaderExtractor("X-Tenant-ID")),
			func(next http.Handler) http.Handler {
				return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					ctx := identity.WithActor(r.Context(), identity.Actor{
						ID:     "mw-actor",
						Type:   identity.TypeService,
						Scopes: []string{auth.ScopeRead},
					})
					next.ServeHTTP(w, r.WithContext(ctx))
				})
			},
		},
	})
	if err != nil {
		t.Fatalf("server.New: %v", err)
	}

	req := httptest.NewRequest(http.MethodPost, "http://127.0.0.1:8080/api/v1/tools/items_whoami", strings.NewReader(`{"echo":"mw"}`))
	req.Header.Set("X-Tenant-ID", "tenant-mw")
	rec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 with outer middleware, got %d: %s", rec.Code, rec.Body.String())
	}
	var resp server.ToolCallResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	data := resp.Data.(map[string]any)
	if data["actor_id"] != "mw-actor" || data["tenant_id"] != "tenant-mw" {
		t.Fatalf("unexpected middleware propagation: %+v", data)
	}
}

func TestStartAndShutdownLifecycle(t *testing.T) {
	t.Parallel()

	var logBuf bytes.Buffer
	srv, err := server.New(server.Config{
		Name:    "lifecycle-test",
		Version: "0.2.0",
		Host:    "127.0.0.1",
		Port:    0,
		Log:     &logBuf,
	})
	if err != nil {
		t.Fatalf("server.New: %v", err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	if err := srv.Start(ctx); err != nil {
		t.Fatalf("Start: %v", err)
	}
	if err := srv.Start(ctx); !errors.Is(err, server.ErrAlreadyStarted) {
		t.Fatalf("expected ErrAlreadyStarted on second Start, got %v", err)
	}

	resp, err := http.Get(srv.PublicURL() + "/healthz")
	if err != nil {
		t.Fatalf("GET /healthz: %v", err)
	}
	_ = resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected 200 from live server, got %d", resp.StatusCode)
	}

	shutCtx, shutCancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer shutCancel()
	if err := srv.Shutdown(shutCtx); err != nil {
		t.Fatalf("Shutdown: %v", err)
	}

	if !strings.Contains(logBuf.String(), "GET /healthz 200") {
		t.Fatalf("expected access log to contain GET /healthz 200, got %q", logBuf.String())
	}
}

func TestParseModes(t *testing.T) {
	t.Parallel()

	validCases := []struct {
		raw  string
		want []server.Mode
	}{
		{raw: "api", want: []server.Mode{server.ModeAPI}},
		{raw: "web", want: []server.Mode{server.ModeWeb}},
		{raw: "mcp", want: []server.Mode{server.ModeMCP}},
		{raw: "all", want: []server.Mode{server.ModeAll}},
		{raw: "api,mcp", want: []server.Mode{server.ModeAPI, server.ModeMCP}},
		{raw: " API , Web ", want: []server.Mode{server.ModeAPI, server.ModeWeb}},
		{raw: "api,api,mcp", want: []server.Mode{server.ModeAPI, server.ModeMCP}},
		{raw: "all,api", want: []server.Mode{server.ModeAll}},
	}

	for _, tc := range validCases {
		got, err := server.ParseModes(tc.raw)
		if err != nil {
			t.Fatalf("ParseModes(%q) unexpected error: %v", tc.raw, err)
		}
		if len(got) != len(tc.want) {
			t.Fatalf("ParseModes(%q) = %v, want %v", tc.raw, got, tc.want)
		}
		for i := range tc.want {
			if got[i] != tc.want[i] {
				t.Fatalf("ParseModes(%q)[%d] = %q, want %q", tc.raw, i, got[i], tc.want[i])
			}
		}
	}

	invalidCases := []string{
		"",
		"   ",
		",",
		"api,",
		",mcp",
		"api,,web",
		"graphql",
		"api,unknown",
	}

	for _, raw := range invalidCases {
		if got, err := server.ParseModes(raw); err == nil {
			t.Fatalf("ParseModes(%q) expected error, got %v", raw, got)
		}
	}
}

func newFullSurfaceConfig(t *testing.T) server.Config {
	t.Helper()
	mcpSrv := newTestMCPServer(t, nil)
	return server.Config{
		Name:      "mode-test",
		Version:   "0.10.1",
		PublicURL: "http://127.0.0.1:8080",
		MCPServer: mcpSrv,
		MCPHTTPConfig: &httpserver.Config{
			PublicURL: "http://127.0.0.1:8080",
			MCPPath:   "/mcp",
			ExternalVerifier: staticTokenVerifier{
				token: "mcp-secret",
				id: auth.Identity{
					Subject:  "sub-mode-1",
					ClientID: "cli-mode",
					Method:   auth.MethodOAuth,
					Scopes:   []string{auth.ScopeRead},
				},
			},
			ExternalIssuer:  "https://issuer.example.com",
			Stateless:       true,
			JSONResponse:    true,
			TenantExtractor: tenant.HeaderExtractor("X-Tenant-ID"),
			RequireTenant:   true,
		},
		WebFS: newTestSPAFS(),
	}
}

func TestServerModesIsolationAndHealthz(t *testing.T) {
	t.Parallel()

	t.Run("default_is_mode_all", func(t *testing.T) {
		srv, err := server.New(newFullSurfaceConfig(t))
		if err != nil {
			t.Fatalf("server.New: %v", err)
		}
		if !srv.HasMode(server.ModeAll) || !srv.HasMode(server.ModeAPI) || !srv.HasMode(server.ModeWeb) || !srv.HasMode(server.ModeMCP) {
			t.Fatalf("expected all modes enabled by default, got %v", srv.Modes())
		}
		assertHealthzModes(t, srv, []server.Mode{server.ModeAPI, server.ModeWeb, server.ModeMCP})
		assertStatus(t, srv, http.MethodGet, "/api/v1/status", http.StatusOK)
		assertStatus(t, srv, http.MethodGet, "/", http.StatusOK)
		assertStatus(t, srv, http.MethodGet, "/.well-known/oauth-protected-resource/mcp", http.StatusOK)
	})

	t.Run("mode_api_only", func(t *testing.T) {
		srv, err := server.New(newFullSurfaceConfig(t), server.WithModes(server.ModeAPI))
		if err != nil {
			t.Fatalf("server.New: %v", err)
		}
		if !srv.HasMode(server.ModeAPI) || srv.HasMode(server.ModeWeb) || srv.HasMode(server.ModeMCP) || srv.HasMode(server.ModeAll) {
			t.Fatalf("unexpected HasMode state: %v", srv.Modes())
		}
		assertHealthzModes(t, srv, []server.Mode{server.ModeAPI})
		assertStatus(t, srv, http.MethodGet, "/api/v1/status", http.StatusOK)
		assertStatus(t, srv, http.MethodGet, "/", http.StatusNotFound)
		assertStatus(t, srv, http.MethodGet, "/assets/app.deadbeef.js", http.StatusNotFound)
		assertStatus(t, srv, http.MethodPost, "/mcp", http.StatusNotFound)
		assertStatus(t, srv, http.MethodGet, "/.well-known/oauth-protected-resource/mcp", http.StatusNotFound)
	})

	t.Run("mode_web_only", func(t *testing.T) {
		srv, err := server.New(newFullSurfaceConfig(t), server.WithModes(server.ModeWeb))
		if err != nil {
			t.Fatalf("server.New: %v", err)
		}
		if srv.HasMode(server.ModeAPI) || !srv.HasMode(server.ModeWeb) || srv.HasMode(server.ModeMCP) {
			t.Fatalf("unexpected HasMode state: %v", srv.Modes())
		}
		assertHealthzModes(t, srv, []server.Mode{server.ModeWeb})
		assertStatus(t, srv, http.MethodGet, "/", http.StatusOK)
		assertStatus(t, srv, http.MethodGet, "/dashboard", http.StatusOK)
		assertStatus(t, srv, http.MethodGet, "/api/v1/status", http.StatusNotFound)
		assertStatus(t, srv, http.MethodGet, "/api/v1/tools", http.StatusNotFound)
		assertStatus(t, srv, http.MethodPost, "/mcp", http.StatusNotFound)
	})

	t.Run("mode_mcp_only", func(t *testing.T) {
		srv, err := server.New(newFullSurfaceConfig(t), server.WithModes(server.ModeMCP))
		if err != nil {
			t.Fatalf("server.New: %v", err)
		}
		if srv.HasMode(server.ModeAPI) || srv.HasMode(server.ModeWeb) || !srv.HasMode(server.ModeMCP) {
			t.Fatalf("unexpected HasMode state: %v", srv.Modes())
		}
		assertHealthzModes(t, srv, []server.Mode{server.ModeMCP})
		assertStatus(t, srv, http.MethodGet, "/.well-known/oauth-protected-resource/mcp", http.StatusOK)
		assertStatus(t, srv, http.MethodGet, "/api/v1/status", http.StatusNotFound)
		assertStatus(t, srv, http.MethodGet, "/", http.StatusNotFound)
	})

	t.Run("mode_api_and_mcp", func(t *testing.T) {
		modes, err := server.ParseModes("api,mcp")
		if err != nil {
			t.Fatalf("ParseModes: %v", err)
		}
		srv, err := server.New(newFullSurfaceConfig(t), server.WithModes(modes...))
		if err != nil {
			t.Fatalf("server.New: %v", err)
		}
		if !srv.HasMode(server.ModeAPI) || srv.HasMode(server.ModeWeb) || !srv.HasMode(server.ModeMCP) {
			t.Fatalf("unexpected HasMode state: %v", srv.Modes())
		}
		assertHealthzModes(t, srv, []server.Mode{server.ModeAPI, server.ModeMCP})
		assertStatus(t, srv, http.MethodGet, "/api/v1/status", http.StatusOK)
		assertStatus(t, srv, http.MethodGet, "/.well-known/oauth-protected-resource/mcp", http.StatusOK)
		assertStatus(t, srv, http.MethodGet, "/", http.StatusNotFound)
	})

	t.Run("mode_all_explicit", func(t *testing.T) {
		srv, err := server.New(newFullSurfaceConfig(t), server.WithModes(server.ModeAll))
		if err != nil {
			t.Fatalf("server.New: %v", err)
		}
		if !srv.HasMode(server.ModeAll) {
			t.Fatalf("expected HasMode(ModeAll)=true")
		}
		assertHealthzModes(t, srv, []server.Mode{server.ModeAPI, server.ModeWeb, server.ModeMCP})
		assertStatus(t, srv, http.MethodGet, "/api/v1/status", http.StatusOK)
		assertStatus(t, srv, http.MethodGet, "/", http.StatusOK)
		assertStatus(t, srv, http.MethodGet, "/.well-known/oauth-protected-resource/mcp", http.StatusOK)
	})

	t.Run("invalid_mode_rejected", func(t *testing.T) {
		if _, err := server.New(newFullSurfaceConfig(t), server.WithModes(server.Mode("bogus"))); err == nil {
			t.Fatalf("expected error for unknown mode")
		}
	})
}

func assertHealthzModes(t *testing.T, srv *server.Server, want []server.Mode) {
	t.Helper()
	rec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "http://127.0.0.1:8080/healthz", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 for /healthz, got %d: %s", rec.Code, rec.Body.String())
	}
	var health server.HealthResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &health); err != nil {
		t.Fatalf("decode /healthz: %v", err)
	}
	if !health.OK || health.Status != "ok" {
		t.Fatalf("unexpected /healthz status: %+v", health)
	}
	if len(health.Modes) != len(want) {
		t.Fatalf("healthz modes = %v, want %v", health.Modes, want)
	}
	for i := range want {
		if health.Modes[i] != want[i] {
			t.Fatalf("healthz modes[%d] = %q, want %q", i, health.Modes[i], want[i])
		}
	}
}

func assertStatus(t *testing.T, srv *server.Server, method, path string, want int) {
	t.Helper()
	rec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, httptest.NewRequest(method, "http://127.0.0.1:8080"+path, nil))
	if rec.Code != want {
		t.Fatalf("%s %s: got status %d, want %d (body: %s)", method, path, rec.Code, want, rec.Body.String())
	}
}
