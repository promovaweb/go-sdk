# Referência Completa de API — `github.com/promovaweb/go-sdk/infra/scheduler`

> Gerado automaticamente via AST por `gosdk apidoc --write`. Não edite manualmente.

- Voltar para o guia do módulo: [README.md](./README.md)
- Resumo: 1 pacote(s), 21 tipo(s), 25 função(ões), 22 método(s), 0 constante(s), 11 variável(is)

## Pacote `scheduler`

```go
import "github.com/promovaweb/go-sdk/infra/scheduler"
```

Package scheduler provides a distributed cron scheduler built on top of
cache.Store and queue.Queue using only the Go standard library.

### Variáveis e Erros

- `ErrDuplicateTask`: ErrDuplicateTask is returned when registering a task with a name already in use.
- `ErrInvalidCron`: ErrInvalidCron is returned when a cron expression cannot be parsed.
- `ErrInvalidLockKey`: ErrInvalidLockKey is returned when Acquire is called with an empty key.
- `ErrInvalidTableName`: ErrInvalidTableName is returned when an invalid SQL table identifier is configured.
- `ErrInvalidTask`: ErrInvalidTask is returned when a task name is empty or its callback is nil.
- `ErrNilDB`: ErrNilDB is returned when NewSQLExecutionStore is called with a nil *sql.DB.
- `ErrNilQueue`: ErrNilQueue is returned when RegisterJob is called with a nil queue.Queue.
- `ErrNilStore`: ErrNilStore is returned when CacheLocker is used with a nil cache.Store.
- `ErrRunNotFound`: ErrRunNotFound is returned when an execution record cannot be found by RunID.
- `ErrTaskNotFound`: ErrTaskNotFound is returned when an operation references an unregistered task name.
- `ErrTaskPanic`: ErrTaskPanic is wrapped when a scheduled task panics during execution.

### Funções

```go
func DailyAt(hour, minute int) string
```

- **Parâmetros:** `hour int`, `minute int`
- **Retornos:** `string`

DailyAt returns the cron expression that triggers every day at hour:minute.

```go
func EveryMinute() string
```

- **Retornos:** `string`

EveryMinute returns the cron expression that triggers every minute ("* * * * *").

```go
func Hourly() string
```

- **Retornos:** `string`

Hourly returns the cron expression that triggers at minute 0 of every hour ("0 * * * *").

```go
func Migrations() fs.FS
```

- **Retornos:** `fs.FS`

Migrations returns an fs.FS containing the embedded SQL migration files
for the scheduler execution history tables.

```go
func WeeklyOn(weekday time.Weekday, hour, minute int) string
```

- **Parâmetros:** `weekday time.Weekday`, `hour int`, `minute int`
- **Retornos:** `string`

WeeklyOn returns the cron expression that triggers every week on weekday at hour:minute.

### Tipos

#### `type ExecutionRecord` (struct)

```go
type ExecutionRecord struct {
	RunID      string
	TaskName   string
	Expression string
	Status     RunStatus
	StartedAt  time.Time
	FinishedAt time.Time
	Duration   time.Duration
	Attempt    int
	Error      string
	Output     string
	NextRunAt  time.Time
}
```

ExecutionRecord captures metadata and outcome for a single scheduled or triggered run.

**Campos:**

- `RunID` (`string`)
- `TaskName` (`string`)
- `Expression` (`string`)
- `Status` (`RunStatus`)
- `StartedAt` (`time.Time`)
- `FinishedAt` (`time.Time`)
- `Duration` (`time.Duration`)
- `Attempt` (`int`)
- `Error` (`string`)
- `Output` (`string`)
- `NextRunAt` (`time.Time`)

#### `type ExecutionStore` (interface)

```go
type ExecutionStore interface {
	Save(ctx context.Context, rec ExecutionRecord) error
	Get(ctx context.Context, runID string) (ExecutionRecord, error)
	List(ctx context.Context, filter RunFilter) ([]ExecutionRecord, error)
	Stats(ctx context.Context, taskName string) (TaskStats, error)
}
```

ExecutionStore persists and queries task execution history.

**Métodos da interface:**

- `Save` (`func(ctx context.Context, rec ExecutionRecord) error`)
- `Get` (`func(ctx context.Context, runID string) (ExecutionRecord, error)`)
- `List` (`func(ctx context.Context, filter RunFilter) ([]ExecutionRecord, error)`)
- `Stats` (`func(ctx context.Context, taskName string) (TaskStats, error)`)

#### `type Locker` (interface)

