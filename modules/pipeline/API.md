# Referência Completa de API — `github.com/promovaweb/go-sdk/modules/pipeline`

> Gerado automaticamente via AST por `gosdk apidoc --write`. Não edite manualmente.

- Voltar para o guia do módulo: [README.md](./README.md)
- Resumo: 1 pacote(s), 16 tipo(s), 7 função(ões), 27 método(s), 0 constante(s), 11 variável(is)

## Pacote `pipeline`

```go
import "github.com/promovaweb/go-sdk/modules/pipeline"
```

Package pipeline provides a multi-tenant sales and operational funnel domain
module with stages, probabilities, deals, transition history, and exact
cent-based weighted summaries.

### Variáveis e Erros

- `ErrDealClosed`: ErrDealClosed indicates that a mutation was attempted on an already closed deal.
- `ErrDealNotFound`: ErrDealNotFound indicates that the requested deal does not exist in the tenant.
- `ErrInvalidName`: ErrInvalidName indicates that a pipeline or stage name is empty.
- `ErrInvalidPosition`: ErrInvalidPosition indicates that a stage position is negative.
- `ErrInvalidProbability`: ErrInvalidProbability indicates that a stage probability is outside 0..100.
- `ErrInvalidTitle`: ErrInvalidTitle indicates that a deal title is empty.
- `ErrInvalidValue`: ErrInvalidValue indicates that a deal value in cents is negative.
- `ErrNilDB`: ErrNilDB is returned when NewSQLStore is called with a nil *sql.DB.
- `ErrPipelineNotFound`: ErrPipelineNotFound indicates that the requested pipeline does not exist in the tenant.
- `ErrStageMismatch`: ErrStageMismatch indicates that a stage does not belong to the deal's pipeline.
- `ErrStageNotFound`: ErrStageNotFound indicates that the requested stage does not exist in the tenant.

### Funções

```go
func Migrations() fs.FS
```

- **Retornos:** `fs.FS`

Migrations returns an fs.FS containing the embedded SQL migration files
compatible with infra/db.Migrator.

### Tipos

#### `type AddStageInput` (struct)

```go
type AddStageInput struct {
	PipelineID  string
	Name        string
	Position    int
	Probability int
}
```

AddStageInput holds parameters for adding a stage to a pipeline.

**Campos:**

- `PipelineID` (`string`)
- `Name` (`string`)
- `Position` (`int`)
- `Probability` (`int`)

#### `type CreateDealInput` (struct)

```go
type CreateDealInput struct {
	PipelineID string
	StageID    string
	Title      string
	ValueCents int64
	Currency   string
	OwnerID    string
	Metadata   map[string]string
}
```

CreateDealInput holds parameters for creating a deal in a pipeline stage.

**Campos:**

- `PipelineID` (`string`)
- `StageID` (`string`)
- `Title` (`string`)
- `ValueCents` (`int64`)
- `Currency` (`string`)
- `OwnerID` (`string`)
- `Metadata` (`map[string]string`)

#### `type CreatePipelineInput` (struct)

```go
type CreatePipelineInput struct {
	Name     string
	Currency string
}
```

CreatePipelineInput holds parameters for creating a pipeline.

**Campos:**

- `Name` (`string`)
- `Currency` (`string`)

#### `type Deal` (struct)

```go
type Deal struct {
	ID         string            `json:"id"`
	TenantID   string            `json:"tenant_id"`
	PipelineID string            `json:"pipeline_id"`
	StageID    string            `json:"stage_id"`
	Title      string            `json:"title"`
	ValueCents int64             `json:"value_cents"`
	Currency   string            `json:"currency"`
	Status     DealStatus        `json:"status"`
	OwnerID    string            `json:"owner_id,omitempty"`
	LostReason string            `json:"lost_reason,omitempty"`
	ClosedAt   *time.Time        `json:"closed_at,omitempty"`
	History    []Transition      `json:"history,omitempty"`
	Metadata   map[string]string `json:"metadata,omitempty"`
	CreatedAt  time.Time         `json:"created_at"`
	UpdatedAt  time.Time         `json:"updated_at"`
}
```

Deal represents an opportunity tracked inside a pipeline.

**Campos:**

