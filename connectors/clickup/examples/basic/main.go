// Command basic demonstrates creating a ClickUp client from environment
// variables and reading a Task with typed Name, Status, and List fields.
package main

import (
	"context"
	"fmt"
	"io"
	"os"

	clickup "github.com/promovaweb/go-sdk/connectors/clickup"
)

// run executes the basic ClickUp example and returns a process exit code.
func run(ctx context.Context, taskID string, stdout, stderr io.Writer, opts ...clickup.Option) int {
	client, err := clickup.NewClientFromEnv(opts...)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	task, _, err := client.Tasks.Get(ctx, taskID, nil)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	fmt.Fprintln(stdout, task.Name, task.Status.Status, task.List.Name)
	return 0
}

// main runs the basic example.
func main() {
	os.Exit(run(context.Background(), os.Getenv("CLICKUP_TASK_ID"), os.Stdout, os.Stderr))
}
