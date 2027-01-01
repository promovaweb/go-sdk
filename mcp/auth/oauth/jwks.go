package oauth

import (
	"context"
	"crypto/ecdsa"
	"crypto/ed25519"
	"crypto/elliptic"
	"crypto/rsa"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math/big"
	"net/http"
	"sync"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

const (
	// defaultJWKSTimeout is the HTTP timeout for fetching a remote JWKS document.
	defaultJWKSTimeout = 5 * time.Second
	// defaultJWKSMaxBytes caps a JWKS JSON document size (64 KiB).
	defaultJWKSMaxBytes = 64 * 1024
	// defaultJWKSCacheTTL is how long parsed JWKS keys stay fresh before re-fetching.
	defaultJWKSCacheTTL = time.Hour
	// defaultJWKSMinRefresh bounds how often an unknown kid triggers a JWKS refresh.
	defaultJWKSMinRefresh = 10 * time.Second
)

// JWKSConfig configures NewJWKSKeyFunc for external OAuth/OIDC JWT verification.
type JWKSConfig struct {
	// URL is the HTTPS JWKS endpoint URL (HTTP is allowed only on loopback for tests).
	URL string
	// CacheTTL sets how long cached keys stay fresh (default 1 hour).
	CacheTTL time.Duration
	// MinRefreshInterval bounds refresh frequency on key rotation (default 10 seconds).
	MinRefreshInterval time.Duration
	// Timeout sets the HTTP request timeout (default 5 seconds).
	Timeout time.Duration
	// MaxBytes caps the JWKS response size in bytes (default 64 KiB).
	MaxBytes int64
	// HTTPClient optionally overrides the HTTP client (redirects are still refused).
	HTTPClient *http.Client
	// Now overrides the UTC clock for deterministic tests.
	Now func() time.Time
}

// jwkDocument represents a minimal RFC 7517 JSON Web Key Set.
type jwkDocument struct {
	// Keys holds the list of JWK entries.
	Keys []jwkKey `json:"keys"`
}

// jwkKey holds the public key parameters of one RSA, EC, or OKP (Ed25519) JWK.
type jwkKey struct {
	// Kty is the key type ("RSA", "EC", or "OKP").
	Kty string `json:"kty"`
	// Kid is the key identifier matching the JWT header "kid".
	Kid string `json:"kid"`
	// Use optionally declares the public key use ("sig").
	Use string `json:"use"`
	// N is the base64url-encoded RSA modulus.
	N string `json:"n"`
	// E is the base64url-encoded RSA public exponent.
	E string `json:"e"`
	// Crv is the elliptic curve name ("P-256", "P-384", "P-521", or "Ed25519").
	Crv string `json:"crv"`
	// X is the base64url-encoded EC/OKP X coordinate or Ed25519 public key.
	X string `json:"x"`
	// Y is the base64url-encoded EC Y coordinate.
	Y string `json:"y"`
}

// jwksCache fetches, parses, and caches public verification keys from a JWKS URL.
type jwksCache struct {
	// url is the validated HTTPS (or loopback HTTP) JWKS endpoint.
	url string
	// cacheTTL is the positive cache duration.
	cacheTTL time.Duration
	// minRefresh is the cooldown between forced refreshes on unknown kid.
	minRefresh time.Duration
	// maxBytes caps the JWKS HTTP response body.
	maxBytes int64
	// client performs non-redirecting HTTP GET requests.
	client *http.Client
	// now returns the current UTC time.
	now func() time.Time
	// mu guards keys, fetchedAt, and freshUntil.
	mu sync.Mutex
	// keys maps kid to parsed crypto.PublicKey.
	keys map[string]any
	// fetchedAt records the last successful fetch instant.
	fetchedAt time.Time
	// freshUntil records when cached keys expire.
	freshUntil time.Time
}

// NewJWKSKeyFunc builds a ready-to-use jwt.Keyfunc backed by a remote JWKS
// endpoint with HTTPS enforcement, size/timeout limits, caching, and automatic
// key rotation refresh when an unknown kid is seen.
func NewJWKSKeyFunc(cfg JWKSConfig) (jwt.Keyfunc, error) {
	jwksURL, _, err := ValidatePublicURL(cfg.URL)
	if err != nil {
		return nil, fmt.Errorf("oauth: invalid JWKS URL: %w", err)
	}
	cacheTTL := cfg.CacheTTL
	if cacheTTL <= 0 {
		cacheTTL = defaultJWKSCacheTTL
	}
	minRefresh := cfg.MinRefreshInterval
	if minRefresh <= 0 {
		minRefresh = defaultJWKSMinRefresh
	}
	timeout := cfg.Timeout
	if timeout <= 0 {
		timeout = defaultJWKSTimeout
	}
	maxBytes := cfg.MaxBytes
	if maxBytes <= 0 {
		maxBytes = defaultJWKSMaxBytes
	}
	nowFn := cfg.Now
	if nowFn == nil {
		nowFn = func() time.Time { return time.Now().UTC() }
	}
	httpClient := cfg.HTTPClient
	if httpClient == nil {
		httpClient = &http.Client{Timeout: timeout}
	}
	// Clone client config so redirects are never followed.
	cloned := *httpClient
	cloned.CheckRedirect = func(*http.Request, []*http.Request) error {
		return http.ErrUseLastResponse
	}

	c := &jwksCache{
		url:        jwksURL,
		cacheTTL:   cacheTTL,
		minRefresh: minRefresh,
		maxBytes:   maxBytes,
		client:     &cloned,
		now:        nowFn,
		keys:       make(map[string]any),
	}
	return c.keyFunc, nil
}

// keyFunc resolves the verification key for token's "kid" header, refreshing
// the JWKS cache on expiry or key rotation.
func (c *jwksCache) keyFunc(token *jwt.Token) (any, error) {
	kid, _ := token.Header["kid"].(string)
	if kid == "" {
		return nil, errors.New("oauth: JWT header missing kid")
	}

	now := c.now()
	c.mu.Lock()
	if c.freshUntil.After(now) {
		if key, ok := c.keys[kid]; ok {
			c.mu.Unlock()
			return key, nil
		}
		if !c.fetchedAt.IsZero() && now.Sub(c.fetchedAt) < c.minRefresh {
			c.mu.Unlock()
			return nil, errors.New("oauth: unknown JWT kid")
		}
	}
	c.mu.Unlock()

	if err := c.refresh(); err != nil {
		return nil, err
	}
	c.mu.Lock()
	key, ok := c.keys[kid]
	c.mu.Unlock()
	if !ok {
		return nil, errors.New("oauth: unknown JWT kid")
	}
	return key, nil
}

// refresh fetches and parses the JWKS JSON document into c.keys.
func (c *jwksCache) refresh() error {
	ctx, cancel := context.WithTimeout(context.Background(), c.client.Timeout)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.url, nil) //nolint:gosec // JWKS URL validated by ValidatePublicURL at startup
	if err != nil {
		return err
	}
	req.Header.Set("Accept", "application/json")
	resp, err := c.client.Do(req) //nolint:gosec // redirects disabled, timeout and size capped
	if err != nil {
		return err
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("oauth: JWKS endpoint returned HTTP %d", resp.StatusCode)
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, c.maxBytes+1))
	if err != nil {
		return err
	}
	if int64(len(body)) > c.maxBytes {
		return errors.New("oauth: JWKS document exceeds maximum size")
	}
	var doc jwkDocument
	if err := json.Unmarshal(body, &doc); err != nil {
		return fmt.Errorf("oauth: invalid JWKS JSON: %w", err)
	}
	parsed := make(map[string]any, len(doc.Keys))
	for _, k := range doc.Keys {
		if k.Kid == "" || (k.Use != "" && k.Use != "sig") {
			continue
		}
		if pub, ok := parseJWKPublicKey(k); ok {
			parsed[k.Kid] = pub
		}
	}
	now := c.now()
	c.mu.Lock()
	c.keys = parsed
	c.fetchedAt = now
	c.freshUntil = now.Add(c.cacheTTL)
	c.mu.Unlock()
	return nil
}

