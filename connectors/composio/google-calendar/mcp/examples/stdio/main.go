// Command google-calendar-mcp-stdio runs a local Google Calendar MCP server
// over STDIO using credentials read from environment variables.
package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/promovaweb/go-sdk/connectors/composio"
	calendarmcp "github.com/promovaweb/go-sdk/connectors/composio/google-calendar/mcp"
)

// run builds and starts the STDIO Google Calendar MCP server from environment variables.
func run(ctx context.Context, getenv func(string) string, stderr io.Writer) error {
	var opts []calendarmcp.Option
	baseURL := strings.TrimSpace(getenv("COMPOSIO_BASE_URL"))
	if baseURL != "" {
		opts = append(opts, calendarmcp.WithCustomHosts())
	}

	reg := calendarmcp.NewAccountRegistry(opts...)
	if err := reg.Register("local", calendarmcp.Account{
		Alias:              "principal",
		Label:              "Google Calendar",
		APIKey:             composio.NewSecret(getenv("COMPOSIO_API_KEY")),
		UserID:             strings.TrimSpace(getenv("COMPOSIO_GOOGLECALENDAR_USER_ID")),
		ConnectedAccountID: strings.TrimSpace(getenv("COMPOSIO_GOOGLECALENDAR_CONNECTED_ACCOUNT_ID")),
		BaseURL:            baseURL,
	}); err != nil {
		return err
	}

	srv, err := calendarmcp.NewServer(reg, nil, opts...)
	if err != nil {
		return err
	}
	if ctx.Err() != nil {
		return errors.New("google-calendar-mcp-stdio: context already cancelled")
	}
	_, _ = fmt.Fprintln(stderr, "google-calendar-mcp-stdio ready")
	return srv.RunStdio(ctx)
}

// main starts the STDIO Google Calendar MCP server and exits non-zero on error.
func main() {
	if err := run(context.Background(), os.Getenv, os.Stderr); err != nil {
		_, _ = fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
