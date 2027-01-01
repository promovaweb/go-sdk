// Command webhook demonstrates an HTTP handler that verifies HubSpot
// X-HubSpot-Signature-v3 webhooks and parses the event batch.
package main

import (
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"

	hubspot "github.com/promovaweb/go-sdk/connectors/hubspot"
)

// maxWebhookBodyBytes caps incoming webhook payloads at 1 MiB.
const maxWebhookBodyBytes = 1 << 20

// main starts a local demo handler description.
func main() {
	secret := hubspot.NewSecret(os.Getenv("HUBSPOT_CLIENT_SECRET"))
	_ = newWebhookHandler(secret, "https://example.test/webhooks/hubspot", os.Stdout)
}

// newWebhookHandler returns an http.Handler that verifies HubSpot v3 webhook
// signatures and logs received event IDs to out.
func newWebhookHandler(clientSecret hubspot.Secret, publicURL string, out io.Writer) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, err := io.ReadAll(io.LimitReader(r.Body, maxWebhookBodyBytes+1))
		if err != nil || len(body) > maxWebhookBodyBytes {
			http.Error(w, "invalid body", http.StatusRequestEntityTooLarge)
			return
		}
		events, err := hubspot.ParseWebhookEvents(
			r.Method,
			r.URL.String(),
			body,
			r.Header,
			clientSecret,
			hubspot.WithWebhookRequestURL(publicURL),
		)
		if err != nil {
			if errors.Is(err, hubspot.ErrInvalidSignature) {
				http.Error(w, "invalid signature", http.StatusUnauthorized)
				return
			}
			http.Error(w, "bad request", http.StatusBadRequest)
			return
		}
		for _, ev := range events {
			_, _ = fmt.Fprintf(out, "event %d %s object=%d\n", ev.EventID, ev.SubscriptionType, ev.ObjectID)
		}
		w.WriteHeader(http.StatusOK)
	})
}
