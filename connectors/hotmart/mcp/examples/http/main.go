// Command hotmart-mcp-http runs a Hotmart MCP server over Streamable HTTP with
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

	"github.com/promovaweb/go-sdk/runtime/mcp/auth/oauth"
	"github.com/promovaweb/go-sdk/runtime/mcp/httpserver"
	"github.com/promovaweb/go-sdk/runtime/mcp/store/memory"
	"github.com/promovaweb/go-sdk/connectors/hotmart"
	hotmartmcp "github.com/promovaweb/go-sdk/connectors/hotmart/mcp"
)

// buildHandler constructs the authenticated Streamable HTTP handler for Hotmart MCP.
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

	env := hotmart.Sandbox
	var opts []hotmartmcp.Option
	if strings.EqualFold(strings.TrimSpace(getenv("HOTMART_ENVIRONMENT")), "production") {
		env = hotmart.Production
		opts = append(opts, hotmartmcp.WithProduction())
	}

	reg := hotmartmcp.NewAccountRegistry(opts...)
	if err = reg.Register(user.Subject, hotmartmcp.Account{
		Alias:        "principal",
		Label:        "Conta Hotmart",
		Environment:  env,
		ClientID:     strings.TrimSpace(getenv("HOTMART_CLIENT_ID")),
		ClientSecret: hotmart.NewSecret(getenv("HOTMART_CLIENT_SECRET")),
		AccessToken:  hotmart.NewSecret(getenv("HOTMART_ACCESS_TOKEN")),
		BaseURL:      strings.TrimSpace(getenv("HOTMART_BASE_URL")),
	}); err != nil {
		return nil, err
	}

	srv, err := hotmartmcp.NewServer(reg, nil, opts...)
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

// run starts the HTTP server on listenAddr (default 127.0.0.1:8080).
func run(ctx context.Context, getenv func(string) string, stderr io.Writer) error {
	handler, err := buildHandler(ctx, getenv)
	if err != nil {
		return err
	}
	addr := strings.TrimSpace(getenv("MCP_LISTEN_ADDR"))
	if addr == "" {
		addr = "127.0.0.1:8080"
	}
	_, _ = fmt.Fprintf(stderr, "hotmart-mcp-http listening on %s\n", addr)
	srv := &http.Server{
		Addr:              addr,
		Handler:           handler,
		ReadHeaderTimeout: 10 * time.Second,
	}
	return srv.ListenAndServe()
}

// main starts the Streamable HTTP Hotmart MCP server and exits non-zero on error.
func main() {
	if err := run(context.Background(), os.Getenv, os.Stderr); err != nil {
		_, _ = fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
