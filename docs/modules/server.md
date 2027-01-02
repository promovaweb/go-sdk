# Módulo `server` (`github.com/promovaweb/go-sdk/runtime/server`)

O módulo `server` entrega um servidor HTTP pronto para produção que integra em um único binário:
- Endpoints REST `/healthz` (com modos ativos), `/api/v1/status`, `/api/v1/tools`, `POST /api/v1/tools/{name}`, `/api/v1/mcp` e `/api/v1/openapi.json`
- Seleção de superfícies por modo (`ModeAPI`, `ModeWeb`, `ModeMCP`, `ModeAll`) via `WithModes` ou `Config.Modes` (padrão `ModeAll`)
- Montagem nativa do servidor MCP sobre HTTP (`go-sdk/mcp/httpserver`) com `/mcp` e OAuth 2.1
- Propagação fail-closed de `identity.Actor` e `tenant` no `context.Context`
- Servimento de SPA embutida via `fs.FS` com compressão gzip, `ETag`, `Cache-Control` imutável em `/assets/*` e CSP com hashes `sha256`

## Instalação

```bash
go get github.com/promovaweb/go-sdk/server@latest
```

## Exemplo completo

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

	srv, err := server.New(server.Config{
		Host:        "127.0.0.1",
		Port:        8080,
		Description: "Serviço HTTP + MCP.",
		MCPServer:   mcpSrv,
		Log:         os.Stdout,
	})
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

## Rotas HTTP

| Método | Rota | Proteção | Descrição |
| --- | --- | --- | --- |
| `GET`, `HEAD` | `/healthz` | Pública | Retorna `HealthResponse` (`{ ok, status, name, version, modes }`). |
| `GET` | `/api/v1/status` | Pública | Retorna `StatusResponse` com contadores do catálogo MCP e `extra` opcional. |
| `GET` | `/api/v1/openapi.json` | Pública | Especificação OpenAPI 3.1 gerada de `s.Catalog()`. |
| `GET` | `/api/v1/tools` | Protegida (`Auth`/`Tenant`) | Lista `[]mcp.ToolDescriptor`. |
| `POST` | `/api/v1/tools/{name}` | Protegida (`Auth`/`Tenant`) | Executa `MCPServer.CallTool` em processo e retorna `ToolCallResponse`. |
| `GET` | `/api/v1/mcp` | Protegida (`Auth`/`Tenant`) | Retorna `mcp.Catalog` completo. |
| `OPTIONS` | `/api/v1/*`, `/*` | Pública | Preflight CORS (`204 No Content`). |
| `*` | `/mcp`, `/.well-known/*`, `/oauth/*` | Handler MCP | Registradas quando `MCPHandler` ou `MCPHTTPConfig` está definido. |
| `GET`, `HEAD` | `/*` | Pública | SPA embutida (`WebFS`), ignorando caminhos de backend (`/healthz`, `/api/*`, `/mcp*`, `/.well-known/*`, `/oauth/*` exceto `/oauth/consent`). |

## Referência de tipos exportados

