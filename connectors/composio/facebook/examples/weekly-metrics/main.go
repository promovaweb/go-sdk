// Command weekly-metrics fetches Page-level insights and per-post insights for
// the most recent posts of a Facebook Page (read-only).
//
// Required environment variables:
//   - COMPOSIO_API_KEY
//   - COMPOSIO_FACEBOOK_CONNECTED_ACCOUNT_ID (or COMPOSIO_FACEBOOK_USER_ID)
//   - FACEBOOK_PAGE_ID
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

// main fetches weekly Page metrics and per-post metrics for recent posts.
func main() {
	pageID := strings.TrimSpace(os.Getenv("FACEBOOK_PAGE_ID"))
	if pageID == "" {
		log.Fatal("FACEBOOK_PAGE_ID is required")
	}

	client, err := facebook.NewClientFromEnv()
	if err != nil {
		log.Fatalf("create facebook client: %v", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
	defer cancel()

	limit := int64(5)
	postsRes, _, err := client.GetPagePosts(ctx, facebook.GetPagePostsParams{
		PageID: pageID,
		Limit:  &limit,
		Fields: "id,created_time",
	})
	if err != nil {
		log.Fatalf("get page posts: %v", err)
	}

	var decoded struct {
		Data []struct {
			ID string `json:"id"`
		} `json:"data"`
	}
	_ = postsRes.Decode(&decoded)
	postIDs := make([]string, 0, len(decoded.Data))
	for _, p := range decoded.Data {
		if strings.TrimSpace(p.ID) != "" {
			postIDs = append(postIDs, p.ID)
		}
	}

	summary, err := client.PageMetricsSummary(ctx, facebook.PageMetricsSummaryInput{
		PageID:      pageID,
		Metrics:     "page_follows,page_daily_follows_unique",
		Period:      "week",
		PostIDs:     postIDs,
		PostMetrics: "post_media_view,post_total_media_view_unique",
		PostPeriod:  "lifetime",
	})
	if err != nil {
		log.Fatalf("page metrics summary: %v", err)
	}

	fmt.Printf("Page metrics (%d series, log_id=%s):\n", len(summary.PageMetrics), summary.LogID)
	for _, m := range summary.PageMetrics {
		fmt.Printf("- %s (%s): %d points\n", m.Name, m.Period, len(m.Values))
	}
	for postID, series := range summary.PostMetrics {
		fmt.Printf("Post %s: %d series\n", postID, len(series))
	}
}
