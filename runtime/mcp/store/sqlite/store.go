package sqlite

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/promovaweb/go-sdk/runtime/mcp/auth"
	_ "modernc.org/sqlite" // Register pure-Go SQLite database/sql driver.
)

// schemaSQL defines the relational tables required to persist auth.Store state.
const schemaSQL = `
CREATE TABLE IF NOT EXISTS users (
	username TEXT PRIMARY KEY,
	subject TEXT NOT NULL UNIQUE,
	password_hash TEXT NOT NULL,
	disabled INTEGER NOT NULL DEFAULT 0,
	created_at INTEGER NOT NULL
);

CREATE TABLE IF NOT EXISTS browser_sessions (
	token_hash TEXT PRIMARY KEY,
	subject TEXT NOT NULL,
	username TEXT NOT NULL,
	expires_at INTEGER NOT NULL
);

CREATE TABLE IF NOT EXISTS oauth_clients (
	client_id TEXT PRIMARY KEY,
	name TEXT NOT NULL,
	secret_hash TEXT NOT NULL,
	redirect_uris TEXT NOT NULL,
	token_endpoint_auth_method TEXT NOT NULL,
	dynamic INTEGER NOT NULL DEFAULT 0,
	last_used_at INTEGER NOT NULL DEFAULT 0,
	created_at INTEGER NOT NULL
);

CREATE TABLE IF NOT EXISTS oauth_codes (
	code_hash TEXT PRIMARY KEY,
	client_id TEXT NOT NULL,
	subject TEXT NOT NULL,
	redirect_uri TEXT NOT NULL,
	code_challenge TEXT NOT NULL,
	resource TEXT NOT NULL,
	scopes TEXT NOT NULL,
	expires_at INTEGER NOT NULL,
	used INTEGER NOT NULL DEFAULT 0,
	replayed INTEGER NOT NULL DEFAULT 0
);

CREATE TABLE IF NOT EXISTS oauth_grants (
	id TEXT PRIMARY KEY,
	auth_code_hash TEXT NOT NULL DEFAULT '',
	subject TEXT NOT NULL,
	client_id TEXT NOT NULL,
	resource TEXT NOT NULL,
	scopes TEXT NOT NULL,
	access_token_hash TEXT NOT NULL,
	refresh_token_hash TEXT NOT NULL,
	access_expires_at INTEGER NOT NULL,
	refresh_expires_at INTEGER NOT NULL,
	max_expires_at INTEGER NOT NULL DEFAULT 0,
	revoked_at INTEGER NOT NULL DEFAULT 0
);
CREATE INDEX IF NOT EXISTS idx_oauth_grants_access ON oauth_grants(access_token_hash);
CREATE INDEX IF NOT EXISTS idx_oauth_grants_refresh ON oauth_grants(refresh_token_hash);
CREATE INDEX IF NOT EXISTS idx_oauth_grants_code ON oauth_grants(auth_code_hash);

CREATE TABLE IF NOT EXISTS oauth_used_refresh_tokens (
	refresh_token_hash TEXT PRIMARY KEY,
	grant_id TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS api_keys (
	id TEXT PRIMARY KEY,
	subject TEXT NOT NULL,
	name TEXT NOT NULL,
	key_hash TEXT NOT NULL UNIQUE,
	scopes TEXT NOT NULL,
	created_at INTEGER NOT NULL,
	expires_at INTEGER NOT NULL,
	last_used_at INTEGER NOT NULL DEFAULT 0,
	revoked_at INTEGER NOT NULL DEFAULT 0
);

CREATE TABLE IF NOT EXISTS accounts (
	subject TEXT NOT NULL,
	module TEXT NOT NULL,
	alias TEXT NOT NULL,
	encrypted_payload BLOB NOT NULL,
	updated_at INTEGER NOT NULL,
	PRIMARY KEY (subject, module, alias)
);
`

// Store implements auth.Store backed by a pure-Go SQLite database.
type Store struct {
	// db is the underlying SQLite connection handle.
	db *sql.DB
}

