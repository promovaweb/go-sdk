# Referência Completa de API — `github.com/promovaweb/go-sdk/infra/notify`

> Gerado automaticamente via AST por `gosdk apidoc --write`. Não edite manualmente.

- Voltar para o guia do módulo: [README.md](./README.md)
- Resumo: 1 pacote(s), 22 tipo(s), 12 função(ões), 38 método(s), 0 constante(s), 7 variável(is)

## Pacote `notify`

```go
import "github.com/promovaweb/go-sdk/infra/notify"
```

Package notify provides decoupled multi-channel notification routing
built exclusively with the Go standard library.

### Variáveis e Erros

- `ErrDuplicateChannel`: ErrDuplicateChannel is returned when registering a channel name that already exists.
- `ErrInvalidChannel`: ErrInvalidChannel is returned when a Channel is nil or has an empty name.
- `ErrInvalidNotification`: ErrInvalidNotification is returned when a Notification fails validation.
- `ErrNoChannels`: ErrNoChannels is returned when Dispatch is called with no target channels available.
- `ErrNotFound`: ErrNotFound is returned when a notification record is not found in the store.
- `ErrStoreNotConfigured`: ErrStoreNotConfigured is returned when an in-app store method is called on a Router without a Store.
- `ErrUnknownChannel`: ErrUnknownChannel is returned when a requested channel is not registered in the router.

### Funções

```go
func Migrations() fs.FS
```

- **Retornos:** `fs.FS`

Migrations returns an fs.FS containing the embedded SQL migration files
for notification persistence.

### Tipos

#### `type Channel` (interface)

```go
type Channel interface {
	// Name returns the unique identifier of the channel (for example, "email", "whatsapp", "webhook").
	Name() string

	// Send delivers the notification to the recipient using the channel transport.
	Send(ctx context.Context, recipient Recipient, n Notification) error
}
```

Channel defines a delivery transport capable of sending notifications to a recipient.

**Métodos da interface:**

- `Name` (`func() string`): Name returns the unique identifier of the channel (for example, "email", "whatsapp", "webhook").
- `Send` (`func(ctx context.Context, recipient Recipient, n Notification) error`): Send delivers the notification to the recipient using the channel transport.

#### `type ChannelResult` (struct)

```go
type ChannelResult struct {
	Channel  string        `json:"channel"`
	Duration time.Duration `json:"duration"`
	Err      error         `json:"-"`
}
```

ChannelResult captures the outcome of dispatching a notification to a single channel.

**Campos:**

- `Channel` (`string`) — tag ``json:"channel"``
- `Duration` (`time.Duration`) — tag ``json:"duration"``
- `Err` (`error`) — tag ``json:"-"``

#### `type Delivery` (struct)

```go
type Delivery struct {
	Recipient    Recipient
	Notification Notification
	SentAt       time.Time
}
```

Delivery records a notification delivered to a MemoryChannel.

**Campos:**

- `Recipient` (`Recipient`)
- `Notification` (`Notification`)
- `SentAt` (`time.Time`)

#### `type DeliveryResult` (struct)

```go
type DeliveryResult struct {
	Channel string    `json:"channel"`
	Sent    bool      `json:"sent"`
	Error   string    `json:"error,omitempty"`
	SentAt  time.Time `json:"sent_at,omitempty"`
}
```

DeliveryResult records the delivery outcome for a single channel.

**Campos:**

- `Channel` (`string`) — tag ``json:"channel"``
- `Sent` (`bool`) — tag ``json:"sent"``
- `Error` (`string`) — tag ``json:"error,omitempty"``
- `SentAt` (`time.Time`) — tag ``json:"sent_at,omitempty"``

#### `type DispatchReport` (struct)

```go
type DispatchReport struct {
	NotificationID string          `json:"notification_id,omitempty"`
	Results        []ChannelResult `json:"results"`
}
```

DispatchReport summarizes the results of a Router.Dispatch call across all targeted channels.

**Campos:**

- `NotificationID` (`string`) — tag ``json:"notification_id,omitempty"``
- `Results` (`[]ChannelResult`) — tag ``json:"results"``

**Métodos:**

```go
func (r DispatchReport) AllSucceeded() bool
```

