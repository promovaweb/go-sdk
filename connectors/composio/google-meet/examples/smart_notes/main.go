// Command smart_notes lists Gemini Smart Notes metadata for the latest Google
// Meet conference so client meetings can be cataloged with their Docs links.
package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"strings"
	"time"

	meet "github.com/promovaweb/go-sdk/connectors/composio/google-meet"
)

// main runs the smart_notes example.
func main() {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	client, err := meet.NewClientFromEnv()
	if err != nil {
		log.Fatalf("create client: %v", err)
	}

	confID := strings.TrimSpace(os.Getenv("GOOGLEMEET_CONFERENCE_RECORD_ID"))
	if confID == "" {
		var latest meet.ConferenceResult
		latest, err = client.LatestConference(ctx, meet.LatestConferenceRequest{})
		if err != nil {
			log.Fatalf("find latest conference: %v", err)
		}
		confID = latest.Conference.ID
	}
	parent := confID
	if !strings.HasPrefix(parent, "conferenceRecords/") {
		parent = "conferenceRecords/" + parent
	}

	res, _, err := client.ListSmartNotes(ctx, meet.ListSmartNotesParams{
		Parent: parent,
	})
	if err != nil {
		log.Fatalf("list smart notes: %v", err)
	}

	var payload struct {
		SmartNotes []struct {
			Name            string `json:"name"`
			State           string `json:"state"`
			DocsDestination struct {
				Document  string `json:"document"`
				ExportURI string `json:"exportUri"`
			} `json:"docsDestination"`
		} `json:"smartNotes"`
	}
	if err := res.Decode(&payload); err != nil {
		log.Fatalf("decode smart notes: %v", err)
	}

	fmt.Printf("Smart Notes for %s (%d found):\n", parent, len(payload.SmartNotes))
	for _, note := range payload.SmartNotes {
		fmt.Printf("- %s [%s] doc=%s url=%s\n",
			note.Name, note.State, note.DocsDestination.Document, note.DocsDestination.ExportURI)
	}
}
