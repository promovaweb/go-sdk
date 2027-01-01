// Command webhook demonstrates triggering a production n8n Webhook node with
// per-call Header Auth without sending the Public API key.
package main

import (
	"context"
	"fmt"
	"io"
	"os"
	"os/signal"
	"syscall"

	n8n "github.com/promovaweb/go-sdk/connectors/n8n"
)

// main triggers an n8n production webhook with signal-aware cancellation.
func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	if err := run(ctx, os.Stdout); err != nil {
		fmt.Fprintf(os.Stderr, "webhook example failed: %v\n", err)
		os.Exit(1)
	}
}

// run calls the configured n8n webhook path and writes the response to out.
func run(ctx context.Context, out io.Writer) error {
	baseURL := os.Getenv("N8N_BASE_URL")
	webhookPath := os.Getenv("N8N_WEBHOOK_PATH")
	if webhookPath == "" {
		webhookPath = "orders/created"
	}
	token := os.Getenv("N8N_WEBHOOK_TOKEN")

	client, err := n8n.NewClient(n8n.WithBaseURL(baseURL))
	if err != nil {
		return err
	}

	auth := n8n.WebhookAuthNone()
	if token != "" {
		auth = n8n.WebhookAuthHeader("X-Webhook-Token", n8n.NewSecret(token))
	}

	resp, err := client.Webhooks.Call(ctx, webhookPath, n8n.WebhookRequest{
		Auth: auth,
		JSON: map[string]any{"event": "order.created", "orderId": "ord_42"},
	})
	if err != nil {
		return err
	}
	fmt.Fprintf(out, "status=%d body=%s\n", resp.StatusCode, resp.Text())
	return nil
}
