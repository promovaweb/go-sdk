// Command weekly_recordings lists Google Meet conferences from the last 7 days
// and prints the Google Drive file IDs for every available recording.
package main

import (
	"context"
	"fmt"
	"log"
	"time"

	meet "github.com/promovaweb/go-sdk/connectors/composio/google-meet"
)

// main runs the weekly_recordings example.
func main() {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	client, err := meet.NewClientFromEnv()
	if err != nil {
		log.Fatalf("create client: %v", err)
	}

	since := time.Now().UTC().AddDate(0, 0, -7).Format(time.RFC3339)
	res, _, err := client.ListConferenceRecords(ctx, meet.ListConferenceRecordsParams{
		Filter: fmt.Sprintf(`start_time >= %q`, since),
	})
	if err != nil {
		log.Fatalf("list conferences: %v", err)
	}

	var payload struct {
		ConferenceRecords []struct {
			Name      string `json:"name"`
			StartTime string `json:"startTime"`
		} `json:"conferenceRecords"`
	}
	if err := res.Decode(&payload); err != nil {
		log.Fatalf("decode conferences: %v", err)
	}

	for _, conf := range payload.ConferenceRecords {
		recs, err := client.ConferenceRecordings(ctx, meet.RecordingsRequest{
			ConferenceRecordID: conf.Name,
		})
		if err != nil {
			log.Fatalf("list recordings for %s: %v", conf.Name, err)
		}
		fmt.Printf("Conference %s (%s): %d recording(s)\n", conf.Name, conf.StartTime, len(recs.Recordings))
		for _, r := range recs.Recordings {
			fmt.Printf("  - %s [%s] drive_file=%s url=%s\n", r.ID, r.State, r.DriveFileID, r.ExportURI)
		}
	}
}
