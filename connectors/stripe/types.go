package stripe

// ListResponse representa o envelope padrão de listagem da API v1 do Stripe.
type ListResponse[T any] struct {
	Object  string `json:"object"`
	Data    []T    `json:"data"`
	HasMore bool   `json:"has_more"`
	URL     string `json:"url"`
}

// ListParams define parâmetros comuns de paginação por cursor.
type ListParams struct {
	Limit         int64
	StartingAfter string
	EndingBefore  string
}

// DeletedObject representa a resposta de exclusão de um recurso.
type DeletedObject struct {
	ID      string `json:"id"`
	Object  string `json:"object"`
	Deleted bool   `json:"deleted"`
}

// Customer representa um cliente no Stripe.
type Customer struct {
	ID          string            `json:"id"`
	Object      string            `json:"object"`
	Email       string            `json:"email"`
	Name        string            `json:"name"`
	Phone       string            `json:"phone"`
	Description string            `json:"description"`
	Currency    string            `json:"currency"`
	Created     int64             `json:"created"`
	Livemode    bool              `json:"livemode"`
	Metadata    map[string]string `json:"metadata"`
}

// CreateCustomerParams define os parâmetros para criar um cliente.
type CreateCustomerParams struct {
	Email       string
	Name        string
	Phone       string
	Description string
	Metadata    map[string]string
}

// UpdateCustomerParams define os parâmetros para atualizar um cliente.
type UpdateCustomerParams struct {
	Email       string
	Name        string
	Phone       string
	Description string
	Metadata    map[string]string
}

// ListCustomersParams define filtros para listar clientes.
type ListCustomersParams struct {
	ListParams
	Email string
}

// Product representa um produto no Stripe.
type Product struct {
	ID          string            `json:"id"`
	Object      string            `json:"object"`
	Name        string            `json:"name"`
	Description string            `json:"description"`
	Active      bool              `json:"active"`
	Created     int64             `json:"created"`
	Updated     int64             `json:"updated"`
	Livemode    bool              `json:"livemode"`
	Metadata    map[string]string `json:"metadata"`
}

// CreateProductParams define os parâmetros para criar um produto.
type CreateProductParams struct {
	Name        string
	Description string
	Active      *bool
	Metadata    map[string]string
}

// ListProductsParams define filtros para listar produtos.
type ListProductsParams struct {
	ListParams
	Active *bool
}

// Recurring define a recorrência de um preço.
type Recurring struct {
	Interval      string `json:"interval"`
	IntervalCount int64  `json:"interval_count"`
}

// Price representa um preço (avulso ou recorrente) no Stripe.
// UnitAmount está sempre em int64 centavos.
type Price struct {
	ID         string            `json:"id"`
	Object     string            `json:"object"`
	Product    string            `json:"product"`
	Active     bool              `json:"active"`
	Currency   string            `json:"currency"`
	UnitAmount int64             `json:"unit_amount"`
	Type       string            `json:"type"`
	Recurring  *Recurring        `json:"recurring"`
	Created    int64             `json:"created"`
	Livemode   bool              `json:"livemode"`
	Metadata   map[string]string `json:"metadata"`
}

// CreatePriceParams define os parâmetros para criar um preço.
// UnitAmount deve ser informado em int64 centavos.
type CreatePriceParams struct {
	Product       string
	Currency      string
	UnitAmount    int64
	Active        *bool
	Recurring     *Recurring
	Metadata      map[string]string
}

// ListPricesParams define filtros para listar preços.
type ListPricesParams struct {
	ListParams
	Product string
	Active  *bool
}

// CheckoutLineItem representa um item na sessão de Checkout.
type CheckoutLineItem struct {
	Price    string
	Quantity int64
}

