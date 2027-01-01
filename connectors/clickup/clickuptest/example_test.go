package clickuptest_test

import (
	"context"
	"fmt"
	"net/http"
	"testing"

	clickup "github.com/promovaweb/go-sdk/connectors/clickup"
	"github.com/promovaweb/go-sdk/connectors/clickup/clickuptest"
)

// ExampleNewServer demonstrates testing ClickUp SDK calls against the strict
// in-memory fake server without network access.
func ExampleNewServer() {
	var t testing.T
	srv := clickuptest.NewServer(&t)
	srv.Handle(http.MethodGet, "/api/v2/user", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"user":{"id":7,"username":"maria"}}`))
	})

	client := srv.Client(&t)
	res, _, err := client.Auth.GetAuthorizedUser(context.Background())
	if err != nil {
		fmt.Println("error:", err)
		return
	}
	fmt.Println(res.User.Username)
	// Output:
	// maria
}

// ExampleSignWebhook demonstrates signing a ClickUp webhook payload with
// X-Signature for tests.
func ExampleSignWebhook() {
	secret := clickup.NewSecret("whsec_example_123456")
	payload := []byte(`{"event":"taskUpdated","task_id":"86abc"}`)
	headers := clickuptest.SignWebhook(payload, secret)

	ev, err := clickup.ParseWebhook(payload, headers, secret)
	if err != nil {
		fmt.Println("error:", err)
		return
	}
	fmt.Println(ev.Event, ev.TaskID)
	// Output:
	// taskUpdated 86abc
}
