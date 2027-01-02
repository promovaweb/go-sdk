package memory

import (
	"context"
	"slices"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/promovaweb/go-sdk/runtime/mcp/auth"
)

// storedAuthCode wraps a CodeRecord with single-use and replay tracking flags.
type storedAuthCode struct {
	// record holds the authorization code metadata.
	record auth.CodeRecord
	// used is set to true once the code has been exchanged.
	used bool
	// replayed is set to true when a second exchange attempt is observed.
	replayed bool
}

// Store is a concurrency-safe in-memory implementation of auth.Store.
type Store struct {
	// mu guards all maps.
	mu sync.Mutex
	// users maps normalized usernames to UserRecord.
	users map[string]auth.UserRecord
	// sessions maps token hashes to BrowserSessionRecord.
	sessions map[string]auth.BrowserSessionRecord
	// clients maps client IDs to ClientRecord.
	clients map[string]auth.ClientRecord
	// codes maps code hashes to storedAuthCode.
	codes map[string]storedAuthCode
	// grants maps grant IDs to GrantRecord.
	grants map[string]auth.GrantRecord
	// accessIndex maps active access token hashes to grant IDs.
	accessIndex map[string]string
	// refreshIndex maps active refresh token hashes to grant IDs.
	refreshIndex map[string]string
	// usedRefreshIndex maps previously rotated refresh token hashes to grant IDs for reuse detection.
	usedRefreshIndex map[string]string
	// apiKeys maps key IDs to APIKeyRecord.
	apiKeys map[string]auth.APIKeyRecord
	// apiKeyHashIndex maps key hashes to key IDs.
	apiKeyHashIndex map[string]string
	// accounts maps "subject\x00module\x00alias" to AccountRecord.
	accounts map[string]auth.AccountRecord
}

// New returns an initialized empty in-memory Store.
func New() *Store {
	return &Store{
		users:            make(map[string]auth.UserRecord),
		sessions:         make(map[string]auth.BrowserSessionRecord),
		clients:          make(map[string]auth.ClientRecord),
		codes:            make(map[string]storedAuthCode),
		grants:           make(map[string]auth.GrantRecord),
		accessIndex:      make(map[string]string),
		refreshIndex:     make(map[string]string),
		usedRefreshIndex: make(map[string]string),
		apiKeys:          make(map[string]auth.APIKeyRecord),
		apiKeyHashIndex:  make(map[string]string),
		accounts:         make(map[string]auth.AccountRecord),
	}
}

// GetUser loads a local user by normalized username.
func (s *Store) GetUser(_ context.Context, username string) (auth.UserRecord, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	u, ok := s.users[strings.ToLower(strings.TrimSpace(username))]
	if !ok {
		return auth.UserRecord{}, auth.ErrNotFound
	}
	return u, nil
}

// SaveUser persists a new local user, returning auth.ErrConflict on duplicate username.
func (s *Store) SaveUser(_ context.Context, user auth.UserRecord) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	key := strings.ToLower(strings.TrimSpace(user.Username))
	if _, exists := s.users[key]; exists {
		return auth.ErrConflict
	}
	user.Username = key
	s.users[key] = user
	return nil
}

// UpdateUserPassword replaces the Argon2id password hash of username.
func (s *Store) UpdateUserPassword(_ context.Context, username, passwordHash string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	key := strings.ToLower(strings.TrimSpace(username))
	u, ok := s.users[key]
	if !ok {
		return auth.ErrNotFound
	}
	u.PasswordHash = passwordHash
	s.users[key] = u
	return nil
}

// SetUserDisabled enables or disables login for username.
func (s *Store) SetUserDisabled(_ context.Context, username string, disabled bool) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	key := strings.ToLower(strings.TrimSpace(username))
	u, ok := s.users[key]
	if !ok {
		return auth.ErrNotFound
	}
	u.Disabled = disabled
	s.users[key] = u
	return nil
}

// CountUsers returns the number of registered local users.
func (s *Store) CountUsers(_ context.Context) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return len(s.users), nil
}

