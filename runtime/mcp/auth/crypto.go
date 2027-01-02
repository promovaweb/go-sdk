package auth

import (
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/hex"
	"regexp"
)

// codeVerifierPattern matches RFC 7636 PKCE code verifiers (43 to 128 unreserved characters).
var codeVerifierPattern = regexp.MustCompile(`^[A-Za-z0-9\-._~]{43,128}$`)

// codeChallengePattern matches base64url-encoded SHA-256 PKCE code challenges (43 characters).
var codeChallengePattern = regexp.MustCompile(`^[A-Za-z0-9\-_]{43}$`)

// RandomSecret returns an opaque base64url-encoded random secret of byteCount bytes.
func RandomSecret(byteCount int) string {
	buf := make([]byte, byteCount)
	_, _ = rand.Read(buf)
	return base64.RawURLEncoding.EncodeToString(buf)
}

// SHA256Hex returns the lowercase hexadecimal SHA-256 digest of value.
func SHA256Hex(value string) string {
	sum := sha256.Sum256([]byte(value))
	return hex.EncodeToString(sum[:])
}

// SafeEqual compares a and b in constant time without leaking where they differ.
func SafeEqual(a, b string) bool {
	left := []byte(a)
	right := []byte(b)
	if len(left) != len(right) {
		_ = subtle.ConstantTimeCompare(left, left)
		return false
	}
	return subtle.ConstantTimeCompare(left, right) == 1
}

// PKCES256 computes the RFC 7636 S256 challenge: base64url(SHA-256(verifier)).
func PKCES256(verifier string) string {
	sum := sha256.Sum256([]byte(verifier))
	return base64.RawURLEncoding.EncodeToString(sum[:])
}

// IsCodeVerifier reports whether value is a valid RFC 7636 PKCE code verifier.
func IsCodeVerifier(value string) bool {
	return codeVerifierPattern.MatchString(value)
}

// IsCodeChallenge reports whether value is a valid PKCE S256 code challenge.
func IsCodeChallenge(value string) bool {
	return codeChallengePattern.MatchString(value)
}
