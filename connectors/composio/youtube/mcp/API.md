# Referência Completa de API — `github.com/promovaweb/go-sdk/connectors/composio/youtube/mcp`

> Gerado automaticamente via AST por `gosdk apidoc --write`. Não edite manualmente.

- Voltar para o guia do módulo: [README.md](./README.md)
- Resumo: 3 pacote(s), 5 tipo(s), 9 função(ões), 4 método(s), 6 constante(s), 0 variável(is)

## Pacote `youtubemcp`

```go
import "github.com/promovaweb/go-sdk/connectors/composio/youtube/mcp"
```

Package youtubemcp provides an MCP (Model Context Protocol) server module
for YouTube executed through Composio, built on
github.com/promovaweb/go-sdk/mcp.

The default profile is read-only and exposes at most 14 tools covering daily
channel operations (accounts, channels, channel statistics, channel videos,
video details, search, playlists, playlist items, comment threads, comment
replies, analytics, and caption tracks). Every registered account binds an
immutable Composio UserID and ConnectedAccountID per authenticated MCP
subject and verifies connected account ownership and toolkit server-side
before executing YouTube actions.

All untrusted YouTube content (titles, descriptions, channel names, comment
authors and text, playlist metadata, and caption track names) is wrapped
with sdkmcp.Untrusted, and live stream ingestion keys or RTMP(S) URLs are
redacted and never exposed.

Video privacy/publication changes, public comments, and permanent deletions
live in isolated groups disabled by default (enable with WithPublish,
WithComments, and WithDelete).

### Constantes

- `GroupComments` = `"comments"`: GroupComments identifies the isolated public comment write tool group.
- `GroupDefault` = `"default"`: GroupDefault identifies the read-only default tool group.
- `GroupDelete` = `"delete"`: GroupDelete identifies the isolated permanent deletion tool group.
- `GroupPublish` = `"publish"`: GroupPublish identifies the isolated video privacy/publication tool group.
- `GroupWrite` = `"write"`: GroupWrite identifies the optional non-destructive write tool group.
- `Version` = `"0.1.0"`: Version reports the YouTube MCP module version.

### Funções

```go
func Module(reg *AccountRegistry, opts ...Option) sdkmcp.Module
```

- **Parâmetros:** `reg *AccountRegistry`, `opts ...Option`
- **Retornos:** `sdkmcp.Module`

Module builds the sdkmcp.Module containing the default read-only YouTube
profile.

```go
func NewServer(reg *AccountRegistry, mcpOpts []sdkmcp.Option, opts ...Option) (*sdkmcp.Server, error)
```

- **Parâmetros:** `reg *AccountRegistry`, `mcpOpts []sdkmcp.Option`, `opts ...Option`
- **Retornos:** `*sdkmcp.Server`, `error`

NewServer creates a ready-to-run *sdkmcp.Server exposing the YouTube MCP module.

```go
func ServerInstructions() string
```

- **Retornos:** `string`

ServerInstructions returns the operational guidance sent to MCP clients
during initialization.

### Tipos

#### `type Account` (struct)

```go
type Account struct {
	// Alias is the unique short name per subject passed in the "account" parameter.
	Alias string
	// Label is an optional human-readable description shown in youtube_list_accounts.
	Label string
	// APIKey is the Composio project API key (x-api-key) wrapped in composio.Secret.
	APIKey composio.Secret
	// UserID is the fixed Composio end-user ID scoped to this account (required).
	UserID string
	// ConnectedAccountID is the fixed Composio YouTube connected account ID (required).
	ConnectedAccountID string
	// ToolkitVersion optionally overrides the pinned YouTube toolkit version.
	ToolkitVersion string
	// BaseURL optionally overrides the Composio API base URL (requires WithCustomHosts).
	BaseURL string
	// HTTPClient optionally overrides the underlying HTTP client.
	HTTPClient *http.Client
}
```

Account configures one YouTube connection through Composio bound to a fixed
UserID and ConnectedAccountID for an authenticated MCP subject. Neither
UserID nor ConnectedAccountID is ever accepted as a tool argument.

**Campos:**

- `Alias` (`string`): Alias is the unique short name per subject passed in the "account" parameter.
- `Label` (`string`): Label is an optional human-readable description shown in youtube_list_accounts.
- `APIKey` (`composio.Secret`): APIKey is the Composio project API key (x-api-key) wrapped in composio.Secret.
- `UserID` (`string`): UserID is the fixed Composio end-user ID scoped to this account (required).
- `ConnectedAccountID` (`string`): ConnectedAccountID is the fixed Composio YouTube connected account ID (required).
- `ToolkitVersion` (`string`): ToolkitVersion optionally overrides the pinned YouTube toolkit version.
- `BaseURL` (`string`): BaseURL optionally overrides the Composio API base URL (requires WithCustomHosts).
- `HTTPClient` (`*http.Client`): HTTPClient optionally overrides the underlying HTTP client.

#### `type AccountRegistry` (struct)

