// Command youtube-mcp-stdio runs a local YouTube MCP server over STDIO using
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
	youtubemcp "github.com/promovaweb/go-sdk/connectors/composio/youtube/mcp"
)

// run builds and starts the STDIO YouTube MCP server from environment variables.
func run(ctx context.Context, getenv func(string) string, stderr io.Writer) error {
	var opts []youtubemcp.Option
	baseURL := strings.TrimSpace(getenv("COMPOSIO_BASE_URL"))
	if baseURL != "" {
		opts = append(opts, youtubemcp.WithCustomHosts())
	}

	reg := youtubemcp.NewAccountRegistry(opts...)
	if err := reg.Register("local", youtubemcp.Account{
		Alias:              "canal",
		Label:              "YouTube",
		APIKey:             composio.NewSecret(getenv("COMPOSIO_API_KEY")),
		UserID:             strings.TrimSpace(getenv("COMPOSIO_YOUTUBE_USER_ID")),
		ConnectedAccountID: strings.TrimSpace(getenv("COMPOSIO_YOUTUBE_CONNECTED_ACCOUNT_ID")),
		BaseURL:            baseURL,
	}); err != nil {
		return err
	}

	srv, err := youtubemcp.NewServer(reg, nil, opts...)
	if err != nil {
		return err
	}
	if ctx.Err() != nil {
		return errors.New("youtube-mcp-stdio: context already cancelled")
	}
	_, _ = fmt.Fprintln(stderr, "youtube-mcp-stdio ready")
	return srv.RunStdio(ctx)
}

// main starts the STDIO YouTube MCP server and exits non-zero on error.
func main() {
	if err := run(context.Background(), os.Getenv, os.Stderr); err != nil {
		_, _ = fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
