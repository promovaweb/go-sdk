package gmail_test

import (
	"context"
	"fmt"

	composio "github.com/promovaweb/go-sdk/connectors/composio"
	gmail "github.com/promovaweb/go-sdk/connectors/composio/gmail"
)

// ExampleNewClient demonstrates creating a Gmail client backed by an existing
// Composio client.
func ExampleNewClient() {
	base, err := composio.NewClient(
		composio.WithAPIKey(composio.NewSecret("example-key")),
	)
	if err != nil {
		fmt.Println("error:", err)
		return
	}

	cli, err := gmail.NewClient(base,
		gmail.WithConnectedAccountID("ca_gmail_example"),
	)
	if err != nil {
		fmt.Println("error:", err)
		return
	}

	fmt.Println(cli.Version(), context.Background() != nil)
	// Output: 20261216_01 true
}
