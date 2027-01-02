# Referência Completa de API — `github.com/promovaweb/go-sdk/infra/db`

> Gerado automaticamente via AST por `gosdk apidoc --write`. Não edite manualmente.

- Voltar para o guia do módulo: [README.md](./README.md)
- Resumo: 1 pacote(s), 5 tipo(s), 8 função(ões), 8 método(s), 1 constante(s), 11 variável(is)

## Pacote `db`

```go
import "github.com/promovaweb/go-sdk/infra/db"
```

Package db provides lightweight database migrations, panic-safe transaction
management, health checks, and fail-closed multi-tenant transaction scoping
built exclusively on the Go standard library (database/sql).

### Constantes

- `DefaultTableName` = `"schema_migrations"`: DefaultTableName is the default table used to track applied migrations.

### Variáveis e Erros

- `ErrDuplicateMigration`: ErrDuplicateMigration indicates that two migrations share the same version.
- `ErrInvalidMigration`: ErrInvalidMigration indicates that a migration definition is incomplete or invalid.
- `ErrInvalidSteps`: ErrInvalidSteps indicates that a non-positive step count was passed to Down.
- `ErrInvalidTableName`: ErrInvalidTableName indicates that a migrations table name failed validation.
- `ErrInvalidTenant`: ErrInvalidTenant indicates that a tenant identifier failed validation.
- `ErrInvalidTimeout`: ErrInvalidTimeout indicates that a negative timeout was passed to HealthCheck.
- `ErrMigrationNotFound`: ErrMigrationNotFound indicates that an applied migration version was not found in the supplied list.
- `ErrMissingTenant`: ErrMissingTenant indicates that no tenant identifier was provided.
- `ErrNilDB`: ErrNilDB indicates that a nil *sql.DB connection was provided.
- `ErrNilFunc`: ErrNilFunc indicates that a nil callback function was provided.
- `ErrNoDownMigration`: ErrNoDownMigration indicates that a migration has neither DownFunc nor DownSQL defined.

### Funções

```go
func HealthCheck(ctx context.Context, conn *sql.DB, timeout time.Duration) error
```

- **Parâmetros:** `ctx context.Context`, `conn *sql.DB`, `timeout time.Duration`
- **Retornos:** `error`

HealthCheck verifies database connectivity by calling PingContext with the
given timeout. If timeout is zero, ctx is used as-is. A negative timeout
returns ErrInvalidTimeout.

```go
func RequireTenant(tenantID string) (string, error)
```

- **Parâmetros:** `tenantID string`
- **Retornos:** `string`, `error`

RequireTenant validates tenantID in a fail-closed manner. It rejects empty
identifiers, lengths exceeding 128 characters, path traversal sequences, and
characters outside [a-zA-Z0-9._-].

```go
func WithTenantScope(
	ctx context.Context,
	conn *sql.DB,
	tenantID string,
	fn func(ctx context.Context, tx *sql.Tx, tenantID string) error,
) error
```

- **Parâmetros:** `ctx context.Context`, `conn *sql.DB`, `tenantID string`, `fn func(ctx context.Context, tx *sql.Tx, tenantID string) error`
- **Retornos:** `error`

WithTenantScope validates tenantID and executes fn inside a transaction,
passing the validated tenantID to fn. Validation happens before opening any
transaction (fail-closed).

```go
func WithTx(
	ctx context.Context,
	conn *sql.DB,
	opts *sql.TxOptions,
	fn func(ctx context.Context, tx *sql.Tx) error,
) error
```

- **Parâmetros:** `ctx context.Context`, `conn *sql.DB`, `opts *sql.TxOptions`, `fn func(ctx context.Context, tx *sql.Tx) error`
- **Retornos:** `error`

WithTx executes fn inside a database transaction. If fn returns an error or
panics, the transaction is rolled back automatically; panics are re-thrown
after rollback. If fn succeeds, the transaction is committed.

### Tipos

#### `type Migration` (struct)

```go
type Migration struct {
	Version  string
	Name     string
	UpSQL    string
	DownSQL  string
	UpFunc   func(ctx context.Context, tx *sql.Tx) error
	DownFunc func(ctx context.Context, tx *sql.Tx) error
}
```

Migration defines a single forward and optional rollback database migration.
When UpFunc is set, it takes precedence over UpSQL. Likewise, DownFunc takes
precedence over DownSQL.

**Campos:**

- `Version` (`string`)
- `Name` (`string`)
- `UpSQL` (`string`)
- `DownSQL` (`string`)
- `UpFunc` (`func(ctx context.Context, tx *sql.Tx) error`)
- `DownFunc` (`func(ctx context.Context, tx *sql.Tx) error`)

