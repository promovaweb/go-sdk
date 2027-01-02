// Command http runs an Asaas MCP server over Streamable HTTP with embedded
// OAuth 2.1 login and per-user Asaas account isolation.
//
// Configure the environment before running:
//
//	MCP_LISTEN_ADDR=127.0.0.1:8080          # optional
//	MCP_PUBLIC_URL=http://127.0.0.1:8080    # optional, HTTPS required in production
//	MCP_ADMIN_USER=operator                 # required, username for the login form
//	MCP_ADMIN_PASS=<secret>                 # required, password for the login form
//	ASAAS_API_KEY=<api-key>                 # required
//	ASAAS_ENVIRONMENT=sandbox               # optional, defaults to "sandbox"
//	ASAAS_ALLOW_PRODUCTION=true             # required only when ASAAS_ENVIRONMENT=production
//	ASAAS_ALLOW_WRITE=true                  # optional, enables write tools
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

	"github.com/promovaweb/go-sdk/connectors/asaas"
	asaasmcp "github.com/promovaweb/go-sdk/connectors/asaas/mcp"
	sdkmcp "github.com/promovaweb/go-sdk/runtime/mcp"
	"github.com/promovaweb/go-sdk/runtime/mcp/auth/oauth"
	"github.com/promovaweb/go-sdk/runtime/mcp/httpserver"
	"github.com/promovaweb/go-sdk/runtime/mcp/store/memory"
)

// config holds environment settings for the HTTP OAuth 2.1 MCP server.
type config struct {
	// listenAddr is the TCP address to bind.
	listenAddr string
	// publicURL is the public base URL advertised in OAuth metadata.
	publicURL string
	// apiKey is the Asaas API key.
	apiKey string
	// env is the target Asaas environment (sandbox by default).
	env asaas.Environment
	// baseURL optionally overrides the Asaas base URL.
	baseURL string
	// allowProduction permits registering a production account.
	allowProduction bool
	// allowWrite enables write tools when true.
	allowWrite bool
}

// loadConfig reads HTTP server and Asaas settings from environment variables.
func loadConfig(getenv func(string) string) (config, error) {
	rawEnv := strings.TrimSpace(getenv("ASAAS_ENVIRONMENT"))
	if rawEnv == "" {
		rawEnv = string(asaas.Sandbox)
	}
	env, err := asaas.ParseEnvironment(rawEnv)
	if err != nil {
		return config{}, err
	}
	cfg := config{
		listenAddr:      strings.TrimSpace(getenv("MCP_LISTEN_ADDR")),
		publicURL:       strings.TrimSpace(getenv("MCP_PUBLIC_URL")),
		apiKey:          strings.TrimSpace(getenv("ASAAS_API_KEY")),
		env:             env,
		baseURL:         strings.TrimSpace(getenv("ASAAS_BASE_URL")),
		allowProduction: strings.EqualFold(strings.TrimSpace(getenv("ASAAS_ALLOW_PRODUCTION")), "true"),
		allowWrite:      strings.EqualFold(strings.TrimSpace(getenv("ASAAS_ALLOW_WRITE")), "true"),
	}
	if cfg.listenAddr == "" {
		cfg.listenAddr = "127.0.0.1:8080"
	}
	if cfg.publicURL == "" {
		cfg.publicURL = "http://" + cfg.listenAddr
	}
	if cfg.apiKey == "" {
		return config{}, errors.New("set ASAAS_API_KEY before running")
	}
	return cfg, nil
}

// buildHandler constructs the OAuth 2.1 + Streamable HTTP handler and registers
// the bootstrapped operator's Asaas account.
func buildHandler(ctx context.Context, cfg config) (http.Handler, error) {
	st := memory.New()
	if _, err := oauth.BootstrapUserFromEnv(ctx, st, "MCP_ADMIN_USER", "MCP_ADMIN_PASS"); err != nil {
		return nil, err
	}
	user, err := st.GetUser(ctx, os.Getenv("MCP_ADMIN_USER"))
	if err != nil {
		return nil, err
	}

	var modOpts []asaasmcp.Option
	if cfg.allowProduction {
		modOpts = append(modOpts, asaasmcp.WithProduction())
	}

	reg := asaasmcp.NewAccountRegistry(modOpts...)
	if regErr := reg.Register(user.Subject, asaasmcp.Account{
		Alias:           "principal",
		Label:           "Principal",
		Environment:     cfg.env,
		APIKey:          asaas.NewSecret(cfg.apiKey),
		BaseURL:         cfg.baseURL,
		ApplicationName: "asaas-mcp-http/0.2.0",
	}); regErr != nil {
		return nil, regErr
	}

	var mcpOpts []sdkmcp.Option
	if cfg.allowWrite {
		mcpOpts = append(mcpOpts, sdkmcp.AllowWrite(), sdkmcp.WithIncludeDefault(), sdkmcp.WithGroups("customers", "payments"))
	}
	srv, err := asaasmcp.NewServer(reg, mcpOpts, modOpts...)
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

	fmt.Fprintf(os.Stderr, "Asaas MCP HTTP server listening on %s\n", cfg.listenAddr)
	if err := s.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
