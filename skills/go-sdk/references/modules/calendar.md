# Referência: `modules/calendar`

Motor multi-tenant fail-closed de agendas e agendamento, com tipos de evento (`EventType`), reservas atômicas e holds temporários (`SlotHold`), agendamento em equipe (`RoundRobin`/`Collective`), exceções de data (`DateOverride`), recorrência (`ExcludedDates`), lembretes via `runtime/events.Bus` e exportação `.ics` (RFC 5545).

## Instalação

```bash
go get github.com/promovaweb/go-sdk/modules/calendar
```

- **Pacote:** `calendar`
- **Dependências:** `core/identity`, `core/tenant`, `runtime/events`

## Quando usar e integrações

Use para consultas, mentorias, reuniões e reservas com prevenção de double-booking e distribuição em equipe.

- **`modules/billing`**: use `HoldSlot` durante o checkout e confirme com `ConfirmHold` após pagamento aprovado.
- **`runtime/events`**: consuma `calendar.booking.*` e `calendar.reminder.due` para notificações.
- **`modules/calendar/google`**: sincronize eventos com agendas externas.

## Exemplo completo de uso

```go
package main

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/promovaweb/go-sdk/core/tenant"
	"github.com/promovaweb/go-sdk/modules/calendar"
	"github.com/promovaweb/go-sdk/runtime/events"
)

func main() {
	bus := events.NewBus()
	svc := calendar.NewService(calendar.NewMemoryStore(), calendar.WithEventBus(bus))
	ctx, err := tenant.WithTenant(context.Background(), "clinica-alpha")
	if err != nil {
		log.Fatal(err)
	}

	cal, err := svc.CreateCalendar(ctx, calendar.Calendar{
		ID:       "dra-ana",
		Name:     "Agenda Dra. Ana",
		Timezone: "America/Sao_Paulo",
	})
	if err != nil {
		log.Fatal(err)
	}
	et, err := svc.CreateEventType(ctx, calendar.EventType{
		CalendarID: cal.ID,
		Slug:       "consulta-inicial",
		Title:      "Consulta Inicial",
		Duration:   30 * time.Minute,
	})
	if err != nil {
		log.Fatal(err)
	}

	startsAt := time.Now().UTC().Add(24 * time.Hour).Truncate(time.Hour)
	hold, err := svc.HoldSlot(ctx, calendar.HoldSlotInput{
		CalendarID:  cal.ID,
		EventTypeID: et.ID,
		StartsAt:    startsAt,
		TTL:         10 * time.Minute,
	})
	if err != nil {
		log.Fatal(err)
	}
	ev, err := svc.ConfirmHold(ctx, hold.ID, calendar.BookInput{
		Title:        "Consulta - João Souza",
		Participants: []calendar.Participant{{Email: "joao@exemplo.com", Name: "João Souza"}},
	})
	if err != nil {
		log.Fatal(err)
	}
	icsData, err := svc.ExportEventICS(ctx, ev.ID)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(ev.ID, len(icsData))
}
```

## Principais tipos, opções e métodos

- **Tipos:**
  - `Calendar`, `TimeWindow`, `DateOverride`, `AvailabilityBlock`, `BlockKind`, `Slot`.
  - `EventType`, `BookingQuestion`, `ReminderRule`, `ScheduledReminder`, `SlotHold`.
  - `Event`, `EventStatus`, `AttendanceStatus`, `Participant`, `ParticipantStatus`.
  - `Recurrence`, `Frequency`, `Occurrence`, `TeamMode` (`TeamModeRoundRobin`, `TeamModeCollective`), `TeamSlot`, `MeetingLinkProvider`.
- **Opções `Service`:** `WithClock`, `WithIDGenerator`, `WithEventBus`, `WithMeetingLinkProvider`.
- **Opções `SQLStore`:** `WithPostgresPlaceholders()`.
- **Métodos de `Service` (fail-closed em `tenant.FromContext`):**
  - Agendas e overrides: `CreateCalendar`, `GetCalendar`, `ListCalendars`, `UpdateCalendar`, `DeleteCalendar`, `SetDateOverride`, `ListDateOverrides`, `DeleteDateOverride`.
  - Tipos e slots: `CreateEventType`, `GetEventType`, `GetEventTypeBySlug`, `ListEventTypes`, `UpdateEventType`, `DeleteEventType`, `AddBlock`, `ListBlocks`, `DeleteBlock`, `AvailableSlots`, `AvailableSlotsForEventType`.
  - Booking e equipe: `HoldSlot`, `ReleaseHold`, `ConfirmHold`, `Book`, `Reschedule`, `Cancel`, `MarkAttended`, `MarkNoShow`, `AvailableTeamSlots`, `BookTeam`.
  - Eventos, lembretes e ICS: `Create`, `Get`, `Update`, `Delete`, `FindByExternalID`, `Range`, `Conflicts`, `ExcludeOccurrence`, `ProcessDueReminders`, `ExportEventICS`, `ExportCalendarICS`.

## Eventos (`runtime/events.Bus`)

- `calendar.booking.created`, `calendar.booking.rescheduled`, `calendar.booking.canceled`, `calendar.reminder.due`

## Erros sentinela

- `tenant.ErrMissingTenant`, `ErrNotFound`, `ErrCalendarNotFound`, `ErrAlreadyExists`, `ErrNotSupported`
- `ErrInvalidEvent`, `ErrInvalidCalendar`, `ErrInvalidBlock`, `ErrInvalidTimeRange`, `ErrInvalidRecurrence`
- `ErrEventTypeNotFound`, `ErrInvalidEventType`, `ErrEventTypeInactive`, `ErrInvalidDateOverride`, `ErrInvalidTeamMode`
- `ErrSlotUnavailable`, `ErrHoldNotFound`, `ErrHoldExpired`, `ErrHoldAlreadyConfirmed`
- `ErrMinNoticeNotMet`, `ErrMaxAdvanceExceeded`, `ErrBookingLimitReached`, `ErrCancellationNotice`

## Migrations SQL & SQLStore

```go
migrator := db.NewMigrator(sqlDB, calendar.Migrations())
if err := migrator.Up(ctx); err != nil {
	return nil, err
}
store, err := calendar.NewSQLStore(sqlDB, calendar.WithPostgresPlaceholders())
if err != nil {
	return nil, err
}
svc := calendar.NewService(store)
```

Exportação para Laravel:

```bash
gosdk migrations export --modules calendar --format laravel
```

## Links diretos

- README: https://github.com/promovaweb/go-sdk/blob/main/modules/calendar/README.md
- Guia completo: https://github.com/promovaweb/go-sdk/blob/main/docs/modules/calendar.md