```go
type Locker interface {
	// Acquire attempts to claim key for the given ttl.
	// It returns (true, nil) when the lock is acquired, or (false, nil) when
	// key is already held and has not expired.
	Acquire(ctx context.Context, key string, ttl time.Duration) (bool, error)
}
```

Locker coordinates exclusive execution keys across scheduler ticks or replicas.

**Métodos da interface:**

- `Acquire` (`func(ctx context.Context, key string, ttl time.Duration) (bool, error)`): Acquire attempts to claim key for the given ttl.

**Construtores:**

```go
func CacheLocker(store cache.Store) Locker
```

- **Parâmetros:** `store cache.Store`
- **Retornos:** `Locker`

CacheLocker adapts a cache.Store to the Locker interface so multiple
scheduler replicas sharing the same cache backend avoid duplicate runs.

#### `type MemoryExecutionStore` (struct)

```go
type MemoryExecutionStore struct {
	mu      sync.RWMutex
	records []ExecutionRecord
	index   map[string]int
}
```

MemoryExecutionStore is a thread-safe in-memory ExecutionStore implementation.

**Construtores:**

```go
func NewMemoryExecutionStore() *MemoryExecutionStore
```

- **Retornos:** `*MemoryExecutionStore`

NewMemoryExecutionStore creates a new empty MemoryExecutionStore.

**Métodos:**

```go
func (m *MemoryExecutionStore) Get(ctx context.Context, runID string) (ExecutionRecord, error)
```

- **Parâmetros:** `ctx context.Context`, `runID string`
- **Retornos:** `ExecutionRecord`, `error`

Get retrieves an ExecutionRecord by RunID.

```go
func (m *MemoryExecutionStore) List(ctx context.Context, filter RunFilter) ([]ExecutionRecord, error)
```

- **Parâmetros:** `ctx context.Context`, `filter RunFilter`
- **Retornos:** `[]ExecutionRecord`, `error`

List returns execution records matching filter, ordered newest first.

```go
func (m *MemoryExecutionStore) Save(ctx context.Context, rec ExecutionRecord) error
```

- **Parâmetros:** `ctx context.Context`, `rec ExecutionRecord`
- **Retornos:** `error`

Save inserts or updates an ExecutionRecord keyed by RunID.

```go
func (m *MemoryExecutionStore) Stats(ctx context.Context, taskName string) (TaskStats, error)
```

- **Parâmetros:** `ctx context.Context`, `taskName string`
- **Retornos:** `TaskStats`, `error`

Stats computes aggregate execution metrics for taskName.

#### `type MemoryLocker` (struct)

```go
type MemoryLocker struct {
	mu      sync.Mutex
	entries map[string]lockEntry
	now     func() time.Time
}
```

MemoryLocker is a thread-safe in-memory implementation of Locker.

**Construtores:**

```go
func NewMemoryLocker(opts ...MemoryLockerOption) *MemoryLocker
```

- **Parâmetros:** `opts ...MemoryLockerOption`
- **Retornos:** `*MemoryLocker`

NewMemoryLocker creates a new thread-safe in-memory Locker.

**Métodos:**

```go
func (l *MemoryLocker) Acquire(ctx context.Context, key string, ttl time.Duration) (bool, error)
```

- **Parâmetros:** `ctx context.Context`, `key string`, `ttl time.Duration`
- **Retornos:** `bool`, `error`

Acquire claims key in memory for ttl if it is not currently held.

#### `type MemoryLockerOption` (named)

```go
type MemoryLockerOption func(*MemoryLocker)
```

MemoryLockerOption configures a MemoryLocker.

**Construtores:**

```go
func WithLockerClock(fn func() time.Time) MemoryLockerOption
```

- **Parâmetros:** `fn func() time.Time`
- **Retornos:** `MemoryLockerOption`

WithLockerClock overrides the time source used by MemoryLocker for TTL checks.

#### `type NotificationEvent` (struct)

```go
type NotificationEvent struct {
	Type      NotificationType
	TaskName  string
	Record    ExecutionRecord
	Err       error
	Timestamp time.Time
}
```

NotificationEvent is passed to the notifier callback configured via WithNotifier.

**Campos:**

- `Type` (`NotificationType`)
- `TaskName` (`string`)
- `Record` (`ExecutionRecord`)
- `Err` (`error`)
- `Timestamp` (`time.Time`)

#### `type NotificationType` (named)

```go
type NotificationType string
```

NotificationType identifies why a scheduler notification was emitted.

#### `type Option` (named)

```go
type Option func(*Scheduler)
```

Option configures a Scheduler created by New.

**Construtores:**

```go
func WithClock(fn func() time.Time) Option
```

