package supabase

import (
	"context"
	"net/http"
)

// BillingService provides Billing operations on the Supabase Management API.
type BillingService struct {
	// tr is the Management API HTTP transport.
	tr *transport
}

// RemoveProjectAddon calls DELETE /v1/projects/{ref}/billing/addons/{addon_variant}: Remove billing addons or revert compute instance sizing.
func (s *BillingService) RemoveProjectAddon(ctx context.Context, ref string, addonVariant string) (*Response, error) {
	return s.tr.do(ctx, requestOptions{
		method:       http.MethodDelete,
		pathSegments: []string{"v1", "projects", ref, "billing", "addons", addonVariant},
	}, nil)
}

// ListProjectAddons calls GET /v1/projects/{ref}/billing/addons: List billing addons and compute instance selections.
func (s *BillingService) ListProjectAddons(ctx context.Context, ref string) (*ListProjectAddonsResponse, *Response, error) {
	var out ListProjectAddonsResponse
	resp, err := s.tr.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"v1", "projects", ref, "billing", "addons"},
	}, &out)
	if err != nil {
		return nil, resp, err
	}
	return &out, resp, nil
}

// ApplyProjectAddon calls PATCH /v1/projects/{ref}/billing/addons: Apply or update billing addons, including compute instance size.
func (s *BillingService) ApplyProjectAddon(ctx context.Context, ref string, body ApplyProjectAddonBody) (*Response, error) {
	return s.tr.do(ctx, requestOptions{
		method:       http.MethodPatch,
		pathSegments: []string{"v1", "projects", ref, "billing", "addons"},
		body:         body,
	}, nil)
}
