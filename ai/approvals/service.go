package approvals

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/promovaweb/go-sdk/core/identity"
	"github.com/promovaweb/go-sdk/core/tenant"
	"github.com/promovaweb/go-sdk/runtime/events"
)

// Option configures a Service created with NewService.
type Option func(*Service)

// WithEventBus attaches a runtime/events Bus to publish real-time approval lifecycle events.
func WithEventBus(bus *events.Bus) Option {
	return func(s *Service) {
		s.bus = bus
	}
}

// WithClock overrides the clock used for timestamps and expiration checks.
func WithClock(fn func() time.Time) Option {
	return func(s *Service) {
		if fn != nil {
			s.clock = fn
		}
	}
}

// WithDefaultTTL sets the default expiration TTL for newly created ApprovalRequests.
func WithDefaultTTL(d time.Duration) Option {
	return func(s *Service) {
		if d > 0 {
			s.defaultTTL = d
		}
	}
}

// WithDefaultPolicy sets the fallback PolicyDecision when no ToolPolicy matches.
func WithDefaultPolicy(d PolicyDecision) Option {
	return func(s *Service) {
		if d.Valid() {
			s.defaultPolicy = d
		}
	}
}

// Service implements fail-closed multi-tenant approval policy evaluation
// and human-in-the-loop request lifecycle management.
type Service struct {
	store         Store
	bus           *events.Bus
	clock         func() time.Time
	defaultTTL    time.Duration
	defaultPolicy PolicyDecision
}

// NewService constructs a Service backed by store.
func NewService(store Store, opts ...Option) *Service {
	s := &Service{
		store:         store,
		clock:         func() time.Time { return time.Now().UTC() },
		defaultTTL:    24 * time.Hour,
		defaultPolicy: PolicyRequireApproval,
	}
	for _, opt := range opts {
		if opt != nil {
			opt(s)
		}
	}
	return s
}

// SetPolicy creates or updates a ToolPolicy for the current tenant.
func (s *Service) SetPolicy(ctx context.Context, p ToolPolicy) (ToolPolicy, error) {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return ToolPolicy{}, err
	}
	p.ToolPattern = strings.TrimSpace(p.ToolPattern)
	if p.ToolPattern == "" || !p.Decision.Valid() {
		return ToolPolicy{}, ErrInvalidInput
	}
	now := s.clock().UTC()
	p.TenantID = tenantID
	if p.ID == "" {
		p.ID = generateID("pol_")
	}
	if p.CreatedAt.IsZero() {
		p.CreatedAt = now
	}
	p.UpdatedAt = now
	return s.store.UpsertPolicy(ctx, p)
}

// ListPolicies returns policies for the current tenant, optionally filtered by agentID.
func (s *Service) ListPolicies(ctx context.Context, agentID string) ([]ToolPolicy, error) {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return nil, err
	}
	return s.store.ListPolicies(ctx, tenantID, strings.TrimSpace(agentID))
}

// EvaluatePolicy finds the most specific matching ToolPolicy for agentID and toolName.
// Returns PolicyDecision and the matched policy (if any).
func (s *Service) EvaluatePolicy(ctx context.Context, agentID, toolName string) (PolicyDecision, *ToolPolicy, error) {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return "", nil, err
	}
	toolName = strings.TrimSpace(toolName)
	if toolName == "" {
		return "", nil, ErrInvalidInput
	}
	policies, err := s.store.ListPolicies(ctx, tenantID, strings.TrimSpace(agentID))
	if err != nil {
		return "", nil, err
	}

	var (
		best      *ToolPolicy
		bestScore int
	)
	for i := range policies {
		p := &policies[i]
		if !MatchToolPattern(p.ToolPattern, toolName) {
			continue
		}
		score := len(p.ToolPattern) * 10
		if p.AgentID != "" && p.AgentID == agentID {
			score += 10000
		}
		if p.ToolPattern == toolName {
			score += 1000
		}
		if best == nil || score > bestScore {
			best = p
			bestScore = score
		}
	}
	if best == nil {
		return s.defaultPolicy, nil, nil
	}
	cp := *best
	return cp.Decision, &cp, nil
}

// RequestApproval creates a new pending ApprovalRequest in the current tenant.
func (s *Service) RequestApproval(ctx context.Context, req ApprovalRequest) (ApprovalRequest, error) {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return ApprovalRequest{}, err
	}
	req.AgentID = strings.TrimSpace(req.AgentID)
	req.ToolName = strings.TrimSpace(req.ToolName)
	req.Summary = strings.TrimSpace(req.Summary)
	if req.AgentID == "" || req.ToolName == "" || req.Summary == "" {
		return ApprovalRequest{}, ErrInvalidInput
	}
	now := s.clock().UTC()
	req.TenantID = tenantID
	if req.ID == "" {
		req.ID = generateID("apr_")
	}
	req.Status = StatusPending
	req.CreatedAt = now
	if req.RequestedBy == "" {
		if actor, ok := identity.FromContext(ctx); ok {
			req.RequestedBy = actor.ID
		}
	}
	if req.ExpiresAt == nil && s.defaultTTL > 0 {
		exp := now.Add(s.defaultTTL)
		req.ExpiresAt = &exp
	}

	created, err := s.store.CreateRequest(ctx, req)
	if err != nil {
		return ApprovalRequest{}, err
	}
	s.publish(ctx, EventRequested, created)
	return created, nil
}

