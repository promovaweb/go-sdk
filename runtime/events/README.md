# `events`: Barramento de Eventos Multi-Tenant e SSE

[![Go Reference](https://pkg.go.dev/badge/github.com/promovaweb/go-sdk/runtime/events.svg)](https://pkg.go.dev/github.com/promovaweb/go-sdk/runtime/events)

O pacote `events` fornece um barramento de eventos (*event bus*) em memória, *thread-safe*, multi-tenant e *fail-closed*, com assinaturas por *wildcards*, *ring buffer* de replay por tenant (`Last-Event-ID`) e um handler nativo de Server-Sent Events (SSE), construído **exclusivamente com a biblioteca padrão do Go** e `core/tenant`.

---

## Instalação e Dependências

```bash
go get github.com/promovaweb/go-sdk/runtime/events
```

- **Módulo:** `github.com/promovaweb/go-sdk/runtime/events`
- **Versão mínima do Go:** `go 1.27`
- **Dependências:** `github.com/promovaweb/go-sdk/core/tenant` (zero dependências externas).

---

<!-- apoio:inicio -->
<!-- markdownlint-capture -->
<!-- markdownlint-disable MD013 MD033 -->

## Apoio

Este projeto é aberto e gratuito. Obrigado às empresas que apoiam o trabalho da Promovaweb e ajudam a manter este repositório.

<table>
  <tr>
    <td width="50%" align="center" valign="top">
      <a href="https://cart.staycloud.com/aff?aff=343&amp;to=vps-cloud&amp;utm_source=afiliado&amp;utm_campaign=promovaweb&amp;utm_medium=readme&amp;utm_content=go-sdk" rel="sponsored noopener"><img src="https://media.promovaweb.com/apoiadores/staycloud.png" alt="StayCloud: feche o notebook, seus agentes continuam no servidor. VPS em São Paulo, com acesso root e NVMe."></a><br><br>
      <a href="https://cart.staycloud.com/aff?aff=343&amp;to=vps-cloud&amp;utm_source=afiliado&amp;utm_campaign=promovaweb&amp;utm_medium=readme&amp;utm_content=go-sdk" rel="sponsored noopener"><strong>StayCloud</strong></a><br>
      VPS no Brasil para aplicações e agentes de código.<br>
      <sub>Link de afiliado: a Promovaweb recebe comissão pelas contratações.</sub>
    </td>
    <td width="50%" align="center" valign="top">
      <a href="https://orkesio.com/?utm_source=github&amp;utm_medium=readme&amp;utm_campaign=promovaweb&amp;utm_content=go-sdk"><img src="https://media.promovaweb.com/apoiadores/orkesio.png" alt="Orkesio: uma chamada de API, mensagem entregue no WhatsApp. API de WhatsApp com suporte humano."></a><br><br>
      <a href="https://orkesio.com/?utm_source=github&amp;utm_medium=readme&amp;utm_campaign=promovaweb&amp;utm_content=go-sdk"><strong>Orkesio</strong></a><br>
      API para integrar o seu sistema ao WhatsApp.
    </td>
  </tr>
</table>

<!-- markdownlint-restore -->
<!-- apoio:fim -->

## Uso Básico

```go
package main

import (
	"context"
	"fmt"
	"log"

	"github.com/promovaweb/go-sdk/core/tenant"
	"github.com/promovaweb/go-sdk/runtime/events"
)

func main() {
	bus := events.NewBus(events.WithReplaySize(128))
	defer bus.Close()

	ctx, err := tenant.WithTenant(context.Background(), "acme")
	if err != nil {
		log.Fatal(err)
	}

	sub, err := bus.Subscribe(ctx, "chat.*")
	if err != nil {
		log.Fatal(err)
	}
	defer sub.Close()

	_, err = bus.Publish(ctx, "chat.message.created", map[string]string{"text": "olá"})
	if err != nil {
		log.Fatal(err)
	}

	ev := <-sub.Events()
	fmt.Printf("id=%s tenant=%s topic=%s payload=%s\n", ev.ID, ev.TenantID, ev.Topic, ev.Payload)
}
```

---

## Server-Sent Events (`SSEHandler`)

`SSEHandler(bus, pattern, opts...)` retorna um `http.Handler` pronto para streaming em tempo real:

- Exige tenant válido no contexto via `tenant.Require(r.Context())` (*fail-closed*: responde `403 Forbidden`, ou `401 Unauthorized` com `WithUnauthorizedStatus`).
- Envia cabeçalhos `Content-Type: text/event-stream`, `Cache-Control: no-cache`, `Connection: keep-alive` e `X-Accel-Buffering: no`.
- Faz replay automático de eventos perdidos quando o cliente envia o cabeçalho `Last-Event-ID`.
- Emite eventos formatados (`id`, `event`, `data`) e comentários periódicos `: keepalive`.
- Encerra a assinatura de forma limpa quando `r.Context()` é cancelado.

```go
mux := http.NewServeMux()
mux.Handle("/events/chat", events.SSEHandler(
	bus,
	"chat.*",
	events.WithKeepAlive(15*time.Second),
	events.WithRetry(3*time.Second),
))
```

---

## Referência da API

### Tipos e Erros

- **`Event`**: `ID`, `TenantID`, `Topic`, `Type`, `Payload` (`json.RawMessage`), `Timestamp` (`time.Time`), `Metadata` (`map[string]string`).
- **`ErrEmptyTopic`**: tópico vazio ou inválido em `Publish`.
- **`ErrInvalidPattern`**: padrão vazio em `Subscribe` ou `Replay`.
- **`ErrBusClosed`**: operação em um `Bus` já encerrado.

### Barramento (`Bus`)

- **`NewBus(opts ...BusOption) *Bus`**: cria um barramento multi-tenant.
  - `WithReplaySize(n int)`: capacidade do *ring buffer* de replay por tenant (padrão `256`; `0` desativa).
  - `WithDefaultBufferSize(n int)`: tamanho padrão do canal por assinatura (padrão `64`).
  - `WithClock(fn func() time.Time)`: relógio customizado para testes determinísticos.
  - `WithIDGenerator(fn func() string)`: gerador customizado de IDs de evento.
- **`(b *Bus) Publish(ctx, topic, payload, opts...) (Event, error)`**: publica evento para o tenant de `ctx` sem bloquear em consumidores lentos (contabiliza descartes em `Dropped()`).
  - `WithEventID(id)`, `WithEventType(t)`, `WithMetadata(m)`.
- **`(b *Bus) Subscribe(ctx, pattern, opts...) (*Subscription, error)`**: assina eventos do tenant compatíveis com `pattern` (`*`, `chat.*`, `chat.message.*`, `chat.*.created`).
  - `WithBufferSize(n)`, `WithLastEventID(id)`.
- **`(b *Bus) Replay(ctx, pattern, lastEventID) ([]Event, error)`**: consulta eventos no *ring buffer* do tenant após `lastEventID`.
- **`(b *Bus) Dropped() int64`** e **`(b *Bus) Close()`**.
- **`(s *Subscription) Events() <-chan Event`**, **`Dropped() int64`**, **`Close()`**.
- **`MatchPattern(pattern, topic string) bool`**: verifica correspondência de tópico com *wildcards*.

### SSE (`SSEHandler`)

- **`SSEHandler(bus *Bus, pattern string, opts ...SSEOption) http.Handler`**
  - `WithKeepAlive(d time.Duration)`: intervalo do `: keepalive` (padrão `15s`; `<= 0` desativa).
  - `WithSSEBufferSize(n int)`: buffer da assinatura interna.
  - `WithRetry(d time.Duration)`: diretiva `retry:` enviada na conexão.
  - `WithUnauthorizedStatus(code int)`: status retornado sem tenant (`403` padrão ou `401`).

---

## Licença

Licença MIT. Consulte o arquivo `LICENSE` na raiz do repositório.

