# Referência Completa de API — `github.com/promovaweb/go-sdk/runtime/webhooks`

> Gerado automaticamente via AST por `gosdk apidoc --write`. Não edite manualmente.

- Voltar para o guia do módulo: [README.md](./README.md)
- Resumo: 1 pacote(s), 8 tipo(s), 12 função(ões), 4 método(s), 7 constante(s), 7 variável(is)

## Pacote `webhooks`

```go
import "github.com/promovaweb/go-sdk/runtime/webhooks"
```

Package webhooks provides standard-library-only primitives for secure inbound
webhook reception and reliable outbound webhook delivery.

It includes constant-time HMAC-SHA256 signing and verification with replay
protection and secret rotation, an idempotent HTTP receiver handler with
body-size limits and deduplication, and an outbound dispatcher with
configurable exponential backoff retries.

### Constantes

- `DefaultDedupeTTL` = `24 * time.Hour`: DefaultDedupeTTL is the default retention window for deduplication entries.
- `DefaultMaxBodyBytes` (`int64`) = `1 << 20`: DefaultMaxBodyBytes is the default maximum allowed inbound webhook payload size (1 MiB).
- `DefaultTolerance` = `5 * time.Minute`: DefaultTolerance is the default replay-protection window for timestamp verification.
- `HeaderEventType` = `"X-Webhook-Type"`: HeaderEventType is the default HTTP header carrying the webhook event type.
- `HeaderID` = `"X-Webhook-Id"`: HeaderID is the default HTTP header carrying the webhook event ID.
- `HeaderSignature` = `"X-Webhook-Signature"`: HeaderSignature is the default HTTP header carrying the HMAC-SHA256 signature.
- `HeaderTimestamp` = `"X-Webhook-Timestamp"`: HeaderTimestamp is the default HTTP header carrying the Unix timestamp (seconds).

### Variáveis e Erros

- `ErrBodyTooLarge`: ErrBodyTooLarge indicates that the incoming webhook payload exceeded
- `ErrDeliveryFailed`: ErrDeliveryFailed indicates that outbound webhook delivery failed.
- `ErrEmptySecret`: ErrEmptySecret indicates that no non-empty signing secret was provided.
- `ErrInvalidSignature`: ErrInvalidSignature indicates that the webhook signature did not match
- `ErrInvalidTarget`: ErrInvalidTarget indicates that the outbound delivery target is invalid.
- `ErrMissingHeaders`: ErrMissingHeaders indicates that one or more required webhook headers
- `ErrTimestampExpired`: ErrTimestampExpired indicates that the webhook timestamp is outside the

### Funções

```go
func NewHandler(cfg ReceiverConfig, fn func(context.Context, Event) error) http.Handler
```

- **Parâmetros:** `cfg ReceiverConfig`, `fn func(context.Context, Event) error`
- **Retornos:** `http.Handler`

NewHandler returns an http.Handler that validates incoming webhook requests
(HTTP POST, body size limit, HMAC-SHA256 signature, replay timestamp window,
and optional deduplication) before invoking fn.

```go
func Sign(secret, id string, ts time.Time, payload []byte) string
```

- **Parâmetros:** `secret string`, `id string`, `ts time.Time`, `payload []byte`
- **Retornos:** `string`

Sign computes the versioned HMAC-SHA256 signature ("v1=<hex>") for a webhook
event using the canonical message "<id>.<unix_timestamp>.<payload>".

```go
func Verify(secret, id string, ts time.Time, payload []byte, sig string, tolerance time.Duration) error
```

- **Parâmetros:** `secret string`, `id string`, `ts time.Time`, `payload []byte`, `sig string`, `tolerance time.Duration`
- **Retornos:** `error`

Verify checks that ts is within tolerance of the current time (when tolerance > 0)
and validates sig against secret using constant-time comparison (hmac.Equal).

```go
func VerifyAny(secrets []string, id string, ts time.Time, payload []byte, sig string, tolerance time.Duration) error
```

- **Parâmetros:** `secrets []string`, `id string`, `ts time.Time`, `payload []byte`, `sig string`, `tolerance time.Duration`
- **Retornos:** `error`

VerifyAny validates a webhook signature against multiple candidate secrets,
enabling zero-downtime secret rotation. It returns nil on the first matching
secret, ErrTimestampExpired if ts is outside tolerance, ErrEmptySecret if no
non-empty secret is provided, or ErrInvalidSignature if none match.

### Tipos

#### `type Deduper` (interface)

```go
type Deduper interface {
	// Seen reports whether id was already seen within its TTL. If not seen,
	// implementations must record id with the given ttl and return (false, nil).
	Seen(ctx context.Context, id string, ttl time.Duration) (bool, error)
}
```

