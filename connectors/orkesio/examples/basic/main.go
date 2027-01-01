// Command example demonstrates using the Orkesio Go SDK.
package main

import (
	"context"
	"fmt"
	"io"
	"os"

	"github.com/promovaweb/go-sdk/connectors/orkesio"
)

// run connects to the Orkesio API configured by environment variables and sends
// a text message, printing the queued message ID and status.
func run(ctx context.Context, out io.Writer) error {
	client, err := orkesio.NewClientFromEnv()
	if err != nil {
		return err
	}

	msg, _, err := client.Messages.Send(ctx, orkesio.SendMessageParams{
		To:   "5511999990001",
		Type: "text",
		Text: "Hello from orkesio-sdk-go!",
	})
	if err != nil {
		return err
	}
	_, err = fmt.Fprintf(out, "queued %s (%s)\n", msg.ID, msg.Status)
	return err
}

// main executes the basic Orkesio SDK example.
func main() {
	if err := run(context.Background(), os.Stdout); err != nil {
		_, _ = fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
