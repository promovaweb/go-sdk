package brevo

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"strconv"
	"strings"
)

// TransactionalEmailsService provides operations for Brevo transactional emails, templates, statistics, and blocked contacts.
type TransactionalEmailsService struct {
	// client is the parent Brevo API client.
	client *Client
}

// EmailListBlockedContactsOptions holds optional query parameters for [TransactionalEmailsService.ListBlockedContacts].
type EmailListBlockedContactsOptions struct {
	// StartDate sets the "startDate" query parameter.
	StartDate string
	// EndDate sets the "endDate" query parameter.
	EndDate string
	// Limit sets the "limit" query parameter.
	Limit *int64
	// Offset sets the "offset" query parameter.
	Offset *int64
	// Senders sets the "senders" query parameter.
	Senders []string
	// Sort sets the "sort" query parameter.
	Sort string
}

// toQuery encodes o into URL query values.
func (o *EmailListBlockedContactsOptions) toQuery() url.Values {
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
	for _, v := range o.Senders {
		q.Add("senders", v)
	}
	if strings.TrimSpace(o.Sort) != "" {
		q.Set("sort", o.Sort)
	}
	return q
}

// EmailListScheduledStatusOptions holds optional query parameters for [TransactionalEmailsService.ListScheduledStatus].
type EmailListScheduledStatusOptions struct {
	// StartDate sets the "startDate" query parameter.
	StartDate string
	// EndDate sets the "endDate" query parameter.
	EndDate string
	// Sort sets the "sort" query parameter.
	Sort string
	// Status sets the "status" query parameter.
	Status string
	// Limit sets the "limit" query parameter.
	Limit *int64
	// Offset sets the "offset" query parameter.
	Offset *int64
}

// toQuery encodes o into URL query values.
func (o *EmailListScheduledStatusOptions) toQuery() url.Values {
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
	if strings.TrimSpace(o.Sort) != "" {
		q.Set("sort", o.Sort)
	}
	if strings.TrimSpace(o.Status) != "" {
		q.Set("status", o.Status)
	}
	if o.Limit != nil {
		q.Set("limit", strconv.FormatInt(*o.Limit, 10))
	}
	if o.Offset != nil {
		q.Set("offset", strconv.FormatInt(*o.Offset, 10))
	}
	return q
}

// EmailListOptions holds optional query parameters for [TransactionalEmailsService.List].
type EmailListOptions struct {
	// Email sets the "email" query parameter.
	Email string
	// TemplateID sets the "templateId" query parameter.
	TemplateID *int64
	// MessageID sets the "messageId" query parameter.
	MessageID string
	// StartDate sets the "startDate" query parameter.
	StartDate string
	// EndDate sets the "endDate" query parameter.
	EndDate string
	// Sort sets the "sort" query parameter.
	Sort string
	// Limit sets the "limit" query parameter.
	Limit *int64
	// Offset sets the "offset" query parameter.
	Offset *int64
}

// toQuery encodes o into URL query values.
func (o *EmailListOptions) toQuery() url.Values {
	q := url.Values{}
	if o == nil {
		return q
	}
	if strings.TrimSpace(o.Email) != "" {
		q.Set("email", o.Email)
	}
	if o.TemplateID != nil {
		q.Set("templateId", strconv.FormatInt(*o.TemplateID, 10))
	}
	if strings.TrimSpace(o.MessageID) != "" {
		q.Set("messageId", o.MessageID)
	}
	if strings.TrimSpace(o.StartDate) != "" {
		q.Set("startDate", o.StartDate)
	}
	if strings.TrimSpace(o.EndDate) != "" {
		q.Set("endDate", o.EndDate)
	}
	if strings.TrimSpace(o.Sort) != "" {
		q.Set("sort", o.Sort)
	}
	if o.Limit != nil {
		q.Set("limit", strconv.FormatInt(*o.Limit, 10))
	}
	if o.Offset != nil {
		q.Set("offset", strconv.FormatInt(*o.Offset, 10))
	}
	return q
}

// EmailDeleteLogOptions holds optional query parameters for [TransactionalEmailsService.DeleteLog].
type EmailDeleteLogOptions struct {
	// FromDate sets the "from_date" query parameter.
	FromDate string
	// ToDate sets the "to_date" query parameter.
	ToDate string
}

// toQuery encodes o into URL query values.
func (o *EmailDeleteLogOptions) toQuery() url.Values {
	q := url.Values{}
	if o == nil {
		return q
	}
	if strings.TrimSpace(o.FromDate) != "" {
		q.Set("from_date", o.FromDate)
	}
	if strings.TrimSpace(o.ToDate) != "" {
		q.Set("to_date", o.ToDate)
	}
	return q
}

