# Referência Completa de API — `github.com/promovaweb/go-sdk/infra/workflow`

> Gerado automaticamente via AST por `gosdk apidoc --write`. Não edite manualmente.

- Voltar para o guia do módulo: [README.md](./README.md)
- Resumo: 1 pacote(s), 10 tipo(s), 8 função(ões), 10 método(s), 0 constante(s), 4 variável(is)

## Pacote `workflow`

```go
import "github.com/promovaweb/go-sdk/infra/workflow"
```

Package workflow provides a pure standard-library engine for sequential and
parallel workflows with Saga rollback compensation, per-step timeouts, and
execution state persistence.

### Variáveis e Erros

- `ErrEmptyWorkflow`: ErrEmptyWorkflow is returned when Execute receives a Definition with no steps.
- `ErrInvalidStep`: ErrInvalidStep is returned when a step has an empty name, a nil Run function,
- `ErrNilDefinition`: ErrNilDefinition is returned when Execute receives a nil workflow Definition.
- `ErrNotFound`: ErrNotFound is returned when an execution report does not exist in a StateStore.

### Funções

```go
func TenantIDFromContext(ctx context.Context) string
```

- **Parâmetros:** `ctx context.Context`
- **Retornos:** `string`

TenantIDFromContext returns the tenant identifier stored in ctx, or an empty
string if none is set.

```go
func WithTenantID(ctx context.Context, tenantID string) context.Context
```

- **Parâmetros:** `ctx context.Context`, `tenantID string`
- **Retornos:** `context.Context`

WithTenantID attaches a tenant identifier to ctx so Engine.Execute records it
in ExecutionReport.TenantID.

### Tipos

#### `type Definition` (struct)

```go
type Definition struct {
	name   string
	stages []stage
}
```

Definition describes the ordered stages (sequential and parallel) of a workflow.
A constructed Definition is safe for concurrent reuse across Engine.Execute calls
as long as no further Step or Parallel calls mutate it.

**Construtores:**

```go
func New(name string) *Definition
```

- **Parâmetros:** `name string`
- **Retornos:** `*Definition`

New creates a new workflow Definition with the given name.

**Métodos:**

```go
func (d *Definition) Name() string
```

- **Retornos:** `string`

Name returns the workflow name.

```go
func (d *Definition) Parallel(name string, steps ...Step) *Definition
```

- **Parâmetros:** `name string`, `steps ...Step`
- **Retornos:** `*Definition`

Parallel appends a parallel stage containing sub-steps that execute concurrently
and returns the receiver for fluent chaining.

```go
func (d *Definition) Step(s Step) *Definition
```

- **Parâmetros:** `s Step`
- **Retornos:** `*Definition`

Step appends a sequential step to the workflow definition and returns the receiver
for fluent chaining.

#### `type Engine` (struct)

```go
type Engine struct {
	store StateStore
	idGen func() string
}
```

Engine executes workflow definitions with sequential/parallel orchestration,
per-step timeouts, Saga compensation rollback, and optional state persistence.

**Construtores:**

```go
func NewEngine(opts ...EngineOption) *Engine
```

- **Parâmetros:** `opts ...EngineOption`
- **Retornos:** `*Engine`

NewEngine creates a new Engine with the provided options.

**Métodos:**

```go
func (e *Engine) Execute(ctx context.Context, def *Definition, initial map[string]any) (ExecutionReport, error)
```

- **Parâmetros:** `ctx context.Context`, `def *Definition`, `initial map[string]any`
- **Retornos:** `ExecutionReport`, `error`

Execute runs def with the given context and initial state values.
If any step fails or the context is canceled, previously completed steps with a
Compensate function are rolled back in reverse order.

#### `type EngineOption` (named)

```go
type EngineOption func(*Engine)
```

EngineOption configures an Engine instance.

**Construtores:**

```go
func WithIDGenerator(fn func() string) EngineOption
```

- **Parâmetros:** `fn func() string`
- **Retornos:** `EngineOption`

WithIDGenerator overrides the function used to generate execution IDs.

```go
func WithStore(store StateStore) EngineOption
```

- **Parâmetros:** `store StateStore`
- **Retornos:** `EngineOption`

WithStore attaches a StateStore to persist execution reports throughout the
workflow lifecycle.

#### `type ExecutionReport` (struct)

```go
type ExecutionReport struct {
	ID           string       `json:"id"`
	WorkflowName string       `json:"workflow_name"`
	TenantID     string       `json:"tenant_id,omitempty"`
	Status       Status       `json:"status"`
	StartedAt    time.Time    `json:"started_at"`
	FinishedAt   time.Time    `json:"finished_at,omitempty"`
	Steps        []StepReport `json:"steps,omitempty"`
	Error        string       `json:"error,omitempty"`
}
```

ExecutionReport records the full outcome of a workflow execution.

**Campos:**

