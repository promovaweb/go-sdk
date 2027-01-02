# Referência Completa de API — `github.com/promovaweb/go-sdk/modules/credits`

> Gerado automaticamente via AST por `gosdk apidoc --write`. Não edite manualmente.

- Voltar para o guia do módulo: [README.md](./README.md)
- Resumo: 1 pacote(s), 19 tipo(s), 9 função(ões), 27 método(s), 0 constante(s), 9 variável(is)

## Pacote `credits`

```go
import "github.com/promovaweb/go-sdk/modules/credits"
```

Package credits provides an immutable credit ledger, FIFO expiring credit lots,
preventive holds (reserve/commit/release), and unit-based metering isolated by
tenant and actor using integer int64 accounting.

### Variáveis e Erros

- `ErrEmptyHoldID`: ErrEmptyHoldID indicates that a hold identifier was not provided.
- `ErrEmptyWalletID`: ErrEmptyWalletID indicates that a wallet identifier was not provided.
- `ErrHoldClosed`: ErrHoldClosed indicates that the hold has already been committed or released.
- `ErrHoldNotFound`: ErrHoldNotFound indicates that the requested hold does not exist in the current tenant.
- `ErrInsufficientCredits`: ErrInsufficientCredits indicates that the wallet does not have enough available credits.
- `ErrInvalidAmount`: ErrInvalidAmount indicates that an amount or unit count is invalid (zero, negative, overflow, or exceeds hold).
- `ErrNilDB`: ErrNilDB is returned when NewSQLStore receives a nil *sql.DB.
- `ErrNilStore`: ErrNilStore indicates that a Service was initialized without a Store.
- `ErrUnknownMeter`: ErrUnknownMeter indicates that no valid rate is configured for the requested meter.

### Funções

```go
func Migrations() fs.FS
```

- **Retornos:** `fs.FS`

Migrations returns an fs.FS containing the embedded SQL migration files
compatible with infra/db.Migrator.

### Tipos

#### `type Balance` (struct)

```go
type Balance struct {
	WalletID  string `json:"wallet_id"`
	Available int64  `json:"available"`
	Reserved  int64  `json:"reserved"`
	Total     int64  `json:"total"`
}
```

Balance represents a wallet's point-in-time credit balance in integer units.

**Campos:**

- `WalletID` (`string`) — tag ``json:"wallet_id"``
- `Available` (`int64`) — tag ``json:"available"``
- `Reserved` (`int64`) — tag ``json:"reserved"``
- `Total` (`int64`) — tag ``json:"total"``

#### `type CommitRequest` (struct)

```go
type CommitRequest struct {
	ActorID      string
	ActualAmount int64
	Now          time.Time
	NewID        func() string
}
```

CommitRequest holds normalized parameters passed from Service to Store.Commit.

**Campos:**

- `ActorID` (`string`)
- `ActualAmount` (`int64`)
- `Now` (`time.Time`)
- `NewID` (`func() string`)

#### `type DebitOptions` (struct)

```go
type DebitOptions struct {
	IdempotencyKey string
	Source         string
	Meter          string
	Metadata       map[string]string
}
```

DebitOptions configures optional attributes for a credit debit.

**Campos:**

- `IdempotencyKey` (`string`)
- `Source` (`string`)
- `Meter` (`string`)
- `Metadata` (`map[string]string`)

#### `type DebitRequest` (struct)

```go
type DebitRequest struct {
	ActorID        string
	Amount         int64
	IdempotencyKey string
	Source         string
	Meter          string
	Metadata       map[string]string
	Now            time.Time
	NewID          func() string
}
```

DebitRequest holds normalized parameters passed from Service to Store.Debit.

**Campos:**

- `ActorID` (`string`)
- `Amount` (`int64`)
- `IdempotencyKey` (`string`)
- `Source` (`string`)
- `Meter` (`string`)
- `Metadata` (`map[string]string`)
- `Now` (`time.Time`)
- `NewID` (`func() string`)

#### `type EntryKind` (named)

```go
type EntryKind string
```

EntryKind classifies an immutable ledger entry.

#### `type GrantOptions` (struct)

```go
type GrantOptions struct {
	ExpiresAt      *time.Time
	IdempotencyKey string
	Source         string
	Metadata       map[string]string
}
```

GrantOptions configures optional attributes for a credit grant.

**Campos:**

- `ExpiresAt` (`*time.Time`)
- `IdempotencyKey` (`string`)
- `Source` (`string`)
- `Metadata` (`map[string]string`)

