# Referência Completa de API — `github.com/promovaweb/go-sdk/modules/crm`

> Gerado automaticamente via AST por `gosdk apidoc --write`. Não edite manualmente.

- Voltar para o guia do módulo: [README.md](./README.md)
- Resumo: 1 pacote(s), 28 tipo(s), 9 função(ões), 85 método(s), 19 constante(s), 4 variável(is)

## Pacote `crm`

```go
import "github.com/promovaweb/go-sdk/modules/crm"
```

Package crm provides a fail-closed, multi-tenant headless commercial CRM suite
built exclusively on the Go standard library and internal go-sdk packages.

It covers companies, pipelines and stages (with rotten deal tracking), deals
(with linked chat ConversationIDs, stage transitions, pipeline moves and
cloning), commercial proposals with HTML rendering ready for infra/pdf,
commercial activities, a customizable 360-degree timeline, and int64-based
sales forecasting and pipeline analytics.

All monetary values are represented exclusively in int64 cents.

### Constantes

- `TopicActivityCompleted` = `"crm.activity.completed"`: Event topics emitted by the CRM service on the event bus.
- `TopicActivityCreated` = `"crm.activity.created"`: Event topics emitted by the CRM service on the event bus.
- `TopicCompanyCreated` = `"crm.company.created"`: Event topics emitted by the CRM service on the event bus.
- `TopicCompanyUpdated` = `"crm.company.updated"`: Event topics emitted by the CRM service on the event bus.
- `TopicDealCloned` = `"crm.deal.cloned"`: Event topics emitted by the CRM service on the event bus.
- `TopicDealCreated` = `"crm.deal.created"`: Event topics emitted by the CRM service on the event bus.
- `TopicDealLost` = `"crm.deal.lost"`: Event topics emitted by the CRM service on the event bus.
- `TopicDealPipelineMoved` = `"crm.deal.pipeline_moved"`: Event topics emitted by the CRM service on the event bus.
- `TopicDealStageMoved` = `"crm.deal.stage_moved"`: Event topics emitted by the CRM service on the event bus.
- `TopicDealUpdated` = `"crm.deal.updated"`: Event topics emitted by the CRM service on the event bus.
- `TopicDealWon` = `"crm.deal.won"`: Event topics emitted by the CRM service on the event bus.
- `TopicPipelineCreated` = `"crm.pipeline.created"`: Event topics emitted by the CRM service on the event bus.
- `TopicProposalAccepted` = `"crm.proposal.accepted"`: Event topics emitted by the CRM service on the event bus.
- `TopicProposalCreated` = `"crm.proposal.created"`: Event topics emitted by the CRM service on the event bus.
- `TopicProposalRejected` = `"crm.proposal.rejected"`: Event topics emitted by the CRM service on the event bus.
- `TopicProposalSent` = `"crm.proposal.sent"`: Event topics emitted by the CRM service on the event bus.
- `TopicProposalViewed` = `"crm.proposal.viewed"`: Event topics emitted by the CRM service on the event bus.
- `TopicStageAdded` = `"crm.stage.added"`: Event topics emitted by the CRM service on the event bus.
- `TopicTimelineRecorded` = `"crm.timeline.recorded"`: Event topics emitted by the CRM service on the event bus.

### Variáveis e Erros

- `ErrInvalidInput`: ErrInvalidInput indicates that required fields are missing or invalid.
- `ErrInvalidState`: ErrInvalidState indicates that the requested state transition is not permitted.
- `ErrNilDB`: ErrNilDB indicates that a nil *sql.DB was passed to NewSQLStore.
- `ErrNotFound`: ErrNotFound indicates that the requested entity does not exist for the active tenant.

### Funções

```go
func FormatCents(cents int64, currency string) string
```

- **Parâmetros:** `cents int64`, `currency string`
- **Retornos:** `string`

FormatCents formats an int64 cent value into a human-readable currency string
without using floating-point arithmetic.

```go
func Migrations() fs.FS
```

- **Retornos:** `fs.FS`

Migrations returns the embedded SQL migrations filesystem for crm,
compatible with infra/db.Migrator.

```go
func RenderProposalHTML(p Proposal, company *Company, issuerName string) (string, error)
```

- **Parâmetros:** `p Proposal`, `company *Company`, `issuerName string`
- **Retornos:** `string`, `error`

RenderProposalHTML renders a commercial proposal into standalone HTML with
CSS @page print rules ready to be converted to PDF via infra/pdf.

### Tipos

#### `type Activity` (struct)

```go
type Activity struct {
	ID          string       `json:"id"`
	TenantID    string       `json:"tenant_id"`
	Kind        ActivityKind `json:"kind"`
	DealID      string       `json:"deal_id,omitempty"`
	ContactID   string       `json:"contact_id,omitempty"`
	CompanyID   string       `json:"company_id,omitempty"`
	Subject     string       `json:"subject"`
	Notes       string       `json:"notes,omitempty"`
	AssigneeID  string       `json:"assignee_id,omitempty"`
	DueAt       *time.Time   `json:"due_at,omitempty"`
	CompletedAt *time.Time   `json:"completed_at,omitempty"`
	CreatedAt   time.Time    `json:"created_at"`
	UpdatedAt   time.Time    `json:"updated_at"`
}
```

Activity represents a scheduled or completed commercial activity.

**Campos:**

- `ID` (`string`) — tag ``json:"id"``
- `TenantID` (`string`) — tag ``json:"tenant_id"``
- `Kind` (`ActivityKind`) — tag ``json:"kind"``
- `DealID` (`string`) — tag ``json:"deal_id,omitempty"``
- `ContactID` (`string`) — tag ``json:"contact_id,omitempty"``
- `CompanyID` (`string`) — tag ``json:"company_id,omitempty"``
- `Subject` (`string`) — tag ``json:"subject"``
- `Notes` (`string`) — tag ``json:"notes,omitempty"``
- `AssigneeID` (`string`) — tag ``json:"assignee_id,omitempty"``
- `DueAt` (`*time.Time`) — tag ``json:"due_at,omitempty"``
- `CompletedAt` (`*time.Time`) — tag ``json:"completed_at,omitempty"``
- `CreatedAt` (`time.Time`) — tag ``json:"created_at"``
- `UpdatedAt` (`time.Time`) — tag ``json:"updated_at"``

**Métodos:**

```go
func (a Activity) Clone() Activity
```

- **Retornos:** `Activity`

Clone returns a deep copy of Activity.

#### `type ActivityFilter` (struct)

```go
type ActivityFilter struct {
	DealID      string
	ContactID   string
	CompanyID   string
	AssigneeID  string
	Kind        ActivityKind
	OnlyPending bool
	Limit       int
}
```

ActivityFilter filters activities in ListActivities.

**Campos:**

- `DealID` (`string`)
- `ContactID` (`string`)
- `CompanyID` (`string`)
- `AssigneeID` (`string`)
- `Kind` (`ActivityKind`)
- `OnlyPending` (`bool`)
- `Limit` (`int`)

#### `type ActivityKind` (named)

```go
type ActivityKind string
```

ActivityKind classifies a commercial activity.

