# Referência: `modules/tickets`

- **Módulo:** `github.com/promovaweb/go-sdk/modules/tickets`
- **Pacote:** `tickets`
- **Dependências:** `core/identity`, `core/tenant`, `runtime/events`

## Quando usar

Use `modules/tickets` para sistemas de suporte e helpdesk multi-tenant fail-closed com numeração `TKT-00001`, SLA dinâmico por plano, pausa de SLA em `waiting_customer`, respostas públicas vs. notas internas, `PublicView` sem metadados internos, `AIResponder`, CSAT e métricas operacionais.

## Contrato principal

- `Priority`: `low`, `normal`, `high`, `urgent`.
- `Status`: `open`, `in_progress`, `waiting_customer`, `waiting_internal`, `resolved`, `closed`, `reopened`.
- `SLAState`: `on_track`, `warning`, `breached`.
- `AssigneeKind`: `human`, `ai_agent`.
- `SLAPolicy`: `{FirstResponseMinutes, ResolutionMinutes, WarningThresholdPercent}`.
- `SLAResolverFunc`: `func(ctx context.Context, requesterID, accountID string, priority Priority) (SLAPolicy, error)`.
- `AIResponderFunc`: `func(ctx context.Context, t Ticket) (reply string, asInternalDraft bool, confidence float64, err error)`.
- `InternalMetadata`: `{Urgency, Impact, Severity, RootCause}` (nunca exposto em `PublicView()`).
- `NewService(store Store, opts ...Option)`: `WithEventBus`, `WithSLAResolver`, `WithAIResponder`, `WithClock`, `WithIDGenerator`.
- `NewSQLStore(db *sql.DB, opts ...SQLOption)`: `WithPostgresPlaceholders`.
- `Migrations() fs.FS`: SQL embarcado (`0001_create_tickets_tables.sql`).

## Métodos de `Service`

- **Ciclo de vida:** `Create`, `Get`, `GetPublicView`, `List`, `Assign`, `UpdateStatus`, `UpdateInternalMetadata`, `Escalate`.
- **Thread:** `Reply`, `AddInternalNote`, `ListMessages`.
- **SLA, CSAT e Métricas:** `CheckSLAs`, `SubmitCSAT`, `GetMetrics`.

## Tópicos no `runtime/events.Bus`

- `ticket.created`, `ticket.replied`, `ticket.note.added`, `ticket.assigned`, `ticket.status.changed`, `ticket.escalated`
- `ticket.sla.warning`, `ticket.sla.breached`
- `ticket.csat.requested`, `ticket.csat.submitted`

## Erros sentinelas

- `tenant.ErrMissingTenant`
- `ErrNotFound`, `ErrInvalidInput`, `ErrInvalidStatus`, `ErrInvalidPriority`, `ErrInvalidCSAT`, `ErrNilDB`
