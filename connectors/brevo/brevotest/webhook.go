package brevotest

import (
	"encoding/base64"
	"net/http"

	brevo "github.com/promovaweb/go-sdk/connectors/brevo"
)

// BearerHeader returns an [http.Header] containing an Authorization Bearer
// token header suitable for passing to [brevo.VerifyWebhook] or
// [brevo.ParseWebhook] with [brevo.WithWebhookBearerToken].
func BearerHeader(token brevo.Secret) http.Header {
	h := make(http.Header)
	h.Set("Authorization", "Bearer "+token.Reveal())
	return h
}

// BasicHeader returns an [http.Header] containing an Authorization Basic header
// suitable for passing to [brevo.VerifyWebhook] or [brevo.ParseWebhook] with
// [brevo.WithWebhookBasicAuth].
func BasicHeader(username string, password brevo.Secret) http.Header {
	h := make(http.Header)
	raw := username + ":" + password.Reveal()
	h.Set("Authorization", "Basic "+base64.StdEncoding.EncodeToString([]byte(raw)))
	return h
}
