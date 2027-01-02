# Referência Completa de API — `github.com/promovaweb/go-sdk/modules/tickets`

> Gerado automaticamente via AST por `gosdk apidoc --write`. Não edite manualmente.

- Voltar para o guia do módulo: [README.md](./README.md)
- Resumo: 1 pacote(s), 24 tipo(s), 10 função(ões), 35 método(s), 11 constante(s), 6 variável(is)

## Pacote `tickets`

```go
import "github.com/promovaweb/go-sdk/modules/tickets"
```

Package tickets provides a fail-closed, multi-tenant support ticket and
helpdesk system using only the Go standard library and internal go-sdk
packages.

Features include sequential per-tenant ticket numbering (TKT-00001),
dynamic SLA policies resolved per plan/account/priority, SLA clock pausing
while waiting on customers, warning and breach detection with escalation,
public replies vs. internal notes, attachments, internal triage metadata
hidden from PublicView, optional AIResponder integration (direct reply or
internal draft), CSAT collection, operational metrics, embedded SQL
migrations, and both in-memory and *sql.DB persistence.

### Constantes

- `DefaultWarningThresholdPercent` = `80`: DefaultWarningThresholdPercent is the default percentage of elapsed SLA time
- `TopicTicketAssigned` = `"ticket.assigned"`: Event topics published by Service when an events.Bus is configured.
- `TopicTicketCSATRequested` = `"ticket.csat.requested"`: Event topics published by Service when an events.Bus is configured.
- `TopicTicketCSATSubmitted` = `"ticket.csat.submitted"`: Event topics published by Service when an events.Bus is configured.
- `TopicTicketCreated` = `"ticket.created"`: Event topics published by Service when an events.Bus is configured.
- `TopicTicketEscalated` = `"ticket.escalated"`: Event topics published by Service when an events.Bus is configured.
- `TopicTicketNoteAdded` = `"ticket.note.added"`: Event topics published by Service when an events.Bus is configured.
- `TopicTicketReplied` = `"ticket.replied"`: Event topics published by Service when an events.Bus is configured.
- `TopicTicketSLABreached` = `"ticket.sla.breached"`: Event topics published by Service when an events.Bus is configured.
- `TopicTicketSLAWarning` = `"ticket.sla.warning"`: Event topics published by Service when an events.Bus is configured.
- `TopicTicketStatusChanged` = `"ticket.status.changed"`: Event topics published by Service when an events.Bus is configured.

### Variáveis e Erros

- `ErrInvalidCSAT`: Sentinel errors returned by the tickets package.
- `ErrInvalidInput`: Sentinel errors returned by the tickets package.
- `ErrInvalidPriority`: Sentinel errors returned by the tickets package.
- `ErrInvalidStatus`: Sentinel errors returned by the tickets package.
- `ErrNilDB`: Sentinel errors returned by the tickets package.
- `ErrNotFound`: Sentinel errors returned by the tickets package.

### Funções

```go
func Migrations() fs.FS
```

- **Retornos:** `fs.FS`

Migrations returns the embedded SQL migrations filesystem for tickets,
compatible with infra/db.Migrator.

### Tipos

#### `type AIResponderFunc` (named)

```go
type AIResponderFunc func(ctx context.Context, t Ticket) (reply string, asInternalDraft bool, confidence float64, err error)
```

AIResponderFunc optionally generates an automated reply or internal draft
when a ticket is created.

#### `type AssigneeKind` (named)

```go
type AssigneeKind string
```

AssigneeKind identifies whether an assignee or author is a human or an AI agent.

#### `type Attachment` (struct)

```go
type Attachment struct {
	ID         string `json:"id"`
	Filename   string `json:"filename"`
	MIMEType   string `json:"mime_type,omitempty"`
	SizeBytes  int64  `json:"size_bytes,omitempty"`
	URL        string `json:"url,omitempty"`
	StorageKey string `json:"storage_key,omitempty"`
}
```

Attachment represents a file attached to a ticket or message.

**Campos:**

- `ID` (`string`) — tag ``json:"id"``
- `Filename` (`string`) — tag ``json:"filename"``
- `MIMEType` (`string`) — tag ``json:"mime_type,omitempty"``
- `SizeBytes` (`int64`) — tag ``json:"size_bytes,omitempty"``
- `URL` (`string`) — tag ``json:"url,omitempty"``
- `StorageKey` (`string`) — tag ``json:"storage_key,omitempty"``

