# Referência Completa de API — `github.com/promovaweb/go-sdk/modules/billing/gateway/stripe`

> Gerado automaticamente via AST por `gosdk apidoc --write`. Não edite manualmente.

- Voltar para o guia do módulo: [README.md](./README.md)
- Resumo: 1 pacote(s), 4 tipo(s), 11 função(ões), 8 método(s), 2 constante(s), 2 variável(is)

## Pacote `stripebilling`

```go
import "github.com/promovaweb/go-sdk/modules/billing/gateway/stripe"
```

Package stripebilling implementa o contrato [billing.Gateway], o suporte ao
Stripe Customer Portal e o handler HTTP de webhooks do módulo modules/billing
sobre o conector oficial connectors/stripe.

Todos os valores monetários são manipulados exclusivamente em int64 centavos,
sem uso de ponto flutuante.

### Constantes

- `DefaultMaxWebhookBodyBytes` (`int64`) = `1 << 20`: DefaultMaxWebhookBodyBytes define o limite padrão de 1 MiB para payloads de webhook.
- `StripeSignatureHeader` = `"Stripe-Signature"`: StripeSignatureHeader é o nome do cabeçalho de assinatura HMAC do Stripe.

### Variáveis e Erros

- `ErrInvalidInput`: ErrInvalidInput é retornado quando uma operação recebe parâmetros inválidos.
- `ErrNilClient`: ErrNilClient é retornado quando New recebe um *stripe.Client nulo.

### Funções

```go
func WebhookHandler(svc *billing.Service, opts ...WebhookOption) http.Handler
```

- **Parâmetros:** `svc *billing.Service`, `opts ...WebhookOption`
- **Retornos:** `http.Handler`

WebhookHandler retorna um [http.Handler] que processa eventos de webhook do Stripe
de forma idempotente contra svc em modo fail-closed multi-tenant.

### Tipos

#### `type Gateway` (struct)

```go
type Gateway struct {
	client     *stripe.Client
	successURL string
	cancelURL  string
	returnURL  string
	now        func() time.Time
}
```

Gateway implementa [billing.Gateway] sobre [*stripe.Client].

**Construtores:**

```go
func New(client *stripe.Client, opts ...Option) (*Gateway, error)
```

- **Parâmetros:** `client *stripe.Client`, `opts ...Option`
- **Retornos:** `*Gateway`, `error`

New cria uma nova instância de [Gateway] utilizando client e opções.

**Métodos:**

```go
func (g *Gateway) CancelSubscription(ctx context.Context, externalID string, atPeriodEnd bool) error
```

- **Parâmetros:** `ctx context.Context`, `externalID string`, `atPeriodEnd bool`
- **Retornos:** `error`

CancelSubscription cancela uma assinatura imediatamente ou ao fim do período atual.

```go
func (g *Gateway) CreateCheckout(ctx context.Context, req billing.CheckoutRequest) (billing.CheckoutResult, error)
```

- **Parâmetros:** `ctx context.Context`, `req billing.CheckoutRequest`
- **Retornos:** `billing.CheckoutResult`, `error`

CreateCheckout cria uma Stripe Checkout Session em modo "payment" ou "subscription".

```go
func (g *Gateway) CreatePortalURL(ctx context.Context, customerID, returnURL string) (string, error)
```

- **Parâmetros:** `ctx context.Context`, `customerID string`, `returnURL string`
- **Retornos:** `string`, `error`

CreatePortalURL cria uma sessão do Stripe Customer Portal e retorna sua URL.

```go
func (g *Gateway) CreateSubscription(ctx context.Context, req billing.GatewaySubRequest) (billing.GatewaySubResult, error)
```

- **Parâmetros:** `ctx context.Context`, `req billing.GatewaySubRequest`
- **Retornos:** `billing.GatewaySubResult`, `error`

CreateSubscription cria uma assinatura recorrente no Stripe.

```go
func (g *Gateway) EnsureCustomer(ctx context.Context, profile billing.BillingProfile) (string, error)
```

- **Parâmetros:** `ctx context.Context`, `profile billing.BillingProfile`
- **Retornos:** `string`, `error`

EnsureCustomer cria, localiza ou atualiza um cliente no Stripe a partir de profile.

```go
func (g *Gateway) Name() string
```

- **Retornos:** `string`

Name retorna o identificador canônico do gateway ("stripe").

```go
func (g *Gateway) RefundPayment(ctx context.Context, externalPaymentID string, amountCents int64, reason string) (string, error)
```

- **Parâmetros:** `ctx context.Context`, `externalPaymentID string`, `amountCents int64`, `reason string`
- **Retornos:** `string`, `error`

RefundPayment executa estorno total ou parcial de um pagamento no Stripe.

```go
func (g *Gateway) UpdateSubscription(ctx context.Context, externalID string, req billing.GatewaySubUpdate) error
```

- **Parâmetros:** `ctx context.Context`, `externalID string`, `req billing.GatewaySubUpdate`
- **Retornos:** `error`

UpdateSubscription atualiza metadados ou itens de uma assinatura existente no Stripe.

#### `type Option` (named)

```go
type Option func(*Gateway)
```

Option configura uma instância de [Gateway].

**Construtores:**

```go
func WithCancelURL(url string) Option
```

- **Parâmetros:** `url string`
- **Retornos:** `Option`

WithCancelURL define a URL padrão de cancelamento usada em Checkout Sessions.

```go
func WithGatewayClock(fn func() time.Time) Option
```

- **Parâmetros:** `fn func() time.Time`
- **Retornos:** `Option`

WithGatewayClock sobrescreve o relógio usado para cálculos de trial em testes.

```go
func WithReturnURL(url string) Option
```

- **Parâmetros:** `url string`
- **Retornos:** `Option`

WithReturnURL define a URL padrão de retorno usada no Customer Portal.

```go
func WithSuccessURL(url string) Option
```

- **Parâmetros:** `url string`
- **Retornos:** `Option`

WithSuccessURL define a URL padrão de sucesso usada em Checkout Sessions.

#### `type TenantResolver` (named)

```go
type TenantResolver func(*http.Request) (string, error)
```

TenantResolver extrai o identificador do tenant a partir de uma requisição HTTP de webhook.

#### `type WebhookOption` (named)

```go
type WebhookOption func(*webhookConfig)
```

WebhookOption configura [WebhookHandler].

**Construtores:**

```go
func WithClock(fn func() time.Time) WebhookOption
```

- **Parâmetros:** `fn func() time.Time`
- **Retornos:** `WebhookOption`

WithClock sobrescreve o relógio usado na validação anti-replay do webhook.

```go
func WithMaxBodyBytes(n int64) WebhookOption
```

- **Parâmetros:** `n int64`
- **Retornos:** `WebhookOption`

WithMaxBodyBytes sobrescreve o tamanho máximo aceito para o corpo do webhook em bytes.

```go
func WithTenantResolver(fn TenantResolver) WebhookOption
```

- **Parâmetros:** `fn TenantResolver`
- **Retornos:** `WebhookOption`

WithTenantResolver configura o resolvedor de tenant fail-closed para webhooks.

```go
func WithTolerance(d time.Duration) WebhookOption
```

- **Parâmetros:** `d time.Duration`
- **Retornos:** `WebhookOption`

WithTolerance define a janela anti-replay aplicada à validação de Stripe-Signature.

```go
func WithWebhookSecret(secret string) WebhookOption
```

- **Parâmetros:** `secret string`
- **Retornos:** `WebhookOption`

WithWebhookSecret configura o segredo usado para validar o cabeçalho Stripe-Signature
via [stripe.VerifyWebhookSignature].

