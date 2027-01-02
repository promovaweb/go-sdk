# Referência Completa de API — `github.com/promovaweb/go-sdk/modules/webinars`

> Gerado automaticamente via AST por `gosdk apidoc --write`. Não edite manualmente.

- Voltar para o guia do módulo: [README.md](./README.md)
- Resumo: 1 pacote(s), 27 tipo(s), 14 função(ões), 59 método(s), 13 constante(s), 8 variável(is)

## Pacote `webinars`

```go
import "github.com/promovaweb/go-sdk/modules/webinars"
```

Package webinars fornece gestão multi-tenant fail-closed de webinars,
séries e eventos online ao vivo, com controle de capacidade e lista de espera,
redirecionamento inteligente por fase (pre/live/replay/expired), exportação
RFC 5545 (.ics) e CSV, lembretes idempotentes, feedback e métricas.

### Constantes

- `TopicFeedbackSubmitted` = `"webinar.feedback.submitted"`: Tópicos de eventos publicados no runtime/events.Bus.
- `TopicRegistrationCanceled` = `"webinar.registration.canceled"`: Tópicos de eventos publicados no runtime/events.Bus.
- `TopicRegistrationCheckedIn` = `"webinar.registration.checked_in"`: Tópicos de eventos publicados no runtime/events.Bus.
- `TopicRegistrationConfirmed` = `"webinar.registration.confirmed"`: Tópicos de eventos publicados no runtime/events.Bus.
- `TopicRegistrationCreated` = `"webinar.registration.created"`: Tópicos de eventos publicados no runtime/events.Bus.
- `TopicRegistrationNoShow` = `"webinar.registration.no_show"`: Tópicos de eventos publicados no runtime/events.Bus.
- `TopicRegistrationPromoted` = `"webinar.registration.promoted"`: Tópicos de eventos publicados no runtime/events.Bus.
- `TopicRegistrationWaitlisted` = `"webinar.registration.waitlisted"`: Tópicos de eventos publicados no runtime/events.Bus.
- `TopicReminderDue` = `"webinar.reminder.due"`: Tópicos de eventos publicados no runtime/events.Bus.
- `TopicReplayViewed` = `"webinar.replay.viewed"`: Tópicos de eventos publicados no runtime/events.Bus.
- `TopicSeriesCreated` = `"webinar.series.created"`: Tópicos de eventos publicados no runtime/events.Bus.
- `TopicWebinarCreated` = `"webinar.created"`: Tópicos de eventos publicados no runtime/events.Bus.
- `TopicWebinarUpdated` = `"webinar.updated"`: Tópicos de eventos publicados no runtime/events.Bus.

### Variáveis e Erros

- `ErrAlreadyRegistered`: Erros sentinelas do módulo webinars.
- `ErrDuplicateSlug`: Erros sentinelas do módulo webinars.
- `ErrInvalidInput`: Erros sentinelas do módulo webinars.
- `ErrInvalidStatus`: Erros sentinelas do módulo webinars.
- `ErrNilDB`: Erros sentinelas do módulo webinars.
- `ErrNotFound`: Erros sentinelas do módulo webinars.
- `ErrRedirectUnavailable`: Erros sentinelas do módulo webinars.
- `ErrRegistrationClosed`: Erros sentinelas do módulo webinars.

### Funções

```go
func ExportICS(w Webinar) string
```

- **Parâmetros:** `w Webinar`
- **Retornos:** `string`

ExportICS gera um arquivo iCalendar (RFC 5545) em stdlib pura para o webinar informado.

```go
func Migrations() fs.FS
```

- **Retornos:** `fs.FS`

Migrations retorna o filesystem embarcado com as migrações SQL do módulo webinars,
compatível com infra/db.Migrator.

```go
func RedirectHandler(svc *Service, opts ...RedirectOption) http.Handler
```

- **Parâmetros:** `svc *Service`, `opts ...RedirectOption`
- **Retornos:** `http.Handler`

RedirectHandler retorna um http.Handler que resolve o redirecionamento do webinar
e responde com HTTP 302 (Found), com suporte opcional a tracking de check-in.

### Tipos

#### `type ContactSyncFunc` (named)

```go
type ContactSyncFunc func(ctx context.Context, reg Registration) (contactID string, err error)
```

ContactSyncFunc sincroniza um participante inscrito com um CRM externo,
retornando o ContactID associado.

#### `type CreateSeriesInput` (struct)

```go
type CreateSeriesInput struct {
	Slug        string
	Title       string
	Description string
	CoverURL    string
	Metadata    map[string]string
}
```

CreateSeriesInput define os dados para criação de uma série.

**Campos:**

- `Slug` (`string`)
- `Title` (`string`)
- `Description` (`string`)
- `CoverURL` (`string`)
- `Metadata` (`map[string]string`)

#### `type CreateWebinarInput` (struct)

```go
type CreateWebinarInput struct {
	Slug             string
	SeriesID         string
	Title            string
	Subtitle         string
	Description      string
	CoverURL         string
	ThumbnailURL     string
	Timezone         string
	StartsAt         time.Time
	EndsAt           time.Time
	Status           WebinarStatus
	Capacity         int
	PriceCents       int64
	Currency         string
	Hosts            []Host
	Materials        []Material
	RegistrationURL  string
	LiveURL          string
	ReplayURL        string
	ExpiredURL       string
	LiveRedirectAt   *time.Time
	ReplayRedirectAt *time.Time
	ReplayExpiresAt  *time.Time
	Reminders        []ReminderRule
	Metadata         map[string]string
}
```

CreateWebinarInput define os dados para criação de um webinar.

**Campos:**

