# Stripe SDK para Go

[![Go Reference](https://pkg.go.dev/badge/github.com/promovaweb/go-sdk/connectors/stripe.svg)](https://pkg.go.dev/github.com/promovaweb/go-sdk/connectors/stripe)
[![Licença MIT](https://img.shields.io/github/license/promovaweb/go-sdk)](../../LICENSE)

Cliente HTTP em biblioteca padrão pura do Go para a Stripe REST API v1, com
verificação HMAC-SHA256 de webhooks (`Stripe-Signature`), suporte a
`Idempotency-Key` via `context.Context`, redação automática de chaves em erros
e todos os valores monetários em `int64` centavos.

> Este connector faz parte do **[Promovaweb Go SDK](https://github.com/promovaweb/go-sdk)**.

Use este connector quando sua aplicação precisar de:

- Integração direta com a Stripe REST API v1 sem dependências externas.
- Clientes, produtos, preços, Checkout Sessions, Billing Portal, assinaturas,
  faturas, PaymentIntents, reembolsos e cupons.
- Idempotência nativa via `context.Context` em operações de escrita.
- Verificação segura de webhooks com janela anti-replay configurável.

---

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

## Instalação e Dependências

Requer Go 1.27 ou superior:

```bash
go get github.com/promovaweb/go-sdk/connectors/stripe
```

- **Módulo:** `github.com/promovaweb/go-sdk/connectors/stripe`
- **Dependências externas:** nenhuma (100% biblioteca padrão do Go).

---

## Conceitos, Arquitetura e Segurança

### Valores Monetários em Centavos

Todos os valores monetários são representados em `int64` centavos, evitando
erros de arredondamento de ponto flutuante.

### Idempotência e Redação de Segredos

Use `stripe.WithIdempotencyKey(ctx, key)` para enviar o header
`Idempotency-Key` em operações de escrita. Respostas não `2xx` retornam
`*stripe.APIError` com redação automática de chaves `sk_live_` / `sk_test_`.

### Webhooks HMAC-SHA256

`VerifyWebhookSignature` valida a assinatura `Stripe-Signature` em tempo
constante (`hmac.Equal`) com janela anti-replay padrão de 5 minutos,
retornando `ErrInvalidSignature` ou `ErrTimestampExpired` em caso de falha.

### Arquitetura do Pacote

```text
connectors/stripe/
  client.go     -> Client, Config, WithIdempotencyKey, APIError
  types.go      -> Customer, Product, Price, Subscription, Invoice, PaymentIntent
  resources.go  -> métodos REST v1 em application/x-www-form-urlencoded
  webhook.go    -> ComputeSignature e VerifyWebhookSignature
```

---

## Exemplos de Uso

### 1. Criar Cliente com Chave de Idempotência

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

### 2. Checkout Session e Billing Portal

```go
session, err := client.CreateCheckoutSession(ctx, stripe.CreateCheckoutSessionParams{
	Mode:            "subscription",
	Customer:        customer.ID,
	LineItems:       []stripe.CheckoutLineItem{{Price: "price_123", Quantity: 1}},
	SuccessURL:      "https://app.example.com/sucesso",
	CancelURL:       "https://app.example.com/cancelar",
	TrialPeriodDays: 14,
})
if err != nil {
	return err
}

portal, err := client.CreatePortalSession(ctx, stripe.CreatePortalSessionParams{
	Customer:  customer.ID,
	ReturnURL: "https://app.example.com/conta",
})
_, _ = session, portal
```

### 3. Verificação de Webhooks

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

---

## Referência da API

- **Cliente:** `New(Config)`, `WithIdempotencyKey(ctx, key)`, `*APIError`.
- **Recursos cobertos:** Customers, Products, Prices, Checkout Sessions,
  Billing Portal, Subscriptions, Invoices, PaymentIntents, Refunds e Coupons.
- **Webhooks:** `ComputeSignature`, `VerifyWebhookSignature`,
  `ErrInvalidSignature`, `ErrTimestampExpired`.

---

## Testes Offline

Todos os testes rodam 100% offline com `net/http/httptest`:

```bash
cd connectors/stripe && GOWORK=off go vet ./... && GOWORK=off go test -race -v ./...
```

---

## Licença

MIT License. Consulte o arquivo [LICENSE](../../LICENSE) para mais detalhes.
