# Referência Completa de API — `github.com/promovaweb/go-sdk/modules/users`

> Gerado automaticamente via AST por `gosdk apidoc --write`. Não edite manualmente.

- Voltar para o guia do módulo: [README.md](./README.md)
- Resumo: 1 pacote(s), 9 tipo(s), 8 função(ões), 25 método(s), 0 constante(s), 7 variável(is)

## Pacote `users`

```go
import "github.com/promovaweb/go-sdk/modules/users"
```

Package users provides multi-tenant user management, status lifecycle,
role assignment, and conversion to identity.Actor using only the Go standard
library plus go-sdk/identity and go-sdk/tenant.

### Variáveis e Erros

- `ErrDuplicateEmail`: ErrDuplicateEmail indicates that another user in the same tenant already uses the email.
- `ErrInvalidEmail`: ErrInvalidEmail indicates that the provided email address is empty or malformed.
- `ErrInvalidRole`: ErrInvalidRole indicates that the provided role name is empty.
- `ErrInvalidStatus`: ErrInvalidStatus indicates that the provided status is not supported.
- `ErrInvalidUserID`: ErrInvalidUserID indicates that the provided user identifier is empty.
- `ErrNilDB`: ErrNilDB indicates that a nil *sql.DB was provided to NewSQLStore.
- `ErrNotFound`: ErrNotFound indicates that the requested user does not exist in the tenant.

### Funções

```go
func Migrations() fs.FS
```

- **Retornos:** `fs.FS`

Migrations returns an fs.FS containing the embedded SQL migration files
compatible with infra/db.Migrator.

### Tipos

#### `type ListFilter` (struct)

```go
type ListFilter struct {
	Query  string
	Status Status
	Role   string
	Limit  int
	Offset int
}
```

ListFilter defines optional filtering and pagination parameters for listing users.

**Campos:**

- `Query` (`string`)
- `Status` (`Status`)
- `Role` (`string`)
- `Limit` (`int`)
- `Offset` (`int`)

#### `type MemoryStore` (struct)

```go
type MemoryStore struct {
	mu      sync.RWMutex
	byID    map[string]map[string]User   // tenantID -> userID -> User
	byEmail map[string]map[string]string // tenantID -> normalizedEmail -> userID
}
```

MemoryStore is a thread-safe, in-memory implementation of Store with strict
fail-closed tenant isolation and per-tenant email uniqueness.

**Construtores:**

```go
func NewMemoryStore() *MemoryStore
```

- **Retornos:** `*MemoryStore`

NewMemoryStore creates an initialized, empty MemoryStore.

**Métodos:**

```go
func (m *MemoryStore) Create(_ context.Context, user User) (User, error)
```

- **Parâmetros:** `_ context.Context`, `user User`
- **Retornos:** `User`, `error`

Create stores a new user within its tenant, enforcing per-tenant email uniqueness.

```go
func (m *MemoryStore) Delete(_ context.Context, tenantID, id string) error
```

- **Parâmetros:** `_ context.Context`, `tenantID string`, `id string`
- **Retornos:** `error`

Delete removes a user by ID within the given tenant.

```go
func (m *MemoryStore) Get(_ context.Context, tenantID, id string) (User, error)
```

- **Parâmetros:** `_ context.Context`, `tenantID string`, `id string`
- **Retornos:** `User`, `error`

Get retrieves a user by ID within the given tenant.

```go
func (m *MemoryStore) GetByEmail(_ context.Context, tenantID, email string) (User, error)
```

- **Parâmetros:** `_ context.Context`, `tenantID string`, `email string`
- **Retornos:** `User`, `error`

GetByEmail retrieves a user by normalized email within the given tenant.

```go
func (m *MemoryStore) List(_ context.Context, tenantID string, filter ListFilter) ([]User, error)
```

- **Parâmetros:** `_ context.Context`, `tenantID string`, `filter ListFilter`
- **Retornos:** `[]User`, `error`

List returns users belonging to tenantID matching filter, ordered deterministically
by CreatedAt ascending and then ID ascending.

```go
func (m *MemoryStore) Update(_ context.Context, user User) (User, error)
```

- **Parâmetros:** `_ context.Context`, `user User`
- **Retornos:** `User`, `error`

Update replaces an existing user within its tenant, preserving per-tenant email uniqueness.

