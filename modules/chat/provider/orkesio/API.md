# Referência Completa de API — `github.com/promovaweb/go-sdk/modules/chat/provider/orkesio`

> Gerado automaticamente via AST por `gosdk apidoc --write`. Não edite manualmente.

- Voltar para o guia do módulo: [README.md](./README.md)
- Resumo: 1 pacote(s), 10 tipo(s), 12 função(ões), 12 método(s), 1 constante(s), 5 variável(is)

## Pacote `orkesiochat`

```go
import "github.com/promovaweb/go-sdk/modules/chat/provider/orkesio"
```

Package orkesiochat provides the official Orkesio channel provider,
idempotent inbox syncer, webhook handler, and real-time SSE bridge for
github.com/promovaweb/go-sdk/modules/chat.

All HTTP operations target the Orkesio API (*.orkesio.dev) using inbox
authentication headers ("token" and "inboxid") via connectors/orkesio.

### Constantes

- `ProviderName` = `"orkesio"`: ProviderName is the canonical identifier returned by Provider.Name.

### Variáveis e Erros

- `ErrInvalidWebhook`: Sentinel errors returned by orkesiochat.
- `ErrNilClient`: Sentinel errors returned by orkesiochat.
- `ErrNilService`: Sentinel errors returned by orkesiochat.
- `ErrUnauthorized`: Sentinel errors returned by orkesiochat.
- `ErrUnsupportedMedia`: Sentinel errors returned by orkesiochat.

### Funções

```go
func WebhookHandler(svc *chat.Service, inboxID string, opts ...WebhookOption) http.Handler
```

- **Parâmetros:** `svc *chat.Service`, `inboxID string`, `opts ...WebhookOption`
- **Retornos:** `http.Handler`

WebhookHandler returns an http.Handler that receives POST JSON webhook
events from Orkesio, validates the secret (when configured) and tenant
context (fail-closed), normalizes the event, and injects it into chat.Service.

### Tipos

#### `type NormalizedEvent` (struct)

```go
type NormalizedEvent struct {
	EventID                string
	RawType                orkesio.EventType
	Kind                   NormalizedEventKind
	InboxExternalID        string
	ConversationExternalID string
	Participant            *chat.Participant
	Message                *chat.RemoteMessage
	StatusUpdates          []StatusUpdate
	Presence               *chat.PresenceState
	Timestamp              time.Time
}
```

NormalizedEvent is the channel-agnostic representation of an Orkesio
webhook or SSE event ready to be applied to a chat.Service.

**Campos:**

- `EventID` (`string`)
- `RawType` (`orkesio.EventType`)
- `Kind` (`NormalizedEventKind`)
- `InboxExternalID` (`string`)
- `ConversationExternalID` (`string`)
- `Participant` (`*chat.Participant`)
- `Message` (`*chat.RemoteMessage`)
- `StatusUpdates` (`[]StatusUpdate`)
- `Presence` (`*chat.PresenceState`)
- `Timestamp` (`time.Time`)

**Construtores:**

```go
func NormalizeWebhookEvent(payload []byte) (NormalizedEvent, error)
```

- **Parâmetros:** `payload []byte`
- **Retornos:** `NormalizedEvent`, `error`

NormalizeWebhookEvent parses and normalizes an Orkesio webhook or SSE JSON
event envelope into a NormalizedEvent.

#### `type NormalizedEventKind` (named)

```go
type NormalizedEventKind string
```

NormalizedEventKind classifies a normalized Orkesio webhook or SSE event.

#### `type Provider` (struct)

```go
type Provider struct {
	client        *orkesio.Client
	channel       chat.ChannelKind
	redactSecrets []string
}
```

Provider implements chat.Provider backed by an *orkesio.Client.

**Construtores:**

```go
func NewProvider(client *orkesio.Client, opts ...ProviderOption) (*Provider, error)
```

- **Parâmetros:** `client *orkesio.Client`, `opts ...ProviderOption`
- **Retornos:** `*Provider`, `error`

NewProvider creates a new Orkesio chat.Provider.

**Métodos:**

```go
func (p *Provider) Channel() chat.ChannelKind
```

- **Retornos:** `chat.ChannelKind`

Channel returns the configured chat.ChannelKind (defaults to chat.ChannelWhatsApp).

```go
func (p *Provider) Client() *orkesio.Client
```

