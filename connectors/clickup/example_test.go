package clickup_test

import (
	"context"
	"fmt"
	"net/http"
	"testing"

	clickup "github.com/promovaweb/go-sdk/connectors/clickup"
	"github.com/promovaweb/go-sdk/connectors/clickup/clickuptest"
)

// ExampleNewClient demonstrates creating a ClickUp client with a Personal API
// Token and reading a Task's name, status, and list directly from typed fields.
func ExampleNewClient() {
	var t testing.T
	srv := clickuptest.NewServer(&t)
	srv.Handle(http.MethodGet, "/api/v2/task/86abc123", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"id":"86abc123","name":"Publicar SDK","status":{"status":"in progress"},"list":{"id":"901","name":"Sprint 1"}}`))
	})

	client, err := clickup.NewClient(
		clickup.WithBaseURL(srv.URL()),
		clickup.WithPersonalToken(clickup.NewSecret(clickuptest.DefaultPersonalToken)),
	)
	if err != nil {
		fmt.Println("error:", err)
		return
	}

	task, _, err := client.Tasks.Get(context.Background(), "86abc123", nil)
	if err != nil {
		fmt.Println("error:", err)
		return
	}
	fmt.Println(task.Name, "|", task.Status.Status, "|", task.List.Name)
	// Output:
	// Publicar SDK | in progress | Sprint 1
}

// ExampleParseWebhook demonstrates verifying ClickUp's X-Signature header and
// decoding a webhook event.
func ExampleParseWebhook() {
	secret := clickup.NewSecret("whsec_demo_123456")
	payload := []byte(`{"event":"taskCreated","task_id":"86abc"}`)
	headers := clickuptest.SignWebhook(payload, secret)

	ev, err := clickup.ParseWebhook(payload, headers, secret)
	if err != nil {
		fmt.Println("error:", err)
		return
	}
	fmt.Println(ev.Event, ev.TaskID)
	// Output:
	// taskCreated 86abc
}