#### `type CreateInput` (struct)

```go
type CreateInput struct {
	Subject          string
	Description      string
	Category         string
	Queue            string
	Priority         Priority
	RequesterID      string
	AccountID        string
	AssigneeID       string
	AssigneeKind     AssigneeKind
	Tags             []string
	Attachments      []Attachment
	InternalMetadata InternalMetadata
}
```

CreateInput holds parameters for creating a new ticket.

**Campos:**

- `Subject` (`string`)
- `Description` (`string`)
- `Category` (`string`)
- `Queue` (`string`)
- `Priority` (`Priority`)
- `RequesterID` (`string`)
- `AccountID` (`string`)
- `AssigneeID` (`string`)
- `AssigneeKind` (`AssigneeKind`)
- `Tags` (`[]string`)
- `Attachments` (`[]Attachment`)
- `InternalMetadata` (`InternalMetadata`)

#### `type Filter` (struct)

```go
type Filter struct {
	Status      Status
	Priority    Priority
	AssigneeID  string
	SLAState    SLAState
	RequesterID string
	AccountID   string
	Queue       string
	Category    string
	Tag         string
	Limit       int
	Offset      int
}
```

Filter narrows results returned by Service.List and Store.ListTickets.

**Campos:**

- `Status` (`Status`)
- `Priority` (`Priority`)
- `AssigneeID` (`string`)
- `SLAState` (`SLAState`)
- `RequesterID` (`string`)
- `AccountID` (`string`)
- `Queue` (`string`)
- `Category` (`string`)
- `Tag` (`string`)
- `Limit` (`int`)
- `Offset` (`int`)

#### `type InternalMetadata` (struct)

```go
type InternalMetadata struct {
	Urgency   string `json:"urgency,omitempty"`
	Impact    string `json:"impact,omitempty"`
	Severity  string `json:"severity,omitempty"`
	RootCause string `json:"root_cause,omitempty"`
}
```

InternalMetadata holds internal triage and post-mortem fields that are NEVER
exposed in PublicView.

**Campos:**

- `Urgency` (`string`) — tag ``json:"urgency,omitempty"``
- `Impact` (`string`) — tag ``json:"impact,omitempty"``
- `Severity` (`string`) — tag ``json:"severity,omitempty"``
- `RootCause` (`string`) — tag ``json:"root_cause,omitempty"``

#### `type MemoryStore` (struct)

```go
type MemoryStore struct {
	mu       sync.RWMutex
	seq      map[string]int
	tickets  map[string]map[string]Ticket
	messages map[string]map[string][]TicketMessage
}
```

MemoryStore is a thread-safe in-memory implementation of Store suitable for
offline tests and local development.

**Construtores:**

```go
func NewMemoryStore() *MemoryStore
```

- **Retornos:** `*MemoryStore`

NewMemoryStore creates an initialized MemoryStore.

**Métodos:**

```go
func (s *MemoryStore) AddMessage(_ context.Context, msg TicketMessage) error
```

- **Parâmetros:** `_ context.Context`, `msg TicketMessage`
- **Retornos:** `error`

AddMessage appends a message to a ticket thread.

```go
func (s *MemoryStore) CreateTicket(_ context.Context, t Ticket) error
```

- **Parâmetros:** `_ context.Context`, `t Ticket`
- **Retornos:** `error`

CreateTicket stores a new ticket.

```go
func (s *MemoryStore) GetTicket(_ context.Context, tenantID, id string) (Ticket, error)
```

- **Parâmetros:** `_ context.Context`, `tenantID string`, `id string`
- **Retornos:** `Ticket`, `error`

GetTicket retrieves a ticket by tenantID and id.

```go
func (s *MemoryStore) ListMessages(_ context.Context, tenantID, ticketID string) ([]TicketMessage, error)
```

- **Parâmetros:** `_ context.Context`, `tenantID string`, `ticketID string`
- **Retornos:** `[]TicketMessage`, `error`

ListMessages returns all messages for a ticket ordered by CreatedAt ascending.

```go
func (s *MemoryStore) ListTickets(_ context.Context, tenantID string, filter Filter) ([]Ticket, error)
```

- **Parâmetros:** `_ context.Context`, `tenantID string`, `filter Filter`
- **Retornos:** `[]Ticket`, `error`

ListTickets returns tickets for tenantID matching filter, ordered by CreatedAt ascending.

