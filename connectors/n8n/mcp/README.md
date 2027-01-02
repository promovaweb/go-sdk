# n8n MCP (`github.com/promovaweb/go-sdk/connectors/n8n/mcp`)

Servidor MCP isolado do conector n8n, construído sobre `github.com/promovaweb/go-sdk/runtime/mcp` para consultar workflows, execuções, tags, projetos, metadados de credenciais e variáveis do n8n diretamente no seu assistente de IA.

## Segurança por padrão (fail-closed)

- **Somente leitura por padrão**: ferramentas de escrita e mutação ficam desligadas por padrão e só são registradas quando `n8nmcp.WithEnableWriteTools(true)` é informado explicitamente.
- **Proteção de segredos**: valores de variáveis são mascarados (`[REDACTED]`), credenciais expõem apenas metadados e erros HTTP da API nunca vazam `X-N8N-API-KEY`.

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
go get github.com/promovaweb/go-sdk/connectors/n8n/mcp
```

## Uso básico

```go
package main

import (
	"context"
	"log"

	n8n "github.com/promovaweb/go-sdk/connectors/n8n"
	n8nmcp "github.com/promovaweb/go-sdk/connectors/n8n/mcp"
)

func main() {
	client, err := n8n.NewClientFromEnv()
	if err != nil {
		log.Fatal(err)
	}

	// Perfil padrão somente leitura (fail-closed).
	// Para habilitar escrita, passe n8nmcp.WithEnableWriteTools(true).
	srv, err := n8nmcp.NewServer(client)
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
| `n8n_list_workflows` | Lista workflows com filtros opcionais e paginação |
| `n8n_get_workflow` | Obtém detalhes de um workflow por ID |
| `n8n_list_executions` | Lista execuções com filtros por workflow, status e projeto |
| `n8n_get_execution` | Obtém metadados e status de uma execução por ID |
| `n8n_list_tags` | Lista tags da instância |
| `n8n_list_projects` | Lista projetos da instância |
| `n8n_list_credentials` | Lista metadados de credenciais sem segredos |
| `n8n_list_variables` | Lista variáveis com valores mascarados |

### Escrita (somente com `WithEnableWriteTools(true)`)

| Ferramenta | Descrição |
| --- | --- |
| `n8n_publish_workflow` | Publica um workflow |
| `n8n_unpublish_workflow` | Despublica um workflow |
| `n8n_activate_workflow` | Ativa um workflow (compatível com v2) |
| `n8n_deactivate_workflow` | Desativa um workflow (compatível com v2) |
| `n8n_retry_execution` | Reexecuta uma execução com falha |
| `n8n_stop_execution` | Interrompe uma execução em andamento |
| `n8n_create_tag` | Cria uma nova tag |
| `n8n_update_tag` | Renomeia uma tag existente |

## Licença

Distribuído sob a licença MIT. Veja [LICENSE](../../../LICENSE).

