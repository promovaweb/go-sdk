# Referência Completa de API — `github.com/promovaweb/go-sdk/runtime/server`

> Gerado automaticamente via AST por `gosdk apidoc --write`. Não edite manualmente.

- Voltar para o guia do módulo: [README.md](./README.md)
- Resumo: 1 pacote(s), 17 tipo(s), 12 função(ões), 13 método(s), 9 constante(s), 2 variável(is)

## Pacote `server`

```go
import "github.com/promovaweb/go-sdk/runtime/server"
```

Package server provides a configurable HTTP server built directly on top of
github.com/promovaweb/go-sdk/runtime/mcp, github.com/promovaweb/go-sdk/core/identity, and
github.com/promovaweb/go-sdk/tenant.

It serves:
  - /healthz and /api/v1/status for healthchecks and runtime status
  - /api/v1/tools and POST /api/v1/tools/{name} via in-process MCP Catalog/CallTool
  - /api/v1/mcp for the full MCP catalog snapshot
  - /api/v1/openapi.json generated directly from the MCP catalog
  - /mcp and OAuth 2.1 endpoints mounted directly from go-sdk/mcp/httpserver
  - an optional embedded SPA served from fs.FS without interfering with backend paths

### Constantes

- `CSP` = `"default-src 'self'; script-src 'self'; style-src 'self' 'unsafe-inline'; img-src 'self' data: https:; font-src 'self' data:; connect-src 'self'; frame-ancestors 'none'; base-uri 'self'; form-action 'self'; object-src 'none'"`: CSP is the default Content Security Policy applied to every response.
- `DefaultHost` = `"127.0.0.1"`: DefaultHost is the default loopback bind address.
- `DefaultIdleTimeout` = `120 * time.Second`: DefaultIdleTimeout is the default HTTP server idle timeout.
- `DefaultPort` = `8080`: DefaultPort is the default TCP port when none is configured.
- `DefaultReadHeaderTimeout` = `10 * time.Second`: DefaultReadHeaderTimeout is the default HTTP server read header timeout.
- `DefaultReadTimeout` = `30 * time.Second`: DefaultReadTimeout is the default HTTP server read timeout.
- `DefaultWriteTimeout` = `60 * time.Second`: DefaultWriteTimeout is the default HTTP server write timeout.
- `ImmutableCacheControl` = `"public, max-age=31536000, immutable"`: ImmutableCacheControl is the Cache-Control header applied to hashed /assets/* files.
- `MaxRequestBodyBytes` (`int64`) = `1 << 20`: MaxRequestBodyBytes is the default maximum HTTP request body size (1 MiB).

### Variáveis e Erros

- `ErrAlreadyStarted`: ErrAlreadyStarted is returned when Start is called on a Server that is already running.
- `SecurityHeaders`: SecurityHeaders are added to every response that does not already define them.

### Funções

```go
func ApplySecurityHeaders(h http.Header)
```

- **Parâmetros:** `h http.Header`

ApplySecurityHeaders adds SecurityHeaders to h without overriding existing headers.

```go
func CSPWithInlineScripts(htmlDoc string) string
```

- **Parâmetros:** `htmlDoc string`
- **Retornos:** `string`

CSPWithInlineScripts computes the page CSP by adding 'sha256-...' hashes
for every inline <script> block in htmlDoc.

```go
func ContentTypeOf(p string) string
```

- **Parâmetros:** `p string`
- **Retornos:** `string`

ContentTypeOf returns the Content-Type header for a file path.

```go
func LocalBaseURL(host string, port int) string
```

- **Parâmetros:** `host string`, `port int`
- **Retornos:** `string`

LocalBaseURL computes the local fallback base URL for a host and port.

```go
func OpenAPIDocument(info OpenAPIInfo, publicURL string, catalog sdkmcp.Catalog) map[string]any
```

- **Parâmetros:** `info OpenAPIInfo`, `publicURL string`, `catalog sdkmcp.Catalog`
- **Retornos:** `map[string]any`

OpenAPIDocument builds an OpenAPI 3.1 document describing the /api/v1
endpoints and every tool registered in catalog.

```go
func WriteError(w http.ResponseWriter, err error)
```

- **Parâmetros:** `w http.ResponseWriter`, `err error`

WriteError converts an error into an APIErrorBody HTTP response.

```go
func WriteJSON(w http.ResponseWriter, status int, data any, headers ...map[string]string)
```

- **Parâmetros:** `w http.ResponseWriter`, `status int`, `data any`, `headers ...map[string]string`

WriteJSON writes a JSON response with Cache-Control: no-store.

```go
func WriteNoContent(w http.ResponseWriter, headers ...map[string]string)
```

- **Parâmetros:** `w http.ResponseWriter`, `headers ...map[string]string`

WriteNoContent writes a 204 No Content response with optional headers.

### Tipos

#### `type APIErrorBody` (struct)

```go
type APIErrorBody struct {
	Error APIErrorDetail `json:"error"`
}
```

APIErrorBody is the standard error envelope returned by non-2xx API responses.

**Campos:**

- `Error` (`APIErrorDetail`) — tag ``json:"error"``

#### `type APIErrorDetail` (struct)

```go
type APIErrorDetail struct {
	Code    string            `json:"code"`
	Message string            `json:"message"`
	Issues  []ValidationIssue `json:"issues,omitempty"`
}
```

APIErrorDetail is the inner error object of APIErrorBody.

**Campos:**

- `Code` (`string`) — tag ``json:"code"``
- `Message` (`string`) — tag ``json:"message"``
- `Issues` (`[]ValidationIssue`) — tag ``json:"issues,omitempty"``

#### `type Authenticator` (named)

```go
type Authenticator func(r *http.Request) (identity.Actor, error)
```

Authenticator resolves an identity.Actor from an incoming HTTP request.
Returning an error causes protected API endpoints to respond with 401 Unauthorized.

#### `type CatalogCounts` (struct)

```go
type CatalogCounts struct {
	Tools             int `json:"tools"`
	Resources         int `json:"resources"`
	ResourceTemplates int `json:"resource_templates"`
	Prompts           int `json:"prompts"`
}
```

CatalogCounts summarizes the active MCP catalog entries.

**Campos:**

- `Tools` (`int`) — tag ``json:"tools"``
- `Resources` (`int`) — tag ``json:"resources"``
- `ResourceTemplates` (`int`) — tag ``json:"resource_templates"``
- `Prompts` (`int`) — tag ``json:"prompts"``

#### `type Config` (struct)

```go
type Config struct {
	// Name is the service name advertised in /healthz, /api/v1/status, and OpenAPI.
	// When empty and MCPServer is set, it falls back to the MCP server branding name.
	Name string
	// Version is the service version advertised in /healthz, /api/v1/status, and OpenAPI.
	// When empty and MCPServer is set, it falls back to the MCP server branding version.
	Version string
	// Description is the service description included in OpenAPI and /api/v1/status.
	Description string

	// Host is the listen host used by Start (default "127.0.0.1").
	Host string
	// Port is the listen port used by Start. Use 0 for an ephemeral port.
	// When Port is negative, New returns an error.
	Port int
	// PublicURL is the externally reachable base URL without a trailing slash.
	// When empty, it defaults to LocalBaseURL(Host, Port).
	PublicURL string
	// AllowedOrigins lists additional browser origins allowed for CORS on /api/v1.
	AllowedOrigins []string
	// Modes restricts which HTTP surfaces are mounted (ModeAPI, ModeWeb, ModeMCP, ModeAll).
	// When empty, all surfaces are enabled (ModeAll).
	Modes []Mode

	// MCPServer is the underlying go-sdk/mcp Server used for /api/v1/tools,
	// /api/v1/tools/{name}, /api/v1/mcp, and /api/v1/openapi.json.
	MCPServer *sdkmcp.Server
	// MCPHandler optionally mounts a pre-configured go-sdk/mcp/httpserver.Handler
	// (including /mcp and OAuth 2.1 routes) directly onto the server router.
	MCPHandler *httpserver.Handler
	// MCPHTTPConfig optionally builds and mounts a go-sdk/mcp/httpserver.Handler
	// from MCPServer when MCPHandler is nil.
	MCPHTTPConfig *httpserver.Config

	// WebFS optionally provides an embedded SPA filesystem containing index.html.
	// Non-backend GET/HEAD requests serve static assets or fall back to index.html.
	WebFS fs.FS

	// Authenticator optionally authenticates requests to /api/v1 routes and
	// attaches the resolved identity.Actor to the request context.
	Authenticator Authenticator
	// RequireAuth rejects unauthenticated requests to protected /api/v1 routes
	// (/api/v1/tools, /api/v1/tools/{name}, /api/v1/mcp) with 401 Unauthorized.
	// When Authenticator is set, authentication is always enforced on those routes.
	RequireAuth bool

	// TenantExtractor optionally extracts and validates a tenant ID from incoming
	// /api/v1 requests and attaches it via tenant.WithTenant.
	TenantExtractor tenant.Extractor
	// RequireTenant enforces fail-closed tenant presence on protected /api/v1
	// routes (/api/v1/tools, /api/v1/tools/{name}, /api/v1/mcp), returning 400
	// when no valid tenant is present in the request or context.
	RequireTenant bool

	// Middleware wraps the entire Server handler in order (first is outermost).
	Middleware []func(http.Handler) http.Handler
	// StatusProvider optionally enriches GET /api/v1/status with custom fields.
	StatusProvider StatusProvider
	// CustomRoutes optionally registers additional routes on the internal ServeMux
	// before the SPA fallback.
	CustomRoutes func(mux *http.ServeMux)

	// MaxBodyBytes caps incoming request body size (default MaxRequestBodyBytes = 1 MiB).
	MaxBodyBytes int64
	// Log receives single-line access logs when non-nil.
	Log io.Writer
	// ReadHeaderTimeout overrides the default HTTP server ReadHeaderTimeout.
	ReadHeaderTimeout time.Duration
	// ReadTimeout overrides the default HTTP server ReadTimeout.
	ReadTimeout time.Duration
	// WriteTimeout overrides the default HTTP server WriteTimeout.
	WriteTimeout time.Duration
	// IdleTimeout overrides the default HTTP server IdleTimeout.
	IdleTimeout time.Duration
	// Now overrides the UTC clock for deterministic tests.
	Now func() time.Time
}
```

Config configures a Server instance.

**Campos:**

- `Name` (`string`): Name is the service name advertised in /healthz, /api/v1/status, and OpenAPI.
- `Version` (`string`): Version is the service version advertised in /healthz, /api/v1/status, and OpenAPI.
- `Description` (`string`): Description is the service description included in OpenAPI and /api/v1/status.
- `Host` (`string`): Host is the listen host used by Start (default "127.0.0.1").
- `Port` (`int`): Port is the listen port used by Start. Use 0 for an ephemeral port.
- `PublicURL` (`string`): PublicURL is the externally reachable base URL without a trailing slash.
- `AllowedOrigins` (`[]string`): AllowedOrigins lists additional browser origins allowed for CORS on /api/v1.
- `Modes` (`[]Mode`): Modes restricts which HTTP surfaces are mounted (ModeAPI, ModeWeb, ModeMCP, ModeAll).
- `MCPServer` (`*sdkmcp.Server`): MCPServer is the underlying go-sdk/mcp Server used for /api/v1/tools,
- `MCPHandler` (`*httpserver.Handler`): MCPHandler optionally mounts a pre-configured go-sdk/mcp/httpserver.Handler
- `MCPHTTPConfig` (`*httpserver.Config`): MCPHTTPConfig optionally builds and mounts a go-sdk/mcp/httpserver.Handler
- `WebFS` (`fs.FS`): WebFS optionally provides an embedded SPA filesystem containing index.html.
- `Authenticator` (`Authenticator`): Authenticator optionally authenticates requests to /api/v1 routes and
- `RequireAuth` (`bool`): RequireAuth rejects unauthenticated requests to protected /api/v1 routes
- `TenantExtractor` (`tenant.Extractor`): TenantExtractor optionally extracts and validates a tenant ID from incoming
- `RequireTenant` (`bool`): RequireTenant enforces fail-closed tenant presence on protected /api/v1
- `Middleware` (`[]func(http.Handler) http.Handler`): Middleware wraps the entire Server handler in order (first is outermost).
- `StatusProvider` (`StatusProvider`): StatusProvider optionally enriches GET /api/v1/status with custom fields.
- `CustomRoutes` (`func(mux *http.ServeMux)`): CustomRoutes optionally registers additional routes on the internal ServeMux
- `MaxBodyBytes` (`int64`): MaxBodyBytes caps incoming request body size (default MaxRequestBodyBytes = 1 MiB).
- `Log` (`io.Writer`): Log receives single-line access logs when non-nil.
- `ReadHeaderTimeout` (`time.Duration`): ReadHeaderTimeout overrides the default HTTP server ReadHeaderTimeout.
- `ReadTimeout` (`time.Duration`): ReadTimeout overrides the default HTTP server ReadTimeout.
- `WriteTimeout` (`time.Duration`): WriteTimeout overrides the default HTTP server WriteTimeout.
- `IdleTimeout` (`time.Duration`): IdleTimeout overrides the default HTTP server IdleTimeout.
- `Now` (`func() time.Time`): Now overrides the UTC clock for deterministic tests.

#### `type EmbeddedFile` (struct)

```go
type EmbeddedFile struct {
	Path        string
	ContentType string
	Raw         []byte
	Gzip        []byte
	ETag        string
}
```

EmbeddedFile is one preloaded file from an embedded SPA fs.FS.

**Campos:**

- `Path` (`string`)
- `ContentType` (`string`)
- `Raw` (`[]byte`)
- `Gzip` (`[]byte`)
- `ETag` (`string`)

#### `type HTTPError` (struct)

```go
type HTTPError struct {
	Status  int
	Code    string
	Message string
	Issues  []ValidationIssue
	Headers map[string]string
}
```

HTTPError is a structured route error rendered as APIErrorBody.

**Campos:**

- `Status` (`int`)
- `Code` (`string`)
- `Message` (`string`)
- `Issues` (`[]ValidationIssue`)
- `Headers` (`map[string]string`)

**Métodos:**

```go
func (e *HTTPError) Error() string
```

- **Retornos:** `string`

Error implements the error interface.

#### `type HealthResponse` (struct)

```go
type HealthResponse struct {
	OK      bool   `json:"ok"`
	Status  string `json:"status"`
	Name    string `json:"name"`
	Version string `json:"version"`
	Modes   []Mode `json:"modes"`
}
```

HealthResponse is returned by GET /healthz.

**Campos:**

- `OK` (`bool`) — tag ``json:"ok"``
- `Status` (`string`) — tag ``json:"status"``
- `Name` (`string`) — tag ``json:"name"``
- `Version` (`string`) — tag ``json:"version"``
- `Modes` (`[]Mode`) — tag ``json:"modes"``

#### `type Mode` (named)

```go
type Mode string
```

Mode selects which HTTP surfaces a Server exposes.

**Construtores:**

```go
func ParseModes(raw string) ([]Mode, error)
```

- **Parâmetros:** `raw string`
- **Retornos:** `[]Mode`, `error`

ParseModes parses a comma-separated list of server modes (for example,
"api,mcp", "web", or "all"). Empty or unknown modes return an error.

#### `type OpenAPIInfo` (struct)

```go
type OpenAPIInfo struct {
	Title       string
	Version     string
	Description string
}
```

OpenAPIInfo holds the info block metadata for the generated OpenAPI 3.1 document.

**Campos:**

- `Title` (`string`)
- `Version` (`string`)
- `Description` (`string`)

#### `type Option` (named)

```go
type Option func(*Config)
```

Option customizes a Config passed to New.

**Construtores:**

```go
func WithModes(modes ...Mode) Option
```

- **Parâmetros:** `modes ...Mode`
- **Retornos:** `Option`

WithModes configures which HTTP surfaces the Server exposes.
When no modes are provided, New defaults to ModeAll.

#### `type SPA` (struct)

```go
type SPA struct {
	Files    map[string]*EmbeddedFile
	Index    *EmbeddedFile
	IndexCSP string
}
```

SPA serves a Single Page Application from an fs.FS with gzip compression,
ETag conditional requests, immutable caching for /assets/*, and fallback to
index.html for client-side routes.

**Campos:**

- `Files` (`map[string]*EmbeddedFile`)
- `Index` (`*EmbeddedFile`)
- `IndexCSP` (`string`)

**Construtores:**

```go
func NewSPA(fsys fs.FS) (*SPA, error)
```

- **Parâmetros:** `fsys fs.FS`
- **Retornos:** `*SPA`, `error`

NewSPA preloads all files from fsys into an SPA handler.
It returns (nil, nil) when fsys is nil or does not contain index.html.

**Métodos:**

```go
func (spa *SPA) ServeAsset(w http.ResponseWriter, r *http.Request) bool
```

- **Parâmetros:** `w http.ResponseWriter`, `r *http.Request`
- **Retornos:** `bool`

ServeAsset answers a GET or HEAD request for a known embedded file.
Missing /assets/* paths return 404 (never index.html). Unknown non-asset
paths return false so the caller can fall back to ServeIndex.

```go
func (spa *SPA) ServeHTTP(w http.ResponseWriter, r *http.Request)
```

- **Parâmetros:** `w http.ResponseWriter`, `r *http.Request`

ServeHTTP serves static assets and falls back to index.html for GET/HEAD requests.

```go
func (spa *SPA) ServeIndex(w http.ResponseWriter, r *http.Request)
```

- **Parâmetros:** `w http.ResponseWriter`, `r *http.Request`

ServeIndex serves index.html with Cache-Control: no-store and the computed CSP.

#### `type Server` (struct)

```go
type Server struct {
	name        string
	version     string
	description string

	mu              sync.RWMutex
	host            string
	port            int
	publicURL       string
	publicURLCustom bool
	addr            string
	started         bool
	httpSrv         *http.Server
	done            chan error

	mcpServer       *sdkmcp.Server
	mcpHandler      *httpserver.Handler
	mcpPath         string
	spa             *SPA
	modes           map[Mode]bool
	activeModes     []Mode
	authenticator   Authenticator
	requireAuth     bool
	tenantExtractor tenant.Extractor
	requireTenant   bool
	statusProvider  StatusProvider
	allowedOrigins  map[string]bool
	maxBodyBytes    int64
	logWriter       io.Writer
	startedAt       string
	now             func() time.Time

	readHeaderTimeout time.Duration
	readTimeout       time.Duration
	writeTimeout      time.Duration
	idleTimeout       time.Duration

	handler http.Handler
}
```

Server is a configurable HTTP server exposing /healthz, /api/v1, OpenAPI 3.1,
an optional go-sdk/mcp/httpserver handler (/mcp + OAuth 2.1), and an optional
embedded SPA filesystem.

**Construtores:**

```go
func New(cfg Config, opts ...Option) (*Server, error)
```

- **Parâmetros:** `cfg Config`, `opts ...Option`
- **Retornos:** `*Server`, `error`

New validates cfg, applies any optional Option modifiers, and constructs a
Server ready to serve via Handler() or Start().

**Métodos:**

```go
func (s *Server) Addr() string
```

- **Retornos:** `string`

Addr returns the bound TCP address after Start, or the configured host:port
before Start.

```go
func (s *Server) Catalog() sdkmcp.Catalog
```

- **Retornos:** `sdkmcp.Catalog`

Catalog returns a snapshot of the attached MCP server's catalog, or an empty
Catalog when no MCPServer is configured.

```go
func (s *Server) Handler() http.Handler
```

- **Retornos:** `http.Handler`

Handler returns the root http.Handler suitable for use with httptest or an
external HTTP server.

```go
func (s *Server) HasMode(m Mode) bool
```

- **Parâmetros:** `m Mode`
- **Retornos:** `bool`

HasMode reports whether the given surface mode is enabled on this Server.

```go
func (s *Server) MCPPath() string
```

- **Retornos:** `string`

MCPPath returns the mounted MCP endpoint path (e.g. "/mcp"), or "" if no
MCP HTTP handler is mounted.

```go
func (s *Server) Modes() []Mode
```

- **Retornos:** `[]Mode`

Modes returns a copy of the active surface modes enabled on this Server.

```go
func (s *Server) PublicURL() string
```

- **Retornos:** `string`

PublicURL returns the active public base URL without a trailing slash.

```go
func (s *Server) Shutdown(ctx context.Context) error
```

- **Parâmetros:** `ctx context.Context`
- **Retornos:** `error`

Shutdown gracefully stops a running Server and waits for the HTTP serve loop
to terminate. Calling Shutdown on a server that has not been started is a no-op.

```go
func (s *Server) Start(ctx context.Context) error
```

- **Parâmetros:** `ctx context.Context`
- **Retornos:** `error`

Start binds the configured TCP address and begins serving HTTP requests in a
background goroutine. If ctx is canceled, the server shuts down gracefully.

#### `type StatusProvider` (named)

```go
type StatusProvider func(ctx context.Context) (any, error)
```

StatusProvider supplies optional application-specific status data for GET /api/v1/status.

#### `type StatusResponse` (struct)

```go
type StatusResponse struct {
	OK          bool          `json:"ok"`
	Name        string        `json:"name"`
	Version     string        `json:"version"`
	Description string        `json:"description,omitempty"`
	PublicURL   string        `json:"public_url"`
	MCPPath     string        `json:"mcp_path,omitempty"`
	MCPMounted  bool          `json:"mcp_mounted"`
	SPAMounted  bool          `json:"spa_mounted"`
	StartedAt   string        `json:"started_at"`
	Counts      CatalogCounts `json:"counts"`
	Extra       any           `json:"extra,omitempty"`
}
```

StatusResponse is returned by GET /api/v1/status.

**Campos:**

- `OK` (`bool`) — tag ``json:"ok"``
- `Name` (`string`) — tag ``json:"name"``
- `Version` (`string`) — tag ``json:"version"``
- `Description` (`string`) — tag ``json:"description,omitempty"``
- `PublicURL` (`string`) — tag ``json:"public_url"``
- `MCPPath` (`string`) — tag ``json:"mcp_path,omitempty"``
- `MCPMounted` (`bool`) — tag ``json:"mcp_mounted"``
- `SPAMounted` (`bool`) — tag ``json:"spa_mounted"``
- `StartedAt` (`string`) — tag ``json:"started_at"``
- `Counts` (`CatalogCounts`) — tag ``json:"counts"``
- `Extra` (`any`) — tag ``json:"extra,omitempty"``

#### `type ToolCallResponse` (struct)

```go
type ToolCallResponse struct {
	IsError bool   `json:"is_error"`
	Text    string `json:"text"`
	Data    any    `json:"data,omitempty"`
}
```

ToolCallResponse is returned by POST /api/v1/tools/{name}.

**Campos:**

- `IsError` (`bool`) — tag ``json:"is_error"``
- `Text` (`string`) — tag ``json:"text"``
- `Data` (`any`) — tag ``json:"data,omitempty"``

#### `type ValidationIssue` (struct)

```go
type ValidationIssue struct {
	Path    string `json:"path"`
	Message string `json:"message"`
}
```

ValidationIssue describes a single invalid field in a request body.

**Campos:**

- `Path` (`string`) — tag ``json:"path"``
- `Message` (`string`) — tag ``json:"message"``

