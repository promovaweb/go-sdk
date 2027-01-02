# Referência Completa de API — `github.com/promovaweb/go-sdk/infra/pdf/renderer/browserless`

> Gerado automaticamente via AST por `gosdk apidoc --write`. Não edite manualmente.

- Voltar para o guia do módulo: [README.md](./README.md)
- Resumo: 1 pacote(s), 3 tipo(s), 1 função(ões), 5 método(s), 1 constante(s), 0 variável(is)

## Pacote `browserless`

```go
import "github.com/promovaweb/go-sdk/infra/pdf/renderer/browserless"
```

Package browserless implements the pdf.Renderer interface over the
Browserless REST API (/pdf, /screenshot, and /content) using only the Go
standard library.

Authentication tokens are automatically redacted from APIError values,
endpoint strings, and transport errors so secrets never leak into logs.

### Constantes

- `DefaultTimeout` = `60 * time.Second`: DefaultTimeout is the default HTTP request timeout when Config.Timeout is zero.

### Tipos

#### `type APIError` (struct)

```go
type APIError struct {
	StatusCode int
	Endpoint   string
	Body       string
}
```

APIError represents a non-2xx response returned by the Browserless API.
Any occurrence of the configured API token is automatically redacted from
Endpoint, Body, and Error().

**Campos:**

- `StatusCode` (`int`)
- `Endpoint` (`string`)
- `Body` (`string`)

**Métodos:**

```go
func (e *APIError) Error() string
```

- **Retornos:** `string`

Error implements the error interface.

```go
func (e *APIError) Unwrap() error
```

- **Retornos:** `error`

Unwrap allows errors.Is(err, pdf.ErrRenderFailed) to match APIError.

#### `type Config` (struct)

```go
type Config struct {
	// Endpoint is the base URL of the Browserless instance
	// (e.g. "http://localhost:3000" or "https://chrome.browserless.io").
	Endpoint string

	// Token is the optional Browserless API token sent via the ?token= query parameter.
	// It is automatically redacted from all returned errors.
	Token string

	// HTTPClient is an optional custom HTTP client. When nil, a default client
	// configured with Timeout is created.
	HTTPClient *http.Client

	// Timeout is the maximum duration for each render request.
	// Defaults to DefaultTimeout (60s) when zero or negative.
	Timeout time.Duration
}
```

Config configures the Browserless REST API renderer.

**Campos:**

- `Endpoint` (`string`): Endpoint is the base URL of the Browserless instance
- `Token` (`string`): Token is the optional Browserless API token sent via the ?token= query parameter.
- `HTTPClient` (`*http.Client`): HTTPClient is an optional custom HTTP client. When nil, a default client
- `Timeout` (`time.Duration`): Timeout is the maximum duration for each render request.

#### `type Renderer` (struct)

```go
type Renderer struct {
	endpoint string
	token    string
	client   *http.Client
	timeout  time.Duration
}
```

Renderer implements pdf.Renderer over the Browserless REST API.
It is safe for concurrent use by multiple goroutines.

**Construtores:**

```go
func New(cfg Config) (*Renderer, error)
```

- **Parâmetros:** `cfg Config`
- **Retornos:** `*Renderer`, `error`

New creates a new Browserless Renderer from the provided Config.

**Métodos:**

```go
func (r *Renderer) FetchContent(ctx context.Context, targetURL, waitUntil string) (string, error)
```

- **Parâmetros:** `ctx context.Context`, `targetURL string`, `waitUntil string`
- **Retornos:** `string`, `error`

FetchContent retrieves the fully rendered HTML of a target URL (including SPAs)
using POST {Endpoint}/content.

```go
func (r *Renderer) RenderPDF(ctx context.Context, input pdf.HTMLInput, opts pdf.PDFOptions) ([]byte, error)
```

- **Parâmetros:** `ctx context.Context`, `input pdf.HTMLInput`, `opts pdf.PDFOptions`
- **Retornos:** `[]byte`, `error`

RenderPDF converts HTMLInput into PDF bytes using POST {Endpoint}/pdf.

```go
func (r *Renderer) RenderScreenshot(ctx context.Context, input pdf.HTMLInput, opts pdf.ScreenshotOptions) ([]byte, error)
```

- **Parâmetros:** `ctx context.Context`, `input pdf.HTMLInput`, `opts pdf.ScreenshotOptions`
- **Retornos:** `[]byte`, `error`

RenderScreenshot captures a screenshot of HTMLInput using POST {Endpoint}/screenshot.

