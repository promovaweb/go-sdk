package eduzztest

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"net/http"

	eduzz "github.com/promovaweb/go-sdk/connectors/eduzz"
)

// SignWebhook computes an Eduzz x-signature header (hexadecimal HMAC-SHA256
// over the raw payload bytes) using secret. The returned [http.Header] can be
// passed directly to [eduzz.VerifyWebhook] or [eduzz.ParseWebhook].
func SignWebhook(payload []byte, secret eduzz.Secret) http.Header {
	mac := hmac.New(sha256.New, []byte(secret.Reveal()))
	_, _ = mac.Write(payload)

	header := make(http.Header)
	header.Set(eduzz.DefaultWebhookHeader, hex.EncodeToString(mac.Sum(nil)))
	return header
}