// EmailGetAggregatedReportOptions holds optional query parameters for [TransactionalEmailsService.GetAggregatedReport].
type EmailGetAggregatedReportOptions struct {
	// StartDate sets the "startDate" query parameter.
	StartDate string
	// EndDate sets the "endDate" query parameter.
	EndDate string
	// Days sets the "days" query parameter.
	Days *int64
	// Tag sets the "tag" query parameter.
	Tag string
}

// toQuery encodes o into URL query values.
func (o *EmailGetAggregatedReportOptions) toQuery() url.Values {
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
	if o.Days != nil {
		q.Set("days", strconv.FormatInt(*o.Days, 10))
	}
	if strings.TrimSpace(o.Tag) != "" {
		q.Set("tag", o.Tag)
	}
	return q
}

// EmailListEventsOptions holds optional query parameters for [TransactionalEmailsService.ListEvents].
type EmailListEventsOptions struct {
	// Limit sets the "limit" query parameter.
	Limit *int64
	// Offset sets the "offset" query parameter.
	Offset *int64
	// StartDate sets the "startDate" query parameter.
	StartDate string
	// EndDate sets the "endDate" query parameter.
	EndDate string
	// Days sets the "days" query parameter.
	Days *int64
	// Email sets the "email" query parameter.
	Email string
	// Event sets the "event" query parameter.
	Event string
	// Tags sets the "tags" query parameter.
	Tags string
	// MessageID sets the "messageId" query parameter.
	MessageID string
	// TemplateID sets the "templateId" query parameter.
	TemplateID *int64
	// Sort sets the "sort" query parameter.
	Sort string
}

// toQuery encodes o into URL query values.
func (o *EmailListEventsOptions) toQuery() url.Values {
	q := url.Values{}
	if o == nil {
		return q
	}
	if o.Limit != nil {
		q.Set("limit", strconv.FormatInt(*o.Limit, 10))
	}
	if o.Offset != nil {
		q.Set("offset", strconv.FormatInt(*o.Offset, 10))
	}
	if strings.TrimSpace(o.StartDate) != "" {
		q.Set("startDate", o.StartDate)
	}
	if strings.TrimSpace(o.EndDate) != "" {
		q.Set("endDate", o.EndDate)
	}
	if o.Days != nil {
		q.Set("days", strconv.FormatInt(*o.Days, 10))
	}
	if strings.TrimSpace(o.Email) != "" {
		q.Set("email", o.Email)
	}
	if strings.TrimSpace(o.Event) != "" {
		q.Set("event", o.Event)
	}
	if strings.TrimSpace(o.Tags) != "" {
		q.Set("tags", o.Tags)
	}
	if strings.TrimSpace(o.MessageID) != "" {
		q.Set("messageId", o.MessageID)
	}
	if o.TemplateID != nil {
		q.Set("templateId", strconv.FormatInt(*o.TemplateID, 10))
	}
	if strings.TrimSpace(o.Sort) != "" {
		q.Set("sort", o.Sort)
	}
	return q
}

// EmailListReportsOptions holds optional query parameters for [TransactionalEmailsService.ListReports].
type EmailListReportsOptions struct {
	// Limit sets the "limit" query parameter.
	Limit *int64
	// Offset sets the "offset" query parameter.
	Offset *int64
	// StartDate sets the "startDate" query parameter.
	StartDate string
	// EndDate sets the "endDate" query parameter.
	EndDate string
	// Days sets the "days" query parameter.
	Days *int64
	// Tag sets the "tag" query parameter.
	Tag string
	// Sort sets the "sort" query parameter.
	Sort string
}

// toQuery encodes o into URL query values.
func (o *EmailListReportsOptions) toQuery() url.Values {
	q := url.Values{}
	if o == nil {
		return q
	}
	if o.Limit != nil {
		q.Set("limit", strconv.FormatInt(*o.Limit, 10))
	}
	if o.Offset != nil {
		q.Set("offset", strconv.FormatInt(*o.Offset, 10))
	}
	if strings.TrimSpace(o.StartDate) != "" {
		q.Set("startDate", o.StartDate)
	}
	if strings.TrimSpace(o.EndDate) != "" {
		q.Set("endDate", o.EndDate)
	}
	if o.Days != nil {
		q.Set("days", strconv.FormatInt(*o.Days, 10))
	}
	if strings.TrimSpace(o.Tag) != "" {
		q.Set("tag", o.Tag)
	}
	if strings.TrimSpace(o.Sort) != "" {
		q.Set("sort", o.Sort)
	}
	return q
}

