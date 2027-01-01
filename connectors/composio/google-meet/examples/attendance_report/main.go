// Command attendance_report builds a conference attendance sheet with merged
// presence duration per participant, marking active sessions as ongoing.
package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"time"

	meet "github.com/promovaweb/go-sdk/connectors/composio/google-meet"
)

// main runs the attendance_report example.
func main() {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	client, err := meet.NewClientFromEnv()
	if err != nil {
		log.Fatalf("create client: %v", err)
	}

	confID := os.Getenv("GOOGLEMEET_CONFERENCE_RECORD_ID")
	if confID == "" {
		var latest meet.ConferenceResult
		latest, err = client.LatestConference(ctx, meet.LatestConferenceRequest{})
		if err != nil {
			log.Fatalf("find latest conference: %v", err)
		}
		confID = latest.Conference.ID
	}

	report, err := client.AttendanceReport(ctx, meet.AttendanceRequest{
		ConferenceRecordID: confID,
	})
	if err != nil {
		log.Fatalf("build attendance report: %v", err)
	}

	fmt.Printf("Attendance for conference %s (%d participants):\n", report.ConferenceRecordID, len(report.Entries))
	for _, entry := range report.Entries {
		name := entry.DisplayName
		if name == "" {
			name = entry.ParticipantID
		}
		status := "finished"
		if entry.Ongoing {
			status = "ongoing"
		} else if entry.EndEstimated {
			status = "estimated"
		}
		fmt.Printf("- %s (%s): %s [%s, sessions=%d]\n",
			name, entry.UserType, entry.TotalDuration.Round(time.Second), status, len(entry.Sessions))
	}
}
