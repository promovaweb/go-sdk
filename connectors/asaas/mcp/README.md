# Asaas MCP (`github.com/promovaweb/go-sdk/connectors/asaas/mcp`)

Servidor MCP (*Model Context Protocol*) oficial do **Promovaweb Go SDK** para integrar **Asaas**
a assistentes de IA, agentes autonomos e clientes compativeis com MCP (Claude Desktop, Antigravity,
Cursor e plataformas HTTP). Construido sobre `runtime/mcp` e sobre o conector Go
[`github.com/promovaweb/go-sdk/connectors/asaas`](https://github.com/promovaweb/go-sdk/tree/main/connectors/asaas).

## Visao Geral e Seguranca

Este pacote segue a politica **fail-closed** do ecossistema Go SDK:

- **Somente leitura por padrao**: ao instanciar o servidor sem opcoes de escrita, apenas ferramentas
  de consulta (`read`) sao registradas. Ferramentas que alteram estado remoto permanecem desabilitadas.
- **Escrita opt-in explicita**: operacoes de criacao, atualizacao, envio ou exclusao exigem ativacao
  deliberada (ex.: `asaasmcp.WithEnableWriteTools(true)` quando disponivel no pacote).
- **Redacao de segredos**: chaves de API, tokens Bearer, cookies e cabecalhos `Authorization` nunca
  sao devolvidos em payloads de resposta nem em mensagens de erro ao modelo de linguagem.
- **Superficie minima**: `total` de ferramentas mapeadas neste pacote: **89** (40 de leitura e 49 de escrita).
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
go get github.com/promovaweb/go-sdk/connectors/asaas/mcp
```

Principais dependencias diretas:

- `github.com/promovaweb/go-sdk/connectors/asaas`: cliente tipado para comunicacao HTTP com a API do provedor.
- `github.com/promovaweb/go-sdk/runtime/mcp`: registro de modulos, permissoes e execucao de tools.
- `github.com/modelcontextprotocol/go-sdk/mcp`: protocolo MCP oficial (STDIO e HTTP Streamable).

## Opcoes de Configuracao

Opcoes exportadas pelo pacote `asaasmcp`:

- `asaasmcp.WithClock(now func()`: WithClock overrides the clock used for São Paulo date presets and period summaries.
- `asaasmcp.WithProduction()`: WithProduction explicitly allows registering and calling Asaas production accounts. Without WithP...
- `asaasmcp.WithMoneyOut()`: WithMoneyOut explicitly enables the isolated "money_out" tool group (transfers, outbound Pix paym...
- `asaasmcp.WithWebhookHosts(hosts ...string)`: WithWebhookHosts restricts webhook creation and URL updates to exact HTTPS hostnames listed here...

## Catalogo Completo de Tools MCP

As ferramentas abaixo foram extraidas diretamente dos arquivos fonte de `connectors/asaas/mcp/`.

### Perfil Padrao (Leitura — 40 tools)

- `list_accounts` — List the Asaas accounts configured for the current user, showing alias, label, and environment (sandbo...
- `get_balance` — Get the current available balance (BRL) of an Asaas account.
- `payment_statistics` — Get aggregated charge count, gross value, and net value (exact BRL Money) from Asaas statistics. Date...
- `financial_summary` — Business-owner financial snapshot in America/Sao_Paulo: current balance, payments actually paid in the...
- `list_payments` — List payments with optional filters or business presets (overdue, due_today, due_this_week, received_t...
- `get_payment` — Inspect a single payment by ID, optionally including live status, billing info, viewing info, Pix QR c...
- `list_customers` — Search and list Asaas customers. CPF and CNPJ values are masked in listings; call asaas_get_customer t...
- `get_customer` — Get full details for a single customer (including unmasked CPF/CNPJ), optionally including their recen...
- `list_subscriptions` — List recurring subscriptions with optional filters (status, customer, billing_type). Sums recurring va...
- `get_subscription` — Get details for a single subscription, optionally including its generated payments or scheduled fiscal...
- `list_transactions` — List Asaas financial statement transactions for a date range (defaults to this_month in America/Sao_Pa...
- `list_installments` — List installment plans or inspect one installment plan by installment_id (optionally including its ind...
- `list_transfers` — List transfers or inspect one transfer by transfer_id. Sums transfer amounts with exact BRL Money and...
- `list_invoices` — List fiscal invoices or inspect one invoice by invoice_id.
- `authorize_invoice` — Authorize (issue) a scheduled fiscal invoice immediately. Network/5xx returns uncertain_outcome withou...
- `fiscal_info` — Read fiscal settings and tax catalogs: kind=info, municipal_options, preferences, services, federal_se...
- `list_webhooks` — List configured webhooks or inspect one by webhook_id. URL paths/queries are redacted in output to pro...
- `get_account_info` — Read safe account metadata: kind=commercial_info, checkout_config, account_number, fees, status, or op...
- `dunnings_info` — Query payment dunnings: kind=list, get, simulate, available_payments, history, or partial_payments.
- `list_credit_bureau_reports` — List Serasa credit bureau reports or inspect one by report_id.
- `list_chargebacks` — List chargebacks or inspect the chargeback for a specific payment_id.
- `sandbox_simulate` — Run a sandbox-only simulation on a payment_id: action=confirm_payment, force_overdue, simulate_chargeb...
- `pix_info` — Read Pix information: kind=list_keys, get_key, lookup_external_key, token_bucket, or decode_qr_code.
- `list_pix_transactions` — List Pix transactions or inspect one transaction by transaction_id.
- `pix_automatic_info` — Read Pix Automático data: kind=list_authorizations, get_authorization, list_instructions, or get_instr...
- `manage_pix_automatic` — Manage Pix Automático: action=create_authorization, cancel_authorization, or retry_instruction.
- `pix_recurring_info` — List recurring Pix transactions, inspect one by recurring_id, or list its items (include_items: true).
- `bills_info` — List bill payments, inspect one by bill_id, or simulate a boleto payment by identification_field.
- ... e mais **12** ferramentas de leitura definidas em `connectors/asaas/mcp/`.

### Escrita Opt-In (49 tools)

Ativadas apenas quando a opcao de escrita correspondente e habilitada explicitamente:

- `create_transfer` — Send an outbound Pix or TED bank transfer. Isolated in group money_out (requires WithMoneyOut + write...
- `cancel_transfer` — Cancel a pending or scheduled Asaas transfer by ID.
- `pay_pix_qr_code` — Pay a Pix copy-and-paste QR code. Decodes the QR code in the confirmation preview to show recipient/de...
- `pay_bill` — Pay a boleto/bill using its digitable line (identification_field). Shows amount in words, full destina...
- `cancel_bill` — Cancel a pending or scheduled bill payment by ID.
- `create_mobile_recharge` — Request a mobile phone recharge from account balance. Shows amount in words, destination phone, and cu...
- `cancel_mobile_recharge` — Cancel a pending mobile phone recharge by ID.
- `create_anticipation` — Request receivable anticipation for a payment_id or installment_id (incurs Asaas anticipation fee). Sh...
- `cancel_anticipation` — Cancel a pending receivable anticipation by ID.
- `refund_payment` — Refund a paid charge (full or partial, or bank slip refund). Shows amount in words, customer destinati...
- `refund_installment` — Refund an installment plan (full or partial). Shows amount in words, customer destination, and current...
- `create_invoice` — Schedule a fiscal invoice (NFS-e) for a payment, installment, or customer.
- `update_invoice` — Update a scheduled fiscal invoice, preserving omitted fields.
- `cancel_invoice` — Cancel a fiscal invoice by ID.
- `update_fiscal_preferences` — Toggle national NFSe portal (kind=\
- `create_webhook` — Create a webhook endpoint. Destination URL must be an HTTPS URL on a host explicitly allowed via WithW...
- `update_webhook` — Update an existing webhook preserving omitted fields. Any new URL must be an HTTPS URL on a host expli...
- `remove_webhook_backoff` — Remove delivery backoff penalty from a webhook by ID.
- `delete_webhook` — Delete a webhook configuration by ID.
- `cancel_dunning` — Cancel an active payment dunning by ID.
- `create_credit_bureau_report` — Request a Serasa credit bureau report for a customer_id or cpf_cnpj (incurs Asaas query fee).
- `create_pix_key` — Create a new Pix key on the Asaas account (typically EVP).
- ... e mais **27** ferramentas de escrita definidas em `connectors/asaas/mcp/`.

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
	"github.com/promovaweb/go-sdk/connectors/asaas/mcp"
)

func main() {
	ctx := context.Background()
	_ = os.Getenv("API_KEY") // carregue suas credenciais via variaveis de ambiente

	// Instancie o cliente do conector Asaas conforme o pacote de origem.
	// Em seguida, crie o servidor MCP com perfil padrao somente leitura.
	mod := asaasmcp.Module(nil)
	srv := mcp.NewServer(&mcp.Implementation{
		Name:    "asaas-mcp",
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

	"github.com/promovaweb/go-sdk/connectors/asaas/mcp"
	sdkmcp "github.com/promovaweb/go-sdk/runtime/mcp"
	"github.com/promovaweb/go-sdk/runtime/server"
)

func register(ctx context.Context, srv *sdkmcp.Server, client any) error {
	_ = ctx
	_ = srv
	_ = client
    mod := asaasmcp.Module(client)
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
	"github.com/promovaweb/go-sdk/connectors/asaas/mcp"
)

func main() {
	ctx := context.Background()
	agent := agents.New(agents.Config{
		Name: "assistente-asaas",
	})
	mod := asaasmcp.Module(nil)
	if err := agent.RegisterMCPServer(ctx, "asaas", mod); err != nil {
		log.Fatalf("falha ao registrar MCP no agente: %v", err)
	}
	log.Println("Agente pronto com ferramentas MCP registradas")
}
```

## Tratamento de Erros e Redacao de Credenciais

Todas as falhas retornadas pela API de **Asaas** passam por `translateMoneyError` antes de chegar ao cliente MCP:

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
cd connectors/asaas/mcp
go vet ./...
go test -race -count=1 ./...
```

Valide tambem a integridade do modulo ao alterar opcoes, schemas ou politicas de permissao.

## Licenca

Distribuido sob a licenca **MIT**.
Consulte o arquivo [LICENSE](https://github.com/promovaweb/go-sdk/blob/main/LICENSE) na raiz do repositorio.
