# Módulo `modules/calendar`

O módulo `github.com/promovaweb/go-sdk/modules/calendar` fornece um motor completo de agendas e agendamento multi-tenant, com suporte a múltiplas agendas por tenant, eventos ricos, blocos livres e ocupados, cálculo de slots disponíveis com buffers e fuso horário, recorrência simples e detecção de conflitos.

## Instalação e Dependências

```bash
go get github.com/promovaweb/go-sdk/modules/calendar
```

- **Import path:** `github.com/promovaweb/go-sdk/modules/calendar`
- **Go:** `1.27+`
- **Dependências:** `github.com/promovaweb/go-sdk/core/identity`, `github.com/promovaweb/go-sdk/core/tenant`

---

## Visão Geral

O módulo desacopla as regras de agendamento da persistência por meio de `Store` (e das extensões opcionais `CalendarStore` e `BlockStore`), entregando `MemoryStore` thread-safe pronto para testes offline.

Principais recursos:

- **Fail-closed por tenant:** todos os métodos de `Service` exigem um tenant válido em `context.Context` via `tenant.FromContext`. Sem tenant, retornam `tenant.ErrMissingTenant`.
- **Múltiplas agendas por tenant:** `Calendar` configura fuso horário, cor, duração padrão de slot (`DefaultSlotMinutes`), `BufferBefore`, `BufferAfter` e expediente semanal (`WorkingHours`).
- **Eventos ricos:** suporte a `Participants` (`pending`, `accepted`, `declined`), `PriceCents`, `Currency`, `MeetingURL`, `Location`, `ExternalID`, `ExternalSource`, `Busy` e `Status` (`confirmed`, `tentative`, `cancelled`).
- **Blocos de disponibilidade:** `AvailabilityBlock` com `BlockFree` (libera horários extras) e `BlockBusy` (bloqueia horários).
- **Cálculo de slots:** `AvailableSlots` combina `WorkingHours` no fuso da agenda, `BlockFree`, `BlockBusy`, eventos `Busy` (incluindo recorrências e ignorando cancelados) e buffers.
- **Sincronização idempotente:** `FindByExternalID` localiza eventos por `(calendarID, source, externalID)` dentro do tenant atual.

---

## Exemplo de Uso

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

	ctx, err := tenant.WithTenant(context.Background(), "empresa-01")
	if err != nil {
		log.Fatal(err)
	}

	loc, _ := time.LoadLocation("America/Sao_Paulo")
	cal, err := svc.CreateCalendar(ctx, calendar.Calendar{
		ID:                 "principal",
		Name:               "Agenda Principal",
		Timezone:           "America/Sao_Paulo",
		DefaultSlotMinutes: 30,
		BufferBefore:       10 * time.Minute,
		BufferAfter:        10 * time.Minute,
		WorkingHours: map[time.Weekday][]calendar.TimeWindow{
			time.Monday: {{Start: "09:00", End: "12:00"}},
		},
	})
	if err != nil {
		log.Fatal(err)
	}

	start := time.Date(2027, 8, 2, 10, 0, 0, 0, loc)
	ev := calendar.NewEvent(cal.ID, "Reunião Semanal", start, start.Add(time.Hour))
	ev.Recurrence = &calendar.Recurrence{
		Frequency: calendar.FreqWeekly,
		Interval:  1,
		Count:     4,
	}
	if _, err := svc.Create(ctx, ev); err != nil {
		log.Fatal(err)
	}

	from := time.Date(2027, 8, 2, 0, 0, 0, 0, loc)
	slots, err := svc.AvailableSlots(ctx, cal.ID, from, from.Add(24*time.Hour), 0)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("Slots disponíveis:", len(slots))
}
```

---

## Referência Rápida

- **Tipos:** `Calendar`, `TimeWindow`, `Event`, `EventStatus`, `Participant`, `ParticipantStatus`, `AvailabilityBlock`, `BlockKind`, `Slot`, `Frequency`, `Recurrence`, `Occurrence`, `Store`, `CalendarStore`, `BlockStore`, `MemoryStore`, `Service`, `Option`.
- **Funções:** `NewEvent`, `NewMemoryStore`, `NewService`, `WithClock`, `WithIDGenerator`.
- **Agendas em `Service`:** `CreateCalendar`, `GetCalendar`, `ListCalendars`, `UpdateCalendar`, `DeleteCalendar`.
- **Blocos e Slots em `Service`:** `AddBlock`, `ListBlocks`, `DeleteBlock`, `AvailableSlots`.
- **Eventos em `Service`:** `Create`, `Get`, `Update`, `Delete`, `FindByExternalID`, `Range`, `Conflicts`.
- **Erros:** `tenant.ErrMissingTenant`, `ErrNotFound`, `ErrCalendarNotFound`, `ErrAlreadyExists`, `ErrInvalidEvent`, `ErrInvalidCalendar`, `ErrInvalidBlock`, `ErrInvalidTimeRange`, `ErrInvalidRecurrence`, `ErrNotSupported`.