- `ID` (`string`) — tag ``json:"id"``
- `WorkflowName` (`string`) — tag ``json:"workflow_name"``
- `TenantID` (`string`) — tag ``json:"tenant_id,omitempty"``
- `Status` (`Status`) — tag ``json:"status"``
- `StartedAt` (`time.Time`) — tag ``json:"started_at"``
- `FinishedAt` (`time.Time`) — tag ``json:"finished_at,omitempty"``
- `Steps` (`[]StepReport`) — tag ``json:"steps,omitempty"``
- `Error` (`string`) — tag ``json:"error,omitempty"``

#### `type MemoryStateStore` (struct)

```go
type MemoryStateStore struct {
	mu      sync.RWMutex
	reports map[string]ExecutionReport
}
```

MemoryStateStore is an in-memory, concurrency-safe implementation of StateStore.

**Construtores:**

```go
func NewMemoryStateStore() *MemoryStateStore
```

- **Retornos:** `*MemoryStateStore`

NewMemoryStateStore creates an empty MemoryStateStore.

**Métodos:**

```go
func (m *MemoryStateStore) Get(ctx context.Context, id string) (ExecutionReport, error)
```

- **Parâmetros:** `ctx context.Context`, `id string`
- **Retornos:** `ExecutionReport`, `error`

Get returns a defensive copy of the stored report for id, or ErrNotFound.

```go
func (m *MemoryStateStore) Save(ctx context.Context, report ExecutionReport) error
```

- **Parâmetros:** `ctx context.Context`, `report ExecutionReport`
- **Retornos:** `error`

Save stores a defensive copy of report indexed by report.ID.

#### `type State` (struct)

```go
type State struct {
	mu     sync.RWMutex
	values map[string]any
}
```

State is a concurrency-safe key-value container shared across workflow steps
within a single execution.

**Construtores:**

```go
func NewState(initial map[string]any) *State
```

- **Parâmetros:** `initial map[string]any`
- **Retornos:** `*State`

NewState creates a State initialized with a shallow copy of initial.

**Métodos:**

```go
func (s *State) Delete(key string)
```

- **Parâmetros:** `key string`

Delete removes key from the state. It is a no-op if key does not exist.

```go
func (s *State) Get(key string) (any, bool)
```

- **Parâmetros:** `key string`
- **Retornos:** `any`, `bool`

Get retrieves the value associated with key and reports whether it was present.

```go
func (s *State) Set(key string, value any)
```

- **Parâmetros:** `key string`, `value any`

Set stores value under key.

```go
func (s *State) Snapshot() map[string]any
```

- **Retornos:** `map[string]any`

Snapshot returns a defensive shallow copy of all key-value pairs in the state.

#### `type StateStore` (interface)

```go
type StateStore interface {
	// Save stores or updates an ExecutionReport.
	Save(ctx context.Context, report ExecutionReport) error
	// Get retrieves an ExecutionReport by execution ID, returning ErrNotFound if absent.
	Get(ctx context.Context, id string) (ExecutionReport, error)
}
```

StateStore persists and retrieves workflow execution reports.

**Métodos da interface:**

- `Save` (`func(ctx context.Context, report ExecutionReport) error`): Save stores or updates an ExecutionReport.
- `Get` (`func(ctx context.Context, id string) (ExecutionReport, error)`): Get retrieves an ExecutionReport by execution ID, returning ErrNotFound if absent.

#### `type Status` (named)

```go
type Status string
```

Status represents the lifecycle state of a workflow execution or individual step.

#### `type Step` (struct)

```go
type Step struct {
	// Name uniquely identifies the step in execution reports.
	Name string
	// Timeout optionally bounds the execution duration of Run and Compensate.
	Timeout time.Duration
	// Run executes the forward action of the step.
	Run func(ctx context.Context, state *State) error
	// Compensate optionally reverts the effect of Run when a subsequent step fails.
	Compensate func(ctx context.Context, state *State) error
}
```

Step defines a single unit of work inside a workflow.

**Campos:**

- `Name` (`string`): Name uniquely identifies the step in execution reports.
- `Timeout` (`time.Duration`): Timeout optionally bounds the execution duration of Run and Compensate.
- `Run` (`func(ctx context.Context, state *State) error`): Run executes the forward action of the step.
- `Compensate` (`func(ctx context.Context, state *State) error`): Compensate optionally reverts the effect of Run when a subsequent step fails.

#### `type StepReport` (struct)

```go
type StepReport struct {
	Name              string    `json:"name"`
	Status            Status    `json:"status"`
	StartedAt         time.Time `json:"started_at"`
	FinishedAt        time.Time `json:"finished_at,omitempty"`
	Error             string    `json:"error,omitempty"`
	CompensationError string    `json:"compensation_error,omitempty"`
}
```

StepReport records the outcome and timing of a single workflow step.

**Campos:**

- `Name` (`string`) — tag ``json:"name"``
- `Status` (`Status`) — tag ``json:"status"``
- `StartedAt` (`time.Time`) — tag ``json:"started_at"``
- `FinishedAt` (`time.Time`) — tag ``json:"finished_at,omitempty"``
- `Error` (`string`) — tag ``json:"error,omitempty"``
- `CompensationError` (`string`) — tag ``json:"compensation_error,omitempty"``

