package brevo

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"strconv"
	"strings"
)

// BalanceService provides operations for Brevo loyalty balance definitions, limits, and transactions.
type BalanceService struct {
	// client is the parent Brevo API client.
	client *Client
}

// BalanceGetActiveOptions holds optional query parameters for [BalanceService.GetActive].
type BalanceGetActiveOptions struct {
	// Limit sets the "limit" query parameter.
	Limit *int64
	// Offset sets the "offset" query parameter.
	Offset *int64
	// SortField sets the "sortField" query parameter.
	SortField string
	// Sort sets the "sort" query parameter.
	Sort string
	// ContactID sets the "contactId" query parameter.
	ContactID *int64
	// BalanceDefinitionID sets the "balanceDefinitionId" query parameter.
	BalanceDefinitionID string
	// IncludeInternal sets the "includeInternal" query parameter.
	IncludeInternal *bool
}

// toQuery encodes o into URL query values.
func (o *BalanceGetActiveOptions) toQuery() url.Values {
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
	if strings.TrimSpace(o.SortField) != "" {
		q.Set("sortField", o.SortField)
	}
	if strings.TrimSpace(o.Sort) != "" {
		q.Set("sort", o.Sort)
	}
	if o.ContactID != nil {
		q.Set("contactId", strconv.FormatInt(*o.ContactID, 10))
	}
	if strings.TrimSpace(o.BalanceDefinitionID) != "" {
		q.Set("balanceDefinitionId", o.BalanceDefinitionID)
	}
	if o.IncludeInternal != nil {
		q.Set("includeInternal", strconv.FormatBool(*o.IncludeInternal))
	}
	return q
}

// BalanceListDefinitionsOptions holds optional query parameters for [BalanceService.ListDefinitions].
type BalanceListDefinitionsOptions struct {
	// Limit sets the "limit" query parameter.
	Limit *int64
	// Offset sets the "offset" query parameter.
	Offset *int64
	// SortField sets the "sortField" query parameter.
	SortField string
	// Sort sets the "sort" query parameter.
	Sort string
	// Version sets the "version" query parameter.
	Version string
}

// toQuery encodes o into URL query values.
func (o *BalanceListDefinitionsOptions) toQuery() url.Values {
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
	if strings.TrimSpace(o.SortField) != "" {
		q.Set("sortField", o.SortField)
	}
	if strings.TrimSpace(o.Sort) != "" {
		q.Set("sort", o.Sort)
	}
	if strings.TrimSpace(o.Version) != "" {
		q.Set("version", o.Version)
	}
	return q
}

// BalanceGetDefinitionOptions holds optional query parameters for [BalanceService.GetDefinition].
type BalanceGetDefinitionOptions struct {
	// Version sets the "version" query parameter.
	Version string
}

// toQuery encodes o into URL query values.
func (o *BalanceGetDefinitionOptions) toQuery() url.Values {
	q := url.Values{}
	if o == nil {
		return q
	}
	if strings.TrimSpace(o.Version) != "" {
		q.Set("version", o.Version)
	}
	return q
}

// BalanceGetLimitOptions holds optional query parameters for [BalanceService.GetLimit].
type BalanceGetLimitOptions struct {
	// Version sets the "version" query parameter.
	Version string
}

// toQuery encodes o into URL query values.
func (o *BalanceGetLimitOptions) toQuery() url.Values {
	q := url.Values{}
	if o == nil {
		return q
	}
	if strings.TrimSpace(o.Version) != "" {
		q.Set("version", o.Version)
	}
	return q
}

// BalanceListContactBalancesOptions holds optional query parameters for [BalanceService.ListContactBalances].
type BalanceListContactBalancesOptions struct {
	// IncludeInternal sets the "includeInternal" query parameter.
	IncludeInternal *bool
	// Limit sets the "limit" query parameter.
	Limit *int64
	// Offset sets the "offset" query parameter.
	Offset *int64
	// Sort sets the "sort" query parameter.
	Sort string
	// SortField sets the "sortField" query parameter.
	SortField string
	// BalanceDefinitionID sets the "balanceDefinitionId" query parameter.
	BalanceDefinitionID string
}

