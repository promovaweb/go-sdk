package asaas

import (
	"context"
	"errors"
	"iter"
	"net/http"
)

// LeanPayment represents the summarized payment payload returned by
// /v3/lean/payments endpoints.
type LeanPayment struct {
	// Object is the Asaas resource type ("payment").
	Object string `json:"object"`
	// ID is the unique Asaas payment identifier.
	ID string `json:"id"`
	// DateCreated is the calendar date when the charge was created (YYYY-MM-DD).
	DateCreated Date `json:"dateCreated"`
	// CustomerID is the unique identifier of the billed customer.
	CustomerID string `json:"customerId"`
	// SubscriptionID is the owning subscription identifier, if any.
	SubscriptionID string `json:"subscriptionId"`
	// InstallmentID is the owning installment identifier, if any.
	InstallmentID string `json:"installmentId"`
	// PaymentLinkID is the originating payment link identifier, if any.
	PaymentLinkID string `json:"paymentLinkId"`
	// Value is the gross charge amount in BRL.
	Value Money `json:"value"`
	// NetValue is the net amount credited after Asaas fees, in BRL.
	NetValue *Money `json:"netValue"`
	// OriginalValue is the original charge amount before adjustments, in BRL.
	OriginalValue *Money `json:"originalValue"`
	// InterestValue is the accrued interest and fine amount, in BRL.
	InterestValue *Money `json:"interestValue"`
	// Description is the charge description.
	Description string `json:"description"`
	// BillingType is the payment method for this charge.
	BillingType BillingType `json:"billingType"`
	// CreditCard holds masked card details when created with a credit card.
	CreditCard *CreditCardInfo `json:"creditCard"`
	// CanBePaidAfterDueDate reports whether the boleto can be paid after due date.
	CanBePaidAfterDueDate bool `json:"canBePaidAfterDueDate"`
	// PixTransactionID is the associated Pix transaction identifier, if any.
	PixTransactionID string `json:"pixTransactionId"`
	// Status is the current payment lifecycle status.
	Status PaymentStatus `json:"status"`
	// DueDate is the current due date of the charge (YYYY-MM-DD).
	DueDate Date `json:"dueDate"`
	// OriginalDueDate is the original due date of the charge (YYYY-MM-DD).
	OriginalDueDate Date `json:"originalDueDate"`
	// PaymentDate is the date the payment was confirmed (YYYY-MM-DD).
	PaymentDate Date `json:"paymentDate"`
	// CustomerPaymentDate is the date the customer paid (YYYY-MM-DD).
	CustomerPaymentDate Date `json:"customerPaymentDate"`
	// InstallmentNumber is the 1-based installment index when part of an installment.
	InstallmentNumber *int `json:"installmentNumber"`
	// ExternalReference is the caller's external identifier.
	ExternalReference string `json:"externalReference"`
	// Deleted reports whether the charge was soft-deleted.
	Deleted bool `json:"deleted"`
	// Anticipated reports whether the charge was anticipated.
	Anticipated bool `json:"anticipated"`
	// Anticipable reports whether the charge is eligible for anticipation.
	Anticipable bool `json:"anticipable"`
	// CreditDate is the date funds were credited (YYYY-MM-DD).
	CreditDate Date `json:"creditDate"`
	// ConfirmedDate is the date the payment was confirmed (YYYY-MM-DD).
	ConfirmedDate Date `json:"confirmedDate"`
	// TransactionReceiptURL is the URL to the payment receipt, when available.
	TransactionReceiptURL string `json:"transactionReceiptUrl"`
	// DuplicatedPaymentID is the identifier of a duplicated charge, if any.
	DuplicatedPaymentID string `json:"duplicatedPaymentId"`
	// Discount holds early-payment discount settings.
	Discount *PaymentDiscount `json:"discount"`
	// Fine holds late-payment fine settings.
	Fine *PaymentFine `json:"fine"`
	// Interest holds late-payment monthly interest settings.
	Interest *PaymentInterest `json:"interest"`
	// PostalService reports whether the bank slip is mailed via Correios.
	PostalService bool `json:"postalService"`
	// ThreeDSecureChallengeURL is the 3DS2 challenge URL when required.
	ThreeDSecureChallengeURL string `json:"threeDSecureChallengeUrl"`
}

