# Referência: `modules/calendar`

- **Módulo:** `github.com/promovaweb/go-sdk/modules/calendar`
- **Pacote:** `calendar`
- **Dependências:** `github.com/promovaweb/go-sdk/core/identity`, `github.com/promovaweb/go-sdk/core/tenant`

## Quando usar

Use `modules/calendar` quando o domínio precisar de agenda multi-tenant com cadastro de eventos, recorrência simples (diária, semanal ou mensal), expansão de ocorrências por intervalo e detecção de conflitos de horário.

## Contrato principal

- `Frequency`: `FreqNone`, `FreqDaily`, `FreqWeekly`, `FreqMonthly`.
- `Recurrence`: `Frequency`, `Interval`, `Until`, `Count`.
- `Event`: `ID`, `TenantID`, `CalendarID`, `Title`, `Description`, `Location`, `StartsAt`, `EndsAt`, `AllDay`, `Recurrence`, `Attendees`, `CreatedBy`, `Metadata`.
- `Occurrence`: `EventID`, `CalendarID`, `Title`, `StartsAt`, `EndsAt`.
- `Store`: interface de persistência isolada por `tenantID`.
- `NewMemoryStore() *MemoryStore`: implementação thread-safe em memória.
- `NewService(store Store, opts ...Option) *Service`: aceita `WithClock` e `WithIDGenerator`.

## Métodos de `Service`

Todos exigem tenant válido no `ctx` via `tenant.FromContext(ctx)` (fail-closed, retornando `tenant.ErrMissingTenant` na ausência):

- `Create(ctx, event) (Event, error)`: valida `EndsAt.After(StartsAt)` e recorrência, preenche `CreatedBy` via `identity.FromContext` quando vazio e persiste no tenant atual.
- `Get(ctx, eventID) (Event, error)`: retorna o evento do tenant atual.
- `Update(ctx, event) (Event, error)`: valida e atualiza um evento existente no tenant atual.
- `Delete(ctx, eventID) error`: remove o evento do tenant atual.
- `Range(ctx, calendarID, from, to) ([]Occurrence, error)`: expande eventos únicos e recorrentes que sobrepõem `[from, to)` ordenados por `StartsAt`.
- `Conflicts(ctx, calendarID, startsAt, endsAt, excludeEventID) ([]Occurrence, error)`: retorna ocorrências sobrepostas no calendário, podendo excluir `excludeEventID`.

## Erros sentinelas

- `tenant.ErrMissingTenant`
- `calendar.ErrNotFound`
- `calendar.ErrAlreadyExists`
- `calendar.ErrInvalidEvent`
- `calendar.ErrInvalidTimeRange`
- `calendar.ErrInvalidRecurrence`
