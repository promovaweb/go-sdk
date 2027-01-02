# Referência Completa de API — `github.com/promovaweb/go-sdk/runtime/supervisor`

> Gerado automaticamente via AST por `gosdk apidoc --write`. Não edite manualmente.

- Voltar para o guia do módulo: [README.md](./README.md)
- Resumo: 1 pacote(s), 10 tipo(s), 9 função(ões), 9 método(s), 0 constante(s), 8 variável(is)

## Pacote `supervisor`

```go
import "github.com/promovaweb/go-sdk/runtime/supervisor"
```

Package supervisor orchestrates long-running services and workers in a single Go binary
with restart policies, exponential backoff with jitter, circuit breaking, panic recovery,
ordered graceful shutdown, and cross-process single-instance file locking.

Services are registered via Supervisor.Register with configurable ServiceOption modifiers
(WithRestartPolicy, WithBackoff, WithCircuitBreaker, WithOnStateChange) and executed
concurrently via Supervisor.Run. When the root context is cancelled, services are stopped
gracefully in reverse registration order within the configured shutdown timeout.

FileLock provides advisory cross-process mutual exclusion (Acquire, TryAcquire, Release)
backed by OS file locks, recording the holder PID and UTC timestamp so single-node binaries
avoid concurrent corruption of local SQLite databases or state directories.

### Variáveis e Erros

- `ErrAlreadyRunning`: ErrAlreadyRunning indicates Register or Run was called while Supervisor is already running.
- `ErrCircuitOpen`: ErrCircuitOpen indicates a service exceeded its maximum restarts within the configured window.
- `ErrDuplicateService`: ErrDuplicateService indicates a service with the same name is already registered.
- `ErrInvalidLockPath`: ErrInvalidLockPath indicates an empty or whitespace-only file lock path.
- `ErrInvalidServiceName`: ErrInvalidServiceName indicates an empty or whitespace-only service name.
- `ErrLockHeld`: ErrLockHeld indicates the file lock is currently held by another active lock handle or process.
- `ErrNilServiceFunc`: ErrNilServiceFunc indicates a nil ServiceFunc passed to Register.
- `ErrShutdownTimeout`: ErrShutdownTimeout indicates one or more services did not stop within the shutdown timeout.

### Tipos

#### `type FileLock` (struct)

```go
type FileLock struct {
	mu         sync.Mutex
	path       string
	file       *os.File
	pid        int
	acquiredAt time.Time
	released   bool
}
```

FileLock represents an exclusive cross-process file lock protecting a local resource
(such as an embedded SQLite database or state directory) from concurrent single-node execution.

**Construtores:**

```go
func Acquire(path string) (*FileLock, error)
```

- **Parâmetros:** `path string`
- **Retornos:** `*FileLock`, `error`

Acquire attempts to obtain an exclusive non-blocking cross-process lock at path.
It returns ErrLockHeld if another process or an active FileLock handle in the current process
already holds the lock.

```go
func TryAcquire(path string) (*FileLock, error)
```

- **Parâmetros:** `path string`
- **Retornos:** `*FileLock`, `error`

TryAcquire attempts to obtain an exclusive non-blocking cross-process lock at path.
Upon acquisition, it truncates the lock file and writes the current PID and UTC timestamp.
If the lock is already held, TryAcquire immediately returns ErrLockHeld without modifying the file.

**Métodos:**

```go
func (l *FileLock) AcquiredAt() time.Time
```

- **Retornos:** `time.Time`

AcquiredAt returns the UTC timestamp recorded when the lock was acquired.

```go
func (l *FileLock) PID() int
```

- **Retornos:** `int`

PID returns the process ID recorded when the lock was acquired.

```go
func (l *FileLock) Path() string
```

- **Retornos:** `string`

Path returns the normalized absolute filesystem path of the lock file.

```go
func (l *FileLock) Release() error
```

- **Retornos:** `error`

