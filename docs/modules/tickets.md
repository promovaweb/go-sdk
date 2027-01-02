# Módulo `modules/tickets`

O módulo `github.com/promovaweb/go-sdk/modules/tickets` fornece um sistema completo de tickets de suporte e helpdesk multi-tenant fail-closed, com numeração sequencial (`TKT-00001`), SLA dinâmico por plano, pausa de SLA em `waiting_customer`, respostas públicas vs. notas internas, anexos, `PublicView` segura, `AIResponder`, CSAT, métricas operacionais, migrações SQL embarcadas e `SQLStore` sobre `*sql.DB`.

## Instalação e Dependências

```bash
go get github.com/promovaweb/go-sdk/modules/tickets
```

- **Import path:** `github.com/promovaweb/go-sdk/modules/tickets`
- **Go:** `1.27+`
- **Dependências:** `core/identity`, `core/tenant`, `runtime/events`

---

## Visão Geral

O módulo desacopla a persistência por meio da interface `Store` (`MemoryStore` thread-safe e `SQLStore` sobre `*sql.DB`, zero CGO) e oferece `Migrations() fs.FS` compatível com `infra/db.Migrator`.

Principais recursos:

- **Fail-closed por tenant:** todos os métodos de `Service` exigem tenant válido em `context.Context` via `tenant.Require`.
- **SLA dinâmico (`SLAResolverFunc`):** calcula `FirstResponseDueAt` e `ResolutionDueAt` conforme solicitante, conta e prioridade (plugável com `modules/billing`).
- **Pausa de SLA:** `UpdateStatus` pausa o relógio em `waiting_customer` e estende os prazos ao retomar.
- **Visão pública segura (`GetPublicView`):** remove `InternalMetadata` e notas internas (`InternalNote == true`).
- **AIResponder (`AIResponderFunc`):** responde automaticamente (como resposta pública ou rascunho interno) na criação do ticket.
- **CSAT e Métricas:** `SubmitCSAT` (1..5) e `GetMetrics(ctx, from, to)`.

---

## Referência Rápida

- **Tipos:** `Priority`, `Status`, `SLAState`, `AssigneeKind`, `SLAPolicy`, `SLAResolverFunc`, `AIResponderFunc`, `Attachment`, `TicketMessage`, `InternalMetadata`, `Ticket`, `PublicTicket`, `PublicTicketView`, `TicketMetrics`, `Filter`, `Store`, `MemoryStore`, `SQLStore`, `Service`, `Option`.
- **Opções:** `WithEventBus`, `WithSLAResolver`, `WithAIResponder`, `WithClock`, `WithIDGenerator`, `WithPostgresPlaceholders`.
- **Métodos de `Service`:** `Create`, `Get`, `ListMessages`, `GetPublicView`, `List`, `Reply`, `AddInternalNote`, `Assign`, `UpdateStatus`, `UpdateInternalMetadata`, `Escalate`, `CheckSLAs`, `SubmitCSAT`, `GetMetrics`.
- **Tópicos no `runtime/events.Bus`:** `ticket.created`, `ticket.replied`, `ticket.note.added`, `ticket.assigned`, `ticket.status.changed`, `ticket.escalated`, `ticket.sla.warning`, `ticket.sla.breached`, `ticket.csat.requested`, `ticket.csat.submitted`.
