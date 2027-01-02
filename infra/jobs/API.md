# Referência Completa de API — `github.com/promovaweb/go-sdk/infra/jobs`

> Gerado automaticamente via AST por `gosdk apidoc --write`. Não edite manualmente.

- Voltar para o guia do módulo: [README.md](./README.md)
- Resumo: 1 pacote(s), 12 tipo(s), 10 função(ões), 46 método(s), 4 constante(s), 10 variável(is)

## Pacote `jobs`

```go
import "github.com/promovaweb/go-sdk/infra/jobs"
```

Package jobs provides typed job dispatching, sequential chains, and tracked
batches built on top of github.com/promovaweb/go-sdk/infra/queue and
github.com/promovaweb/go-sdk/core/tenant using only the Go standard library.

### Constantes

- `MetaBatchID` = `"batch_id"`: MetaBatchID stores the batch identifier attached to a batch member job.
- `MetaChainID` = `"chain_id"`: MetaChainID stores the chain identifier attached to a chain member job.
- `MetaChainStep` = `"chain_step"`: MetaChainStep stores the zero-based step index of a job within a chain.
- `MetaQueue` = `"queue"`: MetaQueue stores the logical queue name attached to a dispatched queue.Job.

### Variáveis e Erros

- `ErrBatchNotFound`: ErrBatchNotFound is returned when a batch ID does not exist in a BatchStore.
- `ErrEmptyChain`: ErrEmptyChain is returned when a Chain has no jobs to execute or dispatch.
- `ErrInvalidJobType`: ErrInvalidJobType is returned when a Job returns an empty JobType or an empty type is registered.
- `ErrNilBatchStore`: ErrNilBatchStore is returned when a batch operation requires a non-nil BatchStore.
- `ErrNilDispatcher`: ErrNilDispatcher is returned when an operation requires a non-nil Dispatcher.
- `ErrNilHandler`: ErrNilHandler is returned when Register is called with a nil handler function.
- `ErrNilJob`: ErrNilJob is returned when a nil Job is passed to dispatch, chain, or batch.
- `ErrNilPool`: ErrNilPool is returned when Register is called with a nil queue.WorkerPool.
- `ErrNilQueue`: ErrNilQueue is returned when a required queue.Queue is nil.
- `ErrNilRunner`: ErrNilRunner is returned when Chain.Run is called with a nil runner.

### Funções

```go
func BatchIDFromJob(job queue.Job) string
```

- **Parâmetros:** `job queue.Job`
- **Retornos:** `string`

BatchIDFromJob extracts the batch ID from a queue.Job's metadata, if present.

```go
func Register[T Job](pool *queue.WorkerPool, jobType string, fn func(context.Context, T) error) error
```

- **Parâmetros:** `pool *queue.WorkerPool`, `jobType string`, `fn func(context.Context, T) error`
- **Retornos:** `error`

Register binds a strongly typed job handler to pool for jobType.
Incoming queue.Job payloads are unmarshaled as JSON into T before invoking fn.
If the queue.Job carries a valid TenantID and ctx does not already have a tenant,
the tenant is propagated into ctx before calling fn.

### Tipos

#### `type Batch` (struct)

```go
type Batch struct {
	id            string
	store         BatchStore
	now           func() time.Time
	allowFailures bool
	onThen        []func(BatchState)
	onCatch       []func(BatchState, error)
	onFinally     []func(BatchState)

	mu            sync.Mutex
	catchFired    bool
	finishedFired bool
	dispatched    []queue.Job
}
```

Batch tracks the execution progress and lifecycle callbacks of a dispatched
group of jobs.

**Métodos:**

```go
func (b *Batch) Cancel(ctx context.Context) (BatchState, error)
```

- **Parâmetros:** `ctx context.Context`
- **Retornos:** `BatchState`, `error`

Cancel marks the batch as cancelled and finished, invoking Finally if the
batch had not already finished.

```go
func (b *Batch) ID() string
```

- **Retornos:** `string`

ID returns the unique batch identifier.

```go
func (b *Batch) Jobs() []queue.Job
```

- **Retornos:** `[]queue.Job`

Jobs returns defensive copies of the queue.Job records dispatched for this batch.

```go
func (b *Batch) OnJobComplete(ctx context.Context, job queue.Job)
```

- **Parâmetros:** `ctx context.Context`, `job queue.Job`

OnJobComplete is a convenience adapter for queue.WithOnComplete that calls
RecordSuccess when job belongs to this batch.

