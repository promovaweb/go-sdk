// Command stdio runs the Instagram MCP server over STDIO using Composio
// credentials loaded from environment variables.
package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"strings"
	"syscall"

	"github.com/promovaweb/go-sdk/connectors/composio"
	sdkmcp "github.com/promovaweb/go-sdk/runtime/mcp"
	instagrammcp "github.com/promovaweb/go-sdk/connectors/composio/instagram/mcp"
)

// main starts the Instagram MCP server over STDIO until interrupted.
func main() {
	apiKey := strings.TrimSpace(os.Getenv("COMPOSIO_API_KEY"))
	userID := strings.TrimSpace(os.Getenv("COMPOSIO_USER_ID"))
	connectedID := strings.TrimSpace(os.Getenv("COMPOSIO_CONNECTED_ACCOUNT_ID"))
	if apiKey == "" || userID == "" || connectedID == "" {
		fmt.Fprintln(os.Stderr, "set COMPOSIO_API_KEY, COMPOSIO_USER_ID, and COMPOSIO_CONNECTED_ACCOUNT_ID")
		os.Exit(1)
	}

	reg := instagrammcp.NewAccountRegistry()
	if err := reg.Register("local", instagrammcp.Account{
		Alias:              "principal",
		Label:              "Instagram Principal",
		APIKey:             composio.NewSecret(apiKey),
		UserID:             userID,
		ConnectedAccountID: connectedID,
	}); err != nil {
		fmt.Fprintf(os.Stderr, "instagram-mcp-stdio: %v\n", err)
		os.Exit(1)
	}

	var mcpOpts []sdkmcp.Option
	if strings.EqualFold(strings.TrimSpace(os.Getenv("INSTAGRAM_ALLOW_WRITE")), "true") {
		mcpOpts = append(mcpOpts, sdkmcp.AllowWrite(), sdkmcp.WithGroups(instagrammcp.GroupWrite))
	}

	srv, err := instagrammcp.NewServer(reg, mcpOpts)
	if err != nil {
		fmt.Fprintf(os.Stderr, "instagram-mcp-stdio: %v\n", err)
		os.Exit(1)
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	if err := srv.RunStdio(ctx); err != nil {
		fmt.Fprintf(os.Stderr, "instagram-mcp-stdio: %v\n", err)
		os.Exit(1)
	}
}
