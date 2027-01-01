package composiotest_test

import (
	"context"
	"encoding/json"
	"fmt"
	"testing"

	composio "github.com/promovaweb/go-sdk/connectors/composio"
	"github.com/promovaweb/go-sdk/connectors/composio/composiotest"
)

// ExampleNewServer demonstrates simulating a Composio tool execution in tests
// using [composiotest.NewServer].
func ExampleNewServer() {
	var t testing.T
	srv := composiotest.NewServer(&t)
	srv.HandleTool("GMAIL_FETCH_EMAILS", func(_ string, _ composio.ToolExecuteRequest) composio.ToolExecuteResponse {
		return composio.ToolExecuteResponse{
			Successful: true,
			LogID:      "log_example_1",
			Data:       json.RawMessage(`{"messages":[{"id":"msg_1","subject":"Hello"}]}`),
		}
	})

	client := srv.Client()
	res, _, err := client.Tools.Execute(context.Background(), "GMAIL_FETCH_EMAILS", composio.ToolExecuteRequest{
		UserID: "user_demo",
	})
	if err != nil {
		fmt.Println("error:", err)
		return
	}
	fmt.Println(res.Successful, res.LogID)
	// Output:
	// true log_example_1
}