| Tipo | Campos / Definição | Descrição |
| --- | --- | --- |
| `Server` | Servidor HTTP | Instância criada por `New(cfg)`. |
| `Config` | `Name`, `Version`, `Description`, `Host`, `Port`, `PublicURL`, `AllowedOrigins`, `Modes`, `MCPServer`, `MCPHandler`, `MCPHTTPConfig`, `WebFS`, `Authenticator`, `RequireAuth`, `TenantExtractor`, `RequireTenant`, `Middleware`, `StatusProvider`, `CustomRoutes`, `MaxBodyBytes`, `Log`, `ReadHeaderTimeout`, `ReadTimeout`, `WriteTimeout`, `IdleTimeout`, `Now` | Configuração do servidor. |
| `Mode` | `ModeAPI`, `ModeWeb`, `ModeMCP`, `ModeAll` | Superfícies HTTP habilitadas no servidor. |
| `Option` | `func(*Config)` | Opção funcional aceita por `New(cfg, opts...)`. |
| `Authenticator` | `func(r *http.Request) (identity.Actor, error)` | Autenticador de requisições `/api/v1`. |
| `StatusProvider` | `func(ctx context.Context) (any, error)` | Provedor de dados extras para `/api/v1/status`. |
| `HealthResponse` | `OK bool`, `Status string`, `Name string`, `Version string`, `Modes []Mode` | Payload de `/healthz`. |
| `CatalogCounts` | `Tools`, `Resources`, `ResourceTemplates`, `Prompts int` | Contadores do catálogo MCP. |
| `StatusResponse` | `OK`, `Name`, `Version`, `Description`, `PublicURL`, `MCPPath`, `MCPMounted`, `SPAMounted`, `StartedAt`, `Counts`, `Extra` | Payload de `/api/v1/status`. |
| `ToolCallResponse` | `IsError bool`, `Text string`, `Data any` | Payload de `POST /api/v1/tools/{name}`. |
| `ValidationIssue` | `Path string`, `Message string` | Erro de validação de campo. |
| `APIErrorDetail` | `Code string`, `Message string`, `Issues []ValidationIssue` | Detalhe do erro de API. |
| `APIErrorBody` | `Error APIErrorDetail` | Envelope padrão de erro HTTP. |
| `HTTPError` | `Status int`, `Code string`, `Message string`, `Issues []ValidationIssue`, `Headers map[string]string` | Erro HTTP estruturado. |
| `OpenAPIInfo` | `Title string`, `Version string`, `Description string` | Metadados `info` do OpenAPI 3.1. |
| `EmbeddedFile` | `Path string`, `ContentType string`, `Raw []byte`, `Gzip []byte`, `ETag string` | Asset embutido em memória. |
| `SPA` | `Files map[string]*EmbeddedFile`, `Index *EmbeddedFile`, `IndexCSP string` | Handler de SPA estática. |

## Referência de funções, métodos e constantes exportadas

| Símbolo | Assinatura | Descrição |
| --- | --- | --- |
| `New` | `func New(cfg Config, opts ...Option) (*Server, error)` | Cria e valida `*Server`. |
| `ParseModes` | `func ParseModes(raw string) ([]Mode, error)` | Faz parse de lista separada por vírgula (`"api,mcp"`, `"all"`). |
| `WithModes` | `func WithModes(modes ...Mode) Option` | Define superfícies ativas (padrão `ModeAll`). |
| `(*Server).HasMode` / `Modes` | `func (s *Server) HasMode(m Mode) bool` / `func (s *Server) Modes() []Mode` | Consulta modos ativos no servidor. |
| `(*Server).Handler` | `func (s *Server) Handler() http.Handler` | Handler HTTP raiz. |
| `(*Server).Catalog` | `func (s *Server) Catalog() sdkmcp.Catalog` | Snapshot do catálogo MCP. |
| `(*Server).PublicURL` | `func (s *Server) PublicURL() string` | URL pública ativa. |
| `(*Server).MCPPath` | `func (s *Server) MCPPath() string` | Caminho MCP montado. |
| `(*Server).Addr` | `func (s *Server) Addr() string` | Endereço TCP vinculado. |
| `(*Server).Start` / `Shutdown` | `func (s *Server) Start(ctx context.Context) error` / `func (s *Server) Shutdown(ctx context.Context) error` | Inicia e encerra o servidor graciosamente. |
| `LocalBaseURL` | `func LocalBaseURL(host string, port int) string` | URL local padrão para `host:port`. |
| `ApplySecurityHeaders`, `WriteJSON`, `WriteNoContent`, `WriteError`, `(*HTTPError).Error` | Helpers HTTP | Segurança e serialização de respostas/erros. |
| `OpenAPIDocument` | `func OpenAPIDocument(info OpenAPIInfo, publicURL string, catalog sdkmcp.Catalog) map[string]any` | Constrói documento OpenAPI 3.1. |
| `ContentTypeOf`, `CSPWithInlineScripts`, `NewSPA`, `(*SPA).ServeAsset`, `(*SPA).ServeIndex`, `(*SPA).ServeHTTP` | Helpers de SPA | Servimento de SPA embutida com gzip, ETag e CSP. |
| Constantes e erros | `DefaultHost`, `DefaultPort`, `DefaultReadHeaderTimeout`, `DefaultReadTimeout`, `DefaultWriteTimeout`, `DefaultIdleTimeout`, `MaxRequestBodyBytes`, `CSP`, `SecurityHeaders`, `ImmutableCacheControl`, `ErrAlreadyStarted` | Valores padrão e erro sentinela. |
