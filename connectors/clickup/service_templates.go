package clickup

import (
	"context"
	"net/http"
	"net/url"
	"strconv"
)

// TemplatesService provides operations for ClickUp Templates endpoints.
type TemplatesService struct {
	// client is the parent ClickUp API client.
	client *Client
}

// TemplatesListTaskTemplatesResponse represents a ClickUp API Templates object.
type TemplatesListTaskTemplatesResponse struct {
	// Templates is the templates field.
	Templates []string `json:"templates,omitempty"`
}

// TemplatesListListTemplatesResponseTemplate represents a ClickUp API Templates object.
type TemplatesListListTemplatesResponseTemplate struct {
	// Name: Name of the List template
	Name string `json:"name,omitempty"`
	// ID: Unique identifier of the List template. IDs are prefixed with `t-` (e.g., `t-15363293`). Use this ID as the `template...
	ID StringID `json:"id,omitempty"`
}

// TemplatesListListTemplatesResponse represents a ClickUp API Templates object.
type TemplatesListListTemplatesResponse struct {
	// Templates: Array of List templates available in the Workspace.
	Templates []TemplatesListListTemplatesResponseTemplate `json:"templates,omitempty"`
}

// TemplatesListTaskTemplatesOptions holds optional query parameters for [TemplatesService.ListTaskTemplates].
type TemplatesListTaskTemplatesOptions struct {
	// Page sets the page query parameter.
	Page *int64
}

// toQuery encodes o into URL query values.
func (o *TemplatesListTaskTemplatesOptions) toQuery() url.Values {
	if o == nil {
		return nil
	}
	q := url.Values{}
	if o.Page != nil {
		q.Set("page", strconv.FormatInt(*o.Page, 10))
	}
	return q
}

// ListTaskTemplates calls GET /v2/team/{team_id}/taskTemplate (Get Task Templates).
// ClickUp v2 refers to Workspaces as teams in the URL path.
func (s *TemplatesService) ListTaskTemplates(ctx context.Context, workspaceID string, opts *TemplatesListTaskTemplatesOptions) (TemplatesListTaskTemplatesResponse, *Response, error) {
	q := opts.toQuery()
	var out TemplatesListTaskTemplatesResponse
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: v2Path("team", workspaceID, "taskTemplate"),
		query:        q,
	}, &out)
	return out, resp, err
}

// ListListTemplates calls GET /v2/team/{team_id}/list_template (Get List Templates).
// ClickUp v2 refers to Workspaces as teams in the URL path.
func (s *TemplatesService) ListListTemplates(ctx context.Context, workspaceID string) (TemplatesListListTemplatesResponse, *Response, error) {
	var out TemplatesListListTemplatesResponse
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: v2Path("team", workspaceID, "list_template"),
	}, &out)
	return out, resp, err
}

// ListFolderTemplates calls GET /v2/team/{team_id}/folder_template (Get Folder Templates).
// ClickUp v2 refers to Workspaces as teams in the URL path.
func (s *TemplatesService) ListFolderTemplates(ctx context.Context, workspaceID string) (TemplatesListListTemplatesResponse, *Response, error) {
	var out TemplatesListListTemplatesResponse
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: v2Path("team", workspaceID, "folder_template"),
	}, &out)
	return out, resp, err
}