#### `type MigrationRecord` (struct)

```go
type MigrationRecord struct {
	Version   string
	Name      string
	AppliedAt time.Time
}
```

MigrationRecord represents a migration persisted in the migrations table.

**Campos:**

- `Version` (`string`)
- `Name` (`string`)
- `AppliedAt` (`time.Time`)

#### `type Migrator` (struct)

```go
type Migrator struct {
	db        *sql.DB
	tableName string
	clock     func() time.Time
}
```

Migrator manages schema migrations on a *sql.DB connection.

**Construtores:**

```go
func NewMigrator(conn *sql.DB, opts ...MigratorOption) (*Migrator, error)
```

- **Parâmetros:** `conn *sql.DB`, `opts ...MigratorOption`
- **Retornos:** `*Migrator`, `error`

NewMigrator creates a Migrator bound to conn with optional configuration.

**Métodos:**

```go
func (m *Migrator) Applied(ctx context.Context) ([]MigrationRecord, error)
```

- **Parâmetros:** `ctx context.Context`
- **Retornos:** `[]MigrationRecord`, `error`

Applied returns all applied migration records ordered by version ascending.

```go
func (m *Migrator) Down(ctx context.Context, migrations []Migration, steps int) (int, error)
```

- **Parâmetros:** `ctx context.Context`, `migrations []Migration`, `steps int`
- **Retornos:** `int`, `error`

Down reverts up to steps applied migrations in reverse Version order.
Each rollback runs inside its own atomic transaction together with removing
its tracking record. It returns the number of migrations reverted.

```go
func (m *Migrator) EnsureTable(ctx context.Context) error
```

- **Parâmetros:** `ctx context.Context`
- **Retornos:** `error`

EnsureTable creates the migrations tracking table if it does not already exist.

```go
func (m *Migrator) Pending(ctx context.Context, migrations []Migration) ([]Migration, error)
```

- **Parâmetros:** `ctx context.Context`, `migrations []Migration`
- **Retornos:** `[]Migration`, `error`

Pending returns the subset of migrations that have not yet been applied,
sorted by Version ascending.

```go
func (m *Migrator) TableName() string
```

- **Retornos:** `string`

TableName returns the validated migrations tracking table name.

```go
func (m *Migrator) Up(ctx context.Context, migrations []Migration) (int, error)
```

- **Parâmetros:** `ctx context.Context`, `migrations []Migration`
- **Retornos:** `int`, `error`

Up validates, sorts by Version ascending, and applies all pending migrations.
Each migration runs inside its own atomic transaction together with its
tracking record insert. It returns the number of migrations applied.

#### `type MigratorOption` (named)

```go
type MigratorOption func(*migratorConfig)
```

MigratorOption configures a Migrator instance.

**Construtores:**

```go
func WithClock(fn func() time.Time) MigratorOption
```

- **Parâmetros:** `fn func() time.Time`
- **Retornos:** `MigratorOption`

WithClock overrides the clock function used to record AppliedAt timestamps.
If fn is nil, the default UTC wall clock is retained.

```go
func WithTableName(name string) MigratorOption
```

- **Parâmetros:** `name string`
- **Retornos:** `MigratorOption`

WithTableName sets the table name used to store migration records.
The name must be non-empty and contain only ASCII letters, digits, and
underscores ([a-zA-Z0-9_]).

#### `type TenantScope` (struct)

```go
type TenantScope struct {
	tenantID string
}
```

TenantScope holds a validated tenant identifier for executing tenant-scoped
database transactions in a fail-closed manner.

**Construtores:**

```go
func NewTenantScope(tenantID string) (TenantScope, error)
```

- **Parâmetros:** `tenantID string`
- **Retornos:** `TenantScope`, `error`

NewTenantScope validates tenantID and returns a TenantScope.

**Métodos:**

```go
func (s TenantScope) Exec(
	ctx context.Context,
	conn *sql.DB,
	fn func(ctx context.Context, tx *sql.Tx, tenantID string) error,
) error
```

- **Parâmetros:** `ctx context.Context`, `conn *sql.DB`, `fn func(ctx context.Context, tx *sql.Tx, tenantID string) error`
- **Retornos:** `error`

Exec runs fn inside a database transaction scoped to the validated tenant.
If the TenantScope was not properly initialized with a valid tenant ID, it
fails closed without opening a transaction.

```go
func (s TenantScope) TenantID() string
```

- **Retornos:** `string`

TenantID returns the validated tenant identifier.

