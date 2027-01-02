# Referência Completa de API — `github.com/promovaweb/go-sdk/infra/queue/store/rabbitmq`

> Gerado automaticamente via AST por `gosdk apidoc --write`. Não edite manualmente.

- Voltar para o guia do módulo: [README.md](./README.md)
- Resumo: 1 pacote(s), 4 tipo(s), 9 função(ões), 15 método(s), 4 constante(s), 2 variável(is)

## Pacote `rabbitmq`

```go
import "github.com/promovaweb/go-sdk/infra/queue/store/rabbitmq"
```

Package rabbitmq implements github.com/promovaweb/go-sdk/queue.Queue
backed by RabbitMQ (AMQP 0-9-1) with persistent messages, TTL-based retry
routing, and a dead-letter queue.

### Constantes

- `DefaultDeadLetterQueue` = `"gosdk.jobs.dlq"`: DefaultDeadLetterQueue is the default dead-letter queue name.
- `DefaultExchange` = `"gosdk.jobs"`: DefaultExchange is the default AMQP direct exchange name.
- `DefaultQueueName` = `"gosdk.jobs.main"`: DefaultQueueName is the default main work queue name.
- `DefaultRetryQueue` = `"gosdk.jobs.retry"`: DefaultRetryQueue is the default delayed retry queue name.

### Variáveis e Erros

- `ErrEmptyURL`: ErrEmptyURL is returned by Dial when the AMQP URL is empty.
- `ErrNilChannel`: ErrNilChannel is returned by New when given a nil Channel.

### Tipos

#### `type AMQPChannel` (struct)

```go
type AMQPChannel struct {
	ch *amqp091.Channel
}
```

AMQPChannel adapts a real *amqp091.Channel to the Channel interface.

**Métodos:**

```go
func (a *AMQPChannel) Ack(tag uint64, multiple bool) error
```

- **Parâmetros:** `tag uint64`, `multiple bool`
- **Retornos:** `error`

```go
func (a *AMQPChannel) Close() error
```

- **Retornos:** `error`

```go
func (a *AMQPChannel) ExchangeDeclare(name, kind string, durable, autoDelete, internal, noWait bool, args amqp091.Table) error
```

- **Parâmetros:** `name string`, `kind string`, `durable bool`, `autoDelete bool`, `internal bool`, `noWait bool`, `args amqp091.Table`
- **Retornos:** `error`

```go
func (a *AMQPChannel) Get(queue string, autoAck bool) (amqp091.Delivery, bool, error)
```

- **Parâmetros:** `queue string`, `autoAck bool`
- **Retornos:** `amqp091.Delivery`, `bool`, `error`

```go
func (a *AMQPChannel) Nack(tag uint64, multiple, requeue bool) error
```

- **Parâmetros:** `tag uint64`, `multiple bool`, `requeue bool`
- **Retornos:** `error`

```go
func (a *AMQPChannel) PublishWithContext(ctx context.Context, exchange, key string, mandatory, immediate bool, msg amqp091.Publishing) error
```

- **Parâmetros:** `ctx context.Context`, `exchange string`, `key string`, `mandatory bool`, `immediate bool`, `msg amqp091.Publishing`
- **Retornos:** `error`

```go
func (a *AMQPChannel) QueueBind(name, key, exchange string, noWait bool, args amqp091.Table) error
```

- **Parâmetros:** `name string`, `key string`, `exchange string`, `noWait bool`, `args amqp091.Table`
- **Retornos:** `error`

```go
func (a *AMQPChannel) QueueDeclare(name string, durable, autoDelete, exclusive, noWait bool, args amqp091.Table) (amqp091.Queue, error)
```

- **Parâmetros:** `name string`, `durable bool`, `autoDelete bool`, `exclusive bool`, `noWait bool`, `args amqp091.Table`
- **Retornos:** `amqp091.Queue`, `error`

#### `type Channel` (interface)

```go
type Channel interface {
	ExchangeDeclare(name, kind string, durable, autoDelete, internal, noWait bool, args amqp091.Table) error
	QueueDeclare(name string, durable, autoDelete, exclusive, noWait bool, args amqp091.Table) (amqp091.Queue, error)
	QueueBind(name, key, exchange string, noWait bool, args amqp091.Table) error
	PublishWithContext(ctx context.Context, exchange, key string, mandatory, immediate bool, msg amqp091.Publishing) error
	Get(queue string, autoAck bool) (msg amqp091.Delivery, ok bool, err error)
	Ack(tag uint64, multiple bool) error
	Nack(tag uint64, multiple, requeue bool) error
	Close() error
}
```

Channel abstracts the subset of AMQP 0-9-1 channel operations required by Store,
allowing deterministic offline testing without a live RabbitMQ broker.

**Métodos da interface:**

- `ExchangeDeclare` (`func(name, kind string, durable, autoDelete, internal, noWait bool, args amqp091.Table) error`)
- `QueueDeclare` (`func(name string, durable, autoDelete, exclusive, noWait bool, args amqp091.Table) (amqp091.Queue, error)`)
- `QueueBind` (`func(name, key, exchange string, noWait bool, args amqp091.Table) error`)
- `PublishWithContext` (`func(ctx context.Context, exchange, key string, mandatory, immediate bool, msg amqp091.Publishing) error`)
- `Get` (`func(queue string, autoAck bool) (msg amqp091.Delivery, ok bool, err error)`)
- `Ack` (`func(tag uint64, multiple bool) error`)
- `Nack` (`func(tag uint64, multiple, requeue bool) error`)
- `Close` (`func() error`)