// SaveSession persists a browser login session.
func (s *Store) SaveSession(_ context.Context, session auth.BrowserSessionRecord) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.sessions[session.TokenHash] = session
	return nil
}

// GetSessionByHash loads a browser login session by its SHA-256 token hash.
func (s *Store) GetSessionByHash(_ context.Context, tokenHash string) (auth.BrowserSessionRecord, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	sess, ok := s.sessions[tokenHash]
	if !ok {
		return auth.BrowserSessionRecord{}, auth.ErrNotFound
	}
	return sess, nil
}

// DeleteSession removes a browser login session by its SHA-256 token hash.
func (s *Store) DeleteSession(_ context.Context, tokenHash string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.sessions, tokenHash)
	return nil
}

// RevokeUserSessions removes all browser login sessions belonging to subject.
func (s *Store) RevokeUserSessions(_ context.Context, subject string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for hash, sess := range s.sessions {
		if sess.Subject == subject {
			delete(s.sessions, hash)
		}
	}
	return nil
}

// GetClient loads a registered OAuth client by its client ID.
func (s *Store) GetClient(_ context.Context, clientID string) (auth.ClientRecord, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	c, ok := s.clients[clientID]
	if !ok {
		return auth.ClientRecord{}, auth.ErrNotFound
	}
	c.RedirectURIs = slices.Clone(c.RedirectURIs)
	return c, nil
}

// SaveClient persists a new or updated OAuth client registration.
func (s *Store) SaveClient(_ context.Context, client auth.ClientRecord) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	client.RedirectURIs = slices.Clone(client.RedirectURIs)
	s.clients[client.ClientID] = client
	return nil
}

// TouchClientLastUsed updates LastUsedAt for clientID.
func (s *Store) TouchClientLastUsed(_ context.Context, clientID string, usedAt time.Time) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	c, ok := s.clients[clientID]
	if !ok {
		return auth.ErrNotFound
	}
	c.LastUsedAt = usedAt
	s.clients[clientID] = c
	return nil
}

// CountDynamicClients returns the number of active dynamically registered clients.
func (s *Store) CountDynamicClients(_ context.Context) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	count := 0
	for _, c := range s.clients {
		if c.Dynamic {
			count++
		}
	}
	return count, nil
}

// PruneUnusedDynamicClients deletes dynamically registered clients never used
// whose CreatedAt is before cutoff.
func (s *Store) PruneUnusedDynamicClients(_ context.Context, cutoff time.Time) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for id, c := range s.clients {
		if c.Dynamic && c.LastUsedAt.IsZero() && c.CreatedAt.Before(cutoff) {
			delete(s.clients, id)
		}
	}
	return nil
}

// SaveAuthCode persists a single-use authorization code.
func (s *Store) SaveAuthCode(_ context.Context, code auth.CodeRecord) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	code.Scopes = slices.Clone(code.Scopes)
	s.codes[code.CodeHash] = storedAuthCode{record: code}
	return nil
}

// ConsumeAuthCode atomically validates, marks used, and returns an authorization code.
// If codeHash was already used, all grants derived from it are revoked immediately.
func (s *Store) ConsumeAuthCode(_ context.Context, codeHash string, now time.Time) (auth.CodeRecord, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	entry, ok := s.codes[codeHash]
	if !ok {
		return auth.CodeRecord{}, auth.ErrNotFound
	}
	if entry.used {
		entry.replayed = true
		s.codes[codeHash] = entry
		for id, g := range s.grants {
			if g.AuthCodeHash == codeHash && g.RevokedAt.IsZero() {
				g.RevokedAt = now
				s.grants[id] = g
			}
		}
		return auth.CodeRecord{}, auth.ErrUnauthorized
	}
	if !now.Before(entry.record.ExpiresAt) {
		return auth.CodeRecord{}, auth.ErrUnauthorized
	}
	entry.used = true
	s.codes[codeHash] = entry
	rec := entry.record
	rec.Scopes = slices.Clone(rec.Scopes)
	return rec, nil
}

