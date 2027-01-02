# Referência Completa de API — `github.com/promovaweb/go-sdk/modules/tags`

> Gerado automaticamente via AST por `gosdk apidoc --write`. Não edite manualmente.

- Voltar para o guia do módulo: [README.md](./README.md)
- Resumo: 1 pacote(s), 8 tipo(s), 8 função(ões), 29 método(s), 0 constante(s), 5 variável(is)

## Pacote `tags`

```go
import "github.com/promovaweb/go-sdk/modules/tags"
```

Package tags provides multi-tenant taxonomy and polymorphic tag attachment
for domain subjects, enforcing fail-closed tenant isolation via context.

### Variáveis e Erros

- `ErrInvalidName`: ErrInvalidName indicates that a tag name is empty or produces an empty slug.
- `ErrInvalidSubject`: ErrInvalidSubject indicates that a subject has an empty Type or ID.
- `ErrInvalidTagID`: ErrInvalidTagID indicates that a tag identifier is empty.
- `ErrNilDB`: ErrNilDB indicates that NewSQLStore was called with a nil *sql.DB.
- `ErrNotFound`: ErrNotFound indicates that the requested tag does not exist in the tenant.

### Funções

```go
func Migrations() fs.FS
```

- **Retornos:** `fs.FS`

Migrations returns an fs.FS containing the embedded SQL migration files
compatible with infra/db.Migrator.

```go
func Slugify(name string) string
```

- **Parâmetros:** `name string`
- **Retornos:** `string`

Slugify normalizes name into a clean lowercase ASCII hyphen-separated slug.

### Tipos

#### `type MemoryStore` (struct)

```go
type MemoryStore struct {
	mu      sync.RWMutex
	tenants map[string]*tenantBucket
}
```

MemoryStore is a thread-safe in-memory Store isolated by TenantID.

**Construtores:**

```go
func NewMemoryStore() *MemoryStore
```

- **Retornos:** `*MemoryStore`

NewMemoryStore creates an empty thread-safe MemoryStore.

**Métodos:**

```go
func (m *MemoryStore) Attach(_ context.Context, tenantID string, subject Subject, tagIDs []string) error
```

- **Parâmetros:** `_ context.Context`, `tenantID string`, `subject Subject`, `tagIDs []string`
- **Retornos:** `error`

Attach associates tagIDs with subject within tenantID.
Returns ErrNotFound if any tagID does not exist in tenantID.

```go
func (m *MemoryStore) Create(_ context.Context, tag Tag) (Tag, error)
```

- **Parâmetros:** `_ context.Context`, `tag Tag`
- **Retornos:** `Tag`, `error`

Create stores a new tag for tag.TenantID. If a tag with the same
(TenantID, Type, Slug) already exists, it returns the existing tag
to preserve idempotency under concurrent calls.

```go
func (m *MemoryStore) Delete(_ context.Context, tenantID, tagID string) error
```

- **Parâmetros:** `_ context.Context`, `tenantID string`, `tagID string`
- **Retornos:** `error`

Delete removes a tag and all of its subject associations within tenantID.

```go
func (m *MemoryStore) Detach(_ context.Context, tenantID string, subject Subject, tagIDs []string) error
```

- **Parâmetros:** `_ context.Context`, `tenantID string`, `subject Subject`, `tagIDs []string`
- **Retornos:** `error`

Detach removes associations between subject and tagIDs within tenantID.

```go
func (m *MemoryStore) FindBySlug(_ context.Context, tenantID, tagType, slug string) (Tag, bool, error)
```

- **Parâmetros:** `_ context.Context`, `tenantID string`, `tagType string`, `slug string`
- **Retornos:** `Tag`, `bool`, `error`

FindBySlug looks up a tag by (tenantID, tagType, slug).

```go
func (m *MemoryStore) Get(_ context.Context, tenantID, tagID string) (Tag, bool, error)
```

- **Parâmetros:** `_ context.Context`, `tenantID string`, `tagID string`
- **Retornos:** `Tag`, `bool`, `error`