```go
func (s *MemoryStore) NextNumber(_ context.Context, tenantID string) (string, error)
```

- **Parâmetros:** `_ context.Context`, `tenantID string`
- **Retornos:** `string`, `error`

NextNumber generates the next sequential ticket number (e.g., TKT-00001)
scoped to tenantID.

```go
func (s *MemoryStore) UpdateTicket(_ context.Context, t Ticket) error
```

- **Parâmetros:** `_ context.Context`, `t Ticket`
- **Retornos:** `error`

UpdateTicket replaces an existing ticket.

#### `type NoteInput` (struct)

```go
type NoteInput struct {
	Body        string
	AuthorID    string
	AuthorKind  AssigneeKind
	Attachments []Attachment
}
```

NoteInput holds parameters for adding an internal note to a ticket.

**Campos:**

- `Body` (`string`)
- `AuthorID` (`string`)
- `AuthorKind` (`AssigneeKind`)
- `Attachments` (`[]Attachment`)

#### `type Option` (named)

```go
type Option func(*Service)
```

Option configures a Service instance.

**Construtores:**

```go
func WithAIResponder(fn AIResponderFunc) Option
```

- **Parâmetros:** `fn AIResponderFunc`
- **Retornos:** `Option`

WithAIResponder configures an optional AI responder invoked on ticket creation.

```go
func WithClock(fn func() time.Time) Option
```

- **Parâmetros:** `fn func() time.Time`
- **Retornos:** `Option`

WithClock overrides the clock used for timestamps and SLA calculations.

```go
func WithEventBus(bus *events.Bus) Option
```

- **Parâmetros:** `bus *events.Bus`
- **Retornos:** `Option`

WithEventBus attaches an events.Bus to publish domain events.

```go
func WithIDGenerator(fn func() string) Option
```

- **Parâmetros:** `fn func() string`
- **Retornos:** `Option`

WithIDGenerator overrides the random ID generator used for tickets and messages.

```go
func WithSLAResolver(fn SLAResolverFunc) Option
```

- **Parâmetros:** `fn SLAResolverFunc`
- **Retornos:** `Option`

WithSLAResolver configures a dynamic SLA policy resolver (e.g., per billing plan).

#### `type Priority` (named)

```go
type Priority string
```

Priority represents the urgency level of a ticket.

**Métodos:**

```go
func (p Priority) Valid() bool
```

- **Retornos:** `bool`

Valid reports whether p is a recognized Priority.

#### `type PublicTicket` (struct)

```go
type PublicTicket struct {
	ID                 string       `json:"id"`
	TenantID           string       `json:"tenant_id"`
	Number             string       `json:"number"`
	Subject            string       `json:"subject"`
	Description        string       `json:"description,omitempty"`
	Category           string       `json:"category,omitempty"`
	Queue              string       `json:"queue,omitempty"`
	Priority           Priority     `json:"priority"`
	Status             Status       `json:"status"`
	RequesterID        string       `json:"requester_id"`
	AccountID          string       `json:"account_id,omitempty"`
	AssigneeID         string       `json:"assignee_id,omitempty"`
	AssigneeKind       AssigneeKind `json:"assignee_kind,omitempty"`
	Tags               []string     `json:"tags,omitempty"`
	Attachments        []Attachment `json:"attachments,omitempty"`
	FirstResponseDueAt *time.Time   `json:"first_response_due_at,omitempty"`
	ResolutionDueAt    *time.Time   `json:"resolution_due_at,omitempty"`
	FirstRespondedAt   *time.Time   `json:"first_responded_at,omitempty"`
	ResolvedAt         *time.Time   `json:"resolved_at,omitempty"`
	SLAState           SLAState     `json:"sla_state"`
	InteractionCount   int          `json:"interaction_count"`
	ReopenCount        int          `json:"reopen_count"`
	CSATRating         int          `json:"csat_rating,omitempty"`
	CSATComment        string       `json:"csat_comment,omitempty"`
	CreatedAt          time.Time    `json:"created_at"`
	UpdatedAt          time.Time    `json:"updated_at"`
}
```

PublicTicket is the customer-safe projection of a Ticket.
It deliberately omits InternalMetadata.

**Campos:**

