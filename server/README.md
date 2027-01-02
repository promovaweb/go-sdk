# `github.com/promovaweb/go-sdk/server`

Servidor HTTP configurável construído diretamente sobre `github.com/promovaweb/go-sdk/mcp`, `github.com/promovaweb/go-sdk/identity` e `github.com/promovaweb/go-sdk/tenant`.

Expõe, a partir de uma única instância `*server.Server`:
- `GET /healthz` e `GET /api/v1/status` para healthcheck e metadados de runtime
- `GET /api/v1/tools`, `POST /api/v1/tools/{name}` e `GET /api/v1/mcp` via `Catalog`/`CallTool` em processo
- `GET /api/v1/openapi.json` gerado dinamicamente em OpenAPI 3.1 a partir do catálogo MCP ativo
- Montagem direta de `go-sdk/mcp/httpserver` (`/mcp` e rotas OAuth 2.1)
- Servimento opcional de SPA embutida via `fs.FS` (com gzip, `ETag`, cache imutável em `/assets/*` e CSP com hashes `sha256` para `<script>` inline)
- Cabeçalhos de segurança padrão, limite de corpo (`MaxRequestBodyBytes = 1 MiB`), CORS configurável e validação fail-closed de autenticação (`identity.Actor`) e tenant (`tenant.Extractor`)

## Instalação

```bash
go get github.com/promovaweb/go-sdk/server@latest
```

Requer Go `1.27+`.

## Exemplo completo

```go
package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/promovaweb/go-sdk/identity"
	sdkmcp "github.com/promovaweb/go-sdk/mcp"
	"github.com/promovaweb/go-sdk/server"
	"github.com/promovaweb/go-sdk/tenant"
)

func main() {
	mcpSrv, err := sdkmcp.New(
		sdkmcp.WithBranding(sdkmcp.Branding{
			Name:    "acme-api",
			Version: "1.0.0",
		}),
	)
	if err != nil {
		log.Fatal(err)
	}

	srv, err := server.New(server.Config{
		Name:            "acme-api",
		Version:         "1.0.0",
		Description:     "API HTTP + MCP da Acme.",
		Host:            "127.0.0.1",
		Port:            8080,
		MCPServer:       mcpSrv,
		TenantExtractor: tenant.HeaderExtractor(tenant.DefaultHeader),
		RequireTenant:   true,
		RequireAuth:     true,
		Authenticator: func(r *http.Request) (identity.Actor, error) {
			if r.Header.Get("Authorization") != "Bearer secret" {
				return identity.Actor{}, http.ErrNoCookie
			}
			return identity.Actor{
				ID:   "user-1",
				Type: identity.TypeUser,
			}, nil
		},
		Log: os.Stdout,
	})
	if err != nil {
		log.Fatal(err)
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	if err := srv.Start(ctx); err != nil {
		log.Fatal(err)
	}
	log.Printf("Servidor ouvindo em %s", srv.PublicURL())

	<-ctx.Done()
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_ = srv.Shutdown(shutdownCtx)
}
```

## Rotas HTTP

| Método | Rota | Protegida (`Auth`/`Tenant`) | Descrição |
| --- | --- | :---: | --- |
| `GET`, `HEAD` | `/healthz` | Não | Healthcheck de liveness (`HealthResponse`). |
| `GET` | `/api/v1/status` | Não | Metadados do servidor, contadores do catálogo MCP e campo `extra` opcional de `StatusProvider` (`StatusResponse`). |
| `GET` | `/api/v1/openapi.json` | Não | Especificação OpenAPI 3.1 gerada dinamicamente do catálogo MCP ativo. |
| `GET` | `/api/v1/tools` | Sim | Lista todas as ferramentas MCP registradas (`[]mcp.ToolDescriptor`). |
| `POST` | `/api/v1/tools/{name}` | Sim | Invoca a ferramenta `{name}` em processo com argumentos JSON (`ToolCallResponse`). |
| `GET` | `/api/v1/mcp` | Sim | Snapshot completo do catálogo MCP (`mcp.Catalog`). |
| `OPTIONS` | `/api/v1/*`, `/*` | Não | Preflight CORS (`204 No Content`) para `PublicURL` e `AllowedOrigins`. |
| `*` | `/mcp` e `/.well-known/*`, `/oauth/*` | Conforme `MCPHandler` / `MCPHTTPConfig` | Montadas via `httpserver.Handler.RegisterRoutes(mux)` quando configurado. |
| `GET`, `HEAD` | `/*` (exceto caminhos de backend) | Não | Servimento de arquivos estáticos da SPA embutida (`WebFS`) com fallback para `/index.html`. |

## Tipos exportados

