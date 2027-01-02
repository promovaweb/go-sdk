package stripe

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"
)

func addListParams(v url.Values, p ListParams) {
	if p.Limit > 0 {
		v.Set("limit", strconv.FormatInt(p.Limit, 10))
	}
	if p.StartingAfter != "" {
		v.Set("starting_after", p.StartingAfter)
	}
	if p.EndingBefore != "" {
		v.Set("ending_before", p.EndingBefore)
	}
}

func requireID(id string) (string, error) {
	id = strings.TrimSpace(id)
	if id == "" {
		return "", ErrMissingID
	}
	return url.PathEscape(id), nil
}

// --- Customers ---

// CreateCustomer cria um novo cliente em POST /v1/customers.
func (c *Client) CreateCustomer(ctx context.Context, params CreateCustomerParams) (Customer, error) {
	form := url.Values{}
	if params.Email != "" {
		form.Set("email", params.Email)
	}
	if params.Name != "" {
		form.Set("name", params.Name)
	}
	if params.Phone != "" {
		form.Set("phone", params.Phone)
	}
	if params.Description != "" {
		form.Set("description", params.Description)
	}
	addMetadata(form, params.Metadata)

	var out Customer
	err := c.do(ctx, http.MethodPost, "/v1/customers", form, &out)
	return out, err
}

// GetCustomer obtém um cliente por ID em GET /v1/customers/{id}.
func (c *Client) GetCustomer(ctx context.Context, id string) (Customer, error) {
	escaped, err := requireID(id)
	if err != nil {
		return Customer{}, err
	}
	var out Customer
	err = c.do(ctx, http.MethodGet, "/v1/customers/"+escaped, nil, &out)
	return out, err
}

// UpdateCustomer atualiza um cliente existente em POST /v1/customers/{id}.
func (c *Client) UpdateCustomer(ctx context.Context, id string, params UpdateCustomerParams) (Customer, error) {
	escaped, err := requireID(id)
	if err != nil {
		return Customer{}, err
	}
	form := url.Values{}
	if params.Email != "" {
		form.Set("email", params.Email)
	}
	if params.Name != "" {
		form.Set("name", params.Name)
	}
	if params.Phone != "" {
		form.Set("phone", params.Phone)
	}
	if params.Description != "" {
		form.Set("description", params.Description)
	}
	addMetadata(form, params.Metadata)

	var out Customer
	err = c.do(ctx, http.MethodPost, "/v1/customers/"+escaped, form, &out)
	return out, err
}

// ListCustomers lista clientes em GET /v1/customers.
func (c *Client) ListCustomers(ctx context.Context, params ListCustomersParams) (ListResponse[Customer], error) {
	q := url.Values{}
	addListParams(q, params.ListParams)
	if params.Email != "" {
		q.Set("email", params.Email)
	}
	var out ListResponse[Customer]
	err := c.do(ctx, http.MethodGet, "/v1/customers", q, &out)
	return out, err
}

// DeleteCustomer exclui um cliente em DELETE /v1/customers/{id}.
func (c *Client) DeleteCustomer(ctx context.Context, id string) (DeletedObject, error) {
	escaped, err := requireID(id)
	if err != nil {
		return DeletedObject{}, err
	}
	var out DeletedObject
	err = c.do(ctx, http.MethodDelete, "/v1/customers/"+escaped, nil, &out)
	return out, err
}

// --- Products & Prices ---

// CreateProduct cria um produto em POST /v1/products.
func (c *Client) CreateProduct(ctx context.Context, params CreateProductParams) (Product, error) {
	form := url.Values{}
	if params.Name != "" {
		form.Set("name", params.Name)
	}
	if params.Description != "" {
		form.Set("description", params.Description)
	}
	if params.Active != nil {
		form.Set("active", strconv.FormatBool(*params.Active))
	}
	addMetadata(form, params.Metadata)

	var out Product
	err := c.do(ctx, http.MethodPost, "/v1/products", form, &out)
	return out, err
}

