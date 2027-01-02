# Referência Completa de API — `github.com/promovaweb/go-sdk/connectors/composio/zoom/mcp`

> Gerado automaticamente via AST por `gosdk apidoc --write`. Não edite manualmente.

- Voltar para o guia do módulo: [README.md](./README.md)
- Resumo: 3 pacote(s), 5 tipo(s), 9 função(ões), 4 método(s), 6 constante(s), 0 variável(is)

## Pacote `zoommcp`

```go
import "github.com/promovaweb/go-sdk/connectors/composio/zoom/mcp"
```

Package zoommcp exposes a Model Context Protocol (MCP) server for Zoom
through Composio, built on github.com/promovaweb/go-sdk/mcp.

The default profile is read-only and strictly bound to per-subject registered
accounts with fixed UserID and ConnectedAccountID values. External Zoom
content is always marked as Untrusted, and meeting passwords, passcodes,
embedded pwd= query parameters, host start_url/zak= links, and recording
download tokens are never returned by any tool, preview, or error.

### Constantes

- `GroupCancel` = `"cancel"`: GroupCancel is the isolated group for canceling Zoom meetings.
- `GroupDefault` = `"default"`: GroupDefault is the read-only default tool group enabled on every server.
- `GroupDeleteRecordings` = `"delete_recordings"`: GroupDeleteRecordings is the isolated group for deleting cloud recordings.
- `GroupMeetings` = `"meetings"`: GroupMeetings is the isolated group for creating new Zoom meetings.
- `GroupWrite` = `"write"`: GroupWrite is the optional group for updating meetings and adding registrants.
- `Version` = `"0.1.0"`: Version is the semantic version of the zoom-composio-sdk-go/mcp module.

### Funções

```go
func Module(reg *AccountRegistry, opts ...Option) sdkmcp.Module
```

- **Parâmetros:** `reg *AccountRegistry`, `opts ...Option`
- **Retornos:** `sdkmcp.Module`

Module builds the sdkmcp.Module containing the default read-only Zoom
profile and any explicitly enabled isolated groups.

```go
func NewServer(reg *AccountRegistry, mcpOpts []sdkmcp.Option, opts ...Option) (*sdkmcp.Server, error)
```

- **Parâmetros:** `reg *AccountRegistry`, `mcpOpts []sdkmcp.Option`, `opts ...Option`
- **Retornos:** `*sdkmcp.Server`, `error`

NewServer creates a ready-to-run *sdkmcp.Server exposing the Zoom MCP module.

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
	// Label is an optional human-readable description shown in zoom_list_accounts.
	Label string
	// APIKey is the Composio project API key (x-api-key) wrapped in composio.Secret.
	APIKey composio.Secret
	// UserID is the fixed Composio end-user ID scoped to this account (required).
	UserID string
	// ConnectedAccountID is the fixed Composio Zoom connected account ID (required).
	ConnectedAccountID string
	// ToolkitVersion optionally overrides the pinned Zoom toolkit version.
	ToolkitVersion string
	// BaseURL optionally overrides the Composio API base URL (requires WithCustomHosts).
	BaseURL string
	// HTTPClient optionally overrides the underlying HTTP client.
	HTTPClient *http.Client
}
```

Account configures one Zoom connection through Composio bound to a fixed
UserID and ConnectedAccountID for an authenticated MCP subject. Neither
UserID nor ConnectedAccountID is ever accepted as a tool argument.

**Campos:**

- `Alias` (`string`): Alias is the unique short name per subject passed in the "account" parameter.
- `Label` (`string`): Label is an optional human-readable description shown in zoom_list_accounts.
- `APIKey` (`composio.Secret`): APIKey is the Composio project API key (x-api-key) wrapped in composio.Secret.
- `UserID` (`string`): UserID is the fixed Composio end-user ID scoped to this account (required).
- `ConnectedAccountID` (`string`): ConnectedAccountID is the fixed Composio Zoom connected account ID (required).
- `ToolkitVersion` (`string`): ToolkitVersion optionally overrides the pinned Zoom toolkit version.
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

AccountRegistry manages per-subject Zoom accounts backed by go-sdk-mcp's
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
*zoom.Client bound to acc.UserID and acc.ConnectedAccountID, and stores it
under subject (use "local" for STDIO mode).

```go
func (r *AccountRegistry) Resolve(subject, alias string) (resolvedAccount, error)
```

- **Parâmetros:** `subject string`, `alias string`
- **Retornos:** `resolvedAccount`, `error`

Resolve returns the resolved Zoom account for (subject, alias).

#### `type CatalogEntry` (struct)

```go
type CatalogEntry struct {
	// SDKMethod is the qualified SDK method name (for example, "Client.GetMeeting").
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

CatalogEntry maps one exported *zoom.Client method to its MCP classification.

**Campos:**

- `SDKMethod` (`string`): SDKMethod is the qualified SDK method name (for example, "Client.GetMeeting").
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
method on *zoom.Client.

#### `type CatalogStatus` (named)

```go
type CatalogStatus string
```

CatalogStatus classifies whether an exported *zoom.Client method is exposed
as an MCP tool or intentionally excluded.

#### `type Option` (named)

```go
type Option func(*moduleConfig)
```

Option customizes the Zoom MCP module, server, or AccountRegistry.

**Construtores:**

```go
func WithCancelMeeting() Option
```

- **Retornos:** `Option`

WithCancelMeeting explicitly enables the isolated "cancel" tool group
(canceling Zoom meetings). Enabling this group still requires delete
permission on the server, explicit group selection, and human confirmation.

```go
func WithCreateMeeting() Option
```

- **Retornos:** `Option`

WithCreateMeeting explicitly enables the isolated "meetings" tool group
(creating new Zoom meetings). Enabling this group still requires write
permission on the server, explicit group selection, and human confirmation.

```go
func WithCustomHosts() Option
```

- **Retornos:** `Option`

WithCustomHosts explicitly allows non-official HTTPS BaseURL hosts on
registered accounts, with plain HTTP permitted only for loopback addresses
(127.0.0.1, ::1, localhost) in automated tests.

```go
func WithDeleteRecordings() Option
```

- **Retornos:** `Option`

WithDeleteRecordings explicitly enables the isolated "delete_recordings"
tool group (deleting cloud recordings). Enabling this group still requires
delete permission on the server, explicit group selection, and human
confirmation.

## Pacote `main`

```go
import "github.com/promovaweb/go-sdk/connectors/composio/zoom/mcp/examples/http"
```

Command zoom-mcp-http runs a Zoom MCP server over Streamable HTTP with
mandatory OAuth 2.1 login using an in-memory store for demonstration.

## Pacote `main`

```go
import "github.com/promovaweb/go-sdk/connectors/composio/zoom/mcp/examples/stdio"
```

Command zoom-mcp-stdio runs a local Zoom MCP server over STDIO using
credentials read from environment variables.

