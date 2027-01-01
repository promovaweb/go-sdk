package brevo

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"strconv"
	"strings"
)

// RewardService provides operations for Brevo loyalty rewards, offers, and vouchers.
type RewardService struct {
	// client is the parent Brevo API client.
	client *Client
}

// RewardListOffersOptions holds optional query parameters for [RewardService.ListOffers].
type RewardListOffersOptions struct {
	// Limit sets the "limit" query parameter.
	Limit *int64
	// Offset sets the "offset" query parameter.
	Offset *int64
	// State sets the "state" query parameter.
	State string
	// Version sets the "version" query parameter.
	Version string
}

// toQuery encodes o into URL query values.
func (o *RewardListOffersOptions) toQuery() url.Values {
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
	if strings.TrimSpace(o.State) != "" {
		q.Set("state", o.State)
	}
	if strings.TrimSpace(o.Version) != "" {
		q.Set("version", o.Version)
	}
	return q
}

// RewardRevokeVouchersOptions holds optional query parameters for [RewardService.RevokeVouchers].
type RewardRevokeVouchersOptions struct {
	// AttributedRewardIDs sets the "attributedRewardIds" query parameter.
	AttributedRewardIDs string
}

// toQuery encodes o into URL query values.
func (o *RewardRevokeVouchersOptions) toQuery() url.Values {
	q := url.Values{}
	if o == nil {
		return q
	}
	if strings.TrimSpace(o.AttributedRewardIDs) != "" {
		q.Set("attributedRewardIds", o.AttributedRewardIDs)
	}
	return q
}

// RewardGetOptions holds optional query parameters for [RewardService.Get].
type RewardGetOptions struct {
	// Version sets the "version" query parameter.
	Version string
}

// toQuery encodes o into URL query values.
func (o *RewardGetOptions) toQuery() url.Values {
	q := url.Values{}
	if o == nil {
		return q
	}
	if strings.TrimSpace(o.Version) != "" {
		q.Set("version", o.Version)
	}
	return q
}

// RewardListVouchersOptions holds optional query parameters for [RewardService.ListVouchers].
type RewardListVouchersOptions struct {
	// Limit sets the "limit" query parameter.
	Limit *int64
	// Offset sets the "offset" query parameter.
	Offset *int64
	// Sort sets the "sort" query parameter.
	Sort string
	// SortField sets the "sortField" query parameter.
	SortField string
	// ContactID sets the "contactId" query parameter.
	ContactID *int64
	// MetadataKeyValue sets the "metadata_key_value" query parameter.
	MetadataKeyValue string
	// RewardID sets the "rewardId" query parameter.
	RewardID string
}

// toQuery encodes o into URL query values.
func (o *RewardListVouchersOptions) toQuery() url.Values {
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
	if strings.TrimSpace(o.SortField) != "" {
		q.Set("sortField", o.SortField)
	}
	if o.ContactID != nil {
		q.Set("contactId", strconv.FormatInt(*o.ContactID, 10))
	}
	if strings.TrimSpace(o.MetadataKeyValue) != "" {
		q.Set("metadata_key_value", o.MetadataKeyValue)
	}
	if strings.TrimSpace(o.RewardID) != "" {
		q.Set("rewardId", o.RewardID)
	}
	return q
}

// GetCodeCount executes GET /loyalty/offer/programs/{pid}/code-pools/{cpid}/codes-count: Get code count.
func (s *RewardService) GetCodeCount(ctx context.Context, programID string, codePoolID string) (RewardGetCodeCountResult, *Response, error) {
	var zero RewardGetCodeCountResult
	if programID == "" {
		return zero, nil, errors.New("brevo: pid must not be empty")
	}
	if codePoolID == "" {
		return zero, nil, errors.New("brevo: cpid must not be empty")
	}
	ro := requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"loyalty", "offer", "programs", programID, "code-pools", codePoolID, "codes-count"},
	}
	var out RewardGetCodeCountResult
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return zero, resp, err
	}
	return out, resp, nil
}

// ListOffers executes GET /loyalty/offer/programs/{pid}/offers: Get Reward Page API.
func (s *RewardService) ListOffers(ctx context.Context, programID string, opts *RewardListOffersOptions) (RewardListOffersResult, *Response, error) {
	var zero RewardListOffersResult
	if programID == "" {
		return zero, nil, errors.New("brevo: pid must not be empty")
	}
	q := opts.toQuery()
	ro := requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"loyalty", "offer", "programs", programID, "offers"},
		query:        q,
	}
	var out RewardListOffersResult
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return zero, resp, err
	}
	return out, resp, nil
}

