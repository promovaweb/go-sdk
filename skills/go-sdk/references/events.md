# `events`

Módulo independente (`github.com/promovaweb/go-sdk/runtime/events`, Go 1.27, depende apenas de `core/tenant` e stdlib) para barramento de eventos multi-tenant *fail-closed* e streaming Server-Sent Events (SSE).

## API Principal

- **Evento:** `events.Event{ID, TenantID, Topic, Type, Payload (json.RawMessage), Timestamp, Metadata}`.
- **Criação:** `events.NewBus(opts ...BusOption) *Bus` com `WithReplaySize(n)`, `WithDefaultBufferSize(n)`, `WithClock(fn)` e `WithIDGenerator(fn)`.
- **Publicação:** `bus.Publish(ctx, topic, payload, opts...) (Event, error)` — exige `tenant.Require(ctx)`, nunca bloqueia em consumidor lento (incrementa `Dropped()`). Opções: `WithEventID`, `WithEventType`, `WithMetadata`.
- **Assinatura:** `bus.Subscribe(ctx, pattern, opts...) (*Subscription, error)` — exige `tenant.Require(ctx)`, suporta *wildcards* (`*`, `chat.*`, `chat.message.*`, `chat.*.created`), encerra automaticamente quando `ctx` é cancelado. Opções: `WithBufferSize(n)`, `WithLastEventID(id)`.
- **Replay:** `bus.Replay(ctx, pattern, lastEventID) ([]Event, error)` consulta o *ring buffer* do tenant após `lastEventID`.
- **Assinatura ativa:** `sub.Events() <-chan Event`, `sub.Dropped() int64`, `sub.Close()`.
- **Encerramento:** `bus.Close()` fecha todas as assinaturas; chamadas posteriores retornam `ErrBusClosed`.

## Handler SSE

- `events.SSEHandler(bus, pattern, opts...) http.Handler`:
  - Fail-closed sem tenant no contexto (`403 Forbidden` padrão, ou `401` via `WithUnauthorizedStatus`).
  - Cabeçalhos `text/event-stream`, replay via cabeçalho `Last-Event-ID`, frames `id`/`event`/`data`, `: keepalive` periódico (`WithKeepAlive`) e `retry:` opcional (`WithRetry`).
  - Encerra a assinatura de forma limpa quando `r.Context()` é cancelado.
