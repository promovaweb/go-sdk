# `modules/calendar`: Motor de Agendas e Agendamento Multi-Tenant

[![Go Reference](https://pkg.go.dev/badge/github.com/promovaweb/go-sdk/modules/calendar.svg)](https://pkg.go.dev/github.com/promovaweb/go-sdk/modules/calendar)

O módulo `modules/calendar` oferece gestão completa de múltiplas agendas por tenant, eventos ricos (participantes, preço, link de reunião e sincronização externa), blocos de disponibilidade livres e ocupados, cálculo de slots disponíveis com buffers e fuso horário, recorrência simples e detecção de conflitos.

Todas as operações de `Service` são fail-closed em relação ao tenant: sem um identificador válido no `context.Context` via `tenant.FromContext`, o serviço retorna `tenant.ErrMissingTenant`.

---

## Instalação e Dependências

```bash
go get github.com/promovaweb/go-sdk/modules/calendar
```

- **Módulo:** `github.com/promovaweb/go-sdk/modules/calendar`
- **Versão mínima do Go:** `go 1.27`
- **Dependências:** `github.com/promovaweb/go-sdk/core/identity` e `github.com/promovaweb/go-sdk/core/tenant`

---

## Exemplo Completo

```go
package main

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/promovaweb/go-sdk/core/identity"
	"github.com/promovaweb/go-sdk/core/tenant"
	"github.com/promovaweb/go-sdk/modules/calendar"
)

func main() {
	svc := calendar.NewService(calendar.NewMemoryStore())

	ctx, err := tenant.WithTenant(context.Background(), "clinica-acme")
	if err != nil {
		log.Fatal(err)
	}
	ctx = identity.WithActor(ctx, identity.Actor{
		ID:   "usr_01",
		Type: identity.TypeUser,
	})

	loc, _ := time.LoadLocation("America/Sao_Paulo")

	// 1. Cria uma agenda com expediente, fuso horário e buffers.
	cal, err := svc.CreateCalendar(ctx, calendar.Calendar{
		ID:                 "dra-ana",
		Name:               "Dra. Ana",
		Timezone:           "America/Sao_Paulo",
		Color:              "#2563EB",
		DefaultSlotMinutes: 30,
		BufferBefore:       15 * time.Minute,
		BufferAfter:        15 * time.Minute,
		WorkingHours: map[time.Weekday][]calendar.TimeWindow{
			time.Monday: {{Start: "09:00", End: "12:00"}},
		},
	})
	if err != nil {
		log.Fatal(err)
	}

	// 2. Cria um evento ocupado com participantes, valor e link de reunião.
	start := time.Date(2027, 8, 2, 9, 30, 0, 0, loc)
	ev := calendar.NewEvent(cal.ID, "Consulta Inicial", start, start.Add(30*time.Minute))
	ev.MeetingURL = "https://meet.example.com/consulta-01"
	ev.PriceCents = 25000
	ev.Currency = "BRL"
	ev.ExternalSource = "google"
	ev.ExternalID = "gcal_12345"
	ev.Participants = []calendar.Participant{
		{Name: "Maria", Email: "maria@example.com", Role: "patient"},
	}
	if _, err := svc.Create(ctx, ev); err != nil {
		log.Fatal(err)
	}

	// 3. Adiciona um bloco livre extra no sábado.
	_, err = svc.AddBlock(ctx, calendar.AvailabilityBlock{
		CalendarID: cal.ID,
		Kind:       calendar.BlockFree,
		Start:      time.Date(2027, 8, 7, 10, 0, 0, 0, loc),
		End:        time.Date(2027, 8, 7, 11, 0, 0, 0, loc),
		Reason:     "Plantão extra",
	})
	if err != nil {
		log.Fatal(err)
	}

	// 4. Calcula slots disponíveis na segunda-feira respeitando buffers.
	from := time.Date(2027, 8, 2, 0, 0, 0, 0, loc)
	slots, err := svc.AvailableSlots(ctx, cal.ID, from, from.Add(24*time.Hour), 0)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Slots disponíveis na segunda: %d\n", len(slots))

	// 5. Busca idempotente por identificador externo.
	found, err := svc.FindByExternalID(ctx, cal.ID, "google", "gcal_12345")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Evento sincronizado: %s (%s)\n", found.Title, found.ID)
}
```

---

## Referência da API

### Agendas (`Calendar` e `TimeWindow`)

- **`TimeWindow`**: janela diária no formato `"HH:MM"` (`Start` e `End`, com `End > Start`).
- **`Calendar`**: agenda isolada por tenant com `ID`, `TenantID`, `Name`, `Timezone`, `OwnerID`, `Color`, `DefaultSlotMinutes`, `BufferBefore`, `BufferAfter` e `WorkingHours map[time.Weekday][]TimeWindow`.
- Métodos em `Service`:
  - `CreateCalendar(ctx, cal) (Calendar, error)`
  - `GetCalendar(ctx, calendarID) (Calendar, error)`
  - `ListCalendars(ctx) ([]Calendar, error)`
  - `UpdateCalendar(ctx, cal) (Calendar, error)`
  - `DeleteCalendar(ctx, calendarID) error`

### Eventos Ricos (`Event`, `Participant`, `Recurrence` e `Occurrence`)

- **`NewEvent(calendarID, title, startsAt, endsAt) Event`**: construtor com padrões `Busy: true` e `Status: EventConfirmed`.
- **`EventStatus`**: `EventConfirmed` (`"confirmed"`), `EventTentative` (`"tentative"`), `EventCancelled` (`"cancelled"`).
- **`Participant`**: `Name`, `Email`, `Role` e `Status` (`ParticipantPending`, `ParticipantAccepted`, `ParticipantDeclined`).
- **`Event`**: inclui `CalendarID`, `Title`, `Description`, `Location`, `MeetingURL`, `StartsAt`, `EndsAt`, `AllDay`, `Recurrence`, `Attendees`, `Participants`, `PriceCents`, `Currency`, `ExternalID`, `ExternalSource`, `Busy`, `Status`, `CreatedBy` e `Metadata`.
- **`Frequency`**: `FreqNone`, `FreqDaily`, `FreqWeekly`, `FreqMonthly`.
- **`Recurrence`**: `Frequency`, `Interval`, `Until`, `Count`.
- **`Occurrence`**: instância expandida com `EventID`, `CalendarID`, `Title`, `StartsAt`, `EndsAt`.

### Blocos de Disponibilidade e Slots (`AvailabilityBlock` e `Slot`)

- **`BlockKind`**: `BlockFree` (`"free"`, libera horários extras) e `BlockBusy` (`"busy"`, bloqueia horários).
- **`AvailabilityBlock`**: `ID`, `TenantID`, `CalendarID`, `Kind`, `Start`, `End`, `Reason`.
- **`Slot`**: intervalo reservável `{Start, End}` no fuso horário da agenda.
- Métodos em `Service`:
  - `AddBlock(ctx, block) (AvailabilityBlock, error)`
  - `ListBlocks(ctx, calendarID, from, to) ([]AvailabilityBlock, error)`
  - `DeleteBlock(ctx, blockID) error`
  - `AvailableSlots(ctx, calendarID, from, to, slotDuration) ([]Slot, error)`

### Operações de Eventos e Sincronização em `Service`

- `NewService(store Store, opts ...Option) *Service` (`WithClock`, `WithIDGenerator`).
- `Create(ctx, event) (Event, error)`
- `Get(ctx, eventID) (Event, error)`
- `Update(ctx, event) (Event, error)`
- `Delete(ctx, eventID) error`
- `FindByExternalID(ctx, calendarID, source, externalID) (*Event, error)`
- `Range(ctx, calendarID, from, to) ([]Occurrence, error)`
- `Conflicts(ctx, calendarID, startsAt, endsAt, excludeEventID) ([]Occurrence, error)`

### Persistência (`Store`, `CalendarStore`, `BlockStore` e `MemoryStore`)

- **`Store`**: contrato base de persistência de eventos isolado por `tenantID`.
- **`CalendarStore`** e **`BlockStore`**: interfaces opcionais de extensão para agendas e blocos.
- **`NewMemoryStore() *MemoryStore`**: implementação thread-safe em memória que implementa todas as interfaces com cópias defensivas.

### Erros Sentinelas

- `tenant.ErrMissingTenant`: contexto sem tenant válido.
- `ErrNotFound`: evento ou bloco não encontrado no escopo do tenant.
- `ErrCalendarNotFound`: agenda não encontrada no escopo do tenant.
- `ErrAlreadyExists`: já existe registro com o mesmo ID no tenant.
- `ErrInvalidEvent`, `ErrInvalidCalendar`, `ErrInvalidBlock`: campos obrigatórios ausentes ou inválidos.
- `ErrInvalidTimeRange`: intervalo de tempo inválido (`End <= Start` ou `to <= from`).
- `ErrInvalidRecurrence`: configuração de recorrência inválida.
- `ErrNotSupported`: o `Store` configurado não implementa a extensão solicitada.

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

## Licença

MIT. Consulte o arquivo `LICENSE` na raiz do repositório.
