// Command hotmart-mcp-stdio runs a local Hotmart MCP server over STDIO using
// credentials read from environment variables.
package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/promovaweb/go-sdk/connectors/hotmart"
	hotmartmcp "github.com/promovaweb/go-sdk/connectors/hotmart/mcp"
)

// run builds and starts the STDIO Hotmart MCP server from environment variables.
func run(ctx context.Context, getenv func(string) string, stderr io.Writer) error {
	envName := strings.TrimSpace(getenv("HOTMART_ENVIRONMENT"))
	if envName == "" {
		envName = string(hotmart.Sandbox)
	}
	env, err := hotmart.ParseEnvironment(envName)
	if err != nil {
		return err
	}

	var opts []hotmartmcp.Option
	if env == hotmart.Production {
		opts = append(opts, hotmartmcp.WithProduction())
	}
	reg := hotmartmcp.NewAccountRegistry(opts...)
	if err = reg.Register("local", hotmartmcp.Account{
		Alias:        "principal",
		Label:        "Conta Hotmart",
		Environment:  env,
		ClientID:     strings.TrimSpace(getenv("HOTMART_CLIENT_ID")),
		ClientSecret: hotmart.NewSecret(getenv("HOTMART_CLIENT_SECRET")),
		AccessToken:  hotmart.NewSecret(getenv("HOTMART_ACCESS_TOKEN")),
		BaseURL:      strings.TrimSpace(getenv("HOTMART_BASE_URL")),
	}); err != nil {
		return err
	}

	srv, err := hotmartmcp.NewServer(reg, nil, opts...)
	if err != nil {
		return err
	}
	if ctx.Err() != nil {
		return errors.New("hotmart-mcp-stdio: context already cancelled")
	}
	_, _ = fmt.Fprintf(stderr, "hotmart-mcp-stdio ready (%s)\n", env)
	return srv.RunStdio(ctx)
}

// main starts the STDIO Hotmart MCP server and exits non-zero on error.
func main() {
	if err := run(context.Background(), os.Getenv, os.Stderr); err != nil {
		_, _ = fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
