// Command basic demonstrates connecting to the Composio Platform API v3.1
// and executing a read-only tool call.
package main

import (
	"context"
	"fmt"
	"io"
	"os"

	composio "github.com/promovaweb/go-sdk/connectors/composio"
)

// main runs the basic Composio CLI example.
func main() {
	if err := run(context.Background(), os.Stdout); err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}
}

// run executes the example flow using credentials from the environment.
func run(ctx context.Context, w io.Writer) error {
	client, err := composio.NewClientFromEnv()
	if err != nil {
		return err
	}
	res, _, err := client.Tools.Execute(ctx, "GMAIL_FETCH_EMAILS", composio.ToolExecuteRequest{
		UserID:  os.Getenv("COMPOSIO_USER_ID"),
		Version: "20261225_00",
	})
	if err != nil {
		return err
	}
	_, err = fmt.Fprintf(w, "executed log=%s data=%s\n", res.LogID, string(res.Data))
	return err
}
