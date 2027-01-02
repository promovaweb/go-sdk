# Referência Completa de API — `github.com/promovaweb/go-sdk/modules/activitylog`

> Gerado automaticamente via AST por `gosdk apidoc --write`. Não edite manualmente.

- Voltar para o guia do módulo: [README.md](./README.md)
- Resumo: 1 pacote(s), 9 tipo(s), 8 função(ões), 15 método(s), 1 constante(s), 3 variável(is)

## Pacote `activitylog`

```go
import "github.com/promovaweb/go-sdk/modules/activitylog"
```

Package activitylog provides an immutable, multi-tenant audit trail with a
fluent builder API that automatically captures identity.Actor and tenant
context.

### Constantes

- `DefaultLogName` = `"default"`: DefaultLogName is used when no log name is specified on the builder or logger.

### Variáveis e Erros

- `ErrEmptyDescription`: ErrEmptyDescription indicates that Write was called with an empty description.
- `ErrNilDB`: ErrNilDB indicates that NewSQLStore was called with a nil *sql.DB.
- `ErrNilStore`: ErrNilStore indicates that a Logger was created or used without a Store.

### Funções

```go
func Migrations() fs.FS
```

- **Retornos:** `fs.FS`

Migrations returns an fs.FS containing the embedded SQL migration files
compatible with infra/db.Migrator.

### Tipos

#### `type Builder` (struct)

```go
type Builder struct {
	logger      *Logger
	ctx         context.Context
	logName     string
	event       string
	subjectType string
	subjectID   string
	causer      *identity.Actor
	properties  map[string]any
	oldValues   map[string]any
	newValues   map[string]any
}
```

Builder constructs and persists an immutable audit Entry using a fluent API.

**Métodos:**

```go
func (b *Builder) CausedBy(actor identity.Actor) *Builder
```

- **Parâmetros:** `actor identity.Actor`
- **Retornos:** `*Builder`

CausedBy explicitly overrides the actor recorded as the causer of the entry.

```go
func (b *Builder) Event(event string) *Builder
```

- **Parâmetros:** `event string`
- **Retornos:** `*Builder`

Event sets the machine-readable event name (for example, "created", "updated", "paid").

```go
func (b *Builder) InLog(name string) *Builder
```

- **Parâmetros:** `name string`
- **Retornos:** `*Builder`

InLog sets the logical log channel name (for example, "billing" or "auth").

```go
func (b *Builder) PerformedOn(subjectType, subjectID string) *Builder
```

- **Parâmetros:** `subjectType string`, `subjectID string`
- **Retornos:** `*Builder`

PerformedOn sets the target entity type and identifier affected by the action.

```go
func (b *Builder) WithDiff(oldValues, newValues map[string]any) *Builder
```

- **Parâmetros:** `oldValues map[string]any`, `newValues map[string]any`
- **Retornos:** `*Builder`

WithDiff records the before and after attribute snapshots on the entry.

```go
func (b *Builder) WithProperties(props map[string]any) *Builder
```

- **Parâmetros:** `props map[string]any`
- **Retornos:** `*Builder`

WithProperties merges props into the entry properties using defensive copies.

```go
func (b *Builder) WithProperty(key string, value any) *Builder
```

- **Parâmetros:** `key string`, `value any`
- **Retornos:** `*Builder`

WithProperty adds or replaces a single key-value pair in the entry properties.

```go
func (b *Builder) Write(description string) (Entry, error)
```

- **Parâmetros:** `description string`
- **Retornos:** `Entry`, `error`

Write validates the context and description, automatically captures tenant and
identity.Actor from ctx, and appends the immutable Entry to the Store.

#### `type Entry` (struct)

```go
type Entry struct {
	ID          string             `json:"id"`
	TenantID    string             `json:"tenant_id"`
	LogName     string             `json:"log_name"`
	Event       string             `json:"event,omitempty"`
	Description string             `json:"description"`
	SubjectType string             `json:"subject_type,omitempty"`
	SubjectID   string             `json:"subject_id,omitempty"`
	CauserID    string             `json:"causer_id,omitempty"`
	CauserType  identity.ActorType `json:"causer_type,omitempty"`
	Properties  map[string]any     `json:"properties,omitempty"`
	Old         map[string]any     `json:"old,omitempty"`
	New         map[string]any     `json:"new,omitempty"`
	CreatedAt   time.Time          `json:"created_at"`
}
```

Entry represents a single immutable audit log record scoped to a tenant.

**Campos:**

