# Referência Completa de API — `github.com/promovaweb/go-sdk/connectors/hotmart/mcp`

> Gerado automaticamente via AST por `gosdk apidoc --write`. Não edite manualmente.

- Voltar para o guia do módulo: [README.md](./README.md)
- Resumo: 3 pacote(s), 4 tipo(s), 10 função(ões), 5 método(s), 0 constante(s), 0 variável(is)

## Pacote `hotmartmcp`

```go
import "github.com/promovaweb/go-sdk/connectors/hotmart/mcp"
```

Package hotmartmcp exposes the Hotmart Developers Go SDK as a Model Context
Protocol (MCP) server built on github.com/promovaweb/go-sdk/mcp.

The server starts read-only in sandbox mode with a focused default profile,
per-user account isolation, explicit opt-in for production accounts and
isolated money or subscription-cancellation groups, full confirmation
previews, uncertain-outcome protection, and masked personal data in listings.

### Funções

```go
func Module(reg *AccountRegistry, opts ...Option) sdkmcp.Module
```

- **Parâmetros:** `reg *AccountRegistry`, `opts ...Option`
- **Retornos:** `sdkmcp.Module`

Module builds the sdkmcp.Module containing the default read-only Hotmart
profile and all optional tool groups.

```go
func NewServer(reg *AccountRegistry, mcpOpts []sdkmcp.Option, opts ...Option) (*sdkmcp.Server, error)
```

- **Parâmetros:** `reg *AccountRegistry`, `mcpOpts []sdkmcp.Option`, `opts ...Option`
- **Retornos:** `*sdkmcp.Server`, `error`

NewServer creates a ready-to-run *sdkmcp.Server exposing the Hotmart MCP
module. If reg contains any production account, WithProduction() must also
be passed to NewServer.

```go
func ServerInstructions() string
```

- **Retornos:** `string`

ServerInstructions returns the server-level safety prompt sent to MCP clients
during initialization.

### Tipos

#### `type Account` (struct)

```go
type Account struct {
	// Alias is the unique short name per user passed in the "account" parameter.
	Alias string
	// Label is an optional human-readable description shown in hotmart_list_accounts.
	Label string
	// Environment is the Hotmart environment (hotmart.Sandbox or hotmart.Production).
	Environment hotmart.Environment
	// ClientID is the Hotmart OAuth 2.0 client ID (paired with ClientSecret).
	ClientID string
	// ClientSecret is the Hotmart OAuth 2.0 client secret wrapped in hotmart.Secret.
	ClientSecret hotmart.Secret
	// Basic is an optional precomputed Base64 Basic header token.
	Basic hotmart.Secret
	// AccessToken is an alternative external Bearer token instead of ClientID/ClientSecret.
	AccessToken hotmart.Secret
	// TokenURL optionally overrides the Hotmart OAuth 2.0 token endpoint URL.
	TokenURL string
	// BaseURL optionally overrides the Hotmart API base URL (used in tests).
	BaseURL string
	// HTTPClient optionally overrides the underlying HTTP client.
	HTTPClient *http.Client
}
```

Account configures one Hotmart account owned by an authenticated user.
AccountRegistry builds and validates the underlying *hotmart.Client itself
so a production client can never be disguised as a sandbox account.

**Campos:**

- `Alias` (`string`): Alias is the unique short name per user passed in the "account" parameter.
- `Label` (`string`): Label is an optional human-readable description shown in hotmart_list_accounts.
- `Environment` (`hotmart.Environment`): Environment is the Hotmart environment (hotmart.Sandbox or hotmart.Production).
- `ClientID` (`string`): ClientID is the Hotmart OAuth 2.0 client ID (paired with ClientSecret).
- `ClientSecret` (`hotmart.Secret`): ClientSecret is the Hotmart OAuth 2.0 client secret wrapped in hotmart.Secret.
- `Basic` (`hotmart.Secret`): Basic is an optional precomputed Base64 Basic header token.
- `AccessToken` (`hotmart.Secret`): AccessToken is an alternative external Bearer token instead of ClientID/ClientSecret.
- `TokenURL` (`string`): TokenURL optionally overrides the Hotmart OAuth 2.0 token endpoint URL.
- `BaseURL` (`string`): BaseURL optionally overrides the Hotmart API base URL (used in tests).
- `HTTPClient` (`*http.Client`): HTTPClient optionally overrides the underlying HTTP client.

#### `type AccountRegistry` (struct)