// resourceID implements [hasResourceID] so 2xx responses missing an id return
// [*ResponseDecodeError].
func (p *LeanPayment) resourceID() string { return p.ID }

// LeanPaymentsService provides operations on summarized payment resources
// (/v3/lean/payments). It is safe for concurrent use.
type LeanPaymentsService struct {
	// client is the parent [Client] used to execute HTTP requests.
	client *Client
}

// Get retrieves a single [LeanPayment] by id (GET /v3/lean/payments/{id}).
func (s *LeanPaymentsService) Get(ctx context.Context, id string) (LeanPayment, *Response, error) {
	var out LeanPayment
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"lean", "payments", id},
	}, &out)
	if err != nil {
		return LeanPayment{}, resp, err
	}
	return out, resp, nil
}

// List retrieves a [Page] of [LeanPayment] resources matching opts
// (GET /v3/lean/payments).
func (s *LeanPaymentsService) List(ctx context.Context, opts PaymentListOptions) (Page[LeanPayment], *Response, error) {
	query, err := opts.toQuery()
	if err != nil {
		return Page[LeanPayment]{}, nil, err
	}
	var out Page[LeanPayment]
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"lean", "payments"},
		query:        query,
	}, &out)
	if err != nil {
		return Page[LeanPayment]{}, resp, err
	}
	return out, resp, nil
}

// All returns a lazy [iter.Seq2] iterator over all [LeanPayment] resources
// matching opts.
func (s *LeanPaymentsService) All(ctx context.Context, opts PaymentListOptions) iter.Seq2[LeanPayment, error] {
	return paginate(ctx, opts.ListOptions, func(ctx context.Context, pageOpts ListOptions) (Page[LeanPayment], error) {
		cur := opts
		cur.ListOptions = pageOpts
		page, _, err := s.List(ctx, cur)
		return page, err
	})
}

// Create creates a new charge returning a [LeanPayment]
// (POST /v3/lean/payments). Create is never retried automatically.
func (s *LeanPaymentsService) Create(ctx context.Context, in PaymentCreate) (LeanPayment, *Response, error) {
	if err := in.validate(); err != nil {
		return LeanPayment{}, nil, err
	}
	var out LeanPayment
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"lean", "payments"},
		body:         in,
	}, &out)
	if err != nil {
		return LeanPayment{}, resp, err
	}
	return out, resp, nil
}

// CreateWithCreditCard creates a credit card charge returning a [LeanPayment]
// (POST /v3/lean/payments/). It is never retried automatically.
func (s *LeanPaymentsService) CreateWithCreditCard(ctx context.Context, in PaymentCreateWithCreditCard) (LeanPayment, *Response, error) {
	if err := in.validate(); err != nil {
		return LeanPayment{}, nil, err
	}
	var out LeanPayment
	resp, err := s.client.do(ctx, requestOptions{
		method:        http.MethodPost,
		pathSegments:  []string{"lean", "payments"},
		trailingSlash: true,
		body:          in,
	}, &out)
	if err != nil {
		return LeanPayment{}, resp, err
	}
	return out, resp, nil
}

// Update modifies an existing charge returning a [LeanPayment]
// (PUT /v3/lean/payments/{id}). It is never retried automatically.
func (s *LeanPaymentsService) Update(ctx context.Context, id string, in PaymentUpdate) (LeanPayment, *Response, error) {
	if err := in.validate(); err != nil {
		return LeanPayment{}, nil, err
	}
	var out LeanPayment
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPut,
		pathSegments: []string{"lean", "payments", id},
		body:         in,
	}, &out)
	if err != nil {
		return LeanPayment{}, resp, err
	}
	return out, resp, nil
}

