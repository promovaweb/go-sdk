# Eduzz MCP (`github.com/promovaweb/go-sdk/connectors/eduzz/mcp`)

Servidor MCP isolado do conector Eduzz, construído sobre `github.com/promovaweb/go-sdk/runtime/mcp` para consultar conta, vendas, clientes, assinaturas, faturas e produtos da Eduzz diretamente no seu assistente de IA.

## Segurança por padrão (fail-closed)

- **Somente leitura por padrão**: ferramentas de escrita e mutação ficam desligadas por padrão e só são registradas quando `eduzzmcp.WithEnableWriteTools(true)` é informado explicitamente.
- **Proteção de credenciais**: erros HTTP da API são traduzidos em mensagens seguras e nunca vazam tokens Bearer ou credenciais OAuth2.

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

```bash
go get github.com/promovaweb/go-sdk/connectors/eduzz/mcp
```

## Uso básico

```go
package main

import (
	"context"
	"log"

	eduzz "github.com/promovaweb/go-sdk/connectors/eduzz"
	eduzzmcp "github.com/promovaweb/go-sdk/connectors/eduzz/mcp"
)

func main() {
	client, err := eduzz.NewClientFromEnv()
	if err != nil {
		log.Fatal(err)
	}

	// Perfil padrão somente leitura (fail-closed).
	// Para habilitar escrita, passe eduzzmcp.WithEnableWriteTools(true).
	srv, err := eduzzmcp.NewServer(client)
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
| `eduzz_get_account` | Obtém o perfil do usuário autenticado |
| `eduzz_list_sales` | Lista vendas com filtros de data, status e paginação |
| `eduzz_get_sale` | Obtém detalhes completos de uma venda por ID |
| `eduzz_sales_summary` | Retorna totais monetários agregados de vendas |
| `eduzz_list_customers` | Lista clientes com filtros de período e paginação |
| `eduzz_get_customer_by_email` | Obtém detalhes de um cliente pelo e-mail |
| `eduzz_list_subscriptions` | Lista assinaturas com filtros de período e paginação |
| `eduzz_get_subscription` | Obtém detalhes de uma assinatura por ID |
| `eduzz_list_subscription_invoices` | Lista faturas de uma assinatura |
| `eduzz_list_products` | Lista produtos do catálogo MyEduzz |

### Escrita (somente com `WithEnableWriteTools(true)`)

| Ferramenta | Descrição |
| --- | --- |
| `eduzz_reactivate_subscription` | Reativa uma assinatura cancelada ou suspensa |
| `eduzz_change_recurring_date` | Altera o dia de cobrança recorrente de uma assinatura |
| `eduzz_send_card_change_email` | Envia e-mail para atualização de cartão do assinante |
| `eduzz_add_additional_charge` | Adiciona uma cobrança extra na próxima fatura |

## Licença

Distribuído sob a licença MIT. Veja [LICENSE](../../../LICENSE).

