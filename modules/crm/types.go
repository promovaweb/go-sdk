package crm

import (
	"errors"
	"maps"
	"slices"
	"time"
)

var (
	// ErrNotFound indicates that the requested entity does not exist for the active tenant.
	ErrNotFound = errors.New("crm: not found")
	// ErrInvalidInput indicates that required fields are missing or invalid.
	ErrInvalidInput = errors.New("crm: invalid input")
	// ErrInvalidState indicates that the requested state transition is not permitted.
	ErrInvalidState = errors.New("crm: invalid state transition")
	// ErrNilDB indicates that a nil *sql.DB was passed to NewSQLStore.
	ErrNilDB = errors.New("crm: sql db must not be nil")
)

// Event topics emitted by the CRM service on the event bus.
const (
	TopicCompanyCreated    = "crm.company.created"
	TopicCompanyUpdated    = "crm.company.updated"
	TopicPipelineCreated   = "crm.pipeline.created"
	TopicStageAdded        = "crm.stage.added"
	TopicDealCreated       = "crm.deal.created"
	TopicDealUpdated       = "crm.deal.updated"
	TopicDealStageMoved    = "crm.deal.stage_moved"
	TopicDealPipelineMoved = "crm.deal.pipeline_moved"
	TopicDealCloned        = "crm.deal.cloned"
	TopicDealWon           = "crm.deal.won"
	TopicDealLost          = "crm.deal.lost"
	TopicProposalCreated   = "crm.proposal.created"
	TopicProposalSent      = "crm.proposal.sent"
	TopicProposalViewed    = "crm.proposal.viewed"
	TopicProposalAccepted  = "crm.proposal.accepted"
	TopicProposalRejected  = "crm.proposal.rejected"
	TopicActivityCreated   = "crm.activity.created"
	TopicActivityCompleted = "crm.activity.completed"
	TopicTimelineRecorded  = "crm.timeline.recorded"
)

// StageKind classifies a pipeline stage as open, won, or lost.
type StageKind string

const (
	StageOpen StageKind = "open"
	StageWon  StageKind = "won"
	StageLost StageKind = "lost"
)

// DealPriority represents the commercial priority of a deal.
type DealPriority string

const (
	PriorityLow    DealPriority = "low"
	PriorityMedium DealPriority = "medium"
	PriorityHigh   DealPriority = "high"
	PriorityUrgent DealPriority = "urgent"
)

// ProposalStatus represents the lifecycle state of a commercial proposal.
type ProposalStatus string

const (
	ProposalDraft    ProposalStatus = "draft"
	ProposalSent     ProposalStatus = "sent"
	ProposalViewed   ProposalStatus = "viewed"
	ProposalAccepted ProposalStatus = "accepted"
	ProposalRejected ProposalStatus = "rejected"
	ProposalExpired  ProposalStatus = "expired"
)

// ActivityKind classifies a commercial activity.
type ActivityKind string

const (
	ActivityCall     ActivityKind = "call"
	ActivityMeeting  ActivityKind = "meeting"
	ActivityEmail    ActivityKind = "email"
	ActivityWhatsApp ActivityKind = "whatsapp"
	ActivityTask     ActivityKind = "task"
)

// SubjectType identifies the entity type attached to a timeline event.
type SubjectType string

const (
	SubjectContact SubjectType = "contact"
	SubjectCompany SubjectType = "company"
	SubjectDeal    SubjectType = "deal"
)

// Company represents an organization or account in the CRM.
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

// Clone returns a deep copy of Company.
func (c Company) Clone() Company {
	cp := c
	cp.ContactIDs = slices.Clone(c.ContactIDs)
	cp.CustomFields = cloneAnyMap(c.CustomFields)
	return cp
}

// Pipeline represents a commercial funnel (e.g., Sales, Onboarding, Expansion).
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

// Clone returns a deep copy of Pipeline.
func (p Pipeline) Clone() Pipeline {
	cp := p
	if p.Stages != nil {
		cp.Stages = make([]Stage, len(p.Stages))
		copy(cp.Stages, p.Stages)
	}
	return cp
}

// Stage represents a single step inside a Pipeline.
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

// Deal represents a commercial opportunity tracked across pipelines and stages.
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