// Open opens or creates the SQLite database at path (or ":memory:") and
// initializes the schema. Call Close when finished.
func Open(path string) (*Store, error) {
	if strings.TrimSpace(path) == "" {
		return nil, errors.New("sqlite: database path must not be empty")
	}
	db, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, fmt.Errorf("sqlite: open: %w", err)
	}
	db.SetMaxOpenConns(1)
	if _, err := db.ExecContext(context.Background(), "PRAGMA busy_timeout = 5000; PRAGMA foreign_keys = ON;"); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("sqlite: configure pragmas: %w", err)
	}
	if _, err := db.ExecContext(context.Background(), schemaSQL); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("sqlite: migrate schema: %w", err)
	}
	return &Store{db: db}, nil
}

// Close closes the underlying SQLite database.
func (s *Store) Close() error {
	return s.db.Close()
}

// GetUser loads a local user by normalized username.
func (s *Store) GetUser(ctx context.Context, username string) (auth.UserRecord, error) {
	key := strings.ToLower(strings.TrimSpace(username))
	var rec auth.UserRecord
	var disabled int
	var createdUnix int64
	err := s.db.QueryRowContext(
		ctx,
		`SELECT username, subject, password_hash, disabled, created_at FROM users WHERE username = ?`,
		key,
	).Scan(&rec.Username, &rec.Subject, &rec.PasswordHash, &disabled, &createdUnix)
	if errors.Is(err, sql.ErrNoRows) {
		return auth.UserRecord{}, auth.ErrNotFound
	}
	if err != nil {
		return auth.UserRecord{}, err
	}
	rec.Disabled = disabled != 0
	rec.CreatedAt = time.Unix(createdUnix, 0).UTC()
	return rec, nil
}

// SaveUser persists a new local user, returning auth.ErrConflict on duplicate username.
func (s *Store) SaveUser(ctx context.Context, user auth.UserRecord) error {
	key := strings.ToLower(strings.TrimSpace(user.Username))
	disabled := 0
	if user.Disabled {
		disabled = 1
	}
	_, err := s.db.ExecContext(
		ctx,
		`INSERT INTO users (username, subject, password_hash, disabled, created_at) VALUES (?, ?, ?, ?, ?)`,
		key, user.Subject, user.PasswordHash, disabled, user.CreatedAt.UTC().Unix(),
	)
	if err != nil && strings.Contains(strings.ToLower(err.Error()), "unique") {
		return auth.ErrConflict
	}
	return err
}

// UpdateUserPassword replaces the Argon2id password hash of username.
func (s *Store) UpdateUserPassword(ctx context.Context, username, passwordHash string) error {
	key := strings.ToLower(strings.TrimSpace(username))
	res, err := s.db.ExecContext(ctx, `UPDATE users SET password_hash = ? WHERE username = ?`, passwordHash, key)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return auth.ErrNotFound
	}
	return nil
}

// SetUserDisabled enables or disables login for username.
func (s *Store) SetUserDisabled(ctx context.Context, username string, disabled bool) error {
	key := strings.ToLower(strings.TrimSpace(username))
	val := 0
	if disabled {
		val = 1
	}
	res, err := s.db.ExecContext(ctx, `UPDATE users SET disabled = ? WHERE username = ?`, val, key)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return auth.ErrNotFound
	}
	return nil
}