- `Slug` (`string`)
- `SeriesID` (`string`)
- `Title` (`string`)
- `Subtitle` (`string`)
- `Description` (`string`)
- `CoverURL` (`string`)
- `ThumbnailURL` (`string`)
- `Timezone` (`string`)
- `StartsAt` (`time.Time`)
- `EndsAt` (`time.Time`)
- `Status` (`WebinarStatus`)
- `Capacity` (`int`)
- `PriceCents` (`int64`)
- `Currency` (`string`)
- `Hosts` (`[]Host`)
- `Materials` (`[]Material`)
- `RegistrationURL` (`string`)
- `LiveURL` (`string`)
- `ReplayURL` (`string`)
- `ExpiredURL` (`string`)
- `LiveRedirectAt` (`*time.Time`)
- `ReplayRedirectAt` (`*time.Time`)
- `ReplayExpiresAt` (`*time.Time`)
- `Reminders` (`[]ReminderRule`)
- `Metadata` (`map[string]string`)

#### `type Feedback` (struct)

```go
type Feedback struct {
	ID             string    `json:"id"`
	TenantID       string    `json:"tenant_id"`
	WebinarID      string    `json:"webinar_id"`
	RegistrationID string    `json:"registration_id,omitempty"`
	Email          string    `json:"email,omitempty"`
	Rating         int       `json:"rating"`
	Comment        string    `json:"comment,omitempty"`
	CreatedAt      time.Time `json:"created_at"`
}
```

Feedback registra a avaliação de um participante sobre um webinar.

**Campos:**

- `ID` (`string`) — tag ``json:"id"``
- `TenantID` (`string`) — tag ``json:"tenant_id"``
- `WebinarID` (`string`) — tag ``json:"webinar_id"``
- `RegistrationID` (`string`) — tag ``json:"registration_id,omitempty"``
- `Email` (`string`) — tag ``json:"email,omitempty"``
- `Rating` (`int`) — tag ``json:"rating"``
- `Comment` (`string`) — tag ``json:"comment,omitempty"``
- `CreatedAt` (`time.Time`) — tag ``json:"created_at"``

#### `type FeedbackInput` (struct)

```go
type FeedbackInput struct {
	RegistrationID string
	Email          string
	Rating         int
	Comment        string
}
```

FeedbackInput define os dados para envio de feedback.

**Campos:**

- `RegistrationID` (`string`)
- `Email` (`string`)
- `Rating` (`int`)
- `Comment` (`string`)

#### `type Host` (struct)

```go
type Host struct {
	Name      string `json:"name"`
	Role      string `json:"role,omitempty"`
	Bio       string `json:"bio,omitempty"`
	AvatarURL string `json:"avatar_url,omitempty"`
}
```

Host descreve um apresentador ou convidado do webinar.

**Campos:**

- `Name` (`string`) — tag ``json:"name"``
- `Role` (`string`) — tag ``json:"role,omitempty"``
- `Bio` (`string`) — tag ``json:"bio,omitempty"``
- `AvatarURL` (`string`) — tag ``json:"avatar_url,omitempty"``

#### `type ListWebinarsFilter` (struct)

```go
type ListWebinarsFilter struct {
	SeriesID string
	Status   WebinarStatus
}
```

ListWebinarsFilter filtra webinars na listagem.

**Campos:**

- `SeriesID` (`string`)
- `Status` (`WebinarStatus`)

#### `type Material` (struct)

```go
type Material struct {
	Title       string `json:"title"`
	URL         string `json:"url"`
	Type        string `json:"type,omitempty"`
	Description string `json:"description,omitempty"`
}
```

Material descreve um material de apoio vinculado ao webinar.

**Campos:**

- `Title` (`string`) — tag ``json:"title"``
- `URL` (`string`) — tag ``json:"url"``
- `Type` (`string`) — tag ``json:"type,omitempty"``
- `Description` (`string`) — tag ``json:"description,omitempty"``

#### `type MemoryStore` (struct)

```go
type MemoryStore struct {
	mu            sync.RWMutex
	series        map[string]map[string]Series
	webinars      map[string]map[string]Webinar
	registrations map[string]map[string]Registration
	feedbacks     map[string]map[string][]Feedback
	reminders     map[string]ReminderDispatch
}
```

MemoryStore é uma implementação em memória thread-safe de Store para testes offline.

**Construtores:**

```go
func NewMemoryStore() *MemoryStore
```

- **Retornos:** `*MemoryStore`

NewMemoryStore cria uma nova instância de MemoryStore.

**Métodos:**

```go
func (m *MemoryStore) CreateFeedback(_ context.Context, f Feedback) error
```

- **Parâmetros:** `_ context.Context`, `f Feedback`
- **Retornos:** `error`

```go
func (m *MemoryStore) CreateRegistration(_ context.Context, r Registration) error
```

- **Parâmetros:** `_ context.Context`, `r Registration`
- **Retornos:** `error`

```go
func (m *MemoryStore) CreateSeries(_ context.Context, s Series) error
```

- **Parâmetros:** `_ context.Context`, `s Series`
- **Retornos:** `error`

```go
func (m *MemoryStore) CreateWebinar(_ context.Context, w Webinar) error
```

- **Parâmetros:** `_ context.Context`, `w Webinar`
- **Retornos:** `error`

```go
func (m *MemoryStore) GetRegistration(_ context.Context, tenantID, registrationID string) (Registration, error)
```

- **Parâmetros:** `_ context.Context`, `tenantID string`, `registrationID string`
- **Retornos:** `Registration`, `error`

```go
func (m *MemoryStore) GetRegistrationByEmail(_ context.Context, tenantID, webinarID, email string) (Registration, error)
```

- **Parâmetros:** `_ context.Context`, `tenantID string`, `webinarID string`, `email string`
- **Retornos:** `Registration`, `error`

```go
func (m *MemoryStore) GetSeries(_ context.Context, tenantID, seriesID string) (Series, error)
```

- **Parâmetros:** `_ context.Context`, `tenantID string`, `seriesID string`
- **Retornos:** `Series`, `error`

```go
func (m *MemoryStore) GetWebinar(_ context.Context, tenantID, webinarID string) (Webinar, error)
```

- **Parâmetros:** `_ context.Context`, `tenantID string`, `webinarID string`
- **Retornos:** `Webinar`, `error`

```go
func (m *MemoryStore) GetWebinarBySlug(_ context.Context, tenantID, slug string) (Webinar, error)
```

