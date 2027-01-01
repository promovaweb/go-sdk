package brevo

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"strconv"
	"strings"
)

// ProgramService provides operations for Brevo loyalty programs and subscriptions.
type ProgramService struct {
	// client is the parent Brevo API client.
	client *Client
}

// ProgramListOptions holds optional query parameters for [ProgramService.List].
type ProgramListOptions struct {
	// Limit sets the "limit" query parameter.
	Limit *int64
	// Offset sets the "offset" query parameter.
	Offset *int64
	// SortField sets the "sort_field" query parameter.
	SortField string
	// Sort sets the "sort" query parameter.
	Sort string
}

// toQuery encodes o into URL query values.
func (o *ProgramListOptions) toQuery() url.Values {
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
	if strings.TrimSpace(o.SortField) != "" {
		q.Set("sort_field", o.SortField)
	}
	if strings.TrimSpace(o.Sort) != "" {
		q.Set("sort", o.Sort)
	}
	return q
}

// ProgramGetAccountInfoOptions holds optional query parameters for [ProgramService.GetAccountInfo].
type ProgramGetAccountInfoOptions struct {
	// ContactID sets the "contactId" query parameter.
	ContactID string
	// Params sets the "params" query parameter.
	Params string
	// LoyaltySubscriptionID sets the "loyaltySubscriptionId" query parameter.
	LoyaltySubscriptionID string
	// IncludeInternal sets the "includeInternal" query parameter.
	IncludeInternal *bool
}

// toQuery encodes o into URL query values.
func (o *ProgramGetAccountInfoOptions) toQuery() url.Values {
	q := url.Values{}
	if o == nil {
		return q
	}
	if strings.TrimSpace(o.ContactID) != "" {
		q.Set("contactId", o.ContactID)
	}
	if strings.TrimSpace(o.Params) != "" {
		q.Set("params", o.Params)
	}
	if strings.TrimSpace(o.LoyaltySubscriptionID) != "" {
		q.Set("loyaltySubscriptionId", o.LoyaltySubscriptionID)
	}
	if o.IncludeInternal != nil {
		q.Set("includeInternal", strconv.FormatBool(*o.IncludeInternal))
	}
	return q
}

// ProgramRemoveSubscriptionMembersOptions holds optional query parameters for [ProgramService.RemoveSubscriptionMembers].
type ProgramRemoveSubscriptionMembersOptions struct {
	// MemberContactIDs sets the "memberContactIds" query parameter.
	MemberContactIDs string
}

// toQuery encodes o into URL query values.
func (o *ProgramRemoveSubscriptionMembersOptions) toQuery() url.Values {
	q := url.Values{}
	if o == nil {
		return q
	}
	if strings.TrimSpace(o.MemberContactIDs) != "" {
		q.Set("memberContactIds", o.MemberContactIDs)
	}
	return q
}

// List executes GET /loyalty/config/programs: Get loyalty program list.
func (s *ProgramService) List(ctx context.Context, opts *ProgramListOptions) (ProgramListResult, *Response, error) {
	var zero ProgramListResult
	q := opts.toQuery()
	ro := requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"loyalty", "config", "programs"},
		query:        q,
	}
	var out ProgramListResult
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return zero, resp, err
	}
	return out, resp, nil
}

// Create executes POST /loyalty/config/programs: Create loyalty program.
func (s *ProgramService) Create(ctx context.Context, req ProgramCreateParams) (LoyaltyProgram, *Response, error) {
	var zero LoyaltyProgram
	ro := requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"loyalty", "config", "programs"},
		body:         req,
	}
	var out LoyaltyProgram
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return zero, resp, err
	}
	return out, resp, nil
}

// Get executes GET /loyalty/config/programs/{pid}: Get loyalty program Info.
func (s *ProgramService) Get(ctx context.Context, programID string) (LoyaltyProgram, *Response, error) {
	var zero LoyaltyProgram
	if programID == "" {
		return zero, nil, errors.New("brevo: pid must not be empty")
	}
	ro := requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"loyalty", "config", "programs", programID},
	}
	var out LoyaltyProgram
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return zero, resp, err
	}
	return out, resp, nil
}

// Update executes PUT /loyalty/config/programs/{pid}: Update loyalty program.
func (s *ProgramService) Update(ctx context.Context, programID string, req ProgramUpdateParams) (LoyaltyProgram, *Response, error) {
	var zero LoyaltyProgram
	if programID == "" {
		return zero, nil, errors.New("brevo: pid must not be empty")
	}
	ro := requestOptions{
		method:       http.MethodPut,
		pathSegments: []string{"loyalty", "config", "programs", programID},
		body:         req,
	}
	var out LoyaltyProgram
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return zero, resp, err
	}
	return out, resp, nil
}

