# Referência Completa de API — `github.com/promovaweb/go-sdk/connectors/orkesio/mcp`

> Gerado automaticamente via AST por `gosdk apidoc --write`. Não edite manualmente.

- Voltar para o guia do módulo: [README.md](./README.md)
- Resumo: 3 pacote(s), 5 tipo(s), 9 função(ões), 3 método(s), 0 constante(s), 0 variável(is)

## Pacote `orkesiomcp`

```go
import "github.com/promovaweb/go-sdk/connectors/orkesio/mcp"
```

Package orkesiomcp exposes the Orkesio WhatsApp API as safe-by-default MCP
tools built on github.com/promovaweb/go-sdk/mcp.

It starts read-only with a lean attendance profile, isolates multiple
WhatsApp accounts per authenticated user, marks all external contact content
as untrusted_content, strips secrets from outputs and errors, and requires
explicit confirmation before sending messages or running dangerous actions.

### Funções

```go
func Module(accounts *AccountRegistry, opts ...Option) sdkmcp.Module
```

- **Parâmetros:** `accounts *AccountRegistry`, `opts ...Option`
- **Retornos:** `sdkmcp.Module`

Module builds the sdkmcp.Module containing the default attendance tools and
all optional Orkesio tool groups.

```go
func NewServer(accounts *AccountRegistry, mcpOpts []sdkmcp.Option, opts ...Option) (*sdkmcp.Server, error)
```

- **Parâmetros:** `accounts *AccountRegistry`, `mcpOpts []sdkmcp.Option`, `opts ...Option`
- **Retornos:** `*sdkmcp.Server`, `error`

NewServer creates a ready-to-run *sdkmcp.Server exposing the Orkesio MCP module.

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
	// Label is an optional human-readable description shown in list_accounts.
	Label string
	// Client is the Orkesio SDK client configured for this inbox.
	Client *orkesio.Client
}
```

Account binds a human-friendly alias (such as "comercial" or "suporte") to an
already-configured Orkesio SDK client owned by one user subject.

**Campos:**

- `Alias` (`string`): Alias is the short unique name passed in the tool's "account" parameter.
- `Label` (`string`): Label is an optional human-readable description shown in list_accounts.
- `Client` (`*orkesio.Client`): Client is the Orkesio SDK client configured for this inbox.

#### `type AccountRegistry` (struct)

```go
type AccountRegistry struct {
	// mu guards bySubject.
	mu sync.RWMutex
	// bySubject maps Identity.Subject -> normalized alias -> Account.
	bySubject map[string]map[string]Account
}
```

AccountRegistry stores per-user Orkesio accounts in memory so each
authenticated user sees and accesses only their own WhatsApp inboxes.

**Construtores:**

```go
func NewAccountRegistry() *AccountRegistry
```

- **Retornos:** `*AccountRegistry`

NewAccountRegistry creates an empty per-user AccountRegistry.

**Métodos:**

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

Register adds or replaces an Orkesio account owned by subject (use "local"
for STDIO mode). Alias and Client must be non-empty.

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
	// Label is the human-readable description of this inbox.
	Label string `json:"label,omitempty"`
}
```

AccountSummary is the secret-free account metadata returned by list_accounts.

**Campos:**

- `Alias` (`string`) — tag ``json:"alias"``: Alias is the short name to pass in the "account" argument of other tools.
- `Label` (`string`) — tag ``json:"label,omitempty"``: Label is the human-readable description of this inbox.

#### `type CatalogEntry` (struct)

```go
type CatalogEntry struct {
	// Service is the *orkesio.Client field name (e.g., "Chats", "Messages").
	Service string
	// Method is the exported SDK method name (e.g., "List", "Send").
	Method string
	// Group is the MCP tool group name when exposed, or empty when excluded.
	Group string
	// Tool is the full MCP tool name (e.g., "orkesio_list_chats") when exposed,
	// or empty when excluded.
	Tool string
	// ExcludedReason explains why the operation is intentionally omitted from MCP.
	ExcludedReason string
}
```