- **Parâmetros:** `fn func() time.Time`
- **Retornos:** `Option`

WithClock overrides the time source used by the Scheduler.
When WithLocker is not set, the default MemoryLocker shares this clock.

```go
func WithExecutionStore(store ExecutionStore) Option
```

- **Parâmetros:** `store ExecutionStore`
- **Retornos:** `Option`

WithExecutionStore sets the ExecutionStore used to persist and query execution history.
Defaults to an internal MemoryExecutionStore.

```go
func WithLocation(loc *time.Location) Option
```

- **Parâmetros:** `loc *time.Location`
- **Retornos:** `Option`

WithLocation sets the time zone used to evaluate cron schedules and lock keys.
Defaults to time.UTC.

```go
func WithLockTTL(ttl time.Duration) Option
```

- **Parâmetros:** `ttl time.Duration`
- **Retornos:** `Option`

WithLockTTL overrides the TTL applied to anti-duplication lock keys.
Non-positive values are ignored. Defaults to 2 minutes.

```go
func WithLocker(l Locker) Option
```

- **Parâmetros:** `l Locker`
- **Retornos:** `Option`

WithLocker sets the Locker used to prevent duplicate task runs within the same minute.
Defaults to an internal MemoryLocker.

```go
func WithNotifier(fn func(ctx context.Context, ev NotificationEvent)) Option
```

- **Parâmetros:** `fn func(ctx context.Context, ev NotificationEvent)`
- **Retornos:** `Option`

WithNotifier registers a notification callback invoked on task failure,
recovery (first success after a failure), and optionally on every success
when WithNotifyOnSuccess(true) is configured.

```go
func WithNotifyOnSuccess(enabled bool) Option
```

- **Parâmetros:** `enabled bool`
- **Retornos:** `Option`

WithNotifyOnSuccess enables or disables NotifySuccess events for the configured notifier.
Defaults to false (only NotifyFailure and NotifyRecovery are emitted).

```go
func WithOnError(fn func(name string, err error)) Option
```

- **Parâmetros:** `fn func(name string, err error)`
- **Retornos:** `Option`

WithOnError registers a callback invoked whenever a task fails, panics,
or encounters a locker error during Tick.

```go
func WithTickInterval(d time.Duration) Option
```

- **Parâmetros:** `d time.Duration`
- **Retornos:** `Option`

WithTickInterval overrides how often Run evaluates scheduled tasks.
Non-positive values are ignored. Defaults to 1 second.

#### `type PlaceholderStyle` (named)

```go
type PlaceholderStyle int
```

PlaceholderStyle defines the SQL bind parameter syntax used by SQLExecutionStore.

#### `type RunFilter` (struct)

```go
type RunFilter struct {
	TaskName string
	Status   RunStatus
	Since    time.Time
	Until    time.Time
	Limit    int
	Offset   int
}
```

RunFilter filters execution history queries.

**Campos:**

- `TaskName` (`string`)
- `Status` (`RunStatus`)
- `Since` (`time.Time`)
- `Until` (`time.Time`)
- `Limit` (`int`)
- `Offset` (`int`)

#### `type RunStatus` (named)

```go
type RunStatus string
```

RunStatus represents the lifecycle state of a task execution.

#### `type SQLExecutionStore` (struct)

```go
type SQLExecutionStore struct {
	db          *sql.DB
	table       string
	placeholder PlaceholderStyle
}
```

SQLExecutionStore persists ExecutionRecord entries using database/sql.

**Construtores:**

```go
func NewSQLExecutionStore(db *sql.DB, opts ...SQLStoreOption) (*SQLExecutionStore, error)
```

- **Parâmetros:** `db *sql.DB`, `opts ...SQLStoreOption`
- **Retornos:** `*SQLExecutionStore`, `error`

NewSQLExecutionStore creates a SQLExecutionStore backed by db.

**Métodos:**

```go
func (s *SQLExecutionStore) Get(ctx context.Context, runID string) (ExecutionRecord, error)
```

- **Parâmetros:** `ctx context.Context`, `runID string`
- **Retornos:** `ExecutionRecord`, `error`

Get retrieves a single ExecutionRecord by RunID from SQL storage.

```go
func (s *SQLExecutionStore) List(ctx context.Context, filter RunFilter) ([]ExecutionRecord, error)
```

- **Parâmetros:** `ctx context.Context`, `filter RunFilter`
- **Retornos:** `[]ExecutionRecord`, `error`

List queries execution records matching filter, ordered by started_at DESC.

```go
func (s *SQLExecutionStore) Save(ctx context.Context, rec ExecutionRecord) error
```

