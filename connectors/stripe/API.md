# Referência Completa de API — `github.com/promovaweb/go-sdk/connectors/stripe`

> Gerado automaticamente via AST por `gosdk apidoc --write`. Não edite manualmente.

- Voltar para o guia do módulo: [README.md](./README.md)
- Resumo: 1 pacote(s), 39 tipo(s), 4 função(ões), 32 método(s), 3 constante(s), 5 variável(is)

## Pacote `stripe`

```go
import "github.com/promovaweb/go-sdk/connectors/stripe"
```

Package stripe fornece um cliente HTTP completo em biblioteca padrão pura
do Go para a Stripe REST API v1, incluindo verificação HMAC-SHA256 de
webhooks (header Stripe-Signature).

Todos os valores monetários são representados em int64 (centavos na menor
unidade da moeda, nunca float64).

O cliente envia formulários application/x-www-form-urlencoded conforme o
padrão da API v1 do Stripe, suporta cabeçalho Idempotency-Key via contexto
(WithIdempotencyKey) e realiza redação automática de chaves de API em erros.

### Constantes

- `DefaultBaseURL` = `"https://api.stripe.com"`: DefaultBaseURL é a URL base padrão da Stripe REST API.
- `DefaultTimeout` = `30 * time.Second`: DefaultTimeout é o timeout padrão do cliente HTTP.
- `DefaultWebhookTolerance` = `5 * time.Minute`: DefaultWebhookTolerance é a tolerância padrão anti-replay para webhooks.

### Variáveis e Erros

- `ErrInvalidBaseURL`: ErrInvalidBaseURL indica que Config.BaseURL não é uma URL válida.
- `ErrInvalidSignature`: ErrInvalidSignature indica que o header Stripe-Signature é inválido ou não corresponde ao segredo.
- `ErrMissingAPIKey`: ErrMissingAPIKey indica que Config.APIKey não foi informada.
- `ErrMissingID`: ErrMissingID indica que um identificador obrigatório de recurso está vazio.
- `ErrTimestampExpired`: ErrTimestampExpired indica que o timestamp do webhook está fora da janela de tolerância.

### Funções

```go
func ComputeSignature(timestamp int64, payload []byte, secret string) string
```

- **Parâmetros:** `timestamp int64`, `payload []byte`, `secret string`
- **Retornos:** `string`

ComputeSignature calcula o HMAC-SHA256 em hexadecimal de "{timestamp}.{payload}".

```go
func WithIdempotencyKey(ctx context.Context, key string) context.Context
```

- **Parâmetros:** `ctx context.Context`, `key string`
- **Retornos:** `context.Context`

WithIdempotencyKey retorna um novo contexto que instrui o Client a enviar
o cabeçalho HTTP Idempotency-Key na requisição.

### Tipos

#### `type APIError` (struct)

```go
type APIError struct {
	StatusCode int
	Type       string
	Code       string
	Param      string
	Message    string
	RequestID  string
}
```

APIError representa um erro retornado pela API REST do Stripe.

**Campos:**

- `StatusCode` (`int`)
- `Type` (`string`)
- `Code` (`string`)
- `Param` (`string`)
- `Message` (`string`)
- `RequestID` (`string`)

**Métodos:**

```go
func (e *APIError) Error() string
```

- **Retornos:** `string`

Error implementa a interface error com redação automática de chaves de API.

#### `type CancelSubscriptionParams` (struct)

```go
type CancelSubscriptionParams struct {
	CancelAtPeriodEnd bool
}
```

CancelSubscriptionParams controla se o cancelamento é imediato ou ao fim do período.

**Campos:**

- `CancelAtPeriodEnd` (`bool`)

#### `type CheckoutLineItem` (struct)

```go
type CheckoutLineItem struct {
	Price    string
	Quantity int64
}
```

CheckoutLineItem representa um item na sessão de Checkout.

**Campos:**

- `Price` (`string`)
- `Quantity` (`int64`)

#### `type CheckoutSession` (struct)

```go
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
```

CheckoutSession representa uma sessão do Stripe Checkout.
AmountSubtotal e AmountTotal estão em int64 centavos.

**Campos:**