// Delete removes an existing charge (DELETE /v3/lean/payments/{id}). It is
// never retried automatically.
func (s *LeanPaymentsService) Delete(ctx context.Context, id string) (PaymentDeleteResult, *Response, error) {
	var out PaymentDeleteResult
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodDelete,
		pathSegments: []string{"lean", "payments", id},
	}, &out)
	if err != nil {
		return PaymentDeleteResult{}, resp, err
	}
	return out, resp, nil
}

// Restore restores a removed charge returning a [LeanPayment]
// (POST /v3/lean/payments/{id}/restore). It is never retried automatically.
func (s *LeanPaymentsService) Restore(ctx context.Context, id string) (LeanPayment, *Response, error) {
	var out LeanPayment
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"lean", "payments", id, "restore"},
		body:         struct{}{},
	}, &out)
	if err != nil {
		return LeanPayment{}, resp, err
	}
	return out, resp, nil
}

// CaptureAuthorized captures a pre-authorized charge returning a [LeanPayment]
// (POST /v3/lean/payments/{id}/captureAuthorizedPayment). It is never retried
// automatically.
func (s *LeanPaymentsService) CaptureAuthorized(ctx context.Context, id string) (LeanPayment, *Response, error) {
	var out LeanPayment
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"lean", "payments", id, "captureAuthorizedPayment"},
		body:         struct{}{},
	}, &out)
	if err != nil {
		return LeanPayment{}, resp, err
	}
	return out, resp, nil
}

// ReceiveInCash marks a charge as received in cash returning a [LeanPayment]
// (POST /v3/lean/payments/{id}/receiveInCash). It is never retried
// automatically.
func (s *LeanPaymentsService) ReceiveInCash(ctx context.Context, id string, in PaymentReceiveInCash) (LeanPayment, *Response, error) {
	if in.Value != nil && (in.Value.Currency() == "" || in.Value.Minor() <= 0) {
		return LeanPayment{}, nil, errors.New("asaas: payment receive in cash requires positive value when set")
	}
	var out LeanPayment
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"lean", "payments", id, "receiveInCash"},
		body:         in,
	}, &out)
	if err != nil {
		return LeanPayment{}, resp, err
	}
	return out, resp, nil
}

// UndoReceivedInCash reverts a cash-receipt confirmation returning a
// [LeanPayment] (POST /v3/lean/payments/{id}/undoReceivedInCash). It is never
// retried automatically.
func (s *LeanPaymentsService) UndoReceivedInCash(ctx context.Context, id string) (LeanPayment, *Response, error) {
	var out LeanPayment
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"lean", "payments", id, "undoReceivedInCash"},
		body:         struct{}{},
	}, &out)
	if err != nil {
		return LeanPayment{}, resp, err
	}
	return out, resp, nil
}

// Refund refunds a charge returning a [LeanPayment]
// (POST /v3/lean/payments/{id}/refund). It is never retried automatically.
func (s *LeanPaymentsService) Refund(ctx context.Context, id string, in PaymentRefundRequest) (LeanPayment, *Response, error) {
	if in.Value != nil && (in.Value.Currency() == "" || in.Value.Minor() <= 0) {
		return LeanPayment{}, nil, errors.New("asaas: payment refund requires positive value when set")
	}
	for _, sp := range in.SplitRefunds {
		if sp.Value.Currency() == "" || sp.Value.Minor() <= 0 {
			return LeanPayment{}, nil, errors.New("asaas: payment split refund requires positive value")
		}
	}
	var out LeanPayment
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"lean", "payments", id, "refund"},
		body:         in,
	}, &out)
	if err != nil {
		return LeanPayment{}, resp, err
	}
	return out, resp, nil
}
