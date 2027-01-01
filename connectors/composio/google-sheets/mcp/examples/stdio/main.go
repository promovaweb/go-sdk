// Command google-sheets-mcp-stdio runs a local Google Sheets MCP server over
// STDIO using credentials read from environment variables.
package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/promovaweb/go-sdk/connectors/composio"
	sheetsmcp "github.com/promovaweb/go-sdk/connectors/composio/google-sheets/mcp"
)

// run builds and starts the STDIO Google Sheets MCP server from environment
// variables.
func run(ctx context.Context, getenv func(string) string, stderr io.Writer) error {
	var opts []sheetsmcp.Option
	baseURL := strings.TrimSpace(getenv("COMPOSIO_BASE_URL"))
	if baseURL != "" {
		opts = append(opts, sheetsmcp.WithCustomHosts())
	}

	reg := sheetsmcp.NewAccountRegistry(opts...)
	if err := reg.Register("local", sheetsmcp.Account{
		Alias:              "principal",
		Label:              "Google Planilhas",
		APIKey:             composio.NewSecret(getenv("COMPOSIO_API_KEY")),
		UserID:             strings.TrimSpace(getenv("COMPOSIO_GOOGLESHEETS_USER_ID")),
		ConnectedAccountID: strings.TrimSpace(getenv("COMPOSIO_GOOGLESHEETS_CONNECTED_ACCOUNT_ID")),
		BaseURL:            baseURL,
	}); err != nil {
		return err
	}

	srv, err := sheetsmcp.NewServer(reg, nil, opts...)
	if err != nil {
		return err
	}
	if ctx.Err() != nil {
		return errors.New("google-sheets-mcp-stdio: context already cancelled")
	}
	_, _ = fmt.Fprintln(stderr, "google-sheets-mcp-stdio ready")
	return srv.RunStdio(ctx)
}

// main starts the STDIO Google Sheets MCP server and exits non-zero on error.
func main() {
	if err := run(context.Background(), os.Getenv, os.Stderr); err != nil {
		_, _ = fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