**Construtores:**

```go
func NewAMQPChannel(ch *amqp091.Channel) Channel
```

- **Parâmetros:** `ch *amqp091.Channel`
- **Retornos:** `Channel`

NewAMQPChannel wraps an *amqp091.Channel as a Channel.
Returns nil if ch is nil.

#### `type Option` (named)

```go
type Option func(*Store)
```

Option configures a Store.

**Construtores:**

```go
func WithClock(fn func() time.Time) Option
```

- **Parâmetros:** `fn func() time.Time`
- **Retornos:** `Option`

WithClock overrides the clock function used for timestamps and retry TTL calculation.

```go
func WithDeadLetterQueue(name string) Option
```

- **Parâmetros:** `name string`
- **Retornos:** `Option`

WithDeadLetterQueue sets the dead-letter queue name (default "gosdk.jobs.dlq").

```go
func WithDefaultMaxAttempts(n int) Option
```

- **Parâmetros:** `n int`
- **Retornos:** `Option`

WithDefaultMaxAttempts sets the default MaxAttempts applied when Enqueue
receives a job with MaxAttempts == 0 (default 3).

```go
func WithExchange(name string) Option
```

- **Parâmetros:** `name string`
- **Retornos:** `Option`

WithExchange sets the AMQP direct exchange name (default "gosdk.jobs").

```go
func WithQueueName(name string) Option
```

- **Parâmetros:** `name string`
- **Retornos:** `Option`

WithQueueName sets the main queue name (default "gosdk.jobs.main").

```go
func WithRetryQueue(name string) Option
```

- **Parâmetros:** `name string`
- **Retornos:** `Option`

WithRetryQueue sets the retry queue name (default "gosdk.jobs.retry").

#### `type Store` (struct)

```go
type Store struct {
	ch                 Channel
	exchange           string
	queueName          string
	dlqName            string
	retryQueue         string
	now                func() time.Time
	defaultMaxAttempts int

	mu       sync.Mutex
	seq      uint64
	inflight map[string]inflightEntry
}
```

Store implements queue.Queue backed by RabbitMQ (AMQP 0-9-1).
All operations serialize access to the underlying AMQP Channel so a single
Store instance is safe for concurrent use by queue.WorkerPool.

**Construtores:**

```go
func Dial(url string, opts ...Option) (*Store, func() error, error)
```

- **Parâmetros:** `url string`, `opts ...Option`
- **Retornos:** `*Store`, `func() error`, `error`

Dial connects to a RabbitMQ broker at url, opens an AMQP channel, and
constructs a Store with the provided options. The returned close function
closes both the channel and the underlying AMQP connection and is safe to
call multiple times.

```go
func New(ch Channel, opts ...Option) (*Store, error)
```

- **Parâmetros:** `ch Channel`, `opts ...Option`
- **Retornos:** `*Store`, `error`

New creates a new RabbitMQ-backed queue Store using ch and the provided options.

**Métodos:**

```go
func (s *Store) Ack(ctx context.Context, jobID string) error
```

- **Parâmetros:** `ctx context.Context`, `jobID string`
- **Retornos:** `error`

Ack acknowledges an in-flight job on the AMQP channel and removes it from tracking.

```go
func (s *Store) DeadLetters(ctx context.Context) ([]queue.Job, error)
```

- **Parâmetros:** `ctx context.Context`
- **Retornos:** `[]queue.Job`, `error`

DeadLetters inspects all messages currently sitting in the dead-letter queue
and safely requeues them (via individual Nack with requeue=true) so no
dead-lettered jobs are lost.

```go
func (s *Store) Dequeue(ctx context.Context) (*queue.Job, error)
```

- **Parâmetros:** `ctx context.Context`
- **Retornos:** `*queue.Job`, `error`

Dequeue fetches a single message from the main queue with manual acknowledgement,
increments Attempts, tracks its delivery tag in-flight, and returns the job.
Returns (nil, queue.ErrEmpty) when no message is available.

```go
func (s *Store) Enqueue(ctx context.Context, job queue.Job) (queue.Job, error)
```

- **Parâmetros:** `ctx context.Context`, `job queue.Job`
- **Retornos:** `queue.Job`, `error`

Enqueue validates the job, applies default fields, and publishes it as a
persistent JSON message. If job.RunAt is in the future relative to the store
clock, the message is routed to the retry queue with per-message Expiration.

```go
func (s *Store) EnsureTopology(ctx context.Context) error
```

- **Parâmetros:** `ctx context.Context`
- **Retornos:** `error`

EnsureTopology declares the direct exchange, the dead-letter queue, the main
queue (with x-dead-letter-exchange pointing to the DLQ), the retry queue
(with x-dead-letter-exchange routing expired messages back to the main queue),
and all corresponding bindings.

```go
func (s *Store) InFlight() int
```

- **Retornos:** `int`

InFlight returns the number of jobs currently claimed and awaiting Ack or Nack.

```go
func (s *Store) Nack(ctx context.Context, jobID string, retryAt time.Time, cause error) error
```

- **Parâmetros:** `ctx context.Context`, `jobID string`, `retryAt time.Time`, `cause error`
- **Retornos:** `error`

Nack handles a failed in-flight job. When Attempts has reached MaxAttempts
(or cause wraps queue.ErrUnknownHandler), the updated job is published to
the dead-letter queue; otherwise it is published to the retry queue with an
Expiration computed from retryAt - now. The original delivery is acknowledged
only after the replacement message is published.

