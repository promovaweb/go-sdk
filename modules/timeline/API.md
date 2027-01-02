# Referência Completa de API — `github.com/promovaweb/go-sdk/modules/timeline`

> Gerado automaticamente via AST por `gosdk apidoc --write`. Não edite manualmente.

- Voltar para o guia do módulo: [README.md](./README.md)
- Resumo: 1 pacote(s), 8 tipo(s), 7 função(ões), 18 método(s), 0 constante(s), 8 variável(is)

## Pacote `timeline`

```go
import "github.com/promovaweb/go-sdk/modules/timeline"
```

Package timeline provides a multi-tenant chronological feed of events, notes,
and interactions per entity (CRM, tickets, projects, records).

### Variáveis e Erros

- `ErrDuplicateID`: ErrDuplicateID indicates that an item with the same ID already exists for the tenant.
- `ErrEmptyID`: ErrEmptyID indicates that an item ID is required.
- `ErrEmptyKind`: ErrEmptyKind indicates that Kind is required.
- `ErrEmptySubject`: ErrEmptySubject indicates that SubjectType and SubjectID are required.
- `ErrEmptyTitle`: ErrEmptyTitle indicates that Title is required.
- `ErrNilDB`: ErrNilDB indicates that NewSQLStore was called with a nil *sql.DB.
- `ErrNilStore`: ErrNilStore indicates that no Store was provided to Service.
- `ErrNotFound`: ErrNotFound indicates that the requested timeline item does not exist.

### Funções

```go
func Migrations() fs.FS
```

- **Retornos:** `fs.FS`

Migrations returns an fs.FS containing the embedded SQL migration files
compatible with infra/db.Migrator.

### Tipos

#### `type Item` (struct)

```go
type Item struct {
	ID          string             `json:"id"`
	TenantID    string             `json:"tenant_id"`
	SubjectType string             `json:"subject_type"`
	SubjectID   string             `json:"subject_id"`
	Kind        string             `json:"kind"`
	Title       string             `json:"title"`
	Body        string             `json:"body,omitempty"`
	ActorID     string             `json:"actor_id,omitempty"`
	ActorType   identity.ActorType `json:"actor_type,omitempty"`
	Pinned      bool               `json:"pinned,omitempty"`
	Archived    bool               `json:"archived,omitempty"`
	Metadata    map[string]any     `json:"metadata,omitempty"`
	OccurredAt  time.Time          `json:"occurred_at"`
	CreatedAt   time.Time          `json:"created_at"`
}
```

Item represents a single chronological entry in an entity's timeline.

**Campos:**

- `ID` (`string`) — tag ``json:"id"``
- `TenantID` (`string`) — tag ``json:"tenant_id"``
- `SubjectType` (`string`) — tag ``json:"subject_type"``
- `SubjectID` (`string`) — tag ``json:"subject_id"``
- `Kind` (`string`) — tag ``json:"kind"``
- `Title` (`string`) — tag ``json:"title"``
- `Body` (`string`) — tag ``json:"body,omitempty"``
- `ActorID` (`string`) — tag ``json:"actor_id,omitempty"``
- `ActorType` (`identity.ActorType`) — tag ``json:"actor_type,omitempty"``
- `Pinned` (`bool`) — tag ``json:"pinned,omitempty"``
- `Archived` (`bool`) — tag ``json:"archived,omitempty"``
- `Metadata` (`map[string]any`) — tag ``json:"metadata,omitempty"``
- `OccurredAt` (`time.Time`) — tag ``json:"occurred_at"``
- `CreatedAt` (`time.Time`) — tag ``json:"created_at"``

**Métodos:**

```go
func (i Item) Clone() Item
```

- **Retornos:** `Item`

Clone returns a deep copy of the Item, defensively cloning Metadata.

#### `type ListOptions` (struct)

```go
type ListOptions struct {
	SubjectType     string
	SubjectID       string
	Kinds           []string
	IncludeArchived bool
	PinnedFirst     bool
	Before          *time.Time
	After           *time.Time
	Limit           int
}
```

ListOptions configures filtering and ordering when listing timeline items.

**Campos:**

- `SubjectType` (`string`)
- `SubjectID` (`string`)
- `Kinds` (`[]string`)
- `IncludeArchived` (`bool`)
- `PinnedFirst` (`bool`)
- `Before` (`*time.Time`)
- `After` (`*time.Time`)
- `Limit` (`int`)

#### `type MemoryStore` (struct)

```go
type MemoryStore struct {
	mu      sync.RWMutex
	tenants map[string]map[string]Item
}
```

MemoryStore is a thread-safe in-memory Store isolated by TenantID.

**Construtores:**

```go
func NewMemoryStore() *MemoryStore
```

- **Retornos:** `*MemoryStore`

NewMemoryStore creates an empty MemoryStore.

**Métodos:**

```go
func (s *MemoryStore) Append(_ context.Context, item Item) error
```

- **Parâmetros:** `_ context.Context`, `item Item`
- **Retornos:** `error`

Append stores a new timeline item under its TenantID.

```go
func (s *MemoryStore) Delete(_ context.Context, tenantID, id string) error
```

- **Parâmetros:** `_ context.Context`, `tenantID string`, `id string`
- **Retornos:** `error`

Delete removes a timeline item by tenantID and id.

```go
func (s *MemoryStore) Get(_ context.Context, tenantID, id string) (Item, error)
```

- **Parâmetros:** `_ context.Context`, `tenantID string`, `id string`
- **Retornos:** `Item`, `error`

Get retrieves a single timeline item by tenantID and id.