// CountUsers returns the number of registered local users.
func (s *Store) CountUsers(ctx context.Context) (int, error) {
	var count int
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM users`).Scan(&count); err != nil {
		return 0, err
	}
	return count, nil
}

// SaveSession persists a browser login session.
func (s *Store) SaveSession(ctx context.Context, session auth.BrowserSessionRecord) error {
	_, err := s.db.ExecContext(
		ctx,
		`INSERT OR REPLACE INTO browser_sessions (token_hash, subject, username, expires_at) VALUES (?, ?, ?, ?)`,
		session.TokenHash, session.Subject, session.Username, session.ExpiresAt.UTC().Unix(),
	)
	return err
}

// GetSessionByHash loads a browser login session by its SHA-256 token hash.
func (s *Store) GetSessionByHash(ctx context.Context, tokenHash string) (auth.BrowserSessionRecord, error) {
	var rec auth.BrowserSessionRecord
	var expUnix int64
	err := s.db.QueryRowContext(
		ctx,
		`SELECT token_hash, subject, username, expires_at FROM browser_sessions WHERE token_hash = ?`,
		tokenHash,
	).Scan(&rec.TokenHash, &rec.Subject, &rec.Username, &expUnix)
	if errors.Is(err, sql.ErrNoRows) {
		return auth.BrowserSessionRecord{}, auth.ErrNotFound
	}
	if err != nil {
		return auth.BrowserSessionRecord{}, err
	}
	rec.ExpiresAt = time.Unix(expUnix, 0).UTC()
	return rec, nil
}

// DeleteSession removes a browser login session by its SHA-256 token hash.
func (s *Store) DeleteSession(ctx context.Context, tokenHash string) error {
	_, err := s.db.ExecContext(ctx, `DELETE FROM browser_sessions WHERE token_hash = ?`, tokenHash)
	return err
}

// RevokeUserSessions removes all browser login sessions belonging to subject.
func (s *Store) RevokeUserSessions(ctx context.Context, subject string) error {
	_, err := s.db.ExecContext(ctx, `DELETE FROM browser_sessions WHERE subject = ?`, subject)
	return err
}

// GetClient loads a registered OAuth client by its client ID.
func (s *Store) GetClient(ctx context.Context, clientID string) (auth.ClientRecord, error) {
	var rec auth.ClientRecord
	var urisJSON string
	var dyn int
	var lastUsedUnix, createdUnix int64
	err := s.db.QueryRowContext(
		ctx,
		`SELECT client_id, name, secret_hash, redirect_uris, token_endpoint_auth_method, dynamic, last_used_at, created_at FROM oauth_clients WHERE client_id = ?`,
		clientID,
	).Scan(&rec.ClientID, &rec.Name, &rec.SecretHash, &urisJSON, &rec.TokenEndpointAuthMethod, &dyn, &lastUsedUnix, &createdUnix)
	if errors.Is(err, sql.ErrNoRows) {
		return auth.ClientRecord{}, auth.ErrNotFound
	}
	if err != nil {
		return auth.ClientRecord{}, err
	}
	_ = json.Unmarshal([]byte(urisJSON), &rec.RedirectURIs)
	rec.Dynamic = dyn != 0
	if lastUsedUnix > 0 {
		rec.LastUsedAt = time.Unix(lastUsedUnix, 0).UTC()
	}
	rec.CreatedAt = time.Unix(createdUnix, 0).UTC()
	return rec, nil
}

// SaveClient persists a new or updated OAuth client registration.
func (s *Store) SaveClient(ctx context.Context, client auth.ClientRecord) error {
	urisJSON, _ := json.Marshal(client.RedirectURIs)
	dyn := 0
	if client.Dynamic {
		dyn = 1
	}
	var lastUsedUnix int64
	if !client.LastUsedAt.IsZero() {
		lastUsedUnix = client.LastUsedAt.UTC().Unix()
	}
	_, err := s.db.ExecContext(
		ctx,
		`INSERT OR REPLACE INTO oauth_clients (client_id, name, secret_hash, redirect_uris, token_endpoint_auth_method, dynamic, last_used_at, created_at) VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
		client.ClientID, client.Name, client.SecretHash, string(urisJSON), client.TokenEndpointAuthMethod, dyn, lastUsedUnix, client.CreatedAt.UTC().Unix(),
	)
	return err
}

// TouchClientLastUsed updates LastUsedAt for clientID.
func (s *Store) TouchClientLastUsed(ctx context.Context, clientID string, usedAt time.Time) error {
	res, err := s.db.ExecContext(ctx, `UPDATE oauth_clients SET last_used_at = ? WHERE client_id = ?`, usedAt.UTC().Unix(), clientID)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return auth.ErrNotFound
	}
	return nil
}