- `ID` (`string`) — tag ``json:"id"``
- `TenantID` (`string`) — tag ``json:"tenant_id"``
- `LogName` (`string`) — tag ``json:"log_name"``
- `Event` (`string`) — tag ``json:"event,omitempty"``
- `Description` (`string`) — tag ``json:"description"``
- `SubjectType` (`string`) — tag ``json:"subject_type,omitempty"``
- `SubjectID` (`string`) — tag ``json:"subject_id,omitempty"``
- `CauserID` (`string`) — tag ``json:"causer_id,omitempty"``
- `CauserType` (`identity.ActorType`) — tag ``json:"causer_type,omitempty"``
- `Properties` (`map[string]any`) — tag ``json:"properties,omitempty"``
- `Old` (`map[string]any`) — tag ``json:"old,omitempty"``
- `New` (`map[string]any`) — tag ``json:"new,omitempty"``
- `CreatedAt` (`time.Time`) — tag ``json:"created_at"``

**Métodos:**

```go
func (e Entry) Clone() Entry
```

- **Retornos:** `Entry`

Clone returns a deep copy of the entry so callers cannot mutate stored state.

#### `type Logger` (struct)

```go
type Logger struct {
	store          Store
	defaultLogName string
	now            func() time.Time
	newID          func() string
}
```

Logger records and queries multi-tenant audit entries.

**Construtores:**

```go
func NewLogger(store Store, opts ...Option) *Logger
```

- **Parâmetros:** `store Store`, `opts ...Option`
- **Retornos:** `*Logger`

NewLogger creates a Logger backed by store.

**Métodos:**

```go
func (l *Logger) Log(ctx context.Context) *Builder
```

- **Parâmetros:** `ctx context.Context`
- **Retornos:** `*Builder`

Log starts a fluent Builder bound to ctx.

```go
func (l *Logger) Query(ctx context.Context, q Query) ([]Entry, error)
```

- **Parâmetros:** `ctx context.Context`, `q Query`
- **Retornos:** `[]Entry`, `error`

Query lists entries for the tenant present in ctx. It is fail-closed when
no valid tenant is found in ctx.

#### `type MemoryStore` (struct)

```go
type MemoryStore struct {
	mu      sync.RWMutex
	entries map[string][]Entry
}
```

MemoryStore is a thread-safe, append-only in-memory Store isolated by TenantID.

**Construtores:**

```go
func NewMemoryStore() *MemoryStore
```

- **Retornos:** `*MemoryStore`

NewMemoryStore creates an empty MemoryStore.

**Métodos:**

```go
func (s *MemoryStore) Append(ctx context.Context, entry Entry) error
```

- **Parâmetros:** `ctx context.Context`, `entry Entry`
- **Retornos:** `error`

Append stores a defensive copy of entry under its validated TenantID.

```go
func (s *MemoryStore) List(ctx context.Context, tenantID string, q Query) ([]Entry, error)
```

- **Parâmetros:** `ctx context.Context`, `tenantID string`, `q Query`
- **Retornos:** `[]Entry`, `error`

List returns defensive copies of entries belonging to tenantID that match q.

#### `type Option` (named)

```go
type Option func(*Logger)
```

Option configures a Logger.

**Construtores:**

```go
func WithClock(fn func() time.Time) Option
```

- **Parâmetros:** `fn func() time.Time`
- **Retornos:** `Option`

WithClock overrides the clock used to timestamp entries.

```go
func WithDefaultLogName(name string) Option
```

- **Parâmetros:** `name string`
- **Retornos:** `Option`

WithDefaultLogName sets the default log name used when InLog is not called.

```go
func WithIDGenerator(fn func() string) Option
```

- **Parâmetros:** `fn func() string`
- **Retornos:** `Option`

WithIDGenerator overrides the ID generator used for new entries.

#### `type Query` (struct)

```go
type Query struct {
	LogName     string
	Event       string
	SubjectType string
	SubjectID   string
	CauserID    string
	From        *time.Time
	To          *time.Time
	Limit       int
	Offset      int
}
```

Query defines optional filters and pagination for listing audit entries.

**Campos:**

- `LogName` (`string`)
- `Event` (`string`)
- `SubjectType` (`string`)
- `SubjectID` (`string`)
- `CauserID` (`string`)
- `From` (`*time.Time`)
- `To` (`*time.Time`)
- `Limit` (`int`)
- `Offset` (`int`)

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
func (s *SQLStore) Append(ctx context.Context, entry Entry) error
```

- **Parâmetros:** `ctx context.Context`, `entry Entry`
- **Retornos:** `error`

Append inserts an immutable audit entry scoped to its validated TenantID.

```go
func (s *SQLStore) List(ctx context.Context, tenantID string, q Query) ([]Entry, error)
```

- **Parâmetros:** `ctx context.Context`, `tenantID string`, `q Query`
- **Retornos:** `[]Entry`, `error`

List queries audit entries belonging to tenantID matching q.

#### `type Store` (interface)

```go
type Store interface {
	Append(ctx context.Context, entry Entry) error
	List(ctx context.Context, tenantID string, q Query) ([]Entry, error)
}
```

Store defines the append-only persistence contract for audit entries.

**Métodos da interface:**

- `Append` (`func(ctx context.Context, entry Entry) error`)
- `List` (`func(ctx context.Context, tenantID string, q Query) ([]Entry, error)`)