```go
func (s *MemoryStore) List(_ context.Context, tenantID string, opts ListOptions) ([]Item, error)
```

- **Parâmetros:** `_ context.Context`, `tenantID string`, `opts ListOptions`
- **Retornos:** `[]Item`, `error`

List returns timeline items for tenantID matching opts, ordered chronologically
descending by OccurredAt (with optional PinnedFirst grouping).

```go
func (s *MemoryStore) Update(_ context.Context, item Item) error
```

- **Parâmetros:** `_ context.Context`, `item Item`
- **Retornos:** `error`

Update replaces an existing timeline item within its TenantID.

#### `type Option` (named)

```go
type Option func(*Service)
```

Option configures a Service instance.

**Construtores:**

```go
func WithClock(fn func() time.Time) Option
```

- **Parâmetros:** `fn func() time.Time`
- **Retornos:** `Option`

WithClock overrides the clock function used to stamp CreatedAt and default OccurredAt.

```go
func WithIDGenerator(fn func() string) Option
```

- **Parâmetros:** `fn func() string`
- **Retornos:** `Option`

WithIDGenerator overrides the ID generator used when Item.ID is empty.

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
func (s *SQLStore) Append(ctx context.Context, item Item) error
```

- **Parâmetros:** `ctx context.Context`, `item Item`
- **Retornos:** `error`

Append inserts a new timeline item scoped to its validated TenantID.

```go
func (s *SQLStore) Delete(ctx context.Context, tenantID, id string) error
```

- **Parâmetros:** `ctx context.Context`, `tenantID string`, `id string`
- **Retornos:** `error`

Delete removes a timeline item by tenantID and id.

```go
func (s *SQLStore) Get(ctx context.Context, tenantID, id string) (Item, error)
```

- **Parâmetros:** `ctx context.Context`, `tenantID string`, `id string`
- **Retornos:** `Item`, `error`

Get retrieves a single timeline item by tenantID and id.

```go
func (s *SQLStore) List(ctx context.Context, tenantID string, opts ListOptions) ([]Item, error)
```

- **Parâmetros:** `ctx context.Context`, `tenantID string`, `opts ListOptions`
- **Retornos:** `[]Item`, `error`

List queries timeline items for tenantID matching opts.

```go
func (s *SQLStore) Update(ctx context.Context, item Item) error
```

- **Parâmetros:** `ctx context.Context`, `item Item`
- **Retornos:** `error`

Update persists changes to an existing timeline item within its TenantID.

#### `type Service` (struct)

```go
type Service struct {
	store Store
	now   func() time.Time
	newID func() string
}
```

Service manages multi-tenant timeline items with fail-closed tenant enforcement
and automatic actor capture from context.

**Construtores:**

```go
func NewService(store Store, opts ...Option) *Service
```

- **Parâmetros:** `store Store`, `opts ...Option`
- **Retornos:** `*Service`

NewService creates a Service backed by store.

**Métodos:**

```go
func (s *Service) Append(ctx context.Context, item Item) (Item, error)
```

- **Parâmetros:** `ctx context.Context`, `item Item`
- **Retornos:** `Item`, `error`

Append validates, enriches, and persists a new timeline item for the tenant in ctx.

```go
func (s *Service) Archive(ctx context.Context, id string) (Item, error)
```

- **Parâmetros:** `ctx context.Context`, `id string`
- **Retornos:** `Item`, `error`

Archive marks an existing timeline item as archived within the tenant in ctx.

```go
func (s *Service) Delete(ctx context.Context, id string) error
```

- **Parâmetros:** `ctx context.Context`, `id string`
- **Retornos:** `error`

Delete removes a timeline item by ID within the tenant in ctx.

```go
func (s *Service) Get(ctx context.Context, id string) (Item, error)
```

- **Parâmetros:** `ctx context.Context`, `id string`
- **Retornos:** `Item`, `error`

Get retrieves a timeline item by ID within the tenant in ctx.

```go
func (s *Service) List(ctx context.Context, opts ListOptions) ([]Item, error)
```

- **Parâmetros:** `ctx context.Context`, `opts ListOptions`
- **Retornos:** `[]Item`, `error`

List returns timeline items for the tenant in ctx matching opts.

```go
func (s *Service) Pin(ctx context.Context, id string) (Item, error)
```

- **Parâmetros:** `ctx context.Context`, `id string`
- **Retornos:** `Item`, `error`

Pin marks an existing timeline item as pinned within the tenant in ctx.

```go
func (s *Service) Unpin(ctx context.Context, id string) (Item, error)
```

- **Parâmetros:** `ctx context.Context`, `id string`
- **Retornos:** `Item`, `error`

Unpin removes the pinned flag from an existing timeline item within the tenant in ctx.

#### `type Store` (interface)

```go
type Store interface {
	Append(ctx context.Context, item Item) error
	Get(ctx context.Context, tenantID, id string) (Item, error)
	List(ctx context.Context, tenantID string, opts ListOptions) ([]Item, error)
	Update(ctx context.Context, item Item) error
	Delete(ctx context.Context, tenantID, id string) error
}
```

Store defines the persistence contract for timeline items.

**Métodos da interface:**

- `Append` (`func(ctx context.Context, item Item) error`)
- `Get` (`func(ctx context.Context, tenantID, id string) (Item, error)`)
- `List` (`func(ctx context.Context, tenantID string, opts ListOptions) ([]Item, error)`)
- `Update` (`func(ctx context.Context, item Item) error`)
- `Delete` (`func(ctx context.Context, tenantID, id string) error`)

