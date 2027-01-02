# Discord (Composio) MCP (`github.com/promovaweb/go-sdk/connectors/composio/discord/mcp`)

Servidor MCP (*Model Context Protocol*) oficial do **Promovaweb Go SDK** para integrar **Discord (Composio)**
a assistentes de IA, agentes autonomos e clientes compativeis com MCP (Claude Desktop, Antigravity,
Cursor e plataformas HTTP). Construido sobre `runtime/mcp` e sobre o conector Go
[`github.com/promovaweb/go-sdk/connectors/composio/discord`](https://github.com/promovaweb/go-sdk/tree/main/connectors/composio/discord).

## Visao Geral e Seguranca

Este pacote segue a politica **fail-closed** do ecossistema Go SDK:

- **Somente leitura por padrao**: ao instanciar o servidor sem opcoes de escrita, apenas ferramentas
  de consulta (`read`) sao registradas. Ferramentas que alteram estado remoto permanecem desabilitadas.
- **Escrita opt-in explicita**: operacoes de criacao, atualizacao, envio ou exclusao exigem ativacao
  deliberada (ex.: `discordmcp.WithEnableWriteTools(true)` quando disponivel no pacote).
- **Redacao de segredos**: chaves de API, tokens Bearer, cookies e cabecalhos `Authorization` nunca
  sao devolvidos em payloads de resposta nem em mensagens de erro ao modelo de linguagem.
- **Superficie minima**: `total` de ferramentas mapeadas neste pacote: **16** (11 de leitura e 5 de escrita).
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
go get github.com/promovaweb/go-sdk/connectors/composio/discord/mcp
```

Principais dependencias diretas:

- `github.com/promovaweb/go-sdk/connectors/composio/discord`: cliente tipado para comunicacao HTTP com a API do provedor.
- `github.com/promovaweb/go-sdk/runtime/mcp`: registro de modulos, permissoes e execucao de tools.
- `github.com/modelcontextprotocol/go-sdk/mcp`: protocolo MCP oficial (STDIO e HTTP Streamable).

## Opcoes de Configuracao

Opcoes exportadas pelo pacote `discordmcp`:

- `discordmcp.WithCustomHosts()`: WithCustomHosts explicitly allows non-official HTTPS BaseURL hosts (and plain HTTP only for loopb...
- `discordmcp.WithMessagesWrite()`: WithMessagesWrite enables registering the isolated "messages_write" group (send_message, edit_mes...
- `discordmcp.WithPermanentDelete()`: WithPermanentDelete enables registering the isolated "permanent_delete" group (delete_message). T...
- `discordmcp.WithMassMentions()`: WithMassMentions explicitly allows @everyone, @here, and role mentions (<@&id>) in send_message a...

## Catalogo Completo de Tools MCP

As ferramentas abaixo foram extraidas diretamente dos arquivos fonte de `connectors/composio/discord/mcp/`.

### Perfil Padrao (Leitura — 11 tools)

- `discord` — Discord Bot MCP module via Composio with read-only default profile and isolated confirmed write/delete...
- `list_accounts` — List the Discord Bot Composio accounts registered for the current user without exposing secrets.
- `get_connected_guild` — Get the Discord server (guild) connected to the configured Discord Bot account.
- `get_guild` — Retrieve details of a Discord server (guild) by ID.
- `list_channels` — List channels in a Discord server (guild).
- `get_channel` — Retrieve details of a Discord channel by ID.
- `list_messages` — List recent messages from a Discord channel with optional before/after/around cursor pagination.
- `get_message` — Retrieve a single Discord message by channel ID and message ID.
- `list_active_threads` — List active threads in a Discord server (guild).
- `list_members` — List members of a Discord server (guild) with cursor pagination.
- `list_roles` — List roles in a Discord server (guild).

### Escrita Opt-In (5 tools)

Ativadas apenas quando a opcao de escrita correspondente e habilitada explicitamente:

- `send_message` — Send a message to a Discord channel in the isolated messages_write group (requires human confirmation).
- `edit_message` — Edit an existing Discord message in the isolated messages_write group (requires human confirmation wit...
- `create_thread` — Create a new thread in a Discord channel in the isolated messages_write group (requires human confirma...
- `add_reaction` — Add an emoji reaction to a Discord message in the isolated messages_write group (requires human confir...
- `delete_message` — PERMANENTLY delete a Discord message in the isolated permanent_delete group (irreversible, requires hu...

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
	"github.com/promovaweb/go-sdk/connectors/composio/discord/mcp"
)

func main() {
	ctx := context.Background()
	_ = os.Getenv("API_KEY") // carregue suas credenciais via variaveis de ambiente

	// Instancie o cliente do conector Discord (Composio) conforme o pacote de origem.
	// Em seguida, crie o servidor MCP com perfil padrao somente leitura.
	mod := discordmcp.Module(nil)
	srv := mcp.NewServer(&mcp.Implementation{
		Name:    "discord-mcp",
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

	"github.com/promovaweb/go-sdk/connectors/composio/discord/mcp"
	sdkmcp "github.com/promovaweb/go-sdk/runtime/mcp"
	"github.com/promovaweb/go-sdk/runtime/server"
)

func register(ctx context.Context, srv *sdkmcp.Server, client any) error {
	_ = ctx
	_ = srv
	_ = client
    mod := discordmcp.Module(client)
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
	"github.com/promovaweb/go-sdk/connectors/composio/discord/mcp"
)

func main() {
	ctx := context.Background()
	agent := agents.New(agents.Config{
		Name: "assistente-discord",
	})
	mod := discordmcp.Module(nil)
	if err := agent.RegisterMCPServer(ctx, "discord", mod); err != nil {
		log.Fatalf("falha ao registrar MCP no agente: %v", err)
	}
	log.Println("Agente pronto com ferramentas MCP registradas")
}
```

## Tratamento de Erros e Redacao de Credenciais

Todas as falhas retornadas pela API de **Discord (Composio)** passam por `traducao interna de erros` antes de chegar ao cliente MCP:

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
cd connectors/composio/discord/mcp
go vet ./...
go test -race -count=1 ./...
```

Valide tambem a integridade do modulo ao alterar opcoes, schemas ou politicas de permissao.

## Licenca

Distribuido sob a licenca **MIT**.
Consulte o arquivo [LICENSE](https://github.com/promovaweb/go-sdk/blob/main/LICENSE) na raiz do repositorio.