// Get returns a single ApprovalRequest by ID scoped to the current tenant.
func (s *Service) Get(ctx context.Context, id string) (ApprovalRequest, error) {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return ApprovalRequest{}, err
	}
	id = strings.TrimSpace(id)
	if id == "" {
		return ApprovalRequest{}, ErrInvalidInput
	}
	return s.store.GetRequest(ctx, tenantID, id)
}

// ListPending returns all pending requests for the current tenant.
func (s *Service) ListPending(ctx context.Context, agentID string, limit int) ([]ApprovalRequest, error) {
	return s.List(ctx, ListFilter{
		AgentID: agentID,
		Status:  StatusPending,
		Limit:   limit,
	})
}

// List returns approval requests matching filter scoped to the current tenant.
func (s *Service) List(ctx context.Context, filter ListFilter) ([]ApprovalRequest, error) {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return nil, err
	}
	return s.store.ListRequests(ctx, tenantID, filter)
}

// Approve transitions a pending request to approved, optionally recording editedArgs and a note.
func (s *Service) Approve(ctx context.Context, id, decidedBy string, editedArgs json.RawMessage, note string) (ApprovalRequest, error) {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return ApprovalRequest{}, err
	}
	r, err := s.store.GetRequest(ctx, tenantID, strings.TrimSpace(id))
	if err != nil {
		return ApprovalRequest{}, err
	}
	if r.Status != StatusPending {
		return ApprovalRequest{}, ErrInvalidTransition
	}
	now := s.clock().UTC()
	if r.ExpiresAt != nil && !r.ExpiresAt.After(now) {
		r.Status = StatusExpired
		r.DecidedAt = &now
		if _, uerr := s.store.UpdateRequest(ctx, r); uerr == nil {
			s.publish(ctx, EventExpired, r)
		}
		return ApprovalRequest{}, ErrExpired
	}
	if len(editedArgs) > 0 && !json.Valid(editedArgs) {
		return ApprovalRequest{}, fmt.Errorf("%w: edited_arguments must be valid JSON", ErrInvalidInput)
	}
	if decidedBy == "" {
		if actor, ok := identity.FromContext(ctx); ok {
			decidedBy = actor.ID
		}
	}
	r.Status = StatusApproved
	r.DecidedBy = strings.TrimSpace(decidedBy)
	r.DecisionNote = strings.TrimSpace(note)
	if len(editedArgs) > 0 {
		r.EditedArguments = cloneRawJSON(editedArgs)
	}
	r.DecidedAt = &now

	updated, err := s.store.UpdateRequest(ctx, r)
	if err != nil {
		return ApprovalRequest{}, err
	}
	s.publish(ctx, EventApproved, updated)
	return updated, nil
}

// Reject transitions a pending request to rejected with a reason.
func (s *Service) Reject(ctx context.Context, id, decidedBy, reason string) (ApprovalRequest, error) {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return ApprovalRequest{}, err
	}
	r, err := s.store.GetRequest(ctx, tenantID, strings.TrimSpace(id))
	if err != nil {
		return ApprovalRequest{}, err
	}
	if r.Status != StatusPending {
		return ApprovalRequest{}, ErrInvalidTransition
	}
	if decidedBy == "" {
		if actor, ok := identity.FromContext(ctx); ok {
			decidedBy = actor.ID
		}
	}
	now := s.clock().UTC()
	r.Status = StatusRejected
	r.DecidedBy = strings.TrimSpace(decidedBy)
	r.DecisionNote = strings.TrimSpace(reason)
	r.DecidedAt = &now

	updated, err := s.store.UpdateRequest(ctx, r)
	if err != nil {
		return ApprovalRequest{}, err
	}
	s.publish(ctx, EventRejected, updated)
	return updated, nil
}

// ExpireOverdue transitions all overdue pending requests in the current tenant to expired.
func (s *Service) ExpireOverdue(ctx context.Context) (int64, error) {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return 0, err
	}
	now := s.clock().UTC()
	expired, err := s.store.ExpireOverdue(ctx, tenantID, now)
	if err != nil {
		return 0, err
	}
	for _, r := range expired {
		s.publish(ctx, EventExpired, r)
	}
	return int64(len(expired)), nil
}

// MarkExecuted records the outcome of executing an approved request.
func (s *Service) MarkExecuted(ctx context.Context, id string, result json.RawMessage, execErr error) (ApprovalRequest, error) {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return ApprovalRequest{}, err
	}
	r, err := s.store.GetRequest(ctx, tenantID, strings.TrimSpace(id))
	if err != nil {
		return ApprovalRequest{}, err
	}
	if r.Status != StatusApproved {
		return ApprovalRequest{}, ErrInvalidTransition
	}
	now := s.clock().UTC()
	if execErr != nil {
		r.Status = StatusFailed
		r.ExecutionError = execErr.Error()
	} else {
		r.Status = StatusExecuted
		r.ExecutionResult = cloneRawJSON(result)
	}
	r.ExecutedAt = &now

	updated, err := s.store.UpdateRequest(ctx, r)
	if err != nil {
		return ApprovalRequest{}, err
	}
	s.publish(ctx, EventExecuted, updated)
	return updated, nil
}

func (s *Service) publish(ctx context.Context, topic string, r ApprovalRequest) {
	if s.bus == nil {
		return
	}
	_, _ = s.bus.Publish(ctx, topic, r, events.WithEventType(topic))
}

func generateID(prefix string) string {
	var b [12]byte
	if _, err := rand.Read(b[:]); err != nil {
		return fmt.Sprintf("%s%d", prefix, time.Now().UnixNano())
	}
	return prefix + hex.EncodeToString(b[:])
}
