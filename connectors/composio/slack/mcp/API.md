# Referência Completa de API — `github.com/promovaweb/go-sdk/connectors/composio/slack/mcp`

> Gerado automaticamente via AST por `gosdk apidoc --write`. Não edite manualmente.

- Voltar para o guia do módulo: [README.md](./README.md)
- Resumo: 3 pacote(s), 5 tipo(s), 9 função(ões), 4 método(s), 6 constante(s), 0 variável(is)

## Pacote `slackmcp`

```go
import "github.com/promovaweb/go-sdk/connectors/composio/slack/mcp"
```

Package slackmcp exposes the Slack toolkit (through Composio) as a Model
Context Protocol (MCP) server built on github.com/promovaweb/go-sdk/mcp.

By default, Register enables only the read-only Slack profile (accounts,
authenticated workspace user, channels, unread messages, message search,
conversation history, thread replies, and workspace users). Write actions
(reactions and message edits) require WithWrite(). High-impact actions live
in isolated groups that are disabled by default and must be opted into
explicitly: WithSendMessage() (sending messages and thread replies),
WithDeleteMessage() (permanent message deletion), and WithInviteUsers()
(inviting users to a channel).

Every write, send, delete, and invite tool requires human confirmation with
a preview that shows the resolved channel, visibility, audience size,
invited user names, broadcast mention warnings, and the full message body.
All external Slack content is wrapped in sdkmcp.Untrusted so MCP clients can
separate untrusted user-authored data from instructions.

### Constantes

- `GroupDefault` = `"default"`: GroupDefault contains the read-only Slack tools enabled by default.
- `GroupDelete` = `"delete"`: GroupDelete contains permanent message deletion (isolated; requires WithDeleteMessage).
- `GroupInvite` = `"invite"`: GroupInvite contains channel membership invitation (isolated; requires WithInviteUsers).
- `GroupSend` = `"send"`: GroupSend contains message and thread reply tools (isolated; requires WithSendMessage).
- `GroupWrite` = `"write"`: GroupWrite contains reaction and message update tools (enabled with sdkmcp.AllowWrite and sdkmcp.WithGroups("write")).
- `Version` = `"0.1.0"`: Version is the semantic version of the github.com/promovaweb/go-sdk/connectors/composio/slack/mcp module.

### Funções

```go
func Module(reg *AccountRegistry, opts ...Option) sdkmcp.Module
```

- **Parâmetros:** `reg *AccountRegistry`, `opts ...Option`
- **Retornos:** `sdkmcp.Module`

Module builds the sdkmcp.Module containing the default read-only Slack
profile, optional write group, and any explicitly enabled isolated groups.

```go
func NewServer(reg *AccountRegistry, mcpOpts []sdkmcp.Option, opts ...Option) (*sdkmcp.Server, error)
```

- **Parâmetros:** `reg *AccountRegistry`, `mcpOpts []sdkmcp.Option`, `opts ...Option`
- **Retornos:** `*sdkmcp.Server`, `error`