```go
func (b *Batch) OnJobError(ctx context.Context, job queue.Job, err error)
```

- **Parâmetros:** `ctx context.Context`, `job queue.Job`, `err error`

OnJobError is a convenience adapter for queue.WithOnError that calls
RecordFailure when job belongs to this batch and has exhausted its attempts.

```go
func (b *Batch) RecordFailure(ctx context.Context, jobErr error) (BatchState, error)
```

- **Parâmetros:** `ctx context.Context`, `jobErr error`
- **Retornos:** `BatchState`, `error`

RecordFailure increments Failed, records jobErr in Errors, fires Catch on the
first failure, and fires Finally when the batch finishes (either immediately
when AllowFailures is false, or after the last job completes when AllowFailures
is true).

```go
func (b *Batch) RecordSuccess(ctx context.Context) (BatchState, error)
```

- **Parâmetros:** `ctx context.Context`
- **Retornos:** `BatchState`, `error`

RecordSuccess increments Processed and fires Then (when no failures occurred)
and Finally once the last job in the batch finishes.

```go
func (b *Batch) State(ctx context.Context) (BatchState, error)
```

- **Parâmetros:** `ctx context.Context`
- **Retornos:** `BatchState`, `error`

State retrieves the current BatchState from the underlying BatchStore.

#### `type BatchBuilder` (struct)

```go
type BatchBuilder struct {
	name          string
	jobs          []Job
	dispatcher    *Dispatcher
	queue         queue.Queue
	store         BatchStore
	now           func() time.Time
	allowFailures bool
	queueName     string
	delay         time.Duration
	maxAttempts   int
	metadata      map[string]string
	onThen        []func(BatchState)
	onCatch       []func(BatchState, error)
	onFinally     []func(BatchState)
}
```

BatchBuilder configures and dispatches a tracked Batch of Jobs.

**Construtores:**

```go
func NewBatch(name string, jobs ...Job) *BatchBuilder
```

- **Parâmetros:** `name string`, `jobs ...Job`
- **Retornos:** `*BatchBuilder`

NewBatch creates a BatchBuilder with the given name and jobs.

**Métodos:**

```go
func (b *BatchBuilder) AllowFailures() *BatchBuilder
```

- **Retornos:** `*BatchBuilder`

AllowFailures allows the batch to continue processing remaining jobs even
after one or more jobs fail, instead of cancelling on the first error.

```go
func (b *BatchBuilder) Catch(fn func(BatchState, error)) *BatchBuilder
```

- **Parâmetros:** `fn func(BatchState, error)`
- **Retornos:** `*BatchBuilder`

Catch registers a callback invoked on the first job failure in the batch.

```go
func (b *BatchBuilder) Delay(d time.Duration) *BatchBuilder
```

- **Parâmetros:** `d time.Duration`
- **Retornos:** `*BatchBuilder`

Delay schedules all jobs in the batch with the given delay.

```go
func (b *BatchBuilder) Dispatch(ctx context.Context) (*Batch, error)
```

- **Parâmetros:** `ctx context.Context`
- **Retornos:** `*Batch`, `error`

Dispatch persists the initial BatchState, enqueues all jobs onto the queue
tagged with MetaBatchID, and returns a handle to track completion.

```go
func (b *BatchBuilder) Finally(fn func(BatchState)) *BatchBuilder
```

- **Parâmetros:** `fn func(BatchState)`
- **Retornos:** `*BatchBuilder`

Finally registers a callback always invoked when the batch finishes (whether
all jobs succeeded, some failed, or the batch was cancelled).

```go
func (b *BatchBuilder) MaxAttempts(n int) *BatchBuilder
```

- **Parâmetros:** `n int`
- **Retornos:** `*BatchBuilder`

MaxAttempts sets the max attempts for all jobs in the batch.

```go
func (b *BatchBuilder) OnQueue(name string) *BatchBuilder
```

- **Parâmetros:** `name string`
- **Retornos:** `*BatchBuilder`

OnQueue sets the logical queue name for all jobs in the batch.

```go
func (b *BatchBuilder) Then(fn func(BatchState)) *BatchBuilder
```

- **Parâmetros:** `fn func(BatchState)`
- **Retornos:** `*BatchBuilder`

Then registers a callback invoked when all jobs in the batch succeed without
failures or cancellation.

```go
func (b *BatchBuilder) WithClock(fn func() time.Time) *BatchBuilder
```

- **Parâmetros:** `fn func() time.Time`
- **Retornos:** `*BatchBuilder`

