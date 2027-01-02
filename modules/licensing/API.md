# Referência Completa de API — `github.com/promovaweb/go-sdk/modules/licensing`

> Gerado automaticamente via AST por `gosdk apidoc --write`. Não edite manualmente.

- Voltar para o guia do módulo: [README.md](./README.md)
- Resumo: 1 pacote(s), 12 tipo(s), 14 função(ões), 32 método(s), 0 constante(s), 15 variável(is)

## Pacote `licensing`

```go
import "github.com/promovaweb/go-sdk/modules/licensing"
```

Package licensing provides multi-tenant software license management,
human-readable checksummed serial keys, seat/machine activations,
entitlements, and 100% offline Ed25519 token verification.

### Variáveis e Erros

- `ErrActivationNotFound`: ErrActivationNotFound indicates the machine fingerprint is not activated on the license.
- `ErrInvalidChecksum`: ErrInvalidChecksum indicates a license key failed checksum verification.
- `ErrInvalidFingerprint`: ErrInvalidFingerprint indicates an empty or invalid machine fingerprint.
- `ErrInvalidKey`: ErrInvalidKey indicates a malformed license key or invalid prefix.
- `ErrInvalidLicense`: ErrInvalidLicense indicates invalid license input fields.
- `ErrInvalidSignature`: ErrInvalidSignature indicates an offline token failed Ed25519 signature verification.
- `ErrInvalidToken`: ErrInvalidToken indicates a malformed offline token or invalid key/claims.
- `ErrLicenseAlreadyExists`: ErrLicenseAlreadyExists indicates a license with the same ID or key already exists.
- `ErrLicenseExpired`: ErrLicenseExpired indicates the license has expired.
- `ErrLicenseNotFound`: ErrLicenseNotFound indicates no matching license exists in the current tenant.
- `ErrLicenseRevoked`: ErrLicenseRevoked indicates the license has been permanently revoked.
- `ErrLicenseSuspended`: ErrLicenseSuspended indicates the license is currently suspended.
- `ErrMaxActivationsReached`: ErrMaxActivationsReached indicates all available seats/activations are occupied.
- `ErrNilDB`: ErrNilDB is returned when NewSQLStore receives a nil *sql.DB.
- `ErrTokenExpired`: ErrTokenExpired indicates an offline token has expired.

### Funções

```go
func GenerateKey(prefix string) (string, error)
```

- **Parâmetros:** `prefix string`
- **Retornos:** `string`, `error`

GenerateKey generates a human-readable license key in the format
PREFIX-XXXX-XXXX-XXXX-CCCC using an unambiguous Base32 alphabet
(without 0, O, 1, or I) and an embedded 4-character checksum.

```go
func GenerateKeyPair() (ed25519.PublicKey, ed25519.PrivateKey, error)
```

- **Retornos:** `ed25519.PublicKey`, `ed25519.PrivateKey`, `error`

GenerateKeyPair generates a new Ed25519 public/private key pair for signing
and verifying offline license tokens.

```go
func Migrations() fs.FS
```

- **Retornos:** `fs.FS`

Migrations returns an fs.FS containing the embedded SQL migration files
compatible with infra/db.Migrator.

```go
func NormalizeKey(key string) string
```

- **Parâmetros:** `key string`
- **Retornos:** `string`

NormalizeKey trims surrounding whitespace and converts key to uppercase.

```go
func SignOfflineToken(priv ed25519.PrivateKey, claims OfflineClaims) (string, error)
```

- **Parâmetros:** `priv ed25519.PrivateKey`, `claims OfflineClaims`
- **Retornos:** `string`, `error`

SignOfflineToken serializes claims as JSON, encodes them with base64url (no padding),
signs the encoded payload with priv (Ed25519), and returns "<payload>.<sig>".

```go
func ValidateKeyFormat(key string) error
```

- **Parâmetros:** `key string`
- **Retornos:** `error`

ValidateKeyFormat validates the structure, character set, and embedded
checksum of a license key before any database or store lookup.

### Tipos

#### `type Activation` (struct)

```go
type Activation struct {
	LicenseID   string    `json:"license_id"`
	Fingerprint string    `json:"fingerprint"`
	Label       string    `json:"label,omitempty"`
	ActivatedAt time.Time `json:"activated_at"`
	LastSeenAt  time.Time `json:"last_seen_at"`
}
```

Activation represents a single machine/seat bound to a license.

**Campos:**

