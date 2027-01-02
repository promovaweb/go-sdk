# Referência Completa de API — `github.com/promovaweb/go-sdk/modules/medialibrary`

> Gerado automaticamente via AST por `gosdk apidoc --write`. Não edite manualmente.

- Voltar para o guia do módulo: [README.md](./README.md)
- Resumo: 1 pacote(s), 17 tipo(s), 10 função(ões), 41 método(s), 4 constante(s), 6 variável(is)

## Pacote `medialibrary`

```go
import "github.com/promovaweb/go-sdk/modules/medialibrary"
```

Package medialibrary provides a fail-closed multi-tenant media library and
storage quota management module built on top of infra/storage using only
the Go standard library and internal SDK packages.

### Constantes

- `TopicMediaDeleted` = `"media.deleted"`: TopicMediaDeleted is published when a media item is deleted from storage and metadata.
- `TopicMediaDuplicated` = `"media.duplicated"`: TopicMediaDuplicated is published when an existing media item is duplicated.
- `TopicMediaQuotaExceeded` = `"media.quota.exceeded"`: TopicMediaQuotaExceeded is published when a quota check rejects an upload, duplication, or variant.
- `TopicMediaUploaded` = `"media.uploaded"`: TopicMediaUploaded is published when a new media item is uploaded or registered.

### Variáveis e Erros

- `ErrFileTooLarge`: ErrFileTooLarge indicates that an uploaded payload exceeds the configured maximum file size.
- `ErrInvalidInput`: ErrInvalidInput indicates that one or more input parameters are missing or invalid.
- `ErrNilDB`: ErrNilDB indicates that a nil *sql.DB was provided to NewSQLStore.
- `ErrNotFound`: ErrNotFound indicates that the requested media item does not exist in the tenant scope.
- `ErrSignedURLNotSupported`: ErrSignedURLNotSupported indicates that the underlying storage backend does not implement storage.Signer.
- `ErrStorageQuotaExceeded`: ErrStorageQuotaExceeded indicates that the operation would exceed the owner's storage quota.

### Funções

```go
func Migrations() fs.FS
```

- **Retornos:** `fs.FS`

Migrations returns the embedded SQL migrations filesystem for medialibrary,
compatible with infra/db.Migrator.

### Tipos

#### `type AddVariantInput` (struct)

```go
type AddVariantInput struct {
	Name     string
	Filename string
	MIMEType string
	Content  io.Reader
	Width    int
	Height   int
}
```

AddVariantInput contains parameters for attaching a derived variant to an existing MediaItem.

**Campos:**

- `Name` (`string`)
- `Filename` (`string`)
- `MIMEType` (`string`)
- `Content` (`io.Reader`)
- `Width` (`int`)
- `Height` (`int`)

#### `type Filter` (struct)

```go
type Filter struct {
	Owner      Owner     `json:"owner"`
	Collection string    `json:"collection,omitempty"`
	Kind       MediaKind `json:"kind,omitempty"`
	Tag        string    `json:"tag,omitempty"`
	Search     string    `json:"search,omitempty"`
	Target     Target    `json:"target"`
	Limit      int       `json:"limit,omitempty"`
	Offset     int       `json:"offset,omitempty"`
}
```

Filter defines query parameters for listing media items in a gallery.

**Campos:**

- `Owner` (`Owner`) — tag ``json:"owner"``
- `Collection` (`string`) — tag ``json:"collection,omitempty"``
- `Kind` (`MediaKind`) — tag ``json:"kind,omitempty"``
- `Tag` (`string`) — tag ``json:"tag,omitempty"``
- `Search` (`string`) — tag ``json:"search,omitempty"``
- `Target` (`Target`) — tag ``json:"target"``
- `Limit` (`int`) — tag ``json:"limit,omitempty"``
- `Offset` (`int`) — tag ``json:"offset,omitempty"``

#### `type MediaItem` (struct)

