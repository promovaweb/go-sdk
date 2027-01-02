# Módulo `events`

O módulo `github.com/promovaweb/go-sdk/runtime/events` oferece um barramento de eventos (*event bus*) em memória, *thread-safe*, multi-tenant e *fail-closed*, com assinaturas por *wildcards*, replay por `Last-Event-ID` e streaming nativo via Server-Sent Events (SSE).

## Instalação

```bash
go get github.com/promovaweb/go-sdk/runtime/events
```

- **Import path:** `github.com/promovaweb/go-sdk/runtime/events`
- **Go:** `1.27+`
- **Dependências:** `github.com/promovaweb/go-sdk/core/tenant` (biblioteca padrão pura do Go, zero dependências externas).

## Recursos Principais

- **Isolamento multi-tenant *fail-closed*:** `Publish`, `Subscribe`, `Replay` e `SSEHandler` exigem tenant válido via `tenant.Require(ctx)`.
- **Assinaturas com *wildcards*:** suporte a `*`, `chat.*`, `chat.message.*` e curingas intermediários como `chat.*.created` via `MatchPattern`.
- **Proteção contra consumidor lento:** canais com buffer configurável (`WithBufferSize`); `Publish` nunca bloqueia e contabiliza descartes em `sub.Dropped()` e `bus.Dropped()`.
- **Replay por tenant (`Last-Event-ID`):** *ring buffer* isolado por tenant (`WithReplaySize`) com entrega ordenada sem duplicatas ao assinar com `WithLastEventID`.
- **Streaming SSE nativo:** `SSEHandler(bus, pattern, opts...)` devolve `http.Handler` com cabeçalhos `text/event-stream`, replay via cabeçalho `Last-Event-ID`, frames `id`/`event`/`data`, `: keepalive` periódico e encerramento limpo ao cancelar `r.Context()`.

## Exemplo Prático

```go
package main

import (
	"net/http"
	"time"

	"github.com/promovaweb/go-sdk/core/tenant"
	"github.com/promovaweb/go-sdk/runtime/events"
)

func newEventsHandler(bus *events.Bus) http.Handler {
	sse := events.SSEHandler(
		bus,
		"chat.*",
		events.WithKeepAlive(15*time.Second),
		events.WithRetry(3*time.Second),
	)

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ctx, err := tenant.WithTenant(r.Context(), r.Header.Get("X-Tenant-ID"))
		if err != nil {
			http.Error(w, "tenant obrigatório", http.StatusForbidden)
			return
		}
		sse.ServeHTTP(w, r.WithContext(ctx))
	})
}
```
