# Referência Completa de API — `github.com/promovaweb/go-sdk/infra/queue/store/supabase`

> Gerado automaticamente via AST por `gosdk apidoc --write`. Não edite manualmente.

- Voltar para o guia do módulo: [README.md](./README.md)
- Resumo: 1 pacote(s), 5 tipo(s), 10 função(ões), 12 método(s), 5 constante(s), 3 variável(is)

## Pacote `supabase`

```go
import "github.com/promovaweb/go-sdk/infra/queue/store/supabase"
```

Package supabase implements queue.Queue over Supabase Queues (pgmq) in two
modes using only the Go standard library:

  - API mode (NewAPIStore): invokes pgmq RPC functions via the Supabase
    PostgREST API (POST /rest/v1/rpc/<fn> with Content-Profile: pgmq_public).
  - Postgres SQL mode (NewSQLStore): executes pgmq SQL functions directly
    against a *sql.DB connection (compatible with db/driver/supabase).

### Constantes

- `DefaultContentProfile` = `"pgmq_public"`: DefaultContentProfile is the PostgREST schema profile exposed by Supabase Queues.
- `DefaultHTTPTimeout` = `30 * time.Second`: DefaultHTTPTimeout is the default timeout applied to the HTTP client in APIStore.
- `DefaultMaxAttempts` = `3`: DefaultMaxAttempts is the default MaxAttempts applied when a job has MaxAttempts == 0.
- `DefaultQueueName` = `"jobs"`: DefaultQueueName is the default pgmq queue name used when none is configured.
- `DefaultVisibilityTimeout` = `30 * time.Second`: DefaultVisibilityTimeout is the default pgmq visibility timeout applied on Dequeue.

### Variáveis e Erros

- `ErrInvalidConfig`: ErrInvalidConfig is returned when required store configuration is missing or invalid.
- `ErrInvalidQueueName`: ErrInvalidQueueName is returned when a pgmq queue name contains invalid characters.
- `ErrNilDB`: ErrNilDB is returned by NewSQLStore when db is nil.

### Funções

```go
func ValidateQueueName(name string) error
```

- **Parâmetros:** `name string`
- **Retornos:** `error`

ValidateQueueName enforces that name is non-empty and contains only ASCII
letters, digits, and underscores ([a-zA-Z0-9_]), preventing SQL injection in
pgmq queue and archive table identifiers.

### Tipos

#### `type APIConfig` (struct)

```go
type APIConfig struct {
	ProjectURL         string
	APIKey             string
	BearerToken        string
	QueueName          string
	DeadLetterQueue    string
	ContentProfile     string
	VisibilityTimeout  time.Duration
	DefaultMaxAttempts int
	HTTPClient         *http.Client
}
```

APIConfig holds settings for connecting to Supabase Queues (pgmq) via PostgREST RPC.

**Campos:**

- `ProjectURL` (`string`)
- `APIKey` (`string`)
- `BearerToken` (`string`)
- `QueueName` (`string`)
- `DeadLetterQueue` (`string`)
- `ContentProfile` (`string`)
- `VisibilityTimeout` (`time.Duration`)
- `DefaultMaxAttempts` (`int`)
- `HTTPClient` (`*http.Client`)

#### `type APIError` (struct)

```go
type APIError struct {
	StatusCode int
	Code       string
	Message    string
	Details    string
	Hint       string
	Endpoint   string
}
```

APIError represents an error returned by the Supabase PostgREST RPC API.
Sensitive credentials (APIKey and BearerToken) are always redacted.

**Campos:**

- `StatusCode` (`int`)
- `Code` (`string`)
- `Message` (`string`)
- `Details` (`string`)
- `Hint` (`string`)
- `Endpoint` (`string`)

**Métodos:**

```go
func (e *APIError) Error() string
```

- **Retornos:** `string`

Error implements the error interface.

#### `type APIStore` (struct)

