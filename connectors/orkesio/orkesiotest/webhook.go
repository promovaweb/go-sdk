package orkesiotest

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/promovaweb/go-sdk/connectors/orkesio"
)

// SignWebhook returns HTTP headers containing a valid Standard Webhooks
// signature (Webhook-Id, Webhook-Timestamp, Webhook-Signature) for payload,
// using the base64-decoded key from secret (stripping any "whsec_" prefix).
func SignWebhook(payload []byte, webhookID string, ts time.Time, secret orkesio.Secret) http.Header {
	h := make(http.Header)
	rawTS := strconv.FormatInt(ts.Unix(), 10)
	h.Set(orkesio.WebhookIDHeader, webhookID)
	h.Set(orkesio.WebhookTimestampHeader, rawTS)
	h.Set(orkesio.WebhookSignatureHeader, "v1,"+signV1(payload, webhookID, rawTS, secret))
	return h
}

// SignWebhookMulti returns Standard Webhooks headers containing multiple
// space-separated v1 signatures (one per secret) to test key rotation.
func SignWebhookMulti(payload []byte, webhookID string, ts time.Time, secrets ...orkesio.Secret) http.Header {
	h := make(http.Header)
	rawTS := strconv.FormatInt(ts.Unix(), 10)
	h.Set(orkesio.WebhookIDHeader, webhookID)
	h.Set(orkesio.WebhookTimestampHeader, rawTS)
	parts := make([]string, 0, len(secrets))
	for _, s := range secrets {
		parts = append(parts, "v1,"+signV1(payload, webhookID, rawTS, s))
	}
	h.Set(orkesio.WebhookSignatureHeader, strings.Join(parts, " "))
	return h
}

// signV1 computes the base64-encoded HMAC-SHA256 digest of
// "<webhookID>.<rawTS>.<payload>" using the base64-decoded secret key.
func signV1(payload []byte, webhookID, rawTS string, secret orkesio.Secret) string {
	raw := strings.TrimPrefix(strings.TrimSpace(secret.Reveal()), "whsec_")
	key, err := base64.StdEncoding.DecodeString(raw)
	if err != nil {
		key = []byte(raw)
	}
	mac := hmac.New(sha256.New, key)
	_, _ = mac.Write([]byte(webhookID))
	_, _ = mac.Write([]byte("."))
	_, _ = mac.Write([]byte(rawTS))
	_, _ = mac.Write([]byte("."))
	_, _ = mac.Write(payload)
	return base64.StdEncoding.EncodeToString(mac.Sum(nil))
}
