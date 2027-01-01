package brevo

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"strings"
)

// TierService provides operations for Brevo loyalty tier groups and tiers.
type TierService struct {
	// client is the parent Brevo API client.
	client *Client
}

// TierListGroupsOptions holds optional query parameters for [TierService.ListGroups].
type TierListGroupsOptions struct {
	// Version sets the "version" query parameter.
	Version string
}

// toQuery encodes o into URL query values.
func (o *TierListGroupsOptions) toQuery() url.Values {
	q := url.Values{}
	if o == nil {
		return q
	}
	if strings.TrimSpace(o.Version) != "" {
		q.Set("version", o.Version)
	}
	return q
}

// TierGetGroupOptions holds optional query parameters for [TierService.GetGroup].
type TierGetGroupOptions struct {
	// Version sets the "version" query parameter.
	Version string
}

// toQuery encodes o into URL query values.
func (o *TierGetGroupOptions) toQuery() url.Values {
	q := url.Values{}
	if o == nil {
		return q
	}
	if strings.TrimSpace(o.Version) != "" {
		q.Set("version", o.Version)
	}
	return q
}

// TierListOptions holds optional query parameters for [TierService.List].
type TierListOptions struct {
	// Version sets the "version" query parameter.
	Version string
}

// toQuery encodes o into URL query values.
func (o *TierListOptions) toQuery() url.Values {
	q := url.Values{}
	if o == nil {
		return q
	}
	if strings.TrimSpace(o.Version) != "" {
		q.Set("version", o.Version)
	}
	return q
}

// AssignSubscription executes POST /loyalty/tier/programs/{pid}/contacts/{cid}/tiers/{tid}: Assign a tier.
func (s *TierService) AssignSubscription(ctx context.Context, programID string, contactID string, tierID string) (TierAssignSubscriptionResult, *Response, error) {
	var zero TierAssignSubscriptionResult
	if programID == "" {
		return zero, nil, errors.New("brevo: pid must not be empty")
	}
	if contactID == "" {
		return zero, nil, errors.New("brevo: cid must not be empty")
	}
	if tierID == "" {
		return zero, nil, errors.New("brevo: tid must not be empty")
	}
	ro := requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"loyalty", "tier", "programs", programID, "contacts", contactID, "tiers", tierID},
	}
	var out TierAssignSubscriptionResult
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return zero, resp, err
	}
	return out, resp, nil
}

// ListGroups executes GET /loyalty/tier/programs/{pid}/tier-groups: List tier groups.
func (s *TierService) ListGroups(ctx context.Context, programID string, opts *TierListGroupsOptions) (TierListGroupsResult, *Response, error) {
	var zero TierListGroupsResult
	if programID == "" {
		return zero, nil, errors.New("brevo: pid must not be empty")
	}
	q := opts.toQuery()
	ro := requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"loyalty", "tier", "programs", programID, "tier-groups"},
		query:        q,
	}
	var out TierListGroupsResult
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return zero, resp, err
	}
	return out, resp, nil
}

// CreateGroup executes POST /loyalty/tier/programs/{pid}/tier-groups: Create a tier group.
func (s *TierService) CreateGroup(ctx context.Context, programID string, req TierCreateGroupParams) (TierGroup, *Response, error) {
	var zero TierGroup
	if programID == "" {
		return zero, nil, errors.New("brevo: pid must not be empty")
	}
	ro := requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"loyalty", "tier", "programs", programID, "tier-groups"},
		body:         req,
	}
	var out TierGroup
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return zero, resp, err
	}
	return out, resp, nil
}

// GetGroup executes GET /loyalty/tier/programs/{pid}/tier-groups/{gid}: Get tier group.
func (s *TierService) GetGroup(ctx context.Context, programID string, groupID string, opts *TierGetGroupOptions) (TierGroup, *Response, error) {
	var zero TierGroup
	if programID == "" {
		return zero, nil, errors.New("brevo: pid must not be empty")
	}
	if groupID == "" {
		return zero, nil, errors.New("brevo: gid must not be empty")
	}
	q := opts.toQuery()
	ro := requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"loyalty", "tier", "programs", programID, "tier-groups", groupID},
		query:        q,
	}
	var out TierGroup
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return zero, resp, err
	}
	return out, resp, nil
}

