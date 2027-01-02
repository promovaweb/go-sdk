package auth

import (
	"context"
	"errors"
	"slices"
	"strings"
	"time"

	"github.com/promovaweb/go-sdk/core/identity"
	"github.com/promovaweb/go-sdk/core/tenant"
)

// Method identifies how a caller authenticated with the MCP server.
type Method string

const (
	// MethodEnv indicates local STDIO execution configured via environment variables.
	MethodEnv Method = "env"
	// MethodOAuth indicates an OAuth 2.1 Bearer token issued by an authorization server.
	MethodOAuth Method = "oauth"
	// MethodAPIKey indicates an explicit header-based API key with expiration and revocation.
	MethodAPIKey Method = "api_key"
)

const (
	// ScopeRead grants access to read-only tools.
	ScopeRead = "read"
	// ScopeWrite grants access to non-destructive write tools.
	ScopeWrite = "write"
	// ScopeBulkWrite grants access to high-impact bulk write tools (such as campaigns).
	ScopeBulkWrite = "bulk_write"
	// ScopeDelete grants access to destructive single-item delete tools.
	ScopeDelete = "delete"
	// ScopeBulkDelete grants access to bulk destructive tools.
	ScopeBulkDelete = "bulk_delete"
)

var (
	// ErrUnauthorized reports missing, invalid, expired, or revoked credentials.
	ErrUnauthorized = errors.New("auth: unauthorized")
	// ErrForbidden reports valid credentials that lack the required scope.
	ErrForbidden = errors.New("auth: forbidden")
	// ErrNotFound reports a requested client, grant, key, user, or account does not exist.
	ErrNotFound = errors.New("auth: not found")
	// ErrConflict reports a duplicate user, client, or unique resource.
	ErrConflict = errors.New("auth: conflict")
)

// Identity represents the authenticated principal bound to a request context.
type Identity struct {
	// Subject is the opaque identifier of the authenticated user or local operator.
	Subject string
	// TenantID optionally scopes the authenticated principal to a validated tenant.
	TenantID string
	// ClientID identifies the OAuth client or MCP client application.
	ClientID string
	// Method records how this identity was established.
	Method Method
	// Scopes lists the permission scopes granted to this credential.
	Scopes []string
	// ExpiresAt records when the credential expires; zero means no expiration.
	ExpiresAt time.Time
}

// Actor converts an MCP auth.Identity into a go-sdk identity.Actor.
func (i Identity) Actor() identity.Actor {
	if strings.TrimSpace(i.Subject) == "" {
		return identity.Anonymous()
	}
	actorType := identity.TypeUser
	switch i.Method {
	case MethodAPIKey:
		actorType = identity.TypeService
	case MethodEnv:
		if i.Subject == "local" {
			actorType = identity.TypeSystem
		}
	}
	var meta map[string]string
	if i.ClientID != "" || i.Method != "" {
		meta = make(map[string]string, 2)
		if i.ClientID != "" {
			meta["client_id"] = i.ClientID
		}
		if i.Method != "" {
			meta["auth_method"] = string(i.Method)
		}
	}
	return identity.Actor{
		ID:       i.Subject,
		Type:     actorType,
		TenantID: i.TenantID,
		Scopes:   slices.Clone(i.Scopes),
		Metadata: meta,
	}
}

// IdentityFromActor converts a go-sdk identity.Actor into an MCP auth.Identity.
func IdentityFromActor(actor identity.Actor) Identity {
	method := MethodOAuth
	if actor.Metadata != nil {
		if raw := strings.TrimSpace(actor.Metadata["auth_method"]); raw != "" {
			method = Method(raw)
		}
	}
	if method == MethodOAuth {
		switch actor.Type {
		case identity.TypeService:
			method = MethodAPIKey
		case identity.TypeSystem:
			method = MethodEnv
		}
	}
	var clientID string
	if actor.Metadata != nil {
		clientID = actor.Metadata["client_id"]
	}
	return Identity{
		Subject:  actor.ID,
		TenantID: actor.TenantID,
		ClientID: clientID,
		Method:   method,
		Scopes:   slices.Clone(actor.Scopes),
	}
}

