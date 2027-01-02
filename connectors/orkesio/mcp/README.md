# Orkesio MCP (`github.com/promovaweb/go-sdk/connectors/orkesio/mcp`)

Servidor MCP (*Model Context Protocol*) oficial do **Promovaweb Go SDK** para integrar **Orkesio**
a assistentes de IA, agentes autonomos e clientes compativeis com MCP (Claude Desktop, Antigravity,
Cursor e plataformas HTTP). Construido sobre `runtime/mcp` e sobre o conector Go
[`github.com/promovaweb/go-sdk/connectors/orkesio`](https://github.com/promovaweb/go-sdk/tree/main/connectors/orkesio).

## Visao Geral e Seguranca

Este pacote segue a politica **fail-closed** do ecossistema Go SDK:

- **Somente leitura por padrao**: ao instanciar o servidor sem opcoes de escrita, apenas ferramentas
  de consulta (`read`) sao registradas. Ferramentas que alteram estado remoto permanecem desabilitadas.
- **Escrita opt-in explicita**: operacoes de criacao, atualizacao, envio ou exclusao exigem ativacao
  deliberada (ex.: `orkesiomcp.WithEnableWriteTools(true)` quando disponivel no pacote).
- **Redacao de segredos**: chaves de API, tokens Bearer, cookies e cabecalhos `Authorization` nunca
  sao devolvidos em payloads de resposta nem em mensagens de erro ao modelo de linguagem.
- **Superficie minima**: `total` de ferramentas mapeadas neste pacote: **93** (43 de leitura e 50 de escrita).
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
go get github.com/promovaweb/go-sdk/connectors/orkesio/mcp
```

Principais dependencias diretas:

- `github.com/promovaweb/go-sdk/connectors/orkesio`: cliente tipado para comunicacao HTTP com a API do provedor.
- `github.com/promovaweb/go-sdk/runtime/mcp`: registro de modulos, permissoes e execucao de tools.
- `github.com/modelcontextprotocol/go-sdk/mcp`: protocolo MCP oficial (STDIO e HTTP Streamable).

## Opcoes de Configuracao

Opcoes exportadas pelo pacote `orkesiomcp`:

- `orkesiomcp.WithClock(now func()`: WithClock overrides the UTC clock used for waiting-time calculations and rate limiting.
- `orkesiomcp.WithCheckNumbersHourlyLimit(limit int)`: WithCheckNumbersHourlyLimit overrides the per-(user, account) hourly rate limit on orkesio_check_...
- `orkesiomcp.WithSkipConfirmForExistingChatReplies()`: WithSkipConfirmForExistingChatReplies allows unconfirmed replies ONLY to existing conversations v...
- `orkesiomcp.WithWebhookHosts(hosts ...string)`: WithWebhookHosts configures the exact allowlist of public HTTPS hostnames accepted by destination...

## Catalogo Completo de Tools MCP

As ferramentas abaixo foram extraidas diretamente dos arquivos fonte de `connectors/orkesio/mcp/`.

### Perfil Padrao (Leitura — 43 tools)

- `list_accounts` — List the WhatsApp account aliases available to the authenticated user (never returns tokens or secrets).
- `inbox_status` — Check the WhatsApp connection status of an account (never returns tokens, inbox IDs, or QR codes).
- `list_chats` — List WhatsApp conversations with last_message_from_me and waiting_since.
- `get_chat` — Fetch summary details for a single WhatsApp conversation by chat_id. External text fields are wrapped...
- `resolve_chat` — Mark one or more WhatsApp conversations awaiting reply as resolved.
- `count_chats` — Count WhatsApp conversations matching optional filters.
- `list_messages` — List messages in a WhatsApp conversation. Returns media as metadata references (never base64) and wrap...
- `list_contacts` — List or search WhatsApp contacts. Contact names are returned inside untrusted_content.
- `check_numbers` — Check whether up to 25 phone numbers are registered on WhatsApp. Enforces a per-hour limit counted by...
- `list_labels` — List WhatsApp Business labels configured on an account. Label names are returned as untrusted_content.
- `list_replies` — List quick replies configured on an account.
- `get_account_info` — Read WhatsApp account settings: privacy, linked devices, history_sync status, or message_limits.
- `list_blocks` — List blocked WhatsApp contact IDs on an account.
- `manage_block` — Block or unblock a WhatsApp contact. Requires confirmation.
- `list_call_agents` — List voice call agents available for an account.
- `make_call` — Place an outgoing WhatsApp voice call. Requires confirmation; network or 5xx errors return uncertain_o...
- `get_chat_picture` — Fetch the profile picture reference URL for a WhatsApp chat (never returns raw base64).
- `chat_action` — Run a chat utility action: refresh_notes, request_history, or send_presence.
- `save_contact` — Save a WhatsApp contact name. Requires confirmation.
- `list_leads` — List CRM leads on an account. Lead names, emails, and custom fields are returned as untrusted_content.
- `get_lead_info` — Read a single lead (kind=lead), custom lead field definitions (kind=fields), or lead tags (kind=tags).
- `message_activity` — Get a recent message activity summary for a WhatsApp account.
- `get_message_receipts` — List delivery and read receipts for a WhatsApp message.
- `message_action` — Run a message utility action: mark_read or reload.
- `get_queue_info` — Inspect the outgoing send queue (kind=queue) or delay settings (kind=settings).
- `list_status_posts` — List recent WhatsApp Status posts.
- `get_business_info` — Read WhatsApp Business info: profile, categories, products, product (single), or collections.
- `manage_catalog_collection` — Create or update a WhatsApp Business catalog collection. Requires confirmation.
- ... e mais **15** ferramentas de leitura definidas em `connectors/orkesio/mcp/`.

### Escrita Opt-In (50 tools)

Ativadas apenas quando a opcao de escrita correspondente e habilitada explicitamente:

- `send_message` — Send a WhatsApp message (text or public HTTPS media_url) via an account.
- `reply_chat` — Reply with plain text in an already existing WhatsApp conversation without confirmation
- `update_account_privacy` — Update WhatsApp account privacy settings (partial PATCH; omitted fields are preserved). Requires confi...
- `reject_call` — Reject an incoming WhatsApp voice call. Requires confirmation.
- `update_chat` — Update chat metadata (assignment, archive, pin, unread, labels, notes). Partial PATCH; omitted fields...
- `delete_chat` — Delete a WhatsApp conversation. Requires delete permission and confirmation.
- `delete_contact` — Delete a saved WhatsApp contact. Requires delete permission and confirmation.
- `create_label` — Create a WhatsApp Business label.
- `update_label` — Update a WhatsApp Business label preserving omitted fields.
- `sync_labels` — Synchronize WhatsApp Business labels.
- `delete_label` — Delete a WhatsApp Business label. Requires delete permission and confirmation.
- `update_lead` — Update a CRM lead (partial PATCH; omitted fields are preserved).
- `update_lead_fields` — Update custom CRM lead field definitions for the inbox. Requires confirmation.
- `save_lead_tag` — Create or update a CRM lead tag.
- `delete_lead_tag` — Delete a CRM lead tag. Requires delete permission and confirmation.
- `edit_message` — Edit a sent WhatsApp message. Always requires confirmation showing full new text.
- `react_message` — Send a visible emoji reaction to a WhatsApp message. Requires confirmation.
- `pin_message` — Pin or unpin a WhatsApp message visibly in the conversation. Requires confirmation.
- `update_payment_status` — Update the visible payment status of a WhatsApp payment message. Requires confirmation.
- `delete_message` — Delete a WhatsApp message. Requires delete permission and confirmation.
- `update_profile` — Update the public WhatsApp profile name or about text. Requires confirmation.
- `update_queue_settings` — Update outgoing send queue delay settings (partial PATCH). Requires confirmation.
- ... e mais **28** ferramentas de escrita definidas em `connectors/orkesio/mcp/`.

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
	"github.com/promovaweb/go-sdk/connectors/orkesio/mcp"
)

func main() {
	ctx := context.Background()
	_ = os.Getenv("API_KEY") // carregue suas credenciais via variaveis de ambiente

	// Instancie o cliente do conector Orkesio conforme o pacote de origem.
	// Em seguida, crie o servidor MCP com perfil padrao somente leitura.
	mod := orkesiomcp.Module(nil)
	srv := mcp.NewServer(&mcp.Implementation{
		Name:    "orkesio-mcp",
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

	"github.com/promovaweb/go-sdk/connectors/orkesio/mcp"
	sdkmcp "github.com/promovaweb/go-sdk/runtime/mcp"
	"github.com/promovaweb/go-sdk/runtime/server"
)

func register(ctx context.Context, srv *sdkmcp.Server, client any) error {
	_ = ctx
	_ = srv
	_ = client
    mod := orkesiomcp.Module(client)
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
	"github.com/promovaweb/go-sdk/connectors/orkesio/mcp"
)

func main() {
	ctx := context.Background()
	agent := agents.New(agents.Config{
		Name: "assistente-orkesio",
	})
	mod := orkesiomcp.Module(nil)
	if err := agent.RegisterMCPServer(ctx, "orkesio", mod); err != nil {
		log.Fatalf("falha ao registrar MCP no agente: %v", err)
	}
	log.Println("Agente pronto com ferramentas MCP registradas")
}
```

## Tratamento de Erros e Redacao de Credenciais

Todas as falhas retornadas pela API de **Orkesio** passam por `translateSendError` antes de chegar ao cliente MCP:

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
cd connectors/orkesio/mcp
go vet ./...
go test -race -count=1 ./...
```

Valide tambem a integridade do modulo ao alterar opcoes, schemas ou politicas de permissao.

## Licenca

Distribuido sob a licenca **MIT**.
Consulte o arquivo [LICENSE](https://github.com/promovaweb/go-sdk/blob/main/LICENSE) na raiz do repositorio.
