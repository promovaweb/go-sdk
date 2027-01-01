// Command oauth2 demonstrates using ManagementClient with an OAuth 2.0
// TokenSource via TokenAuth.
package main

import (
	"context"
	"fmt"
	"io"
	"os"

	supabase "github.com/promovaweb/go-sdk/connectors/supabase"
)

// run lists projects using an OAuth 2.0 ClientCredentials token source.
func run(ctx context.Context, tokenURL, baseURL string, clientID string, clientSecret supabase.Secret, out io.Writer) error {
	src, err := supabase.ClientCredentials(supabase.ClientCredentialsConfig{
		TokenURL:     tokenURL,
		ClientID:     clientID,
		ClientSecret: clientSecret,
	})
	if err != nil {
		return err
	}
	mgmt, err := supabase.NewManagementClient(
		supabase.WithBaseURL(baseURL),
		supabase.WithAuth(supabase.TokenAuth(src)),
	)
	if err != nil {
		return err
	}
	projects, _, err := mgmt.Projects.ListProjects(ctx)
	if err != nil {
		return err
	}
	_, err = fmt.Fprintf(out, "projects=%d\n", len(projects))
	return err
}

// main executes the oauth2 example.
func main() {
	if err := run(
		context.Background(),
		os.Getenv("SUPABASE_OAUTH_TOKEN_URL"),
		os.Getenv("SUPABASE_MANAGEMENT_BASE_URL"),
		os.Getenv("SUPABASE_OAUTH_CLIENT_ID"),
		supabase.NewSecret(os.Getenv("SUPABASE_OAUTH_CLIENT_SECRET")),
		os.Stdout,
	); err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}
}
