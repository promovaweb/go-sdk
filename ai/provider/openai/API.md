# Referência Completa de API — `github.com/promovaweb/go-sdk/ai/provider/openai`

> Gerado automaticamente via AST por `gosdk apidoc --write`. Não edite manualmente.

- Voltar para o guia do módulo: [README.md](./README.md)
- Resumo: 1 pacote(s), 4 tipo(s), 2 função(ões), 7 método(s), 2 constante(s), 3 variável(is)

## Pacote `openai`

```go
import "github.com/promovaweb/go-sdk/ai/provider/openai"
```

Package openai implementa o provedor OpenAI para a camada de IA do go-sdk,
suportando chat completions, tool calls, structured outputs (response_format),
streaming SSE e embeddings usando exclusivamente a biblioteca padrao do Go.

### Constantes

- `DefaultBaseURL` = `"https://api.openai.com/v1"`: DefaultBaseURL e o endpoint base padrao da API OpenAI.
- `ProviderName` = `"openai"`: ProviderName identifica este provedor no ai.Router e nas respostas.

### Variáveis e Erros

- `ErrEmptyInputs`: Erros sentinela de configuracao e validacao do provedor OpenAI.
- `ErrMissingAPIKey`: Erros sentinela de configuracao e validacao do provedor OpenAI.
- `ErrMissingModel`: Erros sentinela de configuracao e validacao do provedor OpenAI.

### Tipos

#### `type APIError` (struct)

```go
type APIError struct {
	StatusCode int
	Type       string
	Code       string
	Param      string
	Message    string
	RequestID  string
	Err        error
	secrets    []ai.Secret
}
```

APIError representa um erro retornado pela API OpenAI ou durante a comunicacao
HTTP, com redacao automatica da APIKey e de padroes de credenciais.

**Campos:**

- `StatusCode` (`int`)
- `Type` (`string`)
- `Code` (`string`)
- `Param` (`string`)
- `Message` (`string`)
- `RequestID` (`string`)
- `Err` (`error`)

**Métodos:**

```go
func (e *APIError) Error() string
```

- **Retornos:** `string`

Error retorna a descricao textual do erro com qualquer segredo redigido.

```go
func (e *APIError) Retryable() bool
```

- **Retornos:** `bool`

Retryable informa se o erro e transitorio e elegivel para nova tentativa.

```go
func (e *APIError) Unwrap() error
```

- **Retornos:** `error`

Unwrap retorna o erro subjacente para compatibilidade com errors.Is e errors.As.

#### `type Client` (struct)

```go
type Client struct {
	apiKey       ai.Secret
	baseURL      string
	organization string
	defaultModel string
	httpClient   *http.Client
}
```

Client implementa ai.Provider, ai.StreamProvider e ai.Embedder sobre a API OpenAI.

**Construtores:**

```go
func New(cfg Config, opts ...Option) (*Client, error)
```

- **Parâmetros:** `cfg Config`, `opts ...Option`
- **Retornos:** `*Client`, `error`

New cria um novo Client OpenAI validando a configuracao obrigatoria.

**Métodos:**

```go
func (c *Client) Chat(ctx context.Context, req ai.ChatRequest) (ai.ChatResponse, error)
```

- **Parâmetros:** `ctx context.Context`, `req ai.ChatRequest`
- **Retornos:** `ai.ChatResponse`, `error`

Chat executa uma chamada sincrona em POST /chat/completions.

```go
func (c *Client) Embed(ctx context.Context, req ai.EmbedRequest) (ai.EmbedResponse, error)
```

- **Parâmetros:** `ctx context.Context`, `req ai.EmbedRequest`
- **Retornos:** `ai.EmbedResponse`, `error`

Embed gera vetores de embedding via POST /embeddings.

```go
func (c *Client) Name() string
```

- **Retornos:** `string`

Name retorna o identificador do provedor ("openai").

```go
func (c *Client) Stream(ctx context.Context, req ai.ChatRequest) (<-chan ai.StreamChunk, error)
```

- **Parâmetros:** `ctx context.Context`, `req ai.ChatRequest`
- **Retornos:** `<-chan ai.StreamChunk`, `error`

Stream executa uma chamada em streaming SSE em POST /chat/completions.

#### `type Config` (struct)

```go
type Config struct {
	APIKey       string
	BaseURL      string
	Organization string
	DefaultModel string
}
```

Config define os parametros de configuracao do Client OpenAI.

**Campos:**

- `APIKey` (`string`)
- `BaseURL` (`string`)
- `Organization` (`string`)
- `DefaultModel` (`string`)

#### `type Option` (named)

```go
type Option func(*Client)
```

Option customiza a construcao de um Client.

**Construtores:**

```go
func WithHTTPClient(hc *http.Client) Option
```

- **Parâmetros:** `hc *http.Client`
- **Retornos:** `Option`

WithHTTPClient define um *http.Client customizado para as requisicoes HTTP.