- `ID` (`string`) — tag ``json:"id"``
- `TenantID` (`string`) — tag ``json:"tenant_id"``
- `Number` (`string`) — tag ``json:"number"``
- `Subject` (`string`) — tag ``json:"subject"``
- `Description` (`string`) — tag ``json:"description,omitempty"``
- `Category` (`string`) — tag ``json:"category,omitempty"``
- `Queue` (`string`) — tag ``json:"queue,omitempty"``
- `Priority` (`Priority`) — tag ``json:"priority"``
- `Status` (`Status`) — tag ``json:"status"``
- `RequesterID` (`string`) — tag ``json:"requester_id"``
- `AccountID` (`string`) — tag ``json:"account_id,omitempty"``
- `AssigneeID` (`string`) — tag ``json:"assignee_id,omitempty"``
- `AssigneeKind` (`AssigneeKind`) — tag ``json:"assignee_kind,omitempty"``
- `Tags` (`[]string`) — tag ``json:"tags,omitempty"``
- `Attachments` (`[]Attachment`) — tag ``json:"attachments,omitempty"``
- `FirstResponseDueAt` (`*time.Time`) — tag ``json:"first_response_due_at,omitempty"``
- `ResolutionDueAt` (`*time.Time`) — tag ``json:"resolution_due_at,omitempty"``
- `FirstRespondedAt` (`*time.Time`) — tag ``json:"first_responded_at,omitempty"``
- `ResolvedAt` (`*time.Time`) — tag ``json:"resolved_at,omitempty"``
- `SLAState` (`SLAState`) — tag ``json:"sla_state"``
- `InteractionCount` (`int`) — tag ``json:"interaction_count"``
- `ReopenCount` (`int`) — tag ``json:"reopen_count"``
- `CSATRating` (`int`) — tag ``json:"csat_rating,omitempty"``
- `CSATComment` (`string`) — tag ``json:"csat_comment,omitempty"``
- `CreatedAt` (`time.Time`) — tag ``json:"created_at"``
- `UpdatedAt` (`time.Time`) — tag ``json:"updated_at"``

#### `type PublicTicketView` (struct)

```go
type PublicTicketView struct {
	Ticket   PublicTicket    `json:"ticket"`
	Messages []TicketMessage `json:"messages,omitempty"`
}
```

PublicTicketView combines a customer-safe PublicTicket with only public messages.

**Campos:**

- `Ticket` (`PublicTicket`) — tag ``json:"ticket"``
- `Messages` (`[]TicketMessage`) — tag ``json:"messages,omitempty"``

#### `type ReplyInput` (struct)

```go
type ReplyInput struct {
	Body        string
	AuthorID    string
	AuthorKind  AssigneeKind
	Attachments []Attachment
}
```

ReplyInput holds parameters for adding a public reply to a ticket.

**Campos:**

- `Body` (`string`)
- `AuthorID` (`string`)
- `AuthorKind` (`AssigneeKind`)
- `Attachments` (`[]Attachment`)

#### `type SLAPolicy` (struct)

```go
type SLAPolicy struct {
	FirstResponseMinutes    int `json:"first_response_minutes"`
	ResolutionMinutes       int `json:"resolution_minutes"`
	WarningThresholdPercent int `json:"warning_threshold_percent"`
}
```

SLAPolicy defines first-response and resolution targets for a ticket.

**Campos:**

- `FirstResponseMinutes` (`int`) — tag ``json:"first_response_minutes"``
- `ResolutionMinutes` (`int`) — tag ``json:"resolution_minutes"``
- `WarningThresholdPercent` (`int`) — tag ``json:"warning_threshold_percent"``

#### `type SLAResolverFunc` (named)

```go
type SLAResolverFunc func(ctx context.Context, requesterID, accountID string, priority Priority) (SLAPolicy, error)
```

SLAResolverFunc dynamically resolves an SLAPolicy for a requester, account,
and priority (for example, by querying modules/billing plan entitlements).

#### `type SLAState` (named)

```go
type SLAState string
```

SLAState represents the current SLA compliance state of a ticket.

#### `type SQLOption` (named)

```go
type SQLOption func(*SQLStore)
```

SQLOption configures a SQLStore.

**Construtores:**

```go
func WithPostgresPlaceholders(enabled bool) SQLOption
```

- **Parâmetros:** `enabled bool`
- **Retornos:** `SQLOption`

WithPostgresPlaceholders rewrites '?' placeholders to '$1, $2, ...' for PostgreSQL.

#### `type SQLStore` (struct)

```go
type SQLStore struct {
	db       *sql.DB
	postgres bool
}
```

