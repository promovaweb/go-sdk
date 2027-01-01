// Command webhook demonstrates an HTTP handler verifying ClickUp X-Signature
// webhook deliveries.
package main

import (
	"fmt"
	"net/http"
	"os"

	clickup "github.com/promovaweb/go-sdk/connectors/clickup"
)

// newWebhookHandler returns an [http.Handler] that verifies ClickUp webhooks
// using secret.
func newWebhookHandler(secret clickup.Secret) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ev, err := clickup.ParseWebhookRequest(r, secret)
		if err != nil {
			http.Error(w, "invalid signature", http.StatusUnauthorized)
			return
		}
		w.WriteHeader(http.StatusOK)
		_, _ = fmt.Fprintf(w, "received %s", ev.Event)
	})
}

// main starts the webhook example server.
func main() {
	secret := clickup.NewSecret(os.Getenv("CLICKUP_WEBHOOK_SECRET"))
	if err := http.ListenAndServe(":8080", newWebhookHandler(secret)); err != nil { //nolint:gosec // example server
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
