# `modules/calendar`: Motor de Agendas e Agendamento Multi-Tenant

[![Go Reference](https://pkg.go.dev/badge/github.com/promovaweb/go-sdk/modules/calendar.svg)](https://pkg.go.dev/badge/github.com/promovaweb/go-sdk/modules/calendar)

O módulo `modules/calendar` oferece gestão completa de múltiplas agendas por tenant, tipos de evento agendáveis (`EventType`), reservas atômicas e holds temporários (`SlotHold`), agendamento em equipe (`RoundRobin` e `Collective`), exceções de data (`DateOverride`) e recorrência (`ExcludedDates`), lembretes com eventos em tempo real via `runtime/events.Bus`, geração automática de links de reunião e exportação iCalendar (`.ics` / RFC 5545).

Todas as operações de `Service` são fail-closed em relação ao tenant: sem um identificador válido no `context.Context` via `tenant.FromContext`, o serviço retorna `tenant.ErrMissingTenant`.

---

## Instalação e Dependências

```bash
go get github.com/promovaweb/go-sdk/modules/calendar
```

- **Módulo:** `github.com/promovaweb/go-sdk/modules/calendar`
- **Versão mínima do Go:** `go 1.27`
- **Dependências:** `core/identity`, `core/tenant` e `runtime/events`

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

## Exemplo Completo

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
	defer bus.Close()

	svc := calendar.NewService(
		calendar.NewMemoryStore(),
		calendar.WithEventBus(bus),
	)

	ctx, err := tenant.WithTenant(context.Background(), "clinica-acme")
	if err != nil {
		log.Fatal(err)
	}

	loc, _ := time.LoadLocation("America/Sao_Paulo")
	cal, err := svc.CreateCalendar(ctx, calendar.Calendar{
		ID:                 "dra-ana",
		Name:               "Dra. Ana",
		Timezone:           "America/Sao_Paulo",
		DefaultSlotMinutes: 30,
		WorkingHours: map[time.Weekday][]calendar.TimeWindow{
			time.Monday: {{Start: "09:00", End: "12:00"}},
		},
	})
	if err != nil {
		log.Fatal(err)
	}

	et, err := svc.CreateEventType(ctx, calendar.EventType{
		CalendarID:            cal.ID,
		Slug:                  "consulta-inicial",
		Name:                  "Consulta Inicial",
		Duration:              30 * time.Minute,
		MinNotice:             time.Hour,
		MaxAdvanceDays:        30,
		MaxBookingsPerDay:     8,
		MaxSeats:              1,
		CancellationMinNotice: 2 * time.Hour,
		DefaultReminders:      []calendar.ReminderRule{{Offset: time.Hour, Channel: "whatsapp"}},
		Active:                true,
	})
	if err != nil {
		log.Fatal(err)
	}

	start := time.Date(2027, 8, 2, 10, 0, 0, 0, loc)
	hold, err := svc.HoldSlot(ctx, calendar.HoldSlotInput{
		EventTypeID: et.ID,
		HeldBy:      "paciente-01",
		StartsAt:    start,
		TTL:         10 * time.Minute,
	})
	if err != nil {
		log.Fatal(err)
	}

	ev, err := svc.ConfirmHold(ctx, hold.ID, calendar.BookInput{
		Participants: []calendar.Participant{
			{Name: "Maria", Email: "maria@example.com", Role: "patient"},
		},
	})
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("Agendado:", ev.ID)
	fmt.Println(calendar.ExportEventICS(ev))
}
```

---

## Referência da API

### Agendas e Exceções de Data (`Calendar`, `TimeWindow`, `DateOverride`)

- `CreateCalendar`, `GetCalendar`, `ListCalendars`, `UpdateCalendar`, `DeleteCalendar`.
- `SetDateOverride`, `ListDateOverrides`, `DeleteDateOverride`: sobrescrevem `WorkingHours` em uma data `YYYY-MM-DD` (feriado fechado com `Closed: true` ou janelas reduzidas em `Windows`).

### Tipos de Evento (`EventType`, `BookingQuestion`, `ReminderRule`)

- `CreateEventType`, `GetEventType`, `GetEventTypeBySlug`, `ListEventTypes`, `UpdateEventType`, `DeleteEventType`.
- `AvailableSlotsForEventType(ctx, eventTypeID, from, to) ([]Slot, error)`: calcula slots respeitando `MinNotice`, `MaxAdvanceDays`, `MaxBookingsPerDay`, `MaxBookingsPerWeek`, `MaxSeats` (`Slot.RemainingSeats`), `SlotInterval`, buffers, `DateOverride`, holds ativos e `ExcludedDates`.

### Reserva Atômica, Holds e Ciclo de Vida

- `HoldSlot(ctx, HoldSlotInput) (SlotHold, error)`, `ReleaseHold(ctx, holdID) error`, `ConfirmHold(ctx, holdID, BookInput) (Event, error)`.
- `Book(ctx, BookInput) (Event, error)`: valida regras do `EventType`, aciona `MeetingLinkProvider` quando configurado, agenda lembretes e publica `calendar.booking.created` no `runtime/events.Bus`.
- `Reschedule(ctx, eventID, newStart, newEnd, reason) (Event, error)`: respeita `CancellationMinNotice`, grava `RescheduledFrom` e publica `calendar.booking.rescheduled`.
- `Cancel(ctx, eventID, reason) (Event, error)`: respeita `CancellationMinNotice`, marca `Status = EventCanceled` e publica `calendar.booking.canceled`.
- `MarkAttended(ctx, eventID)` e `MarkNoShow(ctx, eventID)`: atualizam `AttendanceStatus` (`pending`, `attended`, `no_show`).

### Agendamento em Equipe (`TeamMode`, `TeamSlot`)

- `TeamModeRoundRobin` (`"round_robin"`) e `TeamModeCollective` (`"collective"`).
- `AvailableTeamSlots(ctx, calendarIDs, mode, from, to, duration) ([]TeamSlot, error)`.
- `BookTeam(ctx, BookTeamInput) (Event, error)`: escolhe a agenda livre de menor carga em `RoundRobin` ou reserva todas atomicamente em `Collective`.

### Recorrência, Lembretes e Exportação `.ics`

- `Recurrence.ExcludedDates` (`YYYY-MM-DD`) e `ExcludeOccurrence(ctx, eventID, date) error`.
- `WithEventBus(*events.Bus)`, `WithMeetingLinkProvider(MeetingLinkProvider)` e `ProcessDueReminders(ctx) ([]ScheduledReminder, error)` (idempotente, publica `calendar.reminder.due`).
- `ExportEventICS(ev Event) string` e `ExportCalendarICS(cal Calendar, events []Event) string` em stdlib pura (RFC 5545).

### Persistência e Erros

- Interfaces: `Store`, `CalendarStore`, `BlockStore`, `EventTypeStore`, `HoldStore`, `DateOverrideStore`, `ReminderStore`, todas implementadas em `MemoryStore`.
- Erros sentinelas: `tenant.ErrMissingTenant`, `ErrNotFound`, `ErrCalendarNotFound`, `ErrAlreadyExists`, `ErrInvalidEvent`, `ErrInvalidCalendar`, `ErrInvalidBlock`, `ErrInvalidTimeRange`, `ErrInvalidRecurrence`, `ErrNotSupported`, `ErrEventTypeNotFound`, `ErrInvalidEventType`, `ErrEventTypeInactive`, `ErrSlotUnavailable`, `ErrHoldNotFound`, `ErrHoldExpired`, `ErrHoldAlreadyConfirmed`, `ErrMinNoticeNotMet`, `ErrMaxAdvanceExceeded`, `ErrBookingLimitReached`, `ErrCancellationNotice`, `ErrInvalidDateOverride`, `ErrInvalidTeamMode`.

---

## Licença

MIT. Consulte o arquivo `LICENSE` na raiz do repositório.