// CountDynamicClients returns the number of active dynamically registered clients.
func (s *Store) CountDynamicClients(ctx context.Context) (int, error) {
	var count int
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM oauth_clients WHERE dynamic = 1`).Scan(&count); err != nil {
		return 0, err
	}
	return count, nil
}

// PruneUnusedDynamicClients deletes dynamically registered clients never used
// whose CreatedAt is before cutoff.
func (s *Store) PruneUnusedDynamicClients(ctx context.Context, cutoff time.Time) error {
	_, err := s.db.ExecContext(
		ctx,
		`DELETE FROM oauth_clients WHERE dynamic = 1 AND last_used_at = 0 AND created_at < ?`,
		cutoff.UTC().Unix(),
	)
	return err
}

// SaveAuthCode persists a single-use authorization code.
func (s *Store) SaveAuthCode(ctx context.Context, code auth.CodeRecord) error {
	scopesJSON, _ := json.Marshal(code.Scopes)
	_, err := s.db.ExecContext(
		ctx,
		`INSERT INTO oauth_codes (code_hash, client_id, subject, redirect_uri, code_challenge, resource, scopes, expires_at, used) VALUES (?, ?, ?, ?, ?, ?, ?, ?, 0)`,
		code.CodeHash, code.ClientID, code.Subject, code.RedirectURI, code.CodeChallenge, code.Resource, string(scopesJSON), code.ExpiresAt.UTC().Unix(),
	)
	return err
}

// ConsumeAuthCode atomically validates, marks used, and returns an authorization code
// inside a SQLite transaction. If the code was already used, all grants derived
// from codeHash are revoked inside the same transaction.
func (s *Store) ConsumeAuthCode(ctx context.Context, codeHash string, now time.Time) (auth.CodeRecord, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return auth.CodeRecord{}, err
	}
	defer func() { _ = tx.Rollback() }()

	var rec auth.CodeRecord
	var scopesJSON string
	var expUnix int64
	var used int
	err = tx.QueryRowContext(
		ctx,
		`SELECT code_hash, client_id, subject, redirect_uri, code_challenge, resource, scopes, expires_at, used FROM oauth_codes WHERE code_hash = ?`,
		codeHash,
	).Scan(&rec.CodeHash, &rec.ClientID, &rec.Subject, &rec.RedirectURI, &rec.CodeChallenge, &rec.Resource, &scopesJSON, &expUnix, &used)
	if errors.Is(err, sql.ErrNoRows) {
		return auth.CodeRecord{}, auth.ErrNotFound
	}
	if err != nil {
		return auth.CodeRecord{}, err
	}
	if used != 0 {
		_, _ = tx.ExecContext(ctx, `UPDATE oauth_codes SET replayed = 1 WHERE code_hash = ?`, codeHash)
		_, _ = tx.ExecContext(ctx, `UPDATE oauth_grants SET revoked_at = ? WHERE auth_code_hash = ? AND revoked_at = 0`, now.UTC().Unix(), codeHash)
		_ = tx.Commit()
		return auth.CodeRecord{}, auth.ErrUnauthorized
	}
	rec.ExpiresAt = time.Unix(expUnix, 0).UTC()
	if !now.Before(rec.ExpiresAt) {
		return auth.CodeRecord{}, auth.ErrUnauthorized
	}
	if _, err := tx.ExecContext(ctx, `UPDATE oauth_codes SET used = 1 WHERE code_hash = ?`, codeHash); err != nil {
		return auth.CodeRecord{}, err
	}
	if err := tx.Commit(); err != nil {
		return auth.CodeRecord{}, err
	}
	_ = json.Unmarshal([]byte(scopesJSON), &rec.Scopes)
	return rec, nil
}

// scanGrant reads one GrantRecord row from scanner.
func scanGrant(row *sql.Row) (auth.GrantRecord, error) {
	var rec auth.GrantRecord
	var scopesJSON string
	var accessExp, refreshExp, maxExp, revokedUnix int64
	err := row.Scan(
		&rec.ID, &rec.AuthCodeHash, &rec.Subject, &rec.ClientID, &rec.Resource, &scopesJSON,
		&rec.AccessTokenHash, &rec.RefreshTokenHash, &accessExp, &refreshExp, &maxExp, &revokedUnix,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return auth.GrantRecord{}, auth.ErrNotFound
	}
	if err != nil {
		return auth.GrantRecord{}, err
	}
	_ = json.Unmarshal([]byte(scopesJSON), &rec.Scopes)
	rec.AccessExpiresAt = time.Unix(accessExp, 0).UTC()
	rec.RefreshExpiresAt = time.Unix(refreshExp, 0).UTC()
	if maxExp > 0 {
		rec.MaxExpiresAt = time.Unix(maxExp, 0).UTC()
	}
	if revokedUnix > 0 {
		rec.RevokedAt = time.Unix(revokedUnix, 0).UTC()
	}
	return rec, nil
}

// GetGrantByAccessHash looks up a grant by the SHA-256 hash of its active access token.
func (s *Store) GetGrantByAccessHash(ctx context.Context, tokenHash string) (auth.GrantRecord, error) {
	row := s.db.QueryRowContext(
		ctx,
		`SELECT id, auth_code_hash, subject, client_id, resource, scopes, access_token_hash, refresh_token_hash, access_expires_at, refresh_expires_at, max_expires_at, revoked_at FROM oauth_grants WHERE access_token_hash = ?`,
		tokenHash,
	)
	return scanGrant(row)
}

// GetGrantByRefreshHash looks up a grant by the SHA-256 hash of its active refresh token.
func (s *Store) GetGrantByRefreshHash(ctx context.Context, tokenHash string) (auth.GrantRecord, error) {
	row := s.db.QueryRowContext(
		ctx,
		`SELECT id, auth_code_hash, subject, client_id, resource, scopes, access_token_hash, refresh_token_hash, access_expires_at, refresh_expires_at, max_expires_at, revoked_at FROM oauth_grants WHERE refresh_token_hash = ?`,
		tokenHash,
	)
	return scanGrant(row)
}

// SaveGrant persists a new authorization grant. If the originating authorization
// code was already replayed concurrently, SaveGrant rejects the grant with auth.ErrForbidden.
func (s *Store) SaveGrant(ctx context.Context, grant auth.GrantRecord) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	if grant.AuthCodeHash != "" {
		var replayed int
		qErr := tx.QueryRowContext(ctx, `SELECT replayed FROM oauth_codes WHERE code_hash = ?`, grant.AuthCodeHash).Scan(&replayed)
		if qErr == nil && replayed != 0 {
			return auth.ErrForbidden
		}
	}
	scopesJSON, _ := json.Marshal(grant.Scopes)
	var maxExp, revokedUnix int64
	if !grant.MaxExpiresAt.IsZero() {
		maxExp = grant.MaxExpiresAt.UTC().Unix()
	}
	if !grant.RevokedAt.IsZero() {
		revokedUnix = grant.RevokedAt.UTC().Unix()
	}
	if _, err := tx.ExecContext(
		ctx,
		`INSERT INTO oauth_grants (id, auth_code_hash, subject, client_id, resource, scopes, access_token_hash, refresh_token_hash, access_expires_at, refresh_expires_at, max_expires_at, revoked_at) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		grant.ID, grant.AuthCodeHash, grant.Subject, grant.ClientID, grant.Resource, string(scopesJSON),
		grant.AccessTokenHash, grant.RefreshTokenHash,
		grant.AccessExpiresAt.UTC().Unix(), grant.RefreshExpiresAt.UTC().Unix(), maxExp, revokedUnix,
	); err != nil {
		return err
	}
	return tx.Commit()
}

