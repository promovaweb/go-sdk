# Referência Completa de API — `github.com/promovaweb/go-sdk/infra/updater`

> Gerado automaticamente via AST por `gosdk apidoc --write`. Não edite manualmente.

- Voltar para o guia do módulo: [README.md](./README.md)
- Resumo: 1 pacote(s), 12 tipo(s), 7 função(ões), 5 método(s), 2 constante(s), 8 variável(is)

## Pacote `updater`

```go
import "github.com/promovaweb/go-sdk/infra/updater"
```

Package updater implements secure, fail-closed, signed self-updates for Go
binaries using only the Go standard library.

It supports querying release sources such as GitHub Releases
(GitHubReleaseSource) and JSON manifests hosted on CDNs or object storage
(ManifestSource), comparing versions with a pure-stdlib SemVer 2.0.0 parser,
verifying mandatory SHA-256 checksums and optional or required Ed25519
signatures, and performing atomic filesystem replacement with automatic
rollback via a .old backup file.

### Constantes

- `ChannelPrerelease` = `"prerelease"`: ChannelPrerelease selects both prerelease and stable releases.
- `ChannelStable` = `"stable"`: ChannelStable selects only non-prerelease releases.

### Variáveis e Erros

- `ErrChecksumMismatch`: ErrChecksumMismatch is returned when the downloaded binary SHA-256 does not match ReleaseInfo.SHA256.
- `ErrInvalidSemver`: ErrInvalidSemver is returned when a version string cannot be parsed as SemVer.
- `ErrInvalidSignature`: ErrInvalidSignature is returned when Ed25519 signature verification fails or the signature is missing/malformed.
- `ErrInvalidTargetPath`: ErrInvalidTargetPath is returned when ApplyOptions.TargetPath is empty.
- `ErrMissingChecksum`: ErrMissingChecksum is returned when ReleaseInfo.SHA256 is empty (fail-closed).
- `ErrMissingPublicKey`: ErrMissingPublicKey is returned when signature verification is required but no Ed25519 public key was configured.
- `ErrNoMatchingAsset`: ErrNoMatchingAsset is returned when a release has no asset matching GOOS/GOARCH.
- `ErrNoReleaseFound`: ErrNoReleaseFound is returned when a source has no eligible release for the requested channel.

### Funções

```go
func CompareSemver(a, b string) (int, error)
```

- **Parâmetros:** `a string`, `b string`
- **Retornos:** `int`, `error`

CompareSemver parses both version strings and returns -1 if a < b, 0 if
a == b, or +1 if a > b.

### Tipos

#### `type ApplyOptions` (struct)

```go
type ApplyOptions struct {
	TargetPath string
	DryRun     bool
	OnProgress func(downloaded, total int64)
}
```

ApplyOptions configures how a release artifact is downloaded and installed.

**Campos:**

- `TargetPath` (`string`)
- `DryRun` (`bool`)
- `OnProgress` (`func(downloaded, total int64)`)

#### `type ApplyResult` (struct)

```go
type ApplyResult struct {
	NewVersion        string `json:"new_version"`
	TargetPath        string `json:"target_path"`
	BackupPath        string `json:"backup_path,omitempty"`
	SHA256            string `json:"sha256"`
	BytesDownloaded   int64  `json:"bytes_downloaded"`
	SignatureVerified bool   `json:"signature_verified"`
	DryRun            bool   `json:"dry_run"`
}
```

ApplyResult summarizes a completed or dry-run binary update.

**Campos:**

- `NewVersion` (`string`) — tag ``json:"new_version"``
- `TargetPath` (`string`) — tag ``json:"target_path"``
- `BackupPath` (`string`) — tag ``json:"backup_path,omitempty"``
- `SHA256` (`string`) — tag ``json:"sha256"``
- `BytesDownloaded` (`int64`) — tag ``json:"bytes_downloaded"``
- `SignatureVerified` (`bool`) — tag ``json:"signature_verified"``
- `DryRun` (`bool`) — tag ``json:"dry_run"``

#### `type GitHubReleaseSource` (struct)

```go
type GitHubReleaseSource struct {
	Owner        string
	Repo         string
	BaseURL      string
	Token        string
	Channel      string
	GOOS         string
	GOARCH       string
	HTTPClient   *http.Client
	AssetMatcher func(name, goos, goarch string) bool
}
```

GitHubReleaseSource queries the GitHub Releases API for a repository and
selects an asset matching the target GOOS/GOARCH.

