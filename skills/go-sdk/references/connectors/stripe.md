# Connector Stripe (`connectors/stripe`)

O connector Stripe integra a Stripe REST API v1 em Go usando apenas a
biblioteca padrão (zero dependências externas no `go.mod`). Todos os valores
monetários são representados em `int64` centavos.

## Instalação

```bash
go get github.com/promovaweb/go-sdk/connectors/stripe
```

## Cliente HTTP

Configure o cliente com `stripe.New(stripe.Config{...})`. O envio usa
`application/x-www-form-urlencoded` (padrão Stripe v1), aceita `APIVersion`
(`Stripe-Version`), `Timeout` padrão de 30s e `WithIdempotencyKey(ctx, key)`
para enviar o header `Idempotency-Key`.

Erros HTTP retornam `*stripe.APIError` com redação automática de chaves de API
(`sk_live_`/`sk_test_`) em `Error()`.

```go
client, err := stripe.New(stripe.Config{
	APIKey: os.Getenv("STRIPE_API_KEY"),
})
if err != nil {
	return err
}

ctx := stripe.WithIdempotencyKey(context.Background(), "pedido-001")
pi, err := client.CreatePaymentIntent(ctx, stripe.CreatePaymentIntentParams{
	Amount:   4990, // R$ 49,90 em centavos
	Currency: "brl",
	Customer: "cus_123",
})
```

## Recursos suportados

- **Customers**: `CreateCustomer`, `GetCustomer`, `UpdateCustomer`, `ListCustomers`, `DeleteCustomer`.
- **Products e Prices**: `CreateProduct`, `GetProduct`, `ListProducts`, `CreatePrice`, `GetPrice`, `ListPrices`.
- **Checkout Sessions**: `CreateCheckoutSession`, `GetCheckoutSession`.
- **Billing Portal**: `CreatePortalSession`.
- **Subscriptions**: `CreateSubscription`, `GetSubscription`, `UpdateSubscription`, `CancelSubscription` (imediato ou `CancelAtPeriodEnd`), `ListSubscriptions`.
- **Invoices**: `GetInvoice`, `ListInvoices`, `PayInvoice`, `VoidInvoice`.
- **PaymentIntents e Refunds**: `CreatePaymentIntent`, `GetPaymentIntent`, `CreateRefund`, `GetRefund`, `ListRefunds`.
- **Coupons**: `CreateCoupon`, `GetCoupon`, `ListCoupons`.

## Webhooks (`Stripe-Signature`)

Use `VerifyWebhookSignature` para validar `t=` e todos os `v1=` em tempo
constante com `hmac.Equal` e janela anti-replay padrão de 5 minutos:

```go
evt, err := stripe.VerifyWebhookSignature(payload, sigHeader, secret, 0, time.Now())
```

Erros sentinelas: `stripe.ErrInvalidSignature` e `stripe.ErrTimestampExpired`.

## Verificação

Execute em `connectors/stripe`:

```bash
GOWORK=off go vet ./... && GOWORK=off go test -race -v ./...
```
