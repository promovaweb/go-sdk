package chat

import (
	"context"
	"slices"
	"strings"
	"time"

	"github.com/promovaweb/go-sdk/core/identity"
	"github.com/promovaweb/go-sdk/core/tenant"
)

// AssignmentRecord records a conversation transfer or human<->AI handoff.
type AssignmentRecord struct {
	ID               string       `json:"id"`
	TenantID         string       `json:"tenant_id"`
	ConversationID   string       `json:"conversation_id"`
	FromAssigneeID   string       `json:"from_assignee_id,omitempty"`
	FromAssigneeKind AssigneeKind `json:"from_assignee_kind,omitempty"`
	ToAssigneeID     string       `json:"to_assignee_id"`
	ToAssigneeKind   AssigneeKind `json:"to_assignee_kind"`
	ActorID          string       `json:"actor_id,omitempty"`
	Reason           string       `json:"reason,omitempty"`
	CreatedAt        time.Time    `json:"created_at"`
}

// Reaction represents an emoji reaction on a message.
type Reaction struct {
	ID             string    `json:"id"`
	TenantID       string    `json:"tenant_id"`
	ConversationID string    `json:"conversation_id"`
	MessageID      string    `json:"message_id"`
	Emoji          string    `json:"emoji"`
	ActorID        string    `json:"actor_id"`
	CreatedAt      time.Time `json:"created_at"`
}

// MessageSearchFilter specifies criteria for SearchMessages.
type MessageSearchFilter struct {
	ConversationID  string
	InboxID         string
	Channel         ChannelKind
	SenderID        string
	Kind            MessageKind
	IncludeDeleted  bool
	IncludeInternal bool
	Limit           int
}

// SLAPolicy configures response and resolution SLA thresholds.
type SLAPolicy struct {
	FirstResponseTimeout time.Duration `json:"first_response_timeout"`
	ResolutionTimeout    time.Duration `json:"resolution_timeout"`
}

// SLABreachEvent is published on EventSLABreached when a conversation violates SLA.
type SLABreachEvent struct {
	TenantID       string    `json:"tenant_id"`
	ConversationID string    `json:"conversation_id"`
	Reason         string    `json:"reason"`
	Timestamp      time.Time `json:"timestamp"`
}

// RoutingStrategy defines how AutoAssign selects the next assignee.
type RoutingStrategy string

const (
	RoutingRoundRobin RoutingStrategy = "round_robin"
	RoutingLeastLoad  RoutingStrategy = "least_load"
)

