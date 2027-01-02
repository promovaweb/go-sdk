# Todoist MCP (`github.com/promovaweb/go-sdk/connectors/todoist/mcp`)

Servidor MCP isolado do conector Todoist, construído sobre `github.com/promovaweb/go-sdk/runtime/mcp` para consultar e gerenciar projetos, seções, tarefas, etiquetas e comentários do Todoist diretamente no seu assistente de IA.

## Segurança por padrão (fail-closed)

- **Somente leitura por padrão**: ferramentas de escrita e mutação ficam desligadas por padrão e só são registradas quando `todoistmcp.WithEnableWriteTools(true)` é informado explicitamente.
- **Proteção de segredos**: erros HTTP da API são traduzidos em mensagens seguras e nunca vazam o token `TODOIST_API_TOKEN`.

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
go get github.com/promovaweb/go-sdk/connectors/todoist/mcp
```

## Uso básico

```go
package main

import (
	"context"
	"log"

	todoist "github.com/promovaweb/go-sdk/connectors/todoist"
	todoistmcp "github.com/promovaweb/go-sdk/connectors/todoist/mcp"
)

func main() {
	client, err := todoist.NewClientFromEnv()
	if err != nil {
		log.Fatal(err)
	}

	// Perfil padrão somente leitura (fail-closed).
	// Para habilitar escrita, passe todoistmcp.WithEnableWriteTools(true).
	srv, err := todoistmcp.NewServer(client)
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
| `todoist_list_projects` | Lista projetos com paginação opcional |
| `todoist_get_project` | Obtém detalhes de um projeto por ID |
| `todoist_list_sections` | Lista seções com filtro opcional por projeto |
| `todoist_get_section` | Obtém detalhes de uma seção por ID |
| `todoist_list_tasks` | Lista tarefas ativas com filtros opcionais |
| `todoist_get_task` | Obtém detalhes de uma tarefa por ID |
| `todoist_filter_tasks` | Filtra tarefas usando expressão de busca do Todoist |
| `todoist_list_labels` | Lista etiquetas pessoais da conta |
| `todoist_list_comments` | Lista comentários de uma tarefa ou projeto |

### Escrita (somente com `WithEnableWriteTools(true)`)

| Ferramenta | Descrição |
| --- | --- |
| `todoist_create_task` | Cria uma nova tarefa |
| `todoist_update_task` | Atualiza título, descrição, etiquetas, prioridade ou prazo |
| `todoist_close_task` | Marca uma tarefa como concluída |
| `todoist_reopen_task` | Reabre uma tarefa concluída |
| `todoist_create_project` | Cria um novo projeto |
| `todoist_create_comment` | Cria um comentário em uma tarefa ou projeto |

## Licença

Distribuído sob a licença MIT. Veja [LICENSE](../../../LICENSE).

