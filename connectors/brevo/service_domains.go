package brevo

import (
	"context"
	"errors"
	"net/http"
)

// DomainsService provides operations for Brevo sending domains and DNS authentication.
type DomainsService struct {
	// client is the parent Brevo API client.
	client *Client
}

// List executes GET /senders/domains: Get the list of all sender domains.
func (s *DomainsService) List(ctx context.Context) (DomainsListResult, *Response, error) {
	var zero DomainsListResult
	ro := requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"senders", "domains"},
	}
	var out DomainsListResult
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return zero, resp, err
	}
	return out, resp, nil
}

// Create executes POST /senders/domains: Create a new sender domain.
func (s *DomainsService) Create(ctx context.Context, req CreateDomainParams) (DomainsCreateResult, *Response, error) {
	var zero DomainsCreateResult
	ro := requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"senders", "domains"},
		body:         req,
	}
	var out DomainsCreateResult
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return zero, resp, err
	}
	return out, resp, nil
}

// Get executes GET /senders/domains/{domainName}: Get a sender domain configuration.
func (s *DomainsService) Get(ctx context.Context, domainName string) (DomainsGetResult, *Response, error) {
	var zero DomainsGetResult
	if domainName == "" {
		return zero, nil, errors.New("brevo: domainName must not be empty")
	}
	ro := requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"senders", "domains", domainName},
	}
	var out DomainsGetResult
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return zero, resp, err
	}
	return out, resp, nil
}

// Delete executes DELETE /senders/domains/{domainName}: Delete a sender domain.
//
// This operation sends messages, spends credits, or mutates/deletes account
// state and is never retried automatically after failure.
func (s *DomainsService) Delete(ctx context.Context, domainName string) (*Response, error) {
	if domainName == "" {
		return nil, errors.New("brevo: domainName must not be empty")
	}
	ro := requestOptions{
		method:       http.MethodDelete,
		pathSegments: []string{"senders", "domains", domainName},
	}
	return s.client.do(ctx, ro, nil)
}

// Authenticate executes PUT /senders/domains/{domainName}/authenticate: Authenticate a sender domain.
func (s *DomainsService) Authenticate(ctx context.Context, domainName string) (DomainsAuthenticateResult, *Response, error) {
	var zero DomainsAuthenticateResult
	if domainName == "" {
		return zero, nil, errors.New("brevo: domainName must not be empty")
	}
	ro := requestOptions{
		method:       http.MethodPut,
		pathSegments: []string{"senders", "domains", domainName, "authenticate"},
	}
	var out DomainsAuthenticateResult
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return zero, resp, err
	}
	return out, resp, nil
}
