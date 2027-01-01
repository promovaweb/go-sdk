// Command basic demonstrates calling the Hotmart Developers API using
// environment variables via [hotmart.NewClientFromEnv].
package main

import (
	"context"
	"fmt"
	"io"
	"os"

	hotmart "github.com/promovaweb/go-sdk/connectors/hotmart"
)

// stdOut is the destination for example output; overridden in tests.
var stdOut io.Writer = os.Stdout

// errOut is the destination for fatal error messages; overridden in tests.
var errOut io.Writer = os.Stderr

// exitFunc terminates the process on fatal errors; overridden in tests.
var exitFunc = os.Exit

// main runs the basic Hotmart SDK example.
func main() {
	if err := run(context.Background(), stdOut); err != nil {
		_, _ = fmt.Fprintln(errOut, err)
		exitFunc(1)
	}
}

// run fetches the authenticated user profile and lists products.
func run(ctx context.Context, out io.Writer, opts ...hotmart.Option) error {
	client, err := hotmart.NewClientFromEnv(opts...)
	if err != nil {
		return err
	}
	me, _, err := client.User.Me(ctx)
	if err != nil {
		return err
	}
	_, _ = fmt.Fprintf(out, "user=%s (%s)\n", me.Name, me.Email)

	for prod, err := range client.Products.All(ctx, hotmart.ProductsListOptions{}) {
		if err != nil {
			return err
		}
		_, _ = fmt.Fprintf(out, "product=%d %s\n", prod.ID, prod.Name)
	}
	return nil
}
