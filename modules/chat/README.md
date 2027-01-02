# `modules/chat`: Motor Headless de Chat Omnichannel Multi-Tenant

[![Go Reference](https://pkg.go.dev/badge/github.com/promovaweb/go-sdk/modules/chat.svg)](https://pkg.go.dev/github.com/promovaweb/go-sdk/modules/chat)

O módulo `modules/chat` oferece um motor headless de chat e atendimento omnichannel multi-tenant em modo fail-closed (WhatsApp, Instagram, Web standalone e canais customizados). A interface visual fica a cargo da aplicação; o SDK cuida de inboxes, conversas, mensagens, notas internas, persistência SQL/memória, handoff humano <-> IA, observadores, reações, edição, soft delete, busca, ganchos de IA (sentimento, resumo e compactação de histórico), SLA, roteamento automático, macros (`/atalho`), expediente, CSAT, métricas e eventos em tempo real via SSE (`runtime/events`).

---

## Instalação e Dependências

```bash
go get github.com/promovaweb/go-sdk/modules/chat
```

- **Módulo:** `github.com/promovaweb/go-sdk/modules/chat`
- **Versão mínima do Go:** `go 1.27`
- **Dependências internas:** `core/tenant`, `core/identity` e `runtime/events`
- **Dependências externas:** nenhuma (apenas biblioteca padrão do Go, zero CGO).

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

## Recursos Principais

- **Persistência SQL e Migrações Embarcadas:** `MemoryStore` thread-safe para testes offline, `SQLStore` sobre `*sql.DB` (PostgreSQL e SQLite, zero CGO) e `Migrations() fs.FS` com tabelas multi-tenant (`chat_inboxes`, `chat_conversations`, `chat_messages`, `chat_reactions`, `chat_assignments`, `chat_summaries`, `chat_canned_responses`, `chat_ratings`).
- **Chat Web Standalone (`LocalProvider`):** implementa `Provider` para chat web/in-app 100% independente, sem gateway externo.
- **Responsáveis, Humano vs IA e Observadores:** `AssigneeKind` (`human`, `ai_agent`, `team`), histórico `AssignmentRecord`, `Transfer`, `HandoffToHuman`, `HandoffToAI`, `ListAssignments`, `AddWatcher` e `RemoveWatcher`.
- **Reações, Edição, Soft Delete e Busca:** `AddReaction` / `RemoveReaction` idempotentes, `EditMessage`, `DeleteMessage` (soft delete) e `SearchMessages`.
- **Sentimento, Resumos e Compactação de Histórico:** interface `Analyzer` + `FuncAnalyzer`, `AnalyzeConversationSentiment` (publica `chat.sentiment.updated`), `SummarizeConversation` e `CompactHistory` (consolida mensagens antigas em resumo e marca o lote como compactado).
- **SLA, Roteamento, Macros, Expediente, CSAT e Métricas:** `SLAPolicy` + `CheckSLAs` (publica `chat.sla.breached`), `AutoAssign` (`round_robin` / `least_load`), CRUD de `CannedResponse` (`/atalho`), `BusinessHours` + `IsWithinBusinessHours`, `SubmitRating` (1..5) e `GetMetrics`.

---

## Exemplo Completo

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

	_, _, err = svc.HandoffToAI(ctx, conv.ID, "bot_triagem", "triagem inicial")
	if err != nil {
		log.Fatal(err)
	}
	_, _, err = svc.HandoffToHuman(ctx, conv.ID, "agente_joao", "escalonado")
	if err != nil {
		log.Fatal(err)
	}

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

---

## Eventos SSE (`runtime/events`)

- `chat.message.received`: nova mensagem recebida.
- `chat.message.sent`: mensagem enviada ou nota interna criada.
- `chat.message.status`: atualização de entrega/leitura.
- `chat.message.edited` / `chat.message.deleted`: edição ou soft delete.
- `chat.reaction.updated`: reação adicionada em mensagem.
- `chat.conversation.updated` / `chat.conversation.assigned`: atualização ou transferência de conversa.
- `chat.presence.changed`: estado de digitação ou gravação.
- `chat.sentiment.updated`: resultado de análise de sentimento.
- `chat.sla.breached`: violação de SLA detectada por `CheckSLAs`.

---

## Licença

MIT. Consulte o arquivo `LICENSE` na raiz do repositório.
