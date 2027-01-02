# Referência Completa de API — `github.com/promovaweb/go-sdk/ai/provider/gemini`

> Gerado automaticamente via AST por `gosdk apidoc --write`. Não edite manualmente.

- Voltar para o guia do módulo: [README.md](./README.md)
- Resumo: 1 pacote(s), 3 tipo(s), 5 função(ões), 4 método(s), 3 constante(s), 3 variável(is)

## Pacote `gemini`

```go
import "github.com/promovaweb/go-sdk/ai/provider/gemini"
```

Package gemini implementa o provedor direto da Google Gemini API
(/v1beta/models/{model}:generateContent, :streamGenerateContent?alt=sse e
:embedContent) para a camada de IA do go-sdk, suportando Chat, streaming SSE,
embeddings, entrada multimodal, JSONSchema/StructuredOutput e context caching
usando exclusivamente a biblioteca padrao do Go.

### Constantes

- `DefaultBaseURL` = `"https://generativelanguage.googleapis.com"`: DefaultBaseURL e o endpoint base padrao da Google Gemini API.
- `DefaultMaxRetries` = `2`: DefaultMaxRetries e o numero padrao de retentativas para erros transitorios (429/5xx).
- `ProviderName` = `"gemini"`: ProviderName identifica este provedor no ai.Router e nas respostas.

### Variáveis e Erros

- `ErrEmptyInputs`: Erros sentinela de configuracao e validacao do provedor Gemini.
- `ErrMissingAPIKey`: Erros sentinela de configuracao e validacao do provedor Gemini.
- `ErrMissingModel`: Erros sentinela de configuracao e validacao do provedor Gemini.

### Tipos

#### `type Config` (struct)

```go
type Config struct {
	APIKey       string
	BaseURL      string
	DefaultModel string
	MaxRetries   int
}
```

Config define os parametros de configuracao do Provider Gemini.

**Campos:**

- `APIKey` (`string`)
- `BaseURL` (`string`)
- `DefaultModel` (`string`)
- `MaxRetries` (`int`)

#### `type Option` (named)

```go
type Option func(*Provider)
```

Option customiza a construcao de um Provider.

**Construtores:**

```go
func WithBaseDelay(d time.Duration) Option
```

- **Parâmetros:** `d time.Duration`
- **Retornos:** `Option`

WithBaseDelay define o atraso base para backoff exponencial entre retentativas.

```go
func WithCachedContent(name string) Option
```

- **Parâmetros:** `name string`
- **Retornos:** `Option`

WithCachedContent associa um recurso de context caching (ex.: "cachedContents/abc")
as requisicoes de geracao enviadas por este Provider.

```go
func WithHTTPClient(hc *http.Client) Option
```

- **Parâmetros:** `hc *http.Client`
- **Retornos:** `Option`

WithHTTPClient define um *http.Client customizado para as requisicoes HTTP.

```go
func WithMaxRetries(n int) Option
```

- **Parâmetros:** `n int`
- **Retornos:** `Option`

WithMaxRetries define o numero maximo de retentativas em HTTP 429/5xx.

#### `type Provider` (struct)

```go
type Provider struct {
	apiKey        ai.Secret
	baseURL       string
	defaultModel  string
	cachedContent string
	maxRetries    int
	baseDelay     time.Duration
	httpClient    *http.Client
}
```

Provider implementa ai.Provider, ai.StreamProvider e ai.Embedder sobre a Google Gemini API.

**Construtores:**

```go
func New(cfg Config, opts ...Option) (*Provider, error)
```

- **Parâmetros:** `cfg Config`, `opts ...Option`
- **Retornos:** `*Provider`, `error`

New cria um novo Provider Gemini validando a configuracao obrigatoria.

**Métodos:**

```go
func (p *Provider) Chat(ctx context.Context, req ai.ChatRequest) (ai.ChatResponse, error)
```

- **Parâmetros:** `ctx context.Context`, `req ai.ChatRequest`
- **Retornos:** `ai.ChatResponse`, `error`

Chat executa uma chamada sincrona em POST /v1beta/models/{model}:generateContent.

```go
func (p *Provider) Embed(ctx context.Context, req ai.EmbedRequest) (ai.EmbedResponse, error)
```

- **Parâmetros:** `ctx context.Context`, `req ai.EmbedRequest`
- **Retornos:** `ai.EmbedResponse`, `error`

Embed gera vetores de embedding via POST /v1beta/models/{model}:embedContent.

```go
func (p *Provider) Name() string
```

- **Retornos:** `string`

Name retorna o identificador do provedor ("gemini").

```go
func (p *Provider) Stream(ctx context.Context, req ai.ChatRequest) (<-chan ai.StreamChunk, error)
```

- **Parâmetros:** `ctx context.Context`, `req ai.ChatRequest`
- **Retornos:** `<-chan ai.StreamChunk`, `error`

Stream executa uma chamada em streaming SSE em POST /v1beta/models/{model}:streamGenerateContent?alt=sse.

