// Command exec demonstrates running a program without a terminal via
// Machines.Exec using separate argv elements.
package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"time"

	herdrcore "github.com/promovaweb/go-sdk/connectors/herdr"
)

// main connects to herdr-core from environment variables and runs a single
// program directly via Machines.Exec.
func main() {
	if err := run(context.Background(), []string{"uname", "-a"}); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

// run executes argv directly through Machines.Exec and prints exit metadata.
func run(ctx context.Context, argv []string) error {
	client, err := herdrcore.NewClientFromEnv()
	if err != nil {
		return err
	}
	defer func() { _ = client.Close() }()

	timeout := 30 * time.Second
	res, err := client.Machines.Exec(ctx, argv, &herdrcore.ExecOptions{
		Timeout: &timeout,
	})
	if err != nil {
		if errors.Is(err, herdrcore.ErrUnknownOutcome) {
			return fmt.Errorf("command outcome unknown after transport error: %w", err)
		}
		return err
	}

	fmt.Printf("code=%v timedOut=%v stdout=%d bytes stderr=%d bytes\n",
		res.Code, res.TimedOut, len(res.Stdout), len(res.Stderr))
	return nil
}
