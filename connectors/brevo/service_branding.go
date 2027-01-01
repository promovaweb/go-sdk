package brevo

import (
	"context"
	"net/http"
)

// BrandingService provides operations for Brevo brand assets and social icons.
type BrandingService struct {
	// client is the parent Brevo API client.
	client *Client
}

// UpdateWebsite executes PUT /branding/account/website: Set the website of the brand kit.
func (s *BrandingService) UpdateWebsite(ctx context.Context, req UpdateBrandWebsiteParams) (MessageResult, *Response, error) {
	var zero MessageResult
	ro := requestOptions{
		method:       http.MethodPut,
		pathSegments: []string{"branding", "account", "website"},
		body:         req,
	}
	var out MessageResult
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return zero, resp, err
	}
	return out, resp, nil
}

// Get executes GET /branding/brand: Get the brand kit.
func (s *BrandingService) Get(ctx context.Context) (BrandingGetResult, *Response, error) {
	var zero BrandingGetResult
	ro := requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"branding", "brand"},
	}
	var out BrandingGetResult
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return zero, resp, err
	}
	return out, resp, nil
}

// Update executes POST /branding/brand: Update the brand kit.
func (s *BrandingService) Update(ctx context.Context, req BrandingUpdateParams) (MessageResult, *Response, error) {
	var zero MessageResult
	ro := requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"branding", "brand"},
		body:         req,
	}
	var out MessageResult
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return zero, resp, err
	}
	return out, resp, nil
}

// FetchFromWebsite executes POST /branding/brand-fetch: Suggest a brand kit from a website.
func (s *BrandingService) FetchFromWebsite(ctx context.Context, req FetchBrandParams) (BrandingFetchFromWebsiteResult, *Response, error) {
	var zero BrandingFetchFromWebsiteResult
	ro := requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"branding", "brand-fetch"},
		body:         req,
	}
	var out BrandingFetchFromWebsiteResult
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return zero, resp, err
	}
	return out, resp, nil
}

// ListSocialIcons executes GET /branding/social-icons: List custom social icons.
func (s *BrandingService) ListSocialIcons(ctx context.Context) (BrandingListSocialIconsResult, *Response, error) {
	var zero BrandingListSocialIconsResult
	ro := requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"branding", "social-icons"},
	}
	var out BrandingListSocialIconsResult
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return zero, resp, err
	}
	return out, resp, nil
}

// UpsertSocialIcon executes POST /branding/social-icons: Add or update a custom social icon.
func (s *BrandingService) UpsertSocialIcon(ctx context.Context, req BrandingUpsertSocialIconParams) (BrandingGetResultBrandingSocialMediaIconItem, *Response, error) {
	var zero BrandingGetResultBrandingSocialMediaIconItem
	ro := requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"branding", "social-icons"},
		body:         req,
	}
	var out BrandingGetResultBrandingSocialMediaIconItem
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return zero, resp, err
	}
	return out, resp, nil
}