#### `type GrantRequest` (struct)

```go
type GrantRequest struct {
	ActorID        string
	Amount         int64
	ExpiresAt      *time.Time
	IdempotencyKey string
	Source         string
	Metadata       map[string]string
	Now            time.Time
	NewID          func() string
}
```

GrantRequest holds normalized parameters passed from Service to Store.Grant.

**Campos:**

- `ActorID` (`string`)
- `Amount` (`int64`)
- `ExpiresAt` (`*time.Time`)
- `IdempotencyKey` (`string`)
- `Source` (`string`)
- `Metadata` (`map[string]string`)
- `Now` (`time.Time`)
- `NewID` (`func() string`)

#### `type Hold` (struct)

```go
type Hold struct {
	ID             string     `json:"id"`
	TenantID       string     `json:"tenant_id"`
	WalletID       string     `json:"wallet_id"`
	Amount         int64      `json:"amount"`
	Status         HoldStatus `json:"status"`
	IdempotencyKey string     `json:"idempotency_key,omitempty"`
	CreatedAt      time.Time  `json:"created_at"`
}
```

Hold represents a preventive credit reservation against a wallet.

**Campos:**

- `ID` (`string`) — tag ``json:"id"``
- `TenantID` (`string`) — tag ``json:"tenant_id"``
- `WalletID` (`string`) — tag ``json:"wallet_id"``
- `Amount` (`int64`) — tag ``json:"amount"``
- `Status` (`HoldStatus`) — tag ``json:"status"``
- `IdempotencyKey` (`string`) — tag ``json:"idempotency_key,omitempty"``
- `CreatedAt` (`time.Time`) — tag ``json:"created_at"``

#### `type HoldStatus` (named)

```go
type HoldStatus string
```

HoldStatus describes the lifecycle state of a preventive credit reservation.

#### `type LedgerEntry` (struct)

```go
type LedgerEntry struct {
	ID             string            `json:"id"`
	TenantID       string            `json:"tenant_id"`
	WalletID       string            `json:"wallet_id"`
	ActorID        string            `json:"actor_id,omitempty"`
	Kind           EntryKind         `json:"kind"`
	Amount         int64             `json:"amount"`
	BalanceAfter   int64             `json:"balance_after"`
	IdempotencyKey string            `json:"idempotency_key,omitempty"`
	Source         string            `json:"source,omitempty"`
	Meter          string            `json:"meter,omitempty"`
	ExpiresAt      *time.Time        `json:"expires_at,omitempty"`
	Metadata       map[string]string `json:"metadata,omitempty"`
	CreatedAt      time.Time         `json:"created_at"`
}
```

LedgerEntry represents a single immutable accounting record in a wallet's ledger.

**Campos:**

- `ID` (`string`) — tag ``json:"id"``
- `TenantID` (`string`) — tag ``json:"tenant_id"``
- `WalletID` (`string`) — tag ``json:"wallet_id"``
- `ActorID` (`string`) — tag ``json:"actor_id,omitempty"``
- `Kind` (`EntryKind`) — tag ``json:"kind"``
- `Amount` (`int64`) — tag ``json:"amount"``
- `BalanceAfter` (`int64`) — tag ``json:"balance_after"``
- `IdempotencyKey` (`string`) — tag ``json:"idempotency_key,omitempty"``
- `Source` (`string`) — tag ``json:"source,omitempty"``
- `Meter` (`string`) — tag ``json:"meter,omitempty"``
- `ExpiresAt` (`*time.Time`) — tag ``json:"expires_at,omitempty"``
- `Metadata` (`map[string]string`) — tag ``json:"metadata,omitempty"``
- `CreatedAt` (`time.Time`) — tag ``json:"created_at"``

**Métodos:**

```go
func (e LedgerEntry) Clone() LedgerEntry
```

- **Retornos:** `LedgerEntry`

Clone returns a deep copy of the ledger entry with defensively cloned pointer and map fields.

#### `type MemoryStore` (struct)

```go
type MemoryStore struct {
	mu           sync.Mutex
	wallets      map[walletKey]*walletState
	holds        map[holdKey]*holdRecord
	entryIdemp   map[idempotencyKey]LedgerEntry
	reserveIdemp map[idempotencyKey]Hold
}
```

MemoryStore is an in-memory, thread-safe Store implementation isolated by tenant.

**Construtores:**

```go
func NewMemoryStore() *MemoryStore
```

- **Retornos:** `*MemoryStore`

NewMemoryStore creates an initialized in-memory Store.

**Métodos:**