- `ID` (`string`) — tag ``json:"id"``
- `TenantID` (`string`) — tag ``json:"tenant_id"``
- `PipelineID` (`string`) — tag ``json:"pipeline_id"``
- `StageID` (`string`) — tag ``json:"stage_id"``
- `Title` (`string`) — tag ``json:"title"``
- `ValueCents` (`int64`) — tag ``json:"value_cents"``
- `Currency` (`string`) — tag ``json:"currency"``
- `Status` (`DealStatus`) — tag ``json:"status"``
- `OwnerID` (`string`) — tag ``json:"owner_id,omitempty"``
- `LostReason` (`string`) — tag ``json:"lost_reason,omitempty"``
- `ClosedAt` (`*time.Time`) — tag ``json:"closed_at,omitempty"``
- `History` (`[]Transition`) — tag ``json:"history,omitempty"``
- `Metadata` (`map[string]string`) — tag ``json:"metadata,omitempty"``
- `CreatedAt` (`time.Time`) — tag ``json:"created_at"``
- `UpdatedAt` (`time.Time`) — tag ``json:"updated_at"``

**Métodos:**

```go
func (d Deal) Clone() Deal
```

- **Retornos:** `Deal`

Clone returns a deep copy of the deal so callers cannot mutate internal state.

#### `type DealStatus` (named)

```go
type DealStatus string
```

DealStatus represents the lifecycle state of a deal.

#### `type MemoryStore` (struct)

```go
type MemoryStore struct {
	mu      sync.RWMutex
	tenants map[string]*tenantBucket
}
```

MemoryStore is a thread-safe, tenant-isolated in-memory Store implementation.

**Construtores:**

```go
func NewMemoryStore() *MemoryStore
```

- **Retornos:** `*MemoryStore`

NewMemoryStore creates an empty MemoryStore.

**Métodos:**

```go
func (m *MemoryStore) GetDeal(_ context.Context, tenantID, dealID string) (Deal, error)
```

- **Parâmetros:** `_ context.Context`, `tenantID string`, `dealID string`
- **Retornos:** `Deal`, `error`

GetDeal retrieves a defensive clone of a deal by ID within tenantID.

```go
func (m *MemoryStore) GetPipeline(_ context.Context, tenantID, pipelineID string) (Pipeline, error)
```

- **Parâmetros:** `_ context.Context`, `tenantID string`, `pipelineID string`
- **Retornos:** `Pipeline`, `error`

GetPipeline retrieves a pipeline by ID within tenantID.

```go
func (m *MemoryStore) GetStage(_ context.Context, tenantID, stageID string) (Stage, error)
```

- **Parâmetros:** `_ context.Context`, `tenantID string`, `stageID string`
- **Retornos:** `Stage`, `error`

GetStage retrieves a stage by ID within tenantID.

```go
func (m *MemoryStore) ListDeals(_ context.Context, tenantID, pipelineID string) ([]Deal, error)
```

- **Parâmetros:** `_ context.Context`, `tenantID string`, `pipelineID string`
- **Retornos:** `[]Deal`, `error`

ListDeals returns defensive clones of all deals for pipelineID within tenantID sorted by CreatedAt then ID.

```go
func (m *MemoryStore) ListPipelines(_ context.Context, tenantID string) ([]Pipeline, error)
```

- **Parâmetros:** `_ context.Context`, `tenantID string`
- **Retornos:** `[]Pipeline`, `error`

ListPipelines returns all pipelines for tenantID sorted by CreatedAt then ID.

```go
func (m *MemoryStore) ListStages(_ context.Context, tenantID, pipelineID string) ([]Stage, error)
```

- **Parâmetros:** `_ context.Context`, `tenantID string`, `pipelineID string`
- **Retornos:** `[]Stage`, `error`

ListStages returns all stages of pipelineID within tenantID sorted by Position then ID.

```go
func (m *MemoryStore) SaveDeal(_ context.Context, d Deal) error
```

- **Parâmetros:** `_ context.Context`, `d Deal`
- **Retornos:** `error`

SaveDeal stores or updates a defensive clone of a deal inside its tenant partition.

```go
func (m *MemoryStore) SavePipeline(_ context.Context, p Pipeline) error
```

- **Parâmetros:** `_ context.Context`, `p Pipeline`
- **Retornos:** `error`

SavePipeline stores or updates a pipeline inside its tenant partition.

```go
func (m *MemoryStore) SaveStage(_ context.Context, s Stage) error
```

- **Parâmetros:** `_ context.Context`, `s Stage`
- **Retornos:** `error`

SaveStage stores or updates a stage inside its tenant partition.

#### `type Option` (named)

```go
type Option func(*Service)
```

Option configures a Service.

**Construtores:**

```go
func WithClock(fn func() time.Time) Option
```

- **Parâmetros:** `fn func() time.Time`
- **Retornos:** `Option`

