// Command webhook demonstrates verifying and handling Chatwoot webhook events
// using X-Chatwoot-Signature and X-Chatwoot-Timestamp.
package main

import (
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"time"

	"github.com/promovaweb/go-sdk/connectors/chatwoot"
)

// main starts the example Chatwoot webhook HTTP server.
func main() {
	secret := chatwoot.NewSecret(os.Getenv("CHATWOOT_WEBHOOK_SECRET"))
	mux := http.NewServeMux()
	mux.Handle("/webhooks/chatwoot", newWebhookHandler(secret, os.Stdout, time.Now))
	srv := &http.Server{
		Addr:              ":8080",
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
	}
	if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

// newWebhookHandler returns an HTTP handler that verifies Chatwoot HMAC-SHA256
// signatures with bounded body reads.
func newWebhookHandler(secret chatwoot.Secret, out io.Writer, now func() time.Time) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			w.WriteHeader(http.StatusMethodNotAllowed)
			return
		}
		ev, err := chatwoot.ReadAndParseWebhook(r.Body, r.Header, secret, chatwoot.WithWebhookClock(now))
		if err != nil {
			if errors.Is(err, chatwoot.ErrWebhookPayloadTooLarge) {
				w.WriteHeader(http.StatusRequestEntityTooLarge)
				return
			}
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		fmt.Fprintf(out, "event=%s id=%d\n", ev.Event, ev.ID)
		w.WriteHeader(http.StatusOK)
	})
}
