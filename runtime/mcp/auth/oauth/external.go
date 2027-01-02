package oauth

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/promovaweb/go-sdk/runtime/mcp/auth"
)

// defaultAllowedJWTAlgs lists the safe asymmetric JWT signature algorithms
// accepted by ExternalVerifier when AllowedAlgs is not specified.
var defaultAllowedJWTAlgs = []string{"RS256", "ES256", "EdDSA"}

// ScopeMapper translates scopes from an external identity provider into
// go-sdk-mcp permission scopes ("read", "write", "delete", "bulk_delete").
type ScopeMapper func(rawScopes []string) []string

// ExternalConfig configures Mode 3 (external OAuth 2.1 / OIDC identity provider)
// where go-sdk-mcp acts strictly as a protected resource server.
type ExternalConfig struct {
	// Issuer is the expected exact "iss" claim of the external identity provider.
	Issuer string
	// Audience is the expected "aud" claim (typically the MCP resource URL).
	Audience string
	// AllowedAlgs restricts accepted JWT signing algorithms; "none" is always refused.
	AllowedAlgs []string
	// KeyFunc returns the verification key for a parsed JWT header (see NewJWKSKeyFunc).
	KeyFunc jwt.Keyfunc
	// ScopeMapper maps external provider scopes to go-sdk-mcp scopes.
	// When nil, authenticated callers receive read-only scope ("read") by default.
	ScopeMapper ScopeMapper
	// Now returns the current UTC time; overridable in tests.
	Now func() time.Time
}

// ExternalVerifier validates JWT Bearer access tokens issued by an external
// OAuth/OIDC provider (Auth0, Keycloak, Cognito, Laravel Passport, etc.).
type ExternalVerifier struct {
	// issuer is the expected JWT issuer.
	issuer string
	// audience is the expected JWT audience.
	audience string
	// allowedAlgs is the validated non-empty allowlist of JWT algorithms.
	allowedAlgs []string
	// keyFunc supplies the cryptographic verification key.
	keyFunc jwt.Keyfunc
	// scopeMapper translates external scopes into go-sdk-mcp scopes.
	scopeMapper ScopeMapper
	// now returns the current UTC time.
	now func() time.Time
}

// NewExternalVerifier validates cfg and constructs an ExternalVerifier.
// It rejects missing issuer, audience, or keyFunc, and always refuses "none".
func NewExternalVerifier(cfg ExternalConfig) (*ExternalVerifier, error) {
	if strings.TrimSpace(cfg.Issuer) == "" {
		return nil, errors.New("oauth: external Issuer must not be empty")
	}
	if strings.TrimSpace(cfg.Audience) == "" {
		return nil, errors.New("oauth: external Audience must not be empty")
	}
	if cfg.KeyFunc == nil {
		return nil, errors.New("oauth: external KeyFunc must not be nil")
	}
	algs := cfg.AllowedAlgs
	if len(algs) == 0 {
		algs = defaultAllowedJWTAlgs
	}
	cleanAlgs := make([]string, 0, len(algs))
	for _, alg := range algs {
		trimmed := strings.TrimSpace(alg)
		if trimmed == "" || strings.EqualFold(trimmed, "none") {
			return nil, fmt.Errorf("oauth: disallowed JWT algorithm %q", alg)
		}
		cleanAlgs = append(cleanAlgs, trimmed)
	}
	nowFn := cfg.Now
	if nowFn == nil {
		nowFn = func() time.Time { return time.Now().UTC() }
	}
	return &ExternalVerifier{
		issuer:      strings.TrimSpace(cfg.Issuer),
		audience:    strings.TrimSpace(cfg.Audience),
		allowedAlgs: cleanAlgs,
		keyFunc:     cfg.KeyFunc,
		scopeMapper: cfg.ScopeMapper,
		now:         nowFn,
	}, nil
}

// VerifyToken validates token's algorithm, signature, issuer, audience, expiration,
// and not-before claims, returning the authenticated auth.Identity.
func (v *ExternalVerifier) VerifyToken(_ context.Context, tokenStr string) (auth.Identity, error) {
	if strings.TrimSpace(tokenStr) == "" {
		return auth.Identity{}, auth.ErrUnauthorized
	}
	claims := jwt.MapClaims{}
	parsed, err := jwt.ParseWithClaims(
		tokenStr,
		claims,
		v.keyFunc,
		jwt.WithValidMethods(v.allowedAlgs),
		jwt.WithIssuer(v.issuer),
		jwt.WithAudience(v.audience),
		jwt.WithExpirationRequired(),
		jwt.WithTimeFunc(v.now),
	)
	if err != nil || !parsed.Valid {
		return auth.Identity{}, auth.ErrUnauthorized
	}
	sub, err := claims.GetSubject()
	if err != nil || strings.TrimSpace(sub) == "" {
		return auth.Identity{}, auth.ErrUnauthorized
	}
	exp, _ := claims.GetExpirationTime()
	clientID, _ := claims["client_id"].(string)
	if clientID == "" {
		clientID, _ = claims["azp"].(string)
	}

	rawScopes := extractJWTScopes(claims)
	var scopes []string
	if v.scopeMapper != nil {
		scopes = filterValidScopes(v.scopeMapper(rawScopes))
	} else {
		scopes = []string{auth.ScopeRead}
	}
	return auth.Identity{
		Subject:   sub,
		ClientID:  clientID,
		Method:    auth.MethodOAuth,
		Scopes:    scopes,
		ExpiresAt: exp.UTC(),
	}, nil
}

// filterValidScopes retains only recognized go-sdk-mcp scopes without duplicates.
func filterValidScopes(in []string) []string {
	valid := []string{auth.ScopeRead, auth.ScopeWrite, auth.ScopeBulkWrite, auth.ScopeDelete, auth.ScopeBulkDelete}
	out := make([]string, 0, len(in))
	for _, sc := range in {
		if slices.Contains(valid, sc) && !slices.Contains(out, sc) {
			out = append(out, sc)
		}
	}
	return out
}

// extractJWTScopes parses standard OAuth "scope" (space-separated string) or
// "scp" (string or string slice) claims into deduplicated scopes.
func extractJWTScopes(claims jwt.MapClaims) []string {
	var raw []string
	if s, ok := claims["scope"].(string); ok {
		raw = append(raw, strings.Fields(s)...)
	}
	switch scp := claims["scp"].(type) {
	case string:
		raw = append(raw, strings.Fields(scp)...)
	case []any:
		for _, item := range scp {
			if s, ok := item.(string); ok {
				raw = append(raw, s)
			}
		}
	}
	var out []string
	for _, sc := range raw {
		if !slices.Contains(out, sc) {
			out = append(out, sc)
		}
	}
	return out
}
