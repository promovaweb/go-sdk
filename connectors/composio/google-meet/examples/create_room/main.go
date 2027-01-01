// Command create_room creates a moderated Google Meet space with automatic
// recording and optional co-hosts. Requires COMPOSIO_CONFIRM_WRITE=yes.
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

// main runs the create_room example.
func main() {
	if os.Getenv("COMPOSIO_CONFIRM_WRITE") != "yes" {
		log.Fatal("set COMPOSIO_CONFIRM_WRITE=yes to create a Google Meet room")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	client, err := meet.NewClientFromEnv()
	if err != nil {
		log.Fatalf("create client: %v", err)
	}

	var coHosts []string
	if raw := strings.TrimSpace(os.Getenv("GOOGLEMEET_COHOSTS")); raw != "" {
		for _, item := range strings.Split(raw, ",") {
			if email := strings.TrimSpace(item); email != "" {
				coHosts = append(coHosts, email)
			}
		}
	}

	autoRec := true
	room, err := client.CreateRoom(ctx, meet.CreateRoomRequest{
		AccessType:    "TRUSTED",
		Moderation:    "ON",
		AutoRecording: &autoRec,
		CoHosts:       coHosts,
	})
	if err != nil {
		log.Fatalf("create room: %v", err)
	}

	fmt.Printf("Space: %s\nMeet URL: %s\nCode: %s\nCo-hosts added: %d\n",
		room.Name, room.MeetingURI, room.MeetingCode, len(room.CoHostsAdded))
}
