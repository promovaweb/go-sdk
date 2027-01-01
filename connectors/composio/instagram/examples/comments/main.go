// Command comments inspects a comment and its replies on Instagram and
// optionally posts a reply when COMPOSIO_CONFIRM_WRITE=yes is set.
package main

import (
	"context"
	"fmt"
	"os"

	instagram "github.com/promovaweb/go-sdk/connectors/composio/instagram"
)

// main fetches comment details and replies for INSTAGRAM_COMMENT_ID and
// optionally posts a reply.
func main() {
	ctx := context.Background()
	ig, err := instagram.NewClientFromEnv()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	commentID := os.Getenv("INSTAGRAM_COMMENT_ID")
	comment, _, err := ig.GetComment(ctx, instagram.GetCommentParams{
		IGCommentID: commentID,
	})
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	fmt.Printf("comment_bytes=%d log=%s\n", len(comment.Data), comment.LogID)

	replies, _, err := ig.ListCommentReplies(ctx, instagram.ListCommentRepliesParams{
		IGCommentID: commentID,
	})
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	fmt.Printf("replies_bytes=%d log=%s\n", len(replies.Data), replies.LogID)

	if os.Getenv("COMPOSIO_CONFIRM_WRITE") == "yes" {
		reply, _, err := ig.CreateCommentReply(ctx, instagram.CreateCommentReplyParams{
			IGCommentID: commentID,
			Message:     "Thank you for commenting!",
		})
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		fmt.Printf("reply_log=%s\n", reply.LogID)
	}
}
