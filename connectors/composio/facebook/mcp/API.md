# Referência Completa de API — `github.com/promovaweb/go-sdk/connectors/composio/facebook/mcp`

> Gerado automaticamente via AST por `gosdk apidoc --write`. Não edite manualmente.

- Voltar para o guia do módulo: [README.md](./README.md)
- Resumo: 3 pacote(s), 5 tipo(s), 10 função(ões), 4 método(s), 6 constante(s), 0 variável(is)

## Pacote `facebookmcp`

```go
import "github.com/promovaweb/go-sdk/connectors/composio/facebook/mcp"
```

Package facebookmcp provides a Model Context Protocol (MCP) server module
for Facebook Pages executed through Composio, built on
github.com/promovaweb/go-sdk/runtime/mcp and
github.com/promovaweb/go-sdk/connectors/composio/facebook.

The default profile is strictly read-only and covers daily Page inspection
(registered accounts, connected user, managed Pages, Page details, Page
posts, single post inspection, scheduled posts, comments, Page and post
insights, and Messenger conversations and messages).

Every registered account binds an immutable Composio UserID and
ConnectedAccountID per authenticated MCP subject and verifies connected
account ownership and the facebook toolkit server-side before executing any
Facebook action.

All external Facebook text fields (Page names, post messages, comments,
Messenger messages, author names, and URLs) are stripped of invisible
Unicode runes, masked for sensitive tokens (including Meta Page access
tokens), and wrapped with sdkmcp.Untrusted.

### Constantes

- `GroupDefault` = `"default"`: GroupDefault is the read-only default profile group name.
- `GroupDelete` = `"delete"`: GroupDelete is the isolated permanent deletion group name.
- `GroupMessenger` = `"messenger"`: GroupMessenger is the isolated Messenger sending group name.
- `GroupPublish` = `"publish"`: GroupPublish is the isolated Page publishing group name.
- `GroupWrite` = `"write"`: GroupWrite is the optional standard write group name.
- `Version` = `"0.1.0"`: Version is the semantic version of the facebook-composio-sdk-go/mcp module.

### Funções

```go
func Module(reg *AccountRegistry, opts ...Option) sdkmcp.Module
```

- **Parâmetros:** `reg *AccountRegistry`, `opts ...Option`
- **Retornos:** `sdkmcp.Module`

Module builds the sdkmcp.Module containing the default read-only Facebook
Pages profile, the optional "write" group, and any explicitly enabled
isolated groups ("publish", "messenger", "delete").

```go
func NewServer(reg *AccountRegistry, mcpOpts []sdkmcp.Option, opts ...Option) (*sdkmcp.Server, error)
```

- **Parâmetros:** `reg *AccountRegistry`, `mcpOpts []sdkmcp.Option`, `opts ...Option`
- **Retornos:** `*sdkmcp.Server`, `error`

NewServer creates a ready-to-run *sdkmcp.Server exposing the Facebook MCP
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
	// Label is an optional human-readable description shown in facebook_list_accounts.
	Label string
	// APIKey is the Composio project API key (x-api-key) wrapped in composio.Secret.
	APIKey composio.Secret
	// UserID is the fixed Composio end-user ID scoped to this account (required).
	UserID string
	// ConnectedAccountID is the fixed Composio Facebook connected account ID (required).
	ConnectedAccountID string
	// ToolkitVersion optionally overrides the pinned Facebook toolkit version.
	ToolkitVersion string
	// BaseURL optionally overrides the Composio API base URL (requires WithCustomHosts).
	BaseURL string
	// HTTPClient optionally overrides the underlying HTTP client.
	HTTPClient *http.Client
}
```

Account configures one Facebook connection through Composio bound to a fixed
UserID and ConnectedAccountID for an authenticated MCP subject. Neither
UserID nor ConnectedAccountID is ever accepted as a tool argument.

**Campos:**

- `Alias` (`string`): Alias is the unique short name per subject passed in the "account" parameter.
- `Label` (`string`): Label is an optional human-readable description shown in facebook_list_accounts.
- `APIKey` (`composio.Secret`): APIKey is the Composio project API key (x-api-key) wrapped in composio.Secret.
- `UserID` (`string`): UserID is the fixed Composio end-user ID scoped to this account (required).
- `ConnectedAccountID` (`string`): ConnectedAccountID is the fixed Composio Facebook connected account ID (required).
- `ToolkitVersion` (`string`): ToolkitVersion optionally overrides the pinned Facebook toolkit version.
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

AccountRegistry manages per-subject Facebook accounts backed by go-sdk-mcp's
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
*facebook.Client bound to acc.UserID and acc.ConnectedAccountID, and stores
it under subject (use "local" for STDIO mode).

```go
func (r *AccountRegistry) Resolve(subject, alias string) (resolvedAccount, error)
```

- **Parâmetros:** `subject string`, `alias string`
- **Retornos:** `resolvedAccount`, `error`

Resolve returns the resolved Facebook account for (subject, alias).

#### `type CatalogEntry` (struct)

```go
type CatalogEntry struct {
	// SDKMethod is the qualified SDK method name (for example, "Client.GetPagePosts").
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

CatalogEntry maps one exported *facebook.Client SDK method to its MCP status.

**Campos:**

- `SDKMethod` (`string`): SDKMethod is the qualified SDK method name (for example, "Client.GetPagePosts").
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

OperationCatalog returns the exhaustive classification of every exported API
and helper method on *facebook.Client.

#### `type CatalogStatus` (named)

```go
type CatalogStatus string
```

CatalogStatus classifies whether an SDK operation is exposed as an MCP tool
or intentionally excluded.

#### `type Option` (named)

```go
type Option func(*moduleConfig)
```

Option customizes the Facebook MCP module, server, or AccountRegistry.

**Construtores:**

```go
func WithClock(now func() time.Time) Option
```

- **Parâmetros:** `now func() time.Time`
- **Retornos:** `Option`

WithClock overrides the clock used for Meta scheduling window validation.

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

WithDelete explicitly enables the isolated "delete" tool group
(permanently deleting Facebook posts and comments).

```go
func WithMessenger() Option
```

- **Retornos:** `Option`

WithMessenger explicitly enables the isolated "messenger" tool group
(sending private Messenger messages to external recipients).

```go
func WithPublish() Option
```

- **Retornos:** `Option`

WithPublish explicitly enables the isolated "publish" tool group
(publishing posts, photo posts, and scheduled posts to a Facebook Page).

## Pacote `main`

```go
import "github.com/promovaweb/go-sdk/connectors/composio/facebook/mcp/examples/http"
```

Command facebook-mcp-http runs a Facebook Pages MCP server over Streamable
HTTP with mandatory OAuth 2.1 login using an in-memory store for demonstration.

## Pacote `main`

```go
import "github.com/promovaweb/go-sdk/connectors/composio/facebook/mcp/examples/stdio"
```

Command facebook-mcp-stdio runs a local Facebook Pages MCP server over STDIO
using credentials read from environment variables.

