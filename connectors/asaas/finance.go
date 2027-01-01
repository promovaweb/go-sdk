package asaas

import (
	"context"
	"iter"
	"net/http"
	"net/url"
	"strconv"
)

// FinanceBalance holds the current account balance returned by
// GET /v3/finance/balance.
type FinanceBalance struct {
	// Balance is the current available account balance in BRL.
	Balance Money `json:"balance"`
}

// PaymentStatistics holds aggregated charge statistics returned by
// GET /v3/finance/payment/statistics.
type PaymentStatistics struct {
	// Quantity is the number of matching charges.
	Quantity int `json:"quantity"`
	// Value is the gross sum of matching charges in BRL.
	Value Money `json:"value"`
	// NetValue is the net sum of matching charges in BRL.
	NetValue Money `json:"netValue"`
}

// PaymentStatisticsOptions configures filters for
// GET /v3/finance/payment/statistics.
type PaymentStatisticsOptions struct {
	// Customer filters by customer identifier.
	Customer string
	// BillingType filters by payment method.
	BillingType BillingType
	// Status filters by payment status.
	Status PaymentStatus
	// Anticipated filters by whether charges were anticipated.
	Anticipated *bool
	// DateCreatedFrom filters by dateCreated[ge].
	DateCreatedFrom Date
	// DateCreatedTo filters by dateCreated[le].
	DateCreatedTo Date
	// DueDateFrom filters by dueDate[ge].
	DueDateFrom Date
	// DueDateTo filters by dueDate[le].
	DueDateTo Date
	// EstimatedCreditDateFrom filters by estimatedCreditDate[ge].
	EstimatedCreditDateFrom Date
	// EstimatedCreditDateTo filters by estimatedCreditDate[le].
	EstimatedCreditDateTo Date
	// ExternalReference filters by caller external reference.
	ExternalReference string
}

// toQuery encodes o into URL query parameters.
func (o PaymentStatisticsOptions) toQuery() url.Values {
	q := make(url.Values)
	setIfNonEmpty(q, "customer", o.Customer)
	setIfNonEmpty(q, "billingType", string(o.BillingType))
	setIfNonEmpty(q, "status", string(o.Status))
	if o.Anticipated != nil {
		q.Set("anticipated", strconv.FormatBool(*o.Anticipated))
	}
	setDateIfValid(q, "dateCreated[ge]", o.DateCreatedFrom)
	setDateIfValid(q, "dateCreated[le]", o.DateCreatedTo)
	setDateIfValid(q, "dueDate[ge]", o.DueDateFrom)
	setDateIfValid(q, "dueDate[le]", o.DueDateTo)
	setDateIfValid(q, "estimatedCreditDate[ge]", o.EstimatedCreditDateFrom)
	setDateIfValid(q, "estimatedCreditDate[le]", o.EstimatedCreditDateTo)
	setIfNonEmpty(q, "externalReference", o.ExternalReference)
	return q
}

// SplitStatistics holds pending split amounts returned by
// GET /v3/finance/split/statistics.
type SplitStatistics struct {
	// Income is the total incoming split amount in BRL.
	Income Money `json:"income"`
	// Value is the total outgoing split amount in BRL.
	Value Money `json:"value"`
}

// FinancialTransaction represents a single ledger entry from the account
// statement (GET /v3/financialTransactions).
type FinancialTransaction struct {
	// Object is the Asaas resource type ("financialTransaction").
	Object string `json:"object"`
	// ID is the unique transaction identifier.
	ID string `json:"id"`
	// Value is the signed transaction amount in BRL (negative for debits).
	Value Money `json:"value"`
	// Balance is the running account balance after this entry, in BRL.
	Balance Money `json:"balance"`
	// Type is the Asaas financial transaction type code.
	Type string `json:"type"`
	// Date is the entry date (YYYY-MM-DD).
	Date Date `json:"date"`
	// Description is the statement line description.
	Description string `json:"description"`
	// PaymentID is the related payment ID, if any.
	PaymentID string `json:"paymentId"`
	// SplitID is the related split ID, if any.
	SplitID string `json:"splitId"`
	// TransferID is the related transfer ID, if any.
	TransferID string `json:"transferId"`
	// AnticipationID is the related anticipation ID, if any.
	AnticipationID string `json:"anticipationId"`
	// BillID is the related bill payment ID, if any.
	BillID string `json:"billId"`
	// InvoiceID is the related fiscal invoice ID, if any.
	InvoiceID string `json:"invoiceId"`
	// PaymentDunningID is the related dunning ID, if any.
	PaymentDunningID string `json:"paymentDunningId"`
	// CreditBureauReportID is the related credit bureau report ID, if any.
	CreditBureauReportID string `json:"creditBureauReportId"`
}

