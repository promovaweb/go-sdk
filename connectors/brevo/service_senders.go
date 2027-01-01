package brevo

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"strconv"
	"strings"
)

// SendersService provides operations for Brevo verified email senders and dedicated IPs.
type SendersService struct {
	// client is the parent Brevo API client.
	client *Client
}

// SendersListOptions holds optional query parameters for [SendersService.List].
type SendersListOptions struct {
	// IP sets the "ip" query parameter.
	IP string
	// Domain sets the "domain" query parameter.
	Domain string
}

// toQuery encodes o into URL query values.
func (o *SendersListOptions) toQuery() url.Values {
	q := url.Values{}
	if o == nil {
		return q
	}
	if strings.TrimSpace(o.IP) != "" {
		q.Set("ip", o.IP)
	}
	if strings.TrimSpace(o.Domain) != "" {
		q.Set("domain", o.Domain)
	}
	return q
}

// List executes GET /senders: Get email senders.
func (s *SendersService) List(ctx context.Context, opts *SendersListOptions) (SendersListResult, *Response, error) {
	var zero SendersListResult
	q := opts.toQuery()
	ro := requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"senders"},
		query:        q,
	}
	var out SendersListResult
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return zero, resp, err
	}
	return out, resp, nil
}

// Create executes POST /senders: Create email sender.
func (s *SendersService) Create(ctx context.Context, req CreateSenderParams) (SendersCreateResult, *Response, error) {
	var zero SendersCreateResult
	ro := requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"senders"},
		body:         req,
	}
	var out SendersCreateResult
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return zero, resp, err
	}
	return out, resp, nil
}

// ListAllIPs executes GET /senders/ips: Get all the dedicated IPs for your account.
func (s *SendersService) ListAllIPs(ctx context.Context) (SendersListAllIPsResult, *Response, error) {
	var zero SendersListAllIPsResult
	ro := requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"senders", "ips"},
	}
	var out SendersListAllIPsResult
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return zero, resp, err
	}
	return out, resp, nil
}

// Update executes PUT /senders/{senderId}: Update a sender.
func (s *SendersService) Update(ctx context.Context, senderID int64, req UpdateSenderParams) (*Response, error) {
	if senderID <= 0 {
		return nil, errors.New("brevo: senderId must be positive")
	}
	ro := requestOptions{
		method:       http.MethodPut,
		pathSegments: []string{"senders", strconv.FormatInt(senderID, 10)},
		body:         req,
	}
	return s.client.do(ctx, ro, nil)
}

// Delete executes DELETE /senders/{senderId}: Delete a sender.
//
// This operation sends messages, spends credits, or mutates/deletes account
// state and is never retried automatically after failure.
func (s *SendersService) Delete(ctx context.Context, senderID int64) (*Response, error) {
	if senderID <= 0 {
		return nil, errors.New("brevo: senderId must be positive")
	}
	ro := requestOptions{
		method:       http.MethodDelete,
		pathSegments: []string{"senders", strconv.FormatInt(senderID, 10)},
	}
	return s.client.do(ctx, ro, nil)
}

// ListIPs executes GET /senders/{senderId}/ips: Get all the dedicated IPs for a specific sender.
func (s *SendersService) ListIPs(ctx context.Context, senderID int64) (SendersListIPsResult, *Response, error) {
	var zero SendersListIPsResult
	if senderID <= 0 {
		return zero, nil, errors.New("brevo: senderId must be positive")
	}
	ro := requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"senders", strconv.FormatInt(senderID, 10), "ips"},
	}
	var out SendersListIPsResult
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return zero, resp, err
	}
	return out, resp, nil
}

// ValidateOTP executes PUT /senders/{senderId}/validate: Validate a sender using OTP.
func (s *SendersService) ValidateOTP(ctx context.Context, senderID int64, req SendersValidateOTPParams) (*Response, error) {
	if senderID <= 0 {
		return nil, errors.New("brevo: senderId must be positive")
	}
	ro := requestOptions{
		method:       http.MethodPut,
		pathSegments: []string{"senders", strconv.FormatInt(senderID, 10), "validate"},
		body:         req,
	}
	return s.client.do(ctx, ro, nil)
}
