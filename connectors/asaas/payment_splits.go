package asaas

import (
	"context"
	"iter"
	"net/http"
	"net/url"
)

// SplitPaymentInfo holds summary information about the payment that generated
// a paid or received split.
type SplitPaymentInfo struct {
	// ID is the unique Asaas payment identifier.
	ID string `json:"id"`
	// ExternalReference is the caller's external identifier on the payment.
	ExternalReference string `json:"externalReference"`
	// ConfirmedDate is the payment confirmation date (YYYY-MM-DD).
	ConfirmedDate Date `json:"confirmedDate"`
	// InvoiceNumber is the sequential Asaas invoice number.
	InvoiceNumber string `json:"invoiceNumber"`
}

// PaymentSplitRecord represents a paid or received split returned by
// /v3/payments/splits/paid and /v3/payments/splits/received.
type PaymentSplitRecord struct {
	// ID is the unique split identifier.
	ID string `json:"id"`
	// WalletID is the destination wallet identifier.
	WalletID string `json:"walletId"`
	// OriginAccountID is the Asaas account identifier that originated the split.
	OriginAccountID string `json:"originAccountId"`
	// DestinationAccountID is the Asaas account identifier that receives the split.
	DestinationAccountID string `json:"destinationAccountId"`
	// FixedValue is the fixed split amount in BRL, when configured.
	FixedValue *Money `json:"fixedValue"`
	// PercentualValue is the percentage split rate, when configured.
	PercentualValue *Decimal `json:"percentualValue"`
	// TotalValue is the effective split value in BRL.
	TotalValue *Money `json:"totalValue"`
	// CancellationReason explains why the split was canceled, if applicable.
	CancellationReason SplitCancellationReason `json:"cancellationReason"`
	// Status is the current split status.
	Status SplitStatus `json:"status"`
	// ExternalReference is the caller's external identifier for the split.
	ExternalReference string `json:"externalReference"`
	// Description is a free-form note about the split.
	Description string `json:"description"`
	// CreditDate is the date the split value is credited (YYYY-MM-DD).
	CreditDate Date `json:"creditDate"`
	// Payment holds summary details of the associated payment.
	Payment *SplitPaymentInfo `json:"payment"`
}

// SplitListOptions configures pagination and filters for listing paid or
// received splits.
type SplitListOptions struct {
	// ListOptions holds pagination parameters (Limit, Offset, MaxPages).
	ListOptions
	// PaymentID filters splits belonging to a specific payment.
	PaymentID string
	// Status filters splits by status.
	Status SplitStatus
	// PaymentConfirmedDateFrom filters by payment confirmed date >= (paymentConfirmedDate[ge]).
	PaymentConfirmedDateFrom Date
	// PaymentConfirmedDateTo filters by payment confirmed date <= (paymentConfirmedDate[le]).
	PaymentConfirmedDateTo Date
	// CreditDateFrom filters by split credit date >= (creditDate[ge]).
	CreditDateFrom Date
	// CreditDateTo filters by split credit date <= (creditDate[le]).
	CreditDateTo Date
}

// toQuery validates pagination bounds and encodes o into URL query parameters.
func (o SplitListOptions) toQuery() (url.Values, error) {
	q, err := o.ListOptions.toQuery()
	if err != nil {
		return nil, err
	}
	setIfNonEmpty(q, "paymentId", o.PaymentID)
	setIfNonEmpty(q, "status", string(o.Status))
	setDateIfValid(q, "paymentConfirmedDate[ge]", o.PaymentConfirmedDateFrom)
	setDateIfValid(q, "paymentConfirmedDate[le]", o.PaymentConfirmedDateTo)
	setDateIfValid(q, "creditDate[ge]", o.CreditDateFrom)
	setDateIfValid(q, "creditDate[le]", o.CreditDateTo)
	return q, nil
}

// ListPaidSplits retrieves a [Page] of splits paid by the account
// (GET /v3/payments/splits/paid).
func (s *PaymentsService) ListPaidSplits(ctx context.Context, opts SplitListOptions) (Page[PaymentSplitRecord], *Response, error) {
	query, err := opts.toQuery()
	if err != nil {
		return Page[PaymentSplitRecord]{}, nil, err
	}
	var out Page[PaymentSplitRecord]
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"payments", "splits", "paid"},
		query:        query,
	}, &out)
	if err != nil {
		return Page[PaymentSplitRecord]{}, resp, err
	}
	return out, resp, nil
}

// AllPaidSplits returns a lazy [iter.Seq2] iterator over all paid splits
// matching opts.
func (s *PaymentsService) AllPaidSplits(ctx context.Context, opts SplitListOptions) iter.Seq2[PaymentSplitRecord, error] {
	return paginate(ctx, opts.ListOptions, func(ctx context.Context, pageOpts ListOptions) (Page[PaymentSplitRecord], error) {
		cur := opts
		cur.ListOptions = pageOpts
		page, _, err := s.ListPaidSplits(ctx, cur)
		return page, err
	})
}

// GetPaidSplit retrieves a single paid split by id
// (GET /v3/payments/splits/paid/{id}).
func (s *PaymentsService) GetPaidSplit(ctx context.Context, id string) (PaymentSplitRecord, *Response, error) {
	var out PaymentSplitRecord
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"payments", "splits", "paid", id},
	}, &out)
	if err != nil {
		return PaymentSplitRecord{}, resp, err
	}
	return out, resp, nil
}

// ListReceivedSplits retrieves a [Page] of splits received by the account
// (GET /v3/payments/splits/received).
func (s *PaymentsService) ListReceivedSplits(ctx context.Context, opts SplitListOptions) (Page[PaymentSplitRecord], *Response, error) {
	query, err := opts.toQuery()
	if err != nil {
		return Page[PaymentSplitRecord]{}, nil, err
	}
	var out Page[PaymentSplitRecord]
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"payments", "splits", "received"},
		query:        query,
	}, &out)
	if err != nil {
		return Page[PaymentSplitRecord]{}, resp, err
	}
	return out, resp, nil
}

// AllReceivedSplits returns a lazy [iter.Seq2] iterator over all received
// splits matching opts.
func (s *PaymentsService) AllReceivedSplits(ctx context.Context, opts SplitListOptions) iter.Seq2[PaymentSplitRecord, error] {
	return paginate(ctx, opts.ListOptions, func(ctx context.Context, pageOpts ListOptions) (Page[PaymentSplitRecord], error) {
		cur := opts
		cur.ListOptions = pageOpts
		page, _, err := s.ListReceivedSplits(ctx, cur)
		return page, err
	})
}

// GetReceivedSplit retrieves a single received split by id
// (GET /v3/payments/splits/received/{id}).
func (s *PaymentsService) GetReceivedSplit(ctx context.Context, id string) (PaymentSplitRecord, *Response, error) {
	var out PaymentSplitRecord
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"payments", "splits", "received", id},
	}, &out)
	if err != nil {
		return PaymentSplitRecord{}, resp, err
	}
	return out, resp, nil
}
