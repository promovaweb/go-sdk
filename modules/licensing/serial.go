// Package licensing provides multi-tenant software license management,
// human-readable checksummed serial keys, seat/machine activations,
// entitlements, and 100% offline Ed25519 token verification.
package licensing

import (
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"fmt"
	"strings"
)

// serialAlphabet is a 32-character unambiguous Base32 alphabet excluding
// visually confusing characters: 0, O, 1, and I.
const serialAlphabet = "23456789ABCDEFGHJKLMNPQRSTUVWXYZ"

const (
	serialGroupLen      = 4
	serialBodyGroups    = 3
	serialChecksumLen   = 4
	serialMinPrefixLen  = 1
	serialMaxPrefixLen  = 16
	serialTotalSegments = 5 // PREFIX + 3 body groups + 1 checksum group
)

var serialCharValid [256]bool

func init() {
	for i := 0; i < len(serialAlphabet); i++ {
		serialCharValid[serialAlphabet[i]] = true
	}
}

// NormalizeKey trims surrounding whitespace and converts key to uppercase.
func NormalizeKey(key string) string {
	return strings.ToUpper(strings.TrimSpace(key))
}

// GenerateKey generates a human-readable license key in the format
// PREFIX-XXXX-XXXX-XXXX-CCCC using an unambiguous Base32 alphabet
// (without 0, O, 1, or I) and an embedded 4-character checksum.
func GenerateKey(prefix string) (string, error) {
	normPrefix, err := normalizeAndValidatePrefix(prefix)
	if err != nil {
		return "", err
	}

	var rnd [serialBodyGroups * serialGroupLen]byte
	if _, err := rand.Read(rnd[:]); err != nil {
		return "", fmt.Errorf("licensing: generate random bytes: %w", err)
	}

	var groups [serialBodyGroups]string
	for g := 0; g < serialBodyGroups; g++ {
		var buf [serialGroupLen]byte
		for i := 0; i < serialGroupLen; i++ {
			// len(serialAlphabet) == 32 divides 256 evenly: zero modulo bias.
			buf[i] = serialAlphabet[rnd[g*serialGroupLen+i]&0x1F]
		}
		groups[g] = string(buf[:])
	}

	body := normPrefix + "-" + groups[0] + "-" + groups[1] + "-" + groups[2]
	checksum := computeSerialChecksum(body)
	return body + "-" + checksum, nil
}

// ValidateKeyFormat validates the structure, character set, and embedded
// checksum of a license key before any database or store lookup.
func ValidateKeyFormat(key string) error {
	if key == "" || strings.TrimSpace(key) != key {
		return fmt.Errorf("%w: key must not be empty or contain surrounding whitespace", ErrInvalidKey)
	}

	upper := strings.ToUpper(key)
	parts := strings.Split(upper, "-")
	if len(parts) != serialTotalSegments {
		return fmt.Errorf("%w: expected format PREFIX-XXXX-XXXX-XXXX-CCCC", ErrInvalidKey)
	}

	if _, err := normalizeAndValidatePrefix(parts[0]); err != nil {
		return err
	}

	for i := 1; i <= serialBodyGroups; i++ {
		if err := validateSerialSegment(parts[i], serialGroupLen); err != nil {
			return err
		}
	}

	if err := validateSerialSegment(parts[4], serialChecksumLen); err != nil {
		return err
	}

	body := parts[0] + "-" + parts[1] + "-" + parts[2] + "-" + parts[3]
	expected := computeSerialChecksum(body)
	if subtle.ConstantTimeCompare([]byte(parts[4]), []byte(expected)) != 1 {
		return ErrInvalidChecksum
	}

	return nil
}

func normalizeAndValidatePrefix(prefix string) (string, error) {
	trimmed := strings.TrimSpace(prefix)
	if trimmed != prefix {
		return "", fmt.Errorf("%w: prefix must not contain surrounding whitespace", ErrInvalidKey)
	}
	upper := strings.ToUpper(trimmed)
	if len(upper) < serialMinPrefixLen || len(upper) > serialMaxPrefixLen {
		return "", fmt.Errorf("%w: prefix length must be between %d and %d", ErrInvalidKey, serialMinPrefixLen, serialMaxPrefixLen)
	}
	for i := 0; i < len(upper); i++ {
		c := upper[i]
		isAlpha := c >= 'A' && c <= 'Z'
		isDigit := c >= '0' && c <= '9'
		if !isAlpha && !isDigit {
			return "", fmt.Errorf("%w: prefix contains invalid character %q", ErrInvalidKey, c)
		}
	}
	return upper, nil
}

func validateSerialSegment(seg string, expectedLen int) error {
	if len(seg) != expectedLen {
		return fmt.Errorf("%w: segment %q must have length %d", ErrInvalidKey, seg, expectedLen)
	}
	for i := 0; i < len(seg); i++ {
		if !serialCharValid[seg[i]] {
			return fmt.Errorf("%w: segment contains disallowed character %q", ErrInvalidKey, seg[i])
		}
	}
	return nil
}

func computeSerialChecksum(body string) string {
	sum := sha256.Sum256([]byte("go-sdk:licensing:v1:" + body))
	// Extract 20 bits (4 x 5 bits) from the first 3 bytes of the digest.
	bits := (uint32(sum[0]) << 16) | (uint32(sum[1]) << 8) | uint32(sum[2])
	var out [serialChecksumLen]byte
	out[0] = serialAlphabet[(bits>>19)&0x1F]
	out[1] = serialAlphabet[(bits>>14)&0x1F]
	out[2] = serialAlphabet[(bits>>9)&0x1F]
	out[3] = serialAlphabet[(bits>>4)&0x1F]
	return string(out[:])
}