#### `type Company` (struct)

```go
type Company struct {
	ID           string         `json:"id"`
	TenantID     string         `json:"tenant_id"`
	Name         string         `json:"name"`
	LegalName    string         `json:"legal_name,omitempty"`
	TaxID        string         `json:"tax_id,omitempty"`
	Domain       string         `json:"domain,omitempty"`
	Industry     string         `json:"industry,omitempty"`
	Size         string         `json:"size,omitempty"`
	OwnerID      string         `json:"owner_id,omitempty"`
	ContactIDs   []string       `json:"contact_ids,omitempty"`
	CustomFields map[string]any `json:"custom_fields,omitempty"`
	CreatedAt    time.Time      `json:"created_at"`
	UpdatedAt    time.Time      `json:"updated_at"`
}
```

Company represents an organization or account in the CRM.

**Campos:**

- `ID` (`string`) — tag ``json:"id"``
- `TenantID` (`string`) — tag ``json:"tenant_id"``
- `Name` (`string`) — tag ``json:"name"``
- `LegalName` (`string`) — tag ``json:"legal_name,omitempty"``
- `TaxID` (`string`) — tag ``json:"tax_id,omitempty"``
- `Domain` (`string`) — tag ``json:"domain,omitempty"``
- `Industry` (`string`) — tag ``json:"industry,omitempty"``
- `Size` (`string`) — tag ``json:"size,omitempty"``
- `OwnerID` (`string`) — tag ``json:"owner_id,omitempty"``
- `ContactIDs` (`[]string`) — tag ``json:"contact_ids,omitempty"``
- `CustomFields` (`map[string]any`) — tag ``json:"custom_fields,omitempty"``
- `CreatedAt` (`time.Time`) — tag ``json:"created_at"``
- `UpdatedAt` (`time.Time`) — tag ``json:"updated_at"``

**Métodos:**

```go
func (c Company) Clone() Company
```

- **Retornos:** `Company`

Clone returns a deep copy of Company.

#### `type CompanyFilter` (struct)

```go
type CompanyFilter struct {
	OwnerID  string
	Industry string
	Query    string
	Limit    int
}
```

CompanyFilter filters companies in ListCompanies.

**Campos:**

- `OwnerID` (`string`)
- `Industry` (`string`)
- `Query` (`string`)
- `Limit` (`int`)

#### `type Deal` (struct)

```go
type Deal struct {
	ID                string         `json:"id"`
	TenantID          string         `json:"tenant_id"`
	PipelineID        string         `json:"pipeline_id"`
	StageID           string         `json:"stage_id"`
	Title             string         `json:"title"`
	CompanyID         string         `json:"company_id,omitempty"`
	ContactID         string         `json:"contact_id,omitempty"`
	OwnerID           string         `json:"owner_id,omitempty"`
	AssigneeIDs       []string       `json:"assignee_ids,omitempty"`
	ValueCents        int64          `json:"value_cents"`
	Currency          string         `json:"currency"`
	ExpectedCloseDate *time.Time     `json:"expected_close_date,omitempty"`
	Priority          DealPriority   `json:"priority,omitempty"`
	Source            string         `json:"source,omitempty"`
	UTMSource         string         `json:"utm_source,omitempty"`
	UTMMedium         string         `json:"utm_medium,omitempty"`
	UTMCampaign       string         `json:"utm_campaign,omitempty"`
	ConversationIDs   []string       `json:"conversation_ids,omitempty"`
	Tags              []string       `json:"tags,omitempty"`
	LostReason        string         `json:"lost_reason,omitempty"`
	WonAt             *time.Time     `json:"won_at,omitempty"`
	LostAt            *time.Time     `json:"lost_at,omitempty"`
	StageEnteredAt    time.Time      `json:"stage_entered_at"`
	CustomFields      map[string]any `json:"custom_fields,omitempty"`
	CreatedAt         time.Time      `json:"created_at"`
	UpdatedAt         time.Time      `json:"updated_at"`
}
```

Deal represents a commercial opportunity tracked across pipelines and stages.

**Campos:**

- `ID` (`string`) — tag ``json:"id"``
- `TenantID` (`string`) — tag ``json:"tenant_id"``
- `PipelineID` (`string`) — tag ``json:"pipeline_id"``
- `StageID` (`string`) — tag ``json:"stage_id"``
- `Title` (`string`) — tag ``json:"title"``
- `CompanyID` (`string`) — tag ``json:"company_id,omitempty"``
- `ContactID` (`string`) — tag ``json:"contact_id,omitempty"``
- `OwnerID` (`string`) — tag ``json:"owner_id,omitempty"``
- `AssigneeIDs` (`[]string`) — tag ``json:"assignee_ids,omitempty"``
- `ValueCents` (`int64`) — tag ``json:"value_cents"``
- `Currency` (`string`) — tag ``json:"currency"``
- `ExpectedCloseDate` (`*time.Time`) — tag ``json:"expected_close_date,omitempty"``
- `Priority` (`DealPriority`) — tag ``json:"priority,omitempty"``
- `Source` (`string`) — tag ``json:"source,omitempty"``
- `UTMSource` (`string`) — tag ``json:"utm_source,omitempty"``
- `UTMMedium` (`string`) — tag ``json:"utm_medium,omitempty"``
- `UTMCampaign` (`string`) — tag ``json:"utm_campaign,omitempty"``
- `ConversationIDs` (`[]string`) — tag ``json:"conversation_ids,omitempty"``
- `Tags` (`[]string`) — tag ``json:"tags,omitempty"``
- `LostReason` (`string`) — tag ``json:"lost_reason,omitempty"``
- `WonAt` (`*time.Time`) — tag ``json:"won_at,omitempty"``
- `LostAt` (`*time.Time`) — tag ``json:"lost_at,omitempty"``
- `StageEnteredAt` (`time.Time`) — tag ``json:"stage_entered_at"``
- `CustomFields` (`map[string]any`) — tag ``json:"custom_fields,omitempty"``
- `CreatedAt` (`time.Time`) — tag ``json:"created_at"``
- `UpdatedAt` (`time.Time`) — tag ``json:"updated_at"``

**Métodos:**

```go
func (d Deal) Clone() Deal
```

- **Retornos:** `Deal`

Clone returns a deep copy of Deal.

#### `type DealFilter` (struct)

```go
type DealFilter struct {
	PipelineID     string
	StageID        string
	CompanyID      string
	ContactID      string
	OwnerID        string
	ConversationID string
	Tag            string
	OnlyOpen       bool
	Limit          int
}
```

DealFilter filters deals in ListDeals.

**Campos:**

- `PipelineID` (`string`)
- `StageID` (`string`)
- `CompanyID` (`string`)
- `ContactID` (`string`)
- `OwnerID` (`string`)
- `ConversationID` (`string`)
- `Tag` (`string`)
- `OnlyOpen` (`bool`)
- `Limit` (`int`)

#### `type DealPriority` (named)

```go
type DealPriority string
```

DealPriority represents the commercial priority of a deal.

#### `type ForecastSummary` (struct)

