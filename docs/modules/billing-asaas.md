# Gateway Asaas (`modules/billing/gateway/asaas`)

O módulo `github.com/promovaweb/go-sdk/modules/billing/gateway/asaas` (pacote `asaasbilling`) conecta o motor financeiro `modules/billing` à API do Asaas por meio do conector oficial `connectors/asaas`, sem dependências externas.

## Visão Geral e Casos de Uso

Escolha `modules/billing/gateway/asaas` quando sua aplicação precisar cobrar clientes no Brasil com:

- **PIX com QR Code e copia-e-cola**: `CreateCheckout` enriquece automaticamente o retorno com `PixPayload` e `PixQRCode`.
- **Boleto bancário**: retorna `BoletoLine` e `PaymentURL`.
- **Cartão de crédito e recorrência**: mapeia `BillingInterval` para os ciclos nativos do Asaas (`WEEKLY`, `MONTHLY`, `QUARTERLY`, `SEMIANNUALLY`, `YEARLY`).
- **Webhooks autenticados e idempotentes**: sincroniza confirmações, falhas, estornos e cancelamentos diretamente no `billing.Service`.

## Instalação e Dependências

```bash
go get github.com/promovaweb/go-sdk/modules/billing/gateway/asaas
```

- **Import path:** `github.com/promovaweb/go-sdk/modules/billing/gateway/asaas`
- **Go:** `1.27+`
- **Dependências internas:** `modules/billing` e `connectors/asaas`

## Arquitetura e Segurança

- **Redação de credenciais**: prefixos de chave de API do Asaas (`$aact_prod_...` e `$aact_hmlg_...`) são mascarados com `[REDACTED]` em qualquer erro retornado pelo gateway.
- **Validação de webhook em tempo constante**: a comparação do cabeçalho `asaas-access-token` usa hash SHA-256 com `subtle.ConstantTimeCompare`, retornando HTTP `401` em caso de ausência ou divergência.
- **Multi-tenant fail-closed**: requisições sem tenant válido resolvido retornam HTTP `403` antes de ler o corpo da requisição.
- **Valores em `int64` centavos**: estornos e cobranças são convertidos de `int64` centavos para `asaas.Money` sem ponto flutuante intermediário.

## Exemplos Completos de Código

### 1. Inicialização do gateway e criação de checkout PIX

```go
package main

import (
	"context"
	"log"

	"github.com/promovaweb/go-sdk/connectors/asaas"
	"github.com/promovaweb/go-sdk/modules/billing"
	asaasbilling "github.com/promovaweb/go-sdk/modules/billing/gateway/asaas"
)

func createPixCheckout(ctx context.Context, client *asaas.Client, req billing.CheckoutRequest) {
	gw := asaasbilling.New(client)
	res, err := gw.CreateCheckout(ctx, req)
	if err != nil {
		log.Fatal(err)
	}
	log.Println(res.PaymentURL, res.PixPayload)
}
```

### 2. Registro do `WebhookHandler` HTTP

```go
handler := asaasbilling.WebhookHandler(billingSvc, webhookToken)
mux.Handle("/webhooks/asaas", handler)
```

## Mapeamento de Eventos de Webhook

- **`PAYMENT_CONFIRMED` / `PAYMENT_RECEIVED`**: chama `MarkInvoicePaid` (idempotente).
- **`PAYMENT_OVERDUE` / `PAYMENT_FAILED`**: chama `MarkInvoiceFailed` (`past_due`).
- **`PAYMENT_CREDIT_CARD_CAPTURE_REFUSED`**: chama `MarkInvoiceFailed` (`past_due`).
- **`PAYMENT_REFUNDED` / `PAYMENT_PARTIALLY_REFUNDED`**: chama `RefundInvoice`.
- **`SUBSCRIPTION_DELETED` / `SUBSCRIPTION_INACTIVATED`**: chama `CancelSubscription`.

## Persistência SQL, Migrations e Laravel

Este módulo não possui tabelas próprias: toda persistência ocorre via `billing.Service` (`BillingProfile.GatewayCustomerIDs["asaas"]`, faturas e assinaturas).

```bash
gosdk migrations export --modules billing --format laravel
```

## Referência Completa da API

- **Operações do gateway:**
  - `EnsureCustomer`: reutiliza o ID salvo ou cria/atualiza o cliente por `externalReference` ou CPF/CNPJ.
  - `CreateCheckout`: cria cobrança PIX, Boleto, Cartão ou `UNDEFINED`.
  - `CreateSubscription`, `UpdateSubscription`, `CancelSubscription`.
  - `RefundPayment`: estorno total ou parcial em `int64` centavos.
  - `WebhookHandler`: handler HTTP idempotente com validação SHA-256 em tempo constante.

## Testes Offline

```bash
cd modules/billing/gateway/asaas && GOWORK=off go vet ./... && GOWORK=off go test -race -v ./...
```

## Links Úteis

- [Módulo principal `billing`](./billing.md)
- [Código-fonte](../../modules/billing/gateway/asaas/)
