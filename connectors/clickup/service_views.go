package clickup

import (
	"context"
	"net/http"
	"net/url"
	"strconv"
)

// ViewsService provides operations for ClickUp Views endpoints.
type ViewsService struct {
	// client is the parent ClickUp API client.
	client *Client
}

// ListWorkspaceViews calls GET /v2/team/{team_id}/view (Get Workspace (Everything level) Views).
// ClickUp v2 refers to Workspaces as teams in the URL path.
func (s *ViewsService) ListWorkspaceViews(ctx context.Context, workspaceID string) (ViewsListResponse, *Response, error) {
	var out ViewsListResponse
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: v2Path("team", workspaceID, "view"),
	}, &out)
	return out, resp, err
}

// CreateWorkspaceView calls POST /v2/team/{team_id}/view (Create Workspace (Everything level) View).
// ClickUp v2 refers to Workspaces as teams in the URL path.
func (s *ViewsService) CreateWorkspaceView(ctx context.Context, workspaceID string, req ViewWriteRequest) (ViewResponse, *Response, error) {
	var out ViewResponse
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: v2Path("team", workspaceID, "view"),
		body:         req,
	}, &out)
	return out, resp, err
}

// ListSpaceViews calls GET /v2/space/{space_id}/view (Get Space Views).
func (s *ViewsService) ListSpaceViews(ctx context.Context, spaceID string) (ViewsListResponse, *Response, error) {
	var out ViewsListResponse
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: v2Path("space", spaceID, "view"),
	}, &out)
	return out, resp, err
}

// CreateSpaceView calls POST /v2/space/{space_id}/view (Create Space View).
func (s *ViewsService) CreateSpaceView(ctx context.Context, spaceID string, req ViewWriteRequest) (ViewResponse, *Response, error) {
	var out ViewResponse
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: v2Path("space", spaceID, "view"),
		body:         req,
	}, &out)
	return out, resp, err
}

// ListFolderViews calls GET /v2/folder/{folder_id}/view (Get Folder Views).
func (s *ViewsService) ListFolderViews(ctx context.Context, folderID string) (ViewsListResponse, *Response, error) {
	var out ViewsListResponse
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: v2Path("folder", folderID, "view"),
	}, &out)
	return out, resp, err
}

// CreateFolderView calls POST /v2/folder/{folder_id}/view (Create Folder View).
func (s *ViewsService) CreateFolderView(ctx context.Context, folderID string, req ViewWriteRequest) (ViewResponse, *Response, error) {
	var out ViewResponse
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: v2Path("folder", folderID, "view"),
		body:         req,
	}, &out)
	return out, resp, err
}

// ListListViews calls GET /v2/list/{list_id}/view (Get List Views).
func (s *ViewsService) ListListViews(ctx context.Context, listID string) (ViewsListResponse, *Response, error) {
	var out ViewsListResponse
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: v2Path("list", listID, "view"),
	}, &out)
	return out, resp, err
}

// CreateListView calls POST /v2/list/{list_id}/view (Create List View).
func (s *ViewsService) CreateListView(ctx context.Context, listID string, req ViewWriteRequest) (ViewResponse, *Response, error) {
	var out ViewResponse
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: v2Path("list", listID, "view"),
		body:         req,
	}, &out)
	return out, resp, err
}

// Get calls GET /v2/view/{view_id} (Get View).
func (s *ViewsService) Get(ctx context.Context, viewID string) (ViewResponse, *Response, error) {
	var out ViewResponse
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: v2Path("view", viewID),
	}, &out)
	return out, resp, err
}

// Update calls PUT /v2/view/{view_id} (Update View).
func (s *ViewsService) Update(ctx context.Context, viewID string, req ViewWriteRequest) (ViewResponse, *Response, error) {
	var out ViewResponse
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPut,
		pathSegments: v2Path("view", viewID),
		body:         req,
	}, &out)
	return out, resp, err
}

// Delete calls DELETE /v2/view/{view_id} (Delete View).
// Warning: destructive operation that deletes or merges data; never retried automatically.
func (s *ViewsService) Delete(ctx context.Context, viewID string) (*Response, error) {
	return s.client.do(ctx, requestOptions{
		method:       http.MethodDelete,
		pathSegments: v2Path("view", viewID),
	}, nil)
}

// ViewsTasksOptions holds optional query parameters for [ViewsService.Tasks].
type ViewsTasksOptions struct {
	// Page sets the page query parameter.
	Page *int64
}

// toQuery encodes o into URL query values.
func (o *ViewsTasksOptions) toQuery() url.Values {
	if o == nil {
		return nil
	}
	q := url.Values{}
	if o.Page != nil {
		q.Set("page", strconv.FormatInt(*o.Page, 10))
	}
	return q
}

// Tasks calls GET /v2/view/{view_id}/task (Get View Tasks).
func (s *ViewsService) Tasks(ctx context.Context, viewID string, opts *ViewsTasksOptions) (TasksListResponse, *Response, error) {
	q := opts.toQuery()
	var out TasksListResponse
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: v2Path("view", viewID, "task"),
		query:        q,
	}, &out)
	return out, resp, err
}
