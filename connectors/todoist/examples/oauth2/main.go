// Command oauth2 demonstrates configuring a Todoist client with rotating OAuth
// 2.0 refresh tokens.
package main

import (
	"context"
	"fmt"
	"io"
	"os"

	todoist "github.com/promovaweb/go-sdk/connectors/todoist"
)

// main executes the OAuth 2.0 Todoist SDK example.
func main() {
	if err := run(context.Background(), os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

// run creates a rotating [todoist.RefreshTokenSource] from environment
// variables and lists active tasks.
func run(ctx context.Context, out io.Writer) error {
	src, err := todoist.RefreshTokenSource(todoist.RefreshTokenConfig{
		TokenURL:     os.Getenv("TODOIST_TOKEN_URL"),
		ClientID:     os.Getenv("TODOIST_CLIENT_ID"),
		ClientSecret: todoist.NewSecret(os.Getenv("TODOIST_CLIENT_SECRET")),
		InitialToken: todoist.Token{
			RefreshToken: todoist.NewSecret(os.Getenv("TODOIST_REFRESH_TOKEN")),
		},
		OnTokenRefresh: func(tok todoist.Token) {
			fmt.Fprintf(out, "refreshed scope=%s\n", tok.Scope)
		},
	})
	if err != nil {
		return err
	}

	opts := []todoist.Option{todoist.WithOAuth2(src)}
	if base := os.Getenv("TODOIST_BASE_URL"); base != "" {
		opts = append(opts, todoist.WithBaseURL(base))
	}
	client, err := todoist.NewClient(opts...)
	if err != nil {
		return err
	}

	page, _, err := client.Tasks.List(ctx, todoist.TaskListOptions{})
	if err != nil {
		return err
	}
	fmt.Fprintf(out, "tasks: %d\n", len(page.Results))
	return nil
}
