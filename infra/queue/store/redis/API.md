# Referência Completa de API — `github.com/promovaweb/go-sdk/infra/queue/store/redis`

> Gerado automaticamente via AST por `gosdk apidoc --write`. Não edite manualmente.

- Voltar para o guia do módulo: [README.md](./README.md)
- Resumo: 1 pacote(s), 6 tipo(s), 8 função(ões), 9 método(s), 1 constante(s), 3 variável(is)

## Pacote `redis`

```go
import "github.com/promovaweb/go-sdk/infra/queue/store/redis"
```

Package redis implements github.com/promovaweb/go-sdk/queue.Queue backed by
Redis (or compatible servers such as Valkey and Dragonfly) using a native,
zero-dependency RESP2/RESP3 client over net.Conn.

### Constantes

- `DefaultKeyPrefix` = `"gosdk:queue"`: DefaultKeyPrefix is the default Redis key namespace used by Store.

### Variáveis e Erros

- `ErrClientClosed`: ErrClientClosed is returned when executing commands on a closed RESPClient.
- `ErrNilCommander`: ErrNilCommander is returned by New when Commander is nil.
- `ErrProtocol`: ErrProtocol is returned when the server sends a malformed RESP frame.

### Tipos

#### `type Commander` (interface)

```go
type Commander interface {
	Do(ctx context.Context, args ...any) (any, error)
}
```

Commander executes Redis commands and returns the decoded RESP value.

Implementations return:
  - string for Simple Strings, Bulk Strings, and Verbatim Strings
  - int64 for Integers
  - float64 for RESP3 Doubles
  - bool for RESP3 Booleans
  - []any for Arrays and Sets
  - map[string]any for RESP3 Maps
  - nil for Null replies
  - error for server error replies or transport failures

**Métodos da interface:**

- `Do` (`func(ctx context.Context, args ...any) (any, error)`)

#### `type Config` (struct)

```go
type Config struct {
	Addr         string
	Username     string
	Password     string
	DB           int
	DialTimeout  time.Duration
	ReadTimeout  time.Duration
	WriteTimeout time.Duration
	TLSConfig    *tls.Config
	KeyPrefix    string
}
```

Config configures a native RESP TCP/TLS connection and optional Store defaults.

**Campos:**

- `Addr` (`string`)
- `Username` (`string`)
- `Password` (`string`)
- `DB` (`int`)
- `DialTimeout` (`time.Duration`)
- `ReadTimeout` (`time.Duration`)
- `WriteTimeout` (`time.Duration`)
- `TLSConfig` (`*tls.Config`)
- `KeyPrefix` (`string`)

#### `type Option` (named)

```go
type Option func(*Store)
```

Option configures a Store.

**Construtores:**

```go
func WithClock(fn func() time.Time) Option
```

- **Parâmetros:** `fn func() time.Time`
- **Retornos:** `Option`

WithClock overrides the clock function used for timestamps and delayed job
scheduling checks. Useful for deterministic offline tests.

```go
func WithDefaultMaxAttempts(n int) Option
```

- **Parâmetros:** `n int`
- **Retornos:** `Option`

WithDefaultMaxAttempts sets the default MaxAttempts applied when Enqueue
receives a job with MaxAttempts == 0. Non-positive values are ignored.

```go
func WithIDGenerator(fn func() string) Option
```

- **Parâmetros:** `fn func() string`
- **Retornos:** `Option`

WithIDGenerator overrides the function used to generate job IDs when Enqueue
receives a job with an empty ID.

```go
func WithKeyPrefix(prefix string) Option
```

- **Parâmetros:** `prefix string`
- **Retornos:** `Option`

WithKeyPrefix sets the Redis key prefix used for ready, delayed, inflight,
and dead-letter keys. Empty or whitespace-only values are ignored.

#### `type RESPClient` (struct)

```go
type RESPClient struct {
	cfg    Config
	mu     sync.Mutex
	conn   net.Conn
	br     *bufio.Reader
	bw     *bufio.Writer
	closed bool
}
```

RESPClient is a lightweight, thread-safe RESP2/RESP3 client over net.Conn.

**Construtores:**

```go
func DialClient(cfg Config) (*RESPClient, error)
```

- **Parâmetros:** `cfg Config`
- **Retornos:** `*RESPClient`, `error`

DialClient connects to a Redis-compatible server using cfg, authenticating
with AUTH and selecting DB when configured.

```go
func DialClientContext(ctx context.Context, cfg Config) (*RESPClient, error)
```

