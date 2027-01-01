// Command comment-monitor fetches recent comments on a Facebook Page post and
// optionally publishes a reply to a comment.
//
// Required environment variables:
//   - COMPOSIO_API_KEY
//   - COMPOSIO_FACEBOOK_CONNECTED_ACCOUNT_ID (or COMPOSIO_FACEBOOK_USER_ID)
//   - FACEBOOK_POST_ID
//
// Optional for replying:
//   - FACEBOOK_PAGE_ID
//   - FACEBOOK_COMMENT_ID (target comment ID to reply to)
//   - FACEBOOK_REPLY_TEXT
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

// main lists post comments and optionally publishes a reply.
func main() {
	postID := strings.TrimSpace(os.Getenv("FACEBOOK_POST_ID"))
	if postID == "" {
		log.Fatal("FACEBOOK_POST_ID is required")
	}
	pageID := strings.TrimSpace(os.Getenv("FACEBOOK_PAGE_ID"))

	client, err := facebook.NewClientFromEnv()
	if err != nil {
		log.Fatalf("create facebook client: %v", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	limit := int64(10)
	comments, _, err := client.GetComments(ctx, facebook.GetCommentsParams{
		PageID:   pageID,
		ObjectID: postID,
		Limit:    &limit,
		Fields:   "id,message,created_time",
	})
	if err != nil {
		log.Fatalf("get comments: %v", err)
	}
	fmt.Printf("Comments fetched (log_id=%s): %s\n", comments.LogID, string(comments.Data))

	commentID := strings.TrimSpace(os.Getenv("FACEBOOK_COMMENT_ID"))
	replyText := os.Getenv("FACEBOOK_REPLY_TEXT")
	if commentID == "" || strings.TrimSpace(replyText) == "" {
		return
	}
	if os.Getenv("COMPOSIO_CONFIRM_WRITE") != "yes" {
		log.Fatal("set COMPOSIO_CONFIRM_WRITE=yes to post a comment reply")
	}

	reply, err := client.ReplyComment(ctx, facebook.ReplyCommentInput{
		PageID:   pageID,
		ObjectID: commentID,
		Message:  replyText,
	})
	if err != nil {
		log.Fatalf("reply comment: %v", err)
	}
	fmt.Printf("Published reply comment_id=%s log_id=%s\n", reply.CommentID, reply.LogID)
}
