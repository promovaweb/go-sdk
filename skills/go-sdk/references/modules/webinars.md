# Referência: `modules/webinars`

- **Módulo:** `github.com/promovaweb/go-sdk/modules/webinars`
- **Pacote:** `webinars`
- **Dependências:** `core/identity`, `core/tenant`, `infra/csv`, `runtime/events`

## Quando usar

Use `modules/webinars` para gerenciar webinars, séries e eventos online ao vivo multi-tenant fail-closed, com capacidade e lista de espera, redirecionamento HTTP 302 por fase (`pre`/`live`/`replay`/`expired`), exportação `.ics` (RFC 5545) e CSV, lembretes idempotentes, feedback e métricas.

## Contrato principal

- `WebinarStatus`: `draft`, `scheduled`, `live`, `ended`, `canceled`.
- `RegistrationStatus`: `registered`, `waitlisted`, `confirmed`, `attended`, `no_show`, `canceled`, `refunded`.
- `RedirectPhase`: `pre`, `live`, `replay`, `expired`.
- Preços e receitas sempre em `int64` centavos (`PriceCents`, `PaidCents`, `RevenueCents`).
- `NewService(store Store, opts ...Option)`: `WithEventBus`, `WithContactSync`, `WithClock`, `WithIDGenerator`.
- `NewSQLStore(db *sql.DB, opts ...SQLOption)`: `WithPostgresPlaceholders`.
- `Migrations() fs.FS`: SQL embarcado (`0001_create_webinars_tables.sql`).
- `RedirectHandler(svc *Service, opts ...RedirectOption) http.Handler`: HTTP 302 com tracking opcional de check-in/replay.
- `ExportICS(w Webinar) string`: gera iCalendar RFC 5545 em stdlib pura.

## Métodos de `Service`

Todos os métodos de `Service` são fail-closed em `tenant.Require(ctx)`:

- **Séries e Webinars:** `CreateSeries`, `GetSeries`, `ListSeries`, `CreateWebinar`, `GetWebinar`, `GetBySlug`, `UpdateWebinar`, `ListWebinars`.
- **Inscrições:** `Register`, `RegisterSeries`, `CancelRegistration`, `ConfirmPayment`, `CheckIn`, `RecordReplayView`, `MarkNoShow`, `ExportRegistrationsCSV`.
- **Redirecionamento, Lembretes e Métricas:** `ResolveRedirect`, `ProcessDueReminders`, `SubmitFeedback`, `GetStats`.

## Tópicos no `runtime/events.Bus`

- `webinar.series.created`, `webinar.created`, `webinar.updated`
- `webinar.registration.created`, `webinar.registration.waitlisted`, `webinar.registration.promoted`
- `webinar.registration.confirmed`, `webinar.registration.canceled`, `webinar.registration.checked_in`
- `webinar.replay.viewed`, `webinar.registration.no_show`
- `webinar.reminder.due`, `webinar.feedback.submitted`

## Erros sentinelas

- `tenant.ErrMissingTenant`
- `ErrNotFound`, `ErrInvalidInput`, `ErrDuplicateSlug`, `ErrAlreadyRegistered`
- `ErrInvalidStatus`, `ErrRegistrationClosed`, `ErrRedirectUnavailable`, `ErrNilDB`
