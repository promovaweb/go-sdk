package clickup

import (
	"context"
	"net/http"
	"net/url"
)

// ChecklistsService provides operations for ClickUp Checklists endpoints.
type ChecklistsService struct {
	// client is the parent ClickUp API client.
	client *Client
}

// ChecklistsUpdateRequest represents a ClickUp API Checklists object.
type ChecklistsUpdateRequest struct {
	// Name is the name field.
	Name *string `json:"name,omitempty"`
	// Position: Position refers to the order of appearance of checklists on a task.\ \ To set a checklist to appear at the top of the...
	Position *int64 `json:"position,omitempty"`
}

// ChecklistsCreateItemRequest represents a ClickUp API Checklists object.
type ChecklistsCreateItemRequest struct {
	// Name is the name field.
	Name *string `json:"name,omitempty"`
	// Assignee is the assignee field.
	Assignee *int64 `json:"assignee,omitempty"`
}

// ChecklistsUpdateItemRequest represents a ClickUp API Checklists object.
type ChecklistsUpdateItemRequest struct {
	// Name is the name field.
	Name *string `json:"name,omitempty"`
	// Assignee is the assignee field.
	Assignee *string `json:"assignee,omitempty"`
	// Resolved is the resolved field.
	Resolved *bool `json:"resolved,omitempty"`
	// Parent: To nest a checklist item under another checklist item, include the other item's `checklist_item_id`.
	Parent *string `json:"parent,omitempty"`
}

// ChecklistsCreateOptions holds optional query parameters for [ChecklistsService.Create].
type ChecklistsCreateOptions struct {
	// CustomTaskIDs configures custom task ID resolution (requires TeamID when enabled).
	CustomTaskIDOptions
}

// toQuery validates and encodes o into URL query values.
func (o *ChecklistsCreateOptions) toQuery() (url.Values, error) {
	if o == nil {
		return nil, nil
	}
	q := url.Values{}
	if err := o.applyQuery(q); err != nil {
		return nil, err
	}
	return q, nil
}

// Create calls POST /v2/task/{task_id}/checklist (Create Checklist).
func (s *ChecklistsService) Create(ctx context.Context, taskID string, req FoldersUpdateRequest, opts *ChecklistsCreateOptions) (ChecklistResponse, *Response, error) {
	q, err := opts.toQuery()
	if err != nil {
		var zero ChecklistResponse
		return zero, nil, err
	}
	var out ChecklistResponse
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: v2Path("task", taskID, "checklist"),
		query:        q,
		body:         req,
	}, &out)
	return out, resp, err
}

// Update calls PUT /v2/checklist/{checklist_id} (Edit Checklist).
func (s *ChecklistsService) Update(ctx context.Context, checklistID string, req ChecklistsUpdateRequest) (ChecklistResponse, *Response, error) {
	var out ChecklistResponse
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPut,
		pathSegments: v2Path("checklist", checklistID),
		body:         req,
	}, &out)
	return out, resp, err
}

// Delete calls DELETE /v2/checklist/{checklist_id} (Delete Checklist).
// Warning: destructive operation that deletes or merges data; never retried automatically.
func (s *ChecklistsService) Delete(ctx context.Context, checklistID string) (*Response, error) {
	return s.client.do(ctx, requestOptions{
		method:       http.MethodDelete,
		pathSegments: v2Path("checklist", checklistID),
	}, nil)
}

// CreateItem calls POST /v2/checklist/{checklist_id}/checklist_item (Create Checklist Item).
func (s *ChecklistsService) CreateItem(ctx context.Context, checklistID string, req ChecklistsCreateItemRequest) (ChecklistResponse, *Response, error) {
	var out ChecklistResponse
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: v2Path("checklist", checklistID, "checklist_item"),
		body:         req,
	}, &out)
	return out, resp, err
}

// UpdateItem calls PUT /v2/checklist/{checklist_id}/checklist_item/{checklist_item_id} (Edit Checklist Item).
func (s *ChecklistsService) UpdateItem(ctx context.Context, checklistID string, checklistItemID string, req ChecklistsUpdateItemRequest) (ChecklistResponse, *Response, error) {
	var out ChecklistResponse
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPut,
		pathSegments: v2Path("checklist", checklistID, "checklist_item", checklistItemID),
		body:         req,
	}, &out)
	return out, resp, err
}

// DeleteItem calls DELETE /v2/checklist/{checklist_id}/checklist_item/{checklist_item_id} (Delete Checklist Item).
// Warning: destructive operation that deletes or merges data; never retried automatically.
func (s *ChecklistsService) DeleteItem(ctx context.Context, checklistID string, checklistItemID string) (*Response, error) {
	return s.client.do(ctx, requestOptions{
		method:       http.MethodDelete,
		pathSegments: v2Path("checklist", checklistID, "checklist_item", checklistItemID),
	}, nil)
}
