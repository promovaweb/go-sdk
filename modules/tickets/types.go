package tickets

import (
	"context"
	"errors"
	"slices"
	"time"
)

// Sentinel errors returned by the tickets package.
var (
	ErrNotFound        = errors.New("tickets: not found")
	ErrInvalidInput    = errors.New("tickets: invalid input")
	ErrInvalidStatus   = errors.New("tickets: invalid status")
	ErrInvalidPriority = errors.New("tickets: invalid priority")
	ErrInvalidCSAT     = errors.New("tickets: csat rating must be between 1 and 5")
	ErrNilDB           = errors.New("tickets: nil sql.DB")
)

// Priority represents the urgency level of a ticket.
type Priority string

const (
	PriorityLow    Priority = "low"
	PriorityNormal Priority = "normal"
	PriorityHigh   Priority = "high"
	PriorityUrgent Priority = "urgent"
)

// Valid reports whether p is a recognized Priority.
func (p Priority) Valid() bool {
	switch p {
	case PriorityLow, PriorityNormal, PriorityHigh, PriorityUrgent:
		return true
	default:
		return false
	}
}

// Status represents the lifecycle state of a ticket.
type Status string

const (
	StatusOpen            Status = "open"
	StatusInProgress      Status = "in_progress"
	StatusWaitingCustomer Status = "waiting_customer"
	StatusWaitingInternal Status = "waiting_internal"
	StatusResolved        Status = "resolved"
	StatusClosed          Status = "closed"
	StatusReopened        Status = "reopened"
)

// Valid reports whether s is a recognized Status.
func (s Status) Valid() bool {
	switch s {
	case StatusOpen, StatusInProgress, StatusWaitingCustomer,
		StatusWaitingInternal, StatusResolved, StatusClosed, StatusReopened:
		return true
	default:
		return false
	}
}

// IsTerminal reports whether s is a resolved or closed status.
func (s Status) IsTerminal() bool {
	return s == StatusResolved || s == StatusClosed
}

// SLAState represents the current SLA compliance state of a ticket.
type SLAState string

const (
	SLAOnTrack  SLAState = "on_track"
	SLAWarning  SLAState = "warning"
	SLABreached SLAState = "breached"
)

// AssigneeKind identifies whether an assignee or author is a human or an AI agent.
type AssigneeKind string

const (
	AssigneeHuman   AssigneeKind = "human"
	AssigneeAIAgent AssigneeKind = "ai_agent"
)

// DefaultWarningThresholdPercent is the default percentage of elapsed SLA time
// at which a ticket transitions to SLAWarning.
const DefaultWarningThresholdPercent = 80

// SLAPolicy defines first-response and resolution targets for a ticket.
type SLAPolicy struct {
	FirstResponseMinutes    int `json:"first_response_minutes"`
	ResolutionMinutes       int `json:"resolution_minutes"`
	WarningThresholdPercent int `json:"warning_threshold_percent"`
}

// normalizedWarningPercent returns the effective warning threshold percentage.
func (p SLAPolicy) normalizedWarningPercent() int {
	if p.WarningThresholdPercent <= 0 || p.WarningThresholdPercent >= 100 {
		return DefaultWarningThresholdPercent
	}
	return p.WarningThresholdPercent
}

// SLAResolverFunc dynamically resolves an SLAPolicy for a requester, account,
// and priority (for example, by querying modules/billing plan entitlements).
type SLAResolverFunc func(ctx context.Context, requesterID, accountID string, priority Priority) (SLAPolicy, error)

// AIResponderFunc optionally generates an automated reply or internal draft
// when a ticket is created.
type AIResponderFunc func(ctx context.Context, t Ticket) (reply string, asInternalDraft bool, confidence float64, err error)

// Attachment represents a file attached to a ticket or message.
type Attachment struct {
	ID         string `json:"id"`
	Filename   string `json:"filename"`
	MIMEType   string `json:"mime_type,omitempty"`
	SizeBytes  int64  `json:"size_bytes,omitempty"`
	URL        string `json:"url,omitempty"`
	StorageKey string `json:"storage_key,omitempty"`
}

// TicketMessage represents a public reply or an internal note in a ticket thread.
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

// IsPublic reports whether the message is visible to the customer.
func (m TicketMessage) IsPublic() bool {
	return !m.InternalNote
}

// Clone returns a defensive copy of the message.
func (m TicketMessage) Clone() TicketMessage {
	cp := m
	cp.Attachments = slices.Clone(m.Attachments)
	return cp
}

// InternalMetadata holds internal triage and post-mortem fields that are NEVER
// exposed in PublicView.
type InternalMetadata struct {
	Urgency   string `json:"urgency,omitempty"`
	Impact    string `json:"impact,omitempty"`
	Severity  string `json:"severity,omitempty"`
	RootCause string `json:"root_cause,omitempty"`
}

