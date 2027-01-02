# Referência: `modules/webinars`

Motor multi-tenant fail-closed para webinars, séries e eventos online ao vivo, com capacidade e fila de espera com promoção automática, redirecionamento HTTP 302 por fase (`pre`, `live`, `replay`, `expired`), exportação `.ics` (RFC 5545) e CSV, lembretes idempotentes, feedback e métricas.

## Instalação

```bash
go get github.com/promovaweb/go-sdk/modules/webinars
```

- **Pacote:** `webinars`
- **Dependências:** `core/identity`, `core/tenant`, `infra/csv`, `runtime/events`

## Quando usar e integrações

Use para lançamentos, aulas ao vivo, workshops e séries recorrentes com link único inteligente que muda de destino conforme o ciclo do evento.

- **`modules/contacts`**: sincronize inscritos via `WithContactSync`.
- **`modules/billing`**: cobre ingressos em `PriceCents` (`int64`) e confirme via `ConfirmPayment`.
- **`runtime/events`**: consuma `webinar.reminder.due` e eventos de ciclo de vida para disparar e-mails ou WhatsApp.

## Exemplo completo de uso

```go
package main

import (
	"context"
	"fmt"
	"net/http"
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

	mux := http.NewServeMux()
	mux.Handle("/go/arquitetura-go", webinars.RedirectHandler(
		svc,
		webinars.WithRedirectWebinarID(w.ID),
		webinars.WithRedirectCheckIn(true),
	))
}
```

## Principais tipos, opções e métodos

- **Status e fases:**
  - `WebinarStatus`: `draft`, `scheduled`, `live`, `ended`, `canceled`.
  - `RegistrationStatus`: `registered`, `waitlisted`, `confirmed`, `attended`, `no_show`, `canceled`, `refunded`.
  - `RedirectPhase`: `pre`, `live`, `replay`, `expired`.
- **Valores monetários:** sempre em `int64` centavos (`PriceCents`, `PaidCents`, `RevenueCents`).
- **Tipos:** `Series`, `Webinar`, `Host`, `Material`, `ReminderRule`, `Registration`, `Feedback`, `WebinarStats`, `RedirectResult`, `ReminderDispatch`, `Store`, `MemoryStore`, `SQLStore`, `Service`.
- **Opções `Service`:** `WithEventBus`, `WithContactSync`, `WithClock`, `WithIDGenerator`.
- **Opções `SQLStore`:** `WithPostgresPlaceholders`.
- **Opções `RedirectHandler`:** `WithRedirectWebinarID`, `WithRedirectCheckIn`, `WithRedirectClock`.
- **Utilitários:** `RedirectHandler(svc, opts...) http.Handler`, `ExportICS(w Webinar) string`, `NewMemoryStore()`, `NewService(store, opts...)`.
- **Métodos de `Service` (fail-closed em `tenant.Require`):**
  - Séries e webinars: `CreateSeries`, `GetSeries`, `ListSeries`, `CreateWebinar`, `GetWebinar`, `GetBySlug`, `UpdateWebinar`, `ListWebinars`.
  - Inscrições: `Register`, `RegisterSeries`, `CancelRegistration`, `ConfirmPayment`, `CheckIn`, `RecordReplayView`, `MarkNoShow`, `ExportRegistrationsCSV`.
  - Redirecionamento, lembretes e métricas: `ResolveRedirect`, `ProcessDueReminders`, `SubmitFeedback`, `GetStats`.

## Eventos (`runtime/events.Bus`)

- `webinar.series.created`, `webinar.created`, `webinar.updated`
- `webinar.registration.created`, `webinar.registration.waitlisted`, `webinar.registration.promoted`
- `webinar.registration.confirmed`, `webinar.registration.canceled`, `webinar.registration.checked_in`
- `webinar.replay.viewed`, `webinar.registration.no_show`
- `webinar.reminder.due`, `webinar.feedback.submitted`

## Erros sentinela

- `tenant.ErrMissingTenant`
- `ErrNotFound`, `ErrInvalidInput`, `ErrDuplicateSlug`, `ErrAlreadyRegistered`
- `ErrInvalidStatus`, `ErrRegistrationClosed`, `ErrRedirectUnavailable`, `ErrNilDB`

## Migrations SQL & SQLStore

```go
migrator := db.NewMigrator(sqlDB, webinars.Migrations())
if err := migrator.Up(ctx); err != nil {
	return nil, err
}
store, err := webinars.NewSQLStore(sqlDB, webinars.WithPostgresPlaceholders())
if err != nil {
	return nil, err
}
svc := webinars.NewService(store)
```

Exportação para Laravel:

```bash
gosdk migrations export --modules webinars --format laravel
```

## Links diretos

- README: https://github.com/promovaweb/go-sdk/blob/main/modules/webinars/README.md
- Guia completo: https://github.com/promovaweb/go-sdk/blob/main/docs/modules/webinars.md