- **Parâmetros:** `_ context.Context`, `tenantID string`, `slug string`
- **Retornos:** `Webinar`, `error`

```go
func (m *MemoryStore) HasReminderDispatch(_ context.Context, tenantID, webinarID, reminderKey string) (bool, error)
```

- **Parâmetros:** `_ context.Context`, `tenantID string`, `webinarID string`, `reminderKey string`
- **Retornos:** `bool`, `error`

```go
func (m *MemoryStore) ListFeedbacks(_ context.Context, tenantID, webinarID string) ([]Feedback, error)
```

- **Parâmetros:** `_ context.Context`, `tenantID string`, `webinarID string`
- **Retornos:** `[]Feedback`, `error`

```go
func (m *MemoryStore) ListRegistrations(_ context.Context, tenantID, webinarID string, status RegistrationStatus) ([]Registration, error)
```

- **Parâmetros:** `_ context.Context`, `tenantID string`, `webinarID string`, `status RegistrationStatus`
- **Retornos:** `[]Registration`, `error`

```go
func (m *MemoryStore) ListSeries(_ context.Context, tenantID string) ([]Series, error)
```

- **Parâmetros:** `_ context.Context`, `tenantID string`
- **Retornos:** `[]Series`, `error`

```go
func (m *MemoryStore) ListWebinars(_ context.Context, tenantID string, filter ListWebinarsFilter) ([]Webinar, error)
```

- **Parâmetros:** `_ context.Context`, `tenantID string`, `filter ListWebinarsFilter`
- **Retornos:** `[]Webinar`, `error`

```go
func (m *MemoryStore) RecordReminderDispatch(_ context.Context, d ReminderDispatch) error
```

- **Parâmetros:** `_ context.Context`, `d ReminderDispatch`
- **Retornos:** `error`

```go
func (m *MemoryStore) UpdateRegistration(_ context.Context, r Registration) error
```

- **Parâmetros:** `_ context.Context`, `r Registration`
- **Retornos:** `error`

```go
func (m *MemoryStore) UpdateWebinar(_ context.Context, w Webinar) error
```

- **Parâmetros:** `_ context.Context`, `w Webinar`
- **Retornos:** `error`

#### `type Option` (named)

```go
type Option func(*Service)
```

Option configura o Service de webinars.

**Construtores:**

```go
func WithClock(fn func() time.Time) Option
```

- **Parâmetros:** `fn func() time.Time`
- **Retornos:** `Option`

WithClock sobrescreve o relógio utilizado pelo Service.

```go
func WithContactSync(fn ContactSyncFunc) Option
```

- **Parâmetros:** `fn ContactSyncFunc`
- **Retornos:** `Option`

WithContactSync configura um callback opcional para sincronização de contatos na inscrição.

```go
func WithEventBus(bus *events.Bus) Option
```

- **Parâmetros:** `bus *events.Bus`
- **Retornos:** `Option`

WithEventBus configura o barramento runtime/events.Bus para publicação de eventos.

```go
func WithIDGenerator(fn func() string) Option
```

- **Parâmetros:** `fn func() string`
- **Retornos:** `Option`

WithIDGenerator sobrescreve o gerador de identificadores.

#### `type RedirectOption` (named)

```go
type RedirectOption func(*redirectConfig)
```

RedirectOption configura o RedirectHandler HTTP.

**Construtores:**

```go
func WithRedirectCheckIn(registrationIDFn func(*http.Request) string) RedirectOption
```

- **Parâmetros:** `registrationIDFn func(*http.Request) string`
- **Retornos:** `RedirectOption`

WithRedirectCheckIn ativa o tracking automático de check-in (fase live) ou replay (fase replay)
quando o registration_id estiver presente na requisição.

```go
func WithRedirectClock(fn func() time.Time) RedirectOption
```

- **Parâmetros:** `fn func() time.Time`
- **Retornos:** `RedirectOption`

WithRedirectClock sobrescreve o relógio usado pelo RedirectHandler.

```go
func WithRedirectWebinarID(fn func(*http.Request) string) RedirectOption
```

- **Parâmetros:** `fn func(*http.Request) string`
- **Retornos:** `RedirectOption`

WithRedirectWebinarID define como extrair o webinarID da requisição HTTP.

#### `type RedirectPhase` (named)

```go
type RedirectPhase string
```

RedirectPhase identifica a fase temporal de redirecionamento de um webinar.

#### `type RedirectResult` (struct)

```go
type RedirectResult struct {
	Phase     RedirectPhase `json:"phase"`
	TargetURL string        `json:"target_url"`
	WebinarID string        `json:"webinar_id"`
}
```

RedirectResult representa o destino calculado para redirecionamento de um webinar.

**Campos:**

- `Phase` (`RedirectPhase`) — tag ``json:"phase"``
- `TargetURL` (`string`) — tag ``json:"target_url"``
- `WebinarID` (`string`) — tag ``json:"webinar_id"``

#### `type RegisterInput` (struct)

```go
type RegisterInput struct {
	Email       string
	Name        string
	Phone       string
	ContactID   string
	UTMSource   string
	UTMMedium   string
	UTMCampaign string
	Answers     map[string]string
}
```

RegisterInput define os dados para inscrição em um webinar ou série.

**Campos:**

- `Email` (`string`)
- `Name` (`string`)
- `Phone` (`string`)
- `ContactID` (`string`)
- `UTMSource` (`string`)
- `UTMMedium` (`string`)
- `UTMCampaign` (`string`)
- `Answers` (`map[string]string`)

#### `type Registration` (struct)

