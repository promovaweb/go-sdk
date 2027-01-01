package supabase

import (
	"context"
	"net/http"
	"net/url"
)

// AdvisorsService provides Advisors operations on the Supabase Management API.
type AdvisorsService struct {
	// tr is the Management API HTTP transport.
	tr *transport
}

// AdvisorsGetSecurityAdvisorsParams holds query parameters for [AdvisorsService.GetSecurityAdvisors].
type AdvisorsGetSecurityAdvisorsParams struct {
	// LintType sets the "lint_type" query parameter.
	LintType string
}

// toValues converts p into URL query values.
func (p *AdvisorsGetSecurityAdvisorsParams) toValues() url.Values {
	if p == nil {
		return nil
	}
	q := make(url.Values)
	if p.LintType != "" {
		q.Set("lint_type", p.LintType)
	}
	return q
}

// GetPerformanceAdvisors calls GET /v1/projects/{ref}/advisors/performance: Gets project performance advisors..
func (s *AdvisorsService) GetPerformanceAdvisors(ctx context.Context, ref string) (*ProjectAdvisorsResponse, *Response, error) {
	var out ProjectAdvisorsResponse
	resp, err := s.tr.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"v1", "projects", ref, "advisors", "performance"},
	}, &out)
	if err != nil {
		return nil, resp, err
	}
	return &out, resp, nil
}

// GetSecurityAdvisors calls GET /v1/projects/{ref}/advisors/security: Gets project security advisors..
func (s *AdvisorsService) GetSecurityAdvisors(ctx context.Context, ref string, params *AdvisorsGetSecurityAdvisorsParams) (*ProjectAdvisorsResponse, *Response, error) {
	var out ProjectAdvisorsResponse
	resp, err := s.tr.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"v1", "projects", ref, "advisors", "security"},
		query:        params.toValues(),
	}, &out)
	if err != nil {
		return nil, resp, err
	}
	return &out, resp, nil
}