WithClock overrides the clock used for batch timestamps.

```go
func (b *BatchBuilder) WithDispatcher(d *Dispatcher) *BatchBuilder
```

- **Parâmetros:** `d *Dispatcher`
- **Retornos:** `*BatchBuilder`

WithDispatcher binds the BatchBuilder to a Dispatcher.

```go
func (b *BatchBuilder) WithMetadata(k, v string) *BatchBuilder
```

- **Parâmetros:** `k string`, `v string`
- **Retornos:** `*BatchBuilder`

WithMetadata attaches a key-value metadata pair to all jobs in the batch.

```go
func (b *BatchBuilder) WithQueue(q queue.Queue) *BatchBuilder
```

- **Parâmetros:** `q queue.Queue`
- **Retornos:** `*BatchBuilder`

WithQueue binds the BatchBuilder to a queue.Queue directly.
If WithDispatcher is also set, the Dispatcher takes precedence.

```go
func (b *BatchBuilder) WithStore(store BatchStore) *BatchBuilder
```

- **Parâmetros:** `store BatchStore`
- **Retornos:** `*BatchBuilder`

WithStore sets the BatchStore used to persist the batch state.

#### `type BatchState` (struct)

```go
type BatchState struct {
	ID         string     `json:"id"`
	Name       string     `json:"name"`
	Total      int        `json:"total"`
	Processed  int        `json:"processed"`
	Failed     int        `json:"failed"`
	Cancelled  bool       `json:"cancelled"`
	CreatedAt  time.Time  `json:"created_at"`
	FinishedAt *time.Time `json:"finished_at,omitempty"`
	Errors     []string   `json:"errors,omitempty"`
}
```

BatchState represents the tracked execution state of a Batch.

**Campos:**

- `ID` (`string`) — tag ``json:"id"``
- `Name` (`string`) — tag ``json:"name"``
- `Total` (`int`) — tag ``json:"total"``
- `Processed` (`int`) — tag ``json:"processed"``
- `Failed` (`int`) — tag ``json:"failed"``
- `Cancelled` (`bool`) — tag ``json:"cancelled"``
- `CreatedAt` (`time.Time`) — tag ``json:"created_at"``
- `FinishedAt` (`*time.Time`) — tag ``json:"finished_at,omitempty"``
- `Errors` (`[]string`) — tag ``json:"errors,omitempty"``

**Métodos:**

```go
func (s BatchState) Clone() BatchState
```

- **Retornos:** `BatchState`

Clone returns a deep copy of BatchState isolating FinishedAt and Errors.

```go
func (s BatchState) Finished() bool
```

- **Retornos:** `bool`

Finished reports whether the batch has reached a terminal state.

```go
func (s BatchState) HasFailures() bool
```

- **Retornos:** `bool`

HasFailures reports whether at least one job in the batch failed.

```go
func (s BatchState) Pending() int
```

- **Retornos:** `int`

Pending returns the number of jobs in the batch that have neither succeeded
nor failed yet.

#### `type BatchStore` (interface)

```go
type BatchStore interface {
	Create(ctx context.Context, state BatchState) error
	Get(ctx context.Context, id string) (BatchState, error)
	Update(ctx context.Context, state BatchState) error
}
```

BatchStore persists and retrieves BatchState snapshots.

**Métodos da interface:**

- `Create` (`func(ctx context.Context, state BatchState) error`)
- `Get` (`func(ctx context.Context, id string) (BatchState, error)`)
- `Update` (`func(ctx context.Context, state BatchState) error`)

#### `type Chain` (struct)

```go
type Chain struct {
	id          string
	jobs        []Job
	queueName   string
	maxAttempts int
	metadata    map[string]string
	onFailure   ChainFailureFunc
}
```

Chain executes or dispatches a sequence of Jobs in strict order.
If step i fails, subsequent steps are aborted and the optional OnFailure
callback is invoked with (i, err).

**Construtores:**

```go
func NewChain(jobs ...Job) *Chain
```

- **Parâmetros:** `jobs ...Job`
- **Retornos:** `*Chain`

NewChain creates a new Chain containing the provided jobs in strict order.

**Métodos:**

```go
func (c *Chain) Dispatch(ctx context.Context, dispatcher *Dispatcher) ([]queue.Job, error)
```

- **Parâmetros:** `ctx context.Context`, `dispatcher *Dispatcher`
- **Retornos:** `[]queue.Job`, `error`

