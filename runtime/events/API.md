# Referência Completa de API — `github.com/promovaweb/go-sdk/runtime/events`

> Gerado automaticamente via AST por `gosdk apidoc --write`. Não edite manualmente.

- Voltar para o guia do módulo: [README.md](./README.md)
- Resumo: 1 pacote(s), 7 tipo(s), 16 função(ões), 8 método(s), 0 constante(s), 3 variável(is)

## Pacote `events`

```go
import "github.com/promovaweb/go-sdk/runtime/events"
```

Package events provides a thread-safe, fail-closed multi-tenant event bus
with wildcard subscriptions, per-tenant replay buffers, and a native
Server-Sent Events (SSE) HTTP handler using only the Go standard library.

### Variáveis e Erros

- `ErrBusClosed`: ErrBusClosed indicates that an operation was attempted on a closed bus.
- `ErrEmptyTopic`: ErrEmptyTopic indicates that a publish call received an empty or invalid topic.
- `ErrInvalidPattern`: ErrInvalidPattern indicates that a subscribe call received an empty or invalid pattern.

### Funções

```go
func MatchPattern(pattern, topic string) bool
```

- **Parâmetros:** `pattern string`, `topic string`
- **Retornos:** `bool`

MatchPattern reports whether topic matches pattern.

Supported wildcards:
  - "*" matches any non-empty topic.
  - A trailing ".*" (e.g. "chat.*", "chat.message.*") matches one or more
    dot-separated segments after the prefix.
  - An intermediate "*" segment (e.g. "chat.*.created") matches any single
    non-empty segment at that position.

```go
func SSEHandler(bus *Bus, pattern string, opts ...SSEOption) http.Handler
```

- **Parâmetros:** `bus *Bus`, `pattern string`, `opts ...SSEOption`
- **Retornos:** `http.Handler`

SSEHandler returns an http.Handler that streams tenant-scoped events matching
pattern using Server-Sent Events (text/event-stream).

It is fail-closed: requests without a valid tenant in r.Context() receive
403 Forbidden (or 401 Unauthorized when configured via WithUnauthorizedStatus).
Clients may send the Last-Event-ID header to replay missed events from the
tenant's ring buffer.

### Tipos

#### `type Bus` (struct)

```go
type Bus struct {
	cfg     busConfig
	seq     atomic.Uint64
	subSeq  atomic.Uint64
	dropped atomic.Int64

	mu     sync.RWMutex
	closed bool
	subs   map[string]map[uint64]*Subscription
	replay map[string]*replayRing
}
```

Bus is a thread-safe, fail-closed multi-tenant in-memory event bus.

**Construtores:**

```go
func NewBus(opts ...BusOption) *Bus
```

- **Parâmetros:** `opts ...BusOption`
- **Retornos:** `*Bus`

NewBus creates a new multi-tenant event Bus.

**Métodos:**

```go
func (b *Bus) Close()
```

Close closes the bus and all active subscriptions.

```go
func (b *Bus) Dropped() int64
```

- **Retornos:** `int64`

Dropped returns the total number of events dropped across all subscriptions.

```go
func (b *Bus) Publish(ctx context.Context, topic string, payload any, opts ...PublishOption) (Event, error)
```

- **Parâmetros:** `ctx context.Context`, `topic string`, `payload any`, `opts ...PublishOption`
- **Retornos:** `Event`, `error`

Publish publishes a new event to topic for the tenant present in ctx.
It is fail-closed: if ctx has no valid tenant, tenant.Require returns an error.
Slow subscribers never block Publish; undeliverable events increment the
subscription and bus dropped counters.

```go
func (b *Bus) Replay(ctx context.Context, pattern, lastEventID string) ([]Event, error)
```

- **Parâmetros:** `ctx context.Context`, `pattern string`, `lastEventID string`
- **Retornos:** `[]Event`, `error`

Replay returns matching events from the tenant's replay ring buffer that
occurred after lastEventID. It is fail-closed via tenant.Require(ctx).

```go
func (b *Bus) Subscribe(ctx context.Context, pattern string, opts ...SubscribeOption) (*Subscription, error)
```

- **Parâmetros:** `ctx context.Context`, `pattern string`, `opts ...SubscribeOption`
- **Retornos:** `*Subscription`, `error`

Subscribe registers a tenant-scoped subscription for events matching pattern.
It is fail-closed: if ctx has no valid tenant, tenant.Require returns an error.
When ctx is cancelled, the subscription is automatically closed.

#### `type BusOption` (named)

```go
type BusOption func(*busConfig)
```

BusOption configures a Bus created with NewBus.

**Construtores:**

```go
func WithClock(fn func() time.Time) BusOption
```

- **Parâmetros:** `fn func() time.Time`
- **Retornos:** `BusOption`

WithClock overrides the clock used to stamp published events.

```go
func WithDefaultBufferSize(size int) BusOption
```

