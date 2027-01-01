// Command basic demonstrates connecting to a self-hosted Chatwoot instance,
// listing conversations, and sending a reply.
package main

import (
	"context"
	"fmt"
	"io"
	"os"

	"github.com/promovaweb/go-sdk/connectors/chatwoot"
)

// main runs the basic Chatwoot SDK example.
func main() {
	if err := run(context.Background(), os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

// run executes the example flow against the configured Chatwoot instance.
func run(ctx context.Context, out io.Writer, opts ...chatwoot.Option) error {
	client, err := chatwoot.NewClientFromEnv(opts...)
	if err != nil {
		return err
	}

	profile, _, err := client.Profile.Get(ctx)
	if err != nil {
		return err
	}
	fmt.Fprintf(out, "connected as %s\n", profile.Name)

	msg, _, err := client.Messages.Create(ctx, 1, 100, chatwoot.MessageCreate{
		Content:     "Hello from chatwoot-sdk-go!",
		MessageType: chatwoot.MessageTypeOutgoing,
	})
	if err != nil {
		return err
	}
	fmt.Fprintf(out, "sent message %d (%s)\n", msg.ID, msg.MessageType)
	return nil
}