- **Retornos:** `bool`

AllSucceeded reports whether at least one channel was targeted and all succeeded.

```go
func (r DispatchReport) Failed() int
```

- **Retornos:** `int`

Failed returns the number of channels that failed to deliver the notification.

```go
func (r DispatchReport) Succeeded() int
```

- **Retornos:** `int`

Succeeded returns the number of channels that delivered the notification without error.

#### `type Filter` (struct)

```go
type Filter struct {
	TenantID    string
	RecipientID string
	Category    string
	Severity    Severity
	UnreadOnly  bool
	Limit       int
	Offset      int
}
```

Filter defines query parameters for listing persisted notifications.

**Campos:**

- `TenantID` (`string`)
- `RecipientID` (`string`)
- `Category` (`string`)
- `Severity` (`Severity`)
- `UnreadOnly` (`bool`)
- `Limit` (`int`)
- `Offset` (`int`)

#### `type FuncChannel` (struct)

```go
type FuncChannel struct {
	name string
	fn   func(ctx context.Context, recipient Recipient, n Notification) error
}
```

FuncChannel is a lightweight Channel adapter backed by a function.

**Construtores:**

```go
func NewFuncChannel(name string, fn func(ctx context.Context, recipient Recipient, n Notification) error) *FuncChannel
```

- **Parâmetros:** `name string`, `fn func(ctx context.Context, recipient Recipient, n Notification) error`
- **Retornos:** `*FuncChannel`

NewFuncChannel creates a FuncChannel with the given name and send function.

**Métodos:**

```go
func (c *FuncChannel) Name() string
```

- **Retornos:** `string`

Name returns the channel name.

```go
func (c *FuncChannel) Send(ctx context.Context, recipient Recipient, n Notification) error
```

- **Parâmetros:** `ctx context.Context`, `recipient Recipient`, `n Notification`
- **Retornos:** `error`

Send invokes the underlying send function.

#### `type Level` (named)

```go
type Level string
```

Level represents the severity or intent of a notification.

**Métodos:**

```go
func (l Level) Valid() bool
```

- **Retornos:** `bool`

Valid reports whether l is one of the recognized notification levels.

#### `type MemoryChannel` (struct)

```go
type MemoryChannel struct {
	mu         sync.RWMutex
	name       string
	deliveries []Delivery
	err        error
}
```

MemoryChannel is a thread-safe in-memory Channel implementation intended for tests and local development.

**Construtores:**

```go
func NewMemoryChannel(name string) *MemoryChannel
```

- **Parâmetros:** `name string`
- **Retornos:** `*MemoryChannel`

NewMemoryChannel creates a new MemoryChannel with the given name.
If name is empty, it defaults to "memory".

**Métodos:**

```go
func (c *MemoryChannel) Deliveries() []Delivery
```

- **Retornos:** `[]Delivery`

Deliveries returns a defensive copy of all recorded deliveries.

```go
func (c *MemoryChannel) Name() string
```

- **Retornos:** `string`

Name returns the channel name.

```go
func (c *MemoryChannel) Reset()
```

Reset clears all recorded deliveries.

```go
func (c *MemoryChannel) Send(ctx context.Context, recipient Recipient, n Notification) error
```

- **Parâmetros:** `ctx context.Context`, `recipient Recipient`, `n Notification`
- **Retornos:** `error`

Send stores a defensive copy of the recipient and notification in memory,
or returns the configured error if SetError was called.

```go
func (c *MemoryChannel) SetError(err error)
```

- **Parâmetros:** `err error`

SetError configures an error to be returned by subsequent Send calls.
Pass nil to resume normal delivery.

#### `type MemoryStore` (struct)

```go
type MemoryStore struct {
	mu      sync.RWMutex
	records map[string]NotificationRecord
}
```

MemoryStore is a thread-safe in-memory implementation of Store.

**Construtores:**

```go
func NewMemoryStore() *MemoryStore
```

- **Retornos:** `*MemoryStore`

NewMemoryStore creates a new empty MemoryStore.

**Métodos:**

```go
func (s *MemoryStore) Get(ctx context.Context, tenantID, recipientID, id string) (NotificationRecord, error)
```

