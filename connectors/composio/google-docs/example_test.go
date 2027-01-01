package docs_test

import (
	"context"
	"fmt"

	composio "github.com/promovaweb/go-sdk/connectors/composio"
	docs "github.com/promovaweb/go-sdk/connectors/composio/google-docs"
)

// ExampleNewClient demonstrates creating a Google Docs client backed by an
// existing Composio client.
func ExampleNewClient() {
	base, err := composio.NewClient(
		composio.WithAPIKey(composio.NewSecret("example-key")),
	)
	if err != nil {
		fmt.Println("error:", err)
		return
	}

	cli, err := docs.NewClient(base,
		docs.WithConnectedAccountID("ca_docs_example"),
	)
	if err != nil {
		fmt.Println("error:", err)
		return
	}

	fmt.Println(cli.Version(), context.Background() != nil)
	// Output: 20261214_00 true
}
