# Referência Completa de API — `github.com/promovaweb/go-sdk/ai/provider/anthropic`

> Gerado automaticamente via AST por `gosdk apidoc --write`. Não edite manualmente.

- Voltar para o guia do módulo: [README.md](./README.md)
- Resumo: 1 pacote(s), 3 tipo(s), 7 função(ões), 3 método(s), 5 constante(s), 2 variável(is)

## Pacote `anthropic`

```go
import "github.com/promovaweb/go-sdk/ai/provider/anthropic"
```

Package anthropic implementa o provedor direto da Anthropic Messages API
(/v1/messages) para a camada de IA do go-sdk, suportando Chat, streaming SSE,
tool calling, prompt caching e extended thinking usando exclusivamente a
biblioteca padrao do Go.

### Constantes

- `DefaultBaseURL` = `"https://api.anthropic.com"`: DefaultBaseURL e o endpoint base padrao da API Anthropic.
- `DefaultMaxRetries` = `2`: DefaultMaxRetries e o numero padrao de retentativas para erros transitorios (429/5xx).
- `DefaultMaxTokens` = `4096`: DefaultMaxTokens e o limite padrao de tokens de saida exigido pela Messages API.
- `DefaultVersion` = `"2023-06-01"`: DefaultVersion e a versao padrao enviada no header anthropic-version.
- `ProviderName` = `"anthropic"`: ProviderName identifica este provedor no ai.Router e nas respostas.

### Variáveis e Erros

- `ErrMissingAPIKey`: Erros sentinela de configuracao e validacao do provedor Anthropic.
- `ErrMissingModel`: Erros sentinela de configuracao e validacao do provedor Anthropic.

### Tipos

#### `type Config` (struct)

```go
type Config struct {
	APIKey       string
	BaseURL      string
	Version      string
	DefaultModel string
	MaxRetries   int
}
```

Config define os parametros de configuracao do Provider Anthropic.

**Campos:**

- `APIKey` (`string`)
- `BaseURL` (`string`)
- `Version` (`string`)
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

```go
func WithPromptCaching(enabled bool) Option
```

- **Parâmetros:** `enabled bool`
- **Retornos:** `Option`

WithPromptCaching ativa ou desativa o envio de cache_control ephemeral
no system prompt e na ultima mensagem do usuario.

```go
func WithThinkingBudget(budgetTokens int) Option
```

- **Parâmetros:** `budgetTokens int`
- **Retornos:** `Option`

WithThinkingBudget ativa o modo extended thinking com o orcamento de tokens informado.
Valores <= 0 desativam o extended thinking.

```go
func WithVersion(version string) Option
```

- **Parâmetros:** `version string`
- **Retornos:** `Option`

WithVersion sobrescreve o header anthropic-version.

#### `type Provider` (struct)

```go
type Provider struct {
	apiKey         ai.Secret
	baseURL        string
	version        string
	defaultModel   string
	promptCaching  bool
	thinkingBudget int
	maxRetries     int
	baseDelay      time.Duration
	httpClient     *http.Client
}
```

Provider implementa ai.Provider e ai.StreamProvider sobre a Anthropic Messages API.

**Construtores:**

```go
func New(cfg Config, opts ...Option) (*Provider, error)
```

- **Parâmetros:** `cfg Config`, `opts ...Option`
- **Retornos:** `*Provider`, `error`

New cria um novo Provider Anthropic validando a configuracao obrigatoria.

**Métodos:**

```go
func (p *Provider) Chat(ctx context.Context, req ai.ChatRequest) (ai.ChatResponse, error)
```

- **Parâmetros:** `ctx context.Context`, `req ai.ChatRequest`
- **Retornos:** `ai.ChatResponse`, `error`

Chat executa uma chamada sincrona em POST /v1/messages.

```go
func (p *Provider) Name() string
```

- **Retornos:** `string`

Name retorna o identificador do provedor ("anthropic").

```go
func (p *Provider) Stream(ctx context.Context, req ai.ChatRequest) (<-chan ai.StreamChunk, error)
```

- **Parâmetros:** `ctx context.Context`, `req ai.ChatRequest`
- **Retornos:** `<-chan ai.StreamChunk`, `error`

Stream executa uma chamada em streaming SSE em POST /v1/messages.

