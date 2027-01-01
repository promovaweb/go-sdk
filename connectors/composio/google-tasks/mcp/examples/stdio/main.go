// Command tasks-mcp-stdio runs a local Google Tasks MCP server over STDIO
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
	tasksmcp "github.com/promovaweb/go-sdk/connectors/composio/google-tasks/mcp"
)

// run builds and starts the STDIO Google Tasks MCP server from environment variables.
func run(ctx context.Context, getenv func(string) string, stderr io.Writer) error {
	var opts []tasksmcp.Option
	baseURL := strings.TrimSpace(getenv("COMPOSIO_BASE_URL"))
	if baseURL != "" {
		opts = append(opts, tasksmcp.WithCustomHosts())
	}

	reg := tasksmcp.NewAccountRegistry(opts...)
	if err := reg.Register("local", tasksmcp.Account{
		Alias:              "pessoal",
		Label:              "Tarefas Pessoais",
		APIKey:             composio.NewSecret(getenv("COMPOSIO_API_KEY")),
		UserID:             strings.TrimSpace(getenv("COMPOSIO_GOOGLETASKS_USER_ID")),
		ConnectedAccountID: strings.TrimSpace(getenv("COMPOSIO_GOOGLETASKS_CONNECTED_ACCOUNT_ID")),
		BaseURL:            baseURL,
	}); err != nil {
		return err
	}

	srv, err := tasksmcp.NewServer(reg, nil, opts...)
	if err != nil {
		return err
	}
	if ctx.Err() != nil {
		return errors.New("tasks-mcp-stdio: context already cancelled")
	}
	_, _ = fmt.Fprintln(stderr, "tasks-mcp-stdio ready")
	return srv.RunStdio(ctx)
}

// main starts the STDIO Google Tasks MCP server and exits non-zero on error.
func main() {
	if err := run(context.Background(), os.Getenv, os.Stderr); err != nil {
		_, _ = fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