- `LicenseID` (`string`) — tag ``json:"license_id"``
- `Fingerprint` (`string`) — tag ``json:"fingerprint"``
- `Label` (`string`) — tag ``json:"label,omitempty"``
- `ActivatedAt` (`time.Time`) — tag ``json:"activated_at"``
- `LastSeenAt` (`time.Time`) — tag ``json:"last_seen_at"``

#### `type IssueInput` (struct)

```go
type IssueInput struct {
	Prefix         string
	Key            string
	Product        string
	Plan           string
	CustomerID     string
	MaxActivations int
	Entitlements   []string
	ExpiresAt      *time.Time
	Metadata       map[string]string
}
```

IssueInput holds parameters for issuing a new license.

**Campos:**

- `Prefix` (`string`)
- `Key` (`string`)
- `Product` (`string`)
- `Plan` (`string`)
- `CustomerID` (`string`)
- `MaxActivations` (`int`)
- `Entitlements` (`[]string`)
- `ExpiresAt` (`*time.Time`)
- `Metadata` (`map[string]string`)

#### `type License` (struct)

```go
type License struct {
	ID             string            `json:"id"`
	TenantID       string            `json:"tenant_id"`
	Key            string            `json:"key"`
	Product        string            `json:"product"`
	Plan           string            `json:"plan"`
	CustomerID     string            `json:"customer_id,omitempty"`
	Status         Status            `json:"status"`
	MaxActivations int               `json:"max_activations"`
	Entitlements   []string          `json:"entitlements,omitempty"`
	ExpiresAt      *time.Time        `json:"expires_at,omitempty"`
	Metadata       map[string]string `json:"metadata,omitempty"`
	CreatedAt      time.Time         `json:"created_at"`
	UpdatedAt      time.Time         `json:"updated_at"`
}
```

License represents a multi-tenant software license with seat limits and entitlements.

**Campos:**

- `ID` (`string`) — tag ``json:"id"``
- `TenantID` (`string`) — tag ``json:"tenant_id"``
- `Key` (`string`) — tag ``json:"key"``
- `Product` (`string`) — tag ``json:"product"``
- `Plan` (`string`) — tag ``json:"plan"``
- `CustomerID` (`string`) — tag ``json:"customer_id,omitempty"``
- `Status` (`Status`) — tag ``json:"status"``
- `MaxActivations` (`int`) — tag ``json:"max_activations"``
- `Entitlements` (`[]string`) — tag ``json:"entitlements,omitempty"``
- `ExpiresAt` (`*time.Time`) — tag ``json:"expires_at,omitempty"``
- `Metadata` (`map[string]string`) — tag ``json:"metadata,omitempty"``
- `CreatedAt` (`time.Time`) — tag ``json:"created_at"``
- `UpdatedAt` (`time.Time`) — tag ``json:"updated_at"``

**Métodos:**

```go
func (l License) Clone() License
```

- **Retornos:** `License`

Clone returns a deep copy of l with defensive copies of slices, maps, and pointers.

```go
func (l License) HasEntitlement(entitlement string) bool
```

- **Parâmetros:** `entitlement string`
- **Retornos:** `bool`

HasEntitlement reports whether entitlement is granted by the license.

```go
func (l License) IsExpired(now time.Time) bool
```

- **Parâmetros:** `now time.Time`
- **Retornos:** `bool`

IsExpired reports whether the license has an expiration time at or before now.

#### `type MemoryStore` (struct)

```go
type MemoryStore struct {
	mu      sync.RWMutex
	tenants map[string]*tenantBucket
}
```

MemoryStore is a concurrency-safe in-memory implementation of Store
with strict per-tenant isolation and defensive copies.

**Construtores:**

```go
func NewMemoryStore() *MemoryStore
```

- **Retornos:** `*MemoryStore`

NewMemoryStore creates an initialized in-memory Store.

**Métodos:**

```go
func (m *MemoryStore) ActivateSeat(_ context.Context, tenantID, licenseID string, maxActivations int, act Activation) (Activation, error)
```

- **Parâmetros:** `_ context.Context`, `tenantID string`, `licenseID string`, `maxActivations int`, `act Activation`
- **Retornos:** `Activation`, `error`

ActivateSeat atomically activates a machine fingerprint on licenseID.
If the fingerprint is already activated, it updates LastSeenAt (and Label if provided)
and returns the existing activation idempotently.
If the seat limit is reached for a new fingerprint, it returns ErrMaxActivationsReached.

```go
func (m *MemoryStore) CreateLicense(_ context.Context, tenantID string, lic License) error
```

