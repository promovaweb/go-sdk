# HubSpot MCP (`github.com/promovaweb/go-sdk/connectors/hubspot/mcp`)

Servidor MCP isolado do conector HubSpot, construído sobre `github.com/promovaweb/go-sdk/runtime/mcp` para consultar e gerenciar contatos, empresas, negócios, pipelines, owners, propriedades e associações do HubSpot CRM diretamente no seu assistente de IA.

## Segurança por padrão (fail-closed)

- **Somente leitura por padrão**: ferramentas de escrita e mutação ficam desligadas por padrão e só são registradas quando `hubspotmcp.WithEnableWriteTools(true)` é informado explicitamente.
- **Proteção de credenciais**: erros HTTP da API do HubSpot são traduzidos em respostas seguras sem nunca vazar `HUBSPOT_ACCESS_TOKEN` ou cabeçalhos `Authorization`.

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
go get github.com/promovaweb/go-sdk/connectors/hubspot/mcp
```

## Uso básico

```go
package main

import (
	"context"
	"log"

	hubspot "github.com/promovaweb/go-sdk/connectors/hubspot"
	hubspotmcp "github.com/promovaweb/go-sdk/connectors/hubspot/mcp"
)

func main() {
	client, err := hubspot.NewClientFromEnv()
	if err != nil {
		log.Fatal(err)
	}

	// Perfil padrão somente leitura (fail-closed).
	// Para habilitar escrita, passe hubspotmcp.WithEnableWriteTools(true).
	srv, err := hubspotmcp.NewServer(client)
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
| `hubspot_list_contacts` | Lista contatos do CRM com filtros e paginação |
| `hubspot_get_contact` | Obtém um contato por ID ou propriedade única |
| `hubspot_list_companies` | Lista empresas do CRM com filtros e paginação |
| `hubspot_get_company` | Obtém uma empresa por ID ou propriedade única |
| `hubspot_list_deals` | Lista negócios do CRM com filtros e paginação |
| `hubspot_get_deal` | Obtém um negócio por ID ou propriedade única |
| `hubspot_list_pipelines` | Lista pipelines e estágios de um tipo de objeto |
| `hubspot_list_owners` | Lista owners do CRM com filtro opcional por email |
| `hubspot_list_properties` | Lista definições de propriedades de um tipo de objeto |
| `hubspot_list_associations` | Lista associações entre registros do CRM |

### Escrita (somente com `WithEnableWriteTools(true)`)

| Ferramenta | Descrição |
| --- | --- |
| `hubspot_create_contact` | Cria um novo contato no CRM |
| `hubspot_update_contact` | Atualiza propriedades de um contato existente |
| `hubspot_create_company` | Cria uma nova empresa no CRM |
| `hubspot_create_deal` | Cria um novo negócio no CRM |
| `hubspot_update_deal` | Atualiza propriedades de um negócio existente |
| `hubspot_create_association` | Cria uma associação padrão entre dois registros |

## Licença

Distribuído sob a licença MIT. Veja [LICENSE](../../../LICENSE).