```go
type AccountRegistry struct {
	// inner is the generic per-user account registry.
	inner *accounts.Registry[accountConfig, *hotmart.Client]
	// allowCustomHosts permits non-official HTTPS hosts (and loopback HTTP for tests).
	allowCustomHosts bool
}
```

AccountRegistry manages per-user Hotmart accounts backed by go-sdk-mcp's
generic accounts.Registry.

**Construtores:**

```go
func NewAccountRegistry(opts ...Option) *AccountRegistry
```

- **Parâmetros:** `opts ...Option`
- **Retornos:** `*AccountRegistry`

NewAccountRegistry creates an empty per-user AccountRegistry. By default,
only sandbox accounts may be registered; pass WithProduction() to allow
registering production accounts.

**Métodos:**

```go
func (r *AccountRegistry) HasProduction() bool
```

- **Retornos:** `bool`

HasProduction reports whether any registered account targets production.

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

Register validates acc, constructs its internal *hotmart.Client, and stores
it under subject (use "local" for STDIO mode).

```go
func (r *AccountRegistry) Resolve(subject, alias string) (resolvedAccount, error)
```

- **Parâmetros:** `subject string`, `alias string`
- **Retornos:** `resolvedAccount`, `error`

Resolve returns the resolved Hotmart account for (subject, alias).

#### `type CatalogEntry` (struct)

```go
type CatalogEntry struct {
	// Service is the field name on *hotmart.Client (for example, "Sales").
	Service string
	// Method is the exported method name on that service (for example, "History").
	Method string
	// Group is the MCP tool group exposing this operation (empty when excluded).
	Group string
	// Tool is the exposed MCP tool name (empty when excluded).
	Tool string
	// ExcludedReason explains why the operation is excluded (empty when exposed).
	ExcludedReason string
}
```

CatalogEntry maps one exported operation of *hotmart.Client either to the
MCP group and exposed tool name implementing it, or to the objective reason
it is intentionally excluded from the MCP server.

**Campos:**

- `Service` (`string`): Service is the field name on *hotmart.Client (for example, "Sales").
- `Method` (`string`): Method is the exported method name on that service (for example, "History").
- `Group` (`string`): Group is the MCP tool group exposing this operation (empty when excluded).
- `Tool` (`string`): Tool is the exposed MCP tool name (empty when excluded).
- `ExcludedReason` (`string`): ExcludedReason explains why the operation is excluded (empty when exposed).

**Construtores:**

```go
func OperationCatalog() []CatalogEntry
```

- **Retornos:** `[]CatalogEntry`

OperationCatalog returns the complete, exhaustive catalog of all 55 exported
HTTP operations on *hotmart.Client (excluding Go pagination iterators All*).

#### `type Option` (named)

```go
type Option func(*moduleConfig)
```

Option customizes the Hotmart MCP module, server, or AccountRegistry.

**Construtores:**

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

WithCustomHosts explicitly allows non-official HTTPS BaseURL and TokenURL
hosts on registered accounts, with plain HTTP permitted only for loopback
addresses (127.0.0.1, ::1, localhost) in automated tests. Cross-environment
hotmart.com hosts remain rejected even when enabled.

```go
func WithMoney() Option
```

- **Retornos:** `Option`

WithMoney explicitly enables the isolated "money" tool group (refunds,
billet generation, installment negotiation, and subscription reactivations
with explicit Charge). Enabling this group still requires write permission on
the server, explicit group selection, and human confirmation on every call.

```go
func WithProduction() Option
```

- **Retornos:** `Option`

WithProduction explicitly allows registering and calling Hotmart production
accounts. Without WithProduction, production accounts are rejected at
registration and server startup so assistants operate against sandbox only.

```go
func WithSubscriptionCancel() Option
```

- **Retornos:** `Option`

WithSubscriptionCancel explicitly enables the isolated "subscription_cancel"
tool group (single and batch subscription cancellation). Enabling this group
still requires write/bulk_write permission, explicit group selection, and
human confirmation stating whether the subscriber will receive email.

## Pacote `main`

```go
import "github.com/promovaweb/go-sdk/connectors/hotmart/mcp/examples/http"
```

Command hotmart-mcp-http runs a Hotmart MCP server over Streamable HTTP with
mandatory OAuth 2.1 login using an in-memory store for demonstration.

## Pacote `main`

```go
import "github.com/promovaweb/go-sdk/connectors/hotmart/mcp/examples/stdio"
```

Command hotmart-mcp-stdio runs a local Hotmart MCP server over STDIO using
credentials read from environment variables.