// CreateOffer executes POST /loyalty/offer/programs/{pid}/offers: Create a reward.
func (s *RewardService) CreateOffer(ctx context.Context, programID string, req RewardCreateOfferParams) (RewardCreateOfferResult, *Response, error) {
	var zero RewardCreateOfferResult
	if programID == "" {
		return zero, nil, errors.New("brevo: pid must not be empty")
	}
	ro := requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"loyalty", "offer", "programs", programID, "offers"},
		body:         req,
	}
	var out RewardCreateOfferResult
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return zero, resp, err
	}
	return out, resp, nil
}

// CreateVoucher executes POST /loyalty/offer/programs/{pid}/rewards/attribute: Create a voucher.
func (s *RewardService) CreateVoucher(ctx context.Context, programID string, req RewardCreateVoucherParams) (RewardCreateVoucherResult, *Response, error) {
	var zero RewardCreateVoucherResult
	if programID == "" {
		return zero, nil, errors.New("brevo: pid must not be empty")
	}
	ro := requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"loyalty", "offer", "programs", programID, "rewards", "attribute"},
		body:         req,
	}
	var out RewardCreateVoucherResult
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return zero, resp, err
	}
	return out, resp, nil
}

// RedeemVoucher executes POST /loyalty/offer/programs/{pid}/rewards/redeem: Create redeem voucher request.
func (s *RewardService) RedeemVoucher(ctx context.Context, programID string, req RewardRedeemVoucherParams) (Redeem, *Response, error) {
	var zero Redeem
	if programID == "" {
		return zero, nil, errors.New("brevo: pid must not be empty")
	}
	ro := requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"loyalty", "offer", "programs", programID, "rewards", "redeem"},
		body:         req,
	}
	var out Redeem
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return zero, resp, err
	}
	return out, resp, nil
}

// CompleteRedeemTransaction executes POST /loyalty/offer/programs/{pid}/rewards/redeem/{tid}/complete: Complete redeem voucher request.
func (s *RewardService) CompleteRedeemTransaction(ctx context.Context, programID string, transactionID string) (Redeem, *Response, error) {
	var zero Redeem
	if programID == "" {
		return zero, nil, errors.New("brevo: pid must not be empty")
	}
	if transactionID == "" {
		return zero, nil, errors.New("brevo: tid must not be empty")
	}
	ro := requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"loyalty", "offer", "programs", programID, "rewards", "redeem", transactionID, "complete"},
	}
	var out Redeem
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return zero, resp, err
	}
	return out, resp, nil
}

// RevokeVouchers executes DELETE /loyalty/offer/programs/{pid}/rewards/revoke: Revoke vouchers.
//
// This operation sends messages, spends credits, or mutates/deletes account
// state and is never retried automatically after failure.
func (s *RewardService) RevokeVouchers(ctx context.Context, programID string, opts *RewardRevokeVouchersOptions) (*Response, error) {
	if programID == "" {
		return nil, errors.New("brevo: pid must not be empty")
	}
	q := opts.toQuery()
	ro := requestOptions{
		method:       http.MethodDelete,
		pathSegments: []string{"loyalty", "offer", "programs", programID, "rewards", "revoke"},
		query:        q,
	}
	return s.client.do(ctx, ro, nil)
}

// Validate executes POST /loyalty/offer/programs/{pid}/rewards/validate: Validate a reward.
func (s *RewardService) Validate(ctx context.Context, programID string, req RewardValidateParams) (RewardValidateResult, *Response, error) {
	var zero RewardValidateResult
	if programID == "" {
		return zero, nil, errors.New("brevo: pid must not be empty")
	}
	ro := requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"loyalty", "offer", "programs", programID, "rewards", "validate"},
		body:         req,
	}
	var out RewardValidateResult
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return zero, resp, err
	}
	return out, resp, nil
}

// Get executes GET /loyalty/offer/programs/{pid}/rewards/{rid}: Get reward information.
func (s *RewardService) Get(ctx context.Context, programID string, rewardID string, opts *RewardGetOptions) (RewardGetResult, *Response, error) {
	var zero RewardGetResult
	if programID == "" {
		return zero, nil, errors.New("brevo: pid must not be empty")
	}
	if rewardID == "" {
		return zero, nil, errors.New("brevo: rid must not be empty")
	}
	q := opts.toQuery()
	ro := requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"loyalty", "offer", "programs", programID, "rewards", rewardID},
		query:        q,
	}
	var out RewardGetResult
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return zero, resp, err
	}
	return out, resp, nil
}

// ListVouchers executes GET /loyalty/offer/programs/{pid}/vouchers: Get voucher for a contact.
func (s *RewardService) ListVouchers(ctx context.Context, programID string, opts *RewardListVouchersOptions) (RewardListVouchersResult, *Response, error) {
	var zero RewardListVouchersResult
	if programID == "" {
		return zero, nil, errors.New("brevo: pid must not be empty")
	}
	q := opts.toQuery()
	ro := requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"loyalty", "offer", "programs", programID, "vouchers"},
		query:        q,
	}
	var out RewardListVouchersResult
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return zero, resp, err
	}
	return out, resp, nil
}