// RotateGrant atomically validates client, resource, scope narrowing, and max
// lifetime inside a SQLite transaction before rotating the refresh token.
// Presenting a previously rotated token revokes the entire grant and returns reused=true.
func (s *Store) RotateGrant(ctx context.Context, p auth.RotateParams) (auth.GrantRecord, bool, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return auth.GrantRecord{}, false, err
	}
	defer func() { _ = tx.Rollback() }()

	var reusedGrantID string
	err = tx.QueryRowContext(ctx, `SELECT grant_id FROM oauth_used_refresh_tokens WHERE refresh_token_hash = ?`, p.OldRefreshHash).Scan(&reusedGrantID)
	if err == nil {
		_, _ = tx.ExecContext(ctx, `UPDATE oauth_grants SET revoked_at = ? WHERE id = ?`, p.Now.UTC().Unix(), reusedGrantID)
		_ = tx.Commit()
		return auth.GrantRecord{}, true, auth.ErrUnauthorized
	}

	row := tx.QueryRowContext(
		ctx,
		`SELECT id, auth_code_hash, subject, client_id, resource, scopes, access_token_hash, refresh_token_hash, access_expires_at, refresh_expires_at, max_expires_at, revoked_at FROM oauth_grants WHERE refresh_token_hash = ?`,
		p.OldRefreshHash,
	)
	rec, err := scanGrant(row)
	if err != nil {
		return auth.GrantRecord{}, false, err
	}
	if !rec.RevokedAt.IsZero() || !p.Now.Before(rec.RefreshExpiresAt) {
		return auth.GrantRecord{}, false, auth.ErrUnauthorized
	}
	if !rec.MaxExpiresAt.IsZero() && !p.Now.Before(rec.MaxExpiresAt) {
		return auth.GrantRecord{}, false, auth.ErrUnauthorized
	}
	if rec.ClientID != p.ClientID {
		return auth.GrantRecord{}, false, auth.ErrUnauthorized
	}
	if p.Resource != "" && rec.Resource != p.Resource {
		return auth.GrantRecord{}, false, auth.ErrUnauthorized
	}
	nextScopes := rec.Scopes
	if len(p.RequestedScopes) > 0 {
		for _, sc := range p.RequestedScopes {
			if !slices.Contains(rec.Scopes, sc) {
				return auth.GrantRecord{}, false, auth.ErrForbidden
			}
		}
		nextScopes = slices.Clone(p.RequestedScopes)
	}
	refreshExp := p.RefreshExpiresAt
	if !rec.MaxExpiresAt.IsZero() && refreshExp.After(rec.MaxExpiresAt) {
		refreshExp = rec.MaxExpiresAt
	}

	scopesJSON, _ := json.Marshal(nextScopes)
	if _, err := tx.ExecContext(ctx, `INSERT INTO oauth_used_refresh_tokens (refresh_token_hash, grant_id) VALUES (?, ?)`, p.OldRefreshHash, rec.ID); err != nil {
		return auth.GrantRecord{}, false, err
	}
	if _, err := tx.ExecContext(
		ctx,
		`UPDATE oauth_grants SET scopes = ?, access_token_hash = ?, refresh_token_hash = ?, access_expires_at = ?, refresh_expires_at = ? WHERE id = ?`,
		string(scopesJSON), p.NewAccessHash, p.NewRefreshHash, p.AccessExpiresAt.UTC().Unix(), refreshExp.UTC().Unix(), rec.ID,
	); err != nil {
		return auth.GrantRecord{}, false, err
	}
	if err := tx.Commit(); err != nil {
		return auth.GrantRecord{}, false, err
	}
	rec.Scopes = nextScopes
	rec.AccessTokenHash = p.NewAccessHash
	rec.RefreshTokenHash = p.NewRefreshHash
	rec.AccessExpiresAt = p.AccessExpiresAt
	rec.RefreshExpiresAt = refreshExp
	return rec, false, nil
}