// toQuery encodes o into URL query values.
func (o *BalanceListContactBalancesOptions) toQuery() url.Values {
	q := url.Values{}
	if o == nil {
		return q
	}
	if o.IncludeInternal != nil {
		q.Set("includeInternal", strconv.FormatBool(*o.IncludeInternal))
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
	if strings.TrimSpace(o.BalanceDefinitionID) != "" {
		q.Set("balanceDefinitionId", o.BalanceDefinitionID)
	}
	return q
}

// BalanceListSubscriptionBalancesOptions holds optional query parameters for [BalanceService.ListSubscriptionBalances].
type BalanceListSubscriptionBalancesOptions struct {
	// IncludeInternal sets the "includeInternal" query parameter.
	IncludeInternal *bool
}

// toQuery encodes o into URL query values.
func (o *BalanceListSubscriptionBalancesOptions) toQuery() url.Values {
	q := url.Values{}
	if o == nil {
		return q
	}
	if o.IncludeInternal != nil {
		q.Set("includeInternal", strconv.FormatBool(*o.IncludeInternal))
	}
	return q
}

// BalanceListTransactionHistoryOptions holds optional query parameters for [BalanceService.ListTransactionHistory].
type BalanceListTransactionHistoryOptions struct {
	// Limit sets the "limit" query parameter.
	Limit *int64
	// Offset sets the "offset" query parameter.
	Offset *int64
	// SortField sets the "sortField" query parameter.
	SortField string
	// Sort sets the "sort" query parameter.
	Sort string
	// ContactID sets the "contactId" query parameter.
	ContactID *int64
	// BalanceDefinitionID sets the "balanceDefinitionId" query parameter.
	BalanceDefinitionID string
	// Status sets the "status" query parameter.
	Status string
	// TransactionType sets the "transactionType" query parameter.
	TransactionType string
	// LoyaltySubscriptionID sets the "loyaltySubscriptionId" query parameter.
	LoyaltySubscriptionID string
}

// toQuery encodes o into URL query values.
func (o *BalanceListTransactionHistoryOptions) toQuery() url.Values {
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
	if strings.TrimSpace(o.SortField) != "" {
		q.Set("sortField", o.SortField)
	}
	if strings.TrimSpace(o.Sort) != "" {
		q.Set("sort", o.Sort)
	}
	if o.ContactID != nil {
		q.Set("contactId", strconv.FormatInt(*o.ContactID, 10))
	}
	if strings.TrimSpace(o.BalanceDefinitionID) != "" {
		q.Set("balanceDefinitionId", o.BalanceDefinitionID)
	}
	if strings.TrimSpace(o.Status) != "" {
		q.Set("status", o.Status)
	}
	if strings.TrimSpace(o.TransactionType) != "" {
		q.Set("transactionType", o.TransactionType)
	}
	if strings.TrimSpace(o.LoyaltySubscriptionID) != "" {
		q.Set("loyaltySubscriptionId", o.LoyaltySubscriptionID)
	}
	return q
}

// GetActive executes GET /loyalty/balance/programs/{pid}/active-balance: Get Active Balances API.
//
// This operation sends messages, spends credits, or mutates/deletes account
// state and is never retried automatically after failure.
func (s *BalanceService) GetActive(ctx context.Context, programID string, opts *BalanceGetActiveOptions) (BalanceGetActiveResult, *Response, error) {
	var zero BalanceGetActiveResult
	if programID == "" {
		return zero, nil, errors.New("brevo: pid must not be empty")
	}
	q := opts.toQuery()
	ro := requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"loyalty", "balance", "programs", programID, "active-balance"},
		query:        q,
	}
	var out BalanceGetActiveResult
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return zero, resp, err
	}
	return out, resp, nil
}

// ListDefinitions executes GET /loyalty/balance/programs/{pid}/balance-definitions: Get balance definition list.
//
// This operation sends messages, spends credits, or mutates/deletes account
// state and is never retried automatically after failure.
func (s *BalanceService) ListDefinitions(ctx context.Context, programID string, opts *BalanceListDefinitionsOptions) (BalanceListDefinitionsResult, *Response, error) {
	var zero BalanceListDefinitionsResult
	if programID == "" {
		return zero, nil, errors.New("brevo: pid must not be empty")
	}
	q := opts.toQuery()
	ro := requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"loyalty", "balance", "programs", programID, "balance-definitions"},
		query:        q,
	}
	var out BalanceListDefinitionsResult
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return zero, resp, err
	}
	return out, resp, nil
}

