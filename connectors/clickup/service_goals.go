package clickup

import (
	"context"
	"net/http"
	"net/url"
	"strconv"
)

// GoalsService provides operations for ClickUp Goals endpoints.
type GoalsService struct {
	// client is the parent ClickUp API client.
	client *Client
}

// GoalsCreateRequest represents a ClickUp API Goals object.
type GoalsCreateRequest struct {
	// Name is the name field.
	Name string `json:"name,omitempty"`
	// DueDate is the due_date field.
	DueDate EpochMillis `json:"due_date,omitempty"`
	// Description is the description field.
	Description string `json:"description,omitempty"`
	// MultipleOwners is the multiple_owners field.
	MultipleOwners bool `json:"multiple_owners,omitempty"`
	// Owners: Array of user IDs.
	Owners []int64 `json:"owners,omitempty"`
	// Color is the color field.
	Color string `json:"color,omitempty"`
}

// GoalsUpdateRequest represents a ClickUp API Goals object.
type GoalsUpdateRequest struct {
	// Name is the name field.
	Name string `json:"name,omitempty"`
	// DueDate is the due_date field.
	DueDate EpochMillis `json:"due_date,omitempty"`
	// Description is the description field.
	Description string `json:"description,omitempty"`
	// RemOwners: Array of user IDs.
	RemOwners []int64 `json:"rem_owners,omitempty"`
	// AddOwners: Array of user IDs.
	AddOwners []int64 `json:"add_owners,omitempty"`
	// Color is the color field.
	Color string `json:"color,omitempty"`
}

// GoalsCreateKeyResultRequest represents a ClickUp API Goals object.
type GoalsCreateKeyResultRequest struct {
	// Name is the name field.
	Name string `json:"name,omitempty"`
	// Owners is the owners field.
	Owners []int64 `json:"owners,omitempty"`
	// Type: Target (key result) types include: `number`, `currency`, `boolean`, `percentage`, or `automatic`.
	Type string `json:"type,omitempty"`
	// StepsStart is the steps_start field.
	StepsStart int64 `json:"steps_start,omitempty"`
	// StepsEnd is the steps_end field.
	StepsEnd int64 `json:"steps_end,omitempty"`
	// Unit is the unit field.
	Unit string `json:"unit,omitempty"`
	// TaskIDs: Enter an array of task IDs to link this target with one or more tasks.
	TaskIDs []string `json:"task_ids,omitempty"`
	// ListIDs: Enter an array of List IDs to link this target with one or more Lists.
	ListIDs []string `json:"list_ids,omitempty"`
}

// GoalsUpdateKeyResultRequest represents a ClickUp API Goals object.
type GoalsUpdateKeyResultRequest struct {
	// StepsCurrent is the steps_current field.
	StepsCurrent int64 `json:"steps_current,omitempty"`
	// Note is the note field.
	Note string `json:"note,omitempty"`
}

// GoalsListOptions holds optional query parameters for [GoalsService.List].
type GoalsListOptions struct {
	// IncludeCompleted sets the include_completed query parameter.
	IncludeCompleted *bool
}

// toQuery encodes o into URL query values.
func (o *GoalsListOptions) toQuery() url.Values {
	if o == nil {
		return nil
	}
	q := url.Values{}
	if o.IncludeCompleted != nil {
		q.Set("include_completed", strconv.FormatBool(*o.IncludeCompleted))
	}
	return q
}

// List calls GET /v2/team/{team_id}/goal (Get Goals).
// ClickUp v2 refers to Workspaces as teams in the URL path.
func (s *GoalsService) List(ctx context.Context, workspaceID string, opts *GoalsListOptions) (GoalsListResponse, *Response, error) {
	q := opts.toQuery()
	var out GoalsListResponse
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: v2Path("team", workspaceID, "goal"),
		query:        q,
	}, &out)
	return out, resp, err
}

// Create calls POST /v2/team/{team_id}/goal (Create Goal).
// ClickUp v2 refers to Workspaces as teams in the URL path.
func (s *GoalsService) Create(ctx context.Context, workspaceID string, req GoalsCreateRequest) (GoalResponse, *Response, error) {
	var out GoalResponse
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: v2Path("team", workspaceID, "goal"),
		body:         req,
	}, &out)
	return out, resp, err
}

// Get calls GET /v2/goal/{goal_id} (Get Goal).
func (s *GoalsService) Get(ctx context.Context, goalID string) (GoalResponse, *Response, error) {
	var out GoalResponse
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: v2Path("goal", goalID),
	}, &out)
	return out, resp, err
}

// Update calls PUT /v2/goal/{goal_id} (Update Goal).
func (s *GoalsService) Update(ctx context.Context, goalID string, req GoalsUpdateRequest) (GoalResponse, *Response, error) {
	var out GoalResponse
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPut,
		pathSegments: v2Path("goal", goalID),
		body:         req,
	}, &out)
	return out, resp, err
}

// Delete calls DELETE /v2/goal/{goal_id} (Delete Goal).
// Warning: destructive operation that deletes or merges data; never retried automatically.
func (s *GoalsService) Delete(ctx context.Context, goalID string) (*Response, error) {
	return s.client.do(ctx, requestOptions{
		method:       http.MethodDelete,
		pathSegments: v2Path("goal", goalID),
	}, nil)
}

// CreateKeyResult calls POST /v2/goal/{goal_id}/key_result (Create Key Result).
func (s *GoalsService) CreateKeyResult(ctx context.Context, goalID string, req GoalsCreateKeyResultRequest) (KeyResultResponse, *Response, error) {
	var out KeyResultResponse
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: v2Path("goal", goalID, "key_result"),
		body:         req,
	}, &out)
	return out, resp, err
}

// UpdateKeyResult calls PUT /v2/key_result/{key_result_id} (Edit Key Result).
func (s *GoalsService) UpdateKeyResult(ctx context.Context, keyResultID string, req GoalsUpdateKeyResultRequest) (KeyResultResponse, *Response, error) {
	var out KeyResultResponse
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPut,
		pathSegments: v2Path("key_result", keyResultID),
		body:         req,
	}, &out)
	return out, resp, err
}

// DeleteKeyResult calls DELETE /v2/key_result/{key_result_id} (Delete Key Result).
// Warning: destructive operation that deletes or merges data; never retried automatically.
func (s *GoalsService) DeleteKeyResult(ctx context.Context, keyResultID string) (*Response, error) {
	return s.client.do(ctx, requestOptions{
		method:       http.MethodDelete,
		pathSegments: v2Path("key_result", keyResultID),
	}, nil)
}