Dispatch enqueues each job in the Chain in strict order using dispatcher,
tagging each job with MetaChainID and MetaChainStep metadata.
If dispatching step i fails, remaining steps are aborted, OnFailure(i, err)
is called when configured, and the jobs dispatched so far are returned alongside err.

```go
func (c *Chain) ID() string
```

- **Retornos:** `string`

ID returns the unique identifier generated for this Chain.

```go
func (c *Chain) Jobs() []Job
```

- **Retornos:** `[]Job`

Jobs returns a copy of the jobs configured in this Chain.

```go
func (c *Chain) MaxAttempts(n int) *Chain
```

- **Parâmetros:** `n int`
- **Retornos:** `*Chain`

MaxAttempts sets the max attempts applied to each job when dispatching the Chain.

```go
func (c *Chain) OnFailure(fn ChainFailureFunc) *Chain
```

- **Parâmetros:** `fn ChainFailureFunc`
- **Retornos:** `*Chain`

OnFailure registers a callback invoked if any step in the Chain fails.

```go
func (c *Chain) OnQueue(name string) *Chain
```

- **Parâmetros:** `name string`
- **Retornos:** `*Chain`

OnQueue sets the logical queue name applied when dispatching the Chain.

```go
func (c *Chain) Run(ctx context.Context, runner ChainRunner) error
```

- **Parâmetros:** `ctx context.Context`, `runner ChainRunner`
- **Retornos:** `error`

Run executes each job in the Chain sequentially using runner.
If ctx is cancelled or runner returns an error at step i, remaining steps are
skipped, OnFailure(i, err) is called when configured, and err is returned.

```go
func (c *Chain) WithMetadata(k, v string) *Chain
```

- **Parâmetros:** `k string`, `v string`
- **Retornos:** `*Chain`

WithMetadata attaches a key-value metadata pair to every job dispatched by the Chain.

#### `type ChainFailureFunc` (named)

```go
type ChainFailureFunc func(stepIndex int, err error)
```

ChainFailureFunc is invoked when a Chain step fails, receiving the zero-based
step index and the error returned by that step.

#### `type ChainRunner` (named)

```go
type ChainRunner func(ctx context.Context, job Job) error
```

ChainRunner executes a single Job step within a Chain.

#### `type Dispatcher` (struct)

```go
type Dispatcher struct {
	defaultQueue     queue.Queue
	defaultQueueName string
	queues           map[string]queue.Queue
	now              func() time.Time

	mu      sync.RWMutex
	batches BatchStore
}
```

Dispatcher dispatches typed Jobs onto a queue.Queue, automatically propagating
tenant context and supporting named queues, delays, retries, and batches.

**Construtores:**

```go
func NewDispatcher(q queue.Queue, opts ...DispatcherOption) *Dispatcher
```

- **Parâmetros:** `q queue.Queue`, `opts ...DispatcherOption`
- **Retornos:** `*Dispatcher`

NewDispatcher creates a Dispatcher backed by q and configured with opts.

**Métodos:**

```go
func (d *Dispatcher) BatchStore() BatchStore
```

- **Retornos:** `BatchStore`

BatchStore returns the BatchStore associated with the Dispatcher, lazily
initializing a MemoryBatchStore if none was configured.

```go
func (d *Dispatcher) Dispatch(ctx context.Context, job Job) *PendingDispatch
```

- **Parâmetros:** `ctx context.Context`, `job Job`
- **Retornos:** `*PendingDispatch`

Dispatch begins a fluent dispatch builder for job using ctx.

```go
func (d *Dispatcher) NewBatch(name string, jobs ...Job) *BatchBuilder
```

- **Parâmetros:** `name string`, `jobs ...Job`
- **Retornos:** `*BatchBuilder`

NewBatch creates a BatchBuilder pre-bound to this Dispatcher and its BatchStore.

```go
func (d *Dispatcher) Queue(name string) queue.Queue
```

- **Parâmetros:** `name string`
- **Retornos:** `queue.Queue`

Queue resolves the queue.Queue for the given logical queue name, falling back
to the default queue when no dedicated queue was registered for name.

#### `type DispatcherOption` (named)

```go
type DispatcherOption func(*Dispatcher)
```

DispatcherOption configures a Dispatcher.

**Construtores:**

```go
func WithBatchStore(store BatchStore) DispatcherOption
```

- **Parâmetros:** `store BatchStore`
- **Retornos:** `DispatcherOption`

WithBatchStore configures the BatchStore used by batches created through the
Dispatcher.

