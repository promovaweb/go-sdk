package memory_test

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/promovaweb/go-sdk/runtime/mcp/auth"
	"github.com/promovaweb/go-sdk/runtime/mcp/store/memory"
)

// TestMemoryStoreFullContract exercises every auth.Store method, concurrent
// single-use code exchange with replay grant revocation, concurrent refresh
// rotation with reuse revocation, scope narrowing, max lifetime, and user revocation.
func TestMemoryStoreFullContract(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	now := time.Date(2027, 1, 1, 12, 0, 0, 0, time.UTC)
	st := memory.New()

	// Users, password update, disable.
	if _, err := st.GetUser(ctx, "alice"); !errors.Is(err, auth.ErrNotFound) {
		t.Fatalf("expected ErrNotFound, got %v", err)
	}
	if err := st.UpdateUserPassword(ctx, "missing", "h"); !errors.Is(err, auth.ErrNotFound) {
		t.Fatalf("expected ErrNotFound")
	}
	if err := st.SetUserDisabled(ctx, "missing", true); !errors.Is(err, auth.ErrNotFound) {
		t.Fatalf("expected ErrNotFound")
	}
	if err := st.SaveUser(ctx, auth.UserRecord{Subject: "s1", Username: "Alice", PasswordHash: "h", CreatedAt: now}); err != nil {
		t.Fatalf("SaveUser: %v", err)
	}
	if err := st.SaveUser(ctx, auth.UserRecord{Subject: "s2", Username: "alice", PasswordHash: "h", CreatedAt: now}); !errors.Is(err, auth.ErrConflict) {
		t.Fatalf("expected ErrConflict, got %v", err)
	}
	if err := st.UpdateUserPassword(ctx, "alice", "h2"); err != nil {
		t.Fatalf("UpdateUserPassword: %v", err)
	}
	if err := st.SetUserDisabled(ctx, "alice", true); err != nil {
		t.Fatalf("SetUserDisabled: %v", err)
	}
	if u, err := st.GetUser(ctx, "ALICE"); err != nil || u.Subject != "s1" || u.PasswordHash != "h2" || !u.Disabled {
		t.Fatalf("GetUser: %+v err=%v", u, err)
	}
	if n, err := st.CountUsers(ctx); err != nil || n != 1 {
		t.Fatalf("CountUsers: %d err=%v", n, err)
	}

	// Browser sessions & RevokeUserSessions.
	if _, err := st.GetSessionByHash(ctx, "missing"); !errors.Is(err, auth.ErrNotFound) {
		t.Fatalf("expected ErrNotFound")
	}
	_ = st.SaveSession(ctx, auth.BrowserSessionRecord{TokenHash: "sh1", Subject: "s1", Username: "alice", ExpiresAt: now.Add(time.Hour)})
	_ = st.SaveSession(ctx, auth.BrowserSessionRecord{TokenHash: "sh2", Subject: "s1", Username: "alice", ExpiresAt: now.Add(time.Hour)})
	if sess, err := st.GetSessionByHash(ctx, "sh1"); err != nil || sess.Subject != "s1" {
		t.Fatalf("GetSessionByHash: %+v err=%v", sess, err)
	}
	_ = st.DeleteSession(ctx, "sh1")
	_ = st.RevokeUserSessions(ctx, "s1")
	if _, err := st.GetSessionByHash(ctx, "sh2"); !errors.Is(err, auth.ErrNotFound) {
		t.Fatalf("expected revoked session")
	}

	// Clients, TouchClientLastUsed, CountDynamicClients, PruneUnusedDynamicClients.
	if _, err := st.GetClient(ctx, "c1"); !errors.Is(err, auth.ErrNotFound) {
		t.Fatalf("expected ErrNotFound")
	}
	if err := st.TouchClientLastUsed(ctx, "missing", now); !errors.Is(err, auth.ErrNotFound) {
		t.Fatalf("expected ErrNotFound")
	}
	_ = st.SaveClient(ctx, auth.ClientRecord{ClientID: "c1", Name: "Client 1", RedirectURIs: []string{"https://example.com/cb"}, Dynamic: true, CreatedAt: now.Add(-48 * time.Hour)})
	_ = st.SaveClient(ctx, auth.ClientRecord{ClientID: "c2", Name: "Client 2", RedirectURIs: []string{"https://example.com/cb"}, Dynamic: true, CreatedAt: now.Add(-48 * time.Hour)})
	_ = st.TouchClientLastUsed(ctx, "c1", now)
	_ = st.PruneUnusedDynamicClients(ctx, now.Add(-24*time.Hour))
	if cnt, _ := st.CountDynamicClients(ctx); cnt != 1 {
		t.Fatalf("expected 1 remaining dynamic client after prune, got %d", cnt)
	}
	if c, err := st.GetClient(ctx, "c1"); err != nil || c.Name != "Client 1" {
		t.Fatalf("GetClient: %+v err=%v", c, err)
	}

	// Concurrent single-use auth code consumption + code replay revokes derived grants!
	if _, err := st.ConsumeAuthCode(ctx, "missing", now); !errors.Is(err, auth.ErrNotFound) {
		t.Fatalf("expected ErrNotFound")
	}
	_ = st.SaveAuthCode(ctx, auth.CodeRecord{CodeHash: "ch_exp", ClientID: "c1", Subject: "s1", ExpiresAt: now.Add(-time.Second)})
	if _, err := st.ConsumeAuthCode(ctx, "ch_exp", now); !errors.Is(err, auth.ErrUnauthorized) {
		t.Fatalf("expected expired code to fail")
	}
	_ = st.SaveAuthCode(ctx, auth.CodeRecord{CodeHash: "ch1", ClientID: "c1", Subject: "s1", ExpiresAt: now.Add(time.Minute)})
	var wg sync.WaitGroup
	wins := 0
	var mu sync.Mutex
	for range 8 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if _, err := st.ConsumeAuthCode(ctx, "ch1", now); err == nil {
				mu.Lock()
				wins++
				mu.Unlock()
			}
		}()
	}
	wg.Wait()
	if wins != 1 {
		t.Fatalf("expected exactly 1 code exchange winner, got %d", wins)
	}
	// Because ch1 was concurrently replayed, SaveGrant rejects any late grant for ch1.
	if err := st.SaveGrant(ctx, auth.GrantRecord{
		ID: "g_from_ch1", AuthCodeHash: "ch1", Subject: "s1", ClientID: "c1", Resource: "https://mcp.example/mcp",
		Scopes: []string{auth.ScopeRead}, AccessTokenHash: "a_ch1", RefreshTokenHash: "r_ch1",
		AccessExpiresAt: now.Add(time.Hour), RefreshExpiresAt: now.Add(24 * time.Hour),
	}); !errors.Is(err, auth.ErrForbidden) {
		t.Fatalf("expected ErrForbidden for grant from concurrently replayed code, got %v", err)
	}
	// Clean single exchange followed by later replay revokes the issued grant.
	_ = st.SaveAuthCode(ctx, auth.CodeRecord{CodeHash: "ch2", ClientID: "c1", Subject: "s1", Scopes: []string{auth.ScopeRead}, ExpiresAt: now.Add(time.Minute)})
	if _, err := st.ConsumeAuthCode(ctx, "ch2", now); err != nil {
		t.Fatalf("ConsumeAuthCode ch2: %v", err)
	}
	if err := st.SaveGrant(ctx, auth.GrantRecord{
		ID: "g_from_ch2", AuthCodeHash: "ch2", Subject: "s1", ClientID: "c1", Resource: "https://mcp.example/mcp",
		Scopes: []string{auth.ScopeRead}, AccessTokenHash: "a_ch2", RefreshTokenHash: "r_ch2",
		AccessExpiresAt: now.Add(time.Hour), RefreshExpiresAt: now.Add(24 * time.Hour),
	}); err != nil {
		t.Fatalf("SaveGrant ch2: %v", err)
	}
	if _, err := st.ConsumeAuthCode(ctx, "ch2", now); !errors.Is(err, auth.ErrUnauthorized) {
		t.Fatalf("expected code replay error")
	}
	if g, _ := st.GetGrantByAccessHash(ctx, "a_ch2"); g.RevokedAt.IsZero() {
		t.Fatalf("expected grant derived from replayed code to be revoked")
	}

	// Grants, concurrent refresh rotation, wrong client/resource, scope narrowing, max lifetime, reuse revocation.
	if _, err := st.GetGrantByAccessHash(ctx, "missing"); !errors.Is(err, auth.ErrNotFound) {
		t.Fatalf("expected ErrNotFound")
	}
	if _, err := st.GetGrantByRefreshHash(ctx, "missing"); !errors.Is(err, auth.ErrNotFound) {
		t.Fatalf("expected ErrNotFound")
	}
	if _, _, err := st.RotateGrant(ctx, auth.RotateParams{OldRefreshHash: "missing", ClientID: "c1", Now: now}); !errors.Is(err, auth.ErrNotFound) {
		t.Fatalf("expected ErrNotFound")
	}
	if err := st.RevokeGrant(ctx, "missing", now); !errors.Is(err, auth.ErrNotFound) {
		t.Fatalf("expected ErrNotFound")
	}

	_ = st.SaveGrant(ctx, auth.GrantRecord{
		ID: "g1", Subject: "s1", ClientID: "c1", Resource: "https://mcp.example/mcp",
		Scopes: []string{auth.ScopeRead, auth.ScopeWrite}, AccessTokenHash: "a1", RefreshTokenHash: "r1",
		AccessExpiresAt: now.Add(time.Hour), RefreshExpiresAt: now.Add(24 * time.Hour),
		MaxExpiresAt: now.Add(48 * time.Hour),
	})
	if g, err := st.GetGrantByRefreshHash(ctx, "r1"); err != nil || g.ID != "g1" {
		t.Fatalf("GetGrantByRefreshHash: %+v err=%v", g, err)
	}
	// Wrong client, wrong resource, and scope escalation fail WITHOUT rotating r1.
	if _, _, err := st.RotateGrant(ctx, auth.RotateParams{OldRefreshHash: "r1", ClientID: "other", Now: now}); !errors.Is(err, auth.ErrUnauthorized) {
		t.Fatalf("wrong client must fail")
	}
	if _, _, err := st.RotateGrant(ctx, auth.RotateParams{OldRefreshHash: "r1", ClientID: "c1", Resource: "https://evil/mcp", Now: now}); !errors.Is(err, auth.ErrUnauthorized) {
		t.Fatalf("wrong resource must fail")
	}
	if _, _, err := st.RotateGrant(ctx, auth.RotateParams{OldRefreshHash: "r1", ClientID: "c1", RequestedScopes: []string{auth.ScopeDelete}, Now: now}); !errors.Is(err, auth.ErrForbidden) {
		t.Fatalf("scope escalation must return ErrForbidden")
	}
	// Concurrent refresh rotation on r1: exactly 1 succeeds, others see reuse!
	rotWins := 0
	for i := range 6 {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			g, _, err := st.RotateGrant(ctx, auth.RotateParams{
				OldRefreshHash: "r1", ClientID: "c1", Resource: "https://mcp.example/mcp",
				RequestedScopes:  []string{auth.ScopeRead},
				NewAccessHash:    "a2-" + string(rune('a'+idx)),
				NewRefreshHash:   "r2-" + string(rune('a'+idx)),
				AccessExpiresAt:  now.Add(time.Hour),
				RefreshExpiresAt: now.Add(72 * time.Hour), // clamped to MaxExpiresAt (48h)
				Now:              now,
			})
			if err == nil {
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
		t.Fatalf("expected exactly 1 concurrent refresh winner, got %d", rotWins)
	}

	// Past MaxExpiresAt rejects refresh.
	_ = st.SaveGrant(ctx, auth.GrantRecord{
		ID: "g_max", Subject: "s1", ClientID: "c1", Resource: "https://mcp.example/mcp",
		Scopes: []string{auth.ScopeRead}, AccessTokenHash: "a_max", RefreshTokenHash: "r_max",
		AccessExpiresAt: now.Add(time.Hour), RefreshExpiresAt: now.Add(10 * time.Hour),
		MaxExpiresAt: now.Add(-time.Second),
	})
	if _, _, err := st.RotateGrant(ctx, auth.RotateParams{OldRefreshHash: "r_max", ClientID: "c1", Now: now}); !errors.Is(err, auth.ErrUnauthorized) {
		t.Fatalf("expected past MaxExpiresAt to fail")
	}

	// RevokeGrant & RevokeUserGrants.
	_ = st.SaveGrant(ctx, auth.GrantRecord{
		ID: "g_usr", Subject: "s1", ClientID: "c1", Resource: "https://mcp.example/mcp",
		Scopes: []string{auth.ScopeRead}, AccessTokenHash: "a_usr", RefreshTokenHash: "r_usr",
		AccessExpiresAt: now.Add(time.Hour), RefreshExpiresAt: now.Add(24 * time.Hour),
	})
	_ = st.RevokeUserGrants(ctx, "s1", now)
	if _, _, err := st.RotateGrant(ctx, auth.RotateParams{OldRefreshHash: "r_usr", ClientID: "c1", Now: now}); !errors.Is(err, auth.ErrUnauthorized) {
		t.Fatalf("expected revoked user grant to fail")
	}
	if err := st.RevokeGrant(ctx, "g1", now); err != nil {
		t.Fatalf("RevokeGrant: %v", err)
	}

	// API keys and accounts.
	if _, err := st.GetAPIKeyByHash(ctx, "missing"); !errors.Is(err, auth.ErrNotFound) {
		t.Fatalf("expected ErrNotFound")
	}
	if err := st.TouchAPIKeyLastUsed(ctx, "missing", now); !errors.Is(err, auth.ErrNotFound) {
		t.Fatalf("expected ErrNotFound")
	}
	if err := st.RevokeAPIKey(ctx, "missing", now); !errors.Is(err, auth.ErrNotFound) {
		t.Fatalf("expected ErrNotFound")
	}
	_ = st.SaveAPIKey(ctx, auth.APIKeyRecord{ID: "k2", Subject: "s1", Name: "b", KeyHash: "kh2", Scopes: []string{auth.ScopeRead}, ExpiresAt: now.Add(time.Hour)})
	_ = st.SaveAPIKey(ctx, auth.APIKeyRecord{ID: "k1", Subject: "s1", Name: "a", KeyHash: "kh1", Scopes: []string{auth.ScopeRead}, ExpiresAt: now.Add(time.Hour)})
	if keys, err := st.ListAPIKeys(ctx, "s1"); err != nil || len(keys) != 2 || keys[0].ID != "k1" {
		t.Fatalf("ListAPIKeys: %+v err=%v", keys, err)
	}
	_ = st.TouchAPIKeyLastUsed(ctx, "k1", now)
	_ = st.RevokeAPIKey(ctx, "k1", now)

	_ = st.SaveAccount(ctx, auth.AccountRecord{Subject: "s1", Module: "crm", Alias: "support", EncryptedPayload: []byte("enc")})
	_ = st.SaveAccount(ctx, auth.AccountRecord{Subject: "s1", Module: "crm", Alias: "sales", EncryptedPayload: []byte("enc")})
	if aliases, err := st.ListAccounts(ctx, "s1", "crm"); err != nil || len(aliases) != 2 || aliases[0] != "sales" {
		t.Fatalf("ListAccounts: %v err=%v", aliases, err)
	}
}
