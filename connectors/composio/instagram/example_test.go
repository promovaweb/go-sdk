package instagram_test

import (
	"fmt"

	composio "github.com/promovaweb/go-sdk/connectors/composio"
	instagram "github.com/promovaweb/go-sdk/connectors/composio/instagram"
)

// ExampleNewClient shows how to construct an Instagram client from an existing
// Composio connection.
func ExampleNewClient() {
	base, err := composio.NewClient(
		composio.WithAPIKey(composio.NewSecret("ak_example_key")),
	)
	if err != nil {
		fmt.Println(err)
		return
	}

	ig, err := instagram.NewClient(base,
		instagram.WithConnectedAccountID("ca_ig_example"),
	)
	if err != nil {
		fmt.Println(err)
		return
	}

	fmt.Println(ig.Version())
	// Output:
	// 20261225_00
}
