# Referência Completa de API — `github.com/promovaweb/go-sdk/infra/backup`

> Gerado automaticamente via AST por `gosdk apidoc --write`. Não edite manualmente.

- Voltar para o guia do módulo: [README.md](./README.md)
- Resumo: 1 pacote(s), 16 tipo(s), 5 função(ões), 9 método(s), 5 constante(s), 10 variável(is)

## Pacote `backup`

```go
import "github.com/promovaweb/go-sdk/infra/backup"
```

Package backup implements deterministic snapshot creation, optional
AES-256-GCM encryption at rest, SHA-256 integrity verification, GFS
retention policies, and atomic restore with path-traversal protection over
infra/storage.

All operations are fail-closed multi-tenant via core/tenant and optionally
publish domain events to runtime/events using only the Go standard library.

### Constantes

- `EncryptionKeySize` = `32`: EncryptionKeySize is the required AES-256 key length in bytes.
- `EventSnapshotCreated` = `"backup.snapshot.created"`: EventSnapshotCreated is published after a snapshot is persisted.
- `EventSnapshotDeleted` = `"backup.snapshot.deleted"`: EventSnapshotDeleted is published after retention removes a snapshot.
- `ManifestFileName` = `"manifest.json"`: ManifestFileName is the reserved archive path for snapshot metadata.
- `ManifestVersion` = `1`: ManifestVersion is the current schema version of manifest.json inside snapshots.

### Variáveis e Erros

- `ErrCorruptedArchive`: ErrCorruptedArchive indicates that an archive failed integrity or format checks.
- `ErrDecryptionFailed`: ErrDecryptionFailed indicates that AES-256-GCM decryption or authentication failed.
- `ErrEncryptionKeyRequired`: ErrEncryptionKeyRequired indicates that an encrypted snapshot cannot be read without a key.
- `ErrInvalidKey`: ErrInvalidKey indicates that an encryption key is not 32 bytes long.
- `ErrInvalidName`: ErrInvalidName indicates that a snapshot name is empty or contains unsafe characters.
- `ErrNilStore`: ErrNilStore indicates that NewService received a nil storage.Store.
- `ErrNoSources`: ErrNoSources indicates that CreateSnapshot received no sources.
- `ErrPathTraversal`: ErrPathTraversal indicates that an archive or source entry attempts path traversal.
- `ErrSnapshotNotFound`: ErrSnapshotNotFound indicates that the requested snapshot does not exist.
- `ErrTargetExists`: ErrTargetExists indicates that Restore was called on an existing targetDir without Overwrite.

### Tipos

#### `type BytesSource` (struct)

```go
type BytesSource struct {
	Path    string
	Data    []byte
	ModTime time.Time
	Mode    int64
}
```

BytesSource collects an in-memory byte slice as a single snapshot entry.

**Campos:**

- `Path` (`string`)
- `Data` (`[]byte`)
- `ModTime` (`time.Time`)
- `Mode` (`int64`)

**Métodos:**

```go
func (s BytesSource) Collect(ctx context.Context) ([]Entry, error)
```

- **Parâmetros:** `ctx context.Context`
- **Retornos:** `[]Entry`, `error`

Collect returns a single entry containing a copy of Data.

#### `type DirSource` (struct)

```go
type DirSource struct {
	Dir     string
	Prefix  string
	Exclude []string
}
```

DirSource recursively collects regular files from a local directory.

**Campos:**

- `Dir` (`string`)
- `Prefix` (`string`)
- `Exclude` (`[]string`)

**Métodos:**

```go
func (s DirSource) Collect(ctx context.Context) ([]Entry, error)
```

- **Parâmetros:** `ctx context.Context`
- **Retornos:** `[]Entry`, `error`

Collect walks Dir and returns all regular files not matched by Exclude.

#### `type Entry` (struct)

```go
type Entry struct {
	Path    string
	Data    []byte
	ModTime time.Time
	Mode    int64
}
```

Entry represents a single file collected from a Source.

**Campos:**

- `Path` (`string`)
- `Data` (`[]byte`)
- `ModTime` (`time.Time`)
- `Mode` (`int64`)

#### `type Manifest` (struct)

```go
type Manifest struct {
	Version       int            `json:"version"`
	SnapshotID    string         `json:"snapshot_id"`
	Name          string         `json:"name"`
	TenantID      string         `json:"tenant_id"`
	CreatedAt     time.Time      `json:"created_at"`
	Encrypted     bool           `json:"encrypted"`
	Items         []ManifestItem `json:"items"`
	ArchiveSHA256 string         `json:"archive_sha256"`
}
```

Manifest describes the contents and integrity metadata stored in manifest.json.

**Campos:**

- `Version` (`int`) — tag ``json:"version"``
- `SnapshotID` (`string`) — tag ``json:"snapshot_id"``
- `Name` (`string`) — tag ``json:"name"``
- `TenantID` (`string`) — tag ``json:"tenant_id"``
- `CreatedAt` (`time.Time`) — tag ``json:"created_at"``
- `Encrypted` (`bool`) — tag ``json:"encrypted"``
- `Items` (`[]ManifestItem`) — tag ``json:"items"``
- `ArchiveSHA256` (`string`) — tag ``json:"archive_sha256"``

