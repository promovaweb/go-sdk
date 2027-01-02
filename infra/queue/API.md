# Referência Completa de API — `github.com/promovaweb/go-sdk/infra/queue`

> Gerado automaticamente via AST por `gosdk apidoc --write`. Não edite manualmente.

- Voltar para o guia do módulo: [README.md](./README.md)
- Resumo: 1 pacote(s), 7 tipo(s), 9 função(ões), 11 método(s), 0 constante(s), 7 variável(is)

## Pacote `queue`

```go
import "github.com/promovaweb/go-sdk/infra/queue"
```

Package queue provides an in-process background job queue with delayed
scheduling, dead-letter handling, and a graceful worker pool built
exclusively with the Go standard library.

### Variáveis e Erros

- `ErrDuplicateHandler`: ErrDuplicateHandler is returned when registering a handler for a job type that already exists.
- `ErrEmpty`: ErrEmpty is returned by Dequeue when no job is currently ready to run.
- `ErrInvalidHandler`: ErrInvalidHandler is returned when registering an empty job type or nil handler.
- `ErrInvalidJob`: ErrInvalidJob is returned when a Job fails validation.
- `ErrJobNotFound`: ErrJobNotFound is returned by Ack or Nack when the job ID is not in flight.
- `ErrNilQueue`: ErrNilQueue is returned when WorkerPool.Run is called with a nil Queue.
- `ErrUnknownHandler`: ErrUnknownHandler is returned when a worker dequeues a job with no registered handler.

### Tipos

#### `type HandlerFunc` (named)

```go
type HandlerFunc func(ctx context.Context, job Job) error
```

HandlerFunc processes a single dequeued Job.

#### `type Job` (struct)

```go
type Job struct {
	ID          string            `json:"id"`
	Type        string            `json:"type"`
	TenantID    string            `json:"tenant_id,omitempty"`
	Payload     json.RawMessage   `json:"payload,omitempty"`
	Attempts    int               `json:"attempts"`
	MaxAttempts int               `json:"max_attempts"`
	RunAt       time.Time         `json:"run_at"`
	CreatedAt   time.Time         `json:"created_at"`
	LastError   string            `json:"last_error,omitempty"`
	Metadata    map[string]string `json:"metadata,omitempty"`
}
```

Job represents a unit of background work managed by a Queue.

**Campos:**

- `ID` (`string`) — tag ``json:"id"``
- `Type` (`string`) — tag ``json:"type"``
- `TenantID` (`string`) — tag ``json:"tenant_id,omitempty"``
- `Payload` (`json.RawMessage`) — tag ``json:"payload,omitempty"``
- `Attempts` (`int`) — tag ``json:"attempts"``
- `MaxAttempts` (`int`) — tag ``json:"max_attempts"``
- `RunAt` (`time.Time`) — tag ``json:"run_at"``
- `CreatedAt` (`time.Time`) — tag ``json:"created_at"``
- `LastError` (`string`) — tag ``json:"last_error,omitempty"``
- `Metadata` (`map[string]string`) — tag ``json:"metadata,omitempty"``

**Métodos:**

```go
func (j Job) Clone() Job
```

- **Retornos:** `Job`

Clone returns a deep copy of the Job, isolating its Payload and Metadata.

```go
func (j Job) Validate() error
```

- **Retornos:** `error`

Validate checks whether the Job contains valid required fields.

#### `type MemoryQueue` (struct)

```go
type MemoryQueue struct {
	mu                 sync.Mutex
	now                func() time.Time
	defaultMaxAttempts int
	seq                uint64
	pending            []Job
	inFlight           map[string]Job
	deadLetters        []Job
}
```

MemoryQueue is a thread-safe, in-memory implementation of Queue supporting
delayed scheduling, in-flight tracking, retries, and a dead-letter queue.

**Construtores:**

```go
func NewMemoryQueue(opts ...QueueOption) *MemoryQueue
```

- **Parâmetros:** `opts ...QueueOption`
- **Retornos:** `*MemoryQueue`

NewMemoryQueue creates a new MemoryQueue with the provided options.

**Métodos:**

```go
func (q *MemoryQueue) Ack(ctx context.Context, jobID string) error
```

- **Parâmetros:** `ctx context.Context`, `jobID string`
- **Retornos:** `error`

Ack marks an in-flight job as completed and removes it from tracking.

```go
func (q *MemoryQueue) DeadLetters(ctx context.Context) ([]Job, error)
```

- **Parâmetros:** `ctx context.Context`
- **Retornos:** `[]Job`, `error`

DeadLetters returns defensive copies of all jobs currently in the dead-letter queue.

```go
func (q *MemoryQueue) Dequeue(ctx context.Context) (*Job, error)
```

- **Parâmetros:** `ctx context.Context`
- **Retornos:** `*Job`, `error`

Dequeue returns the earliest ready job whose RunAt is less than or equal to
the current clock time, increments its Attempts counter, and tracks it as in-flight.
When no job is ready, it returns (nil, ErrEmpty).

```go
func (q *MemoryQueue) Enqueue(ctx context.Context, job Job) (Job, error)
```

- **Parâmetros:** `ctx context.Context`, `job Job`
- **Retornos:** `Job`, `error`

Enqueue validates, applies defaults, and schedules a job in memory.

```go
func (q *MemoryQueue) InFlight() int
```

- **Retornos:** `int`

InFlight returns the number of jobs currently being processed.

```go
func (q *MemoryQueue) Nack(ctx context.Context, jobID string, retryAt time.Time, cause error) error
```

- **Parâmetros:** `ctx context.Context`, `jobID string`, `retryAt time.Time`, `cause error`
- **Retornos:** `error`