// GetProduct obtém um produto por ID em GET /v1/products/{id}.
func (c *Client) GetProduct(ctx context.Context, id string) (Product, error) {
	escaped, err := requireID(id)
	if err != nil {
		return Product{}, err
	}
	var out Product
	err = c.do(ctx, http.MethodGet, "/v1/products/"+escaped, nil, &out)
	return out, err
}

// ListProducts lista produtos em GET /v1/products.
func (c *Client) ListProducts(ctx context.Context, params ListProductsParams) (ListResponse[Product], error) {
	q := url.Values{}
	addListParams(q, params.ListParams)
	if params.Active != nil {
		q.Set("active", strconv.FormatBool(*params.Active))
	}
	var out ListResponse[Product]
	err := c.do(ctx, http.MethodGet, "/v1/products", q, &out)
	return out, err
}

// CreatePrice cria um preço em POST /v1/prices.
func (c *Client) CreatePrice(ctx context.Context, params CreatePriceParams) (Price, error) {
	form := url.Values{}
	if params.Product != "" {
		form.Set("product", params.Product)
	}
	if params.Currency != "" {
		form.Set("currency", params.Currency)
	}
	if params.UnitAmount > 0 {
		form.Set("unit_amount", strconv.FormatInt(params.UnitAmount, 10))
	}
	if params.Active != nil {
		form.Set("active", strconv.FormatBool(*params.Active))
	}
	if params.Recurring != nil {
		if params.Recurring.Interval != "" {
			form.Set("recurring[interval]", params.Recurring.Interval)
		}
		if params.Recurring.IntervalCount > 0 {
			form.Set("recurring[interval_count]", strconv.FormatInt(params.Recurring.IntervalCount, 10))
		}
	}
	addMetadata(form, params.Metadata)

	var out Price
	err := c.do(ctx, http.MethodPost, "/v1/prices", form, &out)
	return out, err
}

// GetPrice obtém um preço por ID em GET /v1/prices/{id}.
func (c *Client) GetPrice(ctx context.Context, id string) (Price, error) {
	escaped, err := requireID(id)
	if err != nil {
		return Price{}, err
	}
	var out Price
	err = c.do(ctx, http.MethodGet, "/v1/prices/"+escaped, nil, &out)
	return out, err
}

// ListPrices lista preços em GET /v1/prices.
func (c *Client) ListPrices(ctx context.Context, params ListPricesParams) (ListResponse[Price], error) {
	q := url.Values{}
	addListParams(q, params.ListParams)
	if params.Product != "" {
		q.Set("product", params.Product)
	}
	if params.Active != nil {
		q.Set("active", strconv.FormatBool(*params.Active))
	}
	var out ListResponse[Price]
	err := c.do(ctx, http.MethodGet, "/v1/prices", q, &out)
	return out, err
}

// --- Checkout Sessions ---

// CreateCheckoutSession cria uma Checkout Session em POST /v1/checkout/sessions.
func (c *Client) CreateCheckoutSession(ctx context.Context, params CreateCheckoutSessionParams) (CheckoutSession, error) {
	form := url.Values{}
	if params.Mode != "" {
		form.Set("mode", params.Mode)
	}
	if params.Customer != "" {
		form.Set("customer", params.Customer)
	}
	for i, item := range params.LineItems {
		prefix := fmt.Sprintf("line_items[%d]", i)
		if item.Price != "" {
			form.Set(prefix+"[price]", item.Price)
		}
		if item.Quantity > 0 {
			form.Set(prefix+"[quantity]", strconv.FormatInt(item.Quantity, 10))
		}
	}
	if params.SuccessURL != "" {
		form.Set("success_url", params.SuccessURL)
	}
	if params.CancelURL != "" {
		form.Set("cancel_url", params.CancelURL)
	}
	if params.TrialPeriodDays > 0 {
		form.Set("subscription_data[trial_period_days]", strconv.FormatInt(params.TrialPeriodDays, 10))
	}
	addMetadata(form, params.Metadata)

	var out CheckoutSession
	err := c.do(ctx, http.MethodPost, "/v1/checkout/sessions", form, &out)
	return out, err
}

