# `modules/billing/gateway/stripe`: Gateway Stripe para `modules/billing`

[![Go Reference](https://pkg.go.dev/badge/github.com/promovaweb/go-sdk/modules/billing/gateway/stripe.svg)](https://pkg.go.dev/badge/github.com/promovaweb/go-sdk/modules/billing/gateway/stripe)

O módulo `modules/billing/gateway/stripe` (pacote `stripebilling`) implementa o contrato `billing.Gateway`, o Stripe Customer Portal (`CreatePortalURL`) e um `http.Handler` de webhooks idempotentes sobre o conector oficial `connectors/stripe`.

Suporta Checkout Sessions (modos `payment` e `subscription`), Customer Portal, assinaturas recorrentes com período de trial e cupons, estornos totais ou parciais e validação criptográfica de webhooks via `Stripe-Signature`, mantendo todos os valores monetários em `int64` centavos.

---

## Instalação e Dependências

```bash
go get github.com/promovaweb/go-sdk/modules/billing/gateway/stripe
```

- **Módulo:** `github.com/promovaweb/go-sdk/modules/billing/gateway/stripe`
- **Versão mínima do Go:** `go 1.27`
- **Dependências:** `connectors/stripe`, `core/tenant` e `modules/billing` (zero dependências externas).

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

## Exemplo Completo

```go
package main

import (
	"log"
	"net/http"
	"os"
	"time"

	"github.com/promovaweb/go-sdk/connectors/stripe"
	"github.com/promovaweb/go-sdk/modules/billing"
	stripebilling "github.com/promovaweb/go-sdk/modules/billing/gateway/stripe"
)

func main() {
	client, err := stripe.New(stripe.Config{
		APIKey: os.Getenv("STRIPE_SECRET_KEY"),
	})
	if err != nil {
		log.Fatal(err)
	}

	gw, err := stripebilling.New(
		client,
		stripebilling.WithSuccessURL("https://app.exemplo.com/billing/sucesso"),
		stripebilling.WithCancelURL("https://app.exemplo.com/billing/cancelado"),
		stripebilling.WithReturnURL("https://app.exemplo.com/billing"),
	)
	if err != nil {
		log.Fatal(err)
	}

	svc := billing.NewService(billing.NewMemoryStore())
	svc.RegisterGateway(gw)

	mux := http.NewServeMux()
	mux.Handle("/webhooks/stripe", stripebilling.WebhookHandler(
		svc,
		stripebilling.WithWebhookSecret(os.Getenv("STRIPE_WEBHOOK_SECRET")),
		stripebilling.WithTolerance(5*time.Minute),
		stripebilling.WithTenantResolver(func(r *http.Request) (string, error) {
			return r.Header.Get("X-Tenant-ID"), nil
		}),
	))

	log.Fatal(http.ListenAndServe(":8080", mux))
}
```

---

## Referência da API

### `Gateway`

- `New(client *stripe.Client, opts ...Option) (*Gateway, error)`: cria o gateway Stripe.
- `WithSuccessURL(string)`: URL padrão de sucesso para Checkout Sessions.
- `WithCancelURL(string)`: URL padrão de cancelamento para Checkout Sessions.
- `WithReturnURL(string)`: URL padrão de retorno para o Customer Portal.
- `CreatePortalURL(ctx, customerID, returnURL string) (string, error)`: gera a URL do Stripe Customer Portal.
- Métodos de `billing.Gateway`: `Name`, `EnsureCustomer`, `CreateCheckout`, `CreateSubscription`, `UpdateSubscription`, `CancelSubscription` e `RefundPayment`.

### `WebhookHandler`

- `WebhookHandler(svc *billing.Service, opts ...WebhookOption) http.Handler`: processa eventos do Stripe em modo fail-closed multi-tenant.
- `WithWebhookSecret(secret string)`: valida o cabeçalho `Stripe-Signature` via `stripe.VerifyWebhookSignature`.
- `WithTolerance(time.Duration)`: define a janela anti-replay (padrão `5m`).
- `WithClock(func() time.Time)`: injeta relógio customizado para testes determinísticos.
- `WithTenantResolver(TenantResolver)`: resolve o tenant por requisição (retorna HTTP `403` quando ausente ou inválido).

---

## Licença

MIT. Consulte o arquivo `LICENSE` na raiz do repositório.