```go
type ForecastSummary struct {
	PipelineID     string        `json:"pipeline_id,omitempty"`
	TotalOpenCount int           `json:"total_open_count"`
	TotalOpenCents int64         `json:"total_open_cents"`
	WeightedCents  int64         `json:"weighted_cents"`
	WonCount       int           `json:"won_count"`
	WonCents       int64         `json:"won_cents"`
	LostCount      int           `json:"lost_count"`
	LostCents      int64         `json:"lost_cents"`
	AvgDealCents   int64         `json:"avg_deal_cents"`
	AvgSalesCycle  time.Duration `json:"avg_sales_cycle"`
}
```

ForecastSummary summarizes commercial pipeline revenue in int64 cents.

**Campos:**

- `PipelineID` (`string`) — tag ``json:"pipeline_id,omitempty"``
- `TotalOpenCount` (`int`) — tag ``json:"total_open_count"``
- `TotalOpenCents` (`int64`) — tag ``json:"total_open_cents"``
- `WeightedCents` (`int64`) — tag ``json:"weighted_cents"``
- `WonCount` (`int`) — tag ``json:"won_count"``
- `WonCents` (`int64`) — tag ``json:"won_cents"``
- `LostCount` (`int`) — tag ``json:"lost_count"``
- `LostCents` (`int64`) — tag ``json:"lost_cents"``
- `AvgDealCents` (`int64`) — tag ``json:"avg_deal_cents"``
- `AvgSalesCycle` (`time.Duration`) — tag ``json:"avg_sales_cycle"``

#### `type MemoryStore` (struct)

```go
type MemoryStore struct {
	mu          sync.RWMutex
	companies   map[string]map[string]Company
	pipelines   map[string]map[string]Pipeline
	stages      map[string]map[string]Stage
	deals       map[string]map[string]Deal
	transitions map[string][]StageTransition
	proposals   map[string]map[string]Proposal
	proposalSeq map[string]int64 // key: tenantID:year
	activities  map[string]map[string]Activity
	timeline    map[string][]TimelineEvent
}
```

MemoryStore is a thread-safe in-memory implementation of Store.

**Construtores:**

```go
func NewMemoryStore() *MemoryStore
```

- **Retornos:** `*MemoryStore`

NewMemoryStore creates a new empty MemoryStore.

**Métodos:**

```go
func (m *MemoryStore) GetActivity(_ context.Context, tenantID, id string) (Activity, error)
```

- **Parâmetros:** `_ context.Context`, `tenantID string`, `id string`
- **Retornos:** `Activity`, `error`

```go
func (m *MemoryStore) GetCompany(_ context.Context, tenantID, id string) (Company, error)
```

- **Parâmetros:** `_ context.Context`, `tenantID string`, `id string`
- **Retornos:** `Company`, `error`

```go
func (m *MemoryStore) GetDeal(_ context.Context, tenantID, id string) (Deal, error)
```

- **Parâmetros:** `_ context.Context`, `tenantID string`, `id string`
- **Retornos:** `Deal`, `error`

```go
func (m *MemoryStore) GetPipeline(_ context.Context, tenantID, id string) (Pipeline, error)
```

- **Parâmetros:** `_ context.Context`, `tenantID string`, `id string`
- **Retornos:** `Pipeline`, `error`

```go
func (m *MemoryStore) GetProposal(_ context.Context, tenantID, id string) (Proposal, error)
```

- **Parâmetros:** `_ context.Context`, `tenantID string`, `id string`
- **Retornos:** `Proposal`, `error`

```go
func (m *MemoryStore) GetStage(_ context.Context, tenantID, id string) (Stage, error)
```

- **Parâmetros:** `_ context.Context`, `tenantID string`, `id string`
- **Retornos:** `Stage`, `error`

```go
func (m *MemoryStore) ListActivities(_ context.Context, tenantID string, filter ActivityFilter) ([]Activity, error)
```

- **Parâmetros:** `_ context.Context`, `tenantID string`, `filter ActivityFilter`
- **Retornos:** `[]Activity`, `error`

```go
func (m *MemoryStore) ListCompanies(_ context.Context, tenantID string, filter CompanyFilter) ([]Company, error)
```

- **Parâmetros:** `_ context.Context`, `tenantID string`, `filter CompanyFilter`
- **Retornos:** `[]Company`, `error`

```go
func (m *MemoryStore) ListDeals(_ context.Context, tenantID string, filter DealFilter) ([]Deal, error)
```

- **Parâmetros:** `_ context.Context`, `tenantID string`, `filter DealFilter`
- **Retornos:** `[]Deal`, `error`

```go
func (m *MemoryStore) ListPipelines(_ context.Context, tenantID string) ([]Pipeline, error)
```

- **Parâmetros:** `_ context.Context`, `tenantID string`
- **Retornos:** `[]Pipeline`, `error`

```go
func (m *MemoryStore) ListProposals(_ context.Context, tenantID, dealID string) ([]Proposal, error)
```

- **Parâmetros:** `_ context.Context`, `tenantID string`, `dealID string`
- **Retornos:** `[]Proposal`, `error`

```go
func (m *MemoryStore) ListStageTransitions(_ context.Context, tenantID, dealID string) ([]StageTransition, error)
```

- **Parâmetros:** `_ context.Context`, `tenantID string`, `dealID string`
- **Retornos:** `[]StageTransition`, `error`

```go
func (m *MemoryStore) ListStages(_ context.Context, tenantID, pipelineID string) ([]Stage, error)
```

- **Parâmetros:** `_ context.Context`, `tenantID string`, `pipelineID string`
- **Retornos:** `[]Stage`, `error`

```go
func (m *MemoryStore) ListTimelineEvents(_ context.Context, tenantID string, filter TimelineFilter) ([]TimelineEvent, error)
```

- **Parâmetros:** `_ context.Context`, `tenantID string`, `filter TimelineFilter`
- **Retornos:** `[]TimelineEvent`, `error`

```go
func (m *MemoryStore) NextProposalNumber(_ context.Context, tenantID string, year int) (string, error)
```

- **Parâmetros:** `_ context.Context`, `tenantID string`, `year int`
- **Retornos:** `string`, `error`

```go
func (m *MemoryStore) SaveActivity(_ context.Context, a Activity) error
```

- **Parâmetros:** `_ context.Context`, `a Activity`
- **Retornos:** `error`

```go
func (m *MemoryStore) SaveCompany(_ context.Context, c Company) error
```

- **Parâmetros:** `_ context.Context`, `c Company`
- **Retornos:** `error`

```go
func (m *MemoryStore) SaveDeal(_ context.Context, d Deal) error
```

- **Parâmetros:** `_ context.Context`, `d Deal`
- **Retornos:** `error`

```go
func (m *MemoryStore) SavePipeline(_ context.Context, p Pipeline) error
```

- **Parâmetros:** `_ context.Context`, `p Pipeline`
- **Retornos:** `error`

```go
func (m *MemoryStore) SaveProposal(_ context.Context, p Proposal) error
```

- **Parâmetros:** `_ context.Context`, `p Proposal`
- **Retornos:** `error`

```go
func (m *MemoryStore) SaveStage(_ context.Context, s Stage) error
```

