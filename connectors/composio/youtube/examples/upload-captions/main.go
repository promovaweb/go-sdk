// Command upload-captions streams a local .srt or .vtt caption file to an owned
// YouTube video using [youtube.Client.UploadCaption].
//
// Requires COMPOSIO_CONFIRM_WRITE=yes because it writes to the channel.
package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"
	"time"

	youtube "github.com/promovaweb/go-sdk/connectors/composio/youtube"
)

// main runs the upload-captions example.
func main() {
	if os.Getenv("COMPOSIO_CONFIRM_WRITE") != "yes" {
		log.Fatal("set COMPOSIO_CONFIRM_WRITE=yes to upload a caption track")
	}

	videoID := strings.TrimSpace(os.Getenv("YOUTUBE_VIDEO_ID"))
	filePath := strings.TrimSpace(os.Getenv("YOUTUBE_CAPTION_FILE"))
	language := strings.TrimSpace(os.Getenv("YOUTUBE_CAPTION_LANGUAGE"))
	name := os.Getenv("YOUTUBE_CAPTION_NAME")
	if videoID == "" || filePath == "" {
		log.Fatal("set YOUTUBE_VIDEO_ID and YOUTUBE_CAPTION_FILE")
	}
	if language == "" {
		language = "pt-BR"
	}
	if strings.TrimSpace(name) == "" {
		name = "Português (Brasil)"
	}

	f, err := os.Open(filePath) //nolint:gosec // Example opens user-specified caption file from env.
	if err != nil {
		log.Fatalf("open caption file: %v", err)
	}
	defer func() { _ = f.Close() }()

	client, err := youtube.NewClientFromEnv()
	if err != nil {
		log.Fatalf("create YouTube client: %v", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	res, err := client.UploadCaption(ctx, youtube.UploadCaptionInput{
		VideoID:  videoID,
		Language: language,
		Name:     name,
		FileName: filepath.Base(filePath),
		Body:     f,
	})
	if err != nil {
		log.Fatalf("upload caption: %v", err)
	}

	fmt.Printf("caption uploaded: id=%s video=%s language=%s log_id=%s\n", res.CaptionID, res.VideoID, res.Language, res.LogID)
}
