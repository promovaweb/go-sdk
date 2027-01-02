# Exemplos de uso do Meta Ads SDK para Go

Todos os exemplos leem `COMPOSIO_API_KEY` (e opcionalmente `COMPOSIO_METAADS_CONNECTED_ACCOUNT_ID`) do ambiente. Exemplos que alteram dados ou criam recursos exigem `COMPOSIO_CONFIRM_WRITE=yes`.

| Exemplo | Tipo | Descrição | Comando |
| --- | --- | --- | --- |
| [relatorio-cpa-roas](relatorio-cpa-roas/main.go) | Leitura | Puxa métricas dos últimos 7 dias com a atribuição configurada na conta. | `METAADS_ACCOUNT_ID=act_123 go run ./examples/relatorio-cpa-roas` |
| [guardiao-verba](guardiao-verba/main.go) | Escrita | Pausa um anúncio específico com `PauseObject`. | `COMPOSIO_CONFIRM_WRITE=yes METAADS_AD_ID=456 go run ./examples/guardiao-verba` |
| [campanha-pausada](campanha-pausada/main.go) | Escrita | Cria campanha e conjunto em `PAUSED` e exibe a prévia de ativação (`DryRun: true`). | `COMPOSIO_CONFIRM_WRITE=yes METAADS_ACCOUNT_ID=act_123 go run ./examples/campanha-pausada` |
| [simulador-publico](simulador-publico/main.go) | Leitura | Estima alcance de uma segmentação no Brasil sem criar anúncios. | `METAADS_ACCOUNT_ID=act_123 go run ./examples/simulador-publico` |
| [coletor-leads](coletor-leads/main.go) | Leitura | Baixa contatos paginados de um formulário de leads com proteção de PII no log. | `METAADS_LEAD_FORM_ID=789 go run ./examples/coletor-leads` |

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