- `ID` (`string`) — tag ``json:"id"``
- `Object` (`string`) — tag ``json:"object"``
- `Mode` (`string`) — tag ``json:"mode"``
- `Status` (`string`) — tag ``json:"status"``
- `PaymentStatus` (`string`) — tag ``json:"payment_status"``
- `Customer` (`string`) — tag ``json:"customer"``
- `Subscription` (`string`) — tag ``json:"subscription"``
- `PaymentIntent` (`string`) — tag ``json:"payment_intent"``
- `URL` (`string`) — tag ``json:"url"``
- `SuccessURL` (`string`) — tag ``json:"success_url"``
- `CancelURL` (`string`) — tag ``json:"cancel_url"``
- `Currency` (`string`) — tag ``json:"currency"``
- `AmountSubtotal` (`int64`) — tag ``json:"amount_subtotal"``
- `AmountTotal` (`int64`) — tag ``json:"amount_total"``
- `Created` (`int64`) — tag ``json:"created"``
- `Livemode` (`bool`) — tag ``json:"livemode"``
- `Metadata` (`map[string]string`) — tag ``json:"metadata"``

#### `type Client` (struct)

```go
type Client struct {
	apiKey     string
	baseURL    string
	apiVersion string
	httpClient *http.Client
}
```

Client é o cliente HTTP para a Stripe REST API v1.
É seguro para uso concorrente por múltiplas goroutines.

**Construtores:**

```go
func New(cfg Config) (*Client, error)
```

- **Parâmetros:** `cfg Config`
- **Retornos:** `*Client`, `error`

New cria um novo Client validando a configuração informada.

**Métodos:**

```go
func (c *Client) CancelSubscription(ctx context.Context, id string, params CancelSubscriptionParams) (Subscription, error)
```

- **Parâmetros:** `ctx context.Context`, `id string`, `params CancelSubscriptionParams`
- **Retornos:** `Subscription`, `error`

CancelSubscription cancela uma assinatura imediatamente (DELETE /v1/subscriptions/{id})
ou agenda o cancelamento ao final do período (POST com cancel_at_period_end=true).

```go
func (c *Client) CreateCheckoutSession(ctx context.Context, params CreateCheckoutSessionParams) (CheckoutSession, error)
```

- **Parâmetros:** `ctx context.Context`, `params CreateCheckoutSessionParams`
- **Retornos:** `CheckoutSession`, `error`

CreateCheckoutSession cria uma Checkout Session em POST /v1/checkout/sessions.

```go
func (c *Client) CreateCoupon(ctx context.Context, params CreateCouponParams) (Coupon, error)
```

- **Parâmetros:** `ctx context.Context`, `params CreateCouponParams`
- **Retornos:** `Coupon`, `error`

CreateCoupon cria um cupom em POST /v1/coupons.

```go
func (c *Client) CreateCustomer(ctx context.Context, params CreateCustomerParams) (Customer, error)
```

- **Parâmetros:** `ctx context.Context`, `params CreateCustomerParams`
- **Retornos:** `Customer`, `error`

CreateCustomer cria um novo cliente em POST /v1/customers.

```go
func (c *Client) CreatePaymentIntent(ctx context.Context, params CreatePaymentIntentParams) (PaymentIntent, error)
```

- **Parâmetros:** `ctx context.Context`, `params CreatePaymentIntentParams`
- **Retornos:** `PaymentIntent`, `error`

CreatePaymentIntent cria um PaymentIntent em POST /v1/payment_intents.

```go
func (c *Client) CreatePortalSession(ctx context.Context, params CreatePortalSessionParams) (PortalSession, error)
```

- **Parâmetros:** `ctx context.Context`, `params CreatePortalSessionParams`
- **Retornos:** `PortalSession`, `error`

CreatePortalSession cria uma sessão do Billing Portal em POST /v1/billing_portal/sessions.

```go
func (c *Client) CreatePrice(ctx context.Context, params CreatePriceParams) (Price, error)
```

- **Parâmetros:** `ctx context.Context`, `params CreatePriceParams`
- **Retornos:** `Price`, `error`

CreatePrice cria um preço em POST /v1/prices.

```go
func (c *Client) CreateProduct(ctx context.Context, params CreateProductParams) (Product, error)
```

- **Parâmetros:** `ctx context.Context`, `params CreateProductParams`
- **Retornos:** `Product`, `error`

CreateProduct cria um produto em POST /v1/products.

```go
func (c *Client) CreateRefund(ctx context.Context, params CreateRefundParams) (Refund, error)
```

- **Parâmetros:** `ctx context.Context`, `params CreateRefundParams`
- **Retornos:** `Refund`, `error`

CreateRefund cria um estorno em POST /v1/refunds.

```go
func (c *Client) CreateSubscription(ctx context.Context, params CreateSubscriptionParams) (Subscription, error)
```

- **Parâmetros:** `ctx context.Context`, `params CreateSubscriptionParams`
- **Retornos:** `Subscription`, `error`

