// Command webhook demonstrates receiving and verifying Asaas webhook events
// authenticated with the asaas-access-token header.
package main

import (
	"errors"
	"fmt"
	"net/http"
	"os"

	"github.com/promovaweb/go-sdk/connectors/asaas"
)

// main builds a webhook HTTP handler from ASAAS_WEBHOOK_TOKEN and serves on
// :8080.
func main() {
	if err := run(os.Getenv("ASAAS_WEBHOOK_TOKEN"), http.ListenAndServe); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

// run builds the webhook verifier from token, registers /webhooks/asaas, and
// starts the HTTP server with listen.
func run(token string, listen func(string, http.Handler) error) error {
	verifier, err := asaas.NewWebhookVerifier(asaas.NewSecret(token))
	if err != nil {
		return err
	}
	mux := http.NewServeMux()
	mux.Handle("/webhooks/asaas", newWebhookHandler(verifier))
	return listen(":8080", mux)
}

// newWebhookHandler returns an [http.Handler] that verifies the Asaas webhook
// token and acknowledges valid events with HTTP 200. Invalid tokens return
// 401, oversized payloads return 413, and malformed JSON returns 400.
func newWebhookHandler(verifier *asaas.WebhookVerifier) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ev, _, err := verifier.ParseRequest(r)
		if err != nil {
			switch {
			case errors.Is(err, asaas.ErrInvalidWebhookToken):
				http.Error(w, "invalid webhook token", http.StatusUnauthorized)
			case errors.Is(err, asaas.ErrWebhookBodyTooLarge):
				http.Error(w, "webhook payload too large", http.StatusRequestEntityTooLarge)
			default:
				http.Error(w, "invalid webhook payload", http.StatusBadRequest)
			}
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = fmt.Fprintf(w, `{"received":true,"id":%q}`, ev.ID)
	})
}
