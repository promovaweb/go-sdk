package chatwoottest

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"strconv"
	"time"

	"github.com/promovaweb/go-sdk/connectors/chatwoot"
)

// SignWebhook constructs HTTP headers containing a valid Chatwoot HMAC-SHA256
// webhook signature ("X-Chatwoot-Signature: sha256=<hex>"), Unix timestamp
// ("X-Chatwoot-Timestamp"), and optional delivery ID ("X-Chatwoot-Delivery").
func SignWebhook(payload []byte, secret chatwoot.Secret, ts time.Time, deliveryID string) http.Header {
	tsStr := strconv.FormatInt(ts.Unix(), 10)
	mac := hmac.New(sha256.New, []byte(secret.Reveal()))
	_, _ = mac.Write([]byte(tsStr))
	_, _ = mac.Write([]byte("."))
	_, _ = mac.Write(payload)
	sig := "sha256=" + hex.EncodeToString(mac.Sum(nil))

	h := make(http.Header)
	h.Set(chatwoot.DefaultWebhookSignatureHeader, sig)
	h.Set(chatwoot.DefaultWebhookTimestampHeader, tsStr)
	if deliveryID != "" {
		h.Set(chatwoot.DefaultWebhookDeliveryHeader, deliveryID)
	}
	return h
}
