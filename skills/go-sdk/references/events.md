# `events`

Módulo independente (`github.com/promovaweb/go-sdk/runtime/events`, Go 1.27, depende apenas de `core/tenant` e stdlib) para barramento de eventos em memória multi-tenant *fail-closed*, replay via ring buffer e streaming Server-Sent Events (SSE).

## Instalação

```bash
go get github.com/promovaweb/go-sdk/runtime/events
```

## Quando usar e integrações

Use `runtime/events` para desacoplar publicadores de domínio e entregar atualizações em tempo real via SSE com isolamento estrito entre tenants.

- **`core/tenant`**: obrigatório no contexto em `Publish`, `Subscribe`, `Replay` e `SSEHandler`.
- **`runtime/router`**: registre `events.SSEHandler(bus, "orders.*", ...)` dentro de um grupo autenticado com middleware de tenant.
- **`runtime/webhooks`**: publique eventos internos ao receber webhooks verificados.

## Exemplo completo de uso

```go
package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/promovaweb/go-sdk/core/tenant"
	"github.com/promovaweb/go-sdk/runtime/events"
)

func main() {
	bus := events.NewBus(
		events.WithReplaySize(256),
		events.WithDefaultBufferSize(64),
	)
	defer bus.Close()

	// Uso programático isolado por tenant
	ctx := tenant.WithContext(context.Background(), "acme")
	sub, err := bus.Subscribe(ctx, "orders.*", events.WithBufferSize(32))
	if err != nil {
		log.Fatal(err)
	}
	defer sub.Close()

	_, err = bus.Publish(ctx, "orders.created", map[string]any{"id": "ord-1"},
		events.WithEventType("order.created"),
		events.WithMetadata(map[string]string{"source": "api"}),
	)
	if err != nil {
		log.Fatal(err)
	}

	ev := <-sub.Events()
	fmt.Printf("id=%s tenant=%s topic=%s type=%s\n", ev.ID, ev.TenantID, ev.Topic, ev.Type)

	// Streaming HTTP via SSE
	sse := events.SSEHandler(bus, "orders.*",
		events.WithKeepAlive(15*time.Second),
		events.WithRetry(3*time.Second),
		events.WithUnauthorizedStatus(http.StatusUnauthorized),
	)

	mux := http.NewServeMux()
	mux.Handle("/events", tenant.Middleware(tenant.FromHeader("X-Tenant-ID"))(sse))
	log.Fatal(http.ListenAndServe(":8080", mux))
}
```

## API principal

### Erros sentinela

- `ErrEmptyTopic` — tópico vazio em `Publish`.
- `ErrInvalidPattern` — padrão vazio em `Subscribe` ou `Replay`.
- `ErrBusClosed` — operação chamada após `bus.Close()`.

### Tipos principais

- `Event`: `{ID, TenantID, Topic, Type, Payload (json.RawMessage), Timestamp, Metadata}`.
- `Bus`: criado com `NewBus(opts ...BusOption) *Bus`.
- `Subscription`: `Events() <-chan Event`, `Dropped() int64`, `Close()`.

### Opções `With*`

- **Bus (`BusOption`)**:
  - `WithReplaySize(size int)` (padrão `256`; `0` desativa replay)
  - `WithDefaultBufferSize(size int)` (padrão `64`)
  - `WithClock(fn func() time.Time)`
  - `WithIDGenerator(fn func() string)`
- **Publicação (`PublishOption`)**:
  - `WithEventID(id string)`, `WithEventType(eventType string)`, `WithMetadata(meta map[string]string)`
- **Assinatura (`SubscribeOption`)**:
  - `WithBufferSize(size int)`, `WithLastEventID(id string)`
- **SSE (`SSEOption`)**:
  - `WithKeepAlive(d time.Duration)` (padrão `15s`; `<= 0` desativa)
  - `WithSSEBufferSize(size int)`
  - `WithRetry(d time.Duration)`
  - `WithUnauthorizedStatus(code int)` (`401` ou `403`, padrão `403`)

### Métodos e helpers

- `(b *Bus) Publish(ctx context.Context, topic string, payload any, opts ...PublishOption) (Event, error)` — nunca bloqueia em consumidor lento (descarta e incrementa `Dropped()`).
- `(b *Bus) Subscribe(ctx context.Context, pattern string, opts ...SubscribeOption) (*Subscription, error)` — suporta wildcards (`*`, `orders.*`, `chat.message.*`, `chat.*.created`).
- `(b *Bus) Replay(ctx context.Context, pattern, lastEventID string) ([]Event, error)` — retorna eventos após `lastEventID` do ring buffer do tenant.
- `(b *Bus) Dropped() int64` e `(b *Bus) Close()`.
- `MatchPattern(pattern, topic string) bool`.
- `SSEHandler(bus *Bus, pattern string, opts ...SSEOption) http.Handler` — *fail-closed* sem tenant, headers `text/event-stream`, `Cache-Control: no-cache`, `Connection: keep-alive`, `X-Accel-Buffering: no`, replay via `Last-Event-ID`.

## Persistência e verificação

Barramento em memória com ring buffer por tenant (sem migrations SQL nem `SQLStore`).

```bash
cd runtime/events && go test -race ./...
```

## Links

- README: https://github.com/promovaweb/go-sdk/blob/main/runtime/events/README.md
- Guia completo: https://github.com/promovaweb/go-sdk/blob/main/docs/modules/events.md