- **Parâmetros:** `_ context.Context`, `s Stage`
- **Retornos:** `error`

```go
func (m *MemoryStore) SaveStageTransition(_ context.Context, tr StageTransition) error
```

- **Parâmetros:** `_ context.Context`, `tr StageTransition`
- **Retornos:** `error`

```go
func (m *MemoryStore) SaveTimelineEvent(_ context.Context, e TimelineEvent) error
```

- **Parâmetros:** `_ context.Context`, `e TimelineEvent`
- **Retornos:** `error`

#### `type Option` (named)

```go
type Option func(*Service)
```

Option configures a Service.

**Construtores:**

```go
func WithClock(clock func() time.Time) Option
```

- **Parâmetros:** `clock func() time.Time`
- **Retornos:** `Option`

WithClock overrides the clock used by Service (useful for deterministic tests).

```go
func WithEventBus(bus *events.Bus) Option
```

- **Parâmetros:** `bus *events.Bus`
- **Retornos:** `Option`

WithEventBus attaches an event bus to publish CRM domain events.

#### `type OwnerAnalytics` (struct)

```go
type OwnerAnalytics struct {
	OwnerID   string `json:"owner_id"`
	OpenCount int    `json:"open_count"`
	OpenCents int64  `json:"open_cents"`
	WonCount  int    `json:"won_count"`
	WonCents  int64  `json:"won_cents"`
	LostCount int    `json:"lost_count"`
	LostCents int64  `json:"lost_cents"`
}
```

OwnerAnalytics summarizes deals grouped by owner.

**Campos:**

- `OwnerID` (`string`) — tag ``json:"owner_id"``
- `OpenCount` (`int`) — tag ``json:"open_count"``
- `OpenCents` (`int64`) — tag ``json:"open_cents"``
- `WonCount` (`int`) — tag ``json:"won_count"``
- `WonCents` (`int64`) — tag ``json:"won_cents"``
- `LostCount` (`int`) — tag ``json:"lost_count"``
- `LostCents` (`int64`) — tag ``json:"lost_cents"``

#### `type Pipeline` (struct)

```go
type Pipeline struct {
	ID          string    `json:"id"`
	TenantID    string    `json:"tenant_id"`
	Name        string    `json:"name"`
	Description string    `json:"description,omitempty"`
	Currency    string    `json:"currency,omitempty"`
	IsDefault   bool      `json:"is_default"`
	Stages      []Stage   `json:"stages,omitempty"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}
```

Pipeline represents a commercial funnel (e.g., Sales, Onboarding, Expansion).

**Campos:**

- `ID` (`string`) — tag ``json:"id"``
- `TenantID` (`string`) — tag ``json:"tenant_id"``
- `Name` (`string`) — tag ``json:"name"``
- `Description` (`string`) — tag ``json:"description,omitempty"``
- `Currency` (`string`) — tag ``json:"currency,omitempty"``
- `IsDefault` (`bool`) — tag ``json:"is_default"``
- `Stages` (`[]Stage`) — tag ``json:"stages,omitempty"``
- `CreatedAt` (`time.Time`) — tag ``json:"created_at"``
- `UpdatedAt` (`time.Time`) — tag ``json:"updated_at"``

**Métodos:**

```go
func (p Pipeline) Clone() Pipeline
```

- **Retornos:** `Pipeline`

Clone returns a deep copy of Pipeline.

#### `type PipelineAnalytics` (struct)

```go
type PipelineAnalytics struct {
	PipelineID       string           `json:"pipeline_id"`
	ByStage          []StageAnalytics `json:"by_stage"`
	ByOwner          []OwnerAnalytics `json:"by_owner"`
	RottenDealsCount int              `json:"rotten_deals_count"`
}
```

PipelineAnalytics provides stage-by-stage and owner-by-owner metrics for a pipeline.

**Campos:**

- `PipelineID` (`string`) — tag ``json:"pipeline_id"``
- `ByStage` (`[]StageAnalytics`) — tag ``json:"by_stage"``
- `ByOwner` (`[]OwnerAnalytics`) — tag ``json:"by_owner"``
- `RottenDealsCount` (`int`) — tag ``json:"rotten_deals_count"``

#### `type Proposal` (struct)

```go
type Proposal struct {
	ID             string         `json:"id"`
	TenantID       string         `json:"tenant_id"`
	Number         string         `json:"number"` // PROP-AAAA-00001
	DealID         string         `json:"deal_id"`
	Version        int            `json:"version"`
	Status         ProposalStatus `json:"status"`
	Items          []ProposalItem `json:"items"`
	SubtotalCents  int64          `json:"subtotal_cents"`
	DiscountCents  int64          `json:"discount_cents"`
	TotalCents     int64          `json:"total_cents"`
	Currency       string         `json:"currency"`
	ValidUntil     *time.Time     `json:"valid_until,omitempty"`
	Notes          string         `json:"notes,omitempty"`
	PublicToken    string         `json:"public_token,omitempty"`
	ViewedAt       *time.Time     `json:"viewed_at,omitempty"`
	AcceptedAt     *time.Time     `json:"accepted_at,omitempty"`
	AcceptedBy     string         `json:"accepted_by,omitempty"`
	RejectedReason string         `json:"rejected_reason,omitempty"`
	CreatedAt      time.Time      `json:"created_at"`
	UpdatedAt      time.Time      `json:"updated_at"`
}
```

Proposal represents a commercial quote/proposal linked to a Deal.

**Campos:**

- `ID` (`string`) — tag ``json:"id"``
- `TenantID` (`string`) — tag ``json:"tenant_id"``
- `Number` (`string`) — tag ``json:"number"``: PROP-AAAA-00001
- `DealID` (`string`) — tag ``json:"deal_id"``
- `Version` (`int`) — tag ``json:"version"``
- `Status` (`ProposalStatus`) — tag ``json:"status"``
- `Items` (`[]ProposalItem`) — tag ``json:"items"``
- `SubtotalCents` (`int64`) — tag ``json:"subtotal_cents"``
- `DiscountCents` (`int64`) — tag ``json:"discount_cents"``
- `TotalCents` (`int64`) — tag ``json:"total_cents"``
- `Currency` (`string`) — tag ``json:"currency"``
- `ValidUntil` (`*time.Time`) — tag ``json:"valid_until,omitempty"``
- `Notes` (`string`) — tag ``json:"notes,omitempty"``
- `PublicToken` (`string`) — tag ``json:"public_token,omitempty"``
- `ViewedAt` (`*time.Time`) — tag ``json:"viewed_at,omitempty"``
- `AcceptedAt` (`*time.Time`) — tag ``json:"accepted_at,omitempty"``
- `AcceptedBy` (`string`) — tag ``json:"accepted_by,omitempty"``
- `RejectedReason` (`string`) — tag ``json:"rejected_reason,omitempty"``
- `CreatedAt` (`time.Time`) — tag ``json:"created_at"``
- `UpdatedAt` (`time.Time`) — tag ``json:"updated_at"``

**Métodos:**

```go
func (p Proposal) Clone() Proposal
```

- **Retornos:** `Proposal`

Clone returns a deep copy of Proposal.

#### `type ProposalItem` (struct)

```go
type ProposalItem struct {
	Description    string `json:"description"`
	Quantity       int64  `json:"quantity"`
	UnitPriceCents int64  `json:"unit_price_cents"`
	DiscountCents  int64  `json:"discount_cents"`
	TotalCents     int64  `json:"total_cents"`
}
```

ProposalItem represents a line item inside a commercial proposal.

**Campos:**

- `Description` (`string`) — tag ``json:"description"``
- `Quantity` (`int64`) — tag ``json:"quantity"``
- `UnitPriceCents` (`int64`) — tag ``json:"unit_price_cents"``
- `DiscountCents` (`int64`) — tag ``json:"discount_cents"``
- `TotalCents` (`int64`) — tag ``json:"total_cents"``

#### `type ProposalStatus` (named)

```go
type ProposalStatus string
```

ProposalStatus represents the lifecycle state of a commercial proposal.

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

SQLStore persists CRM entities in any SQL database accessible via *sql.DB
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
func (s *SQLStore) GetActivity(ctx context.Context, tenantID, id string) (Activity, error)
```

