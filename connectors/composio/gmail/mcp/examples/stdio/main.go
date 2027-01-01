// Command gmail-mcp-stdio runs a local Gmail MCP server over STDIO using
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
	gmailmcp "github.com/promovaweb/go-sdk/connectors/composio/gmail/mcp"
)

// run builds and starts the STDIO Gmail MCP server from environment variables.
func run(ctx context.Context, getenv func(string) string, stderr io.Writer) error {
	var opts []gmailmcp.Option
	baseURL := strings.TrimSpace(getenv("COMPOSIO_BASE_URL"))
	if baseURL != "" {
		opts = append(opts, gmailmcp.WithCustomHosts())
	}

	reg := gmailmcp.NewAccountRegistry(opts...)
	if err := reg.Register("local", gmailmcp.Account{
		Alias:              "principal",
		Label:              "Gmail",
		APIKey:             composio.NewSecret(getenv("COMPOSIO_API_KEY")),
		UserID:             strings.TrimSpace(getenv("COMPOSIO_GMAIL_USER_ID")),
		ConnectedAccountID: strings.TrimSpace(getenv("COMPOSIO_GMAIL_CONNECTED_ACCOUNT_ID")),
		BaseURL:            baseURL,
	}); err != nil {
		return err
	}

	srv, err := gmailmcp.NewServer(reg, nil, opts...)
	if err != nil {
		return err
	}
	if ctx.Err() != nil {
		return errors.New("gmail-mcp-stdio: context already cancelled")
	}
	_, _ = fmt.Fprintln(stderr, "gmail-mcp-stdio ready")
	return srv.RunStdio(ctx)
}

// main starts the STDIO Gmail MCP server and exits non-zero on error.
func main() {
	if err := run(context.Background(), os.Getenv, os.Stderr); err != nil {
		_, _ = fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
