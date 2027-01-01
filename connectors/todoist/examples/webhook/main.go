// Command webhook demonstrates verifying and handling Todoist webhook
// deliveries using X-Todoist-Hmac-SHA256 and X-Todoist-Delivery-ID.
package main

import (
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"time"

	todoist "github.com/promovaweb/go-sdk/connectors/todoist"
)

// main starts a local HTTP server that verifies Todoist webhooks.
func main() {
	secret := todoist.NewSecret(os.Getenv("TODOIST_CLIENT_SECRET"))
	if secret.IsZero() {
		fmt.Fprintln(os.Stderr, "TODOIST_CLIENT_SECRET is required")
		os.Exit(1)
	}
	srv := &http.Server{
		Addr:              ":8080",
		Handler:           newWebhookHandler(secret, os.Stdout),
		ReadHeaderTimeout: 10 * time.Second,
	}
	if err := srv.ListenAndServe(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

// newWebhookHandler returns an [http.Handler] that verifies Todoist webhooks
// and always responds with HTTP 200 OK on accepted deliveries.
func newWebhookHandler(clientSecret todoist.Secret, out io.Writer) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		ev, err := todoist.ReadAndParseWebhook(r.Body, r.Header, clientSecret)
		if err != nil {
			if errors.Is(err, todoist.ErrWebhookPayloadTooLarge) {
				http.Error(w, "payload too large", http.StatusRequestEntityTooLarge)
				return
			}
			http.Error(w, "invalid signature", http.StatusUnauthorized)
			return
		}
		fmt.Fprintf(out, "delivery=%s event=%s\n", ev.DeliveryID, ev.EventName)
		// Todoist requires strictly HTTP 200 OK.
		w.WriteHeader(http.StatusOK)
	})
}
