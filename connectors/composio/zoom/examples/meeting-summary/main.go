// Command meeting-summary retrieves the Zoom AI Companion summary for a
// meeting ID (resolving the latest ended instance) or an instance UUID.
package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"strings"

	zoom "github.com/promovaweb/go-sdk/connectors/composio/zoom"
)

// main runs the AI meeting summary example.
func main() {
	meetingID := strings.TrimSpace(os.Getenv("ZOOM_MEETING_ID"))
	meetingUUID := strings.TrimSpace(os.Getenv("ZOOM_MEETING_UUID"))
	if meetingID == "" && meetingUUID == "" {
		log.Fatal("define ZOOM_MEETING_ID or ZOOM_MEETING_UUID")
	}

	client, err := zoom.NewClientFromEnv()
	if err != nil {
		log.Fatalf("create zoom client: %v", err)
	}

	res, err := client.MeetingSummary(context.Background(), zoom.MeetingSummaryRequest{
		MeetingID:   meetingID,
		MeetingUUID: meetingUUID,
	})
	if err != nil {
		log.Fatalf("fetch meeting summary: %v", err)
	}

	fmt.Printf("Topic: %s (instance %s)\n", res.Topic, res.MeetingUUID)
	fmt.Printf("Overview:\n%s\n", res.Overview)
	for _, sec := range res.Details {
		fmt.Printf("\n## %s\n%s\n", sec.Label, sec.Summary)
	}
	if len(res.NextSteps) > 0 {
		fmt.Println("\nNext steps:")
		for _, step := range res.NextSteps {
			fmt.Printf("- %s\n", step)
		}
	}
}
