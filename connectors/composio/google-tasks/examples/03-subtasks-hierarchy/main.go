// Command subtasks-hierarchy creates a parent task with nested subtasks and
// date-only due dates.
package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"time"

	tasks "github.com/promovaweb/go-sdk/connectors/composio/google-tasks"
)

// main runs the subtasks hierarchy creation example.
func main() {
	if os.Getenv("COMPOSIO_CONFIRM_WRITE") != "yes" {
		log.Fatal("set COMPOSIO_CONFIRM_WRITE=yes to run this write example")
	}

	listID := os.Getenv("GOOGLETASKS_TASKLIST_ID")
	if listID == "" {
		listID = tasks.DefaultTaskListID
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	client, err := tasks.NewClientFromEnv()
	if err != nil {
		log.Fatalf("create client: %v", err)
	}

	due := tasks.DateFromTime(time.Now().AddDate(0, 0, 3))
	res, err := client.CreateTask(ctx, tasks.CreateTaskRequest{
		TaskListID: listID,
		Title:      "Publish weekly newsletter",
		Notes:      "Coordinate draft, cover image, and final review.",
		Due:        &due,
		Subtasks: []tasks.SubtaskInput{
			{Title: "Draft article", Due: &due},
			{Title: "Review links and formatting"},
			{Title: "Schedule delivery"},
		},
	})
	if err != nil {
		log.Fatalf("create task hierarchy (created parent=%q, subtasks=%d): %v",
			res.Task.ID, len(res.Subtasks), err)
	}

	fmt.Printf("Created parent %s with %d subtasks (log_ids=%v)\n",
		res.Task.ID, len(res.Subtasks), res.LogIDs)
}
