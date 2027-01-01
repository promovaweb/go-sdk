// Command comment creates a comment on a LinkedIn post through Composio.
//
// Safety guard: set COMPOSIO_CONFIRM_WRITE=yes to allow commenting.
package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"

	linkedin "github.com/promovaweb/go-sdk/connectors/composio/linkedin"
)

// main publishes a comment on LINKEDIN_POST_URN when COMPOSIO_CONFIRM_WRITE=yes is set.
func main() {
	if os.Getenv("COMPOSIO_CONFIRM_WRITE") != "yes" {
		fmt.Fprintln(os.Stderr, "comment refused: set COMPOSIO_CONFIRM_WRITE=yes to confirm")
		os.Exit(1)
	}

	li, err := linkedin.NewClientFromEnv()
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}

	postURN := os.Getenv("LINKEDIN_POST_URN")
	res, _, err := li.CreateComment(context.Background(), linkedin.CreateCommentParams{
		Actor:     os.Getenv("LINKEDIN_AUTHOR_URN"),
		Object:    postURN,
		TargetURN: postURN,
		Message:   json.RawMessage(`{"text":"Thanks for sharing!"}`),
	})
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("commented log_id=%s data=%s\n", res.LogID, string(res.Data))
}
