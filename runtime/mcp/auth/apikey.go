package auth

import (
	"context"
	"errors"
	"slices"
	"strings"
	"time"
)

// APIKeyPrefix is the fixed prefix of header-based access keys issued by APIKeyService.
const APIKeyPrefix = "mcpk_"

// KeyManager issues, validates, and revokes header-based access keys stored
// only as SHA-256 hashes in a Store.
type KeyManager struct {
	// store persists hashed API key records.
	store Store
	// now returns the current UTC time; overridable in tests.
	now func() time.Time
}

// NewKeyManager constructs a KeyManager backed by store.
func NewKeyManager(store Store) *KeyManager {
	return &KeyManager{
		store: store,
		now:   func() time.Time { return time.Now().UTC() },
	}
}

// WithClock sets the clock used by KeyManager for issuance, expiration, and last-used timestamps.
func (s *KeyManager) WithClock(now func() time.Time) *KeyManager {
	if now != nil {
		s.now = now
	}
	return s
}

// Create generates a new API key with name, scopes, and ttl, stores only its
// SHA-256 hash, and returns the plaintext key once alongside the saved record.
func (s *KeyManager) Create(ctx context.Context, subject, name string, scopes []string, ttl time.Duration) (string, APIKeyRecord, error) {
	if strings.TrimSpace(subject) == "" {
		return "", APIKeyRecord{}, errors.New("auth: subject must not be empty")
	}
	if strings.TrimSpace(name) == "" {
		return "", APIKeyRecord{}, errors.New("auth: key name must not be empty")
	}
	if ttl <= 0 {
		return "", APIKeyRecord{}, errors.New("auth: key ttl must be positive")
	}
	cleanScopes := normalizeScopes(scopes)
	rawSecret := RandomSecret(32)
	keyID := RandomSecret(12)
	plaintext := APIKeyPrefix + rawSecret
	now := s.now()
	rec := APIKeyRecord{
		ID:        "key_" + keyID,
		Subject:   subject,
		Name:      strings.TrimSpace(name),
		KeyHash:   SHA256Hex(plaintext),
		Scopes:    cleanScopes,
		CreatedAt: now,
		ExpiresAt: now.Add(ttl),
	}
	if err := s.store.SaveAPIKey(ctx, rec); err != nil {
		return "", APIKeyRecord{}, err
	}
	return plaintext, rec, nil
}

// ValidateAPIKey checks key format, hash lookup, revocation, and expiration,
// updates LastUsedAt, and returns the authenticated Identity.
func (s *KeyManager) ValidateAPIKey(ctx context.Context, key string) (Identity, error) {
	if !strings.HasPrefix(key, APIKeyPrefix) || len(key) <= len(APIKeyPrefix) {
		return Identity{}, ErrUnauthorized
	}
	rec, err := s.store.GetAPIKeyByHash(ctx, SHA256Hex(key))
	if err != nil {
		return Identity{}, ErrUnauthorized
	}
	now := s.now()
	if !rec.RevokedAt.IsZero() || !now.Before(rec.ExpiresAt) {
		return Identity{}, ErrUnauthorized
	}
	_ = s.store.TouchAPIKeyLastUsed(ctx, rec.ID, now)
	return Identity{
		Subject:   rec.Subject,
		ClientID:  "api_key:" + rec.ID,
		Method:    MethodAPIKey,
		Scopes:    slices.Clone(rec.Scopes),
		ExpiresAt: rec.ExpiresAt,
	}, nil
}

// Revoke marks keyID as revoked immediately.
func (s *KeyManager) Revoke(ctx context.Context, keyID string) error {
	return s.store.RevokeAPIKey(ctx, keyID, s.now())
}

// List returns all API key metadata records owned by subject.
func (s *KeyManager) List(ctx context.Context, subject string) ([]APIKeyRecord, error) {
	return s.store.ListAPIKeys(ctx, subject)
}

// normalizeScopes returns a deduplicated list of valid scopes, defaulting to read.
func normalizeScopes(scopes []string) []string {
	valid := []string{ScopeRead, ScopeWrite, ScopeDelete, ScopeBulkDelete}
	out := make([]string, 0, len(scopes))
	for _, sc := range scopes {
		if slices.Contains(valid, sc) && !slices.Contains(out, sc) {
			out = append(out, sc)
		}
	}
	if len(out) == 0 {
		return []string{ScopeRead}
	}
	return out
}