// EmailListTemplatesOptions holds optional query parameters for [TransactionalEmailsService.ListTemplates].
type EmailListTemplatesOptions struct {
	// TemplateStatus sets the "templateStatus" query parameter.
	TemplateStatus *bool
	// Limit sets the "limit" query parameter.
	Limit *int64
	// Offset sets the "offset" query parameter.
	Offset *int64
	// Sort sets the "sort" query parameter.
	Sort string
	// EditorType sets the "editorType" query parameter.
	EditorType string
}

// toQuery encodes o into URL query values.
func (o *EmailListTemplatesOptions) toQuery() url.Values {
	q := url.Values{}
	if o == nil {
		return q
	}
	if o.TemplateStatus != nil {
		q.Set("templateStatus", strconv.FormatBool(*o.TemplateStatus))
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
	if strings.TrimSpace(o.EditorType) != "" {
		q.Set("editorType", o.EditorType)
	}
	return q
}

// ListBlockedContacts executes GET /smtp/blockedContacts: Get the list of blocked or unsubscribed transactional contacts.
func (s *TransactionalEmailsService) ListBlockedContacts(ctx context.Context, opts *EmailListBlockedContactsOptions) (EmailListBlockedContactsResult, *Response, error) {
	var zero EmailListBlockedContactsResult
	q := opts.toQuery()
	ro := requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"smtp", "blockedContacts"},
		query:        q,
	}
	var out EmailListBlockedContactsResult
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return zero, resp, err
	}
	return out, resp, nil
}

// UnblockContact executes DELETE /smtp/blockedContacts/{email}: Unblock or resubscribe a transactional contact.
//
// This operation sends messages, spends credits, or mutates/deletes account
// state and is never retried automatically after failure.
func (s *TransactionalEmailsService) UnblockContact(ctx context.Context, email string) (*Response, error) {
	if email == "" {
		return nil, errors.New("brevo: email must not be empty")
	}
	ro := requestOptions{
		method:       http.MethodDelete,
		pathSegments: []string{"smtp", "blockedContacts", email},
	}
	return s.client.do(ctx, ro, nil)
}

// ListBlockedDomains executes GET /smtp/blockedDomains: Get the list of blocked domains.
func (s *TransactionalEmailsService) ListBlockedDomains(ctx context.Context) (EmailListBlockedDomainsResult, *Response, error) {
	var zero EmailListBlockedDomainsResult
	ro := requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"smtp", "blockedDomains"},
	}
	var out EmailListBlockedDomainsResult
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return zero, resp, err
	}
	return out, resp, nil
}

// BlockDomain executes POST /smtp/blockedDomains: Add a new domain to the list of blocked domains.
func (s *TransactionalEmailsService) BlockDomain(ctx context.Context, req EmailBlockDomainParams) (*Response, error) {
	ro := requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"smtp", "blockedDomains"},
		body:         req,
	}
	return s.client.do(ctx, ro, nil)
}

// UnblockDomain executes DELETE /smtp/blockedDomains/{domain}: Unblock an existing domain from the list of blocked domains.
//
// This operation sends messages, spends credits, or mutates/deletes account
// state and is never retried automatically after failure.
func (s *TransactionalEmailsService) UnblockDomain(ctx context.Context, domain string) (*Response, error) {
	if domain == "" {
		return nil, errors.New("brevo: domain must not be empty")
	}
	ro := requestOptions{
		method:       http.MethodDelete,
		pathSegments: []string{"smtp", "blockedDomains", domain},
	}
	return s.client.do(ctx, ro, nil)
}

// DeleteHardBounces executes POST /smtp/deleteHardbounces: Delete hardbounces.
func (s *TransactionalEmailsService) DeleteHardBounces(ctx context.Context, req EmailDeleteHardBouncesParams) (*Response, error) {
	ro := requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"smtp", "deleteHardbounces"},
		body:         req,
	}
	return s.client.do(ctx, ro, nil)
}

