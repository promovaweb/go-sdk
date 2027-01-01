package supabase

import (
	"context"
	"net/http"
)

// RealtimeConfigService provides Realtime operations on the Supabase Management API.
type RealtimeConfigService struct {
	// tr is the Management API HTTP transport.
	tr *transport
}

// ShutdownRealtime calls POST /v1/projects/{ref}/config/realtime/shutdown: Shutdowns realtime connections for a project.
//
// Warning: this is a destructive or state-mutating operation and is never
// retried automatically after failure.
func (s *RealtimeConfigService) ShutdownRealtime(ctx context.Context, ref string) (*Response, error) {
	return s.tr.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"v1", "projects", ref, "config", "realtime", "shutdown"},
	}, nil)
}

// GetRealtimeConfig calls GET /v1/projects/{ref}/config/realtime: Gets realtime configuration.
func (s *RealtimeConfigService) GetRealtimeConfig(ctx context.Context, ref string) (*RealtimeConfigResponse, *Response, error) {
	var out RealtimeConfigResponse
	resp, err := s.tr.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"v1", "projects", ref, "config", "realtime"},
	}, &out)
	if err != nil {
		return nil, resp, err
	}
	return &out, resp, nil
}

// UpdateRealtimeConfig calls PATCH /v1/projects/{ref}/config/realtime: Updates realtime configuration.
func (s *RealtimeConfigService) UpdateRealtimeConfig(ctx context.Context, ref string, body UpdateRealtimeConfigBody) (*Response, error) {
	return s.tr.do(ctx, requestOptions{
		method:       http.MethodPatch,
		pathSegments: []string{"v1", "projects", ref, "config", "realtime"},
		body:         body,
	}, nil)
}