// EnrichContext binds id, its derived identity.Actor, and any validated tenant
// ID onto ctx so downstream tool, resource, prompt, and HTTP handlers can read
// them via auth.IdentityFromContext, identity.FromContext, and tenant.FromContext.
func EnrichContext(ctx context.Context, id Identity) context.Context {
	if ctx == nil {
		ctx = context.Background()
	}
	tenantID := strings.TrimSpace(id.TenantID)
	if tenantID == "" {
		if existingTenant, ok := tenant.FromContext(ctx); ok {
			tenantID = existingTenant
			id.TenantID = existingTenant
		}
	}
	if tenantID != "" {
		if derived, err := tenant.WithTenant(ctx, tenantID); err == nil {
			ctx = derived
		}
	}

	ctx = ContextWithIdentity(ctx, id)

	actor := id.Actor()
	if existing, ok := identity.FromContext(ctx); ok && existing.IsAuthenticated() && existing.ID == actor.ID {
		if existing.TenantID == "" && tenantID != "" {
			existing.TenantID = tenantID
		}
		if len(existing.Scopes) == 0 && len(actor.Scopes) > 0 {
			existing.Scopes = slices.Clone(actor.Scopes)
		}
		ctx = identity.WithActor(ctx, existing)
	} else {
		ctx = identity.WithActor(ctx, actor)
	}
	return ctx
}

// HasScope reports whether the identity carries the given permission scope.
func (i Identity) HasScope(scope string) bool {
	return slices.Contains(i.Scopes, scope)
}

// Expired reports whether the identity is past its expiration time at now.
func (i Identity) Expired(now time.Time) bool {
	if i.ExpiresAt.IsZero() {
		return false
	}
	return !now.Before(i.ExpiresAt)
}

// identityContextKey is the unexported context key used to store an Identity.
type identityContextKey struct{}

// ContextWithIdentity returns a derived context carrying the authenticated identity.
func ContextWithIdentity(ctx context.Context, id Identity) context.Context {
	return context.WithValue(ctx, identityContextKey{}, id)
}

// IdentityFromContext extracts the authenticated identity from ctx, if present.
func IdentityFromContext(ctx context.Context) (Identity, bool) {
	id, ok := ctx.Value(identityContextKey{}).(Identity)
	return id, ok
}

// TokenVerifier validates an OAuth 2.1 Bearer access token and returns the
// corresponding authenticated identity.
type TokenVerifier interface {
	// VerifyToken validates token for the current request context.
	VerifyToken(ctx context.Context, token string) (Identity, error)
}

// APIKeyValidator validates an explicit header-based access key.
type APIKeyValidator interface {
	// ValidateAPIKey checks key validity, expiration, and revocation status.
	ValidateAPIKey(ctx context.Context, key string) (Identity, error)
}

// SessionAuthenticator bridges a host application's existing login session
// into the embedded OAuth consent flow.
type SessionAuthenticator interface {
	// AuthenticateSession resolves an existing application session credential
	// into an authenticated identity.
	AuthenticateSession(ctx context.Context, credential string) (Identity, error)
}

// UserRecord stores a local user account for the embedded OAuth login screen.
type UserRecord struct {
	// Subject is the opaque user identifier bound to issued grants.
	Subject string
	// Username is the login identifier (case-insensitive normalized).
	Username string
	// PasswordHash is the Argon2id password hash; never plaintext.
	PasswordHash string
	// Disabled prevents login and marks the account inactive.
	Disabled bool
	// CreatedAt records when the user was created.
	CreatedAt time.Time
}

// BrowserSessionRecord stores a server-side browser login session for the
// embedded OAuth consent flow.
type BrowserSessionRecord struct {
	// TokenHash is the SHA-256 hash of the session cookie token.
	TokenHash string
	// Subject is the authenticated user's opaque subject identifier.
	Subject string
	// Username is the display username of the authenticated user.
	Username string
	// ExpiresAt records when the browser session expires.
	ExpiresAt time.Time
}

// ClientRecord stores metadata for a registered OAuth 2.1 client.
type ClientRecord struct {
	// ClientID is the unique identifier or CIMD URL of the OAuth client.
	ClientID string
	// Name is the human-readable client name shown on consent screens.
	Name string
	// SecretHash is the SHA-256 hash of the client secret for confidential clients.
	SecretHash string
	// RedirectURIs lists the allowed OAuth callback URLs for this client.
	RedirectURIs []string
	// TokenEndpointAuthMethod records how the client authenticates at the token endpoint.
	TokenEndpointAuthMethod string
	// JWKSURI is the optional HTTPS JWKS URL declared by a CIMD private_key_jwt client.
	JWKSURI string
	// JWKS is the optional inline JWK Set JSON declared by a CIMD private_key_jwt client.
	JWKS []byte
	// Dynamic marks clients registered via DCR so unused ones can be expired.
	Dynamic bool
	// LastUsedAt records when the client last completed an OAuth interaction; zero if never used.
	LastUsedAt time.Time
	// CreatedAt records when the client was registered.
	CreatedAt time.Time
}