- **Parâmetros:** `ctx context.Context`, `tenantID string`, `id string`
- **Retornos:** `Activity`, `error`

```go
func (s *SQLStore) GetCompany(ctx context.Context, tenantID, id string) (Company, error)
```

- **Parâmetros:** `ctx context.Context`, `tenantID string`, `id string`
- **Retornos:** `Company`, `error`

```go
func (s *SQLStore) GetDeal(ctx context.Context, tenantID, id string) (Deal, error)
```

- **Parâmetros:** `ctx context.Context`, `tenantID string`, `id string`
- **Retornos:** `Deal`, `error`

```go
func (s *SQLStore) GetPipeline(ctx context.Context, tenantID, id string) (Pipeline, error)
```

- **Parâmetros:** `ctx context.Context`, `tenantID string`, `id string`
- **Retornos:** `Pipeline`, `error`

```go
func (s *SQLStore) GetProposal(ctx context.Context, tenantID, id string) (Proposal, error)
```

- **Parâmetros:** `ctx context.Context`, `tenantID string`, `id string`
- **Retornos:** `Proposal`, `error`

```go
func (s *SQLStore) GetStage(ctx context.Context, tenantID, id string) (Stage, error)
```

- **Parâmetros:** `ctx context.Context`, `tenantID string`, `id string`
- **Retornos:** `Stage`, `error`

```go
func (s *SQLStore) ListActivities(ctx context.Context, tenantID string, filter ActivityFilter) ([]Activity, error)
```

- **Parâmetros:** `ctx context.Context`, `tenantID string`, `filter ActivityFilter`
- **Retornos:** `[]Activity`, `error`

```go
func (s *SQLStore) ListCompanies(ctx context.Context, tenantID string, filter CompanyFilter) ([]Company, error)
```

- **Parâmetros:** `ctx context.Context`, `tenantID string`, `filter CompanyFilter`
- **Retornos:** `[]Company`, `error`

```go
func (s *SQLStore) ListDeals(ctx context.Context, tenantID string, filter DealFilter) ([]Deal, error)
```

- **Parâmetros:** `ctx context.Context`, `tenantID string`, `filter DealFilter`
- **Retornos:** `[]Deal`, `error`

```go
func (s *SQLStore) ListPipelines(ctx context.Context, tenantID string) ([]Pipeline, error)
```

- **Parâmetros:** `ctx context.Context`, `tenantID string`
- **Retornos:** `[]Pipeline`, `error`

```go
func (s *SQLStore) ListProposals(ctx context.Context, tenantID, dealID string) ([]Proposal, error)
```

- **Parâmetros:** `ctx context.Context`, `tenantID string`, `dealID string`
- **Retornos:** `[]Proposal`, `error`

```go
func (s *SQLStore) ListStageTransitions(ctx context.Context, tenantID, dealID string) ([]StageTransition, error)
```

- **Parâmetros:** `ctx context.Context`, `tenantID string`, `dealID string`
- **Retornos:** `[]StageTransition`, `error`

```go
func (s *SQLStore) ListStages(ctx context.Context, tenantID, pipelineID string) ([]Stage, error)
```

- **Parâmetros:** `ctx context.Context`, `tenantID string`, `pipelineID string`
- **Retornos:** `[]Stage`, `error`

```go
func (s *SQLStore) ListTimelineEvents(ctx context.Context, tenantID string, filter TimelineFilter) ([]TimelineEvent, error)
```

- **Parâmetros:** `ctx context.Context`, `tenantID string`, `filter TimelineFilter`
- **Retornos:** `[]TimelineEvent`, `error`

```go
func (s *SQLStore) NextProposalNumber(ctx context.Context, tenantID string, year int) (string, error)
```

- **Parâmetros:** `ctx context.Context`, `tenantID string`, `year int`
- **Retornos:** `string`, `error`

```go
func (s *SQLStore) SaveActivity(ctx context.Context, a Activity) error
```

- **Parâmetros:** `ctx context.Context`, `a Activity`
- **Retornos:** `error`

```go
func (s *SQLStore) SaveCompany(ctx context.Context, c Company) error
```

- **Parâmetros:** `ctx context.Context`, `c Company`
- **Retornos:** `error`

```go
func (s *SQLStore) SaveDeal(ctx context.Context, d Deal) error
```

- **Parâmetros:** `ctx context.Context`, `d Deal`
- **Retornos:** `error`

```go
func (s *SQLStore) SavePipeline(ctx context.Context, p Pipeline) error
```

- **Parâmetros:** `ctx context.Context`, `p Pipeline`
- **Retornos:** `error`

```go
func (s *SQLStore) SaveProposal(ctx context.Context, p Proposal) error
```

- **Parâmetros:** `ctx context.Context`, `p Proposal`
- **Retornos:** `error`

```go
func (s *SQLStore) SaveStage(ctx context.Context, st Stage) error
```

- **Parâmetros:** `ctx context.Context`, `st Stage`
- **Retornos:** `error`

```go
func (s *SQLStore) SaveStageTransition(ctx context.Context, tr StageTransition) error
```

- **Parâmetros:** `ctx context.Context`, `tr StageTransition`
- **Retornos:** `error`

```go
func (s *SQLStore) SaveTimelineEvent(ctx context.Context, e TimelineEvent) error
```

- **Parâmetros:** `ctx context.Context`, `e TimelineEvent`
- **Retornos:** `error`

#### `type Service` (struct)

```go
type Service struct {
	store Store
	bus   *events.Bus
	now   func() time.Time
}
```

Service implements the fail-closed multi-tenant commercial CRM business logic.

**Construtores:**

```go
func NewService(store Store, opts ...Option) *Service
```

- **Parâmetros:** `store Store`, `opts ...Option`
- **Retornos:** `*Service`

NewService constructs a CRM Service backed by store.
If store is nil, an in-memory store is created automatically.

**Métodos:**

```go
func (s *Service) AcceptProposal(ctx context.Context, proposalID, acceptedBy string) (Proposal, error)
```

