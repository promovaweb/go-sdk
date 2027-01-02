# `modules/calendar`: Agenda Multi-Tenant com Recorrência e Detecção de Conflitos

[![Go Reference](https://pkg.go.dev/badge/github.com/promovaweb/go-sdk/modules/calendar.svg)](https://pkg.go.dev/github.com/promovaweb/go-sdk/modules/calendar)

O módulo `modules/calendar` oferece gestão de eventos multi-tenant com recorrência simples (diária, semanal e mensal), expansão de ocorrências por intervalo de tempo e detecção de conflitos de horário.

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
	"github.com/promovaweb/go-sdk/modules/calendar"
	"github.com/promovaweb/go-sdk/core/tenant"
)

func main() {
	svc := calendar.NewService(calendar.NewMemoryStore())

	ctx, err := tenant.WithTenant(context.Background(), "acme")
	if err != nil {
		log.Fatal(err)
	}
	ctx = identity.WithActor(ctx, identity.Actor{
		ID:   "usr_01",
		Type: identity.TypeUser,
	})

	start := time.Date(2027, 3, 1, 9, 0, 0, 0, time.UTC)
	end := start.Add(30 * time.Minute)

	ev, err := svc.Create(ctx, calendar.Event{
		CalendarID: "equipe-eng",
		Title:      "Daily Standup",
		StartsAt:   start,
		EndsAt:     end,
		Recurrence: &calendar.Recurrence{
			Frequency: calendar.FreqDaily,
			Interval:  1,
			Count:     5,
		},
	})
	if err != nil {
		log.Fatal(err)
	}

	// Expande ocorrências dentro do intervalo [from, to).
	occs, err := svc.Range(ctx, "equipe-eng", start, start.AddDate(0, 0, 7))
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Evento %s gerou %d ocorrências\n", ev.ID, len(occs))

	// Verifica conflitos em um horário proposto.
	conflicts, err := svc.Conflicts(
		ctx,
		"equipe-eng",
		time.Date(2027, 3, 2, 9, 15, 0, 0, time.UTC),
		time.Date(2027, 3, 2, 10, 0, 0, 0, time.UTC),
		"",
	)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Conflitos encontrados: %d\n", len(conflicts))
}
```

---

## Referência da API

### Tipos Exportados

- **`Frequency`**: tipo string para frequência de recorrência.
  - `FreqNone` (`"none"`): evento único, sem repetição.
  - `FreqDaily` (`"daily"`): repetição diária.
  - `FreqWeekly` (`"weekly"`): repetição semanal.
  - `FreqMonthly` (`"monthly"`): repetição mensal.
  - `(f Frequency) IsValid() bool`: valida se a frequência é suportada.
- **`Recurrence`**: configuração de recorrência de um evento.
  - `Frequency Frequency`: frequência de repetição.
  - `Interval int`: passo entre ocorrências (padrão `1` quando omitido ou `0`).
  - `Until *time.Time`: data limite inclusiva para o início das ocorrências.
  - `Count int`: número máximo de ocorrências.
- **`Event`**: evento agendado em um calendário do tenant.
  - `ID string`: identificador único do evento (gerado automaticamente se vazio).
  - `TenantID string`: preenchido pelo `Service` a partir do `context.Context`.
  - `CalendarID string`: identificador do calendário (obrigatório).
  - `Title string`: título do evento (obrigatório).
  - `Description string`: descrição opcional.
  - `Location string`: local opcional.
  - `StartsAt time.Time`: início do evento (obrigatório).
  - `EndsAt time.Time`: término do evento (deve ser posterior a `StartsAt`).
  - `AllDay bool`: indica evento de dia inteiro.
  - `Recurrence *Recurrence`: regra opcional de recorrência.
  - `Attendees []string`: lista opcional de participantes.
  - `CreatedBy string`: preenchido automaticamente via `identity.FromContext` quando vazio.
  - `Metadata map[string]string`: metadados livres em chave-valor.
- **`Occurrence`**: instância concreta expandida de um `Event`.
  - `EventID string`
  - `CalendarID string`
  - `Title string`
  - `StartsAt time.Time`
  - `EndsAt time.Time`

### Persistência (`Store` e `MemoryStore`)

- **`Store`**: interface de persistência isolada por `tenantID`.
  - `Create(ctx context.Context, event Event) error`
  - `Get(ctx context.Context, tenantID, eventID string) (Event, error)`
  - `Update(ctx context.Context, event Event) error`
  - `Delete(ctx context.Context, tenantID, eventID string) error`
  - `ListByCalendar(ctx context.Context, tenantID, calendarID string) ([]Event, error)`
- **`NewMemoryStore() *MemoryStore`**: implementação thread-safe em memória com cópias defensivas e isolamento estrito por `TenantID`.

### Serviço (`Service` e `Option`)

- **`NewService(store Store, opts ...Option) *Service`**: cria o serviço de agenda. Usa `NewMemoryStore()` quando `store == nil`.
- **`WithClock(fn func() time.Time) Option`**: substitui o relógio interno.
- **`WithIDGenerator(fn func() string) Option`**: substitui o gerador de IDs.
- **`Create(ctx context.Context, event Event) (Event, error)`**: valida `EndsAt.After(StartsAt)`, campos obrigatórios e recorrência, e grava o evento no tenant atual.
- **`Get(ctx context.Context, eventID string) (Event, error)`**: busca um evento pelo ID dentro do tenant atual.
- **`Update(ctx context.Context, event Event) (Event, error)`**: atualiza um evento existente no tenant atual.
- **`Delete(ctx context.Context, eventID string) error`**: remove um evento no tenant atual.
- **`Range(ctx context.Context, calendarID string, from, to time.Time) ([]Occurrence, error)`**: expande eventos únicos e recorrentes que sobrepõem `[from, to)`, ordenados por `StartsAt`.
- **`Conflicts(ctx context.Context, calendarID string, startsAt, endsAt time.Time, excludeEventID string) ([]Occurrence, error)`**: detecta sobreposições de horário no calendário, com opção de ignorar `excludeEventID`.

### Erros Sentinelas

- `tenant.ErrMissingTenant`: contexto sem tenant válido.
- `ErrNotFound`: evento não encontrado no escopo do tenant.
- `ErrAlreadyExists`: já existe evento com o mesmo ID no tenant.
- `ErrInvalidEvent`: campos obrigatórios ausentes ou inválidos.
- `ErrInvalidTimeRange`: intervalo de tempo inválido (`EndsAt <= StartsAt` ou `to <= from`).
- `ErrInvalidRecurrence`: configuração de recorrência inválida.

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