WithClock overrides the clock used for timestamps (defaults to time.Now().UTC()).

```go
func WithIDGenerator(fn func(prefix string) string) Option
```

- **Parâmetros:** `fn func(prefix string) string`
- **Retornos:** `Option`

WithIDGenerator overrides the ID generator (receives a prefix such as "pip", "stg", or "dl").

#### `type Pipeline` (struct)

```go
type Pipeline struct {
	ID        string    `json:"id"`
	TenantID  string    `json:"tenant_id"`
	Name      string    `json:"name"`
	Currency  string    `json:"currency"`
	CreatedAt time.Time `json:"created_at"`
}
```

Pipeline represents a multi-tenant funnel with ordered stages.

**Campos:**

- `ID` (`string`) — tag ``json:"id"``
- `TenantID` (`string`) — tag ``json:"tenant_id"``
- `Name` (`string`) — tag ``json:"name"``
- `Currency` (`string`) — tag ``json:"currency"``
- `CreatedAt` (`time.Time`) — tag ``json:"created_at"``

#### `type SQLOption` (named)

```go
type SQLOption func(*SQLStore)
```

SQLOption configures a SQLStore.

**Construtores:**

```go
func WithPostgresPlaceholders() SQLOption
```

- **Retornos:** `SQLOption`

WithPostgresPlaceholders configures SQLStore to rewrite ? placeholders into
PostgreSQL $1, $2, ... numbered parameters.

#### `type SQLStore` (struct)

```go
type SQLStore struct {
	db       *sql.DB
	postgres bool
}
```

SQLStore implements Store over *sql.DB using standard SQL with zero CGO.

**Construtores:**

```go
func NewSQLStore(db *sql.DB, opts ...SQLOption) (*SQLStore, error)
```

- **Parâmetros:** `db *sql.DB`, `opts ...SQLOption`
- **Retornos:** `*SQLStore`, `error`

NewSQLStore constructs a SQLStore backed by db.

**Métodos:**

```go
func (s *SQLStore) GetDeal(ctx context.Context, tenantID, dealID string) (Deal, error)
```

- **Parâmetros:** `ctx context.Context`, `tenantID string`, `dealID string`
- **Retornos:** `Deal`, `error`

GetDeal retrieves a deal by ID within tenantID.

```go
func (s *SQLStore) GetPipeline(ctx context.Context, tenantID, pipelineID string) (Pipeline, error)
```

- **Parâmetros:** `ctx context.Context`, `tenantID string`, `pipelineID string`
- **Retornos:** `Pipeline`, `error`

GetPipeline retrieves a pipeline by ID within tenantID.

```go
func (s *SQLStore) GetStage(ctx context.Context, tenantID, stageID string) (Stage, error)
```

- **Parâmetros:** `ctx context.Context`, `tenantID string`, `stageID string`
- **Retornos:** `Stage`, `error`

GetStage retrieves a stage by ID within tenantID.

```go
func (s *SQLStore) ListDeals(ctx context.Context, tenantID, pipelineID string) ([]Deal, error)
```

- **Parâmetros:** `ctx context.Context`, `tenantID string`, `pipelineID string`
- **Retornos:** `[]Deal`, `error`

ListDeals returns all deals for pipelineID within tenantID sorted by CreatedAt then ID.

```go
func (s *SQLStore) ListPipelines(ctx context.Context, tenantID string) ([]Pipeline, error)
```

- **Parâmetros:** `ctx context.Context`, `tenantID string`
- **Retornos:** `[]Pipeline`, `error`

ListPipelines returns all pipelines for tenantID sorted by CreatedAt then ID.

```go
func (s *SQLStore) ListStages(ctx context.Context, tenantID, pipelineID string) ([]Stage, error)
```

- **Parâmetros:** `ctx context.Context`, `tenantID string`, `pipelineID string`
- **Retornos:** `[]Stage`, `error`

ListStages returns all stages of pipelineID within tenantID sorted by Position then ID.

```go
func (s *SQLStore) SaveDeal(ctx context.Context, d Deal) error
```

- **Parâmetros:** `ctx context.Context`, `d Deal`
- **Retornos:** `error`

SaveDeal stores or updates a deal inside its tenant partition.

```go
func (s *SQLStore) SavePipeline(ctx context.Context, p Pipeline) error
```

- **Parâmetros:** `ctx context.Context`, `p Pipeline`
- **Retornos:** `error`

SavePipeline stores or updates a pipeline inside its tenant partition.

