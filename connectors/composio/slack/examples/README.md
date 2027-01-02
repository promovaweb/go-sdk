# Exemplos executáveis

Cada pasta contém um programa curto pronto para rodar contra uma conta Slack conectada na Composio.

> **Atenção:** este toolkit opera com **User Token** e age **como a pessoa conectada**, não como bot. Todo exemplo que envia mensagem, agenda, altera lista ou sobe arquivo exige `COMPOSIO_CONFIRM_WRITE=yes`.

## Pré-requisitos

```bash
export COMPOSIO_API_KEY="sua-chave-composio"
export COMPOSIO_SLACK_CONNECTED_ACCOUNT_ID="ca_sua_conta"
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

## Como rodar cada exemplo

| Exemplo | Tipo | Comando |
| --- | --- | --- |
| [thread-summary](thread-summary/main.go) | Leitura (+ escrita opcional) | `SLACK_CHANNEL_ID=C123 SLACK_THREAD_TS=1700000000.000001 go run ./examples/thread-summary` |
| [schedule-reminder](schedule-reminder/main.go) | Escrita | `COMPOSIO_CONFIRM_WRITE=yes SLACK_CHANNEL_ID=C123 go run ./examples/schedule-reminder` |
| [search-decisions](search-decisions/main.go) | Leitura | `SLACK_SEARCH_QUERY="decisão in:#geral" go run ./examples/search-decisions` |
| [slack-list-update](slack-list-update/main.go) | Leitura (+ escrita opcional) | `SLACK_LIST_ID=F123 go run ./examples/slack-list-update` |
| [upload-file](upload-file/main.go) | Escrita | `COMPOSIO_CONFIRM_WRITE=yes SLACK_CHANNEL_ID=C123 SLACK_FILE_PATH=./relatorio.pdf go run ./examples/upload-file` |

