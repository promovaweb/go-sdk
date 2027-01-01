// Command basic demonstrates creating an n8n [n8n.Client] from environment
// variables and managing workflows.
package main

import (
	"context"
	"fmt"
	"io"
	"os"
	"os/signal"
	"syscall"

	n8n "github.com/promovaweb/go-sdk/connectors/n8n"
)

// main runs the basic n8n workflow example with signal-aware cancellation.
func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	if err := run(ctx, os.Stdout); err != nil {
		fmt.Fprintf(os.Stderr, "basic example failed: %v\n", err)
		os.Exit(1)
	}
}

// run creates, updates, lists, and deletes a workflow using the Public API.
func run(ctx context.Context, out io.Writer) error {
	client, err := n8n.NewClientFromEnv()
	if err != nil {
		return err
	}

	created, _, err := client.Workflows.Create(ctx, n8n.Workflow{
		Name: "Daily Order Sync",
	}, n8n.WithIdempotencyKey("example-create-wf-1"))
	if err != nil {
		return err
	}
	fmt.Fprintf(out, "created %s (%s)\n", created.ID, created.Name)

	updated, _, err := client.Workflows.Update(ctx, created.ID, n8n.Workflow{
		Name: "Hourly Order Sync",
	})
	if err != nil {
		return err
	}
	fmt.Fprintf(out, "updated %s (%s)\n", updated.ID, updated.Name)

	for wf, err := range client.Workflows.All(ctx, n8n.WorkflowListOptions{ListOptions: n8n.ListOptions{Limit: 10}}) {
		if err != nil {
			return err
		}
		fmt.Fprintf(out, "workflow %s: %s\n", wf.ID, wf.Name)
	}

	if _, _, err := client.Workflows.Delete(ctx, created.ID); err != nil {
		return err
	}
	fmt.Fprintf(out, "deleted %s\n", created.ID)
	return nil
}
