# Slack (Composio) MCP (`github.com/promovaweb/go-sdk/connectors/composio/slack/mcp`)

Servidor MCP (*Model Context Protocol*) oficial do **Promovaweb Go SDK** para integrar **Slack (Composio)**
a assistentes de IA, agentes autonomos e clientes compativeis com MCP (Claude Desktop, Antigravity,
Cursor e plataformas HTTP). Construido sobre `runtime/mcp` e sobre o conector Go
[`github.com/promovaweb/go-sdk/connectors/composio/slack`](https://github.com/promovaweb/go-sdk/tree/main/connectors/composio/slack).

## Visao Geral e Seguranca

Este pacote segue a politica **fail-closed** do ecossistema Go SDK:

- **Somente leitura por padrao**: ao instanciar o servidor sem opcoes de escrita, apenas ferramentas
  de consulta (`read`) sao registradas. Ferramentas que alteram estado remoto permanecem desabilitadas.
- **Escrita opt-in explicita**: operacoes de criacao, atualizacao, envio ou exclusao exigem ativacao
  deliberada (ex.: `slackmcp.WithEnableWriteTools(true)` quando disponivel no pacote).
- **Redacao de segredos**: chaves de API, tokens Bearer, cookies e cabecalhos `Authorization` nunca
  sao devolvidos em payloads de resposta nem em mensagens de erro ao modelo de linguagem.
- **Superficie minima**: `total` de ferramentas mapeadas neste pacote: **18** (11 de leitura e 7 de escrita).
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
go get github.com/promovaweb/go-sdk/connectors/composio/slack/mcp
```

Principais dependencias diretas:

- `github.com/promovaweb/go-sdk/connectors/composio/slack`: cliente tipado para comunicacao HTTP com a API do provedor.
- `github.com/promovaweb/go-sdk/runtime/mcp`: registro de modulos, permissoes e execucao de tools.
- `github.com/modelcontextprotocol/go-sdk/mcp`: protocolo MCP oficial (STDIO e HTTP Streamable).

## Opcoes de Configuracao

Opcoes exportadas pelo pacote `slackmcp`:

- `slackmcp.WithSendMessage()`: WithSendMessage explicitly registers the isolated "send" tool group (slack_send_message and slack...
- `slackmcp.WithDeleteMessage()`: WithDeleteMessage explicitly registers the isolated "delete" tool group (slack_delete_message). E...
- `slackmcp.WithInviteUsers()`: WithInviteUsers explicitly registers the isolated "invite" tool group (slack_invite_users). Enabl...
- `slackmcp.WithCustomHosts()`: WithCustomHosts allows Account.BaseURL to point to non-official HTTPS hosts (for example, a self-...

## Catalogo Completo de Tools MCP

As ferramentas abaixo foram extraidas diretamente dos arquivos fonte de `connectors/composio/slack/mcp/`.

### Perfil Padrao (Leitura — 11 tools)

- `slack` — Slack channels, unread messages, search, conversation history, threads, and guarded messaging via Comp...
- `list_accounts` — List Slack accounts configured for the authenticated caller without exposing API keys or tokens.
- `get_workspace_user` — Return the authenticated Slack user and workspace identity for the connected account (User Token).
- `list_channels` — List Slack channels (public, private, or DMs) visible to the connected user.
- `get_channel_info` — Fetch detailed metadata for a Slack channel (name, visibility, member count, topic, and purpose).
- `get_unread_messages` — List unread messages waiting for attention in a Slack channel.
- `get_unread_from_user` — List unread direct messages received from a specific Slack user.
- `search_messages` — Search Slack messages across channels using Slack search syntax (for example, in:#general from:@alice).
- `get_conversation_history` — Read recent messages from a Slack channel or direct message conversation.
- `get_thread_replies` — Read messages in a Slack thread given the channel and parent message timestamp.
- `list_users` — List users in the Slack workspace to resolve names and user IDs.

### Escrita Opt-In (7 tools)

Ativadas apenas quando a opcao de escrita correspondente e habilitada explicitamente:

- `delete_message` — Permanently delete a Slack message from a channel or DM. Disabled by default (requires WithDeleteMessa...
- `invite_users` — Invite one or more Slack users to a public or private channel. Disabled by default (requires WithInvit...
- `add_reaction` — Add an emoji reaction to a Slack message. Requires human confirmation.
- `remove_reaction` — Remove an emoji reaction from a Slack message. Requires human confirmation.
- `update_message` — Edit the Markdown text of an existing Slack message. Requires human confirmation with full before/afte...
- `send_message` — Send a Markdown message to a Slack channel or DM conversation as the connected user. Disabled by defau...
- `reply_thread` — Reply in an existing Slack thread as the connected user. Disabled by default (requires WithSendMessage...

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
	"github.com/promovaweb/go-sdk/connectors/composio/slack/mcp"
)

func main() {
	ctx := context.Background()
	_ = os.Getenv("API_KEY") // carregue suas credenciais via variaveis de ambiente

	// Instancie o cliente do conector Slack (Composio) conforme o pacote de origem.
	// Em seguida, crie o servidor MCP com perfil padrao somente leitura.
	mod := slackmcp.Module(nil)
	srv := mcp.NewServer(&mcp.Implementation{
		Name:    "slack-mcp",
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

	"github.com/promovaweb/go-sdk/connectors/composio/slack/mcp"
	sdkmcp "github.com/promovaweb/go-sdk/runtime/mcp"
	"github.com/promovaweb/go-sdk/runtime/server"
)

func register(ctx context.Context, srv *sdkmcp.Server, client any) error {
	_ = ctx
	_ = srv
	_ = client
    mod := slackmcp.Module(client)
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
	"github.com/promovaweb/go-sdk/connectors/composio/slack/mcp"
)

func main() {
	ctx := context.Background()
	agent := agents.New(agents.Config{
		Name: "assistente-slack",
	})
	mod := slackmcp.Module(nil)
	if err := agent.RegisterMCPServer(ctx, "slack", mod); err != nil {
		log.Fatalf("falha ao registrar MCP no agente: %v", err)
	}
	log.Println("Agente pronto com ferramentas MCP registradas")
}
```

## Tratamento de Erros e Redacao de Credenciais

Todas as falhas retornadas pela API de **Slack (Composio)** passam por `traducao interna de erros` antes de chegar ao cliente MCP:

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
cd connectors/composio/slack/mcp
go vet ./...
go test -race -count=1 ./...
```

Valide tambem a integridade do modulo ao alterar opcoes, schemas ou politicas de permissao.

## Licenca

Distribuido sob a licenca **MIT**.
Consulte o arquivo [LICENSE](https://github.com/promovaweb/go-sdk/blob/main/LICENSE) na raiz do repositorio.