// Send executes POST /smtp/email: Send a transactional email.
//
// This operation sends real email to recipients. It is NEVER retried
// automatically unless req.IdempotencyKey is set; when set, the key is sent in
// the JSON headers map (valid for 15 to 30 minutes per Brevo documentation)
// and transient failures may retry with the same key.
func (s *TransactionalEmailsService) Send(ctx context.Context, req SendEmailParams) (SendEmailResult, *Response, error) {
	var zero SendEmailResult
	allowRetry := false
	if req.IdempotencyKey != "" {
		key := strings.TrimSpace(req.IdempotencyKey)
		if key == "" || len(key) > 128 || hasControlChar(key) {
			return zero, nil, errors.New("brevo: invalid idempotency key")
		}
		cloned := make(map[string]any, len(req.Headers)+1)
		for k, v := range req.Headers {
			cloned[k] = v
		}
		cloned["idempotencyKey"] = key
		req.Headers = cloned
		allowRetry = true
	}
	ro := requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"smtp", "email"},
		body:         req,
		allowRetry:   allowRetry,
	}
	var out SendEmailResult
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return zero, resp, err
	}
	return out, resp, nil
}

// DeleteScheduled executes DELETE /smtp/email/{identifier}: Delete scheduled emails by batchId or messageId.
//
// This operation sends messages, spends credits, or mutates/deletes account
// state and is never retried automatically after failure.
func (s *TransactionalEmailsService) DeleteScheduled(ctx context.Context, identifier string) (*Response, error) {
	if identifier == "" {
		return nil, errors.New("brevo: identifier must not be empty")
	}
	ro := requestOptions{
		method:       http.MethodDelete,
		pathSegments: []string{"smtp", "email", identifier},
	}
	return s.client.do(ctx, ro, nil)
}

// ListScheduledStatus executes GET /smtp/emailStatus/{identifier}: Fetch scheduled emails by batchId or messageId.
//
// This operation sends messages, spends credits, or mutates/deletes account
// state and is never retried automatically after failure.
func (s *TransactionalEmailsService) ListScheduledStatus(ctx context.Context, identifier string, opts *EmailListScheduledStatusOptions) (EmailListScheduledStatusResult, *Response, error) {
	var zero EmailListScheduledStatusResult
	if identifier == "" {
		return zero, nil, errors.New("brevo: identifier must not be empty")
	}
	q := opts.toQuery()
	ro := requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"smtp", "emailStatus", identifier},
		query:        q,
	}
	var out EmailListScheduledStatusResult
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return zero, resp, err
	}
	return out, resp, nil
}

// List executes GET /smtp/emails: Get the list of transactional emails on the basis of allowed filters.
//
// This operation sends messages, spends credits, or mutates/deletes account
// state and is never retried automatically after failure.
func (s *TransactionalEmailsService) List(ctx context.Context, opts *EmailListOptions) (EmailListResult, *Response, error) {
	var zero EmailListResult
	q := opts.toQuery()
	ro := requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"smtp", "emails"},
		query:        q,
	}
	var out EmailListResult
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return zero, resp, err
	}
	return out, resp, nil
}

// Get executes GET /smtp/emails/{uuid}: Get the personalized content of a sent transactional email.
//
// This operation sends messages, spends credits, or mutates/deletes account
// state and is never retried automatically after failure.
func (s *TransactionalEmailsService) Get(ctx context.Context, uuid string) (EmailGetResult, *Response, error) {
	var zero EmailGetResult
	if uuid == "" {
		return zero, nil, errors.New("brevo: uuid must not be empty")
	}
	ro := requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"smtp", "emails", uuid},
	}
	var out EmailGetResult
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return zero, resp, err
	}
	return out, resp, nil
}

// DeleteLog executes DELETE /smtp/log/{identifier}: Delete an SMTP transactional log.
//
// This operation sends messages, spends credits, or mutates/deletes account
// state and is never retried automatically after failure.
func (s *TransactionalEmailsService) DeleteLog(ctx context.Context, identifier string, opts *EmailDeleteLogOptions) (*Response, error) {
	if identifier == "" {
		return nil, errors.New("brevo: identifier must not be empty")
	}
	q := opts.toQuery()
	ro := requestOptions{
		method:       http.MethodDelete,
		pathSegments: []string{"smtp", "log", identifier},
		query:        q,
	}
	return s.client.do(ctx, ro, nil)
}

// GetAggregatedReport executes GET /smtp/statistics/aggregatedReport: Get your transactional email activity aggregated over a period of time.
func (s *TransactionalEmailsService) GetAggregatedReport(ctx context.Context, opts *EmailGetAggregatedReportOptions) (EmailGetAggregatedReportResult, *Response, error) {
	var zero EmailGetAggregatedReportResult
	q := opts.toQuery()
	ro := requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"smtp", "statistics", "aggregatedReport"},
		query:        q,
	}
	var out EmailGetAggregatedReportResult
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return zero, resp, err
	}
	return out, resp, nil
}

