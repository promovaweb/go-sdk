// Command http runs an Orkesio MCP server over Streamable HTTP with embedded
// OAuth 2.1 login and per-user WhatsApp account isolation.
//
// Configure the environment before running:
//
//	MCP_LISTEN_ADDR=127.0.0.1:8080          # optional
//	MCP_PUBLIC_URL=http://127.0.0.1:8080    # optional, HTTPS required in production
//	MCP_ADMIN_USER=operator                 # required, username for the login form
//	MCP_ADMIN_PASS=<secret>                 # required, password for the login form
//	ORKESIO_BASE_URL=https://example.orkesio.dev
//	ORKESIO_TOKEN=<inbox-token>
//	ORKESIO_INBOX_ID=<inbox-id>
//	ORKESIO_ALLOW_WRITE=true                # optional, enables orkesio_send_message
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

	sdkmcp "github.com/promovaweb/go-sdk/runtime/mcp"
	"github.com/promovaweb/go-sdk/runtime/mcp/auth/oauth"
	"github.com/promovaweb/go-sdk/runtime/mcp/httpserver"
	"github.com/promovaweb/go-sdk/runtime/mcp/store/memory"
	"github.com/promovaweb/go-sdk/connectors/orkesio"
	orkesiomcp "github.com/promovaweb/go-sdk/connectors/orkesio/mcp"
)

// config holds environment settings for the HTTP OAuth 2.1 MCP server.
type config struct {
	// listenAddr is the TCP address to bind.
	listenAddr string
	// publicURL is the public base URL advertised in OAuth metadata.
	publicURL string
	// baseURL is the Orkesio server URL.
	baseURL string
	// token is the Orkesio inbox token.
	token string
	// inboxID is the Orkesio inbox identifier.
	inboxID string
	// allowWrite enables message sending tools when true.
	allowWrite bool
}

// loadConfig reads HTTP server and Orkesio settings from environment variables.
func loadConfig(getenv func(string) string) (config, error) {
	cfg := config{
		listenAddr: strings.TrimSpace(getenv("MCP_LISTEN_ADDR")),
		publicURL:  strings.TrimSpace(getenv("MCP_PUBLIC_URL")),
		baseURL:    strings.TrimSpace(getenv("ORKESIO_BASE_URL")),
		token:      strings.TrimSpace(getenv("ORKESIO_TOKEN")),
		inboxID:    strings.TrimSpace(getenv("ORKESIO_INBOX_ID")),
		allowWrite: strings.EqualFold(strings.TrimSpace(getenv("ORKESIO_ALLOW_WRITE")), "true"),
	}
	if cfg.listenAddr == "" {
		cfg.listenAddr = "127.0.0.1:8080"
	}
	if cfg.publicURL == "" {
		cfg.publicURL = "http://" + cfg.listenAddr
	}
	if cfg.baseURL == "" || cfg.token == "" || cfg.inboxID == "" {
		return config{}, errors.New("set ORKESIO_BASE_URL, ORKESIO_TOKEN, and ORKESIO_INBOX_ID")
	}
	return cfg, nil
}

// buildHandler constructs the OAuth 2.1 + Streamable HTTP handler and registers
// the bootstrapped operator's WhatsApp account.
func buildHandler(ctx context.Context, cfg config) (http.Handler, error) {
	st := memory.New()
	if _, err := oauth.BootstrapUserFromEnv(ctx, st, "MCP_ADMIN_USER", "MCP_ADMIN_PASS"); err != nil {
		return nil, err
	}
	user, err := st.GetUser(ctx, os.Getenv("MCP_ADMIN_USER"))
	if err != nil {
		return nil, err
	}

	cli, err := orkesio.NewClient(
		orkesio.WithBaseURL(cfg.baseURL),
		orkesio.WithToken(orkesio.NewSecret(cfg.token)),
		orkesio.WithInboxID(cfg.inboxID),
	)
	if err != nil {
		return nil, err
	}

	reg := orkesiomcp.NewAccountRegistry()
	if regErr := reg.Register(user.Subject, orkesiomcp.Account{
		Alias:  "comercial",
		Label:  "Comercial",
		Client: cli,
	}); regErr != nil {
		return nil, regErr
	}

	var opts []sdkmcp.Option
	if cfg.allowWrite {
		opts = append(opts, sdkmcp.AllowWrite())
	}
	srv, err := orkesiomcp.NewServer(reg, opts)
	if err != nil {
		return nil, err
	}

	perms := srv.Permissions()
	oauthSrv, err := oauth.NewServer(oauth.Config{
		PublicURL:         cfg.publicURL,
		Store:             st,
		Branding:          srv.Branding(),
		ServerPermissions: &perms,
	})
	if err != nil {
		return nil, err
	}

	return httpserver.New(srv, httpserver.Config{
		PublicURL:   cfg.publicURL,
		OAuthServer: oauthSrv,
	})
}

// main starts the HTTP MCP server with OAuth 2.1 login until interrupted.
func main() {
	cfg, err := loadConfig(os.Getenv)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	handler, err := buildHandler(ctx, cfg)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	s := &http.Server{
		Addr:              cfg.listenAddr,
		Handler:           handler,
		ReadHeaderTimeout: 10 * time.Second,
	}

	go func() {
		<-ctx.Done()
		shutdownCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
		defer cancel()
		_ = s.Shutdown(shutdownCtx)
	}()

	fmt.Fprintf(os.Stderr, "Orkesio MCP HTTP server listening on %s\n", cfg.listenAddr)
	if err := s.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