Deduper tracks processed webhook event IDs to guarantee idempotent handling.

**Métodos da interface:**

- `Seen` (`func(ctx context.Context, id string, ttl time.Duration) (bool, error)`): Seen reports whether id was already seen within its TTL. If not seen,

#### `type DeliveryResult` (struct)

```go
type DeliveryResult struct {
	// StatusCode is the last HTTP status code received (0 if a transport error occurred).
	StatusCode int

	// Attempts is the total number of delivery attempts made.
	Attempts int

	// Duration is the total elapsed time across all attempts and backoffs.
	Duration time.Duration

	// ResponseBody contains up to 64 KiB of the last HTTP response body.
	ResponseBody []byte
}
```

DeliveryResult summarizes the outcome of an outbound webhook delivery.

**Campos:**

- `StatusCode` (`int`): StatusCode is the last HTTP status code received (0 if a transport error occurred).
- `Attempts` (`int`): Attempts is the total number of delivery attempts made.
- `Duration` (`time.Duration`): Duration is the total elapsed time across all attempts and backoffs.
- `ResponseBody` (`[]byte`): ResponseBody contains up to 64 KiB of the last HTTP response body.

#### `type Dispatcher` (struct)

```go
type Dispatcher struct {
	client         *http.Client
	maxAttempts    int
	initialBackoff time.Duration
	maxBackoff     time.Duration
	timeout        time.Duration
	userAgent      string
}
```

Dispatcher sends signed outbound webhooks with exponential backoff retries.

**Construtores:**

```go
func NewDispatcher(opts ...DispatcherOption) *Dispatcher
```

- **Parâmetros:** `opts ...DispatcherOption`
- **Retornos:** `*Dispatcher`

NewDispatcher creates a new Dispatcher configured with opts.

**Métodos:**

```go
func (d *Dispatcher) Send(ctx context.Context, target Target, event Event) (DeliveryResult, error)
```

- **Parâmetros:** `ctx context.Context`, `target Target`, `event Event`
- **Retornos:** `DeliveryResult`, `error`

Send signs and delivers event to target. It retries on network errors,
HTTP 429, and HTTP 5xx responses using exponential backoff, and stops
immediately on 2xx success or non-retryable 4xx errors.

#### `type DispatcherOption` (named)

```go
type DispatcherOption func(*Dispatcher)
```

DispatcherOption configures a Dispatcher.

**Construtores:**

```go
func WithHTTPClient(client *http.Client) DispatcherOption
```

- **Parâmetros:** `client *http.Client`
- **Retornos:** `DispatcherOption`

WithHTTPClient sets a custom *http.Client for outbound requests.

```go
func WithInitialBackoff(delay time.Duration) DispatcherOption
```

- **Parâmetros:** `delay time.Duration`
- **Retornos:** `DispatcherOption`

WithInitialBackoff sets the initial delay before the first retry.

```go
func WithMaxAttempts(n int) DispatcherOption
```

- **Parâmetros:** `n int`
- **Retornos:** `DispatcherOption`

WithMaxAttempts sets the maximum number of delivery attempts (minimum 1).

```go
func WithMaxBackoff(delay time.Duration) DispatcherOption
```

- **Parâmetros:** `delay time.Duration`
- **Retornos:** `DispatcherOption`

WithMaxBackoff sets the upper bound for exponential backoff delays.

```go
func WithTimeout(timeout time.Duration) DispatcherOption
```

- **Parâmetros:** `timeout time.Duration`
- **Retornos:** `DispatcherOption`

WithTimeout sets the timeout on the default HTTP client.

```go
func WithUserAgent(ua string) DispatcherOption
```

- **Parâmetros:** `ua string`
- **Retornos:** `DispatcherOption`

WithUserAgent sets the User-Agent header sent on outbound webhook requests.

#### `type Event` (struct)

```go
type Event struct {
	// ID is the unique identifier for the webhook delivery or event.
	ID string `json:"id"`

	// Type is the optional event type name (for example, "invoice.paid").
	Type string `json:"type,omitempty"`

	// Timestamp is the time at which the event was signed or emitted.
	Timestamp time.Time `json:"timestamp"`

	// Payload holds the raw JSON payload bytes.
	Payload json.RawMessage `json:"payload"`

	// Headers contains the HTTP headers received with an inbound event.
	Headers http.Header `json:"-"`
}
```

Event represents an inbound or outbound webhook event.

**Campos:**

