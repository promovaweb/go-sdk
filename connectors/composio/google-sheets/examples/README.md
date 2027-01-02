# Exemplos executáveis

Cada pasta contém um programa curto para uma tarefa comum no Google Planilhas pelo Composio.

## Variáveis de ambiente

Configure as variáveis obrigatórias antes de executar:

```bash
export COMPOSIO_API_KEY="sua-chave-composio"
export COMPOSIO_GOOGLESHEETS_CONNECTED_ACCOUNT_ID="ca_sua_conta_google_sheets"
export GOOGLESHEETS_SPREADSHEET_ID="id-da-sua-planilha"
export GOOGLESHEETS_SHEET_NAME="Vendas"
export GOOGLESHEETS_SHEET_ID="0"
```

Exemplos que escrevem na planilha exigem confirmação explícita:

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

## Como executar cada exemplo

| Exemplo | Tipo | Comando |
| --- | --- | --- |
| [upsert-customers](upsert-customers/main.go) — Upsert por e-mail sem duplicar linhas | Escrita (`COMPOSIO_CONFIRM_WRITE=yes`) | `go run ./examples/upsert-customers` |
| [query-sales](query-sales/main.go) — Consulta SQL SELECT direto na aba | Leitura | `go run ./examples/query-sales` |
| [export-pdf-report](export-pdf-report/main.go) — Exportar aba em PDF paisagem ajustado à largura | Leitura | `go run ./examples/export-pdf-report` |
| [monitor-metric-trigger](monitor-metric-trigger/main.go) — Soma de coluna com cliente compartilhado e referência de gatilho | Leitura | `go run ./examples/monitor-metric-trigger` |
| [clean-and-sort](clean-and-sort/main.go) — Localizar/substituir padrões e ordenar a tabela | Escrita (`COMPOSIO_CONFIRM_WRITE=yes`) | `go run ./examples/clean-and-sort` |

