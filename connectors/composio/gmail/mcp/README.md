# Gmail (Composio) MCP (`github.com/promovaweb/go-sdk/connectors/composio/gmail/mcp`)

Servidor MCP (*Model Context Protocol*) oficial do **Promovaweb Go SDK** para integrar **Gmail (Composio)**
a assistentes de IA, agentes autonomos e clientes compativeis com MCP (Claude Desktop, Antigravity,
Cursor e plataformas HTTP). Construido sobre `runtime/mcp` e sobre o conector Go
[`github.com/promovaweb/go-sdk/connectors/composio/gmail`](https://github.com/promovaweb/go-sdk/tree/main/connectors/composio/gmail).

## Visao Geral e Seguranca

Este pacote segue a politica **fail-closed** do ecossistema Go SDK:

- **Somente leitura por padrao**: ao instanciar o servidor sem opcoes de escrita, apenas ferramentas
  de consulta (`read`) sao registradas. Ferramentas que alteram estado remoto permanecem desabilitadas.
- **Escrita opt-in explicita**: operacoes de criacao, atualizacao, envio ou exclusao exigem ativacao
  deliberada (ex.: `gmailmcp.WithEnableWriteTools(true)` quando disponivel no pacote).
- **Redacao de segredos**: chaves de API, tokens Bearer, cookies e cabecalhos `Authorization` nunca
  sao devolvidos em payloads de resposta nem em mensagens de erro ao modelo de linguagem.
- **Superficie minima**: `total` de ferramentas mapeadas neste pacote: **23** (9 de leitura e 14 de escrita).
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
go get github.com/promovaweb/go-sdk/connectors/composio/gmail/mcp
```

Principais dependencias diretas:

- `github.com/promovaweb/go-sdk/connectors/composio/gmail`: cliente tipado para comunicacao HTTP com a API do provedor.
- `github.com/promovaweb/go-sdk/runtime/mcp`: registro de modulos, permissoes e execucao de tools.
- `github.com/modelcontextprotocol/go-sdk/mcp`: protocolo MCP oficial (STDIO e HTTP Streamable).

## Opcoes de Configuracao

Opcoes exportadas pelo pacote `gmailmcp`:

- `gmailmcp.WithClock(now func()`: WithClock overrides the clock used for America/Sao_Paulo date defaults.
- `gmailmcp.WithCustomHosts()`: WithCustomHosts explicitly allows non-official HTTPS BaseURL hosts on registered accounts, with p...
- `gmailmcp.WithSendEmail()`: WithSendEmail explicitly enables the isolated "send" tool group (sending new emails, replying to...
- `gmailmcp.WithPermanentDelete()`: WithPermanentDelete explicitly enables the isolated "permanent_delete" tool group (permanently de...

## Catalogo Completo de Tools MCP

As ferramentas abaixo foram extraidas diretamente dos arquivos fonte de `connectors/composio/gmail/mcp/`.

### Perfil Padrao (Leitura — 9 tools)

- `gmail` — Gmail inbox triage, reading, drafts, organization, and guarded sending via Composio.
- `download_attachment` — Download a Gmail attachment into memory (maximum 2 MiB; never writes to disk and never fetches remote...
- `trash_message` — Move a single Gmail message to Trash (reversible; requires confirmation showing sender and subject).
- `untrash_message` — Restore a Gmail message from Trash (requires confirmation showing sender and subject).
- `trash_thread` — Move an entire Gmail conversation thread to Trash (reversible; requires confirmation listing thread me...
- `untrash_thread` — Restore a Gmail conversation thread from Trash (requires confirmation listing thread messages).
- `modify_message_labels` — Add or remove Gmail labels on a message (for example, mark read/unread or apply a custom label).
- `modify_thread_labels` — Add or remove Gmail labels on an entire conversation thread.
- `forward_message` — Forward an existing Gmail message (isolated 'send' group; lists all recipients uncut, highlights recip...

### Escrita Opt-In (14 tools)

Ativadas apenas quando a opcao de escrita correspondente e habilitada explicitamente:

- `delete_message` — Permanently delete a single Gmail message (irreversible; bypasses Trash; isolated 'permanent_delete' g...
- `delete_thread` — Permanently delete an entire Gmail thread (irreversible; bypasses Trash; isolated 'permanent_delete' g...
- `batch_delete_messages` — Permanently delete up to 20 Gmail messages (irreversible; bypasses Trash; confirmation lists sender an...
- `delete_draft` — Permanently delete a Gmail draft (irreversible; isolated 'permanent_delete' group).
- `delete_label` — Permanently delete a user-created Gmail label (irreversible; isolated 'permanent_delete' group).
- `create_draft` — Create a new Gmail draft (standard write with confirmation; does not send the email).
- `update_draft` — Replace the contents of an existing Gmail draft (standard write with confirmation; shows current and n...
- `archive_messages` — Archive up to 20 Gmail messages (removes INBOX label). Confirmation lists sender and subject of every...
- `batch_trash_messages` — Move up to 20 Gmail messages to Trash in one batch. Confirmation lists sender and subject of every mes...
- `create_label` — Create a new Gmail user label.
- `update_label` — Update an existing Gmail user label's name or visibility settings.
- `send_email` — Send a new email from the registered Gmail account (isolated 'send' group; requires confirmation showi...
- `reply_to_thread` — Reply to an existing Gmail thread (supports reply_all listing every person, highlights recipients outs...
- `send_draft` — Send an existing Gmail draft (isolated 'send' group; fetches and displays all recipients uncut, subjec...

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
	"github.com/promovaweb/go-sdk/connectors/composio/gmail/mcp"
)

func main() {
	ctx := context.Background()
	_ = os.Getenv("API_KEY") // carregue suas credenciais via variaveis de ambiente

	// Instancie o cliente do conector Gmail (Composio) conforme o pacote de origem.
	// Em seguida, crie o servidor MCP com perfil padrao somente leitura.
	mod := gmailmcp.Module(nil)
	srv := mcp.NewServer(&mcp.Implementation{
		Name:    "gmail-mcp",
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

	"github.com/promovaweb/go-sdk/connectors/composio/gmail/mcp"
	sdkmcp "github.com/promovaweb/go-sdk/runtime/mcp"
	"github.com/promovaweb/go-sdk/runtime/server"
)

func register(ctx context.Context, srv *sdkmcp.Server, client any) error {
	_ = ctx
	_ = srv
	_ = client
    mod := gmailmcp.Module(client)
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
	"github.com/promovaweb/go-sdk/connectors/composio/gmail/mcp"
)

func main() {
	ctx := context.Background()
	agent := agents.New(agents.Config{
		Name: "assistente-gmail",
	})
	mod := gmailmcp.Module(nil)
	if err := agent.RegisterMCPServer(ctx, "gmail", mod); err != nil {
		log.Fatalf("falha ao registrar MCP no agente: %v", err)
	}
	log.Println("Agente pronto com ferramentas MCP registradas")
}
```

## Tratamento de Erros e Redacao de Credenciais

Todas as falhas retornadas pela API de **Gmail (Composio)** passam por `traducao interna de erros` antes de chegar ao cliente MCP:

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
cd connectors/composio/gmail/mcp
go vet ./...
go test -race -count=1 ./...
```

Valide tambem a integridade do modulo ao alterar opcoes, schemas ou politicas de permissao.

## Licenca

Distribuido sob a licenca **MIT**.
Consulte o arquivo [LICENSE](https://github.com/promovaweb/go-sdk/blob/main/LICENSE) na raiz do repositorio.
