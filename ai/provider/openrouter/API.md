# Referência Completa de API — `github.com/promovaweb/go-sdk/ai/provider/openrouter`

> Gerado automaticamente via AST por `gosdk apidoc --write`. Não edite manualmente.

- Voltar para o guia do módulo: [README.md](./README.md)
- Resumo: 1 pacote(s), 6 tipo(s), 2 função(ões), 8 método(s), 2 constante(s), 2 variável(is)

## Pacote `openrouter`

```go
import "github.com/promovaweb/go-sdk/ai/provider/openrouter"
```

Package openrouter implementa um provedor de IA para a API OpenRouter
(https://openrouter.ai/api/v1), satisfazendo ai.Provider, ai.StreamProvider
e ai.Embedder utilizando exclusivamente a biblioteca padrao do Go.

### Constantes

- `DefaultBaseURL` = `"https://openrouter.ai/api/v1"`: DefaultBaseURL e a URL base padrao da API v1 do OpenRouter.
- `ProviderName` = `"openrouter"`: ProviderName e o identificador canonico do provedor OpenRouter.

### Variáveis e Erros

- `ErrMissingAPIKey`: Erros sentinela do pacote openrouter.
- `ErrMissingModel`: Erros sentinela do pacote openrouter.

### Tipos

#### `type APIError` (struct)

```go
type APIError struct {
	StatusCode int
	Code       string
	Type       string
	Message    string
	Err        error
	secrets    []ai.Secret
}
```

APIError representa um erro retornado pela API OpenRouter ou pela camada HTTP,
com redacao automatica da APIKey e padroes comuns de segredos.

**Campos:**

- `StatusCode` (`int`)
- `Code` (`string`)
- `Type` (`string`)
- `Message` (`string`)
- `Err` (`error`)

**Métodos:**

```go
func (e *APIError) Error() string
```

- **Retornos:** `string`

Error retorna uma representacao textual segura do erro, sem vazar credenciais.

```go
func (e *APIError) IsRetryable() bool
```

- **Retornos:** `bool`

IsRetryable informa se o erro e elegivel para nova tentativa.

```go
func (e *APIError) Unwrap() error
```

- **Retornos:** `error`

Unwrap retorna o erro subjacente para compatibilidade com errors.Is e errors.As.

#### `type Client` (struct)

```go
type Client struct {
	apiKey         ai.Secret
	baseURL        string
	defaultModel   string
	siteURL        string
	appTitle       string
	fallbackModels []string
	httpClient     *http.Client
}
```

Client e o cliente HTTP seguro para uso concorrente da API OpenRouter.

**Construtores:**

```go
func New(cfg Config, opts ...Option) (*Client, error)
```

- **Parâmetros:** `cfg Config`, `opts ...Option`
- **Retornos:** `*Client`, `error`

New cria um novo Client OpenRouter validando a configuracao informada.

**Métodos:**

```go
func (c *Client) Chat(ctx context.Context, req ai.ChatRequest) (ai.ChatResponse, error)
```

- **Parâmetros:** `ctx context.Context`, `req ai.ChatRequest`
- **Retornos:** `ai.ChatResponse`, `error`

Chat executa uma chamada sincrona de chat completion em /chat/completions.

```go
func (c *Client) Embed(ctx context.Context, req ai.EmbedRequest) (ai.EmbedResponse, error)
```

- **Parâmetros:** `ctx context.Context`, `req ai.EmbedRequest`
- **Retornos:** `ai.EmbedResponse`, `error`

Embed gera vetores de embedding usando o endpoint /embeddings.

```go
func (c *Client) ListModels(ctx context.Context) ([]ModelInfo, error)
```

- **Parâmetros:** `ctx context.Context`
- **Retornos:** `[]ModelInfo`, `error`

ListModels consulta GET /models para listar os modelos disponiveis no OpenRouter.

```go
func (c *Client) Name() string
```

- **Retornos:** `string`

Name retorna o nome do provedor ("openrouter").

```go
func (c *Client) Stream(ctx context.Context, req ai.ChatRequest) (<-chan ai.StreamChunk, error)
```

- **Parâmetros:** `ctx context.Context`, `req ai.ChatRequest`
- **Retornos:** `<-chan ai.StreamChunk`, `error`

Stream executa uma chamada de chat completion em streaming SSE em /chat/completions.

#### `type Config` (struct)

```go
type Config struct {
	// APIKey e a chave de autenticacao do OpenRouter (obrigatoria).
	APIKey string
	// BaseURL sobrescreve a URL base da API (padrao: https://openrouter.ai/api/v1).
	BaseURL string
	// DefaultModel define o modelo padrao quando a requisicao nao informa Model.
	DefaultModel string
	// SiteURL e enviado no header HTTP-Referer quando preenchido.
	SiteURL string
	// AppTitle e enviado no header X-Title quando preenchido.
	AppTitle string
	// FallbackModels define a lista de modelos de fallback enviada no campo
	// "models" das requisicoes de chat quando preenchida.
	FallbackModels []string
}
```

Config define os parametros de configuracao do cliente OpenRouter.

**Campos:**

- `APIKey` (`string`): APIKey e a chave de autenticacao do OpenRouter (obrigatoria).
- `BaseURL` (`string`): BaseURL sobrescreve a URL base da API (padrao: https://openrouter.ai/api/v1).
- `DefaultModel` (`string`): DefaultModel define o modelo padrao quando a requisicao nao informa Model.
- `SiteURL` (`string`): SiteURL e enviado no header HTTP-Referer quando preenchido.
- `AppTitle` (`string`): AppTitle e enviado no header X-Title quando preenchido.
- `FallbackModels` (`[]string`): FallbackModels define a lista de modelos de fallback enviada no campo

#### `type ModelInfo` (struct)

```go
type ModelInfo struct {
	ID            string       `json:"id"`
	Name          string       `json:"name,omitempty"`
	Description   string       `json:"description,omitempty"`
	ContextLength int          `json:"context_length,omitempty"`
	Pricing       ModelPricing `json:"pricing,omitempty"`
}
```

ModelInfo descreve um modelo retornado por GET /models do OpenRouter.

**Campos:**

- `ID` (`string`) — tag ``json:"id"``
- `Name` (`string`) — tag ``json:"name,omitempty"``
- `Description` (`string`) — tag ``json:"description,omitempty"``
- `ContextLength` (`int`) — tag ``json:"context_length,omitempty"``
- `Pricing` (`ModelPricing`) — tag ``json:"pricing,omitempty"``

#### `type ModelPricing` (struct)

```go
type ModelPricing struct {
	Prompt     string `json:"prompt,omitempty"`
	Completion string `json:"completion,omitempty"`
	Request    string `json:"request,omitempty"`
	Image      string `json:"image,omitempty"`
}
```

ModelPricing descreve precos informados pelo catalogo /models do OpenRouter.

**Campos:**

- `Prompt` (`string`) — tag ``json:"prompt,omitempty"``
- `Completion` (`string`) — tag ``json:"completion,omitempty"``
- `Request` (`string`) — tag ``json:"request,omitempty"``
- `Image` (`string`) — tag ``json:"image,omitempty"``

#### `type Option` (named)

```go
type Option func(*Client)
```

Option configura opcoes adicionais do Client.

**Construtores:**

```go
func WithHTTPClient(hc *http.Client) Option
```

- **Parâmetros:** `hc *http.Client`
- **Retornos:** `Option`

WithHTTPClient define um *http.Client customizado para o cliente OpenRouter.

