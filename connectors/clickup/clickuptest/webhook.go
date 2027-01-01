package clickuptest

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"net/http"

	clickup "github.com/promovaweb/go-sdk/connectors/clickup"
)

// SignWebhook computes ClickUp's HMAC-SHA256 webhook signature header
// (X-Signature as lowercase hexadecimal without any prefix) for payload using
// secret. The returned [http.Header] can be passed directly to
// [clickup.VerifyWebhook] or [clickup.ParseWebhook].
func SignWebhook(payload []byte, secret clickup.Secret) http.Header {
	mac := hmac.New(sha256.New, []byte(secret.Reveal()))
	_, _ = mac.Write(payload)

	header := make(http.Header)
	header.Set(clickup.DefaultWebhookHeader, hex.EncodeToString(mac.Sum(nil)))
	return header
}
