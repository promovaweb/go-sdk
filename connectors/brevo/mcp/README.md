# Brevo MCP (`github.com/promovaweb/go-sdk/connectors/brevo/mcp`)

Servidor MCP isolado do conector Brevo, construído sobre `github.com/promovaweb/go-sdk/runtime/mcp` para consultar conta, contatos, listas, pastas, templates, campanhas de e-mail, remetentes e enviar e-mails transacionais diretamente no seu assistente de IA.

## Segurança por padrão (fail-closed)

- **Somente leitura por padrão**: ferramentas de escrita e envio ficam desligadas por padrão e só são registradas quando `brevomcp.WithEnableWriteTools(true)` é informado explicitamente.
- **Proteção de credenciais**: erros HTTP da API Brevo são traduzidos para mensagens seguras e nunca vazam o cabeçalho `api-key` ou chaves de API.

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
go get github.com/promovaweb/go-sdk/connectors/brevo/mcp
```

## Uso básico

```go
package main

import (
	"context"
	"log"

	brevo "github.com/promovaweb/go-sdk/connectors/brevo"
	brevomcp "github.com/promovaweb/go-sdk/connectors/brevo/mcp"
)

func main() {
	client, err := brevo.NewClientFromEnv()
	if err != nil {
		log.Fatal(err)
	}

	// Perfil padrão somente leitura (fail-closed).
	// Para habilitar escrita, passe brevomcp.WithEnableWriteTools(true).
	srv, err := brevomcp.NewServer(client)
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
| `brevo_get_account` | Obtém detalhes da conta Brevo e plano |
| `brevo_list_contacts` | Lista contatos com filtros e paginação |
| `brevo_get_contact` | Obtém detalhes de um contato por e-mail ou ID |
| `brevo_list_lists` | Lista listas de contatos |
| `brevo_get_list` | Obtém detalhes de uma lista por ID |
| `brevo_list_folders` | Lista pastas de contatos |
| `brevo_list_templates` | Lista templates de e-mail transacional |
| `brevo_get_template` | Obtém detalhes de um template por ID |
| `brevo_list_email_campaigns` | Lista campanhas de e-mail marketing |
| `brevo_get_email_campaign` | Obtém detalhes de uma campanha de e-mail |
| `brevo_list_senders` | Lista remetentes verificados da conta |

### Escrita (somente com `WithEnableWriteTools(true)`)

| Ferramenta | Descrição |
| --- | --- |
| `brevo_create_contact` | Cria ou atualiza um contato |
| `brevo_update_contact` | Atualiza atributos e listas de um contato |
| `brevo_add_contacts_to_list` | Adiciona contatos a uma lista |
| `brevo_remove_contacts_from_list` | Remove contatos de uma lista |
| `brevo_create_list` | Cria uma nova lista de contatos em uma pasta |
| `brevo_send_transactional_email` | Envia um e-mail transacional |

## Licença

Distribuído sob a licença MIT. Veja [LICENSE](../../../LICENSE).