```go
type Registration struct {
	ID             string             `json:"id"`
	TenantID       string             `json:"tenant_id"`
	WebinarID      string             `json:"webinar_id"`
	SeriesID       string             `json:"series_id,omitempty"`
	Status         RegistrationStatus `json:"status"`
	Email          string             `json:"email"`
	Name           string             `json:"name"`
	Phone          string             `json:"phone,omitempty"`
	ContactID      string             `json:"contact_id,omitempty"`
	UTMSource      string             `json:"utm_source,omitempty"`
	UTMMedium      string             `json:"utm_medium,omitempty"`
	UTMCampaign    string             `json:"utm_campaign,omitempty"`
	Answers        map[string]string  `json:"answers,omitempty"`
	PaidCents      int64              `json:"paid_cents"`
	CheckedInAt    *time.Time         `json:"checked_in_at,omitempty"`
	ReplayViewedAt *time.Time         `json:"replay_viewed_at,omitempty"`
	WatchSeconds   int                `json:"watch_seconds"`
	CreatedAt      time.Time          `json:"created_at"`
	UpdatedAt      time.Time          `json:"updated_at"`
}
```

Registration representa a inscrição de um participante em um webinar.

**Campos:**

- `ID` (`string`) — tag ``json:"id"``
- `TenantID` (`string`) — tag ``json:"tenant_id"``
- `WebinarID` (`string`) — tag ``json:"webinar_id"``
- `SeriesID` (`string`) — tag ``json:"series_id,omitempty"``
- `Status` (`RegistrationStatus`) — tag ``json:"status"``
- `Email` (`string`) — tag ``json:"email"``
- `Name` (`string`) — tag ``json:"name"``
- `Phone` (`string`) — tag ``json:"phone,omitempty"``
- `ContactID` (`string`) — tag ``json:"contact_id,omitempty"``
- `UTMSource` (`string`) — tag ``json:"utm_source,omitempty"``
- `UTMMedium` (`string`) — tag ``json:"utm_medium,omitempty"``
- `UTMCampaign` (`string`) — tag ``json:"utm_campaign,omitempty"``
- `Answers` (`map[string]string`) — tag ``json:"answers,omitempty"``
- `PaidCents` (`int64`) — tag ``json:"paid_cents"``
- `CheckedInAt` (`*time.Time`) — tag ``json:"checked_in_at,omitempty"``
- `ReplayViewedAt` (`*time.Time`) — tag ``json:"replay_viewed_at,omitempty"``
- `WatchSeconds` (`int`) — tag ``json:"watch_seconds"``
- `CreatedAt` (`time.Time`) — tag ``json:"created_at"``
- `UpdatedAt` (`time.Time`) — tag ``json:"updated_at"``

**Métodos:**

```go
func (r Registration) Clone() Registration
```

- **Retornos:** `Registration`

Clone retorna uma cópia defensiva da inscrição.

#### `type RegistrationStatus` (named)

```go
type RegistrationStatus string
```

RegistrationStatus representa o estado de uma inscrição em webinar.

**Métodos:**

```go
func (s RegistrationStatus) Valid() bool
```

- **Retornos:** `bool`

Valid informa se o status de inscrição é válido.

#### `type ReminderDispatch` (struct)

```go
type ReminderDispatch struct {
	TenantID     string    `json:"tenant_id"`
	WebinarID    string    `json:"webinar_id"`
	ReminderKey  string    `json:"reminder_key"`
	Channel      string    `json:"channel,omitempty"`
	Template     string    `json:"template,omitempty"`
	ScheduledAt  time.Time `json:"scheduled_at"`
	DispatchedAt time.Time `json:"dispatched_at"`
}
```

ReminderDispatch registra o envio idempotente de um lembrete de webinar.

**Campos:**

- `TenantID` (`string`) — tag ``json:"tenant_id"``
- `WebinarID` (`string`) — tag ``json:"webinar_id"``
- `ReminderKey` (`string`) — tag ``json:"reminder_key"``
- `Channel` (`string`) — tag ``json:"channel,omitempty"``
- `Template` (`string`) — tag ``json:"template,omitempty"``
- `ScheduledAt` (`time.Time`) — tag ``json:"scheduled_at"``
- `DispatchedAt` (`time.Time`) — tag ``json:"dispatched_at"``

#### `type ReminderRule` (struct)

```go
type ReminderRule struct {
	Key          string        `json:"key"`
	OffsetBefore time.Duration `json:"offset_before"`
	Channel      string        `json:"channel,omitempty"`
	Template     string        `json:"template,omitempty"`
}
```

ReminderRule define uma regra de lembrete antes do início do webinar.

**Campos:**

- `Key` (`string`) — tag ``json:"key"``
- `OffsetBefore` (`time.Duration`) — tag ``json:"offset_before"``
- `Channel` (`string`) — tag ``json:"channel,omitempty"``
- `Template` (`string`) — tag ``json:"template,omitempty"``

#### `type SQLOption` (named)

```go
type SQLOption func(*SQLStore)
```

SQLOption configura o SQLStore.

**Construtores:**

```go
func WithPostgresPlaceholders() SQLOption
```

- **Retornos:** `SQLOption`

WithPostgresPlaceholders habilita placeholders numerados ($1, $2, ...) para PostgreSQL.

#### `type SQLStore` (struct)

```go
type SQLStore struct {
	db       *sql.DB
	postgres bool
}
```

SQLStore implementa Store sobre *sql.DB (zero CGO, compatível com SQLite e PostgreSQL).

**Construtores:**

```go
func NewSQLStore(db *sql.DB, opts ...SQLOption) (*SQLStore, error)
```

- **Parâmetros:** `db *sql.DB`, `opts ...SQLOption`
- **Retornos:** `*SQLStore`, `error`

NewSQLStore cria um SQLStore a partir de *sql.DB.

**Métodos:**

```go
func (s *SQLStore) CreateFeedback(ctx context.Context, f Feedback) error
```

- **Parâmetros:** `ctx context.Context`, `f Feedback`
- **Retornos:** `error`

```go
func (s *SQLStore) CreateRegistration(ctx context.Context, r Registration) error
```

- **Parâmetros:** `ctx context.Context`, `r Registration`
- **Retornos:** `error`

```go
func (s *SQLStore) CreateSeries(ctx context.Context, sr Series) error
```

- **Parâmetros:** `ctx context.Context`, `sr Series`
- **Retornos:** `error`

