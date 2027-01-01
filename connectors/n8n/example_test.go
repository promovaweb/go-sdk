package n8n_test

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"

	n8n "github.com/promovaweb/go-sdk/connectors/n8n"
)

// ExampleNewClient demonstrates configuring a Client for a self-hosted n8n
// instance and listing workflows.
func ExampleNewClient() {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"data":[{"id":"wf_1","name":"Sync Orders","active":true}]}`))
	}))
	defer srv.Close()

	client, err := n8n.NewClient(
		n8n.WithBaseURL(srv.URL),
		n8n.WithAPIKey(n8n.NewSecret("n8n_api_example_key")),
	)
	if err != nil {
		panic(err)
	}

	page, _, err := client.Workflows.List(context.Background(), n8n.WorkflowListOptions{})
	if err != nil {
		panic(err)
	}
	fmt.Println(page.Data[0].Name)
	// Output:
	// Sync Orders
}

// ExampleWebhooksService_Call demonstrates triggering a production n8n webhook
// with its own Header Auth without sending the Public API key.
func ExampleWebhooksService_Call() {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"ok":true}`))
	}))
	defer srv.Close()

	client, err := n8n.NewClient(n8n.WithBaseURL(srv.URL))
	if err != nil {
		panic(err)
	}

	resp, err := client.Webhooks.Call(context.Background(), "orders/created", n8n.WebhookRequest{
		Auth: n8n.WebhookAuthHeader("X-Webhook-Token", n8n.NewSecret("hook_secret_123")),
		JSON: map[string]any{"orderId": "ord_42"},
	})
	if err != nil {
		panic(err)
	}
	fmt.Println(resp.StatusCode, resp.Text())
	// Output:
	// 200 {"ok":true}
}
