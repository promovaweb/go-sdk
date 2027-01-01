package brevo

import (
	"context"
	"net/http"
	"net/url"
	"strconv"
	"strings"
)

// TransactionalWhatsAppService provides operations for Brevo transactional WhatsApp messages and events.
type TransactionalWhatsAppService struct {
	// client is the parent Brevo API client.
	client *Client
}

// WhatsAppListEventsOptions holds optional query parameters for [TransactionalWhatsAppService.ListEvents].
type WhatsAppListEventsOptions struct {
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
	// ContactNumber sets the "contactNumber" query parameter.
	ContactNumber string
	// Event sets the "event" query parameter.
	Event string
	// Sort sets the "sort" query parameter.
	Sort string
}

// toQuery encodes o into URL query values.
func (o *WhatsAppListEventsOptions) toQuery() url.Values {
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
	if strings.TrimSpace(o.ContactNumber) != "" {
		q.Set("contactNumber", o.ContactNumber)
	}
	if strings.TrimSpace(o.Event) != "" {
		q.Set("event", o.Event)
	}
	if strings.TrimSpace(o.Sort) != "" {
		q.Set("sort", o.Sort)
	}
	return q
}

// Send executes POST /whatsapp/sendMessage: Send a WhatsApp message.
//
// This operation sends messages, spends credits, or mutates/deletes account
// state and is never retried automatically after failure.
func (s *TransactionalWhatsAppService) Send(ctx context.Context, req SendWhatsAppParams) (MessageIDResult, *Response, error) {
	var zero MessageIDResult
	ro := requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"whatsapp", "sendMessage"},
		body:         req,
	}
	var out MessageIDResult
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return zero, resp, err
	}
	return out, resp, nil
}

// ListEvents executes GET /whatsapp/statistics/events: Get all your WhatsApp activity (unaggregated events)
func (s *TransactionalWhatsAppService) ListEvents(ctx context.Context, opts *WhatsAppListEventsOptions) (WhatsAppListEventsResult, *Response, error) {
	var zero WhatsAppListEventsResult
	q := opts.toQuery()
	ro := requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"whatsapp", "statistics", "events"},
		query:        q,
	}
	var out WhatsAppListEventsResult
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return zero, resp, err
	}
	return out, resp, nil
}