- **Parâmetros:** `_ context.Context`, `tenantID string`, `lic License`
- **Retornos:** `error`

CreateLicense stores a new license inside tenantID.

```go
func (m *MemoryStore) DeleteActivation(_ context.Context, tenantID, licenseID, fingerprint string) error
```

- **Parâmetros:** `_ context.Context`, `tenantID string`, `licenseID string`, `fingerprint string`
- **Retornos:** `error`

DeleteActivation removes an activation for fingerprint from licenseID.

```go
func (m *MemoryStore) GetActivation(_ context.Context, tenantID, licenseID, fingerprint string) (Activation, error)
```

- **Parâmetros:** `_ context.Context`, `tenantID string`, `licenseID string`, `fingerprint string`
- **Retornos:** `Activation`, `error`

GetActivation retrieves an activation for a specific fingerprint within tenantID.

```go
func (m *MemoryStore) GetLicenseByID(_ context.Context, tenantID, id string) (License, error)
```

- **Parâmetros:** `_ context.Context`, `tenantID string`, `id string`
- **Retornos:** `License`, `error`

GetLicenseByID retrieves a license by ID within tenantID.

```go
func (m *MemoryStore) GetLicenseByKey(_ context.Context, tenantID, key string) (License, error)
```

- **Parâmetros:** `_ context.Context`, `tenantID string`, `key string`
- **Retornos:** `License`, `error`

GetLicenseByKey retrieves a license by its normalized key within tenantID.

```go
func (m *MemoryStore) ListActivations(_ context.Context, tenantID, licenseID string) ([]Activation, error)
```

- **Parâmetros:** `_ context.Context`, `tenantID string`, `licenseID string`
- **Retornos:** `[]Activation`, `error`

ListActivations returns all activations for licenseID sorted deterministically by ActivatedAt then Fingerprint.

```go
func (m *MemoryStore) TouchActivation(_ context.Context, tenantID, licenseID, fingerprint string, seenAt time.Time) (Activation, error)
```

- **Parâmetros:** `_ context.Context`, `tenantID string`, `licenseID string`, `fingerprint string`, `seenAt time.Time`
- **Retornos:** `Activation`, `error`

TouchActivation updates LastSeenAt for an existing activation and returns it.

```go
func (m *MemoryStore) UpdateLicense(_ context.Context, tenantID string, lic License) error
```

- **Parâmetros:** `_ context.Context`, `tenantID string`, `lic License`
- **Retornos:** `error`

UpdateLicense updates an existing license inside tenantID.

#### `type OfflineClaims` (struct)

```go
type OfflineClaims struct {
	LicenseID    string    `json:"license_id"`
	Key          string    `json:"key"`
	Product      string    `json:"product"`
	Plan         string    `json:"plan"`
	Fingerprint  string    `json:"fingerprint"`
	Entitlements []string  `json:"entitlements,omitempty"`
	IssuedAt     time.Time `json:"issued_at"`
	ExpiresAt    time.Time `json:"expires_at"`
}
```

OfflineClaims carries signed license entitlements for 100% offline verification.

**Campos:**

- `LicenseID` (`string`) — tag ``json:"license_id"``
- `Key` (`string`) — tag ``json:"key"``
- `Product` (`string`) — tag ``json:"product"``
- `Plan` (`string`) — tag ``json:"plan"``
- `Fingerprint` (`string`) — tag ``json:"fingerprint"``
- `Entitlements` (`[]string`) — tag ``json:"entitlements,omitempty"``
- `IssuedAt` (`time.Time`) — tag ``json:"issued_at"``
- `ExpiresAt` (`time.Time`) — tag ``json:"expires_at"``

**Construtores:**

```go
func VerifyOfflineToken(pub ed25519.PublicKey, token string, now time.Time) (OfflineClaims, error)
```

- **Parâmetros:** `pub ed25519.PublicKey`, `token string`, `now time.Time`
- **Retornos:** `OfflineClaims`, `error`

VerifyOfflineToken verifies an Ed25519-signed offline token and checks its
expiration against now without any network or database dependency.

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
func WithDefaultPrefix(prefix string) Option
```

- **Parâmetros:** `prefix string`
- **Retornos:** `Option`

WithDefaultPrefix sets the default serial key prefix when IssueInput.Prefix is empty.

```go
func WithIDGenerator(fn func() string) Option
```

- **Parâmetros:** `fn func() string`
- **Retornos:** `Option`

WithIDGenerator overrides the ID generator used for issued licenses.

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
func (s *SQLStore) ActivateSeat(ctx context.Context, tenantID, licenseID string, maxActivations int, act Activation) (Activation, error)
```

