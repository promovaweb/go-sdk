# `modules/billing/gateway/asaas`: Gateway Asaas para `modules/billing`

[![Go Reference](https://pkg.go.dev/badge/github.com/promovaweb/go-sdk/modules/billing/gateway/asaas.svg)](https://pkg.go.dev/badge/github.com/promovaweb/go-sdk/modules/billing/gateway/asaas)

O módulo `modules/billing/gateway/asaas` (pacote `asaasbilling`) implementa o contrato `billing.Gateway` e um `http.Handler` de webhooks idempotentes sobre o conector oficial `connectors/asaas`.

Suporta PIX (com QR Code e copia e cola), Boleto (com linha digitável), Cartão de Crédito, cobranças avulsas, assinaturas recorrentes e reembolsos totais ou parciais, mantendo todos os valores monetários em `int64` centavos convertidos diretamente para `asaas.Money`.

---

## Instalação e Dependências

```bash
go get github.com/promovaweb/go-sdk/modules/billing/gateway/asaas
```

- **Módulo:** `github.com/promovaweb/go-sdk/modules/billing/gateway/asaas`
- **Versão mínima do Go:** `go 1.27`
- **Dependências:** `connectors/asaas`, `core/tenant` e `modules/billing` (zero dependências externas).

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

	"github.com/promovaweb/go-sdk/connectors/asaas"
	"github.com/promovaweb/go-sdk/modules/billing"
	asaasbilling "github.com/promovaweb/go-sdk/modules/billing/gateway/asaas"
)

func main() {
	client, err := asaas.NewClient(
		asaas.WithAuth(asaas.APIKeyAuth(asaas.NewSecret(os.Getenv("ASAAS_API_KEY")))),
	)
	if err != nil {
		log.Fatal(err)
	}

	gw, err := asaasbilling.New(
		client,
		asaasbilling.WithDefaultBillingType("PIX"),
	)
	if err != nil {
		log.Fatal(err)
	}

	svc := billing.NewService(billing.NewMemoryStore())
	svc.RegisterGateway(gw)

	mux := http.NewServeMux()
	mux.Handle("/webhooks/asaas", asaasbilling.WebhookHandler(
		svc,
		asaasbilling.WithWebhookToken(os.Getenv("ASAAS_WEBHOOK_TOKEN")),
		asaasbilling.WithTenantResolver(func(r *http.Request) (string, error) {
			return r.Header.Get("X-Tenant-ID"), nil
		}),
	))

	log.Fatal(http.ListenAndServe(":8080", mux))
}
```

---

## Referência da API

### `Gateway`

- `New(client *asaas.Client, opts ...Option) (*Gateway, error)`: cria o gateway Asaas.
- `WithDefaultBillingType(string)`: define a forma de pagamento padrão (`PIX`, `BOLETO`, `CREDIT_CARD`, `UNDEFINED`).
- `WithDefaultDueDays(int)`: define os dias padrão até o vencimento de cobranças avulsas.
- `WithClock(func() time.Time)`: injeta relógio customizado para testes.
- Métodos de `billing.Gateway`: `Name`, `EnsureCustomer`, `CreateCheckout`, `CreateSubscription`, `UpdateSubscription`, `CancelSubscription` e `RefundPayment`.

### `WebhookHandler`

- `WebhookHandler(svc *billing.Service, opts ...WebhookOption) http.Handler`: processa eventos do Asaas em modo fail-closed multi-tenant.
- `WithWebhookToken(token string)`: valida o cabeçalho `asaas-access-token` em tempo constante (`crypto/subtle`).
- `WithTenantResolver(TenantResolver)`: resolve o tenant por requisição (retorna HTTP `403` quando ausente ou inválido).
- Eventos tratados: `PAYMENT_CONFIRMED`, `PAYMENT_RECEIVED`, `PAYMENT_OVERDUE`, `PAYMENT_FAILED`, `PAYMENT_CREDIT_CARD_CAPTURE_REFUSED`, `PAYMENT_REFUNDED`, `PAYMENT_PARTIALLY_REFUNDED`, `SUBSCRIPTION_DELETED` e `SUBSCRIPTION_INACTIVATED`.

---

## Licença

MIT. Consulte o arquivo `LICENSE` na raiz do repositório.

