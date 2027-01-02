# Módulo `modules/tickets`

O módulo `github.com/promovaweb/go-sdk/modules/tickets` fornece um sistema completo de tickets de suporte e helpdesk multi-tenant fail-closed, com numeração sequencial (`TKT-00001`), SLA dinâmico por plano, pausa de SLA em `waiting_customer`, respostas públicas vs. notas internas, anexos, `PublicView` segura, `AIResponder`, CSAT, métricas operacionais, migrações SQL embarcadas e `SQLStore` sobre `*sql.DB`.

## Visão Geral e Casos de Uso

Escolha `modules/tickets` quando sua aplicação precisar de:

- **Helpdesk multi-tenant isolado**: cada tenant possui numeração sequencial própria (`TKT-00001`, `TKT-00002`, ...).
- **SLA dinâmico por plano**: conecte `SLAResolverFunc` ao `modules/billing` para definir prazos de primeira resposta e resolução por conta/prioridade.
- **Pausa automática em espera**: entrar em `waiting_customer` pausa o relógio SLA e estende os prazos ao retomar.
- **Portal do cliente seguro**: `GetPublicView` remove `InternalMetadata` e notas internas automaticamente.
- **Triagem com IA**: `WithAIResponder` permite responder ou gerar rascunho interno na abertura do chamado.

## Instalação e Dependências

```bash
go get github.com/promovaweb/go-sdk/modules/tickets
```

- **Import path:** `github.com/promovaweb/go-sdk/modules/tickets`
- **Go:** `1.27+`
- **Dependências internas:** `core/identity`, `core/tenant` e `runtime/events`

## Arquitetura e Segurança

- **Fail-closed por tenant**: todos os métodos de `Service` exigem tenant válido em `context.Context` via `tenant.Require`.
- **Separação público vs. interno**: `GetPublicView` garante que notas internas (`AddInternalNote`) e `InternalMetadata` nunca vazem para o cliente final.
- **Monitoramento de SLA**: `CheckSLAs` detecta `warning` e `breached`, emitindo `ticket.sla.warning` e `ticket.sla.breached`.

## Exemplos Completos de Código

### 1. Setup com SLA dinâmico por conta

```go
package main

import (
	"context"
	"fmt"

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
		Subject:     "Erro ao exportar relatório",
		Priority:    tickets.PriorityHigh,
		RequesterID: "user-42",
		AccountID:   "acc-enterprise",
	})
	if err != nil {
		panic(err)
	}
	fmt.Println(tk.Number, tk.SLAState)
}
```

### 2. Visão pública segura e CSAT

```go
// Nota interna (oculta na visão pública)
_ = svc.AddInternalNote(ctx, tk.ID, "Validando query no banco.")

// Visão pública segura para o portal do cliente
view, err := svc.GetPublicView(ctx, tk.ID)
if err != nil {
	return err
}

// Avaliação CSAT (1..5)
_, err = svc.SubmitCSAT(ctx, tk.ID, 5, "Atendimento rápido!")
_ = view
```

## Persistência SQL, Migrations e Laravel

```go
package main

import (
	"context"
	"database/sql"

	"github.com/promovaweb/go-sdk/infra/db"
	"github.com/promovaweb/go-sdk/modules/tickets"
)

func setupTicketsSQL(ctx context.Context, sqlDB *sql.DB) (*tickets.Service, error) {
	migrator := db.NewMigrator(sqlDB, tickets.Migrations())
	if err := migrator.Up(ctx); err != nil {
		return nil, err
	}

	store, err := tickets.NewSQLStore(sqlDB, tickets.WithPostgresPlaceholders())
	if err != nil {
		return nil, err
	}
	return tickets.NewService(store), nil
}
```

Exportação de migrations para projetos Laravel:

```bash
gosdk migrations export --modules tickets --format laravel
```

## Referência Completa da API

- **Tipos principais:**
  - `Priority`, `Status`, `SLAState`, `AssigneeKind`, `SLAPolicy`, `SLAResolverFunc`, `AIResponderFunc`.
  - `Attachment`, `TicketMessage`, `InternalMetadata`, `Ticket`, `PublicTicket`, `PublicTicketView`, `TicketMetrics`, `Filter`.
  - `Store`, `MemoryStore`, `SQLStore`, `Service`, `Option`.
- **Opções:**
  - `WithEventBus`, `WithSLAResolver`, `WithAIResponder`, `WithClock`, `WithIDGenerator`, `WithPostgresPlaceholders`.
- **Métodos de `Service`:**
  - `Create`, `Get`, `ListMessages`, `GetPublicView`, `List`, `Reply`, `AddInternalNote`, `Assign`, `UpdateStatus`, `UpdateInternalMetadata`, `Escalate`, `CheckSLAs`, `SubmitCSAT`, `GetMetrics`.
- **Eventos emitidos no `runtime/events.Bus`:**
  - `ticket.created`, `ticket.replied`, `ticket.note.added`, `ticket.assigned`, `ticket.status.changed`, `ticket.escalated`, `ticket.sla.warning`, `ticket.sla.breached`, `ticket.csat.requested`, `ticket.csat.submitted`.

## Testes Offline

```bash
cd modules/tickets && GOWORK=off go vet ./... && GOWORK=off go test -race -v ./...
```

## Links Úteis

- [README do módulo](../../modules/tickets/README.md)
- [Código-fonte](../../modules/tickets/)
