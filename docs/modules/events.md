# `runtime/events` — Barramento Multi-Tenant e Server-Sent Events (SSE)

## Visão Geral e Casos de Uso

O pacote `runtime/events` oferece um barramento de eventos em memória thread-safe e **multi-tenant *fail-closed*** com suporte a wildcards, ring buffer por tenant para replay via `Last-Event-ID` e `SSEHandler` (`text/event-stream`) com keepalive e `retry:`. É **stdlib pura** com dependência apenas de `core/tenant`.

- **Termfy Go**: transmite logs e eventos de execução em tempo real para UIs locais ou dashboards CLI.
- **Full-Stack Go**: envia notificações em tempo real via SSE para cada tenant sem vazar eventos entre contas.
- **Laravel Go**: desacopla publicadores de domínio (`bus.Publish`) dos consumidores HTTP (`SSEHandler`).

## Instalação

```bash
go get github.com/promovaweb/go-sdk/runtime/events
```

Dependência interna: `github.com/promovaweb/go-sdk/core/tenant`.

## Arquitetura e Segurança

- **Isolamento multi-tenant *fail-closed***: `Bus.Publish` e `Bus.Subscribe` exigem `tenant.Require(ctx)`. `SSEHandler` responde `403 Forbidden` (ou `401 Unauthorized` com `WithUnauthorizedStatus`) se não houver tenant válido no contexto.
- **Sem bloqueio em assinantes lentos**: canais cheios não travam `Publish`; eventos descartados são contabilizados em `Subscription.Dropped()` e no contador interno do `Bus`.
- **Replay seguro por tenant**: cada tenant possui seu próprio `replayRing` com capacidade fixa (`WithReplaySize`, padrão `256`).
- **Headers SSE completos**: `SSEHandler` define `Content-Type: text/event-stream`, `Cache-Control: no-cache`, `Connection: keep-alive` e `X-Accel-Buffering: no`.

## Exemplos Completos de Código em Go

### Exemplo 1: Publicar e assinar eventos isolados por tenant

```go
package main

import (
	"context"
	"fmt"

	"github.com/promovaweb/go-sdk/core/tenant"
	"github.com/promovaweb/go-sdk/runtime/events"
)

func main() {
	bus := events.NewBus(events.WithReplaySize(128))
	defer bus.Close()

	ctx := tenant.WithContext(context.Background(), "acme")
	sub, err := bus.Subscribe(ctx, "orders.*")
	if err != nil {
		panic(err)
	}
	defer sub.Close()

	_, err = bus.Publish(ctx, "orders.created", map[string]any{"id": "ord-1"},
		events.WithEventType("order.created"),
	)
	if err != nil {
		panic(err)
	}

	ev := <-sub.Events()
	fmt.Printf("id=%s topic=%s type=%s\n", ev.ID, ev.Topic, ev.Type)
}
```

### Exemplo 2: Expor endpoint SSE com keepalive e `retry:`

```go
package main

import (
	"net/http"
	"time"

	"github.com/promovaweb/go-sdk/core/tenant"
	"github.com/promovaweb/go-sdk/runtime/events"
)

func main() {
	bus := events.NewBus()
	sse := events.SSEHandler(bus, "notifications.*",
		events.WithKeepAlive(15*time.Second),
		events.WithRetry(3*time.Second),
		events.WithUnauthorizedStatus(http.StatusUnauthorized),
	)

	mux := http.NewServeMux()
	mux.Handle("/events", tenant.Middleware(tenant.FromHeader("X-Tenant-ID"))(sse))
	_ = http.ListenAndServe(":8080", mux)
}
```

## Referência Completa da API

### Opções de `Bus`

- `WithReplaySize(size int)` (padrão `256`; `0` desativa).
- `WithDefaultBufferSize(size int)` (padrão `64`).
- `WithClock(fn func() time.Time)`.
- `WithIDGenerator(fn func() string)`.

### Opções de `Publish` e `Subscribe`

- `WithEventID(id string)`, `WithEventType(eventType string)`, `WithMetadata(meta map[string]string)`.
- `WithBufferSize(size int)`, `WithLastEventID(id string)`.

### Opções de `SSEHandler`

- `WithKeepAlive(d time.Duration)` (padrão `15s`; `<= 0` desativa).
- `WithSSEBufferSize(size int)`.
- `WithRetry(d time.Duration)`.
- `WithUnauthorizedStatus(code int)` (`401` ou `403`, padrão `403`).

### Tipos principais

- `Bus`: `NewBus(opts...)`, `Publish(ctx, topic, payload, opts...)`, `Subscribe(ctx, pattern, opts...)`, `Close()`.
- `Subscription`: `Events() <-chan Event`, `Dropped() int64`, `Close()`.
- `SSEHandler(bus *Bus, pattern string, opts ...SSEOption) http.Handler`.

## Testes Offline

```bash
cd runtime/events && go test -race ./...
```

- Valide que eventos publicados no tenant `"acme"` jamais chegam em assinantes do tenant `"beta"`.
- Teste replay enviando o cabeçalho `Last-Event-ID` para `SSEHandler` via `httptest.NewServer`.
