// Command basic demonstrates authenticating with Mautic via environment variables.
package main

import (
	"context"
	"fmt"
	"io"
	"os"

	"github.com/promovaweb/go-sdk/connectors/mautic"
)

// stdOut is the output writer used by main; overridden in tests.
var stdOut io.Writer = os.Stdout

// errOut is the error writer used by main; overridden in tests.
var errOut io.Writer = os.Stderr

// exitFunc terminates the process on error; overridden in tests.
var exitFunc = os.Exit

// run connects to a Mautic instance from environment variables and prints the
// authenticated username.
func run(ctx context.Context, out io.Writer, opts ...mautic.Option) error {
	client, err := mautic.NewClientFromEnv(opts...)
	if err != nil {
		return err
	}
	user, _, err := client.Users.Self(ctx)
	if err != nil {
		return err
	}
	_, err = fmt.Fprintf(out, "user: %s\n", user.Username)
	return err
}

// main runs the basic Mautic SDK example.
func main() {
	if err := run(context.Background(), stdOut); err != nil {
		_, _ = fmt.Fprintln(errOut, err)
		exitFunc(1)
	}
}
