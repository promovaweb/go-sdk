# Referência Completa de API — `github.com/promovaweb/go-sdk/connectors/composio/meta-ads/mcp`

> Gerado automaticamente via AST por `gosdk apidoc --write`. Não edite manualmente.

- Voltar para o guia do módulo: [README.md](./README.md)
- Resumo: 3 pacote(s), 4 tipo(s), 8 função(ões), 4 método(s), 0 constante(s), 0 variável(is)

## Pacote `metaadsmcp`

```go
import "github.com/promovaweb/go-sdk/connectors/composio/meta-ads/mcp"
```

Package metaadsmcp provides a safe Model Context Protocol (MCP) server for
Meta Ads via Composio, built on github.com/promovaweb/go-sdk/runtime/mcp and
github.com/promovaweb/go-sdk/connectors/composio/meta-ads.

By default, only a read-only profile is enabled: ad accounts, campaign
spend and results with currency and date range, paused or errored campaigns,
ad sets, ads, object details, and activity logs. Every write action requires
explicit human confirmation with a full preview, new campaigns are created
strictly in PAUSED status, and every action that spends money (activating
objects or adjusting budgets) or deletes objects permanently lives in
isolated groups (spend and permanent_delete) disabled by default.

### Funções

```go
func Module(reg *AccountRegistry, opts ...Option) sdkmcp.Module
```

- **Parâmetros:** `reg *AccountRegistry`, `opts ...Option`
- **Retornos:** `sdkmcp.Module`

Module builds the sdkmcp.Module containing the default read-only Meta Ads
profile, optional non-spending write group, and explicitly enabled isolated
groups.

```go
func NewServer(reg *AccountRegistry, mcpOpts []sdkmcp.Option, opts ...Option) (*sdkmcp.Server, error)
```

- **Parâmetros:** `reg *AccountRegistry`, `mcpOpts []sdkmcp.Option`, `opts ...Option`
- **Retornos:** `*sdkmcp.Server`, `error`

NewServer creates a ready-to-run *sdkmcp.Server exposing the Meta Ads MCP module.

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
	// Label is an optional human-readable description shown in metaads_list_accounts.
	Label string
	// APIKey is the Composio project API key (x-api-key) wrapped in composio.Secret.
	APIKey composio.Secret
	// UserID is the fixed Composio end-user ID scoped to this account (required).
	UserID string
	// ConnectedAccountID is the fixed Composio Meta Ads connected account ID (required).
	ConnectedAccountID string
	// ToolkitVersion optionally overrides the pinned Meta Ads toolkit version.
	ToolkitVersion string
	// BaseURL optionally overrides the Composio API base URL (requires WithCustomHosts).
	BaseURL string
	// HTTPClient optionally overrides the underlying HTTP client.
	HTTPClient *http.Client
}
```

Account configures one Meta Ads connection through Composio bound to a fixed
UserID and ConnectedAccountID for an authenticated MCP subject. Neither
UserID nor ConnectedAccountID is ever accepted as a tool argument.

**Campos:**

- `Alias` (`string`): Alias is the unique short name per subject passed in the "account" parameter.
- `Label` (`string`): Label is an optional human-readable description shown in metaads_list_accounts.
- `APIKey` (`composio.Secret`): APIKey is the Composio project API key (x-api-key) wrapped in composio.Secret.
- `UserID` (`string`): UserID is the fixed Composio end-user ID scoped to this account (required).
- `ConnectedAccountID` (`string`): ConnectedAccountID is the fixed Composio Meta Ads connected account ID (required).
- `ToolkitVersion` (`string`): ToolkitVersion optionally overrides the pinned Meta Ads toolkit version.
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

AccountRegistry manages per-subject Meta Ads accounts backed by go-sdk-mcp's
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
*metaads.Client bound to acc.UserID and acc.ConnectedAccountID, and stores it
under subject (use "local" for STDIO mode).

```go
func (r *AccountRegistry) Resolve(subject, alias string) (resolvedAccount, error)
```

- **Parâmetros:** `subject string`, `alias string`
- **Retornos:** `resolvedAccount`, `error`

Resolve returns the resolved Meta Ads account for (subject, alias).

#### `type CatalogEntry` (struct)

```go
type CatalogEntry struct {
	// Service is the receiver type name ("Client").
	Service string
	// Method is the exported SDK method name.
	Method string
	// Group is the MCP tool group name when exposed, or empty when excluded.
	Group string
	// Tool is the full MCP tool name when exposed.
	Tool string
	// ExcludedReason explains why the operation is intentionally omitted from MCP.
	ExcludedReason string
}
```

CatalogEntry maps one Meta Ads SDK method to either an implemented MCP
tool (and its group) or an explicit exclusion reason.

**Campos:**

- `Service` (`string`): Service is the receiver type name ("Client").
- `Method` (`string`): Method is the exported SDK method name.
- `Group` (`string`): Group is the MCP tool group name when exposed, or empty when excluded.
- `Tool` (`string`): Tool is the full MCP tool name when exposed.
- `ExcludedReason` (`string`): ExcludedReason explains why the operation is intentionally omitted from MCP.

**Construtores:**

```go
func OperationCatalog() []CatalogEntry
```

- **Retornos:** `[]CatalogEntry`

OperationCatalog returns the complete classification of every exported
context-accepting method on *metaads.Client.

#### `type Option` (named)

```go
type Option func(*moduleConfig)
```

Option customizes the Meta Ads MCP module, server, or AccountRegistry.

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
group (metaads_delete_object). Enabling this group still requires delete
permission on the server, explicit group selection, and human confirmation.

```go
func WithSpend() Option
```

- **Retornos:** `Option`

WithSpend explicitly enables the isolated "spend" tool group
(metaads_activate_object and metaads_adjust_budget). Actions in this group
spend real money and still require write permission, explicit group
selection, and human confirmation showing currency, exact decimal amounts,
daily vs lifetime type, and before/after values.

## Pacote `main`

```go
import "github.com/promovaweb/go-sdk/connectors/composio/meta-ads/mcp/examples/http"
```

Command http runs the Meta Ads MCP server over Streamable HTTP with embedded
OAuth 2.1 login and per-user Composio Meta Ads account isolation.

## Pacote `main`

```go
import "github.com/promovaweb/go-sdk/connectors/composio/meta-ads/mcp/examples/stdio"
```

Command stdio runs the Meta Ads MCP server over STDIO using Composio
credentials loaded from environment variables.