```go
type MediaItem struct {
	ID           string            `json:"id"`
	TenantID     string            `json:"tenant_id"`
	Owner        Owner             `json:"owner"`
	Collection   string            `json:"collection,omitempty"`
	Filename     string            `json:"filename"`
	OriginalName string            `json:"original_name"`
	StorageKey   string            `json:"storage_key"`
	MIMEType     string            `json:"mime_type"`
	Kind         MediaKind         `json:"kind"`
	ByteSize     int64             `json:"byte_size"`
	SHA256       string            `json:"sha256"`
	Width        int               `json:"width,omitempty"`
	Height       int               `json:"height,omitempty"`
	DurationSec  int               `json:"duration_sec,omitempty"`
	Tags         []string          `json:"tags,omitempty"`
	Variants     []Variant         `json:"variants,omitempty"`
	Metadata     map[string]string `json:"metadata,omitempty"`
	UploadedBy   string            `json:"uploaded_by,omitempty"`
	CreatedAt    time.Time         `json:"created_at"`
	UpdatedAt    time.Time         `json:"updated_at"`
}
```

MediaItem represents a stored media file and its associated metadata.

**Campos:**

- `ID` (`string`) — tag ``json:"id"``
- `TenantID` (`string`) — tag ``json:"tenant_id"``
- `Owner` (`Owner`) — tag ``json:"owner"``
- `Collection` (`string`) — tag ``json:"collection,omitempty"``
- `Filename` (`string`) — tag ``json:"filename"``
- `OriginalName` (`string`) — tag ``json:"original_name"``
- `StorageKey` (`string`) — tag ``json:"storage_key"``
- `MIMEType` (`string`) — tag ``json:"mime_type"``
- `Kind` (`MediaKind`) — tag ``json:"kind"``
- `ByteSize` (`int64`) — tag ``json:"byte_size"``
- `SHA256` (`string`) — tag ``json:"sha256"``
- `Width` (`int`) — tag ``json:"width,omitempty"``
- `Height` (`int`) — tag ``json:"height,omitempty"``
- `DurationSec` (`int`) — tag ``json:"duration_sec,omitempty"``
- `Tags` (`[]string`) — tag ``json:"tags,omitempty"``
- `Variants` (`[]Variant`) — tag ``json:"variants,omitempty"``
- `Metadata` (`map[string]string`) — tag ``json:"metadata,omitempty"``
- `UploadedBy` (`string`) — tag ``json:"uploaded_by,omitempty"``
- `CreatedAt` (`time.Time`) — tag ``json:"created_at"``
- `UpdatedAt` (`time.Time`) — tag ``json:"updated_at"``

**Métodos:**

```go
func (m MediaItem) Clone() MediaItem
```

- **Retornos:** `MediaItem`

Clone returns a defensive deep copy of the MediaItem.

```go
func (m MediaItem) TotalBytes() int64
```

- **Retornos:** `int64`

TotalBytes returns the combined byte size of the primary file and all variants.

#### `type MediaKind` (named)

```go
type MediaKind string
```

MediaKind classifies a media item by its MIME type.

#### `type MemoryStore` (struct)

```go
type MemoryStore struct {
	mu           sync.RWMutex
	items        map[string]map[string]MediaItem
	mediaTargets map[string]map[string]map[Target]struct{}
	targetMedia  map[string]map[Target]map[string]struct{}
}
```

MemoryStore is a thread-safe, tenant-isolated in-memory implementation of Store.

**Construtores:**

```go
func NewMemoryStore() *MemoryStore
```

- **Retornos:** `*MemoryStore`

NewMemoryStore creates a new empty MemoryStore.

**Métodos:**

```go
func (m *MemoryStore) AttachTarget(ctx context.Context, tenantID, mediaID string, target Target) error
```

- **Parâmetros:** `ctx context.Context`, `tenantID string`, `mediaID string`, `target Target`
- **Retornos:** `error`

```go
func (m *MemoryStore) CountTargets(ctx context.Context, tenantID, mediaID string) (int, error)
```

- **Parâmetros:** `ctx context.Context`, `tenantID string`, `mediaID string`
- **Retornos:** `int`, `error`

```go
func (m *MemoryStore) DeleteItem(ctx context.Context, tenantID, id string) error
```

- **Parâmetros:** `ctx context.Context`, `tenantID string`, `id string`
- **Retornos:** `error`

```go
func (m *MemoryStore) DetachTarget(ctx context.Context, tenantID, mediaID string, target Target) error
```

- **Parâmetros:** `ctx context.Context`, `tenantID string`, `mediaID string`, `target Target`
- **Retornos:** `error`

```go
func (m *MemoryStore) GetItem(ctx context.Context, tenantID, id string) (MediaItem, error)
```

- **Parâmetros:** `ctx context.Context`, `tenantID string`, `id string`
- **Retornos:** `MediaItem`, `error`