// RevokeGrant marks an authorization grant as revoked immediately.
func (s *Store) RevokeGrant(ctx context.Context, grantID string, revokedAt time.Time) error {
	res, err := s.db.ExecContext(ctx, `UPDATE oauth_grants SET revoked_at = ? WHERE id = ?`, revokedAt.UTC().Unix(), grantID)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return auth.ErrNotFound
	}
	return nil
}

// RevokeUserGrants revokes all authorization grants belonging to subject.
func (s *Store) RevokeUserGrants(ctx context.Context, subject string, revokedAt time.Time) error {
	_, err := s.db.ExecContext(ctx, `UPDATE oauth_grants SET revoked_at = ? WHERE subject = ? AND revoked_at = 0`, revokedAt.UTC().Unix(), subject)
	return err
}

// SaveAPIKey persists a new header-based API key record.
func (s *Store) SaveAPIKey(ctx context.Context, key auth.APIKeyRecord) error {
	scopesJSON, _ := json.Marshal(key.Scopes)
	_, err := s.db.ExecContext(
		ctx,
		`INSERT INTO api_keys (id, subject, name, key_hash, scopes, created_at, expires_at, last_used_at, revoked_at) VALUES (?, ?, ?, ?, ?, ?, ?, 0, 0)`,
		key.ID, key.Subject, key.Name, key.KeyHash, string(scopesJSON),
		key.CreatedAt.UTC().Unix(), key.ExpiresAt.UTC().Unix(),
	)
	return err
}