SQLStore persists tickets and messages in any SQL database accessible via *sql.DB
(PostgreSQL, SQLite, etc.) with zero CGO dependencies.

**Construtores:**

```go
func NewSQLStore(db *sql.DB, opts ...SQLOption) (*SQLStore, error)
```

- **Parâmetros:** `db *sql.DB`, `opts ...SQLOption`
- **Retornos:** `*SQLStore`, `error`

NewSQLStore constructs a SQLStore backed by db.

**Métodos:**

```go
func (s *SQLStore) AddMessage(ctx context.Context, msg TicketMessage) error
```

- **Parâmetros:** `ctx context.Context`, `msg TicketMessage`
- **Retornos:** `error`

AddMessage inserts a ticket message row.

```go
func (s *SQLStore) CreateTicket(ctx context.Context, t Ticket) error
```

- **Parâmetros:** `ctx context.Context`, `t Ticket`
- **Retornos:** `error`

CreateTicket inserts a new ticket row.

```go
func (s *SQLStore) GetTicket(ctx context.Context, tenantID, id string) (Ticket, error)
```

- **Parâmetros:** `ctx context.Context`, `tenantID string`, `id string`
- **Retornos:** `Ticket`, `error`

GetTicket loads a single ticket by tenantID and id.

```go
func (s *SQLStore) ListMessages(ctx context.Context, tenantID, ticketID string) ([]TicketMessage, error)
```

- **Parâmetros:** `ctx context.Context`, `tenantID string`, `ticketID string`
- **Retornos:** `[]TicketMessage`, `error`

ListMessages returns all messages for a ticket ordered by created_at ascending.

```go
func (s *SQLStore) ListTickets(ctx context.Context, tenantID string, filter Filter) ([]Ticket, error)
```

- **Parâmetros:** `ctx context.Context`, `tenantID string`, `filter Filter`
- **Retornos:** `[]Ticket`, `error`

ListTickets queries tickets scoped to tenantID applying filter.

```go
func (s *SQLStore) NextNumber(ctx context.Context, tenantID string) (string, error)
```

- **Parâmetros:** `ctx context.Context`, `tenantID string`
- **Retornos:** `string`, `error`

NextNumber atomically increments and returns the next sequential ticket number
for tenantID (e.g., TKT-00001).

```go
func (s *SQLStore) UpdateTicket(ctx context.Context, t Ticket) error
```

- **Parâmetros:** `ctx context.Context`, `t Ticket`
- **Retornos:** `error`

UpdateTicket updates an existing ticket row.

#### `type Service` (struct)

```go
type Service struct {
	store       Store
	bus         *events.Bus
	slaResolver SLAResolverFunc
	aiResponder AIResponderFunc
	clock       func() time.Time
	idGen       func() string
}
```

Service implements fail-closed, multi-tenant helpdesk ticket workflows.

**Construtores:**

```go
func NewService(store Store, opts ...Option) *Service
```

- **Parâmetros:** `store Store`, `opts ...Option`
- **Retornos:** `*Service`

NewService creates a new tickets Service backed by store.
If store is nil, a MemoryStore is created automatically.

**Métodos:**

```go
func (s *Service) AddInternalNote(ctx context.Context, ticketID string, in NoteInput) (TicketMessage, error)
```

- **Parâmetros:** `ctx context.Context`, `ticketID string`, `in NoteInput`
- **Retornos:** `TicketMessage`, `error`

AddInternalNote adds an internal-only note to a ticket. Internal notes are
never exposed in GetPublicView and do not satisfy FirstRespondedAt.

```go
func (s *Service) Assign(ctx context.Context, ticketID, assigneeID string, kind AssigneeKind) (Ticket, error)
```

- **Parâmetros:** `ctx context.Context`, `ticketID string`, `assigneeID string`, `kind AssigneeKind`
- **Retornos:** `Ticket`, `error`

Assign assigns a ticket to a human agent or AI agent.

```go
func (s *Service) CheckSLAs(ctx context.Context) ([]Ticket, error)
```

- **Parâmetros:** `ctx context.Context`
- **Retornos:** `[]Ticket`, `error`

CheckSLAs evaluates all active (non-terminal, non-paused) tickets for the
tenant in ctx, updates SLAState to warning or breached as needed, publishes
ticket.sla.warning / ticket.sla.breached on transitions, and returns all
tickets whose SLAState changed.

```go
func (s *Service) Create(ctx context.Context, in CreateInput) (Ticket, error)
```

