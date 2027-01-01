package brevo

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"strconv"
	"strings"
)

// WhatsAppCampaignsService provides operations for Brevo WhatsApp campaigns and templates.
type WhatsAppCampaignsService struct {
	// client is the parent Brevo API client.
	client *Client
}

// WhatsAppCampaignListOptions holds optional query parameters for [WhatsAppCampaignsService.List].
type WhatsAppCampaignListOptions struct {
	// StartDate sets the "startDate" query parameter.
	StartDate string
	// EndDate sets the "endDate" query parameter.
	EndDate string
	// Limit sets the "limit" query parameter.
	Limit *int64
	// Offset sets the "offset" query parameter.
	Offset *int64
	// Sort sets the "sort" query parameter.
	Sort string
}

// toQuery encodes o into URL query values.
func (o *WhatsAppCampaignListOptions) toQuery() url.Values {
	q := url.Values{}
	if o == nil {
		return q
	}
	if strings.TrimSpace(o.StartDate) != "" {
		q.Set("startDate", o.StartDate)
	}
	if strings.TrimSpace(o.EndDate) != "" {
		q.Set("endDate", o.EndDate)
	}
	if o.Limit != nil {
		q.Set("limit", strconv.FormatInt(*o.Limit, 10))
	}
	if o.Offset != nil {
		q.Set("offset", strconv.FormatInt(*o.Offset, 10))
	}
	if strings.TrimSpace(o.Sort) != "" {
		q.Set("sort", o.Sort)
	}
	return q
}

// WhatsAppCampaignListTemplatesOptions holds optional query parameters for [WhatsAppCampaignsService.ListTemplates].
type WhatsAppCampaignListTemplatesOptions struct {
	// StartDate sets the "startDate" query parameter.
	StartDate string
	// EndDate sets the "endDate" query parameter.
	EndDate string
	// Limit sets the "limit" query parameter.
	Limit *int64
	// Offset sets the "offset" query parameter.
	Offset *int64
	// Sort sets the "sort" query parameter.
	Sort string
	// Source sets the "source" query parameter.
	Source string
}

// toQuery encodes o into URL query values.
func (o *WhatsAppCampaignListTemplatesOptions) toQuery() url.Values {
	q := url.Values{}
	if o == nil {
		return q
	}
	if strings.TrimSpace(o.StartDate) != "" {
		q.Set("startDate", o.StartDate)
	}
	if strings.TrimSpace(o.EndDate) != "" {
		q.Set("endDate", o.EndDate)
	}
	if o.Limit != nil {
		q.Set("limit", strconv.FormatInt(*o.Limit, 10))
	}
	if o.Offset != nil {
		q.Set("offset", strconv.FormatInt(*o.Offset, 10))
	}
	if strings.TrimSpace(o.Sort) != "" {
		q.Set("sort", o.Sort)
	}
	if strings.TrimSpace(o.Source) != "" {
		q.Set("source", o.Source)
	}
	return q
}

// List executes GET /whatsappCampaigns: Return all your created WhatsApp campaigns.
func (s *WhatsAppCampaignsService) List(ctx context.Context, opts *WhatsAppCampaignListOptions) (WhatsAppCampaignListResult, *Response, error) {
	var zero WhatsAppCampaignListResult
	q := opts.toQuery()
	ro := requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"whatsappCampaigns"},
		query:        q,
	}
	var out WhatsAppCampaignListResult
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return zero, resp, err
	}
	return out, resp, nil
}

// Create executes POST /whatsappCampaigns: Create and Send a WhatsApp campaign.
func (s *WhatsAppCampaignsService) Create(ctx context.Context, req WhatsAppCampaignCreateParams) (IDResult, *Response, error) {
	var zero IDResult
	ro := requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"whatsappCampaigns"},
		body:         req,
	}
	var out IDResult
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return zero, resp, err
	}
	return out, resp, nil
}

