// Command daily-briefing prints pending Google Tasks due today and overdue
// across all task lists.
package main

import (
	"context"
	"fmt"
	"log"
	"time"

	tasks "github.com/promovaweb/go-sdk/connectors/composio/google-tasks"
)

// main runs the daily briefing example.
func main() {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	client, err := tasks.NewClientFromEnv()
	if err != nil {
		log.Fatalf("create client: %v", err)
	}

	res, err := client.ListDueTasks(ctx, tasks.ListDueRequest{})
	if err != nil {
		log.Fatalf("list due tasks: %v", err)
	}

	fmt.Printf("Briefing for %s (overdue=%d, today=%d, truncated=%v)\n",
		res.ReferenceDate, len(res.Overdue), len(res.Today), res.Truncated)

	fmt.Println("\nOverdue:")
	for _, t := range res.Overdue {
		fmt.Printf("- [%s] %s (due %s)\n", t.TaskListTitle, t.Title, t.Due)
	}

	fmt.Println("\nDue today:")
	for _, t := range res.Today {
		fmt.Printf("- [%s] %s (due %s)\n", t.TaskListTitle, t.Title, t.Due)
	}
}
