// Command video-xray fetches views, likes, and comments for a list of YouTube
// videos in batches of up to 50 IDs using [youtube.Client.VideoStats].
package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"strings"
	"time"

	youtube "github.com/promovaweb/go-sdk/connectors/composio/youtube"
)

// main runs the video-xray example.
func main() {
	rawIDs := strings.TrimSpace(os.Getenv("YOUTUBE_VIDEO_IDS"))
	if rawIDs == "" {
		log.Fatal("set YOUTUBE_VIDEO_IDS with comma-separated YouTube video IDs")
	}
	var ids []string
	for _, part := range strings.Split(rawIDs, ",") {
		if id := strings.TrimSpace(part); id != "" {
			ids = append(ids, id)
		}
	}

	client, err := youtube.NewClientFromEnv()
	if err != nil {
		log.Fatalf("create YouTube client: %v", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	res, err := client.VideoStats(ctx, youtube.VideoStatsInput{VideoIDs: ids})
	if err != nil {
		log.Fatalf("fetch video stats (fetched %d before error): %v", len(res.Videos), err)
	}

	for _, v := range res.Videos {
		fmt.Printf("%s | views=%s likes=%s comments=%s | %s\n",
			v.ID, formatCount(v.ViewCount), formatCount(v.LikeCount), formatCount(v.CommentCount), v.Title)
	}
}

// formatCount formats an optional YouTube metric pointer, printing "n/a" when hidden or omitted.
func formatCount(v *int64) string {
	if v == nil {
		return "n/a"
	}
	return fmt.Sprintf("%d", *v)
}