```go
func (m *MemoryStore) GetUsage(ctx context.Context, tenantID string, owner Owner) (UsageSummary, error)
```

- **Parâmetros:** `ctx context.Context`, `tenantID string`, `owner Owner`
- **Retornos:** `UsageSummary`, `error`

```go
func (m *MemoryStore) ListByTarget(ctx context.Context, tenantID string, target Target) ([]MediaItem, error)
```

- **Parâmetros:** `ctx context.Context`, `tenantID string`, `target Target`
- **Retornos:** `[]MediaItem`, `error`

```go
func (m *MemoryStore) ListItems(ctx context.Context, tenantID string, filter Filter) ([]MediaItem, error)
```

- **Parâmetros:** `ctx context.Context`, `tenantID string`, `filter Filter`
- **Retornos:** `[]MediaItem`, `error`

```go
func (m *MemoryStore) SaveItem(ctx context.Context, item MediaItem) error
```

- **Parâmetros:** `ctx context.Context`, `item MediaItem`
- **Retornos:** `error`

#### `type Option` (named)

```go
type Option func(*Service)
```

Option configures a Service created with NewService.

**Construtores:**

```go
func WithClock(fn func() time.Time) Option
```

- **Parâmetros:** `fn func() time.Time`
- **Retornos:** `Option`

WithClock overrides the clock used for timestamps.

```go
func WithEventBus(bus *events.Bus) Option
```

- **Parâmetros:** `bus *events.Bus`
- **Retornos:** `Option`

WithEventBus attaches an events.Bus for publishing medialibrary domain events.

```go
func WithIDGenerator(fn func() string) Option
```

- **Parâmetros:** `fn func() string`
- **Retornos:** `Option`

WithIDGenerator overrides the ID generator used for new media items.

```go
func WithMaxFileBytes(maxBytes int64) Option
```

- **Parâmetros:** `maxBytes int64`
- **Retornos:** `Option`

WithMaxFileBytes sets the maximum permitted size in bytes for a single uploaded file or variant.

```go
func WithQuotaChecker(fn QuotaCheckerFunc) Option
```

- **Parâmetros:** `fn QuotaCheckerFunc`
- **Retornos:** `Option`

WithQuotaChecker configures a quota validation callback invoked before writing to storage.

#### `type Owner` (struct)

```go
type Owner struct {
	Kind OwnerKind `json:"kind"`
	ID   string    `json:"id"`
}
```

Owner identifies the entity responsible for a media item and its storage quota.

**Campos:**

- `Kind` (`OwnerKind`) — tag ``json:"kind"``
- `ID` (`string`) — tag ``json:"id"``

**Métodos:**

```go
func (o Owner) IsZero() bool
```

- **Retornos:** `bool`

IsZero reports whether both Kind and ID are empty.

```go
func (o Owner) Validate() error
```

- **Retornos:** `error`

Validate checks that Owner has a valid Kind and non-empty ID.

#### `type OwnerKind` (named)

```go
type OwnerKind string
```

OwnerKind identifies the category of owner that holds storage quota.

**Métodos:**

```go
func (k OwnerKind) Valid() bool
```

- **Retornos:** `bool`

Valid reports whether k is a supported OwnerKind.

#### `type QuotaCheckerFunc` (named)

```go
type QuotaCheckerFunc func(ctx context.Context, owner Owner, currentBytes, addingBytes int64) error
```

QuotaCheckerFunc validates whether owner may add addingBytes given currentBytes already used.
Returning ErrStorageQuotaExceeded (or wrapping it) aborts the operation before writing to storage.

#### `type SQLOption` (named)

```go
type SQLOption func(*SQLStore)
```

SQLOption configures a SQLStore created with NewSQLStore.

**Construtores:**

```go
func WithPostgresPlaceholders() SQLOption
```

- **Retornos:** `SQLOption`

WithPostgresPlaceholders configures SQLStore to use PostgreSQL-style ($1, $2, ...)
query placeholders instead of the default ? placeholders.

#### `type SQLStore` (struct)

```go
type SQLStore struct {
	db       *sql.DB
	postgres bool
}
```

SQLStore implements Store on top of *sql.DB using only database/sql (zero CGO).

**Construtores:**

```go
func NewSQLStore(db *sql.DB, opts ...SQLOption) (*SQLStore, error)
```

- **Parâmetros:** `db *sql.DB`, `opts ...SQLOption`
- **Retornos:** `*SQLStore`, `error`

