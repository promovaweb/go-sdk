# Referência Completa de API — `github.com/promovaweb/go-sdk/ai/provider/ollama`

> Gerado automaticamente via AST por `gosdk apidoc --write`. Não edite manualmente.

- Voltar para o guia do módulo: [README.md](./README.md)
- Resumo: 1 pacote(s), 3 tipo(s), 4 função(ões), 4 método(s), 3 constante(s), 2 variável(is)

## Pacote `ollama`

```go
import "github.com/promovaweb/go-sdk/ai/provider/ollama"
```

Package ollama implementa o provedor direto para instancias Ollama
(/api/chat e /api/embed) na camada de IA do go-sdk, suportando Chat,
streaming NDJSON, tool calling, JSONSchema e embeddings usando
exclusivamente a biblioteca padrao do Go.

### Constantes

- `DefaultBaseURL` = `"http://localhost:11434"`: DefaultBaseURL e o endpoint local padrao do servidor Ollama.
- `DefaultMaxRetries` = `2`: DefaultMaxRetries e o numero padrao de retentativas para erros transitorios (429/5xx).
- `ProviderName` = `"ollama"`: ProviderName identifica este provedor no ai.Router e nas respostas.

### Variáveis e Erros

- `ErrEmptyInputs`: Erros sentinela de configuracao e validacao do provedor Ollama.
- `ErrMissingModel`: Erros sentinela de configuracao e validacao do provedor Ollama.

### Tipos

#### `type Config` (struct)

```go
type Config struct {
	BaseURL      string
	APIKey       string
	DefaultModel string
	MaxRetries   int
}
```

Config define os parametros de configuracao do Provider Ollama.
APIKey e opcional e destinada a instancias protegidas por proxy reverso ou VPS.

**Campos:**

- `BaseURL` (`string`)
- `APIKey` (`string`)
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

#### `type Provider` (struct)

```go
type Provider struct {
	baseURL      string
	apiKey       ai.Secret
	defaultModel string
	maxRetries   int
	baseDelay    time.Duration
	httpClient   *http.Client
}
```

Provider implementa ai.Provider, ai.StreamProvider e ai.Embedder sobre a API Ollama.

**Construtores:**

```go
func New(cfg Config, opts ...Option) (*Provider, error)
```

- **Parâmetros:** `cfg Config`, `opts ...Option`
- **Retornos:** `*Provider`, `error`

New cria um novo Provider Ollama. BaseURL assume DefaultBaseURL quando vazio.

**Métodos:**

```go
func (p *Provider) Chat(ctx context.Context, req ai.ChatRequest) (ai.ChatResponse, error)
```

- **Parâmetros:** `ctx context.Context`, `req ai.ChatRequest`
- **Retornos:** `ai.ChatResponse`, `error`

Chat executa uma chamada sincrona em POST /api/chat com stream=false.

```go
func (p *Provider) Embed(ctx context.Context, req ai.EmbedRequest) (ai.EmbedResponse, error)
```

- **Parâmetros:** `ctx context.Context`, `req ai.EmbedRequest`
- **Retornos:** `ai.EmbedResponse`, `error`

Embed gera vetores de embedding via POST /api/embed.

```go
func (p *Provider) Name() string
```

- **Retornos:** `string`

Name retorna o identificador do provedor ("ollama").

```go
func (p *Provider) Stream(ctx context.Context, req ai.ChatRequest) (<-chan ai.StreamChunk, error)
```

- **Parâmetros:** `ctx context.Context`, `req ai.ChatRequest`
- **Retornos:** `<-chan ai.StreamChunk`, `error`

Stream executa uma chamada em streaming NDJSON em POST /api/chat com stream=true.

