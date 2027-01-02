# Exemplos executáveis

Cinco programas curtos em Go para testar o pacote `facebook` contra uma Página do Facebook conectada na Composio.

## Variáveis comuns

Configure antes de rodar qualquer exemplo:

```bash
export COMPOSIO_API_KEY="sua-chave-composio"
export COMPOSIO_FACEBOOK_CONNECTED_ACCOUNT_ID="ca_..."
export FACEBOOK_PAGE_ID="123456789012345"
```

Exemplos que publicam, comentam, remarcam ou criam Reel exigem confirmação explícita:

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

## Como rodar

| Exemplo | O que faz | Escrita? | Comando |
| --- | --- | --- | --- |
| `carousel-post` | Publica carrossel de fotos por URL pública | Sim (`COMPOSIO_CONFIRM_WRITE=yes`) | `FACEBOOK_PHOTO_URLS="https://.../1.jpg,https://.../2.jpg" go run ./examples/carousel-post` |
| `scheduled-queue` | Lista posts agendados e opcionalmente remarca um | Opcional (`COMPOSIO_CONFIRM_WRITE=yes`) | `go run ./examples/scheduled-queue` |
| `comment-monitor` | Lê comentários de um post e opcionalmente responde | Opcional (`COMPOSIO_CONFIRM_WRITE=yes`) | `FACEBOOK_POST_ID="123_456" go run ./examples/comment-monitor` |
| `weekly-metrics` | Puxa métricas semanais da Página e dos 5 posts recentes | Não | `go run ./examples/weekly-metrics` |
| `publish-reel` | Envia vídeo hospedado como Reel em rascunho ou agendado | Sim (`COMPOSIO_CONFIRM_WRITE=yes`) | `FACEBOOK_REEL_URL="https://.../reel.mp4" go run ./examples/publish-reel` |