CreateSubscription cria uma assinatura em POST /v1/subscriptions.

```go
func (c *Client) DeleteCustomer(ctx context.Context, id string) (DeletedObject, error)
```

- **Parâmetros:** `ctx context.Context`, `id string`
- **Retornos:** `DeletedObject`, `error`

DeleteCustomer exclui um cliente em DELETE /v1/customers/{id}.

```go
func (c *Client) GetCheckoutSession(ctx context.Context, id string) (CheckoutSession, error)
```

- **Parâmetros:** `ctx context.Context`, `id string`
- **Retornos:** `CheckoutSession`, `error`

GetCheckoutSession obtém uma Checkout Session por ID em GET /v1/checkout/sessions/{id}.

```go
func (c *Client) GetCoupon(ctx context.Context, id string) (Coupon, error)
```

- **Parâmetros:** `ctx context.Context`, `id string`
- **Retornos:** `Coupon`, `error`

GetCoupon obtém um cupom por ID em GET /v1/coupons/{id}.

```go
func (c *Client) GetCustomer(ctx context.Context, id string) (Customer, error)
```

- **Parâmetros:** `ctx context.Context`, `id string`
- **Retornos:** `Customer`, `error`

GetCustomer obtém um cliente por ID em GET /v1/customers/{id}.

```go
func (c *Client) GetInvoice(ctx context.Context, id string) (Invoice, error)
```

- **Parâmetros:** `ctx context.Context`, `id string`
- **Retornos:** `Invoice`, `error`

GetInvoice obtém uma fatura por ID em GET /v1/invoices/{id}.

```go
func (c *Client) GetPaymentIntent(ctx context.Context, id string) (PaymentIntent, error)
```

- **Parâmetros:** `ctx context.Context`, `id string`
- **Retornos:** `PaymentIntent`, `error`

GetPaymentIntent obtém um PaymentIntent por ID em GET /v1/payment_intents/{id}.

```go
func (c *Client) GetPrice(ctx context.Context, id string) (Price, error)
```

- **Parâmetros:** `ctx context.Context`, `id string`
- **Retornos:** `Price`, `error`

GetPrice obtém um preço por ID em GET /v1/prices/{id}.

```go
func (c *Client) GetProduct(ctx context.Context, id string) (Product, error)
```

- **Parâmetros:** `ctx context.Context`, `id string`
- **Retornos:** `Product`, `error`

GetProduct obtém um produto por ID em GET /v1/products/{id}.

```go
func (c *Client) GetRefund(ctx context.Context, id string) (Refund, error)
```

- **Parâmetros:** `ctx context.Context`, `id string`
- **Retornos:** `Refund`, `error`

GetRefund obtém um estorno por ID em GET /v1/refunds/{id}.

```go
func (c *Client) GetSubscription(ctx context.Context, id string) (Subscription, error)
```

- **Parâmetros:** `ctx context.Context`, `id string`
- **Retornos:** `Subscription`, `error`

GetSubscription obtém uma assinatura por ID em GET /v1/subscriptions/{id}.

```go
func (c *Client) ListCoupons(ctx context.Context, params ListCouponsParams) (ListResponse[Coupon], error)
```

- **Parâmetros:** `ctx context.Context`, `params ListCouponsParams`
- **Retornos:** `ListResponse[Coupon]`, `error`

ListCoupons lista cupons em GET /v1/coupons.

```go
func (c *Client) ListCustomers(ctx context.Context, params ListCustomersParams) (ListResponse[Customer], error)
```

- **Parâmetros:** `ctx context.Context`, `params ListCustomersParams`
- **Retornos:** `ListResponse[Customer]`, `error`

ListCustomers lista clientes em GET /v1/customers.

```go
func (c *Client) ListInvoices(ctx context.Context, params ListInvoicesParams) (ListResponse[Invoice], error)
```

- **Parâmetros:** `ctx context.Context`, `params ListInvoicesParams`
- **Retornos:** `ListResponse[Invoice]`, `error`

ListInvoices lista faturas em GET /v1/invoices.

```go
func (c *Client) ListPrices(ctx context.Context, params ListPricesParams) (ListResponse[Price], error)
```

- **Parâmetros:** `ctx context.Context`, `params ListPricesParams`
- **Retornos:** `ListResponse[Price]`, `error`

ListPrices lista preços em GET /v1/prices.

```go
func (c *Client) ListProducts(ctx context.Context, params ListProductsParams) (ListResponse[Product], error)
```

- **Parâmetros:** `ctx context.Context`, `params ListProductsParams`
- **Retornos:** `ListResponse[Product]`, `error`