- **Parâmetros:** `ctx context.Context`, `proposalID string`, `acceptedBy string`
- **Retornos:** `Proposal`, `error`

AcceptProposal accepts a proposal, updates the associated Deal.ValueCents,
and records a TimelineEvent.

```go
func (s *Service) AddStage(ctx context.Context, st Stage) (Stage, error)
```

- **Parâmetros:** `ctx context.Context`, `st Stage`
- **Retornos:** `Stage`, `error`

AddStage adds a stage to an existing pipeline for the active tenant.

```go
func (s *Service) CloneToPipeline(ctx context.Context, dealID, toPipelineID, toStageID string) (Deal, error)
```

- **Parâmetros:** `ctx context.Context`, `dealID string`, `toPipelineID string`, `toStageID string`
- **Retornos:** `Deal`, `error`

CloneToPipeline clones an existing deal into another pipeline and stage
(e.g., cloning a won Sales deal into an Onboarding pipeline).

```go
func (s *Service) CompleteActivity(ctx context.Context, activityID string) (Activity, error)
```

- **Parâmetros:** `ctx context.Context`, `activityID string`
- **Retornos:** `Activity`, `error`

CompleteActivity marks a commercial activity as completed and records a TimelineEvent.

```go
func (s *Service) CreateActivity(ctx context.Context, a Activity) (Activity, error)
```

- **Parâmetros:** `ctx context.Context`, `a Activity`
- **Retornos:** `Activity`, `error`

CreateActivity schedules a new commercial activity.

```go
func (s *Service) CreateCompany(ctx context.Context, c Company) (Company, error)
```

- **Parâmetros:** `ctx context.Context`, `c Company`
- **Retornos:** `Company`, `error`

CreateCompany creates a new company for the active tenant.

```go
func (s *Service) CreateDeal(ctx context.Context, d Deal) (Deal, error)
```

- **Parâmetros:** `ctx context.Context`, `d Deal`
- **Retornos:** `Deal`, `error`

CreateDeal creates a new commercial deal in a pipeline stage.

```go
func (s *Service) CreatePipeline(ctx context.Context, p Pipeline) (Pipeline, error)
```

- **Parâmetros:** `ctx context.Context`, `p Pipeline`
- **Retornos:** `Pipeline`, `error`

CreatePipeline creates a commercial pipeline for the active tenant.

```go
func (s *Service) CreateProposal(ctx context.Context, p Proposal) (Proposal, error)
```

- **Parâmetros:** `ctx context.Context`, `p Proposal`
- **Retornos:** `Proposal`, `error`

CreateProposal creates a new commercial proposal for a deal, assigning a
sequential PROP-AAAA-00001 number and calculating all totals in int64 cents.

```go
func (s *Service) GetCompany(ctx context.Context, id string) (Company, error)
```

- **Parâmetros:** `ctx context.Context`, `id string`
- **Retornos:** `Company`, `error`

GetCompany retrieves a company by ID for the active tenant.

```go
func (s *Service) GetDeal(ctx context.Context, id string) (Deal, error)
```

- **Parâmetros:** `ctx context.Context`, `id string`
- **Retornos:** `Deal`, `error`

GetDeal retrieves a deal by ID for the active tenant.

```go
func (s *Service) GetForecast(ctx context.Context, pipelineID string) (ForecastSummary, error)
```

- **Parâmetros:** `ctx context.Context`, `pipelineID string`
- **Retornos:** `ForecastSummary`, `error`

GetForecast computes sales forecast metrics in int64 cents for a pipeline.

```go
func (s *Service) GetPipelineAnalytics(ctx context.Context, pipelineID string) (PipelineAnalytics, error)
```

- **Parâmetros:** `ctx context.Context`, `pipelineID string`
- **Retornos:** `PipelineAnalytics`, `error`

GetPipelineAnalytics computes stage-by-stage and owner-by-owner metrics for a pipeline.

```go
func (s *Service) GetTimeline(ctx context.Context, filter TimelineFilter) ([]TimelineEvent, error)
```

- **Parâmetros:** `ctx context.Context`, `filter TimelineFilter`
- **Retornos:** `[]TimelineEvent`, `error`

GetTimeline returns timeline events for the active tenant.
It supports unified 360-degree views by ContactID, CompanyID, or DealID
(aggregating linked deals, contacts, and chat ConversationIDs), as well as
filtering by SubjectType/SubjectID, Kind, Channel, ConversationID, and period.

```go
func (s *Service) LinkContact(ctx context.Context, companyID, contactID string) (Company, error)
```

- **Parâmetros:** `ctx context.Context`, `companyID string`, `contactID string`
- **Retornos:** `Company`, `error`

LinkContact associates a contactID with a company without duplicates.

```go
func (s *Service) LinkConversation(ctx context.Context, dealID, conversationID string) (Deal, error)
```

- **Parâmetros:** `ctx context.Context`, `dealID string`, `conversationID string`
- **Retornos:** `Deal`, `error`

LinkConversation links a chat ConversationID to a deal without duplicates.

```go
func (s *Service) ListActivities(ctx context.Context, filter ActivityFilter) ([]Activity, error)
```

- **Parâmetros:** `ctx context.Context`, `filter ActivityFilter`
- **Retornos:** `[]Activity`, `error`

ListActivities lists commercial activities for the active tenant matching filter.

```go
func (s *Service) ListCompanies(ctx context.Context, filter CompanyFilter) ([]Company, error)
```

- **Parâmetros:** `ctx context.Context`, `filter CompanyFilter`
- **Retornos:** `[]Company`, `error`

ListCompanies lists companies for the active tenant matching filter.

```go
func (s *Service) ListDeals(ctx context.Context, filter DealFilter) ([]Deal, error)
```

- **Parâmetros:** `ctx context.Context`, `filter DealFilter`
- **Retornos:** `[]Deal`, `error`

ListDeals lists deals for the active tenant matching filter.

```go
func (s *Service) ListPipelines(ctx context.Context) ([]Pipeline, error)
```

- **Parâmetros:** `ctx context.Context`
- **Retornos:** `[]Pipeline`, `error`

ListPipelines lists all pipelines (with their ordered stages) for the active tenant.

```go
func (s *Service) ListProposals(ctx context.Context, dealID string) ([]Proposal, error)
```

- **Parâmetros:** `ctx context.Context`, `dealID string`
- **Retornos:** `[]Proposal`, `error`

ListProposals lists proposals for the active tenant (optionally filtered by dealID).

```go
func (s *Service) ListRottenDeals(ctx context.Context, pipelineID string) ([]Deal, error)
```

- **Parâmetros:** `ctx context.Context`, `pipelineID string`
- **Retornos:** `[]Deal`, `error`

ListRottenDeals returns open deals in pipelineID that have remained in their
current stage for at least stage.RottenDays days.

```go
func (s *Service) ListStageTransitions(ctx context.Context, dealID string) ([]StageTransition, error)
```

- **Parâmetros:** `ctx context.Context`, `dealID string`
- **Retornos:** `[]StageTransition`, `error`

ListStageTransitions returns the transition history for a deal.