- `ID` (`string`) — tag ``json:"id"``: ID is the unique identifier for the webhook delivery or event.
- `Type` (`string`) — tag ``json:"type,omitempty"``: Type is the optional event type name (for example, "invoice.paid").
- `Timestamp` (`time.Time`) — tag ``json:"timestamp"``: Timestamp is the time at which the event was signed or emitted.
- `Payload` (`json.RawMessage`) — tag ``json:"payload"``: Payload holds the raw JSON payload bytes.
- `Headers` (`http.Header`) — tag ``json:"-"``: Headers contains the HTTP headers received with an inbound event.

#### `type MemoryDeduper` (struct)

```go
type MemoryDeduper struct {
	mu      sync.Mutex
	entries map[string]time.Time
	now     func() time.Time
}
```

MemoryDeduper is a concurrency-safe in-memory Deduper with automatic
expiration cleanup.

**Construtores:**

```go
func NewMemoryDeduper() *MemoryDeduper
```

- **Retornos:** `*MemoryDeduper`

NewMemoryDeduper creates a new empty MemoryDeduper.

**Métodos:**

```go
func (d *MemoryDeduper) Cleanup()
```

Cleanup removes all expired entries from the deduper.

```go
func (d *MemoryDeduper) Len() int
```

- **Retornos:** `int`

Len returns the number of currently active (unexpired) entries.

```go
func (d *MemoryDeduper) Seen(ctx context.Context, id string, ttl time.Duration) (bool, error)
```

- **Parâmetros:** `ctx context.Context`, `id string`, `ttl time.Duration`
- **Retornos:** `bool`, `error`

Seen checks whether id is already recorded and unexpired. If not, it stores
id with an expiration of now + ttl and returns (false, nil).

#### `type ReceiverConfig` (struct)

```go
type ReceiverConfig struct {
	// Secret is the primary HMAC-SHA256 signing secret.
	Secret string

	// Secrets is an optional list of valid secrets used for zero-downtime
	// secret rotation. If Secret is also set, both are checked.
	Secrets []string

	// Tolerance is the maximum allowed clock skew / age for webhook timestamps.
	// Defaults to DefaultTolerance (5 minutes). Set a negative value to disable
	// timestamp replay protection.
	Tolerance time.Duration

	// MaxBodyBytes limits the maximum request body size in bytes.
	// Defaults to DefaultMaxBodyBytes (1 MiB).
	MaxBodyBytes int64

	// Deduper optionally deduplicates incoming webhook IDs. When a duplicate ID
	// is detected, the handler responds with 200 OK without invoking fn.
	Deduper Deduper

	// DedupeTTL is the retention period passed to Deduper.Seen.
	// Defaults to DefaultDedupeTTL (24 hours).
	DedupeTTL time.Duration

	// IDHeader overrides HeaderID.
	IDHeader string

	// TimestampHeader overrides HeaderTimestamp.
	TimestampHeader string

	// SignatureHeader overrides HeaderSignature.
	SignatureHeader string

	// TypeHeader overrides HeaderEventType.
	TypeHeader string
}
```

ReceiverConfig configures an inbound webhook HTTP handler.

**Campos:**

- `Secret` (`string`): Secret is the primary HMAC-SHA256 signing secret.
- `Secrets` (`[]string`): Secrets is an optional list of valid secrets used for zero-downtime
- `Tolerance` (`time.Duration`): Tolerance is the maximum allowed clock skew / age for webhook timestamps.
- `MaxBodyBytes` (`int64`): MaxBodyBytes limits the maximum request body size in bytes.
- `Deduper` (`Deduper`): Deduper optionally deduplicates incoming webhook IDs. When a duplicate ID
- `DedupeTTL` (`time.Duration`): DedupeTTL is the retention period passed to Deduper.Seen.
- `IDHeader` (`string`): IDHeader overrides HeaderID.
- `TimestampHeader` (`string`): TimestampHeader overrides HeaderTimestamp.
- `SignatureHeader` (`string`): SignatureHeader overrides HeaderSignature.
- `TypeHeader` (`string`): TypeHeader overrides HeaderEventType.

#### `type Target` (struct)

```go
type Target struct {
	// URL is the destination HTTP(S) endpoint.
	URL string

	// Secret is the HMAC-SHA256 signing secret shared with the receiver.
	Secret string

	// Headers contains optional extra HTTP headers to include in each request.
	Headers http.Header
}
```

Target describes the destination endpoint and signing secret for outbound
webhook delivery.

**Campos:**

- `URL` (`string`): URL is the destination HTTP(S) endpoint.
- `Secret` (`string`): Secret is the HMAC-SHA256 signing secret shared with the receiver.
- `Headers` (`http.Header`): Headers contains optional extra HTTP headers to include in each request.

