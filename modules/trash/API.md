# Referência Completa de API — `github.com/promovaweb/go-sdk/modules/trash`

> Gerado automaticamente via AST por `gosdk apidoc --write`. Não edite manualmente.

- Voltar para o guia do módulo: [README.md](./README.md)
- Resumo: 1 pacote(s), 11 tipo(s), 8 função(ões), 22 método(s), 4 constante(s), 4 variável(is)

## Pacote `trash`

```go
import "github.com/promovaweb/go-sdk/modules/trash"
```

Package trash implements a multi-tenant fail-closed universal trash bin
(soft-delete) with configurable retention, JSON snapshots, polymorphic
restore handlers, and scheduled permanent purge.

### Constantes

- `DefaultRetention` = `30 * 24 * time.Hour`: DefaultRetention is the default retention window before a trashed item
- `EventItemDeleted` = `"trash.item.deleted"`: Domain event names emitted on runtime/events.
- `EventItemPurged` = `"trash.item.purged"`: Domain event names emitted on runtime/events.
- `EventItemRestored` = `"trash.item.restored"`: Domain event names emitted on runtime/events.

### Variáveis e Erros

- `ErrAlreadyRestored`: Sentinel errors returned by Service and Store implementations.
- `ErrInvalidInput`: Sentinel errors returned by Service and Store implementations.
- `ErrNilDB`: Sentinel errors returned by Service and Store implementations.
- `ErrNotFound`: Sentinel errors returned by Service and Store implementations.

### Funções

```go
func Migrations() fs.FS
```

- **Retornos:** `fs.FS`

Migrations returns the embedded SQL migration filesystem for the trash module.

### Tipos

#### `type ListFilter` (struct)

```go
type ListFilter struct {
	EntityType      string `json:"entity_type,omitempty"`
	DeletedBy       string `json:"deleted_by,omitempty"`
	Query           string `json:"query,omitempty"`
	IncludeRestored bool   `json:"include_restored,omitempty"`
	Limit           int    `json:"limit,omitempty"`
	Offset          int    `json:"offset,omitempty"`
}
```

ListFilter configures listing and pagination of trash items within a tenant.

**Campos:**

- `EntityType` (`string`) — tag ``json:"entity_type,omitempty"``
- `DeletedBy` (`string`) — tag ``json:"deleted_by,omitempty"``
- `Query` (`string`) — tag ``json:"query,omitempty"``
- `IncludeRestored` (`bool`) — tag ``json:"include_restored,omitempty"``
- `Limit` (`int`) — tag ``json:"limit,omitempty"``
- `Offset` (`int`) — tag ``json:"offset,omitempty"``

#### `type MemoryStore` (struct)

```go
type MemoryStore struct {
	mu    sync.RWMutex
	items map[string]map[string]TrashItem // tenantID -> id -> item
}
```

MemoryStore is a thread-safe in-memory implementation of Store.

**Construtores:**

```go
func NewMemoryStore() *MemoryStore
```

- **Retornos:** `*MemoryStore`

NewMemoryStore creates an empty thread-safe MemoryStore.

**Métodos:**

```go
func (m *MemoryStore) Delete(_ context.Context, tenantID, id string) error
```

- **Parâmetros:** `_ context.Context`, `tenantID string`, `id string`
- **Retornos:** `error`

Delete permanently removes a trash item from the tenant partition.

```go
func (m *MemoryStore) Get(_ context.Context, tenantID, id string) (TrashItem, error)
```

- **Parâmetros:** `_ context.Context`, `tenantID string`, `id string`
- **Retornos:** `TrashItem`, `error`

Get retrieves a trash item by tenantID and id.

```go
func (m *MemoryStore) List(_ context.Context, tenantID string, filter ListFilter) ([]TrashItem, error)
```

- **Parâmetros:** `_ context.Context`, `tenantID string`, `filter ListFilter`
- **Retornos:** `[]TrashItem`, `error`

List returns trash items matching filter, ordered by DeletedAt descending.

```go
func (m *MemoryStore) ListExpired(_ context.Context, tenantID string, now time.Time) ([]TrashItem, error)
```

- **Parâmetros:** `_ context.Context`, `tenantID string`, `now time.Time`
- **Retornos:** `[]TrashItem`, `error`

