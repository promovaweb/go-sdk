# Referência Completa de API — `github.com/promovaweb/go-sdk/infra/mail/driver/resend`

> Gerado automaticamente via AST por `gosdk apidoc --write`. Não edite manualmente.

- Voltar para o guia do módulo: [README.md](./README.md)
- Resumo: 1 pacote(s), 4 tipo(s), 6 função(ões), 2 método(s), 1 constante(s), 2 variável(is)

## Pacote `resend`

```go
import "github.com/promovaweb/go-sdk/infra/mail/driver/resend"
```

Package resend implements a mail.Mailer driver backed by the Resend Emails
REST API (POST /emails) using only the Go standard library.

### Constantes

- `DefaultBaseURL` = `"https://api.resend.com"`: DefaultBaseURL is the default Resend API base URL.

### Variáveis e Erros

- `ErrInvalidBaseURL`: ErrInvalidBaseURL is returned when BaseURL is malformed or missing scheme/host.
- `ErrMissingAPIKey`: ErrMissingAPIKey is returned when Config.APIKey is empty.

### Funções

```go
func ContextWithIdempotencyKey(ctx context.Context, key string) context.Context
```

- **Parâmetros:** `ctx context.Context`, `key string`
- **Retornos:** `context.Context`

ContextWithIdempotencyKey attaches an Idempotency-Key value to ctx for a
single Send call.

### Tipos

#### `type APIError` (struct)

```go
type APIError struct {
	StatusCode int
	Name       string
	Message    string
	Body       string
}
```

APIError represents a non-2xx response returned by the Resend API.
Any occurrence of the configured API key is automatically redacted.

**Campos:**

- `StatusCode` (`int`)
- `Name` (`string`)
- `Message` (`string`)
- `Body` (`string`)

**Métodos:**

```go
func (e *APIError) Error() string
```

- **Retornos:** `string`

Error implements the error interface.

#### `type Config` (struct)

```go
type Config struct {
	// APIKey is the Resend API key used in the Authorization Bearer header.
	APIKey string
	// BaseURL overrides the default Resend API base URL (https://api.resend.com).
	BaseURL string
	// HTTPClient is an optional HTTP client. When nil, a default client with a
	// 30-second timeout is used.
	HTTPClient *http.Client
}
```

Config holds the configuration required to create a Resend Mailer.

**Campos:**

- `APIKey` (`string`): APIKey is the Resend API key used in the Authorization Bearer header.
- `BaseURL` (`string`): BaseURL overrides the default Resend API base URL (https://api.resend.com).
- `HTTPClient` (`*http.Client`): HTTPClient is an optional HTTP client. When nil, a default client with a

#### `type Mailer` (struct)

```go
type Mailer struct {
	apiKey         string
	baseURL        string
	httpClient     *http.Client
	idempotencyKey string
	now            func() time.Time
}
```

Mailer sends transactional emails through the Resend Emails REST API.
Mailer is safe for concurrent use by multiple goroutines.

**Construtores:**

```go
func New(cfg Config, opts ...Option) (*Mailer, error)
```

- **Parâmetros:** `cfg Config`, `opts ...Option`
- **Retornos:** `*Mailer`, `error`

New creates a new Resend Mailer from cfg and optional functional options.

**Métodos:**

```go
func (m *Mailer) Send(ctx context.Context, msg mail.Message) (mail.Result, error)
```

- **Parâmetros:** `ctx context.Context`, `msg mail.Message`
- **Retornos:** `mail.Result`, `error`

Send validates msg and dispatches it via POST /emails on the Resend API.

#### `type Option` (named)

```go
type Option func(*Mailer)
```

Option customizes a Mailer during construction.

**Construtores:**

```go
func WithBaseURL(baseURL string) Option
```

- **Parâmetros:** `baseURL string`
- **Retornos:** `Option`

WithBaseURL overrides the API base URL.

```go
func WithClock(now func() time.Time) Option
```

- **Parâmetros:** `now func() time.Time`
- **Retornos:** `Option`

WithClock overrides the clock function used to populate mail.Result.AcceptedAt.

```go
func WithHTTPClient(client *http.Client) Option
```

- **Parâmetros:** `client *http.Client`
- **Retornos:** `Option`

WithHTTPClient overrides the HTTP client used to perform requests.

```go
func WithIdempotencyKey(key string) Option
```

- **Parâmetros:** `key string`
- **Retornos:** `Option`

WithIdempotencyKey sets a default Idempotency-Key header sent on POST /emails
requests when no per-message or context key is provided.