```go
func (s *SQLStore) SaveStage(ctx context.Context, st Stage) error
```

- **Parâmetros:** `ctx context.Context`, `st Stage`
- **Retornos:** `error`

SaveStage stores or updates a stage inside its tenant partition.

#### `type Service` (struct)

```go
type Service struct {
	store Store
	now   func() time.Time
	newID func(prefix string) string
}
```

Service manages pipelines, stages, deals, transitions, and weighted summaries.
All operations are fail-closed and require a valid tenant in ctx.

**Construtores:**

```go
func NewService(store Store, opts ...Option) *Service
```

- **Parâmetros:** `store Store`, `opts ...Option`
- **Retornos:** `*Service`

NewService constructs a Service backed by store. If store is nil, NewMemoryStore() is used.

**Métodos:**

```go
func (s *Service) AddStage(ctx context.Context, in AddStageInput) (Stage, error)
```

- **Parâmetros:** `ctx context.Context`, `in AddStageInput`
- **Retornos:** `Stage`, `error`

AddStage adds a stage to an existing pipeline within the tenant in ctx.

```go
func (s *Service) CreateDeal(ctx context.Context, in CreateDealInput) (Deal, error)
```

- **Parâmetros:** `ctx context.Context`, `in CreateDealInput`
- **Retornos:** `Deal`, `error`

CreateDeal creates an open deal in the specified pipeline and stage within the tenant in ctx.

```go
func (s *Service) CreatePipeline(ctx context.Context, in CreatePipelineInput) (Pipeline, error)
```

- **Parâmetros:** `ctx context.Context`, `in CreatePipelineInput`
- **Retornos:** `Pipeline`, `error`

CreatePipeline creates a new pipeline scoped to the tenant in ctx.

```go
func (s *Service) GetDeal(ctx context.Context, dealID string) (Deal, error)
```

- **Parâmetros:** `ctx context.Context`, `dealID string`
- **Retornos:** `Deal`, `error`

GetDeal retrieves a deal by ID within the tenant in ctx.

```go
func (s *Service) Lose(ctx context.Context, dealID, reason string) (Deal, error)
```

- **Parâmetros:** `ctx context.Context`, `dealID string`, `reason string`
- **Retornos:** `Deal`, `error`

Lose marks an open deal as lost with reason and records a closing Transition.
Returns ErrDealClosed if the deal is already closed.

```go
func (s *Service) MoveStage(ctx context.Context, dealID, toStageID, note string) (Deal, error)
```

- **Parâmetros:** `ctx context.Context`, `dealID string`, `toStageID string`, `note string`
- **Retornos:** `Deal`, `error`

MoveStage moves an open deal to toStageID within the same pipeline and records a Transition.
Returns ErrDealClosed if the deal is already won or lost.

```go
func (s *Service) Summary(ctx context.Context, pipelineID string) (Summary, error)
```

- **Parâmetros:** `ctx context.Context`, `pipelineID string`
- **Retornos:** `Summary`, `error`

Summary computes exact cent-based metrics for a pipeline using integer arithmetic only.
WeightedValueCents for each open deal is (deal.ValueCents * int64(stage.Probability)) / 100.

```go
func (s *Service) Win(ctx context.Context, dealID, note string) (Deal, error)
```

- **Parâmetros:** `ctx context.Context`, `dealID string`, `note string`
- **Retornos:** `Deal`, `error`

Win marks an open deal as won and records a closing Transition.
Returns ErrDealClosed if the deal is already closed.

#### `type Stage` (struct)

```go
type Stage struct {
	ID          string `json:"id"`
	TenantID    string `json:"tenant_id"`
	PipelineID  string `json:"pipeline_id"`
	Name        string `json:"name"`
	Position    int    `json:"position"`
	Probability int    `json:"probability"`
}
```

Stage represents an ordered step inside a pipeline with a win probability (0..100).

**Campos:**

- `ID` (`string`) — tag ``json:"id"``
- `TenantID` (`string`) — tag ``json:"tenant_id"``
- `PipelineID` (`string`) — tag ``json:"pipeline_id"``
- `Name` (`string`) — tag ``json:"name"``
- `Position` (`int`) — tag ``json:"position"``
- `Probability` (`int`) — tag ``json:"probability"``

#### `type StageSummary` (struct)

```go
type StageSummary struct {
	StageID            string `json:"stage_id"`
	StageName          string `json:"stage_name"`
	Position           int    `json:"position"`
	Probability        int    `json:"probability"`
	OpenCount          int    `json:"open_count"`
	OpenValueCents     int64  `json:"open_value_cents"`
	WeightedValueCents int64  `json:"weighted_value_cents"`
}
```