ListExpired returns all unrestored items whose PurgeAfter is at or before now.

```go
func (m *MemoryStore) MarkRestored(_ context.Context, tenantID, id, restoredBy string, restoredAt time.Time) (TrashItem, error)
```

- **Parâmetros:** `_ context.Context`, `tenantID string`, `id string`, `restoredBy string`, `restoredAt time.Time`
- **Retornos:** `TrashItem`, `error`

MarkRestored sets RestoredAt and RestoredBy on an unrestored item.

```go
func (m *MemoryStore) Put(_ context.Context, item TrashItem) error
```

- **Parâmetros:** `_ context.Context`, `item TrashItem`
- **Retornos:** `error`

Put inserts or replaces a trash item within its tenant partition.

#### `type MoveInput` (struct)

```go
type MoveInput struct {
	ID          string            `json:"id,omitempty"`
	EntityType  string            `json:"entity_type"`
	EntityID    string            `json:"entity_id"`
	DisplayName string            `json:"display_name"`
	PayloadJSON json.RawMessage   `json:"payload_json,omitempty"`
	Metadata    map[string]string `json:"metadata,omitempty"`
	DeletedBy   string            `json:"deleted_by,omitempty"`
	Reason      string            `json:"reason,omitempty"`
	Retention   time.Duration     `json:"retention,omitempty"`
}
```

MoveInput defines the parameters required to move an entity to the trash bin.

**Campos:**

- `ID` (`string`) — tag ``json:"id,omitempty"``
- `EntityType` (`string`) — tag ``json:"entity_type"``
- `EntityID` (`string`) — tag ``json:"entity_id"``
- `DisplayName` (`string`) — tag ``json:"display_name"``
- `PayloadJSON` (`json.RawMessage`) — tag ``json:"payload_json,omitempty"``
- `Metadata` (`map[string]string`) — tag ``json:"metadata,omitempty"``
- `DeletedBy` (`string`) — tag ``json:"deleted_by,omitempty"``
- `Reason` (`string`) — tag ``json:"reason,omitempty"``
- `Retention` (`time.Duration`) — tag ``json:"retention,omitempty"``

#### `type Option` (named)

```go
type Option func(*Service)
```

Option configures a Service.

**Construtores:**

```go
func WithClock(clock func() time.Time) Option
```

- **Parâmetros:** `clock func() time.Time`
- **Retornos:** `Option`

WithClock overrides the clock used for DeletedAt, PurgeAfter, and RestoredAt.

```go
func WithDefaultRetention(d time.Duration) Option
```

- **Parâmetros:** `d time.Duration`
- **Retornos:** `Option`

WithDefaultRetention configures the default retention duration before purge.

```go
func WithEventBus(bus *events.Bus) Option
```

- **Parâmetros:** `bus *events.Bus`
- **Retornos:** `Option`

WithEventBus attaches a runtime/events bus for emitting trash lifecycle events.

#### `type PurgeHandler` (named)

```go
type PurgeHandler func(ctx context.Context, item TrashItem) error
```

PurgeHandler performs cleanup (such as removing blobs from storage) before
a trash item is permanently removed from the store.

#### `type RestoreHandler` (named)

```go
type RestoreHandler func(ctx context.Context, item TrashItem) error
```

RestoreHandler restores a domain entity from its trash snapshot.
Returning an error aborts the restore operation and keeps the item in trash.

#### `type SQLStore` (struct)

```go
type SQLStore struct {
	db       *sql.DB
	postgres bool
}
```

SQLStore persists trash items in any database/sql compatible engine without CGO.

**Construtores:**

```go
func NewSQLStore(db *sql.DB, opts ...SQLStoreOption) (*SQLStore, error)
```

- **Parâmetros:** `db *sql.DB`, `opts ...SQLStoreOption`
- **Retornos:** `*SQLStore`, `error`

NewSQLStore constructs a SQLStore wrapping db.

**Métodos:**

```go
func (s *SQLStore) Delete(ctx context.Context, tenantID, id string) error
```

- **Parâmetros:** `ctx context.Context`, `tenantID string`, `id string`
- **Retornos:** `error`

Delete permanently removes a trash item from trash_items.

```go
func (s *SQLStore) Get(ctx context.Context, tenantID, id string) (TrashItem, error)
```

