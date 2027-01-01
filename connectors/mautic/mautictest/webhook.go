package mautictest

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"net/http"

	"github.com/promovaweb/go-sdk/connectors/mautic"
)

// SignWebhook computes the Mautic base64-encoded HMAC-SHA256 signature for
// payload and secret, matching the Webhook-Signature header sent by Mautic.
func SignWebhook(payload []byte, secret mautic.Secret) string {
	mac := hmac.New(sha256.New, []byte(secret.Reveal()))
	_, _ = mac.Write(payload)
	return base64.StdEncoding.EncodeToString(mac.Sum(nil))
}

// WebhookHeaders builds HTTP headers carrying a valid Webhook-Signature for
// payload and secret, along with Content-Type and X-Origin-Base-URL.
func WebhookHeaders(payload []byte, secret mautic.Secret, originBaseURL string) http.Header {
	h := make(http.Header)
	h.Set("Content-Type", "application/json")
	h.Set(mautic.DefaultWebhookHeader, SignWebhook(payload, secret))
	if originBaseURL != "" {
		h.Set("X-Origin-Base-URL", originBaseURL)
	}
	return h
}
