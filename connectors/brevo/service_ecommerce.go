package brevo

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"strconv"
	"strings"
)

// EcommerceService provides operations for Brevo ecommerce orders, products, categories, and attribution.
type EcommerceService struct {
	// client is the parent Brevo API client.
	client *Client
}

// EcommerceListCategoriesOptions holds optional query parameters for [EcommerceService.ListCategories].
type EcommerceListCategoriesOptions struct {
	// Limit sets the "limit" query parameter.
	Limit *int64
	// Offset sets the "offset" query parameter.
	Offset *int64
	// Sort sets the "sort" query parameter.
	Sort string
	// IDs sets the "ids" query parameter.
	IDs []string
	// Name sets the "name" query parameter.
	Name string
	// ModifiedSince sets the "modifiedSince" query parameter.
	ModifiedSince string
	// CreatedSince sets the "createdSince" query parameter.
	CreatedSince string
	// IsDeleted sets the "isDeleted" query parameter.
	IsDeleted string
}

// toQuery encodes o into URL query values.
func (o *EcommerceListCategoriesOptions) toQuery() url.Values {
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
	for _, v := range o.IDs {
		q.Add("ids", v)
	}
	if strings.TrimSpace(o.Name) != "" {
		q.Set("name", o.Name)
	}
	if strings.TrimSpace(o.ModifiedSince) != "" {
		q.Set("modifiedSince", o.ModifiedSince)
	}
	if strings.TrimSpace(o.CreatedSince) != "" {
		q.Set("createdSince", o.CreatedSince)
	}
	if strings.TrimSpace(o.IsDeleted) != "" {
		q.Set("isDeleted", o.IsDeleted)
	}
	return q
}

// EcommerceGetAttributionMetricsOptions holds optional query parameters for [EcommerceService.GetAttributionMetrics].
type EcommerceGetAttributionMetricsOptions struct {
	// PeriodFrom sets the "periodFrom" query parameter.
	PeriodFrom string
	// PeriodTo sets the "periodTo" query parameter.
	PeriodTo string
	// EmailCampaignID sets the "emailCampaignId[]" query parameter.
	EmailCampaignID []string
	// SMSCampaignID sets the "smsCampaignId[]" query parameter.
	SMSCampaignID []string
	// AutomationWorkflowEmailID sets the "automationWorkflowEmailId[]" query parameter.
	AutomationWorkflowEmailID []string
	// AutomationWorkflowSMSID sets the "automationWorkflowSmsId[]" query parameter.
	AutomationWorkflowSMSID []string
}

// toQuery encodes o into URL query values.
func (o *EcommerceGetAttributionMetricsOptions) toQuery() url.Values {
	q := url.Values{}
	if o == nil {
		return q
	}
	if strings.TrimSpace(o.PeriodFrom) != "" {
		q.Set("periodFrom", o.PeriodFrom)
	}
	if strings.TrimSpace(o.PeriodTo) != "" {
		q.Set("periodTo", o.PeriodTo)
	}
	for _, v := range o.EmailCampaignID {
		q.Add("emailCampaignId[]", v)
	}
	for _, v := range o.SMSCampaignID {
		q.Add("smsCampaignId[]", v)
	}
	for _, v := range o.AutomationWorkflowEmailID {
		q.Add("automationWorkflowEmailId[]", v)
	}
	for _, v := range o.AutomationWorkflowSMSID {
		q.Add("automationWorkflowSmsId[]", v)
	}
	return q
}

// EcommerceListOrdersOptions holds optional query parameters for [EcommerceService.ListOrders].
type EcommerceListOrdersOptions struct {
	// Limit sets the "limit" query parameter.
	Limit *int64
	// Offset sets the "offset" query parameter.
	Offset *int64
	// Sort sets the "sort" query parameter.
	Sort string
	// SecondarySortByModifiedAt sets the "secondarySortByModifiedAt" query parameter.
	SecondarySortByModifiedAt *bool
	// ModifiedSince sets the "modifiedSince" query parameter.
	ModifiedSince string
	// CreatedSince sets the "createdSince" query parameter.
	CreatedSince string
}

