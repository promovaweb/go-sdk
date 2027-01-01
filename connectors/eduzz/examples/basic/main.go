// Command basic demonstrates calling Accounts.Me and listing MyEduzz products.
package main

import (
	"context"
	"fmt"
	"io"
	"os"
	"time"

	eduzz "github.com/promovaweb/go-sdk/connectors/eduzz"
)

// main executes the basic Eduzz SDK example.
func main() {
	if err := run(context.Background(), os.Stdout); err != nil {
		_, _ = fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

// run creates a client from environment variables and prints account and
// product summaries to out.
func run(ctx context.Context, out io.Writer, opts ...eduzz.Option) error {
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()

	client, err := eduzz.NewClientFromEnv(opts...)
	if err != nil {
		return err
	}

	me, _, err := client.Accounts.Me(ctx)
	if err != nil {
		return err
	}
	_, _ = fmt.Fprintf(out, "account: %s (%s)\n", me.Name, me.Email)

	for prod, err := range client.MyEduzz.ProductsIter(ctx, eduzz.PageOptions{ItemsPerPage: 20}) {
		if err != nil {
			return err
		}
		_, _ = fmt.Fprintf(out, "product: %s %s\n", prod.ID, prod.Name)
	}
	return nil
}
