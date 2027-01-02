# Referência Completa de API — `github.com/promovaweb/go-sdk/connectors/composio/google-calendar/mcp`

> Gerado automaticamente via AST por `gosdk apidoc --write`. Não edite manualmente.

- Voltar para o guia do módulo: [README.md](./README.md)
- Resumo: 3 pacote(s), 4 tipo(s), 8 função(ões), 4 método(s), 1 constante(s), 0 variável(is)

## Pacote `calendarmcp`

```go
import "github.com/promovaweb/go-sdk/connectors/composio/google-calendar/mcp"
```

Package calendarmcp provides a Model Context Protocol (MCP) server module
for Google Calendar via Composio, built on github.com/promovaweb/go-sdk/runtime/mcp
and github.com/promovaweb/go-sdk/connectors/composio/google-calendar.

The default profile is strictly read-only (9 tools): accounts, calendars,
today's and this week's events with conflict detection, event search, event
details, free slots, pending invitations, and recurring event instances.

Creating, updating, cancelling, and responding to events live in the isolated
"events_write" group ([WithEventWrite]), disabled by default and requiring
explicit human confirmation showing every attendee, timezone, recurrence,
notification policy, and whether the action affects one occurrence or the
entire series. Deleting or clearing calendars is permanently excluded.

### Constantes

- `Version` = `"0.1.1"`: Version is the semantic version of the google-calendar-composio-sdk-go/mcp module.

### Funções

```go
func Module(reg *AccountRegistry, opts ...Option) sdkmcp.Module
```

- **Parâmetros:** `reg *AccountRegistry`, `opts ...Option`
- **Retornos:** `sdkmcp.Module`

Module builds the sdkmcp.Module containing the default read-only Google
Calendar profile and any explicitly enabled isolated groups.

```go
func NewServer(reg *AccountRegistry, mcpOpts []sdkmcp.Option, opts ...Option) (*sdkmcp.Server, error)
```

- **Parâmetros:** `reg *AccountRegistry`, `mcpOpts []sdkmcp.Option`, `opts ...Option`
- **Retornos:** `*sdkmcp.Server`, `error`

NewServer creates a ready-to-run *sdkmcp.Server exposing the Google Calendar MCP module.

```go
func ServerInstructions() string
```

- **Retornos:** `string`

ServerInstructions returns the server-level safety prompt sent to MCP clients.

### Tipos

#### `type Account` (struct)

```go
type Account struct {
	// Alias is the unique short name per subject passed in the "account" parameter.
	Alias string
	// Label is an optional human-readable description shown in gcal_list_accounts.
	Label string
	// APIKey is the Composio project API key (x-api-key) wrapped in composio.Secret.
	APIKey composio.Secret
	// UserID is the fixed Composio end-user ID scoped to this account (required).
	UserID string
	// ConnectedAccountID is the fixed Composio Google Calendar connected account ID (required).
	ConnectedAccountID string
	// ToolkitVersion optionally overrides the pinned Google Calendar toolkit version.
	ToolkitVersion string
	// BaseURL optionally overrides the Composio API base URL (requires WithCustomHosts).
	BaseURL string
	// HTTPClient optionally overrides the underlying HTTP client.
	HTTPClient *http.Client
}
```

Account configures one Google Calendar connection through Composio bound to
a fixed UserID and ConnectedAccountID for an authenticated MCP subject.
Neither UserID nor ConnectedAccountID is ever accepted as a tool argument.

**Campos:**

- `Alias` (`string`): Alias is the unique short name per subject passed in the "account" parameter.
- `Label` (`string`): Label is an optional human-readable description shown in gcal_list_accounts.
- `APIKey` (`composio.Secret`): APIKey is the Composio project API key (x-api-key) wrapped in composio.Secret.
- `UserID` (`string`): UserID is the fixed Composio end-user ID scoped to this account (required).
- `ConnectedAccountID` (`string`): ConnectedAccountID is the fixed Composio Google Calendar connected account ID (required).
- `ToolkitVersion` (`string`): ToolkitVersion optionally overrides the pinned Google Calendar toolkit version.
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

AccountRegistry manages per-subject Google Calendar accounts backed by
go-sdk-mcp's generic accounts.Registry.

**Construtores:**

```go
func NewAccountRegistry(opts ...Option) *AccountRegistry
```

- **Parâmetros:** `opts ...Option`
- **Retornos:** `*AccountRegistry`

NewAccountRegistry creates an empty per-subject AccountRegistry.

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

Register validates acc and stores it under subject (use "local" for STDIO mode).

```go
func (r *AccountRegistry) Resolve(subject, alias string) (resolvedAccount, error)
```

- **Parâmetros:** `subject string`, `alias string`
- **Retornos:** `resolvedAccount`, `error`

Resolve returns the resolved Google Calendar account for (subject, alias).

#### `type CatalogEntry` (struct)

```go
type CatalogEntry struct {
	// Method is the exported method name on *calendar.Client.
	Method string
	// Group is the MCP tool group exposing this operation (empty when excluded).
	Group string
	// Tool is the exposed MCP tool name (empty when excluded).
	Tool string
	// ExcludedReason explains why the operation is excluded (empty when exposed).
	ExcludedReason string
}
```

CatalogEntry maps one exported context method of *calendar.Client either to
the MCP group and exposed tool name implementing it, or to the objective
reason it is intentionally excluded from the MCP server.

**Campos:**

- `Method` (`string`): Method is the exported method name on *calendar.Client.
- `Group` (`string`): Group is the MCP tool group exposing this operation (empty when excluded).
- `Tool` (`string`): Tool is the exposed MCP tool name (empty when excluded).
- `ExcludedReason` (`string`): ExcludedReason explains why the operation is excluded (empty when exposed).

**Construtores:**

```go
func OperationCatalog() []CatalogEntry
```

- **Retornos:** `[]CatalogEntry`

OperationCatalog returns the complete, exhaustive catalog of all 54 exported
context operations on *calendar.Client.

#### `type Option` (named)

```go
type Option func(*moduleConfig)
```

Option customizes the Google Calendar MCP module, server, or AccountRegistry.

**Construtores:**

```go
func WithClock(now func() time.Time) Option
```

- **Parâmetros:** `now func() time.Time`
- **Retornos:** `Option`

WithClock overrides the clock used for today/week ranges in America/Sao_Paulo.

```go
func WithCustomHosts() Option
```

- **Retornos:** `Option`

WithCustomHosts explicitly allows non-official HTTPS BaseURL hosts (and plain
HTTP only on loopback addresses) on registered accounts.

```go
func WithEventWrite() Option
```

- **Retornos:** `Option`

WithEventWrite explicitly enables the isolated "events_write" tool group
(create_event, update_event, cancel_event, rsvp_event). Deleting or clearing
calendars remains permanently excluded from the MCP server.

## Pacote `main`

```go
import "github.com/promovaweb/go-sdk/connectors/composio/google-calendar/mcp/examples/http"
```

Command google-calendar-mcp-http runs a Google Calendar MCP server over
Streamable HTTP with mandatory OAuth 2.1 login using an in-memory store.

## Pacote `main`

```go
import "github.com/promovaweb/go-sdk/connectors/composio/google-calendar/mcp/examples/stdio"
```

Command google-calendar-mcp-stdio runs a local Google Calendar MCP server
over STDIO using credentials read from environment variables.

