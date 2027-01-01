package asaas

import (
	"context"
	"errors"
	"iter"
	"net/http"
	"net/url"
)

// ChargebackListOptions configures pagination and filters for
// GET /v3/chargebacks/.
type ChargebackListOptions struct {
	// ListOptions holds pagination parameters.
	ListOptions
	// CreditCardBrand filters by card brand.
	CreditCardBrand CreditCardBrand
	// OriginDisputeDateFrom filters by originDisputeDate[ge].
	OriginDisputeDateFrom Date
	// OriginDisputeDateTo filters by originDisputeDate[le].
	OriginDisputeDateTo Date
	// OriginTransactionDateFrom filters by originTransactionDate[ge].
	OriginTransactionDateFrom Date
	// OriginTransactionDateTo filters by originTransactionDate[le].
	OriginTransactionDateTo Date
	// Status filters by chargeback status.
	Status ChargebackStatus
}

// toQuery validates pagination bounds and encodes o into URL query parameters.
func (o ChargebackListOptions) toQuery() (url.Values, error) {
	q, err := o.ListOptions.toQuery()
	if err != nil {
		return nil, err
	}
	setIfNonEmpty(q, "creditCardBrand", string(o.CreditCardBrand))
	setDateIfValid(q, "originDisputeDate[ge]", o.OriginDisputeDateFrom)
	setDateIfValid(q, "originDisputeDate[le]", o.OriginDisputeDateTo)
	setDateIfValid(q, "originTransactionDate[ge]", o.OriginTransactionDateFrom)
	setDateIfValid(q, "originTransactionDate[le]", o.OriginTransactionDateTo)
	setIfNonEmpty(q, "status", string(o.Status))
	return q, nil
}

// ChargebackDisputeResult holds the response returned by
// POST /v3/chargebacks/{id}/dispute.
type ChargebackDisputeResult struct {
	// ChargebackID is the disputed chargeback identifier.
	ChargebackID string `json:"chargebackId"`
	// Status is the dispute status.
	Status ChargebackDisputeStatus `json:"status"`
	// Files lists uploaded evidence filenames.
	Files []string `json:"files"`
}

// ChargebacksService provides chargeback listing, lookup, and dispute
// submission operations (/v3/chargebacks and /v3/payments/{id}/chargeback). It
// is safe for concurrent use.
type ChargebacksService struct {
	// client is the parent [Client] used to execute HTTP requests.
	client *Client
}

// List retrieves a [Page] of [PaymentChargeback] resources
// (GET /v3/chargebacks/).
func (s *ChargebacksService) List(ctx context.Context, opts ChargebackListOptions) (Page[PaymentChargeback], *Response, error) {
	query, err := opts.toQuery()
	if err != nil {
		return Page[PaymentChargeback]{}, nil, err
	}
	var out Page[PaymentChargeback]
	resp, err := s.client.do(ctx, requestOptions{
		method:        http.MethodGet,
		pathSegments:  []string{"chargebacks"},
		trailingSlash: true,
		query:         query,
	}, &out)
	if err != nil {
		return Page[PaymentChargeback]{}, resp, err
	}
	return out, resp, nil
}

// All returns a lazy [iter.Seq2] iterator over all [PaymentChargeback]
// resources matching opts.
func (s *ChargebacksService) All(ctx context.Context, opts ChargebackListOptions) iter.Seq2[PaymentChargeback, error] {
	return paginate(ctx, opts.ListOptions, func(ctx context.Context, pageOpts ListOptions) (Page[PaymentChargeback], error) {
		cur := opts
		cur.ListOptions = pageOpts
		page, _, err := s.List(ctx, cur)
		return page, err
	})
}

// GetByPayment retrieves the chargeback associated with payment id
// (GET /v3/payments/{id}/chargeback).
func (s *ChargebacksService) GetByPayment(ctx context.Context, paymentID string) (PaymentChargeback, *Response, error) {
	var out PaymentChargeback
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"payments", paymentID, "chargeback"},
	}, &out)
	if err != nil {
		return PaymentChargeback{}, resp, err
	}
	return out, resp, nil
}

// CreateDispute submits dispute evidence files as multipart/form-data for
// chargeback id (POST /v3/chargebacks/{id}/dispute). It is never retried
// automatically.
func (s *ChargebacksService) CreateDispute(ctx context.Context, id string, files []UploadFile) (ChargebackDisputeResult, *Response, error) {
	if len(files) == 0 {
		return ChargebackDisputeResult{}, nil, errors.New("asaas: chargeback dispute requires at least one file")
	}
	parts := make([]UploadFile, len(files))
	for i, f := range files {
		if f.FieldName == "" {
			f.FieldName = "files"
		}
		parts[i] = f
	}
	var out ChargebackDisputeResult
	resp, err := s.client.doMultipart(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"chargebacks", id, "dispute"},
	}, uploadForm{files: parts}, &out)
	if err != nil {
		return ChargebackDisputeResult{}, resp, err
	}
	return out, resp, nil
}
