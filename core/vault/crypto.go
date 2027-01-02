package vault

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/hkdf"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"io"
	"regexp"
	"strings"
)

const (
	vaultAlgorithm = "aes-256-gcm"
	// KeySize is the required length in bytes of an AES-256 master key.
	KeySize = 32
	ivSize  = 12
	tagSize = 16
)

var hexKeyPattern = regexp.MustCompile(`^[0-9a-fA-F]{64}$`)

// EncryptedEnvelope is the serialized JSON envelope stored in credentials.json.
type EncryptedEnvelope struct {
	Version   int    `json:"version"`
	Algorithm string `json:"algorithm"`
	IV        string `json:"iv"`
	Tag       string `json:"tag"`
	Data      string `json:"data"`
}

// MasterKeySource identifies where the active master key comes from.
type MasterKeySource string

const (
	// MasterKeyEnv indicates the key is supplied via environment variable.
	MasterKeyEnv MasterKeySource = "env"
	// MasterKeyFile indicates the key is stored in master.key on disk.
	MasterKeyFile MasterKeySource = "file"
	// MasterKeyNone indicates no master key currently exists.
	MasterKeyNone MasterKeySource = "none"
)

// GenerateKey generates a cryptographically random 32-byte AES-256 key.
func GenerateKey() ([]byte, error) {
	key := make([]byte, KeySize)
	if _, err := io.ReadFull(rand.Reader, key); err != nil {
		return nil, fmt.Errorf("vault: generate random key: %w", err)
	}
	return key, nil
}

// ParseHexKey validates and decodes a 64-character hexadecimal master key.
func ParseHexKey(hexKey string) ([]byte, error) {
	clean := strings.TrimSpace(hexKey)
	if !hexKeyPattern.MatchString(clean) {
		return nil, fmt.Errorf("%w: expected 64 hexadecimal characters (32 bytes)", ErrInvalidMasterKey)
	}
	key, err := hex.DecodeString(clean)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrInvalidMasterKey, err)
	}
	return key, nil
}

// DeriveKey derives a 32-byte AES-256 key from secret material using HKDF-SHA256.
func DeriveKey(secret, salt []byte, info string) ([]byte, error) {
	if len(secret) == 0 {
		return nil, fmt.Errorf("%w: secret cannot be empty", ErrInvalidMasterKey)
	}
	key, err := hkdf.Key(sha256.New, secret, salt, info, KeySize)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrInvalidMasterKey, err)
	}
	return key, nil
}

// Encrypt encrypts plaintext using AES-256-GCM with a random 12-byte IV.
func Encrypt(plaintext string, key []byte) (EncryptedEnvelope, error) {
	if len(key) != KeySize {
		return EncryptedEnvelope{}, fmt.Errorf("%w: key must be %d bytes", ErrInvalidMasterKey, KeySize)
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return EncryptedEnvelope{}, fmt.Errorf("%w: %v", ErrInvalidMasterKey, err)
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return EncryptedEnvelope{}, fmt.Errorf("vault: init gcm: %w", err)
	}
	iv := make([]byte, ivSize)
	if _, err := io.ReadFull(rand.Reader, iv); err != nil {
		return EncryptedEnvelope{}, fmt.Errorf("vault: generate iv: %w", err)
	}
	sealed := gcm.Seal(nil, iv, []byte(plaintext), nil)
	overhead := gcm.Overhead()
	ciphertext := sealed[:len(sealed)-overhead]
	tag := sealed[len(sealed)-overhead:]
	return EncryptedEnvelope{
		Version:   1,
		Algorithm: vaultAlgorithm,
		IV:        base64.StdEncoding.EncodeToString(iv),
		Tag:       base64.StdEncoding.EncodeToString(tag),
		Data:      base64.StdEncoding.EncodeToString(ciphertext),
	}, nil
}

// Decrypt decrypts an EncryptedEnvelope using the provided 32-byte AES-256 key.
func Decrypt(envelope EncryptedEnvelope, key []byte) (string, error) {
	if envelope.Version != 1 || envelope.Algorithm != vaultAlgorithm {
		return "", fmt.Errorf("%w: unsupported version %d or algorithm %q", ErrInvalidEnvelope, envelope.Version, envelope.Algorithm)
	}
	if len(key) != KeySize {
		return "", fmt.Errorf("%w: key must be %d bytes", ErrInvalidMasterKey, KeySize)
	}
	iv, err := base64.StdEncoding.DecodeString(envelope.IV)
	if err != nil || len(iv) != ivSize {
		return "", fmt.Errorf("%w: invalid iv", ErrDecryptionFailed)
	}
	tag, err := base64.StdEncoding.DecodeString(envelope.Tag)
	if err != nil || len(tag) != tagSize {
		return "", fmt.Errorf("%w: invalid auth tag", ErrDecryptionFailed)
	}
	ciphertext, err := base64.StdEncoding.DecodeString(envelope.Data)
	if err != nil {
		return "", fmt.Errorf("%w: invalid ciphertext", ErrDecryptionFailed)
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return "", fmt.Errorf("%w: %v", ErrDecryptionFailed, err)
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", fmt.Errorf("%w: %v", ErrDecryptionFailed, err)
	}
	combined := make([]byte, 0, len(ciphertext)+len(tag))
	combined = append(combined, ciphertext...)
	combined = append(combined, tag...)
	plaintext, err := gcm.Open(nil, iv, combined, nil)
	if err != nil {
		return "", fmt.Errorf("%w: master key mismatch or altered ciphertext", ErrDecryptionFailed)
	}
	return string(plaintext), nil
}

// IsValidEnvelope reports whether a decoded JSON map has the expected envelope shape.
func IsValidEnvelope(v map[string]any) bool {
	if v == nil {
		return false
	}
	ver, ok := v["version"].(float64)
	if !ok || ver != 1 {
		return false
	}
	alg, ok := v["algorithm"].(string)
	if !ok || alg != vaultAlgorithm {
		return false
	}
	for _, field := range []string{"iv", "tag", "data"} {
		if _, ok := v[field].(string); !ok {
			return false
		}
	}
	return true
}

// Mask obscures a secret for safe display in logs or UIs, preserving the first
// 4 and last 2 runes for values longer than 8 runes.
func Mask(value string) string {
	runes := []rune(value)
	if len(runes) <= 8 {
		return strings.Repeat("*", len(runes))
	}
	stars := len(runes) - 6
	if stars > 12 {
		stars = 12
	}
	return string(runes[:4]) + strings.Repeat("*", stars) + string(runes[len(runes)-2:])
}
