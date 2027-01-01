// Command upload-draft streams a local video file to the creator's TikTok inbox
// as a draft and polls its status until it arrives in the inbox.
package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"time"

	tiktok "github.com/promovaweb/go-sdk/connectors/composio/tiktok"
)

// main streams a local video file to the TikTok inbox as a draft.
func main() {
	if os.Getenv("COMPOSIO_CONFIRM_WRITE") != "yes" {
		log.Fatal("set COMPOSIO_CONFIRM_WRITE=yes to upload a video draft to TikTok")
	}
	videoPath := os.Getenv("TIKTOK_VIDEO_FILE")
	if videoPath == "" {
		log.Fatal("set TIKTOK_VIDEO_FILE to a local MP4/MOV/WEBM file path")
	}

	f, err := os.Open(videoPath) //nolint:gosec // User-supplied example file path.
	if err != nil {
		log.Fatalf("open video file: %v", err)
	}
	defer func() { _ = f.Close() }()

	client, err := tiktok.NewClientFromEnv()
	if err != nil {
		log.Fatalf("create tiktok client: %v", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
	defer cancel()

	// Publish defaults to false, sending the video to the creator's inbox as a draft.
	uploaded, err := client.UploadVideoStream(ctx, tiktok.UploadVideoStreamInput{
		FileName: filepath.Base(videoPath),
		MIMEType: "video/mp4",
		Body:     f,
	})
	if err != nil {
		log.Fatalf("upload video draft: %v", err)
	}
	fmt.Printf("Draft uploaded (publish_id=%s, log_id=%s)\n", uploaded.PublishID, uploaded.LogID)

	status, err := client.WaitPublishStatus(ctx, tiktok.WaitPublishStatusInput{
		PublishID: uploaded.PublishID,
		Timeout:   2 * time.Minute,
	})
	if err != nil {
		log.Fatalf("wait publish status (state=%s): %v", status.State, err)
	}
	fmt.Printf("Final state: %s (raw=%s, attempts=%d)\n", status.State, status.RawStatus, status.Attempts)
}