- **Parâmetros:** `ctx context.Context`, `tenantID string`, `id string`
- **Retornos:** `TrashItem`, `error`

Get retrieves a trash item by tenantID and id.

```go
func (s *SQLStore) List(ctx context.Context, tenantID string, filter ListFilter) ([]TrashItem, error)
```

- **Parâmetros:** `ctx context.Context`, `tenantID string`, `filter ListFilter`
- **Retornos:** `[]TrashItem`, `error`

List queries trash items matching filter within tenantID.

```go
func (s *SQLStore) ListExpired(ctx context.Context, tenantID string, now time.Time) ([]TrashItem, error)
```

- **Parâmetros:** `ctx context.Context`, `tenantID string`, `now time.Time`
- **Retornos:** `[]TrashItem`, `error`

ListExpired returns all unrestored items whose purge_after is at or before now.

```go
func (s *SQLStore) MarkRestored(ctx context.Context, tenantID, id, restoredBy string, restoredAt time.Time) (TrashItem, error)
```

- **Parâmetros:** `ctx context.Context`, `tenantID string`, `id string`, `restoredBy string`, `restoredAt time.Time`
- **Retornos:** `TrashItem`, `error`

MarkRestored updates restored_at and restored_by for an unrestored item.

```go
func (s *SQLStore) Put(ctx context.Context, item TrashItem) error
```

- **Parâmetros:** `ctx context.Context`, `item TrashItem`
- **Retornos:** `error`

Put inserts a trash item into trash_items.

#### `type SQLStoreOption` (named)

```go
type SQLStoreOption func(*SQLStore)
```

SQLStoreOption configures a SQLStore.

**Construtores:**

```go
func WithPostgresPlaceholders() SQLStoreOption
```

- **Retornos:** `SQLStoreOption`

WithPostgresPlaceholders switches query placeholders from ? (SQLite/MySQL)
to $1, $2, ... (PostgreSQL).

#### `type Service` (struct)

```go
type Service struct {
	store            Store
	bus              *events.Bus
	clock            func() time.Time
	defaultRetention time.Duration

	mu        sync.RWMutex
	restorers map[string]RestoreHandler
	purgers   map[string]PurgeHandler
}
```

Service provides multi-tenant fail-closed soft-delete, restore, and purge operations.

**Construtores:**

```go
func NewService(store Store, opts ...Option) *Service
```

- **Parâmetros:** `store Store`, `opts ...Option`
- **Retornos:** `*Service`

NewService creates a new trash Service backed by store.

**Métodos:**

```go
func (s *Service) Get(ctx context.Context, id string) (TrashItem, error)
```

- **Parâmetros:** `ctx context.Context`, `id string`
- **Retornos:** `TrashItem`, `error`

Get retrieves a trash item by id within the current tenant.

```go
func (s *Service) List(ctx context.Context, filter ListFilter) ([]TrashItem, error)
```

- **Parâmetros:** `ctx context.Context`, `filter ListFilter`
- **Retornos:** `[]TrashItem`, `error`

List returns trash items matching filter within the current tenant.

```go
func (s *Service) MoveToTrash(ctx context.Context, input MoveInput) (TrashItem, error)
```

- **Parâmetros:** `ctx context.Context`, `input MoveInput`
- **Retornos:** `TrashItem`, `error`

MoveToTrash stores a snapshot of an entity in the trash bin and emits trash.item.deleted.

```go
func (s *Service) Purge(ctx context.Context, id string) error
```

- **Parâmetros:** `ctx context.Context`, `id string`
- **Retornos:** `error`

Purge executes any registered PurgeHandler, permanently deletes the item,
and emits trash.item.purged.

```go
func (s *Service) PurgeExpired(ctx context.Context) (int64, error)
```

- **Parâmetros:** `ctx context.Context`
- **Retornos:** `int64`, `error`

PurgeExpired permanently removes all unrestored items whose PurgeAfter has elapsed.

```go
func (s *Service) RegisterPurger(entityType string, fn PurgeHandler)
```

- **Parâmetros:** `entityType string`, `fn PurgeHandler`

RegisterPurger registers a polymorphic PurgeHandler for entityType.

