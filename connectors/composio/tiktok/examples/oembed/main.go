// Command oembed fetches public TikTok embed HTML and metadata for a video or
// creator profile URL using TIKTOK_GET_OEMBED.
package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"time"

	tiktok "github.com/promovaweb/go-sdk/connectors/composio/tiktok"
)

// main fetches oEmbed metadata for a public TikTok URL.
func main() {
	videoURL := os.Getenv("TIKTOK_VIDEO_URL")
	if videoURL == "" {
		videoURL = "https://www.tiktok.com/@scout2015/video/6718335390845095173"
	}

	client, err := tiktok.NewClientFromEnv()
	if err != nil {
		log.Fatalf("create tiktok client: %v", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	res, _, err := client.GetOEmbed(ctx, tiktok.GetOEmbedParams{URL: videoURL})
	if err != nil {
		log.Fatalf("get oembed: %v", err)
	}

	var out struct {
		Title      string `json:"title"`
		AuthorName string `json:"author_name"`
		HTML       string `json:"html"`
	}
	if err := res.Decode(&out); err != nil {
		log.Fatalf("decode oembed: %v", err)
	}
	fmt.Printf("Author: %s\nTitle: %s\nHTML bytes: %d (log_id=%s)\n", out.AuthorName, out.Title, len(out.HTML), res.LogID)
}
