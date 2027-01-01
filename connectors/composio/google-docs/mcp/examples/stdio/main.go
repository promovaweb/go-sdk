// Command gdocs-mcp-stdio runs a local Google Docs MCP server over STDIO using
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
	docsmcp "github.com/promovaweb/go-sdk/connectors/composio/google-docs/mcp"
)

// run builds and starts the STDIO Google Docs MCP server from environment variables.
func run(ctx context.Context, getenv func(string) string, stderr io.Writer) error {
	var opts []docsmcp.Option
	baseURL := strings.TrimSpace(getenv("COMPOSIO_BASE_URL"))
	if baseURL != "" {
		opts = append(opts, docsmcp.WithCustomHosts())
	}

	reg := docsmcp.NewAccountRegistry(opts...)
	if err := reg.Register("local", docsmcp.Account{
		Alias:              "work",
		Label:              "Work Docs",
		APIKey:             composio.NewSecret(getenv("COMPOSIO_API_KEY")),
		UserID:             strings.TrimSpace(getenv("COMPOSIO_GOOGLEDOCS_USER_ID")),
		ConnectedAccountID: strings.TrimSpace(getenv("COMPOSIO_GOOGLEDOCS_CONNECTED_ACCOUNT_ID")),
		BaseURL:            baseURL,
	}); err != nil {
		return err
	}

	srv, err := docsmcp.NewServer(reg, nil, opts...)
	if err != nil {
		return err
	}
	if ctx.Err() != nil {
		return errors.New("gdocs-mcp-stdio: context already cancelled")
	}
	_, _ = fmt.Fprintln(stderr, "gdocs-mcp-stdio ready")
	return srv.RunStdio(ctx)
}

// main starts the STDIO Google Docs MCP server and exits non-zero on error.
func main() {
	if err := run(context.Background(), os.Getenv, os.Stderr); err != nil {
		_, _ = fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
