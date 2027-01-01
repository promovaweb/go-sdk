// Command upload-batch sends multiple pre-uploaded video file descriptors to
// TikTok's inbox concurrently via TIKTOK_UPLOAD_VIDEOS.
package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"strings"
	"time"

	tiktok "github.com/promovaweb/go-sdk/connectors/composio/tiktok"
)

// main uploads multiple video files to the TikTok inbox in parallel.
func main() {
	if os.Getenv("COMPOSIO_CONFIRM_WRITE") != "yes" {
		log.Fatal("set COMPOSIO_CONFIRM_WRITE=yes to upload a batch of videos to TikTok")
	}
	rawKeys := os.Getenv("TIKTOK_BATCH_S3_KEYS")
	if strings.TrimSpace(rawKeys) == "" {
		log.Fatal("set TIKTOK_BATCH_S3_KEYS to comma-separated Composio S3 keys")
	}

	keys := strings.Split(rawKeys, ",")
	files := make([]json.RawMessage, 0, len(keys))
	for i, key := range keys {
		clean := strings.TrimSpace(key)
		if clean == "" {
			continue
		}
		entry, err := json.Marshal(map[string]string{
			"name":     fmt.Sprintf("clip-%d.mp4", i+1),
			"mimetype": "video/mp4",
			"s3key":    clean,
		})
		if err != nil {
			log.Fatalf("encode file entry: %v", err)
		}
		files = append(files, entry)
	}

	client, err := tiktok.NewClientFromEnv()
	if err != nil {
		log.Fatalf("create tiktok client: %v", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
	defer cancel()

	publish := false
	maxWorkers := int64(3)
	res, _, err := client.UploadVideos(ctx, tiktok.UploadVideosParams{
		FilesToUpload: files,
		Publish:       &publish,
		MaxWorkers:    &maxWorkers,
	})
	if err != nil {
		log.Fatalf("upload batch: %v", err)
	}
	fmt.Printf("Batch uploaded to inbox (files=%d, log_id=%s)\n", len(files), res.LogID)
}
