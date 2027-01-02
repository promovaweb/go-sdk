// Command stdio runs a local Asaas MCP server over standard input/output.
//
// Configure the environment before running:
//
//	ASAAS_API_KEY=<api-key>
//	ASAAS_ENVIRONMENT=sandbox               # optional, defaults to "sandbox"
//	ASAAS_ACCOUNT_ALIAS=principal           # optional, defaults to "principal"
//	ASAAS_ALLOW_PRODUCTION=true             # required only when ASAAS_ENVIRONMENT=production
//	ASAAS_ALLOW_WRITE=true                  # optional, enables write tools
//	ASAAS_ALLOW_MONEY_OUT=true              # optional, enables isolated money_out group
package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/signal"
	"strings"
	"syscall"

	"github.com/promovaweb/go-sdk/connectors/asaas"
	asaasmcp "github.com/promovaweb/go-sdk/connectors/asaas/mcp"
	sdkmcp "github.com/promovaweb/go-sdk/runtime/mcp"
)

// config holds environment settings for the local STDIO server.
type config struct {
	// apiKey is the Asaas API key.
	apiKey string
	// env is the target Asaas environment (sandbox by default).
	env asaas.Environment
	// baseURL optionally overrides the Asaas base URL for local testing.
	baseURL string
	// alias is the friendly account name exposed to the assistant.
	alias string
	// allowProduction permits registering a production account.
	allowProduction bool
	// allowWrite enables write tools on the server.
	allowWrite bool
	// allowMoneyOut enables the isolated money_out group.
	allowMoneyOut bool
}

// loadConfig reads required and optional settings from environment variables.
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
		apiKey:          strings.TrimSpace(getenv("ASAAS_API_KEY")),
		env:             env,
		baseURL:         strings.TrimSpace(getenv("ASAAS_BASE_URL")),
		alias:           strings.TrimSpace(getenv("ASAAS_ACCOUNT_ALIAS")),
		allowProduction: strings.EqualFold(strings.TrimSpace(getenv("ASAAS_ALLOW_PRODUCTION")), "true"),
		allowWrite:      strings.EqualFold(strings.TrimSpace(getenv("ASAAS_ALLOW_WRITE")), "true"),
		allowMoneyOut:   strings.EqualFold(strings.TrimSpace(getenv("ASAAS_ALLOW_MONEY_OUT")), "true"),
	}
	if cfg.alias == "" {
		cfg.alias = "principal"
	}
	if cfg.apiKey == "" {
		return config{}, errors.New("set ASAAS_API_KEY before running")
	}
	return cfg, nil
}

// buildServer creates the configured Asaas MCP server for STDIO use.
func buildServer(cfg config) (*sdkmcp.Server, error) {
	var modOpts []asaasmcp.Option
	if cfg.allowProduction {
		modOpts = append(modOpts, asaasmcp.WithProduction())
	}
	if cfg.allowMoneyOut {
		modOpts = append(modOpts, asaasmcp.WithMoneyOut())
	}

	reg := asaasmcp.NewAccountRegistry(modOpts...)
	if err := reg.Register("local", asaasmcp.Account{
		Alias:           cfg.alias,
		Label:           cfg.alias,
		Environment:     cfg.env,
		APIKey:          asaas.NewSecret(cfg.apiKey),
		BaseURL:         cfg.baseURL,
		ApplicationName: "asaas-mcp-stdio/0.2.0",
	}); err != nil {
		return nil, err
	}

	var mcpOpts []sdkmcp.Option
	if cfg.allowWrite {
		mcpOpts = append(mcpOpts, sdkmcp.AllowWrite(), sdkmcp.WithIncludeDefault(), sdkmcp.WithGroups("customers", "payments"))
	}
	return asaasmcp.NewServer(reg, mcpOpts, modOpts...)
}

// main starts the local Asaas MCP server over STDIO until interrupted.
func main() {
	cfg, err := loadConfig(os.Getenv)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	srv, err := buildServer(cfg)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	if err := srv.RunStdio(ctx); err != nil && !errors.Is(err, context.Canceled) {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
