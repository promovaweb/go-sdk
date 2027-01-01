// Command facebook-mcp-stdio runs a local Facebook Pages MCP server over STDIO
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
	facebookmcp "github.com/promovaweb/go-sdk/connectors/composio/facebook/mcp"
)

// run builds and starts the STDIO Facebook MCP server from environment variables.
func run(ctx context.Context, getenv func(string) string, stderr io.Writer) error {
	var opts []facebookmcp.Option
	baseURL := strings.TrimSpace(getenv("COMPOSIO_BASE_URL"))
	if baseURL != "" {
		opts = append(opts, facebookmcp.WithCustomHosts())
	}

	reg := facebookmcp.NewAccountRegistry(opts...)
	if err := reg.Register("local", facebookmcp.Account{
		Alias:              "pagina",
		Label:              "Facebook Page",
		APIKey:             composio.NewSecret(getenv("COMPOSIO_API_KEY")),
		UserID:             strings.TrimSpace(getenv("COMPOSIO_FACEBOOK_USER_ID")),
		ConnectedAccountID: strings.TrimSpace(getenv("COMPOSIO_FACEBOOK_CONNECTED_ACCOUNT_ID")),
		BaseURL:            baseURL,
	}); err != nil {
		return err
	}

	srv, err := facebookmcp.NewServer(reg, nil, opts...)
	if err != nil {
		return err
	}
	if ctx.Err() != nil {
		return errors.New("facebook-mcp-stdio: context already cancelled")
	}
	_, _ = fmt.Fprintln(stderr, "facebook-mcp-stdio ready")
	return srv.RunStdio(ctx)
}

// main starts the STDIO Facebook MCP server and exits non-zero on error.
func main() {
	if err := run(context.Background(), os.Getenv, os.Stderr); err != nil {
		_, _ = fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
