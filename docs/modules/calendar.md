# Módulo `modules/calendar`

O módulo `github.com/promovaweb/go-sdk/modules/calendar` fornece um motor completo de agendas e agendamento multi-tenant em Go, com múltiplas agendas por tenant, tipos de evento (`EventType`), reservas atômicas, holds temporários (`SlotHold`), agendamento em equipe (`RoundRobin` e `Collective`), exceções de data (`DateOverride`), recorrência (`ExcludedDates`), lembretes via `runtime/events.Bus` e exportação iCalendar (`.ics` / RFC 5545).

## Visão Geral e Casos de Uso

Escolha `modules/calendar` quando sua aplicação precisar de:

- **Agendamento de consultas, mentorias e reuniões**: defina duração, intervalo de slot, buffers antes/depois, antecedência mínima (`MinNotice`) e janela máxima (`MaxAdvanceDays`).
- **Prevenção de double-booking durante checkout**: use `HoldSlot` com TTL para reservar o horário enquanto o cliente conclui o pagamento e finalize com `ConfirmHold`.
- **Agendamento em equipe**: `AvailableTeamSlots` e `BookTeam` suportam distribuição por menor carga (`TeamModeRoundRobin`) ou interseção de horários livres (`TeamModeCollective`).
- **Recorrência e exceções**: crie eventos recorrentes, exclua datas pontuais (`ExcludeOccurrence`) e sobrescreva disponibilidade por data (`SetDateOverride`).
- **Integração com calendários externos e `.ics`**: exporte eventos individuais ou agendas inteiras via `ExportEventICS`/`ExportCalendarICS` em stdlib pura (RFC 5545).

## Instalação e Dependências

```bash
go get github.com/promovaweb/go-sdk/modules/calendar
```

- **Import path:** `github.com/promovaweb/go-sdk/modules/calendar`
- **Go:** `1.27+`
- **Dependências internas:** `core/identity`, `core/tenant` e `runtime/events`

## Arquitetura e Segurança

- **Fail-closed por tenant**: todos os métodos de `Service` exigem tenant válido no `context.Context` via `tenant.FromContext`. Sem tenant, retornam `tenant.ErrMissingTenant`.
- **Exclusão mútua e atomicidade**: `HoldSlot`, `ConfirmHold`, `Book` e `BookTeam` validam disponibilidade, limites diários/semanais e capacidade (`MaxSeats`) sob lock, evitando reservas duplicadas concorrentes.
- **Extensões de persistência opcionais**: o contrato base `Store` é estendido por `CalendarStore`, `BlockStore`, `EventTypeStore`, `HoldStore`, `DateOverrideStore` e `ReminderStore`, todos implementados no `MemoryStore` e no `SQLStore`.
- **Valores monetários em centavos**: preços de `EventType` são tratados como inteiros exatos sem ponto flutuante.
- **Lembretes idempotentes**: `ProcessDueReminders` dispara cada lembrete pendente uma única vez, publicando `calendar.reminder.due` no `runtime/events.Bus`.

## Exemplos Completos de Código

### 1. Setup básico com agenda e tipo de evento

```go
package main

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/promovaweb/go-sdk/core/tenant"
	"github.com/promovaweb/go-sdk/modules/calendar"
)

func main() {
	svc := calendar.NewService(calendar.NewMemoryStore())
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

	fmt.Println(cal.ID, et.Slug, et.Duration)
}
```

### 2. Fluxo de hold temporário e confirmação

```go
hold, err := svc.HoldSlot(ctx, calendar.HoldSlotInput{
	CalendarID:  cal.ID,
	EventTypeID: et.ID,
	StartsAt:    startsAt,
	TTL:         10 * time.Minute,
})
if err != nil {
	return err
}

// Após pagamento aprovado, confirma o hold e cria o evento
ev, err := svc.ConfirmHold(ctx, hold.ID, calendar.BookInput{
	Title: "Consulta - João Souza",
	Participants: []calendar.Participant{
		{Email: "joao@exemplo.com", Name: "João Souza"},
	},
})
if err != nil {
	return err
}
_ = ev
```

### 3. Lembretes com `runtime/events.Bus` e exportação `.ics`