| Tipo | Campos / Definição | Descrição |
| --- | --- | --- |
| `Server` | Struct principal do servidor HTTP | Gerencia ciclo de vida (`Start`/`Shutdown`), roteador (`Handler`), catálogo MCP e SPA. |
| `Config` | `Name`, `Version`, `Description`, `Host`, `Port`, `PublicURL`, `AllowedOrigins`, `MCPServer`, `MCPHandler`, `MCPHTTPConfig`, `WebFS`, `Authenticator`, `RequireAuth`, `TenantExtractor`, `RequireTenant`, `Middleware`, `StatusProvider`, `CustomRoutes`, `MaxBodyBytes`, `Log`, `ReadHeaderTimeout`, `ReadTimeout`, `WriteTimeout`, `IdleTimeout`, `Now` | Configuração completa para `New(cfg)`. |
| `Authenticator` | `func(r *http.Request) (identity.Actor, error)` | Resolve `identity.Actor` para rotas `/api/v1`; erro resulta em `401` em rotas protegidas. |
| `StatusProvider` | `func(ctx context.Context) (any, error)` | Fornece dados extras opcionais para `GET /api/v1/status`. |
| `HealthResponse` | `OK bool`, `Name string`, `Version string` | Resposta JSON de `GET /healthz`. |
| `CatalogCounts` | `Tools int`, `Resources int`, `ResourceTemplates int`, `Prompts int` | Contagem de entradas do catálogo MCP. |
| `StatusResponse` | `OK bool`, `Name string`, `Version string`, `Description string`, `PublicURL string`, `MCPPath string`, `MCPMounted bool`, `SPAMounted bool`, `StartedAt string`, `Counts CatalogCounts`, `Extra any` | Resposta JSON de `GET /api/v1/status`. |
| `ToolCallResponse` | `IsError bool`, `Text string`, `Data any` | Resposta JSON de `POST /api/v1/tools/{name}`. |
| `ValidationIssue` | `Path string`, `Message string` | Descreve um campo inválido em um corpo de requisição. |
| `APIErrorDetail` | `Code string`, `Message string`, `Issues []ValidationIssue` | Objeto interno de erro em `APIErrorBody`. |
| `APIErrorBody` | `Error APIErrorDetail` | Envelope JSON padrão de respostas não-2xx. |
| `HTTPError` | `Status int`, `Code string`, `Message string`, `Issues []ValidationIssue`, `Headers map[string]string` | Erro HTTP estruturado renderizado por `WriteError`. |
| `OpenAPIInfo` | `Title string`, `Version string`, `Description string` | Bloco `info` para `OpenAPIDocument`. |
| `EmbeddedFile` | `Path string`, `ContentType string`, `Raw []byte`, `Gzip []byte`, `ETag string` | Arquivo pré-carregado da SPA embutida. |
| `SPA` | `Files map[string]*EmbeddedFile`, `Index *EmbeddedFile`, `IndexCSP string` | Handler de Single Page Application a partir de `fs.FS`. |

## Funções, métodos, constantes e variáveis exportadas

### Servidor e ciclo de vida

| Símbolo | Assinatura | Descrição |
| --- | --- | --- |
| `New` | `func New(cfg Config) (*Server, error)` | Valida `cfg` e constrói `*Server` pronto para `Handler()` ou `Start()`. |
| `(*Server).Handler` | `func (s *Server) Handler() http.Handler` | Retorna o `http.Handler` raiz (ideal para `httptest` ou servidor externo). |
| `(*Server).Catalog` | `func (s *Server) Catalog() sdkmcp.Catalog` | Snapshot do catálogo MCP anexado (ou catálogo vazio). |
| `(*Server).PublicURL` | `func (s *Server) PublicURL() string` | URL base pública ativa sem barra final. |
| `(*Server).MCPPath` | `func (s *Server) MCPPath() string` | Caminho do endpoint MCP montado (ex.: `"/mcp"`) ou `""`. |
| `(*Server).Addr` | `func (s *Server) Addr() string` | Endereço TCP efetivamente vinculado após `Start` (ou `host:port` configurado). |
| `(*Server).Start` | `func (s *Server) Start(ctx context.Context) error` | Faz bind TCP e serve em goroutine; encerra graciosamente quando `ctx` é cancelado. |
| `(*Server).Shutdown` | `func (s *Server) Shutdown(ctx context.Context) error` | Encerra o servidor graciosamente e aguarda o loop HTTP terminar. |
| `ErrAlreadyStarted` | `var ErrAlreadyStarted = errors.New("server: already started")` | Retornado se `Start` for chamado em servidor já em execução. |
| `LocalBaseURL` | `func LocalBaseURL(host string, port int) string` | Calcula URL local padrão (`http://127.0.0.1:<port>`). |
| Constantes de default | `DefaultHost`, `DefaultPort`, `DefaultReadHeaderTimeout`, `DefaultReadTimeout`, `DefaultWriteTimeout`, `DefaultIdleTimeout` | Padrões de endereço (`127.0.0.1:8080`) e timeouts (`10s`, `30s`, `60s`, `120s`). |

### HTTP, segurança, OpenAPI e SPA

