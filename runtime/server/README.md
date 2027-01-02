# `github.com/promovaweb/go-sdk/runtime/server`

Servidor HTTP configurável construído diretamente sobre `github.com/promovaweb/go-sdk/runtime/mcp`, `github.com/promovaweb/go-sdk/core/identity` e `github.com/promovaweb/go-sdk/core/tenant`.

Expõe, a partir de uma única instância `*server.Server`:
- `GET /healthz` e `GET /api/v1/status` para healthcheck (incluindo modos ativos) e metadados de runtime
- Seleção de superfícies por modo (`ModeAPI`, `ModeWeb`, `ModeMCP`, `ModeAll`) via `WithModes` ou `Config.Modes`, com `404 Not Found` limpo para superfícies desabilitadas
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

	"github.com/promovaweb/go-sdk/core/identity"
	sdkmcp "github.com/promovaweb/go-sdk/runtime/mcp"
	"github.com/promovaweb/go-sdk/runtime/server"
	"github.com/promovaweb/go-sdk/core/tenant"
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

- `GET`, `HEAD` `/healthz` *(pública)* — Healthcheck de liveness (`HealthResponse`).
- `GET` `/api/v1/status` *(pública)* — Metadados do servidor, contadores do catálogo MCP e campo `extra` opcional de `StatusProvider` (`StatusResponse`).
- `GET` `/api/v1/openapi.json` *(pública)* — Especificação OpenAPI 3.1 gerada dinamicamente do catálogo MCP ativo.
- `GET` `/api/v1/tools` *(protegida por `Auth`/`Tenant`)* — Lista todas as ferramentas MCP registradas (`[]mcp.ToolDescriptor`).
- `POST` `/api/v1/tools/{name}` *(protegida por `Auth`/`Tenant`)* — Invoca a ferramenta `{name}` em processo com argumentos JSON (`ToolCallResponse`).
- `GET` `/api/v1/mcp` *(protegida por `Auth`/`Tenant`)* — Snapshot completo do catálogo MCP (`mcp.Catalog`).
- `OPTIONS` `/api/v1/*`, `/*` *(pública)* — Preflight CORS (`204 No Content`) para `PublicURL` e `AllowedOrigins`.
- `*` `/mcp`, `/.well-known/*`, `/oauth/*` *(proteção conforme `MCPHandler` / `MCPHTTPConfig`)* — Montadas via `httpserver.Handler.RegisterRoutes(mux)` quando configurado.
- `GET`, `HEAD` `/*` *(pública, exceto caminhos de backend)* — Servimento de arquivos estáticos da SPA embutida (`WebFS`) com fallback para `/index.html`.

## Tipos exportados

- **`Server`** — Struct principal do servidor HTTP; gerencia ciclo de vida (`Start`/`Shutdown`), roteador (`Handler`), catálogo MCP e SPA.
- **`Config`** — Configuração completa para `New(cfg, opts...)`.
  - Campos: `Name`, `Version`, `Description`, `Host`, `Port`, `PublicURL`, `AllowedOrigins`, `Modes`, `MCPServer`, `MCPHandler`, `MCPHTTPConfig`, `WebFS`, `Authenticator`, `RequireAuth`, `TenantExtractor`, `RequireTenant`, `Middleware`, `StatusProvider`, `CustomRoutes`, `MaxBodyBytes`, `Log`, `ReadHeaderTimeout`, `ReadTimeout`, `WriteTimeout`, `IdleTimeout`, `Now`
- **`Mode`** (`string`) — Seleciona as superfícies HTTP montadas (`ModeAPI = "api"`, `ModeWeb = "web"`, `ModeMCP = "mcp"`, `ModeAll = "all"`).
- **`Option`** (`func(*Config)`) — Modificador funcional opcional para `New(cfg, opts...)`.
- **`Authenticator`** (`func(r *http.Request) (identity.Actor, error)`) — Resolve `identity.Actor` para rotas `/api/v1`; erro resulta em `401` em rotas protegidas.
- **`StatusProvider`** (`func(ctx context.Context) (any, error)`) — Fornece dados extras opcionais para `GET /api/v1/status`.
- **`HealthResponse`** — Resposta JSON de `GET /healthz`.
  - Campos: `OK bool`, `Status string`, `Name string`, `Version string`, `Modes []Mode`
- **`CatalogCounts`** — Contagem de entradas do catálogo MCP.
  - Campos: `Tools int`, `Resources int`, `ResourceTemplates int`, `Prompts int`
- **`StatusResponse`** — Resposta JSON de `GET /api/v1/status`.
  - Campos: `OK bool`, `Name string`, `Version string`, `Description string`, `PublicURL string`, `MCPPath string`, `MCPMounted bool`, `SPAMounted bool`, `StartedAt string`, `Counts CatalogCounts`, `Extra any`
- **`ToolCallResponse`** — Resposta JSON de `POST /api/v1/tools/{name}`.
  - Campos: `IsError bool`, `Text string`, `Data any`
- **`ValidationIssue`** — Descreve um campo inválido em um corpo de requisição.
  - Campos: `Path string`, `Message string`
- **`APIErrorDetail`** — Objeto interno de erro em `APIErrorBody`.
  - Campos: `Code string`, `Message string`, `Issues []ValidationIssue`
- **`APIErrorBody`** — Envelope JSON padrão de respostas não-2xx.
  - Campos: `Error APIErrorDetail`
- **`HTTPError`** — Erro HTTP estruturado renderizado por `WriteError`.
  - Campos: `Status int`, `Code string`, `Message string`, `Issues []ValidationIssue`, `Headers map[string]string`
