// Command carousel-post publishes a multi-photo carousel post to a Facebook Page.
//
// Required environment variables:
//   - COMPOSIO_API_KEY
//   - COMPOSIO_FACEBOOK_CONNECTED_ACCOUNT_ID (or COMPOSIO_FACEBOOK_USER_ID)
//   - FACEBOOK_PAGE_ID
//   - FACEBOOK_PHOTO_URLS (comma-separated public HTTPS image URLs)
//   - COMPOSIO_CONFIRM_WRITE=yes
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

// main publishes a multi-photo post when COMPOSIO_CONFIRM_WRITE=yes is set.
func main() {
	if os.Getenv("COMPOSIO_CONFIRM_WRITE") != "yes" {
		log.Fatal("set COMPOSIO_CONFIRM_WRITE=yes to publish a multi-photo post on Facebook")
	}

	pageID := strings.TrimSpace(os.Getenv("FACEBOOK_PAGE_ID"))
	if pageID == "" {
		log.Fatal("FACEBOOK_PAGE_ID is required")
	}
	rawURLs := strings.TrimSpace(os.Getenv("FACEBOOK_PHOTO_URLS"))
	if rawURLs == "" {
		log.Fatal("FACEBOOK_PHOTO_URLS is required (comma-separated HTTPS image URLs)")
	}
	photoURLs := strings.Split(rawURLs, ",")
	message := os.Getenv("FACEBOOK_POST_MESSAGE")
	if message == "" {
		message = "Galeria publicada em Go pelo Composio."
	}

	client, err := facebook.NewClientFromEnv()
	if err != nil {
		log.Fatalf("create facebook client: %v", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
	defer cancel()

	res, err := client.PublishPost(ctx, facebook.PublishPostInput{
		PageID:    pageID,
		Message:   message,
		PhotoURLs: photoURLs,
	})
	if err != nil {
		log.Fatalf("publish carousel post: %v", err)
	}

	fmt.Printf("Published carousel post_id=%s log_id=%s\n", res.PostID, res.LogID)
}