- **Parâmetros:** `size int`
- **Retornos:** `BusOption`

WithDefaultBufferSize sets the default channel buffer size for subscriptions.

```go
func WithIDGenerator(fn func() string) BusOption
```

- **Parâmetros:** `fn func() string`
- **Retornos:** `BusOption`

WithIDGenerator overrides the function used to generate event IDs.

```go
func WithReplaySize(size int) BusOption
```

- **Parâmetros:** `size int`
- **Retornos:** `BusOption`

WithReplaySize sets the per-tenant ring buffer capacity used for Last-Event-ID
replay. A value of 0 disables replay retention.

#### `type Event` (struct)

```go
type Event struct {
	ID        string            `json:"id"`
	TenantID  string            `json:"tenant_id"`
	Topic     string            `json:"topic"`
	Type      string            `json:"type,omitempty"`
	Payload   json.RawMessage   `json:"payload,omitempty"`
	Timestamp time.Time         `json:"timestamp"`
	Metadata  map[string]string `json:"metadata,omitempty"`
}
```

Event represents a tenant-scoped domain event transported by the Bus.

**Campos:**

- `ID` (`string`) — tag ``json:"id"``
- `TenantID` (`string`) — tag ``json:"tenant_id"``
- `Topic` (`string`) — tag ``json:"topic"``
- `Type` (`string`) — tag ``json:"type,omitempty"``
- `Payload` (`json.RawMessage`) — tag ``json:"payload,omitempty"``
- `Timestamp` (`time.Time`) — tag ``json:"timestamp"``
- `Metadata` (`map[string]string`) — tag ``json:"metadata,omitempty"``

#### `type PublishOption` (named)

```go
type PublishOption func(*publishConfig)
```

PublishOption customizes a single Publish call.

**Construtores:**

```go
func WithEventID(id string) PublishOption
```

- **Parâmetros:** `id string`
- **Retornos:** `PublishOption`

WithEventID sets an explicit event ID instead of using the bus generator.

```go
func WithEventType(eventType string) PublishOption
```

- **Parâmetros:** `eventType string`
- **Retornos:** `PublishOption`

WithEventType sets the Event.Type field (used as the SSE "event:" name).

```go
func WithMetadata(meta map[string]string) PublishOption
```

- **Parâmetros:** `meta map[string]string`
- **Retornos:** `PublishOption`

WithMetadata attaches metadata key-value pairs to the published event.

#### `type SSEOption` (named)

```go
type SSEOption func(*sseConfig)
```

SSEOption configures an SSEHandler.

**Construtores:**

```go
func WithKeepAlive(d time.Duration) SSEOption
```

- **Parâmetros:** `d time.Duration`
- **Retornos:** `SSEOption`

WithKeepAlive sets the interval between ": keepalive" SSE comments.
A non-positive duration disables keepalive frames.

```go
func WithRetry(d time.Duration) SSEOption
```

- **Parâmetros:** `d time.Duration`
- **Retornos:** `SSEOption`

WithRetry configures the SSE "retry:" reconnection hint sent upon connection.

```go
func WithSSEBufferSize(size int) SSEOption
```

- **Parâmetros:** `size int`
- **Retornos:** `SSEOption`

WithSSEBufferSize sets the buffer size of the underlying bus subscription.

```go
func WithUnauthorizedStatus(code int) SSEOption
```

- **Parâmetros:** `code int`
- **Retornos:** `SSEOption`

WithUnauthorizedStatus sets the HTTP status code returned when the request
context does not carry a valid tenant (defaults to 403 Forbidden).

#### `type SubscribeOption` (named)

```go
type SubscribeOption func(*subscribeConfig)
```

SubscribeOption customizes a Subscribe call.

**Construtores:**

```go
func WithBufferSize(size int) SubscribeOption
```

- **Parâmetros:** `size int`
- **Retornos:** `SubscribeOption`

WithBufferSize sets the channel buffer size for a subscription.

```go
func WithLastEventID(id string) SubscribeOption
```

- **Parâmetros:** `id string`
- **Retornos:** `SubscribeOption`

WithLastEventID requests replay of matching tenant events published after id.

#### `type Subscription` (struct)

```go
type Subscription struct {
	bus      *Bus
	id       uint64
	tenantID string
	pattern  string
	ch       chan Event
	dropped  atomic.Int64
	closed   atomic.Bool
	cancel   context.CancelFunc
}
```

Subscription represents an active tenant-scoped subscription on a Bus.

**Métodos:**

```go
func (s *Subscription) Close()
```

Close unsubscribes from the bus and closes the Events channel.
Close is safe to call multiple times.

```go
func (s *Subscription) Dropped() int64
```

- **Retornos:** `int64`

Dropped returns the number of events dropped for this subscription because
its buffer was full when Publish was called.

```go
func (s *Subscription) Events() <-chan Event
```

- **Retornos:** `<-chan Event`

Events returns the read-only channel that delivers matching events.

