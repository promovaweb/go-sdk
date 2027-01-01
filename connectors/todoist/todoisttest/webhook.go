package todoisttest

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"net/http"

	todoist "github.com/promovaweb/go-sdk/connectors/todoist"
)

// SignWebhook computes a Todoist webhook signature header
// (X-Todoist-Hmac-SHA256 = base64(HMAC-SHA256(payload, clientSecret))) and
// attaches X-Todoist-Delivery-ID and User-Agent: Todoist-Webhooks.
func SignWebhook(payload []byte, clientSecret todoist.Secret, deliveryID string) http.Header {
	mac := hmac.New(sha256.New, []byte(clientSecret.Reveal()))
	_, _ = mac.Write(payload)

	header := make(http.Header)
	header.Set(todoist.DefaultWebhookHeader, base64.StdEncoding.EncodeToString(mac.Sum(nil)))
	if deliveryID != "" {
		header.Set(todoist.WebhookDeliveryIDHeader, deliveryID)
	}
	header.Set("User-Agent", "Todoist-Webhooks")
	return header
}