```go
type AccountRegistry struct {
	// inner is the generic per-subject account registry.
	inner *accounts.Registry[accountConfig, boundClient]
	// allowCustomHosts permits non-official HTTPS hosts (and loopback HTTP for tests).
	allowCustomHosts bool
}
```

AccountRegistry manages per-subject YouTube accounts backed by go-sdk-mcp's
generic accounts.Registry.

**Construtores:**

```go
func NewAccountRegistry(opts ...Option) *AccountRegistry
```

- **Parâmetros:** `opts ...Option`
- **Retornos:** `*AccountRegistry`

NewAccountRegistry creates an empty per-subject AccountRegistry. By default,
only the official Composio API host (https://backend.composio.dev) is
allowed; pass WithCustomHosts() to allow custom HTTPS or local loopback URLs.

**Métodos:**

```go
func (r *AccountRegistry) List(subject string) []accounts.Summary
```

- **Parâmetros:** `subject string`
- **Retornos:** `[]accounts.Summary`

List returns the sorted secret-free account summaries owned by subject.

```go
func (r *AccountRegistry) ListAccounts(ctx context.Context, subject string) ([]string, error)
```

- **Parâmetros:** `ctx context.Context`, `subject string`
- **Retornos:** `[]string`, `error`

ListAccounts implements sdkmcp.AccountLister.

```go
func (r *AccountRegistry) Register(subject string, acc Account) error
```

- **Parâmetros:** `subject string`, `acc Account`
- **Retornos:** `error`

Register validates acc, constructs its internal *composio.Client and
*youtube.Client bound to acc.UserID and acc.ConnectedAccountID, and stores it
under subject (use "local" for STDIO mode).

```go
func (r *AccountRegistry) Resolve(subject, alias string) (resolvedAccount, error)
```

- **Parâmetros:** `subject string`, `alias string`
- **Retornos:** `resolvedAccount`, `error`

Resolve returns the resolved YouTube account for (subject, alias).

#### `type CatalogEntry` (struct)

```go
type CatalogEntry struct {
	// SDKMethod is the qualified SDK method name (for example, "Client.ListChannels").
	SDKMethod string
	// Status is StatusExposed or StatusExcluded.
	Status CatalogStatus
	// ToolName is the MCP tool name when Status is StatusExposed.
	ToolName string
	// Group is the tool group name when Status is StatusExposed.
	Group string
	// Permission is the required MCP permission level when Status is StatusExposed.
	Permission sdkmcp.Permission
	// Reason explains the classification, mandatory for StatusExcluded entries.
	Reason string
}
```

CatalogEntry maps one exported *youtube.Client method to its MCP status.

**Campos:**

- `SDKMethod` (`string`): SDKMethod is the qualified SDK method name (for example, "Client.ListChannels").
- `Status` (`CatalogStatus`): Status is StatusExposed or StatusExcluded.
- `ToolName` (`string`): ToolName is the MCP tool name when Status is StatusExposed.
- `Group` (`string`): Group is the tool group name when Status is StatusExposed.
- `Permission` (`sdkmcp.Permission`): Permission is the required MCP permission level when Status is StatusExposed.
- `Reason` (`string`): Reason explains the classification, mandatory for StatusExcluded entries.

**Construtores:**

```go
func OperationCatalog() []CatalogEntry
```

- **Retornos:** `[]CatalogEntry`

OperationCatalog returns the exhaustive classification of every exported
method on *youtube.Client.

#### `type CatalogStatus` (named)

```go
type CatalogStatus string
```

CatalogStatus classifies whether an exported *youtube.Client method is
exposed as an MCP tool or intentionally excluded.

#### `type Option` (named)

```go
type Option func(*moduleConfig)
```

Option customizes the YouTube MCP module, server, or AccountRegistry.

**Construtores:**

```go
func WithComments() Option
```

- **Retornos:** `Option`

WithComments explicitly enables the isolated "comments" tool group for
posting, replying to, and editing public comments.

```go
func WithCustomHosts() Option
```

- **Retornos:** `Option`

WithCustomHosts explicitly allows non-official HTTPS BaseURL hosts on
registered accounts, with plain HTTP permitted only for loopback addresses
(127.0.0.1, ::1, localhost) in automated tests.

```go
func WithDelete() Option
```

- **Retornos:** `Option`

WithDelete explicitly enables the isolated "delete" tool group for permanent
deletion of videos, playlists, playlist items, and comments.

```go
func WithPublish() Option
```

- **Retornos:** `Option`

WithPublish explicitly enables the isolated "publish" tool group for video
visibility and publication changes.

## Pacote `main`

```go
import "github.com/promovaweb/go-sdk/connectors/composio/youtube/mcp/examples/http"
```

Command youtube-mcp-http runs a YouTube MCP server over Streamable HTTP with
mandatory OAuth 2.1 login using an in-memory store for demonstration.

## Pacote `main`

```go
import "github.com/promovaweb/go-sdk/connectors/composio/youtube/mcp/examples/stdio"
```

Command youtube-mcp-stdio runs a local YouTube MCP server over STDIO using
credentials read from environment variables.