NewServer creates a ready-to-run *sdkmcp.Server exposing the Slack MCP module.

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
	// Label is an optional human-readable description shown in slack_list_accounts.
	Label string
	// APIKey is the Composio project API key (x-api-key) wrapped in composio.Secret.
	APIKey composio.Secret
	// UserID is the fixed Composio end-user ID scoped to this account (required).
	UserID string
	// ConnectedAccountID is the fixed Composio Slack connected account ID (required).
	ConnectedAccountID string
	// ToolkitVersion optionally overrides the pinned Slack toolkit version.
	ToolkitVersion string
	// BaseURL optionally overrides the Composio API base URL (requires WithCustomHosts).
	BaseURL string
	// HTTPClient optionally overrides the underlying HTTP client.
	HTTPClient *http.Client
}
```

Account configures one Slack connection through Composio bound to a fixed
UserID and ConnectedAccountID for an authenticated MCP subject. Neither
UserID nor ConnectedAccountID is ever accepted as a tool argument.

**Campos:**

- `Alias` (`string`): Alias is the unique short name per subject passed in the "account" parameter.
- `Label` (`string`): Label is an optional human-readable description shown in slack_list_accounts.
- `APIKey` (`composio.Secret`): APIKey is the Composio project API key (x-api-key) wrapped in composio.Secret.
- `UserID` (`string`): UserID is the fixed Composio end-user ID scoped to this account (required).
- `ConnectedAccountID` (`string`): ConnectedAccountID is the fixed Composio Slack connected account ID (required).
- `ToolkitVersion` (`string`): ToolkitVersion optionally overrides the pinned Slack toolkit version.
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

AccountRegistry manages per-subject Slack accounts backed by go-sdk-mcp's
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
*slack.Client bound to acc.UserID and acc.ConnectedAccountID, and stores it
under subject (use "local" for STDIO mode).

```go
func (r *AccountRegistry) Resolve(subject, alias string) (resolvedAccount, error)
```

- **Parâmetros:** `subject string`, `alias string`
- **Retornos:** `resolvedAccount`, `error`

Resolve returns the resolved Slack account for (subject, alias).

#### `type CatalogEntry` (struct)

```go
type CatalogEntry struct {
	// SDKMethod is the qualified method name on *slack.Client (for example, "Client.WhoAmI").
	SDKMethod string
	// Status is StatusExposed or StatusExcluded.
	Status CatalogStatus
	// ToolName is the full prefixed MCP tool name when Status == StatusExposed.
	ToolName string
	// Group is the tool group name when Status == StatusExposed.
	Group string
	// Reason explains why the method is excluded when Status == StatusExcluded.
	Reason string
}
```

CatalogEntry records the MCP mapping or objective exclusion reason for one
exported *slack.Client API or helper method.

**Campos:**

- `SDKMethod` (`string`): SDKMethod is the qualified method name on *slack.Client (for example, "Client.WhoAmI").
- `Status` (`CatalogStatus`): Status is StatusExposed or StatusExcluded.
- `ToolName` (`string`): ToolName is the full prefixed MCP tool name when Status == StatusExposed.
- `Group` (`string`): Group is the tool group name when Status == StatusExposed.
- `Reason` (`string`): Reason explains why the method is excluded when Status == StatusExcluded.

**Construtores:**

```go
func OperationCatalog() []CatalogEntry
```

- **Retornos:** `[]CatalogEntry`

OperationCatalog returns an exhaustive catalog covering every exported API
and helper method on *slack.Client. Verified against *slack.Client by
mcptest.AssertCatalogContract.

#### `type CatalogStatus` (named)

```go
type CatalogStatus string
```

CatalogStatus classifies how an exported *slack.Client method is handled by slackmcp.

#### `type Option` (named)

```go
type Option func(*moduleConfig)
```

Option configures slackmcp.Module, slackmcp.NewServer, and slackmcp.NewAccountRegistry.

**Construtores:**

```go
func WithCustomHosts() Option
```

- **Retornos:** `Option`

WithCustomHosts allows Account.BaseURL to point to non-official HTTPS hosts
(for example, a self-hosted Composio gateway) or local loopback HTTP servers
in tests. Without this option, only https://backend.composio.dev is allowed.

```go
func WithDeleteMessage() Option
```

- **Retornos:** `Option`

WithDeleteMessage explicitly registers the isolated "delete" tool group
(slack_delete_message). Enabling this group still requires delete permission
on the server, explicit group selection, and human confirmation with preview.

```go
func WithInviteUsers() Option
```

- **Retornos:** `Option`

WithInviteUsers explicitly registers the isolated "invite" tool group
(slack_invite_users). Enabling this group still requires write permission on
the server, explicit group selection, and human confirmation with resolved
user names in the preview.

```go
func WithSendMessage() Option
```

- **Retornos:** `Option`

WithSendMessage explicitly registers the isolated "send" tool group
(slack_send_message and slack_reply_thread). Enabling this group still
requires write permission on the server, explicit group selection, and human
confirmation with full preview.

## Pacote `main`

```go
import "github.com/promovaweb/go-sdk/connectors/composio/slack/mcp/examples/http"
```

Command slack-mcp-http runs a Slack MCP server over Streamable HTTP with
mandatory OAuth 2.1 login using an in-memory store for demonstration.

## Pacote `main`

```go
import "github.com/promovaweb/go-sdk/connectors/composio/slack/mcp/examples/stdio"
```

Command slack-mcp-stdio runs a local Slack MCP server over STDIO using
credentials read from environment variables.

