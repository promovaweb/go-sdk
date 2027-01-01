package composio_test

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"

	composio "github.com/promovaweb/go-sdk/connectors/composio"
)

// ExampleNewClient demonstrates creating a Composio client and executing a
// read-only tool call against a local test server.
func ExampleNewClient() {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(composio.ToolExecuteResponse{
			Successful: true,
			LogID:      "log_example_001",
			Data:       json.RawMessage(`{"messages":[{"id":"msg_1"}]}`),
		})
	}))
	defer srv.Close()

	client, err := composio.NewClient(
		composio.WithBaseURL(srv.URL),
		composio.WithAPIKey(composio.NewSecret("ak_example_123456")),
	)
	if err != nil {
		fmt.Println("error:", err)
		return
	}

	res, _, err := client.Tools.Execute(context.Background(), "GMAIL_FETCH_EMAILS", composio.ToolExecuteRequest{
		UserID: "user_demo",
	})
	if err != nil {
		fmt.Println("error:", err)
		return
	}
	fmt.Println(res.Successful, res.LogID)
	// Output:
	// true log_example_001
}
