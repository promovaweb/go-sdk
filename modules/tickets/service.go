package tickets

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/promovaweb/go-sdk/core/identity"
	"github.com/promovaweb/go-sdk/core/tenant"
	"github.com/promovaweb/go-sdk/runtime/events"
)

// Event topics published by Service when an events.Bus is configured.
const (
	TopicTicketCreated        = "ticket.created"
	TopicTicketReplied        = "ticket.replied"
	TopicTicketNoteAdded      = "ticket.note.added"
	TopicTicketAssigned       = "ticket.assigned"
	TopicTicketStatusChanged  = "ticket.status.changed"
	TopicTicketEscalated      = "ticket.escalated"
	TopicTicketSLAWarning     = "ticket.sla.warning"
	TopicTicketSLABreached    = "ticket.sla.breached"
	TopicTicketCSATRequested  = "ticket.csat.requested"
	TopicTicketCSATSubmitted  = "ticket.csat.submitted"
)

// Option configures a Service instance.
type Option func(*Service)

// WithEventBus attaches an events.Bus to publish domain events.
func WithEventBus(bus *events.Bus) Option {
	return func(s *Service) {
		s.bus = bus
	}
}

// WithSLAResolver configures a dynamic SLA policy resolver (e.g., per billing plan).
func WithSLAResolver(fn SLAResolverFunc) Option {
	return func(s *Service) {
		s.slaResolver = fn
	}
}

// WithAIResponder configures an optional AI responder invoked on ticket creation.
func WithAIResponder(fn AIResponderFunc) Option {
	return func(s *Service) {
		s.aiResponder = fn
	}
}

// WithClock overrides the clock used for timestamps and SLA calculations.
func WithClock(fn func() time.Time) Option {
	return func(s *Service) {
		if fn != nil {
			s.clock = fn
		}
	}
}

// WithIDGenerator overrides the random ID generator used for tickets and messages.
func WithIDGenerator(fn func() string) Option {
	return func(s *Service) {
		if fn != nil {
			s.idGen = fn
		}
	}
}

// Service implements fail-closed, multi-tenant helpdesk ticket workflows.
type Service struct {
	store       Store
	bus         *events.Bus
	slaResolver SLAResolverFunc
	aiResponder AIResponderFunc
	clock       func() time.Time
	idGen       func() string
}

// NewService creates a new tickets Service backed by store.
// If store is nil, a MemoryStore is created automatically.
func NewService(store Store, opts ...Option) *Service {
	if store == nil {
		store = NewMemoryStore()
	}
	s := &Service{
		store: store,
		clock: func() time.Time { return time.Now().UTC() },
		idGen: defaultID,
	}
	for _, opt := range opts {
		if opt != nil {
			opt(s)
		}
	}
	return s
}