- **Retornos:** `*orkesio.Client`

Client returns the underlying *orkesio.Client.

```go
func (p *Provider) MarkRead(ctx context.Context, inboxExternalID, conversationExternalID, messageExternalID string) error
```

- **Parâmetros:** `ctx context.Context`, `inboxExternalID string`, `conversationExternalID string`, `messageExternalID string`
- **Retornos:** `error`

MarkRead marks a message as read on Orkesio.

```go
func (p *Provider) Name() string
```

- **Retornos:** `string`

Name returns "orkesio".

```go
func (p *Provider) SendMedia(ctx context.Context, req chat.SendMediaRequest) (chat.SendResult, error)
```

- **Parâmetros:** `ctx context.Context`, `req chat.SendMediaRequest`
- **Retornos:** `chat.SendResult`, `error`

SendMedia dispatches an image, audio, video, or document message through
the Orkesio Messages API.

```go
func (p *Provider) SendPresence(ctx context.Context, inboxExternalID, conversationExternalID string, state chat.PresenceState) error
```

- **Parâmetros:** `ctx context.Context`, `inboxExternalID string`, `conversationExternalID string`, `state chat.PresenceState`
- **Retornos:** `error`

SendPresence sends a typing, recording, or paused presence indicator on Orkesio.

```go
func (p *Provider) SendText(ctx context.Context, req chat.SendTextRequest) (chat.SendResult, error)
```

- **Parâmetros:** `ctx context.Context`, `req chat.SendTextRequest`
- **Retornos:** `chat.SendResult`, `error`

SendText dispatches a text message through the Orkesio Messages API.

```go
func (p *Provider) SyncContacts(ctx context.Context, inboxExternalID string) ([]chat.RemoteContact, error)
```

- **Parâmetros:** `ctx context.Context`, `inboxExternalID string`
- **Retornos:** `[]chat.RemoteContact`, `error`

SyncContacts fetches address-book contacts from Orkesio.

```go
func (p *Provider) SyncConversations(ctx context.Context, inboxExternalID string, since *time.Time) ([]chat.RemoteConversation, error)
```

- **Parâmetros:** `ctx context.Context`, `inboxExternalID string`, `since *time.Time`
- **Retornos:** `[]chat.RemoteConversation`, `error`

SyncConversations fetches conversations from Orkesio, optionally filtering
to those updated at or after since.

```go
func (p *Provider) SyncMessages(ctx context.Context, inboxExternalID, conversationExternalID string, since *time.Time) ([]chat.RemoteMessage, error)
```

- **Parâmetros:** `ctx context.Context`, `inboxExternalID string`, `conversationExternalID string`, `since *time.Time`
- **Retornos:** `[]chat.RemoteMessage`, `error`

SyncMessages fetches messages for a conversation from Orkesio, optionally
filtering to messages sent after since.

#### `type ProviderOption` (named)

```go
type ProviderOption func(*Provider) error
```

ProviderOption configures a Provider created with NewProvider.

**Construtores:**

```go
func WithChannel(ch chat.ChannelKind) ProviderOption
```

- **Parâmetros:** `ch chat.ChannelKind`
- **Retornos:** `ProviderOption`

WithChannel configures the chat.ChannelKind served by the Provider.
Defaults to chat.ChannelWhatsApp; can be set to chat.ChannelInstagram when
the Instagram channel on Orkesio is active.

```go
func WithRedactSecrets(secrets ...string) ProviderOption
```

- **Parâmetros:** `secrets ...string`
- **Retornos:** `ProviderOption`

WithRedactSecrets registers additional secret strings to be redacted from
any error messages returned by the Provider.

#### `type SSEBridge` (struct)

```go
type SSEBridge struct {
	service          *chat.Service
	client           *orkesio.Client
	inboxID          string
	inboxExternalID  string
	streamOpts       orkesio.StreamOptions
	customStreamOpts bool
	onError          func(error)
}
```

SSEBridge subscribes to the Orkesio Server-Sent Events stream (GET /events)
and injects incoming events into a chat.Service in real time.

**Construtores:**

```go
func NewSSEBridge(svc *chat.Service, client *orkesio.Client, inboxID string, opts ...SSEBridgeOption) (*SSEBridge, error)
```