#### `type Option` (named)

```go
type Option func(*Service)
```

Option configures a Service instance.

**Construtores:**

```go
func WithClock(clock func() time.Time) Option
```

- **Parâmetros:** `clock func() time.Time`
- **Retornos:** `Option`

WithClock overrides the clock function used to stamp CreatedAt and UpdatedAt.

```go
func WithDefaultStatus(status Status) Option
```

- **Parâmetros:** `status Status`
- **Retornos:** `Option`

WithDefaultStatus sets the initial status assigned when Create receives an empty Status.

```go
func WithIDGenerator(gen func() string) Option
```

- **Parâmetros:** `gen func() string`
- **Retornos:** `Option`

WithIDGenerator overrides the identifier generator used when creating users without an ID.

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
func (s *SQLStore) Create(ctx context.Context, user User) (User, error)
```

- **Parâmetros:** `ctx context.Context`, `user User`
- **Retornos:** `User`, `error`

Create inserts a new user within its tenant, enforcing per-tenant email uniqueness.

```go
func (s *SQLStore) Delete(ctx context.Context, tenantID, id string) error
```

- **Parâmetros:** `ctx context.Context`, `tenantID string`, `id string`
- **Retornos:** `error`

Delete removes a user by ID within the given tenant.

```go
func (s *SQLStore) Get(ctx context.Context, tenantID, id string) (User, error)
```

- **Parâmetros:** `ctx context.Context`, `tenantID string`, `id string`
- **Retornos:** `User`, `error`

Get retrieves a user by ID within the given tenant.

```go
func (s *SQLStore) GetByEmail(ctx context.Context, tenantID, email string) (User, error)
```

- **Parâmetros:** `ctx context.Context`, `tenantID string`, `email string`
- **Retornos:** `User`, `error`

GetByEmail retrieves a user by normalized email within the given tenant.

```go
func (s *SQLStore) List(ctx context.Context, tenantID string, filter ListFilter) ([]User, error)
```

- **Parâmetros:** `ctx context.Context`, `tenantID string`, `filter ListFilter`
- **Retornos:** `[]User`, `error`

List returns users belonging to tenantID matching filter, ordered by CreatedAt then ID.

```go
func (s *SQLStore) Update(ctx context.Context, user User) (User, error)
```

- **Parâmetros:** `ctx context.Context`, `user User`
- **Retornos:** `User`, `error`

Update persists changes to an existing user within its tenant.

#### `type Service` (struct)

```go
type Service struct {
	store         Store
	now           func() time.Time
	genID         func() string
	defaultStatus Status
}
```

Service coordinates multi-tenant user operations on top of a Store.
Every operation is fail-closed and requires a valid tenant in ctx via tenant.FromContext.

**Construtores:**

```go
func NewService(store Store, opts ...Option) *Service
```

- **Parâmetros:** `store Store`, `opts ...Option`
- **Retornos:** `*Service`

NewService creates a new Service backed by store.
If store is nil, an in-memory MemoryStore is created automatically.

**Métodos:**

```go
func (s *Service) Activate(ctx context.Context, id string) (User, error)
```

- **Parâmetros:** `ctx context.Context`, `id string`
- **Retornos:** `User`, `error`

Activate transitions a user's status to StatusActive within the tenant resolved from ctx.

```go
func (s *Service) AssignRole(ctx context.Context, id, role string) (User, error)
```

- **Parâmetros:** `ctx context.Context`, `id string`, `role string`
- **Retornos:** `User`, `error`

AssignRole adds role to the user if not already present (idempotent).

```go
func (s *Service) Create(ctx context.Context, user User) (User, error)
```

- **Parâmetros:** `ctx context.Context`, `user User`
- **Retornos:** `User`, `error`

Create creates a new user inside the tenant resolved from ctx.
Email is normalized to lowercase, and any TenantID set on input is overwritten
with the context tenant to guarantee strict tenant isolation.

```go
func (s *Service) Delete(ctx context.Context, id string) error
```

- **Parâmetros:** `ctx context.Context`, `id string`
- **Retornos:** `error`

Delete removes a user by ID within the tenant resolved from ctx.

```go
func (s *Service) Get(ctx context.Context, id string) (User, error)
```

- **Parâmetros:** `ctx context.Context`, `id string`
- **Retornos:** `User`, `error`

Get retrieves a user by ID within the tenant resolved from ctx.

```go
func (s *Service) GetByEmail(ctx context.Context, email string) (User, error)
```

- **Parâmetros:** `ctx context.Context`, `email string`
- **Retornos:** `User`, `error`

GetByEmail retrieves a user by email (case-insensitive) within the tenant resolved from ctx.

```go
func (s *Service) List(ctx context.Context, filter ListFilter) ([]User, error)
```

- **Parâmetros:** `ctx context.Context`, `filter ListFilter`
- **Retornos:** `[]User`, `error`

List returns users within the tenant resolved from ctx matching filter.

```go
func (s *Service) RevokeRole(ctx context.Context, id, role string) (User, error)
```

- **Parâmetros:** `ctx context.Context`, `id string`, `role string`
- **Retornos:** `User`, `error`

RevokeRole removes role from the user if present (idempotent).

```go
func (s *Service) Suspend(ctx context.Context, id string) (User, error)
```

- **Parâmetros:** `ctx context.Context`, `id string`
- **Retornos:** `User`, `error`

Suspend transitions a user's status to StatusSuspended within the tenant resolved from ctx.

```go
func (s *Service) Update(ctx context.Context, user User) (User, error)
```

- **Parâmetros:** `ctx context.Context`, `user User`
- **Retornos:** `User`, `error`

Update updates an existing user within the tenant resolved from ctx.
CreatedAt is preserved from the stored record and UpdatedAt is refreshed.

#### `type Status` (named)

```go
type Status string
```

Status represents the lifecycle state of a user account.

**Métodos:**

```go
func (s Status) IsValid() bool
```

- **Retornos:** `bool`

IsValid reports whether s is a recognized user status.

#### `type Store` (interface)

```go
type Store interface {
	Create(ctx context.Context, user User) (User, error)
	Get(ctx context.Context, tenantID, id string) (User, error)
	GetByEmail(ctx context.Context, tenantID, email string) (User, error)
	Update(ctx context.Context, user User) (User, error)
	Delete(ctx context.Context, tenantID, id string) error
	List(ctx context.Context, tenantID string, filter ListFilter) ([]User, error)
}
```

Store defines the persistence contract for multi-tenant user management.
Implementations must enforce strict isolation by tenantID.

**Métodos da interface:**

- `Create` (`func(ctx context.Context, user User) (User, error)`)
- `Get` (`func(ctx context.Context, tenantID, id string) (User, error)`)
- `GetByEmail` (`func(ctx context.Context, tenantID, email string) (User, error)`)
- `Update` (`func(ctx context.Context, user User) (User, error)`)
- `Delete` (`func(ctx context.Context, tenantID, id string) error`)
- `List` (`func(ctx context.Context, tenantID string, filter ListFilter) ([]User, error)`)

#### `type User` (struct)

```go
type User struct {
	ID        string            `json:"id"`
	TenantID  string            `json:"tenant_id"`
	Email     string            `json:"email"`
	Name      string            `json:"name,omitempty"`
	Status    Status            `json:"status"`
	Roles     []string          `json:"roles,omitempty"`
	Metadata  map[string]string `json:"metadata,omitempty"`
	CreatedAt time.Time         `json:"created_at"`
	UpdatedAt time.Time         `json:"updated_at"`
}
```

User represents a tenant-scoped user record.

**Campos:**

- `ID` (`string`) — tag ``json:"id"``
- `TenantID` (`string`) — tag ``json:"tenant_id"``
- `Email` (`string`) — tag ``json:"email"``
- `Name` (`string`) — tag ``json:"name,omitempty"``
- `Status` (`Status`) — tag ``json:"status"``
- `Roles` (`[]string`) — tag ``json:"roles,omitempty"``
- `Metadata` (`map[string]string`) — tag ``json:"metadata,omitempty"``
- `CreatedAt` (`time.Time`) — tag ``json:"created_at"``
- `UpdatedAt` (`time.Time`) — tag ``json:"updated_at"``

**Métodos:**

```go
func (u User) Clone() User
```

- **Retornos:** `User`

Clone returns a deep copy of u with defensively cloned slices and metadata.

```go
func (u User) ToActor() identity.Actor
```

- **Retornos:** `identity.Actor`

ToActor converts the user into an immutable identity.Actor of type identity.TypeUser.

