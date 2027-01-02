# Usar `server`

O módulo `github.com/promovaweb/go-sdk/runtime/server` expõe um servidor HTTP completo construído sobre `github.com/promovaweb/go-sdk/runtime/mcp`, reunindo em um único binário `/mcp`, a API REST `/api/v1`, OpenAPI 3.1 e SPA embutida (`fs.FS`) com gzip, `ETag`, `Cache-Control` imutável e CSP com hashes `sha256`.

## Instalação

```bash
go get github.com/promovaweb/go-sdk/runtime/server
go get github.com/promovaweb/go-sdk/runtime/mcp
```

## Quando usar e integrações recomendadas

Use `runtime/server` para servir API REST, MCP e SPA no mesmo processo sem duplicar regras de negócio: `server` consome `Catalog()` e `CallTool` do servidor MCP in-process.

- **`runtime/mcp`**: fornece o catálogo de ferramentas, recursos e prompts expostos em `/mcp`, `/api/v1/tools` e `/api/v1/openapi.json`.
- **`core/identity` e `core/tenant`**: combine `Config.Authenticator`, `Config.RequireAuth`, `Config.TenantExtractor` e `Config.RequireTenant` para propagação *fail-closed* de ator e tenant no `context.Context`.
- **`core/authz`**: adicione middlewares de autorização em `Config.Middleware` ou em `Config.CustomRoutes`.

## Exemplo completo de uso

```go
package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	sdkmcp "github.com/promovaweb/go-sdk/runtime/mcp"
	"github.com/promovaweb/go-sdk/runtime/server"
)

func main() {
	mcpSrv, err := sdkmcp.New(
		sdkmcp.WithBranding(sdkmcp.Branding{Name: "meu-servico", Version: "0.6.1"}),
	)
	if err != nil {
		log.Fatal(err)
	}

	modes, err := server.ParseModes("api,mcp")
	if err != nil {
		log.Fatal(err)
	}

	srv, err := server.New(
		server.Config{
			Host:        "127.0.0.1",
			Port:        8080,
			Description: "Serviço HTTP + MCP.",
			MCPServer:   mcpSrv,
			Log:         os.Stdout,
		},
		server.WithModes(modes...),
	)
	if err != nil {
		log.Fatal(err)
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	if err := srv.Start(ctx); err != nil {
		log.Fatal(err)
	}
	<-ctx.Done()

	shutCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_ = srv.Shutdown(shutCtx)
}
```

## Modos de superfície (`Mode`) e rotas HTTP

| Método | Rota | Proteção | Descrição |
| --- | --- | --- | --- |
| `GET`/`HEAD` | `/healthz` | Pública | Retorna `HealthResponse` (`ok`, `status`, `name`, `version`, `modes`). |
| `GET` | `/api/v1/status` | Pública | Retorna `StatusResponse` com contadores MCP e `extra`. |
| `GET` | `/api/v1/openapi.json` | Pública | Especificação OpenAPI 3.1 gerada de `s.Catalog()`. |
| `GET` | `/api/v1/tools` | `Auth`/`Tenant` | Lista `[]mcp.ToolDescriptor`. |
| `POST` | `/api/v1/tools/{name}` | `Auth`/`Tenant` | Executa `MCPServer.CallTool` em processo. |
| `GET` | `/api/v1/mcp` | `Auth`/`Tenant` | Retorna `mcp.Catalog` completo. |
| `*` | `/mcp`, `/.well-known/*`, `/oauth/*` | Handler MCP | Ativo quando `MCPHandler` ou `MCPHTTPConfig` está definido. |
| `GET`/`HEAD` | `/*` | Pública | SPA embutida (`WebFS`), com fallback para `index.html`. |

Modos suportados: `ModeAPI`, `ModeWeb`, `ModeMCP` e `ModeAll` (padrão). Use `server.WithModes(...)` ou `Config.Modes`. Superfícies desabilitadas retornam `404 Not Found`; `/healthz` permanece sempre ativo.

## Principais tipos, funções e erros sentinela

- **Tipos**: `Server`, `Config`, `Mode`, `Option`, `Authenticator`, `StatusProvider`, `HealthResponse`, `CatalogCounts`, `StatusResponse`, `ToolCallResponse`, `ValidationIssue`, `APIErrorDetail`, `APIErrorBody`, `HTTPError`, `OpenAPIInfo`, `EmbeddedFile`, `SPA`.
- **Opções `With*`**: `WithModes(modes ...Mode) Option`.
- **Funções e métodos**: `New(cfg Config, opts ...Option) (*Server, error)`, `ParseModes(raw string) ([]Mode, error)`, `(*Server).HasMode(m Mode) bool`, `(*Server).Modes() []Mode`, `(*Server).Handler() http.Handler`, `(*Server).Catalog() sdkmcp.Catalog`, `(*Server).PublicURL() string`, `(*Server).MCPPath() string`, `(*Server).Addr() string`, `(*Server).Start(ctx) error`, `(*Server).Shutdown(ctx) error`, `LocalBaseURL(host, port)`, `OpenAPIDocument(info, publicURL, catalog)`.
- **Helpers HTTP e SPA**: `ApplySecurityHeaders`, `WriteJSON`, `WriteNoContent`, `WriteError`, `ContentTypeOf`, `CSPWithInlineScripts`, `NewSPA`, `(*SPA).ServeAsset`, `(*SPA).ServeIndex`, `(*SPA).ServeHTTP`.
- **Constantes e erro sentinela**: `DefaultHost`, `DefaultPort`, `DefaultReadHeaderTimeout`, `DefaultReadTimeout`, `DefaultWriteTimeout`, `DefaultIdleTimeout`, `MaxRequestBodyBytes`, `CSP`, `SecurityHeaders`, `ImmutableCacheControl`, `ErrAlreadyStarted`.

## Verificação offline

Valide rotas `/api/v1`, OpenAPI, modos, fallback de SPA e isolamento de tenant com `httptest.NewServer` ou `httptest.NewRecorder`, executando `go test -race ./runtime/server/...`.

## Links

- README: https://github.com/promovaweb/go-sdk/blob/main/runtime/server/README.md
- Guia completo: https://github.com/promovaweb/go-sdk/blob/main/docs/modules/server.md
