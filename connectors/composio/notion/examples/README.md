# Exemplos do Notion SDK para Go

Cinco exemplos curtos e executáveis para testar o pacote contra uma conta Notion conectada no Composio.

## Variáveis de ambiente

Defina as variáveis da Composio antes de rodar qualquer exemplo:

```bash
export COMPOSIO_API_KEY="sua-chave-composio"
export COMPOSIO_NOTION_CONNECTED_ACCOUNT_ID="ca_sua_conta"
```

Exemplos que escrevem no Notion exigem confirmação explícita:

```bash
export COMPOSIO_CONFIRM_WRITE="yes"
```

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

## Lista de exemplos

| Pasta | O que faz | Variáveis extras | Escrita? |
| --- | --- | --- | --- |
| `markdown-note` | Cria uma página com Markdown e lê o conteúdo em Markdown | `NOTION_PARENT_PAGE_ID` | Sim |
| `crm-upsert` | Faz upsert de um lead em uma base de dados sem duplicar | `NOTION_DATABASE_ID` | Sim |
| `natural-language-row` | Cria uma linha em uma base a partir de uma frase solta | `NOTION_DATABASE_ID` | Sim |
| `task-webhook-sync` | Busca páginas recentes ou lê uma página após evento de webhook | `NOTION_PAGE_ID` ou `NOTION_SEARCH_QUERY` | Não |
| `tech-docs` | Cria uma página técnica com bloco de código e tabela | `NOTION_PARENT_PAGE_ID` | Sim |

## Como executar

A partir da raiz do repositório:

```bash
go run ./examples/task-webhook-sync
```

Para os exemplos de escrita:

```bash
COMPOSIO_CONFIRM_WRITE=yes NOTION_PARENT_PAGE_ID="59833787-2cf9-4fdf-8782-e53db20768a5" \
  go run ./examples/markdown-note
```

