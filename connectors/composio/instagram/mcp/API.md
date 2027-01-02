# Referência Completa de API — `github.com/promovaweb/go-sdk/connectors/composio/instagram/mcp`

> Gerado automaticamente via AST por `gosdk apidoc --write`. Não edite manualmente.

- Voltar para o guia do módulo: [README.md](./README.md)
- Resumo: 3 pacote(s), 5 tipo(s), 10 função(ões), 4 método(s), 4 constante(s), 0 variável(is)

## Pacote `instagrammcp`

```go
import "github.com/promovaweb/go-sdk/connectors/composio/instagram/mcp"
```

Package instagrammcp exposes an MCP server for Instagram via Composio built on
github.com/promovaweb/go-sdk/mcp.

The default profile is strictly read-only and answers day-to-day Instagram
questions (profile and publishing quota, recent posts, post and account
insights, unanswered comments, and comment replies). All user-generated text
from Instagram is wrapped in sdkmcp.Untrusted to reduce prompt injection risk.

Comment visibility moderation lives in the optional "write" group. Public
publishing (photo, reel/story video, carousel) is isolated behind WithPublish
and enforces a server-configured media URL host allowlist via
WithAllowedMediaHosts. Public comment replies are isolated behind
WithCommentReply, and permanent comment deletion is isolated behind
WithPermanentDelete.

### Constantes

- `GroupCommentReply` = `"comment_reply"`: GroupCommentReply is the isolated group for public comment replies.
- `GroupPermanentDelete` = `"permanent_delete"`: GroupPermanentDelete is the isolated group for permanent comment deletion.
- `GroupPublish` = `"publish"`: GroupPublish is the isolated group for publishing photos, reels/stories,
- `GroupWrite` = `"write"`: GroupWrite enables non-publishing comment visibility moderation (hide/unhide).

### Funções

```go
func Module(reg *AccountRegistry, opts ...Option) sdkmcp.Module
```

- **Parâmetros:** `reg *AccountRegistry`, `opts ...Option`
- **Retornos:** `sdkmcp.Module`

Module builds the sdkmcp.Module containing the default read-only Instagram
profile, optional comment moderation group, and explicitly enabled isolated
groups.

```go
func NewServer(reg *AccountRegistry, mcpOpts []sdkmcp.Option, opts ...Option) (*sdkmcp.Server, error)
```

- **Parâmetros:** `reg *AccountRegistry`, `mcpOpts []sdkmcp.Option`, `opts ...Option`
- **Retornos:** `*sdkmcp.Server`, `error`

