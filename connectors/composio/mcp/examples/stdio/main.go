// Command composio-mcp-stdio runs a local Composio MCP server over STDIO using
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
	composiomcp "github.com/promovaweb/go-sdk/connectors/composio/mcp"
)

// run builds and starts the STDIO Composio MCP server from environment variables.
func run(ctx context.Context, getenv func(string) string, stderr io.Writer) error {
	var opts []composiomcp.Option
	baseURL := strings.TrimSpace(getenv("COMPOSIO_BASE_URL"))
	if baseURL != "" {
		opts = append(opts, composiomcp.WithCustomHosts())
	}

	reg := composiomcp.NewAccountRegistry(opts...)
	if err := reg.Register("local", composiomcp.Account{
		Alias:   "principal",
		Label:   "Conta Composio",
		APIKey:  composio.NewSecret(getenv("COMPOSIO_API_KEY")),
		UserID:  strings.TrimSpace(getenv("COMPOSIO_USER_ID")),
		BaseURL: baseURL,
	}); err != nil {
		return err
	}

	srv, err := composiomcp.NewServer(reg, nil, opts...)
	if err != nil {
		return err
	}
	if ctx.Err() != nil {
		return errors.New("composio-mcp-stdio: context already cancelled")
	}
	_, _ = fmt.Fprintln(stderr, "composio-mcp-stdio ready")
	return srv.RunStdio(ctx)
}

// main starts the STDIO Composio MCP server and exits non-zero on error.
func main() {
	if err := run(context.Background(), os.Getenv, os.Stderr); err != nil {
		_, _ = fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