// toQuery encodes o into URL query values.
func (o *EcommerceListOrdersOptions) toQuery() url.Values {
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
	if o.SecondarySortByModifiedAt != nil {
		q.Set("secondarySortByModifiedAt", strconv.FormatBool(*o.SecondarySortByModifiedAt))
	}
	if strings.TrimSpace(o.ModifiedSince) != "" {
		q.Set("modifiedSince", o.ModifiedSince)
	}
	if strings.TrimSpace(o.CreatedSince) != "" {
		q.Set("createdSince", o.CreatedSince)
	}
	return q
}

// EcommerceListProductsOptions holds optional query parameters for [EcommerceService.ListProducts].
type EcommerceListProductsOptions struct {
	// Limit sets the "limit" query parameter.
	Limit *int64
	// Offset sets the "offset" query parameter.
	Offset *int64
	// Sort sets the "sort" query parameter.
	Sort string
	// IDs sets the "ids" query parameter.
	IDs []string
	// Search sets the "search" query parameter.
	Search string
	// Name sets the "name" query parameter.
	Name string
	// PriceLte sets the "price[lte]" query parameter.
	PriceLte string
	// PriceGte sets the "price[gte]" query parameter.
	PriceGte string
	// PriceLt sets the "price[lt]" query parameter.
	PriceLt string
	// PriceGt sets the "price[gt]" query parameter.
	PriceGt string
	// PriceEq sets the "price[eq]" query parameter.
	PriceEq string
	// PriceNe sets the "price[ne]" query parameter.
	PriceNe string
	// AlternativePriceLte sets the "alternativePrice[lte]" query parameter.
	AlternativePriceLte string
	// AlternativePriceGte sets the "alternativePrice[gte]" query parameter.
	AlternativePriceGte string
	// AlternativePriceLt sets the "alternativePrice[lt]" query parameter.
	AlternativePriceLt string
	// AlternativePriceGt sets the "alternativePrice[gt]" query parameter.
	AlternativePriceGt string
	// AlternativePriceEq sets the "alternativePrice[eq]" query parameter.
	AlternativePriceEq string
	// AlternativePriceNe sets the "alternativePrice[ne]" query parameter.
	AlternativePriceNe string
	// Categories sets the "categories" query parameter.
	Categories []string
	// ModifiedSince sets the "modifiedSince" query parameter.
	ModifiedSince string
	// CreatedSince sets the "createdSince" query parameter.
	CreatedSince string
	// SortByField sets the "sortByField" query parameter.
	SortByField string
	// IsDeleted sets the "isDeleted" query parameter.
	IsDeleted string
}

// toQuery encodes o into URL query values.
func (o *EcommerceListProductsOptions) toQuery() url.Values {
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
	for _, v := range o.IDs {
		q.Add("ids", v)
	}
	if strings.TrimSpace(o.Search) != "" {
		q.Set("search", o.Search)
	}
	if strings.TrimSpace(o.Name) != "" {
		q.Set("name", o.Name)
	}
	if strings.TrimSpace(o.PriceLte) != "" {
		q.Set("price[lte]", o.PriceLte)
	}
	if strings.TrimSpace(o.PriceGte) != "" {
		q.Set("price[gte]", o.PriceGte)
	}
	if strings.TrimSpace(o.PriceLt) != "" {
		q.Set("price[lt]", o.PriceLt)
	}
	if strings.TrimSpace(o.PriceGt) != "" {
		q.Set("price[gt]", o.PriceGt)
	}
	if strings.TrimSpace(o.PriceEq) != "" {
		q.Set("price[eq]", o.PriceEq)
	}
	if strings.TrimSpace(o.PriceNe) != "" {
		q.Set("price[ne]", o.PriceNe)
	}
	if strings.TrimSpace(o.AlternativePriceLte) != "" {
		q.Set("alternativePrice[lte]", o.AlternativePriceLte)
	}
	if strings.TrimSpace(o.AlternativePriceGte) != "" {
		q.Set("alternativePrice[gte]", o.AlternativePriceGte)
	}
	if strings.TrimSpace(o.AlternativePriceLt) != "" {
		q.Set("alternativePrice[lt]", o.AlternativePriceLt)
	}
	if strings.TrimSpace(o.AlternativePriceGt) != "" {
		q.Set("alternativePrice[gt]", o.AlternativePriceGt)
	}
	if strings.TrimSpace(o.AlternativePriceEq) != "" {
		q.Set("alternativePrice[eq]", o.AlternativePriceEq)
	}
	if strings.TrimSpace(o.AlternativePriceNe) != "" {
		q.Set("alternativePrice[ne]", o.AlternativePriceNe)
	}
	for _, v := range o.Categories {
		q.Add("categories", v)
	}
	if strings.TrimSpace(o.ModifiedSince) != "" {
		q.Set("modifiedSince", o.ModifiedSince)
	}
	if strings.TrimSpace(o.CreatedSince) != "" {
		q.Set("createdSince", o.CreatedSince)
	}
	if strings.TrimSpace(o.SortByField) != "" {
		q.Set("sortByField", o.SortByField)
	}
	if strings.TrimSpace(o.IsDeleted) != "" {
		q.Set("isDeleted", o.IsDeleted)
	}
	return q
}