**Campos:**

- `Owner` (`string`)
- `Repo` (`string`)
- `BaseURL` (`string`)
- `Token` (`string`)
- `Channel` (`string`)
- `GOOS` (`string`)
- `GOARCH` (`string`)
- `HTTPClient` (`*http.Client`)
- `AssetMatcher` (`func(name, goos, goarch string) bool`)

**Métodos:**

```go
func (s *GitHubReleaseSource) Latest(ctx context.Context, channel string) (ReleaseInfo, error)
```

- **Parâmetros:** `ctx context.Context`, `channel string`
- **Retornos:** `ReleaseInfo`, `error`

Latest fetches the highest-semver eligible release from GitHub Releases.

#### `type Manifest` (struct)

```go
type Manifest struct {
	Version      string                      `json:"version"`
	Channel      string                      `json:"channel,omitempty"`
	ReleaseNotes string                      `json:"release_notes,omitempty"`
	PublishedAt  time.Time                   `json:"published_at,omitempty"`
	Platforms    map[string]ManifestPlatform `json:"platforms"`
}
```

Manifest describes a self-hosted JSON update manifest.

**Campos:**

- `Version` (`string`) — tag ``json:"version"``
- `Channel` (`string`) — tag ``json:"channel,omitempty"``
- `ReleaseNotes` (`string`) — tag ``json:"release_notes,omitempty"``
- `PublishedAt` (`time.Time`) — tag ``json:"published_at,omitempty"``
- `Platforms` (`map[string]ManifestPlatform`) — tag ``json:"platforms"``

#### `type ManifestPlatform` (struct)

```go
type ManifestPlatform struct {
	AssetName    string `json:"asset_name,omitempty"`
	URL          string `json:"url"`
	SHA256       string `json:"sha256"`
	SignatureHex string `json:"signature_hex,omitempty"`
}
```

ManifestPlatform describes the binary artifact for one GOOS/GOARCH target.

**Campos:**

- `AssetName` (`string`) — tag ``json:"asset_name,omitempty"``
- `URL` (`string`) — tag ``json:"url"``
- `SHA256` (`string`) — tag ``json:"sha256"``
- `SignatureHex` (`string`) — tag ``json:"signature_hex,omitempty"``

#### `type ManifestSource` (struct)

```go
type ManifestSource struct {
	URL        string
	GOOS       string
	GOARCH     string
	HTTPClient *http.Client
	Headers    map[string]string
}
```

ManifestSource fetches release metadata from a JSON manifest hosted on a CDN or object store.

**Campos:**

- `URL` (`string`)
- `GOOS` (`string`)
- `GOARCH` (`string`)
- `HTTPClient` (`*http.Client`)
- `Headers` (`map[string]string`)

**Métodos:**

```go
func (s *ManifestSource) Latest(ctx context.Context, channel string) (ReleaseInfo, error)
```

- **Parâmetros:** `ctx context.Context`, `channel string`
- **Retornos:** `ReleaseInfo`, `error`

Latest downloads and parses the JSON manifest and returns the artifact for GOOS/GOARCH.

#### `type Option` (named)

```go
type Option func(*Updater)
```

Option configures an Updater.

**Construtores:**

```go
func WithChannel(channel string) Option
```

- **Parâmetros:** `channel string`
- **Retornos:** `Option`

WithChannel sets the default release channel ("stable" or "prerelease").

```go
func WithHTTPClient(client *http.Client) Option
```

- **Parâmetros:** `client *http.Client`
- **Retornos:** `Option`

WithHTTPClient sets the HTTP client used to download release artifacts.

```go
func WithPublicKey(pub ed25519.PublicKey) Option
```

- **Parâmetros:** `pub ed25519.PublicKey`
- **Retornos:** `Option`

WithPublicKey configures the Ed25519 public key used to verify downloaded binaries.
When a public key is configured, signature verification is mandatory (fail-closed).

```go
func WithRequireSignature(require bool) Option
```

- **Parâmetros:** `require bool`
- **Retornos:** `Option`

WithRequireSignature enforces Ed25519 signature verification even if no key was set yet.

#### `type ReleaseInfo` (struct)

```go
type ReleaseInfo struct {
	Version      string    `json:"version"`
	Channel      string    `json:"channel"`
	AssetName    string    `json:"asset_name"`
	DownloadURL  string    `json:"download_url"`
	SHA256       string    `json:"sha256"`
	SignatureHex string    `json:"signature_hex,omitempty"`
	ReleaseNotes string    `json:"release_notes,omitempty"`
	PublishedAt  time.Time `json:"published_at,omitempty"`
}
```

