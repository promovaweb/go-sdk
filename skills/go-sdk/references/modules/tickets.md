# Referência: `modules/tickets`

Sistema de suporte e helpdesk multi-tenant fail-closed com numeração sequencial (`TKT-00001`), SLA dinâmico por plano, pausa de SLA em `waiting_customer`, respostas públicas vs. notas internas, `PublicView`, `AIResponder`, CSAT e métricas operacionais.

## Instalação

```bash
go get github.com/promovaweb/go-sdk/modules/tickets
```

- **Import path:** `github.com/promovaweb/go-sdk/modules/tickets`
- **Dependências internas:** `core/identity`, `core/tenant`, `runtime/events`

## Quando usar e integrações

Use para filas de atendimento técnico ou suporte ao cliente com SLA diferenciado por plano/prioridade e separação estrita entre visão pública e metadados internos.

- **`runtime/events`**: publique e consuma eventos `ticket.*` via `WithEventBus(bus)`.
- **`modules/billing`**: use `WithSLAResolver` para definir prazos conforme o plano da conta.
- **`infra/db`**: aplique `tickets.Migrations()` antes de instanciar `NewSQLStore`.

## Exemplo completo

```go
package main

import (
	"context"
	"fmt"
	"log"

	"github.com/promovaweb/go-sdk/core/tenant"
	"github.com/promovaweb/go-sdk/modules/tickets"
	"github.com/promovaweb/go-sdk/runtime/events"
)

func main() {
	bus := events.NewBus()
	svc := tickets.NewService(
		tickets.NewMemoryStore(),
		tickets.WithEventBus(bus),
		tickets.WithSLAResolver(func(_ context.Context, _, _ string, p tickets.Priority) (tickets.SLAPolicy, error) {
			if p == tickets.PriorityUrgent {
				return tickets.SLAPolicy{FirstResponseMinutes: 15, ResolutionMinutes: 240}, nil
			}
			return tickets.SLAPolicy{FirstResponseMinutes: 60, ResolutionMinutes: 1440}, nil
		}),
	)
	ctx, err := tenant.WithTenant(context.Background(), "acme")
	if err != nil {
		log.Fatal(err)
	}

	t, err := svc.Create(ctx, tickets.CreateInput{
		Subject:     "Erro no checkout",
		Description: "Botão de pagamento não responde.",
		Priority:    tickets.PriorityUrgent,
		RequesterID: "usr_cliente_1",
	})
	if err != nil {
		log.Fatal(err)
	}

	if _, err := svc.AddInternalNote(ctx, t.ID, "Validando logs de gateway."); err != nil {
		log.Fatal(err)
	}
	view, err := svc.GetPublicView(ctx, t.ID)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(t.Number, view.Status)
}
```

## Principais tipos, opções e métodos

- **Construtor e opções:** `NewService(store Store, opts ...Option) *Service` (cria `NewMemoryStore()` se `store == nil`) com `WithEventBus`, `WithSLAResolver`, `WithAIResponder`, `WithClock` e `WithIDGenerator`.
- **Enums:**
  - `Priority`: `low`, `normal`, `high`, `urgent`.
  - `Status`: `open`, `in_progress`, `waiting_customer`, `waiting_internal`, `resolved`, `closed`, `reopened`.
  - `SLAState`: `on_track`, `warning`, `breached`.
  - `AssigneeKind`: `human`, `ai_agent`.
- **Tipos:** `SLAPolicy`, `SLAResolverFunc`, `AIResponderFunc`, `Attachment`, `TicketMessage`, `InternalMetadata` (nunca exposto em `PublicView`).
- **Ciclo de vida:** `Create`, `Get`, `GetPublicView`, `List`, `Assign`, `UpdateStatus`, `UpdateInternalMetadata`, `Escalate`.
- **Thread, SLA, CSAT e métricas:** `Reply`, `AddInternalNote`, `ListMessages`, `CheckSLAs`, `SubmitCSAT`, `GetMetrics`.

## Eventos e erros sentinela

- **Tópicos:** `ticket.created`, `ticket.replied`, `ticket.note.added`, `ticket.assigned`, `ticket.status.changed`, `ticket.escalated`, `ticket.sla.warning`, `ticket.sla.breached`, `ticket.csat.requested`, `ticket.csat.submitted`.
- **Erros:** `tenant.ErrMissingTenant`, `tickets.ErrNotFound`, `tickets.ErrInvalidInput`, `tickets.ErrInvalidStatus`, `tickets.ErrInvalidPriority`, `tickets.ErrInvalidCSAT`, `tickets.ErrNilDB`.

## Migrations SQL & SQLStore

```go
migrator := db.NewMigrator(sqlDB, tickets.Migrations())
if err := migrator.Up(ctx); err != nil {
	return err
}
store, err := tickets.NewSQLStore(sqlDB, tickets.WithPostgresPlaceholders())
if err != nil {
	return err
}
svc := tickets.NewService(store)
```

Exportação para Laravel:

```bash
gosdk migrations export --modules tickets --format laravel
```

## Links

- README: `https://github.com/promovaweb/go-sdk/blob/main/modules/tickets/README.md`
- Guia completo: `https://github.com/promovaweb/go-sdk/blob/main/docs/modules/tickets.md`
