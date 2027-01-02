# Exemplos do Google Agenda SDK para Go, pelo Composio

Cada pasta traz um programa curto e independente para rodar direto com `go run`.

## Variáveis comuns

Antes de rodar qualquer exemplo, exporte sua chave da Composio e, se quiser fixar a conta, o ID da conta conectada:

```bash
export COMPOSIO_API_KEY="sua-chave-composio"
export COMPOSIO_GOOGLECALENDAR_CONNECTED_ACCOUNT_ID="ca_sua_conta"
```

Exemplos que criam ou alteram eventos exigem também `COMPOSIO_CONFIRM_WRITE=yes`.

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
| [Achar 3 horários livres](free-slots/main.go) | Leitura | `go run ./examples/free-slots` |
| [Agendamento em linguagem natural](quick-add/main.go) | Escrita | `COMPOSIO_CONFIRM_WRITE=yes GOOGLECALENDAR_QUICK_ADD_TEXT="Alinhamento amanhã às 15h" go run ./examples/quick-add` |
| [Resumo matinal de reuniões](morning-summary/main.go) | Leitura | `GOOGLECALENDAR_TIMEZONE="America/Sao_Paulo" go run ./examples/morning-summary` |
| [Reagendar em lote](batch-reschedule/main.go) | Escrita | `COMPOSIO_CONFIRM_WRITE=yes GOOGLECALENDAR_EVENT_IDS="evt_1,evt_2" go run ./examples/batch-reschedule` |
| [Auditoria de compartilhamento](acl-audit/main.go) | Leitura | `GOOGLECALENDAR_CALENDAR_ID="primary" go run ./examples/acl-audit` |