- **Parâmetros:** `ctx context.Context`, `tenantID string`, `licenseID string`, `maxActivations int`, `act Activation`
- **Retornos:** `Activation`, `error`

ActivateSeat atomically activates a machine fingerprint on licenseID.

```go
func (s *SQLStore) CreateLicense(ctx context.Context, tenantID string, lic License) error
```

- **Parâmetros:** `ctx context.Context`, `tenantID string`, `lic License`
- **Retornos:** `error`

CreateLicense stores a new license inside tenantID.

```go
func (s *SQLStore) DeleteActivation(ctx context.Context, tenantID, licenseID, fingerprint string) error
```

- **Parâmetros:** `ctx context.Context`, `tenantID string`, `licenseID string`, `fingerprint string`
- **Retornos:** `error`

DeleteActivation removes an activation for fingerprint from licenseID.

```go
func (s *SQLStore) GetActivation(ctx context.Context, tenantID, licenseID, fingerprint string) (Activation, error)
```

- **Parâmetros:** `ctx context.Context`, `tenantID string`, `licenseID string`, `fingerprint string`
- **Retornos:** `Activation`, `error`

GetActivation retrieves an activation for a specific fingerprint within tenantID.

```go
func (s *SQLStore) GetLicenseByID(ctx context.Context, tenantID, id string) (License, error)
```

- **Parâmetros:** `ctx context.Context`, `tenantID string`, `id string`
- **Retornos:** `License`, `error`

GetLicenseByID retrieves a license by ID within tenantID.

```go
func (s *SQLStore) GetLicenseByKey(ctx context.Context, tenantID, key string) (License, error)
```

- **Parâmetros:** `ctx context.Context`, `tenantID string`, `key string`
- **Retornos:** `License`, `error`

GetLicenseByKey retrieves a license by its normalized key within tenantID.

```go
func (s *SQLStore) ListActivations(ctx context.Context, tenantID, licenseID string) ([]Activation, error)
```

- **Parâmetros:** `ctx context.Context`, `tenantID string`, `licenseID string`
- **Retornos:** `[]Activation`, `error`

ListActivations returns all activations for licenseID sorted by ActivatedAt then Fingerprint.

```go
func (s *SQLStore) TouchActivation(ctx context.Context, tenantID, licenseID, fingerprint string, seenAt time.Time) (Activation, error)
```

- **Parâmetros:** `ctx context.Context`, `tenantID string`, `licenseID string`, `fingerprint string`, `seenAt time.Time`
- **Retornos:** `Activation`, `error`

TouchActivation updates LastSeenAt for an existing activation and returns it.

```go
func (s *SQLStore) UpdateLicense(ctx context.Context, tenantID string, lic License) error
```

- **Parâmetros:** `ctx context.Context`, `tenantID string`, `lic License`
- **Retornos:** `error`

UpdateLicense updates an existing license inside tenantID.

#### `type Service` (struct)

```go
type Service struct {
	store         Store
	now           func() time.Time
	newID         func() string
	defaultPrefix string
}
```

