package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/promovaweb/go-sdk/connectors/asaas"
	asaasmcp "github.com/promovaweb/go-sdk/connectors/asaas/mcp"
	"github.com/promovaweb/go-sdk/connectors/hotmart"
	hotmartmcp "github.com/promovaweb/go-sdk/connectors/hotmart/mcp"
	sdkmcp "github.com/promovaweb/go-sdk/runtime/mcp"
	"github.com/promovaweb/go-sdk/runtime/mcp/auth"
	"github.com/promovaweb/go-sdk/runtime/mcp/httpserver"
	"github.com/promovaweb/go-sdk/runtime/server"
)

// staticTokenVerifier validates a single demo bearer token for the /mcp endpoint.
type staticTokenVerifier struct {
	token   string
	subject string
}

func (v staticTokenVerifier) VerifyToken(_ context.Context, token string) (auth.Identity, error) {
	if !auth.SafeEqual(token, v.token) {
		return auth.Identity{}, auth.ErrUnauthorized
	}
	return auth.Identity{
		Subject:  v.subject,
		ClientID: "example-mcp-client",
		Method:   auth.MethodOAuth,
		Scopes:   []string{auth.ScopeRead},
	}, nil
}

// buildServer assembles a unified Super-MCP + HTTP server combining Asaas and Hotmart.
func buildServer(publicURL, mcpToken, subject string) (*server.Server, error) {
	asaasReg := asaasmcp.NewAccountRegistry()
	if err := asaasReg.Register(subject, asaasmcp.Account{
		Alias:       "sandbox",
		Label:       "Asaas Sandbox",
		Environment: asaas.Sandbox,
		APIKey:      asaas.NewSecret("$aact_hmlg_example_sandbox_key"),
	}); err != nil {
		return nil, fmt.Errorf("register asaas account: %w", err)
	}

	hotmartReg := hotmartmcp.NewAccountRegistry()
	if err := hotmartReg.Register(subject, hotmartmcp.Account{
		Alias:       "sandbox",
		Label:       "Hotmart Sandbox",
		Environment: hotmart.Sandbox,
		AccessToken: hotmart.NewSecret("hotmart-sandbox-example-token"),
	}); err != nil {
		return nil, fmt.Errorf("register hotmart account: %w", err)
	}

	mcpSrv, err := sdkmcp.New(
		sdkmcp.WithBranding(sdkmcp.Branding{
			Name:    "super-mcp-example",
			Version: "0.1.0",
		}),
		sdkmcp.WithModule(asaasmcp.Module(asaasReg)),
		sdkmcp.WithModule(hotmartmcp.Module(hotmartReg)),
	)
	if err != nil {
		return nil, fmt.Errorf("create mcp server: %w", err)
	}

	return server.New(server.Config{
		Name:        "super-mcp-example",
		Version:     "0.1.0",
		Description: "Exemplo de servidor Super-MCP + HTTP combinando Asaas e Hotmart.",
		Host:        "127.0.0.1",
		Port:        8080,
		PublicURL:   publicURL,
		MCPServer:   mcpSrv,
		MCPHTTPConfig: &httpserver.Config{
			PublicURL:        publicURL,
			MCPPath:          "/mcp",
			ExternalVerifier: staticTokenVerifier{token: mcpToken, subject: subject},
			ExternalIssuer:   "https://auth.example.com",
			Stateless:        true,
			JSONResponse:     true,
		},
	})
}

func main() {
	srv, err := buildServer("http://127.0.0.1:8080", "demo-token", "user-demo")
	if err != nil {
		log.Fatalf("build server: %v", err)
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	log.Printf("Super-MCP ouvindo em %s (/api/v1/tools, /api/v1/openapi.json, /mcp)", srv.PublicURL())
	if err := srv.Start(ctx); err != nil {
		log.Fatalf("server stopped: %v", err)
	}

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_ = srv.Shutdown(shutdownCtx)
}