#### `type ManifestItem` (struct)

```go
type ManifestItem struct {
	Path   string `json:"path"`
	Size   int64  `json:"size"`
	SHA256 string `json:"sha256"`
}
```

ManifestItem describes a single file entry inside a snapshot archive.

**Campos:**

- `Path` (`string`) — tag ``json:"path"``
- `Size` (`int64`) — tag ``json:"size"``
- `SHA256` (`string`) — tag ``json:"sha256"``

#### `type Option` (named)

```go
type Option func(*Service)
```

Option configures a Service created by NewService.

**Construtores:**

```go
func WithClock(fn func() time.Time) Option
```

- **Parâmetros:** `fn func() time.Time`
- **Retornos:** `Option`

WithClock overrides the clock used for snapshot timestamps and retention buckets.

```go
func WithEncryptionKey(key []byte) Option
```

- **Parâmetros:** `key []byte`
- **Retornos:** `Option`

WithEncryptionKey enables AES-256-GCM encryption at rest using a 32-byte key.
The key slice is defensively copied and never included in logs or errors.

```go
func WithEventBus(bus *events.Bus) Option
```

- **Parâmetros:** `bus *events.Bus`
- **Retornos:** `Option`

WithEventBus attaches a runtime/events Bus to receive snapshot lifecycle events.

```go
func WithPrefix(prefix string) Option
```

- **Parâmetros:** `prefix string`
- **Retornos:** `Option`

WithPrefix overrides the storage key prefix used to store tenant snapshots.

#### `type ReaderSource` (struct)

```go
type ReaderSource struct {
	Path    string
	Reader  io.Reader
	ModTime time.Time
	Mode    int64
}
```

ReaderSource collects data from an io.Reader as a single snapshot entry.

**Campos:**

- `Path` (`string`)
- `Reader` (`io.Reader`)
- `ModTime` (`time.Time`)
- `Mode` (`int64`)

**Métodos:**

```go
func (s ReaderSource) Collect(ctx context.Context) ([]Entry, error)
```

- **Parâmetros:** `ctx context.Context`
- **Retornos:** `[]Entry`, `error`

Collect reads all bytes from Reader into a single snapshot entry.

#### `type RestoreOptions` (struct)

```go
type RestoreOptions struct {
	DryRun    bool
	Overwrite bool
}
```

RestoreOptions controls Restore behavior.

**Campos:**

- `DryRun` (`bool`)
- `Overwrite` (`bool`)

#### `type RestoreResult` (struct)

```go
type RestoreResult struct {
	SnapshotID    string   `json:"snapshot_id"`
	TargetDir     string   `json:"target_dir"`
	DryRun        bool     `json:"dry_run"`
	FilesRestored int      `json:"files_restored"`
	TotalBytes    int64    `json:"total_bytes"`
	Paths         []string `json:"paths"`
}
```

RestoreResult summarizes a Restore or DryRun operation.

**Campos:**

- `SnapshotID` (`string`) — tag ``json:"snapshot_id"``
- `TargetDir` (`string`) — tag ``json:"target_dir"``
- `DryRun` (`bool`) — tag ``json:"dry_run"``
- `FilesRestored` (`int`) — tag ``json:"files_restored"``
- `TotalBytes` (`int64`) — tag ``json:"total_bytes"``
- `Paths` (`[]string`) — tag ``json:"paths"``

#### `type RetentionPolicy` (struct)

```go
type RetentionPolicy struct {
	KeepDaily   int
	KeepWeekly  int
	KeepMonthly int
}
```

RetentionPolicy defines Grandfather-Father-Son (GFS) retention counts.

**Campos:**

- `KeepDaily` (`int`)
- `KeepWeekly` (`int`)
- `KeepMonthly` (`int`)

#### `type RetentionResult` (struct)

```go
type RetentionResult struct {
	Evaluated int      `json:"evaluated"`
	Kept      []string `json:"kept"`
	Deleted   []string `json:"deleted"`
}
```

RetentionResult summarizes the snapshots kept and removed by ApplyRetention.

**Campos:**

- `Evaluated` (`int`) — tag ``json:"evaluated"``
- `Kept` (`[]string`) — tag ``json:"kept"``
- `Deleted` (`[]string`) — tag ``json:"deleted"``

#### `type SQLDumpSource` (struct)

```go
type SQLDumpSource struct {
	Path    string
	Dump    func(ctx context.Context, w io.Writer) error
	ModTime time.Time
	Mode    int64
}
```

SQLDumpSource invokes a callback to stream a SQL dump or SQLite snapshot into the archive.

**Campos:**

- `Path` (`string`)
- `Dump` (`func(ctx context.Context, w io.Writer) error`)
- `ModTime` (`time.Time`)
- `Mode` (`int64`)

**Métodos:**

```go
func (s SQLDumpSource) Collect(ctx context.Context) ([]Entry, error)
```

- **Parâmetros:** `ctx context.Context`
- **Retornos:** `[]Entry`, `error`

