// Command publish-carousel publishes a multi-slide carousel to Instagram using
// PublishCarousel.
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

// main runs the guarded carousel publishing example.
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

	res, err := ig.PublishCarousel(context.Background(), instagram.PublishCarouselRequest{
		IGUserID: os.Getenv("INSTAGRAM_IG_USER_ID"),
		Caption:  "Carousel published with instagram-composio-sdk-go",
		Items: []instagram.CarouselItem{
			{ImageURL: os.Getenv("INSTAGRAM_IMAGE_URL"), AltText: "Slide 1"},
			{ImageURL: os.Getenv("INSTAGRAM_SECOND_IMAGE_URL"), AltText: "Slide 2"},
		},
	})
	if err != nil {
		fmt.Fprintf(os.Stderr, "publish failed (children=%v parent=%s): %v\n", res.ChildContainerIDs, res.CarouselContainerID, err)
		os.Exit(1)
	}

	fmt.Printf("published carousel media_id=%s parent=%s log=%s\n", res.MediaID, res.CarouselContainerID, res.PublishLogID)
}
