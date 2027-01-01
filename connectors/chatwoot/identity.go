package chatwoot

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"strings"
)

// ComputeIdentifierHash computes the Chatwoot HMAC-SHA256 identity validation
// digest (lowercase hex) for a contact identifier using the inbox's HMAC token.
// Pass the resulting hash as identifier_hash in Client API calls when HMAC
// identity validation is enabled on the inbox.
func ComputeIdentifierHash(identifier string, hmacToken Secret) (string, error) {
	if strings.TrimSpace(identifier) == "" {
		return "", errors.New("chatwoot: identifier must not be empty")
	}
	if hmacToken.IsZero() {
		return "", errors.New("chatwoot: hmac token must not be empty")
	}
	mac := hmac.New(sha256.New, []byte(hmacToken.Reveal()))
	_, _ = mac.Write([]byte(identifier))
	return hex.EncodeToString(mac.Sum(nil)), nil
}