Release unlocks and closes the underlying OS file descriptor.
Calling Release multiple times is safe and idempotent.

#### `type LockMetadata` (struct)

```go
type LockMetadata struct {
	PID        int       `json:"pid"`
	AcquiredAt time.Time `json:"acquired_at"`
}
```

LockMetadata describes the diagnostic payload written inside an acquired lock file.

**Campos:**

- `PID` (`int`) — tag ``json:"pid"``
- `AcquiredAt` (`time.Time`) — tag ``json:"acquired_at"``

#### `type Option` (named)

```go
type Option func(*Supervisor)
```

Option configures global Supervisor behavior.

**Construtores:**

```go
func WithClock(clock func() time.Time) Option
```

- **Parâmetros:** `clock func() time.Time`
- **Retornos:** `Option`

WithClock overrides the time source used for timestamps, uptime calculation, and circuit-breaker
window tracking. Passing nil keeps time.Now.

```go
func WithShutdownTimeout(timeout time.Duration) Option
```

- **Parâmetros:** `timeout time.Duration`
- **Retornos:** `Option`

WithShutdownTimeout sets the maximum duration allowed for all services to stop gracefully
in reverse registration order after Run's context is cancelled. Default is 15 seconds.

#### `type PanicError` (struct)

```go
type PanicError struct {
	Service string
	Value   any
	Stack   []byte
}
```

PanicError wraps a recovered panic value from a running ServiceFunc so callers
can inspect it via errors.As without crashing the entire process.

**Campos:**

- `Service` (`string`)
- `Value` (`any`)
- `Stack` (`[]byte`)

**Métodos:**

```go
func (e *PanicError) Error() string
```

- **Retornos:** `string`

Error formats the recovered panic value and service name.

#### `type RestartPolicy` (named)

```go
type RestartPolicy string
```

RestartPolicy controls whether and when a terminated service should be restarted.

**Métodos:**

```go
func (p RestartPolicy) Valid() bool
```

- **Retornos:** `bool`

Valid reports whether p is one of the recognized RestartPolicy constants.

#### `type ServiceFunc` (named)

```go
type ServiceFunc func(ctx context.Context) error
```

ServiceFunc is the execution signature for a supervised worker or long-running service.
Implementations must respect ctx.Done() to support coordinated graceful shutdown.

#### `type ServiceHealth` (struct)

```go
type ServiceHealth struct {
	// Name is the unique identifier registered for the service.
	Name string `json:"name"`
	// State is the current lifecycle state (starting, running, restarting, stopped, failed).
	State ServiceState `json:"state"`
	// Restarts is the total number of restart attempts performed so far.
	Restarts int `json:"restarts"`
	// LastError holds the message of the most recent error or panic, if any.
	LastError string `json:"last_error,omitempty"`
	// StartedAt is the UTC timestamp of the most recent service start, or zero if not started yet.
	StartedAt time.Time `json:"started_at,omitempty"`
	// UpdatedAt is the UTC timestamp of the most recent state transition.
	UpdatedAt time.Time `json:"updated_at"`
	// Uptime is the elapsed duration while in StateRunning, or 0 when not currently running.
	Uptime time.Duration `json:"uptime"`
}
```

ServiceHealth captures a point-in-time health snapshot of an individual supervised service.

**Campos:**

- `Name` (`string`) — tag ``json:"name"``: Name is the unique identifier registered for the service.
- `State` (`ServiceState`) — tag ``json:"state"``: State is the current lifecycle state (starting, running, restarting, stopped, failed).
- `Restarts` (`int`) — tag ``json:"restarts"``: Restarts is the total number of restart attempts performed so far.
- `LastError` (`string`) — tag ``json:"last_error,omitempty"``: LastError holds the message of the most recent error or panic, if any.
- `StartedAt` (`time.Time`) — tag ``json:"started_at,omitempty"``: StartedAt is the UTC timestamp of the most recent service start, or zero if not started yet.
- `UpdatedAt` (`time.Time`) — tag ``json:"updated_at"``: UpdatedAt is the UTC timestamp of the most recent state transition.
- `Uptime` (`time.Duration`) — tag ``json:"uptime"``: Uptime is the elapsed duration while in StateRunning, or 0 when not currently running.