| Símbolo | Assinatura | Descrição |
| --- | --- | --- |
| `MaxRequestBodyBytes` | `const MaxRequestBodyBytes int64 = 1 << 20` | Limite padrão de corpo de requisição (1 MiB). |
| `CSP` | `const CSP = ...` | Content Security Policy padrão aplicada às respostas. |
| `SecurityHeaders` | `var SecurityHeaders map[string]string` | Cabeçalhos de segurança padrão (`CSP`, `X-Frame-Options`, `Referrer-Policy`, `X-Content-Type-Options`, `Cross-Origin-Opener-Policy`). |
| `ApplySecurityHeaders` | `func ApplySecurityHeaders(h http.Header)` | Aplica `SecurityHeaders` sem sobrescrever cabeçalhos já definidos. |
| `WriteJSON` | `func WriteJSON(w http.ResponseWriter, status int, data any, headers ...map[string]string)` | Escreve JSON com `Cache-Control: no-store`. |
| `WriteNoContent` | `func WriteNoContent(w http.ResponseWriter, headers ...map[string]string)` | Escreve `204 No Content`. |
| `WriteError` | `func WriteError(w http.ResponseWriter, err error)` | Converte `*HTTPError`, `*http.MaxBytesError` ou erro genérico em `APIErrorBody`. |
| `(*HTTPError).Error` | `func (e *HTTPError) Error() string` | Implementa `error`. |
| `OpenAPIDocument` | `func OpenAPIDocument(info OpenAPIInfo, publicURL string, catalog sdkmcp.Catalog) map[string]any` | Gera documento OpenAPI 3.1 descrevendo `/api/v1` e todas as tools do catálogo. |
| `ImmutableCacheControl` | `const ImmutableCacheControl = "public, max-age=31536000, immutable"` | `Cache-Control` para arquivos em `/assets/*`. |
| `ContentTypeOf` | `func ContentTypeOf(p string) string` | Determina o `Content-Type` pela extensão do arquivo. |
| `CSPWithInlineScripts` | `func CSPWithInlineScripts(htmlDoc string) string` | Calcula CSP adicionando hashes `'sha256-...'` para `<script>` inline. |
| `NewSPA` | `func NewSPA(fsys fs.FS) (*SPA, error)` | Pré-carrega arquivos de `fsys` (Raw + Gzip + ETag); retorna `(nil, nil)` se não houver `index.html`. |
| `(*SPA).ServeAsset` | `func (spa *SPA) ServeAsset(w http.ResponseWriter, r *http.Request) bool` | Serve asset conhecido ou 404 para `/assets/*` ausente; retorna `false` para fallback. |
| `(*SPA).ServeIndex` | `func (spa *SPA) ServeIndex(w http.ResponseWriter, r *http.Request)` | Serve `index.html` com `no-store` e `IndexCSP`. |
| `(*SPA).ServeHTTP` | `func (spa *SPA) ServeHTTP(w http.ResponseWriter, r *http.Request)` | Implementa `http.Handler` (asset ou fallback para `index.html`). |

<!-- apoio:inicio -->
<!-- markdownlint-capture -->
<!-- markdownlint-disable MD013 MD033 -->

## Apoio

Este projeto é aberto e gratuito. Obrigado às empresas que apoiam o trabalho da Promovaweb e ajudam a manter este repositório.

<table>
  <tr>
    <td width="50%" align="center" valign="top">
      <a href="https://cart.staycloud.com/aff?aff=343&amp;to=vps-cloud&amp;utm_source=afiliado&amp;utm_campaign=promovaweb&amp;utm_medium=readme&amp;utm_content=go-sdk" rel="sponsored noopener"><img src="https://media.promovaweb.com/apoiadores/staycloud.png" alt="StayCloud: feche o notebook, seus agentes continuam no servidor. VPS em São Paulo, com acesso root e NVMe."></a><br><br>
      <a href="https://cart.staycloud.com/aff?aff=343&amp;to=vps-cloud&amp;utm_source=afiliado&amp;utm_campaign=promovaweb&amp;utm_medium=readme&amp;utm_content=go-sdk" rel="sponsored noopener"><strong>StayCloud</strong></a><br>
      VPS no Brasil para aplicações e agentes de código.<br>
      <sub>Link de afiliado: a Promovaweb recebe comissão pelas contratações.</sub>
    </td>
    <td width="50%" align="center" valign="top">
      <a href="https://orkesio.com/?utm_source=github&amp;utm_medium=readme&amp;utm_campaign=promovaweb&amp;utm_content=go-sdk"><img src="https://media.promovaweb.com/apoiadores/orkesio.png" alt="Orkesio: uma chamada de API, mensagem entregue no WhatsApp. API de WhatsApp com suporte humano."></a><br><br>
      <a href="https://orkesio.com/?utm_source=github&amp;utm_medium=readme&amp;utm_campaign=promovaweb&amp;utm_content=go-sdk"><strong>Orkesio</strong></a><br>
      API para integrar o seu sistema ao WhatsApp.
    </td>
  </tr>
</table>

<!-- markdownlint-restore -->
<!-- apoio:fim -->

## Licença

Consulte o arquivo `LICENSE` na raiz do repositório.