```go
func (s *SQLStore) CreateWebinar(ctx context.Context, w Webinar) error
```

- **Parâmetros:** `ctx context.Context`, `w Webinar`
- **Retornos:** `error`

```go
func (s *SQLStore) GetRegistration(ctx context.Context, tenantID, registrationID string) (Registration, error)
```

- **Parâmetros:** `ctx context.Context`, `tenantID string`, `registrationID string`
- **Retornos:** `Registration`, `error`

```go
func (s *SQLStore) GetRegistrationByEmail(ctx context.Context, tenantID, webinarID, email string) (Registration, error)
```

- **Parâmetros:** `ctx context.Context`, `tenantID string`, `webinarID string`, `email string`
- **Retornos:** `Registration`, `error`

```go
func (s *SQLStore) GetSeries(ctx context.Context, tenantID, seriesID string) (Series, error)
```

- **Parâmetros:** `ctx context.Context`, `tenantID string`, `seriesID string`
- **Retornos:** `Series`, `error`

```go
func (s *SQLStore) GetWebinar(ctx context.Context, tenantID, webinarID string) (Webinar, error)
```

- **Parâmetros:** `ctx context.Context`, `tenantID string`, `webinarID string`
- **Retornos:** `Webinar`, `error`

```go
func (s *SQLStore) GetWebinarBySlug(ctx context.Context, tenantID, slug string) (Webinar, error)
```

- **Parâmetros:** `ctx context.Context`, `tenantID string`, `slug string`
- **Retornos:** `Webinar`, `error`

```go
func (s *SQLStore) HasReminderDispatch(ctx context.Context, tenantID, webinarID, reminderKey string) (bool, error)
```

- **Parâmetros:** `ctx context.Context`, `tenantID string`, `webinarID string`, `reminderKey string`
- **Retornos:** `bool`, `error`

```go
func (s *SQLStore) ListFeedbacks(ctx context.Context, tenantID, webinarID string) ([]Feedback, error)
```

- **Parâmetros:** `ctx context.Context`, `tenantID string`, `webinarID string`
- **Retornos:** `[]Feedback`, `error`

```go
func (s *SQLStore) ListRegistrations(ctx context.Context, tenantID, webinarID string, status RegistrationStatus) ([]Registration, error)
```

- **Parâmetros:** `ctx context.Context`, `tenantID string`, `webinarID string`, `status RegistrationStatus`
- **Retornos:** `[]Registration`, `error`

```go
func (s *SQLStore) ListSeries(ctx context.Context, tenantID string) ([]Series, error)
```

- **Parâmetros:** `ctx context.Context`, `tenantID string`
- **Retornos:** `[]Series`, `error`

```go
func (s *SQLStore) ListWebinars(ctx context.Context, tenantID string, filter ListWebinarsFilter) ([]Webinar, error)
```

- **Parâmetros:** `ctx context.Context`, `tenantID string`, `filter ListWebinarsFilter`
- **Retornos:** `[]Webinar`, `error`

```go
func (s *SQLStore) RecordReminderDispatch(ctx context.Context, d ReminderDispatch) error
```

- **Parâmetros:** `ctx context.Context`, `d ReminderDispatch`
- **Retornos:** `error`

```go
func (s *SQLStore) UpdateRegistration(ctx context.Context, r Registration) error
```

- **Parâmetros:** `ctx context.Context`, `r Registration`
- **Retornos:** `error`

```go
func (s *SQLStore) UpdateWebinar(ctx context.Context, w Webinar) error
```

- **Parâmetros:** `ctx context.Context`, `w Webinar`
- **Retornos:** `error`

#### `type Series` (struct)

```go
type Series struct {
	ID          string            `json:"id"`
	TenantID    string            `json:"tenant_id"`
	Slug        string            `json:"slug"`
	Title       string            `json:"title"`
	Description string            `json:"description,omitempty"`
	CoverURL    string            `json:"cover_url,omitempty"`
	Metadata    map[string]string `json:"metadata,omitempty"`
	CreatedBy   string            `json:"created_by,omitempty"`
	CreatedAt   time.Time         `json:"created_at"`
	UpdatedAt   time.Time         `json:"updated_at"`
}
```

Series agrupa múltiplos webinars relacionados.

**Campos:**

- `ID` (`string`) — tag ``json:"id"``
- `TenantID` (`string`) — tag ``json:"tenant_id"``
- `Slug` (`string`) — tag ``json:"slug"``
- `Title` (`string`) — tag ``json:"title"``
- `Description` (`string`) — tag ``json:"description,omitempty"``
- `CoverURL` (`string`) — tag ``json:"cover_url,omitempty"``
- `Metadata` (`map[string]string`) — tag ``json:"metadata,omitempty"``
- `CreatedBy` (`string`) — tag ``json:"created_by,omitempty"``
- `CreatedAt` (`time.Time`) — tag ``json:"created_at"``
- `UpdatedAt` (`time.Time`) — tag ``json:"updated_at"``

**Métodos:**

```go
func (s Series) Clone() Series
```

- **Retornos:** `Series`

Clone retorna uma cópia defensiva da série.

#### `type Service` (struct)

```go
type Service struct {
	store       Store
	bus         *events.Bus
	contactSync ContactSyncFunc
	clock       func() time.Time
	idGen       func() string
	regMu       sync.Mutex
}
```

Service orquestra operações multi-tenant fail-closed de webinars, séries e inscrições.

**Construtores:**

```go
func NewService(store Store, opts ...Option) *Service
```

- **Parâmetros:** `store Store`, `opts ...Option`
- **Retornos:** `*Service`

NewService cria uma nova instância de Service.

**Métodos:**

```go
func (s *Service) CancelRegistration(ctx context.Context, registrationID string) (Registration, *Registration, error)
```

- **Parâmetros:** `ctx context.Context`, `registrationID string`
- **Retornos:** `Registration`, `*Registration`, `error`

CancelRegistration cancela uma inscrição e promove automaticamente o primeiro
participante da lista de espera (waitlisted) caso uma vaga seja liberada.