// Create opens a new ticket for the tenant in ctx, computes SLA due dates via
// SLAResolver (if configured), and optionally invokes AIResponder.
func (s *Service) Create(ctx context.Context, in CreateInput) (Ticket, error) {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return Ticket{}, err
	}
	subject := strings.TrimSpace(in.Subject)
	if subject == "" {
		return Ticket{}, fmt.Errorf("%w: subject is required", ErrInvalidInput)
	}
	priority := in.Priority
	if priority == "" {
		priority = PriorityNormal
	}
	if !priority.Valid() {
		return Ticket{}, fmt.Errorf("%w: %q", ErrInvalidPriority, priority)
	}

	requesterID := strings.TrimSpace(in.RequesterID)
	if requesterID == "" {
		if actor, ok := identity.FromContext(ctx); ok && actor.IsAuthenticated() {
			requesterID = actor.ID
		}
	}
	if requesterID == "" {
		return Ticket{}, fmt.Errorf("%w: requester_id is required", ErrInvalidInput)
	}

	number, err := s.store.NextNumber(ctx, tenantID)
	if err != nil {
		return Ticket{}, err
	}

	now := s.clock().UTC()
	t := Ticket{
		ID:                  s.idGen(),
		TenantID:            tenantID,
		Number:              number,
		Subject:             subject,
		Description:         in.Description,
		Category:            in.Category,
		Queue:               in.Queue,
		Priority:            priority,
		Status:              StatusOpen,
		RequesterID:         requesterID,
		AccountID:           in.AccountID,
		AssigneeID:          in.AssigneeID,
		AssigneeKind:        in.AssigneeKind,
		Tags:                slices.Clone(in.Tags),
		Attachments:         slices.Clone(in.Attachments),
		InternalMetadata:    in.InternalMetadata,
		SLAWarningThreshold: DefaultWarningThresholdPercent,
		SLAState:            SLAOnTrack,
		CreatedAt:           now,
		UpdatedAt:           now,
	}

	if s.slaResolver != nil {
		policy, err := s.slaResolver(ctx, t.RequesterID, t.AccountID, t.Priority)
		if err != nil {
			return Ticket{}, err
		}
		t.SLAWarningThreshold = policy.normalizedWarningPercent()
		if policy.FirstResponseMinutes > 0 {
			due := now.Add(time.Duration(policy.FirstResponseMinutes) * time.Minute)
			t.FirstResponseDueAt = &due
		}
		if policy.ResolutionMinutes > 0 {
			due := now.Add(time.Duration(policy.ResolutionMinutes) * time.Minute)
			t.ResolutionDueAt = &due
		}
	}

	if err := s.store.CreateTicket(ctx, t); err != nil {
		return Ticket{}, err
	}

	s.publish(ctx, TopicTicketCreated, map[string]any{
		"ticket_id": t.ID,
		"number":    t.Number,
		"priority":  t.Priority,
		"status":    t.Status,
	})

	if s.aiResponder != nil {
		reply, asDraft, confidence, aiErr := s.aiResponder(ctx, t.Clone())
		if aiErr == nil && strings.TrimSpace(reply) != "" {
			if asDraft {
				_, _ = s.AddInternalNote(ctx, t.ID, NoteInput{
					Body:       reply,
					AuthorID:   "ai-responder",
					AuthorKind: AssigneeAIAgent,
				})
			} else {
				_, _ = s.Reply(ctx, t.ID, ReplyInput{
					Body:       reply,
					AuthorID:   "ai-responder",
					AuthorKind: AssigneeAIAgent,
				})
				if updated, getErr := s.store.GetTicket(ctx, tenantID, t.ID); getErr == nil {
					t = updated
				}
			}
			_ = confidence
		}
	}

	return t, nil
}

// Get retrieves a ticket by ID for the tenant in ctx.
func (s *Service) Get(ctx context.Context, id string) (Ticket, error) {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return Ticket{}, err
	}
	if strings.TrimSpace(id) == "" {
		return Ticket{}, fmt.Errorf("%w: id is required", ErrInvalidInput)
	}
	return s.store.GetTicket(ctx, tenantID, id)
}

// ListMessages returns all messages (public and internal notes) for a ticket.
func (s *Service) ListMessages(ctx context.Context, ticketID string) ([]TicketMessage, error) {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return nil, err
	}
	if _, err := s.store.GetTicket(ctx, tenantID, ticketID); err != nil {
		return nil, err
	}
	return s.store.ListMessages(ctx, tenantID, ticketID)
}

// GetPublicView returns a customer-safe projection of the ticket omitting
// InternalMetadata and all internal notes.
func (s *Service) GetPublicView(ctx context.Context, id string) (PublicTicketView, error) {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return PublicTicketView{}, err
	}
	t, err := s.store.GetTicket(ctx, tenantID, id)
	if err != nil {
		return PublicTicketView{}, err
	}
	msgs, err := s.store.ListMessages(ctx, tenantID, id)
	if err != nil {
		return PublicTicketView{}, err
	}
	publicMsgs := make([]TicketMessage, 0, len(msgs))
	for _, m := range msgs {
		if m.InternalNote {
			continue
		}
		publicMsgs = append(publicMsgs, m)
	}
	return PublicTicketView{
		Ticket:   t.PublicView(),
		Messages: publicMsgs,
	}, nil
}

// List returns tickets for the tenant in ctx matching filter.
func (s *Service) List(ctx context.Context, filter Filter) ([]Ticket, error) {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return nil, err
	}
	return s.store.ListTickets(ctx, tenantID, filter)
}

