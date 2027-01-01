// Command onboarding-batch creates a checklist of onboarding tasks in a single
// batch call via GOOGLETASKS_BATCH_EXECUTE.
package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"time"

	tasks "github.com/promovaweb/go-sdk/connectors/composio/google-tasks"
)

// main runs the onboarding batch creation example.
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

	due := tasks.DateFromTime(time.Now().AddDate(0, 0, 7)).RFC3339MidnightUTC()
	titles := []string{
		"Configure corporate email",
		"Grant repository access",
		"Schedule kickoff call",
		"Review security handbook",
		"Complete local dev setup",
	}

	requests := make([]json.RawMessage, 0, len(titles))
	for _, title := range titles {
		sub, marshalErr := json.Marshal(map[string]any{
			"method": "POST",
			"path":   "/tasks/v1/lists/" + listID + "/tasks",
			"body": map[string]any{
				"title": title,
				"due":   due,
			},
		})
		if marshalErr != nil {
			log.Fatalf("encode sub-request: %v", marshalErr)
		}
		requests = append(requests, sub)
	}

	res, _, err := client.BatchExecute(ctx, tasks.BatchExecuteParams{
		Requests: requests,
	})
	if err != nil {
		log.Fatalf("batch execute: %v", err)
	}

	fmt.Printf("Batch executed (log_id=%s, items=%d)\n", res.LogID, len(requests))
}