// EcommerceListWishlistsOptions holds optional query parameters for [EcommerceService.ListWishlists].
type EcommerceListWishlistsOptions struct {
	// EmailID sets the "email_id" query parameter.
	EmailID string
	// PhoneID sets the "phone_id" query parameter.
	PhoneID string
	// ExtID sets the "ext_id" query parameter.
	ExtID string
	// StoreID sets the "storeId" query parameter.
	StoreID string
}

// toQuery encodes o into URL query values.
func (o *EcommerceListWishlistsOptions) toQuery() url.Values {
	q := url.Values{}
	if o == nil {
		return q
	}
	if strings.TrimSpace(o.EmailID) != "" {
		q.Set("email_id", o.EmailID)
	}
	if strings.TrimSpace(o.PhoneID) != "" {
		q.Set("phone_id", o.PhoneID)
	}
	if strings.TrimSpace(o.ExtID) != "" {
		q.Set("ext_id", o.ExtID)
	}
	if strings.TrimSpace(o.StoreID) != "" {
		q.Set("storeId", o.StoreID)
	}
	return q
}

// EcommerceDeleteWishlistOptions holds optional query parameters for [EcommerceService.DeleteWishlist].
type EcommerceDeleteWishlistOptions struct {
	// StoreID sets the "storeId" query parameter.
	StoreID string
}

// toQuery encodes o into URL query values.
func (o *EcommerceDeleteWishlistOptions) toQuery() url.Values {
	q := url.Values{}
	if o == nil {
		return q
	}
	if strings.TrimSpace(o.StoreID) != "" {
		q.Set("storeId", o.StoreID)
	}
	return q
}

// EcommerceRemoveWishlistItemOptions holds optional query parameters for [EcommerceService.RemoveWishlistItem].
type EcommerceRemoveWishlistItemOptions struct {
	// VariantID sets the "variantId" query parameter.
	VariantID string
	// StoreID sets the "storeId" query parameter.
	StoreID string
}

// toQuery encodes o into URL query values.
func (o *EcommerceRemoveWishlistItemOptions) toQuery() url.Values {
	q := url.Values{}
	if o == nil {
		return q
	}
	if strings.TrimSpace(o.VariantID) != "" {
		q.Set("variantId", o.VariantID)
	}
	if strings.TrimSpace(o.StoreID) != "" {
		q.Set("storeId", o.StoreID)
	}
	return q
}

// ListCategories executes GET /categories: Return all your categories.
func (s *EcommerceService) ListCategories(ctx context.Context, opts *EcommerceListCategoriesOptions) (EcommerceListCategoriesResult, *Response, error) {
	var zero EcommerceListCategoriesResult
	q := opts.toQuery()
	ro := requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"categories"},
		query:        q,
	}
	var out EcommerceListCategoriesResult
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return zero, resp, err
	}
	return out, resp, nil
}

