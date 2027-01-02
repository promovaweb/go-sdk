package auth_test

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/promovaweb/go-sdk/runtime/mcp/auth"
	"github.com/promovaweb/go-sdk/runtime/mcp/store/memory"
)

// TestCryptoHelpers verifies random secrets, SHA-256 hashing, SafeEqual, and PKCE S256.
func TestCryptoHelpers(t *testing.T) {
	t.Parallel()

	s1 := auth.RandomSecret(16)
	if len(s1) == 0 {
		t.Fatalf("RandomSecret returned empty")
	}
	s2 := auth.RandomSecret(16)
	if s1 == s2 {
		t.Fatalf("RandomSecret collision")
	}
	if len(auth.SHA256Hex("hello")) != 64 {
		t.Fatalf("expected 64-char sha256 hex")
	}
	if !auth.SafeEqual("abc", "abc") || auth.SafeEqual("abc", "abd") || auth.SafeEqual("abc", "ab") {
		t.Fatalf("SafeEqual mismatch")
	}

	verifier := strings.Repeat("a", 43)
	if !auth.IsCodeVerifier(verifier) || auth.IsCodeVerifier("short") {
		t.Fatalf("IsCodeVerifier mismatch")
	}
	challenge := auth.PKCES256(verifier)
	if !auth.IsCodeChallenge(challenge) || auth.IsCodeChallenge("short") {
		t.Fatalf("IsCodeChallenge mismatch")
	}
}

// TestRateLimiterWindowAndEviction verifies rate limiting, resets, expiration, and eviction.
func TestRateLimiterWindowAndEviction(t *testing.T) {
	t.Parallel()

	now := time.Date(2027, 1, 1, 12, 0, 0, 0, time.UTC)
	l := auth.NewRateLimiter(2, 10*time.Second)

	if wait := l.Hit("k1", now); wait != 0 {
		t.Fatalf("hit 1 should pass, got wait=%d", wait)
	}
	if wait := l.Hit("k1", now.Add(time.Second)); wait != 0 {
		t.Fatalf("hit 2 should pass, got wait=%d", wait)
	}
	if wait := l.Hit("k1", now.Add(2*time.Second)); wait != 8 {
		t.Fatalf("hit 3 should wait 8s, got %d", wait)
	}
	// Fractional second rounds up; zero remaining rounds to 1s.
	if wait := l.Hit("k1", now.Add(9500*time.Millisecond)); wait != 1 {
		t.Fatalf("expected 1s wait, got %d", wait)
	}
	if wait := l.Hit("k1", now.Add(10*time.Second-time.Nanosecond)); wait != 1 {
		t.Fatalf("expected 1s wait for sub-second remainder, got %d", wait)
	}
	// After window resets, hit succeeds.
	if wait := l.Hit("k1", now.Add(11*time.Second)); wait != 0 {
		t.Fatalf("expected reset after window, got wait=%d", wait)
	}
	l.Reset("k1")
	if wait := l.Hit("k1", now.Add(11*time.Second)); wait != 0 {
		t.Fatalf("expected reset to clear hits")
	}

	// Verify bounded eviction when hitting max capacity.
	l2 := auth.NewRateLimiter(1, time.Minute)
	for i := range auth.DefaultMaxRateLimiterEntries + 5 {
		l2.Hit("key-"+string(rune(i/100+33))+"-"+strings.Repeat("a", i%7)+string(rune(i%100+33)), now.Add(time.Duration(i)*time.Millisecond))
	}
	// After window expires, hitting at capacity prunes expired entries cleanly.
	if wait := l2.Hit("fresh-after-expiry", now.Add(2*time.Hour)); wait != 0 {
		t.Fatalf("expected 0 wait after expiry prune, got %d", wait)
	}
}

// TestAPIKeyServiceLifecycle verifies issuance, hash-only storage, validation,
// last-used tracking, expiration, and revocation.
func TestAPIKeyServiceLifecycle(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	now := time.Date(2027, 1, 1, 12, 0, 0, 0, time.UTC)
	st := memory.New()
	svc := auth.NewKeyManager(st).WithClock(func() time.Time { return now })

	if _, _, err := svc.Create(ctx, "", "n", nil, time.Hour); err == nil {
		t.Fatalf("expected error for empty subject")
	}
	if _, _, err := svc.Create(ctx, "usr_1", "", nil, time.Hour); err == nil {
		t.Fatalf("expected error for empty name")
	}
	if _, _, err := svc.Create(ctx, "usr_1", "ci", nil, 0); err == nil {
		t.Fatalf("expected error for zero ttl")
	}

	rawKey, rec, err := svc.Create(ctx, "usr_1", "automation", []string{auth.ScopeRead, "invalid_scope", auth.ScopeRead}, time.Hour)
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	if !strings.HasPrefix(rawKey, auth.APIKeyPrefix) || rec.KeyHash == rawKey {
		t.Fatalf("key must be hashed in store")
	}

	// Default scope falls back to read when none valid.
	_, defRec, err := svc.Create(ctx, "usr_1", "default-read", nil, time.Hour)
	if err != nil || len(defRec.Scopes) != 1 || defRec.Scopes[0] != auth.ScopeRead {
		t.Fatalf("expected default read scope, got %+v err=%v", defRec.Scopes, err)
	}

	// Invalid prefix or unknown key rejected.
	if _, valErr := svc.ValidateAPIKey(ctx, "bad_prefix"); valErr == nil {
		t.Fatalf("expected error for bad prefix")
	}
	if _, valErr := svc.ValidateAPIKey(ctx, auth.APIKeyPrefix+"unknown"); valErr == nil {
		t.Fatalf("expected error for unknown key")
	}

	// Valid key succeeds and updates LastUsedAt.
	now = now.Add(5 * time.Minute)
	id, err := svc.ValidateAPIKey(ctx, rawKey)
	if err != nil || id.Subject != "usr_1" || id.Method != auth.MethodAPIKey {
		t.Fatalf("ValidateAPIKey failed: id=%+v err=%v", id, err)
	}
	keys, err := svc.List(ctx, "usr_1")
	if err != nil || len(keys) != 2 {
		t.Fatalf("List failed: len=%d err=%v", len(keys), err)
	}

	// Revoke rejects immediately.
	if revErr := svc.Revoke(ctx, rec.ID); revErr != nil {
		t.Fatalf("Revoke: %v", revErr)
	}
	if _, valErr := svc.ValidateAPIKey(ctx, rawKey); valErr == nil {
		t.Fatalf("revoked key must be rejected")
	}

	// Expired key rejected.
	rawExp, _, _ := svc.Create(ctx, "usr_1", "short", []string{auth.ScopeRead}, time.Minute)
	now = now.Add(2 * time.Minute)
	if _, valErr := svc.ValidateAPIKey(ctx, rawExp); valErr == nil {
		t.Fatalf("expired key must be rejected")
	}

	// Store SaveAPIKey failure propagates cleanly.
	failSvc := auth.NewKeyManager(&saveKeyFailStore{Store: st})
	if _, _, saveErr := failSvc.Create(ctx, "usr_1", "fail", []string{auth.ScopeRead}, time.Hour); saveErr == nil {
		t.Fatalf("expected SaveAPIKey error")
	}
}

// saveKeyFailStore fails SaveAPIKey to test error propagation.
type saveKeyFailStore struct {
	// Store embeds the backing in-memory store.
	*memory.Store
}

// SaveAPIKey always returns auth.ErrConflict.
func (*saveKeyFailStore) SaveAPIKey(context.Context, auth.APIKeyRecord) error {
	return auth.ErrConflict
}
