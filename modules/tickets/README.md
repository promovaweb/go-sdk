# `tickets`: Sistema de Tickets de Suporte e Helpdesk Multi-Tenant

[![Go Reference](https://pkg.go.dev/badge/github.com/promovaweb/go-sdk/modules/tickets.svg)](https://pkg.go.dev/github.com/promovaweb/go-sdk/modules/tickets)
[![Licença MIT](https://img.shields.io/github/license/promovaweb/go-sdk)](../../LICENSE)

O pacote `tickets` fornece um motor completo de tickets de suporte e helpdesk
multi-tenant fail-closed, escrito apenas com a biblioteca padrão do Go. Ele
gerencia numeração sequencial isolada por tenant (`TKT-00001`), políticas de SLA
dinâmicas por plano, pausa automática de relógio SLA em `waiting_customer`,
thread com respostas públicas e notas internas, anexos, visão pública segura
(`PublicTicketView`), gancho opcional para `AIResponderFunc`, pesquisa CSAT,
métricas operacionais e persistência em memória ou `*sql.DB`.

Use este módulo quando sua aplicação precisar de:

- Central de suporte B2B/SaaS com isolamento estrito por tenant.
- Controle de SLA com alerta prévio (`warning`) e violação (`breached`).
- Separação segura entre comunicação externa (cliente) e notas internas.
- Atendimento híbrido combinando agentes humanos e triagem por IA.
- Indicadores de primeira resposta, tempo de resolução, conformidade e CSAT.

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
go get github.com/promovaweb/go-sdk/modules/tickets
```

- **Módulo:** `github.com/promovaweb/go-sdk/modules/tickets`
- **Dependências internas:** `core/identity`, `core/tenant`, `runtime/events`
- **Dependências externas:** nenhuma (apenas biblioteca padrão do Go).

---

## Conceitos, Arquitetura e Segurança

### Multi-tenancy Fail-Closed

Toda operação de `Service` exige um tenant válido no `context.Context` via
`tenant.Require(ctx)`. Chamadas sem tenant retornam `tenant.ErrMissingTenant`
antes de qualquer leitura ou escrita na `Store`.

A numeração sequencial (`TKT-00001`, `TKT-00002`, ...) também é particionada
por `tenantID`, impedindo vazamento de volume operacional entre clientes.

### SLA Dinâmico e Pausa de Relógio

Por meio de `WithSLAResolver`, a aplicação resolve `SLAPolicy`
(`FirstResponseMinutes` e `ResolutionMinutes`) com base no `tenantID`,
`accountID` e `Priority`. Quando um ticket entra em `waiting_customer`, o
relógio de SLA é pausado; ao sair desse status, os prazos `FirstResponseDueAt`
e `ResolutionDueAt` são deslocados para frente exatamente pela duração pausada.

### Separação de Visão Pública e Interna

`GetPublicView` retorna `PublicTicketView`, que remove `InternalMetadata`
(`Urgency`, `Impact`, `Severity`, `RootCause`) e filtra todas as mensagens
criadas via `AddInternalNote`. Use sempre `GetPublicView` em endpoints voltados
ao cliente final.

### Arquitetura do Pacote

```text
modules/tickets/
  types.go       -> Ticket, TicketMessage, SLAPolicy, Filter, TicketMetrics, erros
  service.go     -> Service, opções With*, regras de SLA, CSAT, eventos
  store.go       -> interface Store e MemoryStore thread-safe
  sql_store.go   -> SQLStore sobre *sql.DB (PostgreSQL e SQLite)
  migrations.go  -> Migrations() fs.FS com SQL embutido via //go:embed
```

---

## Exemplos de Uso

### 1. Uso Básico com SLA Dinâmico por Plano

```go
package main

import (
	"context"
	"fmt"
	"log"

	"github.com/promovaweb/go-sdk/core/tenant"
	"github.com/promovaweb/go-sdk/modules/tickets"
)

func main() {
	ctx := tenant.MustWithTenant(context.Background(), "tenant-acme")
	svc := tickets.NewService(
		tickets.NewMemoryStore(),
		tickets.WithSLAResolver(func(_ context.Context, _, accountID string, p tickets.Priority) (tickets.SLAPolicy, error) {
			if accountID == "acc-enterprise" {
				return tickets.SLAPolicy{FirstResponseMinutes: 15, ResolutionMinutes: 120}, nil
			}
			return tickets.SLAPolicy{FirstResponseMinutes: 240, ResolutionMinutes: 1440}, nil
		}),
	)

	tk, err := svc.Create(ctx, tickets.CreateInput{
		Subject:     "Erro ao exportar relatório financeiro",
		Priority:    tickets.PriorityHigh,
		RequesterID: "user-42",
		AccountID:   "acc-enterprise",
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Ticket %s | SLA: %s\n", tk.Number, tk.SLAState)
}
```

### 2. Fluxo Completo de Atendimento, Nota Interna, Pausa de SLA e CSAT

```go
func atendimentoCompleto(ctx context.Context, svc *tickets.Service, ticketID string) error {
	// Atribui para um agente humano
	if _, err := svc.Assign(ctx, ticketID, "agent-7", tickets.AssigneeHuman); err != nil {
		return err
	}
	// Registra nota interna (oculta na visão pública)
	if _, err := svc.AddInternalNote(ctx, ticketID, tickets.NoteInput{
		Body: "Verifiquei os logs do worker; timeout no banco secundário.",
	}); err != nil {
		return err
	}
	// Responde ao cliente e aguarda retorno (pausa SLA)
	if _, err := svc.Reply(ctx, ticketID, tickets.ReplyInput{
		Body: "Identificamos o problema e estamos aplicando a correção.",
	}); err != nil {
		return err
	}
	if _, err := svc.UpdateStatus(ctx, ticketID, tickets.StatusWaitingCustomer); err != nil {
		return err
	}
	// Retoma e resolve
	if _, err := svc.UpdateStatus(ctx, ticketID, tickets.StatusOpen); err != nil {
		return err
	}
	if _, err := svc.UpdateStatus(ctx, ticketID, tickets.StatusResolved); err != nil {
		return err
	}
	// Cliente envia avaliação CSAT (1..5)
	_, err := svc.SubmitCSAT(ctx, ticketID, 5, "Resolução rápida e clara.")
	return err
}
```

### 3. Integração com `runtime/events` e `AIResponderFunc`

```go
bus := events.NewBus()
defer bus.Close()

bus.Subscribe(tickets.TopicTicketSLABreached, func(ctx context.Context, ev events.Event) {
	log.Printf("SLA violado: %+v", ev.Payload)
})

svc := tickets.NewService(
	tickets.NewMemoryStore(),
	tickets.WithEventBus(bus),
	tickets.WithAIResponder(func(ctx context.Context, tk tickets.Ticket) (string, bool, error) {
		return "Recebemos seu chamado sobre: " + tk.Subject, false, nil
	}),
)

// Monitora SLAs periodicamente (ex.: cron/worker)
breached, err := svc.CheckSLAs(ctx)
_, _ = breached, err
```

### 4. Visão Pública Segura para API do Cliente

```go
pub, err := svc.GetPublicView(ctx, ticketID)
if err != nil {
	return err
}
// pub não inclui InternalMetadata nem mensagens internas
fmt.Printf("Ticket %s | Mensagens públicas: %d\n", pub.Number, len(pub.Messages))
```

---

## Persistência SQL, Migrations e Laravel

O módulo embarca migrations SQL via `//go:embed`, prontas para uso com
`infra/db.Migrator`:

```go
import (
	"database/sql"

	"github.com/promovaweb/go-sdk/infra/db"
	"github.com/promovaweb/go-sdk/modules/tickets"
)

func setupTickets(database *sql.DB, postgres bool) (*tickets.Service, error) {
	migrator := db.NewMigrator(database)
	if err := migrator.Apply(tickets.Migrations()); err != nil {
		return nil, err
	}
	store, err := tickets.NewSQLStore(
		database,
		tickets.WithPostgresPlaceholders(postgres),
	)
	if err != nil {
		return nil, err
	}
	return tickets.NewService(store), nil
}
```

Para projetos que usam Laravel no mesmo banco de dados, exporte as migrations
com o CLI do SDK:

```bash
gosdk migrations export --modules tickets --format laravel
```

---

## Referência Completa da API

### Opções de `NewService(store Store, opts ...Option)`

| Opção | Descrição |
| --- | --- |
| `WithEventBus(bus *events.Bus)` | Publica eventos de domínio no barramento. |
| `WithSLAResolver(fn SLAResolverFunc)` | Resolve política de SLA dinâmica por conta/prioridade. |
| `WithAIResponder(fn AIResponderFunc)` | Gera resposta pública ou rascunho interno na abertura. |
| `WithClock(fn func() time.Time)` | Substitui o relógio do sistema em testes. |
| `WithIDGenerator(fn func() string)` | Substitui o gerador de IDs. |

### Opções de `NewSQLStore(db *sql.DB, opts ...SQLOption)`

| Opção | Descrição |
| --- | --- |
| `WithPostgresPlaceholders(enabled bool)` | Usa `$1, $2, ...` em vez de `?`. |

### Métodos de `Service`

| Método | Descrição |
| --- | --- |
| `Create(ctx, CreateInput)` | Cria ticket com número sequencial e SLA. |
| `Get(ctx, id)` | Retorna ticket completo (visão interna). |
| `GetPublicView(ctx, id)` | Retorna `PublicTicketView` sem dados internos. |
| `List(ctx, Filter)` | Lista tickets filtrados por tenant. |
| `ListMessages(ctx, ticketID)` | Lista todas as mensagens do ticket. |
| `Reply(ctx, ticketID, ReplyInput)` | Adiciona resposta pública e marca `FirstRespondedAt`. |
| `AddInternalNote(ctx, ticketID, NoteInput)` | Adiciona nota interna oculta do cliente. |
| `Assign(ctx, ticketID, assigneeID, AssigneeKind)` | Atribui ticket a agente ou equipe. |
| `UpdateStatus(ctx, ticketID, Status)` | Atualiza status com pausa/retomada de SLA. |
| `UpdateInternalMetadata(ctx, ticketID, InternalMetadata)` | Atualiza urgência, impacto, severidade e causa raiz. |
| `Escalate(ctx, ticketID, reason)` | Escalona o ticket e publica evento. |
| `CheckSLAs(ctx)` | Avalia tickets abertos e emite alertas/violações. |
| `SubmitCSAT(ctx, ticketID, rating, comment)` | Registra avaliação CSAT (1 a 5). |
| `GetMetrics(ctx, from, to)` | Calcula `TicketMetrics` no período informado. |

### Eventos Publicados (`runtime/events`)

| Constante | Tópico |
| --- | --- |
| `TopicTicketCreated` | `ticket.created` |
| `TopicTicketReplied` | `ticket.replied` |
| `TopicTicketNoteAdded` | `ticket.note.added` |
| `TopicTicketAssigned` | `ticket.assigned` |
| `TopicTicketStatusChanged` | `ticket.status.changed` |
| `TopicTicketEscalated` | `ticket.escalated` |
| `TopicTicketSLAWarning` | `ticket.sla.warning` |
| `TopicTicketSLABreached` | `ticket.sla.breached` |
| `TopicTicketCSATRequested` | `ticket.csat.requested` |
| `TopicTicketCSATSubmitted` | `ticket.csat.submitted` |

### Erros Sentinela

| Erro | Significado |
| --- | --- |
| `ErrNotFound` | Ticket não encontrado no tenant atual. |
| `ErrInvalidInput` | Campos obrigatórios ausentes ou inválidos. |
| `ErrInvalidStatus` | Status desconhecido ou transição inválida. |
| `ErrInvalidPriority` | Prioridade fora do conjunto permitido. |
| `ErrInvalidCSAT` | Nota CSAT fora do intervalo 1..5. |

---

## Testes Offline

```bash
cd modules/tickets && go vet ./... && go test -race -v ./...
```

Todos os testes rodam 100% offline usando `NewMemoryStore()` e relógio
controlável via `WithClock`.

---

## Licença

MIT License. Consulte o arquivo [LICENSE](../../LICENSE) para mais detalhes.
