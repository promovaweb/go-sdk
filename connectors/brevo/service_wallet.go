package brevo

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"strconv"
)

// WalletService provides operations for Brevo loyalty wallet passes.
type WalletService struct {
	// client is the parent Brevo API client.
	client *Client
}

// WalletGetPassInstallURLOptions holds optional query parameters for [WalletService.GetPassInstallURL].
type WalletGetPassInstallURLOptions struct {
	// ByExtID sets the "byExtId" query parameter.
	ByExtID *bool
}

// toQuery encodes o into URL query values.
func (o *WalletGetPassInstallURLOptions) toQuery() url.Values {
	q := url.Values{}
	if o == nil {
		return q
	}
	if o.ByExtID != nil {
		q.Set("byExtId", strconv.FormatBool(*o.ByExtID))
	}
	return q
}

// GetPassInstallURL executes GET /wallet/passes/{passId}/installUrl/{contactId}: Get a pass installation URL for a contact.
//
// This operation sends messages, spends credits, or mutates/deletes account
// state and is never retried automatically after failure.
func (s *WalletService) GetPassInstallURL(ctx context.Context, passID string, contactID string, opts *WalletGetPassInstallURLOptions) (WalletPassInstallURL, *Response, error) {
	var zero WalletPassInstallURL
	if passID == "" {
		return zero, nil, errors.New("brevo: passId must not be empty")
	}
	if contactID == "" {
		return zero, nil, errors.New("brevo: contactId must not be empty")
	}
	q := opts.toQuery()
	ro := requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"wallet", "passes", passID, "installUrl", contactID},
		query:        q,
	}
	var out WalletPassInstallURL
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return zero, resp, err
	}
	return out, resp, nil
}

// RedeemPass executes POST /wallet/passes/{installationId}/redeem: Redeem a wallet pass.
//
// This operation sends messages, spends credits, or mutates/deletes account
// state and is never retried automatically after failure.
func (s *WalletService) RedeemPass(ctx context.Context, installationID string, req WalletPassRedeemParams) (WalletPassRedeemResult, *Response, error) {
	var zero WalletPassRedeemResult
	if installationID == "" {
		return zero, nil, errors.New("brevo: installationId must not be empty")
	}
	ro := requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"wallet", "passes", installationID, "redeem"},
		body:         req,
	}
	var out WalletPassRedeemResult
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return zero, resp, err
	}
	return out, resp, nil
}