StageSummary aggregates open deal metrics for a single stage using exact integer cents.

**Campos:**

- `StageID` (`string`) — tag ``json:"stage_id"``
- `StageName` (`string`) — tag ``json:"stage_name"``
- `Position` (`int`) — tag ``json:"position"``
- `Probability` (`int`) — tag ``json:"probability"``
- `OpenCount` (`int`) — tag ``json:"open_count"``
- `OpenValueCents` (`int64`) — tag ``json:"open_value_cents"``
- `WeightedValueCents` (`int64`) — tag ``json:"weighted_value_cents"``

#### `type Store` (interface)

```go
type Store interface {
	SavePipeline(ctx context.Context, p Pipeline) error
	GetPipeline(ctx context.Context, tenantID, pipelineID string) (Pipeline, error)
	ListPipelines(ctx context.Context, tenantID string) ([]Pipeline, error)

	SaveStage(ctx context.Context, s Stage) error
	GetStage(ctx context.Context, tenantID, stageID string) (Stage, error)
	ListStages(ctx context.Context, tenantID, pipelineID string) ([]Stage, error)

	SaveDeal(ctx context.Context, d Deal) error
	GetDeal(ctx context.Context, tenantID, dealID string) (Deal, error)
	ListDeals(ctx context.Context, tenantID, pipelineID string) ([]Deal, error)
}
```

Store defines the persistence contract for pipelines, stages, and deals.
All operations are scoped to a validated tenantID.

**Métodos da interface:**

- `SavePipeline` (`func(ctx context.Context, p Pipeline) error`)
- `GetPipeline` (`func(ctx context.Context, tenantID, pipelineID string) (Pipeline, error)`)
- `ListPipelines` (`func(ctx context.Context, tenantID string) ([]Pipeline, error)`)
- `SaveStage` (`func(ctx context.Context, s Stage) error`)
- `GetStage` (`func(ctx context.Context, tenantID, stageID string) (Stage, error)`)
- `ListStages` (`func(ctx context.Context, tenantID, pipelineID string) ([]Stage, error)`)
- `SaveDeal` (`func(ctx context.Context, d Deal) error`)
- `GetDeal` (`func(ctx context.Context, tenantID, dealID string) (Deal, error)`)
- `ListDeals` (`func(ctx context.Context, tenantID, pipelineID string) ([]Deal, error)`)

#### `type Summary` (struct)

```go
type Summary struct {
	PipelineID         string         `json:"pipeline_id"`
	OpenCount          int            `json:"open_count"`
	WonCount           int            `json:"won_count"`
	LostCount          int            `json:"lost_count"`
	OpenValueCents     int64          `json:"open_value_cents"`
	WeightedValueCents int64          `json:"weighted_value_cents"`
	WonValueCents      int64          `json:"won_value_cents"`
	ByStage            []StageSummary `json:"by_stage"`
}
```

Summary aggregates deal counts and cent-based monetary totals for a pipeline.

**Campos:**

- `PipelineID` (`string`) — tag ``json:"pipeline_id"``
- `OpenCount` (`int`) — tag ``json:"open_count"``
- `WonCount` (`int`) — tag ``json:"won_count"``
- `LostCount` (`int`) — tag ``json:"lost_count"``
- `OpenValueCents` (`int64`) — tag ``json:"open_value_cents"``
- `WeightedValueCents` (`int64`) — tag ``json:"weighted_value_cents"``
- `WonValueCents` (`int64`) — tag ``json:"won_value_cents"``
- `ByStage` (`[]StageSummary`) — tag ``json:"by_stage"``

#### `type Transition` (struct)

```go
type Transition struct {
	FromStageID string    `json:"from_stage_id"`
	ToStageID   string    `json:"to_stage_id"`
	ActorID     string    `json:"actor_id,omitempty"`
	Note        string    `json:"note,omitempty"`
	MovedAt     time.Time `json:"moved_at"`
}
```

Transition records a stage movement or closing event on a deal.

**Campos:**

- `FromStageID` (`string`) — tag ``json:"from_stage_id"``
- `ToStageID` (`string`) — tag ``json:"to_stage_id"``
- `ActorID` (`string`) — tag ``json:"actor_id,omitempty"``
- `Note` (`string`) — tag ``json:"note,omitempty"``
- `MovedAt` (`time.Time`) — tag ``json:"moved_at"``

