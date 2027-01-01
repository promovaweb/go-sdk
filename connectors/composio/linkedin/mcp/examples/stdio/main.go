// Command linkedin-mcp-stdio runs a local LinkedIn MCP server over STDIO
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
	linkedinmcp "github.com/promovaweb/go-sdk/connectors/composio/linkedin/mcp"
)

// run builds and starts the STDIO LinkedIn MCP server from environment variables.
func run(ctx context.Context, getenv func(string) string, stderr io.Writer) error {
	var opts []linkedinmcp.Option
	baseURL := strings.TrimSpace(getenv("COMPOSIO_BASE_URL"))
	if baseURL != "" {
		opts = append(opts, linkedinmcp.WithCustomHosts())
	}

	reg := linkedinmcp.NewAccountRegistry(opts...)
	if err := reg.Register("local", linkedinmcp.Account{
		Alias:              "pessoal",
		Label:              "LinkedIn Pessoal",
		APIKey:             composio.NewSecret(getenv("COMPOSIO_API_KEY")),
		UserID:             strings.TrimSpace(getenv("COMPOSIO_LINKEDIN_USER_ID")),
		ConnectedAccountID: strings.TrimSpace(getenv("COMPOSIO_LINKEDIN_CONNECTED_ACCOUNT_ID")),
		BaseURL:            baseURL,
	}); err != nil {
		return err
	}

	srv, err := linkedinmcp.NewServer(reg, nil, opts...)
	if err != nil {
		return err
	}
	if ctx.Err() != nil {
		return errors.New("linkedin-mcp-stdio: context already cancelled")
	}
	_, _ = fmt.Fprintln(stderr, "linkedin-mcp-stdio ready")
	return srv.RunStdio(ctx)
}

// main starts the STDIO LinkedIn MCP server and exits non-zero on error.
func main() {
	if err := run(context.Background(), os.Getenv, os.Stderr); err != nil {
		_, _ = fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
