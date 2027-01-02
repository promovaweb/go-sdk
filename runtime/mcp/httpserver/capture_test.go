package httpserver

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/promovaweb/go-sdk/runtime/mcp/auth"
)

// TestInternalHTTPServerSessionAndAuthEdgeCases covers multiple Authorization
// headers, session table capacity eviction, and sessionCaptureWriter.Unwrap.
func TestInternalHTTPServerSessionAndAuthEdgeCases(t *testing.T) {
	t.Parallel()

	now := time.Date(2027, 1, 1, 12, 0, 0, 0, time.UTC)
	h := &Handler{
		maxSessions:    2,
		sessionTimeout: 10 * time.Minute,
		now:            func() time.Time { return now },
		sessions:       make(map[string]sessionBinding),
	}

	// Multiple Authorization headers must be rejected with hadCredential=true, ok=false.
	req := httptest.NewRequestWithContext(context.Background(), http.MethodPost, "https://mcp.example/mcp", nil)
	req.Header.Add("Authorization", "Bearer tok1")
	req.Header.Add("Authorization", "Bearer tok2")
	_, hadCred, ok := h.authenticateRequest(req)
	if !hadCred || ok {
		t.Fatalf("expected hadCredential=true, ok=false for multiple Authorization headers")
	}

	// Bind 3 sessions when maxSessions=2 triggers evictOldestSessionLocked.
	id := auth.Identity{Subject: "u1", ClientID: "c1", Method: auth.MethodOAuth}
	h.bindSession("s1", id)
	now = now.Add(time.Second)
	h.bindSession("s2", id)
	now = now.Add(time.Second)
	h.bindSession("s3", id)
	if len(h.sessions) != 2 {
		t.Fatalf("expected 2 sessions after eviction, got %d", len(h.sessions))
	}
	if _, exists := h.sessions["s1"]; exists {
		t.Fatalf("expected oldest session s1 to be evicted")
	}
	// Unknown session passes ownership check so StreamableHTTPHandler returns its standard 404.
	if !h.checkSessionOwnership("unknown-session-id", id) {
		t.Fatalf("expected unknown session to pass ownership check")
	}

	// sessionCaptureWriter.Unwrap returns the underlying ResponseWriter.
	rec := httptest.NewRecorder()
	cw := &sessionCaptureWriter{ResponseWriter: rec}
	if cw.Unwrap() != rec {
		t.Fatalf("expected Unwrap to return underlying ResponseWriter")
	}

	// tokenInfoFromIdentityCtx refuses requests missing auth.Identity in ctx.
	if _, err := tokenInfoFromIdentityCtx(context.Background(), "tok", nil); err == nil {
		t.Fatalf("expected ErrInvalidToken when auth.Identity is absent from context")
	}
}
