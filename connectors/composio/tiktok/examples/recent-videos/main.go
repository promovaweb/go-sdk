// Command recent-videos lists the creator's recent public TikTok videos and
// queries their metrics in batches of up to 20 IDs.
package main

import (
	"context"
	"fmt"
	"log"
	"time"

	tiktok "github.com/promovaweb/go-sdk/connectors/composio/tiktok"
)

// main lists recent public TikTok videos and prints their metrics.
func main() {
	client, err := tiktok.NewClientFromEnv()
	if err != nil {
		log.Fatalf("create tiktok client: %v", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	summary, err := client.RecentVideosSummary(ctx, tiktok.RecentVideosInput{
		PageSize: 10,
		MaxPages: 2,
	})
	if err != nil {
		log.Fatalf("recent videos summary: %v", err)
	}

	fmt.Printf("Videos found: %d (pages=%d, truncated=%t)\n", len(summary.Videos), summary.PagesFetched, summary.Truncated)
	for _, v := range summary.Videos {
		views := "n/a"
		if v.ViewCount != nil {
			views = fmt.Sprintf("%d", *v.ViewCount)
		}
		likes := "n/a"
		if v.LikeCount != nil {
			likes = fmt.Sprintf("%d", *v.LikeCount)
		}
		fmt.Printf("- %s | views=%s likes=%s | %s\n", v.ID, views, likes, v.Title)
	}
}
