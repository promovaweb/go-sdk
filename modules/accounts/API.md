# Referência Completa de API — `github.com/promovaweb/go-sdk/modules/accounts`

> Gerado automaticamente via AST por `gosdk apidoc --write`. Não edite manualmente.

- Voltar para o guia do módulo: [README.md](./README.md)
- Resumo: 1 pacote(s), 13 tipo(s), 8 função(ões), 49 método(s), 0 constante(s), 12 variável(is)

## Pacote `accounts`

```go
import "github.com/promovaweb/go-sdk/modules/accounts"
```

Package accounts provides multi-tenant account management, role-based membership,
and expiring invitations using fail-closed tenant isolation.

### Variáveis e Erros

- `ErrAccountExists`: ErrAccountExists indicates that an account with the same ID or slug already exists in the tenant.
- `ErrAccountNotFound`: ErrAccountNotFound indicates that the requested account does not exist in the tenant.
- `ErrInvalidAccount`: ErrInvalidAccount indicates that account input fields are invalid.
- `ErrInvalidInvitation`: ErrInvalidInvitation indicates that invitation input fields are invalid.
- `ErrInvalidRole`: ErrInvalidRole indicates that the provided role is not supported.
- `ErrInvitationAccepted`: ErrInvitationAccepted indicates that the invitation has already been accepted.
- `ErrInvitationExpired`: ErrInvitationExpired indicates that the invitation has passed its expiration time.
- `ErrInvitationNotFound`: ErrInvitationNotFound indicates that the invitation does not exist in the tenant.
- `ErrLastOwner`: ErrLastOwner indicates that removing or demoting the last owner of an account is forbidden.
- `ErrMemberExists`: ErrMemberExists indicates that the user is already a member of the account.
- `ErrMemberNotFound`: ErrMemberNotFound indicates that the user is not a member of the account.
- `ErrNilDB`: ErrNilDB indicates that a nil *sql.DB was provided to NewSQLStore.

### Funções

```go
func Migrations() fs.FS
```

- **Retornos:** `fs.FS`

Migrations returns an fs.FS containing the embedded SQL migration files
compatible with infra/db.Migrator.

### Tipos

#### `type Account` (struct)

```go
type Account struct {
	ID        string            `json:"id"`
	TenantID  string            `json:"tenant_id"`
	Name      string            `json:"name"`
	Slug      string            `json:"slug"`
	Metadata  map[string]string `json:"metadata,omitempty"`
	CreatedAt time.Time         `json:"created_at"`
	UpdatedAt time.Time         `json:"updated_at"`
}
```

Account represents a tenant-scoped account.

**Campos:**

- `ID` (`string`) — tag ``json:"id"``
- `TenantID` (`string`) — tag ``json:"tenant_id"``
- `Name` (`string`) — tag ``json:"name"``
- `Slug` (`string`) — tag ``json:"slug"``
- `Metadata` (`map[string]string`) — tag ``json:"metadata,omitempty"``
- `CreatedAt` (`time.Time`) — tag ``json:"created_at"``
- `UpdatedAt` (`time.Time`) — tag ``json:"updated_at"``

**Métodos:**

```go
func (a Account) Clone() Account
```

- **Retornos:** `Account`

Clone returns a deep copy of the account with defensively cloned Metadata.

#### `type CreateAccountInput` (struct)

```go
type CreateAccountInput struct {
	Name        string
	Slug        string
	OwnerUserID string
	Metadata    map[string]string
}
```

CreateAccountInput holds parameters for creating an account.

**Campos:**

- `Name` (`string`)
- `Slug` (`string`)
- `OwnerUserID` (`string`)
- `Metadata` (`map[string]string`)

#### `type Invitation` (struct)

```go
type Invitation struct {
	ID         string     `json:"id"`
	TenantID   string     `json:"tenant_id"`
	AccountID  string     `json:"account_id"`
	Email      string     `json:"email"`
	Role       Role       `json:"role"`
	InvitedBy  string     `json:"invited_by"`
	ExpiresAt  time.Time  `json:"expires_at"`
	AcceptedAt *time.Time `json:"accepted_at,omitempty"`
	CreatedAt  time.Time  `json:"created_at"`
}
```

