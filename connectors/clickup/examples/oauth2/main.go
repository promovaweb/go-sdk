// Command oauth2 demonstrates generating a ClickUp OAuth 2.0 authorization URL
// with CSRF state and exchanging the authorization code for an access token.
package main

import (
	"context"
	"fmt"
	"io"
	"os"

	clickup "github.com/promovaweb/go-sdk/connectors/clickup"
)

// run builds the authorization URL and exchanges code for an access token.
func run(ctx context.Context, clientID string, clientSecret clickup.Secret, redirectURI, state, code string, stdout, stderr io.Writer, opts ...clickup.Option) int {
	authURL, err := clickup.AuthorizeURL(clientID, redirectURI, state)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	fmt.Fprintln(stdout, authURL)

	client, err := clickup.NewClient(opts...)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	tok, _, err := client.Auth.ExchangeOAuthCode(ctx, clickup.AuthExchangeOAuthCodeRequest{
		ClientID:     clickup.StringID(clientID),
		ClientSecret: clientSecret,
		Code:         code,
	})
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	fmt.Fprintln(stdout, "token received:", !tok.AccessToken.IsZero())
	return 0
}

// main runs the OAuth 2.0 example.
func main() {
	code := run(
		context.Background(),
		os.Getenv("CLICKUP_CLIENT_ID"),
		clickup.NewSecret(os.Getenv("CLICKUP_CLIENT_SECRET")),
		os.Getenv("CLICKUP_REDIRECT_URI"),
		"state-token",
		os.Getenv("CLICKUP_OAUTH_CODE"),
		os.Stdout,
		os.Stderr,
	)
	os.Exit(code)
}