// CannedResponse represents a reusable macro triggered by a /shortcut.
type CannedResponse struct {
	ID        string    `json:"id"`
	TenantID  string    `json:"tenant_id"`
	Shortcut  string    `json:"shortcut"`
	Title     string    `json:"title,omitempty"`
	Body      string    `json:"body"`
	Tags      []string  `json:"tags,omitempty"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// Clone returns a deep copy of CannedResponse.
func (c CannedResponse) Clone() CannedResponse {
	cp := c
	cp.Tags = slices.Clone(c.Tags)
	return cp
}

// DaySchedule defines an active time window for a specific weekday.
type DaySchedule struct {
	Weekday     time.Weekday `json:"weekday"`
	StartHour   int          `json:"start_hour"`
	StartMinute int          `json:"start_minute"`
	EndHour     int          `json:"end_hour"`
	EndMinute   int          `json:"end_minute"`
}

// BusinessHours defines operating hours in a given timezone.
type BusinessHours struct {
	Location *time.Location `json:"-"`
	Schedule []DaySchedule  `json:"schedule"`
}

// IsWithinBusinessHours reports whether at falls inside any configured DaySchedule.
func (bh BusinessHours) IsWithinBusinessHours(at time.Time) bool {
	if len(bh.Schedule) == 0 {
		return true
	}
	loc := bh.Location
	if loc == nil {
		loc = time.UTC
	}
	local := at.In(loc)
	day := local.Weekday()
	mins := local.Hour()*60 + local.Minute()
	for _, s := range bh.Schedule {
		if s.Weekday != day {
			continue
		}
		start := s.StartHour*60 + s.StartMinute
		end := s.EndHour*60 + s.EndMinute
		if mins >= start && mins < end {
			return true
		}
	}
	return false
}

// Rating holds a CSAT score (1..5) and optional comment for a conversation.
type Rating struct {
	ID             string    `json:"id"`
	TenantID       string    `json:"tenant_id"`
	ConversationID string    `json:"conversation_id"`
	Score          int       `json:"score"`
	Comment        string    `json:"comment,omitempty"`
	ActorID        string    `json:"actor_id,omitempty"`
	CreatedAt      time.Time `json:"created_at"`
}

// Metrics summarizes chat volume, SLA, and CSAT over a time period.
type Metrics struct {
	TotalConversations    int     `json:"total_conversations"`
	OpenConversations     int     `json:"open_conversations"`
	ResolvedConversations int     `json:"resolved_conversations"`
	SLABreachedCount      int     `json:"sla_breached_count"`
	AvgFirstResponseSec   float64 `json:"avg_first_response_sec"`
	AvgResolutionSec      float64 `json:"avg_resolution_sec"`
	TotalMessages         int     `json:"total_messages"`
	InboundMessages       int     `json:"inbound_messages"`
	OutboundMessages      int     `json:"outbound_messages"`
	RatingCount           int     `json:"rating_count"`
	AvgCSAT               float64 `json:"avg_csat"`
}

func (s *Service) suiteStore() (SuiteStore, error) {
	ss, ok := s.store.(SuiteStore)
	if !ok {
		return nil, ErrUnsupportedStore
	}
	return ss, nil
}

func actorIDFromContext(ctx context.Context) string {
	if actor, ok := identity.FromContext(ctx); ok && actor.IsAuthenticated() {
		return actor.ID
	}
	return ""
}

// Transfer assigns a conversation to a human, AI agent, or team, recording an
// AssignmentRecord and publishing EventConversationAssigned and EventConversationUpdated.
func (s *Service) Transfer(ctx context.Context, conversationID, toAssigneeID string, toKind AssigneeKind, reason string) (Conversation, AssignmentRecord, error) {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return Conversation{}, AssignmentRecord{}, err
	}
	toAssigneeID = strings.TrimSpace(toAssigneeID)
	if strings.TrimSpace(conversationID) == "" || toAssigneeID == "" || !toKind.Valid() {
		return Conversation{}, AssignmentRecord{}, ErrInvalidInput
	}
	ss, err := s.suiteStore()
	if err != nil {
		return Conversation{}, AssignmentRecord{}, err
	}

	conv, err := s.store.GetConversation(ctx, tenantID, conversationID)
	if err != nil {
		return Conversation{}, AssignmentRecord{}, err
	}

	now := s.clock()
	rec := AssignmentRecord{
		ID:               s.idGen("asg"),
		TenantID:         tenantID,
		ConversationID:   conv.ID,
		FromAssigneeID:   conv.AssigneeID,
		FromAssigneeKind: conv.AssigneeKind,
		ToAssigneeID:     toAssigneeID,
		ToAssigneeKind:   toKind,
		ActorID:          actorIDFromContext(ctx),
		Reason:           strings.TrimSpace(reason),
		CreatedAt:        now,
	}

	conv.AssigneeID = toAssigneeID
	conv.AssigneeKind = toKind
	conv.UpdatedAt = now

	updated, err := s.store.UpdateConversation(ctx, conv)
	if err != nil {
		return Conversation{}, AssignmentRecord{}, err
	}
	savedRec, err := ss.SaveAssignment(ctx, rec)
	if err != nil {
		return updated, AssignmentRecord{}, err
	}
	s.publish(ctx, EventConversationAssigned, savedRec)
	s.publish(ctx, EventConversationUpdated, updated)
	return updated, savedRec, nil
}

// HandoffToHuman transfers a conversation to a human agent.
func (s *Service) HandoffToHuman(ctx context.Context, conversationID, humanID, reason string) (Conversation, AssignmentRecord, error) {
	return s.Transfer(ctx, conversationID, humanID, AssigneeHuman, reason)
}

// HandoffToAI transfers a conversation to an AI agent.
func (s *Service) HandoffToAI(ctx context.Context, conversationID, aiAgentID, reason string) (Conversation, AssignmentRecord, error) {
	return s.Transfer(ctx, conversationID, aiAgentID, AssigneeAIAgent, reason)
}

// ListAssignments returns the assignment/handoff audit trail for a conversation.
func (s *Service) ListAssignments(ctx context.Context, conversationID string) ([]AssignmentRecord, error) {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return nil, err
	}
	if strings.TrimSpace(conversationID) == "" {
		return nil, ErrInvalidInput
	}
	ss, err := s.suiteStore()
	if err != nil {
		return nil, err
	}
	if _, err := s.store.GetConversation(ctx, tenantID, conversationID); err != nil {
		return nil, err
	}
	return ss.ListAssignments(ctx, tenantID, conversationID)
}

// AddWatcher adds a watcher/observer ID to a conversation idempotently.
func (s *Service) AddWatcher(ctx context.Context, conversationID, watcherID string) (Conversation, error) {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return Conversation{}, err
	}
	watcherID = strings.TrimSpace(watcherID)
	if strings.TrimSpace(conversationID) == "" || watcherID == "" {
		return Conversation{}, ErrInvalidInput
	}
	conv, err := s.store.GetConversation(ctx, tenantID, conversationID)
	if err != nil {
		return Conversation{}, err
	}
	if slices.Contains(conv.Watchers, watcherID) {
		return conv, nil
	}
	conv.Watchers = append(conv.Watchers, watcherID)
	conv.UpdatedAt = s.clock()
	updated, err := s.store.UpdateConversation(ctx, conv)
	if err != nil {
		return Conversation{}, err
	}
	s.publish(ctx, EventConversationUpdated, updated)
	return updated, nil
}

// RemoveWatcher removes a watcher/observer ID from a conversation idempotently.
func (s *Service) RemoveWatcher(ctx context.Context, conversationID, watcherID string) (Conversation, error) {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return Conversation{}, err
	}
	watcherID = strings.TrimSpace(watcherID)
	if strings.TrimSpace(conversationID) == "" || watcherID == "" {
		return Conversation{}, ErrInvalidInput
	}
	conv, err := s.store.GetConversation(ctx, tenantID, conversationID)
	if err != nil {
		return Conversation{}, err
	}
	idx := slices.Index(conv.Watchers, watcherID)
	if idx < 0 {
		return conv, nil
	}
	conv.Watchers = append(conv.Watchers[:idx], conv.Watchers[idx+1:]...)
	conv.UpdatedAt = s.clock()
	updated, err := s.store.UpdateConversation(ctx, conv)
	if err != nil {
		return Conversation{}, err
	}
	s.publish(ctx, EventConversationUpdated, updated)
	return updated, nil
}

// AddReaction adds an emoji reaction to a message idempotently.
func (s *Service) AddReaction(ctx context.Context, messageID, emoji, actorID string) (Reaction, bool, error) {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return Reaction{}, false, err
	}
	emoji = strings.TrimSpace(emoji)
	actorID = strings.TrimSpace(actorID)
	if actorID == "" {
		actorID = actorIDFromContext(ctx)
	}
	if strings.TrimSpace(messageID) == "" || emoji == "" || actorID == "" {
		return Reaction{}, false, ErrInvalidInput
	}
	ss, err := s.suiteStore()
	if err != nil {
		return Reaction{}, false, err
	}
	msg, err := s.store.GetMessage(ctx, tenantID, messageID)
	if err != nil {
		return Reaction{}, false, err
	}
	if msg.DeletedAt != nil {
		return Reaction{}, false, ErrMessageDeleted
	}
	r := Reaction{
		ID:             s.idGen("rxn"),
		TenantID:       tenantID,
		ConversationID: msg.ConversationID,
		MessageID:      msg.ID,
		Emoji:          emoji,
		ActorID:        actorID,
		CreatedAt:      s.clock(),
	}
	saved, created, err := ss.AddReaction(ctx, r)
	if err != nil {
		return Reaction{}, false, err
	}
	if created {
		s.publish(ctx, EventReactionUpdated, saved)
	}
	return saved, created, nil
}

// RemoveReaction removes an emoji reaction from a message idempotently.
func (s *Service) RemoveReaction(ctx context.Context, messageID, emoji, actorID string) error {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return err
	}
	emoji = strings.TrimSpace(emoji)
	actorID = strings.TrimSpace(actorID)
	if actorID == "" {
		actorID = actorIDFromContext(ctx)
	}
	if strings.TrimSpace(messageID) == "" || emoji == "" || actorID == "" {
		return ErrInvalidInput
	}
	ss, err := s.suiteStore()
	if err != nil {
		return err
	}
	if _, err := s.store.GetMessage(ctx, tenantID, messageID); err != nil {
		return err
	}
	return ss.RemoveReaction(ctx, tenantID, messageID, emoji, actorID)
}

// ListReactions lists all reactions on a message.
func (s *Service) ListReactions(ctx context.Context, messageID string) ([]Reaction, error) {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return nil, err
	}
	if strings.TrimSpace(messageID) == "" {
		return nil, ErrInvalidInput
	}
	ss, err := s.suiteStore()
	if err != nil {
		return nil, err
	}
	if _, err := s.store.GetMessage(ctx, tenantID, messageID); err != nil {
		return nil, err
	}
	return ss.ListReactions(ctx, tenantID, messageID)
}

// EditMessage updates the body of a message and records EditedAt.
func (s *Service) EditMessage(ctx context.Context, messageID, newBody string) (Message, error) {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return Message{}, err
	}
	newBody = strings.TrimSpace(newBody)
	if strings.TrimSpace(messageID) == "" || newBody == "" {
		return Message{}, ErrInvalidInput
	}
	ss, err := s.suiteStore()
	if err != nil {
		return Message{}, err
	}
	msg, err := s.store.GetMessage(ctx, tenantID, messageID)
	if err != nil {
		return Message{}, err
	}
	if msg.DeletedAt != nil {
		return Message{}, ErrMessageDeleted
	}
	now := s.clock()
	msg.Body = newBody
	msg.EditedAt = &now
	updated, err := ss.UpdateMessage(ctx, msg)
	if err != nil {
		return Message{}, err
	}
	s.publish(ctx, EventMessageEdited, updated)
	return updated, nil
}

// DeleteMessage soft-deletes a message by setting DeletedAt.
func (s *Service) DeleteMessage(ctx context.Context, messageID string) (Message, error) {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return Message{}, err
	}
	if strings.TrimSpace(messageID) == "" {
		return Message{}, ErrInvalidInput
	}
	ss, err := s.suiteStore()
	if err != nil {
		return Message{}, err
	}
	msg, err := s.store.GetMessage(ctx, tenantID, messageID)
	if err != nil {
		return Message{}, err
	}
	if msg.DeletedAt != nil {
		return msg, nil
	}
	now := s.clock()
	msg.DeletedAt = &now
	updated, err := ss.UpdateMessage(ctx, msg)
	if err != nil {
		return Message{}, err
	}
	s.publish(ctx, EventMessageDeleted, updated)
	return updated, nil
}

// SearchMessages searches tenant messages matching query and filter.
func (s *Service) SearchMessages(ctx context.Context, query string, filter MessageSearchFilter) ([]Message, error) {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return nil, err
	}
	ss, err := s.suiteStore()
	if err != nil {
		return nil, err
	}
	return ss.SearchMessages(ctx, tenantID, query, filter)
}

// CheckSLAs evaluates open/pending conversations against the configured SLAPolicy,
// marks breached conversations, and publishes EventSLABreached.
func (s *Service) CheckSLAs(ctx context.Context) ([]Conversation, error) {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return nil, err
	}
	s.mu.RLock()
	policy := s.slaPolicy
	s.mu.RUnlock()

	if policy.FirstResponseTimeout <= 0 && policy.ResolutionTimeout <= 0 {
		return nil, nil
	}

	convs, _, err := s.store.ListConversations(ctx, tenantID, ConversationFilter{})
	if err != nil {
		return nil, err
	}

	now := s.clock()
	var breached []Conversation
	for _, conv := range convs {
		if conv.Status == StatusResolved || conv.SLABreached {
			continue
		}
		reason := ""
		if policy.FirstResponseTimeout > 0 && conv.FirstResponseAt == nil && now.Sub(conv.CreatedAt) > policy.FirstResponseTimeout {
			reason = "first_response_timeout"
		} else if policy.ResolutionTimeout > 0 && conv.ResolvedAt == nil && now.Sub(conv.CreatedAt) > policy.ResolutionTimeout {
			reason = "resolution_timeout"
		}
		if reason == "" {
			continue
		}
		conv.SLABreached = true
		conv.UpdatedAt = now
		updated, err := s.store.UpdateConversation(ctx, conv)
		if err != nil {
			return breached, err
		}
		breached = append(breached, updated)
		s.publish(ctx, EventSLABreached, SLABreachEvent{
			TenantID:       tenantID,
			ConversationID: updated.ID,
			Reason:         reason,
			Timestamp:      now,
		})
		s.publish(ctx, EventConversationUpdated, updated)
	}
	return breached, nil
}

// AutoAssign automatically assigns a conversation to one of candidates using
// RoutingRoundRobin or RoutingLeastLoad.
func (s *Service) AutoAssign(ctx context.Context, conversationID string, candidates []string, strategy RoutingStrategy) (Conversation, error) {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return Conversation{}, err
	}
	if strings.TrimSpace(conversationID) == "" || len(candidates) == 0 {
		return Conversation{}, ErrInvalidInput
	}
	if strategy == "" {
		strategy = RoutingRoundRobin
	}

	var chosen string
	switch strategy {
	case RoutingRoundRobin:
		idx := int(s.rrSeq.Add(1)-1) % len(candidates)
		chosen = strings.TrimSpace(candidates[idx])
	case RoutingLeastLoad:
		convs, _, err := s.store.ListConversations(ctx, tenantID, ConversationFilter{Status: StatusOpen})
		if err != nil {
			return Conversation{}, err
		}
		loads := make(map[string]int, len(candidates))
		for _, c := range convs {
			if c.AssigneeID != "" {
				loads[c.AssigneeID]++
			}
		}
		bestLoad := -1
		for _, cand := range candidates {
			cand = strings.TrimSpace(cand)
			if cand == "" {
				continue
			}
			l := loads[cand]
			if bestLoad < 0 || l < bestLoad {
				bestLoad = l
				chosen = cand
			}
		}
	default:
		return Conversation{}, ErrInvalidInput
	}
	if chosen == "" {
		return Conversation{}, ErrInvalidInput
	}

	updated, _, err := s.Transfer(ctx, conversationID, chosen, AssigneeHuman, "auto_assign:"+string(strategy))
	return updated, err
}

func normalizeShortcut(shortcut string) string {
	shortcut = strings.TrimSpace(shortcut)
	if shortcut == "" {
		return ""
	}
	if !strings.HasPrefix(shortcut, "/") {
		shortcut = "/" + shortcut
	}
	return strings.ToLower(shortcut)
}

// CreateCannedResponse creates a new reusable /shortcut macro for the active tenant.
func (s *Service) CreateCannedResponse(ctx context.Context, cr CannedResponse) (CannedResponse, error) {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return CannedResponse{}, err
	}
	cr.Shortcut = normalizeShortcut(cr.Shortcut)
	cr.Body = strings.TrimSpace(cr.Body)
	if cr.Shortcut == "" || cr.Body == "" {
		return CannedResponse{}, ErrInvalidInput
	}
	ss, err := s.suiteStore()
	if err != nil {
		return CannedResponse{}, err
	}
	now := s.clock()
	if cr.ID == "" {
		cr.ID = s.idGen("can")
	}
	cr.TenantID = tenantID
	cr.CreatedAt = now
	cr.UpdatedAt = now
	return ss.CreateCannedResponse(ctx, cr)
}

// GetCannedResponse retrieves a canned response by ID.
func (s *Service) GetCannedResponse(ctx context.Context, id string) (CannedResponse, error) {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return CannedResponse{}, err
	}
	if strings.TrimSpace(id) == "" {
		return CannedResponse{}, ErrInvalidInput
	}
	ss, err := s.suiteStore()
	if err != nil {
		return CannedResponse{}, err
	}
	return ss.GetCannedResponse(ctx, tenantID, id)
}

// GetCannedResponseByShortcut retrieves a canned response by /shortcut.
func (s *Service) GetCannedResponseByShortcut(ctx context.Context, shortcut string) (CannedResponse, error) {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return CannedResponse{}, err
	}
	shortcut = normalizeShortcut(shortcut)
	if shortcut == "" {
		return CannedResponse{}, ErrInvalidInput
	}
	ss, err := s.suiteStore()
	if err != nil {
		return CannedResponse{}, err
	}
	return ss.GetCannedResponseByShortcut(ctx, tenantID, shortcut)
}

// UpdateCannedResponse updates an existing canned response.
func (s *Service) UpdateCannedResponse(ctx context.Context, cr CannedResponse) (CannedResponse, error) {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return CannedResponse{}, err
	}
	cr.Shortcut = normalizeShortcut(cr.Shortcut)
	cr.Body = strings.TrimSpace(cr.Body)
	if strings.TrimSpace(cr.ID) == "" || cr.Shortcut == "" || cr.Body == "" {
		return CannedResponse{}, ErrInvalidInput
	}
	ss, err := s.suiteStore()
	if err != nil {
		return CannedResponse{}, err
	}
	cr.TenantID = tenantID
	cr.UpdatedAt = s.clock()
	return ss.UpdateCannedResponse(ctx, cr)
}

// DeleteCannedResponse deletes a canned response by ID.
func (s *Service) DeleteCannedResponse(ctx context.Context, id string) error {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return err
	}
	if strings.TrimSpace(id) == "" {
		return ErrInvalidInput
	}
	ss, err := s.suiteStore()
	if err != nil {
		return err
	}
	return ss.DeleteCannedResponse(ctx, tenantID, id)
}

// ListCannedResponses returns all canned responses for the active tenant.
func (s *Service) ListCannedResponses(ctx context.Context) ([]CannedResponse, error) {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return nil, err
	}
	ss, err := s.suiteStore()
	if err != nil {
		return nil, err
	}
	return ss.ListCannedResponses(ctx, tenantID)
}

// IsWithinBusinessHours reports whether at falls inside the service's configured BusinessHours.
func (s *Service) IsWithinBusinessHours(at time.Time) bool {
	s.mu.RLock()
	bh := s.businessHours
	s.mu.RUnlock()
	return bh.IsWithinBusinessHours(at)
}

// SubmitRating records a CSAT score (1..5) and optional comment for a conversation.
func (s *Service) SubmitRating(ctx context.Context, conversationID string, score int, comment string) (Rating, error) {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return Rating{}, err
	}
	if strings.TrimSpace(conversationID) == "" || score < 1 || score > 5 {
		return Rating{}, ErrInvalidInput
	}
	ss, err := s.suiteStore()
	if err != nil {
		return Rating{}, err
	}
	if _, err := s.store.GetConversation(ctx, tenantID, conversationID); err != nil {
		return Rating{}, err
	}
	r := Rating{
		ID:             s.idGen("rat"),
		TenantID:       tenantID,
		ConversationID: conversationID,
		Score:          score,
		Comment:        strings.TrimSpace(comment),
		ActorID:        actorIDFromContext(ctx),
		CreatedAt:      s.clock(),
	}
	return ss.SaveRating(ctx, r)
}

// GetRating retrieves the CSAT rating for a conversation.
func (s *Service) GetRating(ctx context.Context, conversationID string) (Rating, error) {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return Rating{}, err
	}
	if strings.TrimSpace(conversationID) == "" {
		return Rating{}, ErrInvalidInput
	}
	ss, err := s.suiteStore()
	if err != nil {
		return Rating{}, err
	}
	return ss.GetRating(ctx, tenantID, conversationID)
}

// GetMetrics aggregates conversation, message, SLA, and CSAT metrics for the active tenant
// within [from, to] (zero bounds are unbounded).
func (s *Service) GetMetrics(ctx context.Context, from, to time.Time) (Metrics, error) {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return Metrics{}, err
	}
	convs, _, err := s.store.ListConversations(ctx, tenantID, ConversationFilter{})
	if err != nil {
		return Metrics{}, err
	}

	var m Metrics
	var frSum, resSum float64
	var frCount, resCount int

	for _, c := range convs {
		if !from.IsZero() && c.CreatedAt.Before(from) {
			continue
		}
		if !to.IsZero() && c.CreatedAt.After(to) {
			continue
		}
		m.TotalConversations++
		if c.Status == StatusOpen || c.Status == StatusPending {
			m.OpenConversations++
		}
		if c.Status == StatusResolved {
			m.ResolvedConversations++
		}
		if c.SLABreached {
			m.SLABreachedCount++
		}
		if c.FirstResponseAt != nil {
			frSum += c.FirstResponseAt.Sub(c.CreatedAt).Seconds()
			frCount++
		}
		if c.ResolvedAt != nil {
			resSum += c.ResolvedAt.Sub(c.CreatedAt).Seconds()
			resCount++
		}
		msgs, err := s.store.ListMessages(ctx, tenantID, c.ID, MessageFilter{})
		if err != nil {
			return Metrics{}, err
		}
		for _, msg := range msgs {
			if msg.Internal {
				continue
			}
			m.TotalMessages++
			if msg.Direction == DirectionInbound {
				m.InboundMessages++
			} else {
				m.OutboundMessages++
			}
		}
	}

	if frCount > 0 {
		m.AvgFirstResponseSec = frSum / float64(frCount)
	}
	if resCount > 0 {
		m.AvgResolutionSec = resSum / float64(resCount)
	}

	if ss, ok := s.store.(SuiteStore); ok {
		ratings, err := ss.ListRatings(ctx, tenantID, from, to)
		if err != nil {
			return Metrics{}, err
		}
		m.RatingCount = len(ratings)
		if len(ratings) > 0 {
			var sum int
			for _, r := range ratings {
				sum += r.Score
			}
			m.AvgCSAT = float64(sum) / float64(len(ratings))
		}
	}
	return m, nil
}
