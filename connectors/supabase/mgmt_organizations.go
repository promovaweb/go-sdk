package supabase

import (
	"context"
	"net/http"
)

// OrganizationsService provides Organizations operations on the Supabase Management API.
type OrganizationsService struct {
	// tr is the Management API HTTP transport.
	tr *transport
}

// GetOrganizationEntitlements calls GET /v1/organizations/{slug}/entitlements: Get entitlements for an organization.
func (s *OrganizationsService) GetOrganizationEntitlements(ctx context.Context, slug string) (*ListEntitlementsResponse, *Response, error) {
	var out ListEntitlementsResponse
	resp, err := s.tr.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"v1", "organizations", slug, "entitlements"},
	}, &out)
	if err != nil {
		return nil, resp, err
	}
	return &out, resp, nil
}

// ListOrganizationMembers calls GET /v1/organizations/{slug}/members: List members of an organization.
func (s *OrganizationsService) ListOrganizationMembers(ctx context.Context, slug string) ([]OrganizationMemberResponse, *Response, error) {
	var out []OrganizationMemberResponse
	resp, err := s.tr.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"v1", "organizations", slug, "members"},
	}, &out)
	if err != nil {
		return nil, resp, err
	}
	return out, resp, nil
}

// GetOrganizationProjectClaim calls GET /v1/organizations/{slug}/project-claim/{token}: Gets project details for the specified organization and claim token.
func (s *OrganizationsService) GetOrganizationProjectClaim(ctx context.Context, slug string, token string) (*OrganizationProjectClaimResponse, *Response, error) {
	var out OrganizationProjectClaimResponse
	resp, err := s.tr.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"v1", "organizations", slug, "project-claim", token},
	}, &out)
	if err != nil {
		return nil, resp, err
	}
	return &out, resp, nil
}

// ClaimProjectByOrganization calls POST /v1/organizations/{slug}/project-claim/{token}: Claims project for the specified organization.
func (s *OrganizationsService) ClaimProjectByOrganization(ctx context.Context, slug string, token string) (*Response, error) {
	return s.tr.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"v1", "organizations", slug, "project-claim", token},
	}, nil)
}

// GetOrganization calls GET /v1/organizations/{slug}: Gets information about the organization.
func (s *OrganizationsService) GetOrganization(ctx context.Context, slug string) (*OrganizationSlugResponse, *Response, error) {
	var out OrganizationSlugResponse
	resp, err := s.tr.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"v1", "organizations", slug},
	}, &out)
	if err != nil {
		return nil, resp, err
	}
	return &out, resp, nil
}

// ListOrganizations calls GET /v1/organizations: List all organizations.
func (s *OrganizationsService) ListOrganizations(ctx context.Context) ([]OrganizationResponseV1, *Response, error) {
	var out []OrganizationResponseV1
	resp, err := s.tr.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"v1", "organizations"},
	}, &out)
	if err != nil {
		return nil, resp, err
	}
	return out, resp, nil
}

// CreateOrganization calls POST /v1/organizations: Create an organization.
func (s *OrganizationsService) CreateOrganization(ctx context.Context, body CreateOrganizationV1) (*OrganizationResponseV1, *Response, error) {
	var out OrganizationResponseV1
	resp, err := s.tr.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"v1", "organizations"},
		body:         body,
	}, &out)
	if err != nil {
		return nil, resp, err
	}
	return &out, resp, nil
}