```go
func (s *Service) CheckIn(ctx context.Context, registrationID string) (Registration, error)
```

- **Parâmetros:** `ctx context.Context`, `registrationID string`
- **Retornos:** `Registration`, `error`

CheckIn registra a presença ao vivo de um participante.

```go
func (s *Service) ConfirmPayment(ctx context.Context, registrationID string, paidCents int64) (Registration, error)
```

- **Parâmetros:** `ctx context.Context`, `registrationID string`, `paidCents int64`
- **Retornos:** `Registration`, `error`

ConfirmPayment confirma o pagamento de uma inscrição paga, atualizando o status para confirmed.

```go
func (s *Service) CreateSeries(ctx context.Context, in CreateSeriesInput) (Series, error)
```

- **Parâmetros:** `ctx context.Context`, `in CreateSeriesInput`
- **Retornos:** `Series`, `error`

CreateSeries cria uma nova série de webinars para o tenant do contexto.

```go
func (s *Service) CreateWebinar(ctx context.Context, in CreateWebinarInput) (Webinar, error)
```

- **Parâmetros:** `ctx context.Context`, `in CreateWebinarInput`
- **Retornos:** `Webinar`, `error`

CreateWebinar cria um novo webinar para o tenant do contexto.

```go
func (s *Service) ExportRegistrationsCSV(
	ctx context.Context,
	webinarID string,
	status RegistrationStatus,
	w io.Writer,
	opts sdkcsv.WriteOptions,
) error
```

- **Parâmetros:** `ctx context.Context`, `webinarID string`, `status RegistrationStatus`, `w io.Writer`, `opts sdkcsv.WriteOptions`
- **Retornos:** `error`

ExportRegistrationsCSV exporta as inscrições de um webinar em CSV usando infra/csv,
com filtro opcional por status.

```go
func (s *Service) GetBySlug(ctx context.Context, slug string) (Webinar, error)
```

- **Parâmetros:** `ctx context.Context`, `slug string`
- **Retornos:** `Webinar`, `error`

GetBySlug retorna um webinar pelo slug.

```go
func (s *Service) GetSeries(ctx context.Context, seriesID string) (Series, error)
```

- **Parâmetros:** `ctx context.Context`, `seriesID string`
- **Retornos:** `Series`, `error`

GetSeries retorna uma série pelo ID.

```go
func (s *Service) GetStats(ctx context.Context, webinarID string) (WebinarStats, error)
```

- **Parâmetros:** `ctx context.Context`, `webinarID string`
- **Retornos:** `WebinarStats`, `error`

GetStats consolida as métricas do webinar (inscrições, waitlist, comparecimento,
taxa de show-up, replays, receita em centavos, média de avaliação e origem UTM).

```go
func (s *Service) GetWebinar(ctx context.Context, webinarID string) (Webinar, error)
```

- **Parâmetros:** `ctx context.Context`, `webinarID string`
- **Retornos:** `Webinar`, `error`

GetWebinar retorna um webinar pelo ID.

```go
func (s *Service) ListSeries(ctx context.Context) ([]Series, error)
```

- **Parâmetros:** `ctx context.Context`
- **Retornos:** `[]Series`, `error`

ListSeries lista todas as séries do tenant.

```go
func (s *Service) ListWebinars(ctx context.Context, filter ListWebinarsFilter) ([]Webinar, error)
```

- **Parâmetros:** `ctx context.Context`, `filter ListWebinarsFilter`
- **Retornos:** `[]Webinar`, `error`

ListWebinars lista webinars do tenant aplicando o filtro informado.

```go
func (s *Service) MarkNoShow(ctx context.Context, webinarID string) ([]Registration, error)
```

- **Parâmetros:** `ctx context.Context`, `webinarID string`
- **Retornos:** `[]Registration`, `error`

MarkNoShow marca como no_show todos os inscritos (registered/confirmed) que não fizeram check-in.

```go
func (s *Service) ProcessDueReminders(ctx context.Context, now time.Time) ([]ReminderDispatch, error)
```

- **Parâmetros:** `ctx context.Context`, `now time.Time`
- **Retornos:** `[]ReminderDispatch`, `error`

ProcessDueReminders processa de forma idempotente os lembretes vencidos dos webinars
agendados do tenant e publica eventos no tópico webinar.reminder.due.

```go
func (s *Service) RecordReplayView(ctx context.Context, registrationID string, watchSeconds int) (Registration, error)
```

- **Parâmetros:** `ctx context.Context`, `registrationID string`, `watchSeconds int`
- **Retornos:** `Registration`, `error`

RecordReplayView registra visualização de replay e acumula segundos assistidos.

```go
func (s *Service) Register(ctx context.Context, webinarID string, in RegisterInput) (Registration, error)
```

- **Parâmetros:** `ctx context.Context`, `webinarID string`, `in RegisterInput`
- **Retornos:** `Registration`, `error`

Register inscreve um participante em um webinar respeitando capacidade (lista de espera)
e cobrança (PriceCents > 0 inicia como registered até ConfirmPayment; gratuito inicia como confirmed).

```go
func (s *Service) RegisterSeries(ctx context.Context, seriesID string, in RegisterInput) ([]Registration, error)
```

- **Parâmetros:** `ctx context.Context`, `seriesID string`, `in RegisterInput`
- **Retornos:** `[]Registration`, `error`

RegisterSeries inscreve o participante em todos os webinars abertos de uma série.

```go
func (s *Service) ResolveRedirect(ctx context.Context, webinarID string, now time.Time) (RedirectResult, error)
```

- **Parâmetros:** `ctx context.Context`, `webinarID string`, `now time.Time`
- **Retornos:** `RedirectResult`, `error`

ResolveRedirect calcula a fase atual (pre, live, replay, expired) e a URL de destino
para o webinar informado no instante now.

```go
func (s *Service) SubmitFeedback(ctx context.Context, webinarID string, in FeedbackInput) (Feedback, error)
```

