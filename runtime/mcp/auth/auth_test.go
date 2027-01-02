package auth_test

import (
	"context"
	"testing"
	"time"

	"github.com/promovaweb/go-sdk/runtime/mcp/auth"
)

// TestIdentityScopeAndExpiration verifies scope lookup and expiration checks.
func TestIdentityScopeAndExpiration(t *testing.T) {
	t.Parallel()

	now := time.Date(2027, 1, 1, 12, 0, 0, 0, time.UTC)
	id := auth.Identity{
		Subject:  "user-1",
		ClientID: "client-1",
		Method:   auth.MethodOAuth,
		Scopes:   []string{auth.ScopeRead, auth.ScopeWrite},
	}

	if !id.HasScope(auth.ScopeRead) || !id.HasScope(auth.ScopeWrite) {
		t.Fatalf("expected read and write scopes to match")
	}
	if id.HasScope(auth.ScopeDelete) {
		t.Fatalf("did not expect delete scope")
	}
	if id.Expired(now) {
		t.Fatalf("zero ExpiresAt should not be expired")
	}

	id.ExpiresAt = now.Add(time.Minute)
	if id.Expired(now) {
		t.Fatalf("future ExpiresAt should not be expired")
	}
	if !id.Expired(now.Add(time.Minute)) {
		t.Fatalf("equal ExpiresAt should be expired")
	}
	if !id.Expired(now.Add(2 * time.Minute)) {
		t.Fatalf("past ExpiresAt should be expired")
	}
}

// TestIdentityContext verifies storing and extracting Identity from context.
func TestIdentityContext(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	if _, ok := auth.IdentityFromContext(ctx); ok {
		t.Fatalf("expected missing identity on empty context")
	}

	want := auth.Identity{
		Subject:  "usr_42",
		ClientID: "cli_1",
		Method:   auth.MethodAPIKey,
		Scopes:   []string{auth.ScopeRead},
	}
	ctx = auth.ContextWithIdentity(ctx, want)
	got, ok := auth.IdentityFromContext(ctx)
	if !ok {
		t.Fatalf("expected identity on derived context")
	}
	if got.Subject != want.Subject || got.ClientID != want.ClientID || got.Method != want.Method {
		t.Fatalf("got identity %+v, want %+v", got, want)
	}
}