```go
func (s *Service) MarkLost(ctx context.Context, dealID, reason string) (Deal, error)
```

- **Parâmetros:** `ctx context.Context`, `dealID string`, `reason string`
- **Retornos:** `Deal`, `error`

MarkLost marks a deal as lost with an optional reason. If the pipeline has a
StageLost stage, the deal is moved into it automatically.

```go
func (s *Service) MarkWon(ctx context.Context, dealID string) (Deal, error)
```

- **Parâmetros:** `ctx context.Context`, `dealID string`
- **Retornos:** `Deal`, `error`

MarkWon marks a deal as won. If the pipeline has a StageWon stage, the deal is
moved into it automatically and a StageTransition is recorded.

```go
func (s *Service) MoveStage(ctx context.Context, dealID, toStageID string) (Deal, StageTransition, error)
```

- **Parâmetros:** `ctx context.Context`, `dealID string`, `toStageID string`
- **Retornos:** `Deal`, `StageTransition`, `error`

MoveStage moves a deal to another stage within the same pipeline, recording a
StageTransition with DurationInPreviousStage and a TimelineEvent.

```go
func (s *Service) MoveToPipeline(ctx context.Context, dealID, toPipelineID, toStageID string) (Deal, StageTransition, error)
```

- **Parâmetros:** `ctx context.Context`, `dealID string`, `toPipelineID string`, `toStageID string`
- **Retornos:** `Deal`, `StageTransition`, `error`

MoveToPipeline moves an existing deal to a different pipeline and stage,
recording a StageTransition and a TimelineEvent.

```go
func (s *Service) RecordEvent(ctx context.Context, e TimelineEvent) (TimelineEvent, error)
```

- **Parâmetros:** `ctx context.Context`, `e TimelineEvent`
- **Retornos:** `TimelineEvent`, `error`

RecordEvent records any custom event into the 360-degree CRM timeline.

```go
func (s *Service) RecordProposalView(ctx context.Context, proposalID string) (Proposal, error)
```

- **Parâmetros:** `ctx context.Context`, `proposalID string`
- **Retornos:** `Proposal`, `error`

RecordProposalView records that a prospect viewed the proposal.

```go
func (s *Service) RejectProposal(ctx context.Context, proposalID, reason string) (Proposal, error)
```

- **Parâmetros:** `ctx context.Context`, `proposalID string`, `reason string`
- **Retornos:** `Proposal`, `error`

RejectProposal marks a proposal as rejected with an optional reason.

```go
func (s *Service) SendProposal(ctx context.Context, proposalID string) (Proposal, error)
```

- **Parâmetros:** `ctx context.Context`, `proposalID string`
- **Retornos:** `Proposal`, `error`

SendProposal marks a draft proposal as sent.

```go
func (s *Service) UpdateCompany(ctx context.Context, c Company) (Company, error)
```

- **Parâmetros:** `ctx context.Context`, `c Company`
- **Retornos:** `Company`, `error`

UpdateCompany updates an existing company for the active tenant.

```go
func (s *Service) UpdateDeal(ctx context.Context, d Deal) (Deal, error)
```

- **Parâmetros:** `ctx context.Context`, `d Deal`
- **Retornos:** `Deal`, `error`

UpdateDeal updates mutable fields of an existing deal.

#### `type Stage` (struct)

```go
type Stage struct {
	ID          string    `json:"id"`
	TenantID    string    `json:"tenant_id"`
	PipelineID  string    `json:"pipeline_id"`
	Name        string    `json:"name"`
	Probability int       `json:"probability"` // 0..100
	Kind        StageKind `json:"kind"`
	RottenDays  int       `json:"rotten_days"`
	Position    int       `json:"position"`
	CreatedAt   time.Time `json:"created_at"`
}
```

Stage represents a single step inside a Pipeline.

**Campos:**

- `ID` (`string`) — tag ``json:"id"``
- `TenantID` (`string`) — tag ``json:"tenant_id"``
- `PipelineID` (`string`) — tag ``json:"pipeline_id"``
- `Name` (`string`) — tag ``json:"name"``
- `Probability` (`int`) — tag ``json:"probability"``: 0..100
- `Kind` (`StageKind`) — tag ``json:"kind"``
- `RottenDays` (`int`) — tag ``json:"rotten_days"``
- `Position` (`int`) — tag ``json:"position"``
- `CreatedAt` (`time.Time`) — tag ``json:"created_at"``

#### `type StageAnalytics` (struct)

```go
type StageAnalytics struct {
	StageID       string `json:"stage_id"`
	StageName     string `json:"stage_name"`
	DealCount     int    `json:"deal_count"`
	TotalCents    int64  `json:"total_cents"`
	WeightedCents int64  `json:"weighted_cents"`
	RottenCount   int    `json:"rotten_count"`
}
```

StageAnalytics summarizes deals inside a single stage.

**Campos:**

- `StageID` (`string`) — tag ``json:"stage_id"``
- `StageName` (`string`) — tag ``json:"stage_name"``
- `DealCount` (`int`) — tag ``json:"deal_count"``
- `TotalCents` (`int64`) — tag ``json:"total_cents"``
- `WeightedCents` (`int64`) — tag ``json:"weighted_cents"``
- `RottenCount` (`int`) — tag ``json:"rotten_count"``

#### `type StageKind` (named)

```go
type StageKind string
```

StageKind classifies a pipeline stage as open, won, or lost.

#### `type StageTransition` (struct)

```go
type StageTransition struct {
	ID                      string        `json:"id"`
	TenantID                string        `json:"tenant_id"`
	DealID                  string        `json:"deal_id"`
	FromPipelineID          string        `json:"from_pipeline_id"`
	FromStageID             string        `json:"from_stage_id"`
	ToPipelineID            string        `json:"to_pipeline_id"`
	ToStageID               string        `json:"to_stage_id"`
	ActorID                 string        `json:"actor_id,omitempty"`
	DurationInPreviousStage time.Duration `json:"duration_in_previous_stage"`
	OccurredAt              time.Time     `json:"occurred_at"`
}
```

StageTransition records a historical movement of a deal between stages or pipelines.

**Campos:**

- `ID` (`string`) — tag ``json:"id"``
- `TenantID` (`string`) — tag ``json:"tenant_id"``
- `DealID` (`string`) — tag ``json:"deal_id"``
- `FromPipelineID` (`string`) — tag ``json:"from_pipeline_id"``
- `FromStageID` (`string`) — tag ``json:"from_stage_id"``
- `ToPipelineID` (`string`) — tag ``json:"to_pipeline_id"``
- `ToStageID` (`string`) — tag ``json:"to_stage_id"``
- `ActorID` (`string`) — tag ``json:"actor_id,omitempty"``
- `DurationInPreviousStage` (`time.Duration`) — tag ``json:"duration_in_previous_stage"``
- `OccurredAt` (`time.Time`) — tag ``json:"occurred_at"``

#### `type Store` (interface)

