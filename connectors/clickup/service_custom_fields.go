package clickup

import (
	"context"
	"net/http"
	"net/url"
	"strconv"
)

// CustomFieldsService provides operations for ClickUp CustomFields endpoints.
type CustomFieldsService struct {
	// client is the parent ClickUp API client.
	client *Client
}

// CustomFieldsSetValueRequestValueOptions represents a ClickUp API CustomFields object.
type CustomFieldsSetValueRequestValueOptions struct {
	// Time is the time field.
	Time bool `json:"time,omitempty"`
}

// CustomFieldsSetValueRequest represents a ClickUp API CustomFields object.
type CustomFieldsSetValueRequest struct {
	// Value is the value field.
	Value any `json:"value,omitempty"`
	// ValueOptions is the value_options field.
	ValueOptions CustomFieldsSetValueRequestValueOptions `json:"value_options,omitzero"`
}

// CustomFieldsListForListOptions holds optional query parameters for [CustomFieldsService.ListForList].
type CustomFieldsListForListOptions struct {
	// IncludeAppliedObjects sets the include_applied_objects query parameter.
	IncludeAppliedObjects *bool
}

// toQuery encodes o into URL query values.
func (o *CustomFieldsListForListOptions) toQuery() url.Values {
	if o == nil {
		return nil
	}
	q := url.Values{}
	if o.IncludeAppliedObjects != nil {
		q.Set("include_applied_objects", strconv.FormatBool(*o.IncludeAppliedObjects))
	}
	return q
}

// ListForList calls GET /v2/list/{list_id}/field (Get List Custom Fields).
func (s *CustomFieldsService) ListForList(ctx context.Context, listID string, opts *CustomFieldsListForListOptions) (CustomFieldsListResponse, *Response, error) {
	q := opts.toQuery()
	var out CustomFieldsListResponse
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: v2Path("list", listID, "field"),
		query:        q,
	}, &out)
	return out, resp, err
}

// CustomFieldsListForFolderOptions holds optional query parameters for [CustomFieldsService.ListForFolder].
type CustomFieldsListForFolderOptions struct {
	// IncludeAppliedObjects sets the include_applied_objects query parameter.
	IncludeAppliedObjects *bool
}

// toQuery encodes o into URL query values.
func (o *CustomFieldsListForFolderOptions) toQuery() url.Values {
	if o == nil {
		return nil
	}
	q := url.Values{}
	if o.IncludeAppliedObjects != nil {
		q.Set("include_applied_objects", strconv.FormatBool(*o.IncludeAppliedObjects))
	}
	return q
}

// ListForFolder calls GET /v2/folder/{folder_id}/field (Get Folder Custom Fields).
func (s *CustomFieldsService) ListForFolder(ctx context.Context, folderID string, opts *CustomFieldsListForFolderOptions) (CustomFieldsListResponse, *Response, error) {
	q := opts.toQuery()
	var out CustomFieldsListResponse
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: v2Path("folder", folderID, "field"),
		query:        q,
	}, &out)
	return out, resp, err
}

// CustomFieldsListForSpaceOptions holds optional query parameters for [CustomFieldsService.ListForSpace].
type CustomFieldsListForSpaceOptions struct {
	// IncludeAppliedObjects sets the include_applied_objects query parameter.
	IncludeAppliedObjects *bool
}

// toQuery encodes o into URL query values.
func (o *CustomFieldsListForSpaceOptions) toQuery() url.Values {
	if o == nil {
		return nil
	}
	q := url.Values{}
	if o.IncludeAppliedObjects != nil {
		q.Set("include_applied_objects", strconv.FormatBool(*o.IncludeAppliedObjects))
	}
	return q
}

// ListForSpace calls GET /v2/space/{space_id}/field (Get Space Custom Fields).
func (s *CustomFieldsService) ListForSpace(ctx context.Context, spaceID string, opts *CustomFieldsListForSpaceOptions) (CustomFieldsListResponse, *Response, error) {
	q := opts.toQuery()
	var out CustomFieldsListResponse
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: v2Path("space", spaceID, "field"),
		query:        q,
	}, &out)
	return out, resp, err
}

// CustomFieldsListForWorkspaceOptions holds optional query parameters for [CustomFieldsService.ListForWorkspace].
type CustomFieldsListForWorkspaceOptions struct {
	// IncludeAppliedObjects sets the include_applied_objects query parameter.
	IncludeAppliedObjects *bool
}

// toQuery encodes o into URL query values.
func (o *CustomFieldsListForWorkspaceOptions) toQuery() url.Values {
	if o == nil {
		return nil
	}
	q := url.Values{}
	if o.IncludeAppliedObjects != nil {
		q.Set("include_applied_objects", strconv.FormatBool(*o.IncludeAppliedObjects))
	}
	return q
}

// ListForWorkspace calls GET /v2/team/{team_id}/field (Get Workspace Custom Fields).
// ClickUp v2 refers to Workspaces as teams in the URL path.
func (s *CustomFieldsService) ListForWorkspace(ctx context.Context, workspaceID string, opts *CustomFieldsListForWorkspaceOptions) (CustomFieldsListResponse, *Response, error) {
	q := opts.toQuery()
	var out CustomFieldsListResponse
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: v2Path("team", workspaceID, "field"),
		query:        q,
	}, &out)
	return out, resp, err
}

// CustomFieldsSetValueOptions holds optional query parameters for [CustomFieldsService.SetValue].
type CustomFieldsSetValueOptions struct {
	// CustomTaskIDs configures custom task ID resolution (requires TeamID when enabled).
	CustomTaskIDOptions
}

// toQuery validates and encodes o into URL query values.
func (o *CustomFieldsSetValueOptions) toQuery() (url.Values, error) {
	if o == nil {
		return nil, nil
	}
	q := url.Values{}
	if err := o.applyQuery(q); err != nil {
		return nil, err
	}
	return q, nil
}

// SetValue calls POST /v2/task/{task_id}/field/{field_id} (Set Custom Field Value).
func (s *CustomFieldsService) SetValue(ctx context.Context, taskID string, fieldID string, req CustomFieldsSetValueRequest, opts *CustomFieldsSetValueOptions) (*Response, error) {
	q, err := opts.toQuery()
	if err != nil {
		return nil, err
	}
	return s.client.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: v2Path("task", taskID, "field", fieldID),
		query:        q,
		body:         req,
	}, nil)
}

// CustomFieldsRemoveValueOptions holds optional query parameters for [CustomFieldsService.RemoveValue].
type CustomFieldsRemoveValueOptions struct {
	// CustomTaskIDs configures custom task ID resolution (requires TeamID when enabled).
	CustomTaskIDOptions
}

// toQuery validates and encodes o into URL query values.
func (o *CustomFieldsRemoveValueOptions) toQuery() (url.Values, error) {
	if o == nil {
		return nil, nil
	}
	q := url.Values{}
	if err := o.applyQuery(q); err != nil {
		return nil, err
	}
	return q, nil
}

// RemoveValue calls DELETE /v2/task/{task_id}/field/{field_id} (Remove Custom Field Value).
// Warning: destructive operation that deletes or merges data; never retried automatically.
func (s *CustomFieldsService) RemoveValue(ctx context.Context, taskID string, fieldID string, opts *CustomFieldsRemoveValueOptions) (*Response, error) {
	q, err := opts.toQuery()
	if err != nil {
		return nil, err
	}
	return s.client.do(ctx, requestOptions{
		method:       http.MethodDelete,
		pathSegments: v2Path("task", taskID, "field", fieldID),
		query:        q,
	}, nil)
}