// GetCheckoutSession obtém uma Checkout Session por ID em GET /v1/checkout/sessions/{id}.
func (c *Client) GetCheckoutSession(ctx context.Context, id string) (CheckoutSession, error) {
	escaped, err := requireID(id)
	if err != nil {
		return CheckoutSession{}, err
	}
	var out CheckoutSession
	err = c.do(ctx, http.MethodGet, "/v1/checkout/sessions/"+escaped, nil, &out)
	return out, err
}

// --- Billing Portal ---

// CreatePortalSession cria uma sessão do Billing Portal em POST /v1/billing_portal/sessions.
func (c *Client) CreatePortalSession(ctx context.Context, params CreatePortalSessionParams) (PortalSession, error) {
	form := url.Values{}
	if params.Customer != "" {
		form.Set("customer", params.Customer)
	}
	if params.ReturnURL != "" {
		form.Set("return_url", params.ReturnURL)
	}
	var out PortalSession
	err := c.do(ctx, http.MethodPost, "/v1/billing_portal/sessions", form, &out)
	return out, err
}

// --- Subscriptions ---

// CreateSubscription cria uma assinatura em POST /v1/subscriptions.
func (c *Client) CreateSubscription(ctx context.Context, params CreateSubscriptionParams) (Subscription, error) {
	form := url.Values{}
	if params.Customer != "" {
		form.Set("customer", params.Customer)
	}
	for i, item := range params.Items {
		prefix := fmt.Sprintf("items[%d]", i)
		if item.Price != "" {
			form.Set(prefix+"[price]", item.Price)
		}
		if item.Quantity > 0 {
			form.Set(prefix+"[quantity]", strconv.FormatInt(item.Quantity, 10))
		}
	}
	if params.TrialPeriodDays > 0 {
		form.Set("trial_period_days", strconv.FormatInt(params.TrialPeriodDays, 10))
	}
	if params.Coupon != "" {
		form.Set("coupon", params.Coupon)
	}
	addMetadata(form, params.Metadata)

	var out Subscription
	err := c.do(ctx, http.MethodPost, "/v1/subscriptions", form, &out)
	return out, err
}

// GetSubscription obtém uma assinatura por ID em GET /v1/subscriptions/{id}.
func (c *Client) GetSubscription(ctx context.Context, id string) (Subscription, error) {
	escaped, err := requireID(id)
	if err != nil {
		return Subscription{}, err
	}
	var out Subscription
	err = c.do(ctx, http.MethodGet, "/v1/subscriptions/"+escaped, nil, &out)
	return out, err
}

// UpdateSubscription atualiza uma assinatura em POST /v1/subscriptions/{id}.
func (c *Client) UpdateSubscription(ctx context.Context, id string, params UpdateSubscriptionParams) (Subscription, error) {
	escaped, err := requireID(id)
	if err != nil {
		return Subscription{}, err
	}
	form := url.Values{}
	if params.CancelAtPeriodEnd != nil {
		form.Set("cancel_at_period_end", strconv.FormatBool(*params.CancelAtPeriodEnd))
	}
	for i, item := range params.Items {
		prefix := fmt.Sprintf("items[%d]", i)
		if item.ID != "" {
			form.Set(prefix+"[id]", item.ID)
		}
		if item.Price != "" {
			form.Set(prefix+"[price]", item.Price)
		}
		if item.Quantity > 0 {
			form.Set(prefix+"[quantity]", strconv.FormatInt(item.Quantity, 10))
		}
	}
	if params.Coupon != "" {
		form.Set("coupon", params.Coupon)
	}
	addMetadata(form, params.Metadata)

	var out Subscription
	err = c.do(ctx, http.MethodPost, "/v1/subscriptions/"+escaped, form, &out)
	return out, err
}

// CancelSubscription cancela uma assinatura imediatamente (DELETE /v1/subscriptions/{id})
// ou agenda o cancelamento ao final do período (POST com cancel_at_period_end=true).
func (c *Client) CancelSubscription(ctx context.Context, id string, params CancelSubscriptionParams) (Subscription, error) {
	escaped, err := requireID(id)
	if err != nil {
		return Subscription{}, err
	}
	var out Subscription
	if params.CancelAtPeriodEnd {
		form := url.Values{}
		form.Set("cancel_at_period_end", "true")
		err = c.do(ctx, http.MethodPost, "/v1/subscriptions/"+escaped, form, &out)
		return out, err
	}
	err = c.do(ctx, http.MethodDelete, "/v1/subscriptions/"+escaped, nil, &out)
	return out, err
}