// UpsertCategory executes POST /categories: Create/Update a category.
func (s *EcommerceService) UpsertCategory(ctx context.Context, req EcommerceUpsertCategoryParams) (StringIDResult, *Response, error) {
	var zero StringIDResult
	ro := requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"categories"},
		body:         req,
	}
	var out StringIDResult
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return zero, resp, err
	}
	return out, resp, nil
}

// UpsertCategoriesBatch executes POST /categories/batch: Create categories in batch.
func (s *EcommerceService) UpsertCategoriesBatch(ctx context.Context, req EcommerceUpsertCategoriesBatchParams) (EcommerceUpsertCategoriesBatchResult, *Response, error) {
	var zero EcommerceUpsertCategoriesBatchResult
	if len(req.Categories) == 0 {
		return zero, nil, errors.New("brevo: batch categories must not be empty")
	}
	ro := requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"categories", "batch"},
		body:         req,
	}
	var out EcommerceUpsertCategoriesBatchResult
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return zero, resp, err
	}
	return out, resp, nil
}

// GetCategory executes GET /categories/{id}: Get a category details.
func (s *EcommerceService) GetCategory(ctx context.Context, id string) (Category, *Response, error) {
	var zero Category
	if id == "" {
		return zero, nil, errors.New("brevo: id must not be empty")
	}
	ro := requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"categories", id},
	}
	var out Category
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return zero, resp, err
	}
	return out, resp, nil
}

// Activate executes POST /ecommerce/activate: Activate the eCommerce app.
func (s *EcommerceService) Activate(ctx context.Context) (*Response, error) {
	ro := requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"ecommerce", "activate"},
	}
	return s.client.do(ctx, ro, nil)
}

// GetAttributionMetrics executes GET /ecommerce/attribution/metrics: Get attribution metrics for one or more Brevo campaigns or workflows.
func (s *EcommerceService) GetAttributionMetrics(ctx context.Context, opts *EcommerceGetAttributionMetricsOptions) (EcommerceGetAttributionMetricsResult, *Response, error) {
	var zero EcommerceGetAttributionMetricsResult
	q := opts.toQuery()
	ro := requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"ecommerce", "attribution", "metrics"},
		query:        q,
	}
	var out EcommerceGetAttributionMetricsResult
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return zero, resp, err
	}
	return out, resp, nil
}

// GetSourceMetrics executes GET /ecommerce/attribution/metrics/{conversionSource}/{conversionSourceId}: Get detailed attribution metrics for a single Brevo campaign or workflow.
func (s *EcommerceService) GetSourceMetrics(ctx context.Context, conversionSource string, conversionSourceID string) (EcommerceGetSourceMetricsResult, *Response, error) {
	var zero EcommerceGetSourceMetricsResult
	if conversionSource == "" {
		return zero, nil, errors.New("brevo: conversionSource must not be empty")
	}
	if conversionSourceID == "" {
		return zero, nil, errors.New("brevo: conversionSourceId must not be empty")
	}
	ro := requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"ecommerce", "attribution", "metrics", conversionSource, conversionSourceID},
	}
	var out EcommerceGetSourceMetricsResult
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return zero, resp, err
	}
	return out, resp, nil
}

// GetSourceProducts executes GET /ecommerce/attribution/products/{conversionSource}/{conversionSourceId}: Get attributed product sales for a single Brevo campaign or workflow.
func (s *EcommerceService) GetSourceProducts(ctx context.Context, conversionSource string, conversionSourceID string) (EcommerceGetSourceProductsResult, *Response, error) {
	var zero EcommerceGetSourceProductsResult
	if conversionSource == "" {
		return zero, nil, errors.New("brevo: conversionSource must not be empty")
	}
	if conversionSourceID == "" {
		return zero, nil, errors.New("brevo: conversionSourceId must not be empty")
	}
	ro := requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"ecommerce", "attribution", "products", conversionSource, conversionSourceID},
	}
	var out EcommerceGetSourceProductsResult
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return zero, resp, err
	}
	return out, resp, nil
}

