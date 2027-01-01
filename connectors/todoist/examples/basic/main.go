// Command basic demonstrates creating, listing, updating, completing, and
// deleting a Todoist task with the todoist package.
package main

import (
	"context"
	"fmt"
	"io"
	"os"

	todoist "github.com/promovaweb/go-sdk/connectors/todoist"
)

// main executes the basic Todoist SDK example.
func main() {
	if err := run(context.Background(), os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

// run creates a task, updates it, lists tasks, and deletes it using
// [todoist.NewClientFromEnv].
func run(ctx context.Context, out io.Writer) error {
	client, err := todoist.NewClientFromEnv()
	if err != nil {
		return err
	}

	prio := todoist.Priority1
	created, _, err := client.Tasks.Create(ctx, todoist.TaskCreate{
		Content:  "Review weekly goals",
		Priority: &prio,
	})
	if err != nil {
		return err
	}
	fmt.Fprintf(out, "created: %s (%s)\n", created.ID, created.Content)

	updated, _, err := client.Tasks.Update(ctx, created.ID, todoist.TaskUpdate{
		Content: todoist.Some("Review weekly goals and milestones"),
	})
	if err != nil {
		return err
	}
	fmt.Fprintf(out, "updated: %s (%s)\n", updated.ID, updated.Content)

	for task, err := range client.Tasks.All(ctx, todoist.TaskListOptions{ListOptions: todoist.ListOptions{Limit: 50}}) {
		if err != nil {
			return err
		}
		fmt.Fprintf(out, "task: %s\n", task.Content)
	}

	if _, err := client.Tasks.Delete(ctx, created.ID); err != nil {
		return err
	}
	fmt.Fprintf(out, "deleted: %s\n", created.ID)
	return nil
}
