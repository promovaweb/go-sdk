// Command transcript fetches a Zoom meeting transcript and prints its cues.
package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"strings"

	zoom "github.com/promovaweb/go-sdk/connectors/composio/zoom"
)

// main runs the meeting transcript example.
func main() {
	meetingID := strings.TrimSpace(os.Getenv("ZOOM_MEETING_ID"))
	if meetingID == "" {
		log.Fatal("define ZOOM_MEETING_ID with a numeric meeting ID or instance UUID")
	}

	client, err := zoom.NewClientFromEnv()
	if err != nil {
		log.Fatalf("create zoom client: %v", err)
	}

	res, err := client.MeetingTranscript(context.Background(), zoom.MeetingTranscriptRequest{
		MeetingID: meetingID,
	})
	if err != nil {
		log.Fatalf("fetch transcript: %v", err)
	}

	if len(res.Cues) > 0 {
		for _, cue := range res.Cues {
			if cue.Speaker != "" {
				fmt.Printf("[%s -> %s] %s: %s\n", cue.Start, cue.End, cue.Speaker, cue.Text)
			} else {
				fmt.Printf("[%s -> %s] %s\n", cue.Start, cue.End, cue.Text)
			}
		}
		return
	}
	if res.DownloadURL != "" {
		fmt.Printf("Transcript file %q available at %s\n", res.FileName, res.DownloadURL)
		return
	}
	fmt.Println(res.Content)
}
