// Command webhook demonstrates receiving and validating Hotmart Webhook v2.0.0
// deliveries using X-HOTMART-HOTTOK in constant time.
package main

import (
	"fmt"
	"io"
	"net/http"
	"os"

	hotmart "github.com/promovaweb/go-sdk/connectors/hotmart"
)

// stdOut is the destination for example output; overridden in tests.
var stdOut io.Writer = os.Stdout

// errOut is the destination for fatal error messages; overridden in tests.
var errOut io.Writer = os.Stderr

// exitFunc terminates the process on fatal errors; overridden in tests.
var exitFunc = os.Exit

// listenAndServe starts the HTTP server; overridden in tests.
var listenAndServe = http.ListenAndServe

// newHandler builds an [http.Handler] that verifies X-HOTMART-HOTTOK and logs
// accepted event IDs and types to out.
func newHandler(hottok hotmart.Secret, out io.Writer) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ev, err := hotmart.ParseWebhookRequest(r, hottok)
		if err != nil {
			http.Error(w, "invalid webhook", http.StatusUnauthorized)
			return
		}
		_, _ = fmt.Fprintf(out, "event=%s id=%s\n", ev.Event, ev.ID)
		w.WriteHeader(http.StatusOK)
	})
}

// main starts a local webhook listener when HOTMART_HOTTOK is set.
func main() {
	hottok := hotmart.NewSecret(os.Getenv("HOTMART_HOTTOK"))
	if hottok.IsZero() {
		_, _ = fmt.Fprintln(errOut, "HOTMART_HOTTOK is required")
		exitFunc(1)
		return
	}
	if err := listenAndServe("127.0.0.1:8080", newHandler(hottok, stdOut)); err != nil {
		_, _ = fmt.Fprintln(errOut, err)
		exitFunc(1)
	}
}
