package brevo

import (
	"context"
	"net/http"
	"net/url"
	"strconv"
	"strings"
)

// SMSTemplatesService provides operations for Brevo transactional SMS templates.
type SMSTemplatesService struct {
	// client is the parent Brevo API client.
	client *Client
}

// SMSTemplateListOptions holds optional query parameters for [SMSTemplatesService.List].
type SMSTemplateListOptions struct {
	// Limit sets the "limit" query parameter.
	Limit *int64
	// Offset sets the "offset" query parameter.
	Offset *int64
	// Sort sets the "sort" query parameter.
	Sort string
}

// toQuery encodes o into URL query values.
func (o *SMSTemplateListOptions) toQuery() url.Values {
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
	if strings.TrimSpace(o.Sort) != "" {
		q.Set("sort", o.Sort)
	}
	return q
}

// List executes GET /transactionalSMS/templates: Return all your created SMS templates.
func (s *SMSTemplatesService) List(ctx context.Context, opts *SMSTemplateListOptions) (SMSTemplateListResult, *Response, error) {
	var zero SMSTemplateListResult
	q := opts.toQuery()
	ro := requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"transactionalSMS", "templates"},
		query:        q,
	}
	var out SMSTemplateListResult
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return zero, resp, err
	}
	return out, resp, nil
}
