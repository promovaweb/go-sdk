package asaas

import (
	"context"
	"errors"
	"iter"
	"net/http"
	"strings"
)

// MobilePhoneRecharge represents a mobile phone top-up
// (/v3/mobilePhoneRecharges).
type MobilePhoneRecharge struct {
	// ID is the unique recharge identifier.
	ID string `json:"id"`
	// Value is the recharge amount in BRL.
	Value Money `json:"value"`
	// PhoneNumber is the recharged mobile number.
	PhoneNumber string `json:"phoneNumber"`
	// Status is the recharge status.
	Status string `json:"status"`
	// CanBeCancelled reports whether the recharge can be canceled.
	CanBeCancelled bool `json:"canBeCancelled"`
	// OperatorName is the carrier name.
	OperatorName string `json:"operatorName"`
}

// resourceID implements [hasResourceID].
func (r *MobilePhoneRecharge) resourceID() string { return r.ID }

// MobilePhoneRechargeCreate holds parameters for requesting a mobile phone
// recharge (POST /v3/mobilePhoneRecharges).
type MobilePhoneRechargeCreate struct {
	// Value is the recharge amount in BRL (required).
	Value Money `json:"value"`
	// PhoneNumber is the target phone number with DDD (required).
	PhoneNumber string `json:"phoneNumber"`
}

// validate checks required fields on [MobilePhoneRechargeCreate].
func (in MobilePhoneRechargeCreate) validate() error {
	if in.Value.Currency() == "" || in.Value.Minor() <= 0 {
		return errors.New("asaas: mobile phone recharge create requires positive value")
	}
	if strings.TrimSpace(in.PhoneNumber) == "" {
		return errors.New("asaas: mobile phone recharge create requires phoneNumber")
	}
	return nil
}

// MobilePhoneRechargeProviderValue describes one available recharge option for
// a carrier.
type MobilePhoneRechargeProviderValue struct {
	// Name is the recharge plan name.
	Name string `json:"name"`
	// Description is the recharge plan description.
	Description string `json:"description"`
	// Bonus describes any carrier bonus.
	Bonus string `json:"bonus"`
	// MinValue is the minimum allowed amount in BRL.
	MinValue *Money `json:"minValue"`
	// MaxValue is the maximum allowed amount in BRL.
	MaxValue *Money `json:"maxValue"`
}

// MobilePhoneRechargeProvider holds the carrier name and available recharge
// amounts returned by GET /v3/mobilePhoneRecharges/{phoneNumber}/provider.
type MobilePhoneRechargeProvider struct {
	// Name is the mobile carrier name.
	Name string `json:"name"`
	// Values lists available recharge plans and amounts.
	Values []MobilePhoneRechargeProviderValue `json:"values"`
}

// MobileRechargesService provides mobile phone recharge operations
// (/v3/mobilePhoneRecharges). It is safe for concurrent use.
type MobileRechargesService struct {
	// client is the parent [Client] used to execute HTTP requests.
	client *Client
}

// Get retrieves a single [MobilePhoneRecharge] by id
// (GET /v3/mobilePhoneRecharges/{id}).
func (s *MobileRechargesService) Get(ctx context.Context, id string) (MobilePhoneRecharge, *Response, error) {
	var out MobilePhoneRecharge
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"mobilePhoneRecharges", id},
	}, &out)
	if err != nil {
		return MobilePhoneRecharge{}, resp, err
	}
	return out, resp, nil
}

// List retrieves a [Page] of [MobilePhoneRecharge] resources
// (GET /v3/mobilePhoneRecharges).
func (s *MobileRechargesService) List(ctx context.Context, opts ListOptions) (Page[MobilePhoneRecharge], *Response, error) {
	query, err := opts.toQuery()
	if err != nil {
		return Page[MobilePhoneRecharge]{}, nil, err
	}
	var out Page[MobilePhoneRecharge]
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"mobilePhoneRecharges"},
		query:        query,
	}, &out)
	if err != nil {
		return Page[MobilePhoneRecharge]{}, resp, err
	}
	return out, resp, nil
}

// All returns a lazy [iter.Seq2] iterator over all [MobilePhoneRecharge]
// resources.
func (s *MobileRechargesService) All(ctx context.Context, opts ListOptions) iter.Seq2[MobilePhoneRecharge, error] {
	return paginate(ctx, opts, func(ctx context.Context, pageOpts ListOptions) (Page[MobilePhoneRecharge], error) {
		page, _, err := s.List(ctx, pageOpts)
		return page, err
	})
}

// Create requests a mobile phone recharge (POST /v3/mobilePhoneRecharges).
// Because this operation moves money, it is never retried automatically on 5xx
// or dropped connections.
func (s *MobileRechargesService) Create(ctx context.Context, in MobilePhoneRechargeCreate) (MobilePhoneRecharge, *Response, error) {
	if err := in.validate(); err != nil {
		return MobilePhoneRecharge{}, nil, err
	}
	var out MobilePhoneRecharge
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"mobilePhoneRecharges"},
		body:         in,
	}, &out)
	if err != nil {
		return MobilePhoneRecharge{}, resp, err
	}
	return out, resp, nil
}

// Cancel cancels a pending mobile phone recharge
// (POST /v3/mobilePhoneRecharges/{id}/cancel). It is never retried
// automatically.
func (s *MobileRechargesService) Cancel(ctx context.Context, id string) (MobilePhoneRecharge, *Response, error) {
	var out MobilePhoneRecharge
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"mobilePhoneRecharges", id, "cancel"},
		body:         struct{}{},
	}, &out)
	if err != nil {
		return MobilePhoneRecharge{}, resp, err
	}
	return out, resp, nil
}

// FindProvider discovers the carrier and available values for phoneNumber
// (GET /v3/mobilePhoneRecharges/{phoneNumber}/provider).
func (s *MobileRechargesService) FindProvider(ctx context.Context, phoneNumber string) (MobilePhoneRechargeProvider, *Response, error) {
	var out MobilePhoneRechargeProvider
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"mobilePhoneRecharges", phoneNumber, "provider"},
	}, &out)
	if err != nil {
		return MobilePhoneRechargeProvider{}, resp, err
	}
	return out, resp, nil
}
