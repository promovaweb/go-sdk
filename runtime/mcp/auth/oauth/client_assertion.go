package oauth

import (
	"context"
	"encoding/json"
	"errors"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/promovaweb/go-sdk/runtime/mcp/auth"
)

const (
	// clientAssertionTypeJWT is the RFC 7523 client_assertion_type for private_key_jwt.
	clientAssertionTypeJWT = "urn:ietf:params:oauth:client-assertion-type:jwt-bearer"
	// clientAssertionLeeway is the 30-second clock skew tolerance for exp, nbf, and iat.
	clientAssertionLeeway = 30 * time.Second
	// maxClientAssertionTTL caps how far in the future exp may be (10 minutes).
	maxClientAssertionTTL = 10 * time.Minute
	// maxTrackedJTIs caps the total in-memory JTI replay cache size across all clients.
	maxTrackedJTIs = 4096
	// maxTrackedJTIsPerClient caps tracked JTIs per client so one client cannot starve others.
	maxTrackedJTIsPerClient = 512
)

// jtiReplayCache tracks single-use JWT IDs ("jti") for private_key_jwt client
// assertions until exp + leeway so assertions cannot be replayed. When full
// (globally or per client), it fails closed by rejecting new assertions rather
// than evicting active entries.
type jtiReplayCache struct {
	// mu guards seen and total.
	mu sync.Mutex
	// maxTotal caps total entries across all clients.
	maxTotal int
	// maxPerClient caps entries for any single clientID.
	maxPerClient int
	// seen maps clientID -> jti -> expiration instant (exp + leeway).
	seen map[string]map[string]time.Time
	// total tracks the total number of active entries across all clients.
	total int
}

// newJTIReplayCache creates an empty bounded JTI replay cache with default limits.
func newJTIReplayCache() *jtiReplayCache {
	return &jtiReplayCache{
		maxTotal:     maxTrackedJTIs,
		maxPerClient: maxTrackedJTIsPerClient,
		seen:         make(map[string]map[string]time.Time),
	}
}

// markIfUnused atomically records (clientID, jti) until expiresAt.
// It returns false if the jti was already seen or if the global or per-client
// cache limit is reached (fail-closed).
func (c *jtiReplayCache) markIfUnused(clientID, jti string, expiresAt, now time.Time) bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	for cid, entries := range c.seen {
		for id, exp := range entries {
			if !now.Before(exp) {
				delete(entries, id)
				c.total--
			}
		}
		if len(entries) == 0 {
			delete(c.seen, cid)
		}
	}
	entries := c.seen[clientID]
	if _, exists := entries[jti]; exists {
		return false
	}
	if c.total >= c.maxTotal || len(entries) >= c.maxPerClient {
		return false
	}
	if entries == nil {
		entries = make(map[string]time.Time)
		c.seen[clientID] = entries
	}
	entries[jti] = expiresAt
	c.total++
	return true
}

// extractAssertionClientID reads the unverified "sub" claim from a JWT client
// assertion when the client omits the redundant client_id form parameter (RFC 7523 §2.2).
func extractAssertionClientID(assertion string) string {
	parser := jwt.NewParser()
	var claims jwt.RegisteredClaims
	if _, _, err := parser.ParseUnverified(assertion, &claims); err != nil {
		return ""
	}
	return strings.TrimSpace(claims.Subject)
}

// parseClientJWKS decodes raw JWK Set JSON into a map of kid -> public key.
func parseClientJWKS(raw []byte) (map[string]any, error) {
	var doc jwkDocument
	if err := json.Unmarshal(raw, &doc); err != nil {
		return nil, err
	}
	keys := make(map[string]any, len(doc.Keys))
	for _, k := range doc.Keys {
		if k.Use != "" && k.Use != "sig" {
			continue
		}
		if pub, ok := parseJWKPublicKey(k); ok {
			keys[k.Kid] = pub
		}
	}
	return keys, nil
}

// verifyPrivateKeyJWT validates an RFC 7523 private_key_jwt client assertion:
// asymmetric signature from the client's JWKS (inline or SSRF-protected jwks_uri),
// exact iss == sub == client.ClientID, aud matching tokenEndpointURL or issuerURL,
// 30-second leeway on exp/nbf/iat, exp at most 10 minutes ahead, and single-use
// jti kept until exp + 30 seconds.
func (s *Server) verifyPrivateKeyJWT(ctx context.Context, client auth.ClientRecord, assertion string) bool {
	if strings.TrimSpace(assertion) == "" {
		return false
	}
	var jwksRaw []byte
	if len(client.JWKS) > 0 {
		jwksRaw = client.JWKS
	} else if client.JWKSURI != "" {
		fetched, err := s.cimd.FetchJWKS(ctx, client.JWKSURI)
		if err != nil {
			return false
		}
		jwksRaw = fetched
	} else {
		return false
	}
	keys, err := parseClientJWKS(jwksRaw)
	if err != nil || len(keys) == 0 {
		return false
	}

	now := s.now()
	var claims jwt.RegisteredClaims
	tok, err := jwt.ParseWithClaims(
		assertion,
		&claims,
		func(t *jwt.Token) (any, error) {
			kid, _ := t.Header["kid"].(string)
			if pub, ok := keys[kid]; ok {
				return pub, nil
			}
			if kid == "" && len(keys) == 1 {
				for _, pub := range keys {
					return pub, nil
				}
			}
			return nil, errors.New("oauth: unknown client JWK kid")
		},
		jwt.WithValidMethods(defaultAllowedJWTAlgs),
		jwt.WithExpirationRequired(),
		jwt.WithLeeway(clientAssertionLeeway),
		jwt.WithTimeFunc(func() time.Time { return now }),
	)
	if err != nil || !tok.Valid {
		return false
	}
	if claims.Issuer != client.ClientID || claims.Subject != client.ClientID {
		return false
	}
	tokenEndpoint := s.publicURL + "/oauth/token"
	if !slices.Contains(claims.Audience, tokenEndpoint) && !slices.Contains(claims.Audience, s.publicURL) {
		return false
	}
	jti := strings.TrimSpace(claims.ID)
	if jti == "" || claims.ExpiresAt == nil {
		return false
	}
	if claims.ExpiresAt.After(now.Add(maxClientAssertionTTL)) {
		return false
	}
	return s.jtiCache.markIfUnused(client.ClientID, jti, claims.ExpiresAt.Add(clientAssertionLeeway), now)
}
