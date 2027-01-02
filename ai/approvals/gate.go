package approvals

import (
	"context"
	"encoding/json"
)

// ApprovalGate is a helper designed to plug into ai/agents tool execution flows.
// It evaluates tenant/agent/tool policies and either allows execution immediately,
// denies execution with ErrDeniedByPolicy, or enqueues a pending ApprovalRequest.
type ApprovalGate struct {
	svc *Service
}

// NewApprovalGate returns an ApprovalGate backed by svc.
func NewApprovalGate(svc *Service) *ApprovalGate {
	return &ApprovalGate{svc: svc}
}

// CheckOrRequest evaluates the policy for (agentID, toolName).
//   - PolicyAutoApprove: returns GateResult{Allowed: true, Decision: PolicyAutoApprove, Effective: args}, nil.
//   - PolicyDeny: returns GateResult{Allowed: false, Decision: PolicyDeny}, ErrDeniedByPolicy.
//   - PolicyRequireApproval: creates a pending ApprovalRequest and returns
//     GateResult{Allowed: false, Decision: PolicyRequireApproval, Pending: true, Request: &req}, nil.
func (g *ApprovalGate) CheckOrRequest(
	ctx context.Context,
	agentID, sessionID, toolName, serverName, summary string,
	args json.RawMessage,
) (GateResult, error) {
	decision, matched, err := g.svc.EvaluatePolicy(ctx, agentID, toolName)
	if err != nil {
		return GateResult{}, err
	}

	switch decision {
	case PolicyAutoApprove:
		return GateResult{
			Allowed:   true,
			Decision:  PolicyAutoApprove,
			Effective: cloneRawJSON(args),
		}, nil

	case PolicyDeny:
		return GateResult{
			Allowed:  false,
			Decision: PolicyDeny,
		}, ErrDeniedByPolicy

	default:
		req := ApprovalRequest{
			AgentID:    agentID,
			SessionID:  sessionID,
			ToolName:   toolName,
			ServerName: serverName,
			Summary:    summary,
			Arguments:  cloneRawJSON(args),
		}
		if matched != nil && matched.ExpiresAfter > 0 {
			exp := g.svc.clock().UTC().Add(matched.ExpiresAfter)
			req.ExpiresAt = &exp
		}
		created, err := g.svc.RequestApproval(ctx, req)
		if err != nil {
			return GateResult{}, err
		}
		return GateResult{
			Allowed:  false,
			Decision: PolicyRequireApproval,
			Pending:  true,
			Request:  &created,
		}, nil
	}
}