// GetGrantByAccessHash looks up a grant by the SHA-256 hash of its active access token.
func (s *Store) GetGrantByAccessHash(_ context.Context, tokenHash string) (auth.GrantRecord, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	id, ok := s.accessIndex[tokenHash]
	if !ok {
		return auth.GrantRecord{}, auth.ErrNotFound
	}
	g := s.grants[id]
	g.Scopes = slices.Clone(g.Scopes)
	return g, nil
}

// GetGrantByRefreshHash looks up a grant by the SHA-256 hash of its active refresh token.
func (s *Store) GetGrantByRefreshHash(_ context.Context, tokenHash string) (auth.GrantRecord, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	id, ok := s.refreshIndex[tokenHash]
	if !ok {
		return auth.GrantRecord{}, auth.ErrNotFound
	}
	g := s.grants[id]
	g.Scopes = slices.Clone(g.Scopes)
	return g, nil
}

// SaveGrant persists a new authorization grant. If the originating authorization
// code was already replayed concurrently, SaveGrant rejects the grant with auth.ErrForbidden.
func (s *Store) SaveGrant(_ context.Context, grant auth.GrantRecord) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if grant.AuthCodeHash != "" {
		if codeEntry, ok := s.codes[grant.AuthCodeHash]; ok && codeEntry.replayed {
			return auth.ErrForbidden
		}
	}
	grant.Scopes = slices.Clone(grant.Scopes)
	s.grants[grant.ID] = grant
	if grant.AccessTokenHash != "" {
		s.accessIndex[grant.AccessTokenHash] = grant.ID
	}
	if grant.RefreshTokenHash != "" {
		s.refreshIndex[grant.RefreshTokenHash] = grant.ID
	}
	return nil
}

// RotateGrant atomically validates client, resource, scope narrowing, and max
// lifetime before rotating a refresh token. If OldRefreshHash was previously
// rotated, it revokes the entire grant and returns reused=true.
func (s *Store) RotateGrant(_ context.Context, p auth.RotateParams) (auth.GrantRecord, bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if grantID, reused := s.usedRefreshIndex[p.OldRefreshHash]; reused {
		g := s.grants[grantID]
		g.RevokedAt = p.Now
		s.grants[grantID] = g
		return auth.GrantRecord{}, true, auth.ErrUnauthorized
	}

	grantID, ok := s.refreshIndex[p.OldRefreshHash]
	if !ok {
		return auth.GrantRecord{}, false, auth.ErrNotFound
	}
	g := s.grants[grantID]
	if !g.RevokedAt.IsZero() || !p.Now.Before(g.RefreshExpiresAt) {
		return auth.GrantRecord{}, false, auth.ErrUnauthorized
	}
	if !g.MaxExpiresAt.IsZero() && !p.Now.Before(g.MaxExpiresAt) {
		return auth.GrantRecord{}, false, auth.ErrUnauthorized
	}
	if g.ClientID != p.ClientID {
		return auth.GrantRecord{}, false, auth.ErrUnauthorized
	}
	if p.Resource != "" && g.Resource != p.Resource {
		return auth.GrantRecord{}, false, auth.ErrUnauthorized
	}
	nextScopes := g.Scopes
	if len(p.RequestedScopes) > 0 {
		for _, sc := range p.RequestedScopes {
			if !slices.Contains(g.Scopes, sc) {
				return auth.GrantRecord{}, false, auth.ErrForbidden
			}
		}
		nextScopes = slices.Clone(p.RequestedScopes)
	}

	refreshExp := p.RefreshExpiresAt
	if !g.MaxExpiresAt.IsZero() && refreshExp.After(g.MaxExpiresAt) {
		refreshExp = g.MaxExpiresAt
	}

	delete(s.accessIndex, g.AccessTokenHash)
	delete(s.refreshIndex, p.OldRefreshHash)
	s.usedRefreshIndex[p.OldRefreshHash] = grantID

	g.Scopes = nextScopes
	g.AccessTokenHash = p.NewAccessHash
	g.RefreshTokenHash = p.NewRefreshHash
	g.AccessExpiresAt = p.AccessExpiresAt
	g.RefreshExpiresAt = refreshExp
	s.grants[grantID] = g
	s.accessIndex[p.NewAccessHash] = grantID
	s.refreshIndex[p.NewRefreshHash] = grantID

	g.Scopes = slices.Clone(g.Scopes)
	return g, false, nil
}

