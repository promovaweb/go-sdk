# `modules/calendar`: Motor de Agendas e Agendamento Multi-Tenant

[![Go Reference](https://pkg.go.dev/badge/github.com/promovaweb/go-sdk/modules/calendar.svg)](https://pkg.go.dev/github.com/promovaweb/go-sdk/modules/calendar)
[![Licença MIT](https://img.shields.io/github/license/promovaweb/go-sdk)](../../LICENSE)

O módulo `modules/calendar` oferece gestão completa de múltiplas agendas por
tenant, tipos de evento agendáveis (`EventType`), reservas atômicas e holds
temporários (`SlotHold`), agendamento em equipe (`RoundRobin` e `Collective`),
exceções de data (`DateOverride`) e recorrência (`ExcludedDates`), lembretes
com eventos em tempo real via `runtime/events.Bus`, geração automática de links
de reunião e exportação iCalendar (`.ics` / RFC 5545).

Use este módulo quando sua aplicação precisar de:

- Agendamento de consultas, reuniões ou sessões com regras de antecedência e limites.
- Holds temporários para evitar dupla reserva durante o checkout/preenchimento.
- Distribuição de horários em equipe (`round_robin` ou `collective`).
- Exportação de eventos `.ics` e lembretes idempotentes via `runtime/events`.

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

## Instalação e Dependências

Requer Go 1.27 ou superior:

```bash
go get github.com/promovaweb/go-sdk/modules/calendar
```

- **Módulo:** `github.com/promovaweb/go-sdk/modules/calendar`
- **Dependências internas:** `core/identity`, `core/tenant`, `runtime/events`
- **Dependências externas:** nenhuma (apenas biblioteca padrão do Go).

---

## Conceitos, Arquitetura e Segurança

### Multi-tenancy Fail-Closed

Todas as operações de `Service` são fail-closed em relação ao tenant: sem um
identificador válido no `context.Context` via `tenant.FromContext`, o serviço
retorna `tenant.ErrMissingTenant`.

### Reserva Atômica e Holds

`HoldSlot` reserva um horário temporariamente com TTL; `ConfirmHold` converte
o hold em `Event` confirmado. Caso expire sem confirmação, o horário volta a
ficar disponível automaticamente.

### Arquitetura do Pacote

```text
modules/calendar/
  calendar.go   -> Calendar, Event, EventType, SlotHold, DateOverride, erros
  slots.go      -> cálculo de slots, buffers, limites e team slots
  booking.go    -> Book, HoldSlot, ConfirmHold, Reschedule, Cancel
  ics.go        -> ExportEventICS e ExportCalendarICS (RFC 5545)
  service.go    -> Service, opções With*, lembretes e eventos
  store.go      -> interfaces Store e MemoryStore thread-safe
  sql_store.go  -> SQLStore sobre *sql.DB (PostgreSQL e SQLite)
  migrations.go -> Migrations() fs.FS embutido via //go:embed
```

---

## Exemplos de Uso

### 1. Agenda, Tipo de Evento, Hold e Confirmação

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

### 2. Reagendamento, Cancelamento e Presença

```go
_, err = svc.Reschedule(ctx, ev.ID, start.Add(time.Hour), start.Add(90*time.Minute), "Pedido da cliente")
_, err = svc.MarkAttended(ctx, ev.ID)
_, err = svc.Cancel(ctx, ev.ID, "Conflito de horário")
```

### 3. Agendamento em Equipe (`RoundRobin` / `Collective`)

```go
slots, err := svc.AvailableTeamSlots(ctx, []string{"dra-ana", "dr-pedro"}, calendar.TeamModeRoundRobin, from, to, 30*time.Minute)
_, _ = slots, err
```

---

## Persistência SQL, Migrations e Laravel

```go
migrator := db.NewMigrator(database)
if err := migrator.Apply(calendar.Migrations()); err != nil {
	return err
}
store, err := calendar.NewSQLStore(
	database,
	calendar.WithPostgresPlaceholders(),
)
if err != nil {
	return err
}
svc := calendar.NewService(store)
```

Para exportar as migrations para Laravel:

```bash
gosdk migrations export --modules calendar --format laravel
```

---

## Referência Completa da API

- **Agendas e Exceções:** `CreateCalendar`, `GetCalendar`, `ListCalendars`, `UpdateCalendar`, `DeleteCalendar`, `SetDateOverride`, `ListDateOverrides`, `DeleteDateOverride`.
- **Tipos de Evento:** `CreateEventType`, `GetEventType`, `GetEventTypeBySlug`, `ListEventTypes`, `UpdateEventType`, `DeleteEventType`, `AvailableSlotsForEventType`.
- **Holds e Reservas:** `HoldSlot`, `ReleaseHold`, `ConfirmHold`, `Book`, `Reschedule`, `Cancel`, `MarkAttended`, `MarkNoShow`.
- **Equipe:** `TeamModeRoundRobin`, `TeamModeCollective`, `AvailableTeamSlots`, `BookTeam`.
- **Recorrência e Lembretes:** `ExcludeOccurrence`, `ProcessDueReminders`, `ExportEventICS`, `ExportCalendarICS`.
- **Eventos (`runtime/events`):** `calendar.booking.created`, `calendar.booking.rescheduled`, `calendar.booking.canceled`, `calendar.reminder.due`.
- **Erros Sentinela:** `ErrNotFound`, `ErrCalendarNotFound`, `ErrAlreadyExists`, `ErrInvalidEvent`, `ErrInvalidCalendar`, `ErrInvalidBlock`, `ErrInvalidTimeRange`, `ErrInvalidRecurrence`, `ErrNotSupported`, `ErrEventTypeNotFound`, `ErrInvalidEventType`, `ErrEventTypeInactive`, `ErrSlotUnavailable`, `ErrHoldNotFound`, `ErrHoldExpired`, `ErrHoldAlreadyConfirmed`, `ErrMinNoticeNotMet`, `ErrMaxAdvanceExceeded`, `ErrBookingLimitReached`, `ErrCancellationNotice`, `ErrInvalidDateOverride`, `ErrInvalidTeamMode`.

---

## Testes Offline

```bash
cd modules/calendar && go vet ./... && go test -race -v ./...
```

---

## Licença

MIT License. Consulte o arquivo [LICENSE](../../LICENSE) para mais detalhes.