- **`OpenAPIInfo`** — Bloco `info` para `OpenAPIDocument`.
  - Campos: `Title string`, `Version string`, `Description string`
- **`EmbeddedFile`** — Arquivo pré-carregado da SPA embutida.
  - Campos: `Path string`, `ContentType string`, `Raw []byte`, `Gzip []byte`, `ETag string`
- **`SPA`** — Handler de Single Page Application a partir de `fs.FS`.
  - Campos: `Files map[string]*EmbeddedFile`, `Index *EmbeddedFile`, `IndexCSP string`

## Funções, métodos, constantes e variáveis exportadas

### Servidor e ciclo de vida

- `func New(cfg Config, opts ...Option) (*Server, error)` — Valida `cfg`, aplica `opts` e constrói `*Server` pronto para `Handler()` ou `Start()`.
- `func ParseModes(raw string) ([]Mode, error)` — Interpreta lista separada por vírgula (ex.: `"api,mcp"`, `"web"`, `"all"`), rejeitando modos vazios ou desconhecidos.
- `func WithModes(modes ...Mode) Option` — Seleciona as superfícies HTTP ativas; sem `WithModes`, o padrão é `ModeAll`.
- `func (s *Server) HasMode(m Mode) bool` — Informa se o modo está habilitado na instância.
- `func (s *Server) Modes() []Mode` — Retorna cópia dos modos ativos no servidor.
- `func (s *Server) Handler() http.Handler` — Retorna o `http.Handler` raiz (ideal para `httptest` ou servidor externo).
- `func (s *Server) Catalog() sdkmcp.Catalog` — Snapshot do catálogo MCP anexado (ou catálogo vazio).
- `func (s *Server) PublicURL() string` — URL base pública ativa sem barra final.
- `func (s *Server) MCPPath() string` — Caminho do endpoint MCP montado (ex.: `"/mcp"`) ou `""`.
- `func (s *Server) Addr() string` — Endereço TCP efetivamente vinculado após `Start` (ou `host:port` configurado).
- `func (s *Server) Start(ctx context.Context) error` — Faz bind TCP e serve em goroutine; encerra graciosamente quando `ctx` é cancelado.
- `func (s *Server) Shutdown(ctx context.Context) error` — Encerra o servidor graciosamente e aguarda o loop HTTP terminar.
- `var ErrAlreadyStarted = errors.New("server: already started")` — Retornado se `Start` for chamado em servidor já em execução.
- `func LocalBaseURL(host string, port int) string` — Calcula URL local padrão (`http://127.0.0.1:<port>`).
- **Constantes de default** — `DefaultHost`, `DefaultPort`, `DefaultReadHeaderTimeout`, `DefaultReadTimeout`, `DefaultWriteTimeout`, `DefaultIdleTimeout`: padrões de endereço (`127.0.0.1:8080`) e timeouts (`10s`, `30s`, `60s`, `120s`).

### HTTP, segurança, OpenAPI e SPA

- `const MaxRequestBodyBytes int64 = 1 << 20` — Limite padrão de corpo de requisição (1 MiB).
- `const CSP = ...` — Content Security Policy padrão aplicada às respostas.
- `var SecurityHeaders map[string]string` — Cabeçalhos de segurança padrão (`CSP`, `X-Frame-Options`, `Referrer-Policy`, `X-Content-Type-Options`, `Cross-Origin-Opener-Policy`).
- `func ApplySecurityHeaders(h http.Header)` — Aplica `SecurityHeaders` sem sobrescrever cabeçalhos já definidos.
- `func WriteJSON(w http.ResponseWriter, status int, data any, headers ...map[string]string)` — Escreve JSON com `Cache-Control: no-store`.
- `func WriteNoContent(w http.ResponseWriter, headers ...map[string]string)` — Escreve `204 No Content`.
- `func WriteError(w http.ResponseWriter, err error)` — Converte `*HTTPError`, `*http.MaxBytesError` ou erro genérico em `APIErrorBody`.
- `func (e *HTTPError) Error() string` — Implementa `error`.
- `func OpenAPIDocument(info OpenAPIInfo, publicURL string, catalog sdkmcp.Catalog) map[string]any` — Gera documento OpenAPI 3.1 descrevendo `/api/v1` e todas as tools do catálogo.
- `const ImmutableCacheControl = "public, max-age=31536000, immutable"` — `Cache-Control` para arquivos em `/assets/*`.
- `func ContentTypeOf(p string) string` — Determina o `Content-Type` pela extensão do arquivo.
- `func CSPWithInlineScripts(htmlDoc string) string` — Calcula CSP adicionando hashes `'sha256-...'` para `<script>` inline.
- `func NewSPA(fsys fs.FS) (*SPA, error)` — Pré-carrega arquivos de `fsys` (Raw + Gzip + ETag); retorna `(nil, nil)` se não houver `index.html`.
- `func (spa *SPA) ServeAsset(w http.ResponseWriter, r *http.Request) bool` — Serve asset conhecido ou 404 para `/assets/*` ausente; retorna `false` para fallback.
- `func (spa *SPA) ServeIndex(w http.ResponseWriter, r *http.Request)` — Serve `index.html` com `no-store` e `IndexCSP`.
- `func (spa *SPA) ServeHTTP(w http.ResponseWriter, r *http.Request)` — Implementa `http.Handler` (asset ou fallback para `index.html`).

## Licença

Consulte o arquivo `LICENSE` na raiz do repositório.

