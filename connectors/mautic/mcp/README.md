# Mautic MCP (`github.com/promovaweb/go-sdk/connectors/mautic/mcp`)

Servidor MCP isolado do Mautic construído sobre `github.com/promovaweb/go-sdk/runtime/mcp` e `github.com/promovaweb/go-sdk/connectors/mautic` para consultar e operar instâncias auto-hospedadas do Mautic a partir de assistentes de IA.

## Segurança por padrão (fail-closed)

- **Somente leitura por padrão**: apenas ferramentas de consulta (`ReadOnly: true`) são registradas e expostas quando `NewServer` ou `RegisterTools` é chamado sem opções adicionais.
- **Escrita opt-in**: ferramentas de mutação só são registradas quando `mauticmcp.WithEnableWriteTools(true)` é informado explicitamente.
- **Redação de credenciais**: erros HTTP da API do Mautic são propagados como `ToolError` sem expor senhas ou tokens configurados no cliente.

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

Requer Go 1.27 ou mais novo:

```bash
go get github.com/promovaweb/go-sdk/connectors/mautic/mcp
```

## Uso rápido

```go
package main

import (
	"context"
	"log"
	"os"

	"github.com/promovaweb/go-sdk/connectors/mautic"
	mauticmcp "github.com/promovaweb/go-sdk/connectors/mautic/mcp"
)

func main() {
	client, err := mautic.NewClientFromEnv()
	if err != nil {
		log.Fatal(err)
	}

	// Perfil padrão somente leitura.
	// Para habilitar escrita, passe mauticmcp.WithEnableWriteTools(true).
	srv, err := mauticmcp.NewServer(client)
	if err != nil {
		log.Fatal(err)
	}

	if err := srv.RunStdio(context.Background()); err != nil {
		log.New(os.Stderr, "", 0).Fatal(err)
	}
}
```

## Ferramentas disponíveis

### Leitura (sempre habilitadas)

| Ferramenta | Descrição |
| --- | --- |
| `mautic_users_self` | Retorna o usuário autenticado na API do Mautic |
| `mautic_contacts_list` | Lista ou busca contatos com paginação e filtros |
| `mautic_contacts_get` | Obtém um contato por ID numérico |
| `mautic_segments_list` | Lista segmentos de contatos |
| `mautic_campaigns_list` | Lista campanhas de marketing |
| `mautic_emails_list` | Lista e-mails cadastrados |
| `mautic_forms_list` | Lista formulários cadastrados |
| `mautic_tags_list` | Lista tags cadastradas |

### Escrita (`WithEnableWriteTools(true)`)

| Ferramenta | Descrição |
| --- | --- |
| `mautic_contacts_create` | Cria um novo contato |
| `mautic_contacts_update` | Atualiza parcialmente um contato existente (`PATCH`) |
| `mautic_segments_add_contact` | Adiciona um contato a um segmento |
| `mautic_segments_remove_contact` | Remove um contato de um segmento |
| `mautic_campaigns_add_contact` | Adiciona um contato a uma campanha |
| `mautic_tags_create` | Cria uma nova tag |

## Licença

MIT — veja [LICENSE](../../../LICENSE).

