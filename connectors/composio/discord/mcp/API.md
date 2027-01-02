# Referência Completa de API — `github.com/promovaweb/go-sdk/connectors/composio/discord/mcp`

> Gerado automaticamente via AST por `gosdk apidoc --write`. Não edite manualmente.

- Voltar para o guia do módulo: [README.md](./README.md)
- Resumo: 3 pacote(s), 4 tipo(s), 9 função(ões), 4 método(s), 1 constante(s), 0 variável(is)

## Pacote `discordmcp`

```go
import "github.com/promovaweb/go-sdk/connectors/composio/discord/mcp"
```

Package discordmcp provides a Model Context Protocol (MCP) server for
Discord Bot via Composio on top of github.com/promovaweb/go-sdk/mcp.

Each registered account fixes its Composio APIKey, UserID, and
ConnectedAccountID per authenticated subject; none of those identifiers is
ever accepted as a tool argument, and ownership of the connected account
(including the "discordbot" toolkit) is verified server-side before executing
actions.

The default profile is strictly read-only and marks all external Discord
content as sdkmcp.Untrusted after masking sensitive patterns.

### Constantes

- `Version` = `"0.1.0"`: Version is the semantic version of the discord-composio-sdk-go/mcp module.

### Funções

```go
func Module(reg *AccountRegistry, opts ...Option) sdkmcp.Module
```

- **Parâmetros:** `reg *AccountRegistry`, `opts ...Option`
- **Retornos:** `sdkmcp.Module`

Module builds the go-sdk-mcp Module exposing the Discord Bot read-only
default tools.

```go
func NewServer(reg *AccountRegistry, serverOpts []sdkmcp.Option, opts ...Option) (*sdkmcp.Server, error)
```

- **Parâmetros:** `reg *AccountRegistry`, `serverOpts []sdkmcp.Option`, `opts ...Option`
- **Retornos:** `*sdkmcp.Server`, `error`

NewServer constructs a ready-to-run *sdkmcp.Server for Discord Bot MCP using
reg for per-subject account isolation.

```go
func ServerInstructions() string
```

- **Retornos:** `string`

ServerInstructions returns the safety instructions sent to MCP clients.

### Tipos

#### `type Account` (struct)

```go
type Account struct {
	// Alias is the short caller-facing name of this account (for example, "comunidade").
	Alias string
	// Label is an optional human-readable display name shown in previews.
	Label string
	// APIKey is the Composio Platform API key wrapped in a Secret.
	APIKey composio.Secret
	// UserID is the fixed Composio end-user identifier for this connection.
	UserID string
	// ConnectedAccountID is the fixed Composio connected account ID for Discord Bot.
	ConnectedAccountID string
	// BaseURL optionally overrides the Composio API base URL (requires WithCustomHosts for non-official hosts).
	BaseURL string
	// ToolkitVersion optionally overrides the pinned discordbot toolkit version.
	ToolkitVersion string
	// HTTPClient optionally overrides the HTTP client used by composio-sdk-go.
	HTTPClient *http.Client
}
```

Account holds the fixed Composio credentials and Discord Bot connection
identifiers bound to a single subject in AccountRegistry.

**Campos:**

- `Alias` (`string`): Alias is the short caller-facing name of this account (for example, "comunidade").
- `Label` (`string`): Label is an optional human-readable display name shown in previews.
- `APIKey` (`composio.Secret`): APIKey is the Composio Platform API key wrapped in a Secret.
- `UserID` (`string`): UserID is the fixed Composio end-user identifier for this connection.
- `ConnectedAccountID` (`string`): ConnectedAccountID is the fixed Composio connected account ID for Discord Bot.
- `BaseURL` (`string`): BaseURL optionally overrides the Composio API base URL (requires WithCustomHosts for non-official hosts).
- `ToolkitVersion` (`string`): ToolkitVersion optionally overrides the pinned discordbot toolkit version.
- `HTTPClient` (`*http.Client`): HTTPClient optionally overrides the HTTP client used by composio-sdk-go.

#### `type AccountRegistry` (struct)

```go
type AccountRegistry struct {
	// inner is the shared go-sdk-mcp accounts registry.
	inner *accounts.Registry[accountConfig, boundClient]
	// allowCustomHosts permits non-official HTTPS hosts and loopback HTTP in tests.
	allowCustomHosts bool
}
```

