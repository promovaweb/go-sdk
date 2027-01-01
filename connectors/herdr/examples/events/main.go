// Command events demonstrates subscribing to live herdr-core events.
package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"

	herdrcore "github.com/promovaweb/go-sdk/connectors/herdr"
)

// main connects to herdr-core from environment variables and prints live
// terminal events until interrupted.
func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	if err := run(ctx); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

// run subscribes to live events from herdr-core and prints each event header.
func run(ctx context.Context) error {
	client, err := herdrcore.NewClientFromEnv()
	if err != nil {
		return err
	}
	defer func() { _ = client.Close() }()

	for ev, err := range client.Events.Subscribe(ctx, herdrcore.SubscribeParams{}) {
		if err != nil {
			return err
		}
		term := ""
		if ev.Terminal != nil {
			term = *ev.Terminal
		}
		fmt.Printf("kind=%s seq=%d type=%s terminal=%s\n", ev.Kind, ev.Seq, ev.Type, term)
	}
	return nil
}
