# Referência Completa de API — `github.com/promovaweb/go-sdk/connectors/composio/linkedin/mcp`

> Gerado automaticamente via AST por `gosdk apidoc --write`. Não edite manualmente.

- Voltar para o guia do módulo: [README.md](./README.md)
- Resumo: 3 pacote(s), 5 tipo(s), 8 função(ões), 4 método(s), 3 constante(s), 0 variável(is)

## Pacote `linkedinmcp`

```go
import "github.com/promovaweb/go-sdk/connectors/composio/linkedin/mcp"
```

Package linkedinmcp provides an MCP (Model Context Protocol) server module
for LinkedIn via Composio built on github.com/promovaweb/go-sdk/mcp.

The default profile is strictly read-only and scoped per authenticated user
to fixed Composio UserID and ConnectedAccountID credentials. External text
returned by LinkedIn is masked and wrapped with sdkmcp.Untrusted.

### Constantes

- `GroupPermanentDelete` = `"permanent_delete"`: GroupPermanentDelete is the isolated permanent deletion group name.
- `GroupPublish` = `"publish"`: GroupPublish is the isolated publishing and commenting group name.
- `Version` = `"0.1.0"`: Version is the semantic version of the linkedin-composio-sdk-go/mcp module.

### Funções

```go
func Module(reg *AccountRegistry, opts ...Option) sdkmcp.Module
```

- **Parâmetros:** `reg *AccountRegistry`, `opts ...Option`
- **Retornos:** `sdkmcp.Module`

Module builds the sdkmcp.Module containing the default read-only LinkedIn
profile and any explicitly enabled isolated groups ("publish",
"permanent_delete").

```go
func NewServer(reg *AccountRegistry, mcpOpts []sdkmcp.Option, opts ...Option) (*sdkmcp.Server, error)
```

- **Parâmetros:** `reg *AccountRegistry`, `mcpOpts []sdkmcp.Option`, `opts ...Option`
- **Retornos:** `*sdkmcp.Server`, `error`

NewServer creates a ready-to-run *sdkmcp.Server exposing the LinkedIn MCP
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
	// Alias is the short account name visible to the assistant (for example, "pessoal").
	Alias string
	// Label is an optional human-readable label shown in previews and account listings.
	Label string
	// APIKey is the Composio API key wrapped in composio.Secret.
	APIKey composio.Secret
	// UserID is the fixed Composio end-user identifier owning this connected account.
	UserID string
	// ConnectedAccountID is the fixed Composio LinkedIn connected account ID.
	ConnectedAccountID string
	// BaseURL overrides the Composio API base URL (requires WithCustomHosts()).
	BaseURL string
	// ToolkitVersion optionally overrides the LinkedIn toolkit version sent to Composio.
	ToolkitVersion string
	// HTTPClient optionally overrides the underlying HTTP client.
	HTTPClient *http.Client
}
```

Account holds the fixed Composio and LinkedIn connection parameters for one
registered account belonging to a specific authenticated user (subject).
Neither UserID nor ConnectedAccountID is ever accepted as a tool argument.

**Campos:**

- `Alias` (`string`): Alias is the short account name visible to the assistant (for example, "pessoal").
- `Label` (`string`): Label is an optional human-readable label shown in previews and account listings.
- `APIKey` (`composio.Secret`): APIKey is the Composio API key wrapped in composio.Secret.
- `UserID` (`string`): UserID is the fixed Composio end-user identifier owning this connected account.
- `ConnectedAccountID` (`string`): ConnectedAccountID is the fixed Composio LinkedIn connected account ID.
- `BaseURL` (`string`): BaseURL overrides the Composio API base URL (requires WithCustomHosts()).
- `ToolkitVersion` (`string`): ToolkitVersion optionally overrides the LinkedIn toolkit version sent to Composio.
- `HTTPClient` (`*http.Client`): HTTPClient optionally overrides the underlying HTTP client.

#### `type AccountRegistry` (struct)

```go
type AccountRegistry struct {
	// inner is the generic subject-scoped go-sdk-mcp account registry.
	inner *accounts.Registry[accountConfig, boundClient]
	// allowCustomHosts permits non-official HTTPS hosts (and loopback HTTP in tests).
	allowCustomHosts bool
}
```

AccountRegistry manages per-user LinkedIn accounts isolated by subject.

**Construtores:**

```go
func NewAccountRegistry(opts ...Option) *AccountRegistry
```

- **Parâmetros:** `opts ...Option`
- **Retornos:** `*AccountRegistry`

NewAccountRegistry creates an empty AccountRegistry enforcing the official
Composio host unless WithCustomHosts() is passed.

**Métodos:**

```go
func (r *AccountRegistry) List(subject string) []accounts.Summary
```

- **Parâmetros:** `subject string`
- **Retornos:** `[]accounts.Summary`

List returns the public account summaries registered for subject without
exposing API keys, UserID, or ConnectedAccountID.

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

Register binds a LinkedIn account to subject. APIKey, UserID, and
ConnectedAccountID are mandatory and fixed at registration time.

```go
func (r *AccountRegistry) Resolve(subject, alias string) (resolvedAccount, error)
```

- **Parâmetros:** `subject string`, `alias string`
- **Retornos:** `resolvedAccount`, `error`

Resolve returns the bound client for subject and alias.

#### `type CatalogEntry` (struct)

```go
type CatalogEntry struct {
	// SDKMethod is the qualified SDK method name (for example, "Client.GetPostContent").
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

CatalogEntry maps one exported *linkedin.Client SDK method to its MCP status.

**Campos:**

- `SDKMethod` (`string`): SDKMethod is the qualified SDK method name (for example, "Client.GetPostContent").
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
and helper method with context.Context on *linkedin.Client.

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

Option customizes the LinkedIn MCP module, server, or AccountRegistry.

**Construtores:**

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
group (permanently deleting LinkedIn posts and comments).

```go
func WithPublish() Option
```

- **Retornos:** `Option`

WithPublish explicitly enables the isolated "publish" tool group
(creating posts, article/URL shares, and comments on LinkedIn).

## Pacote `main`

```go
import "github.com/promovaweb/go-sdk/connectors/composio/linkedin/mcp/examples/http"
```

Command linkedin-mcp-http runs a LinkedIn MCP server over Streamable HTTP
with mandatory OAuth 2.1 login using an in-memory store for demonstration.

## Pacote `main`

```go
import "github.com/promovaweb/go-sdk/connectors/composio/linkedin/mcp/examples/stdio"
```

Command linkedin-mcp-stdio runs a local LinkedIn MCP server over STDIO
using credentials read from environment variables.

