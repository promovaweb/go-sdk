# Exemplos executáveis

Cinco programas curtos em Go para testar os fluxos principais do pacote `docs`.

## Configuração comum

```bash
export COMPOSIO_API_KEY="sua-chave-composio"
export COMPOSIO_GOOGLEDOCS_CONNECTED_ACCOUNT_ID="ca_sua_conta"
```

Exemplos que criam ou alteram documentos exigem confirmação explícita:

```bash
export COMPOSIO_CONFIRM_WRITE=yes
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

## Como executar cada exemplo

| Pasta | O que faz | Escreve? | Variáveis extras |
| --- | --- | --- | --- |
| `markdown-to-doc` | Cria um Google Doc formatado a partir de Markdown (`CreateFromMarkdown`) | Sim | `GOOGLEDOCS_TITLE` (opcional) |
| `proposal-template` | Copia um modelo e preenche `{{cliente}}`, `{{valor}}` e `{{prazo}}` (`FillTemplate`) | Sim | `GOOGLEDOCS_TEMPLATE_ID`, `GOOGLEDOCS_TITLE` (opcional) |
| `export-pdf` | Exporta um documento em PDF (`ExportPDF`) | Não | `GOOGLEDOCS_DOCUMENT_ID`, `GOOGLEDOCS_PDF_OUT` (opcional) |
| `table-report` | Cria e preenche uma tabela e acrescenta uma nota ao final (`CreateAndPopulateTable`, `AppendText`) | Sim | `GOOGLEDOCS_DOCUMENT_ID` |
| `check-placeholders` | Lê o texto simples e confere se restam marcadores `{{...}}` (`ReadText`) | Não | `GOOGLEDOCS_DOCUMENT_ID` |

Exemplos de execução:

```bash
# 1. Markdown para Google Doc
COMPOSIO_CONFIRM_WRITE=yes go run ./examples/markdown-to-doc

# 2. Preencher modelo de proposta
COMPOSIO_CONFIRM_WRITE=yes GOOGLEDOCS_TEMPLATE_ID="id-do-modelo" go run ./examples/proposal-template

# 3. Exportar em PDF
GOOGLEDOCS_DOCUMENT_ID="id-do-documento" go run ./examples/export-pdf

# 4. Relatório com tabela automática
COMPOSIO_CONFIRM_WRITE=yes GOOGLEDOCS_DOCUMENT_ID="id-do-documento" go run ./examples/table-report

# 5. Conferir marcadores pendentes
GOOGLEDOCS_DOCUMENT_ID="id-do-documento" go run ./examples/check-placeholders
```

