package backup

import (
	"bytes"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"io"
)

const (
	encryptionMagic   = "PWSDKBAK"
	encryptionVersion = byte(1)
	encryptionHeader  = len(encryptionMagic) + 1
)

func validateEncryptionKey(key []byte) error {
	if len(key) != EncryptionKeySize {
		return ErrInvalidKey
	}
	return nil
}

// encryptBytes encrypts plaintext using AES-256-GCM with a random nonce.
// Error messages never include key material or plaintext.
func encryptBytes(key, plaintext []byte) ([]byte, error) {
	if err := validateEncryptionKey(key); err != nil {
		return nil, err
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, ErrInvalidKey
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}

	nonce := make([]byte, gcm.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return nil, err
	}

	out := make([]byte, 0, encryptionHeader+len(nonce)+len(plaintext)+gcm.Overhead())
	out = append(out, encryptionMagic...)
	out = append(out, encryptionVersion)
	out = append(out, nonce...)
	out = gcm.Seal(out, nonce, plaintext, []byte(encryptionMagic))
	return out, nil
}

// decryptBytes authenticates and decrypts ciphertext produced by encryptBytes.
// Error messages never include key material or ciphertext.
func decryptBytes(key, data []byte) ([]byte, error) {
	if err := validateEncryptionKey(key); err != nil {
		return nil, err
	}
	if len(data) < encryptionHeader || string(data[:len(encryptionMagic)]) != encryptionMagic {
		return nil, ErrDecryptionFailed
	}
	if data[len(encryptionMagic)] != encryptionVersion {
		return nil, ErrDecryptionFailed
	}

	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, ErrInvalidKey
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}

	nonceSize := gcm.NonceSize()
	if len(data) < encryptionHeader+nonceSize+gcm.Overhead() {
		return nil, ErrDecryptionFailed
	}

	nonce := data[encryptionHeader : encryptionHeader+nonceSize]
	ciphertext := data[encryptionHeader+nonceSize:]
	plaintext, err := gcm.Open(nil, nonce, ciphertext, []byte(encryptionMagic))
	if err != nil {
		return nil, ErrDecryptionFailed
	}
	return plaintext, nil
}

func isEncryptedPayload(data []byte) bool {
	return len(data) >= encryptionHeader && bytes.Equal(data[:len(encryptionMagic)], []byte(encryptionMagic))
}