NewServer creates a ready-to-run *sdkmcp.Server exposing the Instagram MCP module.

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
	// Label is an optional human-readable description shown in instagram_list_accounts.
	Label string
	// APIKey is the Composio project API key wrapped in composio.Secret.
	APIKey composio.Secret
	// UserID is the fixed Composio end-user ID scoped to this account (required).
	UserID string
	// ConnectedAccountID is the fixed Composio Instagram connected account ID (required).
	ConnectedAccountID string
	// ToolkitVersion optionally overrides the pinned Instagram toolkit version.
	ToolkitVersion string
	// BaseURL optionally overrides the Composio API base URL (requires WithCustomHosts).
	BaseURL string
	// HTTPClient optionally overrides the underlying HTTP client.
	HTTPClient *http.Client
}
```

Account configures one Instagram connection through Composio bound to a fixed
UserID and ConnectedAccountID for an authenticated MCP subject. Neither
UserID nor ConnectedAccountID is ever accepted as a tool argument.

**Campos:**

- `Alias` (`string`): Alias is the unique short name per subject passed in the "account" parameter.
- `Label` (`string`): Label is an optional human-readable description shown in instagram_list_accounts.
- `APIKey` (`composio.Secret`): APIKey is the Composio project API key wrapped in composio.Secret.
- `UserID` (`string`): UserID is the fixed Composio end-user ID scoped to this account (required).
- `ConnectedAccountID` (`string`): ConnectedAccountID is the fixed Composio Instagram connected account ID (required).
- `ToolkitVersion` (`string`): ToolkitVersion optionally overrides the pinned Instagram toolkit version.
- `BaseURL` (`string`): BaseURL optionally overrides the Composio API base URL (requires WithCustomHosts).
- `HTTPClient` (`*http.Client`): HTTPClient optionally overrides the underlying HTTP client.

#### `type AccountRegistry` (struct)

```go
type AccountRegistry struct {
	// inner documents AccountRegistry.inner in the Instagram MCP module.
	inner *accounts.Registry[accountConfig, boundClient]
	// allowCustomHosts documents AccountRegistry.allowCustomHosts in the Instagram MCP module.
	allowCustomHosts bool

	// mu documents AccountRegistry.mu in the Instagram MCP module.
	mu sync.RWMutex
	// allowedMediaHosts documents AccountRegistry.allowedMediaHosts in the Instagram MCP module.
	allowedMediaHosts map[string]struct{}
}
```

AccountRegistry manages per-subject Instagram accounts backed by go-sdk-mcp's
generic accounts.Registry, plus the server-configured media host allowlist.

**Construtores:**

```go
func NewAccountRegistry(opts ...Option) *AccountRegistry
```

- **Parâmetros:** `opts ...Option`
- **Retornos:** `*AccountRegistry`

NewAccountRegistry creates an empty per-subject Instagram AccountRegistry.
By default only https://backend.composio.dev is allowed; pass
WithCustomHosts() to allow custom HTTPS or local loopback URLs.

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

Register validates acc and stores it under subject (use "local" for STDIO).

```go
func (r *AccountRegistry) Resolve(subject, alias string) (resolvedAccount, error)
```

- **Parâmetros:** `subject string`, `alias string`
- **Retornos:** `resolvedAccount`, `error`

Resolve returns the resolved Instagram account for (subject, alias).

#### `type CatalogEntry` (struct)

```go
type CatalogEntry struct {
	// SDKMethod documents CatalogEntry.SDKMethod in the Instagram MCP module.
	SDKMethod string
	// Status documents CatalogEntry.Status in the Instagram MCP module.
	Status OperationStatus
	// ToolName documents CatalogEntry.ToolName in the Instagram MCP module.
	ToolName string
	// Reason documents CatalogEntry.Reason in the Instagram MCP module.
	Reason string
}
```

CatalogEntry documents the MCP exposure decision for one exported method on
*instagram.Client.

**Campos:**

- `SDKMethod` (`string`): SDKMethod documents CatalogEntry.SDKMethod in the Instagram MCP module.
- `Status` (`OperationStatus`): Status documents CatalogEntry.Status in the Instagram MCP module.
- `ToolName` (`string`): ToolName documents CatalogEntry.ToolName in the Instagram MCP module.
- `Reason` (`string`): Reason documents CatalogEntry.Reason in the Instagram MCP module.

**Construtores:**

```go
func OperationCatalog() []CatalogEntry
```

- **Retornos:** `[]CatalogEntry`

OperationCatalog classifies every exported context.Context method on
*instagram.Client as exposed or excluded with an explicit reason.

#### `type OperationStatus` (named)

```go
type OperationStatus string
```

OperationStatus classifies whether an SDK method is exposed by this MCP
module or deliberately excluded.

#### `type Option` (named)

```go
type Option func(*moduleConfig)
```

Option customizes the Instagram MCP module, server, or AccountRegistry.

**Construtores:**

```go
func WithAllowedMediaHosts(hosts ...string) Option
```

- **Parâmetros:** `hosts ...string`
- **Retornos:** `Option`

WithAllowedMediaHosts registers HTTPS hostnames (for example,
"cdn.example.com") from which media URLs may be published by Instagram
publishing tools. Publishing tools reject all media URLs unless the host is
explicitly listed here.

```go
func WithCommentReply() Option
```

- **Retornos:** `Option`

WithCommentReply enables the isolated "comment_reply" group (public replies
to comments). Remains disabled by default even under sdkmcp.WithAllGroups().

```go
func WithCustomHosts() Option
```

- **Retornos:** `Option`

WithCustomHosts allows accounts registered with non-official HTTPS BaseURLs
(and loopback HTTP for automated tests).

```go
func WithPermanentDelete() Option
```

- **Retornos:** `Option`

WithPermanentDelete enables the isolated "permanent_delete" group (permanent
comment deletion). Remains disabled by default even under sdkmcp.WithAllGroups().

```go
func WithPublish() Option
```

- **Retornos:** `Option`

WithPublish enables the isolated "publish" group (photos, reels/stories, and
carousels). Remains disabled by default even under sdkmcp.WithAllGroups().

## Pacote `main`

```go
import "github.com/promovaweb/go-sdk/connectors/composio/instagram/mcp/examples/http"
```

Command http runs the Instagram MCP server over Streamable HTTP with embedded
OAuth 2.1 login and per-user Composio Instagram account isolation.

## Pacote `main`

```go
import "github.com/promovaweb/go-sdk/connectors/composio/instagram/mcp/examples/stdio"
```

Command stdio runs the Instagram MCP server over STDIO using Composio
credentials loaded from environment variables.

