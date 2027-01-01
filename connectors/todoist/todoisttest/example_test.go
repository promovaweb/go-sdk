package todoisttest_test

import (
	"context"
	"fmt"
	"testing"

	todoist "github.com/promovaweb/go-sdk/connectors/todoist"
	"github.com/promovaweb/go-sdk/connectors/todoist/todoisttest"
)

// ExampleNewServer demonstrates testing code that calls the Todoist SDK using
// the in-memory fake server.
func ExampleNewServer() {
	srv := todoisttest.NewServer(&testing.T{},
		todoisttest.WithTasks(todoist.Task{
			ID:      "6task0001",
			Content: "Prepare release",
		}),
	)
	defer srv.Close()

	client := srv.Client()
	task, _, err := client.Tasks.Get(context.Background(), "6task0001")
	if err != nil {
		fmt.Println("error:", err)
		return
	}
	fmt.Println(task.Content)
	// Output:
	// Prepare release
}
