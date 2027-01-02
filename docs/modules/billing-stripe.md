# Gateway Stripe (`modules/billing/gateway/stripe`)

O módulo `github.com/promovaweb/go-sdk/modules/billing/gateway/stripe` (pacote `stripebilling`) conecta o motor financeiro `modules/billing` à API do Stripe por meio do conector oficial `connectors/stripe`, sem dependências externas.

## Visão Geral e Casos de Uso

Escolha `modules/billing/gateway/stripe` quando sua aplicação precisar cobrar clientes globalmente com:

- **Checkout hospedado**: sessões em modo `payment` (padrão) ou `subscription`.
- **Customer Portal**: geração de URL para autoatendimento de faturas e cartões.
- **Assinaturas recorrentes**: mapeamento automático de `BillingInterval` (`week`, `month`, `quarter`, `semiannual`, `year`), trials e cupons.
- **Webhooks com verificação HMAC-SHA256**: proteção anti-replay configurável via `WithTolerance`.

## Instalação e Dependências

```bash
go get github.com/promovaweb/go-sdk/modules/billing/gateway/stripe
```

- **Import path:** `github.com/promovaweb/go-sdk/modules/billing/gateway/stripe`
- **Go:** `1.27+`
- **Dependências internas:** `modules/billing` e `connectors/stripe`

## Arquitetura e Segurança

- **Redação de credenciais**: chaves `sk_...`, `rk_...` e `whsec_...` são mascaradas com `[REDACTED]` em qualquer erro retornado pelo gateway.
- **Validação de webhook anti-replay**: a assinatura HMAC-SHA256 do cabeçalho `Stripe-Signature` é verificada em tempo constante via `stripe.VerifyWebhookSignature` com tolerância padrão de `5m`, retornando HTTP `401` para assinaturas inválidas ou expiradas.
- **Multi-tenant fail-closed**: requisições sem tenant válido resolvido retornam HTTP `403` antes de ler o corpo da requisição.
- **Valores em `int64` centavos**: estornos e cobranças operam diretamente em centavos inteiros.

## Exemplos Completos de Código

### 1. Inicialização do gateway e criação de Checkout Session

```go
package main

import (
	"context"
	"log"

	"github.com/promovaweb/go-sdk/connectors/stripe"
	"github.com/promovaweb/go-sdk/modules/billing"
	stripebilling "github.com/promovaweb/go-sdk/modules/billing/gateway/stripe"
)

func createCheckout(ctx context.Context, client *stripe.Client, req billing.CheckoutRequest) {
	gw := stripebilling.New(client, stripebilling.WithReturnURL("https://app.exemplo.com/billing"))
	res, err := gw.CreateCheckout(ctx, req)
	if err != nil {
		log.Fatal(err)
	}
	log.Println(res.PaymentURL)
}
```

### 2. Registro do `WebhookHandler` HTTP

```go
handler := stripebilling.WebhookHandler(billingSvc, webhookSecret)
mux.Handle("/webhooks/stripe", handler)
```

## Mapeamento de Eventos de Webhook

- **`invoice.paid`**: chama `MarkInvoicePaid` (idempotente).
- **`checkout.session.completed`**: chama `MarkInvoicePaid` (idempotente).
- **`invoice.payment_failed`**: chama `MarkInvoiceFailed` (`past_due`).
- **`charge.refunded`**: chama `RefundInvoice`.
- **`customer.subscription.deleted`**: chama `CancelSubscription`.

## Persistência SQL, Migrations e Laravel

Este módulo não possui tabelas próprias: toda persistência ocorre via `billing.Service` (`BillingProfile.GatewayCustomerIDs["stripe"]`, faturas e assinaturas).

```bash
gosdk migrations export --modules billing --format laravel
```

## Referência Completa da API

- **Operações do gateway:**
  - `EnsureCustomer`: reutiliza o ID salvo ou cria/atualiza o cliente por e-mail.
  - `CreateCheckout`: cria Stripe Checkout Session (`payment` ou `subscription`).
  - `CreatePortalURL`: cria sessão do Customer Portal usando `WithReturnURL`.
  - `CreateSubscription`, `UpdateSubscription`, `CancelSubscription`.
  - `RefundPayment`: estorno total ou parcial em `int64` centavos (`pi_...` ou `ch_...`).
  - `WebhookHandler`: handler HTTP idempotente com validação `Stripe-Signature`.
- **Opções:**
  - `WithReturnURL(url)`: define URL de retorno padrão do Customer Portal.
  - `WithTolerance(d)`: ajusta a janela anti-replay do webhook (padrão `5m`).

## Testes Offline

```bash
cd modules/billing/gateway/stripe && GOWORK=off go vet ./... && GOWORK=off go test -race -v ./...
```

## Links Úteis

- [Módulo principal `billing`](./billing.md)
- [Código-fonte](../../modules/billing/gateway/stripe/)
