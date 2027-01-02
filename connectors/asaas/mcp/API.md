# Referência Completa de API — `github.com/promovaweb/go-sdk/connectors/asaas/mcp`

> Gerado automaticamente via AST por `gosdk apidoc --write`. Não edite manualmente.

- Voltar para o guia do módulo: [README.md](./README.md)
- Resumo: 3 pacote(s), 5 tipo(s), 9 função(ões), 4 método(s), 0 constante(s), 0 variável(is)

## Pacote `asaasmcp`

```go
import "github.com/promovaweb/go-sdk/connectors/asaas/mcp"
```

Package asaasmcp provides a ready-to-run Model Context Protocol (MCP) server
module for the Asaas v3 API built on top of github.com/promovaweb/go-sdk/runtime/mcp
and github.com/promovaweb/go-sdk/connectors/asaas.

By default, the server starts in read-only mode with a lean business profile,
sandbox-only account registration, masked personal document numbers in list
responses, and explicit opt-in gates for production accounts (WithProduction)
and outbound money movement (WithMoneyOut).

### Funções

```go
func Module(accounts *AccountRegistry, opts ...Option) sdkmcp.Module
```

- **Parâmetros:** `accounts *AccountRegistry`, `opts ...Option`
- **Retornos:** `sdkmcp.Module`

Module builds the sdkmcp.Module containing the default read-only financial
profile and all optional Asaas tool groups.

```go
func NewServer(accounts *AccountRegistry, mcpOpts []sdkmcp.Option, opts ...Option) (*sdkmcp.Server, error)
```

- **Parâmetros:** `accounts *AccountRegistry`, `mcpOpts []sdkmcp.Option`, `opts ...Option`
- **Retornos:** `*sdkmcp.Server`, `error`

NewServer creates a ready-to-run *sdkmcp.Server exposing the Asaas MCP module.
If accounts contains any production account, WithProduction() must also be
passed to NewServer.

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
	// Alias is the short unique name passed in the tool's "account" parameter.
	Alias string
	// Label is an optional human-readable description shown in asaas_list_accounts.
	Label string
	// Environment is the Asaas environment (asaas.Sandbox or asaas.Production).
	Environment asaas.Environment
	// APIKey is the Asaas API key wrapped in asaas.Secret. Never included in errors.
	APIKey asaas.Secret
	// BaseURL optionally overrides the Asaas API base URL (used in local tests).
	BaseURL string
	// HTTPClient optionally overrides the underlying HTTP client.
	HTTPClient *http.Client
	// ApplicationName optionally identifies the caller in the Asaas User-Agent header.
	ApplicationName string

	// Client is the validated *asaas.Client constructed internally by Register.
	client *asaas.Client
}
```

Account binds a human-friendly alias (such as "principal" or "sandbox") to
credentials and an explicit Asaas environment owned by one user subject.

AccountRegistry.Register builds the internal *asaas.Client itself after
validating that APIKey, Environment, and any optional BaseURL agree, so a
production client can never be disguised as a sandbox account.

**Campos:**

- `Alias` (`string`): Alias is the short unique name passed in the tool's "account" parameter.
- `Label` (`string`): Label is an optional human-readable description shown in asaas_list_accounts.
- `Environment` (`asaas.Environment`): Environment is the Asaas environment (asaas.Sandbox or asaas.Production).
- `APIKey` (`asaas.Secret`): APIKey is the Asaas API key wrapped in asaas.Secret. Never included in errors.
- `BaseURL` (`string`): BaseURL optionally overrides the Asaas API base URL (used in local tests).
- `HTTPClient` (`*http.Client`): HTTPClient optionally overrides the underlying HTTP client.
- `ApplicationName` (`string`): ApplicationName optionally identifies the caller in the Asaas User-Agent header.

#### `type AccountRegistry` (struct)

```go
type AccountRegistry struct {
	// mu guards bySubject.
	mu sync.RWMutex
	// allowProduction reports whether production accounts may be registered.
	allowProduction bool
	// bySubject maps Identity.Subject -> normalized alias -> Account.
	bySubject map[string]map[string]Account
}
```

AccountRegistry stores per-user Asaas accounts in memory so each
authenticated user sees and accesses only their own Asaas accounts.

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
func (r *AccountRegistry) List(subject string) []AccountSummary
```

- **Parâmetros:** `subject string`
- **Retornos:** `[]AccountSummary`

List returns the sorted secret-free accounts visible to subject.

```go
func (r *AccountRegistry) Register(subject string, acc Account) error
```

- **Parâmetros:** `subject string`, `acc Account`
- **Retornos:** `error`

Register validates acc, constructs its internal *asaas.Client, and stores it
under subject (use "local" for STDIO mode). Production accounts are rejected
unless the registry was created with WithProduction().

```go
func (r *AccountRegistry) Resolve(subject, alias string) (Account, error)
```

- **Parâmetros:** `subject string`, `alias string`
- **Retornos:** `Account`, `error`

Resolve returns the exact Account for (subject, alias).

If alias is empty and subject owns exactly one account, that account is
returned. If subject owns zero or multiple accounts and alias is empty, or if
alias does not belong to subject, Resolve returns a clear ToolError listing
the caller's own aliases without ever guessing.

#### `type AccountSummary` (struct)

