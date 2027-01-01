package chatwoot_test

import (
	"context"
	"fmt"
	"testing"

	"github.com/promovaweb/go-sdk/connectors/chatwoot"
	"github.com/promovaweb/go-sdk/connectors/chatwoot/chatwoottest"
)

// ExampleNewClient demonstrates connecting to a self-hosted Chatwoot instance
// and sending an outgoing message.
func ExampleNewClient() {
	srv := chatwoottest.NewServer(&testing.T{})

	client, err := chatwoot.NewClient(
		chatwoot.WithBaseURL(srv.URL()),
		chatwoot.WithBearerToken(chatwoot.NewSecret(chatwoottest.DefaultAPIToken)),
	)
	if err != nil {
		panic(err)
	}

	msg, _, err := client.Messages.Create(context.Background(), 1, 100, chatwoot.MessageCreate{
		Content:     "Hello from Go!",
		MessageType: chatwoot.MessageTypeOutgoing,
	})
	if err != nil {
		panic(err)
	}
	fmt.Println(msg.ID, msg.MessageType)
	// Output: 500 outgoing
}