// GetConfig executes GET /whatsappCampaigns/config: Get your WhatsApp API account information.
func (s *WhatsAppCampaignsService) GetConfig(ctx context.Context) (WhatsAppCampaignGetConfigResult, *Response, error) {
	var zero WhatsAppCampaignGetConfigResult
	ro := requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"whatsappCampaigns", "config"},
	}
	var out WhatsAppCampaignGetConfigResult
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return zero, resp, err
	}
	return out, resp, nil
}

// CreateTemplate executes POST /whatsappCampaigns/template: Create a WhatsApp template.
func (s *WhatsAppCampaignsService) CreateTemplate(ctx context.Context, req WhatsAppCampaignCreateTemplateParams) (IDResult, *Response, error) {
	var zero IDResult
	ro := requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"whatsappCampaigns", "template"},
		body:         req,
	}
	var out IDResult
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return zero, resp, err
	}
	return out, resp, nil
}

// ListTemplates executes GET /whatsappCampaigns/template-list: Return all your created WhatsApp templates.
func (s *WhatsAppCampaignsService) ListTemplates(ctx context.Context, opts *WhatsAppCampaignListTemplatesOptions) (WhatsAppCampaignListTemplatesResult, *Response, error) {
	var zero WhatsAppCampaignListTemplatesResult
	q := opts.toQuery()
	ro := requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"whatsappCampaigns", "template-list"},
		query:        q,
	}
	var out WhatsAppCampaignListTemplatesResult
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return zero, resp, err
	}
	return out, resp, nil
}

// SubmitTemplateApproval executes POST /whatsappCampaigns/template/approval/{templateId}: Send your WhatsApp template for approval.
func (s *WhatsAppCampaignsService) SubmitTemplateApproval(ctx context.Context, templateID int64) (*Response, error) {
	if templateID <= 0 {
		return nil, errors.New("brevo: templateId must be positive")
	}
	ro := requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"whatsappCampaigns", "template", "approval", strconv.FormatInt(templateID, 10)},
	}
	return s.client.do(ctx, ro, nil)
}

// Get executes GET /whatsappCampaigns/{campaignId}: Get a WhatsApp campaign.
func (s *WhatsAppCampaignsService) Get(ctx context.Context, campaignID int64) (WhatsAppCampaignGetResult, *Response, error) {
	var zero WhatsAppCampaignGetResult
	if campaignID <= 0 {
		return zero, nil, errors.New("brevo: campaignId must be positive")
	}
	ro := requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"whatsappCampaigns", strconv.FormatInt(campaignID, 10)},
	}
	var out WhatsAppCampaignGetResult
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return zero, resp, err
	}
	return out, resp, nil
}

// Update executes PUT /whatsappCampaigns/{campaignId}: Update a WhatsApp campaign.
func (s *WhatsAppCampaignsService) Update(ctx context.Context, campaignID int64, req WhatsAppCampaignUpdateParams) (*Response, error) {
	if campaignID <= 0 {
		return nil, errors.New("brevo: campaignId must be positive")
	}
	ro := requestOptions{
		method:       http.MethodPut,
		pathSegments: []string{"whatsappCampaigns", strconv.FormatInt(campaignID, 10)},
		body:         req,
	}
	return s.client.do(ctx, ro, nil)
}

// Delete executes DELETE /whatsappCampaigns/{campaignId}: Delete a WhatsApp campaign.
//
// This operation sends messages, spends credits, or mutates/deletes account
// state and is never retried automatically after failure.
func (s *WhatsAppCampaignsService) Delete(ctx context.Context, campaignID int64) (*Response, error) {
	if campaignID <= 0 {
		return nil, errors.New("brevo: campaignId must be positive")
	}
	ro := requestOptions{
		method:       http.MethodDelete,
		pathSegments: []string{"whatsappCampaigns", strconv.FormatInt(campaignID, 10)},
	}
	return s.client.do(ctx, ro, nil)
}
