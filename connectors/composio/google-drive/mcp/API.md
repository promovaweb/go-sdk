# Referência Completa de API — `github.com/promovaweb/go-sdk/connectors/composio/google-drive/mcp`

> Gerado automaticamente via AST por `gosdk apidoc --write`. Não edite manualmente.

- Voltar para o guia do módulo: [README.md](./README.md)
- Resumo: 3 pacote(s), 4 tipo(s), 9 função(ões), 4 método(s), 1 constante(s), 0 variável(is)

## Pacote `drivemcp`

```go
import "github.com/promovaweb/go-sdk/connectors/composio/google-drive/mcp"
```

Package drivemcp provides an MCP server module for Google Drive through
Composio, built on github.com/promovaweb/go-sdk/mcp.

The default profile is read-only and binds every registered account to an
immutable Composio UserID and ConnectedAccountID with server-side ownership
verification before every upstream call.

### Constantes

- `Version` = `"0.1.0"`: Version is the semantic version of the google-drive-composio-sdk-go/mcp module.

### Funções

```go
func Module(reg *AccountRegistry, opts ...Option) sdkmcp.Module
```

- **Parâmetros:** `reg *AccountRegistry`, `opts ...Option`
- **Retornos:** `sdkmcp.Module`

Module builds the sdkmcp.Module containing the default read-only Google Drive
profile, optional write groups, and explicitly enabled isolated groups.

```go
func NewServer(reg *AccountRegistry, mcpOpts []sdkmcp.Option, opts ...Option) (*sdkmcp.Server, error)
```

- **Parâmetros:** `reg *AccountRegistry`, `mcpOpts []sdkmcp.Option`, `opts ...Option`
- **Retornos:** `*sdkmcp.Server`, `error`

NewServer creates a ready-to-run *sdkmcp.Server exposing the Google Drive MCP module.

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
	// Label is an optional human-readable description shown in google_drive_list_accounts.
	Label string
	// APIKey is the Composio project API key (x-api-key) wrapped in composio.Secret.
	APIKey composio.Secret
	// UserID is the fixed Composio end-user ID scoped to this account (required).
	UserID string
	// ConnectedAccountID is the fixed Composio Google Drive connected account ID (required).
	ConnectedAccountID string
	// ToolkitVersion optionally overrides the pinned Google Drive toolkit version.
	ToolkitVersion string
	// BaseURL optionally overrides the Composio API base URL (requires WithCustomHosts).
	BaseURL string
	// HTTPClient optionally overrides the underlying HTTP client.
	HTTPClient *http.Client
}
```

Account configures one Google Drive connection through Composio bound to a
fixed UserID and ConnectedAccountID for an authenticated MCP subject. Neither
UserID nor ConnectedAccountID is ever accepted as a tool argument.

**Campos:**

- `Alias` (`string`): Alias is the unique short name per subject passed in the "account" parameter.
- `Label` (`string`): Label is an optional human-readable description shown in google_drive_list_accounts.
- `APIKey` (`composio.Secret`): APIKey is the Composio project API key (x-api-key) wrapped in composio.Secret.
- `UserID` (`string`): UserID is the fixed Composio end-user ID scoped to this account (required).
- `ConnectedAccountID` (`string`): ConnectedAccountID is the fixed Composio Google Drive connected account ID (required).
- `ToolkitVersion` (`string`): ToolkitVersion optionally overrides the pinned Google Drive toolkit version.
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

AccountRegistry manages per-subject Google Drive accounts backed by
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
*drive.Client bound to acc.UserID and acc.ConnectedAccountID, and stores it
under subject (use "local" for STDIO mode).

```go
func (r *AccountRegistry) Resolve(subject, alias string) (resolvedAccount, error)
```

- **Parâmetros:** `subject string`, `alias string`
- **Retornos:** `resolvedAccount`, `error`

Resolve returns the resolved Google Drive account for (subject, alias).

#### `type CatalogEntry` (struct)

```go
type CatalogEntry struct {
	// Method is the qualified exported method name (Client.*).
	Method string
	// Group is the MCP tool group exposing this operation (empty when excluded).
	Group string
	// Tool is the exposed MCP tool name (empty when excluded).
	Tool string
	// ExcludedReason explains why the operation is excluded (empty when exposed).
	ExcludedReason string
}
```

CatalogEntry maps one exported context method of *drive.Client either to the
MCP group and exposed tool name implementing it, or to the objective reason
it is intentionally excluded from the MCP server.

**Campos:**

- `Method` (`string`): Method is the qualified exported method name (Client.*).
- `Group` (`string`): Group is the MCP tool group exposing this operation (empty when excluded).
- `Tool` (`string`): Tool is the exposed MCP tool name (empty when excluded).
- `ExcludedReason` (`string`): ExcludedReason explains why the operation is excluded (empty when exposed).

**Construtores:**

```go
func OperationCatalog() []CatalogEntry
```

- **Retornos:** `[]CatalogEntry`

OperationCatalog returns the complete, exhaustive catalog of all exported
context operations on *drive.Client.

#### `type Option` (named)

```go
type Option func(*moduleConfig)
```

Option customizes the Google Drive MCP module, server, or AccountRegistry.

**Construtores:**

```go
func WithClock(now func() time.Time) Option
```

- **Parâmetros:** `now func() time.Time`
- **Retornos:** `Option`

WithClock overrides the clock used for time-based operations.

```go
func WithCustomHosts() Option
```

- **Retornos:** `Option`

WithCustomHosts explicitly allows non-official HTTPS BaseURL hosts on
registered accounts, with plain HTTP permitted only for loopback addresses
(127.0.0.1, ::1, localhost) in automated tests.

```go
func WithPermanentDelete() Option
```

- **Retornos:** `Option`

WithPermanentDelete explicitly enables the isolated "permanent_delete" tool
group (permanently deleting files or folders and emptying trash). Enabling
this group still requires delete permission on the server, explicit group
selection, and human confirmation.

```go
func WithSharing() Option
```

- **Retornos:** `Option`

WithSharing explicitly enables the isolated "sharing_write" tool group
(creating and deleting file or shared drive permissions). Enabling this group
still requires write permission on the server, explicit group selection, and
human confirmation showing the file name, grantee, role, and email notice.

## Pacote `main`

```go
import "github.com/promovaweb/go-sdk/connectors/composio/google-drive/mcp/examples/http"
```

Command google-drive-mcp-http runs a Google Drive MCP server over Streamable
HTTP with mandatory OAuth 2.1 login using an in-memory store.

## Pacote `main`

```go
import "github.com/promovaweb/go-sdk/connectors/composio/google-drive/mcp/examples/stdio"
```

Command google-drive-mcp-stdio runs a local Google Drive MCP server over
STDIO using credentials read from environment variables.