// RevokeGrant marks an authorization grant as revoked immediately.
func (s *Store) RevokeGrant(_ context.Context, grantID string, revokedAt time.Time) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	g, ok := s.grants[grantID]
	if !ok {
		return auth.ErrNotFound
	}
	g.RevokedAt = revokedAt
	s.grants[grantID] = g
	return nil
}

// RevokeUserGrants revokes all authorization grants belonging to subject.
func (s *Store) RevokeUserGrants(_ context.Context, subject string, revokedAt time.Time) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for id, g := range s.grants {
		if g.Subject == subject && g.RevokedAt.IsZero() {
			g.RevokedAt = revokedAt
			s.grants[id] = g
		}
	}
	return nil
}

// SaveAPIKey persists a new header-based API key record.
func (s *Store) SaveAPIKey(_ context.Context, key auth.APIKeyRecord) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	key.Scopes = slices.Clone(key.Scopes)
	s.apiKeys[key.ID] = key
	s.apiKeyHashIndex[key.KeyHash] = key.ID
	return nil
}

// GetAPIKeyByHash looks up a header-based API key by its SHA-256 hash.
func (s *Store) GetAPIKeyByHash(_ context.Context, keyHash string) (auth.APIKeyRecord, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	id, ok := s.apiKeyHashIndex[keyHash]
	if !ok {
		return auth.APIKeyRecord{}, auth.ErrNotFound
	}
	rec := s.apiKeys[id]
	rec.Scopes = slices.Clone(rec.Scopes)
	return rec, nil
}

// TouchAPIKeyLastUsed updates the LastUsedAt timestamp of an API key.
func (s *Store) TouchAPIKeyLastUsed(_ context.Context, keyID string, usedAt time.Time) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	rec, ok := s.apiKeys[keyID]
	if !ok {
		return auth.ErrNotFound
	}
	rec.LastUsedAt = usedAt
	s.apiKeys[keyID] = rec
	return nil
}

// RevokeAPIKey marks a header-based API key as revoked immediately.
func (s *Store) RevokeAPIKey(_ context.Context, keyID string, revokedAt time.Time) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	rec, ok := s.apiKeys[keyID]
	if !ok {
		return auth.ErrNotFound
	}
	rec.RevokedAt = revokedAt
	s.apiKeys[keyID] = rec
	return nil
}

// ListAPIKeys returns all API key records owned by subject.
func (s *Store) ListAPIKeys(_ context.Context, subject string) ([]auth.APIKeyRecord, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	var out []auth.APIKeyRecord
	for _, rec := range s.apiKeys {
		if rec.Subject == subject {
			rec.Scopes = slices.Clone(rec.Scopes)
			out = append(out, rec)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out, nil
}

// SaveAccount persists an encrypted external account record.
func (s *Store) SaveAccount(_ context.Context, account auth.AccountRecord) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	key := account.Subject + "\x00" + account.Module + "\x00" + account.Alias
	account.EncryptedPayload = slices.Clone(account.EncryptedPayload)
	s.accounts[key] = account
	return nil
}

// ListAccounts returns the sorted account aliases owned by subject for module.
func (s *Store) ListAccounts(_ context.Context, subject, module string) ([]string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	var aliases []string
	for _, acc := range s.accounts {
		if acc.Subject == subject && acc.Module == module {
			aliases = append(aliases, acc.Alias)
		}
	}
	sort.Strings(aliases)
	return aliases, nil
}