// CreateDefinition executes POST /loyalty/balance/programs/{pid}/balance-definitions: Create balance definition.
//
// This operation sends messages, spends credits, or mutates/deletes account
// state and is never retried automatically after failure.
func (s *BalanceService) CreateDefinition(ctx context.Context, programID string, req BalanceCreateDefinitionParams) (BalanceDefinition, *Response, error) {
	var zero BalanceDefinition
	if programID == "" {
		return zero, nil, errors.New("brevo: pid must not be empty")
	}
	ro := requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"loyalty", "balance", "programs", programID, "balance-definitions"},
		body:         req,
	}
	var out BalanceDefinition
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return zero, resp, err
	}
	return out, resp, nil
}

// GetDefinition executes GET /loyalty/balance/programs/{pid}/balance-definitions/{bdid}: Get balance definition.
//
// This operation sends messages, spends credits, or mutates/deletes account
// state and is never retried automatically after failure.
func (s *BalanceService) GetDefinition(ctx context.Context, programID string, balanceDefID string, opts *BalanceGetDefinitionOptions) (BalanceDefinition, *Response, error) {
	var zero BalanceDefinition
	if programID == "" {
		return zero, nil, errors.New("brevo: pid must not be empty")
	}
	if balanceDefID == "" {
		return zero, nil, errors.New("brevo: bdid must not be empty")
	}
	q := opts.toQuery()
	ro := requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"loyalty", "balance", "programs", programID, "balance-definitions", balanceDefID},
		query:        q,
	}
	var out BalanceDefinition
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return zero, resp, err
	}
	return out, resp, nil
}

// UpdateDefinition executes PUT /loyalty/balance/programs/{pid}/balance-definitions/{bdid}: Update balance definition.
//
// This operation sends messages, spends credits, or mutates/deletes account
// state and is never retried automatically after failure.
func (s *BalanceService) UpdateDefinition(ctx context.Context, programID string, balanceDefID string, req BalanceUpdateDefinitionParams) (BalanceDefinition, *Response, error) {
	var zero BalanceDefinition
	if programID == "" {
		return zero, nil, errors.New("brevo: pid must not be empty")
	}
	if balanceDefID == "" {
		return zero, nil, errors.New("brevo: bdid must not be empty")
	}
	ro := requestOptions{
		method:       http.MethodPut,
		pathSegments: []string{"loyalty", "balance", "programs", programID, "balance-definitions", balanceDefID},
		body:         req,
	}
	var out BalanceDefinition
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return zero, resp, err
	}
	return out, resp, nil
}

// DeleteDefinition executes DELETE /loyalty/balance/programs/{pid}/balance-definitions/{bdid}: Delete balance definition.
//
// This operation sends messages, spends credits, or mutates/deletes account
// state and is never retried automatically after failure.
func (s *BalanceService) DeleteDefinition(ctx context.Context, programID string, balanceDefID string) (*Response, error) {
	if programID == "" {
		return nil, errors.New("brevo: pid must not be empty")
	}
	if balanceDefID == "" {
		return nil, errors.New("brevo: bdid must not be empty")
	}
	ro := requestOptions{
		method:       http.MethodDelete,
		pathSegments: []string{"loyalty", "balance", "programs", programID, "balance-definitions", balanceDefID},
	}
	return s.client.do(ctx, ro, nil)
}

// CreateLimit executes POST /loyalty/balance/programs/{pid}/balance-definitions/{bdid}/limits: Create balance limits.
//
// This operation sends messages, spends credits, or mutates/deletes account
// state and is never retried automatically after failure.
func (s *BalanceService) CreateLimit(ctx context.Context, programID string, balanceDefID string, req BalanceCreateLimitParams) (BalanceLimit, *Response, error) {
	var zero BalanceLimit
	if programID == "" {
		return zero, nil, errors.New("brevo: pid must not be empty")
	}
	if balanceDefID == "" {
		return zero, nil, errors.New("brevo: bdid must not be empty")
	}
	ro := requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"loyalty", "balance", "programs", programID, "balance-definitions", balanceDefID, "limits"},
		body:         req,
	}
	var out BalanceLimit
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return zero, resp, err
	}
	return out, resp, nil
}

// GetLimit executes GET /loyalty/balance/programs/{pid}/balance-definitions/{bdid}/limits/{blid}: Get balance limits.
//
// This operation sends messages, spends credits, or mutates/deletes account
// state and is never retried automatically after failure.
func (s *BalanceService) GetLimit(ctx context.Context, programID string, balanceDefID string, balanceLimitID string, opts *BalanceGetLimitOptions) (BalanceLimit, *Response, error) {
	var zero BalanceLimit
	if programID == "" {
		return zero, nil, errors.New("brevo: pid must not be empty")
	}
	if balanceDefID == "" {
		return zero, nil, errors.New("brevo: bdid must not be empty")
	}
	if balanceLimitID == "" {
		return zero, nil, errors.New("brevo: blid must not be empty")
	}
	q := opts.toQuery()
	ro := requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"loyalty", "balance", "programs", programID, "balance-definitions", balanceDefID, "limits", balanceLimitID},
		query:        q,
	}
	var out BalanceLimit
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return zero, resp, err
	}
	return out, resp, nil
}