// GetAPIKeyByHash looks up a header-based API key by its SHA-256 hash.
func (s *Store) GetAPIKeyByHash(ctx context.Context, keyHash string) (auth.APIKeyRecord, error) {
	var rec auth.APIKeyRecord
	var scopesJSON string
	var createdUnix, expUnix, lastUsedUnix, revokedUnix int64
	err := s.db.QueryRowContext(
		ctx,
		`SELECT id, subject, name, key_hash, scopes, created_at, expires_at, last_used_at, revoked_at FROM api_keys WHERE key_hash = ?`,
		keyHash,
	).Scan(&rec.ID, &rec.Subject, &rec.Name, &rec.KeyHash, &scopesJSON, &createdUnix, &expUnix, &lastUsedUnix, &revokedUnix)
	if errors.Is(err, sql.ErrNoRows) {
		return auth.APIKeyRecord{}, auth.ErrNotFound
	}
	if err != nil {
		return auth.APIKeyRecord{}, err
	}
	_ = json.Unmarshal([]byte(scopesJSON), &rec.Scopes)
	rec.CreatedAt = time.Unix(createdUnix, 0).UTC()
	rec.ExpiresAt = time.Unix(expUnix, 0).UTC()
	if lastUsedUnix > 0 {
		rec.LastUsedAt = time.Unix(lastUsedUnix, 0).UTC()
	}
	if revokedUnix > 0 {
		rec.RevokedAt = time.Unix(revokedUnix, 0).UTC()
	}
	return rec, nil
}

// TouchAPIKeyLastUsed updates the LastUsedAt timestamp of an API key.
func (s *Store) TouchAPIKeyLastUsed(ctx context.Context, keyID string, usedAt time.Time) error {
	res, err := s.db.ExecContext(ctx, `UPDATE api_keys SET last_used_at = ? WHERE id = ?`, usedAt.UTC().Unix(), keyID)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return auth.ErrNotFound
	}
	return nil
}

// RevokeAPIKey marks a header-based API key as revoked immediately.
func (s *Store) RevokeAPIKey(ctx context.Context, keyID string, revokedAt time.Time) error {
	res, err := s.db.ExecContext(ctx, `UPDATE api_keys SET revoked_at = ? WHERE id = ?`, revokedAt.UTC().Unix(), keyID)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return auth.ErrNotFound
	}
	return nil
}

// ListAPIKeys returns all API key records owned by subject.
func (s *Store) ListAPIKeys(ctx context.Context, subject string) ([]auth.APIKeyRecord, error) {
	rows, err := s.db.QueryContext(
		ctx,
		`SELECT id, subject, name, key_hash, scopes, created_at, expires_at, last_used_at, revoked_at FROM api_keys WHERE subject = ? ORDER BY id`,
		subject,
	)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()

	var out []auth.APIKeyRecord
	for rows.Next() {
		var rec auth.APIKeyRecord
		var scopesJSON string
		var createdUnix, expUnix, lastUsedUnix, revokedUnix int64
		if err := rows.Scan(&rec.ID, &rec.Subject, &rec.Name, &rec.KeyHash, &scopesJSON, &createdUnix, &expUnix, &lastUsedUnix, &revokedUnix); err != nil {
			return nil, err
		}
		_ = json.Unmarshal([]byte(scopesJSON), &rec.Scopes)
		rec.CreatedAt = time.Unix(createdUnix, 0).UTC()
		rec.ExpiresAt = time.Unix(expUnix, 0).UTC()
		if lastUsedUnix > 0 {
			rec.LastUsedAt = time.Unix(lastUsedUnix, 0).UTC()
		}
		if revokedUnix > 0 {
			rec.RevokedAt = time.Unix(revokedUnix, 0).UTC()
		}
		out = append(out, rec)
	}
	return out, rows.Err()
}

// SaveAccount persists an encrypted external account record.
func (s *Store) SaveAccount(ctx context.Context, account auth.AccountRecord) error {
	_, err := s.db.ExecContext(
		ctx,
		`INSERT OR REPLACE INTO accounts (subject, module, alias, encrypted_payload, updated_at) VALUES (?, ?, ?, ?, ?)`,
		account.Subject, account.Module, account.Alias, account.EncryptedPayload, account.UpdatedAt.UTC().Unix(),
	)
	return err
}

// ListAccounts returns the sorted account aliases owned by subject for module.
func (s *Store) ListAccounts(ctx context.Context, subject, module string) ([]string, error) {
	rows, err := s.db.QueryContext(
		ctx,
		`SELECT alias FROM accounts WHERE subject = ? AND module = ? ORDER BY alias`,
		subject, module,
	)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()

	var aliases []string
	for rows.Next() {
		var alias string
		if err := rows.Scan(&alias); err != nil {
			return nil, err
		}
		aliases = append(aliases, alias)
	}
	return aliases, rows.Err()
}
