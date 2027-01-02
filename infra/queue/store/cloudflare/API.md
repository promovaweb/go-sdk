# Referência Completa de API — `github.com/promovaweb/go-sdk/infra/queue/store/cloudflare`

> Gerado automaticamente via AST por `gosdk apidoc --write`. Não edite manualmente.

- Voltar para o guia do módulo: [README.md](./README.md)
- Resumo: 1 pacote(s), 4 tipo(s), 6 função(ões), 7 método(s), 1 constante(s), 1 variável(is)

## Pacote `cloudflare`

```go
import "github.com/promovaweb/go-sdk/infra/queue/store/cloudflare"
```

Package cloudflare implements queue.Queue over the Cloudflare Queues REST
API (Pull Consumer API) using only the Go standard library.

### Constantes

- `DefaultBaseURL` = `"https://api.cloudflare.com/client/v4"`: DefaultBaseURL is the default Cloudflare API v4 base URL.

### Variáveis e Erros

- `ErrInvalidConfig`: ErrInvalidConfig is returned by New when required configuration fields are missing or invalid.

### Tipos

#### `type APIError` (struct)

```go
type APIError struct {
	StatusCode int
	Code       int
	Message    string
	Endpoint   string
}
```

APIError represents an error returned by the Cloudflare Queues REST API.
Sensitive credentials such as APIToken are always redacted from its fields.

**Campos:**

- `StatusCode` (`int`)
- `Code` (`int`)
- `Message` (`string`)
- `Endpoint` (`string`)

**Métodos:**

```go
func (e *APIError) Error() string
```

- **Retornos:** `string`

Error implements the error interface.

#### `type Config` (struct)

```go
type Config struct {
	AccountID          string
	QueueID            string
	APIToken           string
	BaseURL            string
	VisibilityTimeout  time.Duration
	HTTPClient         *http.Client
	DeadLetterQueueID  string
	DefaultMaxAttempts int
}
```

Config holds the settings required to connect to a Cloudflare Queue.

**Campos:**

- `AccountID` (`string`)
- `QueueID` (`string`)
- `APIToken` (`string`)
- `BaseURL` (`string`)
- `VisibilityTimeout` (`time.Duration`)
- `HTTPClient` (`*http.Client`)
- `DeadLetterQueueID` (`string`)
- `DefaultMaxAttempts` (`int`)

#### `type Option` (named)

```go
type Option func(*Store)
```

Option customizes a Store created with New.

**Construtores:**

```go
func WithBaseURL(rawURL string) Option
```

- **Parâmetros:** `rawURL string`
- **Retornos:** `Option`

WithBaseURL overrides the Cloudflare API base URL.

```go
func WithClock(fn func() time.Time) Option
```

- **Parâmetros:** `fn func() time.Time`
- **Retornos:** `Option`

WithClock injects a custom clock function, useful for deterministic tests.

```go
func WithDefaultMaxAttempts(n int) Option
```

- **Parâmetros:** `n int`
- **Retornos:** `Option`

WithDefaultMaxAttempts sets the default MaxAttempts applied when a job has MaxAttempts == 0.

```go
func WithHTTPClient(c *http.Client) Option
```

- **Parâmetros:** `c *http.Client`
- **Retornos:** `Option`

WithHTTPClient overrides the HTTP client used to call the Cloudflare API.

```go
func WithVisibilityTimeout(d time.Duration) Option
```

- **Parâmetros:** `d time.Duration`
- **Retornos:** `Option`

WithVisibilityTimeout sets the lease visibility timeout requested on Pull.

#### `type Store` (struct)

```go
type Store struct {
	accountID          string
	queueID            string
	dlqID              string
	apiToken           string
	baseURL            string
	visibilityTimeout  time.Duration
	defaultMaxAttempts int
	httpClient         *http.Client
	now                func() time.Time

	seq atomic.Uint64

	mu          sync.Mutex
	inflight    map[string]inflightEntry
	deadLetters []queue.Job
}
```

Store implements queue.Queue backed by Cloudflare Queues Pull Consumer REST API.

**Construtores:**

```go
func New(cfg Config, opts ...Option) (*Store, error)
```

- **Parâmetros:** `cfg Config`, `opts ...Option`
- **Retornos:** `*Store`, `error`

New creates a new Cloudflare Queues Store with the provided configuration and options.

**Métodos:**

```go
func (s *Store) Ack(ctx context.Context, jobID string) error
```

- **Parâmetros:** `ctx context.Context`, `jobID string`
- **Retornos:** `error`

Ack acknowledges a currently in-flight job on the Cloudflare Queue.

```go
func (s *Store) DeadLetters(_ context.Context) ([]queue.Job, error)
```

- **Parâmetros:** `_ context.Context`
- **Retornos:** `[]queue.Job`, `error`

DeadLetters returns defensive copies of all jobs moved to the dead-letter queue
through this Store instance.

```go
func (s *Store) Dequeue(ctx context.Context) (*queue.Job, error)
```

- **Parâmetros:** `ctx context.Context`
- **Retornos:** `*queue.Job`, `error`

Dequeue pulls the next available job from the Cloudflare Queue.
Returns (nil, queue.ErrEmpty) when no messages are ready.

```go
func (s *Store) Enqueue(ctx context.Context, job queue.Job) (queue.Job, error)
```

- **Parâmetros:** `ctx context.Context`, `job queue.Job`
- **Retornos:** `queue.Job`, `error`

Enqueue publishes a single job to the Cloudflare Queue.

```go
func (s *Store) EnqueueBatch(ctx context.Context, jobs []queue.Job) ([]queue.Job, error)
```

- **Parâmetros:** `ctx context.Context`, `jobs []queue.Job`
- **Retornos:** `[]queue.Job`, `error`

EnqueueBatch publishes multiple jobs in a single request to /messages/batch.

```go
func (s *Store) Nack(ctx context.Context, jobID string, retryAt time.Time, cause error) error
```

- **Parâmetros:** `ctx context.Context`, `jobID string`, `retryAt time.Time`, `cause error`
- **Retornos:** `error`

Nack reports a failed attempt for an in-flight job.
When attempts are exhausted (or the handler is unknown), the message is
acknowledged on the main queue, optionally forwarded to DeadLetterQueueID,
and recorded for DeadLetters. Otherwise it is retried with the computed delay.