// Reply adds a public message to a ticket, increments InteractionCount, and
// records FirstRespondedAt on the first public response from support.
func (s *Service) Reply(ctx context.Context, ticketID string, in ReplyInput) (TicketMessage, error) {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return TicketMessage{}, err
	}
	body := strings.TrimSpace(in.Body)
	if body == "" {
		return TicketMessage{}, fmt.Errorf("%w: reply body is required", ErrInvalidInput)
	}
	t, err := s.store.GetTicket(ctx, tenantID, ticketID)
	if err != nil {
		return TicketMessage{}, err
	}

	authorID, authorKind := resolveAuthor(ctx, in.AuthorID, in.AuthorKind)
	now := s.clock().UTC()
	msg := TicketMessage{
		ID:           s.idGen(),
		TicketID:     t.ID,
		TenantID:     tenantID,
		Body:         body,
		InternalNote: false,
		Attachments:  slices.Clone(in.Attachments),
		AuthorID:     authorID,
		AuthorKind:   authorKind,
		CreatedAt:    now,
	}
	if err := s.store.AddMessage(ctx, msg); err != nil {
		return TicketMessage{}, err
	}

	t.InteractionCount++
	isSupportReply := authorKind == AssigneeAIAgent || (authorID != "" && authorID != t.RequesterID)
	if isSupportReply && t.FirstRespondedAt == nil {
		responded := now
		t.FirstRespondedAt = &responded
	}
	t.UpdatedAt = now

	if err := s.store.UpdateTicket(ctx, t); err != nil {
		return TicketMessage{}, err
	}

	s.publish(ctx, TopicTicketReplied, map[string]any{
		"ticket_id":  t.ID,
		"message_id": msg.ID,
		"author_id":  msg.AuthorID,
	})
	return msg, nil
}

// AddInternalNote adds an internal-only note to a ticket. Internal notes are
// never exposed in GetPublicView and do not satisfy FirstRespondedAt.
func (s *Service) AddInternalNote(ctx context.Context, ticketID string, in NoteInput) (TicketMessage, error) {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return TicketMessage{}, err
	}
	body := strings.TrimSpace(in.Body)
	if body == "" {
		return TicketMessage{}, fmt.Errorf("%w: note body is required", ErrInvalidInput)
	}
	t, err := s.store.GetTicket(ctx, tenantID, ticketID)
	if err != nil {
		return TicketMessage{}, err
	}

	authorID, authorKind := resolveAuthor(ctx, in.AuthorID, in.AuthorKind)
	now := s.clock().UTC()
	msg := TicketMessage{
		ID:           s.idGen(),
		TicketID:     t.ID,
		TenantID:     tenantID,
		Body:         body,
		InternalNote: true,
		Attachments:  slices.Clone(in.Attachments),
		AuthorID:     authorID,
		AuthorKind:   authorKind,
		CreatedAt:    now,
	}
	if err := s.store.AddMessage(ctx, msg); err != nil {
		return TicketMessage{}, err
	}

	t.UpdatedAt = now
	if err := s.store.UpdateTicket(ctx, t); err != nil {
		return TicketMessage{}, err
	}

	s.publish(ctx, TopicTicketNoteAdded, map[string]any{
		"ticket_id":  t.ID,
		"message_id": msg.ID,
		"author_id":  msg.AuthorID,
	})
	return msg, nil
}

// Assign assigns a ticket to a human agent or AI agent.
func (s *Service) Assign(ctx context.Context, ticketID, assigneeID string, kind AssigneeKind) (Ticket, error) {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return Ticket{}, err
	}
	t, err := s.store.GetTicket(ctx, tenantID, ticketID)
	if err != nil {
		return Ticket{}, err
	}
	if kind == "" {
		kind = AssigneeHuman
	}
	t.AssigneeID = assigneeID
	t.AssigneeKind = kind
	t.UpdatedAt = s.clock().UTC()

	if err := s.store.UpdateTicket(ctx, t); err != nil {
		return Ticket{}, err
	}

	s.publish(ctx, TopicTicketAssigned, map[string]any{
		"ticket_id":     t.ID,
		"assignee_id":   t.AssigneeID,
		"assignee_kind": t.AssigneeKind,
	})
	return t, nil
}

