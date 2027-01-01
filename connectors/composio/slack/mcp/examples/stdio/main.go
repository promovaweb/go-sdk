// Command slack-mcp-stdio runs a local Slack MCP server over STDIO using
// credentials read from environment variables.
package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/promovaweb/go-sdk/connectors/composio"
	slackmcp "github.com/promovaweb/go-sdk/connectors/composio/slack/mcp"
)

// run builds and starts the STDIO Slack MCP server from environment variables.
func run(ctx context.Context, getenv func(string) string, stderr io.Writer) error {
	var opts []slackmcp.Option
	baseURL := strings.TrimSpace(getenv("COMPOSIO_BASE_URL"))
	if baseURL != "" {
		opts = append(opts, slackmcp.WithCustomHosts())
	}

	reg := slackmcp.NewAccountRegistry(opts...)
	if err := reg.Register("local", slackmcp.Account{
		Alias:              "work",
		Label:              "Work Slack",
		APIKey:             composio.NewSecret(getenv("COMPOSIO_API_KEY")),
		UserID:             strings.TrimSpace(getenv("COMPOSIO_SLACK_USER_ID")),
		ConnectedAccountID: strings.TrimSpace(getenv("COMPOSIO_SLACK_CONNECTED_ACCOUNT_ID")),
		BaseURL:            baseURL,
	}); err != nil {
		return err
	}

	srv, err := slackmcp.NewServer(reg, nil, opts...)
	if err != nil {
		return err
	}
	if ctx.Err() != nil {
		return errors.New("slack-mcp-stdio: context already cancelled")
	}
	_, _ = fmt.Fprintln(stderr, "slack-mcp-stdio ready")
	return srv.RunStdio(ctx)
}

// main starts the STDIO Slack MCP server and exits non-zero on error.
func main() {
	if err := run(context.Background(), os.Getenv, os.Stderr); err != nil {
		_, _ = fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
