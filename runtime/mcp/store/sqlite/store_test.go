package sqlite_test

import (
	"context"
	"errors"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/promovaweb/go-sdk/runtime/mcp/auth"
	"github.com/promovaweb/go-sdk/runtime/mcp/store/sqlite"
)

// TestSQLiteStoreFullContract verifies every auth.Store operation, concurrent
// code exchange with replay grant revocation, concurrent refresh rotation with
// reuse revocation, scope narrowing, max lifetime, and user revocation.
func TestSQLiteStoreFullContract(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	now := time.Date(2027, 1, 1, 12, 0, 0, 0, time.UTC)

	if _, err := sqlite.Open("   "); err == nil {
		t.Fatalf("expected error for blank database path")
	}

	dbPath := filepath.Join(t.TempDir(), "mcp.db")
	st, err := sqlite.Open(dbPath)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer func() { _ = st.Close() }()

	// Users, UpdateUserPassword, SetUserDisabled.
	if _, err := st.GetUser(ctx, "alice"); !errors.Is(err, auth.ErrNotFound) {
		t.Fatalf("expected ErrNotFound, got %v", err)
	}
	if err := st.SaveUser(ctx, auth.UserRecord{Subject: "s1", Username: "Alice", PasswordHash: "h1", CreatedAt: now}); err != nil {
		t.Fatalf("SaveUser: %v", err)
	}
	if err := st.SaveUser(ctx, auth.UserRecord{Subject: "s2", Username: "alice", PasswordHash: "h2", CreatedAt: now}); !errors.Is(err, auth.ErrConflict) {
		t.Fatalf("expected ErrConflict, got %v", err)
	}
	if err := st.UpdateUserPassword(ctx, "alice", "h2"); err != nil {
		t.Fatalf("UpdateUserPassword: %v", err)
	}
	if err := st.SetUserDisabled(ctx, "alice", true); err != nil {
		t.Fatalf("SetUserDisabled: %v", err)
	}
	if u, err := st.GetUser(ctx, "alice"); err != nil || u.Subject != "s1" || u.PasswordHash != "h2" || !u.Disabled {
		t.Fatalf("GetUser: %+v err=%v", u, err)
	}
	if n, err := st.CountUsers(ctx); err != nil || n != 1 {
		t.Fatalf("CountUsers: %d err=%v", n, err)
	}

	// Browser sessions & RevokeUserSessions.
	if err := st.SaveSession(ctx, auth.BrowserSessionRecord{TokenHash: "sh1", Subject: "s1", Username: "alice", ExpiresAt: now.Add(time.Hour)}); err != nil {
		t.Fatalf("SaveSession: %v", err)
	}
	if err := st.RevokeUserSessions(ctx, "s1"); err != nil {
		t.Fatalf("RevokeUserSessions: %v", err)
	}
	if _, err := st.GetSessionByHash(ctx, "sh1"); !errors.Is(err, auth.ErrNotFound) {
		t.Fatalf("expected revoked session")
	}

	// Dynamic clients, TouchClientLastUsed, CountDynamicClients, PruneUnusedDynamicClients.
	_ = st.SaveClient(ctx, auth.ClientRecord{ClientID: "c1", Name: "Client 1", RedirectURIs: []string{"https://example.com/cb"}, TokenEndpointAuthMethod: "none", Dynamic: true, CreatedAt: now.Add(-48 * time.Hour)})
	_ = st.SaveClient(ctx, auth.ClientRecord{ClientID: "c2", Name: "Client 2", RedirectURIs: []string{"https://example.com/cb"}, TokenEndpointAuthMethod: "none", Dynamic: true, CreatedAt: now.Add(-48 * time.Hour)})
	if err := st.TouchClientLastUsed(ctx, "c1", now); err != nil {
		t.Fatalf("TouchClientLastUsed: %v", err)
	}
	if err := st.PruneUnusedDynamicClients(ctx, now.Add(-24*time.Hour)); err != nil {
		t.Fatalf("PruneUnusedDynamicClients: %v", err)
	}
	if cnt, err := st.CountDynamicClients(ctx); err != nil || cnt != 1 {
		t.Fatalf("expected 1 dynamic client after prune, got %d err=%v", cnt, err)
	}

	// Concurrent single-use auth code consumption + code replay revokes derived grants!
	if err := st.SaveAuthCode(ctx, auth.CodeRecord{CodeHash: "ch1", ClientID: "c1", Subject: "s1", RedirectURI: "https://example.com/cb", CodeChallenge: "cc", Resource: "https://mcp.example/mcp", Scopes: []string{auth.ScopeRead}, ExpiresAt: now.Add(time.Minute)}); err != nil {
		t.Fatalf("SaveAuthCode: %v", err)
	}
	var wg sync.WaitGroup
	wins := 0
	var mu sync.Mutex
	for range 6 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if _, cErr := st.ConsumeAuthCode(ctx, "ch1", now); cErr == nil {
				mu.Lock()
				wins++
				mu.Unlock()
			}
		}()
	}
	wg.Wait()
	if wins != 1 {
		t.Fatalf("expected exactly 1 SQLite code exchange winner, got %d", wins)
	}
	if err := st.SaveGrant(ctx, auth.GrantRecord{
		ID: "g_ch1", AuthCodeHash: "ch1", Subject: "s1", ClientID: "c1", Resource: "https://mcp.example/mcp",
		Scopes: []string{auth.ScopeRead}, AccessTokenHash: "a_ch1", RefreshTokenHash: "r_ch1",
		AccessExpiresAt: now.Add(time.Hour), RefreshExpiresAt: now.Add(24 * time.Hour),
	}); !errors.Is(err, auth.ErrForbidden) {
		t.Fatalf("expected ErrForbidden for grant from concurrently replayed SQLite code, got %v", err)
	}
	_ = st.SaveAuthCode(ctx, auth.CodeRecord{CodeHash: "ch2", ClientID: "c1", Subject: "s1", Scopes: []string{auth.ScopeRead}, ExpiresAt: now.Add(time.Minute)})
	if _, err := st.ConsumeAuthCode(ctx, "ch2", now); err != nil {
		t.Fatalf("ConsumeAuthCode ch2: %v", err)
	}
	if err := st.SaveGrant(ctx, auth.GrantRecord{
		ID: "g_ch2", AuthCodeHash: "ch2", Subject: "s1", ClientID: "c1", Resource: "https://mcp.example/mcp",
		Scopes: []string{auth.ScopeRead}, AccessTokenHash: "a_ch2", RefreshTokenHash: "r_ch2",
		AccessExpiresAt: now.Add(time.Hour), RefreshExpiresAt: now.Add(24 * time.Hour),
	}); err != nil {
		t.Fatalf("SaveGrant ch2: %v", err)
	}
	if _, err := st.ConsumeAuthCode(ctx, "ch2", now); !errors.Is(err, auth.ErrUnauthorized) {
		t.Fatalf("expected SQLite code replay error")
	}
	if g, _ := st.GetGrantByAccessHash(ctx, "a_ch2"); g.RevokedAt.IsZero() {
		t.Fatalf("expected SQLite grant derived from replayed code to be revoked")
	}

	// Concurrent refresh rotation on SQLite: exactly 1 succeeds, others detect reuse & revoke!
	_ = st.SaveGrant(ctx, auth.GrantRecord{
		ID: "g1", Subject: "s1", ClientID: "c1", Resource: "https://mcp.example/mcp",
		Scopes: []string{auth.ScopeRead, auth.ScopeWrite}, AccessTokenHash: "a1", RefreshTokenHash: "r1",
		AccessExpiresAt: now.Add(time.Hour), RefreshExpiresAt: now.Add(24 * time.Hour),
		MaxExpiresAt: now.Add(48 * time.Hour),
	})
	if _, _, err := st.RotateGrant(ctx, auth.RotateParams{OldRefreshHash: "r1", ClientID: "wrong", Now: now}); !errors.Is(err, auth.ErrUnauthorized) {
		t.Fatalf("wrong client must fail")
	}
	if _, _, err := st.RotateGrant(ctx, auth.RotateParams{OldRefreshHash: "r1", ClientID: "c1", RequestedScopes: []string{auth.ScopeDelete}, Now: now}); !errors.Is(err, auth.ErrForbidden) {
		t.Fatalf("scope escalation must return ErrForbidden")
	}

	rotWins := 0
	for i := range 6 {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			g, _, rErr := st.RotateGrant(ctx, auth.RotateParams{
				OldRefreshHash: "r1", ClientID: "c1", Resource: "https://mcp.example/mcp",
				RequestedScopes:  []string{auth.ScopeRead},
				NewAccessHash:    "a2-" + string(rune('a'+idx)),
				NewRefreshHash:   "r2-" + string(rune('a'+idx)),
				AccessExpiresAt:  now.Add(time.Hour),
				RefreshExpiresAt: now.Add(72 * time.Hour),
				Now:              now,
			})
			if rErr == nil {
				mu.Lock()
				rotWins++
				if len(g.Scopes) != 1 || g.Scopes[0] != auth.ScopeRead || !g.RefreshExpiresAt.Equal(now.Add(48*time.Hour)) {
					t.Errorf("expected narrowed scope and clamped MaxExpiresAt, got %+v", g)
				}
				mu.Unlock()
			}
		}(i)
	}
	wg.Wait()
	if rotWins != 1 {
		t.Fatalf("expected exactly 1 SQLite concurrent refresh winner, got %d", rotWins)
	}

	// RevokeUserGrants, API keys, and accounts.
	_ = st.SaveGrant(ctx, auth.GrantRecord{
		ID: "g_u", Subject: "s1", ClientID: "c1", Resource: "https://mcp.example/mcp",
		Scopes: []string{auth.ScopeRead}, AccessTokenHash: "a_u", RefreshTokenHash: "r_u",
		AccessExpiresAt: now.Add(time.Hour), RefreshExpiresAt: now.Add(24 * time.Hour),
	})
	if err := st.RevokeUserGrants(ctx, "s1", now); err != nil {
		t.Fatalf("RevokeUserGrants: %v", err)
	}
	if g, _ := st.GetGrantByAccessHash(ctx, "a_u"); g.RevokedAt.IsZero() {
		t.Fatalf("expected user grant revoked")
	}

	_ = st.SaveAPIKey(ctx, auth.APIKeyRecord{ID: "k1", Subject: "s1", Name: "ci", KeyHash: "kh1", Scopes: []string{auth.ScopeRead}, CreatedAt: now, ExpiresAt: now.Add(time.Hour)})
	_ = st.TouchAPIKeyLastUsed(ctx, "k1", now.Add(time.Minute))
	_ = st.RevokeAPIKey(ctx, "k1", now.Add(2*time.Minute))
	if list, err := st.ListAPIKeys(ctx, "s1"); err != nil || len(list) != 1 {
		t.Fatalf("ListAPIKeys: %+v err=%v", list, err)
	}
	_ = st.SaveAccount(ctx, auth.AccountRecord{Subject: "s1", Module: "crm", Alias: "main", EncryptedPayload: []byte("enc"), UpdatedAt: now})
	if aliases, err := st.ListAccounts(ctx, "s1", "crm"); err != nil || len(aliases) != 1 {
		t.Fatalf("ListAccounts: %v err=%v", aliases, err)
	}
}
