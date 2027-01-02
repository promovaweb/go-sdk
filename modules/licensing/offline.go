package licensing

import (
	"crypto/ed25519"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"time"
)

// OfflineClaims carries signed license entitlements for 100% offline verification.
type OfflineClaims struct {
	LicenseID    string    `json:"license_id"`
	Key          string    `json:"key"`
	Product      string    `json:"product"`
	Plan         string    `json:"plan"`
	Fingerprint  string    `json:"fingerprint"`
	Entitlements []string  `json:"entitlements,omitempty"`
	IssuedAt     time.Time `json:"issued_at"`
	ExpiresAt    time.Time `json:"expires_at"`
}

// GenerateKeyPair generates a new Ed25519 public/private key pair for signing
// and verifying offline license tokens.
func GenerateKeyPair() (ed25519.PublicKey, ed25519.PrivateKey, error) {
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		return nil, nil, fmt.Errorf("licensing: generate ed25519 key pair: %w", err)
	}
	return pub, priv, nil
}

// SignOfflineToken serializes claims as JSON, encodes them with base64url (no padding),
// signs the encoded payload with priv (Ed25519), and returns "<payload>.<sig>".
func SignOfflineToken(priv ed25519.PrivateKey, claims OfflineClaims) (string, error) {
	if len(priv) != ed25519.PrivateKeySize {
		return "", fmt.Errorf("%w: invalid ed25519 private key size", ErrInvalidToken)
	}
	if strings.TrimSpace(claims.LicenseID) == "" {
		return "", fmt.Errorf("%w: license_id is required", ErrInvalidToken)
	}
	if strings.TrimSpace(claims.Key) == "" {
		return "", fmt.Errorf("%w: key is required", ErrInvalidToken)
	}
	if claims.ExpiresAt.IsZero() {
		return "", fmt.Errorf("%w: expires_at is required", ErrInvalidToken)
	}

	norm := claims
	if norm.IssuedAt.IsZero() {
		norm.IssuedAt = time.Now().UTC()
	} else {
		norm.IssuedAt = norm.IssuedAt.UTC()
	}
	norm.ExpiresAt = norm.ExpiresAt.UTC()
	norm.Entitlements = slices.Clone(claims.Entitlements)

	raw, err := json.Marshal(norm)
	if err != nil {
		return "", fmt.Errorf("%w: marshal claims: %v", ErrInvalidToken, err)
	}

	payloadPart := base64.RawURLEncoding.EncodeToString(raw)
	sig := ed25519.Sign(priv, []byte(payloadPart))
	sigPart := base64.RawURLEncoding.EncodeToString(sig)

	return payloadPart + "." + sigPart, nil
}

// VerifyOfflineToken verifies an Ed25519-signed offline token and checks its
// expiration against now without any network or database dependency.
func VerifyOfflineToken(pub ed25519.PublicKey, token string, now time.Time) (OfflineClaims, error) {
	if len(pub) != ed25519.PublicKeySize {
		return OfflineClaims{}, fmt.Errorf("%w: invalid ed25519 public key size", ErrInvalidToken)
	}
	if token == "" {
		return OfflineClaims{}, fmt.Errorf("%w: token is empty", ErrInvalidToken)
	}

	parts := strings.Split(token, ".")
	if len(parts) != 2 || parts[0] == "" || parts[1] == "" {
		return OfflineClaims{}, fmt.Errorf("%w: expected <payload>.<sig>", ErrInvalidToken)
	}

	sig, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil || len(sig) != ed25519.SignatureSize {
		return OfflineClaims{}, ErrInvalidSignature
	}

	if !ed25519.Verify(pub, []byte(parts[0]), sig) {
		return OfflineClaims{}, ErrInvalidSignature
	}

	raw, err := base64.RawURLEncoding.DecodeString(parts[0])
	if err != nil {
		return OfflineClaims{}, fmt.Errorf("%w: decode payload: %v", ErrInvalidToken, err)
	}

	var claims OfflineClaims
	if err := json.Unmarshal(raw, &claims); err != nil {
		return OfflineClaims{}, fmt.Errorf("%w: unmarshal claims: %v", ErrInvalidToken, err)
	}

	if now.IsZero() {
		now = time.Now().UTC()
	}
	if claims.ExpiresAt.IsZero() || !now.Before(claims.ExpiresAt) {
		return OfflineClaims{}, ErrTokenExpired
	}

	return claims, nil
}