Service manages multi-tenant license issuance, seat activation, verification,
and lifecycle transitions. Every method is fail-closed and requires a validated
tenant in ctx via tenant.FromContext / tenant.Require.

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
func (s *Service) Activate(ctx context.Context, key, fingerprint, label string) (Activation, error)
```

- **Parâmetros:** `ctx context.Context`, `key string`, `fingerprint string`, `label string`
- **Retornos:** `Activation`, `error`

Activate binds a machine fingerprint to a license in the current tenant.
Re-activating the same fingerprint is idempotent and refreshes LastSeenAt.
Exceeding MaxActivations for a new fingerprint returns ErrMaxActivationsReached.

```go
func (s *Service) Deactivate(ctx context.Context, key, fingerprint string) error
```

- **Parâmetros:** `ctx context.Context`, `key string`, `fingerprint string`
- **Retornos:** `error`

Deactivate releases the seat occupied by fingerprint on the given license.

```go
func (s *Service) GetByKey(ctx context.Context, key string) (License, error)
```

- **Parâmetros:** `ctx context.Context`, `key string`
- **Retornos:** `License`, `error`

GetByKey validates the key format and checksum and returns the license for the current tenant.

```go
func (s *Service) Issue(ctx context.Context, input IssueInput) (License, error)
```

- **Parâmetros:** `ctx context.Context`, `input IssueInput`
- **Retornos:** `License`, `error`

Issue creates and persists a new license in the current tenant.
If CustomerID is empty and an authenticated actor exists in ctx via identity.FromContext,
the actor's ID is used as CustomerID.

```go
func (s *Service) ListActivations(ctx context.Context, key string) ([]Activation, error)
```

- **Parâmetros:** `ctx context.Context`, `key string`
- **Retornos:** `[]Activation`, `error`

ListActivations returns all active seats for the given license in the current tenant.

```go
func (s *Service) Renew(ctx context.Context, key string, newExpiresAt time.Time) (License, error)
```

- **Parâmetros:** `ctx context.Context`, `key string`, `newExpiresAt time.Time`
- **Retornos:** `License`, `error`

Renew extends a license expiration date and reactivates expired or suspended licenses
when newExpiresAt is in the future. Revoked licenses cannot be renewed.

```go
func (s *Service) Revoke(ctx context.Context, key string) (License, error)
```

- **Parâmetros:** `ctx context.Context`, `key string`
- **Retornos:** `License`, `error`

Revoke permanently revokes a license.

```go
func (s *Service) Suspend(ctx context.Context, key string) (License, error)
```

- **Parâmetros:** `ctx context.Context`, `key string`
- **Retornos:** `License`, `error`

Suspend temporarily suspends a license. Revoked licenses cannot be suspended.

```go
func (s *Service) Verify(ctx context.Context, key, fingerprint string) (VerificationResult, error)
```

- **Parâmetros:** `ctx context.Context`, `key string`, `fingerprint string`
- **Retornos:** `VerificationResult`, `error`

Verify checks license status, expiration, and active machine fingerprint,
returning the license entitlements on success.

#### `type Status` (named)

```go
type Status string
```

Status represents the lifecycle state of a license.

**Métodos:**

```go
func (s Status) String() string
```

- **Retornos:** `string`

String returns the string representation of s.

```go
func (s Status) Valid() bool
```

- **Retornos:** `bool`

Valid reports whether s is a supported license status.

#### `type Store` (interface)

```go
type Store interface {
	CreateLicense(ctx context.Context, tenantID string, lic License) error
	GetLicenseByKey(ctx context.Context, tenantID, key string) (License, error)
	GetLicenseByID(ctx context.Context, tenantID, id string) (License, error)
	UpdateLicense(ctx context.Context, tenantID string, lic License) error
	ActivateSeat(ctx context.Context, tenantID, licenseID string, maxActivations int, act Activation) (Activation, error)
	GetActivation(ctx context.Context, tenantID, licenseID, fingerprint string) (Activation, error)
	TouchActivation(ctx context.Context, tenantID, licenseID, fingerprint string, seenAt time.Time) (Activation, error)
	DeleteActivation(ctx context.Context, tenantID, licenseID, fingerprint string) error
	ListActivations(ctx context.Context, tenantID, licenseID string) ([]Activation, error)
}
```

Store defines the multi-tenant persistence contract for licenses and activations.
Every method receives tenantID explicitly to enforce strict tenant isolation.

**Métodos da interface:**

- `CreateLicense` (`func(ctx context.Context, tenantID string, lic License) error`)
- `GetLicenseByKey` (`func(ctx context.Context, tenantID, key string) (License, error)`)
- `GetLicenseByID` (`func(ctx context.Context, tenantID, id string) (License, error)`)
- `UpdateLicense` (`func(ctx context.Context, tenantID string, lic License) error`)
- `ActivateSeat` (`func(ctx context.Context, tenantID, licenseID string, maxActivations int, act Activation) (Activation, error)`)
- `GetActivation` (`func(ctx context.Context, tenantID, licenseID, fingerprint string) (Activation, error)`)
- `TouchActivation` (`func(ctx context.Context, tenantID, licenseID, fingerprint string, seenAt time.Time) (Activation, error)`)
- `DeleteActivation` (`func(ctx context.Context, tenantID, licenseID, fingerprint string) error`)
- `ListActivations` (`func(ctx context.Context, tenantID, licenseID string) ([]Activation, error)`)

#### `type VerificationResult` (struct)

```go
type VerificationResult struct {
	License      License    `json:"license"`
	Activation   Activation `json:"activation"`
	Entitlements []string   `json:"entitlements,omitempty"`
}
```

VerificationResult contains the validated license, activation, and entitlements.

**Campos:**

- `License` (`License`) — tag ``json:"license"``
- `Activation` (`Activation`) — tag ``json:"activation"``
- `Entitlements` (`[]string`) — tag ``json:"entitlements,omitempty"``

