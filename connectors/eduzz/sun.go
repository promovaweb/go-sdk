package eduzz

import (
	"context"
	"encoding/json"
	"net/http"
)

// SunService provides access to Checkout Sun endpoints under /sun/v1.
type SunService struct {
	// client is the owning Eduzz API client.
	client *Client
}

// SunCartItem represents a single product item inside a Checkout Sun cart.
type SunCartItem struct {
	// ProductID is the Eduzz product identifier.
	ProductID string `json:"productId"`
	// Description is the item description shown at checkout.
	Description string `json:"description"`
	// Price is the exact item price in BRL.
	Price Money `json:"price"`
	// Quantity is the item quantity.
	Quantity int `json:"quantity"`
}

// SunCartAddress represents the customer address on a Checkout Sun cart.
type SunCartAddress struct {
	// Street is the street name.
	Street string `json:"street"`
	// Number is the street number.
	Number string `json:"number"`
	// Neighborhood is the neighborhood or district.
	Neighborhood string `json:"neighborhood"`
	// Complement is the address complement.
	Complement string `json:"complement"`
	// PostalCode is the postal code (CEP).
	PostalCode string `json:"postalCode"`
	// State is the state code.
	State string `json:"state"`
}

// SunCartCustomer represents the buyer pre-filled in a Checkout Sun cart.
type SunCartCustomer struct {
	// Email is the buyer email address.
	Email string `json:"email"`
	// Name is the buyer full name.
	Name string `json:"name"`
	// Cellphone is the buyer mobile phone.
	Cellphone string `json:"cellphone"`
	// Document is the buyer tax document (CPF/CNPJ).
	Document string `json:"document"`
	// Address is the buyer address.
	Address SunCartAddress `json:"address"`
}

// CreateSunCartInput is the request payload for POST /sun/v1/cart.
type CreateSunCartInput struct {
	// OrderID is the caller-supplied external order identifier.
	OrderID string `json:"orderId"`
	// PostbackURL is the callback URL notified on payment events.
	PostbackURL string `json:"postbackUrl"`
	// ReturnURL is the browser redirect URL after checkout.
	ReturnURL string `json:"returnUrl"`
	// Installments is the maximum number of installments allowed.
	Installments int `json:"installments"`
	// ShippingValue is the exact shipping cost without float64.
	ShippingValue Decimal `json:"shippingValue"`
	// Items lists the products consolidated into the cart.
	Items []SunCartItem `json:"items"`
	// Customer holds pre-filled buyer data.
	Customer SunCartCustomer `json:"customer"`
}

// SunCart represents the created Checkout Sun cart returned by POST /sun/v1/cart.
type SunCart struct {
	// ID is the created cart identifier.
	ID string `json:"id"`
	// Key is the public cart key.
	Key string `json:"key"`
	// OrderID is the caller-supplied order identifier.
	OrderID string `json:"orderId"`
	// PaymentURL is the checkout URL to redirect the buyer to.
	PaymentURL string `json:"paymentUrl"`
	// PostbackURL is the registered postback URL.
	PostbackURL string `json:"postbackUrl"`
	// ReturnURL is the registered return URL.
	ReturnURL string `json:"returnUrl"`
	// Installments is the configured installment count.
	Installments int `json:"installments"`
	// Items lists the cart items.
	Items []SunCartItem `json:"items"`
	// Customer holds the buyer details.
	Customer SunCartCustomer `json:"customer"`
	// Extra preserves unknown JSON fields returned by the API.
	Extra map[string]json.RawMessage `json:"-"`
}

// CreateCart creates a consolidated Checkout Sun shopping cart
// (POST /sun/v1/cart).
//
// This operation creates a checkout billing session and is never retried
// automatically.
func (s *SunService) CreateCart(ctx context.Context, in CreateSunCartInput) (SunCart, *Response, error) {
	var out SunCart
	resp, err := s.client.do(ctx, requestOptions{
		method:        http.MethodPost,
		pathSegments:  []string{"sun", "v1", "cart"},
		body:          in,
		sideEffecting: true,
	}, &out)
	if err != nil {
		return SunCart{}, resp, err
	}
	return out, resp, nil
}
