// Command http runs the Instagram MCP server over Streamable HTTP with embedded
// OAuth 2.1 login and per-user Composio Instagram account isolation.
package main

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/promovaweb/go-sdk/connectors/composio"
	"github.com/promovaweb/go-sdk/runtime/mcp/auth/oauth"
	"github.com/promovaweb/go-sdk/runtime/mcp/httpserver"
	"github.com/promovaweb/go-sdk/runtime/mcp/store/memory"
	instagrammcp "github.com/promovaweb/go-sdk/connectors/composio/instagram/mcp"
)

// main starts the Streamable HTTP + OAuth 2.1 Instagram MCP server until interrupted.
func main() {
	listenAddr := strings.TrimSpace(os.Getenv("MCP_LISTEN_ADDR"))
	if listenAddr == "" {
		listenAddr = "127.0.0.1:8080"
	}
	publicURL := strings.TrimSpace(os.Getenv("MCP_PUBLIC_URL"))
	if publicURL == "" {
		publicURL = "http://" + listenAddr
	}
	adminUser := strings.TrimSpace(os.Getenv("MCP_ADMIN_USER"))
	apiKey := strings.TrimSpace(os.Getenv("COMPOSIO_API_KEY"))
	userID := strings.TrimSpace(os.Getenv("COMPOSIO_USER_ID"))
	connectedID := strings.TrimSpace(os.Getenv("COMPOSIO_CONNECTED_ACCOUNT_ID"))
	if adminUser == "" || apiKey == "" || userID == "" || connectedID == "" {
		fmt.Fprintln(os.Stderr, "set MCP_ADMIN_USER, MCP_ADMIN_PASS, COMPOSIO_API_KEY, COMPOSIO_USER_ID, and COMPOSIO_CONNECTED_ACCOUNT_ID")
		os.Exit(1)
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	st := memory.New()
	if _, err := oauth.BootstrapUserFromEnv(ctx, st, "MCP_ADMIN_USER", "MCP_ADMIN_PASS"); err != nil {
		fmt.Fprintf(os.Stderr, "instagram-mcp-http: %v\n", err)
		os.Exit(1)
	}
	user, err := st.GetUser(ctx, adminUser)
	if err != nil {
		fmt.Fprintf(os.Stderr, "instagram-mcp-http: %v\n", err)
		os.Exit(1)
	}

	reg := instagrammcp.NewAccountRegistry()
	if regErr := reg.Register(user.Subject, instagrammcp.Account{
		Alias:              "principal",
		Label:              "Instagram Principal",
		APIKey:             composio.NewSecret(apiKey),
		UserID:             userID,
		ConnectedAccountID: connectedID,
	}); regErr != nil {
		fmt.Fprintf(os.Stderr, "instagram-mcp-http: %v\n", regErr)
		os.Exit(1)
	}

	mcpSrv, err := instagrammcp.NewServer(reg, nil)
	if err != nil {
		fmt.Fprintf(os.Stderr, "instagram-mcp-http: %v\n", err)
		os.Exit(1)
	}
	perms := mcpSrv.Permissions()
	oauthSrv, err := oauth.NewServer(oauth.Config{
		PublicURL:         publicURL,
		Store:             st,
		Branding:          mcpSrv.Branding(),
		ServerPermissions: &perms,
	})
	if err != nil {
		fmt.Fprintf(os.Stderr, "instagram-mcp-http: %v\n", err)
		os.Exit(1)
	}
	handler, err := httpserver.New(mcpSrv, httpserver.Config{
		PublicURL:   publicURL,
		OAuthServer: oauthSrv,
	})
	if err != nil {
		fmt.Fprintf(os.Stderr, "instagram-mcp-http: %v\n", err)
		os.Exit(1)
	}

	httpSrv := &http.Server{
		Addr:              listenAddr,
		Handler:           handler,
		ReadHeaderTimeout: 10 * time.Second,
	}
	go func() {
		<-ctx.Done()
		shutCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
		defer cancel()
		_ = httpSrv.Shutdown(shutCtx)
	}()

	if err := httpSrv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		fmt.Fprintf(os.Stderr, "instagram-mcp-http: %v\n", err)
		os.Exit(1)
	}
}