- **Parâmetros:** `ctx context.Context`, `rec ExecutionRecord`
- **Retornos:** `error`

Save upserts rec into the SQL executions table.

```go
func (s *SQLExecutionStore) Stats(ctx context.Context, taskName string) (TaskStats, error)
```

- **Parâmetros:** `ctx context.Context`, `taskName string`
- **Retornos:** `TaskStats`, `error`

Stats aggregates execution statistics for taskName from SQL storage.

#### `type SQLStoreOption` (named)

```go
type SQLStoreOption func(*SQLExecutionStore)
```

SQLStoreOption configures a SQLExecutionStore.

**Construtores:**

```go
func WithPlaceholderStyle(style PlaceholderStyle) SQLStoreOption
```

- **Parâmetros:** `style PlaceholderStyle`
- **Retornos:** `SQLStoreOption`

WithPlaceholderStyle configures the SQL placeholder format (? or $1).

```go
func WithTableName(name string) SQLStoreOption
```

- **Parâmetros:** `name string`
- **Retornos:** `SQLStoreOption`

WithTableName overrides the SQL table name used by SQLExecutionStore.
Defaults to "scheduler_executions".

#### `type Schedule` (struct)

```go
type Schedule struct {
	expr        string
	minutes     [60]bool
	hours       [24]bool
	days        [32]bool // 1..31
	months      [13]bool // 1..12
	weekdays    [7]bool  // 0..6 (Sunday=0)
	domWildcard bool
	dowWildcard bool
}
```

Schedule represents a parsed 5-field cron expression
(minute, hour, day-of-month, month, day-of-week).

**Construtores:**

```go
func ParseCron(expr string) (*Schedule, error)
```

- **Parâmetros:** `expr string`
- **Retornos:** `*Schedule`, `error`

ParseCron parses a standard 5-field cron expression or one of the supported
shortcuts (@hourly, @daily, @weekly, @monthly).

**Métodos:**

```go
func (s *Schedule) Matches(t time.Time) bool
```

- **Parâmetros:** `t time.Time`
- **Retornos:** `bool`

Matches reports whether t satisfies the cron schedule in t's own time zone.

```go
func (s *Schedule) Next(after time.Time) time.Time
```

- **Parâmetros:** `after time.Time`
- **Retornos:** `time.Time`