// ListSubscriptions lista assinaturas em GET /v1/subscriptions.
func (c *Client) ListSubscriptions(ctx context.Context, params ListSubscriptionsParams) (ListResponse[Subscription], error) {
	q := url.Values{}
	addListParams(q, params.ListParams)
	if params.Customer != "" {
		q.Set("customer", params.Customer)
	}
	if params.Status != "" {
		q.Set("status", params.Status)
	}
	var out ListResponse[Subscription]
	err := c.do(ctx, http.MethodGet, "/v1/subscriptions", q, &out)
	return out, err
}

// --- Invoices ---

// GetInvoice obtém uma fatura por ID em GET /v1/invoices/{id}.
func (c *Client) GetInvoice(ctx context.Context, id string) (Invoice, error) {
	escaped, err := requireID(id)
	if err != nil {
		return Invoice{}, err
	}
	var out Invoice
	err = c.do(ctx, http.MethodGet, "/v1/invoices/"+escaped, nil, &out)
	return out, err
}

// ListInvoices lista faturas em GET /v1/invoices.
func (c *Client) ListInvoices(ctx context.Context, params ListInvoicesParams) (ListResponse[Invoice], error) {
	q := url.Values{}
	addListParams(q, params.ListParams)
	if params.Customer != "" {
		q.Set("customer", params.Customer)
	}
	if params.Subscription != "" {
		q.Set("subscription", params.Subscription)
	}
	if params.Status != "" {
		q.Set("status", params.Status)
	}
	var out ListResponse[Invoice]
	err := c.do(ctx, http.MethodGet, "/v1/invoices", q, &out)
	return out, err
}

// PayInvoice realiza o pagamento de uma fatura em POST /v1/invoices/{id}/pay.
func (c *Client) PayInvoice(ctx context.Context, id string) (Invoice, error) {
	escaped, err := requireID(id)
	if err != nil {
		return Invoice{}, err
	}
	var out Invoice
	err = c.do(ctx, http.MethodPost, "/v1/invoices/"+escaped+"/pay", nil, &out)
	return out, err
}

// VoidInvoice anula uma fatura em POST /v1/invoices/{id}/void.
func (c *Client) VoidInvoice(ctx context.Context, id string) (Invoice, error) {
	escaped, err := requireID(id)
	if err != nil {
		return Invoice{}, err
	}
	var out Invoice
	err = c.do(ctx, http.MethodPost, "/v1/invoices/"+escaped+"/void", nil, &out)
	return out, err
}

// --- PaymentIntents & Refunds ---

// CreatePaymentIntent cria um PaymentIntent em POST /v1/payment_intents.
func (c *Client) CreatePaymentIntent(ctx context.Context, params CreatePaymentIntentParams) (PaymentIntent, error) {
	form := url.Values{}
	if params.Amount > 0 {
		form.Set("amount", strconv.FormatInt(params.Amount, 10))
	}
	if params.Currency != "" {
		form.Set("currency", params.Currency)
	}
	if params.Customer != "" {
		form.Set("customer", params.Customer)
	}
	if params.Description != "" {
		form.Set("description", params.Description)
	}
	if params.PaymentMethod != "" {
		form.Set("payment_method", params.PaymentMethod)
	}
	if params.Confirm != nil {
		form.Set("confirm", strconv.FormatBool(*params.Confirm))
	}
	for i, pmType := range params.PaymentMethodTypes {
		form.Set(fmt.Sprintf("payment_method_types[%d]", i), pmType)
	}
	addMetadata(form, params.Metadata)

	var out PaymentIntent
	err := c.do(ctx, http.MethodPost, "/v1/payment_intents", form, &out)
	return out, err
}

