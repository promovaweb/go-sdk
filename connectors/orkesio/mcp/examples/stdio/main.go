// Command stdio runs a local Orkesio MCP server over standard input/output.
//
// Configure the environment before running:
//
//	ORKESIO_BASE_URL=https://example.orkesio.dev
//	ORKESIO_TOKEN=<inbox-token>
//	ORKESIO_INBOX_ID=<inbox-id>
//	ORKESIO_ACCOUNT_ALIAS=comercial         # optional, defaults to "comercial"
//	ORKESIO_ALLOW_WRITE=true                # optional, enables orkesio_send_message
package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/signal"
	"strings"
	"syscall"

	sdkmcp "github.com/promovaweb/go-sdk/runtime/mcp"
	"github.com/promovaweb/go-sdk/connectors/orkesio"
	orkesiomcp "github.com/promovaweb/go-sdk/connectors/orkesio/mcp"
)

// config holds environment settings for the local STDIO server.
type config struct {
	// baseURL is the Orkesio server URL.
	baseURL string
	// token is the Orkesio inbox token.
	token string
	// inboxID is the Orkesio inbox identifier.
	inboxID string
	// alias is the friendly account name exposed to the assistant.
	alias string
	// allowWrite enables message sending tools when true.
	allowWrite bool
}

// loadConfig reads required and optional settings from environment variables.
func loadConfig(getenv func(string) string) (config, error) {
	cfg := config{
		baseURL:    strings.TrimSpace(getenv("ORKESIO_BASE_URL")),
		token:      strings.TrimSpace(getenv("ORKESIO_TOKEN")),
		inboxID:    strings.TrimSpace(getenv("ORKESIO_INBOX_ID")),
		alias:      strings.TrimSpace(getenv("ORKESIO_ACCOUNT_ALIAS")),
		allowWrite: strings.EqualFold(strings.TrimSpace(getenv("ORKESIO_ALLOW_WRITE")), "true"),
	}
	if cfg.alias == "" {
		cfg.alias = "comercial"
	}
	if cfg.baseURL == "" || cfg.token == "" || cfg.inboxID == "" {
		return config{}, errors.New("set ORKESIO_BASE_URL, ORKESIO_TOKEN, and ORKESIO_INBOX_ID")
	}
	return cfg, nil
}

// buildServer creates the configured Orkesio MCP server for STDIO use.
func buildServer(cfg config) (*sdkmcp.Server, error) {
	cli, err := orkesio.NewClient(
		orkesio.WithBaseURL(cfg.baseURL),
		orkesio.WithToken(orkesio.NewSecret(cfg.token)),
		orkesio.WithInboxID(cfg.inboxID),
	)
	if err != nil {
		return nil, err
	}

	reg := orkesiomcp.NewAccountRegistry()
	if err := reg.Register("local", orkesiomcp.Account{
		Alias:  cfg.alias,
		Label:  cfg.alias,
		Client: cli,
	}); err != nil {
		return nil, err
	}

	var opts []sdkmcp.Option
	if cfg.allowWrite {
		opts = append(opts, sdkmcp.AllowWrite())
	}
	return orkesiomcp.NewServer(reg, opts)
}

// main starts the local Orkesio MCP server over STDIO until interrupted.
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