```go
type APIStore struct {
	projectURL         string
	apiKey             string
	bearerToken        string
	queueName          string
	dlqName            string
	contentProfile     string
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

APIStore implements queue.Queue over Supabase Queues PostgREST RPC endpoints
(/rest/v1/rpc/send, /read, /delete, /archive).

**Construtores:**

```go
func NewAPIStore(cfg APIConfig, opts ...Option) (*APIStore, error)
```

- **Parâmetros:** `cfg APIConfig`, `opts ...Option`
- **Retornos:** `*APIStore`, `error`

NewAPIStore creates a new PostgREST RPC-backed Supabase Queue store.

**Métodos:**

```go
func (s *APIStore) Ack(ctx context.Context, jobID string) error
```

- **Parâmetros:** `ctx context.Context`, `jobID string`
- **Retornos:** `error`

Ack confirms completion of an in-flight job via POST /rest/v1/rpc/delete.

```go
func (s *APIStore) DeadLetters(_ context.Context) ([]queue.Job, error)
```

- **Parâmetros:** `_ context.Context`
- **Retornos:** `[]queue.Job`, `error`

DeadLetters returns defensive copies of all jobs moved to the dead-letter
queue or archived by this APIStore instance.

```go
func (s *APIStore) Dequeue(ctx context.Context) (*queue.Job, error)
```

- **Parâmetros:** `ctx context.Context`
- **Retornos:** `*queue.Job`, `error`

Dequeue claims the next ready job via POST /rest/v1/rpc/read.
Returns (nil, queue.ErrEmpty) when no message is ready.

```go
func (s *APIStore) Enqueue(ctx context.Context, job queue.Job) (queue.Job, error)
```

- **Parâmetros:** `ctx context.Context`, `job queue.Job`
- **Retornos:** `queue.Job`, `error`

Enqueue publishes a job to the pgmq queue via POST /rest/v1/rpc/send.

```go
func (s *APIStore) Nack(ctx context.Context, jobID string, retryAt time.Time, cause error) error
```

- **Parâmetros:** `ctx context.Context`, `jobID string`, `retryAt time.Time`, `cause error`
- **Retornos:** `error`

Nack reports a failed attempt for an in-flight job.
When attempts are exhausted (or cause is queue.ErrUnknownHandler), the job is
moved to DeadLetterQueue (send + delete) or archived (archive) on the main queue.
Otherwise, it is rescheduled with the computed delay (send + delete).

#### `type Option` (named)

```go
type Option func(*storeOptions)
```

Option configures either an APIStore or a SQLStore.

**Construtores:**

```go
func WithClock(fn func() time.Time) Option
```

- **Parâmetros:** `fn func() time.Time`
- **Retornos:** `Option`

WithClock injects a custom clock function, useful for deterministic tests.

```go
func WithContentProfile(profile string) Option
```

- **Parâmetros:** `profile string`
- **Retornos:** `Option`

WithContentProfile overrides the PostgREST Content-Profile / Accept-Profile
header used by APIStore (default: "pgmq_public").

```go
func WithDeadLetterQueue(name string) Option
```

- **Parâmetros:** `name string`
- **Retornos:** `Option`

WithDeadLetterQueue configures a dedicated pgmq queue name to receive
dead-lettered jobs instead of archiving them on the main queue.
The name must match ^[a-zA-Z0-9_]+$.

```go
func WithDefaultMaxAttempts(n int) Option
```

- **Parâmetros:** `n int`
- **Retornos:** `Option`

WithDefaultMaxAttempts sets the default MaxAttempts applied when a job has
MaxAttempts == 0. Non-positive values are ignored.

```go
func WithHTTPClient(c *http.Client) Option
```

- **Parâmetros:** `c *http.Client`
- **Retornos:** `Option`

WithHTTPClient overrides the *http.Client used by APIStore.

```go
func WithQueueName(name string) Option
```

- **Parâmetros:** `name string`
- **Retornos:** `Option`

WithQueueName sets the pgmq queue name. The name must match ^[a-zA-Z0-9_]+$.

```go
func WithVisibilityTimeout(d time.Duration) Option
```

- **Parâmetros:** `d time.Duration`
- **Retornos:** `Option`

WithVisibilityTimeout sets the pgmq visibility timeout (sleep_seconds / vt)
used when claiming messages in Dequeue. Non-positive values are ignored.

#### `type SQLStore` (struct)

```go
type SQLStore struct {
	db                 *sql.DB
	queueName          string
	dlqName            string
	visibilityTimeout  time.Duration
	defaultMaxAttempts int
	now                func() time.Time

	seq atomic.Uint64

	mu              sync.Mutex
	inflight        map[string]inflightEntry
	deadLettersByID map[string]queue.Job
}
```

SQLStore implements queue.Queue directly over PostgreSQL using the pgmq
extension functions (pgmq.create, pgmq.send, pgmq.read, pgmq.delete,
pgmq.archive) on a standard *sql.DB connection.

**Construtores:**

```go
func NewSQLStore(db *sql.DB, opts ...Option) (*SQLStore, error)
```

- **Parâmetros:** `db *sql.DB`, `opts ...Option`
- **Retornos:** `*SQLStore`, `error`

NewSQLStore creates a new Postgres pgmq-backed store over db.
The queue name (and optional dead-letter queue name) is strictly validated
against [a-zA-Z0-9_] to prevent SQL injection.

**Métodos:**

```go
func (s *SQLStore) Ack(ctx context.Context, jobID string) error
```

- **Parâmetros:** `ctx context.Context`, `jobID string`
- **Retornos:** `error`

Ack confirms completion of an in-flight job via pgmq.delete($1, $2::bigint).

```go
func (s *SQLStore) DeadLetters(ctx context.Context) ([]queue.Job, error)
```

- **Parâmetros:** `ctx context.Context`
- **Retornos:** `[]queue.Job`, `error`

DeadLetters returns jobs stored in the pgmq archive table (pgmq.a_<queue>)
or in the dedicated dead-letter queue table (pgmq.q_<dlq>).

```go
func (s *SQLStore) Dequeue(ctx context.Context) (*queue.Job, error)
```

- **Parâmetros:** `ctx context.Context`
- **Retornos:** `*queue.Job`, `error`

Dequeue claims the next ready job via pgmq.read($1, $2, $3).
Returns (nil, queue.ErrEmpty) when no message is ready.

```go
func (s *SQLStore) Enqueue(ctx context.Context, job queue.Job) (queue.Job, error)
```

- **Parâmetros:** `ctx context.Context`, `job queue.Job`
- **Retornos:** `queue.Job`, `error`

Enqueue publishes a job to the pgmq queue via pgmq.send($1, $2::jsonb, $3).

```go
func (s *SQLStore) EnsureQueue(ctx context.Context) error
```

- **Parâmetros:** `ctx context.Context`
- **Retornos:** `error`

EnsureQueue creates the pgmq queue (and the configured dead-letter queue, if
any) by executing pgmq.create($1).

```go
func (s *SQLStore) Nack(ctx context.Context, jobID string, retryAt time.Time, cause error) error
```

- **Parâmetros:** `ctx context.Context`, `jobID string`, `retryAt time.Time`, `cause error`
- **Retornos:** `error`

Nack reports a failed attempt for an in-flight job.
When attempts are exhausted (or cause is queue.ErrUnknownHandler), the job is
moved to DeadLetterQueue (pgmq.send + pgmq.delete) or archived (pgmq.archive).
Otherwise, it is rescheduled via pgmq.send + pgmq.delete.