// CheckoutSession representa uma sessão do Stripe Checkout.
// AmountSubtotal e AmountTotal estão em int64 centavos.
type CheckoutSession struct {
	ID             string            `json:"id"`
	Object         string            `json:"object"`
	Mode           string            `json:"mode"`
	Status         string            `json:"status"`
	PaymentStatus  string            `json:"payment_status"`
	Customer       string            `json:"customer"`
	Subscription   string            `json:"subscription"`
	PaymentIntent  string            `json:"payment_intent"`
	URL            string            `json:"url"`
	SuccessURL     string            `json:"success_url"`
	CancelURL      string            `json:"cancel_url"`
	Currency       string            `json:"currency"`
	AmountSubtotal int64             `json:"amount_subtotal"`
	AmountTotal    int64             `json:"amount_total"`
	Created        int64             `json:"created"`
	Livemode       bool              `json:"livemode"`
	Metadata       map[string]string `json:"metadata"`
}

// CreateCheckoutSessionParams define os parâmetros para criar uma Checkout Session.
type CreateCheckoutSessionParams struct {
	Mode            string // "payment" ou "subscription"
	Customer        string
	LineItems       []CheckoutLineItem
	SuccessURL      string
	CancelURL       string
	TrialPeriodDays int64
	Metadata        map[string]string
}

// PortalSession representa uma sessão do Billing Portal do Stripe.
type PortalSession struct {
	ID        string `json:"id"`
	Object    string `json:"object"`
	Customer  string `json:"customer"`
	ReturnURL string `json:"return_url"`
	URL       string `json:"url"`
	Created   int64  `json:"created"`
	Livemode  bool   `json:"livemode"`
}

// CreatePortalSessionParams define os parâmetros para criar uma sessão do Billing Portal.
type CreatePortalSessionParams struct {
	Customer  string
	ReturnURL string
}

// SubscriptionItem representa um item de assinatura.
type SubscriptionItem struct {
	ID       string `json:"id"`
	Price    string `json:"price"`
	Quantity int64  `json:"quantity"`
}

// Subscription representa uma assinatura no Stripe.
type Subscription struct {
	ID                 string            `json:"id"`
	Object             string            `json:"object"`
	Customer           string            `json:"customer"`
	Status             string            `json:"status"`
	CancelAtPeriodEnd  bool              `json:"cancel_at_period_end"`
	CurrentPeriodStart int64             `json:"current_period_start"`
	CurrentPeriodEnd   int64             `json:"current_period_end"`
	TrialEnd           int64             `json:"trial_end"`
	LatestInvoice      string            `json:"latest_invoice"`
	Created            int64             `json:"created"`
	Livemode           bool              `json:"livemode"`
	Metadata           map[string]string `json:"metadata"`
}

// CreateSubscriptionParams define os parâmetros para criar uma assinatura.
type CreateSubscriptionParams struct {
	Customer        string
	Items           []SubscriptionItem
	TrialPeriodDays int64
	Coupon          string
	Metadata        map[string]string
}

// UpdateSubscriptionParams define os parâmetros para atualizar uma assinatura.
type UpdateSubscriptionParams struct {
	CancelAtPeriodEnd *bool
	Items             []SubscriptionItem
	Coupon            string
	Metadata          map[string]string
}

// CancelSubscriptionParams controla se o cancelamento é imediato ou ao fim do período.
type CancelSubscriptionParams struct {
	CancelAtPeriodEnd bool
}

// ListSubscriptionsParams define filtros para listar assinaturas.
type ListSubscriptionsParams struct {
	ListParams
	Customer string
	Status   string
}

// Invoice representa uma fatura no Stripe.
// Todos os valores monetários estão em int64 centavos.
type Invoice struct {
	ID               string            `json:"id"`
	Object           string            `json:"object"`
	Customer         string            `json:"customer"`
	Subscription     string            `json:"subscription"`
	Status           string            `json:"status"`
	Currency         string            `json:"currency"`
	AmountDue        int64             `json:"amount_due"`
	AmountPaid       int64             `json:"amount_paid"`
	AmountRemaining  int64             `json:"amount_remaining"`
	Subtotal         int64             `json:"subtotal"`
	Total            int64             `json:"total"`
	HostedInvoiceURL string            `json:"hosted_invoice_url"`
	InvoicePDF       string            `json:"invoice_pdf"`
	Created          int64             `json:"created"`
	Livemode         bool              `json:"livemode"`
	Metadata         map[string]string `json:"metadata"`
}