- **Parâmetros:** `ctx context.Context`, `tenantID string`, `recipientID string`, `id string`
- **Retornos:** `NotificationRecord`, `error`

Get retrieves a single NotificationRecord scoped to tenantID and recipientID.

```go
func (s *MemoryStore) List(ctx context.Context, filter Filter) ([]NotificationRecord, error)
```

- **Parâmetros:** `ctx context.Context`, `filter Filter`
- **Retornos:** `[]NotificationRecord`, `error`

List returns persisted notifications matching the provided Filter, ordered by CreatedAt descending.

```go
func (s *MemoryStore) MarkAllRead(ctx context.Context, tenantID, recipientID string) error
```

- **Parâmetros:** `ctx context.Context`, `tenantID string`, `recipientID string`
- **Retornos:** `error`

MarkAllRead marks all unread notifications for the given tenant and recipient as read.

```go
func (s *MemoryStore) MarkRead(ctx context.Context, tenantID, recipientID, id string) error
```

- **Parâmetros:** `ctx context.Context`, `tenantID string`, `recipientID string`, `id string`
- **Retornos:** `error`

MarkRead marks a single notification as read for the given tenant and recipient.

```go
func (s *MemoryStore) Save(ctx context.Context, record NotificationRecord) error
```

- **Parâmetros:** `ctx context.Context`, `record NotificationRecord`
- **Retornos:** `error`

Save stores or updates a NotificationRecord in memory.

```go
func (s *MemoryStore) UnreadCount(ctx context.Context, tenantID, recipientID string) (int, error)
```

- **Parâmetros:** `ctx context.Context`, `tenantID string`, `recipientID string`
- **Retornos:** `int`, `error`

UnreadCount returns the number of unread notifications for the given tenant and recipient.

#### `type Notification` (struct)

```go
type Notification struct {
	ID        string            `json:"id,omitempty"`
	TenantID  string            `json:"tenant_id,omitempty"`
	Category  string            `json:"category,omitempty"`
	Subject   string            `json:"subject,omitempty"`
	Body      string            `json:"body"`
	Level     Level             `json:"level,omitempty"`
	Severity  Severity          `json:"severity,omitempty"`
	Channels  []string          `json:"channels,omitempty"`
	Metadata  map[string]string `json:"metadata,omitempty"`
	CreatedAt time.Time         `json:"created_at,omitempty"`
}
```

Notification represents a message to be dispatched through one or more channels.

**Campos:**

- `ID` (`string`) — tag ``json:"id,omitempty"``
- `TenantID` (`string`) — tag ``json:"tenant_id,omitempty"``
- `Category` (`string`) — tag ``json:"category,omitempty"``
- `Subject` (`string`) — tag ``json:"subject,omitempty"``
- `Body` (`string`) — tag ``json:"body"``
- `Level` (`Level`) — tag ``json:"level,omitempty"``
- `Severity` (`Severity`) — tag ``json:"severity,omitempty"``
- `Channels` (`[]string`) — tag ``json:"channels,omitempty"``
- `Metadata` (`map[string]string`) — tag ``json:"metadata,omitempty"``
- `CreatedAt` (`time.Time`) — tag ``json:"created_at,omitempty"``

**Métodos:**

```go
func (n Notification) Clone() Notification
```

- **Retornos:** `Notification`

Clone returns a deep copy of the Notification, isolating its Channels slice and Metadata map.

```go
func (n Notification) Validate() error
```

- **Retornos:** `error`

Validate checks whether the Notification has the minimum required fields and valid values.

#### `type NotificationRecord` (struct)

```go
type NotificationRecord struct {
	ID          string                    `json:"id"`
	TenantID    string                    `json:"tenant_id,omitempty"`
	RecipientID string                    `json:"recipient_id,omitempty"`
	Category    string                    `json:"category,omitempty"`
	Title       string                    `json:"title,omitempty"`
	Body        string                    `json:"body"`
	Severity    Severity                  `json:"severity"`
	Channels    []string                  `json:"channels,omitempty"`
	Deliveries  map[string]DeliveryResult `json:"deliveries,omitempty"`
	Metadata    map[string]string         `json:"metadata,omitempty"`
	ReadAt      *time.Time                `json:"read_at,omitempty"`
	CreatedAt   time.Time                 `json:"created_at"`
}
```

