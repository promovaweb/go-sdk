// Command slack-mcp-http runs a Slack MCP server over Streamable HTTP with
// mandatory OAuth 2.1 login using an in-memory store for demonstration.
package main

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/promovaweb/go-sdk/connectors/composio"
	"github.com/promovaweb/go-sdk/runtime/mcp/auth/oauth"
	"github.com/promovaweb/go-sdk/runtime/mcp/httpserver"
	"github.com/promovaweb/go-sdk/runtime/mcp/store/memory"
	slackmcp "github.com/promovaweb/go-sdk/connectors/composio/slack/mcp"
)

// buildHandler constructs the authenticated Streamable HTTP handler for Slack MCP.
func buildHandler(ctx context.Context, getenv func(string) string) (http.Handler, error) {
	publicURL := strings.TrimSpace(getenv("MCP_PUBLIC_URL"))
	if publicURL == "" {
		publicURL = "http://127.0.0.1:8080"
	}
	st := memory.New()
	adminUser := strings.TrimSpace(getenv("MCP_ADMIN_USER"))
	if adminUser == "" {
		adminUser = "admin"
	}
	adminPass := getenv("MCP_ADMIN_PASS")
	if adminPass == "" {
		adminPass = "change-me-strong-password"
	}
	user, _, err := oauth.EnsureUser(ctx, st, adminUser, adminPass)
	if err != nil {
		return nil, err
	}

	var opts []slackmcp.Option
	baseURL := strings.TrimSpace(getenv("COMPOSIO_BASE_URL"))
	if baseURL != "" {
		opts = append(opts, slackmcp.WithCustomHosts())
	}

	reg := slackmcp.NewAccountRegistry(opts...)
	if err = reg.Register(user.Subject, slackmcp.Account{
		Alias:              "work",
		Label:              "Work Slack",
		APIKey:             composio.NewSecret(getenv("COMPOSIO_API_KEY")),
		UserID:             strings.TrimSpace(getenv("COMPOSIO_SLACK_USER_ID")),
		ConnectedAccountID: strings.TrimSpace(getenv("COMPOSIO_SLACK_CONNECTED_ACCOUNT_ID")),
		BaseURL:            baseURL,
	}); err != nil {
		return nil, err
	}

	srv, err := slackmcp.NewServer(reg, nil, opts...)
	if err != nil {
		return nil, err
	}
	perms := srv.Permissions()
	oauthSrv, err := oauth.NewServer(oauth.Config{
		PublicURL:         publicURL,
		Store:             st,
		Branding:          srv.Branding(),
		ServerPermissions: &perms,
	})
	if err != nil {
		return nil, err
	}
	return httpserver.New(srv, httpserver.Config{
		PublicURL:   publicURL,
		OAuthServer: oauthSrv,
	})
}

// run starts the HTTP server on MCP_LISTEN_ADDR (default 127.0.0.1:8080).
func run(ctx context.Context, getenv func(string) string, stderr io.Writer) error {
	handler, err := buildHandler(ctx, getenv)
	if err != nil {
		return err
	}
	addr := strings.TrimSpace(getenv("MCP_LISTEN_ADDR"))
	if addr == "" {
		addr = "127.0.0.1:8080"
	}
	_, _ = fmt.Fprintf(stderr, "slack-mcp-http listening on %s\n", addr)
	srv := &http.Server{
		Addr:              addr,
		Handler:           handler,
		ReadHeaderTimeout: 10 * time.Second,
	}
	return srv.ListenAndServe()
}

// main starts the Streamable HTTP Slack MCP server and exits non-zero on error.
func main() {
	if err := run(context.Background(), os.Getenv, os.Stderr); err != nil {
		_, _ = fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