NewSQLStore creates a new SQLStore backed by db.

**Métodos:**

```go
func (s *SQLStore) AttachTarget(ctx context.Context, tenantID, mediaID string, target Target) error
```

- **Parâmetros:** `ctx context.Context`, `tenantID string`, `mediaID string`, `target Target`
- **Retornos:** `error`

```go
func (s *SQLStore) CountTargets(ctx context.Context, tenantID, mediaID string) (int, error)
```

- **Parâmetros:** `ctx context.Context`, `tenantID string`, `mediaID string`
- **Retornos:** `int`, `error`

```go
func (s *SQLStore) DeleteItem(ctx context.Context, tenantID, id string) error
```

- **Parâmetros:** `ctx context.Context`, `tenantID string`, `id string`
- **Retornos:** `error`

```go
func (s *SQLStore) DetachTarget(ctx context.Context, tenantID, mediaID string, target Target) error
```

- **Parâmetros:** `ctx context.Context`, `tenantID string`, `mediaID string`, `target Target`
- **Retornos:** `error`

```go
func (s *SQLStore) GetItem(ctx context.Context, tenantID, id string) (MediaItem, error)
```

- **Parâmetros:** `ctx context.Context`, `tenantID string`, `id string`
- **Retornos:** `MediaItem`, `error`

```go
func (s *SQLStore) GetUsage(ctx context.Context, tenantID string, owner Owner) (UsageSummary, error)
```

- **Parâmetros:** `ctx context.Context`, `tenantID string`, `owner Owner`
- **Retornos:** `UsageSummary`, `error`

```go
func (s *SQLStore) ListByTarget(ctx context.Context, tenantID string, target Target) ([]MediaItem, error)
```

- **Parâmetros:** `ctx context.Context`, `tenantID string`, `target Target`
- **Retornos:** `[]MediaItem`, `error`

```go
func (s *SQLStore) ListItems(ctx context.Context, tenantID string, filter Filter) ([]MediaItem, error)
```

- **Parâmetros:** `ctx context.Context`, `tenantID string`, `filter Filter`
- **Retornos:** `[]MediaItem`, `error`

```go
func (s *SQLStore) SaveItem(ctx context.Context, item MediaItem) error
```

- **Parâmetros:** `ctx context.Context`, `item MediaItem`
- **Retornos:** `error`

#### `type Service` (struct)

```go
type Service struct {
	store        Store
	blobStore    storage.Store
	bus          *events.Bus
	quotaChecker QuotaCheckerFunc
	maxFileBytes int64
	clock        func() time.Time
	idGen        func() string
}
```

Service orchestrates fail-closed multi-tenant media uploads, variants, target
associations, cascade deletes, signed URLs, and storage quota enforcement.

**Construtores:**

```go
func NewService(store Store, blobStore storage.Store, opts ...Option) *Service
```

- **Parâmetros:** `store Store`, `blobStore storage.Store`, `opts ...Option`
- **Retornos:** `*Service`

NewService creates a new medialibrary Service backed by store (metadata) and
blobStore (infra/storage.Store).

**Métodos:**

```go
func (s *Service) AddVariant(ctx context.Context, mediaID string, input AddVariantInput) (MediaItem, error)
```

- **Parâmetros:** `ctx context.Context`, `mediaID string`, `input AddVariantInput`
- **Retornos:** `MediaItem`, `error`

AddVariant stores a derived variant for an existing media item, validates storage
quota before writing, and accounts for the variant's byte size in usage totals.

```go
func (s *Service) Attach(ctx context.Context, mediaID string, target Target) error
```

- **Parâmetros:** `ctx context.Context`, `mediaID string`, `target Target`
- **Retornos:** `error`

Attach associates a media item with a domain Target.

```go
func (s *Service) Delete(ctx context.Context, mediaID string) error
```

- **Parâmetros:** `ctx context.Context`, `mediaID string`
- **Retornos:** `error`

Delete removes a media item, its primary object, and all of its variants from
storage and metadata, freeing the owner's storage quota and publishing media.deleted.

```go
func (s *Service) DeleteByTarget(ctx context.Context, target Target) ([]string, error)
```

- **Parâmetros:** `ctx context.Context`, `target Target`
- **Retornos:** `[]string`, `error`