```go
func WithClock(fn func() time.Time) DispatcherOption
```

- **Parâmetros:** `fn func() time.Time`
- **Retornos:** `DispatcherOption`

WithClock overrides the clock used by Dispatcher for delayed scheduling and
batch timestamps.

```go
func WithDefaultQueueName(name string) DispatcherOption
```

- **Parâmetros:** `name string`
- **Retornos:** `DispatcherOption`

WithDefaultQueueName sets the default logical queue name recorded in job
metadata when OnQueue is not called explicitly.

```go
func WithNamedQueue(name string, q queue.Queue) DispatcherOption
```

- **Parâmetros:** `name string`, `q queue.Queue`
- **Retornos:** `DispatcherOption`

WithNamedQueue maps a logical queue name to a dedicated queue.Queue instance.
When OnQueue(name) matches a registered name, jobs are enqueued into that queue;
otherwise they fall back to the dispatcher's default queue with the name recorded
in Metadata[MetaQueue].

#### `type Job` (interface)

```go
type Job interface {
	JobType() string
}
```

Job represents a strongly typed background job that can be serialized to JSON
and dispatched onto a queue.Queue.

**Métodos da interface:**

- `JobType` (`func() string`)

#### `type MemoryBatchStore` (struct)

```go
type MemoryBatchStore struct {
	mu      sync.RWMutex
	batches map[string]BatchState
}
```

MemoryBatchStore is a thread-safe in-memory implementation of BatchStore.

**Construtores:**

```go
func NewMemoryBatchStore() *MemoryBatchStore
```

- **Retornos:** `*MemoryBatchStore`

NewMemoryBatchStore creates a new MemoryBatchStore.

**Métodos:**

```go
func (s *MemoryBatchStore) Create(ctx context.Context, state BatchState) error
```

- **Parâmetros:** `ctx context.Context`, `state BatchState`
- **Retornos:** `error`

Create stores a new BatchState snapshot.

```go
func (s *MemoryBatchStore) Get(ctx context.Context, id string) (BatchState, error)
```

- **Parâmetros:** `ctx context.Context`, `id string`
- **Retornos:** `BatchState`, `error`

Get returns a defensive copy of the BatchState for id, or ErrBatchNotFound.

```go
func (s *MemoryBatchStore) Update(ctx context.Context, state BatchState) error
```

- **Parâmetros:** `ctx context.Context`, `state BatchState`
- **Retornos:** `error`

Update replaces the stored BatchState for state.ID, or returns ErrBatchNotFound.

#### `type PendingDispatch` (struct)

```go
type PendingDispatch struct {
	dispatcher  *Dispatcher
	ctx         context.Context
	job         Job
	queueName   string
	delay       time.Duration
	maxAttempts int
	tenantID    string
	metadata    map[string]string
}
```

PendingDispatch is a fluent builder for enqueuing a typed Job onto a queue.Queue.

**Métodos:**

```go
func (p *PendingDispatch) Delay(d time.Duration) *PendingDispatch
```

- **Parâmetros:** `d time.Duration`
- **Retornos:** `*PendingDispatch`

Delay schedules the job to run after duration d from the dispatcher's clock.
Non-positive durations leave RunAt unset (immediate execution).

```go
func (p *PendingDispatch) MaxAttempts(n int) *PendingDispatch
```

- **Parâmetros:** `n int`
- **Retornos:** `*PendingDispatch`

MaxAttempts sets the maximum number of execution attempts for the job.

```go
func (p *PendingDispatch) OnQueue(name string) *PendingDispatch
```

- **Parâmetros:** `name string`
- **Retornos:** `*PendingDispatch`

OnQueue sets the logical queue name for the dispatched job.

```go
func (p *PendingDispatch) Send() (queue.Job, error)
```

- **Retornos:** `queue.Job`, `error`

Send serializes the Job to JSON, propagates tenant context if present, and
enqueues the resulting queue.Job.

```go
func (p *PendingDispatch) WithMetadata(k, v string) *PendingDispatch
```

- **Parâmetros:** `k string`, `v string`
- **Retornos:** `*PendingDispatch`

WithMetadata attaches a key-value metadata pair to the dispatched queue.Job.

```go
func (p *PendingDispatch) WithTenant(tenantID string) *PendingDispatch
```

- **Parâmetros:** `tenantID string`
- **Retornos:** `*PendingDispatch`

WithTenant sets an explicit tenant ID for the dispatched job, overriding any
tenant present in the dispatch context.

