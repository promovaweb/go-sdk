// Command shared-client shows how to construct a single composio.Client and
// pass it to instagram.NewClient when sharing one Composio connection across
// multiple integrations.
package main

import (
	"context"
	"fmt"
	"os"

	composio "github.com/promovaweb/go-sdk/connectors/composio"
	instagram "github.com/promovaweb/go-sdk/connectors/composio/instagram"
)

// main builds a shared Composio client and queries the Instagram publishing limit.
func main() {
	ctx := context.Background()
	base, err := composio.NewClientFromEnv()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	ig, err := instagram.NewClient(base,
		instagram.WithConnectedAccountID(os.Getenv("COMPOSIO_INSTAGRAM_CONNECTED_ACCOUNT_ID")),
	)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	limit, _, err := ig.GetPublishingLimit(ctx, instagram.GetPublishingLimitParams{
		IGUserID: os.Getenv("INSTAGRAM_IG_USER_ID"),
	})
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	fmt.Printf("publishing_limit=%s log=%s\n", string(limit.Data), limit.LogID)
}
