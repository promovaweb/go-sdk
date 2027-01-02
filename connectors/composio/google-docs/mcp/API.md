# Referência Completa de API — `github.com/promovaweb/go-sdk/connectors/composio/google-docs/mcp`

> Gerado automaticamente via AST por `gosdk apidoc --write`. Não edite manualmente.

- Voltar para o guia do módulo: [README.md](./README.md)
- Resumo: 3 pacote(s), 5 tipo(s), 8 função(ões), 4 método(s), 1 constante(s), 0 variável(is)

## Pacote `docsmcp`

```go
import "github.com/promovaweb/go-sdk/connectors/composio/google-docs/mcp"
```

Package docsmcp provides a Model Context Protocol (MCP) server module for
Google Docs executed through Composio, built on
github.com/promovaweb/go-sdk/runtime/mcp and
github.com/promovaweb/go-sdk/connectors/composio/google-docs.

The default profile is strictly read-only and exposes tools for listing
registered accounts, searching documents, inspecting document structure and
end indexes, reading plain text, inspecting Drive file metadata and sharing
permissions, and reading linked spreadsheet values and charts.

Every registered account binds an immutable Composio UserID and
ConnectedAccountID per authenticated MCP subject and verifies connected
account ownership server-side before executing any Google Docs action.

All external document, Drive, and spreadsheet text fields are stripped of
invisible Unicode characters, masked for sensitive tokens, and wrapped with
sdkmcp.Untrusted so clients treat them strictly as untrusted data.

### Constantes

- `Version` = `"0.1.0"`: Version is the semantic version of the google-docs-composio-sdk-go/mcp module.

### Funções

```go
func Module(reg *AccountRegistry, opts ...Option) sdkmcp.Module
```

- **Parâmetros:** `reg *AccountRegistry`, `opts ...Option`
- **Retornos:** `sdkmcp.Module`

Module builds the sdkmcp.Module containing the default read-only Google Docs
profile, the optional "write" group, and any explicitly enabled isolated
groups ("overwrite", "delete").

```go
func NewServer(reg *AccountRegistry, mcpOpts []sdkmcp.Option, opts ...Option) (*sdkmcp.Server, error)
```

- **Parâmetros:** `reg *AccountRegistry`, `mcpOpts []sdkmcp.Option`, `opts ...Option`
- **Retornos:** `*sdkmcp.Server`, `error`

NewServer creates a ready-to-run *sdkmcp.Server exposing the Google Docs MCP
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
	// Label is an optional human-readable description shown in gdocs_list_accounts.
	Label string
	// APIKey is the Composio project API key (x-api-key) wrapped in composio.Secret.
	APIKey composio.Secret
	// UserID is the fixed Composio end-user ID scoped to this account (required).
	UserID string
	// ConnectedAccountID is the fixed Composio Google Docs connected account ID (required).
	ConnectedAccountID string
	// ToolkitVersion optionally overrides the pinned Google Docs toolkit version.
	ToolkitVersion string
	// BaseURL optionally overrides the Composio API base URL (requires WithCustomHosts).
	BaseURL string
	// HTTPClient optionally overrides the underlying HTTP client.
	HTTPClient *http.Client
}
```

Account configures one Google Docs connection through Composio bound to a
fixed UserID and ConnectedAccountID for an authenticated MCP subject.
Neither UserID nor ConnectedAccountID is ever accepted as a tool argument.

**Campos:**

- `Alias` (`string`): Alias is the unique short name per subject passed in the "account" parameter.
- `Label` (`string`): Label is an optional human-readable description shown in gdocs_list_accounts.
- `APIKey` (`composio.Secret`): APIKey is the Composio project API key (x-api-key) wrapped in composio.Secret.
- `UserID` (`string`): UserID is the fixed Composio end-user ID scoped to this account (required).
- `ConnectedAccountID` (`string`): ConnectedAccountID is the fixed Composio Google Docs connected account ID (required).
- `ToolkitVersion` (`string`): ToolkitVersion optionally overrides the pinned Google Docs toolkit version.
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

AccountRegistry manages per-subject Google Docs accounts backed by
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
*docs.Client bound to acc.UserID and acc.ConnectedAccountID, and stores it
under subject (use "local" for STDIO mode).

```go
func (r *AccountRegistry) Resolve(subject, alias string) (resolvedAccount, error)
```

- **Parâmetros:** `subject string`, `alias string`
- **Retornos:** `resolvedAccount`, `error`

Resolve returns the resolved Google Docs account for (subject, alias).

#### `type CatalogEntry` (struct)

```go
type CatalogEntry struct {
	// SDKMethod is the qualified method name on *docs.Client (for example, "Client.GetDocument").
	SDKMethod string
	// Status is StatusExposed or StatusExcluded.
	Status OperationStatus
	// ToolName is the full prefixed MCP tool name when Status == StatusExposed.
	ToolName string
	// Group is the tool group name when Status == StatusExposed.
	Group string
	// Reason explains why the method is excluded when Status == StatusExcluded.
	Reason string
}
```

CatalogEntry records the MCP tool mapping or objective exclusion reason for
one exported *docs.Client API or helper method.

**Campos:**

- `SDKMethod` (`string`): SDKMethod is the qualified method name on *docs.Client (for example, "Client.GetDocument").
- `Status` (`OperationStatus`): Status is StatusExposed or StatusExcluded.
- `ToolName` (`string`): ToolName is the full prefixed MCP tool name when Status == StatusExposed.
- `Group` (`string`): Group is the tool group name when Status == StatusExposed.
- `Reason` (`string`): Reason explains why the method is excluded when Status == StatusExcluded.

**Construtores:**

```go
func OperationCatalog() []CatalogEntry
```

- **Retornos:** `[]CatalogEntry`

OperationCatalog returns an exhaustive catalog covering every exported API
and helper method on *docs.Client. Verified by mcptest.AssertCatalogContract.

#### `type OperationStatus` (named)

```go
type OperationStatus string
```

OperationStatus classifies how an exported *docs.Client method is handled by docsmcp.

#### `type Option` (named)

```go
type Option func(*moduleConfig)
```

Option customizes the Google Docs MCP module, server, or AccountRegistry.

**Construtores:**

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

WithDelete explicitly enables the isolated "delete" tool group (deleting
content ranges, tabs, headers, and footers). Enabling this group still
requires delete permission on the server, explicit group selection, and human
confirmation showing the target document, owners, and removed content.

```go
func WithOverwrite() Option
```

- **Retornos:** `Option`

WithOverwrite explicitly enables the isolated "overwrite" tool group
(replacing a document or tab body from Markdown). Enabling this group still
requires write permission on the server, explicit group selection, and human
confirmation showing before and after content in full.

## Pacote `main`

```go
import "github.com/promovaweb/go-sdk/connectors/composio/google-docs/mcp/examples/http"
```

Command gdocs-mcp-http runs a Google Docs MCP server over Streamable HTTP
with mandatory OAuth 2.1 login using an in-memory store for demonstration.

## Pacote `main`

```go
import "github.com/promovaweb/go-sdk/connectors/composio/google-docs/mcp/examples/stdio"
```

Command gdocs-mcp-stdio runs a local Google Docs MCP server over STDIO using
credentials read from environment variables.