ListProducts lista produtos em GET /v1/products.

```go
func (c *Client) ListRefunds(ctx context.Context, params ListRefundsParams) (ListResponse[Refund], error)
```

- **Parâmetros:** `ctx context.Context`, `params ListRefundsParams`
- **Retornos:** `ListResponse[Refund]`, `error`

ListRefunds lista estornos em GET /v1/refunds.

```go
func (c *Client) ListSubscriptions(ctx context.Context, params ListSubscriptionsParams) (ListResponse[Subscription], error)
```

- **Parâmetros:** `ctx context.Context`, `params ListSubscriptionsParams`
- **Retornos:** `ListResponse[Subscription]`, `error`

ListSubscriptions lista assinaturas em GET /v1/subscriptions.

```go
func (c *Client) PayInvoice(ctx context.Context, id string) (Invoice, error)
```

- **Parâmetros:** `ctx context.Context`, `id string`
- **Retornos:** `Invoice`, `error`

PayInvoice realiza o pagamento de uma fatura em POST /v1/invoices/{id}/pay.

```go
func (c *Client) UpdateCustomer(ctx context.Context, id string, params UpdateCustomerParams) (Customer, error)
```

- **Parâmetros:** `ctx context.Context`, `id string`, `params UpdateCustomerParams`
- **Retornos:** `Customer`, `error`

UpdateCustomer atualiza um cliente existente em POST /v1/customers/{id}.

```go
func (c *Client) UpdateSubscription(ctx context.Context, id string, params UpdateSubscriptionParams) (Subscription, error)
```

- **Parâmetros:** `ctx context.Context`, `id string`, `params UpdateSubscriptionParams`
- **Retornos:** `Subscription`, `error`

UpdateSubscription atualiza uma assinatura em POST /v1/subscriptions/{id}.

```go
func (c *Client) VoidInvoice(ctx context.Context, id string) (Invoice, error)
```

- **Parâmetros:** `ctx context.Context`, `id string`
- **Retornos:** `Invoice`, `error`

VoidInvoice anula uma fatura em POST /v1/invoices/{id}/void.

#### `type Config` (struct)

```go
type Config struct {
	// APIKey é a chave secreta do Stripe (obrigatória).
	APIKey string

	// BaseURL sobrescreve a URL base da API (padrão: https://api.stripe.com).
	BaseURL string

	// APIVersion define opcionalmente o cabeçalho Stripe-Version.
	APIVersion string

	// HTTPClient permite injetar um *http.Client customizado.
	HTTPClient *http.Client

	// Timeout define o tempo limite das requisições quando HTTPClient é nil (padrão: 30s).
	Timeout time.Duration
}
```

Config define a configuração de inicialização do Client.

**Campos:**