// UpdateStatus transitions a ticket to a new status, handling SLA clock
// pausing/resuming on waiting_customer, ReopenCount increments, and
// ticket.csat.requested emission on resolution.
func (s *Service) UpdateStatus(ctx context.Context, ticketID string, status Status) (Ticket, error) {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return Ticket{}, err
	}
	if !status.Valid() {
		return Ticket{}, fmt.Errorf("%w: %q", ErrInvalidStatus, status)
	}
	t, err := s.store.GetTicket(ctx, tenantID, ticketID)
	if err != nil {
		return Ticket{}, err
	}

	prev := t.Status
	if prev == status {
		return t, nil
	}

	now := s.clock().UTC()

	// Pause SLA clock when entering waiting_customer.
	if status == StatusWaitingCustomer && t.SLAPausedAt == nil {
		paused := now
		t.SLAPausedAt = &paused
	}

	// Resume SLA clock and extend due dates when leaving waiting_customer.
	if prev == StatusWaitingCustomer && status != StatusWaitingCustomer && t.SLAPausedAt != nil {
		pausedDur := now.Sub(*t.SLAPausedAt)
		if pausedDur > 0 {
			t.SLAPausedDuration += pausedDur
			if t.FirstResponseDueAt != nil && t.FirstRespondedAt == nil {
				extended := t.FirstResponseDueAt.Add(pausedDur)
				t.FirstResponseDueAt = &extended
			}
			if t.ResolutionDueAt != nil && t.ResolvedAt == nil {
				extended := t.ResolutionDueAt.Add(pausedDur)
				t.ResolutionDueAt = &extended
			}
		}
		t.SLAPausedAt = nil
	}

	// Track reopens.
	if status == StatusReopened || (prev.IsTerminal() && !status.IsTerminal()) {
		t.ReopenCount++
	}

	// Track resolution.
	if status == StatusResolved {
		resolved := now
		t.ResolvedAt = &resolved
	}

	t.Status = status
	t.UpdatedAt = now

	if err := s.store.UpdateTicket(ctx, t); err != nil {
		return Ticket{}, err
	}

	s.publish(ctx, TopicTicketStatusChanged, map[string]any{
		"ticket_id": t.ID,
		"from":      prev,
		"to":        status,
	})

	if status == StatusResolved {
		s.publish(ctx, TopicTicketCSATRequested, map[string]any{
			"ticket_id":    t.ID,
			"number":       t.Number,
			"requester_id": t.RequesterID,
		})
	}

	return t, nil
}

// UpdateInternalMetadata updates internal triage metadata on a ticket.
func (s *Service) UpdateInternalMetadata(ctx context.Context, ticketID string, meta InternalMetadata) (Ticket, error) {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return Ticket{}, err
	}
	t, err := s.store.GetTicket(ctx, tenantID, ticketID)
	if err != nil {
		return Ticket{}, err
	}
	t.InternalMetadata = meta
	t.UpdatedAt = s.clock().UTC()
	if err := s.store.UpdateTicket(ctx, t); err != nil {
		return Ticket{}, err
	}
	return t, nil
}

// Escalate marks a ticket as escalated and publishes ticket.escalated.
func (s *Service) Escalate(ctx context.Context, ticketID, reason string) (Ticket, error) {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return Ticket{}, err
	}
	t, err := s.store.GetTicket(ctx, tenantID, ticketID)
	if err != nil {
		return Ticket{}, err
	}
	t.Escalated = true
	t.UpdatedAt = s.clock().UTC()
	if err := s.store.UpdateTicket(ctx, t); err != nil {
		return Ticket{}, err
	}
	s.publish(ctx, TopicTicketEscalated, map[string]any{
		"ticket_id": t.ID,
		"number":    t.Number,
		"reason":    reason,
	})
	return t, nil
}

// CheckSLAs evaluates all active (non-terminal, non-paused) tickets for the
// tenant in ctx, updates SLAState to warning or breached as needed, publishes
// ticket.sla.warning / ticket.sla.breached on transitions, and returns all
// tickets whose SLAState changed.
func (s *Service) CheckSLAs(ctx context.Context) ([]Ticket, error) {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return nil, err
	}
	all, err := s.store.ListTickets(ctx, tenantID, Filter{})
	if err != nil {
		return nil, err
	}

	now := s.clock().UTC()
	var changed []Ticket
	for _, t := range all {
		if t.Status.IsTerminal() || t.SLAPausedAt != nil {
			continue
		}
		nextState := evaluateSLAState(t, now)
		if nextState == t.SLAState {
			continue
		}
		t.SLAState = nextState
		t.UpdatedAt = now
		if err := s.store.UpdateTicket(ctx, t); err != nil {
			return nil, err
		}
		changed = append(changed, t)

		switch nextState {
		case SLAWarning:
			s.publish(ctx, TopicTicketSLAWarning, map[string]any{
				"ticket_id": t.ID,
				"number":    t.Number,
				"sla_state": nextState,
			})
		case SLABreached:
			s.publish(ctx, TopicTicketSLABreached, map[string]any{
				"ticket_id": t.ID,
				"number":    t.Number,
				"sla_state": nextState,
			})
		}
	}
	return changed, nil
}

// SubmitCSAT records a customer satisfaction rating (1..5) and optional comment.
func (s *Service) SubmitCSAT(ctx context.Context, ticketID string, rating int, comment string) (Ticket, error) {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return Ticket{}, err
	}
	if rating < 1 || rating > 5 {
		return Ticket{}, ErrInvalidCSAT
	}
	t, err := s.store.GetTicket(ctx, tenantID, ticketID)
	if err != nil {
		return Ticket{}, err
	}
	t.CSATRating = rating
	t.CSATComment = comment
	t.UpdatedAt = s.clock().UTC()
	if err := s.store.UpdateTicket(ctx, t); err != nil {
		return Ticket{}, err
	}
	s.publish(ctx, TopicTicketCSATSubmitted, map[string]any{
		"ticket_id": t.ID,
		"rating":    rating,
	})
	return t, nil
}