CatalogEntry maps one Orkesio SDK service operation to either an implemented
MCP tool (and its group) or an explicit exclusion reason. A reflection and
routing test enforces that every exported operation across all 25 services of
*orkesio.Client appears here and that every non-excluded entry resolves to a
real tool hitting its expected HTTP method and route.

**Campos:**

- `Service` (`string`): Service is the *orkesio.Client field name (e.g., "Chats", "Messages").
- `Method` (`string`): Method is the exported SDK method name (e.g., "List", "Send").
- `Group` (`string`): Group is the MCP tool group name when exposed, or empty when excluded.
- `Tool` (`string`): Tool is the full MCP tool name (e.g., "orkesio_list_chats") when exposed,
- `ExcludedReason` (`string`): ExcludedReason explains why the operation is intentionally omitted from MCP.

**Construtores:**

```go
func OperationCatalog() []CatalogEntry
```

- **Retornos:** `[]CatalogEntry`

OperationCatalog returns the complete mapping of all 156 Orkesio SDK
operations (133 implemented across MCP tools + 23 excluded with security or
protocol justification).

#### `type Option` (named)

```go
type Option func(*moduleConfig)
```

Option customizes the Orkesio MCP module built by Module or NewServer.

**Construtores:**

```go
func WithCheckNumbersHourlyLimit(limit int) Option
```

- **Parâmetros:** `limit int`
- **Retornos:** `Option`

WithCheckNumbersHourlyLimit overrides the per-(user, account) hourly rate limit
on orkesio_check_numbers (default 60/hour).

```go
func WithClock(now func() time.Time) Option
```

- **Parâmetros:** `now func() time.Time`
- **Retornos:** `Option`

WithClock overrides the UTC clock used for waiting-time calculations and rate limiting.

```go
func WithSkipConfirmForExistingChatReplies() Option
```

- **Retornos:** `Option`

WithSkipConfirmForExistingChatReplies allows unconfirmed replies ONLY to
existing conversations via orkesio_reply_chat (requiring an explicit chat_id).
Sending to new phone numbers via orkesio_send_message ALWAYS requires confirmation.

```go
func WithWebhookHosts(hosts ...string) Option
```

- **Parâmetros:** `hosts ...string`
- **Retornos:** `Option`

WithWebhookHosts configures the exact allowlist of public HTTPS hostnames
accepted by destination-URL tools (create_webhook, update_webhook, and
update_chatwoot). Without this option, setting a webhook or integration
destination URL is refused.

## Pacote `main`

```go
import "github.com/promovaweb/go-sdk/connectors/orkesio/mcp/examples/http"
```

Command http runs an Orkesio MCP server over Streamable HTTP with embedded
OAuth 2.1 login and per-user WhatsApp account isolation.

Configure the environment before running:

	MCP_LISTEN_ADDR=127.0.0.1:8080          # optional
	MCP_PUBLIC_URL=http://127.0.0.1:8080    # optional, HTTPS required in production
	MCP_ADMIN_USER=operator                 # required, username for the login form
	MCP_ADMIN_PASS=<secret>                 # required, password for the login form
	ORKESIO_BASE_URL=https://example.orkesio.dev
	ORKESIO_TOKEN=<inbox-token>
	ORKESIO_INBOX_ID=<inbox-id>
	ORKESIO_ALLOW_WRITE=true                # optional, enables orkesio_send_message

## Pacote `main`

```go
import "github.com/promovaweb/go-sdk/connectors/orkesio/mcp/examples/stdio"
```

Command stdio runs a local Orkesio MCP server over standard input/output.

Configure the environment before running:

	ORKESIO_BASE_URL=https://example.orkesio.dev
	ORKESIO_TOKEN=<inbox-token>
	ORKESIO_INBOX_ID=<inbox-id>
	ORKESIO_ACCOUNT_ALIAS=comercial         # optional, defaults to "comercial"
	ORKESIO_ALLOW_WRITE=true                # optional, enables orkesio_send_message

