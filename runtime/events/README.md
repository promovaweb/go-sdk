# `runtime/events`: Barramento de Eventos Multi-Tenant e SSE

[![Go Reference](https://pkg.go.dev/badge/github.com/promovaweb/go-sdk/runtime/events.svg)](https://pkg.go.dev/github.com/promovaweb/go-sdk/runtime/events)

O pacote `events` fornece um barramento de eventos (*event bus*) em memória, *thread-safe*, multi-tenant e *fail-closed*, com assinaturas por *wildcards*, *ring buffer* de replay por tenant (`Last-Event-ID`) e um handler nativo de Server-Sent Events (SSE), construído **exclusivamente com a biblioteca padrão do Go** e `core/tenant`.

Ideal para notificações em tempo real, streaming de logs/progresso de jobs, dashboards ao vivo e sincronização de UI via `EventSource` sem depender de brokers externos em deploys monolíticos.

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

---

## Instalação e Dependências

```bash
go get github.com/promovaweb/go-sdk/runtime/events
```

- **Módulo:** `github.com/promovaweb/go-sdk/runtime/events`
- **Versão mínima do Go:** `go 1.27`
- **Dependências:** `github.com/promovaweb/go-sdk/core/tenant` (zero dependências externas).

---

## Arquitetura e Segurança

- **Multi-tenancy *fail-closed*:** `Publish`, `Subscribe`, `Replay` e `SSEHandler` exigem tenant válido via `tenant.Require(ctx)`. Eventos e *ring buffers* nunca cruzam fronteiras entre tenants.
- **Publicação não bloqueante:** se um consumidor lento encher seu buffer, o evento é descartado para aquela assinatura e contabilizado em `Dropped()`, impedindo que um cliente trave os demais.
- **Replay determinístico (`Last-Event-ID`):** cada tenant mantém um *ring buffer* próprio (padrão `256` eventos) para recuperação transparente após reconexões SSE.
- **Compatibilidade com proxies reversos:** `SSEHandler` envia `X-Accel-Buffering: no`, `Cache-Control: no-cache` e `: keepalive` periódico para evitar bufferização e queda de conexão.

---

## Exemplos de Uso

### 1. Publicação e Assinatura com Wildcards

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

### 2. Endpoint Server-Sent Events (`SSEHandler`)

```go
package main

import (
	"net/http"
	"time"

	"github.com/promovaweb/go-sdk/runtime/events"
)

func newEventMux(bus *events.Bus) *http.ServeMux {
	mux := http.NewServeMux()
	mux.Handle("/events/chat", events.SSEHandler(
		bus,
		"chat.*",
		events.WithKeepAlive(15*time.Second),
		events.WithRetry(3*time.Second),
		events.WithUnauthorizedStatus(http.StatusUnauthorized),
	))
	return mux
}
```

---

## Referência Completa da API

### Tipos e Erros Sentinela

| Símbolo | Descrição |
| --- | --- |
| `Event` | `ID`, `TenantID`, `Topic`, `Type`, `Payload` (`json.RawMessage`), `Timestamp`, `Metadata` |
| `ErrEmptyTopic` | Tópico vazio ou inválido em `Publish` |
| `ErrInvalidPattern` | Padrão vazio em `Subscribe` ou `Replay` |
| `ErrBusClosed` | Operação em um `Bus` já encerrado |

### Barramento (`Bus`)

- **`NewBus(opts ...BusOption) *Bus`**: cria um barramento multi-tenant.
  - `WithReplaySize(n int)`: capacidade do *ring buffer* por tenant (padrão `256`; `0` desativa).
  - `WithDefaultBufferSize(n int)`: tamanho padrão do canal por assinatura (padrão `64`).
  - `WithClock(fn func() time.Time)`: relógio customizado para testes.
  - `WithIDGenerator(fn func() string)`: gerador customizado de IDs.
- **`(b *Bus) Publish(ctx, topic, payload, opts...) (Event, error)`**: opções `WithEventID`, `WithEventType`, `WithMetadata`.
- **`(b *Bus) Subscribe(ctx, pattern, opts...) (*Subscription, error)`**: opções `WithBufferSize`, `WithLastEventID`.
- **`(b *Bus) Replay(ctx, pattern, lastEventID) ([]Event, error)`**: consulta eventos no *ring buffer* do tenant após `lastEventID`.
- **`(b *Bus) Dropped() int64`** e **`(b *Bus) Close()`**.
- **`(s *Subscription) Events() <-chan Event`**, **`Dropped() int64`**, **`Close()`**.
- **`MatchPattern(pattern, topic string) bool`**: avalia correspondência com *wildcards* (`*`, `chat.*`, `chat.*.created`).

### SSE (`SSEHandler`)

- **`SSEHandler(bus *Bus, pattern string, opts ...SSEOption) http.Handler`**
  - `WithKeepAlive(d time.Duration)`: intervalo do `: keepalive` (padrão `15s`; `<= 0` desativa).
  - `WithSSEBufferSize(n int)`: buffer da assinatura interna.
  - `WithRetry(d time.Duration)`: diretiva `retry:` enviada na conexão.
  - `WithUnauthorizedStatus(code int)`: status retornado sem tenant (`403` padrão ou `401`).

---

## Migrations SQL

Este módulo não possui `Migrations() fs.FS`.

---

## Testes Offline

```bash
cd runtime/events && GOWORK=off go vet ./... && GOWORK=off go test -race -v ./...
```

---


---

## Guia de Integração e Boas Práticas

O módulo `runtime/events` (`github.com/promovaweb/go-sdk/runtime/events`) segue os padrões do Promovaweb Go SDK para facilitar adoção incremental, testes offline e baixo acoplamento entre camadas.

### Operação em Produção

- **Propagação de contexto:** passe sempre um `context.Context` com timeout ou cancelamento explícito nas chamadas de I/O, rede ou subprocessos.
- **Isolamento de credenciais:** carregue tokens, chaves e DSNs de variáveis de ambiente ou cofre de segredos; nunca versione credenciais no repositório.
- **Validação na inicialização:** valide configurações e dependências logo no bootstrap da aplicação para falhar rápido antes de aceitar tráfego.
- **Observabilidade:** registre erros com `fmt.Errorf("...: %w", err)` preservando erros sentinela para checagens com `errors.Is` e `errors.As`.
- **Testes determinísticos:** execute `go vet ./...` e `go test -race ./...` em CI sem depender de serviços externos.

### Resumo de Símbolos Exportados (Extraído do Código)

- **Tipos e interfaces:** `BusOption`, `PublishOption`, `SubscribeOption`, `Subscription`, `Bus`, `Event`, `SSEOption`.
- **Opções `With*`:** `WithReplaySize`, `WithDefaultBufferSize`, `WithClock`, `WithIDGenerator`, `WithEventID`, `WithEventType`, `WithMetadata`, `WithBufferSize`, `WithLastEventID`, `WithKeepAlive`, `WithSSEBufferSize`, `WithRetry`, `WithUnauthorizedStatus`.
- **Construtores e funções:** `NewBus`, `MatchPattern`, `SSEHandler`.
- **Métodos principais:** `Events`, `Dropped`, `Close`, `Publish`, `Subscribe`, `Replay`.

### Checklist de Adoção

1. Adicione o módulo com `go get github.com/promovaweb/go-sdk/runtime/events`.
2. Defina limites de timeout e retry compatíveis com o SLA do serviço consumidor.
3. Confirme que não há migrations SQL pendentes para este módulo.
4. Cubra o caminho feliz e o tratamento de erros com testes offline usando `GOWORK=off go test -race ./...`.

### Comandos Úteis de Verificação

```bash
cd runtime/events && GOWORK=off go vet ./...
cd runtime/events && GOWORK=off go test -race -count=1 ./...
```

### Compatibilidade com Outros Módulos do SDK

- Integra-se naturalmente com `core/doctor` para verificações de saúde no startup.
- Pode ser combinado com `runtime/events` e `infra/notify` para alertas e auditoria de falhas operacionais.
- Mantém compatibilidade com execução isolada (`GOWORK=off`) e em workspace Go (`go.work`).

---

## Licença

Licença MIT. Consulte o arquivo `LICENSE` na raiz do repositório.