DeleteByTarget detaches all media items associated with target and cascade-deletes
(from storage and metadata, freeing quota) every item that has no remaining target
associations. Items still attached to other targets are preserved.
It returns the IDs of the media items that were deleted.

```go
func (s *Service) Detach(ctx context.Context, mediaID string, target Target) error
```

- **Parâmetros:** `ctx context.Context`, `mediaID string`, `target Target`
- **Retornos:** `error`

Detach removes the association between a media item and a domain Target.

```go
func (s *Service) Duplicate(ctx context.Context, id string) (MediaItem, error)
```

- **Parâmetros:** `ctx context.Context`, `id string`
- **Retornos:** `MediaItem`, `error`

Duplicate clones an existing media item (including its storage object and variants),
validates storage quota before writing, and publishes media.duplicated.

```go
func (s *Service) Get(ctx context.Context, id string) (MediaItem, error)
```

- **Parâmetros:** `ctx context.Context`, `id string`
- **Retornos:** `MediaItem`, `error`

Get retrieves a media item by ID within the current tenant.

```go
func (s *Service) GetUsage(ctx context.Context, owner Owner) (UsageSummary, error)
```

- **Parâmetros:** `ctx context.Context`, `owner Owner`
- **Retornos:** `UsageSummary`, `error`

GetUsage returns aggregated storage usage for owner within the current tenant.

```go
func (s *Service) List(ctx context.Context, filter Filter) ([]MediaItem, error)
```

- **Parâmetros:** `ctx context.Context`, `filter Filter`
- **Retornos:** `[]MediaItem`, `error`

List returns paginated media items matching filter within the current tenant.

```go
func (s *Service) ListByTarget(ctx context.Context, target Target) ([]MediaItem, error)
```

- **Parâmetros:** `ctx context.Context`, `target Target`
- **Retornos:** `[]MediaItem`, `error`

ListByTarget returns all media items attached to target within the current tenant.

```go
func (s *Service) MoveToCollection(ctx context.Context, id, collection string) (MediaItem, error)
```

- **Parâmetros:** `ctx context.Context`, `id string`, `collection string`
- **Retornos:** `MediaItem`, `error`

MoveToCollection moves an existing media item to another collection.

```go
func (s *Service) Open(ctx context.Context, id string) (io.ReadCloser, MediaItem, error)
```

- **Parâmetros:** `ctx context.Context`, `id string`
- **Retornos:** `io.ReadCloser`, `MediaItem`, `error`

Open opens the stored media file for reading from infra/storage.

```go
func (s *Service) RegisterGenerated(ctx context.Context, input UploadInput) (MediaItem, error)
```

- **Parâmetros:** `ctx context.Context`, `input UploadInput`
- **Retornos:** `MediaItem`, `error`

RegisterGenerated registers a programmatically or AI-generated media asset using the
same validation, quota, and storage pipeline as Upload, defaulting Collection to
"generated" and marking Metadata["source"] = "generated" when absent.

```go
func (s *Service) Rename(ctx context.Context, id, newFilename string) (MediaItem, error)
```

- **Parâmetros:** `ctx context.Context`, `id string`, `newFilename string`
- **Retornos:** `MediaItem`, `error`

Rename updates the display filename of an existing media item.

```go
func (s *Service) SignedURL(ctx context.Context, id, method string, ttl time.Duration) (string, error)
```

- **Parâmetros:** `ctx context.Context`, `id string`, `method string`, `ttl time.Duration`
- **Retornos:** `string`, `error`

SignedURL generates a pre-signed URL for the media item when the underlying
infra/storage.Store implements storage.Signer.

```go
func (s *Service) Upload(ctx context.Context, input UploadInput) (MediaItem, error)
```

- **Parâmetros:** `ctx context.Context`, `input UploadInput`
- **Retornos:** `MediaItem`, `error`

Upload stores a new media item in infra/storage and persists its metadata.
It detects MIME type from magic bytes, computes SHA-256, extracts image dimensions
when applicable, enforces max file size and storage quota before writing to storage,
and publishes media.uploaded.

#### `type Store` (interface)

```go
type Store interface {
	SaveItem(ctx context.Context, item MediaItem) error
	GetItem(ctx context.Context, tenantID, id string) (MediaItem, error)
	ListItems(ctx context.Context, tenantID string, filter Filter) ([]MediaItem, error)
	DeleteItem(ctx context.Context, tenantID, id string) error
	AttachTarget(ctx context.Context, tenantID, mediaID string, target Target) error
	DetachTarget(ctx context.Context, tenantID, mediaID string, target Target) error
	ListByTarget(ctx context.Context, tenantID string, target Target) ([]MediaItem, error)
	CountTargets(ctx context.Context, tenantID, mediaID string) (int, error)
	GetUsage(ctx context.Context, tenantID string, owner Owner) (UsageSummary, error)
}
```