// UpdateLimit executes PUT /loyalty/balance/programs/{pid}/balance-definitions/{bdid}/limits/{blid}: Updates balance limit.
//
// This operation sends messages, spends credits, or mutates/deletes account
// state and is never retried automatically after failure.
func (s *BalanceService) UpdateLimit(ctx context.Context, programID string, balanceDefID string, balanceLimitID string, req BalanceUpdateLimitParams) (BalanceLimit, *Response, error) {
	var zero BalanceLimit
	if programID == "" {
		return zero, nil, errors.New("brevo: pid must not be empty")
	}
	if balanceDefID == "" {
		return zero, nil, errors.New("brevo: bdid must not be empty")
	}
	if balanceLimitID == "" {
		return zero, nil, errors.New("brevo: blid must not be empty")
	}
	ro := requestOptions{
		method:       http.MethodPut,
		pathSegments: []string{"loyalty", "balance", "programs", programID, "balance-definitions", balanceDefID, "limits", balanceLimitID},
		body:         req,
	}
	var out BalanceLimit
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return zero, resp, err
	}
	return out, resp, nil
}

// DeleteLimit executes DELETE /loyalty/balance/programs/{pid}/balance-definitions/{bdid}/limits/{blid}: Delete balance limit.
//
// This operation sends messages, spends credits, or mutates/deletes account
// state and is never retried automatically after failure.
func (s *BalanceService) DeleteLimit(ctx context.Context, programID string, balanceDefID string, balanceLimitID string) (*Response, error) {
	if programID == "" {
		return nil, errors.New("brevo: pid must not be empty")
	}
	if balanceDefID == "" {
		return nil, errors.New("brevo: bdid must not be empty")
	}
	if balanceLimitID == "" {
		return nil, errors.New("brevo: blid must not be empty")
	}
	ro := requestOptions{
		method:       http.MethodDelete,
		pathSegments: []string{"loyalty", "balance", "programs", programID, "balance-definitions", balanceDefID, "limits", balanceLimitID},
	}
	return s.client.do(ctx, ro, nil)
}

// ListContactBalances executes GET /loyalty/balance/programs/{pid}/contact-balances: Get balance list.
//
// This operation sends messages, spends credits, or mutates/deletes account
// state and is never retried automatically after failure.
func (s *BalanceService) ListContactBalances(ctx context.Context, programID string, opts *BalanceListContactBalancesOptions) (BalanceListContactBalancesResult, *Response, error) {
	var zero BalanceListContactBalancesResult
	if programID == "" {
		return zero, nil, errors.New("brevo: pid must not be empty")
	}
	q := opts.toQuery()
	ro := requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"loyalty", "balance", "programs", programID, "contact-balances"},
		query:        q,
	}
	var out BalanceListContactBalancesResult
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return zero, resp, err
	}
	return out, resp, nil
}

// CreateOrder executes POST /loyalty/balance/programs/{pid}/create-order: Create balance order.
//
// This operation sends messages, spends credits, or mutates/deletes account
// state and is never retried automatically after failure.
func (s *BalanceService) CreateOrder(ctx context.Context, programID string, req BalanceCreateOrderParams) (BalanceCreateOrderResult, *Response, error) {
	var zero BalanceCreateOrderResult
	if programID == "" {
		return zero, nil, errors.New("brevo: pid must not be empty")
	}
	ro := requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"loyalty", "balance", "programs", programID, "create-order"},
		body:         req,
	}
	var out BalanceCreateOrderResult
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return zero, resp, err
	}
	return out, resp, nil
}