// ListEvents executes GET /smtp/statistics/events: Get all your transactional email activity (unaggregated events)
func (s *TransactionalEmailsService) ListEvents(ctx context.Context, opts *EmailListEventsOptions) (EmailListEventsResult, *Response, error) {
	var zero EmailListEventsResult
	q := opts.toQuery()
	ro := requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"smtp", "statistics", "events"},
		query:        q,
	}
	var out EmailListEventsResult
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return zero, resp, err
	}
	return out, resp, nil
}

// ListReports executes GET /smtp/statistics/reports: Get your transactional email activity aggregated per day.
func (s *TransactionalEmailsService) ListReports(ctx context.Context, opts *EmailListReportsOptions) (EmailListReportsResult, *Response, error) {
	var zero EmailListReportsResult
	q := opts.toQuery()
	ro := requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"smtp", "statistics", "reports"},
		query:        q,
	}
	var out EmailListReportsResult
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return zero, resp, err
	}
	return out, resp, nil
}

// PreviewTemplate executes POST /smtp/template/preview: Generate the rendered preview of transactional template.
func (s *TransactionalEmailsService) PreviewTemplate(ctx context.Context, req PreviewTemplateParams) (EmailPreviewTemplateResult, *Response, error) {
	var zero EmailPreviewTemplateResult
	ro := requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"smtp", "template", "preview"},
		body:         req,
	}
	var out EmailPreviewTemplateResult
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return zero, resp, err
	}
	return out, resp, nil
}

// ListTemplates executes GET /smtp/templates: Get the list of email templates.
func (s *TransactionalEmailsService) ListTemplates(ctx context.Context, opts *EmailListTemplatesOptions) (EmailListTemplatesResult, *Response, error) {
	var zero EmailListTemplatesResult
	q := opts.toQuery()
	ro := requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"smtp", "templates"},
		query:        q,
	}
	var out EmailListTemplatesResult
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return zero, resp, err
	}
	return out, resp, nil
}

// CreateTemplate executes POST /smtp/templates: Create an email template.
func (s *TransactionalEmailsService) CreateTemplate(ctx context.Context, req EmailCreateTemplateParams) (IDResult, *Response, error) {
	var zero IDResult
	ro := requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"smtp", "templates"},
		body:         req,
	}
	var out IDResult
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return zero, resp, err
	}
	return out, resp, nil
}

// GetTemplate executes GET /smtp/templates/{templateId}: Returns the template information.
func (s *TransactionalEmailsService) GetTemplate(ctx context.Context, templateID string) (SMTPTemplate, *Response, error) {
	var zero SMTPTemplate
	if templateID == "" {
		return zero, nil, errors.New("brevo: templateId must not be empty")
	}
	ro := requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"smtp", "templates", templateID},
	}
	var out SMTPTemplate
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return zero, resp, err
	}
	return out, resp, nil
}

// UpdateTemplate executes PUT /smtp/templates/{templateId}: Update an email template.
func (s *TransactionalEmailsService) UpdateTemplate(ctx context.Context, templateID string, req EmailUpdateTemplateParams) (*Response, error) {
	if templateID == "" {
		return nil, errors.New("brevo: templateId must not be empty")
	}
	ro := requestOptions{
		method:       http.MethodPut,
		pathSegments: []string{"smtp", "templates", templateID},
		body:         req,
	}
	return s.client.do(ctx, ro, nil)
}

// DeleteTemplate executes DELETE /smtp/templates/{templateId}: Delete an inactive email template.
//
// This operation sends messages, spends credits, or mutates/deletes account
// state and is never retried automatically after failure.
func (s *TransactionalEmailsService) DeleteTemplate(ctx context.Context, templateID int64) (*Response, error) {
	if templateID <= 0 {
		return nil, errors.New("brevo: templateId must be positive")
	}
	ro := requestOptions{
		method:       http.MethodDelete,
		pathSegments: []string{"smtp", "templates", strconv.FormatInt(templateID, 10)},
	}
	return s.client.do(ctx, ro, nil)
}

// SendTestTemplate executes POST /smtp/templates/{templateId}/sendTest: Send a template to your test list.
//
// This operation sends messages, spends credits, or mutates/deletes account
// state and is never retried automatically after failure.
func (s *TransactionalEmailsService) SendTestTemplate(ctx context.Context, templateID int64, req SendTestEmailParams) (*Response, error) {
	if templateID <= 0 {
		return nil, errors.New("brevo: templateId must be positive")
	}
	ro := requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"smtp", "templates", strconv.FormatInt(templateID, 10), "sendTest"},
		body:         req,
	}
	return s.client.do(ctx, ro, nil)
}
