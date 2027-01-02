# ClickUp MCP (`github.com/promovaweb/go-sdk/connectors/clickup/mcp`)

Servidor MCP isolado para a API pública do ClickUp, construído sobre `github.com/promovaweb/go-sdk/runtime/mcp` e `github.com/promovaweb/go-sdk/connectors/clickup`.

## Segurança por padrão

- **Somente leitura por padrão (fail-closed)**: ferramentas de escrita/mutação não são registradas nem liberadas a menos que `clickupmcp.WithEnableWriteTools(true)` seja informado explicitamente.
- **Prefixo consistente**: todas as ferramentas expostas usam o prefixo `clickup_`.
- **Sem vazamento de credenciais**: erros HTTP da API do ClickUp são traduzidos em erros estruturados do MCP sem expor tokens ou segredos.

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
go get github.com/promovaweb/go-sdk/connectors/clickup/mcp
```

## Uso básico

```go
package main

import (
	"context"
	"log"

	"github.com/promovaweb/go-sdk/connectors/clickup"
	clickupmcp "github.com/promovaweb/go-sdk/connectors/clickup/mcp"
)

func main() {
	client, err := clickup.NewClientFromEnv()
	if err != nil {
		log.Fatal(err)
	}

	// Perfil padrão somente leitura.
	// Para habilitar mutações, passe clickupmcp.WithEnableWriteTools(true).
	srv, err := clickupmcp.NewServer(client)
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
| `clickup_get_authorized_user` | Retorna o usuário autenticado pelo token configurado |
| `clickup_list_workspaces` | Lista workspaces (teams) acessíveis |
| `clickup_list_spaces` | Lista spaces de um workspace |
| `clickup_get_space` | Consulta um space por ID |
| `clickup_list_folders` | Lista folders de um space |
| `clickup_list_lists` | Lista lists de um folder |
| `clickup_list_folderless_lists` | Lista lists sem folder de um space |
| `clickup_get_list` | Consulta uma list por ID |
| `clickup_list_tasks` | Lista tarefas de uma list |
| `clickup_get_task` | Consulta uma tarefa por ID |
| `clickup_list_task_comments` | Lista comentários de uma tarefa |
| `clickup_list_space_tags` | Lista tags de um space |

### Escrita (somente com `WithEnableWriteTools(true)`)

| Ferramenta | Descrição |
| --- | --- |
| `clickup_create_task` | Cria uma nova tarefa em uma list |
| `clickup_update_task` | Atualiza campos de uma tarefa existente |
| `clickup_create_task_comment` | Adiciona um comentário em uma tarefa |
| `clickup_add_tag_to_task` | Associa uma tag existente a uma tarefa |
| `clickup_create_list` | Cria uma nova list em um folder |

## Licença

MIT. Veja [LICENSE](../../../LICENSE).

