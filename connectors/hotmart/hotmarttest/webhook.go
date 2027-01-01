package hotmarttest

import (
	"net/http"

	hotmart "github.com/promovaweb/go-sdk/connectors/hotmart"
)

// WebhookHeaders returns an [http.Header] containing [hotmart.DefaultWebhookHeader]
// ("X-HOTMART-HOTTOK") set to hottok. The returned header can be passed
// directly to [hotmart.VerifyWebhook] or [hotmart.ParseWebhook].
func WebhookHeaders(hottok hotmart.Secret) http.Header {
	header := make(http.Header)
	header.Set(hotmart.DefaultWebhookHeader, hottok.Reveal())
	return header
}
