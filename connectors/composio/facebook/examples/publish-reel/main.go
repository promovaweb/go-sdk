// Command publish-reel uploads a hosted video as a Facebook Page Reel in DRAFT
// or SCHEDULED state.
//
// Required environment variables:
//   - COMPOSIO_API_KEY
//   - COMPOSIO_FACEBOOK_CONNECTED_ACCOUNT_ID (or COMPOSIO_FACEBOOK_USER_ID)
//   - FACEBOOK_PAGE_ID
//   - FACEBOOK_REEL_URL (public HTTPS video URL)
//   - COMPOSIO_CONFIRM_WRITE=yes
//
// Optional:
//   - FACEBOOK_REEL_TITLE
//   - FACEBOOK_REEL_DESCRIPTION
//   - FACEBOOK_REEL_STATE (DRAFT or SCHEDULED, default DRAFT)
//   - FACEBOOK_SCHEDULED_AT (RFC3339 UTC timestamp when state is SCHEDULED)
package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"strings"
	"time"

	facebook "github.com/promovaweb/go-sdk/connectors/composio/facebook"
)

// main creates a Facebook Page Reel in DRAFT or SCHEDULED state.
func main() {
	if os.Getenv("COMPOSIO_CONFIRM_WRITE") != "yes" {
		log.Fatal("set COMPOSIO_CONFIRM_WRITE=yes to create a Facebook Page Reel")
	}

	pageID := strings.TrimSpace(os.Getenv("FACEBOOK_PAGE_ID"))
	if pageID == "" {
		log.Fatal("FACEBOOK_PAGE_ID is required")
	}
	fileURL := strings.TrimSpace(os.Getenv("FACEBOOK_REEL_URL"))
	if fileURL == "" {
		log.Fatal("FACEBOOK_REEL_URL is required")
	}

	state := strings.ToUpper(strings.TrimSpace(os.Getenv("FACEBOOK_REEL_STATE")))
	if state == "" {
		state = "DRAFT"
	}

	params := facebook.PublishPageReelParams{
		PageID:      pageID,
		FileURL:     fileURL,
		Title:       os.Getenv("FACEBOOK_REEL_TITLE"),
		Description: os.Getenv("FACEBOOK_REEL_DESCRIPTION"),
		VideoState:  state,
	}
	if state == "SCHEDULED" {
		rawTime := strings.TrimSpace(os.Getenv("FACEBOOK_SCHEDULED_AT"))
		if rawTime == "" {
			log.Fatal("FACEBOOK_SCHEDULED_AT (RFC3339) is required when FACEBOOK_REEL_STATE=SCHEDULED")
		}
		t, err := time.Parse(time.RFC3339, rawTime)
		if err != nil {
			log.Fatalf("parse FACEBOOK_SCHEDULED_AT: %v", err)
		}
		unix := t.UTC().Unix()
		params.ScheduledPublishTime = &unix
	}

	client, err := facebook.NewClientFromEnv()
	if err != nil {
		log.Fatalf("create facebook client: %v", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	res, _, err := client.PublishPageReel(ctx, params)
	if err != nil {
		log.Fatalf("publish page reel: %v", err)
	}
	fmt.Printf("Reel created (state=%s, log_id=%s): %s\n", state, res.LogID, string(res.Data))
}