Get retrieves a tag by ID within tenantID.

```go
func (m *MemoryStore) List(_ context.Context, tenantID, tagType string) ([]Tag, error)
```

- **Parâmetros:** `_ context.Context`, `tenantID string`, `tagType string`
- **Retornos:** `[]Tag`, `error`

List returns tags for tenantID. When tagType is non-empty, only tags of that
type are returned. Results are deterministically ordered by Order, Name, ID.

```go
func (m *MemoryStore) SubjectsWithTag(_ context.Context, tenantID, tagID, subjectType string) ([]string, error)
```

- **Parâmetros:** `_ context.Context`, `tenantID string`, `tagID string`, `subjectType string`
- **Retornos:** `[]string`, `error`

SubjectsWithTag returns the IDs of all subjects of subjectType that have
tagID attached within tenantID. When subjectType is empty, all subject types
matching tagID are returned.

```go
func (m *MemoryStore) Sync(_ context.Context, tenantID string, subject Subject, tagIDs []string) error
```

- **Parâmetros:** `_ context.Context`, `tenantID string`, `subject Subject`, `tagIDs []string`
- **Retornos:** `error`

Sync replaces all tags associated with subject within tenantID by tagIDs.
Returns ErrNotFound if any tagID does not exist in tenantID.

```go
func (m *MemoryStore) TagsForSubject(_ context.Context, tenantID string, subject Subject) ([]Tag, error)
```

- **Parâmetros:** `_ context.Context`, `tenantID string`, `subject Subject`
- **Retornos:** `[]Tag`, `error`

TagsForSubject returns all tags attached to subject within tenantID.

#### `type Option` (named)

```go
type Option func(*Service)
```

Option configures a Service instance.

**Construtores:**

```go
func WithClock(now func() time.Time) Option
```

- **Parâmetros:** `now func() time.Time`
- **Retornos:** `Option`

WithClock overrides the clock function used to populate Tag.CreatedAt.

```go
func WithIDGenerator(gen func() string) Option
```

- **Parâmetros:** `gen func() string`
- **Retornos:** `Option`

