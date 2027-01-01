// Command recent-tasks-sync polls recently updated tasks in a list, matching
// the workflow used alongside GOOGLETASKS_NEW_TASK_CREATED_TRIGGER.
package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"time"

	tasks "github.com/promovaweb/go-sdk/connectors/composio/google-tasks"
)

// main runs the recent tasks sync example.
func main() {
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

	since := time.Now().UTC().Add(-24 * time.Hour).Format(time.RFC3339)
	maxResults := int64(20)
	res, _, err := client.ListTasks(ctx, tasks.ListTasksParams{
		TasklistID: listID,
		UpdatedMin: since,
		MaxResults: &maxResults,
	})
	if err != nil {
		log.Fatalf("list recent tasks: %v", err)
	}

	var payload struct {
		Tasks []struct {
			ID      string `json:"id"`
			Title   string `json:"title"`
			Status  string `json:"status"`
			Updated string `json:"updated"`
		} `json:"tasks"`
		Items []struct {
			ID      string `json:"id"`
			Title   string `json:"title"`
			Status  string `json:"status"`
			Updated string `json:"updated"`
		} `json:"items"`
	}
	if err := res.Decode(&payload); err != nil {
		log.Fatalf("decode tasks: %v", err)
	}

	count := len(payload.Tasks) + len(payload.Items)
	fmt.Printf("Tasks updated since %s in %s: %d (log_id=%s)\n", since, listID, count, res.LogID)
	for _, t := range payload.Tasks {
		fmt.Printf("- %s (%s, updated %s)\n", t.Title, t.Status, t.Updated)
	}
	for _, t := range payload.Items {
		fmt.Printf("- %s (%s, updated %s)\n", t.Title, t.Status, t.Updated)
	}
}