NotificationRecord represents a persisted notification for in-app inbox and audit history.

**Campos:**

- `ID` (`string`) — tag ``json:"id"``
- `TenantID` (`string`) — tag ``json:"tenant_id,omitempty"``
- `RecipientID` (`string`) — tag ``json:"recipient_id,omitempty"``
- `Category` (`string`) — tag ``json:"category,omitempty"``
- `Title` (`string`) — tag ``json:"title,omitempty"``
- `Body` (`string`) — tag ``json:"body"``
- `Severity` (`Severity`) — tag ``json:"severity"``
- `Channels` (`[]string`) — tag ``json:"channels,omitempty"``
- `Deliveries` (`map[string]DeliveryResult`) — tag ``json:"deliveries,omitempty"``
- `Metadata` (`map[string]string`) — tag ``json:"metadata,omitempty"``
- `ReadAt` (`*time.Time`) — tag ``json:"read_at,omitempty"``
- `CreatedAt` (`time.Time`) — tag ``json:"created_at"``

**Métodos:**

```go
func (r NotificationRecord) Clone() NotificationRecord
```

- **Retornos:** `NotificationRecord`

Clone returns a deep copy of the NotificationRecord.

#### `type PlaceholderStyle` (named)

```go
type PlaceholderStyle int
```

PlaceholderStyle controls the SQL bind parameter syntax used by SQLStore.

#### `type Recipient` (struct)

```go
type Recipient struct {
	ID       string            `json:"id,omitempty"`
	TenantID string            `json:"tenant_id,omitempty"`
	Name     string            `json:"name,omitempty"`
	Email    string            `json:"email,omitempty"`
	Phone    string            `json:"phone,omitempty"`
	Address  map[string]string `json:"address,omitempty"`
}
```

Recipient identifies the target of a notification across one or more channels.

**Campos:**

- `ID` (`string`) — tag ``json:"id,omitempty"``
- `TenantID` (`string`) — tag ``json:"tenant_id,omitempty"``
- `Name` (`string`) — tag ``json:"name,omitempty"``
- `Email` (`string`) — tag ``json:"email,omitempty"``
- `Phone` (`string`) — tag ``json:"phone,omitempty"``
- `Address` (`map[string]string`) — tag ``json:"address,omitempty"``

**Métodos:**

```go
func (r Recipient) Clone() Recipient
```

- **Retornos:** `Recipient`

Clone returns a deep copy of the Recipient, isolating its Address map.

#### `type Router` (struct)

```go
type Router struct {
	mu       sync.RWMutex
	channels map[string]Channel
	order    []string
	store    Store
}
```

Router dispatches notifications to registered channels, isolating failures per channel.

**Construtores:**

```go
func NewRouter(channels ...Channel) (*Router, error)
```

- **Parâmetros:** `channels ...Channel`
- **Retornos:** `*Router`, `error`

NewRouter creates a Router and registers the provided channels.

**Métodos:**

```go
func (r *Router) Channels() []string
```

- **Retornos:** `[]string`

Channels returns the names of all registered channels in registration order.

```go
func (r *Router) Dispatch(ctx context.Context, recipient Recipient, n Notification) (DispatchReport, error)
```

- **Parâmetros:** `ctx context.Context`, `recipient Recipient`, `n Notification`
- **Retornos:** `DispatchReport`, `error`

Dispatch validates and sends n to all channels listed in n.Channels,
or to all registered channels if n.Channels is empty.

Partial failures do not abort delivery to the remaining channels;
all channel errors are recorded in the returned DispatchReport and
aggregated with errors.Join.

```go
func (r *Router) ListNotifications(ctx context.Context, filter Filter) ([]NotificationRecord, error)
```

- **Parâmetros:** `ctx context.Context`, `filter Filter`
- **Retornos:** `[]NotificationRecord`, `error`

ListNotifications returns persisted notifications matching filter from the configured Store.

```go
func (r *Router) MarkAllRead(ctx context.Context, tenantID, recipientID string) error
```

