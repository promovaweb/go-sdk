# `modules/billing/gateway/stripe`: Gateway Stripe para `modules/billing`

[![Go Reference](https://pkg.go.dev/badge/github.com/promovaweb/go-sdk/modules/billing/gateway/stripe.svg)](https://pkg.go.dev/badge/github.com/promovaweb/go-sdk/modules/billing/gateway/stripe)

O modulo `modules/billing/gateway/stripe` (pacote `stripebilling`) implementa o contrato
`billing.Gateway`, o **Stripe Customer Portal** (`CreatePortalURL`) e um `http.Handler` de webhooks
idempotentes sobre o conector oficial `connectors/stripe`.

Suporta **Checkout Sessions** (modos `payment` e `subscription`), Customer Portal, assinaturas
recorrentes com periodo de trial e cupons, estornos totais ou parciais e validacao criptografica de
webhooks via `Stripe-Signature`, mantendo todos os valores monetarios em `int64` centavos.

## Instalacao e Dependencias

```bash
go get github.com/promovaweb/go-sdk/modules/billing/gateway/stripe
```

- **Modulo**: `github.com/promovaweb/go-sdk/modules/billing/gateway/stripe`
- **Versao minima do Go**: `go 1.27`
- **Dependencias**: `connectors/stripe`, `core/tenant` e `modules/billing` (zero dependencias externas).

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

## Visao Geral de Seguranca

- **Assinatura criptografica obrigatoria**: `WithWebhookSecret` valida `Stripe-Signature` via `stripe.VerifyWebhookSignature`.
- **Protecao anti-replay**: `WithTolerance` define a janela maxima aceita para o timestamp do evento (padrao `5m`).
- **Multi-tenant fail-closed**: requisicoes sem tenant resolvido por `WithTenantResolver` retornam HTTP `403`.
- **Idempotencia**: entregas repetidas do Stripe nao duplicam efeitos colaterais no `billing.Service`.
- **Sem vazamento de segredos**: `STRIPE_SECRET_KEY` e `STRIPE_WEBHOOK_SECRET` nunca aparecem em logs ou respostas.

## Exemplo Completo com Gateway, Portal e Webhooks

```go
package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/promovaweb/go-sdk/connectors/stripe"
	"github.com/promovaweb/go-sdk/modules/billing"
	stripebilling "github.com/promovaweb/go-sdk/modules/billing/gateway/stripe"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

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

	srv := &http.Server{
		Addr:              ":8080",
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
	}

	go func() {
		<-ctx.Done()
		_ = srv.Shutdown(context.Background())
	}()

	log.Printf("Billing Stripe listening on %s", srv.Addr)
	if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatal(err)
	}
}
```

## Referencia Completa da API

### `Gateway`

- `New(client *stripe.Client, opts ...Option) (*Gateway, error)`: cria e valida o gateway Stripe.
- `WithSuccessURL(string)`: URL padrao de sucesso para Checkout Sessions.
- `WithCancelURL(string)`: URL padrao de cancelamento para Checkout Sessions.
- `WithReturnURL(string)`: URL padrao de retorno para o Customer Portal.
- `CreatePortalURL(ctx, customerID, returnURL string) (string, error)`: gera sessao do Customer Portal.
- `Name() string`: retorna `"stripe"`.
- `EnsureCustomer(ctx, customer) (string, error)`: localiza ou cria o cliente no Stripe.
- `CreateCheckout(ctx, req) (*billing.CheckoutResult, error)`: cria Checkout Session (`payment` ou `subscription`).
- `CreateSubscription(ctx, req) (*billing.SubscriptionResult, error)`: cria assinatura com suporte a trial e cupons.
- `UpdateSubscription(ctx, req) error`: atualiza itens, plano ou metadados da assinatura.
- `CancelSubscription(ctx, id string) error`: cancela a assinatura no Stripe.
- `RefundPayment(ctx, req) error`: executa estorno total ou parcial em centavos.

### `WebhookHandler`

- `WebhookHandler(svc *billing.Service, opts ...WebhookOption) http.Handler`: handler HTTP idempotente.
- `WithWebhookSecret(secret string)`: valida `Stripe-Signature` via `stripe.VerifyWebhookSignature`.
- `WithTolerance(time.Duration)`: janela anti-replay para o timestamp da assinatura (padrao `5m`).
- `WithClock(func() time.Time)`: relogio customizado para testes deterministicos.
- `WithTenantResolver(TenantResolver)`: resolve o tenant por requisicao (HTTP `403` se ausente/invalido).

## Testes Offline

```bash
cd modules/billing/gateway/stripe
go vet ./...
go test -race -count=1 ./...
```

## Licenca

MIT. Consulte o arquivo `LICENSE` na raiz do repositorio.
