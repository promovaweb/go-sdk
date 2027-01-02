# Referência Completa de API — `github.com/promovaweb/go-sdk/modules/chat`

> Gerado automaticamente via AST por `gosdk apidoc --write`. Não edite manualmente.

- Voltar para o guia do módulo: [README.md](./README.md)
- Resumo: 1 pacote(s), 52 tipo(s), 18 função(ões), 139 método(s), 11 constante(s), 10 variável(is)

## Pacote `chat`

```go
import "github.com/promovaweb/go-sdk/modules/chat"
```

Package chat implements a headless, multi-tenant omnichannel chat and
customer-support engine (WhatsApp, Instagram, Web, and custom channels).

The SDK manages inboxes, conversations, messages, internal notes, contact
synchronization hooks, real-time Server-Sent Events (via runtime/events),
and a pluggable Provider contract, leaving UI concerns to the caller.

Every Service operation is fail-closed and requires a valid tenant in the
request context via core/tenant.

### Constantes

- `EventConversationAssigned` = `"chat.conversation.assigned"`: SSE event topics published on runtime/events.Bus.
- `EventConversationUpdated` = `"chat.conversation.updated"`: SSE event topics published on runtime/events.Bus.
- `EventMessageDeleted` = `"chat.message.deleted"`: SSE event topics published on runtime/events.Bus.
- `EventMessageEdited` = `"chat.message.edited"`: SSE event topics published on runtime/events.Bus.
- `EventMessageReceived` = `"chat.message.received"`: SSE event topics published on runtime/events.Bus.
- `EventMessageSent` = `"chat.message.sent"`: SSE event topics published on runtime/events.Bus.
- `EventMessageStatus` = `"chat.message.status"`: SSE event topics published on runtime/events.Bus.
- `EventPresenceChanged` = `"chat.presence.changed"`: SSE event topics published on runtime/events.Bus.
- `EventReactionUpdated` = `"chat.reaction.updated"`: SSE event topics published on runtime/events.Bus.
- `EventSLABreached` = `"chat.sla.breached"`: SSE event topics published on runtime/events.Bus.
- `EventSentimentUpdated` = `"chat.sentiment.updated"`: SSE event topics published on runtime/events.Bus.

### Variáveis e Erros

- `ErrAnalyzerNotConfigured`: Sentinel errors returned by the chat module.
- `ErrChannelMismatch`: Sentinel errors returned by the chat module.
- `ErrDuplicateExternalID`: Sentinel errors returned by the chat module.
- `ErrDuplicateShortcut`: Sentinel errors returned by the chat module.
- `ErrInvalidInput`: Sentinel errors returned by the chat module.
- `ErrMessageDeleted`: Sentinel errors returned by the chat module.
- `ErrNilDB`: Sentinel errors returned by the chat module.
- `ErrNotFound`: Sentinel errors returned by the chat module.
- `ErrProviderNotConfigured`: Sentinel errors returned by the chat module.
- `ErrUnsupportedStore`: Sentinel errors returned by the chat module.

### Funções

```go
func Migrations() fs.FS
```

- **Retornos:** `fs.FS`

Migrations returns the embedded SQL migrations filesystem for modules/chat,
compatible with infra/db.Migrator.

```go
func NormalizeHandle(handle string) string
```

- **Parâmetros:** `handle string`
- **Retornos:** `string`

NormalizeHandle normalizes a social handle to lowercase with a leading '@'.

```go
func NormalizePhone(phone string) string
```

- **Parâmetros:** `phone string`
- **Retornos:** `string`

NormalizePhone strips non-digit characters while preserving a leading '+'.

### Tipos

#### `type Analyzer` (interface)

```go
type Analyzer interface {
	AnalyzeSentiment(ctx context.Context, conv Conversation, msgs []Message) (SentimentResult, error)
	Summarize(ctx context.Context, conv Conversation, msgs []Message) (ConversationSummary, error)
}
```

Analyzer is the pluggable AI hook for sentiment analysis and conversation
summarization/compaction. Applications can wire it to modules/ai or offline mocks.

**Métodos da interface:**

- `AnalyzeSentiment` (`func(ctx context.Context, conv Conversation, msgs []Message) (SentimentResult, error)`)
- `Summarize` (`func(ctx context.Context, conv Conversation, msgs []Message) (ConversationSummary, error)`)

#### `type AssigneeKind` (named)

```go
type AssigneeKind string
```

AssigneeKind identifies whether a conversation is handled by a human agent,
an AI agent, or a team queue.

**Métodos:**

```go
func (k AssigneeKind) Valid() bool
```

- **Retornos:** `bool`

Valid reports whether k is a supported AssigneeKind.

#### `type AssignmentRecord` (struct)

```go
type AssignmentRecord struct {
	ID               string       `json:"id"`
	TenantID         string       `json:"tenant_id"`
	ConversationID   string       `json:"conversation_id"`
	FromAssigneeID   string       `json:"from_assignee_id,omitempty"`
	FromAssigneeKind AssigneeKind `json:"from_assignee_kind,omitempty"`
	ToAssigneeID     string       `json:"to_assignee_id"`
	ToAssigneeKind   AssigneeKind `json:"to_assignee_kind"`
	ActorID          string       `json:"actor_id,omitempty"`
	Reason           string       `json:"reason,omitempty"`
	CreatedAt        time.Time    `json:"created_at"`
}
```

AssignmentRecord records a conversation transfer or human<->AI handoff.

**Campos:**

- `ID` (`string`) — tag ``json:"id"``
- `TenantID` (`string`) — tag ``json:"tenant_id"``
- `ConversationID` (`string`) — tag ``json:"conversation_id"``
- `FromAssigneeID` (`string`) — tag ``json:"from_assignee_id,omitempty"``
- `FromAssigneeKind` (`AssigneeKind`) — tag ``json:"from_assignee_kind,omitempty"``
- `ToAssigneeID` (`string`) — tag ``json:"to_assignee_id"``
- `ToAssigneeKind` (`AssigneeKind`) — tag ``json:"to_assignee_kind"``
- `ActorID` (`string`) — tag ``json:"actor_id,omitempty"``
- `Reason` (`string`) — tag ``json:"reason,omitempty"``
- `CreatedAt` (`time.Time`) — tag ``json:"created_at"``

#### `type BusinessHours` (struct)

```go
type BusinessHours struct {
	Location *time.Location `json:"-"`
	Schedule []DaySchedule  `json:"schedule"`
}
```

BusinessHours defines operating hours in a given timezone.

**Campos:**

- `Location` (`*time.Location`) — tag ``json:"-"``
- `Schedule` (`[]DaySchedule`) — tag ``json:"schedule"``

**Métodos:**

```go
func (bh BusinessHours) IsWithinBusinessHours(at time.Time) bool
```

- **Parâmetros:** `at time.Time`
- **Retornos:** `bool`

IsWithinBusinessHours reports whether at falls inside any configured DaySchedule.

#### `type CannedResponse` (struct)

```go
type CannedResponse struct {
	ID        string    `json:"id"`
	TenantID  string    `json:"tenant_id"`
	Shortcut  string    `json:"shortcut"`
	Title     string    `json:"title,omitempty"`
	Body      string    `json:"body"`
	Tags      []string  `json:"tags,omitempty"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}
