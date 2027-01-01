// Command scheduled-queue lists scheduled posts on a Facebook Page and
// optionally reschedules one post to a new UTC timestamp.
//
// Required environment variables:
//   - COMPOSIO_API_KEY
//   - COMPOSIO_FACEBOOK_CONNECTED_ACCOUNT_ID (or COMPOSIO_FACEBOOK_USER_ID)
//   - FACEBOOK_PAGE_ID
//
// Optional for rescheduling:
//   - FACEBOOK_POST_ID
//   - FACEBOOK_SCHEDULED_AT (RFC3339 UTC timestamp, 10m to 6 months ahead)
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

// main lists scheduled posts and optionally reschedules one post.
func main() {
	pageID := strings.TrimSpace(os.Getenv("FACEBOOK_PAGE_ID"))
	if pageID == "" {
		log.Fatal("FACEBOOK_PAGE_ID is required")
	}

	client, err := facebook.NewClientFromEnv()
	if err != nil {
		log.Fatalf("create facebook client: %v", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	limit := int64(20)
	listRes, _, err := client.GetScheduledPosts(ctx, facebook.GetScheduledPostsParams{
		PageID: pageID,
		Limit:  &limit,
		Fields: "id,message,scheduled_publish_time",
	})
	if err != nil {
		log.Fatalf("list scheduled posts: %v", err)
	}
	fmt.Printf("Scheduled posts fetched (log_id=%s): %s\n", listRes.LogID, string(listRes.Data))

	postID := strings.TrimSpace(os.Getenv("FACEBOOK_POST_ID"))
	rawTime := strings.TrimSpace(os.Getenv("FACEBOOK_SCHEDULED_AT"))
	if postID == "" || rawTime == "" {
		return
	}
	if os.Getenv("COMPOSIO_CONFIRM_WRITE") != "yes" {
		log.Fatal("set COMPOSIO_CONFIRM_WRITE=yes to reschedule the post")
	}

	scheduledAt, err := time.Parse(time.RFC3339, rawTime)
	if err != nil {
		log.Fatalf("parse FACEBOOK_SCHEDULED_AT (RFC3339): %v", err)
	}

	res, err := client.RescheduleScheduledPost(ctx, facebook.RescheduleScheduledPostInput{
		PageID:      pageID,
		PostID:      postID,
		ScheduledAt: scheduledAt,
	})
	if err != nil {
		log.Fatalf("reschedule post: %v", err)
	}
	fmt.Printf("Rescheduled post_id=%s to %s (log_id=%s)\n", res.PostID, res.ScheduledAt.Format(time.RFC3339), res.LogID)
}
