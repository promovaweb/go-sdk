# Stripe MCP (`github.com/promovaweb/go-sdk/connectors/stripe/mcp`)

Servidor MCP isolado do conector Stripe, construído sobre `github.com/promovaweb/go-sdk/runtime/mcp` para consultar clientes, produtos, preços, assinaturas, faturas, estornos, cupons, sessões de checkout e intenções de pagamento do Stripe diretamente no seu assistente de IA.

## Segurança por padrão (fail-closed)

- **Somente leitura por padrão**: ferramentas de escrita e mutação ficam desligadas por padrão e só são registradas quando `stripemcp.WithEnableWriteTools(true)` é informado explicitamente.
- **Proteção de segredos**: erros HTTP da API (`*stripe.APIError`) são traduzidos de forma segura e nunca vazam `STRIPE_API_KEY` (`sk_live_` / `sk_test_`).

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
go get github.com/promovaweb/go-sdk/connectors/stripe/mcp
```

## Uso básico

```go
package main

import (
	"context"
	"log"
	"os"

	"github.com/promovaweb/go-sdk/connectors/stripe"
	stripemcp "github.com/promovaweb/go-sdk/connectors/stripe/mcp"
)

func main() {
	client, err := stripe.New(stripe.Config{
		APIKey: os.Getenv("STRIPE_API_KEY"),
	})
	if err != nil {
		log.Fatal(err)
	}

	// Perfil padrão somente leitura (fail-closed).
	// Para habilitar escrita, passe stripemcp.WithEnableWriteTools(true).
	srv, err := stripemcp.NewServer(client)
	if err != nil {
		log.Fatal(err)
	}

	if err := srv.RunStdio(context.Background()); err != nil {
		log.Fatal(err)
	}
}
```

## Ferramentas disponíveis

### Leitura (sempre habilitadas)

| Ferramenta | Descrição |
| --- | --- |
| `stripe_list_customers` | Lista clientes com filtro opcional por e-mail e paginação por cursor |
| `stripe_get_customer` | Obtém detalhes de um cliente por ID |
| `stripe_list_products` | Lista produtos com filtro opcional por status ativo |
| `stripe_get_product` | Obtém detalhes de um produto por ID |
| `stripe_list_prices` | Lista preços com filtros opcionais por produto e status ativo |
| `stripe_get_price` | Obtém detalhes de um preço por ID |
| `stripe_list_subscriptions` | Lista assinaturas com filtros por cliente e status |
| `stripe_get_subscription` | Obtém detalhes de uma assinatura por ID |
| `stripe_list_invoices` | Lista faturas com filtros por cliente, assinatura e status |
| `stripe_get_invoice` | Obtém detalhes de uma fatura por ID |
| `stripe_list_refunds` | Lista estornos com filtros por PaymentIntent e Charge |
| `stripe_get_refund` | Obtém detalhes de um estorno por ID |
| `stripe_list_coupons` | Lista cupons de desconto |
| `stripe_get_coupon` | Obtém detalhes de um cupom por ID |
| `stripe_get_checkout_session` | Obtém detalhes de uma Checkout Session por ID |
| `stripe_get_payment_intent` | Obtém detalhes de um PaymentIntent por ID |

### Escrita (somente com `WithEnableWriteTools(true)`)

| Ferramenta | Descrição |
| --- | --- |
| `stripe_create_customer` | Cria um novo cliente |
| `stripe_create_checkout_session` | Cria uma sessão do Stripe Checkout |
| `stripe_create_portal_session` | Cria uma sessão do Billing Portal |
| `stripe_cancel_subscription` | Cancela uma assinatura (imediato ou ao fim do período) |
| `stripe_create_refund` | Cria um estorno total ou parcial |
| `stripe_create_coupon` | Cria um cupom de desconto |

## Licença

Distribuído sob a licença MIT. Veja [LICENSE](../../../LICENSE).