```go
type AccountSummary struct {
	// Alias is the short name to pass in the "account" argument of other tools.
	Alias string `json:"alias"`
	// Label is the human-readable description of this account.
	Label string `json:"label,omitempty"`
	// Environment identifies whether this account targets sandbox or production.
	Environment asaas.Environment `json:"environment"`
}
```

AccountSummary is the secret-free account metadata returned by asaas_list_accounts.

**Campos:**

- `Alias` (`string`) — tag ``json:"alias"``: Alias is the short name to pass in the "account" argument of other tools.
- `Label` (`string`) — tag ``json:"label,omitempty"``: Label is the human-readable description of this account.
- `Environment` (`asaas.Environment`) — tag ``json:"environment"``: Environment identifies whether this account targets sandbox or production.

#### `type CatalogEntry` (struct)

```go
type CatalogEntry struct {
	// Service is the *asaas.Client service path (e.g., "Payments", "Payments.Lean", "Pix.Automatic").
	Service string
	// Method is the exported SDK method name (e.g., "List", "Create").
	Method string
	// Group is the MCP tool group name when exposed, or empty when excluded.
	Group string
	// Tool is the full MCP tool name (e.g., "asaas_list_payments") when exposed,
	// or empty when excluded.
	Tool string
	// ExcludedReason explains why the operation is intentionally omitted from MCP.
	ExcludedReason string
}
```

CatalogEntry maps one Asaas SDK service operation to either an implemented
MCP tool (and its group) or an explicit exclusion reason. A reflection and
routing test enforces that every exported operation across all 26 services of
*asaas.Client appears here and that every non-excluded entry resolves to a
real tool hitting its expected HTTP method and route.

**Campos:**

- `Service` (`string`): Service is the *asaas.Client service path (e.g., "Payments", "Payments.Lean", "Pix.Automatic").
- `Method` (`string`): Method is the exported SDK method name (e.g., "List", "Create").
- `Group` (`string`): Group is the MCP tool group name when exposed, or empty when excluded.
- `Tool` (`string`): Tool is the full MCP tool name (e.g., "asaas_list_payments") when exposed,
- `ExcludedReason` (`string`): ExcludedReason explains why the operation is intentionally omitted from MCP.

**Construtores:**

```go
func OperationCatalog() []CatalogEntry
```

- **Retornos:** `[]CatalogEntry`

OperationCatalog returns the complete mapping of all 224 Asaas SDK
operations (175 implemented across MCP tools + 49 excluded with explicit
security, PCI, account-lifecycle, or binary-file justification).

#### `type Option` (named)

```go
type Option func(*moduleConfig)
```

Option customizes the Asaas MCP module, server, or AccountRegistry.

**Construtores:**

```go
func WithClock(now func() time.Time) Option
```

- **Parâmetros:** `now func() time.Time`
- **Retornos:** `Option`

WithClock overrides the clock used for São Paulo date presets and period summaries.

```go
func WithMoneyOut() Option
```

- **Retornos:** `Option`

WithMoneyOut explicitly enables the isolated "money_out" tool group
(transfers, outbound Pix payments, bill payments, mobile recharges,
anticipations, and refunds). Enabling money_out still requires write
permission on the server and explicit human confirmation for every call.

```go
func WithProduction() Option
```

- **Retornos:** `Option`

WithProduction explicitly allows registering and calling Asaas production
accounts. Without WithProduction, production accounts are rejected at
registration and server startup so assistants operate against sandbox only.

```go
func WithWebhookHosts(hosts ...string) Option
```

- **Parâmetros:** `hosts ...string`
- **Retornos:** `Option`

WithWebhookHosts restricts webhook creation and URL updates to exact HTTPS
hostnames listed here (case-insensitive, no wildcards, no userinfo). Without
WithWebhookHosts, asaas_create_webhook and URL changes in asaas_update_webhook
are refused with a configuration hint.

## Pacote `main`

```go
import "github.com/promovaweb/go-sdk/connectors/asaas/mcp/examples/http"
```

Command http runs an Asaas MCP server over Streamable HTTP with embedded
OAuth 2.1 login and per-user Asaas account isolation.

Configure the environment before running:

	MCP_LISTEN_ADDR=127.0.0.1:8080          # optional
	MCP_PUBLIC_URL=http://127.0.0.1:8080    # optional, HTTPS required in production
	MCP_ADMIN_USER=operator                 # required, username for the login form
	MCP_ADMIN_PASS=<secret>                 # required, password for the login form
	ASAAS_API_KEY=<api-key>                 # required
	ASAAS_ENVIRONMENT=sandbox               # optional, defaults to "sandbox"
	ASAAS_ALLOW_PRODUCTION=true             # required only when ASAAS_ENVIRONMENT=production
	ASAAS_ALLOW_WRITE=true                  # optional, enables write tools

## Pacote `main`

```go
import "github.com/promovaweb/go-sdk/connectors/asaas/mcp/examples/stdio"
```

Command stdio runs a local Asaas MCP server over standard input/output.

Configure the environment before running:

	ASAAS_API_KEY=<api-key>
	ASAAS_ENVIRONMENT=sandbox               # optional, defaults to "sandbox"
	ASAAS_ACCOUNT_ALIAS=principal           # optional, defaults to "principal"
	ASAAS_ALLOW_PRODUCTION=true             # required only when ASAAS_ENVIRONMENT=production
	ASAAS_ALLOW_WRITE=true                  # optional, enables write tools
	ASAAS_ALLOW_MONEY_OUT=true              # optional, enables isolated money_out group