Nack records a failed attempt for an in-flight job. When Attempts has reached
MaxAttempts (or when cause wraps ErrUnknownHandler), the job is moved to the
dead-letter queue; otherwise it is rescheduled to run at retryAt.

```go
func (q *MemoryQueue) Pending() int
```

- **Retornos:** `int`

Pending returns the number of jobs waiting to be dequeued.

#### `type Queue` (interface)

```go
type Queue interface {
	// Enqueue adds a job to the queue and returns the stored job with defaults applied.
	Enqueue(ctx context.Context, job Job) (Job, error)

	// Dequeue claims the next ready job for execution, or returns (nil, ErrEmpty) when none is ready.
	Dequeue(ctx context.Context) (*Job, error)

	// Ack marks an in-flight job as successfully completed and removes it from tracking.
	Ack(ctx context.Context, jobID string) error

	// Nack reports a failed attempt for an in-flight job, rescheduling it for retryAt
	// or moving it to the dead-letter queue when attempts are exhausted.
	Nack(ctx context.Context, jobID string, retryAt time.Time, cause error) error

	// DeadLetters returns a snapshot of all jobs currently in the dead-letter queue.
	DeadLetters(ctx context.Context) ([]Job, error)
}
```

Queue defines the contract for enqueuing, dequeuing, acknowledging,
retrying, and inspecting dead-lettered background jobs.

**Métodos da interface:**

- `Enqueue` (`func(ctx context.Context, job Job) (Job, error)`): Enqueue adds a job to the queue and returns the stored job with defaults applied.
- `Dequeue` (`func(ctx context.Context) (*Job, error)`): Dequeue claims the next ready job for execution, or returns (nil, ErrEmpty) when none is ready.
- `Ack` (`func(ctx context.Context, jobID string) error`): Ack marks an in-flight job as successfully completed and removes it from tracking.
- `Nack` (`func(ctx context.Context, jobID string, retryAt time.Time, cause error) error`): Nack reports a failed attempt for an in-flight job, rescheduling it for retryAt
- `DeadLetters` (`func(ctx context.Context) ([]Job, error)`): DeadLetters returns a snapshot of all jobs currently in the dead-letter queue.

#### `type QueueOption` (named)

```go
type QueueOption func(*MemoryQueue)
```

QueueOption configures a MemoryQueue.

**Construtores:**

```go
func WithClock(fn func() time.Time) QueueOption
```

- **Parâmetros:** `fn func() time.Time`
- **Retornos:** `QueueOption`

WithClock overrides the clock function used by MemoryQueue for timestamps
and delayed scheduling checks.

```go
func WithDefaultMaxAttempts(n int) QueueOption
```

- **Parâmetros:** `n int`
- **Retornos:** `QueueOption`

WithDefaultMaxAttempts sets the default MaxAttempts applied when Enqueue
receives a job with MaxAttempts == 0.

#### `type WorkerOption` (named)

```go
type WorkerOption func(*WorkerPool)
```

WorkerOption configures a WorkerPool.

**Construtores:**

```go
func WithBaseBackoff(d time.Duration) WorkerOption
```

- **Parâmetros:** `d time.Duration`
- **Retornos:** `WorkerOption`

WithBaseBackoff sets the initial delay for exponential backoff when a job
attempt fails. Non-positive values are ignored.

```go
func WithConcurrency(n int) WorkerOption
```

- **Parâmetros:** `n int`
- **Retornos:** `WorkerOption`

WithConcurrency sets the number of concurrent worker goroutines.
Non-positive values are ignored.

```go
func WithOnComplete(fn func(Job)) WorkerOption
```

- **Parâmetros:** `fn func(Job)`
- **Retornos:** `WorkerOption`

WithOnComplete registers a callback invoked after a job succeeds and is acknowledged.

```go
func WithOnError(fn func(Job, error)) WorkerOption
```

- **Parâmetros:** `fn func(Job, error)`
- **Retornos:** `WorkerOption`

WithOnError registers a callback invoked whenever a job attempt fails,
panics, or has no matching handler.

```go
func WithPollInterval(d time.Duration) WorkerOption
```

- **Parâmetros:** `d time.Duration`
- **Retornos:** `WorkerOption`

WithPollInterval sets how long an idle worker waits between Dequeue polls
when the queue returns ErrEmpty. Non-positive values are ignored.

#### `type WorkerPool` (struct)

```go
type WorkerPool struct {
	queue        Queue
	concurrency  int
	pollInterval time.Duration
	baseBackoff  time.Duration
	onError      func(Job, error)
	onComplete   func(Job)

	mu       sync.RWMutex
	handlers map[string]HandlerFunc
}
```

WorkerPool polls a Queue concurrently, dispatches jobs to registered handlers,
recovers from panics, retries failures with exponential backoff, and shuts
down gracefully when its context is cancelled.

**Construtores:**

```go
func NewWorkerPool(q Queue, opts ...WorkerOption) *WorkerPool
```

- **Parâmetros:** `q Queue`, `opts ...WorkerOption`
- **Retornos:** `*WorkerPool`

NewWorkerPool creates a WorkerPool bound to q with the provided options.

**Métodos:**

```go
func (p *WorkerPool) Register(jobType string, h HandlerFunc) error
```

- **Parâmetros:** `jobType string`, `h HandlerFunc`
- **Retornos:** `error`

Register binds a HandlerFunc to a specific jobType.

```go
func (p *WorkerPool) Run(ctx context.Context) error
```

- **Parâmetros:** `ctx context.Context`
- **Retornos:** `error`

Run starts the worker goroutines and blocks until ctx is cancelled and all
in-flight jobs have finished processing and been acknowledged or nacked.

