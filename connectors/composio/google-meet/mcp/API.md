# Referência Completa de API — `github.com/promovaweb/go-sdk/connectors/composio/google-meet/mcp`

> Gerado automaticamente via AST por `gosdk apidoc --write`. Não edite manualmente.

- Voltar para o guia do módulo: [README.md](./README.md)
- Resumo: 3 pacote(s), 5 tipo(s), 8 função(ões), 4 método(s), 4 constante(s), 0 variável(is)

## Pacote `meetmcp`

```go
import "github.com/promovaweb/go-sdk/connectors/composio/google-meet/mcp"
```

Package meetmcp provides an MCP (Model Context Protocol) server for the
Google Meet toolkit through Composio, built on github.com/promovaweb/go-sdk/mcp.

The default profile is read-only and strictly bound to the UserID and
ConnectedAccountID registered per authenticated MCP subject. Neither
identifier is ever accepted as a tool argument.

### Constantes

- `GroupConferenceControl` = `"conference_control"`: GroupConferenceControl is the isolated destructive group for ending active conferences.
- `GroupDefault` = `"default"`: GroupDefault is the read-only default tool group.
- `GroupSpacesWrite` = `"spaces_write"`: GroupSpacesWrite is the isolated group for creating and updating meeting spaces.
- `Version` = `"0.1.0"`: Version is the semantic version of the google-meet-composio-sdk-go/mcp module.

### Funções

```go
func Module(reg *AccountRegistry, opts ...Option) sdkmcp.Module
```

- **Parâmetros:** `reg *AccountRegistry`, `opts ...Option`
- **Retornos:** `sdkmcp.Module`

Module builds the sdkmcp.Module containing the default read-only Google Meet
profile and any explicitly enabled isolated groups.

```go
func NewServer(reg *AccountRegistry, mcpOpts []sdkmcp.Option, opts ...Option) (*sdkmcp.Server, error)
```

- **Parâmetros:** `reg *AccountRegistry`, `mcpOpts []sdkmcp.Option`, `opts ...Option`
- **Retornos:** `*sdkmcp.Server`, `error`

NewServer creates a ready-to-run *sdkmcp.Server exposing the Google Meet MCP
module.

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
	// Label is an optional human-readable description shown in meet_list_accounts.
	Label string
	// APIKey is the Composio project API key (x-api-key) wrapped in composio.Secret.
	APIKey composio.Secret
	// UserID is the fixed Composio end-user ID scoped to this account (required).
	UserID string
	// ConnectedAccountID is the fixed Composio Google Meet connected account ID (required).
	ConnectedAccountID string
	// ToolkitVersion optionally overrides the pinned Google Meet toolkit version.
	ToolkitVersion string
	// BaseURL optionally overrides the Composio API base URL (requires WithCustomHosts).
	BaseURL string
	// HTTPClient optionally overrides the underlying HTTP client.
	HTTPClient *http.Client
}
```

Account configures one Google Meet connection through Composio bound to a
fixed UserID and ConnectedAccountID for an authenticated MCP subject. Neither
UserID nor ConnectedAccountID is ever accepted as a tool argument.

**Campos:**

- `Alias` (`string`): Alias is the unique short name per subject passed in the "account" parameter.
- `Label` (`string`): Label is an optional human-readable description shown in meet_list_accounts.
- `APIKey` (`composio.Secret`): APIKey is the Composio project API key (x-api-key) wrapped in composio.Secret.
- `UserID` (`string`): UserID is the fixed Composio end-user ID scoped to this account (required).
- `ConnectedAccountID` (`string`): ConnectedAccountID is the fixed Composio Google Meet connected account ID (required).
- `ToolkitVersion` (`string`): ToolkitVersion optionally overrides the pinned Google Meet toolkit version.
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

AccountRegistry manages per-subject Google Meet accounts backed by
go-sdk-mcp's generic accounts.Registry.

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
*meet.Client bound to acc.UserID and acc.ConnectedAccountID, and stores it
under subject (use "local" for STDIO mode).

```go
func (r *AccountRegistry) Resolve(subject, alias string) (resolvedAccount, error)
```

- **Parâmetros:** `subject string`, `alias string`
- **Retornos:** `resolvedAccount`, `error`

Resolve returns the resolved Google Meet account for (subject, alias).

#### `type CatalogEntry` (struct)

```go
type CatalogEntry struct {
	// SDKMethod is the qualified SDK method name (for example, "Client.GetSpace").
	SDKMethod string
	// Status is StatusExposed or StatusExcluded.
	Status OperationStatus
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

CatalogEntry maps one exported *meet.Client SDK method to its MCP status.

**Campos:**

- `SDKMethod` (`string`): SDKMethod is the qualified SDK method name (for example, "Client.GetSpace").
- `Status` (`OperationStatus`): Status is StatusExposed or StatusExcluded.
- `ToolName` (`string`): ToolName is the MCP tool name when Status is StatusExposed.
- `Group` (`string`): Group is the tool group name when Status is StatusExposed.
- `Permission` (`sdkmcp.Permission`): Permission is the required MCP permission level when Status is StatusExposed.
- `Reason` (`string`): Reason explains the classification, mandatory for StatusExcluded entries.

**Construtores:**

```go
func OperationCatalog() []CatalogEntry
```

- **Retornos:** `[]CatalogEntry`

OperationCatalog returns the exhaustive classification of every exported API
and helper method with context.Context on *meet.Client.

#### `type OperationStatus` (named)

```go
type OperationStatus string
```

OperationStatus classifies whether an SDK operation is exposed as an MCP
tool or intentionally excluded.

#### `type Option` (named)

```go
type Option func(*moduleConfig)
```

Option customizes the Google Meet MCP module, server, or AccountRegistry.

**Construtores:**

```go
func WithConferenceControl() Option
```

- **Retornos:** `Option`

WithConferenceControl explicitly enables the isolated "conference_control"
tool group (ending an active conference immediately). Enabling this group
still requires delete permission on the server, explicit group selection, and
human confirmation showing the space and active participants.

```go
func WithCustomHosts() Option
```

- **Retornos:** `Option`

WithCustomHosts explicitly allows non-official HTTPS BaseURL hosts on
registered accounts, with plain HTTP permitted only for loopback addresses
(127.0.0.1, ::1, localhost) in automated tests.

```go
func WithSpacesWrite() Option
```

- **Retornos:** `Option`

WithSpacesWrite explicitly enables the isolated "spaces_write" tool group
(creating and updating meeting spaces). Enabling this group still requires
write permission on the server, explicit group selection, and human
confirmation with a full preview.

## Pacote `main`

```go
import "github.com/promovaweb/go-sdk/connectors/composio/google-meet/mcp/examples/http"
```

Command google-meet-mcp-http runs a Google Meet MCP server over Streamable
HTTP with mandatory OAuth 2.1 login using an in-memory store for
demonstration.

## Pacote `main`

```go
import "github.com/promovaweb/go-sdk/connectors/composio/google-meet/mcp/examples/stdio"
```

Command google-meet-mcp-stdio runs a local Google Meet MCP server over STDIO
using credentials read from environment variables.

