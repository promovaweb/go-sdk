// Command weekly-cleanup moves a pending task to another list and clears
// completed tasks from the source list with explicit confirmation.
package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"time"

	tasks "github.com/promovaweb/go-sdk/connectors/composio/google-tasks"
)

// main runs the weekly cleanup example.
func main() {
	if os.Getenv("COMPOSIO_CONFIRM_WRITE") != "yes" {
		log.Fatal("set COMPOSIO_CONFIRM_WRITE=yes to run this write example")
	}

	sourceList := os.Getenv("GOOGLETASKS_SOURCE_LIST_ID")
	destList := os.Getenv("GOOGLETASKS_DEST_LIST_ID")
	taskID := os.Getenv("GOOGLETASKS_TASK_ID")
	if sourceList == "" || destList == "" || taskID == "" {
		log.Fatal("set GOOGLETASKS_SOURCE_LIST_ID, GOOGLETASKS_DEST_LIST_ID, and GOOGLETASKS_TASK_ID")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	client, err := tasks.NewClientFromEnv()
	if err != nil {
		log.Fatalf("create client: %v", err)
	}

	moved, err := client.MoveTaskToList(ctx, tasks.MoveTaskToListRequest{
		SourceTaskListID:      sourceList,
		TaskID:                taskID,
		DestinationTaskListID: destList,
	})
	if err != nil {
		log.Fatalf("move task: %v", err)
	}
	fmt.Printf("Moved task %s to list %s (log_id=%s)\n", moved.Task.ID, destList, moved.LogID)

	cleared, err := client.ClearCompletedTasks(ctx, tasks.ClearCompletedRequest{
		TaskListID:   sourceList,
		ConfirmClear: true,
	})
	if err != nil {
		log.Fatalf("clear completed tasks: %v", err)
	}
	fmt.Printf("Cleared completed tasks from %s (log_id=%s)\n", cleared.TaskListID, cleared.LogID)
}
