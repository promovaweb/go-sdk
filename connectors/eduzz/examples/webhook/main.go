// Command webhook demonstrates verifying Eduzz x-signature webhooks.
package main

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"time"

	eduzz "github.com/promovaweb/go-sdk/connectors/eduzz"
)

// webhookHandler verifies incoming Eduzz webhooks and writes the event ID and
// name to out.
func webhookHandler(secret eduzz.Secret, out io.Writer) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ev, err := eduzz.ParseWebhookRequest(r, secret)
		if err != nil {
			http.Error(w, "invalid webhook", http.StatusUnauthorized)
			return
		}
		_, _ = fmt.Fprintf(out, "received %s (%s)\n", ev.Event, ev.ID)
		w.WriteHeader(http.StatusOK)
	})
}

// main runs a local webhook receiver bound to 127.0.0.1:8080.
func main() {
	secret := eduzz.NewSecret(os.Getenv("EDUZZ_WEBHOOK_SECRET"))
	srv := &http.Server{
		Addr:              "127.0.0.1:8080",
		Handler:           webhookHandler(secret, os.Stdout),
		ReadHeaderTimeout: 10 * time.Second,
	}
	if err := srv.ListenAndServe(); err != nil {
		_, _ = fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
