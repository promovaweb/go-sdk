# Referência Completa de API — `github.com/promovaweb/go-sdk/connectors/composio/mcp`

> Gerado automaticamente via AST por `gosdk apidoc --write`. Não edite manualmente.

- Voltar para o guia do módulo: [README.md](./README.md)
- Resumo: 3 pacote(s), 4 tipo(s), 10 função(ões), 4 método(s), 0 constante(s), 0 variável(is)

## Pacote `composiomcp`

```go
import "github.com/promovaweb/go-sdk/connectors/composio/mcp"
```

Package composiomcp provides a Model Context Protocol (MCP) server for
administering Composio (connected accounts, toolkits, tools, execution logs,
and triggers) built on top of github.com/promovaweb/go-sdk/runtime/mcp and
github.com/promovaweb/go-sdk/connectors/composio.

By default, the server exposes a read-only profile scoped strictly to each
user's registered UserID. Destructive disconnections ("disconnect") and
allowlisted tool execution ("tool_execute") live in isolated groups that must
be enabled explicitly.

### Funções

```go
func Module(reg *AccountRegistry, opts ...Option) sdkmcp.Module
```

- **Parâmetros:** `reg *AccountRegistry`, `opts ...Option`
- **Retornos:** `sdkmcp.Module`

Module builds the sdkmcp.Module containing the default read-only Composio
profile and all optional and explicitly enabled isolated tool groups.

```go
func NewServer(reg *AccountRegistry, mcpOpts []sdkmcp.Option, opts ...Option) (*sdkmcp.Server, error)
```

- **Parâmetros:** `reg *AccountRegistry`, `mcpOpts []sdkmcp.Option`, `opts ...Option`
- **Retornos:** `*sdkmcp.Server`, `error`

NewServer creates a ready-to-run *sdkmcp.Server exposing the Composio MCP module.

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
	// Label is an optional human-readable description shown in composio_list_accounts.
	Label string
	// APIKey is the Composio project API key (x-api-key) wrapped in composio.Secret.
	APIKey composio.Secret
	// UserID is the fixed Composio user_id scoped to this account (required).
	UserID string
	// BaseURL optionally overrides the Composio API base URL (requires WithCustomHosts).
	BaseURL string
	// HTTPClient optionally overrides the underlying HTTP client.
	HTTPClient *http.Client
}
```

Account configures one Composio project connection bound to a fixed end-user
UserID for an authenticated MCP subject. UserID is fixed at registration time
and is never accepted as a tool argument.

**Campos:**

- `Alias` (`string`): Alias is the unique short name per subject passed in the "account" parameter.
- `Label` (`string`): Label is an optional human-readable description shown in composio_list_accounts.
- `APIKey` (`composio.Secret`): APIKey is the Composio project API key (x-api-key) wrapped in composio.Secret.
- `UserID` (`string`): UserID is the fixed Composio user_id scoped to this account (required).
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

AccountRegistry manages per-subject Composio accounts backed by go-sdk-mcp's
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

Register validates acc, constructs its internal *composio.Client bound to
acc.UserID, and stores it under subject (use "local" for STDIO mode).

```go
func (r *AccountRegistry) Resolve(subject, alias string) (resolvedAccount, error)
```

- **Parâmetros:** `subject string`, `alias string`
- **Retornos:** `resolvedAccount`, `error`

Resolve returns the resolved Composio account for (subject, alias).

#### `type CatalogEntry` (struct)

```go
type CatalogEntry struct {
	// Service is the field name on *composio.Client (for example, "ConnectedAccounts").
	Service string
	// Method is the exported method name on that service (for example, "List").
	Method string
	// Group is the MCP tool group exposing this operation (empty when excluded).
	Group string
	// Tool is the exposed MCP tool name (empty when excluded).
	Tool string
	// ExcludedReason explains why the operation is excluded (empty when exposed).
	ExcludedReason string
}
```

CatalogEntry maps one exported operation of *composio.Client either to the
MCP group and exposed tool name implementing it, or to the objective reason
it is intentionally excluded from the MCP server.

**Campos:**

- `Service` (`string`): Service is the field name on *composio.Client (for example, "ConnectedAccounts").
- `Method` (`string`): Method is the exported method name on that service (for example, "List").
- `Group` (`string`): Group is the MCP tool group exposing this operation (empty when excluded).
- `Tool` (`string`): Tool is the exposed MCP tool name (empty when excluded).
- `ExcludedReason` (`string`): ExcludedReason explains why the operation is excluded (empty when exposed).

**Construtores:**

```go
func OperationCatalog() []CatalogEntry
```

- **Retornos:** `[]CatalogEntry`

OperationCatalog returns the complete, exhaustive catalog of all 111 exported
service operations on *composio.Client (all 110 OpenAPI v3.1 endpoints plus
Files.PutPresigned, excluding Go pagination iterators All*).

#### `type Option` (named)

```go
type Option func(*moduleConfig)
```

Option customizes the Composio MCP module, server, or AccountRegistry.

**Construtores:**

```go
func WithAllowedTools(slugs ...string) Option
```

- **Parâmetros:** `slugs ...string`
- **Retornos:** `Option`

WithAllowedTools explicitly enables the isolated "tool_execute" tool group
and restricts composio_execute_tool strictly to the listed tool slugs (case-
insensitive). Passing an empty list still registers the group if selected,
but refuses every execution call. Every call requires human confirmation
displaying the service, tool, connected account, and arguments.

```go
func WithClock(now func() time.Time) Option
```

- **Parâmetros:** `now func() time.Time`
- **Retornos:** `Option`

WithClock overrides the clock used for São Paulo date range defaults.

```go
func WithCustomHosts() Option
```

- **Retornos:** `Option`

WithCustomHosts explicitly allows non-official HTTPS BaseURL hosts on
registered accounts, with plain HTTP permitted only for loopback addresses
(127.0.0.1, ::1, localhost) in automated tests.

```go
func WithDisconnect() Option
```

- **Retornos:** `Option`

WithDisconnect explicitly enables the isolated "disconnect" tool group
(revoking or deleting connected accounts and deleting trigger instances).
Enabling this group still requires delete permission on the server, explicit
group selection, and human confirmation showing the service and account names.

```go
func WithEgressHosts(hosts ...string) Option
```

- **Parâmetros:** `hosts ...string`
- **Retornos:** `Option`

WithEgressHosts explicitly enables the "egress_url" parameter on
composio_upsert_trigger and composio_update_trigger, restricting event
delivery overrides strictly to the listed HTTPS hostnames. Without
WithEgressHosts, egress_url is omitted from trigger schemas and rejected.

## Pacote `main`

```go
import "github.com/promovaweb/go-sdk/connectors/composio/mcp/examples/http"
```

Command composio-mcp-http runs a Composio MCP server over Streamable HTTP
with mandatory OAuth 2.1 login using an in-memory store for demonstration.

## Pacote `main`

```go
import "github.com/promovaweb/go-sdk/connectors/composio/mcp/examples/stdio"
```

Command composio-mcp-stdio runs a local Composio MCP server over STDIO using
credentials read from environment variables.

