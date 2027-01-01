// Command transcript_minutes reads the latest Google Meet conference and prints
// its chronological transcript with resolved speaker names.
package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"time"

	meet "github.com/promovaweb/go-sdk/connectors/composio/google-meet"
)

// main runs the transcript_minutes example.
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
		latest, err = client.LatestConference(ctx, meet.LatestConferenceRequest{
			SpaceName: os.Getenv("GOOGLEMEET_SPACE_NAME"),
		})
		if err != nil {
			log.Fatalf("find latest conference: %v", err)
		}
		confID = latest.Conference.ID
		fmt.Printf("Latest conference: %s (started %s)\n", confID, latest.Conference.StartTime.Format(time.RFC3339))
	}

	tr, err := client.FullTranscript(ctx, meet.TranscriptRequest{
		ConferenceRecordID: confID,
		ResolveSpeakers:    true,
	})
	if err != nil {
		log.Fatalf("read transcript: %v", err)
	}

	fmt.Printf("Transcript %s (%d segments, pages=%d)\n", tr.TranscriptID, len(tr.Entries), tr.PagesRead)
	for _, line := range tr.Entries {
		speaker := line.SpeakerName
		if speaker == "" {
			speaker = line.Participant
		}
		fmt.Printf("[%s] %s: %s\n", line.StartTime.Format("15:04:05"), speaker, line.Text)
	}
}
