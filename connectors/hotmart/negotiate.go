package hotmart

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
)

// NegotiateService provides installment negotiation operations for overdue
// subscription recurrences.
type NegotiateService struct {
	// client is the parent Hotmart API client.
	client *Client
}

// NegotiateDiscount specifies an optional discount applied during installment
// negotiation.
type NegotiateDiscount struct {
	// Type is the discount type (for example, PERCENTAGE or FIXED).
	Type string `json:"type"`
	// Value is the exact decimal discount value.
	Value Decimal `json:"value"`
}

// NegotiateRequest configures [NegotiateService.Generate].
type NegotiateRequest struct {
	// SubscriptionID is the numeric ID of the overdue subscription.
	SubscriptionID int64 `json:"subscription_id"`
	// Recurrencies lists the overdue recurrence numbers to negotiate.
	Recurrencies []int `json:"recurrencies"`
	// PaymentType is the payment method to generate (for example, BILLET or PIX).
	PaymentType PaymentType `json:"payment_type"`
	// Discount is an optional discount applied to the negotiated total.
	Discount *NegotiateDiscount `json:"discount,omitempty"`
}

// MarshalJSON encodes [NegotiateRequest] ensuring required array fields marshal
// as [] instead of null without mutating the caller's value.
func (r NegotiateRequest) MarshalJSON() ([]byte, error) {
	type alias NegotiateRequest
	r.Recurrencies = nonNilSlice(r.Recurrencies)
	return json.Marshal(alias(r))
}

// NegotiateResponse contains the generated billet or Pix payment data for a
// negotiated installment.
type NegotiateResponse struct {
	// Transaction is the Hotmart transaction code.
	Transaction string `json:"transaction"`
	// PaymentType is the generated payment type (BILLET or PIX).
	PaymentType PaymentType `json:"payment_type"`
	// BilletURL is the bank slip URL when payment_type is BILLET.
	BilletURL string `json:"billet_url"`
	// BilletBarcode is the bank slip barcode when payment_type is BILLET.
	BilletBarcode string `json:"billet_barcode"`
	// PixQRCode is the Pix QR code image/data when payment_type is PIX.
	PixQRCode string `json:"pix_qrcode"`
	// PixCode is the Pix copy-and-paste payload when payment_type is PIX.
	PixCode string `json:"pix_code"`
	// ExpirationDate is the payment expiration timestamp (Unix ms).
	ExpirationDate EpochMillis `json:"expiration_date"`
	// Amount is the negotiated total monetary amount.
	Amount Money `json:"amount"`
}

// Generate creates a billet or Pix payment for overdue subscription
// recurrences via POST /payments/api/v1/installments/negotiate.
//
// WARNING: This operation creates a financial charge/payment instrument. It
// never retries automatically after failure and never follows HTTP redirects.
func (s *NegotiateService) Generate(ctx context.Context, req NegotiateRequest) (NegotiateResponse, *Response, error) {
	if req.SubscriptionID <= 0 {
		return NegotiateResponse{}, nil, errors.New("hotmart: subscription_id must be positive")
	}
	if len(req.Recurrencies) == 0 {
		return NegotiateResponse{}, nil, errors.New("hotmart: recurrencies must not be empty")
	}
	if err := requireNonEmpty("payment_type", string(req.PaymentType)); err != nil {
		return NegotiateResponse{}, nil, err
	}
	var out NegotiateResponse
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"payments", "api", "v1", "installments", "negotiate"},
		body:         req,
	}, &out)
	if err != nil {
		return NegotiateResponse{}, resp, err
	}
	return out, resp, nil
}
