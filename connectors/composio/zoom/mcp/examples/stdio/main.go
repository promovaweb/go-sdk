// Command zoom-mcp-stdio runs a local Zoom MCP server over STDIO using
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
	zoommcp "github.com/promovaweb/go-sdk/connectors/composio/zoom/mcp"
)

// run builds and starts the STDIO Zoom MCP server from environment variables.
func run(ctx context.Context, getenv func(string) string, stderr io.Writer) error {
	var opts []zoommcp.Option
	baseURL := strings.TrimSpace(getenv("COMPOSIO_BASE_URL"))
	if baseURL != "" {
		opts = append(opts, zoommcp.WithCustomHosts())
	}

	reg := zoommcp.NewAccountRegistry(opts...)
	if err := reg.Register("local", zoommcp.Account{
		Alias:              "trabalho",
		Label:              "Zoom Equipe",
		APIKey:             composio.NewSecret(getenv("COMPOSIO_API_KEY")),
		UserID:             strings.TrimSpace(getenv("COMPOSIO_ZOOM_USER_ID")),
		ConnectedAccountID: strings.TrimSpace(getenv("COMPOSIO_ZOOM_CONNECTED_ACCOUNT_ID")),
		BaseURL:            baseURL,
	}); err != nil {
		return err
	}

	srv, err := zoommcp.NewServer(reg, nil, opts...)
	if err != nil {
		return err
	}
	if ctx.Err() != nil {
		return errors.New("zoom-mcp-stdio: context already cancelled")
	}
	_, _ = fmt.Fprintln(stderr, "zoom-mcp-stdio ready")
	return srv.RunStdio(ctx)
}

// main starts the STDIO Zoom MCP server and exits non-zero on error.
func main() {
	if err := run(context.Background(), os.Getenv, os.Stderr); err != nil {
		_, _ = fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