Invitation represents a pending or accepted invitation to join an account.

**Campos:**

- `ID` (`string`) — tag ``json:"id"``
- `TenantID` (`string`) — tag ``json:"tenant_id"``
- `AccountID` (`string`) — tag ``json:"account_id"``
- `Email` (`string`) — tag ``json:"email"``
- `Role` (`Role`) — tag ``json:"role"``
- `InvitedBy` (`string`) — tag ``json:"invited_by"``
- `ExpiresAt` (`time.Time`) — tag ``json:"expires_at"``
- `AcceptedAt` (`*time.Time`) — tag ``json:"accepted_at,omitempty"``
- `CreatedAt` (`time.Time`) — tag ``json:"created_at"``

**Métodos:**

```go
func (i Invitation) Clone() Invitation
```

- **Retornos:** `Invitation`

Clone returns a deep copy of the invitation with defensively cloned AcceptedAt.

```go
func (i Invitation) IsAccepted() bool
```

- **Retornos:** `bool`

IsAccepted reports whether the invitation has already been accepted.

```go
func (i Invitation) IsExpired(now time.Time) bool
```

- **Parâmetros:** `now time.Time`
- **Retornos:** `bool`

IsExpired reports whether the invitation has expired relative to now.

#### `type InviteInput` (struct)

```go
type InviteInput struct {
	AccountID string
	Email     string
	Role      Role
	InvitedBy string
	TTL       time.Duration
}
```

InviteInput holds parameters for inviting a user to an account.

**Campos:**

- `AccountID` (`string`)
- `Email` (`string`)
- `Role` (`Role`)
- `InvitedBy` (`string`)
- `TTL` (`time.Duration`)

#### `type Member` (struct)

```go
type Member struct {
	AccountID string    `json:"account_id"`
	UserID    string    `json:"user_id"`
	Role      Role      `json:"role"`
	JoinedAt  time.Time `json:"joined_at"`
}
```

Member represents a user's membership and role in an account.

**Campos:**

- `AccountID` (`string`) — tag ``json:"account_id"``
- `UserID` (`string`) — tag ``json:"user_id"``
- `Role` (`Role`) — tag ``json:"role"``
- `JoinedAt` (`time.Time`) — tag ``json:"joined_at"``

#### `type MemoryStore` (struct)

```go
type MemoryStore struct {
	mu          sync.RWMutex
	accounts    map[string]map[string]Account           // tenantID -> accountID -> Account
	slugs       map[string]map[string]string            // tenantID -> slug -> accountID
	members     map[string]map[string]map[string]Member // tenantID -> accountID -> userID -> Member
	invitations map[string]map[string]Invitation        // tenantID -> invitationID -> Invitation
}
```

MemoryStore is a thread-safe, in-memory implementation of Store isolated by TenantID.

**Construtores:**

```go
func NewMemoryStore() *MemoryStore
```

- **Retornos:** `*MemoryStore`

NewMemoryStore creates an initialized MemoryStore ready for concurrent use.

**Métodos:**

```go
func (s *MemoryStore) AddMember(_ context.Context, tenantID string, member Member) error
```

- **Parâmetros:** `_ context.Context`, `tenantID string`, `member Member`
- **Retornos:** `error`

AddMember adds a user to an account within the specified tenant.

```go
func (s *MemoryStore) CreateAccount(_ context.Context, account Account) error
```

- **Parâmetros:** `_ context.Context`, `account Account`
- **Retornos:** `error`

CreateAccount stores a new account within its tenant, rejecting duplicate IDs or slugs.

```go
func (s *MemoryStore) CreateInvitation(_ context.Context, inv Invitation) error
```

- **Parâmetros:** `_ context.Context`, `inv Invitation`
- **Retornos:** `error`

CreateInvitation stores a new invitation within its tenant.

```go
func (s *MemoryStore) DeleteAccount(_ context.Context, tenantID, accountID string) error
```

- **Parâmetros:** `_ context.Context`, `tenantID string`, `accountID string`
- **Retornos:** `error`

DeleteAccount removes an account, its members, and its invitations within the specified tenant.