- **Parâmetros:** `ctx context.Context`, `webinarID string`, `in FeedbackInput`
- **Retornos:** `Feedback`, `error`

SubmitFeedback registra uma avaliação (1..5) de um participante para um webinar.

```go
func (s *Service) UpdateWebinar(ctx context.Context, webinarID string, in UpdateWebinarInput) (Webinar, error)
```

- **Parâmetros:** `ctx context.Context`, `webinarID string`, `in UpdateWebinarInput`
- **Retornos:** `Webinar`, `error`

UpdateWebinar atualiza campos de um webinar existente.

#### `type Store` (interface)

```go
type Store interface {
	CreateSeries(ctx context.Context, s Series) error
	GetSeries(ctx context.Context, tenantID, seriesID string) (Series, error)
	ListSeries(ctx context.Context, tenantID string) ([]Series, error)

	CreateWebinar(ctx context.Context, w Webinar) error
	GetWebinar(ctx context.Context, tenantID, webinarID string) (Webinar, error)
	GetWebinarBySlug(ctx context.Context, tenantID, slug string) (Webinar, error)
	UpdateWebinar(ctx context.Context, w Webinar) error
	ListWebinars(ctx context.Context, tenantID string, filter ListWebinarsFilter) ([]Webinar, error)

	CreateRegistration(ctx context.Context, r Registration) error
	GetRegistration(ctx context.Context, tenantID, registrationID string) (Registration, error)
	GetRegistrationByEmail(ctx context.Context, tenantID, webinarID, email string) (Registration, error)
	UpdateRegistration(ctx context.Context, r Registration) error
	ListRegistrations(ctx context.Context, tenantID, webinarID string, status RegistrationStatus) ([]Registration, error)

	CreateFeedback(ctx context.Context, f Feedback) error
	ListFeedbacks(ctx context.Context, tenantID, webinarID string) ([]Feedback, error)

	HasReminderDispatch(ctx context.Context, tenantID, webinarID, reminderKey string) (bool, error)
	RecordReminderDispatch(ctx context.Context, d ReminderDispatch) error
}
```

Store define o contrato de persistência multi-tenant do módulo webinars.

**Métodos da interface:**

- `CreateSeries` (`func(ctx context.Context, s Series) error`)
- `GetSeries` (`func(ctx context.Context, tenantID, seriesID string) (Series, error)`)
- `ListSeries` (`func(ctx context.Context, tenantID string) ([]Series, error)`)
- `CreateWebinar` (`func(ctx context.Context, w Webinar) error`)
- `GetWebinar` (`func(ctx context.Context, tenantID, webinarID string) (Webinar, error)`)
- `GetWebinarBySlug` (`func(ctx context.Context, tenantID, slug string) (Webinar, error)`)
- `UpdateWebinar` (`func(ctx context.Context, w Webinar) error`)
- `ListWebinars` (`func(ctx context.Context, tenantID string, filter ListWebinarsFilter) ([]Webinar, error)`)
- `CreateRegistration` (`func(ctx context.Context, r Registration) error`)
- `GetRegistration` (`func(ctx context.Context, tenantID, registrationID string) (Registration, error)`)
- `GetRegistrationByEmail` (`func(ctx context.Context, tenantID, webinarID, email string) (Registration, error)`)
- `UpdateRegistration` (`func(ctx context.Context, r Registration) error`)
- `ListRegistrations` (`func(ctx context.Context, tenantID, webinarID string, status RegistrationStatus) ([]Registration, error)`)
- `CreateFeedback` (`func(ctx context.Context, f Feedback) error`)
- `ListFeedbacks` (`func(ctx context.Context, tenantID, webinarID string) ([]Feedback, error)`)
- `HasReminderDispatch` (`func(ctx context.Context, tenantID, webinarID, reminderKey string) (bool, error)`)
- `RecordReminderDispatch` (`func(ctx context.Context, d ReminderDispatch) error`)

#### `type UpdateWebinarInput` (struct)

```go
type UpdateWebinarInput struct {
	Title            *string
	Subtitle         *string
	Description      *string
	CoverURL         *string
	ThumbnailURL     *string
	Timezone         *string
	StartsAt         *time.Time
	EndsAt           *time.Time
	Status           *WebinarStatus
	Capacity         *int
	PriceCents       *int64
	Currency         *string
	Hosts            []Host
	Materials        []Material
	RegistrationURL  *string
	LiveURL          *string
	ReplayURL        *string
	ExpiredURL       *string
	LiveRedirectAt   *time.Time
	ReplayRedirectAt *time.Time
	ReplayExpiresAt  *time.Time
	Reminders        []ReminderRule
	Metadata         map[string]string
}
```

UpdateWebinarInput define os campos atualizáveis de um webinar.

**Campos:**

- `Title` (`*string`)
- `Subtitle` (`*string`)
- `Description` (`*string`)
- `CoverURL` (`*string`)
- `ThumbnailURL` (`*string`)
- `Timezone` (`*string`)
- `StartsAt` (`*time.Time`)
- `EndsAt` (`*time.Time`)
- `Status` (`*WebinarStatus`)
- `Capacity` (`*int`)
- `PriceCents` (`*int64`)
- `Currency` (`*string`)
- `Hosts` (`[]Host`)
- `Materials` (`[]Material`)
- `RegistrationURL` (`*string`)
- `LiveURL` (`*string`)
- `ReplayURL` (`*string`)
- `ExpiredURL` (`*string`)
- `LiveRedirectAt` (`*time.Time`)
- `ReplayRedirectAt` (`*time.Time`)
- `ReplayExpiresAt` (`*time.Time`)
- `Reminders` (`[]ReminderRule`)
- `Metadata` (`map[string]string`)

#### `type Webinar` (struct)

