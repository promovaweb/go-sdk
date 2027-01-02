# Chatwoot MCP (`github.com/promovaweb/go-sdk/connectors/chatwoot/mcp`)

Servidor MCP isolado para a Application API do Chatwoot, construído sobre `github.com/promovaweb/go-sdk/runtime/mcp` e `github.com/promovaweb/go-sdk/connectors/chatwoot`.

## Segurança por padrão

- **Somente leitura por padrão (fail-closed)**: ferramentas de escrita não são registradas nem expostas sem `chatwootmcp.WithEnableWriteTools(true)`.
- **Sem vazamento de credenciais**: erros HTTP do Chatwoot são traduzidos em erros estruturados do runtime MCP sem expor tokens ou cabeçalhos sensíveis.
- **Módulo isolado**: mantém o conector raiz `connectors/chatwoot` livre de dependências externas.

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
go get github.com/promovaweb/go-sdk/connectors/chatwoot/mcp
```

## Uso básico

```go
package main

import (
	"context"
	"log"

	"github.com/promovaweb/go-sdk/connectors/chatwoot"
	chatwootmcp "github.com/promovaweb/go-sdk/connectors/chatwoot/mcp"
)

func main() {
	client, err := chatwoot.NewClientFromEnv()
	if err != nil {
		log.Fatal(err)
	}

	// Perfil padrão somente leitura.
	// Passe chatwootmcp.WithEnableWriteTools(true) para habilitar escrita.
	srv, err := chatwootmcp.NewServer(client)
	if err != nil {
		log.Fatal(err)
	}

	if err := srv.RunStdio(context.Background()); err != nil {
		log.Fatal(err)
	}
}
```

## Ferramentas disponíveis

### Leitura (habilitadas por padrão)

- `chatwoot_profile_get`: consulta o perfil do usuário autenticado.
- `chatwoot_account_get`: consulta detalhes da conta.
- `chatwoot_inboxes_list`: lista caixas de entrada da conta.
- `chatwoot_agents_list`: lista agentes da conta.
- `chatwoot_teams_list`: lista times da conta.
- `chatwoot_labels_list`: lista etiquetas da conta.
- `chatwoot_contacts_list`: lista contatos com paginação e ordenação.
- `chatwoot_contacts_search`: busca contatos por texto.
- `chatwoot_contacts_get`: consulta um contato pelo ID.
- `chatwoot_conversations_list`: lista conversas com filtros.
- `chatwoot_conversations_get`: consulta uma conversa pelo ID.
- `chatwoot_messages_list`: lista mensagens de uma conversa.

### Escrita (somente com `WithEnableWriteTools(true)`)

- `chatwoot_contacts_create`: cria um novo contato.
- `chatwoot_conversations_create`: cria uma nova conversa.
- `chatwoot_conversations_toggle_status`: altera o status de uma conversa.
- `chatwoot_conversations_assign`: atribui agente e/ou time a uma conversa.
- `chatwoot_messages_create`: envia mensagem ou nota interna privada.

## Licença

MIT — veja [LICENSE](../../../LICENSE).

