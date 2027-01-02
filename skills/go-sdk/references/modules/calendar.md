# Referência: `modules/calendar`

- **Módulo:** `github.com/promovaweb/go-sdk/modules/calendar`
- **Pacote:** `calendar`
- **Dependências:** `core/identity`, `core/tenant`, `runtime/events`

## Quando usar

Use `modules/calendar` para agendas multi-tenant, tipos de evento agendáveis (`EventType`), reservas atômicas e holds temporários (`SlotHold`), agendamento em equipe (`RoundRobin`/`Collective`), exceções de data (`DateOverride`) e recorrência (`ExcludedDates`), lembretes via `runtime/events.Bus` e exportação `.ics` (RFC 5545).

## Contrato principal

- `Calendar` / `TimeWindow` / `DateOverride`: expediente semanal, fuso, buffers e exceções por data `YYYY-MM-DD` (`Closed` ou `Windows`).
- `EventType` / `BookingQuestion` / `ReminderRule`: duração, `SlotInterval`, `BufferBefore`/`BufferAfter`, `MinNotice`, `MaxAdvanceDays`, `MaxBookingsPerDay`/`Week`, `MaxSeats`, `RequiresConfirmation`, preço, `DefaultReminders`, `CancellationMinNotice`, `Active`.
- `SlotHold`: reserva temporária com `ExpiresAt` e `ConfirmedEventID`.
- `Event` / `NewEvent(...)`: inclui `EventTypeID`, `AttendanceStatus` (`pending`/`attended`/`no_show`), `RescheduledFrom`, `CancelReason`, `Answers`, `Participants`, `MeetingURL`, `ExternalID`/`ExternalSource`.
- `Recurrence`: `Frequency`, `Interval`, `Until`, `Count`, `ExcludedDates []string`.
- `TeamMode`: `TeamModeRoundRobin`, `TeamModeCollective`; `TeamSlot`: `Start`, `End`, `AvailableCalendarIDs`.
- `ScheduledReminder` e `MeetingLinkProvider` (`CreateMeetingLink(ctx, Event) (string, error)`).
- `NewService(store Store, opts ...Option)`: `WithClock`, `WithIDGenerator`, `WithEventBus`, `WithMeetingLinkProvider`.

## Métodos de `Service` e Funções

Todos os métodos de `Service` são fail-closed em `tenant.FromContext(ctx)`:

- **Agendas e Overrides:** `CreateCalendar`, `GetCalendar`, `ListCalendars`, `UpdateCalendar`, `DeleteCalendar`, `SetDateOverride`, `ListDateOverrides`, `DeleteDateOverride`.
- **Blocos e Slots:** `AddBlock`, `ListBlocks`, `DeleteBlock`, `AvailableSlots`, `AvailableSlotsForEventType`.
- **Tipos de Evento:** `CreateEventType`, `GetEventType`, `GetEventTypeBySlug`, `ListEventTypes`, `UpdateEventType`, `DeleteEventType`.
- **Booking e Holds:** `HoldSlot`, `ReleaseHold`, `ConfirmHold`, `Book`, `Reschedule`, `Cancel`, `MarkAttended`, `MarkNoShow`.
- **Equipe:** `AvailableTeamSlots`, `BookTeam`.
- **Eventos e Recorrência:** `Create`, `Get`, `Update`, `Delete`, `FindByExternalID`, `Range`, `Conflicts`, `ExcludeOccurrence`.
- **Lembretes e ICS:** `ProcessDueReminders`, `ExportEventICS`, `ExportCalendarICS`.

## Tópicos no `runtime/events.Bus`

- `calendar.booking.created`
- `calendar.booking.rescheduled`
- `calendar.booking.canceled`
- `calendar.reminder.due`

## Erros sentinelas

- `tenant.ErrMissingTenant`
- `ErrNotFound`, `ErrCalendarNotFound`, `ErrAlreadyExists`, `ErrNotSupported`
- `ErrInvalidEvent`, `ErrInvalidCalendar`, `ErrInvalidBlock`, `ErrInvalidTimeRange`, `ErrInvalidRecurrence`
- `ErrEventTypeNotFound`, `ErrInvalidEventType`, `ErrEventTypeInactive`
- `ErrSlotUnavailable`, `ErrHoldNotFound`, `ErrHoldExpired`, `ErrHoldAlreadyConfirmed`
- `ErrMinNoticeNotMet`, `ErrMaxAdvanceExceeded`, `ErrBookingLimitReached`, `ErrCancellationNotice`
- `ErrInvalidDateOverride`, `ErrInvalidTeamMode`