// UpdateGroup executes PUT /loyalty/tier/programs/{pid}/tier-groups/{gid}: Update tier group.
func (s *TierService) UpdateGroup(ctx context.Context, programID string, groupID string, req TierUpdateGroupParams) (TierGroup, *Response, error) {
	var zero TierGroup
	if programID == "" {
		return zero, nil, errors.New("brevo: pid must not be empty")
	}
	if groupID == "" {
		return zero, nil, errors.New("brevo: gid must not be empty")
	}
	if req.TierOrder == nil {
		return zero, nil, errors.New("brevo: tierOrder must not be nil; pass an empty slice to clear tier order")
	}
	ro := requestOptions{
		method:       http.MethodPut,
		pathSegments: []string{"loyalty", "tier", "programs", programID, "tier-groups", groupID},
		body:         req,
	}
	var out TierGroup
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return zero, resp, err
	}
	return out, resp, nil
}

// DeleteGroup executes DELETE /loyalty/tier/programs/{pid}/tier-groups/{gid}: Delete tier group.
//
// This operation sends messages, spends credits, or mutates/deletes account
// state and is never retried automatically after failure.
func (s *TierService) DeleteGroup(ctx context.Context, programID string, groupID string) (string, *Response, error) {
	var zero string
	if programID == "" {
		return zero, nil, errors.New("brevo: pid must not be empty")
	}
	if groupID == "" {
		return zero, nil, errors.New("brevo: gid must not be empty")
	}
	ro := requestOptions{
		method:       http.MethodDelete,
		pathSegments: []string{"loyalty", "tier", "programs", programID, "tier-groups", groupID},
	}
	var out string
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return zero, resp, err
	}
	return out, resp, nil
}

// Create executes POST /loyalty/tier/programs/{pid}/tier-groups/{gid}/tiers: Create a tier.
func (s *TierService) Create(ctx context.Context, programID string, groupID string, req TierCreateParams) (Tier, *Response, error) {
	var zero Tier
	if programID == "" {
		return zero, nil, errors.New("brevo: pid must not be empty")
	}
	if groupID == "" {
		return zero, nil, errors.New("brevo: gid must not be empty")
	}
	ro := requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"loyalty", "tier", "programs", programID, "tier-groups", groupID, "tiers"},
		body:         req,
	}
	var out Tier
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return zero, resp, err
	}
	return out, resp, nil
}

// List executes GET /loyalty/tier/programs/{pid}/tiers: List tiers.
func (s *TierService) List(ctx context.Context, programID string, opts *TierListOptions) (TierListResult, *Response, error) {
	var zero TierListResult
	if programID == "" {
		return zero, nil, errors.New("brevo: pid must not be empty")
	}
	q := opts.toQuery()
	ro := requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"loyalty", "tier", "programs", programID, "tiers"},
		query:        q,
	}
	var out TierListResult
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return zero, resp, err
	}
	return out, resp, nil
}

// Update executes PUT /loyalty/tier/programs/{pid}/tiers/{tid}: Update tier.
func (s *TierService) Update(ctx context.Context, programID string, tierID string, req TierUpdateParams) (Tier, *Response, error) {
	var zero Tier
	if programID == "" {
		return zero, nil, errors.New("brevo: pid must not be empty")
	}
	if tierID == "" {
		return zero, nil, errors.New("brevo: tid must not be empty")
	}
	if req.AccessConditions == nil {
		return zero, nil, errors.New("brevo: accessConditions must not be nil; pass an empty slice to clear access conditions")
	}
	if req.TierRewards == nil {
		return zero, nil, errors.New("brevo: tierRewards must not be nil; pass an empty slice to clear tier rewards")
	}
	ro := requestOptions{
		method:       http.MethodPut,
		pathSegments: []string{"loyalty", "tier", "programs", programID, "tiers", tierID},
		body:         req,
	}
	var out Tier
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return zero, resp, err
	}
	return out, resp, nil
}

// Delete executes DELETE /loyalty/tier/programs/{pid}/tiers/{tid}: Delete tier.
//
// This operation sends messages, spends credits, or mutates/deletes account
// state and is never retried automatically after failure.
func (s *TierService) Delete(ctx context.Context, programID string, tierID string) (string, *Response, error) {
	var zero string
	if programID == "" {
		return zero, nil, errors.New("brevo: pid must not be empty")
	}
	if tierID == "" {
		return zero, nil, errors.New("brevo: tid must not be empty")
	}
	ro := requestOptions{
		method:       http.MethodDelete,
		pathSegments: []string{"loyalty", "tier", "programs", programID, "tiers", tierID},
	}
	var out string
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return zero, resp, err
	}
	return out, resp, nil
}
