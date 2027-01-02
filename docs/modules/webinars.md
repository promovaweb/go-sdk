# Módulo `modules/webinars`

O módulo `github.com/promovaweb/go-sdk/modules/webinars` fornece gestão multi-tenant fail-closed de webinars, séries e eventos online ao vivo, com controle de capacidade e lista de espera com promoção automática, redirecionamento HTTP 302 por fase (`pre`, `live`, `replay`, `expired`), exportação `.ics` (RFC 5545) e CSV (`infra/csv`), lembretes idempotentes via `runtime/events`, feedback e métricas consolidadas.

## Visão Geral e Casos de Uso

Escolha `modules/webinars` quando sua aplicação precisar de:

- **Eventos online e séries recorrentes**: gerencie inscrições individuais (`Register`) ou em série inteira (`RegisterSeries`).
- **Capacidade e waitlist automática**: quando a lotação é atingida, novas inscrições entram em fila de espera (`waitlisted`) e são promovidas automaticamente em cancelamentos.
- **Link único inteligente por fase**: `RedirectHandler` responde HTTP 302 direcionando para página de inscrição (`pre`), transmissão (`live`), gravação (`replay`) ou encerrado (`expired`).
- **Métricas, feedback e exportação**: acompanhe `CheckIn`, `RecordReplayView`, `MarkNoShow`, `SubmitFeedback` (1..5), `ExportRegistrationsCSV` e `ExportICS`.

## Instalação e Dependências

```bash
go get github.com/promovaweb/go-sdk/modules/webinars
```

- **Import path:** `github.com/promovaweb/go-sdk/modules/webinars`
- **Go:** `1.27+`
- **Dependências internas:** `core/identity`, `core/tenant`, `infra/csv` e `runtime/events`

## Arquitetura e Segurança

- **Fail-closed por tenant**: todos os métodos de `Service` exigem tenant válido em `context.Context` via `tenant.Require`.
- **Valores em `int64` centavos**: `PriceCents`, `PaidCents` e `RevenueCents` usam inteiros exatos, sem ponto flutuante.
- **Lembretes idempotentes**: `ProcessDueReminders` publica `webinar.reminder.due` sem duplicar envios.
- **Exportação segura**: `ExportRegistrationsCSV` usa `infra/csv` com filtro por status e `ExportICS` gera RFC 5545 em stdlib pura.

## Exemplos Completos de Código

### 1. Setup básico e inscrição

```go
package main

import (
	"context"
	"fmt"
	"time"

	"github.com/promovaweb/go-sdk/core/tenant"
	"github.com/promovaweb/go-sdk/modules/webinars"
)

func main() {
	ctx := tenant.MustWithTenant(context.Background(), "tenant-acme")
	svc := webinars.NewService(webinars.NewMemoryStore())

	starts := time.Now().UTC().Add(2 * time.Hour)
	w, err := svc.CreateWebinar(ctx, webinars.CreateWebinarInput{
		Slug:            "arquitetura-go",
		Title:           "Arquitetura Go ao Vivo",
		StartsAt:        starts,
		EndsAt:          starts.Add(time.Hour),
		Capacity:        100,
		RegistrationURL: "https://example.com/inscricao",
		LiveURL:         "https://example.com/ao-vivo",
		ReplayURL:       "https://example.com/replay",
	})
	if err != nil {
		panic(err)
	}

	reg, err := svc.Register(ctx, w.ID, webinars.RegisterInput{
		Email: "maria@example.com",
		Name:  "Maria Silva",
	})
	if err != nil {
		panic(err)
	}
	fmt.Println(reg.ID, reg.Status)
}
```

### 2. Redirecionamento HTTP 302 por fase

```go
handler := webinars.RedirectHandler(
	svc,
	webinars.WithRedirectWebinarID(w.ID),
	webinars.WithRedirectCheckIn(true),
)
mux.Handle("/go/arquitetura-go", handler)
```

## Persistência SQL, Migrations e Laravel

```go
package main

import (
	"context"
	"database/sql"

	"github.com/promovaweb/go-sdk/infra/db"
	"github.com/promovaweb/go-sdk/modules/webinars"
)

func setupWebinarsSQL(ctx context.Context, sqlDB *sql.DB) (*webinars.Service, error) {
	migrator := db.NewMigrator(sqlDB, webinars.Migrations())
	if err := migrator.Up(ctx); err != nil {
		return nil, err
	}

	store, err := webinars.NewSQLStore(sqlDB, webinars.WithPostgresPlaceholders())
	if err != nil {
		return nil, err
	}
	return webinars.NewService(store), nil
}
```

Exportação de migrations para projetos Laravel:

```bash
gosdk migrations export --modules webinars --format laravel
```

## Referência Completa da API

- **Tipos principais:**
  - `Series`, `Webinar`, `WebinarStatus`, `Host`, `Material`, `ReminderRule`.
  - `Registration`, `RegistrationStatus`, `Feedback`, `WebinarStats`.
  - `RedirectPhase`, `RedirectResult`, `ReminderDispatch`.
  - `Store`, `MemoryStore`, `SQLStore`, `Service`, `Option`.
- **Opções:**
  - `WithEventBus`, `WithContactSync`, `WithClock`, `WithIDGenerator`, `WithPostgresPlaceholders`.
  - `WithRedirectWebinarID`, `WithRedirectCheckIn`, `WithRedirectClock`.
- **Funções utilitárias:**
  - `Migrations`, `NewMemoryStore`, `NewSQLStore`, `NewService`, `RedirectHandler`, `ExportICS`.
- **Métodos de `Service`:**
  - `CreateSeries`, `GetSeries`, `ListSeries`, `CreateWebinar`, `GetWebinar`, `GetBySlug`, `UpdateWebinar`, `ListWebinars`.
  - `Register`, `RegisterSeries`, `CancelRegistration`, `ConfirmPayment`, `CheckIn`, `RecordReplayView`, `MarkNoShow`.
  - `ExportRegistrationsCSV`, `ProcessDueReminders`, `SubmitFeedback`, `GetStats`, `ResolveRedirect`.
- **Eventos emitidos no `runtime/events.Bus`:**
  - `webinar.series.created`, `webinar.created`, `webinar.updated`
  - `webinar.registration.created`, `webinar.registration.waitlisted`, `webinar.registration.promoted`, `webinar.registration.confirmed`, `webinar.registration.canceled`, `webinar.registration.checked_in`, `webinar.replay.viewed`, `webinar.registration.no_show`
  - `webinar.reminder.due`, `webinar.feedback.submitted`

## Testes Offline

```bash
cd modules/webinars && GOWORK=off go vet ./... && GOWORK=off go test -race -v ./...
```

## Links Úteis

- [README do módulo](../../modules/webinars/README.md)
- [Código-fonte](../../modules/webinars/)
