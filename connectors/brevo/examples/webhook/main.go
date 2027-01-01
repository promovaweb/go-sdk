// Command webhook demonstrates receiving and verifying Brevo webhook events
// using Bearer token authentication with bounded request bodies and graceful
// shutdown.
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

	brevo "github.com/promovaweb/go-sdk/connectors/brevo"
)

// maxWebhookBodyBytes caps the accepted webhook request payload size.
const maxWebhookBodyBytes int64 = 1 << 20

// main runs the webhook receiver with signal-aware graceful shutdown.
func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	if err := run(ctx); err != nil {
		fmt.Fprintf(os.Stderr, "webhook example failed: %v\n", err)
		os.Exit(1)
	}
}

// run starts the webhook HTTP server using environment configuration and shuts
// it down cleanly when ctx is canceled.
func run(ctx context.Context) error {
	rawToken := strings.TrimSpace(os.Getenv("BREVO_WEBHOOK_BEARER_TOKEN"))
	if rawToken == "" {
		return errors.New("brevo: BREVO_WEBHOOK_BEARER_TOKEN is required")
	}
	addr := strings.TrimSpace(os.Getenv("BREVO_WEBHOOK_ADDR"))
	if addr == "" {
		addr = "127.0.0.1:8080"
	}

	var lc net.ListenConfig
	ln, err := lc.Listen(ctx, "tcp", addr)
	if err != nil {
		return fmt.Errorf("brevo: listen %s: %w", addr, err)
	}
	return serve(ctx, ln, brevo.NewSecret(rawToken), os.Stdout)
}

// serve runs the webhook HTTP server on ln until ctx is canceled, then shuts
// down gracefully.
func serve(ctx context.Context, ln net.Listener, token brevo.Secret, out io.Writer) error {
	mux := http.NewServeMux()
	mux.Handle("POST /webhooks/brevo", newWebhookHandler(token, out))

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
		shutdownCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
		defer cancel()
		if err := srv.Shutdown(shutdownCtx); err != nil {
			return fmt.Errorf("brevo: shutdown webhook server: %w", err)
		}
		return <-errCh
	}
}

// newWebhookHandler returns an [http.Handler] that enforces a payload size
// limit and verifies Brevo webhook Bearer authentication with
// [brevo.ParseWebhook].
func newWebhookHandler(token brevo.Secret, out io.Writer) http.Handler {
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

		ev, err := brevo.ParseWebhook(body, r.Header, brevo.WithWebhookBearerToken(token))
		if err != nil {
			if errors.Is(err, brevo.ErrWebhookUnauthorized) {
				http.Error(w, "unauthorized", http.StatusUnauthorized)
				return
			}
			http.Error(w, "invalid event payload", http.StatusBadRequest)
			return
		}

		fmt.Fprintf(out, "event %s (%s)\n", ev.Event, ev.MessageID)
		w.WriteHeader(http.StatusOK)
	})
}
