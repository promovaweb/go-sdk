// Command video-post uploads a video from a public URL, waits for AVAILABLE,
// and publishes the LinkedIn video post.
//
// Safety guard: set COMPOSIO_CONFIRM_WRITE=yes to allow publishing.
package main

import (
	"context"
	"fmt"
	"os"

	linkedin "github.com/promovaweb/go-sdk/connectors/composio/linkedin"
)

// main runs PublishVideoPost using LINKEDIN_VIDEO_URL.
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

	res, err := li.PublishVideoPost(context.Background(), linkedin.PublishVideoPostRequest{
		Title:      "Product walkthrough",
		Commentary: "Video post published via linkedin-composio-sdk-go.",
		UploadParams: linkedin.UploadVideoParams{
			VideoURL: os.Getenv("LINKEDIN_VIDEO_URL"),
		},
	})
	if err != nil {
		fmt.Fprintf(os.Stderr, "error (video=%s status=%s): %v\n", res.VideoURN, res.Status, err)
		os.Exit(1)
	}

	fmt.Printf("post_id=%s video=%s\n", res.PostID, res.VideoURN)
}
