// Command oauth2 demonstrates authenticating with Mautic using OAuth 2.0 client credentials.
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

// run authenticates with OAuth 2.0 client credentials and lists contacts.
func run(ctx context.Context, baseURL, clientID string, clientSecret mautic.Secret, out io.Writer, opts ...mautic.Option) error {
	ts, err := mautic.ClientCredentials(mautic.ClientCredentialsConfig{
		TokenURL:     baseURL + "/oauth/v2/token",
		ClientID:     clientID,
		ClientSecret: clientSecret,
	})
	if err != nil {
		return err
	}
	clientOpts := append([]mautic.Option{
		mautic.WithBaseURL(baseURL),
		mautic.WithAuth(mautic.TokenAuth(ts)),
	}, opts...)
	client, err := mautic.NewClient(clientOpts...)
	if err != nil {
		return err
	}
	page, _, err := client.Contacts.List(ctx, mautic.ListOptions{Limit: 10})
	if err != nil {
		return err
	}
	_, err = fmt.Fprintf(out, "contacts: %d\n", page.Total)
	return err
}

// main runs the OAuth 2.0 Mautic SDK example.
func main() {
	if err := run(
		context.Background(),
		os.Getenv("MAUTIC_BASE_URL"),
		os.Getenv("MAUTIC_CLIENT_ID"),
		mautic.NewSecret(os.Getenv("MAUTIC_CLIENT_SECRET")),
		stdOut,
	); err != nil {
		_, _ = fmt.Fprintln(errOut, err)
		exitFunc(1)
	}
}