ReleaseInfo describes a single downloadable binary release and its integrity metadata.

**Campos:**

- `Version` (`string`) — tag ``json:"version"``
- `Channel` (`string`) — tag ``json:"channel"``
- `AssetName` (`string`) — tag ``json:"asset_name"``
- `DownloadURL` (`string`) — tag ``json:"download_url"``
- `SHA256` (`string`) — tag ``json:"sha256"``
- `SignatureHex` (`string`) — tag ``json:"signature_hex,omitempty"``
- `ReleaseNotes` (`string`) — tag ``json:"release_notes,omitempty"``
- `PublishedAt` (`time.Time`) — tag ``json:"published_at,omitempty"``

#### `type ReleaseSource` (interface)

```go
type ReleaseSource interface {
	Latest(ctx context.Context, channel string) (ReleaseInfo, error)
}
```

ReleaseSource fetches the latest eligible ReleaseInfo for a given channel.

**Métodos da interface:**

- `Latest` (`func(ctx context.Context, channel string) (ReleaseInfo, error)`)

#### `type Semver` (struct)

```go
type Semver struct {
	Major      int
	Minor      int
	Patch      int
	Prerelease string
	Build      string
}
```

Semver represents a parsed Semantic Version 2.0.0 string.

**Campos:**

- `Major` (`int`)
- `Minor` (`int`)
- `Patch` (`int`)
- `Prerelease` (`string`)
- `Build` (`string`)

**Construtores:**

```go
func ParseSemver(raw string) (Semver, error)
```

- **Parâmetros:** `raw string`
- **Retornos:** `Semver`, `error`

ParseSemver parses a version string such as "1.2.3", "v1.2.3", or
"v1.2.3-beta.1+build.42".

**Métodos:**

```go
func (v Semver) Compare(other Semver) int
```

- **Parâmetros:** `other Semver`
- **Retornos:** `int`

Compare returns -1 if v < other, 0 if v == other, and +1 if v > other
following SemVer 2.0.0 precedence rules (build metadata is ignored).

#### `type UpdateCheck` (struct)

```go
type UpdateCheck struct {
	CurrentVersion  string      `json:"current_version"`
	LatestVersion   string      `json:"latest_version"`
	UpdateAvailable bool        `json:"update_available"`
	Release         ReleaseInfo `json:"release"`
}
```

UpdateCheck describes the result of checking a ReleaseSource against the current version.

**Campos:**

- `CurrentVersion` (`string`) — tag ``json:"current_version"``
- `LatestVersion` (`string`) — tag ``json:"latest_version"``
- `UpdateAvailable` (`bool`) — tag ``json:"update_available"``
- `Release` (`ReleaseInfo`) — tag ``json:"release"``

#### `type Updater` (struct)

```go
type Updater struct {
	source           ReleaseSource
	httpClient       *http.Client
	publicKey        ed25519.PublicKey
	requireSignature bool
	channel          string
}
```

Updater checks for new releases, verifies SHA-256 and optional/required Ed25519
signatures, and atomically replaces the target binary with automatic rollback.

**Construtores:**

```go
func New(source ReleaseSource, opts ...Option) *Updater
```

- **Parâmetros:** `source ReleaseSource`, `opts ...Option`
- **Retornos:** `*Updater`

New creates a new Updater backed by source.

**Métodos:**

```go
func (u *Updater) Apply(ctx context.Context, release ReleaseInfo, opts ApplyOptions) (ApplyResult, error)
```

- **Parâmetros:** `ctx context.Context`, `release ReleaseInfo`, `opts ApplyOptions`
- **Retornos:** `ApplyResult`, `error`

Apply downloads release.DownloadURL to a temporary file in the same directory
as opts.TargetPath, verifies the mandatory SHA-256 checksum and Ed25519
signature (when configured or required), and atomically replaces
opts.TargetPath with a .old backup and automatic rollback on failure.

```go
func (u *Updater) CheckUpdate(ctx context.Context, currentVersion string) (*UpdateCheck, error)
```

- **Parâmetros:** `ctx context.Context`, `currentVersion string`
- **Retornos:** `*UpdateCheck`, `error`

CheckUpdate queries the ReleaseSource and compares the latest version against currentVersion.

