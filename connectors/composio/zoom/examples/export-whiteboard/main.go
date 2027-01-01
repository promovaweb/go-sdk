// Command export-whiteboard triggers a PDF export task for a Zoom Whiteboard.
// Set COMPOSIO_CONFIRM_WRITE=yes before running.
package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"strings"

	zoom "github.com/promovaweb/go-sdk/connectors/composio/zoom"
)

// main runs the whiteboard PDF export example.
func main() {
	if os.Getenv("COMPOSIO_CONFIRM_WRITE") != "yes" {
		log.Fatal("set COMPOSIO_CONFIRM_WRITE=yes to confirm this write operation")
	}

	whiteboardID := strings.TrimSpace(os.Getenv("ZOOM_WHITEBOARD_ID"))
	if whiteboardID == "" {
		log.Fatal("define ZOOM_WHITEBOARD_ID with the whiteboard ID to export")
	}

	client, err := zoom.NewClientFromEnv()
	if err != nil {
		log.Fatalf("create zoom client: %v", err)
	}

	res, _, err := client.CreateWhiteboardExport(context.Background(), zoom.CreateWhiteboardExportParams{
		WhiteboardIDs: []string{whiteboardID},
	})
	if err != nil {
		log.Fatalf("create whiteboard export: %v", err)
	}

	fmt.Printf("Whiteboard export requested (log_id=%s)\n", res.LogID)
}