```go
func (s *MemoryStore) DeleteInvitation(_ context.Context, tenantID, invitationID string) error
```

- **Parâmetros:** `_ context.Context`, `tenantID string`, `invitationID string`
- **Retornos:** `error`

DeleteInvitation removes an invitation by ID within the specified tenant.

```go
func (s *MemoryStore) GetAccount(_ context.Context, tenantID, accountID string) (Account, error)
```

- **Parâmetros:** `_ context.Context`, `tenantID string`, `accountID string`
- **Retornos:** `Account`, `error`

GetAccount retrieves an account by ID within the specified tenant.

```go
func (s *MemoryStore) GetInvitation(_ context.Context, tenantID, invitationID string) (Invitation, error)
```

- **Parâmetros:** `_ context.Context`, `tenantID string`, `invitationID string`
- **Retornos:** `Invitation`, `error`

GetInvitation retrieves an invitation by ID within the specified tenant.

```go
func (s *MemoryStore) GetMember(_ context.Context, tenantID, accountID, userID string) (Member, error)
```

- **Parâmetros:** `_ context.Context`, `tenantID string`, `accountID string`, `userID string`
- **Retornos:** `Member`, `error`

GetMember retrieves an account member within the specified tenant.

```go
func (s *MemoryStore) ListAccounts(_ context.Context, tenantID string) ([]Account, error)
```

- **Parâmetros:** `_ context.Context`, `tenantID string`
- **Retornos:** `[]Account`, `error`

ListAccounts returns all accounts belonging to the specified tenant, ordered by CreatedAt then ID.

```go
func (s *MemoryStore) ListMembers(_ context.Context, tenantID, accountID string) ([]Member, error)
```

- **Parâmetros:** `_ context.Context`, `tenantID string`, `accountID string`
- **Retornos:** `[]Member`, `error`

ListMembers returns all members of an account within the specified tenant, ordered by JoinedAt then UserID.

```go
func (s *MemoryStore) ListUserAccounts(_ context.Context, tenantID, userID string) ([]Account, error)
```

- **Parâmetros:** `_ context.Context`, `tenantID string`, `userID string`
- **Retornos:** `[]Account`, `error`

ListUserAccounts returns all accounts in the tenant that the user belongs to, ordered by CreatedAt then ID.

```go
func (s *MemoryStore) RemoveMember(_ context.Context, tenantID, accountID, userID string) error
```

- **Parâmetros:** `_ context.Context`, `tenantID string`, `accountID string`, `userID string`
- **Retornos:** `error`

RemoveMember removes a user from an account, preventing removal of the last owner.

```go
func (s *MemoryStore) UpdateAccount(_ context.Context, account Account) error
```

- **Parâmetros:** `_ context.Context`, `account Account`
- **Retornos:** `error`

UpdateAccount updates an existing account within its tenant, enforcing slug uniqueness.

```go
func (s *MemoryStore) UpdateInvitation(_ context.Context, inv Invitation) error
```

- **Parâmetros:** `_ context.Context`, `inv Invitation`
- **Retornos:** `error`

UpdateInvitation updates an existing invitation within its tenant.

```go
func (s *MemoryStore) UpdateMemberRole(_ context.Context, tenantID, accountID, userID string, role Role) error
```

- **Parâmetros:** `_ context.Context`, `tenantID string`, `accountID string`, `userID string`, `role Role`
- **Retornos:** `error`

UpdateMemberRole updates a member's role, preventing demotion of the last owner.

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

WithClock overrides the clock used for timestamps and expiration checks.

```go
func WithIDGenerator(fn func() string) Option
```

- **Parâmetros:** `fn func() string`
- **Retornos:** `Option`

WithIDGenerator overrides the ID generator used for accounts and invitations.

```go
func WithInvitationTTL(ttl time.Duration) Option
```

- **Parâmetros:** `ttl time.Duration`
- **Retornos:** `Option`

WithInvitationTTL sets the default TTL for newly created invitations.

#### `type Role` (named)

```go
type Role string
```

Role represents a member's permission level within an account.

**Métodos:**

```go
func (r Role) String() string
```

- **Retornos:** `string`

String returns the string representation of the role.

