# Referência Completa de API — `github.com/promovaweb/go-sdk/infra/queue/store/sql`

> Gerado automaticamente via AST por `gosdk apidoc --write`. Não edite manualmente.

- Voltar para o guia do módulo: [README.md](./README.md)
- Resumo: 1 pacote(s), 4 tipo(s), 6 função(ões), 11 método(s), 0 constante(s), 3 variável(is)

## Pacote `sqlstore`

```go
import "github.com/promovaweb/go-sdk/infra/queue/store/sql"
```

Package sqlstore implements github.com/promovaweb/go-sdk/queue.Queue over
database/sql with zero CGO and support for PostgreSQL, SQLite, and MySQL.

### Variáveis e Erros

- `ErrInvalidDialect`: ErrInvalidDialect is returned by New when an unsupported Dialect is provided.
- `ErrInvalidTableName`: ErrInvalidTableName is returned by New when the table name is empty or
- `ErrNilDB`: ErrNilDB is returned by New when db is nil.

### Tipos

#### `type Dialect` (named)

```go
type Dialect string
```

Dialect identifies the SQL dialect used to format placeholders, DDL, and
row-locking clauses.

**Métodos:**

```go
func (d Dialect) Valid() bool
```

- **Retornos:** `bool`

Valid reports whether d is a supported SQL dialect.

#### `type Option` (named)

```go
type Option func(*config)
```

Option configures a Store.

**Construtores:**

```go
func WithClock(fn func() time.Time) Option
```

- **Parâmetros:** `fn func() time.Time`
- **Retornos:** `Option`

WithClock overrides the clock function used for timestamps, delayed
scheduling checks, and visibility timeout calculation.

```go
func WithDefaultMaxAttempts(n int) Option
```

- **Parâmetros:** `n int`
- **Retornos:** `Option`

WithDefaultMaxAttempts sets the default MaxAttempts applied when Enqueue
receives a job with MaxAttempts == 0. Non-positive values are ignored.

```go
func WithDialect(d Dialect) Option
```

- **Parâmetros:** `d Dialect`
- **Retornos:** `Option`

WithDialect selects the SQL dialect used for placeholders, schema creation,
and row locking. Defaults to DialectSQLite.

```go
func WithTableName(name string) Option
```

- **Parâmetros:** `name string`
- **Retornos:** `Option`

WithTableName sets the SQL table name used to persist jobs.
Only ASCII letters, digits, and underscores ([a-zA-Z0-9_]) are allowed.
Defaults to "gosdk_queue_jobs".

```go
func WithVisibilityTimeout(d time.Duration) Option
```

- **Parâmetros:** `d time.Duration`
- **Retornos:** `Option`

WithVisibilityTimeout sets how long a claimed job remains reserved before
becoming eligible for redelivery by another worker. Non-positive values are
ignored. Defaults to 5 minutes.

#### `type Stats` (struct)

```go
type Stats struct {
	Pending    int64 `json:"pending"`
	Processing int64 `json:"processing"`
	Dead       int64 `json:"dead"`
}
```

Stats reports the current count of jobs in each queue state.

**Campos:**

- `Pending` (`int64`) — tag ``json:"pending"``
- `Processing` (`int64`) — tag ``json:"processing"``
- `Dead` (`int64`) — tag ``json:"dead"``

#### `type Store` (struct)

```go
type Store struct {
	db                 *sql.DB
	dialect            Dialect
	tableName          string
	now                func() time.Time
	defaultMaxAttempts int
	visibilityTimeout  time.Duration
	seq                atomic.Uint64
}
```

Store is a persistent database/sql implementation of queue.Queue compatible
with PostgreSQL, SQLite, and MySQL.

**Construtores:**

```go
func New(db *sql.DB, opts ...Option) (*Store, error)
```

- **Parâmetros:** `db *sql.DB`, `opts ...Option`
- **Retornos:** `*Store`, `error`

New creates a new SQL-backed queue Store with the provided database handle
and options.

**Métodos:**

```go
func (s *Store) Ack(ctx context.Context, jobID string) error
```

- **Parâmetros:** `ctx context.Context`, `jobID string`
- **Retornos:** `error`

Ack marks an in-flight job as completed and deletes it from the table.

```go
func (s *Store) DeadLetters(ctx context.Context) ([]queue.Job, error)
```

- **Parâmetros:** `ctx context.Context`
- **Retornos:** `[]queue.Job`, `error`

DeadLetters returns a snapshot of all jobs currently in status "dead".

```go
func (s *Store) Dequeue(ctx context.Context) (*queue.Job, error)
```

- **Parâmetros:** `ctx context.Context`
- **Retornos:** `*queue.Job`, `error`

Dequeue atomically claims the earliest ready job (or a processing job whose
visibility timeout has expired), increments Attempts, sets locked_until, and
returns the claimed job. When no job is ready, it returns (nil, queue.ErrEmpty).

```go
func (s *Store) Dialect() Dialect
```

- **Retornos:** `Dialect`

Dialect returns the configured SQL dialect.

```go
func (s *Store) Enqueue(ctx context.Context, job queue.Job) (queue.Job, error)
```

- **Parâmetros:** `ctx context.Context`, `job queue.Job`
- **Retornos:** `queue.Job`, `error`

Enqueue validates, applies defaults, and persists a job in the SQL store.

```go
func (s *Store) EnsureSchema(ctx context.Context) error
```

- **Parâmetros:** `ctx context.Context`
- **Retornos:** `error`

EnsureSchema creates the jobs table and the (status, run_at) index if they
do not already exist.

```go
func (s *Store) Nack(ctx context.Context, jobID string, retryAt time.Time, cause error) error
```

- **Parâmetros:** `ctx context.Context`, `jobID string`, `retryAt time.Time`, `cause error`
- **Retornos:** `error`

Nack records a failed attempt for an in-flight job. When Attempts has reached
MaxAttempts (or when cause wraps queue.ErrUnknownHandler), the job is moved
to status "dead"; otherwise it is rescheduled as "pending" at retryAt.

```go
func (s *Store) RequeueDead(ctx context.Context, jobID string) error
```

- **Parâmetros:** `ctx context.Context`, `jobID string`
- **Retornos:** `error`

RequeueDead moves a dead-lettered job back to "pending", resetting its
attempts, lock expiration, and last error, and scheduling it to run now.

```go
func (s *Store) Stats(ctx context.Context) (Stats, error)
```

- **Parâmetros:** `ctx context.Context`
- **Retornos:** `Stats`, `error`

Stats returns the current count of pending, processing, and dead jobs.

```go
func (s *Store) TableName() string
```

- **Retornos:** `string`

TableName returns the validated SQL table name.