// GetDisplayCurrency executes GET /ecommerce/config/displayCurrency: Get the ISO 4217 compliant display currency code for your Brevo account.
func (s *EcommerceService) GetDisplayCurrency(ctx context.Context) (EcommerceGetDisplayCurrencyResult, *Response, error) {
	var zero EcommerceGetDisplayCurrencyResult
	ro := requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"ecommerce", "config", "displayCurrency"},
	}
	var out EcommerceGetDisplayCurrencyResult
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return zero, resp, err
	}
	return out, resp, nil
}

// SetDisplayCurrency executes POST /ecommerce/config/displayCurrency: Set the ISO 4217 compliant display currency code for your Brevo account.
func (s *EcommerceService) SetDisplayCurrency(ctx context.Context, req EcommerceSetDisplayCurrencyParams) (EcommerceGetDisplayCurrencyResult, *Response, error) {
	var zero EcommerceGetDisplayCurrencyResult
	ro := requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"ecommerce", "config", "displayCurrency"},
		body:         req,
	}
	var out EcommerceGetDisplayCurrencyResult
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return zero, resp, err
	}
	return out, resp, nil
}

// ListOrders executes GET /orders: Get order details.
func (s *EcommerceService) ListOrders(ctx context.Context, opts *EcommerceListOrdersOptions) (OrderList, *Response, error) {
	var zero OrderList
	q := opts.toQuery()
	ro := requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"orders"},
		query:        q,
	}
	var out OrderList
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return zero, resp, err
	}
	return out, resp, nil
}

// CreateOrder executes POST /orders/status: Managing the status of the order.
//
// This operation sends messages, spends credits, or mutates/deletes account
// state and is never retried automatically after failure.
func (s *EcommerceService) CreateOrder(ctx context.Context, req OrderParams) (*Response, error) {
	ro := requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"orders", "status"},
		body:         req,
	}
	return s.client.do(ctx, ro, nil)
}

// CreateOrdersBatch executes POST /orders/status/batch: Create orders in batch.
//
// This operation sends messages, spends credits, or mutates/deletes account
// state and is never retried automatically after failure.
func (s *EcommerceService) CreateOrdersBatch(ctx context.Context, req EcommerceCreateOrdersBatchParams) (EcommerceCreateOrdersBatchResult, *Response, error) {
	var zero EcommerceCreateOrdersBatchResult
	if len(req.Orders) == 0 {
		return zero, nil, errors.New("brevo: batch orders must not be empty")
	}
	ro := requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"orders", "status", "batch"},
		body:         req,
	}
	var out EcommerceCreateOrdersBatchResult
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return zero, resp, err
	}
	return out, resp, nil
}

// ListProducts executes GET /products: Return all your products.
func (s *EcommerceService) ListProducts(ctx context.Context, opts *EcommerceListProductsOptions) (EcommerceListProductsResult, *Response, error) {
	var zero EcommerceListProductsResult
	q := opts.toQuery()
	ro := requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"products"},
		query:        q,
	}
	var out EcommerceListProductsResult
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return zero, resp, err
	}
	return out, resp, nil
}

// UpsertProduct executes POST /products: Create/Update a product.
func (s *EcommerceService) UpsertProduct(ctx context.Context, req EcommerceUpsertProductParams) (StringIDResult, *Response, error) {
	var zero StringIDResult
	ro := requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"products"},
		body:         req,
	}
	var out StringIDResult
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return zero, resp, err
	}
	return out, resp, nil
}

// UpsertProductsBatch executes POST /products/batch: Create products in batch.
func (s *EcommerceService) UpsertProductsBatch(ctx context.Context, req EcommerceUpsertProductsBatchParams) (EcommerceUpsertCategoriesBatchResult, *Response, error) {
	var zero EcommerceUpsertCategoriesBatchResult
	if len(req.Products) == 0 {
		return zero, nil, errors.New("brevo: batch products must not be empty")
	}
	ro := requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"products", "batch"},
		body:         req,
	}
	var out EcommerceUpsertCategoriesBatchResult
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return zero, resp, err
	}
	return out, resp, nil
}

// GetProduct executes GET /products/{id}: Get a product's details.
func (s *EcommerceService) GetProduct(ctx context.Context, id string) (Product, *Response, error) {
	var zero Product
	if id == "" {
		return zero, nil, errors.New("brevo: id must not be empty")
	}
	ro := requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"products", id},
	}
	var out Product
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return zero, resp, err
	}
	return out, resp, nil
}