```go
func (m *MemoryStore) Balance(_ context.Context, tenantID, walletID string, now time.Time, newID func() string) (Balance, error)
```

- **Parâmetros:** `_ context.Context`, `tenantID string`, `walletID string`, `now time.Time`, `newID func() string`
- **Retornos:** `Balance`, `error`

Balance returns the wallet's available, reserved, and total balance after expiring due lots.

```go
func (m *MemoryStore) Commit(_ context.Context, tenantID, holdID string, req CommitRequest) (LedgerEntry, error)
```

- **Parâmetros:** `_ context.Context`, `tenantID string`, `holdID string`, `req CommitRequest`
- **Retornos:** `LedgerEntry`, `error`

Commit finalizes an open hold, consuming actualAmount and returning any unused difference.

```go
func (m *MemoryStore) Debit(_ context.Context, tenantID, walletID string, req DebitRequest) (LedgerEntry, error)
```

- **Parâmetros:** `_ context.Context`, `tenantID string`, `walletID string`, `req DebitRequest`
- **Retornos:** `LedgerEntry`, `error`

Debit atomically deducts credits in FIFO expiration order and appends a KindDebit ledger entry.

```go
func (m *MemoryStore) Grant(_ context.Context, tenantID, walletID string, req GrantRequest) (LedgerEntry, error)
```

- **Parâmetros:** `_ context.Context`, `tenantID string`, `walletID string`, `req GrantRequest`
- **Retornos:** `LedgerEntry`, `error`

Grant adds a new credit lot to the wallet and appends a KindGrant ledger entry.

```go
func (m *MemoryStore) Release(_ context.Context, tenantID, holdID string, req ReleaseRequest) error
```

- **Parâmetros:** `_ context.Context`, `tenantID string`, `holdID string`, `req ReleaseRequest`
- **Retornos:** `error`

Release cancels an open hold and returns all reserved credits to available balance.

```go
func (m *MemoryStore) Reserve(_ context.Context, tenantID, walletID string, req ReserveRequest) (Hold, error)
```

- **Parâmetros:** `_ context.Context`, `tenantID string`, `walletID string`, `req ReserveRequest`
- **Retornos:** `Hold`, `error`

Reserve creates an open hold by moving credits from available to reserved.

```go
func (m *MemoryStore) Statement(_ context.Context, tenantID, walletID string, now time.Time, newID func() string, limit, offset int) ([]LedgerEntry, error)
```

- **Parâmetros:** `_ context.Context`, `tenantID string`, `walletID string`, `now time.Time`, `newID func() string`, `limit int`, `offset int`
- **Retornos:** `[]LedgerEntry`, `error`

Statement returns paginated ledger entries in chronological order after expiring due lots.

#### `type Option` (named)

```go
type Option func(*Service)
```

Option customizes a Service instance.

**Construtores:**

```go
func WithClock(fn func() time.Time) Option
```

- **Parâmetros:** `fn func() time.Time`
- **Retornos:** `Option`

WithClock overrides the UTC clock used by Service (useful for deterministic tests).

```go
func WithIDGenerator(fn func() string) Option
```

- **Parâmetros:** `fn func() string`
- **Retornos:** `Option`

WithIDGenerator overrides the default entry and hold ID generator.

```go
func WithRateTable(rt *RateTable) Option
```

- **Parâmetros:** `rt *RateTable`
- **Retornos:** `Option`

WithRateTable attaches a RateTable to the Service for metered debits.

#### `type RateTable` (struct)

```go
type RateTable struct {
	mu    sync.RWMutex
	rates map[string]int64
}
```

RateTable stores integer unit costs per meter name in a thread-safe map.

**Construtores:**

```go
func NewRateTable() *RateTable
```

- **Retornos:** `*RateTable`

NewRateTable creates an empty RateTable.

**Métodos:**

```go
func (rt *RateTable) DeleteRate(meter string)
```

- **Parâmetros:** `meter string`

DeleteRate removes the rate configured for meter.

```go
func (rt *RateTable) Rate(meter string) (int64, bool)
```

- **Parâmetros:** `meter string`
- **Retornos:** `int64`, `bool`

Rate returns the configured unit cost for meter and whether it exists.

```go
func (rt *RateTable) SetRate(meter string, unitCost int64)
```

- **Parâmetros:** `meter string`, `unitCost int64`

SetRate configures the integer unit cost for meter.
If meter is empty or unitCost is not positive, any existing rate for meter is removed.

#### `type ReleaseRequest` (struct)

