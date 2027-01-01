// Command moderate-comments lists recent comment threads on a video and
// optionally replies to the first comment when COMPOSIO_CONFIRM_WRITE=yes and
// YOUTUBE_REPLY_TEXT are set.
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

// main runs the moderate-comments example.
func main() {
	videoID := strings.TrimSpace(os.Getenv("YOUTUBE_VIDEO_ID"))
	if videoID == "" {
		log.Fatal("set YOUTUBE_VIDEO_ID")
	}

	client, err := youtube.NewClientFromEnv()
	if err != nil {
		log.Fatalf("create YouTube client: %v", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	list, err := client.ListComments(ctx, youtube.ListCommentsInput{
		VideoID:  videoID,
		Order:    "time",
		PageSize: 20,
		MaxPages: 2,
	})
	if err != nil {
		log.Fatalf("list comments (fetched %d): %v", len(list.Comments), err)
	}

	fmt.Printf("found %d comment threads across %d page(s)\n", len(list.Comments), list.PagesFetched)
	for _, c := range list.Comments {
		fmt.Printf("- %s (replies=%d, likes=%d)\n", c.TopLevelCommentID, c.TotalReplyCount, c.LikeCount)
	}

	replyText := os.Getenv("YOUTUBE_REPLY_TEXT")
	if strings.TrimSpace(replyText) == "" || len(list.Comments) == 0 {
		return
	}
	if os.Getenv("COMPOSIO_CONFIRM_WRITE") != "yes" {
		log.Fatal("set COMPOSIO_CONFIRM_WRITE=yes to post a reply")
	}

	reply, err := client.ReplyComment(ctx, youtube.ReplyCommentInput{
		ParentID: list.Comments[0].TopLevelCommentID,
		Text:     replyText,
	})
	if err != nil {
		log.Fatalf("reply comment: %v", err)
	}
	fmt.Printf("reply posted: id=%s parent=%s log_id=%s\n", reply.CommentID, reply.ParentID, reply.LogID)
}
