package approvals

import (
	"encoding/json"
	"errors"
	"path"
	"strings"
	"time"
)

// Domain event topics published to runtime/events.
const (
	EventRequested = "ai.approval.requested"
	EventApproved  = "ai.approval.approved"
	EventRejected  = "ai.approval.rejected"
	EventExpired   = "ai.approval.expired"
	EventExecuted  = "ai.approval.executed"
)

// Sentinel errors returned by the approvals package.
var (
	ErrNotFound          = errors.New("approvals: request or policy not found")
	ErrInvalidTransition = errors.New("approvals: invalid status transition")
	ErrDeniedByPolicy    = errors.New("approvals: tool execution denied by policy")
	ErrExpired           = errors.New("approvals: approval request has expired")
	ErrInvalidInput      = errors.New("approvals: invalid input")
	ErrNilDB             = errors.New("approvals: nil sql.DB")
)

// PolicyDecision defines how a tool invocation is handled by the gate.
type PolicyDecision string

const (
	PolicyAutoApprove     PolicyDecision = "auto_approve"
	PolicyRequireApproval PolicyDecision = "require_approval"
	PolicyDeny            PolicyDecision = "deny"
)

// Valid reports whether d is a recognized PolicyDecision.
func (d PolicyDecision) Valid() bool {
	switch d {
	case PolicyAutoApprove, PolicyRequireApproval, PolicyDeny:
		return true
	default:
		return false
	}
}

// ToolPolicy configures the approval decision for a tenant/agent/tool pattern.
// Wildcards such as "stripe_*", "asaas_create_*", and "*" are supported.
type ToolPolicy struct {
	ID           string         `json:"id"`
	TenantID     string         `json:"tenant_id"`
	AgentID      string         `json:"agent_id,omitempty"`
	ToolPattern  string         `json:"tool_pattern"`
	Decision     PolicyDecision `json:"decision"`
	ExpiresAfter time.Duration  `json:"expires_after,omitempty"`
	Description  string         `json:"description,omitempty"`
	CreatedAt    time.Time      `json:"created_at"`
	UpdatedAt    time.Time      `json:"updated_at"`
}

// ApprovalStatus represents the lifecycle state of an ApprovalRequest.
type ApprovalStatus string

const (
	StatusPending  ApprovalStatus = "pending"
	StatusApproved ApprovalStatus = "approved"
	StatusRejected ApprovalStatus = "rejected"
	StatusExpired  ApprovalStatus = "expired"
	StatusExecuted ApprovalStatus = "executed"
	StatusFailed   ApprovalStatus = "failed"
)

// Valid reports whether s is a recognized ApprovalStatus.
func (s ApprovalStatus) Valid() bool {
	switch s {
	case StatusPending, StatusApproved, StatusRejected, StatusExpired, StatusExecuted, StatusFailed:
		return true
	default:
		return false
	}
}

// ApprovalRequest represents a persisted human-in-the-loop approval request.
type ApprovalRequest struct {
	ID              string          `json:"id"`
	TenantID        string          `json:"tenant_id"`
	AgentID         string          `json:"agent_id"`
	SessionID       string          `json:"session_id,omitempty"`
	ToolName        string          `json:"tool_name"`
	ServerName      string          `json:"server_name,omitempty"`
	Summary         string          `json:"summary"`
	Arguments       json.RawMessage `json:"arguments,omitempty"`
	EditedArguments json.RawMessage `json:"edited_arguments,omitempty"`
	Status          ApprovalStatus  `json:"status"`
	RequestedBy     string          `json:"requested_by,omitempty"`
	DecidedBy       string          `json:"decided_by,omitempty"`
	DecisionNote    string          `json:"decision_note,omitempty"`
	ExecutionResult json.RawMessage `json:"execution_result,omitempty"`
	ExecutionError  string          `json:"execution_error,omitempty"`
	ExpiresAt       *time.Time      `json:"expires_at,omitempty"`
	CreatedAt       time.Time       `json:"created_at"`
	DecidedAt       *time.Time      `json:"decided_at,omitempty"`
	ExecutedAt      *time.Time      `json:"executed_at,omitempty"`
}

// EffectiveArguments returns EditedArguments when present, otherwise Arguments.
func (r ApprovalRequest) EffectiveArguments() json.RawMessage {
	if len(r.EditedArguments) > 0 {
		return r.EditedArguments
	}
	return r.Arguments
}

// ListFilter narrows approval request queries.
type ListFilter struct {
	AgentID   string
	SessionID string
	ToolName  string
	Status    ApprovalStatus
	Limit     int
	Offset    int
}

// GateResult is returned by ApprovalGate.CheckOrRequest.
type GateResult struct {
	Allowed   bool             `json:"allowed"`
	Decision  PolicyDecision   `json:"decision"`
	Pending   bool             `json:"pending"`
	Request   *ApprovalRequest `json:"request,omitempty"`
	Effective json.RawMessage  `json:"effective_arguments,omitempty"`
}

// MatchToolPattern reports whether toolName matches pattern.
// Supports exact matches, "*", and glob patterns such as "stripe_*" or "asaas_create_*".
func MatchToolPattern(pattern, toolName string) bool {
	pattern = strings.TrimSpace(pattern)
	toolName = strings.TrimSpace(toolName)
	if pattern == "" || toolName == "" {
		return false
	}
	if pattern == "*" || pattern == toolName {
		return true
	}
	matched, err := path.Match(pattern, toolName)
	if err == nil && matched {
		return true
	}
	if strings.HasSuffix(pattern, "*") {
		prefix := strings.TrimSuffix(pattern, "*")
		return strings.HasPrefix(toolName, prefix)
	}
	return false
}

func cloneRawJSON(in json.RawMessage) json.RawMessage {
	if in == nil {
		return nil
	}
	cp := make(json.RawMessage, len(in))
	copy(cp, in)
	return cp
}

func cloneTimePtr(t *time.Time) *time.Time {
	if t == nil {
		return nil
	}
	cp := *t
	return &cp
}

func cloneRequest(r ApprovalRequest) ApprovalRequest {
	r.Arguments = cloneRawJSON(r.Arguments)
	r.EditedArguments = cloneRawJSON(r.EditedArguments)
	r.ExecutionResult = cloneRawJSON(r.ExecutionResult)
	r.ExpiresAt = cloneTimePtr(r.ExpiresAt)
	r.DecidedAt = cloneTimePtr(r.DecidedAt)
	r.ExecutedAt = cloneTimePtr(r.ExecutedAt)
	return r
}
