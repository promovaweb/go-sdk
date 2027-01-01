package youtube_test

import (
	"fmt"

	composio "github.com/promovaweb/go-sdk/connectors/composio"
	youtube "github.com/promovaweb/go-sdk/connectors/composio/youtube"
)

// ExampleNewClient demonstrates creating a YouTube client from a Composio base client.
func ExampleNewClient() {
	base, err := composio.NewClient(composio.WithAPIKey(composio.NewSecret("composio-api-key")))
	if err != nil {
		panic(err)
	}
	client, err := youtube.NewClient(base, youtube.WithConnectedAccountID("ca_youtube_example"))
	if err != nil {
		panic(err)
	}
	fmt.Println(client.Version())
	// Output: 20261221_00
}
