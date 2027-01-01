// Command discord-mcp-stdio runs a local Discord Bot MCP server over STDIO
// using credentials read from environment variables.
package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/promovaweb/go-sdk/connectors/composio"
	discordmcp "github.com/promovaweb/go-sdk/connectors/composio/discord/mcp"
)

// run builds and starts the STDIO Discord Bot MCP server from environment
// variables.
func run(ctx context.Context, getenv func(string) string, stderr io.Writer) error {
	var opts []discordmcp.Option
	baseURL := strings.TrimSpace(getenv("COMPOSIO_BASE_URL"))
	if baseURL != "" {
		opts = append(opts, discordmcp.WithCustomHosts())
	}

	reg := discordmcp.NewAccountRegistry(opts...)
	if err := reg.Register("local", discordmcp.Account{
		Alias:              "comunidade",
		Label:              "Discord Bot",
		APIKey:             composio.NewSecret(getenv("COMPOSIO_API_KEY")),
		UserID:             strings.TrimSpace(getenv("COMPOSIO_DISCORDBOT_USER_ID")),
		ConnectedAccountID: strings.TrimSpace(getenv("COMPOSIO_DISCORDBOT_CONNECTED_ACCOUNT_ID")),
		BaseURL:            baseURL,
	}); err != nil {
		return err
	}

	srv, err := discordmcp.NewServer(reg, nil, opts...)
	if err != nil {
		return err
	}
	if ctx.Err() != nil {
		return errors.New("discord-mcp-stdio: context already cancelled")
	}
	_, _ = fmt.Fprintln(stderr, "discord-mcp-stdio ready")
	return srv.RunStdio(ctx)
}

// main starts the STDIO Discord Bot MCP server and exits non-zero on error.
func main() {
	if err := run(context.Background(), os.Getenv, os.Stderr); err != nil {
		_, _ = fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
