// Command image-post uploads an image via presigned URL, waits for AVAILABLE,
// and publishes the LinkedIn post.
//
// Safety guard: set COMPOSIO_CONFIRM_WRITE=yes to allow publishing.
package main

import (
	"context"
	"fmt"
	"os"

	linkedin "github.com/promovaweb/go-sdk/connectors/composio/linkedin"
)

// main runs PublishImagePost using the local file pointed to by LINKEDIN_IMAGE_PATH.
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

	f, err := os.Open(os.Getenv("LINKEDIN_IMAGE_PATH")) //nolint:gosec // example opens a local file path chosen by the user
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}
	defer func() { _ = f.Close() }()

	res, err := li.PublishImagePost(context.Background(), linkedin.PublishImagePostRequest{
		Author:      os.Getenv("LINKEDIN_AUTHOR_URN"),
		Commentary:  "Image post published via linkedin-composio-sdk-go.",
		Body:        f,
		ContentType: "image/png",
	})
	if err != nil {
		fmt.Fprintf(os.Stderr, "error (image=%s status=%s): %v\n", res.ImageURN, res.Status, err)
		os.Exit(1)
	}

	fmt.Printf("post_id=%s image=%s\n", res.PostID, res.ImageURN)
}