// UpdatePartial executes PATCH /loyalty/config/programs/{pid}: Partially update loyalty program.
func (s *ProgramService) UpdatePartial(ctx context.Context, programID string, req ProgramUpdatePartialParams) (LoyaltyProgram, *Response, error) {
	var zero LoyaltyProgram
	if programID == "" {
		return zero, nil, errors.New("brevo: pid must not be empty")
	}
	ro := requestOptions{
		method:       http.MethodPatch,
		pathSegments: []string{"loyalty", "config", "programs", programID},
		body:         req,
	}
	var out LoyaltyProgram
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return zero, resp, err
	}
	return out, resp, nil
}

// Delete executes DELETE /loyalty/config/programs/{pid}: Delete Loyalty Program.
//
// This operation sends messages, spends credits, or mutates/deletes account
// state and is never retried automatically after failure.
func (s *ProgramService) Delete(ctx context.Context, programID string) (*Response, error) {
	if programID == "" {
		return nil, errors.New("brevo: pid must not be empty")
	}
	ro := requestOptions{
		method:       http.MethodDelete,
		pathSegments: []string{"loyalty", "config", "programs", programID},
	}
	return s.client.do(ctx, ro, nil)
}

// GetAccountInfo executes GET /loyalty/config/programs/{pid}/account-info: Get Subscription Data.
func (s *ProgramService) GetAccountInfo(ctx context.Context, programID string, opts *ProgramGetAccountInfoOptions) (ProgramGetAccountInfoResult, *Response, error) {
	var zero ProgramGetAccountInfoResult
	if programID == "" {
		return zero, nil, errors.New("brevo: pid must not be empty")
	}
	q := opts.toQuery()
	ro := requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"loyalty", "config", "programs", programID, "account-info"},
		query:        q,
	}
	var out ProgramGetAccountInfoResult
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return zero, resp, err
	}
	return out, resp, nil
}

// DeleteContactSubscription executes DELETE /loyalty/config/programs/{pid}/contact/{cid}: Delete subscription.
//
// This operation sends messages, spends credits, or mutates/deletes account
// state and is never retried automatically after failure.
func (s *ProgramService) DeleteContactSubscription(ctx context.Context, programID string, contactID int64) (*Response, error) {
	if programID == "" {
		return nil, errors.New("brevo: pid must not be empty")
	}
	if contactID <= 0 {
		return nil, errors.New("brevo: cid must be positive")
	}
	ro := requestOptions{
		method:       http.MethodDelete,
		pathSegments: []string{"loyalty", "config", "programs", programID, "contact", strconv.FormatInt(contactID, 10)},
	}
	return s.client.do(ctx, ro, nil)
}

// Publish executes POST /loyalty/config/programs/{pid}/publish: Publish loyalty program.
func (s *ProgramService) Publish(ctx context.Context, programID string) (*Response, error) {
	if programID == "" {
		return nil, errors.New("brevo: pid must not be empty")
	}
	ro := requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"loyalty", "config", "programs", programID, "publish"},
	}
	return s.client.do(ctx, ro, nil)
}

// AddSubscriptionMember executes POST /loyalty/config/programs/{pid}/subscription-members: Create subscription member.
func (s *ProgramService) AddSubscriptionMember(ctx context.Context, programID string, req ProgramAddSubscriptionMemberParams) (ProgramAddSubscriptionMemberResult, *Response, error) {
	var zero ProgramAddSubscriptionMemberResult
	if programID == "" {
		return zero, nil, errors.New("brevo: pid must not be empty")
	}
	ro := requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"loyalty", "config", "programs", programID, "subscription-members"},
		body:         req,
	}
	var out ProgramAddSubscriptionMemberResult
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return zero, resp, err
	}
	return out, resp, nil
}

// RemoveSubscriptionMembers executes DELETE /loyalty/config/programs/{pid}/subscription-members: Delete subscription member.
//
// This operation sends messages, spends credits, or mutates/deletes account
// state and is never retried automatically after failure.
func (s *ProgramService) RemoveSubscriptionMembers(ctx context.Context, programID string, opts *ProgramRemoveSubscriptionMembersOptions) (*Response, error) {
	if programID == "" {
		return nil, errors.New("brevo: pid must not be empty")
	}
	q := opts.toQuery()
	ro := requestOptions{
		method:       http.MethodDelete,
		pathSegments: []string{"loyalty", "config", "programs", programID, "subscription-members"},
		query:        q,
	}
	return s.client.do(ctx, ro, nil)
}

// CreateSubscription executes POST /loyalty/config/programs/{pid}/subscriptions: Create subscription.
func (s *ProgramService) CreateSubscription(ctx context.Context, programID string, req ProgramCreateSubscriptionParams) (ProgramCreateSubscriptionResult, *Response, error) {
	var zero ProgramCreateSubscriptionResult
	if programID == "" {
		return zero, nil, errors.New("brevo: pid must not be empty")
	}
	ro := requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"loyalty", "config", "programs", programID, "subscriptions"},
		body:         req,
	}
	var out ProgramCreateSubscriptionResult
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return zero, resp, err
	}
	return out, resp, nil
}
