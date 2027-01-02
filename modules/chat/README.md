# `modules/chat`: Motor Headless de Chat Omnichannel Multi-Tenant

[![Go Reference](https://pkg.go.dev/badge/github.com/promovaweb/go-sdk/modules/chat.svg)](https://pkg.go.dev/github.com/promovaweb/go-sdk/modules/chat)
[![Licença MIT](https://img.shields.io/github/license/promovaweb/go-sdk)](../../LICENSE)

O módulo `modules/chat` oferece um motor headless de chat e atendimento
omnichannel multi-tenant em modo fail-closed (WhatsApp, Instagram, Web
standalone e canais customizados). A interface visual fica a cargo da
aplicação; o SDK gerencia inboxes, conversas, mensagens, notas internas,
persistência SQL/memória, handoff humano <-> IA, observadores, reações, edição,
soft delete, busca, ganchos de IA (sentimento, resumo e compactação de
histórico), SLA, roteamento automático, macros (`/atalho`), expediente, CSAT,
métricas e eventos em tempo real via `runtime/events`.

Use este módulo quando sua aplicação precisar de:

- Central de atendimento omnichannel multi-tenant em Go puro.
- Alternância auditável entre agentes humanos e agentes de IA (`HandoffToAI` / `HandoffToHuman`).
- Chat web standalone sem depender de gateway externo (`LocalProvider`).
- SLA de primeira resposta e resolução com alertas em tempo real.
- Roteamento automático (`round_robin` / `least_load`) e macros (`/atalho`).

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

## Instalação e Dependências

Requer Go 1.27 ou superior:

```bash
go get github.com/promovaweb/go-sdk/modules/chat
```

- **Módulo:** `github.com/promovaweb/go-sdk/modules/chat`
- **Dependências internas:** `core/tenant`, `core/identity`, `runtime/events`
- **Dependências externas:** nenhuma (apenas biblioteca padrão do Go, zero CGO).

---

## Conceitos, Arquitetura e Segurança

### Multi-tenancy Fail-Closed

Toda operação de `Service` exige um tenant válido no `context.Context` via
`tenant.Require(ctx)`. Inboxes, conversas, mensagens, resumos, macros e
avaliações CSAT são estritamente isolados por `tenantID`.

### Providers Plugáveis e `LocalProvider`

Cada inbox é vinculada a uma implementação de `Provider` via
`RegisterProvider(inboxID, provider)`. Para chat web/in-app sem gateway
externo, use `chat.NewLocalProvider()`. Para WhatsApp/Instagram, use
`modules/chat/provider/orkesio`.

### Arquitetura do Pacote

```text
modules/chat/
  types.go           -> Inbox, Conversation, Message, Participant, SLAPolicy
  provider.go        -> contrato Provider
  local_provider.go  -> LocalProvider (chat web standalone)
  ai_hooks.go        -> Analyzer, FuncAnalyzer, sentimento, resumo e compactação
  suite.go           -> roteamento, macros, expediente, CSAT e métricas
  service.go         -> Service, opções With*, handoff, eventos
  store.go           -> interface Store e MemoryStore thread-safe
  sql_store.go       -> SQLStore sobre *sql.DB (PostgreSQL e SQLite)
  migrations.go      -> Migrations() fs.FS embutido via //go:embed
```

---

## Exemplos de Uso

### 1. Chat Web Standalone com Handoff IA -> Humano

```go
package main

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/promovaweb/go-sdk/core/tenant"
	"github.com/promovaweb/go-sdk/modules/chat"
	"github.com/promovaweb/go-sdk/runtime/events"
)

func main() {
	bus := events.NewBus()
	defer bus.Close()

	svc := chat.NewService(
		chat.NewMemoryStore(),
		chat.WithEventBus(bus),
		chat.WithSLAPolicy(chat.SLAPolicy{
			FirstResponseTimeout: 10 * time.Minute,
			ResolutionTimeout:    2 * time.Hour,
		}),
	)

	ctx, err := tenant.WithTenant(context.Background(), "acme")
	if err != nil {
		log.Fatal(err)
	}

	inbox, err := svc.CreateInbox(ctx, chat.Inbox{
		Name:    "Chat Web",
		Channel: chat.ChannelWeb,
	})
	if err != nil {
		log.Fatal(err)
	}
	svc.RegisterProvider(inbox.ID, chat.NewLocalProvider())

	conv, _, err := svc.UpsertConversation(ctx, chat.Conversation{
		InboxID:    inbox.ID,
		ExternalID: "session_1",
		Participant: chat.Participant{
			ExternalID: "visitor_1",
			Name:       "Maria Silva",
		},
	})
	if err != nil {
		log.Fatal(err)
	}

	_, _, _ = svc.HandoffToAI(ctx, conv.ID, "bot_triagem", "triagem inicial")
	_, _, _ = svc.HandoffToHuman(ctx, conv.ID, "agente_joao", "escalonado")

	msg, err := svc.SendMessage(ctx, chat.Message{
		ConversationID: conv.ID,
		Body:           "Olá Maria! Como posso ajudar?",
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Mensagem enviada: %s (%s)\n", msg.ID, msg.Status)
}
```

### 2. Reações, Edição, Soft Delete e Busca

```go
_, _ = svc.AddReaction(ctx, msg.ID, "👍", "visitor_1")
_, _ = svc.EditMessage(ctx, msg.ID, "Olá Maria! Como posso ajudar hoje?")
found, _ := svc.SearchMessages(ctx, "ajudar", 20)
fmt.Printf("Encontradas: %d\n", len(found))
```

### 3. Sentimento, Resumo e Compactação de Histórico

```go
svcWithAI := chat.NewService(
	chat.NewMemoryStore(),
	chat.WithAnalyzer(chat.FuncAnalyzer(func(ctx context.Context, text string) (chat.AnalysisResult, error) {
		return chat.AnalysisResult{Sentiment: "positive", Summary: "Cliente atendido"}, nil
	})),
)
_ = svcWithAI
```

---

## Persistência SQL, Migrations e Laravel

```go
migrator := db.NewMigrator(database)
if err := migrator.Apply(chat.Migrations()); err != nil {
	return err
}
store, err := chat.NewSQLStore(
	database,
	chat.WithPostgresPlaceholders(),
)
if err != nil {
	return err
}
svc := chat.NewService(store)
```

Para exportar as migrations para Laravel:

```bash
gosdk migrations export --modules chat --format laravel
```

---

## Referência Completa da API

### Opções de `NewService(store Store, opts ...Option)`

| Opção | Descrição |
| --- | --- |
| `WithEventBus(bus *events.Bus)` | Publica eventos em tempo real. |
| `WithSLAPolicy(p SLAPolicy)` | Define timeouts de primeira resposta e resolução. |
| `WithAnalyzer(a Analyzer)` | Habilita sentimento, resumo e compactação. |
| `WithClock(fn func() time.Time)` | Substitui o relógio em testes. |

### Métodos Principais de `Service`

- **Inboxes e Conversas:** `CreateInbox`, `RegisterProvider`, `UpsertConversation`, `ListAssignments`.
- **Mensagens:** `SendMessage`, `EditMessage`, `DeleteMessage`, `AddReaction`, `RemoveReaction`, `SearchMessages`.
- **Handoff e Observadores:** `Transfer`, `HandoffToHuman`, `HandoffToAI`, `AddWatcher`, `RemoveWatcher`.
- **IA e Operação:** `AnalyzeConversationSentiment`, `SummarizeConversation`, `CompactHistory`, `CheckSLAs`, `AutoAssign`, `IsWithinBusinessHours`, `SubmitRating`, `GetMetrics`.

### Eventos Publicados (`runtime/events`)

- `chat.message.received`, `chat.message.sent`, `chat.message.status`
- `chat.message.edited`, `chat.message.deleted`, `chat.reaction.updated`
- `chat.conversation.updated`, `chat.conversation.assigned`
- `chat.presence.changed`, `chat.sentiment.updated`, `chat.sla.breached`

---

## Testes Offline

```bash
cd modules/chat && go vet ./... && go test -race -v ./...
```

---

## Licença

MIT License. Consulte o arquivo [LICENSE](../../LICENSE) para mais detalhes.
