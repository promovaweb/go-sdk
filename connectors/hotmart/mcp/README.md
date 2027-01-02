# Hotmart MCP (`github.com/promovaweb/go-sdk/connectors/hotmart/mcp`)

Servidor MCP (*Model Context Protocol*) oficial do **Promovaweb Go SDK** para integrar **Hotmart**
a assistentes de IA, agentes autonomos e clientes compativeis com MCP (Claude Desktop, Antigravity,
Cursor e plataformas HTTP). Construido sobre `runtime/mcp` e sobre o conector Go
[`github.com/promovaweb/go-sdk/connectors/hotmart`](https://github.com/promovaweb/go-sdk/tree/main/connectors/hotmart).

## Visao Geral e Seguranca

Este pacote segue a politica **fail-closed** do ecossistema Go SDK:

- **Somente leitura por padrao**: ao instanciar o servidor sem opcoes de escrita, apenas ferramentas
  de consulta (`read`) sao registradas. Ferramentas que alteram estado remoto permanecem desabilitadas.
- **Escrita opt-in explicita**: operacoes de criacao, atualizacao, envio ou exclusao exigem ativacao
  deliberada (ex.: `hotmartmcp.WithEnableWriteTools(true)` quando disponivel no pacote).
- **Redacao de segredos**: chaves de API, tokens Bearer, cookies e cabecalhos `Authorization` nunca
  sao devolvidos em payloads de resposta nem em mensagens de erro ao modelo de linguagem.
- **Superficie minima**: `total` de ferramentas mapeadas neste pacote: **40** (27 de leitura e 13 de escrita).
- **Validacao de argumentos**: entradas ausentes ou invalidas falham localmente antes de chamar a API remota.
- **Compativel com multi-tenant**: pode ser composto em servidores HTTP autenticados via `runtime/server`.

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

## Instalacao e Dependencias

Adicione o pacote MCP ao seu modulo Go (requer **Go 1.24+**):

```bash
go get github.com/promovaweb/go-sdk/connectors/hotmart/mcp
```

Principais dependencias diretas:

- `github.com/promovaweb/go-sdk/connectors/hotmart`: cliente tipado para comunicacao HTTP com a API do provedor.
- `github.com/promovaweb/go-sdk/runtime/mcp`: registro de modulos, permissoes e execucao de tools.
- `github.com/modelcontextprotocol/go-sdk/mcp`: protocolo MCP oficial (STDIO e HTTP Streamable).

## Opcoes de Configuracao

Opcoes exportadas pelo pacote `hotmartmcp`:

- `hotmartmcp.WithClock(now func()`: WithClock overrides the clock used for São Paulo date range defaults.
- `hotmartmcp.WithProduction()`: WithProduction explicitly allows registering and calling Hotmart production accounts. Without Wit...
- `hotmartmcp.WithCustomHosts()`: WithCustomHosts explicitly allows non-official HTTPS BaseURL and TokenURL hosts on registered acc...
- `hotmartmcp.WithMoney()`: WithMoney explicitly enables the isolated "money" tool group (refunds, billet generation, install...
- `hotmartmcp.WithSubscriptionCancel()`: WithSubscriptionCancel explicitly enables the isolated "subscription_cancel" tool group (single a...

## Catalogo Completo de Tools MCP

As ferramentas abaixo foram extraidas diretamente dos arquivos fonte de `connectors/hotmart/mcp/`.

### Perfil Padrao (Leitura — 27 tools)

- `hotmart` — Hotmart sales, commissions, subscriptions, products, coupons, payment links, Club, and events.
- `list_accounts` — List the Hotmart accounts configured for the authenticated user, including alias, label, and environme...
- `get_profile` — Retrieve the authenticated Hotmart user profile (name, ucode, locale, timezone) for the selected account.
- `sales_summary` — Calculate total sales count and exact monetary totals grouped by currency for a period (São Paulo time...
- `list_sales` — List sales history filtered by period (São Paulo timezone), product, status (such as REFUNDED, APPROVE...
- `get_sale_details` — Inspect detailed information for one Hotmart sale transaction, combining purchase status, masked parti...
- `list_commissions` — List sales commissions with exact totals grouped by currency for a period (São Paulo timezone), produc...
- `list_subscriptions` — List subscriptions filtered by status (ACTIVE, DELAYED, OVERDUE, CANCELLED_BY_CUSTOMER, CANCELLED_BY_S...
- `subscription_summary` — Summarize subscriptions with counts grouped by status (ACTIVE, DELAYED, OVERDUE, CANCELLED_*) across b...
- `get_subscription_purchases` — List all billing cycles and payment purchases for one subscriber_code.
- `list_products` — List Hotmart products owned by the account, optionally filtered by status or format.
- `list_coupons` — List discount coupons configured for a specific product_id, optionally filtered by coupon code.
- `list_club_users` — List students enrolled in a Hotmart Club subdomain with masked emails, access counts, and overall comp...
- `get_student_progress` — Inspect lesson-by-lesson completion progress for a student (user_id) in a Hotmart Club subdomain.
- `list_sale_users` — List participants (buyers, producers, affiliates) for Hotmart sales with masked emails, phones, and CP...
- `list_sale_price_details` — List price, fee, tax, and coupon breakdowns for Hotmart sales.
- `list_subscription_transactions` — List billing transactions associated with Hotmart subscriptions.
- `list_switch_plans` — List eligible destination plans that a subscriber can switch to for a product.
- `change_subscription_due_day` — Change the monthly billing due day (1 to 31) of an existing Hotmart subscription. Requires human confi...
- `switch_subscription_plan` — Switch a subscriber to a different eligible subscription plan using its offer_key. Requires human conf...
- `list_product_offers` — List offers configured for a Hotmart product identified by ucode.
- `list_product_plans` — List subscription plans configured for a Hotmart product identified by ucode.
- `list_payment_links` — List Hotmart payment links optionally filtered by product_id or status.
- `list_club_modules` — List modules in a Hotmart Club subdomain, optionally filtering extra modules.
- `list_club_pages` — List pages inside a Hotmart Club module using API v2 (default, requires product_id) or v1.
- `get_event_info` — Retrieve metadata, dates, lots, and ticket types for a Hotmart event_id.
- `list_event_participants` — List ticket holders for a Hotmart event_id with masked attendee and buyer emails.

### Escrita Opt-In (13 tools)

Ativadas apenas quando a opcao de escrita correspondente e habilitada explicitamente:

- `refund_sale` — Request a refund for a Hotmart sale transaction. Moves money and notifies the buyer by email. Isolated...
- `generate_billet` — Generate a new bank slip (boleto) for a Hotmart sale transaction, with an optional new due_date (YYYY-...
- `negotiate_installments` — Generate a billet or Pix payment to negotiate overdue subscription recurrences, with optional discount...
- `reactivate_subscription` — Reactivate a cancelled or delayed subscription with an explicit charge choice (true triggers immediate...
- `reactivate_subscriptions_batch` — Reactivate multiple subscriptions in batch with an explicit charge choice (true triggers immediate bil...
- `cancel_subscription` — Cancel a single Hotmart subscription and choose whether Hotmart sends a cancellation email to the subs...
- `cancel_subscriptions_batch` — Cancel multiple Hotmart subscriptions in batch and choose whether Hotmart emails each subscriber. Isol...
- `update_product_email_config` — Enable or block Hotmart transactional emails sent to buyers for a specific product_id. Requires human...
- `create_coupon` — Create a discount coupon for a non-subscription Hotmart product. Discount is a decimal fraction (for e...
- `delete_coupon` — Permanently delete a discount coupon by coupon_id. Requires delete permission and human confirmation.
- `create_payment_link` — Create a Hotmart checkout payment link with name, price, currency, and optional payment types. Require...
- `create_payment_link_offer` — Add a new offer to an existing payment link identified by payment_link_ucode. Requires human confirmat...
- `create_payment_link_plan` — Add a recurring subscription plan to an existing payment link identified by payment_link_ucode. Requir...

## Exemplos Completos em Go

### 1) Servidor MCP Standalone via STDIO

Ideal para uso local em **Claude Desktop**, **Antigravity CLI** ou **Cursor**:

```go
package main

import (
	"context"
	"log"
	"os"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/promovaweb/go-sdk/connectors/hotmart/mcp"
)

func main() {
	ctx := context.Background()
	_ = os.Getenv("API_KEY") // carregue suas credenciais via variaveis de ambiente

	// Instancie o cliente do conector Hotmart conforme o pacote de origem.
	// Em seguida, crie o servidor MCP com perfil padrao somente leitura.
	mod := hotmartmcp.Module(nil)
	srv := mcp.NewServer(&mcp.Implementation{
		Name:    "hotmart-mcp",
		Version: "1.0.0",
	}, nil)
	_ = mod
	if err := srv.Run(ctx, &mcp.StdioTransport{}); err != nil {
		log.Fatalf("erro ao executar servidor MCP STDIO: %v", err)
	}
}
```

### 2) Composicao num Super-MCP HTTP via `runtime/server`

Para expor multiplos conectores num unico endpoint HTTP com autenticacao e observabilidade:

```go
package main

import (
	"context"
	"log"
	"net/http"

	"github.com/promovaweb/go-sdk/connectors/hotmart/mcp"
	sdkmcp "github.com/promovaweb/go-sdk/runtime/mcp"
	"github.com/promovaweb/go-sdk/runtime/server"
)

func register(ctx context.Context, srv *sdkmcp.Server, client any) error {
	_ = ctx
	_ = srv
	_ = client
    mod := hotmartmcp.Module(client)
    _ = mod // compose com sdkmcp.New(sdkmcp.WithModule(mod))
	return nil
}

func main() {
	mux := http.NewServeMux()
	httpSrv := server.New(server.Config{Addr: ":8080"}, mux)
	log.Printf("Super-MCP pronto em %s", httpSrv.Addr)
}
```

### 3) Plugado num Agente de IA via `ai/agents` (`RegisterMCPServer`)

Conecte o servidor MCP diretamente ao runtime de agentes para descoberta automatica de ferramentas:

```go
package main

import (
	"context"
	"log"

	"github.com/promovaweb/go-sdk/ai/agents"
	"github.com/promovaweb/go-sdk/connectors/hotmart/mcp"
)

func main() {
	ctx := context.Background()
	agent := agents.New(agents.Config{
		Name: "assistente-hotmart",
	})
	mod := hotmartmcp.Module(nil)
	if err := agent.RegisterMCPServer(ctx, "hotmart", mod); err != nil {
		log.Fatalf("falha ao registrar MCP no agente: %v", err)
	}
	log.Println("Agente pronto com ferramentas MCP registradas")
}
```

## Tratamento de Erros e Redacao de Credenciais

Todas as falhas retornadas pela API de **Hotmart** passam por `translateReadError` antes de chegar ao cliente MCP:

- **Codigos estruturados**: erros sao convertidos para `sdkmcp.ToolError` com codigo padronizado
  (por exemplo, `invalid_input`, `unauthorized`, `forbidden`, `not_found`, `rate_limited` e `upstream_error`).
- **Sem vazamento de segredos**: valores de tokens, senhas, chaves privadas e cabecalhos `Authorization`
  sao removidos ou substituidos antes da serializacao JSON devolvida ao modelo.
- **Orientacao acionavel**: cada erro informa o motivo resumido e o proximo passo recomendado
  para o assistente corrigir argumentos ou solicitar reautenticacao ao usuario.
- **Sem repeticao cega**: operacoes de escrita que falham por timeout ou erro de rede nao sao
  reenviadas automaticamente, evitando duplicacao de efeitos colaterais no provedor externo.

## Testes Offline

Os testes unitarios deste pacote rodam 100% offline com stubs HTTP locais, sem chamar APIs reais:

```bash
cd connectors/hotmart/mcp
go vet ./...
go test -race -count=1 ./...
```

Valide tambem a integridade do modulo ao alterar opcoes, schemas ou politicas de permissao.

## Licenca

Distribuido sob a licenca **MIT**.
Consulte o arquivo [LICENSE](https://github.com/promovaweb/go-sdk/blob/main/LICENSE) na raiz do repositorio.
