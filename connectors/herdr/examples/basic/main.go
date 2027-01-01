// Command basic demonstrates connecting to herdr-core and listing terminals.
package main

import (
	"context"
	"fmt"
	"os"

	herdrcore "github.com/promovaweb/go-sdk/connectors/herdr"
)

// main connects to the local herdr-core session from environment variables and
// prints the core version and live terminal count.
func main() {
	if err := run(context.Background()); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

// run connects to herdr-core using environment configuration and prints status.
func run(ctx context.Context) error {
	client, err := herdrcore.NewClientFromEnv()
	if err != nil {
		return err
	}
	defer func() { _ = client.Close() }()

	status, err := client.Server.Status(ctx)
	if err != nil {
		return err
	}
	fmt.Printf("herdr-core %s (live: %d, finished: %d)\n", status.Version, status.Live, status.Finished)
	return nil
}