// ListSubscriptionBalances executes GET /loyalty/balance/programs/{pid}/subscriptions/{cid}/balances: Get subscription balances.
//
// This operation sends messages, spends credits, or mutates/deletes account
// state and is never retried automatically after failure.
func (s *BalanceService) ListSubscriptionBalances(ctx context.Context, contactID string, programID string, opts *BalanceListSubscriptionBalancesOptions) (BalanceListSubscriptionBalancesResult, *Response, error) {
	var zero BalanceListSubscriptionBalancesResult
	if contactID == "" {
		return zero, nil, errors.New("brevo: cid must not be empty")
	}
	if programID == "" {
		return zero, nil, errors.New("brevo: pid must not be empty")
	}
	q := opts.toQuery()
	ro := requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"loyalty", "balance", "programs", programID, "subscriptions", contactID, "balances"},
		query:        q,
	}
	var out BalanceListSubscriptionBalancesResult
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return zero, resp, err
	}
	return out, resp, nil
}

// CreateSubscription executes POST /loyalty/balance/programs/{pid}/subscriptions/{cid}/balances: Create subscription balances.
//
// This operation sends messages, spends credits, or mutates/deletes account
// state and is never retried automatically after failure.
func (s *BalanceService) CreateSubscription(ctx context.Context, programID string, contactID string, req BalanceCreateSubscriptionParams) (BalanceCreateSubscriptionResult, *Response, error) {
	var zero BalanceCreateSubscriptionResult
	if programID == "" {
		return zero, nil, errors.New("brevo: pid must not be empty")
	}
	if contactID == "" {
		return zero, nil, errors.New("brevo: cid must not be empty")
	}
	ro := requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"loyalty", "balance", "programs", programID, "subscriptions", contactID, "balances"},
		body:         req,
	}
	var out BalanceCreateSubscriptionResult
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return zero, resp, err
	}
	return out, resp, nil
}

// ListTransactionHistory executes GET /loyalty/balance/programs/{pid}/transaction-history: Get Transaction History API.
//
// This operation sends messages, spends credits, or mutates/deletes account
// state and is never retried automatically after failure.
func (s *BalanceService) ListTransactionHistory(ctx context.Context, programID string, opts *BalanceListTransactionHistoryOptions) (BalanceListTransactionHistoryResult, *Response, error) {
	var zero BalanceListTransactionHistoryResult
	if programID == "" {
		return zero, nil, errors.New("brevo: pid must not be empty")
	}
	q := opts.toQuery()
	ro := requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"loyalty", "balance", "programs", programID, "transaction-history"},
		query:        q,
	}
	var out BalanceListTransactionHistoryResult
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return zero, resp, err
	}
	return out, resp, nil
}

// BeginTransaction executes POST /loyalty/balance/programs/{pid}/transactions: Create new transaction.
//
// This operation sends messages, spends credits, or mutates/deletes account
// state and is never retried automatically after failure.
func (s *BalanceService) BeginTransaction(ctx context.Context, programID string, req BalanceBeginTransactionParams) (Transaction, *Response, error) {
	var zero Transaction
	if programID == "" {
		return zero, nil, errors.New("brevo: pid must not be empty")
	}
	ro := requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"loyalty", "balance", "programs", programID, "transactions"},
		body:         req,
	}
	var out Transaction
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return zero, resp, err
	}
	return out, resp, nil
}

// CancelTransaction executes POST /loyalty/balance/programs/{pid}/transactions/{tid}/cancel: Cancel transaction.
//
// This operation sends messages, spends credits, or mutates/deletes account
// state and is never retried automatically after failure.
func (s *BalanceService) CancelTransaction(ctx context.Context, programID string, transactionID string) (Transaction, *Response, error) {
	var zero Transaction
	if programID == "" {
		return zero, nil, errors.New("brevo: pid must not be empty")
	}
	if transactionID == "" {
		return zero, nil, errors.New("brevo: tid must not be empty")
	}
	ro := requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"loyalty", "balance", "programs", programID, "transactions", transactionID, "cancel"},
	}
	var out Transaction
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return zero, resp, err
	}
	return out, resp, nil
}

// CompleteTransaction executes POST /loyalty/balance/programs/{pid}/transactions/{tid}/complete: Complete transaction.
//
// This operation sends messages, spends credits, or mutates/deletes account
// state and is never retried automatically after failure.
func (s *BalanceService) CompleteTransaction(ctx context.Context, programID string, transactionID string) (Transaction, *Response, error) {
	var zero Transaction
	if programID == "" {
		return zero, nil, errors.New("brevo: pid must not be empty")
	}
	if transactionID == "" {
		return zero, nil, errors.New("brevo: tid must not be empty")
	}
	ro := requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"loyalty", "balance", "programs", programID, "transactions", transactionID, "complete"},
	}
	var out Transaction
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return zero, resp, err
	}
	return out, resp, nil
}