- **Parâmetros:** `ctx context.Context`, `cfg Config`
- **Retornos:** `*RESPClient`, `error`

DialClientContext connects to a Redis-compatible server respecting ctx,
authenticating with AUTH and selecting DB when configured.

**Métodos:**

```go
func (c *RESPClient) Close() error
```

- **Retornos:** `error`

Close closes the underlying network connection.

```go
func (c *RESPClient) Do(ctx context.Context, args ...any) (any, error)
```

- **Parâmetros:** `ctx context.Context`, `args ...any`
- **Retornos:** `any`, `error`

Do sends a Redis command encoded as a RESP array of bulk strings and returns
the decoded reply. It is safe for concurrent use and respects ctx cancellation
and configured read/write timeouts.

#### `type ReplyError` (struct)

```go
type ReplyError struct {
	Message string
}
```

ReplyError represents a Redis server error reply (RESP '-' or '!' frame).

**Campos:**

- `Message` (`string`)

**Métodos:**

```go
func (e *ReplyError) Error() string
```

- **Retornos:** `string`

Error implements the error interface.

#### `type Store` (struct)

```go
type Store struct {
	cmd                Commander
	closer             io.Closer
	prefix             string
	now                func() time.Time
	defaultMaxAttempts int
	newID              func() string
}
```

Store implements queue.Queue on top of Redis using four keys under a
configurable prefix:
  - <prefix>:ready    (LIST) — FIFO queue of jobs ready to execute
  - <prefix>:delayed  (ZSET) — scheduled jobs scored by RunAt UnixNano
  - <prefix>:inflight (HASH) — in-flight jobs mapped by job ID -> JSON
  - <prefix>:dead     (LIST) — dead-letter queue of exhausted jobs

**Construtores:**

```go
func Dial(ctx context.Context, cfg Config, opts ...Option) (*Store, error)
```

- **Parâmetros:** `ctx context.Context`, `cfg Config`, `opts ...Option`
- **Retornos:** `*Store`, `error`

Dial connects to a Redis-compatible server using cfg and returns a ready Store.
Calling Close on the returned Store closes the underlying RESPClient.

```go
func New(cmd Commander, opts ...Option) (*Store, error)
```

- **Parâmetros:** `cmd Commander`, `opts ...Option`
- **Retornos:** `*Store`, `error`

New creates a Store backed by cmd with the provided options.

**Métodos:**

```go
func (s *Store) Ack(ctx context.Context, jobID string) error
```

- **Parâmetros:** `ctx context.Context`, `jobID string`
- **Retornos:** `error`

Ack marks an in-flight job as completed by removing it from <prefix>:inflight.
Returns queue.ErrJobNotFound if the job is not currently in flight.

```go
func (s *Store) Close() error
```

- **Retornos:** `error`

Close closes the underlying client if the Store was created via Dial.

```go
func (s *Store) DeadLetters(ctx context.Context) ([]queue.Job, error)
```

- **Parâmetros:** `ctx context.Context`
- **Retornos:** `[]queue.Job`, `error`

DeadLetters returns all jobs currently stored in <prefix>:dead.

```go
func (s *Store) Dequeue(ctx context.Context) (*queue.Job, error)
```

- **Parâmetros:** `ctx context.Context`
- **Retornos:** `*queue.Job`, `error`

Dequeue promotes any due jobs from <prefix>:delayed to <prefix>:ready,
pops the next ready job, increments Attempts, records it in <prefix>:inflight,
and returns it. When no job is ready, it returns (nil, queue.ErrEmpty).

```go
func (s *Store) Enqueue(ctx context.Context, job queue.Job) (queue.Job, error)
```

- **Parâmetros:** `ctx context.Context`, `job queue.Job`
- **Retornos:** `queue.Job`, `error`

Enqueue validates, applies defaults, and persists a job into Redis.
Jobs with RunAt <= now are pushed to <prefix>:ready; future jobs are added to
<prefix>:delayed scored by RunAt.UnixNano().

```go
func (s *Store) Nack(ctx context.Context, jobID string, retryAt time.Time, cause error) error
```

- **Parâmetros:** `ctx context.Context`, `jobID string`, `retryAt time.Time`, `cause error`
- **Retornos:** `error`

Nack records a failed attempt for an in-flight job, removing it from
<prefix>:inflight. When Attempts >= MaxAttempts (or cause wraps
queue.ErrUnknownHandler), the job is pushed to <prefix>:dead; otherwise it is
rescheduled to <prefix>:delayed (if retryAt > now) or <prefix>:ready.

