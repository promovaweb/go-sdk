package supabase

import (
	"context"
	"net/http"
	"net/url"
)

// DomainsService provides Domains operations on the Supabase Management API.
type DomainsService struct {
	// tr is the Management API HTTP transport.
	tr *transport
}

// DomainsDeleteHostnameConfigParams holds query parameters for [DomainsService.DeleteHostnameConfig].
type DomainsDeleteHostnameConfigParams struct {
	// RemoveAddon sets the "remove_addon" query parameter: If true, also removes the custom domain add-on from the project subscription.
	RemoveAddon string
}

// toValues converts p into URL query values.
func (p *DomainsDeleteHostnameConfigParams) toValues() url.Values {
	if p == nil {
		return nil
	}
	q := make(url.Values)
	if p.RemoveAddon != "" {
		q.Set("remove_addon", p.RemoveAddon)
	}
	return q
}

// ActivateCustomHostname calls POST /v1/projects/{ref}/custom-hostname/activate: Activates a custom hostname for a project..
func (s *DomainsService) ActivateCustomHostname(ctx context.Context, ref string) (*UpdateCustomHostnameResponse, *Response, error) {
	var out UpdateCustomHostnameResponse
	resp, err := s.tr.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"v1", "projects", ref, "custom-hostname", "activate"},
	}, &out)
	if err != nil {
		return nil, resp, err
	}
	return &out, resp, nil
}

// UpdateHostnameConfig calls POST /v1/projects/{ref}/custom-hostname/initialize: Updates project's custom hostname configuration.
func (s *DomainsService) UpdateHostnameConfig(ctx context.Context, ref string, body UpdateCustomHostnameBody) (*UpdateCustomHostnameResponse, *Response, error) {
	var out UpdateCustomHostnameResponse
	resp, err := s.tr.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"v1", "projects", ref, "custom-hostname", "initialize"},
		body:         body,
	}, &out)
	if err != nil {
		return nil, resp, err
	}
	return &out, resp, nil
}

// VerifyDNSConfig calls POST /v1/projects/{ref}/custom-hostname/reverify: Attempts to verify the DNS configuration for project's custom hostname configuration.
func (s *DomainsService) VerifyDNSConfig(ctx context.Context, ref string) (*UpdateCustomHostnameResponse, *Response, error) {
	var out UpdateCustomHostnameResponse
	resp, err := s.tr.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"v1", "projects", ref, "custom-hostname", "reverify"},
	}, &out)
	if err != nil {
		return nil, resp, err
	}
	return &out, resp, nil
}

// DeleteHostnameConfig calls DELETE /v1/projects/{ref}/custom-hostname: Deletes a project's custom hostname configuration.
func (s *DomainsService) DeleteHostnameConfig(ctx context.Context, ref string, params *DomainsDeleteHostnameConfigParams) (*Response, error) {
	return s.tr.do(ctx, requestOptions{
		method:       http.MethodDelete,
		pathSegments: []string{"v1", "projects", ref, "custom-hostname"},
		query:        params.toValues(),
	}, nil)
}

// GetHostnameConfig calls GET /v1/projects/{ref}/custom-hostname: Gets project's custom hostname config.
func (s *DomainsService) GetHostnameConfig(ctx context.Context, ref string) (*UpdateCustomHostnameResponse, *Response, error) {
	var out UpdateCustomHostnameResponse
	resp, err := s.tr.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"v1", "projects", ref, "custom-hostname"},
	}, &out)
	if err != nil {
		return nil, resp, err
	}
	return &out, resp, nil
}

// ActivateVanitySubdomainConfig calls POST /v1/projects/{ref}/vanity-subdomain/activate: Activates a vanity subdomain for a project..
func (s *DomainsService) ActivateVanitySubdomainConfig(ctx context.Context, ref string, body VanitySubdomainBody) (*ActivateVanitySubdomainResponse, *Response, error) {
	var out ActivateVanitySubdomainResponse
	resp, err := s.tr.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"v1", "projects", ref, "vanity-subdomain", "activate"},
		body:         body,
	}, &out)
	if err != nil {
		return nil, resp, err
	}
	return &out, resp, nil
}

// CheckVanitySubdomainAvailability calls POST /v1/projects/{ref}/vanity-subdomain/check-availability: Checks vanity subdomain availability.
func (s *DomainsService) CheckVanitySubdomainAvailability(ctx context.Context, ref string, body VanitySubdomainBody) (*SubdomainAvailabilityResponse, *Response, error) {
	var out SubdomainAvailabilityResponse
	resp, err := s.tr.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"v1", "projects", ref, "vanity-subdomain", "check-availability"},
		body:         body,
	}, &out)
	if err != nil {
		return nil, resp, err
	}
	return &out, resp, nil
}

// DeactivateVanitySubdomainConfig calls DELETE /v1/projects/{ref}/vanity-subdomain: Deletes a project's vanity subdomain configuration.
func (s *DomainsService) DeactivateVanitySubdomainConfig(ctx context.Context, ref string) (*Response, error) {
	return s.tr.do(ctx, requestOptions{
		method:       http.MethodDelete,
		pathSegments: []string{"v1", "projects", ref, "vanity-subdomain"},
	}, nil)
}

// GetVanitySubdomainConfig calls GET /v1/projects/{ref}/vanity-subdomain: Gets current vanity subdomain config.
func (s *DomainsService) GetVanitySubdomainConfig(ctx context.Context, ref string) (*VanitySubdomainConfigResponse, *Response, error) {
	var out VanitySubdomainConfigResponse
	resp, err := s.tr.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"v1", "projects", ref, "vanity-subdomain"},
	}, &out)
	if err != nil {
		return nil, resp, err
	}
	return &out, resp, nil
}