```go
func (r Role) Valid() bool
```

- **Retornos:** `bool`

Valid reports whether r is one of the supported account roles.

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
func (s *SQLStore) AddMember(ctx context.Context, tenantID string, member Member) error
```

- **Parâmetros:** `ctx context.Context`, `tenantID string`, `member Member`
- **Retornos:** `error`

AddMember adds a user to an account within tenantID.

```go
func (s *SQLStore) CreateAccount(ctx context.Context, account Account) error
```

- **Parâmetros:** `ctx context.Context`, `account Account`
- **Retornos:** `error`

CreateAccount inserts a new account within its tenant, rejecting duplicate IDs or slugs.

```go
func (s *SQLStore) CreateInvitation(ctx context.Context, inv Invitation) error
```

- **Parâmetros:** `ctx context.Context`, `inv Invitation`
- **Retornos:** `error`

CreateInvitation stores a new invitation within its tenant.

```go
func (s *SQLStore) DeleteAccount(ctx context.Context, tenantID, accountID string) error
```

- **Parâmetros:** `ctx context.Context`, `tenantID string`, `accountID string`
- **Retornos:** `error`

DeleteAccount removes an account, its members, and its invitations within tenantID.

```go
func (s *SQLStore) DeleteInvitation(ctx context.Context, tenantID, invitationID string) error
```

- **Parâmetros:** `ctx context.Context`, `tenantID string`, `invitationID string`
- **Retornos:** `error`

DeleteInvitation removes an invitation by ID within tenantID.

```go
func (s *SQLStore) GetAccount(ctx context.Context, tenantID, accountID string) (Account, error)
```

- **Parâmetros:** `ctx context.Context`, `tenantID string`, `accountID string`
- **Retornos:** `Account`, `error`

GetAccount retrieves an account by ID within the specified tenant.

```go
func (s *SQLStore) GetInvitation(ctx context.Context, tenantID, invitationID string) (Invitation, error)
```

- **Parâmetros:** `ctx context.Context`, `tenantID string`, `invitationID string`
- **Retornos:** `Invitation`, `error`

GetInvitation retrieves an invitation by ID within tenantID.

```go
func (s *SQLStore) GetMember(ctx context.Context, tenantID, accountID, userID string) (Member, error)
```

- **Parâmetros:** `ctx context.Context`, `tenantID string`, `accountID string`, `userID string`
- **Retornos:** `Member`, `error`

GetMember retrieves an account member within tenantID.

```go
func (s *SQLStore) ListAccounts(ctx context.Context, tenantID string) ([]Account, error)
```

- **Parâmetros:** `ctx context.Context`, `tenantID string`
- **Retornos:** `[]Account`, `error`

ListAccounts returns all accounts belonging to tenantID ordered by CreatedAt then ID.

```go
func (s *SQLStore) ListMembers(ctx context.Context, tenantID, accountID string) ([]Member, error)
```

- **Parâmetros:** `ctx context.Context`, `tenantID string`, `accountID string`
- **Retornos:** `[]Member`, `error`

ListMembers returns all members of an account within tenantID, ordered by JoinedAt then UserID.

```go
func (s *SQLStore) ListUserAccounts(ctx context.Context, tenantID, userID string) ([]Account, error)
```

- **Parâmetros:** `ctx context.Context`, `tenantID string`, `userID string`
- **Retornos:** `[]Account`, `error`

ListUserAccounts returns all accounts in tenantID that userID belongs to.

```go
func (s *SQLStore) RemoveMember(ctx context.Context, tenantID, accountID, userID string) error
```

- **Parâmetros:** `ctx context.Context`, `tenantID string`, `accountID string`, `userID string`
- **Retornos:** `error`

RemoveMember removes a user from an account, preventing removal of the last owner.

```go
func (s *SQLStore) UpdateAccount(ctx context.Context, account Account) error
```

- **Parâmetros:** `ctx context.Context`, `account Account`
- **Retornos:** `error`

UpdateAccount updates an existing account within its tenant, enforcing slug uniqueness.

```go
func (s *SQLStore) UpdateInvitation(ctx context.Context, inv Invitation) error
```

- **Parâmetros:** `ctx context.Context`, `inv Invitation`
- **Retornos:** `error`

UpdateInvitation updates an existing invitation within its tenant.

```go
func (s *SQLStore) UpdateMemberRole(ctx context.Context, tenantID, accountID, userID string, role Role) error
```

- **Parâmetros:** `ctx context.Context`, `tenantID string`, `accountID string`, `userID string`, `role Role`
- **Retornos:** `error`

UpdateMemberRole updates a member's role, preventing demotion of the last owner.

#### `type Service` (struct)

```go
type Service struct {
	store         Store
	now           func() time.Time
	newID         func() string
	invitationTTL time.Duration
}
```

Service manages multi-tenant accounts, memberships, and invitations.
Every method requires a validated tenant in ctx via tenant.FromContext (fail-closed).

**Construtores:**

```go
func NewService(store Store, opts ...Option) *Service
```

- **Parâmetros:** `store Store`, `opts ...Option`
- **Retornos:** `*Service`

NewService creates a Service backed by store.
If store is nil, a new MemoryStore is created automatically.

**Métodos:**

```go
func (s *Service) AcceptInvitation(ctx context.Context, invitationID, userID string) (Member, error)
```

- **Parâmetros:** `ctx context.Context`, `invitationID string`, `userID string`
- **Retornos:** `Member`, `error`

AcceptInvitation validates expiration and acceptance state, adds userID to the account,
and marks the invitation as accepted.
If userID is empty, the authenticated actor ID from identity.FromContext(ctx) is used.

```go
func (s *Service) AddMember(ctx context.Context, accountID, userID string, role Role) (Member, error)
```

- **Parâmetros:** `ctx context.Context`, `accountID string`, `userID string`, `role Role`
- **Retornos:** `Member`, `error`

AddMember adds a user with the given role to an account in the current tenant.

```go
func (s *Service) CreateAccount(ctx context.Context, input CreateAccountInput) (Account, error)
```

- **Parâmetros:** `ctx context.Context`, `input CreateAccountInput`
- **Retornos:** `Account`, `error`

CreateAccount creates a new account in the current tenant.
If OwnerUserID is provided (or an authenticated actor exists in ctx), that user is added as RoleOwner.

```go
func (s *Service) DeleteAccount(ctx context.Context, accountID string) error
```

- **Parâmetros:** `ctx context.Context`, `accountID string`
- **Retornos:** `error`

DeleteAccount removes an account and its associated memberships and invitations in the current tenant.

```go
func (s *Service) GetAccount(ctx context.Context, accountID string) (Account, error)
```

- **Parâmetros:** `ctx context.Context`, `accountID string`
- **Retornos:** `Account`, `error`

GetAccount retrieves an account by ID within the current tenant.

```go
func (s *Service) Invite(ctx context.Context, input InviteInput) (Invitation, error)
```

- **Parâmetros:** `ctx context.Context`, `input InviteInput`
- **Retornos:** `Invitation`, `error`

Invite creates an expiring invitation for an email address to join an account.
If InvitedBy is empty, the authenticated actor ID from identity.FromContext(ctx) is used.

```go
func (s *Service) ListAccounts(ctx context.Context) ([]Account, error)
```

- **Parâmetros:** `ctx context.Context`
- **Retornos:** `[]Account`, `error`

ListAccounts returns all accounts in the current tenant.

```go
func (s *Service) ListMembers(ctx context.Context, accountID string) ([]Member, error)
```

- **Parâmetros:** `ctx context.Context`, `accountID string`
- **Retornos:** `[]Member`, `error`

ListMembers returns all members of an account in the current tenant.

```go
func (s *Service) ListUserAccounts(ctx context.Context, userID string) ([]Account, error)
```

- **Parâmetros:** `ctx context.Context`, `userID string`
- **Retornos:** `[]Account`, `error`

ListUserAccounts returns all accounts in the current tenant that userID belongs to.

```go
func (s *Service) RemoveMember(ctx context.Context, accountID, userID string) error
```

- **Parâmetros:** `ctx context.Context`, `accountID string`, `userID string`
- **Retornos:** `error`

RemoveMember removes a user from an account.
Removing the last RoleOwner returns ErrLastOwner.

```go
func (s *Service) RevokeInvitation(ctx context.Context, invitationID string) error
```

- **Parâmetros:** `ctx context.Context`, `invitationID string`
- **Retornos:** `error`

RevokeInvitation deletes a pending invitation in the current tenant.

```go
func (s *Service) UpdateAccount(ctx context.Context, accountID string, input UpdateAccountInput) (Account, error)
```

- **Parâmetros:** `ctx context.Context`, `accountID string`, `input UpdateAccountInput`
- **Retornos:** `Account`, `error`

UpdateAccount updates an account's name, slug, and/or metadata within the current tenant.

```go
func (s *Service) UpdateMemberRole(ctx context.Context, accountID, userID string, role Role) (Member, error)
```

- **Parâmetros:** `ctx context.Context`, `accountID string`, `userID string`, `role Role`
- **Retornos:** `Member`, `error`

UpdateMemberRole changes a member's role in an account.
Demoting the last RoleOwner returns ErrLastOwner.

#### `type Store` (interface)

```go
type Store interface {
	CreateAccount(ctx context.Context, account Account) error
	GetAccount(ctx context.Context, tenantID, accountID string) (Account, error)
	ListAccounts(ctx context.Context, tenantID string) ([]Account, error)
	UpdateAccount(ctx context.Context, account Account) error
	DeleteAccount(ctx context.Context, tenantID, accountID string) error

	AddMember(ctx context.Context, tenantID string, member Member) error
	GetMember(ctx context.Context, tenantID, accountID, userID string) (Member, error)
	UpdateMemberRole(ctx context.Context, tenantID, accountID, userID string, role Role) error
	RemoveMember(ctx context.Context, tenantID, accountID, userID string) error
	ListMembers(ctx context.Context, tenantID, accountID string) ([]Member, error)
	ListUserAccounts(ctx context.Context, tenantID, userID string) ([]Account, error)

	CreateInvitation(ctx context.Context, inv Invitation) error
	GetInvitation(ctx context.Context, tenantID, invitationID string) (Invitation, error)
	UpdateInvitation(ctx context.Context, inv Invitation) error
	DeleteInvitation(ctx context.Context, tenantID, invitationID string) error
}
```

Store defines the persistence contract for accounts, members, and invitations.
All operations must enforce strict isolation by tenantID.

**Métodos da interface:**

- `CreateAccount` (`func(ctx context.Context, account Account) error`)
- `GetAccount` (`func(ctx context.Context, tenantID, accountID string) (Account, error)`)
- `ListAccounts` (`func(ctx context.Context, tenantID string) ([]Account, error)`)
- `UpdateAccount` (`func(ctx context.Context, account Account) error`)
- `DeleteAccount` (`func(ctx context.Context, tenantID, accountID string) error`)
- `AddMember` (`func(ctx context.Context, tenantID string, member Member) error`)
- `GetMember` (`func(ctx context.Context, tenantID, accountID, userID string) (Member, error)`)
- `UpdateMemberRole` (`func(ctx context.Context, tenantID, accountID, userID string, role Role) error`)
- `RemoveMember` (`func(ctx context.Context, tenantID, accountID, userID string) error`)
- `ListMembers` (`func(ctx context.Context, tenantID, accountID string) ([]Member, error)`)
- `ListUserAccounts` (`func(ctx context.Context, tenantID, userID string) ([]Account, error)`)
- `CreateInvitation` (`func(ctx context.Context, inv Invitation) error`)
- `GetInvitation` (`func(ctx context.Context, tenantID, invitationID string) (Invitation, error)`)
- `UpdateInvitation` (`func(ctx context.Context, inv Invitation) error`)
- `DeleteInvitation` (`func(ctx context.Context, tenantID, invitationID string) error`)

#### `type UpdateAccountInput` (struct)

```go
type UpdateAccountInput struct {
	Name     string
	Slug     string
	Metadata map[string]string
}
```

UpdateAccountInput holds parameters for updating an account.

**Campos:**

- `Name` (`string`)
- `Slug` (`string`)
- `Metadata` (`map[string]string`)

