package chatwoot

import (
	"context"
	"encoding/json"
	"net/http"
)

// AgentsService handles Application API agent endpoints
// (/api/v1/accounts/{account_id}/agents).
type AgentsService struct {
	// transport executes authenticated Application API HTTP requests.
	transport *transport
}

// Agent represents a Chatwoot account agent.
type Agent struct {
	// ID is the user/agent identifier.
	ID int64 `json:"id"`
	// AccountID is the owning account identifier.
	AccountID int64 `json:"account_id,omitempty"`
	// Name is the agent's full name.
	Name string `json:"name"`
	// AvailableName is the public display name.
	AvailableName string `json:"available_name,omitempty"`
	// Email is the agent's email address.
	Email string `json:"email,omitempty"`
	// Role is the agent's role ("agent" or "administrator").
	Role AgentRole `json:"role,omitempty"`
	// AvailabilityStatus is the current availability ("online", "busy", "offline").
	AvailabilityStatus AvailabilityStatus `json:"availability_status,omitempty"`
	// AutoOffline reports whether auto-offline is enabled.
	AutoOffline bool `json:"auto_offline,omitempty"`
	// Confirmed reports whether the agent confirmed their email.
	Confirmed bool `json:"confirmed,omitempty"`
	// Thumbnail is the avatar image URL.
	Thumbnail string `json:"thumbnail,omitempty"`
	// CustomRoleID is the assigned custom enterprise role identifier when present.
	CustomRoleID *int64 `json:"custom_role_id,omitempty"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes known [Agent] fields and preserves unknown JSON keys in Extra.
func (a *Agent) UnmarshalJSON(data []byte) error {
	type alias Agent
	return unmarshalWithExtra(data, (*alias)(a), &a.Extra)
}

// MarshalJSON encodes known [Agent] fields merged with unknown fields preserved in Extra.
func (a Agent) MarshalJSON() ([]byte, error) {
	type alias Agent
	return marshalWithExtra(alias(a), a.Extra)
}

// AgentCreate holds input fields for [AgentsService.Create].
type AgentCreate struct {
	// Name is the agent's full name.
	Name string `json:"name"`
	// Email is the agent's email address.
	Email string `json:"email"`
	// Role is "agent" or "administrator".
	Role AgentRole `json:"role"`
	// Availability sets the initial availability status ("available", "busy", "offline").
	Availability AvailabilityStatus `json:"availability,omitempty"`
	// AvailabilityStatus sets the initial availability status.
	AvailabilityStatus AvailabilityStatus `json:"availability_status,omitempty"`
	// AutoOffline enables or disables auto-offline.
	AutoOffline *bool `json:"auto_offline,omitempty"`
	// CustomRoleID assigns a custom enterprise role identifier when set.
	CustomRoleID *int64 `json:"custom_role_id,omitempty"`
}

// AgentUpdate holds partial update fields for [AgentsService.Update].
type AgentUpdate struct {
	// Role updates the agent's role.
	Role *AgentRole `json:"role,omitempty"`
	// Availability updates the agent's availability status.
	Availability *AvailabilityStatus `json:"availability,omitempty"`
	// AutoOffline updates the auto-offline setting.
	AutoOffline *bool `json:"auto_offline,omitempty"`
	// CustomRoleID updates the custom role identifier.
	CustomRoleID *int64 `json:"custom_role_id,omitempty"`
}

// List lists all agents in accountID (GET /api/v1/accounts/{account_id}/agents).
func (s *AgentsService) List(ctx context.Context, accountID int64) ([]Agent, *Response, error) {
	accSeg, err := formatID("account_id", accountID)
	if err != nil {
		return nil, nil, err
	}
	var out []Agent
	resp, err := s.transport.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"api", "v1", "accounts", accSeg, "agents"},
	}, &out)
	if err != nil {
		return nil, resp, err
	}
	return out, resp, nil
}

// Create adds a new agent to accountID (POST /api/v1/accounts/{account_id}/agents).
// This write operation is never retried automatically on failure.
func (s *AgentsService) Create(ctx context.Context, accountID int64, in AgentCreate) (Agent, *Response, error) {
	accSeg, err := formatID("account_id", accountID)
	if err != nil {
		return Agent{}, nil, err
	}
	var out Agent
	resp, err := s.transport.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"api", "v1", "accounts", accSeg, "agents"},
		body:         in,
	}, &out)
	if err != nil {
		return Agent{}, resp, err
	}
	return out, resp, nil
}

// Update modifies agentID in accountID (PATCH /api/v1/accounts/{account_id}/agents/{id}).
// This write operation is never retried automatically on failure.
func (s *AgentsService) Update(ctx context.Context, accountID, agentID int64, in AgentUpdate) (Agent, *Response, error) {
	accSeg, err := formatID("account_id", accountID)
	if err != nil {
		return Agent{}, nil, err
	}
	idSeg, err := formatID("agent_id", agentID)
	if err != nil {
		return Agent{}, nil, err
	}
	var out Agent
	resp, err := s.transport.do(ctx, requestOptions{
		method:       http.MethodPatch,
		pathSegments: []string{"api", "v1", "accounts", accSeg, "agents", idSeg},
		body:         in,
	}, &out)
	if err != nil {
		return Agent{}, resp, err
	}
	return out, resp, nil
}

// Delete removes agentID from accountID (DELETE /api/v1/accounts/{account_id}/agents/{id}).
// WARNING: This destructive operation revokes account membership for the agent
// and is never retried automatically on failure.
func (s *AgentsService) Delete(ctx context.Context, accountID, agentID int64) (*Response, error) {
	accSeg, err := formatID("account_id", accountID)
	if err != nil {
		return nil, err
	}
	idSeg, err := formatID("agent_id", agentID)
	if err != nil {
		return nil, err
	}
	return s.transport.do(ctx, requestOptions{
		method:       http.MethodDelete,
		pathSegments: []string{"api", "v1", "accounts", accSeg, "agents", idSeg},
	}, nil)
}
