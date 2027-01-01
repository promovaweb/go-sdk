// Command google-drive-mcp-stdio runs a local Google Drive MCP server over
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
	drivemcp "github.com/promovaweb/go-sdk/connectors/composio/google-drive/mcp"
)

// run builds and starts the STDIO Google Drive MCP server from environment variables.
func run(ctx context.Context, getenv func(string) string, stderr io.Writer) error {
	var opts []drivemcp.Option
	baseURL := strings.TrimSpace(getenv("COMPOSIO_BASE_URL"))
	if baseURL != "" {
		opts = append(opts, drivemcp.WithCustomHosts())
	}

	reg := drivemcp.NewAccountRegistry(opts...)
	if err := reg.Register("local", drivemcp.Account{
		Alias:              "principal",
		Label:              "Google Drive",
		APIKey:             composio.NewSecret(getenv("COMPOSIO_API_KEY")),
		UserID:             strings.TrimSpace(getenv("COMPOSIO_GOOGLEDRIVE_USER_ID")),
		ConnectedAccountID: strings.TrimSpace(getenv("COMPOSIO_GOOGLEDRIVE_CONNECTED_ACCOUNT_ID")),
		BaseURL:            baseURL,
	}); err != nil {
		return err
	}

	srv, err := drivemcp.NewServer(reg, nil, opts...)
	if err != nil {
		return err
	}
	if ctx.Err() != nil {
		return errors.New("google-drive-mcp-stdio: context already cancelled")
	}
	_, _ = fmt.Fprintln(stderr, "google-drive-mcp-stdio ready")
	return srv.RunStdio(ctx)
}

// main starts the STDIO Google Drive MCP server and exits non-zero on error.
func main() {
	if err := run(context.Background(), os.Getenv, os.Stderr); err != nil {
		_, _ = fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