// CodeRecord stores a short-lived, single-use OAuth 2.1 authorization code.
type CodeRecord struct {
	// CodeHash is the SHA-256 hash of the authorization code.
	CodeHash string
	// ClientID is the OAuth client that requested this code.
	ClientID string
	// Subject is the opaque user identifier who approved the request.
	Subject string
	// RedirectURI is the exact redirect_uri presented at /oauth/authorize.
	RedirectURI string
	// CodeChallenge is the PKCE S256 challenge bound to this code.
	CodeChallenge string
	// Resource is the RFC 8707 resource indicator bound to this code.
	Resource string
	// Scopes lists the scopes approved by the user on the consent screen.
	Scopes []string
	// ExpiresAt records when the authorization code expires.
	ExpiresAt time.Time
}

// GrantRecord stores an issued OAuth 2.1 authorization grant and token hashes.
type GrantRecord struct {
	// ID uniquely identifies the authorization grant.
	ID string
	// AuthCodeHash links this grant to the authorization code that issued it so
	// code replay revokes all tokens derived from that code.
	AuthCodeHash string
	// Subject is the opaque user identifier who approved the grant.
	Subject string
	// ClientID is the OAuth client that owns this grant.
	ClientID string
	// Resource is the RFC 8707 resource indicator bound to this grant.
	Resource string
	// Scopes lists the granted permission scopes.
	Scopes []string
	// AccessTokenHash is the SHA-256 hash of the active access token.
	AccessTokenHash string
	// RefreshTokenHash is the SHA-256 hash of the active refresh token.
	RefreshTokenHash string
	// AccessExpiresAt records when the active access token expires.
	AccessExpiresAt time.Time
	// RefreshExpiresAt records when the refresh token expires.
	RefreshExpiresAt time.Time
	// MaxExpiresAt is the absolute maximum lifetime of this grant across refreshes.
	MaxExpiresAt time.Time
	// RevokedAt records when the grant was revoked; zero when active.
	RevokedAt time.Time
}

// RotateParams carries all inputs validated atomically inside Store.RotateGrant.
type RotateParams struct {
	// OldRefreshHash is the SHA-256 hash of the presented refresh token.
	OldRefreshHash string
	// ClientID is the authenticated OAuth client requesting the refresh.
	ClientID string
	// Resource optionally verifies the RFC 8707 resource indicator before rotating.
	Resource string
	// RequestedScopes optionally narrows the grant scopes (expanding scopes is rejected).
	RequestedScopes []string
	// NewAccessHash is the SHA-256 hash of the newly issued access token.
	NewAccessHash string
	// NewRefreshHash is the SHA-256 hash of the newly issued refresh token.
	NewRefreshHash string
	// AccessExpiresAt is the expiration of the newly issued access token.
	AccessExpiresAt time.Time
	// RefreshExpiresAt is the expiration of the newly issued refresh token.
	RefreshExpiresAt time.Time
	// Now is the current UTC timestamp.
	Now time.Time
}

// APIKeyRecord stores metadata and hashed material for a header-based API key.
type APIKeyRecord struct {
	// ID uniquely identifies the API key record.
	ID string
	// Subject is the opaque owner of the API key.
	Subject string
	// Name is the human-readable label chosen by the owner.
	Name string
	// KeyHash is the SHA-256 hash of the API key secret.
	KeyHash string
	// Scopes lists the permission scopes granted to this key.
	Scopes []string
	// CreatedAt records when the key was issued.
	CreatedAt time.Time
	// ExpiresAt records when the key expires.
	ExpiresAt time.Time
	// LastUsedAt records the last time the key authenticated a request.
	LastUsedAt time.Time
	// RevokedAt records when the key was revoked; zero when active.
	RevokedAt time.Time
}

// AccountRecord links an authenticated user to a named external API account.
type AccountRecord struct {
	// Subject is the opaque user identifier that owns this account.
	Subject string
	// Module is the MCP module name (for example, an SDK identifier).
	Module string
	// Alias is the user-facing account alias exposed to tools.
	Alias string
	// EncryptedPayload holds encrypted account credentials; never plaintext.
	EncryptedPayload []byte
	// UpdatedAt records the last time the account record changed.
	UpdatedAt time.Time
}