- `APIKey` (`string`): APIKey é a chave secreta do Stripe (obrigatória).
- `BaseURL` (`string`): BaseURL sobrescreve a URL base da API (padrão: https://api.stripe.com).
- `APIVersion` (`string`): APIVersion define opcionalmente o cabeçalho Stripe-Version.
- `HTTPClient` (`*http.Client`): HTTPClient permite injetar um *http.Client customizado.
- `Timeout` (`time.Duration`): Timeout define o tempo limite das requisições quando HTTPClient é nil (padrão: 30s).

#### `type Coupon` (struct)

```go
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
```

Coupon representa um cupom de desconto no Stripe.
AmountOff está em int64 centavos; PercentOff é inteiro percentual.

**Campos:**

- `ID` (`string`) — tag ``json:"id"``
- `Object` (`string`) — tag ``json:"object"``
- `Name` (`string`) — tag ``json:"name"``
- `Duration` (`string`) — tag ``json:"duration"``
- `DurationInMonths` (`int64`) — tag ``json:"duration_in_months"``
- `AmountOff` (`int64`) — tag ``json:"amount_off"``
- `Currency` (`string`) — tag ``json:"currency"``
- `PercentOff` (`int64`) — tag ``json:"percent_off"``
- `MaxRedemptions` (`int64`) — tag ``json:"max_redemptions"``
- `TimesRedeemed` (`int64`) — tag ``json:"times_redeemed"``
- `Valid` (`bool`) — tag ``json:"valid"``
- `Created` (`int64`) — tag ``json:"created"``
- `Livemode` (`bool`) — tag ``json:"livemode"``
- `Metadata` (`map[string]string`) — tag ``json:"metadata"``

#### `type CreateCheckoutSessionParams` (struct)

```go
type CreateCheckoutSessionParams struct {
	Mode            string // "payment" ou "subscription"
	Customer        string
	LineItems       []CheckoutLineItem
	SuccessURL      string
	CancelURL       string
	TrialPeriodDays int64
	Metadata        map[string]string
}
```

CreateCheckoutSessionParams define os parâmetros para criar uma Checkout Session.

**Campos:**

- `Mode` (`string`): "payment" ou "subscription"
- `Customer` (`string`)
- `LineItems` (`[]CheckoutLineItem`)
- `SuccessURL` (`string`)
- `CancelURL` (`string`)
- `TrialPeriodDays` (`int64`)
- `Metadata` (`map[string]string`)

#### `type CreateCouponParams` (struct)

```go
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
```

CreateCouponParams define os parâmetros para criar um cupom.
AmountOff deve ser informado em int64 centavos.

**Campos:**

- `ID` (`string`)
- `Name` (`string`)
- `Duration` (`string`): "forever", "once", "repeating"
- `DurationInMonths` (`int64`)
- `AmountOff` (`int64`)
- `Currency` (`string`)
- `PercentOff` (`int64`)
- `MaxRedemptions` (`int64`)
- `Metadata` (`map[string]string`)

#### `type CreateCustomerParams` (struct)

```go
type CreateCustomerParams struct {
	Email       string
	Name        string
	Phone       string
	Description string
	Metadata    map[string]string
}
```

CreateCustomerParams define os parâmetros para criar um cliente.

**Campos:**

- `Email` (`string`)
- `Name` (`string`)
- `Phone` (`string`)
- `Description` (`string`)
- `Metadata` (`map[string]string`)

#### `type CreatePaymentIntentParams` (struct)

```go
type CreatePaymentIntentParams struct {
	Amount             int64
	Currency           string
	Customer           string
	Description        string
	PaymentMethod      string
	Confirm            *bool
	PaymentMethodTypes []string
	Metadata           map[string]string
}
```

CreatePaymentIntentParams define os parâmetros para criar um PaymentIntent.
Amount deve ser informado em int64 centavos.

**Campos:**

- `Amount` (`int64`)
- `Currency` (`string`)
- `Customer` (`string`)
- `Description` (`string`)
- `PaymentMethod` (`string`)
- `Confirm` (`*bool`)
- `PaymentMethodTypes` (`[]string`)
- `Metadata` (`map[string]string`)

#### `type CreatePortalSessionParams` (struct)

```go
type CreatePortalSessionParams struct {
	Customer  string
	ReturnURL string
}
```

CreatePortalSessionParams define os parâmetros para criar uma sessão do Billing Portal.

**Campos:**

- `Customer` (`string`)
- `ReturnURL` (`string`)

#### `type CreatePriceParams` (struct)

```go
type CreatePriceParams struct {
	Product    string
	Currency   string
	UnitAmount int64
	Active     *bool
	Recurring  *Recurring
	Metadata   map[string]string
}
```

CreatePriceParams define os parâmetros para criar um preço.
UnitAmount deve ser informado em int64 centavos.

**Campos:**

- `Product` (`string`)
- `Currency` (`string`)
- `UnitAmount` (`int64`)
- `Active` (`*bool`)
- `Recurring` (`*Recurring`)
- `Metadata` (`map[string]string`)

#### `type CreateProductParams` (struct)

```go
type CreateProductParams struct {
	Name        string
	Description string
	Active      *bool
	Metadata    map[string]string
}
```

CreateProductParams define os parâmetros para criar um produto.

**Campos:**

- `Name` (`string`)
- `Description` (`string`)
- `Active` (`*bool`)
- `Metadata` (`map[string]string`)

#### `type CreateRefundParams` (struct)

```go
type CreateRefundParams struct {
	PaymentIntent string
	Charge        string
	Amount        int64
	Reason        string
	Metadata      map[string]string
}
```

CreateRefundParams define os parâmetros para criar um estorno.
Amount (opcional para estorno parcial) está em int64 centavos.

**Campos:**

- `PaymentIntent` (`string`)
- `Charge` (`string`)
- `Amount` (`int64`)
- `Reason` (`string`)
- `Metadata` (`map[string]string`)

#### `type CreateSubscriptionParams` (struct)

```go
type CreateSubscriptionParams struct {
	Customer        string
	Items           []SubscriptionItem
	TrialPeriodDays int64
	Coupon          string
	Metadata        map[string]string
}
```

CreateSubscriptionParams define os parâmetros para criar uma assinatura.

**Campos:**

- `Customer` (`string`)
- `Items` (`[]SubscriptionItem`)
- `TrialPeriodDays` (`int64`)
- `Coupon` (`string`)
- `Metadata` (`map[string]string`)

#### `type Customer` (struct)

```go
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
```

Customer representa um cliente no Stripe.

**Campos:**

- `ID` (`string`) — tag ``json:"id"``
- `Object` (`string`) — tag ``json:"object"``
- `Email` (`string`) — tag ``json:"email"``
- `Name` (`string`) — tag ``json:"name"``
- `Phone` (`string`) — tag ``json:"phone"``
- `Description` (`string`) — tag ``json:"description"``
- `Currency` (`string`) — tag ``json:"currency"``
- `Created` (`int64`) — tag ``json:"created"``
- `Livemode` (`bool`) — tag ``json:"livemode"``
- `Metadata` (`map[string]string`) — tag ``json:"metadata"``

#### `type DeletedObject` (struct)

```go
type DeletedObject struct {
	ID      string `json:"id"`
	Object  string `json:"object"`
	Deleted bool   `json:"deleted"`
}
```

DeletedObject representa a resposta de exclusão de um recurso.

**Campos:**

- `ID` (`string`) — tag ``json:"id"``
- `Object` (`string`) — tag ``json:"object"``
- `Deleted` (`bool`) — tag ``json:"deleted"``

#### `type Event` (struct)

```go
type Event struct {
	ID       string `json:"id"`
	Type     string `json:"type"`
	Created  int64  `json:"created"`
	Livemode bool   `json:"livemode"`
	Data     struct {
		Object json.RawMessage `json:"object"`
	} `json:"data"`
}
```

Event representa um evento de webhook enviado pelo Stripe.

**Campos:**

- `ID` (`string`) — tag ``json:"id"``
- `Type` (`string`) — tag ``json:"type"``
- `Created` (`int64`) — tag ``json:"created"``
- `Livemode` (`bool`) — tag ``json:"livemode"``
- `Data` (`struct {
	Object json.RawMessage `json:"object"`
}`) — tag ``json:"data"``

**Construtores:**

```go
func VerifyWebhookSignature(
	payload []byte,
	sigHeader string,
	secret string,
	tolerance time.Duration,
	now time.Time,
) (Event, error)
```

- **Parâmetros:** `payload []byte`, `sigHeader string`, `secret string`, `tolerance time.Duration`, `now time.Time`
- **Retornos:** `Event`, `error`

VerifyWebhookSignature valida o header Stripe-Signature (t= e todos os v1=)
em tempo constante com hmac.Equal, aplica a janela anti-replay (padrão 5m
quando tolerance == 0) e retorna o Event decodificado.

#### `type Invoice` (struct)

```go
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
```

Invoice representa uma fatura no Stripe.
Todos os valores monetários estão em int64 centavos.

**Campos:**

- `ID` (`string`) — tag ``json:"id"``
- `Object` (`string`) — tag ``json:"object"``
- `Customer` (`string`) — tag ``json:"customer"``
- `Subscription` (`string`) — tag ``json:"subscription"``
- `Status` (`string`) — tag ``json:"status"``
- `Currency` (`string`) — tag ``json:"currency"``
- `AmountDue` (`int64`) — tag ``json:"amount_due"``
- `AmountPaid` (`int64`) — tag ``json:"amount_paid"``
- `AmountRemaining` (`int64`) — tag ``json:"amount_remaining"``
- `Subtotal` (`int64`) — tag ``json:"subtotal"``
- `Total` (`int64`) — tag ``json:"total"``
- `HostedInvoiceURL` (`string`) — tag ``json:"hosted_invoice_url"``
- `InvoicePDF` (`string`) — tag ``json:"invoice_pdf"``
- `Created` (`int64`) — tag ``json:"created"``
- `Livemode` (`bool`) — tag ``json:"livemode"``
- `Metadata` (`map[string]string`) — tag ``json:"metadata"``

#### `type ListCouponsParams` (struct)

```go
type ListCouponsParams struct {
	ListParams
}
```

ListCouponsParams define filtros para listar cupons.

**Campos:**

- `ListParams` (`ListParams`)

#### `type ListCustomersParams` (struct)

```go
type ListCustomersParams struct {
	ListParams
	Email string
}
```

ListCustomersParams define filtros para listar clientes.

**Campos:**

- `ListParams` (`ListParams`)
- `Email` (`string`)

#### `type ListInvoicesParams` (struct)

```go
type ListInvoicesParams struct {
	ListParams
	Customer     string
	Subscription string
	Status       string
}
```

ListInvoicesParams define filtros para listar faturas.

**Campos:**

- `ListParams` (`ListParams`)
- `Customer` (`string`)
- `Subscription` (`string`)
- `Status` (`string`)

#### `type ListParams` (struct)

```go
type ListParams struct {
	Limit         int64
	StartingAfter string
	EndingBefore  string
}
```

ListParams define parâmetros comuns de paginação por cursor.

**Campos:**

- `Limit` (`int64`)
- `StartingAfter` (`string`)
- `EndingBefore` (`string`)

#### `type ListPricesParams` (struct)

```go
type ListPricesParams struct {
	ListParams
	Product string
	Active  *bool
}
```

ListPricesParams define filtros para listar preços.

**Campos:**

- `ListParams` (`ListParams`)
- `Product` (`string`)
- `Active` (`*bool`)

#### `type ListProductsParams` (struct)

```go
type ListProductsParams struct {
	ListParams
	Active *bool
}
```

ListProductsParams define filtros para listar produtos.

**Campos:**

- `ListParams` (`ListParams`)
- `Active` (`*bool`)

#### `type ListRefundsParams` (struct)

```go
type ListRefundsParams struct {
	ListParams
	PaymentIntent string
	Charge        string
}
```

ListRefundsParams define filtros para listar estornos.

**Campos:**

- `ListParams` (`ListParams`)
- `PaymentIntent` (`string`)
- `Charge` (`string`)

#### `type ListResponse` (struct)

```go
type ListResponse[T any] struct {
	Object  string `json:"object"`
	Data    []T    `json:"data"`
	HasMore bool   `json:"has_more"`
	URL     string `json:"url"`
}
```

ListResponse representa o envelope padrão de listagem da API v1 do Stripe.

**Campos:**

- `Object` (`string`) — tag ``json:"object"``
- `Data` (`[]T`) — tag ``json:"data"``
- `HasMore` (`bool`) — tag ``json:"has_more"``
- `URL` (`string`) — tag ``json:"url"``

#### `type ListSubscriptionsParams` (struct)

```go
type ListSubscriptionsParams struct {
	ListParams
	Customer string
	Status   string
}
```

ListSubscriptionsParams define filtros para listar assinaturas.

**Campos:**

- `ListParams` (`ListParams`)
- `Customer` (`string`)
- `Status` (`string`)

#### `type PaymentIntent` (struct)

```go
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
```

PaymentIntent representa uma intenção de pagamento no Stripe.
Amount e AmountReceived estão em int64 centavos.

**Campos:**

- `ID` (`string`) — tag ``json:"id"``
- `Object` (`string`) — tag ``json:"object"``
- `Amount` (`int64`) — tag ``json:"amount"``
- `AmountReceived` (`int64`) — tag ``json:"amount_received"``
- `Currency` (`string`) — tag ``json:"currency"``
- `Customer` (`string`) — tag ``json:"customer"``
- `Status` (`string`) — tag ``json:"status"``
- `ClientSecret` (`string`) — tag ``json:"client_secret"``
- `Description` (`string`) — tag ``json:"description"``
- `Created` (`int64`) — tag ``json:"created"``
- `Livemode` (`bool`) — tag ``json:"livemode"``
- `Metadata` (`map[string]string`) — tag ``json:"metadata"``

#### `type PortalSession` (struct)

```go
type PortalSession struct {
	ID        string `json:"id"`
	Object    string `json:"object"`
	Customer  string `json:"customer"`
	ReturnURL string `json:"return_url"`
	URL       string `json:"url"`
	Created   int64  `json:"created"`
	Livemode  bool   `json:"livemode"`
}
```

PortalSession representa uma sessão do Billing Portal do Stripe.

**Campos:**

- `ID` (`string`) — tag ``json:"id"``
- `Object` (`string`) — tag ``json:"object"``
- `Customer` (`string`) — tag ``json:"customer"``
- `ReturnURL` (`string`) — tag ``json:"return_url"``
- `URL` (`string`) — tag ``json:"url"``
- `Created` (`int64`) — tag ``json:"created"``
- `Livemode` (`bool`) — tag ``json:"livemode"``

#### `type Price` (struct)

```go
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
```

Price representa um preço (avulso ou recorrente) no Stripe.
UnitAmount está sempre em int64 centavos.

**Campos:**

- `ID` (`string`) — tag ``json:"id"``
- `Object` (`string`) — tag ``json:"object"``
- `Product` (`string`) — tag ``json:"product"``
- `Active` (`bool`) — tag ``json:"active"``
- `Currency` (`string`) — tag ``json:"currency"``
- `UnitAmount` (`int64`) — tag ``json:"unit_amount"``
- `Type` (`string`) — tag ``json:"type"``
- `Recurring` (`*Recurring`) — tag ``json:"recurring"``
- `Created` (`int64`) — tag ``json:"created"``
- `Livemode` (`bool`) — tag ``json:"livemode"``
- `Metadata` (`map[string]string`) — tag ``json:"metadata"``

#### `type Product` (struct)

```go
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
```

Product representa um produto no Stripe.

**Campos:**

- `ID` (`string`) — tag ``json:"id"``
- `Object` (`string`) — tag ``json:"object"``
- `Name` (`string`) — tag ``json:"name"``
- `Description` (`string`) — tag ``json:"description"``
- `Active` (`bool`) — tag ``json:"active"``
- `Created` (`int64`) — tag ``json:"created"``
- `Updated` (`int64`) — tag ``json:"updated"``
- `Livemode` (`bool`) — tag ``json:"livemode"``
- `Metadata` (`map[string]string`) — tag ``json:"metadata"``

#### `type Recurring` (struct)

```go
type Recurring struct {
	Interval      string `json:"interval"`
	IntervalCount int64  `json:"interval_count"`
}
```

Recurring define a recorrência de um preço.

**Campos:**

- `Interval` (`string`) — tag ``json:"interval"``
- `IntervalCount` (`int64`) — tag ``json:"interval_count"``

#### `type Refund` (struct)

```go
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
```

Refund representa um estorno no Stripe.
Amount está em int64 centavos.

**Campos:**

- `ID` (`string`) — tag ``json:"id"``
- `Object` (`string`) — tag ``json:"object"``
- `Amount` (`int64`) — tag ``json:"amount"``
- `Currency` (`string`) — tag ``json:"currency"``
- `PaymentIntent` (`string`) — tag ``json:"payment_intent"``
- `Charge` (`string`) — tag ``json:"charge"``
- `Reason` (`string`) — tag ``json:"reason"``
- `Status` (`string`) — tag ``json:"status"``
- `Created` (`int64`) — tag ``json:"created"``
- `Metadata` (`map[string]string`) — tag ``json:"metadata"``

#### `type Subscription` (struct)

```go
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
```

Subscription representa uma assinatura no Stripe.

**Campos:**

- `ID` (`string`) — tag ``json:"id"``
- `Object` (`string`) — tag ``json:"object"``
- `Customer` (`string`) — tag ``json:"customer"``
- `Status` (`string`) — tag ``json:"status"``
- `CancelAtPeriodEnd` (`bool`) — tag ``json:"cancel_at_period_end"``
- `CurrentPeriodStart` (`int64`) — tag ``json:"current_period_start"``
- `CurrentPeriodEnd` (`int64`) — tag ``json:"current_period_end"``
- `TrialEnd` (`int64`) — tag ``json:"trial_end"``
- `LatestInvoice` (`string`) — tag ``json:"latest_invoice"``
- `Created` (`int64`) — tag ``json:"created"``
- `Livemode` (`bool`) — tag ``json:"livemode"``
- `Metadata` (`map[string]string`) — tag ``json:"metadata"``

#### `type SubscriptionItem` (struct)

```go
type SubscriptionItem struct {
	ID       string `json:"id"`
	Price    string `json:"price"`
	Quantity int64  `json:"quantity"`
}
```

SubscriptionItem representa um item de assinatura.

**Campos:**

- `ID` (`string`) — tag ``json:"id"``
- `Price` (`string`) — tag ``json:"price"``
- `Quantity` (`int64`) — tag ``json:"quantity"``

#### `type UpdateCustomerParams` (struct)

```go
type UpdateCustomerParams struct {
	Email       string
	Name        string
	Phone       string
	Description string
	Metadata    map[string]string
}
```

UpdateCustomerParams define os parâmetros para atualizar um cliente.

**Campos:**

- `Email` (`string`)
- `Name` (`string`)
- `Phone` (`string`)
- `Description` (`string`)
- `Metadata` (`map[string]string`)

#### `type UpdateSubscriptionParams` (struct)

```go
type UpdateSubscriptionParams struct {
	CancelAtPeriodEnd *bool
	Items             []SubscriptionItem
	Coupon            string
	Metadata          map[string]string
}
```

UpdateSubscriptionParams define os parâmetros para atualizar uma assinatura.

**Campos:**

- `CancelAtPeriodEnd` (`*bool`)
- `Items` (`[]SubscriptionItem`)
- `Coupon` (`string`)
- `Metadata` (`map[string]string`)

