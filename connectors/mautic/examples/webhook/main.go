// Command webhook demonstrates verifying and decoding Mautic webhook deliveries.
package main

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"strconv"

	"github.com/promovaweb/go-sdk/connectors/mautic"
)

// errOut is the error writer used by main; overridden in tests.
var errOut io.Writer = os.Stderr

// exitFunc terminates the process on error; overridden in tests.
var exitFunc = os.Exit

// newHandler returns an HTTP handler that verifies Webhook-Signature and
// counts events in a Mautic webhook delivery.
func newHandler(secret mautic.Secret) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		payload, err := mautic.ReadWebhook(r.Body, r.Header, secret)
		if err != nil {
			http.Error(w, "invalid signature", http.StatusUnauthorized)
			return
		}
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		_, _ = w.Write([]byte("events=" + strconv.Itoa(len(payload.AllEvents())) + "\n"))
	})
}

// main builds a webhook receiver using MAUTIC_WEBHOOK_SECRET.
func main() {
	secret := mautic.NewSecret(os.Getenv("MAUTIC_WEBHOOK_SECRET"))
	if secret.IsZero() {
		_, _ = fmt.Fprintln(errOut, "MAUTIC_WEBHOOK_SECRET is required")
		exitFunc(1)
		return
	}
	_ = newHandler(secret)
}
