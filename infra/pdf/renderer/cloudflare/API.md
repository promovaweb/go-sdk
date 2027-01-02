# Referência Completa de API — `github.com/promovaweb/go-sdk/infra/pdf/renderer/cloudflare`

> Gerado automaticamente via AST por `gosdk apidoc --write`. Não edite manualmente.

- Voltar para o guia do módulo: [README.md](./README.md)
- Resumo: 1 pacote(s), 3 tipo(s), 1 função(ões), 4 método(s), 2 constante(s), 2 variável(is)

## Pacote `cloudflare`

```go
import "github.com/promovaweb/go-sdk/infra/pdf/renderer/cloudflare"
```

Package cloudflare implementa pdf.Renderer sobre a Cloudflare Browser
Rendering REST API, utilizando exclusivamente a biblioteca padrão do Go.

### Constantes

- `DefaultBaseURL` = `"https://api.cloudflare.com/client/v4"`: DefaultBaseURL é a URL base padrão da API REST da Cloudflare.
- `DefaultTimeout` = `60 * time.Second`: DefaultTimeout é o tempo limite padrão para requisições de renderização.

### Variáveis e Erros

- `ErrMissingAPIToken`: Erros sentinela de configuração do driver Cloudflare Browser Rendering.
- `ErrMissingAccountID`: Erros sentinela de configuração do driver Cloudflare Browser Rendering.

### Tipos

#### `type APIError` (struct)

```go
type APIError struct {
	StatusCode int
	Message    string
	Code       int
}
```

APIError representa um erro retornado pela API da Cloudflare com redação
automática de credenciais sensíveis.

**Campos:**

- `StatusCode` (`int`)
- `Message` (`string`)
- `Code` (`int`)

**Métodos:**

```go
func (e *APIError) Error() string
```

- **Retornos:** `string`

Error implementa a interface error.

```go
func (e *APIError) Unwrap() error
```

- **Retornos:** `error`

Unwrap permite a verificação com errors.Is(err, pdf.ErrRenderFailed).

#### `type Config` (struct)

```go
type Config struct {
	AccountID  string
	APIToken   string
	BaseURL    string
	HTTPClient *http.Client
	Timeout    time.Duration
}
```

Config define as configurações do cliente Cloudflare Browser Rendering.

**Campos:**

- `AccountID` (`string`)
- `APIToken` (`string`)
- `BaseURL` (`string`)
- `HTTPClient` (`*http.Client`)
- `Timeout` (`time.Duration`)

#### `type Renderer` (struct)

```go
type Renderer struct {
	accountID  string
	apiToken   string
	baseURL    string
	httpClient *http.Client
}
```

Renderer implementa pdf.Renderer usando a Cloudflare Browser Rendering REST API.

**Construtores:**

```go
func New(cfg Config) (*Renderer, error)
```

- **Parâmetros:** `cfg Config`
- **Retornos:** `*Renderer`, `error`

New cria uma nova instância de Renderer validando AccountID e APIToken.

**Métodos:**

```go
func (r *Renderer) RenderPDF(ctx context.Context, input pdf.HTMLInput, opts pdf.PDFOptions) ([]byte, error)
```

- **Parâmetros:** `ctx context.Context`, `input pdf.HTMLInput`, `opts pdf.PDFOptions`
- **Retornos:** `[]byte`, `error`

RenderPDF renderiza HTML ou URL em PDF via Cloudflare Browser Rendering.

```go
func (r *Renderer) RenderScreenshot(ctx context.Context, input pdf.HTMLInput, opts pdf.ScreenshotOptions) ([]byte, error)
```

- **Parâmetros:** `ctx context.Context`, `input pdf.HTMLInput`, `opts pdf.ScreenshotOptions`
- **Retornos:** `[]byte`, `error`

RenderScreenshot renderiza HTML ou URL em imagem via Cloudflare Browser Rendering.