Store defines the metadata and target-association persistence contract for medialibrary.

**Métodos da interface:**

- `SaveItem` (`func(ctx context.Context, item MediaItem) error`)
- `GetItem` (`func(ctx context.Context, tenantID, id string) (MediaItem, error)`)
- `ListItems` (`func(ctx context.Context, tenantID string, filter Filter) ([]MediaItem, error)`)
- `DeleteItem` (`func(ctx context.Context, tenantID, id string) error`)
- `AttachTarget` (`func(ctx context.Context, tenantID, mediaID string, target Target) error`)
- `DetachTarget` (`func(ctx context.Context, tenantID, mediaID string, target Target) error`)
- `ListByTarget` (`func(ctx context.Context, tenantID string, target Target) ([]MediaItem, error)`)
- `CountTargets` (`func(ctx context.Context, tenantID, mediaID string) (int, error)`)
- `GetUsage` (`func(ctx context.Context, tenantID string, owner Owner) (UsageSummary, error)`)

#### `type Target` (struct)

```go
type Target struct {
	Type string `json:"type"`
	ID   string `json:"id"`
}
```

Target identifies a domain entity to which a media item can be attached.

**Campos:**

- `Type` (`string`) — tag ``json:"type"``
- `ID` (`string`) — tag ``json:"id"``

**Métodos:**

```go
func (t Target) IsZero() bool
```

- **Retornos:** `bool`

IsZero reports whether both Type and ID are empty.

```go
func (t Target) Validate() error
```

- **Retornos:** `error`

Validate checks that Target has a non-empty Type and ID.

#### `type UploadInput` (struct)

```go
type UploadInput struct {
	Owner       Owner
	Collection  string
	Filename    string
	MIMEType    string
	Content     io.Reader
	DurationSec int
	Tags        []string
	Metadata    map[string]string
	Targets     []Target
	UploadedBy  string
}
```

UploadInput contains parameters for uploading or registering a media item.

**Campos:**

- `Owner` (`Owner`)
- `Collection` (`string`)
- `Filename` (`string`)
- `MIMEType` (`string`)
- `Content` (`io.Reader`)
- `DurationSec` (`int`)
- `Tags` (`[]string`)
- `Metadata` (`map[string]string`)
- `Targets` (`[]Target`)
- `UploadedBy` (`string`)

#### `type UsageSummary` (struct)

```go
type UsageSummary struct {
	Owner        Owner               `json:"owner"`
	TotalBytes   int64               `json:"total_bytes"`
	FileCount    int64               `json:"file_count"`
	ByKind       map[MediaKind]int64 `json:"by_kind"`
	ByCollection map[string]int64    `json:"by_collection"`
}
```

UsageSummary aggregates storage usage for a given Owner within a tenant.

**Campos:**

- `Owner` (`Owner`) — tag ``json:"owner"``
- `TotalBytes` (`int64`) — tag ``json:"total_bytes"``
- `FileCount` (`int64`) — tag ``json:"file_count"``
- `ByKind` (`map[MediaKind]int64`) — tag ``json:"by_kind"``
- `ByCollection` (`map[string]int64`) — tag ``json:"by_collection"``

#### `type Variant` (struct)

```go
type Variant struct {
	Name       string `json:"name"`
	StorageKey string `json:"storage_key"`
	MIMEType   string `json:"mime_type"`
	ByteSize   int64  `json:"byte_size"`
	Width      int    `json:"width,omitempty"`
	Height     int    `json:"height,omitempty"`
}
```

Variant represents a derived asset (e.g. thumbnail, preview, webp) stored alongside a MediaItem.

**Campos:**

- `Name` (`string`) — tag ``json:"name"``
- `StorageKey` (`string`) — tag ``json:"storage_key"``
- `MIMEType` (`string`) — tag ``json:"mime_type"``
- `ByteSize` (`int64`) — tag ``json:"byte_size"``
- `Width` (`int`) — tag ``json:"width,omitempty"``
- `Height` (`int`) — tag ``json:"height,omitempty"``

