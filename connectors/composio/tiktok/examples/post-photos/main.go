// Command post-photos uploads a photo carousel (1 to 35 HTTPS URLs) to TikTok
// and polls its publish status.
package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"strings"
	"time"

	tiktok "github.com/promovaweb/go-sdk/connectors/composio/tiktok"
)

// main uploads a photo carousel and polls its publish status.
func main() {
	if os.Getenv("COMPOSIO_CONFIRM_WRITE") != "yes" {
		log.Fatal("set COMPOSIO_CONFIRM_WRITE=yes to post photos to TikTok")
	}
	rawURLs := os.Getenv("TIKTOK_PHOTO_URLS")
	if strings.TrimSpace(rawURLs) == "" {
		log.Fatal("set TIKTOK_PHOTO_URLS to comma-separated HTTPS image URLs from a TikTok-verified domain")
	}
	urls := strings.Split(rawURLs, ",")

	client, err := tiktok.NewClientFromEnv()
	if err != nil {
		log.Fatalf("create tiktok client: %v", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
	defer cancel()

	// Mode defaults to MEDIA_UPLOAD (inbox draft). Set Mode=PhotoModeDirectPost
	// and PrivacyLevel to publish directly after QueryCreatorInfo verification.
	posted, err := client.PublishPhotos(ctx, tiktok.PublishPhotosInput{
		PhotoURLs:   urls,
		CoverIndex:  0,
		Title:       "Carrossel de fotos",
		Description: "Slides enviados pelo SDK Go da Composio",
	})
	if err != nil {
		log.Fatalf("post photos: %v", err)
	}
	fmt.Printf("Photo post initiated (publish_id=%s, mode=%s, log_id=%s)\n", posted.PublishID, posted.Mode, posted.LogID)

	status, err := client.WaitPublishStatus(ctx, tiktok.WaitPublishStatusInput{
		PublishID: posted.PublishID,
		Timeout:   2 * time.Minute,
	})
	if err != nil {
		log.Fatalf("wait publish status (state=%s): %v", status.State, err)
	}
	fmt.Printf("Final state: %s (raw=%s)\n", status.State, status.RawStatus)
}