// Store defines the persistence contract required by HTTP OAuth 2.1, API keys,
// embedded login sessions, and multi-account isolation.
type Store interface {
	// GetUser loads a local user by normalized username.
	GetUser(ctx context.Context, username string) (UserRecord, error)
	// SaveUser persists a new local user, returning ErrConflict if username exists.
	SaveUser(ctx context.Context, user UserRecord) error
	// UpdateUserPassword replaces the Argon2id password hash of username.
	UpdateUserPassword(ctx context.Context, username, passwordHash string) error
	// SetUserDisabled enables or disables login for username.
	SetUserDisabled(ctx context.Context, username string, disabled bool) error
	// CountUsers returns the number of registered local users.
	CountUsers(ctx context.Context) (int, error)

	// SaveSession persists a browser login session.
	SaveSession(ctx context.Context, session BrowserSessionRecord) error
	// GetSessionByHash loads a browser login session by its SHA-256 token hash.
	GetSessionByHash(ctx context.Context, tokenHash string) (BrowserSessionRecord, error)
	// DeleteSession removes a browser login session by its SHA-256 token hash.
	DeleteSession(ctx context.Context, tokenHash string) error
	// RevokeUserSessions removes all browser login sessions belonging to subject.
	RevokeUserSessions(ctx context.Context, subject string) error

	// GetClient loads a registered OAuth client by its client ID.
	GetClient(ctx context.Context, clientID string) (ClientRecord, error)
	// SaveClient persists a new or updated OAuth client registration.
	SaveClient(ctx context.Context, client ClientRecord) error
	// TouchClientLastUsed updates LastUsedAt for clientID.
	TouchClientLastUsed(ctx context.Context, clientID string, usedAt time.Time) error
	// CountDynamicClients returns the number of active dynamically registered clients.
	CountDynamicClients(ctx context.Context) (int, error)
	// PruneUnusedDynamicClients deletes dynamically registered clients never used
	// whose CreatedAt is before cutoff.
	PruneUnusedDynamicClients(ctx context.Context, cutoff time.Time) error

	// SaveAuthCode persists a single-use authorization code.
	SaveAuthCode(ctx context.Context, code CodeRecord) error
	// ConsumeAuthCode atomically validates, marks used, and returns an authorization code.
	// If the code was already used, it revokes all grants derived from codeHash and returns ErrUnauthorized.
	ConsumeAuthCode(ctx context.Context, codeHash string, now time.Time) (CodeRecord, error)

	// GetGrantByAccessHash looks up a grant by the SHA-256 hash of its active access token.
	GetGrantByAccessHash(ctx context.Context, tokenHash string) (GrantRecord, error)
	// GetGrantByRefreshHash looks up a grant by the SHA-256 hash of its active refresh token.
	GetGrantByRefreshHash(ctx context.Context, tokenHash string) (GrantRecord, error)
	// SaveGrant persists a new authorization grant.
	SaveGrant(ctx context.Context, grant GrantRecord) error
	// RotateGrant atomically validates client, resource, scope narrowing, and max lifetime,
	// then rotates the refresh token inside one transaction. If OldRefreshHash was previously
	// rotated, it revokes the entire grant and returns reused=true with ErrUnauthorized.
	RotateGrant(ctx context.Context, params RotateParams) (grant GrantRecord, reused bool, err error)
	// RevokeGrant marks an authorization grant as revoked immediately.
	RevokeGrant(ctx context.Context, grantID string, revokedAt time.Time) error
	// RevokeUserGrants revokes all authorization grants belonging to subject.
	RevokeUserGrants(ctx context.Context, subject string, revokedAt time.Time) error

	// SaveAPIKey persists a new header-based API key record.
	SaveAPIKey(ctx context.Context, key APIKeyRecord) error
	// GetAPIKeyByHash looks up a header-based API key by its SHA-256 hash.
	GetAPIKeyByHash(ctx context.Context, keyHash string) (APIKeyRecord, error)
	// TouchAPIKeyLastUsed updates the LastUsedAt timestamp of an API key.
	TouchAPIKeyLastUsed(ctx context.Context, keyID string, usedAt time.Time) error
	// RevokeAPIKey marks a header-based API key as revoked immediately.
	RevokeAPIKey(ctx context.Context, keyID string, revokedAt time.Time) error
	// ListAPIKeys returns all API key records owned by subject.
	ListAPIKeys(ctx context.Context, subject string) ([]APIKeyRecord, error)

	// SaveAccount persists an encrypted external account record.
	SaveAccount(ctx context.Context, account AccountRecord) error
	// ListAccounts returns the account aliases owned by subject for module.
	ListAccounts(ctx context.Context, subject, module string) ([]string, error)
}
