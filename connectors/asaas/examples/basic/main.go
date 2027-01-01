// Command basic demonstrates creating, retrieving, updating, listing,
// deleting, and restoring an Asaas customer using the SDK.
package main

import (
	"context"
	"fmt"
	"io"
	"os"

	"github.com/promovaweb/go-sdk/connectors/asaas"
)

// main creates an Asaas client from environment variables and runs the sample
// customer workflow.
func main() {
	if err := runFromEnv(context.Background(), os.Stdout, asaas.NewClientFromEnv); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

// runFromEnv builds a sandbox client with newClient and executes the sample
// customer workflow writing output to w.
func runFromEnv(ctx context.Context, w io.Writer, newClient func(...asaas.Option) (*asaas.Client, error)) error {
	client, err := newClient(
		asaas.WithEnvironment(asaas.Sandbox),
		asaas.WithApplicationName("asaas-example/1.0"),
	)
	if err != nil {
		return err
	}
	return run(ctx, client, w)
}

// run executes a sample customer lifecycle against client and writes a summary
// to w.
func run(ctx context.Context, client *asaas.Client, w io.Writer) error {
	created, _, err := client.Customers.Create(ctx, asaas.CustomerCreate{
		Name:    "Maria Silva",
		CPFCNPJ: "12345678909",
		Email:   new("maria@example.com"),
	})
	if err != nil {
		return err
	}
	_, err = fmt.Fprintf(w, "created: %s (%s)\n", created.ID, created.Name)
	return err
}
