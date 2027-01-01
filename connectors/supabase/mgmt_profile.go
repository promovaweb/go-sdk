package supabase

import (
	"context"
	"net/http"
)

// ProfileService provides Profile operations on the Supabase Management API.
type ProfileService struct {
	// tr is the Management API HTTP transport.
	tr *transport
}

// GetProfile calls GET /v1/profile: Gets the user's profile.
func (s *ProfileService) GetProfile(ctx context.Context) (*ProfileResponse, *Response, error) {
	var out ProfileResponse
	resp, err := s.tr.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"v1", "profile"},
	}, &out)
	if err != nil {
		return nil, resp, err
	}
	return &out, resp, nil
}