```

CannedResponse represents a reusable macro triggered by a /shortcut.

**Campos:**

- `ID` (`string`) — tag ``json:"id"``
- `TenantID` (`string`) — tag ``json:"tenant_id"``
- `Shortcut` (`string`) — tag ``json:"shortcut"``
- `Title` (`string`) — tag ``json:"title,omitempty"``
- `Body` (`string`) — tag ``json:"body"``
- `Tags` (`[]string`) — tag ``json:"tags,omitempty"``
- `CreatedAt` (`time.Time`) — tag ``json:"created_at"``
- `UpdatedAt` (`time.Time`) — tag ``json:"updated_at"``

**Métodos:**

```go
func (c CannedResponse) Clone() CannedResponse
```

- **Retornos:** `CannedResponse`

Clone returns a deep copy of CannedResponse.

#### `type ChannelKind` (named)

```go
type ChannelKind string
```

ChannelKind identifies the messaging channel of an inbox or conversation.

**Métodos:**

```go
func (k ChannelKind) Valid() bool
```

- **Retornos:** `bool`

Valid reports whether k is a supported ChannelKind.

#### `type ContactSyncFunc` (named)

```go
type ContactSyncFunc func(ctx context.Context, p Participant) (contactID string, err error)
```

ContactSyncFunc is a pluggable hook invoked during UpsertConversation to link
or upsert a Participant in an external contacts store (such as modules/contacts)
without coupling modules/chat to a concrete contacts implementation.

#### `type Conversation` (struct)

```go
type Conversation struct {
	ID                 string             `json:"id"`
	TenantID           string             `json:"tenant_id"`
	InboxID            string             `json:"inbox_id"`
	Channel            ChannelKind        `json:"channel"`
	ExternalID         string             `json:"external_id"`
	ContactID          string             `json:"contact_id,omitempty"`
	Participant        Participant        `json:"participant"`
	Status             ConversationStatus `json:"status"`
	AssigneeID         string             `json:"assignee_id,omitempty"`
	AssigneeKind       AssigneeKind       `json:"assignee_kind,omitempty"`
	Watchers           []string           `json:"watchers,omitempty"`
	UnreadCount        int                `json:"unread_count"`
	LastMessagePreview string             `json:"last_message_preview,omitempty"`
	LastMessageAt      *time.Time         `json:"last_message_at,omitempty"`
	FirstResponseAt    *time.Time         `json:"first_response_at,omitempty"`
	ResolvedAt         *time.Time         `json:"resolved_at,omitempty"`
	SLABreached        bool               `json:"sla_breached,omitempty"`
	Sentiment          *SentimentResult   `json:"sentiment,omitempty"`
	Tags               []string           `json:"tags,omitempty"`
	Metadata           map[string]string  `json:"metadata,omitempty"`
	CreatedAt          time.Time          `json:"created_at"`
	UpdatedAt          time.Time          `json:"updated_at"`
}
```

Conversation represents a tenant-scoped omnichannel thread.

**Campos:**

- `ID` (`string`) — tag ``json:"id"``
- `TenantID` (`string`) — tag ``json:"tenant_id"``
- `InboxID` (`string`) — tag ``json:"inbox_id"``
- `Channel` (`ChannelKind`) — tag ``json:"channel"``
- `ExternalID` (`string`) — tag ``json:"external_id"``
- `ContactID` (`string`) — tag ``json:"contact_id,omitempty"``
- `Participant` (`Participant`) — tag ``json:"participant"``
- `Status` (`ConversationStatus`) — tag ``json:"status"``
- `AssigneeID` (`string`) — tag ``json:"assignee_id,omitempty"``
- `AssigneeKind` (`AssigneeKind`) — tag ``json:"assignee_kind,omitempty"``
- `Watchers` (`[]string`) — tag ``json:"watchers,omitempty"``
- `UnreadCount` (`int`) — tag ``json:"unread_count"``
- `LastMessagePreview` (`string`) — tag ``json:"last_message_preview,omitempty"``
- `LastMessageAt` (`*time.Time`) — tag ``json:"last_message_at,omitempty"``
- `FirstResponseAt` (`*time.Time`) — tag ``json:"first_response_at,omitempty"``
- `ResolvedAt` (`*time.Time`) — tag ``json:"resolved_at,omitempty"``
- `SLABreached` (`bool`) — tag ``json:"sla_breached,omitempty"``
- `Sentiment` (`*SentimentResult`) — tag ``json:"sentiment,omitempty"``
- `Tags` (`[]string`) — tag ``json:"tags,omitempty"``
- `Metadata` (`map[string]string`) — tag ``json:"metadata,omitempty"``
- `CreatedAt` (`time.Time`) — tag ``json:"created_at"``
- `UpdatedAt` (`time.Time`) — tag ``json:"updated_at"``

**Métodos:**

```go
func (c Conversation) Clone() Conversation
```

- **Retornos:** `Conversation`

Clone returns a deep copy of the conversation.

#### `type ConversationFilter` (struct)

```go
type ConversationFilter struct {
	InboxID    string
	Channel    ChannelKind
	Status     ConversationStatus
	AssigneeID string
	Search     string
	UnreadOnly bool
	Limit      int
	Cursor     string
}
```

ConversationFilter specifies criteria for listing conversations.

**Campos:**

- `InboxID` (`string`)
- `Channel` (`ChannelKind`)
- `Status` (`ConversationStatus`)
- `AssigneeID` (`string`)
- `Search` (`string`)
- `UnreadOnly` (`bool`)
- `Limit` (`int`)
- `Cursor` (`string`)

#### `type ConversationStatus` (named)

```go
type ConversationStatus string
```

ConversationStatus represents the lifecycle state of a conversation.

**Métodos:**

```go
func (s ConversationStatus) Valid() bool
```

- **Retornos:** `bool`

Valid reports whether s is a supported ConversationStatus.

#### `type ConversationSummary` (struct)

```go
type ConversationSummary struct {
	ID             string    `json:"id"`
	TenantID       string    `json:"tenant_id"`
	ConversationID string    `json:"conversation_id"`
	Summary        string    `json:"summary"`
	KeyPoints      []string  `json:"key_points,omitempty"`
	ActionItems    []string  `json:"action_items,omitempty"`
	PeriodStart    time.Time `json:"period_start"`
	PeriodEnd      time.Time `json:"period_end"`
	MessageCount   int       `json:"message_count"`
	Compacted      bool      `json:"compacted,omitempty"`
	CreatedAt      time.Time `json:"created_at"`
}
```

ConversationSummary holds a structured summary of a conversation or a
compacted batch of older messages.

**Campos:**

- `ID` (`string`) — tag ``json:"id"``
- `TenantID` (`string`) — tag ``json:"tenant_id"``
- `ConversationID` (`string`) — tag ``json:"conversation_id"``
- `Summary` (`string`) — tag ``json:"summary"``
- `KeyPoints` (`[]string`) — tag ``json:"key_points,omitempty"``
- `ActionItems` (`[]string`) — tag ``json:"action_items,omitempty"``
- `PeriodStart` (`time.Time`) — tag ``json:"period_start"``
- `PeriodEnd` (`time.Time`) — tag ``json:"period_end"``
- `MessageCount` (`int`) — tag ``json:"message_count"``
- `Compacted` (`bool`) — tag ``json:"compacted,omitempty"``
- `CreatedAt` (`time.Time`) — tag ``json:"created_at"``

**Métodos:**

```go
func (s ConversationSummary) Clone() ConversationSummary
```

- **Retornos:** `ConversationSummary`

Clone returns a deep copy of ConversationSummary.

#### `type DaySchedule` (struct)

```go
type DaySchedule struct {
	Weekday     time.Weekday `json:"weekday"`
	StartHour   int          `json:"start_hour"`
	StartMinute int          `json:"start_minute"`
	EndHour     int          `json:"end_hour"`
	EndMinute   int          `json:"end_minute"`
}
```

DaySchedule defines an active time window for a specific weekday.

**Campos:**

- `Weekday` (`time.Weekday`) — tag ``json:"weekday"``
- `StartHour` (`int`) — tag ``json:"start_hour"``
- `StartMinute` (`int`) — tag ``json:"start_minute"``
- `EndHour` (`int`) — tag ``json:"end_hour"``
- `EndMinute` (`int`) — tag ``json:"end_minute"``

#### `type FuncAnalyzer` (struct)

```go
type FuncAnalyzer struct {
	AnalyzeSentimentFunc func(ctx context.Context, conv Conversation, msgs []Message) (SentimentResult, error)
	SummarizeFunc        func(ctx context.Context, conv Conversation, msgs []Message) (ConversationSummary, error)
}
```

FuncAnalyzer adapts plain functions into an Analyzer.

**Campos:**

- `AnalyzeSentimentFunc` (`func(ctx context.Context, conv Conversation, msgs []Message) (SentimentResult, error)`)
- `SummarizeFunc` (`func(ctx context.Context, conv Conversation, msgs []Message) (ConversationSummary, error)`)

**Métodos:**

```go
func (f FuncAnalyzer) AnalyzeSentiment(ctx context.Context, conv Conversation, msgs []Message) (SentimentResult, error)
```

- **Parâmetros:** `ctx context.Context`, `conv Conversation`, `msgs []Message`
- **Retornos:** `SentimentResult`, `error`

AnalyzeSentiment delegates to AnalyzeSentimentFunc.

```go
func (f FuncAnalyzer) Summarize(ctx context.Context, conv Conversation, msgs []Message) (ConversationSummary, error)
```

- **Parâmetros:** `ctx context.Context`, `conv Conversation`, `msgs []Message`
- **Retornos:** `ConversationSummary`, `error`

Summarize delegates to SummarizeFunc.

#### `type Inbox` (struct)

```go
type Inbox struct {
	ID           string            `json:"id"`
	TenantID     string            `json:"tenant_id"`
	Name         string            `json:"name"`
	Channel      ChannelKind       `json:"channel"`
	ProviderName string            `json:"provider_name,omitempty"`
	ExternalID   string            `json:"external_id,omitempty"`
	Metadata     map[string]string `json:"metadata,omitempty"`
	Active       bool              `json:"active"`
	CreatedAt    time.Time         `json:"created_at"`
	UpdatedAt    time.Time         `json:"updated_at"`
}
```

Inbox represents a configured channel endpoint belonging to a tenant.

**Campos:**

- `ID` (`string`) — tag ``json:"id"``
- `TenantID` (`string`) — tag ``json:"tenant_id"``
- `Name` (`string`) — tag ``json:"name"``
- `Channel` (`ChannelKind`) — tag ``json:"channel"``
- `ProviderName` (`string`) — tag ``json:"provider_name,omitempty"``
- `ExternalID` (`string`) — tag ``json:"external_id,omitempty"``
- `Metadata` (`map[string]string`) — tag ``json:"metadata,omitempty"``
- `Active` (`bool`) — tag ``json:"active"``
- `CreatedAt` (`time.Time`) — tag ``json:"created_at"``
- `UpdatedAt` (`time.Time`) — tag ``json:"updated_at"``

**Métodos:**

```go
func (i Inbox) Clone() Inbox
```

- **Retornos:** `Inbox`

Clone returns a deep copy of the inbox.

#### `type LocalPresenceRecord` (struct)

```go
type LocalPresenceRecord struct {
	InboxExternalID        string
	ConversationExternalID string
	State                  PresenceState
	Timestamp              time.Time
}
```

LocalPresenceRecord records a SendPresence call handled by LocalProvider.

**Campos:**

- `InboxExternalID` (`string`)
- `ConversationExternalID` (`string`)
- `State` (`PresenceState`)
- `Timestamp` (`time.Time`)

#### `type LocalProvider` (struct)

```go
type LocalProvider struct {
	name    string
	channel ChannelKind
	clock   func() time.Time
	seq     atomic.Uint64

	mu           sync.RWMutex
	sent         []SendTextRequest
	sentMedia    []SendMediaRequest
	readReceipts []LocalReadReceipt
	presences    []LocalPresenceRecord
}
```

LocalProvider implements Provider for 100% standalone web/in-app chat
without any external messaging gateway.

**Construtores:**

```go
func NewLocalProvider(opts ...LocalProviderOption) *LocalProvider
```

- **Parâmetros:** `opts ...LocalProviderOption`
- **Retornos:** `*LocalProvider`

NewLocalProvider creates a standalone in-app/web Provider.

**Métodos:**

```go
func (p *LocalProvider) Channel() ChannelKind
```

- **Retornos:** `ChannelKind`

Channel returns the channel handled by this provider.

```go
func (p *LocalProvider) MarkRead(_ context.Context, inboxExternalID, conversationExternalID, messageExternalID string) error
```

- **Parâmetros:** `_ context.Context`, `inboxExternalID string`, `conversationExternalID string`, `messageExternalID string`
- **Retornos:** `error`

MarkRead records a local read receipt.

```go
func (p *LocalProvider) Name() string
```

- **Retornos:** `string`

Name returns the provider identifier.

```go
func (p *LocalProvider) Presences() []LocalPresenceRecord
```

- **Retornos:** `[]LocalPresenceRecord`

Presences returns a copy of all presence updates recorded by this provider.

```go
func (p *LocalProvider) ReadReceipts() []LocalReadReceipt
```

- **Retornos:** `[]LocalReadReceipt`

ReadReceipts returns a copy of all read receipts recorded by this provider.

```go
func (p *LocalProvider) SendMedia(_ context.Context, req SendMediaRequest) (SendResult, error)
```

- **Parâmetros:** `_ context.Context`, `req SendMediaRequest`
- **Retornos:** `SendResult`, `error`

SendMedia accepts an outbound media message locally and marks it as delivered.

```go
func (p *LocalProvider) SendPresence(_ context.Context, inboxExternalID, conversationExternalID string, state PresenceState) error
```

- **Parâmetros:** `_ context.Context`, `inboxExternalID string`, `conversationExternalID string`, `state PresenceState`
- **Retornos:** `error`

SendPresence records a local typing/recording indicator.

```go
func (p *LocalProvider) SendText(_ context.Context, req SendTextRequest) (SendResult, error)
```

- **Parâmetros:** `_ context.Context`, `req SendTextRequest`
- **Retornos:** `SendResult`, `error`

SendText accepts an outbound text message locally and marks it as delivered.

```go
func (p *LocalProvider) SentMedia() []SendMediaRequest
```

- **Retornos:** `[]SendMediaRequest`

SentMedia returns a copy of all media requests dispatched through this provider.

```go
func (p *LocalProvider) SentTexts() []SendTextRequest
```

- **Retornos:** `[]SendTextRequest`

SentTexts returns a copy of all text requests dispatched through this provider.

```go
func (p *LocalProvider) SyncContacts(_ context.Context, _ string) ([]RemoteContact, error)
```

- **Parâmetros:** `_ context.Context`, `_ string`
- **Retornos:** `[]RemoteContact`, `error`

SyncContacts returns no remote contacts (all state is local).

```go
func (p *LocalProvider) SyncConversations(_ context.Context, _ string, _ *time.Time) ([]RemoteConversation, error)
```

- **Parâmetros:** `_ context.Context`, `_ string`, `_ *time.Time`
- **Retornos:** `[]RemoteConversation`, `error`

SyncConversations returns no remote conversations (all state is local).

```go
func (p *LocalProvider) SyncMessages(_ context.Context, _, _ string, _ *time.Time) ([]RemoteMessage, error)
```

- **Parâmetros:** `_ context.Context`, `_ string`, `_ string`, `_ *time.Time`
- **Retornos:** `[]RemoteMessage`, `error`

SyncMessages returns no remote messages (all state is local).

#### `type LocalProviderOption` (named)

```go
type LocalProviderOption func(*LocalProvider)
```

LocalProviderOption configures a LocalProvider.

**Construtores:**

```go
func WithLocalChannel(ch ChannelKind) LocalProviderOption
```

- **Parâmetros:** `ch ChannelKind`
- **Retornos:** `LocalProviderOption`

WithLocalChannel overrides the channel reported by LocalProvider (default: ChannelWeb).

```go
func WithLocalClock(fn func() time.Time) LocalProviderOption
```

- **Parâmetros:** `fn func() time.Time`
- **Retornos:** `LocalProviderOption`

WithLocalClock overrides the clock used by LocalProvider.

```go
func WithLocalName(name string) LocalProviderOption
```

- **Parâmetros:** `name string`
- **Retornos:** `LocalProviderOption`

WithLocalName overrides the name reported by LocalProvider (default: "local").

#### `type LocalReadReceipt` (struct)

```go
type LocalReadReceipt struct {
	InboxExternalID        string
	ConversationExternalID string
	MessageExternalID      string
	Timestamp              time.Time
}
```

LocalReadReceipt records a MarkRead call handled by LocalProvider.

**Campos:**

- `InboxExternalID` (`string`)
- `ConversationExternalID` (`string`)
- `MessageExternalID` (`string`)
- `Timestamp` (`time.Time`)

#### `type MediaAttachment` (struct)

```go
type MediaAttachment struct {
	URL         string `json:"url"`
	MIMEType    string `json:"mime_type,omitempty"`
	Filename    string `json:"filename,omitempty"`
	Caption     string `json:"caption,omitempty"`
	ByteSize    int64  `json:"byte_size,omitempty"`
	DurationSec int    `json:"duration_sec,omitempty"`
}
```

MediaAttachment describes a media payload attached to a message.

**Campos:**

- `URL` (`string`) — tag ``json:"url"``
- `MIMEType` (`string`) — tag ``json:"mime_type,omitempty"``
- `Filename` (`string`) — tag ``json:"filename,omitempty"``
- `Caption` (`string`) — tag ``json:"caption,omitempty"``
- `ByteSize` (`int64`) — tag ``json:"byte_size,omitempty"``
- `DurationSec` (`int`) — tag ``json:"duration_sec,omitempty"``

**Métodos:**

```go
func (m *MediaAttachment) Clone() *MediaAttachment
```

- **Retornos:** `*MediaAttachment`

Clone returns a deep copy of the media attachment.

#### `type MemoryStore` (struct)

```go
type MemoryStore struct {
	mu      sync.RWMutex
	tenants map[string]*tenantBucket
}
```

MemoryStore is a thread-safe in-memory implementation of Store isolated by TenantID.

**Construtores:**

```go
func NewMemoryStore() *MemoryStore
```

- **Retornos:** `*MemoryStore`

NewMemoryStore creates a new empty MemoryStore.

**Métodos:**

```go
func (s *MemoryStore) AddReaction(_ context.Context, reaction Reaction) (Reaction, bool, error)
```

- **Parâmetros:** `_ context.Context`, `reaction Reaction`
- **Retornos:** `Reaction`, `bool`, `error`

AddReaction adds a reaction idempotently by (MessageID, Emoji, ActorID).

```go
func (s *MemoryStore) CreateCannedResponse(_ context.Context, cr CannedResponse) (CannedResponse, error)
```

- **Parâmetros:** `_ context.Context`, `cr CannedResponse`
- **Retornos:** `CannedResponse`, `error`

CreateCannedResponse stores a new canned response with unique shortcut per tenant.

```go
func (s *MemoryStore) CreateInbox(_ context.Context, inbox Inbox) (Inbox, error)
```

- **Parâmetros:** `_ context.Context`, `inbox Inbox`
- **Retornos:** `Inbox`, `error`

CreateInbox stores a new inbox, enforcing ExternalID uniqueness per tenant and channel.

```go
func (s *MemoryStore) DeleteCannedResponse(_ context.Context, tenantID, id string) error
```

- **Parâmetros:** `_ context.Context`, `tenantID string`, `id string`
- **Retornos:** `error`

DeleteCannedResponse deletes a canned response by ID.

```go
func (s *MemoryStore) GetCannedResponse(_ context.Context, tenantID, id string) (CannedResponse, error)
```

- **Parâmetros:** `_ context.Context`, `tenantID string`, `id string`
- **Retornos:** `CannedResponse`, `error`

GetCannedResponse retrieves a canned response by ID.

```go
func (s *MemoryStore) GetCannedResponseByShortcut(_ context.Context, tenantID, shortcut string) (CannedResponse, error)
```

- **Parâmetros:** `_ context.Context`, `tenantID string`, `shortcut string`
- **Retornos:** `CannedResponse`, `error`

GetCannedResponseByShortcut retrieves a canned response by shortcut.

```go
func (s *MemoryStore) GetConversation(_ context.Context, tenantID, id string) (Conversation, error)
```

- **Parâmetros:** `_ context.Context`, `tenantID string`, `id string`
- **Retornos:** `Conversation`, `error`

GetConversation retrieves a conversation by ID within tenantID.

```go
func (s *MemoryStore) GetConversationByExternalID(_ context.Context, tenantID, inboxID, externalID string) (Conversation, error)
```

- **Parâmetros:** `_ context.Context`, `tenantID string`, `inboxID string`, `externalID string`
- **Retornos:** `Conversation`, `error`

GetConversationByExternalID retrieves a conversation by inboxID and externalID.

```go
func (s *MemoryStore) GetInbox(_ context.Context, tenantID, id string) (Inbox, error)
```

- **Parâmetros:** `_ context.Context`, `tenantID string`, `id string`
- **Retornos:** `Inbox`, `error`

GetInbox retrieves an inbox by ID within tenantID.

```go
func (s *MemoryStore) GetInboxByExternalID(_ context.Context, tenantID string, channel ChannelKind, externalID string) (Inbox, error)
```

- **Parâmetros:** `_ context.Context`, `tenantID string`, `channel ChannelKind`, `externalID string`
- **Retornos:** `Inbox`, `error`

GetInboxByExternalID retrieves an inbox by channel and external ID within tenantID.

```go
func (s *MemoryStore) GetMessage(_ context.Context, tenantID, id string) (Message, error)
```

- **Parâmetros:** `_ context.Context`, `tenantID string`, `id string`
- **Retornos:** `Message`, `error`

GetMessage retrieves a message by ID within tenantID.

```go
func (s *MemoryStore) GetMessageByExternalID(_ context.Context, tenantID, conversationID, externalID string) (Message, error)
```

- **Parâmetros:** `_ context.Context`, `tenantID string`, `conversationID string`, `externalID string`
- **Retornos:** `Message`, `error`

GetMessageByExternalID retrieves a message by conversationID and externalID.

```go
func (s *MemoryStore) GetRating(_ context.Context, tenantID, conversationID string) (Rating, error)
```

- **Parâmetros:** `_ context.Context`, `tenantID string`, `conversationID string`
- **Retornos:** `Rating`, `error`

GetRating retrieves the CSAT rating for a conversation.

```go
func (s *MemoryStore) ListAssignments(_ context.Context, tenantID, conversationID string) ([]AssignmentRecord, error)
```

- **Parâmetros:** `_ context.Context`, `tenantID string`, `conversationID string`
- **Retornos:** `[]AssignmentRecord`, `error`

ListAssignments returns assignment history for a conversation in chronological order.

```go
func (s *MemoryStore) ListCannedResponses(_ context.Context, tenantID string) ([]CannedResponse, error)
```

- **Parâmetros:** `_ context.Context`, `tenantID string`
- **Retornos:** `[]CannedResponse`, `error`

ListCannedResponses returns all canned responses for tenantID sorted by shortcut.

```go
func (s *MemoryStore) ListConversations(_ context.Context, tenantID string, filter ConversationFilter) ([]Conversation, string, error)
```

- **Parâmetros:** `_ context.Context`, `tenantID string`, `filter ConversationFilter`
- **Retornos:** `[]Conversation`, `string`, `error`

ListConversations filters, sorts (most recent activity first), and paginates conversations.

```go
func (s *MemoryStore) ListInboxes(_ context.Context, tenantID string) ([]Inbox, error)
```

- **Parâmetros:** `_ context.Context`, `tenantID string`
- **Retornos:** `[]Inbox`, `error`

ListInboxes returns all inboxes for tenantID sorted by CreatedAt ascending.

```go
func (s *MemoryStore) ListMessages(_ context.Context, tenantID, conversationID string, filter MessageFilter) ([]Message, error)
```

- **Parâmetros:** `_ context.Context`, `tenantID string`, `conversationID string`, `filter MessageFilter`
- **Retornos:** `[]Message`, `error`

ListMessages returns messages in chronological order for conversationID,
supporting cursor pagination via BeforeID and Limit.

```go
func (s *MemoryStore) ListRatings(_ context.Context, tenantID string, from, to time.Time) ([]Rating, error)
```

- **Parâmetros:** `_ context.Context`, `tenantID string`, `from time.Time`, `to time.Time`
- **Retornos:** `[]Rating`, `error`

ListRatings returns ratings created within [from, to] (if non-zero).

```go
func (s *MemoryStore) ListReactions(_ context.Context, tenantID, messageID string) ([]Reaction, error)
```

- **Parâmetros:** `_ context.Context`, `tenantID string`, `messageID string`
- **Retornos:** `[]Reaction`, `error`

ListReactions returns all reactions for a message sorted by CreatedAt ascending.

```go
func (s *MemoryStore) ListSummaries(_ context.Context, tenantID, conversationID string) ([]ConversationSummary, error)
```

- **Parâmetros:** `_ context.Context`, `tenantID string`, `conversationID string`
- **Retornos:** `[]ConversationSummary`, `error`

ListSummaries returns summaries for a conversation in chronological order.

```go
func (s *MemoryStore) RemoveReaction(_ context.Context, tenantID, messageID, emoji, actorID string) error
```

- **Parâmetros:** `_ context.Context`, `tenantID string`, `messageID string`, `emoji string`, `actorID string`
- **Retornos:** `error`

RemoveReaction removes a reaction idempotently.

```go
func (s *MemoryStore) SaveAssignment(_ context.Context, rec AssignmentRecord) (AssignmentRecord, error)
```

- **Parâmetros:** `_ context.Context`, `rec AssignmentRecord`
- **Retornos:** `AssignmentRecord`, `error`

SaveAssignment records an assignment/handoff audit entry.

```go
func (s *MemoryStore) SaveMessage(_ context.Context, msg Message) (Message, bool, error)
```

- **Parâmetros:** `_ context.Context`, `msg Message`
- **Retornos:** `Message`, `bool`, `error`

SaveMessage persists a message idempotently by (ConversationID, ExternalID).
If ExternalID is non-empty and already stored, it returns the existing message and created=false.

```go
func (s *MemoryStore) SaveRating(_ context.Context, rating Rating) (Rating, error)
```

- **Parâmetros:** `_ context.Context`, `rating Rating`
- **Retornos:** `Rating`, `error`

SaveRating stores or replaces the CSAT rating for a conversation.

```go
func (s *MemoryStore) SaveSummary(_ context.Context, summary ConversationSummary) (ConversationSummary, error)
```

- **Parâmetros:** `_ context.Context`, `summary ConversationSummary`
- **Retornos:** `ConversationSummary`, `error`

SaveSummary stores a conversation summary or compaction record.

```go
func (s *MemoryStore) SearchMessages(_ context.Context, tenantID, query string, filter MessageSearchFilter) ([]Message, error)
```

- **Parâmetros:** `_ context.Context`, `tenantID string`, `query string`, `filter MessageSearchFilter`
- **Retornos:** `[]Message`, `error`

SearchMessages searches messages within tenantID by substring query and filter.

```go
func (s *MemoryStore) UpdateCannedResponse(_ context.Context, cr CannedResponse) (CannedResponse, error)
```

- **Parâmetros:** `_ context.Context`, `cr CannedResponse`
- **Retornos:** `CannedResponse`, `error`

UpdateCannedResponse updates an existing canned response.

```go
func (s *MemoryStore) UpdateConversation(_ context.Context, conv Conversation) (Conversation, error)
```

- **Parâmetros:** `_ context.Context`, `conv Conversation`
- **Retornos:** `Conversation`, `error`

UpdateConversation replaces an existing conversation within tenantID.

```go
func (s *MemoryStore) UpdateMessage(_ context.Context, msg Message) (Message, error)
```

- **Parâmetros:** `_ context.Context`, `msg Message`
- **Retornos:** `Message`, `error`

UpdateMessage replaces an existing message within tenantID.

```go
func (s *MemoryStore) UpdateMessageStatus(_ context.Context, tenantID, id string, status MessageStatus) (Message, error)
```

- **Parâmetros:** `_ context.Context`, `tenantID string`, `id string`, `status MessageStatus`
- **Retornos:** `Message`, `error`

UpdateMessageStatus updates the delivery status of a message within tenantID.

```go
func (s *MemoryStore) UpsertConversation(_ context.Context, conv Conversation) (Conversation, bool, error)
```

- **Parâmetros:** `_ context.Context`, `conv Conversation`
- **Retornos:** `Conversation`, `bool`, `error`

UpsertConversation inserts or updates a conversation keyed by (InboxID, ExternalID).
It returns the stored conversation and true if a new conversation was created.

#### `type Message` (struct)

```go
type Message struct {
	ID                 string            `json:"id"`
	TenantID           string            `json:"tenant_id"`
	ConversationID     string            `json:"conversation_id"`
	InboxID            string            `json:"inbox_id"`
	Channel            ChannelKind       `json:"channel"`
	ExternalID         string            `json:"external_id,omitempty"`
	Direction          MessageDirection  `json:"direction"`
	Kind               MessageKind       `json:"kind"`
	Status             MessageStatus     `json:"status"`
	SenderID           string            `json:"sender_id,omitempty"`
	SenderName         string            `json:"sender_name,omitempty"`
	Body               string            `json:"body,omitempty"`
	Media              *MediaAttachment  `json:"media,omitempty"`
	ReplyToExternalID  string            `json:"reply_to_external_id,omitempty"`
	Internal           bool              `json:"internal,omitempty"`
	Metadata           map[string]string `json:"metadata,omitempty"`
	Compacted          bool              `json:"compacted,omitempty"`
	CompactedSummaryID string            `json:"compacted_summary_id,omitempty"`
	EditedAt           *time.Time        `json:"edited_at,omitempty"`
	DeletedAt          *time.Time        `json:"deleted_at,omitempty"`
	SentAt             time.Time         `json:"sent_at"`
	CreatedAt          time.Time         `json:"created_at"`
}
```

Message represents a single inbound, outbound, or internal note entry.

**Campos:**

- `ID` (`string`) — tag ``json:"id"``
- `TenantID` (`string`) — tag ``json:"tenant_id"``
- `ConversationID` (`string`) — tag ``json:"conversation_id"``
- `InboxID` (`string`) — tag ``json:"inbox_id"``
- `Channel` (`ChannelKind`) — tag ``json:"channel"``
- `ExternalID` (`string`) — tag ``json:"external_id,omitempty"``
- `Direction` (`MessageDirection`) — tag ``json:"direction"``
- `Kind` (`MessageKind`) — tag ``json:"kind"``
- `Status` (`MessageStatus`) — tag ``json:"status"``
- `SenderID` (`string`) — tag ``json:"sender_id,omitempty"``
- `SenderName` (`string`) — tag ``json:"sender_name,omitempty"``
- `Body` (`string`) — tag ``json:"body,omitempty"``
- `Media` (`*MediaAttachment`) — tag ``json:"media,omitempty"``
- `ReplyToExternalID` (`string`) — tag ``json:"reply_to_external_id,omitempty"``
- `Internal` (`bool`) — tag ``json:"internal,omitempty"``
- `Metadata` (`map[string]string`) — tag ``json:"metadata,omitempty"``
- `Compacted` (`bool`) — tag ``json:"compacted,omitempty"``
- `CompactedSummaryID` (`string`) — tag ``json:"compacted_summary_id,omitempty"``
- `EditedAt` (`*time.Time`) — tag ``json:"edited_at,omitempty"``
- `DeletedAt` (`*time.Time`) — tag ``json:"deleted_at,omitempty"``
- `SentAt` (`time.Time`) — tag ``json:"sent_at"``
- `CreatedAt` (`time.Time`) — tag ``json:"created_at"``

**Métodos:**

```go
func (m Message) Clone() Message
```

- **Retornos:** `Message`

Clone returns a deep copy of the message.

#### `type MessageDirection` (named)

```go
type MessageDirection string
```

MessageDirection indicates whether a message was received or sent.

**Métodos:**

```go
func (d MessageDirection) Valid() bool
```

- **Retornos:** `bool`

Valid reports whether d is a supported MessageDirection.

#### `type MessageFilter` (struct)

```go
type MessageFilter struct {
	Limit    int
	BeforeID string
}
```

MessageFilter specifies pagination options for listing messages.

**Campos:**

- `Limit` (`int`)
- `BeforeID` (`string`)

#### `type MessageKind` (named)

```go
type MessageKind string
```

MessageKind identifies the content type of a message.

**Métodos:**

```go
func (k MessageKind) Valid() bool
```

- **Retornos:** `bool`

Valid reports whether k is a supported MessageKind.

#### `type MessageSearchFilter` (struct)

```go
type MessageSearchFilter struct {
	ConversationID  string
	InboxID         string
	Channel         ChannelKind
	SenderID        string
	Kind            MessageKind
	IncludeDeleted  bool
	IncludeInternal bool
	Limit           int
}
```

MessageSearchFilter specifies criteria for SearchMessages.

**Campos:**

- `ConversationID` (`string`)
- `InboxID` (`string`)
- `Channel` (`ChannelKind`)
- `SenderID` (`string`)
- `Kind` (`MessageKind`)
- `IncludeDeleted` (`bool`)
- `IncludeInternal` (`bool`)
- `Limit` (`int`)

#### `type MessageStatus` (named)

```go
type MessageStatus string
```

MessageStatus tracks the delivery state of a message.

**Métodos:**

```go
func (s MessageStatus) Valid() bool
```

- **Retornos:** `bool`

Valid reports whether s is a supported MessageStatus.

#### `type MessageStatusEvent` (struct)

```go
type MessageStatusEvent struct {
	TenantID       string        `json:"tenant_id"`
	ConversationID string        `json:"conversation_id"`
	MessageID      string        `json:"message_id"`
	ExternalID     string        `json:"external_id,omitempty"`
	Status         MessageStatus `json:"status"`
	Timestamp      time.Time     `json:"timestamp"`
}
```

MessageStatusEvent is the payload published on EventMessageStatus.

**Campos:**

- `TenantID` (`string`) — tag ``json:"tenant_id"``
- `ConversationID` (`string`) — tag ``json:"conversation_id"``
- `MessageID` (`string`) — tag ``json:"message_id"``
- `ExternalID` (`string`) — tag ``json:"external_id,omitempty"``
- `Status` (`MessageStatus`) — tag ``json:"status"``
- `Timestamp` (`time.Time`) — tag ``json:"timestamp"``

#### `type Metrics` (struct)

```go
type Metrics struct {
	TotalConversations    int     `json:"total_conversations"`
	OpenConversations     int     `json:"open_conversations"`
	ResolvedConversations int     `json:"resolved_conversations"`
	SLABreachedCount      int     `json:"sla_breached_count"`
	AvgFirstResponseSec   float64 `json:"avg_first_response_sec"`
	AvgResolutionSec      float64 `json:"avg_resolution_sec"`
	TotalMessages         int     `json:"total_messages"`
	InboundMessages       int     `json:"inbound_messages"`
	OutboundMessages      int     `json:"outbound_messages"`
	RatingCount           int     `json:"rating_count"`
	AvgCSAT               float64 `json:"avg_csat"`
}
```

Metrics summarizes chat volume, SLA, and CSAT over a time period.

**Campos:**

- `TotalConversations` (`int`) — tag ``json:"total_conversations"``
- `OpenConversations` (`int`) — tag ``json:"open_conversations"``
- `ResolvedConversations` (`int`) — tag ``json:"resolved_conversations"``
- `SLABreachedCount` (`int`) — tag ``json:"sla_breached_count"``
- `AvgFirstResponseSec` (`float64`) — tag ``json:"avg_first_response_sec"``
- `AvgResolutionSec` (`float64`) — tag ``json:"avg_resolution_sec"``
- `TotalMessages` (`int`) — tag ``json:"total_messages"``
- `InboundMessages` (`int`) — tag ``json:"inbound_messages"``
- `OutboundMessages` (`int`) — tag ``json:"outbound_messages"``
- `RatingCount` (`int`) — tag ``json:"rating_count"``
- `AvgCSAT` (`float64`) — tag ``json:"avg_csat"``

#### `type Option` (named)

```go
type Option func(*Service)
```

Option configures a Service created with NewService.

**Construtores:**

```go
func WithAnalyzer(a Analyzer) Option
```

- **Parâmetros:** `a Analyzer`
- **Retornos:** `Option`

WithAnalyzer attaches an AI Analyzer for sentiment analysis, summarization,
and history compaction.

```go
func WithBusinessHours(bh BusinessHours) Option
```

- **Parâmetros:** `bh BusinessHours`
- **Retornos:** `Option`

WithBusinessHours configures the operating schedule evaluated by IsWithinBusinessHours.

```go
func WithClock(fn func() time.Time) Option
```

- **Parâmetros:** `fn func() time.Time`
- **Retornos:** `Option`

WithClock overrides the clock used to timestamp records and events.

```go
func WithContactSync(fn ContactSyncFunc) Option
```

- **Parâmetros:** `fn ContactSyncFunc`
- **Retornos:** `Option`

WithContactSync registers a hook called during UpsertConversation to link or
upsert participants in an external contacts store.

```go
func WithEventBus(bus *events.Bus) Option
```

- **Parâmetros:** `bus *events.Bus`
- **Retornos:** `Option`

WithEventBus attaches a runtime/events.Bus for real-time SSE event publishing.

```go
func WithIDGenerator(fn func(prefix string) string) Option
```

- **Parâmetros:** `fn func(prefix string) string`
- **Retornos:** `Option`

WithIDGenerator overrides the ID generator for inboxes, conversations, and messages.

```go
func WithSLAPolicy(policy SLAPolicy) Option
```

- **Parâmetros:** `policy SLAPolicy`
- **Retornos:** `Option`

WithSLAPolicy configures the SLA policy evaluated by CheckSLAs.

#### `type Participant` (struct)

```go
type Participant struct {
	ExternalID string `json:"external_id"`
	Name       string `json:"name,omitempty"`
	Phone      string `json:"phone,omitempty"`
	Handle     string `json:"handle,omitempty"`
	AvatarURL  string `json:"avatar_url,omitempty"`
	ContactID  string `json:"contact_id,omitempty"`
}
```

Participant describes the external customer or contact in a conversation.

**Campos:**

- `ExternalID` (`string`) — tag ``json:"external_id"``
- `Name` (`string`) — tag ``json:"name,omitempty"``
- `Phone` (`string`) — tag ``json:"phone,omitempty"``
- `Handle` (`string`) — tag ``json:"handle,omitempty"``
- `AvatarURL` (`string`) — tag ``json:"avatar_url,omitempty"``
- `ContactID` (`string`) — tag ``json:"contact_id,omitempty"``

#### `type PresenceEvent` (struct)

```go
type PresenceEvent struct {
	TenantID       string        `json:"tenant_id"`
	ConversationID string        `json:"conversation_id"`
	InboxID        string        `json:"inbox_id"`
	Channel        ChannelKind   `json:"channel"`
	State          PresenceState `json:"state"`
	ActorID        string        `json:"actor_id,omitempty"`
	Timestamp      time.Time     `json:"timestamp"`
}
```

PresenceEvent is the payload published on EventPresenceChanged.

**Campos:**

- `TenantID` (`string`) — tag ``json:"tenant_id"``
- `ConversationID` (`string`) — tag ``json:"conversation_id"``
- `InboxID` (`string`) — tag ``json:"inbox_id"``
- `Channel` (`ChannelKind`) — tag ``json:"channel"``
- `State` (`PresenceState`) — tag ``json:"state"``
- `ActorID` (`string`) — tag ``json:"actor_id,omitempty"``
- `Timestamp` (`time.Time`) — tag ``json:"timestamp"``

#### `type PresenceState` (named)

```go
type PresenceState string
```

PresenceState represents a typing or recording indicator.

**Métodos:**

```go
func (p PresenceState) Valid() bool
```

- **Retornos:** `bool`

Valid reports whether p is a supported PresenceState.

#### `type Provider` (interface)

```go
type Provider interface {
	Name() string
	Channel() ChannelKind
	SendText(ctx context.Context, req SendTextRequest) (SendResult, error)
	SendMedia(ctx context.Context, req SendMediaRequest) (SendResult, error)
	MarkRead(ctx context.Context, inboxExternalID, conversationExternalID, messageExternalID string) error
	SendPresence(ctx context.Context, inboxExternalID, conversationExternalID string, state PresenceState) error
	SyncConversations(ctx context.Context, inboxExternalID string, since *time.Time) ([]RemoteConversation, error)
	SyncMessages(ctx context.Context, inboxExternalID, conversationExternalID string, since *time.Time) ([]RemoteMessage, error)
	SyncContacts(ctx context.Context, inboxExternalID string) ([]RemoteContact, error)
}
```

Provider defines the transport contract implemented by channel adapters
(e.g. WhatsApp, Instagram, Web, or custom gateways).

**Métodos da interface:**

- `Name` (`func() string`)
- `Channel` (`func() ChannelKind`)
- `SendText` (`func(ctx context.Context, req SendTextRequest) (SendResult, error)`)
- `SendMedia` (`func(ctx context.Context, req SendMediaRequest) (SendResult, error)`)
- `MarkRead` (`func(ctx context.Context, inboxExternalID, conversationExternalID, messageExternalID string) error`)
- `SendPresence` (`func(ctx context.Context, inboxExternalID, conversationExternalID string, state PresenceState) error`)
- `SyncConversations` (`func(ctx context.Context, inboxExternalID string, since *time.Time) ([]RemoteConversation, error)`)
- `SyncMessages` (`func(ctx context.Context, inboxExternalID, conversationExternalID string, since *time.Time) ([]RemoteMessage, error)`)
- `SyncContacts` (`func(ctx context.Context, inboxExternalID string) ([]RemoteContact, error)`)

#### `type Rating` (struct)

```go
type Rating struct {
	ID             string    `json:"id"`
	TenantID       string    `json:"tenant_id"`
	ConversationID string    `json:"conversation_id"`
	Score          int       `json:"score"`
	Comment        string    `json:"comment,omitempty"`
	ActorID        string    `json:"actor_id,omitempty"`
	CreatedAt      time.Time `json:"created_at"`
}
```

Rating holds a CSAT score (1..5) and optional comment for a conversation.

**Campos:**

- `ID` (`string`) — tag ``json:"id"``
- `TenantID` (`string`) — tag ``json:"tenant_id"``
- `ConversationID` (`string`) — tag ``json:"conversation_id"``
- `Score` (`int`) — tag ``json:"score"``
- `Comment` (`string`) — tag ``json:"comment,omitempty"``
- `ActorID` (`string`) — tag ``json:"actor_id,omitempty"``
- `CreatedAt` (`time.Time`) — tag ``json:"created_at"``

#### `type Reaction` (struct)

```go
type Reaction struct {
	ID             string    `json:"id"`
	TenantID       string    `json:"tenant_id"`
	ConversationID string    `json:"conversation_id"`
	MessageID      string    `json:"message_id"`
	Emoji          string    `json:"emoji"`
	ActorID        string    `json:"actor_id"`
	CreatedAt      time.Time `json:"created_at"`
}
```

Reaction represents an emoji reaction on a message.

**Campos:**

- `ID` (`string`) — tag ``json:"id"``
- `TenantID` (`string`) — tag ``json:"tenant_id"``
- `ConversationID` (`string`) — tag ``json:"conversation_id"``
- `MessageID` (`string`) — tag ``json:"message_id"``
- `Emoji` (`string`) — tag ``json:"emoji"``
- `ActorID` (`string`) — tag ``json:"actor_id"``
- `CreatedAt` (`time.Time`) — tag ``json:"created_at"``

#### `type RemoteContact` (struct)

```go
type RemoteContact struct {
	ExternalID string
	Name       string
	Phone      string
	Handle     string
	AvatarURL  string
	Metadata   map[string]string
}
```

RemoteContact represents a contact fetched from an external provider.

**Campos:**

- `ExternalID` (`string`)
- `Name` (`string`)
- `Phone` (`string`)
- `Handle` (`string`)
- `AvatarURL` (`string`)
- `Metadata` (`map[string]string`)

#### `type RemoteConversation` (struct)

```go
type RemoteConversation struct {
	ExternalID    string
	Participant   Participant
	Status        ConversationStatus
	UnreadCount   int
	LastMessageAt *time.Time
	Metadata      map[string]string
}
```

RemoteConversation represents a conversation fetched from an external provider.

**Campos:**

- `ExternalID` (`string`)
- `Participant` (`Participant`)
- `Status` (`ConversationStatus`)
- `UnreadCount` (`int`)
- `LastMessageAt` (`*time.Time`)
- `Metadata` (`map[string]string`)

#### `type RemoteMessage` (struct)

```go
type RemoteMessage struct {
	ExternalID        string
	ConversationID    string
	Direction         MessageDirection
	Kind              MessageKind
	Status            MessageStatus
	SenderID          string
	SenderName        string
	Body              string
	Media             *MediaAttachment
	ReplyToExternalID string
	Metadata          map[string]string
	SentAt            time.Time
}
```

RemoteMessage represents a message fetched from an external provider.

**Campos:**

- `ExternalID` (`string`)
- `ConversationID` (`string`)
- `Direction` (`MessageDirection`)
- `Kind` (`MessageKind`)
- `Status` (`MessageStatus`)
- `SenderID` (`string`)
- `SenderName` (`string`)
- `Body` (`string`)
- `Media` (`*MediaAttachment`)
- `ReplyToExternalID` (`string`)
- `Metadata` (`map[string]string`)
- `SentAt` (`time.Time`)

#### `type RoutingStrategy` (named)

```go
type RoutingStrategy string
```

RoutingStrategy defines how AutoAssign selects the next assignee.

#### `type SLABreachEvent` (struct)

```go
type SLABreachEvent struct {
	TenantID       string    `json:"tenant_id"`
	ConversationID string    `json:"conversation_id"`
	Reason         string    `json:"reason"`
	Timestamp      time.Time `json:"timestamp"`
}
```

SLABreachEvent is published on EventSLABreached when a conversation violates SLA.

**Campos:**

- `TenantID` (`string`) — tag ``json:"tenant_id"``
- `ConversationID` (`string`) — tag ``json:"conversation_id"``
- `Reason` (`string`) — tag ``json:"reason"``
- `Timestamp` (`time.Time`) — tag ``json:"timestamp"``

#### `type SLAPolicy` (struct)

```go
type SLAPolicy struct {
	FirstResponseTimeout time.Duration `json:"first_response_timeout"`
	ResolutionTimeout    time.Duration `json:"resolution_timeout"`
}
```

SLAPolicy configures response and resolution SLA thresholds.

**Campos:**

- `FirstResponseTimeout` (`time.Duration`) — tag ``json:"first_response_timeout"``
- `ResolutionTimeout` (`time.Duration`) — tag ``json:"resolution_timeout"``

#### `type SQLOption` (named)

```go
type SQLOption func(*SQLStore)
```

SQLOption configures a SQLStore created with NewSQLStore.

**Construtores:**

```go
func WithPostgresPlaceholders() SQLOption
```

- **Retornos:** `SQLOption`

WithPostgresPlaceholders configures SQLStore to use PostgreSQL-style ($1, $2, ...)
query placeholders instead of the default ? placeholders.

#### `type SQLStore` (struct)

```go
type SQLStore struct {
	db       *sql.DB
	postgres bool
}
```

SQLStore implements Store and SuiteStore on top of *sql.DB using only
database/sql (zero CGO, compatible with PostgreSQL and SQLite).

**Construtores:**

```go
func NewSQLStore(db *sql.DB, opts ...SQLOption) (*SQLStore, error)
```

- **Parâmetros:** `db *sql.DB`, `opts ...SQLOption`
- **Retornos:** `*SQLStore`, `error`

NewSQLStore creates a new SQLStore backed by db.

**Métodos:**

```go
func (s *SQLStore) AddReaction(ctx context.Context, r Reaction) (Reaction, bool, error)
```

- **Parâmetros:** `ctx context.Context`, `r Reaction`
- **Retornos:** `Reaction`, `bool`, `error`

AddReaction inserts a reaction idempotently by (TenantID, MessageID, Emoji, ActorID).

```go
func (s *SQLStore) CreateCannedResponse(ctx context.Context, cr CannedResponse) (CannedResponse, error)
```

- **Parâmetros:** `ctx context.Context`, `cr CannedResponse`
- **Retornos:** `CannedResponse`, `error`

CreateCannedResponse stores a new canned response with unique shortcut per tenant.

```go
func (s *SQLStore) CreateInbox(ctx context.Context, inbox Inbox) (Inbox, error)
```

- **Parâmetros:** `ctx context.Context`, `inbox Inbox`
- **Retornos:** `Inbox`, `error`

CreateInbox stores a new inbox, enforcing ExternalID uniqueness per tenant and channel.

```go
func (s *SQLStore) DeleteCannedResponse(ctx context.Context, tenantID, id string) error
```

- **Parâmetros:** `ctx context.Context`, `tenantID string`, `id string`
- **Retornos:** `error`

DeleteCannedResponse deletes a canned response by ID.

```go
func (s *SQLStore) GetCannedResponse(ctx context.Context, tenantID, id string) (CannedResponse, error)
```

- **Parâmetros:** `ctx context.Context`, `tenantID string`, `id string`
- **Retornos:** `CannedResponse`, `error`

GetCannedResponse retrieves a canned response by ID.

```go
func (s *SQLStore) GetCannedResponseByShortcut(ctx context.Context, tenantID, shortcut string) (CannedResponse, error)
```

- **Parâmetros:** `ctx context.Context`, `tenantID string`, `shortcut string`
- **Retornos:** `CannedResponse`, `error`

GetCannedResponseByShortcut retrieves a canned response by shortcut.

```go
func (s *SQLStore) GetConversation(ctx context.Context, tenantID, id string) (Conversation, error)
```

- **Parâmetros:** `ctx context.Context`, `tenantID string`, `id string`
- **Retornos:** `Conversation`, `error`

GetConversation retrieves a conversation by ID within tenantID.

```go
func (s *SQLStore) GetConversationByExternalID(ctx context.Context, tenantID, inboxID, externalID string) (Conversation, error)
```

- **Parâmetros:** `ctx context.Context`, `tenantID string`, `inboxID string`, `externalID string`
- **Retornos:** `Conversation`, `error`

GetConversationByExternalID retrieves a conversation by inboxID and externalID.

```go
func (s *SQLStore) GetInbox(ctx context.Context, tenantID, id string) (Inbox, error)
```

- **Parâmetros:** `ctx context.Context`, `tenantID string`, `id string`
- **Retornos:** `Inbox`, `error`

GetInbox retrieves an inbox by ID within tenantID.

```go
func (s *SQLStore) GetInboxByExternalID(ctx context.Context, tenantID string, channel ChannelKind, externalID string) (Inbox, error)
```

- **Parâmetros:** `ctx context.Context`, `tenantID string`, `channel ChannelKind`, `externalID string`
- **Retornos:** `Inbox`, `error`

GetInboxByExternalID retrieves an inbox by channel and external ID within tenantID.

```go
func (s *SQLStore) GetMessage(ctx context.Context, tenantID, id string) (Message, error)
```

- **Parâmetros:** `ctx context.Context`, `tenantID string`, `id string`
- **Retornos:** `Message`, `error`

GetMessage retrieves a message by ID within tenantID.

```go
func (s *SQLStore) GetMessageByExternalID(ctx context.Context, tenantID, conversationID, externalID string) (Message, error)
```

- **Parâmetros:** `ctx context.Context`, `tenantID string`, `conversationID string`, `externalID string`
- **Retornos:** `Message`, `error`

GetMessageByExternalID retrieves a message by conversationID and externalID.

```go
func (s *SQLStore) GetRating(ctx context.Context, tenantID, conversationID string) (Rating, error)
```

- **Parâmetros:** `ctx context.Context`, `tenantID string`, `conversationID string`
- **Retornos:** `Rating`, `error`

GetRating retrieves the CSAT rating for a conversation.

```go
func (s *SQLStore) ListAssignments(ctx context.Context, tenantID, conversationID string) ([]AssignmentRecord, error)
```

- **Parâmetros:** `ctx context.Context`, `tenantID string`, `conversationID string`
- **Retornos:** `[]AssignmentRecord`, `error`

ListAssignments returns assignment history for a conversation in chronological order.

```go
func (s *SQLStore) ListCannedResponses(ctx context.Context, tenantID string) ([]CannedResponse, error)
```

- **Parâmetros:** `ctx context.Context`, `tenantID string`
- **Retornos:** `[]CannedResponse`, `error`

ListCannedResponses returns all canned responses for tenantID sorted by shortcut.

```go
func (s *SQLStore) ListConversations(ctx context.Context, tenantID string, filter ConversationFilter) ([]Conversation, string, error)
```

- **Parâmetros:** `ctx context.Context`, `tenantID string`, `filter ConversationFilter`
- **Retornos:** `[]Conversation`, `string`, `error`

ListConversations filters, sorts (most recent activity first), and paginates conversations.

```go
func (s *SQLStore) ListInboxes(ctx context.Context, tenantID string) ([]Inbox, error)
```

- **Parâmetros:** `ctx context.Context`, `tenantID string`
- **Retornos:** `[]Inbox`, `error`

ListInboxes returns all inboxes for tenantID sorted by CreatedAt ascending.

```go
func (s *SQLStore) ListMessages(ctx context.Context, tenantID, conversationID string, filter MessageFilter) ([]Message, error)
```

- **Parâmetros:** `ctx context.Context`, `tenantID string`, `conversationID string`, `filter MessageFilter`
- **Retornos:** `[]Message`, `error`

ListMessages returns messages in chronological order for conversationID.

```go
func (s *SQLStore) ListRatings(ctx context.Context, tenantID string, from, to time.Time) ([]Rating, error)
```

- **Parâmetros:** `ctx context.Context`, `tenantID string`, `from time.Time`, `to time.Time`
- **Retornos:** `[]Rating`, `error`

ListRatings returns ratings created within [from, to] (if non-zero).

```go
func (s *SQLStore) ListReactions(ctx context.Context, tenantID, messageID string) ([]Reaction, error)
```

- **Parâmetros:** `ctx context.Context`, `tenantID string`, `messageID string`
- **Retornos:** `[]Reaction`, `error`

ListReactions returns all reactions for a message sorted by CreatedAt ascending.

```go
func (s *SQLStore) ListSummaries(ctx context.Context, tenantID, conversationID string) ([]ConversationSummary, error)
```

- **Parâmetros:** `ctx context.Context`, `tenantID string`, `conversationID string`
- **Retornos:** `[]ConversationSummary`, `error`

ListSummaries returns summaries for a conversation in chronological order.

```go
func (s *SQLStore) RemoveReaction(ctx context.Context, tenantID, messageID, emoji, actorID string) error
```

- **Parâmetros:** `ctx context.Context`, `tenantID string`, `messageID string`, `emoji string`, `actorID string`
- **Retornos:** `error`

RemoveReaction removes a reaction idempotently.

```go
func (s *SQLStore) SaveAssignment(ctx context.Context, rec AssignmentRecord) (AssignmentRecord, error)
```

- **Parâmetros:** `ctx context.Context`, `rec AssignmentRecord`
- **Retornos:** `AssignmentRecord`, `error`

SaveAssignment stores an assignment audit record.

```go
func (s *SQLStore) SaveMessage(ctx context.Context, msg Message) (Message, bool, error)
```

- **Parâmetros:** `ctx context.Context`, `msg Message`
- **Retornos:** `Message`, `bool`, `error`

SaveMessage persists a message idempotently by (ConversationID, ExternalID).

```go
func (s *SQLStore) SaveRating(ctx context.Context, r Rating) (Rating, error)
```

- **Parâmetros:** `ctx context.Context`, `r Rating`
- **Retornos:** `Rating`, `error`

SaveRating stores or updates the CSAT rating for a conversation.

```go
func (s *SQLStore) SaveSummary(ctx context.Context, summary ConversationSummary) (ConversationSummary, error)
```

- **Parâmetros:** `ctx context.Context`, `summary ConversationSummary`
- **Retornos:** `ConversationSummary`, `error`

SaveSummary stores a conversation summary or compaction record.

```go
func (s *SQLStore) SearchMessages(ctx context.Context, tenantID, query string, filter MessageSearchFilter) ([]Message, error)
```

- **Parâmetros:** `ctx context.Context`, `tenantID string`, `query string`, `filter MessageSearchFilter`
- **Retornos:** `[]Message`, `error`

SearchMessages searches messages within tenantID by substring query and filter.

```go
func (s *SQLStore) UpdateCannedResponse(ctx context.Context, cr CannedResponse) (CannedResponse, error)
```

- **Parâmetros:** `ctx context.Context`, `cr CannedResponse`
- **Retornos:** `CannedResponse`, `error`

UpdateCannedResponse updates an existing canned response.

```go
func (s *SQLStore) UpdateConversation(ctx context.Context, conv Conversation) (Conversation, error)
```

- **Parâmetros:** `ctx context.Context`, `conv Conversation`
- **Retornos:** `Conversation`, `error`

UpdateConversation replaces an existing conversation within tenantID.

```go
func (s *SQLStore) UpdateMessage(ctx context.Context, msg Message) (Message, error)
```

- **Parâmetros:** `ctx context.Context`, `msg Message`
- **Retornos:** `Message`, `error`

UpdateMessage replaces mutable fields of a message within tenantID.

```go
func (s *SQLStore) UpdateMessageStatus(ctx context.Context, tenantID, id string, status MessageStatus) (Message, error)
```

- **Parâmetros:** `ctx context.Context`, `tenantID string`, `id string`, `status MessageStatus`
- **Retornos:** `Message`, `error`

UpdateMessageStatus updates the delivery status of a message within tenantID.

```go
func (s *SQLStore) UpsertConversation(ctx context.Context, conv Conversation) (Conversation, bool, error)
```

- **Parâmetros:** `ctx context.Context`, `conv Conversation`
- **Retornos:** `Conversation`, `bool`, `error`

UpsertConversation inserts or updates a conversation keyed by (InboxID, ExternalID).

#### `type SendMediaRequest` (struct)

```go
type SendMediaRequest struct {
	InboxExternalID        string
	ConversationExternalID string
	Kind                   MessageKind
	Media                  MediaAttachment
	ReplyToExternalID      string
	Metadata               map[string]string
}
```

SendMediaRequest carries the parameters required to dispatch a media message
through a channel Provider.

**Campos:**

- `InboxExternalID` (`string`)
- `ConversationExternalID` (`string`)
- `Kind` (`MessageKind`)
- `Media` (`MediaAttachment`)
- `ReplyToExternalID` (`string`)
- `Metadata` (`map[string]string`)

#### `type SendResult` (struct)

```go
type SendResult struct {
	ExternalID string
	Status     MessageStatus
	SentAt     time.Time
	Metadata   map[string]string
}
```

SendResult is returned by a Provider after dispatching an outbound message.

**Campos:**

- `ExternalID` (`string`)
- `Status` (`MessageStatus`)
- `SentAt` (`time.Time`)
- `Metadata` (`map[string]string`)

#### `type SendTextRequest` (struct)

```go
type SendTextRequest struct {
	InboxExternalID        string
	ConversationExternalID string
	Body                   string
	ReplyToExternalID      string
	Metadata               map[string]string
}
```

SendTextRequest carries the parameters required to dispatch a text message
through a channel Provider.

**Campos:**

- `InboxExternalID` (`string`)
- `ConversationExternalID` (`string`)
- `Body` (`string`)
- `ReplyToExternalID` (`string`)
- `Metadata` (`map[string]string`)

#### `type SentimentEvent` (struct)

```go
type SentimentEvent struct {
	TenantID       string          `json:"tenant_id"`
	ConversationID string          `json:"conversation_id"`
	Sentiment      SentimentResult `json:"sentiment"`
}
```

SentimentEvent is published on EventSentimentUpdated when sentiment is analyzed.

**Campos:**

- `TenantID` (`string`) — tag ``json:"tenant_id"``
- `ConversationID` (`string`) — tag ``json:"conversation_id"``
- `Sentiment` (`SentimentResult`) — tag ``json:"sentiment"``

#### `type SentimentLabel` (named)

```go
type SentimentLabel string
```

SentimentLabel classifies the emotional tone or urgency of a conversation.

**Métodos:**

```go
func (l SentimentLabel) Valid() bool
```

- **Retornos:** `bool`

Valid reports whether l is a supported SentimentLabel.

#### `type SentimentResult` (struct)

```go
type SentimentResult struct {
	Label      SentimentLabel `json:"label"`
	Score      float64        `json:"score"`
	Confidence float64        `json:"confidence"`
	Topics     []string       `json:"topics,omitempty"`
	AnalyzedAt time.Time      `json:"analyzed_at"`
}
```

SentimentResult holds the output of a conversation sentiment analysis.

**Campos:**

- `Label` (`SentimentLabel`) — tag ``json:"label"``
- `Score` (`float64`) — tag ``json:"score"``
- `Confidence` (`float64`) — tag ``json:"confidence"``
- `Topics` (`[]string`) — tag ``json:"topics,omitempty"``
- `AnalyzedAt` (`time.Time`) — tag ``json:"analyzed_at"``

**Métodos:**

```go
func (s *SentimentResult) Clone() *SentimentResult
```

- **Retornos:** `*SentimentResult`

Clone returns a deep copy of SentimentResult.

#### `type Service` (struct)

```go
type Service struct {
	store       Store
	bus         *events.Bus
	contactSync ContactSyncFunc
	clock       func() time.Time
	idGen       func(prefix string) string
	seq         atomic.Uint64
	rrSeq       atomic.Uint64

	mu            sync.RWMutex
	providers     map[string]Provider
	analyzer      Analyzer
	slaPolicy     SLAPolicy
	businessHours BusinessHours
}
```

Service coordinates multi-tenant omnichannel chat operations in fail-closed mode.

**Construtores:**

```go
func NewService(store Store, opts ...Option) *Service
```

- **Parâmetros:** `store Store`, `opts ...Option`
- **Retornos:** `*Service`

NewService creates a new chat Service backed by store.
If store is nil, an in-memory MemoryStore is created automatically.

**Métodos:**

```go
func (s *Service) AddInternalNote(ctx context.Context, conversationID, body string) (Message, error)
```

- **Parâmetros:** `ctx context.Context`, `conversationID string`, `body string`
- **Retornos:** `Message`, `error`

AddInternalNote records a private agent note (KindNote, Internal: true) on a
conversation without calling any external Provider.

```go
func (s *Service) AddReaction(ctx context.Context, messageID, emoji, actorID string) (Reaction, bool, error)
```

- **Parâmetros:** `ctx context.Context`, `messageID string`, `emoji string`, `actorID string`
- **Retornos:** `Reaction`, `bool`, `error`

AddReaction adds an emoji reaction to a message idempotently.

```go
func (s *Service) AddWatcher(ctx context.Context, conversationID, watcherID string) (Conversation, error)
```

- **Parâmetros:** `ctx context.Context`, `conversationID string`, `watcherID string`
- **Retornos:** `Conversation`, `error`

AddWatcher adds a watcher/observer ID to a conversation idempotently.

```go
func (s *Service) AnalyzeConversationSentiment(ctx context.Context, conversationID string) (SentimentResult, error)
```

- **Parâmetros:** `ctx context.Context`, `conversationID string`
- **Retornos:** `SentimentResult`, `error`

AnalyzeConversationSentiment runs the configured Analyzer on a conversation's
messages, stores the result on Conversation.Sentiment, and publishes EventSentimentUpdated.

```go
func (s *Service) Assign(ctx context.Context, conversationID, assigneeID string) (Conversation, error)
```

- **Parâmetros:** `ctx context.Context`, `conversationID string`, `assigneeID string`
- **Retornos:** `Conversation`, `error`

Assign sets the AssigneeID of a conversation and publishes chat.conversation.updated.

```go
func (s *Service) AutoAssign(ctx context.Context, conversationID string, candidates []string, strategy RoutingStrategy) (Conversation, error)
```

- **Parâmetros:** `ctx context.Context`, `conversationID string`, `candidates []string`, `strategy RoutingStrategy`
- **Retornos:** `Conversation`, `error`

AutoAssign automatically assigns a conversation to one of candidates using
RoutingRoundRobin or RoutingLeastLoad.

```go
func (s *Service) CheckSLAs(ctx context.Context) ([]Conversation, error)
```

- **Parâmetros:** `ctx context.Context`
- **Retornos:** `[]Conversation`, `error`

CheckSLAs evaluates open/pending conversations against the configured SLAPolicy,
marks breached conversations, and publishes EventSLABreached.

```go
func (s *Service) CompactHistory(ctx context.Context, conversationID string, before time.Time) (ConversationSummary, int, error)
```

- **Parâmetros:** `ctx context.Context`, `conversationID string`, `before time.Time`
- **Retornos:** `ConversationSummary`, `int`, `error`

CompactHistory consolidates non-compacted messages sent before `before` into a
persisted ConversationSummary (Compacted: true) and marks each message in the
batch as Compacted with CompactedSummaryID set.

```go
func (s *Service) CreateCannedResponse(ctx context.Context, cr CannedResponse) (CannedResponse, error)
```

- **Parâmetros:** `ctx context.Context`, `cr CannedResponse`
- **Retornos:** `CannedResponse`, `error`

CreateCannedResponse creates a new reusable /shortcut macro for the active tenant.

```go
func (s *Service) CreateInbox(ctx context.Context, inbox Inbox) (Inbox, error)
```

- **Parâmetros:** `ctx context.Context`, `inbox Inbox`
- **Retornos:** `Inbox`, `error`

CreateInbox creates a new tenant-scoped channel inbox.

```go
func (s *Service) DeleteCannedResponse(ctx context.Context, id string) error
```

- **Parâmetros:** `ctx context.Context`, `id string`
- **Retornos:** `error`

DeleteCannedResponse deletes a canned response by ID.

```go
func (s *Service) DeleteMessage(ctx context.Context, messageID string) (Message, error)
```

- **Parâmetros:** `ctx context.Context`, `messageID string`
- **Retornos:** `Message`, `error`

DeleteMessage soft-deletes a message by setting DeletedAt.

```go
func (s *Service) EditMessage(ctx context.Context, messageID, newBody string) (Message, error)
```

- **Parâmetros:** `ctx context.Context`, `messageID string`, `newBody string`
- **Retornos:** `Message`, `error`

EditMessage updates the body of a message and records EditedAt.

```go
func (s *Service) EmitPresence(ctx context.Context, conversationID string, state PresenceState) error
```

- **Parâmetros:** `ctx context.Context`, `conversationID string`, `state PresenceState`
- **Retornos:** `error`

EmitPresence sends a presence indicator via the registered Provider (when
present) and publishes chat.presence.changed on the event bus.

```go
func (s *Service) GetCannedResponse(ctx context.Context, id string) (CannedResponse, error)
```

- **Parâmetros:** `ctx context.Context`, `id string`
- **Retornos:** `CannedResponse`, `error`

GetCannedResponse retrieves a canned response by ID.

```go
func (s *Service) GetCannedResponseByShortcut(ctx context.Context, shortcut string) (CannedResponse, error)
```

- **Parâmetros:** `ctx context.Context`, `shortcut string`
- **Retornos:** `CannedResponse`, `error`

GetCannedResponseByShortcut retrieves a canned response by /shortcut.

```go
func (s *Service) GetConversation(ctx context.Context, id string) (Conversation, error)
```

- **Parâmetros:** `ctx context.Context`, `id string`
- **Retornos:** `Conversation`, `error`

GetConversation retrieves a conversation by ID for the active tenant.

```go
func (s *Service) GetInbox(ctx context.Context, id string) (Inbox, error)
```

- **Parâmetros:** `ctx context.Context`, `id string`
- **Retornos:** `Inbox`, `error`

GetInbox retrieves an inbox by ID for the active tenant.

```go
func (s *Service) GetMetrics(ctx context.Context, from, to time.Time) (Metrics, error)
```

- **Parâmetros:** `ctx context.Context`, `from time.Time`, `to time.Time`
- **Retornos:** `Metrics`, `error`

GetMetrics aggregates conversation, message, SLA, and CSAT metrics for the active tenant
within [from, to] (zero bounds are unbounded).

```go
func (s *Service) GetRating(ctx context.Context, conversationID string) (Rating, error)
```

- **Parâmetros:** `ctx context.Context`, `conversationID string`
- **Retornos:** `Rating`, `error`

GetRating retrieves the CSAT rating for a conversation.

```go
func (s *Service) HandoffToAI(ctx context.Context, conversationID, aiAgentID, reason string) (Conversation, AssignmentRecord, error)
```

- **Parâmetros:** `ctx context.Context`, `conversationID string`, `aiAgentID string`, `reason string`
- **Retornos:** `Conversation`, `AssignmentRecord`, `error`

HandoffToAI transfers a conversation to an AI agent.

```go
func (s *Service) HandoffToHuman(ctx context.Context, conversationID, humanID, reason string) (Conversation, AssignmentRecord, error)
```

- **Parâmetros:** `ctx context.Context`, `conversationID string`, `humanID string`, `reason string`
- **Retornos:** `Conversation`, `AssignmentRecord`, `error`

HandoffToHuman transfers a conversation to a human agent.

```go
func (s *Service) IsWithinBusinessHours(at time.Time) bool
```

- **Parâmetros:** `at time.Time`
- **Retornos:** `bool`

IsWithinBusinessHours reports whether at falls inside the service's configured BusinessHours.

```go
func (s *Service) ListAssignments(ctx context.Context, conversationID string) ([]AssignmentRecord, error)
```

- **Parâmetros:** `ctx context.Context`, `conversationID string`
- **Retornos:** `[]AssignmentRecord`, `error`

ListAssignments returns the assignment/handoff audit trail for a conversation.

```go
func (s *Service) ListCannedResponses(ctx context.Context) ([]CannedResponse, error)
```

- **Parâmetros:** `ctx context.Context`
- **Retornos:** `[]CannedResponse`, `error`

ListCannedResponses returns all canned responses for the active tenant.

```go
func (s *Service) ListConversations(ctx context.Context, filter ConversationFilter) ([]Conversation, string, error)
```

- **Parâmetros:** `ctx context.Context`, `filter ConversationFilter`
- **Retornos:** `[]Conversation`, `string`, `error`

ListConversations lists conversations matching filter for the active tenant.

```go
func (s *Service) ListInboxes(ctx context.Context) ([]Inbox, error)
```

- **Parâmetros:** `ctx context.Context`
- **Retornos:** `[]Inbox`, `error`

ListInboxes lists all inboxes belonging to the active tenant.

```go
func (s *Service) ListMessages(ctx context.Context, conversationID string, filter MessageFilter) ([]Message, error)
```

- **Parâmetros:** `ctx context.Context`, `conversationID string`, `filter MessageFilter`
- **Retornos:** `[]Message`, `error`

ListMessages lists messages for a conversation in chronological order.

```go
func (s *Service) ListReactions(ctx context.Context, messageID string) ([]Reaction, error)
```

- **Parâmetros:** `ctx context.Context`, `messageID string`
- **Retornos:** `[]Reaction`, `error`

ListReactions lists all reactions on a message.

```go
func (s *Service) ListSummaries(ctx context.Context, conversationID string) ([]ConversationSummary, error)
```

- **Parâmetros:** `ctx context.Context`, `conversationID string`
- **Retornos:** `[]ConversationSummary`, `error`

ListSummaries returns all persisted summaries for a conversation.

```go
func (s *Service) MarkRead(ctx context.Context, conversationID, lastMessageExternalID string) (Conversation, error)
```

- **Parâmetros:** `ctx context.Context`, `conversationID string`, `lastMessageExternalID string`
- **Retornos:** `Conversation`, `error`

MarkRead resets UnreadCount to 0, notifies the registered Provider if present,
and publishes chat.conversation.updated.

```go
func (s *Service) ReceiveMessage(ctx context.Context, msg Message) (Message, bool, error)
```

- **Parâmetros:** `ctx context.Context`, `msg Message`
- **Retornos:** `Message`, `bool`, `error`

ReceiveMessage ingests an inbound message idempotently by ExternalID.
When newly stored, it increments UnreadCount, updates LastMessageAt and
LastMessagePreview, and publishes chat.message.received on the event bus.

```go
func (s *Service) RegisterProvider(inboxID string, p Provider)
```

- **Parâmetros:** `inboxID string`, `p Provider`

RegisterProvider binds a channel Provider to an inboxID.
Passing nil removes any previously registered provider for inboxID.

```go
func (s *Service) RemoveReaction(ctx context.Context, messageID, emoji, actorID string) error
```

- **Parâmetros:** `ctx context.Context`, `messageID string`, `emoji string`, `actorID string`
- **Retornos:** `error`

RemoveReaction removes an emoji reaction from a message idempotently.

```go
func (s *Service) RemoveWatcher(ctx context.Context, conversationID, watcherID string) (Conversation, error)
```

- **Parâmetros:** `ctx context.Context`, `conversationID string`, `watcherID string`
- **Retornos:** `Conversation`, `error`

RemoveWatcher removes a watcher/observer ID from a conversation idempotently.

```go
func (s *Service) SearchMessages(ctx context.Context, query string, filter MessageSearchFilter) ([]Message, error)
```

- **Parâmetros:** `ctx context.Context`, `query string`, `filter MessageSearchFilter`
- **Retornos:** `[]Message`, `error`

SearchMessages searches tenant messages matching query and filter.

```go
func (s *Service) SendMessage(ctx context.Context, msg Message) (Message, error)
```

- **Parâmetros:** `ctx context.Context`, `msg Message`
- **Retornos:** `Message`, `error`

SendMessage dispatches an outbound message for a conversation.
If a Provider is registered for the conversation's inbox, it calls SendMedia
(when Media is non-nil) or SendText; otherwise the message is persisted with
status MsgQueued. Publishes chat.message.sent on the event bus.

```go
func (s *Service) SubmitRating(ctx context.Context, conversationID string, score int, comment string) (Rating, error)
```

- **Parâmetros:** `ctx context.Context`, `conversationID string`, `score int`, `comment string`
- **Retornos:** `Rating`, `error`

SubmitRating records a CSAT score (1..5) and optional comment for a conversation.

```go
func (s *Service) SummarizeConversation(ctx context.Context, conversationID string) (ConversationSummary, error)
```

- **Parâmetros:** `ctx context.Context`, `conversationID string`
- **Retornos:** `ConversationSummary`, `error`

SummarizeConversation generates and persists a ConversationSummary using the configured Analyzer.

```go
func (s *Service) Transfer(ctx context.Context, conversationID, toAssigneeID string, toKind AssigneeKind, reason string) (Conversation, AssignmentRecord, error)
```

- **Parâmetros:** `ctx context.Context`, `conversationID string`, `toAssigneeID string`, `toKind AssigneeKind`, `reason string`
- **Retornos:** `Conversation`, `AssignmentRecord`, `error`

Transfer assigns a conversation to a human, AI agent, or team, recording an
AssignmentRecord and publishing EventConversationAssigned and EventConversationUpdated.

```go
func (s *Service) UpdateCannedResponse(ctx context.Context, cr CannedResponse) (CannedResponse, error)
```

- **Parâmetros:** `ctx context.Context`, `cr CannedResponse`
- **Retornos:** `CannedResponse`, `error`

UpdateCannedResponse updates an existing canned response.

```go
func (s *Service) UpdateMessageStatus(ctx context.Context, messageID string, status MessageStatus) (Message, error)
```

- **Parâmetros:** `ctx context.Context`, `messageID string`, `status MessageStatus`
- **Retornos:** `Message`, `error`

UpdateMessageStatus updates a message's delivery status and publishes chat.message.status.

```go
func (s *Service) UpdateStatus(ctx context.Context, conversationID string, status ConversationStatus) (Conversation, error)
```

- **Parâmetros:** `ctx context.Context`, `conversationID string`, `status ConversationStatus`
- **Retornos:** `Conversation`, `error`

UpdateStatus transitions a conversation's status and publishes chat.conversation.updated.

```go
func (s *Service) UpsertConversation(ctx context.Context, conv Conversation) (Conversation, bool, error)
```

- **Parâmetros:** `ctx context.Context`, `conv Conversation`
- **Retornos:** `Conversation`, `bool`, `error`

UpsertConversation creates or updates a conversation for an inbox.
It normalizes Participant.Phone and Participant.Handle and invokes the
configured ContactSyncFunc when ContactID is not yet populated.

#### `type Store` (interface)

```go
type Store interface {
	CreateInbox(ctx context.Context, inbox Inbox) (Inbox, error)
	GetInbox(ctx context.Context, tenantID, id string) (Inbox, error)
	GetInboxByExternalID(ctx context.Context, tenantID string, channel ChannelKind, externalID string) (Inbox, error)
	ListInboxes(ctx context.Context, tenantID string) ([]Inbox, error)

	UpsertConversation(ctx context.Context, conv Conversation) (Conversation, bool, error)
	GetConversation(ctx context.Context, tenantID, id string) (Conversation, error)
	GetConversationByExternalID(ctx context.Context, tenantID, inboxID, externalID string) (Conversation, error)
	UpdateConversation(ctx context.Context, conv Conversation) (Conversation, error)
	ListConversations(ctx context.Context, tenantID string, filter ConversationFilter) ([]Conversation, string, error)

	SaveMessage(ctx context.Context, msg Message) (Message, bool, error)
	GetMessage(ctx context.Context, tenantID, id string) (Message, error)
	GetMessageByExternalID(ctx context.Context, tenantID, conversationID, externalID string) (Message, error)
	UpdateMessageStatus(ctx context.Context, tenantID, id string, status MessageStatus) (Message, error)
	ListMessages(ctx context.Context, tenantID, conversationID string, filter MessageFilter) ([]Message, error)
}
```

Store defines the persistence contract for multi-tenant chat state.
Every method receives tenantID explicitly to enforce tenant isolation.

**Métodos da interface:**

- `CreateInbox` (`func(ctx context.Context, inbox Inbox) (Inbox, error)`)
- `GetInbox` (`func(ctx context.Context, tenantID, id string) (Inbox, error)`)
- `GetInboxByExternalID` (`func(ctx context.Context, tenantID string, channel ChannelKind, externalID string) (Inbox, error)`)
- `ListInboxes` (`func(ctx context.Context, tenantID string) ([]Inbox, error)`)
- `UpsertConversation` (`func(ctx context.Context, conv Conversation) (Conversation, bool, error)`)
- `GetConversation` (`func(ctx context.Context, tenantID, id string) (Conversation, error)`)
- `GetConversationByExternalID` (`func(ctx context.Context, tenantID, inboxID, externalID string) (Conversation, error)`)
- `UpdateConversation` (`func(ctx context.Context, conv Conversation) (Conversation, error)`)
- `ListConversations` (`func(ctx context.Context, tenantID string, filter ConversationFilter) ([]Conversation, string, error)`)
- `SaveMessage` (`func(ctx context.Context, msg Message) (Message, bool, error)`)
- `GetMessage` (`func(ctx context.Context, tenantID, id string) (Message, error)`)
- `GetMessageByExternalID` (`func(ctx context.Context, tenantID, conversationID, externalID string) (Message, error)`)
- `UpdateMessageStatus` (`func(ctx context.Context, tenantID, id string, status MessageStatus) (Message, error)`)
- `ListMessages` (`func(ctx context.Context, tenantID, conversationID string, filter MessageFilter) ([]Message, error)`)

#### `type SuiteStore` (interface)

```go
type SuiteStore interface {
	Store

	UpdateMessage(ctx context.Context, msg Message) (Message, error)
	SearchMessages(ctx context.Context, tenantID, query string, filter MessageSearchFilter) ([]Message, error)

	AddReaction(ctx context.Context, reaction Reaction) (Reaction, bool, error)
	RemoveReaction(ctx context.Context, tenantID, messageID, emoji, actorID string) error
	ListReactions(ctx context.Context, tenantID, messageID string) ([]Reaction, error)

	SaveAssignment(ctx context.Context, rec AssignmentRecord) (AssignmentRecord, error)
	ListAssignments(ctx context.Context, tenantID, conversationID string) ([]AssignmentRecord, error)

	SaveSummary(ctx context.Context, summary ConversationSummary) (ConversationSummary, error)
	ListSummaries(ctx context.Context, tenantID, conversationID string) ([]ConversationSummary, error)

	CreateCannedResponse(ctx context.Context, cr CannedResponse) (CannedResponse, error)
	GetCannedResponse(ctx context.Context, tenantID, id string) (CannedResponse, error)
	GetCannedResponseByShortcut(ctx context.Context, tenantID, shortcut string) (CannedResponse, error)
	UpdateCannedResponse(ctx context.Context, cr CannedResponse) (CannedResponse, error)
	DeleteCannedResponse(ctx context.Context, tenantID, id string) error
	ListCannedResponses(ctx context.Context, tenantID string) ([]CannedResponse, error)

	SaveRating(ctx context.Context, rating Rating) (Rating, error)
	GetRating(ctx context.Context, tenantID, conversationID string) (Rating, error)
	ListRatings(ctx context.Context, tenantID string, from, to time.Time) ([]Rating, error)
}
```

SuiteStore extends Store with persistence methods for reactions, assignments,
summaries, canned responses, ratings, message updates, and message search.
Both MemoryStore and SQLStore implement SuiteStore.

**Métodos da interface:**

- `Store` (`embedded`)
- `UpdateMessage` (`func(ctx context.Context, msg Message) (Message, error)`)
- `SearchMessages` (`func(ctx context.Context, tenantID, query string, filter MessageSearchFilter) ([]Message, error)`)
- `AddReaction` (`func(ctx context.Context, reaction Reaction) (Reaction, bool, error)`)
- `RemoveReaction` (`func(ctx context.Context, tenantID, messageID, emoji, actorID string) error`)
- `ListReactions` (`func(ctx context.Context, tenantID, messageID string) ([]Reaction, error)`)
- `SaveAssignment` (`func(ctx context.Context, rec AssignmentRecord) (AssignmentRecord, error)`)
- `ListAssignments` (`func(ctx context.Context, tenantID, conversationID string) ([]AssignmentRecord, error)`)
- `SaveSummary` (`func(ctx context.Context, summary ConversationSummary) (ConversationSummary, error)`)
- `ListSummaries` (`func(ctx context.Context, tenantID, conversationID string) ([]ConversationSummary, error)`)
- `CreateCannedResponse` (`func(ctx context.Context, cr CannedResponse) (CannedResponse, error)`)
- `GetCannedResponse` (`func(ctx context.Context, tenantID, id string) (CannedResponse, error)`)
- `GetCannedResponseByShortcut` (`func(ctx context.Context, tenantID, shortcut string) (CannedResponse, error)`)
- `UpdateCannedResponse` (`func(ctx context.Context, cr CannedResponse) (CannedResponse, error)`)
- `DeleteCannedResponse` (`func(ctx context.Context, tenantID, id string) error`)
- `ListCannedResponses` (`func(ctx context.Context, tenantID string) ([]CannedResponse, error)`)
- `SaveRating` (`func(ctx context.Context, rating Rating) (Rating, error)`)
- `GetRating` (`func(ctx context.Context, tenantID, conversationID string) (Rating, error)`)
- `ListRatings` (`func(ctx context.Context, tenantID string, from, to time.Time) ([]Rating, error)`)