- **Parâmetros:** `ctx context.Context`, `in CreateInput`
- **Retornos:** `Ticket`, `error`

Create opens a new ticket for the tenant in ctx, computes SLA due dates via
SLAResolver (if configured), and optionally invokes AIResponder.

```go
func (s *Service) Escalate(ctx context.Context, ticketID, reason string) (Ticket, error)
```

- **Parâmetros:** `ctx context.Context`, `ticketID string`, `reason string`
- **Retornos:** `Ticket`, `error`

Escalate marks a ticket as escalated and publishes ticket.escalated.

```go
func (s *Service) Get(ctx context.Context, id string) (Ticket, error)
```

- **Parâmetros:** `ctx context.Context`, `id string`
- **Retornos:** `Ticket`, `error`

Get retrieves a ticket by ID for the tenant in ctx.

```go
func (s *Service) GetMetrics(ctx context.Context, from, to time.Time) (TicketMetrics, error)
```

- **Parâmetros:** `ctx context.Context`, `from time.Time`, `to time.Time`
- **Retornos:** `TicketMetrics`, `error`

GetMetrics computes operational metrics for tickets created within [from, to].
Zero values for from or to leave that bound open.

```go
func (s *Service) GetPublicView(ctx context.Context, id string) (PublicTicketView, error)
```

- **Parâmetros:** `ctx context.Context`, `id string`
- **Retornos:** `PublicTicketView`, `error`

GetPublicView returns a customer-safe projection of the ticket omitting
InternalMetadata and all internal notes.

```go
func (s *Service) List(ctx context.Context, filter Filter) ([]Ticket, error)
```

- **Parâmetros:** `ctx context.Context`, `filter Filter`
- **Retornos:** `[]Ticket`, `error`

List returns tickets for the tenant in ctx matching filter.

```go
func (s *Service) ListMessages(ctx context.Context, ticketID string) ([]TicketMessage, error)
```

- **Parâmetros:** `ctx context.Context`, `ticketID string`
- **Retornos:** `[]TicketMessage`, `error`

ListMessages returns all messages (public and internal notes) for a ticket.

```go
func (s *Service) Reply(ctx context.Context, ticketID string, in ReplyInput) (TicketMessage, error)
```

- **Parâmetros:** `ctx context.Context`, `ticketID string`, `in ReplyInput`
- **Retornos:** `TicketMessage`, `error`

Reply adds a public message to a ticket, increments InteractionCount, and
records FirstRespondedAt on the first public response from support.

```go
func (s *Service) SubmitCSAT(ctx context.Context, ticketID string, rating int, comment string) (Ticket, error)
```

- **Parâmetros:** `ctx context.Context`, `ticketID string`, `rating int`, `comment string`
- **Retornos:** `Ticket`, `error`

SubmitCSAT records a customer satisfaction rating (1..5) and optional comment.

```go
func (s *Service) UpdateInternalMetadata(ctx context.Context, ticketID string, meta InternalMetadata) (Ticket, error)
```

- **Parâmetros:** `ctx context.Context`, `ticketID string`, `meta InternalMetadata`
- **Retornos:** `Ticket`, `error`

UpdateInternalMetadata updates internal triage metadata on a ticket.

```go
func (s *Service) UpdateStatus(ctx context.Context, ticketID string, status Status) (Ticket, error)
```

- **Parâmetros:** `ctx context.Context`, `ticketID string`, `status Status`
- **Retornos:** `Ticket`, `error`

UpdateStatus transitions a ticket to a new status, handling SLA clock
pausing/resuming on waiting_customer, ReopenCount increments, and
ticket.csat.requested emission on resolution.

#### `type Status` (named)

```go
type Status string
```

Status represents the lifecycle state of a ticket.

**Métodos:**

```go
func (s Status) IsTerminal() bool
```

- **Retornos:** `bool`

IsTerminal reports whether s is a resolved or closed status.

```go
func (s Status) Valid() bool
```

- **Retornos:** `bool`

Valid reports whether s is a recognized Status.

#### `type Store` (interface)

```go
type Store interface {
	NextNumber(ctx context.Context, tenantID string) (string, error)
	CreateTicket(ctx context.Context, t Ticket) error
	GetTicket(ctx context.Context, tenantID, id string) (Ticket, error)
	UpdateTicket(ctx context.Context, t Ticket) error
	ListTickets(ctx context.Context, tenantID string, filter Filter) ([]Ticket, error)
	AddMessage(ctx context.Context, msg TicketMessage) error
	ListMessages(ctx context.Context, tenantID, ticketID string) ([]TicketMessage, error)
}
```