```go
type Webinar struct {
	ID               string            `json:"id"`
	TenantID         string            `json:"tenant_id"`
	Slug             string            `json:"slug"`
	SeriesID         string            `json:"series_id,omitempty"`
	Title            string            `json:"title"`
	Subtitle         string            `json:"subtitle,omitempty"`
	Description      string            `json:"description,omitempty"`
	CoverURL         string            `json:"cover_url,omitempty"`
	ThumbnailURL     string            `json:"thumbnail_url,omitempty"`
	Timezone         string            `json:"timezone,omitempty"`
	StartsAt         time.Time         `json:"starts_at"`
	EndsAt           time.Time         `json:"ends_at"`
	Status           WebinarStatus     `json:"status"`
	Capacity         int               `json:"capacity"`
	PriceCents       int64             `json:"price_cents"`
	Currency         string            `json:"currency,omitempty"`
	Hosts            []Host            `json:"hosts,omitempty"`
	Materials        []Material        `json:"materials,omitempty"`
	RegistrationURL  string            `json:"registration_url,omitempty"`
	LiveURL          string            `json:"live_url,omitempty"`
	ReplayURL        string            `json:"replay_url,omitempty"`
	ExpiredURL       string            `json:"expired_url,omitempty"`
	LiveRedirectAt   *time.Time        `json:"live_redirect_at,omitempty"`
	ReplayRedirectAt *time.Time        `json:"replay_redirect_at,omitempty"`
	ReplayExpiresAt  *time.Time        `json:"replay_expires_at,omitempty"`
	Reminders        []ReminderRule    `json:"reminders,omitempty"`
	Metadata         map[string]string `json:"metadata,omitempty"`
	CreatedBy        string            `json:"created_by,omitempty"`
	CreatedAt        time.Time         `json:"created_at"`
	UpdatedAt        time.Time         `json:"updated_at"`
}
```

Webinar representa um evento online ao vivo.

**Campos:**

- `ID` (`string`) — tag ``json:"id"``
- `TenantID` (`string`) — tag ``json:"tenant_id"``
- `Slug` (`string`) — tag ``json:"slug"``
- `SeriesID` (`string`) — tag ``json:"series_id,omitempty"``
- `Title` (`string`) — tag ``json:"title"``
- `Subtitle` (`string`) — tag ``json:"subtitle,omitempty"``
- `Description` (`string`) — tag ``json:"description,omitempty"``
- `CoverURL` (`string`) — tag ``json:"cover_url,omitempty"``
- `ThumbnailURL` (`string`) — tag ``json:"thumbnail_url,omitempty"``
- `Timezone` (`string`) — tag ``json:"timezone,omitempty"``
- `StartsAt` (`time.Time`) — tag ``json:"starts_at"``
- `EndsAt` (`time.Time`) — tag ``json:"ends_at"``
- `Status` (`WebinarStatus`) — tag ``json:"status"``
- `Capacity` (`int`) — tag ``json:"capacity"``
- `PriceCents` (`int64`) — tag ``json:"price_cents"``
- `Currency` (`string`) — tag ``json:"currency,omitempty"``
- `Hosts` (`[]Host`) — tag ``json:"hosts,omitempty"``
- `Materials` (`[]Material`) — tag ``json:"materials,omitempty"``
- `RegistrationURL` (`string`) — tag ``json:"registration_url,omitempty"``
- `LiveURL` (`string`) — tag ``json:"live_url,omitempty"``
- `ReplayURL` (`string`) — tag ``json:"replay_url,omitempty"``
- `ExpiredURL` (`string`) — tag ``json:"expired_url,omitempty"``
- `LiveRedirectAt` (`*time.Time`) — tag ``json:"live_redirect_at,omitempty"``
- `ReplayRedirectAt` (`*time.Time`) — tag ``json:"replay_redirect_at,omitempty"``
- `ReplayExpiresAt` (`*time.Time`) — tag ``json:"replay_expires_at,omitempty"``
- `Reminders` (`[]ReminderRule`) — tag ``json:"reminders,omitempty"``
- `Metadata` (`map[string]string`) — tag ``json:"metadata,omitempty"``
- `CreatedBy` (`string`) — tag ``json:"created_by,omitempty"``
- `CreatedAt` (`time.Time`) — tag ``json:"created_at"``
- `UpdatedAt` (`time.Time`) — tag ``json:"updated_at"``

**Métodos:**

```go
func (w Webinar) Clone() Webinar
```

- **Retornos:** `Webinar`

Clone retorna uma cópia defensiva do webinar.

#### `type WebinarStats` (struct)

```go
type WebinarStats struct {
	WebinarID       string         `json:"webinar_id"`
	TotalRegistered int            `json:"total_registered"`
	Waitlisted      int            `json:"waitlisted"`
	Attended        int            `json:"attended"`
	NoShow          int            `json:"no_show"`
	ShowUpRate      float64        `json:"show_up_rate"`
	ReplayViews     int            `json:"replay_views"`
	RevenueCents    int64          `json:"revenue_cents"`
	AvgRating       float64        `json:"avg_rating"`
	ByUTM           map[string]int `json:"by_utm,omitempty"`
}
```

WebinarStats consolida métricas de inscrições, comparecimento, replay, receita e avaliação.

**Campos:**

- `WebinarID` (`string`) — tag ``json:"webinar_id"``
- `TotalRegistered` (`int`) — tag ``json:"total_registered"``
- `Waitlisted` (`int`) — tag ``json:"waitlisted"``
- `Attended` (`int`) — tag ``json:"attended"``
- `NoShow` (`int`) — tag ``json:"no_show"``
- `ShowUpRate` (`float64`) — tag ``json:"show_up_rate"``
- `ReplayViews` (`int`) — tag ``json:"replay_views"``
- `RevenueCents` (`int64`) — tag ``json:"revenue_cents"``
- `AvgRating` (`float64`) — tag ``json:"avg_rating"``
- `ByUTM` (`map[string]int`) — tag ``json:"by_utm,omitempty"``

#### `type WebinarStatus` (named)

```go
type WebinarStatus string
```

WebinarStatus representa o ciclo de vida de um webinar.

**Métodos:**

```go
func (s WebinarStatus) Valid() bool
```

- **Retornos:** `bool`

Valid informa se o status do webinar é válido.

