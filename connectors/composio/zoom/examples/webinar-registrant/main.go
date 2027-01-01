// Command webinar-registrant registers a participant in a Zoom webinar.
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

// main runs the webinar registrant example.
func main() {
	if os.Getenv("COMPOSIO_CONFIRM_WRITE") != "yes" {
		log.Fatal("set COMPOSIO_CONFIRM_WRITE=yes to confirm this write operation")
	}

	webinarID := strings.TrimSpace(os.Getenv("ZOOM_WEBINAR_ID"))
	email := strings.TrimSpace(os.Getenv("ZOOM_REGISTRANT_EMAIL"))
	firstName := strings.TrimSpace(os.Getenv("ZOOM_REGISTRANT_FIRST_NAME"))
	if webinarID == "" || email == "" || firstName == "" {
		log.Fatal("define ZOOM_WEBINAR_ID, ZOOM_REGISTRANT_EMAIL, and ZOOM_REGISTRANT_FIRST_NAME")
	}

	client, err := zoom.NewClientFromEnv()
	if err != nil {
		log.Fatalf("create zoom client: %v", err)
	}

	res, _, err := client.AddWebinarRegistrant(context.Background(), zoom.AddWebinarRegistrantParams{
		WebinarID: webinarID,
		Email:     email,
		FirstName: firstName,
		LastName:  strings.TrimSpace(os.Getenv("ZOOM_REGISTRANT_LAST_NAME")),
	})
	if err != nil {
		log.Fatalf("add webinar registrant: %v", err)
	}

	var out struct {
		RegistrantID string `json:"registrant_id"`
		JoinURL      string `json:"join_url"`
	}
	if err := res.Decode(&out); err != nil {
		log.Fatalf("decode registrant response: %v", err)
	}

	fmt.Printf("Registrant %s created (log_id=%s)\n", out.RegistrantID, res.LogID)
}