// Ticket represents a support ticket within a tenant.
type Ticket struct {
	ID                      string           `json:"id"`
	TenantID                string           `json:"tenant_id"`
	Number                  string           `json:"number"`
	Subject                 string           `json:"subject"`
	Description             string           `json:"description,omitempty"`
	Category                string           `json:"category,omitempty"`
	Queue                   string           `json:"queue,omitempty"`
	Priority                Priority         `json:"priority"`
	Status                  Status           `json:"status"`
	RequesterID             string           `json:"requester_id"`
	AccountID               string           `json:"account_id,omitempty"`
	AssigneeID              string           `json:"assignee_id,omitempty"`
	AssigneeKind            AssigneeKind     `json:"assignee_kind,omitempty"`
	Tags                    []string         `json:"tags,omitempty"`
	Attachments             []Attachment     `json:"attachments,omitempty"`
	InternalMetadata        InternalMetadata `json:"internal_metadata,omitempty"`
	FirstResponseDueAt      *time.Time       `json:"first_response_due_at,omitempty"`
	ResolutionDueAt         *time.Time       `json:"resolution_due_at,omitempty"`
	FirstRespondedAt        *time.Time       `json:"first_responded_at,omitempty"`
	ResolvedAt              *time.Time       `json:"resolved_at,omitempty"`
	SLAPausedAt             *time.Time       `json:"sla_paused_at,omitempty"`
	SLAPausedDuration       time.Duration    `json:"sla_paused_duration,omitempty"`
	SLAWarningThreshold     int              `json:"sla_warning_threshold,omitempty"`
	SLAState                SLAState         `json:"sla_state"`
	Escalated               bool             `json:"escalated"`
	InteractionCount        int              `json:"interaction_count"`
	ReopenCount             int              `json:"reopen_count"`
	CSATRating              int              `json:"csat_rating,omitempty"`
	CSATComment             string           `json:"csat_comment,omitempty"`
	CreatedAt               time.Time        `json:"created_at"`
	UpdatedAt               time.Time        `json:"updated_at"`
}

// Clone returns a defensive copy of the ticket.
func (t Ticket) Clone() Ticket {
	cp := t
	cp.Tags = slices.Clone(t.Tags)
	cp.Attachments = slices.Clone(t.Attachments)
	cp.FirstResponseDueAt = cloneTimePtr(t.FirstResponseDueAt)
	cp.ResolutionDueAt = cloneTimePtr(t.ResolutionDueAt)
	cp.FirstRespondedAt = cloneTimePtr(t.FirstRespondedAt)
	cp.ResolvedAt = cloneTimePtr(t.ResolvedAt)
	cp.SLAPausedAt = cloneTimePtr(t.SLAPausedAt)
	return cp
}

// PublicTicket is the customer-safe projection of a Ticket.
// It deliberately omits InternalMetadata.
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

// PublicView returns a customer-safe projection of t without InternalMetadata.
func (t Ticket) PublicView() PublicTicket {
	return PublicTicket{
		ID:                 t.ID,
		TenantID:           t.TenantID,
		Number:             t.Number,
		Subject:            t.Subject,
		Description:        t.Description,
		Category:           t.Category,
		Queue:              t.Queue,
		Priority:           t.Priority,
		Status:             t.Status,
		RequesterID:        t.RequesterID,
		AccountID:          t.AccountID,
		AssigneeID:         t.AssigneeID,
		AssigneeKind:       t.AssigneeKind,
		Tags:               slices.Clone(t.Tags),
		Attachments:        slices.Clone(t.Attachments),
		FirstResponseDueAt: cloneTimePtr(t.FirstResponseDueAt),
		ResolutionDueAt:    cloneTimePtr(t.ResolutionDueAt),
		FirstRespondedAt:   cloneTimePtr(t.FirstRespondedAt),
		ResolvedAt:         cloneTimePtr(t.ResolvedAt),
		SLAState:           t.SLAState,
		InteractionCount:   t.InteractionCount,
		ReopenCount:        t.ReopenCount,
		CSATRating:         t.CSATRating,
		CSATComment:        t.CSATComment,
		CreatedAt:          t.CreatedAt,
		UpdatedAt:          t.UpdatedAt,
	}
}

// PublicTicketView combines a customer-safe PublicTicket with only public messages.
type PublicTicketView struct {
	Ticket   PublicTicket    `json:"ticket"`
	Messages []TicketMessage `json:"messages,omitempty"`
}

// CreateInput holds parameters for creating a new ticket.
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

// ReplyInput holds parameters for adding a public reply to a ticket.
type ReplyInput struct {
	Body        string
	AuthorID    string
	AuthorKind  AssigneeKind
	Attachments []Attachment
}

// NoteInput holds parameters for adding an internal note to a ticket.
type NoteInput struct {
	Body        string
	AuthorID    string
	AuthorKind  AssigneeKind
	Attachments []Attachment
}

// Filter narrows results returned by Service.List and Store.ListTickets.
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

// TicketMetrics summarizes operational helpdesk metrics for a time window.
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

func cloneTimePtr(t *time.Time) *time.Time {
	if t == nil {
		return nil
	}
	cp := *t
	return &cp
}
