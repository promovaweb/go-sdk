package brevo

import (
	"context"
	"errors"
	"net/http"
)

// PaymentsService provides operations for Brevo payment requests.
type PaymentsService struct {
	// client is the parent Brevo API client.
	client *Client
}

// Create executes POST /payments/requests: Create a payment request.
//
// This operation sends messages, spends credits, or mutates/deletes account
// state and is never retried automatically after failure.
func (s *PaymentsService) Create(ctx context.Context, req PaymentsCreateParams) (PaymentsCreateResult, *Response, error) {
	var zero PaymentsCreateResult
	ro := requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"payments", "requests"},
		body:         req,
	}
	var out PaymentsCreateResult
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return zero, resp, err
	}
	return out, resp, nil
}

// Get executes GET /payments/requests/{id}: Get payment request details.
//
// This operation sends messages, spends credits, or mutates/deletes account
// state and is never retried automatically after failure.
func (s *PaymentsService) Get(ctx context.Context, id string) (PaymentsGetResult, *Response, error) {
	var zero PaymentsGetResult
	if id == "" {
		return zero, nil, errors.New("brevo: id must not be empty")
	}
	ro := requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"payments", "requests", id},
	}
	var out PaymentsGetResult
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return zero, resp, err
	}
	return out, resp, nil
}

// Delete executes DELETE /payments/requests/{id}: Delete a payment request.
//
// This operation sends messages, spends credits, or mutates/deletes account
// state and is never retried automatically after failure.
func (s *PaymentsService) Delete(ctx context.Context, id string) (*Response, error) {
	if id == "" {
		return nil, errors.New("brevo: id must not be empty")
	}
	ro := requestOptions{
		method:       http.MethodDelete,
		pathSegments: []string{"payments", "requests", id},
	}
	return s.client.do(ctx, ro, nil)
}