// Clone returns a deep copy of Deal.
func (d Deal) Clone() Deal {
	cp := d
	cp.AssigneeIDs = slices.Clone(d.AssigneeIDs)
	cp.ConversationIDs = slices.Clone(d.ConversationIDs)
	cp.Tags = slices.Clone(d.Tags)
	cp.CustomFields = cloneAnyMap(d.CustomFields)
	if d.ExpectedCloseDate != nil {
		t := *d.ExpectedCloseDate
		cp.ExpectedCloseDate = &t
	}
	if d.WonAt != nil {
		t := *d.WonAt
		cp.WonAt = &t
	}
	if d.LostAt != nil {
		t := *d.LostAt
		cp.LostAt = &t
	}
	return cp
}

// StageTransition records a historical movement of a deal between stages or pipelines.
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

// ProposalItem represents a line item inside a commercial proposal.
type ProposalItem struct {
	Description    string `json:"description"`
	Quantity       int64  `json:"quantity"`
	UnitPriceCents int64  `json:"unit_price_cents"`
	DiscountCents  int64  `json:"discount_cents"`
	TotalCents     int64  `json:"total_cents"`
}

// Proposal represents a commercial quote/proposal linked to a Deal.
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

// Clone returns a deep copy of Proposal.
func (p Proposal) Clone() Proposal {
	cp := p
	cp.Items = slices.Clone(p.Items)
	if p.ValidUntil != nil {
		t := *p.ValidUntil
		cp.ValidUntil = &t
	}
	if p.ViewedAt != nil {
		t := *p.ViewedAt
		cp.ViewedAt = &t
	}
	if p.AcceptedAt != nil {
		t := *p.AcceptedAt
		cp.AcceptedAt = &t
	}
	return cp
}

// Activity represents a scheduled or completed commercial activity.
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

// Clone returns a deep copy of Activity.
func (a Activity) Clone() Activity {
	cp := a
	if a.DueAt != nil {
		t := *a.DueAt
		cp.DueAt = &t
	}
	if a.CompletedAt != nil {
		t := *a.CompletedAt
		cp.CompletedAt = &t
	}
	return cp
}

// TimelineEvent represents an entry in the customizable 360-degree CRM timeline.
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

// Clone returns a deep copy of TimelineEvent.
func (e TimelineEvent) Clone() TimelineEvent {
	cp := e
	cp.Metadata = cloneAnyMap(e.Metadata)
	return cp
}

// ForecastSummary summarizes commercial pipeline revenue in int64 cents.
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

// StageAnalytics summarizes deals inside a single stage.
type StageAnalytics struct {
	StageID       string `json:"stage_id"`
	StageName     string `json:"stage_name"`
	DealCount     int    `json:"deal_count"`
	TotalCents    int64  `json:"total_cents"`
	WeightedCents int64  `json:"weighted_cents"`
	RottenCount   int    `json:"rotten_count"`
}

// OwnerAnalytics summarizes deals grouped by owner.
type OwnerAnalytics struct {
	OwnerID    string `json:"owner_id"`
	OpenCount  int    `json:"open_count"`
	OpenCents  int64  `json:"open_cents"`
	WonCount   int    `json:"won_count"`
	WonCents   int64  `json:"won_cents"`
	LostCount  int    `json:"lost_count"`
	LostCents  int64  `json:"lost_cents"`
}

// PipelineAnalytics provides stage-by-stage and owner-by-owner metrics for a pipeline.
type PipelineAnalytics struct {
	PipelineID       string           `json:"pipeline_id"`
	ByStage          []StageAnalytics `json:"by_stage"`
	ByOwner          []OwnerAnalytics `json:"by_owner"`
	RottenDealsCount int              `json:"rotten_deals_count"`
}

// CompanyFilter filters companies in ListCompanies.
type CompanyFilter struct {
	OwnerID  string
	Industry string
	Query    string
	Limit    int
}

// DealFilter filters deals in ListDeals.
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

// ActivityFilter filters activities in ListActivities.
type ActivityFilter struct {
	DealID       string
	ContactID    string
	CompanyID    string
	AssigneeID   string
	Kind         ActivityKind
	OnlyPending  bool
	Limit        int
}

// TimelineFilter filters timeline events in GetTimeline.
// It supports unified 360 views by ContactID, CompanyID, or DealID, as well as
// filtering by SubjectType/SubjectID, Kind, Channel, ConversationID, and time range.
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

func cloneAnyMap(src map[string]any) map[string]any {
	if src == nil {
		return nil
	}
	return maps.Clone(src)
}
