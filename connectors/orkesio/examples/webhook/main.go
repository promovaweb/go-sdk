// Command example demonstrates using the Orkesio Go SDK.
package main

import (
	"fmt"
	"io"
	"net/http"
	"os"

	"github.com/promovaweb/go-sdk/connectors/orkesio"
)

// maxWebhookBodyBytes caps incoming webhook request bodies at 1 MiB.
const maxWebhookBodyBytes = 1 << 20

// newWebhookHandler returns an [http.Handler] that verifies Standard Webhooks
// signatures from Orkesio and decodes incoming events.
func newWebhookHandler(secret orkesio.Secret, opts ...orkesio.WebhookOption) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, err := io.ReadAll(io.LimitReader(r.Body, maxWebhookBodyBytes))
		if err != nil {
			http.Error(w, "read body failed", http.StatusBadRequest)
			return
		}
		ev, err := orkesio.ParseWebhook(body, r.Header, secret, opts...)
		if err != nil {
			http.Error(w, "invalid signature", http.StatusUnauthorized)
			return
		}
		w.WriteHeader(http.StatusOK)
		_, _ = fmt.Fprintf(w, "ok %s %s\n", ev.ID, ev.Type)
	})
}

// main prints usage for the Orkesio webhook verification example.
func main() {
	secret := orkesio.NewSecret(os.Getenv("ORKESIO_WEBHOOK_SECRET"))
	_ = newWebhookHandler(secret)
	_, _ = fmt.Fprintln(os.Stdout, "orkesio webhook handler ready")
}