```go
func (s *Service) RegisterRestorer(entityType string, fn RestoreHandler)
```

- **Parâmetros:** `entityType string`, `fn RestoreHandler`

RegisterRestorer registers a polymorphic RestoreHandler for entityType.

```go
func (s *Service) Restore(ctx context.Context, id, restoredBy string) (TrashItem, error)
```

- **Parâmetros:** `ctx context.Context`, `id string`, `restoredBy string`
- **Retornos:** `TrashItem`, `error`

Restore executes any registered RestoreHandler for the item's entity type.
If the handler returns an error, the item is NOT marked as restored.
On success, the item is marked restored and trash.item.restored is emitted.

#### `type Store` (interface)

```go
type Store interface {
	Put(ctx context.Context, item TrashItem) error
	Get(ctx context.Context, tenantID, id string) (TrashItem, error)
	List(ctx context.Context, tenantID string, filter ListFilter) ([]TrashItem, error)
	MarkRestored(ctx context.Context, tenantID, id, restoredBy string, restoredAt time.Time) (TrashItem, error)
	Delete(ctx context.Context, tenantID, id string) error
	ListExpired(ctx context.Context, tenantID string, now time.Time) ([]TrashItem, error)
}
```

Store defines the persistence contract for the universal trash bin.
Every method is scoped by tenantID to enforce multi-tenant isolation.

**Métodos da interface:**

- `Put` (`func(ctx context.Context, item TrashItem) error`)
- `Get` (`func(ctx context.Context, tenantID, id string) (TrashItem, error)`)
- `List` (`func(ctx context.Context, tenantID string, filter ListFilter) ([]TrashItem, error)`)
- `MarkRestored` (`func(ctx context.Context, tenantID, id, restoredBy string, restoredAt time.Time) (TrashItem, error)`)
- `Delete` (`func(ctx context.Context, tenantID, id string) error`)
- `ListExpired` (`func(ctx context.Context, tenantID string, now time.Time) ([]TrashItem, error)`)

#### `type TrashItem` (struct)

```go
type TrashItem struct {
	ID          string            `json:"id"`
	TenantID    string            `json:"tenant_id"`
	EntityType  string            `json:"entity_type"`
	EntityID    string            `json:"entity_id"`
	DisplayName string            `json:"display_name"`
	PayloadJSON json.RawMessage   `json:"payload_json,omitempty"`
	Metadata    map[string]string `json:"metadata,omitempty"`
	DeletedBy   string            `json:"deleted_by"`
	Reason      string            `json:"reason,omitempty"`
	DeletedAt   time.Time         `json:"deleted_at"`
	PurgeAfter  time.Time         `json:"purge_after"`
	RestoredAt  *time.Time        `json:"restored_at,omitempty"`
	RestoredBy  string            `json:"restored_by,omitempty"`
}
```

TrashItem represents a soft-deleted entity stored in the universal trash bin.

**Campos:**

- `ID` (`string`) — tag ``json:"id"``
- `TenantID` (`string`) — tag ``json:"tenant_id"``
- `EntityType` (`string`) — tag ``json:"entity_type"``
- `EntityID` (`string`) — tag ``json:"entity_id"``
- `DisplayName` (`string`) — tag ``json:"display_name"``
- `PayloadJSON` (`json.RawMessage`) — tag ``json:"payload_json,omitempty"``
- `Metadata` (`map[string]string`) — tag ``json:"metadata,omitempty"``
- `DeletedBy` (`string`) — tag ``json:"deleted_by"``
- `Reason` (`string`) — tag ``json:"reason,omitempty"``
- `DeletedAt` (`time.Time`) — tag ``json:"deleted_at"``
- `PurgeAfter` (`time.Time`) — tag ``json:"purge_after"``
- `RestoredAt` (`*time.Time`) — tag ``json:"restored_at,omitempty"``
- `RestoredBy` (`string`) — tag ``json:"restored_by,omitempty"``

**Métodos:**

```go
func (i TrashItem) IsExpired(now time.Time) bool
```

- **Parâmetros:** `now time.Time`
- **Retornos:** `bool`

IsExpired reports whether the item's retention period has elapsed at now.

```go
func (i TrashItem) IsRestored() bool
```

- **Retornos:** `bool`

IsRestored reports whether the item has already been restored.

