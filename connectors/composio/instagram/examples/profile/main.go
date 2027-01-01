// Command profile fetches the connected Instagram Business or Creator profile
// and lists its most recent media items using Composio.
package main

import (
	"context"
	"fmt"
	"os"

	instagram "github.com/promovaweb/go-sdk/connectors/composio/instagram"
)

// main prints the connected Instagram account details and recent media.
func main() {
	ctx := context.Background()
	ig, err := instagram.NewClientFromEnv()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	info, _, err := ig.GetUserInfo(ctx, instagram.GetUserInfoParams{})
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	var profile map[string]any
	if err := info.Decode(&profile); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	fmt.Printf("profile=%v log=%s\n", profile["username"], info.LogID)

	if igUserID := os.Getenv("INSTAGRAM_IG_USER_ID"); igUserID != "" {
		stories, _, err := ig.ListStories(ctx, instagram.ListStoriesParams{
			IGUserID: igUserID,
		})
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		fmt.Printf("stories_bytes=%d log=%s\n", len(stories.Data), stories.LogID)
	}
}
