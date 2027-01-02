# Módulo `modules/webinars`

O módulo `github.com/promovaweb/go-sdk/modules/webinars` fornece gestão multi-tenant fail-closed de webinars, séries e eventos online ao vivo, com controle de capacidade e lista de espera com promoção automática, redirecionamento HTTP 302 por fase (`pre`, `live`, `replay`, `expired`), exportação `.ics` (RFC 5545) e CSV (`infra/csv`), lembretes idempotentes via `runtime/events`, feedback e métricas consolidadas.

## Instalação e Dependências

```bash
go get github.com/promovaweb/go-sdk/modules/webinars
```

- **Import path:** `github.com/promovaweb/go-sdk/modules/webinars`
- **Go:** `1.27+`
- **Dependências:** `core/identity`, `core/tenant`, `infra/csv`, `runtime/events`

---

## Visão Geral

O módulo desacopla persistência via interface `Store` (`MemoryStore` thread-safe e `SQLStore` sobre `*sql.DB`, zero CGO) e fornece `Migrations() fs.FS` compatível com `infra/db.Migrator`. Todos os valores monetários são armazenados em `int64` centavos (`PriceCents`, `PaidCents`, `RevenueCents`).

Principais recursos:

- **Fail-closed por tenant:** todos os métodos de `Service` exigem um tenant válido em `context.Context` via `tenant.Require`.
- **Séries e webinars:** criação, busca por ID/slug, atualização e inscrição em série (`RegisterSeries`).
- **Capacidade e waitlist:** `Register` respeita `Capacity` e `CancelRegistration` promove automaticamente o primeiro participante da fila de espera.
- **Redirecionamento por fase:** `ResolveRedirect` e `RedirectHandler` (HTTP 302) com suporte opcional a tracking de check-in e replay.
- **Exportação:** `ExportRegistrationsCSV` (via `infra/csv` com filtro por status) e `ExportICS` (RFC 5545 em stdlib pura).
- **Lembretes e métricas:** `ProcessDueReminders` (idempotente, publica `webinar.reminder.due`), `SubmitFeedback` (1..5) e `GetStats`.

---

## Referência Rápida

- **Tipos:** `Series`, `Webinar`, `WebinarStatus`, `Host`, `Material`, `ReminderRule`, `Registration`, `RegistrationStatus`, `Feedback`, `WebinarStats`, `RedirectPhase`, `RedirectResult`, `ReminderDispatch`, `Store`, `MemoryStore`, `SQLStore`, `Service`, `Option`.
- **Opções:** `WithEventBus`, `WithContactSync`, `WithClock`, `WithIDGenerator`, `WithPostgresPlaceholders`, `WithRedirectWebinarID`, `WithRedirectCheckIn`, `WithRedirectClock`.
- **Funções:** `Migrations`, `NewMemoryStore`, `NewSQLStore`, `NewService`, `RedirectHandler`, `ExportICS`.
- **Métodos de `Service`:** `CreateSeries`, `GetSeries`, `ListSeries`, `CreateWebinar`, `GetWebinar`, `GetBySlug`, `UpdateWebinar`, `ListWebinars`, `Register`, `RegisterSeries`, `CancelRegistration`, `ConfirmPayment`, `CheckIn`, `RecordReplayView`, `MarkNoShow`, `ExportRegistrationsCSV`, `ProcessDueReminders`, `SubmitFeedback`, `GetStats`, `ResolveRedirect`.
- **Tópicos no `runtime/events.Bus`:** `webinar.series.created`, `webinar.created`, `webinar.updated`, `webinar.registration.created`, `webinar.registration.waitlisted`, `webinar.registration.promoted`, `webinar.registration.confirmed`, `webinar.registration.canceled`, `webinar.registration.checked_in`, `webinar.replay.viewed`, `webinar.registration.no_show`, `webinar.reminder.due`, `webinar.feedback.submitted`.