WithIDGenerator overrides the ID generator used when creating new tags.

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
func (s *SQLStore) Attach(ctx context.Context, tenantID string, subject Subject, tagIDs []string) error
```

- **Parâmetros:** `ctx context.Context`, `tenantID string`, `subject Subject`, `tagIDs []string`
- **Retornos:** `error`

Attach associates tagIDs with subject within tenantID.

```go
func (s *SQLStore) Create(ctx context.Context, tag Tag) (Tag, error)
```

- **Parâmetros:** `ctx context.Context`, `tag Tag`
- **Retornos:** `Tag`, `error`

Create stores a new tag for tag.TenantID. If a tag with the same
(TenantID, Type, Slug) already exists, it returns the existing tag.

```go
func (s *SQLStore) Delete(ctx context.Context, tenantID, tagID string) error
```

- **Parâmetros:** `ctx context.Context`, `tenantID string`, `tagID string`
- **Retornos:** `error`

Delete removes a tag and all of its subject associations within tenantID.

```go
func (s *SQLStore) Detach(ctx context.Context, tenantID string, subject Subject, tagIDs []string) error
```

- **Parâmetros:** `ctx context.Context`, `tenantID string`, `subject Subject`, `tagIDs []string`
- **Retornos:** `error`

Detach removes associations between subject and tagIDs within tenantID.

```go
func (s *SQLStore) FindBySlug(ctx context.Context, tenantID, tagType, slug string) (Tag, bool, error)
```

- **Parâmetros:** `ctx context.Context`, `tenantID string`, `tagType string`, `slug string`
- **Retornos:** `Tag`, `bool`, `error`

FindBySlug looks up a tag by (tenantID, tagType, slug).

```go
func (s *SQLStore) Get(ctx context.Context, tenantID, tagID string) (Tag, bool, error)
```

- **Parâmetros:** `ctx context.Context`, `tenantID string`, `tagID string`
- **Retornos:** `Tag`, `bool`, `error`

Get retrieves a tag by ID within tenantID.

```go
func (s *SQLStore) List(ctx context.Context, tenantID, tagType string) ([]Tag, error)
```

- **Parâmetros:** `ctx context.Context`, `tenantID string`, `tagType string`
- **Retornos:** `[]Tag`, `error`

List returns tags for tenantID, optionally filtered by tagType.

```go
func (s *SQLStore) SubjectsWithTag(ctx context.Context, tenantID, tagID, subjectType string) ([]string, error)
```

- **Parâmetros:** `ctx context.Context`, `tenantID string`, `tagID string`, `subjectType string`
- **Retornos:** `[]string`, `error`

SubjectsWithTag returns the IDs of all subjects of subjectType that have
tagID attached within tenantID.

```go
func (s *SQLStore) Sync(ctx context.Context, tenantID string, subject Subject, tagIDs []string) error
```

- **Parâmetros:** `ctx context.Context`, `tenantID string`, `subject Subject`, `tagIDs []string`
- **Retornos:** `error`

Sync replaces all tags associated with subject within tenantID by tagIDs.

```go
func (s *SQLStore) TagsForSubject(ctx context.Context, tenantID string, subject Subject) ([]Tag, error)
```

- **Parâmetros:** `ctx context.Context`, `tenantID string`, `subject Subject`
- **Retornos:** `[]Tag`, `error`

TagsForSubject returns all tags attached to subject within tenantID.

#### `type Service` (struct)

```go
type Service struct {
	store Store
	now   func() time.Time
	newID func() string
}
```

Service manages multi-tenant tags and polymorphic associations.
Every method enforces fail-closed tenant resolution via tenant.FromContext.

**Construtores:**

```go
func NewService(store Store, opts ...Option) *Service
```

- **Parâmetros:** `store Store`, `opts ...Option`
- **Retornos:** `*Service`

NewService creates a new tags Service backed by store.
If store is nil, a new MemoryStore is used.

**Métodos:**

```go
func (s *Service) Attach(ctx context.Context, subject Subject, tagIDs ...string) error
```

- **Parâmetros:** `ctx context.Context`, `subject Subject`, `tagIDs ...string`
- **Retornos:** `error`

Attach associates one or more tags with subject in the current tenant.

```go
func (s *Service) Delete(ctx context.Context, tagID string) error
```

- **Parâmetros:** `ctx context.Context`, `tagID string`
- **Retornos:** `error`

Delete removes tagID and all its associations from the current tenant.

```go
func (s *Service) Detach(ctx context.Context, subject Subject, tagIDs ...string) error
```

- **Parâmetros:** `ctx context.Context`, `subject Subject`, `tagIDs ...string`
- **Retornos:** `error`

Detach removes one or more tag associations from subject in the current tenant.

```go
func (s *Service) FindOrCreate(ctx context.Context, name, tagType string) (Tag, error)
```

- **Parâmetros:** `ctx context.Context`, `name string`, `tagType string`
- **Retornos:** `Tag`, `error`

FindOrCreate returns an existing tag matching (tenant, tagType, Slugify(name))
or creates a new one idempotently.

```go
func (s *Service) List(ctx context.Context, tagType string) ([]Tag, error)
```

- **Parâmetros:** `ctx context.Context`, `tagType string`
- **Retornos:** `[]Tag`, `error`

List returns all tags for the current tenant, optionally filtered by tagType.

```go
func (s *Service) SubjectsWithTag(ctx context.Context, tagID, subjectType string) ([]string, error)
```

- **Parâmetros:** `ctx context.Context`, `tagID string`, `subjectType string`
- **Retornos:** `[]string`, `error`

SubjectsWithTag returns all subject IDs of subjectType that carry tagID in the current tenant.

```go
func (s *Service) Sync(ctx context.Context, subject Subject, tagIDs ...string) error
```

- **Parâmetros:** `ctx context.Context`, `subject Subject`, `tagIDs ...string`
- **Retornos:** `error`

Sync replaces all tags associated with subject in the current tenant by tagIDs.

```go
func (s *Service) TagsForSubject(ctx context.Context, subject Subject) ([]Tag, error)
```

- **Parâmetros:** `ctx context.Context`, `subject Subject`
- **Retornos:** `[]Tag`, `error`

TagsForSubject returns all tags attached to subject in the current tenant.

#### `type Store` (interface)

```go
type Store interface {
	FindBySlug(ctx context.Context, tenantID, tagType, slug string) (Tag, bool, error)
	Get(ctx context.Context, tenantID, tagID string) (Tag, bool, error)
	Create(ctx context.Context, tag Tag) (Tag, error)
	List(ctx context.Context, tenantID, tagType string) ([]Tag, error)
	Delete(ctx context.Context, tenantID, tagID string) error
	Attach(ctx context.Context, tenantID string, subject Subject, tagIDs []string) error
	Detach(ctx context.Context, tenantID string, subject Subject, tagIDs []string) error
	Sync(ctx context.Context, tenantID string, subject Subject, tagIDs []string) error
	TagsForSubject(ctx context.Context, tenantID string, subject Subject) ([]Tag, error)
	SubjectsWithTag(ctx context.Context, tenantID, tagID, subjectType string) ([]string, error)
}
```

Store defines the persistence contract for multi-tenant tags and polymorphic
subject associations. All operations are strictly scoped to tenantID.

**Métodos da interface:**

- `FindBySlug` (`func(ctx context.Context, tenantID, tagType, slug string) (Tag, bool, error)`)
- `Get` (`func(ctx context.Context, tenantID, tagID string) (Tag, bool, error)`)
- `Create` (`func(ctx context.Context, tag Tag) (Tag, error)`)
- `List` (`func(ctx context.Context, tenantID, tagType string) ([]Tag, error)`)
- `Delete` (`func(ctx context.Context, tenantID, tagID string) error`)
- `Attach` (`func(ctx context.Context, tenantID string, subject Subject, tagIDs []string) error`)
- `Detach` (`func(ctx context.Context, tenantID string, subject Subject, tagIDs []string) error`)
- `Sync` (`func(ctx context.Context, tenantID string, subject Subject, tagIDs []string) error`)
- `TagsForSubject` (`func(ctx context.Context, tenantID string, subject Subject) ([]Tag, error)`)
- `SubjectsWithTag` (`func(ctx context.Context, tenantID, tagID, subjectType string) ([]string, error)`)

#### `type Subject` (struct)

```go
type Subject struct {
	Type string `json:"type"`
	ID   string `json:"id"`
}
```

Subject identifies a polymorphic domain entity that can receive tags.

**Campos:**

- `Type` (`string`) — tag ``json:"type"``
- `ID` (`string`) — tag ``json:"id"``

**Métodos:**

```go
func (s Subject) Validate() error
```

- **Retornos:** `error`

Validate checks that both Subject.Type and Subject.ID are non-empty.

#### `type Tag` (struct)

```go
type Tag struct {
	ID        string    `json:"id"`
	TenantID  string    `json:"tenant_id"`
	Name      string    `json:"name"`
	Slug      string    `json:"slug"`
	Type      string    `json:"type,omitempty"`
	Color     string    `json:"color,omitempty"`
	Order     int       `json:"order,omitempty"`
	CreatedAt time.Time `json:"created_at"`
}
```

Tag represents a taxonomy label scoped to a single tenant.

**Campos:**

- `ID` (`string`) — tag ``json:"id"``
- `TenantID` (`string`) — tag ``json:"tenant_id"``
- `Name` (`string`) — tag ``json:"name"``
- `Slug` (`string`) — tag ``json:"slug"``
- `Type` (`string`) — tag ``json:"type,omitempty"``
- `Color` (`string`) — tag ``json:"color,omitempty"``
- `Order` (`int`) — tag ``json:"order,omitempty"``
- `CreatedAt` (`time.Time`) — tag ``json:"created_at"``