```go
bus := events.NewBus()
svc := calendar.NewService(
	calendar.NewMemoryStore(),
	calendar.WithEventBus(bus),
)

// Processa lembretes vencidos de forma idempotente
processed, err := svc.ProcessDueReminders(ctx, time.Now().UTC())
if err != nil {
	return err
}

// Exporta um evento no formato iCalendar (RFC 5545)
icsData, err := svc.ExportEventICS(ctx, ev.ID)
if err != nil {
	return err
}
_ = processed
_ = icsData
```

## Persistência SQL, Migrations e Laravel

```go
package main

import (
	"context"
	"database/sql"

	"github.com/promovaweb/go-sdk/infra/db"
	"github.com/promovaweb/go-sdk/modules/calendar"
)

func setupCalendarSQL(ctx context.Context, sqlDB *sql.DB) (*calendar.Service, error) {
	migrator := db.NewMigrator(sqlDB, calendar.Migrations())
	if err := migrator.Up(ctx); err != nil {
		return nil, err
	}

	store, err := calendar.NewSQLStore(sqlDB, calendar.WithPostgresPlaceholders())
	if err != nil {
		return nil, err
	}
	return calendar.NewService(store), nil
}
```

Exportação de migrations para projetos Laravel:

```bash
gosdk migrations export --modules calendar --format laravel
```

## Referência Completa da API

- **Principais tipos:**
  - `Calendar`, `TimeWindow`, `DateOverride`, `AvailabilityBlock`, `BlockKind`, `Slot`.
  - `Event`, `EventStatus`, `AttendanceStatus`, `Participant`, `ParticipantStatus`.
  - `EventType`, `BookingQuestion`, `ReminderRule`, `ScheduledReminder`.
  - `SlotHold`, `HoldSlotInput`, `BookInput`, `BookTeamInput`, `TeamMode`, `TeamSlot`.
  - `Frequency`, `Recurrence`, `Occurrence`, `MeetingLinkProvider`.
  - `Store`, `MemoryStore`, `SQLStore`, `Service`, `Option`.
- **Opções `Option` (Service):**
  - `WithClock`, `WithIDGenerator`, `WithEventBus`, `WithMeetingLinkProvider`.
- **Opções `SQLOption` (SQLStore):**
  - `WithPostgresPlaceholders()`.
- **Operações principais do `Service`:**
  - Agendas e overrides: `CreateCalendar`, `GetCalendar`, `ListCalendars`, `UpdateCalendar`, `DeleteCalendar`, `SetDateOverride`, `ListDateOverrides`, `DeleteDateOverride`.
  - Tipos de evento e slots: `CreateEventType`, `GetEventType`, `GetEventTypeBySlug`, `ListEventTypes`, `UpdateEventType`, `DeleteEventType`, `AvailableSlots`, `AvailableSlotsForEventType`.
  - Booking e holds: `HoldSlot`, `ReleaseHold`, `ConfirmHold`, `Book`, `Reschedule`, `Cancel`, `MarkAttended`, `MarkNoShow`.
  - Equipe: `AvailableTeamSlots`, `BookTeam`.
  - Eventos, recorrência, lembretes e ICS: `Create`, `Get`, `Update`, `Delete`, `FindByExternalID`, `Range`, `Conflicts`, `ExcludeOccurrence`, `ProcessDueReminders`, `ExportEventICS`, `ExportCalendarICS`.
- **Eventos emitidos no `runtime/events.Bus`:**
  - `calendar.booking.created`
  - `calendar.booking.rescheduled`
  - `calendar.booking.canceled`
  - `calendar.reminder.due`
- **Funções utilitárias:**
  - `Migrations() fs.FS`: retorna as migrations SQL embarcadas.
- **Erros sentinela:**
  - `tenant.ErrMissingTenant`: contexto sem tenant válido.

## Testes Offline

```bash
cd modules/calendar && GOWORK=off go vet ./... && GOWORK=off go test -race -v ./...
```

## Links Úteis

- [README do módulo](../../modules/calendar/README.md)
- [Sincronização Google Calendar](./calendar-google.md)
- [Código-fonte](../../modules/calendar/)