// GetMetrics computes operational metrics for tickets created within [from, to].
// Zero values for from or to leave that bound open.
func (s *Service) GetMetrics(ctx context.Context, from, to time.Time) (TicketMetrics, error) {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return TicketMetrics{}, err
	}
	all, err := s.store.ListTickets(ctx, tenantID, Filter{})
	if err != nil {
		return TicketMetrics{}, err
	}

	var (
		m                  TicketMetrics
		totalFirstResp     time.Duration
		firstRespCount     int
		totalResolution    time.Duration
		resolutionCount    int
		totalInteractions  int
		slaTrackedCount    int
		slaCompliantCount  int
		csatSum            int
		csatCount          int
	)

	for _, t := range all {
		if !from.IsZero() && t.CreatedAt.Before(from) {
			continue
		}
		if !to.IsZero() && t.CreatedAt.After(to) {
			continue
		}
		m.Total++
		if t.Status.IsTerminal() {
			m.Resolved++
		} else {
			m.Open++
		}
		totalInteractions += t.InteractionCount

		if t.FirstRespondedAt != nil {
			d := t.FirstRespondedAt.Sub(t.CreatedAt) - t.SLAPausedDuration
			if d < 0 {
				d = 0
			}
			totalFirstResp += d
			firstRespCount++
		}
		if t.ResolvedAt != nil {
			d := t.ResolvedAt.Sub(t.CreatedAt) - t.SLAPausedDuration
			if d < 0 {
				d = 0
			}
			totalResolution += d
			resolutionCount++
		}
		if t.FirstResponseDueAt != nil || t.ResolutionDueAt != nil {
			slaTrackedCount++
			if t.SLAState != SLABreached {
				slaCompliantCount++
			}
		}
		if t.CSATRating > 0 {
			csatSum += t.CSATRating
			csatCount++
		}
	}

	if m.Total > 0 {
		m.AvgInteractions = float64(totalInteractions) / float64(m.Total)
	}
	if firstRespCount > 0 {
		m.AvgFirstResponse = totalFirstResp / time.Duration(firstRespCount)
	}
	if resolutionCount > 0 {
		m.AvgResolution = totalResolution / time.Duration(resolutionCount)
	}
	if slaTrackedCount > 0 {
		m.SLAComplianceRate = (float64(slaCompliantCount) / float64(slaTrackedCount)) * 100
	}
	if csatCount > 0 {
		m.AvgCSAT = float64(csatSum) / float64(csatCount)
	}
	return m, nil
}

func evaluateSLAState(t Ticket, now time.Time) SLAState {
	threshold := t.SLAWarningThreshold
	if threshold <= 0 || threshold >= 100 {
		threshold = DefaultWarningThresholdPercent
	}

	worst := SLAOnTrack
	check := func(due *time.Time) {
		if due == nil {
			return
		}
		total := due.Sub(t.CreatedAt)
		if total <= 0 {
			worst = SLABreached
			return
		}
		elapsed := now.Sub(t.CreatedAt)
		if !now.Before(*due) {
			worst = SLABreached
			return
		}
		pct := (float64(elapsed) / float64(total)) * 100
		if pct >= float64(threshold) && worst != SLABreached {
			worst = SLAWarning
		}
	}

	if t.FirstRespondedAt == nil {
		check(t.FirstResponseDueAt)
	}
	if t.ResolvedAt == nil {
		check(t.ResolutionDueAt)
	}
	return worst
}

func resolveAuthor(ctx context.Context, authorID string, kind AssigneeKind) (string, AssigneeKind) {
	if authorID == "" {
		if actor, ok := identity.FromContext(ctx); ok && actor.IsAuthenticated() {
			authorID = actor.ID
			if kind == "" && actor.Type == identity.TypeAgent {
				kind = AssigneeAIAgent
			}
		}
	}
	if kind == "" {
		kind = AssigneeHuman
	}
	return authorID, kind
}

func (s *Service) publish(ctx context.Context, topic string, payload any) {
	if s.bus == nil {
		return
	}
	_, _ = s.bus.Publish(ctx, topic, payload)
}

func defaultID() string {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		return fmt.Sprintf("tkt-%d", time.Now().UnixNano())
	}
	return hex.EncodeToString(b[:])
}
