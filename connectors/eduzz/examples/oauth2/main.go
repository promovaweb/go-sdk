// Command oauth2 demonstrates OAuth 2.0 client_credentials authentication with
// the Eduzz API.
package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"time"

	eduzz "github.com/promovaweb/go-sdk/connectors/eduzz"
)

// main executes the OAuth 2.0 client credentials example.
func main() {
	if err := run(context.Background(), os.Stdout); err != nil {
		_, _ = fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

// run configures an OAuth 2.0 ClientCredentials token source from environment
// variables and prints the authenticated account.
func run(ctx context.Context, out io.Writer, opts ...eduzz.Option) error {
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()

	clientID := os.Getenv("EDUZZ_CLIENT_ID")
	clientSecret := os.Getenv("EDUZZ_CLIENT_SECRET")
	if clientID == "" || clientSecret == "" {
		return errors.New("EDUZZ_CLIENT_ID and EDUZZ_CLIENT_SECRET are required")
	}

	source, err := eduzz.ClientCredentials(eduzz.ClientCredentialsConfig{
		TokenURL:     os.Getenv("EDUZZ_TOKEN_URL"),
		ClientID:     clientID,
		ClientSecret: eduzz.NewSecret(clientSecret),
	})
	if err != nil {
		return err
	}

	allOpts := []eduzz.Option{eduzz.WithAuth(eduzz.TokenAuth(source))}
	if base := os.Getenv("EDUZZ_BASE_URL"); base != "" {
		allOpts = append(allOpts, eduzz.WithBaseURL(base))
	}
	allOpts = append(allOpts, opts...)

	client, err := eduzz.NewClient(allOpts...)
	if err != nil {
		return err
	}

	me, _, err := client.Accounts.Me(ctx)
	if err != nil {
		return err
	}
	_, _ = fmt.Fprintf(out, "authenticated: %s\n", me.Email)
	return nil
}
