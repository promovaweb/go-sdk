// Command shared-client demonstrates sharing a single composio.Client across
// multiple toolkit clients.
package main

import (
	"context"
	"fmt"
	"os"

	composio "github.com/promovaweb/go-sdk/connectors/composio"
	linkedin "github.com/promovaweb/go-sdk/connectors/composio/linkedin"
)

// main creates one composio.Client and passes it to linkedin.NewClient.
func main() {
	base, err := composio.NewClientFromEnv()
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}

	li, err := linkedin.NewClient(base,
		linkedin.WithConnectedAccountID(os.Getenv("COMPOSIO_LINKEDIN_CONNECTED_ACCOUNT_ID")),
	)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}

	res, _, err := li.WhoAmI(context.Background(), linkedin.WhoAmIParams{})
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("log_id=%s data=%s\n", res.LogID, string(res.Data))
}
