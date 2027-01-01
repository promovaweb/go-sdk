// Command notion-mcp-stdio runs a local Notion MCP server over STDIO using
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
	notionmcp "github.com/promovaweb/go-sdk/connectors/composio/notion/mcp"
)

// run builds and starts the STDIO Notion MCP server from environment variables.
func run(ctx context.Context, getenv func(string) string, stderr io.Writer) error {
	var opts []notionmcp.Option
	baseURL := strings.TrimSpace(getenv("COMPOSIO_BASE_URL"))
	if baseURL != "" {
		opts = append(opts, notionmcp.WithCustomHosts())
	}

	reg := notionmcp.NewAccountRegistry(opts...)
	if err := reg.Register("local", notionmcp.Account{
		Alias:              "principal",
		Label:              "Notion",
		APIKey:             composio.NewSecret(getenv("COMPOSIO_API_KEY")),
		UserID:             strings.TrimSpace(getenv("COMPOSIO_NOTION_USER_ID")),
		ConnectedAccountID: strings.TrimSpace(getenv("COMPOSIO_NOTION_CONNECTED_ACCOUNT_ID")),
		BaseURL:            baseURL,
	}); err != nil {
		return err
	}

	srv, err := notionmcp.NewServer(reg, nil, opts...)
	if err != nil {
		return err
	}
	if ctx.Err() != nil {
		return errors.New("notion-mcp-stdio: context already cancelled")
	}
	_, _ = fmt.Fprintln(stderr, "notion-mcp-stdio ready")
	return srv.RunStdio(ctx)
}

// main starts the STDIO Notion MCP server and exits non-zero on error.
func main() {
	if err := run(context.Background(), os.Getenv, os.Stderr); err != nil {
		_, _ = fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