Next returns the earliest time strictly after after (with seconds and
nanoseconds zeroed, in after's location) that matches the schedule.
If no match exists within 8 years (for example, February 31), it returns the zero time.

```go
func (s *Schedule) String() string
```

- **Retornos:** `string`

String returns the original cron expression used to build the Schedule.

#### `type Scheduler` (struct)

```go
type Scheduler struct {
	clock           func() time.Time
	loc             *time.Location
	locker          Locker
	customLocker    bool
	onError         func(name string, err error)
	lockTTL         time.Duration
	tickInterval    time.Duration
	execStore       ExecutionStore
	notifier        func(ctx context.Context, ev NotificationEvent)
	notifyOnSuccess bool

	runSeq atomic.Uint64

	mu        sync.RWMutex
	tasks     []*taskEntry
	taskIndex map[string]*taskEntry
}
```

Scheduler evaluates cron-scheduled tasks in a configured time zone,
prevents duplicate executions per minute via Locker, recovers from panics,
records execution history, supports operational controls (pause/resume/trigger),
and integrates directly with queue.Queue.

**Construtores:**

```go
func New(opts ...Option) *Scheduler
```

- **Parâmetros:** `opts ...Option`
- **Retornos:** `*Scheduler`

New creates a Scheduler configured with the provided options.

**Métodos:**

```go
func (s *Scheduler) GetTaskStats(ctx context.Context, taskName string) (TaskStats, error)
```

- **Parâmetros:** `ctx context.Context`, `taskName string`
- **Retornos:** `TaskStats`, `error`

GetTaskStats returns aggregated execution metrics for taskName.

```go
func (s *Scheduler) ListRuns(ctx context.Context, filter RunFilter) ([]ExecutionRecord, error)
```

- **Parâmetros:** `ctx context.Context`, `filter RunFilter`
- **Retornos:** `[]ExecutionRecord`, `error`

ListRuns queries execution history from the configured ExecutionStore.

```go
func (s *Scheduler) ListTasks() []TaskInfo
```

- **Retornos:** `[]TaskInfo`

ListTasks returns a snapshot of all registered tasks with their schedule,
pause state, next run time, and latest execution record.

```go
func (s *Scheduler) PauseTask(name string) error
```

- **Parâmetros:** `name string`
- **Retornos:** `error`

PauseTask pauses scheduled executions of the named task during Tick.

```go
func (s *Scheduler) Register(name, cronExpr string, fn func(context.Context) error, opts ...TaskOption) error
```

- **Parâmetros:** `name string`, `cronExpr string`, `fn func(context.Context) error`, `opts ...TaskOption`
- **Retornos:** `error`

Register adds a named cron task to the Scheduler.

```go
func (s *Scheduler) RegisterJob(name, cronExpr string, q queue.Queue, job queue.Job, opts ...TaskOption) error
```

- **Parâmetros:** `name string`, `cronExpr string`, `q queue.Queue`, `job queue.Job`, `opts ...TaskOption`
- **Retornos:** `error`

RegisterJob registers a cron task that enqueues a defensive clone of job into q
whenever cronExpr matches.

```go
func (s *Scheduler) ResumeTask(name string) error
```

- **Parâmetros:** `name string`
- **Retornos:** `error`

ResumeTask resumes scheduled executions of a previously paused task.

```go
func (s *Scheduler) Run(ctx context.Context) error
```

- **Parâmetros:** `ctx context.Context`
- **Retornos:** `error`

Run evaluates scheduled tasks on a loop until ctx is cancelled,
completing any in-flight Tick before returning nil.

```go
func (s *Scheduler) Tick(ctx context.Context) (TickReport, error)
```

- **Parâmetros:** `ctx context.Context`
- **Retornos:** `TickReport`, `error`

Tick evaluates all registered tasks against the current minute in the
Scheduler's location. Matching tasks acquire a lock keyed by
"<name>:<YYYYMMDDHHMM>" before running with panic recovery.

```go
func (s *Scheduler) TriggerNow(ctx context.Context, name string) (ExecutionRecord, error)
```

- **Parâmetros:** `ctx context.Context`, `name string`
- **Retornos:** `ExecutionRecord`, `error`

TriggerNow executes a registered task immediately, bypassing cron matching
and the per-minute deduplication lock.

#### `type TaskError` (struct)

```go
type TaskError struct {
	Name string
	Err  error
}
```

TaskError captures an error returned or recovered from a scheduled task.

**Campos:**

- `Name` (`string`)
- `Err` (`error`)

#### `type TaskInfo` (struct)

```go
type TaskInfo struct {
	Name       string
	Expression string
	Paused     bool
	NextRunAt  time.Time
	LastRun    *ExecutionRecord
}
```

TaskInfo describes the current configuration and latest execution state of a registered task.

**Campos:**

- `Name` (`string`)
- `Expression` (`string`)
- `Paused` (`bool`)
- `NextRunAt` (`time.Time`)
- `LastRun` (`*ExecutionRecord`)

#### `type TaskOption` (named)

```go
type TaskOption func(*taskEntry)
```

TaskOption configures per-task execution behavior in Register and RegisterJob.

**Construtores:**

```go
func WithMaxRetries(n int) TaskOption
```

- **Parâmetros:** `n int`
- **Retornos:** `TaskOption`

WithMaxRetries configures how many retry attempts a task performs after an initial failure.
Negative values are ignored. Defaults to 0 (no retries).

```go
func WithRetryDelay(d time.Duration) TaskOption
```

- **Parâmetros:** `d time.Duration`
- **Retornos:** `TaskOption`

WithRetryDelay configures the wait duration between retry attempts.
Negative values are ignored. Defaults to 0.

#### `type TaskStats` (struct)

```go
type TaskStats struct {
	TaskName    string
	TotalRuns   int64
	Succeeded   int64
	Failed      int64
	Panicked    int64
	SuccessRate float64
	AvgDuration time.Duration
	MaxDuration time.Duration
	LastError   string
}
```

TaskStats aggregates execution metrics for a single task.

**Campos:**

- `TaskName` (`string`)
- `TotalRuns` (`int64`)
- `Succeeded` (`int64`)
- `Failed` (`int64`)
- `Panicked` (`int64`)
- `SuccessRate` (`float64`)
- `AvgDuration` (`time.Duration`)
- `MaxDuration` (`time.Duration`)
- `LastError` (`string`)

#### `type TickReport` (struct)

```go
type TickReport struct {
	At        time.Time
	Evaluated int
	Matched   int
	Executed  []string
	Skipped   []string
	Failed    []TaskError
}
```

TickReport summarizes the outcome of a single Scheduler.Tick evaluation.

**Campos:**

- `At` (`time.Time`)
- `Evaluated` (`int`)
- `Matched` (`int`)
- `Executed` (`[]string`)
- `Skipped` (`[]string`)
- `Failed` (`[]TaskError`)

