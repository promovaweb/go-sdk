// Command attendance-report prints total attendance per participant for a past
// Zoom meeting, merging overlapping sessions.
package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"strings"

	zoom "github.com/promovaweb/go-sdk/connectors/composio/zoom"
)

// main runs the attendance report example.
func main() {
	meetingID := strings.TrimSpace(os.Getenv("ZOOM_MEETING_ID"))
	if meetingID == "" {
		log.Fatal("define ZOOM_MEETING_ID with a numeric meeting ID or instance UUID")
	}

	client, err := zoom.NewClientFromEnv()
	if err != nil {
		log.Fatalf("create zoom client: %v", err)
	}

	res, err := client.AttendanceReport(context.Background(), zoom.AttendanceRequest{
		MeetingID: meetingID,
	})
	if err != nil {
		log.Fatalf("attendance report: %v", err)
	}

	fmt.Printf("Attendance for %s (%d participants across %d pages):\n", res.MeetingID, len(res.Entries), res.PagesRead)
	for _, entry := range res.Entries {
		note := ""
		if entry.Ongoing {
			note = " [ongoing]"
		} else if entry.EndEstimated {
			note = " [end estimated]"
		}
		if entry.IdentityUncertain {
			note += " [identity uncertain: grouped by name]"
		}
		fmt.Printf("- %s (%s): %s across %d session(s)%s\n",
			entry.Name, entry.Key, entry.TotalDuration, entry.Sessions, note)
	}
}