- **Parâmetros:** `svc *chat.Service`, `client *orkesio.Client`, `inboxID string`, `opts ...SSEBridgeOption`
- **Retornos:** `*SSEBridge`, `error`

NewSSEBridge creates a new SSEBridge connecting Orkesio GET /events to svc.

**Métodos:**

```go
func (b *SSEBridge) Run(ctx context.Context) error
```

- **Parâmetros:** `ctx context.Context`
- **Retornos:** `error`

Run opens the Orkesio SSE stream and dispatches events into chat.Service
until ctx is canceled. It requires a valid tenant in ctx (fail-closed).

#### `type SSEBridgeOption` (named)

```go
type SSEBridgeOption func(*SSEBridge)
```

SSEBridgeOption configures an SSEBridge created with NewSSEBridge.

**Construtores:**

```go
func WithSSEErrorHandler(fn func(error)) SSEBridgeOption
```

- **Parâmetros:** `fn func(error)`
- **Retornos:** `SSEBridgeOption`

WithSSEErrorHandler registers a callback invoked on non-fatal stream or
event-processing errors.

```go
func WithSSEInboxExternalID(externalID string) SSEBridgeOption
```

- **Parâmetros:** `externalID string`
- **Retornos:** `SSEBridgeOption`

WithSSEInboxExternalID binds the SSE stream to a specific Orkesio inbox ID
(sent in the "inboxid" header) when different from the client default.

```go
func WithSSEStreamOptions(opts orkesio.StreamOptions) SSEBridgeOption
```

- **Parâmetros:** `opts orkesio.StreamOptions`
- **Retornos:** `SSEBridgeOption`

WithSSEStreamOptions overrides the orkesio.StreamOptions passed to
client.Events.Stream.

#### `type StatusUpdate` (struct)

```go
type StatusUpdate struct {
	MessageExternalID string
	Status            chat.MessageStatus
}
```

StatusUpdate represents a single message delivery status transition.

**Campos:**

- `MessageExternalID` (`string`)
- `Status` (`chat.MessageStatus`)

#### `type SyncReport` (struct)

```go
type SyncReport struct {
	ContactsSynced      int
	ConversationsSynced int
	MessagesSynced      int
	Errors              []string
}
```

SyncReport summarizes the result of an inbox synchronization run.

**Campos:**

- `ContactsSynced` (`int`)
- `ConversationsSynced` (`int`)
- `MessagesSynced` (`int`)
- `Errors` (`[]string`)

#### `type Syncer` (struct)

```go
type Syncer struct {
	service  *chat.Service
	provider *Provider
}
```

Syncer performs initial and incremental idempotent synchronization from
Orkesio into a chat.Service.

**Construtores:**

```go
func NewSyncer(svc *chat.Service, provider *Provider) *Syncer
```

- **Parâmetros:** `svc *chat.Service`, `provider *Provider`
- **Retornos:** `*Syncer`

NewSyncer creates a new Syncer coordinating chat.Service and an Orkesio Provider.

**Métodos:**

```go
func (s *Syncer) SyncInbox(ctx context.Context, inboxID string, since *time.Time) (SyncReport, error)
```

- **Parâmetros:** `ctx context.Context`, `inboxID string`, `since *time.Time`
- **Retornos:** `SyncReport`, `error`

SyncInbox synchronizes contacts, conversations, and messages for inboxID
from Orkesio into the chat.Service in an idempotent, tenant-isolated manner.
When since is non-nil, only conversations and messages at or after since
are fetched.

#### `type WebhookOption` (named)

```go
type WebhookOption func(*webhookConfig)
```

WebhookOption configures WebhookHandler.

**Construtores:**

```go
func WithTenantResolver(fn tenant.Extractor) WebhookOption
```

- **Parâmetros:** `fn tenant.Extractor`
- **Retornos:** `WebhookOption`

WithTenantResolver configures a fail-closed tenant extractor for incoming
webhook HTTP requests.

```go
func WithWebhookSecret(secret string) WebhookOption
```

- **Parâmetros:** `secret string`
- **Retornos:** `WebhookOption`

WithWebhookSecret configures secret validation on incoming webhook requests.
When the Standard Webhooks signature header ("Webhook-Signature") is present,
it validates the HMAC-SHA256 signature via orkesio.VerifyWebhook; otherwise
it performs a constant-time comparison against X-Webhook-Secret,
X-Orkesio-Token, or Authorization Bearer headers.