// GetPaymentIntent obtém um PaymentIntent por ID em GET /v1/payment_intents/{id}.
func (c *Client) GetPaymentIntent(ctx context.Context, id string) (PaymentIntent, error) {
	escaped, err := requireID(id)
	if err != nil {
		return PaymentIntent{}, err
	}
	var out PaymentIntent
	err = c.do(ctx, http.MethodGet, "/v1/payment_intents/"+escaped, nil, &out)
	return out, err
}

// CreateRefund cria um estorno em POST /v1/refunds.
func (c *Client) CreateRefund(ctx context.Context, params CreateRefundParams) (Refund, error) {
	form := url.Values{}
	if params.PaymentIntent != "" {
		form.Set("payment_intent", params.PaymentIntent)
	}
	if params.Charge != "" {
		form.Set("charge", params.Charge)
	}
	if params.Amount > 0 {
		form.Set("amount", strconv.FormatInt(params.Amount, 10))
	}
	if params.Reason != "" {
		form.Set("reason", params.Reason)
	}
	addMetadata(form, params.Metadata)

	var out Refund
	err := c.do(ctx, http.MethodPost, "/v1/refunds", form, &out)
	return out, err
}

// GetRefund obtém um estorno por ID em GET /v1/refunds/{id}.
func (c *Client) GetRefund(ctx context.Context, id string) (Refund, error) {
	escaped, err := requireID(id)
	if err != nil {
		return Refund{}, err
	}
	var out Refund
	err = c.do(ctx, http.MethodGet, "/v1/refunds/"+escaped, nil, &out)
	return out, err
}

// ListRefunds lista estornos em GET /v1/refunds.
func (c *Client) ListRefunds(ctx context.Context, params ListRefundsParams) (ListResponse[Refund], error) {
	q := url.Values{}
	addListParams(q, params.ListParams)
	if params.PaymentIntent != "" {
		q.Set("payment_intent", params.PaymentIntent)
	}
	if params.Charge != "" {
		q.Set("charge", params.Charge)
	}
	var out ListResponse[Refund]
	err := c.do(ctx, http.MethodGet, "/v1/refunds", q, &out)
	return out, err
}

// --- Coupons ---

// CreateCoupon cria um cupom em POST /v1/coupons.
func (c *Client) CreateCoupon(ctx context.Context, params CreateCouponParams) (Coupon, error) {
	form := url.Values{}
	if params.ID != "" {
		form.Set("id", params.ID)
	}
	if params.Name != "" {
		form.Set("name", params.Name)
	}
	if params.Duration != "" {
		form.Set("duration", params.Duration)
	}
	if params.DurationInMonths > 0 {
		form.Set("duration_in_months", strconv.FormatInt(params.DurationInMonths, 10))
	}
	if params.AmountOff > 0 {
		form.Set("amount_off", strconv.FormatInt(params.AmountOff, 10))
	}
	if params.Currency != "" {
		form.Set("currency", params.Currency)
	}
	if params.PercentOff > 0 {
		form.Set("percent_off", strconv.FormatInt(params.PercentOff, 10))
	}
	if params.MaxRedemptions > 0 {
		form.Set("max_redemptions", strconv.FormatInt(params.MaxRedemptions, 10))
	}
	addMetadata(form, params.Metadata)

	var out Coupon
	err := c.do(ctx, http.MethodPost, "/v1/coupons", form, &out)
	return out, err
}

// GetCoupon obtém um cupom por ID em GET /v1/coupons/{id}.
func (c *Client) GetCoupon(ctx context.Context, id string) (Coupon, error) {
	escaped, err := requireID(id)
	if err != nil {
		return Coupon{}, err
	}
	var out Coupon
	err = c.do(ctx, http.MethodGet, "/v1/coupons/"+escaped, nil, &out)
	return out, err
}

// ListCoupons lista cupons em GET /v1/coupons.
func (c *Client) ListCoupons(ctx context.Context, params ListCouponsParams) (ListResponse[Coupon], error) {
	q := url.Values{}
	addListParams(q, params.ListParams)
	var out ListResponse[Coupon]
	err := c.do(ctx, http.MethodGet, "/v1/coupons", q, &out)
	return out, err
}