Collect calls Dump and captures its output as a single snapshot entry.

#### `type Service` (struct)

```go
type Service struct {
	store   storage.Store
	bus     *events.Bus
	key     []byte
	prefix  string
	clock   func() time.Time
	initErr error
}
```

Service manages snapshots, integrity verification, retention, and restore over a storage.Store.

**Construtores:**

```go
func NewService(store storage.Store, opts ...Option) (*Service, error)
```

- **Parâmetros:** `store storage.Store`, `opts ...Option`
- **Retornos:** `*Service`, `error`

NewService constructs a backup Service backed by store.

**Métodos:**

```go
func (s *Service) ApplyRetention(ctx context.Context, policy RetentionPolicy) (RetentionResult, error)
```

- **Parâmetros:** `ctx context.Context`, `policy RetentionPolicy`
- **Retornos:** `RetentionResult`, `error`

ApplyRetention applies Grandfather-Father-Son (GFS) retention across all
snapshots for the tenant in ctx and deletes snapshots outside the policy.

```go
func (s *Service) CreateSnapshot(ctx context.Context, name string, sources ...Source) (SnapshotInfo, error)
```

- **Parâmetros:** `ctx context.Context`, `name string`, `sources ...Source`
- **Retornos:** `SnapshotInfo`, `error`

CreateSnapshot collects entries from all sources, builds a deterministic .tar.gz
with manifest.json and SHA-256 checksums, optionally encrypts with AES-256-GCM,
persists it in storage.Store, and emits backup.snapshot.created.

```go
func (s *Service) ListSnapshots(ctx context.Context) ([]SnapshotInfo, error)
```

- **Parâmetros:** `ctx context.Context`
- **Retornos:** `[]SnapshotInfo`, `error`

ListSnapshots returns all snapshots for the tenant in ctx, ordered newest first.

```go
func (s *Service) Restore(ctx context.Context, snapshotID, targetDir string, opts RestoreOptions) (RestoreResult, error)
```

- **Parâmetros:** `ctx context.Context`, `snapshotID string`, `targetDir string`, `opts RestoreOptions`
- **Retornos:** `RestoreResult`, `error`

Restore extracts a snapshot into targetDir atomically after verifying integrity
and enforcing anti-path-traversal protections.

```go
func (s *Service) Verify(ctx context.Context, snapshotID string) (VerifyResult, error)
```

- **Parâmetros:** `ctx context.Context`, `snapshotID string`
- **Retornos:** `VerifyResult`, `error`

Verify downloads a snapshot, decrypts it if encrypted, and verifies manifest.json
and every item's SHA-256 checksum without writing to disk.

#### `type SnapshotInfo` (struct)

```go
type SnapshotInfo struct {
	ID            string    `json:"id"`
	Name          string    `json:"name"`
	TenantID      string    `json:"tenant_id"`
	Key           string    `json:"key"`
	Size          int64     `json:"size"`
	CreatedAt     time.Time `json:"created_at"`
	Encrypted     bool      `json:"encrypted"`
	ItemCount     int       `json:"item_count"`
	ArchiveSHA256 string    `json:"archive_sha256"`
}
```

SnapshotInfo summarizes a stored snapshot for listing and inspection.

**Campos:**

- `ID` (`string`) — tag ``json:"id"``
- `Name` (`string`) — tag ``json:"name"``
- `TenantID` (`string`) — tag ``json:"tenant_id"``
- `Key` (`string`) — tag ``json:"key"``
- `Size` (`int64`) — tag ``json:"size"``
- `CreatedAt` (`time.Time`) — tag ``json:"created_at"``
- `Encrypted` (`bool`) — tag ``json:"encrypted"``
- `ItemCount` (`int`) — tag ``json:"item_count"``
- `ArchiveSHA256` (`string`) — tag ``json:"archive_sha256"``

#### `type Source` (interface)

```go
type Source interface {
	Collect(ctx context.Context) ([]Entry, error)
}
```

Source produces entries to include in a snapshot archive.

**Métodos da interface:**

- `Collect` (`func(ctx context.Context) ([]Entry, error)`)

#### `type VerifyResult` (struct)

```go
type VerifyResult struct {
	SnapshotID    string   `json:"snapshot_id"`
	Valid         bool     `json:"valid"`
	Encrypted     bool     `json:"encrypted"`
	ItemCount     int      `json:"item_count"`
	TotalBytes    int64    `json:"total_bytes"`
	ArchiveSHA256 string   `json:"archive_sha256"`
	Errors        []string `json:"errors,omitempty"`
}
```

VerifyResult reports the outcome of a non-destructive integrity verification.

**Campos:**

- `SnapshotID` (`string`) — tag ``json:"snapshot_id"``
- `Valid` (`bool`) — tag ``json:"valid"``
- `Encrypted` (`bool`) — tag ``json:"encrypted"``
- `ItemCount` (`int`) — tag ``json:"item_count"``
- `TotalBytes` (`int64`) — tag ``json:"total_bytes"``
- `ArchiveSHA256` (`string`) — tag ``json:"archive_sha256"``
- `Errors` (`[]string`) — tag ``json:"errors,omitempty"``

