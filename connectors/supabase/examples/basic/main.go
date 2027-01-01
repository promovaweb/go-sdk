// Command basic demonstrates using ManagementClient, QueuesClient, and
// FunctionsClient against a Supabase deployment.
package main

import (
	"context"
	"fmt"
	"io"
	"os"

	supabase "github.com/promovaweb/go-sdk/connectors/supabase"
)

// run lists projects via the Management API using environment credentials.
func run(ctx context.Context, out io.Writer) error {
	mgmt, err := supabase.NewManagementClientFromEnv()
	if err != nil {
		return err
	}
	projects, _, err := mgmt.Projects.ListProjects(ctx)
	if err != nil {
		return err
	}
	for _, p := range projects {
		if _, err := fmt.Fprintf(out, "%s %s\n", p.ID, p.Name); err != nil {
			return err
		}
	}
	return nil
}

// main executes the basic example.
func main() {
	if err := run(context.Background(), os.Stdout); err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}
}
