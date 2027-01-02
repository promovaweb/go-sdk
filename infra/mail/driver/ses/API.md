# Referência Completa de API — `github.com/promovaweb/go-sdk/infra/mail/driver/ses`

> Gerado automaticamente via AST por `gosdk apidoc --write`. Não edite manualmente.

- Voltar para o guia do módulo: [README.md](./README.md)
- Resumo: 1 pacote(s), 4 tipo(s), 6 função(ões), 2 método(s), 0 constante(s), 4 variável(is)

## Pacote `ses`

```go
import "github.com/promovaweb/go-sdk/infra/mail/driver/ses"
```

Package ses implements a mail.Mailer driver backed by the AWS SES v2 API
(POST /v2/email/outbound-emails) with AWS Signature Version 4 signing using
only the Go standard library.

### Variáveis e Erros

- `ErrInvalidEndpoint`: ErrInvalidEndpoint is returned when Endpoint is malformed or missing scheme/host.
- `ErrMissingAccessKeyID`: ErrMissingAccessKeyID is returned when Config.AccessKeyID is empty.
- `ErrMissingRegion`: ErrMissingRegion is returned when Config.Region is empty.
- `ErrMissingSecretAccessKey`: ErrMissingSecretAccessKey is returned when Config.SecretAccessKey is empty.

### Tipos

#### `type APIError` (struct)

```go
type APIError struct {
	StatusCode int
	Code       string
	Message    string
	RequestID  string
	Body       string
}
```

APIError represents a non-2xx response returned by the AWS SES v2 API.
Any occurrence of AccessKeyID, SecretAccessKey, or SessionToken is automatically redacted.

**Campos:**

- `StatusCode` (`int`)
- `Code` (`string`)
- `Message` (`string`)
- `RequestID` (`string`)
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
	// Region is the AWS region (for example, "us-east-1" or "sa-east-1").
	Region string
	// AccessKeyID is the AWS access key ID used for SigV4 signing.
	AccessKeyID string
	// SecretAccessKey is the AWS secret access key used for SigV4 signing.
	SecretAccessKey string
	// SessionToken is an optional AWS STS session token sent via X-Amz-Security-Token.
	SessionToken string
	// Endpoint overrides the default SES v2 endpoint (https://email.<region>.amazonaws.com).
	Endpoint string
	// ConfigurationSetName is an optional SES configuration set name attached to every send.
	ConfigurationSetName string
	// DefaultFrom is an optional default sender address used when mail.Message.From is empty.
	DefaultFrom string
	// HTTPClient is an optional HTTP client. When nil, a default client with a
	// 30-second timeout is used.
	HTTPClient *http.Client
}
```

Config holds the configuration required to create an AWS SES v2 Mailer.

**Campos:**

- `Region` (`string`): Region is the AWS region (for example, "us-east-1" or "sa-east-1").
- `AccessKeyID` (`string`): AccessKeyID is the AWS access key ID used for SigV4 signing.
- `SecretAccessKey` (`string`): SecretAccessKey is the AWS secret access key used for SigV4 signing.
- `SessionToken` (`string`): SessionToken is an optional AWS STS session token sent via X-Amz-Security-Token.
- `Endpoint` (`string`): Endpoint overrides the default SES v2 endpoint (https://email.<region>.amazonaws.com).
- `ConfigurationSetName` (`string`): ConfigurationSetName is an optional SES configuration set name attached to every send.
- `DefaultFrom` (`string`): DefaultFrom is an optional default sender address used when mail.Message.From is empty.
- `HTTPClient` (`*http.Client`): HTTPClient is an optional HTTP client. When nil, a default client with a

#### `type Mailer` (struct)

```go
type Mailer struct {
	region               string
	accessKeyID          string
	secretAccessKey      string
	sessionToken         string
	endpoint             string
	configurationSetName string
	defaultFrom          string
	httpClient           *http.Client
	now                  func() time.Time
}
```

Mailer sends transactional emails through the AWS SES v2 API.
Mailer is safe for concurrent use by multiple goroutines.

**Construtores:**

```go
func New(cfg Config, opts ...Option) (*Mailer, error)
```

- **Parâmetros:** `cfg Config`, `opts ...Option`
- **Retornos:** `*Mailer`, `error`

New creates a new AWS SES v2 Mailer from cfg and optional functional options.

**Métodos:**

```go
func (m *Mailer) Send(ctx context.Context, msg mail.Message) (mail.Result, error)
```

- **Parâmetros:** `ctx context.Context`, `msg mail.Message`
- **Retornos:** `mail.Result`, `error`

Send validates msg and dispatches it via POST /v2/email/outbound-emails on
AWS SES v2. Messages with attachments or custom headers are encoded with
mail.BuildMIME and sent via Content.Raw; otherwise Content.Simple is used.

#### `type Option` (named)

```go
type Option func(*Mailer)
```

Option customizes a Mailer during construction.

**Construtores:**

```go
func WithClock(now func() time.Time) Option
```

- **Parâmetros:** `now func() time.Time`
- **Retornos:** `Option`

WithClock overrides the clock function used for SigV4 timestamps and mail.Result.AcceptedAt.

```go
func WithConfigurationSetName(name string) Option
```

- **Parâmetros:** `name string`
- **Retornos:** `Option`

WithConfigurationSetName sets the SES configuration set name for all sends.

```go
func WithDefaultFrom(from string) Option
```

- **Parâmetros:** `from string`
- **Retornos:** `Option`

WithDefaultFrom sets a fallback From address used when mail.Message.From is empty.

```go
func WithEndpoint(endpoint string) Option
```

- **Parâmetros:** `endpoint string`
- **Retornos:** `Option`

WithEndpoint overrides the SES v2 endpoint URL.

```go
func WithHTTPClient(client *http.Client) Option
```

- **Parâmetros:** `client *http.Client`
- **Retornos:** `Option`

WithHTTPClient overrides the HTTP client used to perform requests.