AccountRegistry stores Discord Bot Composio accounts isolated per subject.

**Construtores:**

```go
func NewAccountRegistry(opts ...Option) *AccountRegistry
```

- **Parâmetros:** `opts ...Option`
- **Retornos:** `*AccountRegistry`

NewAccountRegistry creates an AccountRegistry isolated per authenticated subject.

**Métodos:**

```go
func (r *AccountRegistry) List(subject string) []accounts.Summary
```

- **Parâmetros:** `subject string`
- **Retornos:** `[]accounts.Summary`

List returns non-secret summaries of accounts registered for subject.

```go
func (r *AccountRegistry) ListAccounts(ctx context.Context, subject string) ([]string, error)
```

- **Parâmetros:** `ctx context.Context`, `subject string`
- **Retornos:** `[]string`, `error`

ListAccounts implements sdkmcp.AccountLister for subject.

```go
func (r *AccountRegistry) Register(subject string, acc Account) error
```

- **Parâmetros:** `subject string`, `acc Account`
- **Retornos:** `error`

Register binds a Discord Bot Composio account to subject.

```go
func (r *AccountRegistry) Resolve(subject, alias string) (resolvedAccount, error)
```

- **Parâmetros:** `subject string`, `alias string`
- **Retornos:** `resolvedAccount`, `error`

Resolve looks up the account for subject and alias.

#### `type CatalogEntry` (struct)

```go
type CatalogEntry struct {
	// Method is the qualified exported method name (BotClient.* or UserClient.*).
	Method string
	// Group is the MCP tool group exposing this operation (empty when excluded).
	Group string
	// Tool is the exposed MCP tool name (empty when excluded).
	Tool string
	// ExcludedReason explains why the operation is excluded (empty when exposed).
	ExcludedReason string
}
```

CatalogEntry maps one exported context method of *discord.BotClient or
*discord.UserClient either to the MCP group and exposed tool name
implementing it, or to the objective reason it is intentionally excluded.

**Campos:**

- `Method` (`string`): Method is the qualified exported method name (BotClient.* or UserClient.*).
- `Group` (`string`): Group is the MCP tool group exposing this operation (empty when excluded).
- `Tool` (`string`): Tool is the exposed MCP tool name (empty when excluded).
- `ExcludedReason` (`string`): ExcludedReason explains why the operation is excluded (empty when exposed).

**Construtores:**

```go
func OperationCatalog() []CatalogEntry
```

- **Retornos:** `[]CatalogEntry`

OperationCatalog returns the complete, exhaustive catalog of all exported
context operations on *discord.BotClient and *discord.UserClient.

#### `type Option` (named)

```go
type Option func(*moduleConfig)
```

Option customizes the Discord Bot MCP module, server, or AccountRegistry.

**Construtores:**

```go
func WithCustomHosts() Option
```

- **Retornos:** `Option`

WithCustomHosts explicitly allows non-official HTTPS BaseURL hosts (and plain
HTTP only for loopback test hosts) in AccountRegistry.

```go
func WithMassMentions() Option
```

- **Retornos:** `Option`

WithMassMentions explicitly allows @everyone, @here, and role mentions
(<@&id>) in send_message and edit_message. Disabled by default so assistants
cannot accidentally ping entire servers or roles.

```go
func WithMessagesWrite() Option
```

- **Retornos:** `Option`

WithMessagesWrite enables registering the isolated "messages_write" group
(send_message, edit_message, create_thread, add_reaction). The group remains
off by default and still requires server-side AllowWrite and WithGroups.

```go
func WithPermanentDelete() Option
```

- **Retornos:** `Option`

WithPermanentDelete enables registering the isolated "permanent_delete"
group (delete_message). The group remains off by default and still requires
server-side AllowDelete and WithGroups.

## Pacote `main`

```go
import "github.com/promovaweb/go-sdk/connectors/composio/discord/mcp/examples/http"
```

Command discord-mcp-http runs a Discord Bot MCP server over Streamable HTTP
with mandatory OAuth 2.1 login using an in-memory store for demonstration.

## Pacote `main`

```go
import "github.com/promovaweb/go-sdk/connectors/composio/discord/mcp/examples/stdio"
```

Command discord-mcp-stdio runs a local Discord Bot MCP server over STDIO
using credentials read from environment variables.

