// Command oauth2 demonstrates configuring hubspot-sdk-go with an OAuth 2.0
// refresh-token TokenSource.
package main

import (
	"context"
	"fmt"
	"io"
	"os"

	hubspot "github.com/promovaweb/go-sdk/connectors/hubspot"
)

// main runs the OAuth 2.0 refresh-token example.
func main() {
	if err := run(context.Background(), os.Stdout); err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}
}

// run builds an OAuth 2.0 refresh-token source and lists contacts.
func run(ctx context.Context, out io.Writer) error {
	baseURL := os.Getenv("HUBSPOT_BASE_URL")
	tokenURL := ""
	if baseURL != "" {
		tokenURL = baseURL + "/oauth/v1/token"
	}

	ts, err := hubspot.NewRefreshTokenSource(hubspot.RefreshTokenConfig{
		TokenURL:     tokenURL,
		ClientID:     os.Getenv("HUBSPOT_CLIENT_ID"),
		ClientSecret: hubspot.NewSecret(os.Getenv("HUBSPOT_CLIENT_SECRET")),
		RefreshToken: hubspot.NewSecret(os.Getenv("HUBSPOT_REFRESH_TOKEN")),
	})
	if err != nil {
		return err
	}

	opts := []hubspot.Option{hubspot.WithAuth(hubspot.TokenAuth(ts))}
	if baseURL != "" {
		opts = append(opts, hubspot.WithBaseURL(baseURL))
	}
	client, err := hubspot.NewClient(opts...)
	if err != nil {
		return err
	}

	page, _, err := client.Contacts.List(ctx, hubspot.ObjectListParams{Limit: 10})
	if err != nil {
		return err
	}
	_, _ = fmt.Fprintf(out, "contacts: %d\n", len(page.Results))
	return nil
}
