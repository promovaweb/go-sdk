// Command text-post publishes a text post on LinkedIn through Composio.
//
// Safety guard: set COMPOSIO_CONFIRM_WRITE=yes to allow publishing.
package main

import (
	"context"
	"fmt"
	"os"

	linkedin "github.com/promovaweb/go-sdk/connectors/composio/linkedin"
)

// main publishes a text post when COMPOSIO_CONFIRM_WRITE=yes is set.
func main() {
	if os.Getenv("COMPOSIO_CONFIRM_WRITE") != "yes" {
		fmt.Fprintln(os.Stderr, "publish refused: set COMPOSIO_CONFIRM_WRITE=yes to confirm")
		os.Exit(1)
	}

	li, err := linkedin.NewClientFromEnv()
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}

	res, _, err := li.CreatePost(context.Background(), linkedin.CreatePostParams{
		Author:     os.Getenv("LINKEDIN_AUTHOR_URN"),
		Commentary: "Hello from linkedin-composio-sdk-go!",
		Visibility: "PUBLIC",
	})
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("published log_id=%s data=%s\n", res.LogID, string(res.Data))
}
