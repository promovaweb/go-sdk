# Stripe SDK para Go

Cliente HTTP em biblioteca padrão pura do Go para a Stripe REST API v1, com
verificação HMAC-SHA256 de webhooks (`Stripe-Signature`), suporte a
`Idempotency-Key` via `context.Context` e todos os valores monetários em
`int64` centavos.

> Este connector faz parte do **[Promovaweb Go SDK](https://github.com/promovaweb/go-sdk)**.

## Recursos

- **Zero dependências externas**: 100% biblioteca padrão do Go no `go.mod`.
- **Valores monetários exatos**: todos os valores em `int64` centavos (nunca `float64`).
- **Formulários da API v1**: envio em `application/x-www-form-urlencoded` e decodificação JSON.
- **Idempotência**: suporte ao header `Idempotency-Key` via `stripe.WithIdempotencyKey(ctx, key)`.
- **Segurança em erros**: `*stripe.APIError` com redação automática de chaves (`sk_live_`/`sk_test_`).
- **Webhooks HMAC-SHA256**: `ComputeSignature` e `VerifyWebhookSignature` com comparação em tempo constante (`hmac.Equal`) e janela anti-replay padrão de 5 minutos.
- **Recursos cobertos**: Customers, Products, Prices, Checkout Sessions, Billing Portal, Subscriptions, Invoices, PaymentIntents, Refunds e Coupons.

<!-- apoio:inicio -->
<!-- markdownlint-capture -->
<!-- markdownlint-disable MD013 MD033 -->

## Apoio

Este projeto é aberto e gratuito. Obrigado às empresas que apoiam o trabalho da Promovaweb e ajudam a manter este repositório.

<table>
  <tr>
    <td width="50%" align="center" valign="top">
      <a href="https://cart.staycloud.com/aff?aff=343&amp;to=vps-cloud&amp;utm_source=afiliado&amp;utm_campaign=promovaweb&amp;utm_medium=readme&amp;utm_content=go-sdk" rel="sponsored noopener"><img src="https://media.promovaweb.com/apoiadores/staycloud.png" alt="StayCloud: feche o notebook, seus agentes continuam no servidor. VPS em São Paulo, com acesso root e NVMe."></a><br><br>
      <a href="https://cart.staycloud.com/aff?aff=343&amp;to=vps-cloud&amp;utm_source=afiliado&amp;utm_campaign=promovaweb&amp;utm_medium=readme&amp;utm_content=go-sdk" rel="sponsored noopener"><strong>StayCloud</strong></a><br>
      VPS no Brasil para aplicações e agentes de código.<br>
      <sub>Link de afiliado: a Promovaweb recebe comissão pelas contratações.</sub>
    </td>
    <td width="50%" align="center" valign="top">
      <a href="https://orkesio.com/?utm_source=github&amp;utm_medium=readme&amp;utm_campaign=promovaweb&amp;utm_content=go-sdk"><img src="https://media.promovaweb.com/apoiadores/orkesio.png" alt="Orkesio: uma chamada de API, mensagem entregue no WhatsApp. API de WhatsApp com suporte humano."></a><br><br>
      <a href="https://orkesio.com/?utm_source=github&amp;utm_medium=readme&amp;utm_campaign=promovaweb&amp;utm_content=go-sdk"><strong>Orkesio</strong></a><br>
      API para integrar o seu sistema ao WhatsApp.
    </td>
  </tr>
</table>

<!-- markdownlint-restore -->
<!-- apoio:fim -->

## Instalação

Requer Go 1.27 ou mais novo:

```bash
go get github.com/promovaweb/go-sdk/connectors/stripe
```

## Uso rápido

```go
package main

import (
	"context"
	"fmt"
	"log"
	"os"

	"github.com/promovaweb/go-sdk/connectors/stripe"
)

func main() {
	client, err := stripe.New(stripe.Config{
		APIKey:     os.Getenv("STRIPE_API_KEY"),
		APIVersion: "2024-06-20",
	})
	if err != nil {
		log.Fatal(err)
	}

	ctx := stripe.WithIdempotencyKey(context.Background(), "cliente-maria-001")
	customer, err := client.CreateCustomer(ctx, stripe.CreateCustomerParams{
		Email: "maria@example.com",
		Name:  "Maria Silva",
	})
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println(customer.ID, customer.Email)
}
```

## Checkout Session e Billing Portal

```go
session, err := client.CreateCheckoutSession(ctx, stripe.CreateCheckoutSessionParams{
	Mode:            "subscription",
	Customer:        customer.ID,
	LineItems:       []stripe.CheckoutLineItem{{Price: "price_123", Quantity: 1}},
	SuccessURL:      "https://app.example.com/sucesso",
	CancelURL:       "https://app.example.com/cancelar",
	TrialPeriodDays: 14,
})
```

```go
portal, err := client.CreatePortalSession(ctx, stripe.CreatePortalSessionParams{
	Customer:  customer.ID,
	ReturnURL: "https://app.example.com/conta",
})
```

## Verificação de Webhooks

```go
event, err := stripe.VerifyWebhookSignature(
	payload,
	r.Header.Get("Stripe-Signature"),
	os.Getenv("STRIPE_WEBHOOK_SECRET"),
	0, // padrão: 5 minutos
	time.Now(),
)
if err != nil {
	// ErrInvalidSignature ou ErrTimestampExpired
	http.Error(w, "assinatura inválida", http.StatusBadRequest)
	return
}
fmt.Println(event.ID, event.Type)
```

## Testes

Todos os testes rodam 100% offline com `net/http/httptest`:

```bash
GOWORK=off go vet ./...
GOWORK=off go test -race -v ./...
```

## Licença

Licença MIT. Veja [LICENSE](../../LICENSE).