- **Parâmetros:** `ctx context.Context`, `tenantID string`, `recipientID string`
- **Retornos:** `error`

MarkAllRead marks all unread persisted notifications for the given tenant and recipient as read.

```go
func (r *Router) MarkRead(ctx context.Context, tenantID, recipientID, id string) error
```

- **Parâmetros:** `ctx context.Context`, `tenantID string`, `recipientID string`, `id string`
- **Retornos:** `error`

MarkRead marks a single persisted notification as read for the given tenant and recipient.

```go
func (r *Router) Register(ch Channel) error
```

- **Parâmetros:** `ch Channel`
- **Retornos:** `error`

Register adds a channel to the router.
It returns ErrInvalidChannel if ch is nil or has an empty name,
and ErrDuplicateChannel if a channel with the same name is already registered.

```go
func (r *Router) UnreadCount(ctx context.Context, tenantID, recipientID string) (int, error)
```

- **Parâmetros:** `ctx context.Context`, `tenantID string`, `recipientID string`
- **Retornos:** `int`, `error`

UnreadCount returns the number of unread persisted notifications for the given tenant and recipient.

```go
func (r *Router) WithStore(store Store) *Router
```

- **Parâmetros:** `store Store`
- **Retornos:** `*Router`

WithStore attaches a Store to the Router so every dispatched notification is
automatically persisted for in-app listing and read-state management.

#### `type SQLStore` (struct)

```go
type SQLStore struct {
	db          *sql.DB
	table       string
	placeholder PlaceholderStyle
}
```

SQLStore is a pure-Go database/sql implementation of Store (zero CGO).

**Construtores:**

```go
func NewSQLStore(db *sql.DB, opts ...SQLStoreOption) (*SQLStore, error)
```

- **Parâmetros:** `db *sql.DB`, `opts ...SQLStoreOption`
- **Retornos:** `*SQLStore`, `error`

NewSQLStore creates a new SQLStore backed by db.

**Métodos:**

```go
func (s *SQLStore) Get(ctx context.Context, tenantID, recipientID, id string) (NotificationRecord, error)
```

- **Parâmetros:** `ctx context.Context`, `tenantID string`, `recipientID string`, `id string`
- **Retornos:** `NotificationRecord`, `error`

Get retrieves a single NotificationRecord scoped to tenantID and recipientID.

```go
func (s *SQLStore) List(ctx context.Context, filter Filter) ([]NotificationRecord, error)
```

- **Parâmetros:** `ctx context.Context`, `filter Filter`
- **Retornos:** `[]NotificationRecord`, `error`

List returns persisted notifications matching filter, ordered by created_at descending.

```go
func (s *SQLStore) MarkAllRead(ctx context.Context, tenantID, recipientID string) error
```

- **Parâmetros:** `ctx context.Context`, `tenantID string`, `recipientID string`
- **Retornos:** `error`

MarkAllRead marks all unread notifications for the given tenant and recipient as read.

```go
func (s *SQLStore) MarkRead(ctx context.Context, tenantID, recipientID, id string) error
```

- **Parâmetros:** `ctx context.Context`, `tenantID string`, `recipientID string`, `id string`
- **Retornos:** `error`

MarkRead marks a single notification as read for the given tenant and recipient.

```go
func (s *SQLStore) Save(ctx context.Context, record NotificationRecord) error
```

- **Parâmetros:** `ctx context.Context`, `record NotificationRecord`
- **Retornos:** `error`

Save inserts a NotificationRecord into the database.

```go
func (s *SQLStore) UnreadCount(ctx context.Context, tenantID, recipientID string) (int, error)
```

- **Parâmetros:** `ctx context.Context`, `tenantID string`, `recipientID string`
- **Retornos:** `int`, `error`

UnreadCount returns the number of unread notifications for the given tenant and recipient.

#### `type SQLStoreOption` (named)

```go
type SQLStoreOption func(*SQLStore)
```

SQLStoreOption configures a SQLStore.

**Construtores:**

```go
func WithPlaceholderStyle(style PlaceholderStyle) SQLStoreOption
```

- **Parâmetros:** `style PlaceholderStyle`
- **Retornos:** `SQLStoreOption`

