# Módulo `modules/calendar`

O módulo `github.com/promovaweb/go-sdk/modules/calendar` fornece agenda multi-tenant com eventos, recorrência simples, expansão por intervalo e detecção de conflitos.

## Instalação e Dependências

```bash
go get github.com/promovaweb/go-sdk/modules/calendar
```

- **Import path:** `github.com/promovaweb/go-sdk/modules/calendar`
- **Go:** `1.27+`
- **Dependências:** `github.com/promovaweb/go-sdk/core/identity`, `github.com/promovaweb/go-sdk/core/tenant`

---

## Visão Geral

O módulo desacopla a regra de agenda da persistência por meio da interface `Store`, entregando uma implementação `MemoryStore` thread-safe pronta para testes offline.

Principais garantias:

- **Fail-closed por tenant:** todos os métodos de `Service` exigem um tenant válido em `context.Context` via `tenant.FromContext`. Sem tenant, retornam `tenant.ErrMissingTenant`.
- **Isolamento estrito:** eventos de um tenant não são visíveis, editáveis ou detectados como conflito por outro tenant.
- **Recorrência simples:** suporta `FreqNone`, `FreqDaily`, `FreqWeekly` e `FreqMonthly`, com `Interval`, `Count` e `Until`.
- **Expansão ordenada:** `Range` retorna todas as `Occurrence` que sobrepõem `[from, to)` ordenadas por `StartsAt`.
- **Detecção de conflitos:** `Conflicts` identifica sobreposições no calendário e aceita `excludeEventID` para ignorar o próprio evento durante edições.

---

## Exemplo de Uso

```go
package main

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/promovaweb/go-sdk/modules/calendar"
	"github.com/promovaweb/go-sdk/core/tenant"
)

func main() {
	svc := calendar.NewService(calendar.NewMemoryStore())

	ctx, err := tenant.WithTenant(context.Background(), "empresa-01")
	if err != nil {
		log.Fatal(err)
	}

	start := time.Date(2027, 4, 1, 10, 0, 0, 0, time.UTC)
	_, err = svc.Create(ctx, calendar.Event{
		CalendarID: "principal",
		Title:      "Reunião Semanal",
		StartsAt:   start,
		EndsAt:     start.Add(time.Hour),
		Recurrence: &calendar.Recurrence{
			Frequency: calendar.FreqWeekly,
			Interval:  1,
			Count:     4,
		},
	})
	if err != nil {
		log.Fatal(err)
	}

	occs, err := svc.Range(ctx, "principal", start, start.AddDate(0, 1, 0))
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("Ocorrências no mês:", len(occs))
}
```

---

## Referência Rápida

- **Tipos:** `Frequency`, `Recurrence`, `Event`, `Occurrence`, `Store`, `MemoryStore`, `Service`, `Option`.
- **Frequências:** `FreqNone`, `FreqDaily`, `FreqWeekly`, `FreqMonthly`.
- **Funções:** `NewMemoryStore`, `NewService`, `WithClock`, `WithIDGenerator`.
- **Operações em `Service`:** `Create`, `Get`, `Update`, `Delete`, `Range`, `Conflicts`.
- **Erros:** `tenant.ErrMissingTenant`, `ErrNotFound`, `ErrAlreadyExists`, `ErrInvalidEvent`, `ErrInvalidTimeRange`, `ErrInvalidRecurrence`.
