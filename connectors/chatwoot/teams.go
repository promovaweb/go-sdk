package chatwoot

import (
	"context"
	"encoding/json"
	"net/http"
)

// TeamsService handles Application API team and team member endpoints
// (/api/v1/accounts/{account_id}/teams).
type TeamsService struct {
	// transport executes authenticated Application API HTTP requests.
	transport *transport
}

// Team represents a Chatwoot support or sales team.
type Team struct {
	// ID is the team identifier.
	ID int64 `json:"id"`
	// AccountID is the owning account identifier.
	AccountID int64 `json:"account_id,omitempty"`
	// Name is the team name.
	Name string `json:"name"`
	// Description describes the team's responsibility.
	Description string `json:"description,omitempty"`
	// AllowAutoAssign reports whether conversations auto-assign within the team.
	AllowAutoAssign bool `json:"allow_auto_assign,omitempty"`
	// Icon is the optional team icon identifier.
	Icon string `json:"icon,omitempty"`
	// IconColor is the optional hex color for the team icon.
	IconColor string `json:"icon_color,omitempty"`
	// IsMember reports whether the authenticated user belongs to this team.
	IsMember bool `json:"is_member,omitempty"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes known [Team] fields and preserves unknown JSON keys in Extra.
func (t *Team) UnmarshalJSON(data []byte) error {
	type alias Team
	return unmarshalWithExtra(data, (*alias)(t), &t.Extra)
}

// MarshalJSON encodes known [Team] fields merged with unknown fields preserved in Extra.
func (t Team) MarshalJSON() ([]byte, error) {
	type alias Team
	return marshalWithExtra(alias(t), t.Extra)
}

// TeamCreate holds input fields for [TeamsService.Create].
type TeamCreate struct {
	// Name is the team name.
	Name string `json:"name"`
	// Description is an optional description.
	Description *string `json:"description,omitempty"`
	// AllowAutoAssign enables auto-assignment within the team.
	AllowAutoAssign *bool `json:"allow_auto_assign,omitempty"`
	// Icon sets an optional team icon.
	Icon *string `json:"icon,omitempty"`
	// IconColor sets an optional team icon hex color.
	IconColor *string `json:"icon_color,omitempty"`
}

// TeamUpdate holds partial update fields for [TeamsService.Update].
type TeamUpdate struct {
	// Name updates the team name.
	Name *string `json:"name,omitempty"`
	// Description updates the team description.
	Description *string `json:"description,omitempty"`
	// AllowAutoAssign updates auto-assignment behavior.
	AllowAutoAssign *bool `json:"allow_auto_assign,omitempty"`
	// Icon updates the team icon.
	Icon *string `json:"icon,omitempty"`
	// IconColor updates the team icon hex color.
	IconColor *string `json:"icon_color,omitempty"`
}

// List lists all teams in accountID (GET /api/v1/accounts/{account_id}/teams).
func (s *TeamsService) List(ctx context.Context, accountID int64) ([]Team, *Response, error) {
	accSeg, err := formatID("account_id", accountID)
	if err != nil {
		return nil, nil, err
	}
	var out []Team
	resp, err := s.transport.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"api", "v1", "accounts", accSeg, "teams"},
	}, &out)
	if err != nil {
		return nil, resp, err
	}
	return out, resp, nil
}

// Create creates a new team in accountID (POST /api/v1/accounts/{account_id}/teams).
// This write operation is never retried automatically on failure.
func (s *TeamsService) Create(ctx context.Context, accountID int64, in TeamCreate) (Team, *Response, error) {
	accSeg, err := formatID("account_id", accountID)
	if err != nil {
		return Team{}, nil, err
	}
	var out Team
	resp, err := s.transport.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"api", "v1", "accounts", accSeg, "teams"},
		body:         in,
	}, &out)
	if err != nil {
		return Team{}, resp, err
	}
	return out, resp, nil
}

// Get retrieves details of teamID (GET /api/v1/accounts/{account_id}/teams/{team_id}).
func (s *TeamsService) Get(ctx context.Context, accountID, teamID int64) (Team, *Response, error) {
	accSeg, err := formatID("account_id", accountID)
	if err != nil {
		return Team{}, nil, err
	}
	teamSeg, err := formatID("team_id", teamID)
	if err != nil {
		return Team{}, nil, err
	}
	var out Team
	resp, err := s.transport.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"api", "v1", "accounts", accSeg, "teams", teamSeg},
	}, &out)
	if err != nil {
		return Team{}, resp, err
	}
	return out, resp, nil
}

// Update modifies teamID (PATCH /api/v1/accounts/{account_id}/teams/{team_id}).
// This write operation is never retried automatically on failure.
func (s *TeamsService) Update(ctx context.Context, accountID, teamID int64, in TeamUpdate) (Team, *Response, error) {
	accSeg, err := formatID("account_id", accountID)
	if err != nil {
		return Team{}, nil, err
	}
	teamSeg, err := formatID("team_id", teamID)
	if err != nil {
		return Team{}, nil, err
	}
	var out Team
	resp, err := s.transport.do(ctx, requestOptions{
		method:       http.MethodPatch,
		pathSegments: []string{"api", "v1", "accounts", accSeg, "teams", teamSeg},
		body:         in,
	}, &out)
	if err != nil {
		return Team{}, resp, err
	}
	return out, resp, nil
}

// Delete removes teamID from accountID (DELETE /api/v1/accounts/{account_id}/teams/{team_id}).
// WARNING: This destructive operation permanently removes the team and is never
// retried automatically on failure.
func (s *TeamsService) Delete(ctx context.Context, accountID, teamID int64) (*Response, error) {
	accSeg, err := formatID("account_id", accountID)
	if err != nil {
		return nil, err
	}
	teamSeg, err := formatID("team_id", teamID)
	if err != nil {
		return nil, err
	}
	return s.transport.do(ctx, requestOptions{
		method:       http.MethodDelete,
		pathSegments: []string{"api", "v1", "accounts", accSeg, "teams", teamSeg},
	}, nil)
}

// ListMembers lists agents belonging to teamID
// (GET /api/v1/accounts/{account_id}/teams/{team_id}/team_members).
func (s *TeamsService) ListMembers(ctx context.Context, accountID, teamID int64) ([]Agent, *Response, error) {
	accSeg, err := formatID("account_id", accountID)
	if err != nil {
		return nil, nil, err
	}
	teamSeg, err := formatID("team_id", teamID)
	if err != nil {
		return nil, nil, err
	}
	var out []Agent
	resp, err := s.transport.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"api", "v1", "accounts", accSeg, "teams", teamSeg, "team_members"},
	}, &out)
	if err != nil {
		return nil, resp, err
	}
	return out, resp, nil
}

// AddMembers adds agents to teamID
// (POST /api/v1/accounts/{account_id}/teams/{team_id}/team_members).
// This write operation is never retried automatically on failure.
func (s *TeamsService) AddMembers(ctx context.Context, accountID, teamID int64, userIDs []int64) ([]Agent, *Response, error) {
	accSeg, err := formatID("account_id", accountID)
	if err != nil {
		return nil, nil, err
	}
	teamSeg, err := formatID("team_id", teamID)
	if err != nil {
		return nil, nil, err
	}
	var out []Agent
	resp, err := s.transport.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"api", "v1", "accounts", accSeg, "teams", teamSeg, "team_members"},
		body:         map[string][]int64{"user_ids": userIDs},
	}, &out)
	if err != nil {
		return nil, resp, err
	}
	return out, resp, nil
}

// UpdateMembers replaces the agents belonging to teamID
// (PATCH /api/v1/accounts/{account_id}/teams/{team_id}/team_members).
// This write operation is never retried automatically on failure.
func (s *TeamsService) UpdateMembers(ctx context.Context, accountID, teamID int64, userIDs []int64) ([]Agent, *Response, error) {
	accSeg, err := formatID("account_id", accountID)
	if err != nil {
		return nil, nil, err
	}
	teamSeg, err := formatID("team_id", teamID)
	if err != nil {
		return nil, nil, err
	}
	var out []Agent
	resp, err := s.transport.do(ctx, requestOptions{
		method:       http.MethodPatch,
		pathSegments: []string{"api", "v1", "accounts", accSeg, "teams", teamSeg, "team_members"},
		body:         map[string][]int64{"user_ids": userIDs},
	}, &out)
	if err != nil {
		return nil, resp, err
	}
	return out, resp, nil
}

// RemoveMembers removes agents from teamID
// (DELETE /api/v1/accounts/{account_id}/teams/{team_id}/team_members).
// WARNING: This destructive operation removes team memberships and is never
// retried automatically on failure.
func (s *TeamsService) RemoveMembers(ctx context.Context, accountID, teamID int64, userIDs []int64) (*Response, error) {
	accSeg, err := formatID("account_id", accountID)
	if err != nil {
		return nil, err
	}
	teamSeg, err := formatID("team_id", teamID)
	if err != nil {
		return nil, err
	}
	return s.transport.do(ctx, requestOptions{
		method:       http.MethodDelete,
		pathSegments: []string{"api", "v1", "accounts", accSeg, "teams", teamSeg, "team_members"},
		body:         map[string][]int64{"user_ids": userIDs},
	}, nil)
}