Store defines the persistence contract for tickets and thread messages.

**Métodos da interface:**

- `NextNumber` (`func(ctx context.Context, tenantID string) (string, error)`)
- `CreateTicket` (`func(ctx context.Context, t Ticket) error`)
- `GetTicket` (`func(ctx context.Context, tenantID, id string) (Ticket, error)`)
- `UpdateTicket` (`func(ctx context.Context, t Ticket) error`)
- `ListTickets` (`func(ctx context.Context, tenantID string, filter Filter) ([]Ticket, error)`)
- `AddMessage` (`func(ctx context.Context, msg TicketMessage) error`)
- `ListMessages` (`func(ctx context.Context, tenantID, ticketID string) ([]TicketMessage, error)`)

#### `type Ticket` (struct)

```go
type Ticket struct {
	ID                  string           `json:"id"`
	TenantID            string           `json:"tenant_id"`
	Number              string           `json:"number"`
	Subject             string           `json:"subject"`
	Description         string           `json:"description,omitempty"`
	Category            string           `json:"category,omitempty"`
	Queue               string           `json:"queue,omitempty"`
	Priority            Priority         `json:"priority"`
	Status              Status           `json:"status"`
	RequesterID         string           `json:"requester_id"`
	AccountID           string           `json:"account_id,omitempty"`
	AssigneeID          string           `json:"assignee_id,omitempty"`
	AssigneeKind        AssigneeKind     `json:"assignee_kind,omitempty"`
	Tags                []string         `json:"tags,omitempty"`
	Attachments         []Attachment     `json:"attachments,omitempty"`
	InternalMetadata    InternalMetadata `json:"internal_metadata,omitempty"`
	FirstResponseDueAt  *time.Time       `json:"first_response_due_at,omitempty"`
	ResolutionDueAt     *time.Time       `json:"resolution_due_at,omitempty"`
	FirstRespondedAt    *time.Time       `json:"first_responded_at,omitempty"`
	ResolvedAt          *time.Time       `json:"resolved_at,omitempty"`
	SLAPausedAt         *time.Time       `json:"sla_paused_at,omitempty"`
	SLAPausedDuration   time.Duration    `json:"sla_paused_duration,omitempty"`
	SLAWarningThreshold int              `json:"sla_warning_threshold,omitempty"`
	SLAState            SLAState         `json:"sla_state"`
	Escalated           bool             `json:"escalated"`
	InteractionCount    int              `json:"interaction_count"`
	ReopenCount         int              `json:"reopen_count"`
	CSATRating          int              `json:"csat_rating,omitempty"`
	CSATComment         string           `json:"csat_comment,omitempty"`
	CreatedAt           time.Time        `json:"created_at"`
	UpdatedAt           time.Time        `json:"updated_at"`
}
```

Ticket represents a support ticket within a tenant.

**Campos:**

- `ID` (`string`) — tag ``json:"id"``
- `TenantID` (`string`) — tag ``json:"tenant_id"``
- `Number` (`string`) — tag ``json:"number"``
- `Subject` (`string`) — tag ``json:"subject"``
- `Description` (`string`) — tag ``json:"description,omitempty"``
- `Category` (`string`) — tag ``json:"category,omitempty"``
- `Queue` (`string`) — tag ``json:"queue,omitempty"``
- `Priority` (`Priority`) — tag ``json:"priority"``
- `Status` (`Status`) — tag ``json:"status"``
- `RequesterID` (`string`) — tag ``json:"requester_id"``
- `AccountID` (`string`) — tag ``json:"account_id,omitempty"``
- `AssigneeID` (`string`) — tag ``json:"assignee_id,omitempty"``
- `AssigneeKind` (`AssigneeKind`) — tag ``json:"assignee_kind,omitempty"``
- `Tags` (`[]string`) — tag ``json:"tags,omitempty"``
- `Attachments` (`[]Attachment`) — tag ``json:"attachments,omitempty"``
- `InternalMetadata` (`InternalMetadata`) — tag ``json:"internal_metadata,omitempty"``
- `FirstResponseDueAt` (`*time.Time`) — tag ``json:"first_response_due_at,omitempty"``
- `ResolutionDueAt` (`*time.Time`) — tag ``json:"resolution_due_at,omitempty"``
- `FirstRespondedAt` (`*time.Time`) — tag ``json:"first_responded_at,omitempty"``
- `ResolvedAt` (`*time.Time`) — tag ``json:"resolved_at,omitempty"``
- `SLAPausedAt` (`*time.Time`) — tag ``json:"sla_paused_at,omitempty"``
- `SLAPausedDuration` (`time.Duration`) — tag ``json:"sla_paused_duration,omitempty"``
- `SLAWarningThreshold` (`int`) — tag ``json:"sla_warning_threshold,omitempty"``
- `SLAState` (`SLAState`) — tag ``json:"sla_state"``
- `Escalated` (`bool`) — tag ``json:"escalated"``
- `InteractionCount` (`int`) — tag ``json:"interaction_count"``
- `ReopenCount` (`int`) — tag ``json:"reopen_count"``
- `CSATRating` (`int`) — tag ``json:"csat_rating,omitempty"``
- `CSATComment` (`string`) — tag ``json:"csat_comment,omitempty"``
- `CreatedAt` (`time.Time`) — tag ``json:"created_at"``
- `UpdatedAt` (`time.Time`) — tag ``json:"updated_at"``

