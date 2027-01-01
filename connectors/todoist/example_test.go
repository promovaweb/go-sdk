package todoist_test

import (
	"context"
	"errors"
	"fmt"
	"testing"

	todoist "github.com/promovaweb/go-sdk/connectors/todoist"
	"github.com/promovaweb/go-sdk/connectors/todoist/todoisttest"
)

// ExampleNewClient demonstrates creating a [todoist.Client] and fetching a
// task.
func ExampleNewClient() {
	srv := todoisttest.NewServer(&testing.T{},
		todoisttest.WithTasks(todoist.Task{
			ID:      "6task0001",
			Content: "Review release notes",
		}),
	)
	defer srv.Close()

	client, err := todoist.NewClient(
		todoist.WithBaseURL(srv.URL()),
		todoist.WithToken(todoist.NewSecret("example_token_123456")),
	)
	if err != nil {
		fmt.Println("error:", err)
		return
	}

	task, _, err := client.Tasks.Get(context.Background(), "6task0001")
	if err != nil {
		fmt.Println("error:", err)
		return
	}
	fmt.Println(task.Content)
	// Output:
	// Review release notes
}

// ExampleAPIError demonstrates matching [*todoist.APIError] with sentinel
// errors using [errors.Is].
func ExampleAPIError() {
	srv := todoisttest.NewServer(&testing.T{})
	defer srv.Close()

	client := srv.Client()
	_, _, err := client.Tasks.Get(context.Background(), "missing")
	if errors.Is(err, todoist.ErrNotFound) {
		fmt.Println("task not found")
	}
	// Output:
	// task not found
}
