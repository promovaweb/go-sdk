// Command tiktok-mcp-stdio runs a local TikTok MCP server over STDIO using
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
	tiktokmcp "github.com/promovaweb/go-sdk/connectors/composio/tiktok/mcp"
)

// run builds and starts the STDIO TikTok MCP server from environment variables.
func run(ctx context.Context, getenv func(string) string, stderr io.Writer) error {
	var opts []tiktokmcp.Option
	baseURL := strings.TrimSpace(getenv("COMPOSIO_BASE_URL"))
	if baseURL != "" {
		opts = append(opts, tiktokmcp.WithCustomHosts())
	}

	reg := tiktokmcp.NewAccountRegistry(opts...)
	if err := reg.Register("local", tiktokmcp.Account{
		Alias:              "principal",
		Label:              "TikTok",
		APIKey:             composio.NewSecret(getenv("COMPOSIO_API_KEY")),
		UserID:             strings.TrimSpace(getenv("COMPOSIO_TIKTOK_USER_ID")),
		ConnectedAccountID: strings.TrimSpace(getenv("COMPOSIO_TIKTOK_CONNECTED_ACCOUNT_ID")),
		BaseURL:            baseURL,
	}); err != nil {
		return err
	}

	srv, err := tiktokmcp.NewServer(reg, nil, opts...)
	if err != nil {
		return err
	}
	if ctx.Err() != nil {
		return errors.New("tiktok-mcp-stdio: context already cancelled")
	}
	_, _ = fmt.Fprintln(stderr, "tiktok-mcp-stdio ready")
	return srv.RunStdio(ctx)
}

// main starts the STDIO TikTok MCP server and exits non-zero on error.
func main() {
	if err := run(context.Background(), os.Getenv, os.Stderr); err != nil {
		_, _ = fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