WithPlaceholderStyle configures the SQL placeholder style ('?' or '$1').

```go
func WithTableName(table string) SQLStoreOption
```

- **Parâmetros:** `table string`
- **Retornos:** `SQLStoreOption`

WithTableName sets a custom table name for SQLStore (default "notifications").

#### `type Severity` (named)

```go
type Severity string
```

Severity represents the severity level of a notification record.

**Métodos:**

```go
func (s Severity) Valid() bool
```

- **Retornos:** `bool`

Valid reports whether s is one of the recognized notification severities.

#### `type Store` (interface)

```go
type Store interface {
	Save(ctx context.Context, record NotificationRecord) error
	Get(ctx context.Context, tenantID, recipientID, id string) (NotificationRecord, error)
	List(ctx context.Context, filter Filter) ([]NotificationRecord, error)
	MarkRead(ctx context.Context, tenantID, recipientID, id string) error
	MarkAllRead(ctx context.Context, tenantID, recipientID string) error
	UnreadCount(ctx context.Context, tenantID, recipientID string) (int, error)
}
```

Store defines the persistence contract for in-app notifications.

**Métodos da interface:**

- `Save` (`func(ctx context.Context, record NotificationRecord) error`)
- `Get` (`func(ctx context.Context, tenantID, recipientID, id string) (NotificationRecord, error)`)
- `List` (`func(ctx context.Context, filter Filter) ([]NotificationRecord, error)`)
- `MarkRead` (`func(ctx context.Context, tenantID, recipientID, id string) error`)
- `MarkAllRead` (`func(ctx context.Context, tenantID, recipientID string) error`)
- `UnreadCount` (`func(ctx context.Context, tenantID, recipientID string) (int, error)`)

#### `type WebhookChannel` (struct)

```go
type WebhookChannel struct {
	name     string
	endpoint string
	client   *http.Client
	headers  map[string]string
}
```

WebhookChannel delivers notifications as JSON HTTP POST requests to a configured endpoint.

**Construtores:**

```go
func NewWebhookChannel(name, endpoint string, opts ...WebhookOption) (*WebhookChannel, error)
```

- **Parâmetros:** `name string`, `endpoint string`, `opts ...WebhookOption`
- **Retornos:** `*WebhookChannel`, `error`

NewWebhookChannel creates a new WebhookChannel targeting the given HTTP/HTTPS endpoint.

**Métodos:**

```go
func (c *WebhookChannel) Name() string
```

- **Retornos:** `string`

Name returns the channel name.

```go
func (c *WebhookChannel) Send(ctx context.Context, recipient Recipient, n Notification) error
```

- **Parâmetros:** `ctx context.Context`, `recipient Recipient`, `n Notification`
- **Retornos:** `error`

Send marshals the recipient and notification as JSON and sends an HTTP POST to the configured endpoint.

#### `type WebhookOption` (named)

```go
type WebhookOption func(*WebhookChannel)
```

WebhookOption configures a WebhookChannel.

**Construtores:**

```go
func WithHTTPClient(client *http.Client) WebhookOption
```

- **Parâmetros:** `client *http.Client`
- **Retornos:** `WebhookOption`

WithHTTPClient sets a custom http.Client for the WebhookChannel.

```go
func WithHeader(key, value string) WebhookOption
```

- **Parâmetros:** `key string`, `value string`
- **Retornos:** `WebhookOption`

WithHeader adds a single HTTP header to every webhook request.

```go
func WithHeaders(headers map[string]string) WebhookOption
```

- **Parâmetros:** `headers map[string]string`
- **Retornos:** `WebhookOption`

WithHeaders merges a map of HTTP headers into every webhook request.

#### `type WebhookPayload` (struct)

```go
type WebhookPayload struct {
	Channel      string       `json:"channel"`
	Recipient    Recipient    `json:"recipient"`
	Notification Notification `json:"notification"`
}
```

WebhookPayload is the JSON structure sent by WebhookChannel.

**Campos:**

- `Channel` (`string`) — tag ``json:"channel"``
- `Recipient` (`Recipient`) — tag ``json:"recipient"``
- `Notification` (`Notification`) — tag ``json:"notification"``

