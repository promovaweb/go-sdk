package supabase

import (
	"context"
	"net/http"
)

// PostgRESTService provides Rest operations on the Supabase Management API.
type PostgRESTService struct {
	// tr is the Management API HTTP transport.
	tr *transport
}

// GetPostgrestServiceConfig calls GET /v1/projects/{ref}/postgrest: Gets project's postgrest config.
func (s *PostgRESTService) GetPostgrestServiceConfig(ctx context.Context, ref string) (*PostgrestConfigWithJwtsecretResponse, *Response, error) {
	var out PostgrestConfigWithJwtsecretResponse
	resp, err := s.tr.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"v1", "projects", ref, "postgrest"},
	}, &out)
	if err != nil {
		return nil, resp, err
	}
	return &out, resp, nil
}

// UpdatePostgrestServiceConfig calls PATCH /v1/projects/{ref}/postgrest: Updates project's postgrest config.
func (s *PostgRESTService) UpdatePostgrestServiceConfig(ctx context.Context, ref string, body UpdatePostgrestConfigBody) (*PostgrestConfigResponse, *Response, error) {
	var out PostgrestConfigResponse
	resp, err := s.tr.do(ctx, requestOptions{
		method:       http.MethodPatch,
		pathSegments: []string{"v1", "projects", ref, "postgrest"},
		body:         body,
	}, &out)
	if err != nil {
		return nil, resp, err
	}
	return &out, resp, nil
}