```go
type ReleaseRequest struct {
	ActorID string
	Now     time.Time
	NewID   func() string
}
```

ReleaseRequest holds normalized parameters passed from Service to Store.Release.

**Campos:**

- `ActorID` (`string`)
- `Now` (`time.Time`)
- `NewID` (`func() string`)

#### `type ReserveRequest` (struct)

```go
type ReserveRequest struct {
	ActorID        string
	Amount         int64
	IdempotencyKey string
	Now            time.Time
	NewID          func() string
}
```

ReserveRequest holds normalized parameters passed from Service to Store.Reserve.

**Campos:**

- `ActorID` (`string`)
- `Amount` (`int64`)
- `IdempotencyKey` (`string`)
- `Now` (`time.Time`)
- `NewID` (`func() string`)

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
func (s *SQLStore) Balance(ctx context.Context, tenantID, walletID string, now time.Time, newID func() string) (Balance, error)
```

- **Parâmetros:** `ctx context.Context`, `tenantID string`, `walletID string`, `now time.Time`, `newID func() string`
- **Retornos:** `Balance`, `error`

Balance returns the wallet's available, reserved, and total balance after expiring due lots.

```go
func (s *SQLStore) Commit(ctx context.Context, tenantID, holdID string, req CommitRequest) (LedgerEntry, error)
```

- **Parâmetros:** `ctx context.Context`, `tenantID string`, `holdID string`, `req CommitRequest`
- **Retornos:** `LedgerEntry`, `error`

Commit finalizes an open hold, consuming actualAmount and returning any unused difference.

```go
func (s *SQLStore) Debit(ctx context.Context, tenantID, walletID string, req DebitRequest) (LedgerEntry, error)
```

- **Parâmetros:** `ctx context.Context`, `tenantID string`, `walletID string`, `req DebitRequest`
- **Retornos:** `LedgerEntry`, `error`

Debit atomically deducts credits in FIFO expiration order and appends a KindDebit ledger entry.

```go
func (s *SQLStore) Grant(ctx context.Context, tenantID, walletID string, req GrantRequest) (LedgerEntry, error)
```

- **Parâmetros:** `ctx context.Context`, `tenantID string`, `walletID string`, `req GrantRequest`
- **Retornos:** `LedgerEntry`, `error`

Grant adds a new credit lot to the wallet and appends a KindGrant ledger entry.

```go
func (s *SQLStore) Release(ctx context.Context, tenantID, holdID string, req ReleaseRequest) error
```

- **Parâmetros:** `ctx context.Context`, `tenantID string`, `holdID string`, `req ReleaseRequest`
- **Retornos:** `error`

Release cancels an open hold and returns all reserved credits to available balance.

```go
func (s *SQLStore) Reserve(ctx context.Context, tenantID, walletID string, req ReserveRequest) (Hold, error)
```

- **Parâmetros:** `ctx context.Context`, `tenantID string`, `walletID string`, `req ReserveRequest`
- **Retornos:** `Hold`, `error`

Reserve creates an open hold by moving credits from available to reserved.

```go
func (s *SQLStore) Statement(ctx context.Context, tenantID, walletID string, now time.Time, newID func() string, limit, offset int) ([]LedgerEntry, error)
```

- **Parâmetros:** `ctx context.Context`, `tenantID string`, `walletID string`, `now time.Time`, `newID func() string`, `limit int`, `offset int`
- **Retornos:** `[]LedgerEntry`, `error`

Statement returns paginated ledger entries in chronological order after expiring due lots.

#### `type Service` (struct)

```go
type Service struct {
	store Store
	clock func() time.Time
	idGen func() string
	rates *RateTable
}
```

Service orchestrates tenant-isolated credit accounting, holds, and metering.

**Construtores:**

```go
func NewService(store Store, opts ...Option) *Service
```

- **Parâmetros:** `store Store`, `opts ...Option`
- **Retornos:** `*Service`

NewService creates a new credit Service backed by store.

**Métodos:**

```go
func (s *Service) Balance(ctx context.Context, walletID string) (Balance, error)
```

- **Parâmetros:** `ctx context.Context`, `walletID string`
- **Retornos:** `Balance`, `error`

Balance returns the current available, reserved, and total credits for walletID
after applying any lot expirations up to the current clock time.

```go
func (s *Service) Commit(ctx context.Context, holdID string, actualAmount int64) (LedgerEntry, error)
```

- **Parâmetros:** `ctx context.Context`, `holdID string`, `actualAmount int64`
- **Retornos:** `LedgerEntry`, `error`

Commit finalizes an open hold, consuming actualAmount and returning any unused
difference (hold.Amount - actualAmount) back to the wallet's available balance.

```go
func (s *Service) Debit(ctx context.Context, walletID string, amount int64, opts DebitOptions) (LedgerEntry, error)
```

- **Parâmetros:** `ctx context.Context`, `walletID string`, `amount int64`, `opts DebitOptions`
- **Retornos:** `LedgerEntry`, `error`

Debit atomically deducts amount from walletID in the current tenant.
It is idempotent when opts.IdempotencyKey is non-empty and fails with
ErrInsufficientCredits if the wallet's available balance is lower than amount.

```go
func (s *Service) Grant(ctx context.Context, walletID string, amount int64, opts GrantOptions) (LedgerEntry, error)
```

- **Parâmetros:** `ctx context.Context`, `walletID string`, `amount int64`, `opts GrantOptions`
- **Retornos:** `LedgerEntry`, `error`

Grant credits amount to walletID in the current tenant.
Grants with ExpiresAt are consumed in FIFO order by earliest expiration.

```go
func (s *Service) MeteredDebit(ctx context.Context, walletID, meter string, units int64, idempotencyKey string) (LedgerEntry, error)
```

- **Parâmetros:** `ctx context.Context`, `walletID string`, `meter string`, `units int64`, `idempotencyKey string`
- **Retornos:** `LedgerEntry`, `error`

MeteredDebit calculates total cost as units * unitCost from the Service's RateTable
and atomically debits walletID with idempotency support.

```go
func (s *Service) Rates() *RateTable
```

- **Retornos:** `*RateTable`

Rates returns the RateTable configured on the Service.

```go
func (s *Service) Release(ctx context.Context, holdID string) error
```

- **Parâmetros:** `ctx context.Context`, `holdID string`
- **Retornos:** `error`

Release cancels an open hold and returns all reserved credits to the wallet's available balance.

```go
func (s *Service) Reserve(ctx context.Context, walletID string, amount int64, idempotencyKey string) (Hold, error)
```

- **Parâmetros:** `ctx context.Context`, `walletID string`, `amount int64`, `idempotencyKey string`
- **Retornos:** `Hold`, `error`

Reserve places a preventive hold of amount on walletID in the current tenant.
It is idempotent when idempotencyKey is non-empty.

```go
func (s *Service) Statement(ctx context.Context, walletID string, limit, offset int) ([]LedgerEntry, error)
```

- **Parâmetros:** `ctx context.Context`, `walletID string`, `limit int`, `offset int`
- **Retornos:** `[]LedgerEntry`, `error`

Statement returns ledger entries for walletID in chronological order with
offset/limit pagination. A non-positive limit returns all entries from offset.

#### `type Store` (interface)

```go
type Store interface {
	Grant(ctx context.Context, tenantID, walletID string, req GrantRequest) (LedgerEntry, error)
	Debit(ctx context.Context, tenantID, walletID string, req DebitRequest) (LedgerEntry, error)
	Reserve(ctx context.Context, tenantID, walletID string, req ReserveRequest) (Hold, error)
	Commit(ctx context.Context, tenantID, holdID string, req CommitRequest) (LedgerEntry, error)
	Release(ctx context.Context, tenantID, holdID string, req ReleaseRequest) error
	Balance(ctx context.Context, tenantID, walletID string, now time.Time, newID func() string) (Balance, error)
	Statement(ctx context.Context, tenantID, walletID string, now time.Time, newID func() string, limit, offset int) ([]LedgerEntry, error)
}
```

Store defines the atomic multi-tenant persistence contract for the credit ledger.

**Métodos da interface:**

- `Grant` (`func(ctx context.Context, tenantID, walletID string, req GrantRequest) (LedgerEntry, error)`)
- `Debit` (`func(ctx context.Context, tenantID, walletID string, req DebitRequest) (LedgerEntry, error)`)
- `Reserve` (`func(ctx context.Context, tenantID, walletID string, req ReserveRequest) (Hold, error)`)
- `Commit` (`func(ctx context.Context, tenantID, holdID string, req CommitRequest) (LedgerEntry, error)`)
- `Release` (`func(ctx context.Context, tenantID, holdID string, req ReleaseRequest) error`)
- `Balance` (`func(ctx context.Context, tenantID, walletID string, now time.Time, newID func() string) (Balance, error)`)
- `Statement` (`func(ctx context.Context, tenantID, walletID string, now time.Time, newID func() string, limit, offset int) ([]LedgerEntry, error)`)