// FinancialTransactionListOptions configures pagination and date filters for
// GET /v3/financialTransactions.
type FinancialTransactionListOptions struct {
	// ListOptions holds pagination parameters.
	ListOptions
	// StartDate filters entries on or after this date (YYYY-MM-DD).
	StartDate Date
	// FinishDate filters entries on or before this date (YYYY-MM-DD).
	FinishDate Date
	// Order sets sort direction ("asc" or "desc").
	Order string
}

// toQuery validates pagination bounds and encodes o into URL query parameters.
func (o FinancialTransactionListOptions) toQuery() (url.Values, error) {
	q, err := o.ListOptions.toQuery()
	if err != nil {
		return nil, err
	}
	setDateIfValid(q, "startDate", o.StartDate)
	setDateIfValid(q, "finishDate", o.FinishDate)
	setIfNonEmpty(q, "order", o.Order)
	return q, nil
}

// FinanceService provides account balance, payment/split statistics, and
// financial statement operations (/v3/finance and /v3/financialTransactions).
// It is safe for concurrent use.
type FinanceService struct {
	// client is the parent [Client] used to execute HTTP requests.
	client *Client
}

// Balance retrieves the current available account balance
// (GET /v3/finance/balance).
func (s *FinanceService) Balance(ctx context.Context) (FinanceBalance, *Response, error) {
	var out FinanceBalance
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"finance", "balance"},
	}, &out)
	if err != nil {
		return FinanceBalance{}, resp, err
	}
	return out, resp, nil
}

// PaymentStatistics retrieves aggregated payment statistics matching opts
// (GET /v3/finance/payment/statistics).
func (s *FinanceService) PaymentStatistics(ctx context.Context, opts PaymentStatisticsOptions) (PaymentStatistics, *Response, error) {
	var out PaymentStatistics
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"finance", "payment", "statistics"},
		query:        opts.toQuery(),
	}, &out)
	if err != nil {
		return PaymentStatistics{}, resp, err
	}
	return out, resp, nil
}

// SplitStatistics retrieves pending incoming and outgoing split totals
// (GET /v3/finance/split/statistics).
func (s *FinanceService) SplitStatistics(ctx context.Context) (SplitStatistics, *Response, error) {
	var out SplitStatistics
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"finance", "split", "statistics"},
	}, &out)
	if err != nil {
		return SplitStatistics{}, resp, err
	}
	return out, resp, nil
}

// ListTransactions retrieves a [Page] of account statement entries
// (GET /v3/financialTransactions).
func (s *FinanceService) ListTransactions(ctx context.Context, opts FinancialTransactionListOptions) (Page[FinancialTransaction], *Response, error) {
	query, err := opts.toQuery()
	if err != nil {
		return Page[FinancialTransaction]{}, nil, err
	}
	var out Page[FinancialTransaction]
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"financialTransactions"},
		query:        query,
	}, &out)
	if err != nil {
		return Page[FinancialTransaction]{}, resp, err
	}
	return out, resp, nil
}

// AllTransactions returns a lazy [iter.Seq2] iterator over all account
// statement entries matching opts.
func (s *FinanceService) AllTransactions(ctx context.Context, opts FinancialTransactionListOptions) iter.Seq2[FinancialTransaction, error] {
	return paginate(ctx, opts.ListOptions, func(ctx context.Context, pageOpts ListOptions) (Page[FinancialTransaction], error) {
		cur := opts
		cur.ListOptions = pageOpts
		page, _, err := s.ListTransactions(ctx, cur)
		return page, err
	})
}