// parseJWKPublicKey decodes one RSA, EC, or Ed25519 JWK into its Go stdlib public key.
func parseJWKPublicKey(k jwkKey) (any, bool) {
	switch k.Kty {
	case "RSA":
		nBytes, errN := base64.RawURLEncoding.DecodeString(k.N)
		eBytes, errE := base64.RawURLEncoding.DecodeString(k.E)
		if errN != nil || errE != nil || len(nBytes) == 0 || len(eBytes) == 0 || len(eBytes) > 4 {
			return nil, false
		}
		var e int
		for _, b := range eBytes {
			e = e<<8 | int(b)
		}
		if e < 3 {
			return nil, false
		}
		return &rsa.PublicKey{N: new(big.Int).SetBytes(nBytes), E: e}, true
	case "EC":
		var curve elliptic.Curve
		switch k.Crv {
		case "P-256":
			curve = elliptic.P256()
		case "P-384":
			curve = elliptic.P384()
		case "P-521":
			curve = elliptic.P521()
		default:
			return nil, false
		}
		xBytes, errX := base64.RawURLEncoding.DecodeString(k.X)
		yBytes, errY := base64.RawURLEncoding.DecodeString(k.Y)
		byteLen := (curve.Params().BitSize + 7) / 8
		if errX != nil || errY != nil || len(xBytes) == 0 || len(yBytes) == 0 || len(xBytes) > byteLen || len(yBytes) > byteLen {
			return nil, false
		}
		uncompressed := make([]byte, 1+2*byteLen)
		uncompressed[0] = 0x04
		copy(uncompressed[1+byteLen-len(xBytes):1+byteLen], xBytes)
		copy(uncompressed[1+2*byteLen-len(yBytes):], yBytes)
		pub, err := ecdsa.ParseUncompressedPublicKey(curve, uncompressed)
		if err != nil {
			return nil, false
		}
		return pub, true
	case "OKP":
		if k.Crv != "Ed25519" {
			return nil, false
		}
		raw, err := base64.RawURLEncoding.DecodeString(k.X)
		if err != nil || len(raw) != ed25519.PublicKeySize {
			return nil, false
		}
		return ed25519.PublicKey(raw), true
	default:
		return nil, false
	}
}
