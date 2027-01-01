package clickup

import (
	"context"
	"net/http"
	"net/url"
	"strconv"
)

// SpacesService provides operations for ClickUp Spaces endpoints.
type SpacesService struct {
	// client is the parent ClickUp API client.
	client *Client
}

// SpacesListOptions holds optional query parameters for [SpacesService.List].
type SpacesListOptions struct {
	// Archived sets the archived query parameter.
	Archived *bool
}

// toQuery encodes o into URL query values.
func (o *SpacesListOptions) toQuery() url.Values {
	if o == nil {
		return nil
	}
	q := url.Values{}
	if o.Archived != nil {
		q.Set("archived", strconv.FormatBool(*o.Archived))
	}
	return q
}

// List calls GET /v2/team/{team_id}/space (Get Spaces).
// ClickUp v2 refers to Workspaces as teams in the URL path.
func (s *SpacesService) List(ctx context.Context, workspaceID string, opts *SpacesListOptions) (SpacesListResponse, *Response, error) {
	q := opts.toQuery()
	var out SpacesListResponse
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: v2Path("team", workspaceID, "space"),
		query:        q,
	}, &out)
	return out, resp, err
}

// Create calls POST /v2/team/{team_id}/space (Create Space).
// ClickUp v2 refers to Workspaces as teams in the URL path.
func (s *SpacesService) Create(ctx context.Context, workspaceID string, req SpaceWriteRequest) (Space, *Response, error) {
	var out Space
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: v2Path("team", workspaceID, "space"),
		body:         req,
	}, &out)
	return out, resp, err
}

// Get calls GET /v2/space/{space_id} (Get Space).
func (s *SpacesService) Get(ctx context.Context, spaceID string) (Space, *Response, error) {
	var out Space
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: v2Path("space", spaceID),
	}, &out)
	return out, resp, err
}

// Update calls PUT /v2/space/{space_id} (Update Space).
func (s *SpacesService) Update(ctx context.Context, spaceID string, req SpaceWriteRequest) (Space, *Response, error) {
	var out Space
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPut,
		pathSegments: v2Path("space", spaceID),
		body:         req,
	}, &out)
	return out, resp, err
}

// Delete calls DELETE /v2/space/{space_id} (Delete Space).
// Warning: destructive operation that deletes or merges data; never retried automatically.
func (s *SpacesService) Delete(ctx context.Context, spaceID string) (*Response, error) {
	return s.client.do(ctx, requestOptions{
		method:       http.MethodDelete,
		pathSegments: v2Path("space", spaceID),
	}, nil)
}
