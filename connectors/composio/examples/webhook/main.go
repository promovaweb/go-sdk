// Command webhook demonstrates receiving and verifying signed Composio webhook
// events with bounded request bodies, header timeouts, and graceful shutdown.
package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	composio "github.com/promovaweb/go-sdk/connectors/composio"
)

// maxWebhookBodyBytes caps the accepted webhook request payload size.
const maxWebhookBodyBytes int64 = 1 << 20

// defaultWebhookAddr is the listen address used when COMPOSIO_WEBHOOK_ADDR is not
// set; overridden in tests to avoid binding a fixed port.
var defaultWebhookAddr = "127.0.0.1:8080"

// shutdownTimeout bounds graceful HTTP server shutdown; overridden in tests.
var shutdownTimeout = 5 * time.Second

// stdOut is the destination for example output; overridden in tests.
var stdOut io.Writer = os.Stdout

// errOut is the destination for fatal error messages; overridden in tests.
var errOut io.Writer = os.Stderr

// exitFunc terminates the process on fatal errors; overridden in tests.
var exitFunc = os.Exit

// notifyContext creates a signal-aware context; overridden in tests.
var notifyContext = signal.NotifyContext

// main runs the webhook receiver with signal-aware graceful shutdown.
func main() {
	ctx, stop := notifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	if err := run(ctx); err != nil {
		fmt.Fprintf(errOut, "webhook example failed: %v\n", err)
		exitFunc(1)
	}
}

// run starts the webhook HTTP server using environment configuration and shuts
// it down cleanly when ctx is canceled.
func run(ctx context.Context) error {
	rawSecret := strings.TrimSpace(os.Getenv("COMPOSIO_WEBHOOK_SECRET"))
	if rawSecret == "" {
		return errors.New("composio: COMPOSIO_WEBHOOK_SECRET is required")
	}
	addr := strings.TrimSpace(os.Getenv("COMPOSIO_WEBHOOK_ADDR"))
	if addr == "" {
		addr = defaultWebhookAddr
	}

	var lc net.ListenConfig
	ln, err := lc.Listen(ctx, "tcp", addr)
	if err != nil {
		return fmt.Errorf("composio: listen %s: %w", addr, err)
	}
	return serve(ctx, ln, composio.NewSecret(rawSecret), stdOut)
}

// serve runs the webhook HTTP server on ln until ctx is canceled, then shuts
// down gracefully.
func serve(ctx context.Context, ln net.Listener, secret composio.Secret, out io.Writer) error {
	mux := http.NewServeMux()
	mux.Handle("POST /webhooks/composio", newWebhookHandler(secret, out))

	srv := &http.Server{
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      15 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	errCh := make(chan error, 1)
	go func() {
		if err := srv.Serve(ln); err != nil && !errors.Is(err, http.ErrServerClosed) {
			errCh <- err
			return
		}
		errCh <- nil
	}()

	select {
	case err := <-errCh:
		return err
	case <-ctx.Done():
		shutdownCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), shutdownTimeout)
		defer cancel()
		if err := srv.Shutdown(shutdownCtx); err != nil {
			return fmt.Errorf("composio: shutdown webhook server: %w", err)
		}
		return <-errCh
	}
}

// newWebhookHandler returns an [http.Handler] that enforces a payload size
// limit and verifies Composio webhook signatures with [composio.ParseWebhook].
func newWebhookHandler(secret composio.Secret, out io.Writer) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		r.Body = http.MaxBytesReader(w, r.Body, maxWebhookBodyBytes)
		body, err := io.ReadAll(r.Body)
		if err != nil {
			var maxErr *http.MaxBytesError
			if errors.As(err, &maxErr) {
				http.Error(w, "request body too large", http.StatusRequestEntityTooLarge)
				return
			}
			http.Error(w, "failed to read body", http.StatusBadRequest)
			return
		}

		ev, err := composio.ParseWebhook(body, r.Header, secret)
		if err != nil {
			if errors.Is(err, composio.ErrInvalidSignature) {
				http.Error(w, "invalid signature", http.StatusUnauthorized)
				return
			}
			http.Error(w, "invalid event payload", http.StatusBadRequest)
			return
		}

		fmt.Fprintf(out, "event %s (%s)\n", ev.ID, ev.Type)
		w.WriteHeader(http.StatusOK)
	})
}
