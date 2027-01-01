// Command publish-reel publishes a Reel to Instagram using PublishVideo.
//
// Safety guard: this command refuses to publish unless
// COMPOSIO_CONFIRM_WRITE=yes is set.
package main

import (
	"context"
	"errors"
	"fmt"
	"os"

	instagram "github.com/promovaweb/go-sdk/connectors/composio/instagram"
)

// ErrPublishNotConfirmed is returned when COMPOSIO_CONFIRM_WRITE is not "yes".
var ErrPublishNotConfirmed = errors.New("publish refused: set COMPOSIO_CONFIRM_WRITE=yes to confirm")

// main runs the guarded Reel publishing example.
func main() {
	if os.Getenv("COMPOSIO_CONFIRM_WRITE") != "yes" {
		fmt.Fprintln(os.Stderr, ErrPublishNotConfirmed)
		os.Exit(1)
	}

	ig, err := instagram.NewClientFromEnv()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	res, err := ig.PublishVideo(context.Background(), instagram.PublishVideoRequest{
		IGUserID:  os.Getenv("INSTAGRAM_IG_USER_ID"),
		VideoURL:  os.Getenv("INSTAGRAM_VIDEO_URL"),
		MediaType: "REELS",
		Caption:   "Reel published with instagram-composio-sdk-go",
	})
	if err != nil {
		fmt.Fprintf(os.Stderr, "publish failed (container=%s status=%s): %v\n", res.ContainerID, res.Status, err)
		os.Exit(1)
	}

	fmt.Printf("published reel media_id=%s container=%s log=%s\n", res.MediaID, res.ContainerID, res.PublishLogID)
}
