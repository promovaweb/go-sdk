# Módulo `modules/calendar`

O módulo `github.com/promovaweb/go-sdk/modules/calendar` fornece um motor completo de agendas e agendamento multi-tenant, com suporte a múltiplas agendas por tenant, tipos de evento (`EventType`), reservas atômicas e holds temporários (`SlotHold`), agendamento em equipe (`RoundRobin` e `Collective`), exceções de data (`DateOverride`) e recorrência (`ExcludedDates`), lembretes em tempo real via `runtime/events.Bus` e exportação iCalendar (`.ics` / RFC 5545).

## Instalação e Dependências

```bash
go get github.com/promovaweb/go-sdk/modules/calendar
```

- **Import path:** `github.com/promovaweb/go-sdk/modules/calendar`
- **Go:** `1.27+`
- **Dependências:** `core/identity`, `core/tenant`, `runtime/events`

---

## Visão Geral

O módulo desacopla as regras de agendamento da persistência por meio de `Store` e das extensões opcionais `CalendarStore`, `BlockStore`, `EventTypeStore`, `HoldStore`, `DateOverrideStore` e `ReminderStore`, entregando `MemoryStore` thread-safe pronto para testes offline.

Principais recursos:

- **Fail-closed por tenant:** todos os métodos de `Service` exigem um tenant válido em `context.Context` via `tenant.FromContext`.
- **Tipos de evento (`EventType`):** duração, intervalo de slot, buffers, `MinNotice`, `MaxAdvanceDays`, `MaxBookingsPerDay`, `MaxBookingsPerWeek`, `MaxSeats` (aulas/grupos), `RequiresConfirmation`, preço, perguntas de formulário, lembretes padrão e `CancellationMinNotice`.
- **Reserva atômica e holds:** `HoldSlot` com TTL evita double-booking durante pagamento; `ConfirmHold` e `Book` validam todas as regras sob exclusão mútua, chamam `MeetingLinkProvider` e publicam eventos no `runtime/events.Bus`.
- **Ciclo de vida:** `Reschedule`, `Cancel`, `MarkAttended` e `MarkNoShow`.
- **Agendamento em equipe:** `AvailableTeamSlots` e `BookTeam` nos modos `TeamModeRoundRobin` (menor carga) e `TeamModeCollective` (interseção atômica).
- **Exceções:** `DateOverride` por data `YYYY-MM-DD` e `ExcludedDates` / `ExcludeOccurrence` em recorrências.
- **Lembretes e `.ics`:** `ProcessDueReminders` (idempotente, publica `calendar.reminder.due`) e `ExportEventICS` / `ExportCalendarICS` em stdlib pura (RFC 5545).

---

## Referência Rápida

- **Tipos:** `Calendar`, `TimeWindow`, `DateOverride`, `Event`, `EventStatus`, `AttendanceStatus`, `Participant`, `ParticipantStatus`, `AvailabilityBlock`, `BlockKind`, `Slot`, `EventType`, `BookingQuestion`, `ReminderRule`, `SlotHold`, `HoldSlotInput`, `BookInput`, `BookTeamInput`, `TeamMode`, `TeamSlot`, `ScheduledReminder`, `MeetingLinkProvider`, `Frequency`, `Recurrence`, `Occurrence`, `MemoryStore`, `Service`, `Option`.
- **Opções:** `WithClock`, `WithIDGenerator`, `WithEventBus`, `WithMeetingLinkProvider`.
- **Agendas e Overrides:** `CreateCalendar`, `GetCalendar`, `ListCalendars`, `UpdateCalendar`, `DeleteCalendar`, `SetDateOverride`, `ListDateOverrides`, `DeleteDateOverride`.
- **Tipos de Evento e Slots:** `CreateEventType`, `GetEventType`, `GetEventTypeBySlug`, `ListEventTypes`, `UpdateEventType`, `DeleteEventType`, `AvailableSlots`, `AvailableSlotsForEventType`.
- **Booking e Holds:** `HoldSlot`, `ReleaseHold`, `ConfirmHold`, `Book`, `Reschedule`, `Cancel`, `MarkAttended`, `MarkNoShow`.
- **Equipe:** `AvailableTeamSlots`, `BookTeam`.
- **Eventos, Recorrência, Lembretes e ICS:** `Create`, `Get`, `Update`, `Delete`, `FindByExternalID`, `Range`, `Conflicts`, `ExcludeOccurrence`, `ProcessDueReminders`, `ExportEventICS`, `ExportCalendarICS`.
- **Tópicos no `runtime/events.Bus`:** `calendar.booking.created`, `calendar.booking.rescheduled`, `calendar.booking.canceled`, `calendar.reminder.due`.