// ListInvoicesParams define filtros para listar faturas.
type ListInvoicesParams struct {
	ListParams
	Customer     string
	Subscription string
	Status       string
}

// PaymentIntent representa uma intenção de pagamento no Stripe.
// Amount e AmountReceived estão em int64 centavos.
type PaymentIntent struct {
	ID             string            `json:"id"`
	Object         string            `json:"object"`
	Amount         int64             `json:"amount"`
	AmountReceived int64             `json:"amount_received"`
	Currency       string            `json:"currency"`
	Customer       string            `json:"customer"`
	Status         string            `json:"status"`
	ClientSecret   string            `json:"client_secret"`
	Description    string            `json:"description"`
	Created        int64             `json:"created"`
	Livemode       bool              `json:"livemode"`
	Metadata       map[string]string `json:"metadata"`
}

// CreatePaymentIntentParams define os parâmetros para criar um PaymentIntent.
// Amount deve ser informado em int64 centavos.
type CreatePaymentIntentParams struct {
	Amount              int64
	Currency            string
	Customer            string
	Description         string
	PaymentMethod       string
	Confirm             *bool
	PaymentMethodTypes  []string
	Metadata            map[string]string
}

// Refund representa um estorno no Stripe.
// Amount está em int64 centavos.
type Refund struct {
	ID            string            `json:"id"`
	Object        string            `json:"object"`
	Amount        int64             `json:"amount"`
	Currency      string            `json:"currency"`
	PaymentIntent string            `json:"payment_intent"`
	Charge        string            `json:"charge"`
	Reason        string            `json:"reason"`
	Status        string            `json:"status"`
	Created       int64             `json:"created"`
	Metadata      map[string]string `json:"metadata"`
}

// CreateRefundParams define os parâmetros para criar um estorno.
// Amount (opcional para estorno parcial) está em int64 centavos.
type CreateRefundParams struct {
	PaymentIntent string
	Charge        string
	Amount        int64
	Reason        string
	Metadata      map[string]string
}

// ListRefundsParams define filtros para listar estornos.
type ListRefundsParams struct {
	ListParams
	PaymentIntent string
	Charge        string
}

// Coupon representa um cupom de desconto no Stripe.
// AmountOff está em int64 centavos; PercentOff é inteiro percentual.
type Coupon struct {
	ID               string            `json:"id"`
	Object           string            `json:"object"`
	Name             string            `json:"name"`
	Duration         string            `json:"duration"`
	DurationInMonths int64             `json:"duration_in_months"`
	AmountOff        int64             `json:"amount_off"`
	Currency         string            `json:"currency"`
	PercentOff       int64             `json:"percent_off"`
	MaxRedemptions   int64             `json:"max_redemptions"`
	TimesRedeemed    int64             `json:"times_redeemed"`
	Valid            bool              `json:"valid"`
	Created          int64             `json:"created"`
	Livemode         bool              `json:"livemode"`
	Metadata         map[string]string `json:"metadata"`
}

// CreateCouponParams define os parâmetros para criar um cupom.
// AmountOff deve ser informado em int64 centavos.
type CreateCouponParams struct {
	ID               string
	Name             string
	Duration         string // "forever", "once", "repeating"
	DurationInMonths int64
	AmountOff        int64
	Currency         string
	PercentOff       int64
	MaxRedemptions   int64
	Metadata         map[string]string
}

// ListCouponsParams define filtros para listar cupons.
type ListCouponsParams struct {
	ListParams
}