// CreateProductAlert executes POST /products/{id}/alerts/{type}: Create a product alert for a contact.
func (s *EcommerceService) CreateProductAlert(ctx context.Context, id string, kind string, req EcommerceCreateProductAlertParams) (*Response, error) {
	if id == "" {
		return nil, errors.New("brevo: id must not be empty")
	}
	if kind == "" {
		return nil, errors.New("brevo: type must not be empty")
	}
	ro := requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"products", id, "alerts", kind},
		body:         req,
	}
	return s.client.do(ctx, ro, nil)
}

// ListWishlists executes GET /wishlists: Return the wishlists of a contact.
func (s *EcommerceService) ListWishlists(ctx context.Context, opts *EcommerceListWishlistsOptions) (EcommerceListWishlistsResult, *Response, error) {
	var zero EcommerceListWishlistsResult
	q := opts.toQuery()
	ro := requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"wishlists"},
		query:        q,
	}
	var out EcommerceListWishlistsResult
	resp, err := s.client.do(ctx, ro, &out)
	if err != nil {
		return zero, resp, err
	}
	return out, resp, nil
}

// UpsertWishlistsBatch executes POST /wishlists/batch: Create or replace wishlists in batch.
func (s *EcommerceService) UpsertWishlistsBatch(ctx context.Context, req EcommerceUpsertWishlistsBatchParams) (*Response, error) {
	if len(req.Wishlists) == 0 {
		return nil, errors.New("brevo: batch wishlists must not be empty")
	}
	ro := requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"wishlists", "batch"},
		body:         req,
	}
	return s.client.do(ctx, ro, nil)
}

// UpsertWishlist executes PUT /wishlists/{id}: Create or replace a wishlist.
func (s *EcommerceService) UpsertWishlist(ctx context.Context, id string, req WishlistParams) (*Response, error) {
	if id == "" {
		return nil, errors.New("brevo: id must not be empty")
	}
	ro := requestOptions{
		method:       http.MethodPut,
		pathSegments: []string{"wishlists", id},
		body:         req,
	}
	return s.client.do(ctx, ro, nil)
}

// DeleteWishlist executes DELETE /wishlists/{id}: Delete a wishlist.
//
// This operation sends messages, spends credits, or mutates/deletes account
// state and is never retried automatically after failure.
func (s *EcommerceService) DeleteWishlist(ctx context.Context, id string, opts *EcommerceDeleteWishlistOptions) (*Response, error) {
	if id == "" {
		return nil, errors.New("brevo: id must not be empty")
	}
	q := opts.toQuery()
	ro := requestOptions{
		method:       http.MethodDelete,
		pathSegments: []string{"wishlists", id},
		query:        q,
	}
	return s.client.do(ctx, ro, nil)
}

// AddWishlistItem executes POST /wishlists/{id}/items: Add a product to a wishlist.
func (s *EcommerceService) AddWishlistItem(ctx context.Context, id string, req EcommerceAddWishlistItemParams) (*Response, error) {
	if id == "" {
		return nil, errors.New("brevo: id must not be empty")
	}
	ro := requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"wishlists", id, "items"},
		body:         req,
	}
	return s.client.do(ctx, ro, nil)
}

// RemoveWishlistItem executes DELETE /wishlists/{id}/items/{productId}: Remove a product from a wishlist.
//
// This operation sends messages, spends credits, or mutates/deletes account
// state and is never retried automatically after failure.
func (s *EcommerceService) RemoveWishlistItem(ctx context.Context, id string, productID string, opts *EcommerceRemoveWishlistItemOptions) (*Response, error) {
	if id == "" {
		return nil, errors.New("brevo: id must not be empty")
	}
	if productID == "" {
		return nil, errors.New("brevo: productId must not be empty")
	}
	q := opts.toQuery()
	ro := requestOptions{
		method:       http.MethodDelete,
		pathSegments: []string{"wishlists", id, "items", productID},
		query:        q,
	}
	return s.client.do(ctx, ro, nil)
}
