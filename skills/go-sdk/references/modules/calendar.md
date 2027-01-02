# Referência: `modules/calendar`

- **Módulo:** `github.com/promovaweb/go-sdk/modules/calendar`
- **Pacote:** `calendar`
- **Dependências:** `github.com/promovaweb/go-sdk/core/identity`, `github.com/promovaweb/go-sdk/core/tenant`

## Quando usar

Use `modules/calendar` quando o domínio precisar de múltiplas agendas multi-tenant, eventos ricos (participantes, preço, link de reunião, sincronização externa), blocos de disponibilidade livres/ocupados, cálculo de slots disponíveis com buffers e fuso horário, recorrência simples e detecção de conflitos.

## Contrato principal

- `Calendar`: `ID`, `TenantID`, `Name`, `Timezone`, `OwnerID`, `Color`, `DefaultSlotMinutes`, `BufferBefore`, `BufferAfter`, `WorkingHours map[time.Weekday][]TimeWindow`.
- `TimeWindow`: `Start`, `End` (`"HH:MM"`).
- `Event` / `NewEvent(...)`: `ID`, `TenantID`, `CalendarID`, `Title`, `Description`, `Location`, `MeetingURL`, `StartsAt`, `EndsAt`, `AllDay`, `Recurrence`, `Attendees`, `Participants`, `PriceCents`, `Currency`, `ExternalID`, `ExternalSource`, `Busy`, `Status`, `CreatedBy`, `Metadata`.
- `Participant`: `Name`, `Email`, `Role`, `Status` (`ParticipantPending`, `ParticipantAccepted`, `ParticipantDeclined`).
- `EventStatus`: `EventConfirmed`, `EventTentative`, `EventCancelled`.
- `AvailabilityBlock`: `ID`, `TenantID`, `CalendarID`, `Kind` (`BlockFree`, `BlockBusy`), `Start`, `End`, `Reason`.
- `Slot`: `Start`, `End`.
- `Frequency`: `FreqNone`, `FreqDaily`, `FreqWeekly`, `FreqMonthly`.
- `Recurrence`: `Frequency`, `Interval`, `Until`, `Count`.
- `Occurrence`: `EventID`, `CalendarID`, `Title`, `StartsAt`, `EndsAt`.
- `Store`, `CalendarStore`, `BlockStore` e `NewMemoryStore() *MemoryStore`.
- `NewService(store Store, opts ...Option) *Service`: aceita `WithClock` e `WithIDGenerator`.

## Métodos de `Service`

Todos exigem tenant válido no `ctx` via `tenant.FromContext(ctx)` (fail-closed, retornando `tenant.ErrMissingTenant` na ausência):

- **Agendas:** `CreateCalendar`, `GetCalendar`, `ListCalendars`, `UpdateCalendar`, `DeleteCalendar`.
- **Blocos:** `AddBlock`, `ListBlocks(ctx, calendarID, from, to)`, `DeleteBlock`.
- **Slots:** `AvailableSlots(ctx, calendarID, from, to, slotDuration) ([]Slot, error)` — respeita `WorkingHours` no `Timezone` da agenda, `BlockFree`, `BlockBusy`, eventos `Busy` não cancelados (incluindo recorrências) e `BufferBefore`/`BufferAfter`.
- **Eventos:** `Create`, `Get`, `Update`, `Delete`, `FindByExternalID(ctx, calendarID, source, externalID)`, `Range`, `Conflicts`.

## Erros sentinelas

- `tenant.ErrMissingTenant`
- `calendar.ErrNotFound`, `calendar.ErrCalendarNotFound`, `calendar.ErrAlreadyExists`
- `calendar.ErrInvalidEvent`, `calendar.ErrInvalidCalendar`, `calendar.ErrInvalidBlock`
- `calendar.ErrInvalidTimeRange`, `calendar.ErrInvalidRecurrence`, `calendar.ErrNotSupported`