**Métodos:**

```go
func (t Ticket) Clone() Ticket
```

- **Retornos:** `Ticket`

Clone returns a defensive copy of the ticket.

```go
func (t Ticket) PublicView() PublicTicket
```

- **Retornos:** `PublicTicket`

PublicView returns a customer-safe projection of t without InternalMetadata.

#### `type TicketMessage` (struct)

```go
type TicketMessage struct {
	ID           string       `json:"id"`
	TicketID     string       `json:"ticket_id"`
	TenantID     string       `json:"tenant_id"`
	Body         string       `json:"body"`
	InternalNote bool         `json:"internal_note"`
	Attachments  []Attachment `json:"attachments,omitempty"`
	AuthorID     string       `json:"author_id,omitempty"`
	AuthorKind   AssigneeKind `json:"author_kind,omitempty"`
	CreatedAt    time.Time    `json:"created_at"`
}
```

TicketMessage represents a public reply or an internal note in a ticket thread.

**Campos:**

- `ID` (`string`) — tag ``json:"id"``
- `TicketID` (`string`) — tag ``json:"ticket_id"``
- `TenantID` (`string`) — tag ``json:"tenant_id"``
- `Body` (`string`) — tag ``json:"body"``
- `InternalNote` (`bool`) — tag ``json:"internal_note"``
- `Attachments` (`[]Attachment`) — tag ``json:"attachments,omitempty"``
- `AuthorID` (`string`) — tag ``json:"author_id,omitempty"``
- `AuthorKind` (`AssigneeKind`) — tag ``json:"author_kind,omitempty"``
- `CreatedAt` (`time.Time`) — tag ``json:"created_at"``

**Métodos:**

```go
func (m TicketMessage) Clone() TicketMessage
```

- **Retornos:** `TicketMessage`

Clone returns a defensive copy of the message.

```go
func (m TicketMessage) IsPublic() bool
```

- **Retornos:** `bool`

IsPublic reports whether the message is visible to the customer.

#### `type TicketMetrics` (struct)

```go
type TicketMetrics struct {
	Total             int           `json:"total"`
	Open              int           `json:"open"`
	Resolved          int           `json:"resolved"`
	AvgFirstResponse  time.Duration `json:"avg_first_response"`
	AvgResolution     time.Duration `json:"avg_resolution"`
	AvgInteractions   float64       `json:"avg_interactions"`
	SLAComplianceRate float64       `json:"sla_compliance_rate"`
	AvgCSAT           float64       `json:"avg_csat"`
}
```

TicketMetrics summarizes operational helpdesk metrics for a time window.

**Campos:**

- `Total` (`int`) — tag ``json:"total"``
- `Open` (`int`) — tag ``json:"open"``
- `Resolved` (`int`) — tag ``json:"resolved"``
- `AvgFirstResponse` (`time.Duration`) — tag ``json:"avg_first_response"``
- `AvgResolution` (`time.Duration`) — tag ``json:"avg_resolution"``
- `AvgInteractions` (`float64`) — tag ``json:"avg_interactions"``
- `SLAComplianceRate` (`float64`) — tag ``json:"sla_compliance_rate"``
- `AvgCSAT` (`float64`) — tag ``json:"avg_csat"``

