# Referência Completa de API — `github.com/promovaweb/go-sdk/modules/billing/gateway/asaas`

> Gerado automaticamente via AST por `gosdk apidoc --write`. Não edite manualmente.

- Voltar para o guia do módulo: [README.md](./README.md)
- Resumo: 1 pacote(s), 4 tipo(s), 8 função(ões), 7 método(s), 0 constante(s), 2 variável(is)

## Pacote `asaasbilling`

```go
import "github.com/promovaweb/go-sdk/modules/billing/gateway/asaas"
```

Package asaasbilling implementa o contrato [billing.Gateway] e o handler de
webhooks HTTP do módulo modules/billing sobre o conector oficial connectors/asaas.

Todos os valores monetários são manipulados em centavos (int64) e convertidos
diretamente para [asaas.Money] sem uso de ponto flutuante.

### Variáveis e Erros

- `ErrInvalidInput`: ErrInvalidInput is returned when a gateway operation receives invalid parameters.
- `ErrNilClient`: ErrNilClient is returned when New receives a nil *asaas.Client.

### Funções

```go
func WebhookHandler(svc *billing.Service, opts ...WebhookOption) http.Handler
```

- **Parâmetros:** `svc *billing.Service`, `opts ...WebhookOption`
- **Retornos:** `http.Handler`

WebhookHandler returns an [http.Handler] that processes Asaas webhook events
idempotently against svc in fail-closed multi-tenant mode.

### Tipos

#### `type Gateway` (struct)

```go
type Gateway struct {
	client             *asaas.Client
	defaultBillingType asaas.BillingType
	defaultDueDays     int
	now                func() time.Time
}
```

Gateway implements [billing.Gateway] backed by [*asaas.Client].

**Construtores:**

```go
func New(client *asaas.Client, opts ...Option) (*Gateway, error)
```

- **Parâmetros:** `client *asaas.Client`, `opts ...Option`
- **Retornos:** `*Gateway`, `error`

New constructs a new [Gateway] using client and optional configuration.

**Métodos:**

```go
func (g *Gateway) CancelSubscription(ctx context.Context, externalID string, atPeriodEnd bool) error
```

- **Parâmetros:** `ctx context.Context`, `externalID string`, `atPeriodEnd bool`
- **Retornos:** `error`

CancelSubscription cancels or inactivates an Asaas subscription.

```go
func (g *Gateway) CreateCheckout(ctx context.Context, req billing.CheckoutRequest) (billing.CheckoutResult, error)
```

- **Parâmetros:** `ctx context.Context`, `req billing.CheckoutRequest`
- **Retornos:** `billing.CheckoutResult`, `error`

CreateCheckout creates a one-time charge in Asaas and enriches the result
with Pix QR code or Boleto digitable line details when available.

```go
func (g *Gateway) CreateSubscription(ctx context.Context, req billing.GatewaySubRequest) (billing.GatewaySubResult, error)
```

- **Parâmetros:** `ctx context.Context`, `req billing.GatewaySubRequest`
- **Retornos:** `billing.GatewaySubResult`, `error`

CreateSubscription creates a recurring subscription in Asaas.

```go
func (g *Gateway) EnsureCustomer(ctx context.Context, profile billing.BillingProfile) (string, error)
```

- **Parâmetros:** `ctx context.Context`, `profile billing.BillingProfile`
- **Retornos:** `string`, `error`

EnsureCustomer creates, locates, or updates a customer in Asaas for profile
and returns the Asaas customer identifier.

```go
func (g *Gateway) Name() string
```

- **Retornos:** `string`

Name returns the canonical gateway identifier ("asaas").

```go
func (g *Gateway) RefundPayment(ctx context.Context, externalPaymentID string, amountCents int64, reason string) (string, error)
```

- **Parâmetros:** `ctx context.Context`, `externalPaymentID string`, `amountCents int64`, `reason string`
- **Retornos:** `string`, `error`

RefundPayment issues a full or partial refund for an Asaas payment.

```go
func (g *Gateway) UpdateSubscription(ctx context.Context, externalID string, req billing.GatewaySubUpdate) error
```

- **Parâmetros:** `ctx context.Context`, `externalID string`, `req billing.GatewaySubUpdate`
- **Retornos:** `error`

UpdateSubscription updates an existing Asaas subscription's metadata or description.

#### `type Option` (named)

```go
type Option func(*Gateway)
```

Option configures a [Gateway] instance.

**Construtores:**

```go
func WithClock(fn func() time.Time) Option
```

- **Parâmetros:** `fn func() time.Time`
- **Retornos:** `Option`

WithClock overrides the clock function used to compute due dates.

```go
func WithDefaultBillingType(billingType string) Option
```

- **Parâmetros:** `billingType string`
- **Retornos:** `Option`

WithDefaultBillingType sets the default Asaas billing type used when creating
charges or subscriptions (for example "PIX", "BOLETO", "CREDIT_CARD", or "UNDEFINED").

```go
func WithDefaultDueDays(days int) Option
```

- **Parâmetros:** `days int`
- **Retornos:** `Option`

WithDefaultDueDays sets the number of days from now used as the default due
date for one-time checkout charges.

#### `type TenantResolver` (named)

```go
type TenantResolver func(*http.Request) (string, error)
```

TenantResolver extracts a tenant identifier from an incoming webhook HTTP request.

#### `type WebhookOption` (named)

```go
type WebhookOption func(*webhookConfig)
```

WebhookOption configures [WebhookHandler].

**Construtores:**

```go
func WithMaxBodyBytes(n int64) WebhookOption
```

- **Parâmetros:** `n int64`
- **Retornos:** `WebhookOption`

WithMaxBodyBytes overrides the maximum webhook request body size in bytes.

```go
func WithTenantResolver(fn TenantResolver) WebhookOption
```

- **Parâmetros:** `fn TenantResolver`
- **Retornos:** `WebhookOption`

WithTenantResolver configures the fail-closed tenant resolver used to bind
each webhook request to a tenant context.

```go
func WithWebhookToken(token string) WebhookOption
```

- **Parâmetros:** `token string`
- **Retornos:** `WebhookOption`

WithWebhookToken configures the static token validated in constant time
against the Asaas "asaas-access-token" HTTP header.

