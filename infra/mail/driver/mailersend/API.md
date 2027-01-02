# Referência Completa de API — `github.com/promovaweb/go-sdk/infra/mail/driver/mailersend`

> Gerado automaticamente via AST por `gosdk apidoc --write`. Não edite manualmente.

- Voltar para o guia do módulo: [README.md](./README.md)
- Resumo: 1 pacote(s), 4 tipo(s), 5 função(ões), 2 método(s), 2 constante(s), 3 variável(is)

## Pacote `mailersend`

```go
import "github.com/promovaweb/go-sdk/infra/mail/driver/mailersend"
```

Package mailersend implements a mail.Mailer driver backed by the MailerSend
Email REST API (POST /v1/email) using only the Go standard library.

### Constantes

- `DefaultBaseURL` = `"https://api.mailersend.com"`: DefaultBaseURL is the default MailerSend API base URL.
- `TagsHeader` = `"X-MailerSend-Tags"`: TagsHeader is the optional message header used to pass comma-separated

### Variáveis e Erros

- `ErrInvalidBaseURL`: ErrInvalidBaseURL is returned when BaseURL is malformed or missing scheme/host.
- `ErrInvalidDefaultFrom`: ErrInvalidDefaultFrom is returned when Config.DefaultFrom is not a valid RFC 5322 address.
- `ErrMissingAPIKey`: ErrMissingAPIKey is returned when Config.APIKey is empty.

### Tipos

#### `type APIError` (struct)

```go
type APIError struct {
	StatusCode int
	Message    string
	Body       string
}
```

APIError represents a non-2xx response returned by the MailerSend API.
Any occurrence of the configured API key is automatically redacted.

**Campos:**

- `StatusCode` (`int`)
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
	// APIKey is the MailerSend API token used in the Authorization Bearer header.
	APIKey string
	// BaseURL overrides the default MailerSend API base URL (https://api.mailersend.com).
	BaseURL string
	// DefaultFrom is an optional fallback sender address applied when Message.From is empty.
	DefaultFrom string
	// HTTPClient is an optional HTTP client. When nil, a default client with a
	// 30-second timeout is used.
	HTTPClient *http.Client
}
```

Config holds the configuration required to create a MailerSend Mailer.

**Campos:**

- `APIKey` (`string`): APIKey is the MailerSend API token used in the Authorization Bearer header.
- `BaseURL` (`string`): BaseURL overrides the default MailerSend API base URL (https://api.mailersend.com).
- `DefaultFrom` (`string`): DefaultFrom is an optional fallback sender address applied when Message.From is empty.
- `HTTPClient` (`*http.Client`): HTTPClient is an optional HTTP client. When nil, a default client with a

#### `type Mailer` (struct)

```go
type Mailer struct {
	apiKey      string
	baseURL     string
	defaultFrom string
	httpClient  *http.Client
	now         func() time.Time
}
```

Mailer sends transactional emails through the MailerSend REST API.
Mailer is safe for concurrent use by multiple goroutines.

**Construtores:**

```go
func New(cfg Config, opts ...Option) (*Mailer, error)
```

- **Parâmetros:** `cfg Config`, `opts ...Option`
- **Retornos:** `*Mailer`, `error`

New creates a new MailerSend Mailer from cfg and optional functional options.

**Métodos:**

```go
func (m *Mailer) Send(ctx context.Context, msg mail.Message) (mail.Result, error)
```

- **Parâmetros:** `ctx context.Context`, `msg mail.Message`
- **Retornos:** `mail.Result`, `error`

Send validates msg and dispatches it via POST /v1/email on the MailerSend API.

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
func WithDefaultFrom(from string) Option
```

- **Parâmetros:** `from string`
- **Retornos:** `Option`

WithDefaultFrom sets the fallback sender address used when Message.From is empty.

```go
func WithHTTPClient(client *http.Client) Option
```

- **Parâmetros:** `client *http.Client`
- **Retornos:** `Option`

WithHTTPClient overrides the HTTP client used to perform requests.

