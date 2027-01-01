package asaastest

import (
	"net/http"

	"github.com/promovaweb/go-sdk/connectors/asaas"
)

// WebhookHeaders returns an [http.Header] carrying the Asaas static webhook
// authentication token header (asaas-access-token) for use with
// [asaas.WebhookVerifier].
func WebhookHeaders(token string) http.Header {
	h := make(http.Header)
	h.Set(asaas.WebhookTokenHeader, token)
	return h
}