#### `type ServiceOption` (named)

```go
type ServiceOption func(*serviceConfig)
```

ServiceOption customizes the supervision behavior of an individual registered service.

**Construtores:**

```go
func WithBackoff(min, max time.Duration) ServiceOption
```

- **Parâmetros:** `min time.Duration`, `max time.Duration`
- **Retornos:** `ServiceOption`

WithBackoff configures the minimum and maximum exponential backoff delays between restarts.
Non-positive values are ignored; if max < min, max is clamped to min.

```go
func WithCircuitBreaker(maxRestarts int, window time.Duration) ServiceOption
```

- **Parâmetros:** `maxRestarts int`, `window time.Duration`
- **Retornos:** `ServiceOption`

WithCircuitBreaker trips the service into StateFailed with ErrCircuitOpen if more than
maxRestarts restart attempts occur within window. If maxRestarts <= 0 or window <= 0,
the circuit breaker is disabled.

```go
func WithOnStateChange(fn func(ServiceHealth)) ServiceOption
```

- **Parâmetros:** `fn func(ServiceHealth)`
- **Retornos:** `ServiceOption`

WithOnStateChange registers a callback invoked synchronously in order whenever the service
transitions state. The callback receives an immutable ServiceHealth snapshot.

```go
func WithRestartPolicy(policy RestartPolicy) ServiceOption
```

- **Parâmetros:** `policy RestartPolicy`
- **Retornos:** `ServiceOption`

WithRestartPolicy sets the RestartPolicy for the service.
Invalid values fall back to RestartOnFailure.

#### `type ServiceState` (named)

```go
type ServiceState string
```

ServiceState represents the lifecycle state of a managed service.

#### `type Supervisor` (struct)

```go
type Supervisor struct {
	mu              sync.RWMutex
	clock           func() time.Time
	shutdownTimeout time.Duration
	running         bool
	services        []*managedService
	byName          map[string]*managedService
}
```

Supervisor coordinates the lifecycle, automatic restarts, health reporting, and ordered
graceful shutdown of multiple named long-running services.

**Construtores:**

```go
func New(opts ...Option) *Supervisor
```

- **Parâmetros:** `opts ...Option`
- **Retornos:** `*Supervisor`

New constructs a Supervisor configured with the provided Option modifiers.

**Métodos:**

```go
func (s *Supervisor) HealthSnapshot() []ServiceHealth
```

- **Retornos:** `[]ServiceHealth`

HealthSnapshot returns a point-in-time health snapshot of all registered services,
ordered strictly by their registration sequence.

```go
func (s *Supervisor) Register(name string, fn ServiceFunc, opts ...ServiceOption) error
```

- **Parâmetros:** `name string`, `fn ServiceFunc`, `opts ...ServiceOption`
- **Retornos:** `error`

Register adds a named service to the Supervisor before Run is called.
Services are started concurrently when Run begins and stopped in reverse registration
order when Run's context is cancelled.

```go
func (s *Supervisor) Run(ctx context.Context) error
```

- **Parâmetros:** `ctx context.Context`
- **Retornos:** `error`

Run starts all registered services in isolated goroutines and supervises them until either:
  - ctx is cancelled (triggering reverse-order graceful shutdown within ShutdownTimeout), or
  - all registered services have naturally reached a terminal state (StateStopped or StateFailed).

If no services are registered, Run returns nil immediately (or ctx.Err() if ctx is already cancelled).
Any terminal service errors (such as ErrCircuitOpen, unrecovered failure under RestartNever, or
ErrShutdownTimeout) are combined via errors.Join and returned.