```go
type Store interface {
	// Companies
	SaveCompany(ctx context.Context, c Company) error
	GetCompany(ctx context.Context, tenantID, id string) (Company, error)
	ListCompanies(ctx context.Context, tenantID string, filter CompanyFilter) ([]Company, error)

	// Pipelines & Stages
	SavePipeline(ctx context.Context, p Pipeline) error
	GetPipeline(ctx context.Context, tenantID, id string) (Pipeline, error)
	ListPipelines(ctx context.Context, tenantID string) ([]Pipeline, error)
	SaveStage(ctx context.Context, s Stage) error
	GetStage(ctx context.Context, tenantID, id string) (Stage, error)
	ListStages(ctx context.Context, tenantID, pipelineID string) ([]Stage, error)

	// Deals & Transitions
	SaveDeal(ctx context.Context, d Deal) error
	GetDeal(ctx context.Context, tenantID, id string) (Deal, error)
	ListDeals(ctx context.Context, tenantID string, filter DealFilter) ([]Deal, error)
	SaveStageTransition(ctx context.Context, tr StageTransition) error
	ListStageTransitions(ctx context.Context, tenantID, dealID string) ([]StageTransition, error)

	// Proposals
	NextProposalNumber(ctx context.Context, tenantID string, year int) (string, error)
	SaveProposal(ctx context.Context, p Proposal) error
	GetProposal(ctx context.Context, tenantID, id string) (Proposal, error)
	ListProposals(ctx context.Context, tenantID, dealID string) ([]Proposal, error)

	// Activities
	SaveActivity(ctx context.Context, a Activity) error
	GetActivity(ctx context.Context, tenantID, id string) (Activity, error)
	ListActivities(ctx context.Context, tenantID string, filter ActivityFilter) ([]Activity, error)

	// Timeline
	SaveTimelineEvent(ctx context.Context, e TimelineEvent) error
	ListTimelineEvents(ctx context.Context, tenantID string, filter TimelineFilter) ([]TimelineEvent, error)
}
```

Store defines the persistence contract for the CRM module.
All operations are strictly scoped by tenantID.

**Métodos da interface:**

- `SaveCompany` (`func(ctx context.Context, c Company) error`): Companies
- `GetCompany` (`func(ctx context.Context, tenantID, id string) (Company, error)`)
- `ListCompanies` (`func(ctx context.Context, tenantID string, filter CompanyFilter) ([]Company, error)`)
- `SavePipeline` (`func(ctx context.Context, p Pipeline) error`): Pipelines & Stages
- `GetPipeline` (`func(ctx context.Context, tenantID, id string) (Pipeline, error)`)
- `ListPipelines` (`func(ctx context.Context, tenantID string) ([]Pipeline, error)`)
- `SaveStage` (`func(ctx context.Context, s Stage) error`)
- `GetStage` (`func(ctx context.Context, tenantID, id string) (Stage, error)`)
- `ListStages` (`func(ctx context.Context, tenantID, pipelineID string) ([]Stage, error)`)
- `SaveDeal` (`func(ctx context.Context, d Deal) error`): Deals & Transitions
- `GetDeal` (`func(ctx context.Context, tenantID, id string) (Deal, error)`)
- `ListDeals` (`func(ctx context.Context, tenantID string, filter DealFilter) ([]Deal, error)`)
- `SaveStageTransition` (`func(ctx context.Context, tr StageTransition) error`)
- `ListStageTransitions` (`func(ctx context.Context, tenantID, dealID string) ([]StageTransition, error)`)
- `NextProposalNumber` (`func(ctx context.Context, tenantID string, year int) (string, error)`): Proposals
- `SaveProposal` (`func(ctx context.Context, p Proposal) error`)
- `GetProposal` (`func(ctx context.Context, tenantID, id string) (Proposal, error)`)
- `ListProposals` (`func(ctx context.Context, tenantID, dealID string) ([]Proposal, error)`)
- `SaveActivity` (`func(ctx context.Context, a Activity) error`): Activities
- `GetActivity` (`func(ctx context.Context, tenantID, id string) (Activity, error)`)
- `ListActivities` (`func(ctx context.Context, tenantID string, filter ActivityFilter) ([]Activity, error)`)
- `SaveTimelineEvent` (`func(ctx context.Context, e TimelineEvent) error`): Timeline
- `ListTimelineEvents` (`func(ctx context.Context, tenantID string, filter TimelineFilter) ([]TimelineEvent, error)`)

#### `type SubjectType` (named)

```go
type SubjectType string
```

SubjectType identifies the entity type attached to a timeline event.

#### `type TimelineEvent` (struct)

```go
type TimelineEvent struct {
	ID             string         `json:"id"`
	TenantID       string         `json:"tenant_id"`
	SubjectType    SubjectType    `json:"subject_type"`
	SubjectID      string         `json:"subject_id"`
	ConversationID string         `json:"conversation_id,omitempty"`
	Kind           string         `json:"kind"`
	Channel        string         `json:"channel,omitempty"`
	Title          string         `json:"title"`
	Body           string         `json:"body,omitempty"`
	ActorID        string         `json:"actor_id,omitempty"`
	Metadata       map[string]any `json:"metadata,omitempty"`
	OccurredAt     time.Time      `json:"occurred_at"`
}
```

TimelineEvent represents an entry in the customizable 360-degree CRM timeline.

**Campos:**

- `ID` (`string`) — tag ``json:"id"``
- `TenantID` (`string`) — tag ``json:"tenant_id"``
- `SubjectType` (`SubjectType`) — tag ``json:"subject_type"``
- `SubjectID` (`string`) — tag ``json:"subject_id"``
- `ConversationID` (`string`) — tag ``json:"conversation_id,omitempty"``
- `Kind` (`string`) — tag ``json:"kind"``
- `Channel` (`string`) — tag ``json:"channel,omitempty"``
- `Title` (`string`) — tag ``json:"title"``
- `Body` (`string`) — tag ``json:"body,omitempty"``
- `ActorID` (`string`) — tag ``json:"actor_id,omitempty"``
- `Metadata` (`map[string]any`) — tag ``json:"metadata,omitempty"``
- `OccurredAt` (`time.Time`) — tag ``json:"occurred_at"``

**Métodos:**

```go
func (e TimelineEvent) Clone() TimelineEvent
```

- **Retornos:** `TimelineEvent`

Clone returns a deep copy of TimelineEvent.

#### `type TimelineFilter` (struct)

```go
type TimelineFilter struct {
	SubjectType    SubjectType
	SubjectID      string
	ContactID      string
	CompanyID      string
	DealID         string
	Kind           string
	Channel        string
	ConversationID string
	From           *time.Time
	To             *time.Time
	Limit          int
}
```

TimelineFilter filters timeline events in GetTimeline.
It supports unified 360 views by ContactID, CompanyID, or DealID, as well as
filtering by SubjectType/SubjectID, Kind, Channel, ConversationID, and time range.

**Campos:**

- `SubjectType` (`SubjectType`)
- `SubjectID` (`string`)
- `ContactID` (`string`)
- `CompanyID` (`string`)
- `DealID` (`string`)
- `Kind` (`string`)
- `Channel` (`string`)
- `ConversationID` (`string`)
- `From` (`*time.Time`)
- `To` (`*time.Time`)
- `Limit` (`int`)

