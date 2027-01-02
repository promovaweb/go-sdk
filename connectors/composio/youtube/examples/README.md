# Exemplos do YouTube SDK para Go

Cinco exemplos curtos e executáveis sobre o pacote `youtube-go-sdk/connectors/composio`. Todos leem `COMPOSIO_API_KEY` (e opcionalmente `COMPOSIO_YOUTUBE_CONNECTED_ACCOUNT_ID`, `COMPOSIO_YOUTUBE_USER_ID` e `COMPOSIO_YOUTUBE_VERSION`) do ambiente.

Exemplos que modificam o canal exigem `COMPOSIO_CONFIRM_WRITE=yes` para evitar alterações acidentais.

| Exemplo | Tipo | Variáveis extras | Como rodar |
| --- | --- | --- | --- |
| [`video-xray`](video-xray/main.go) | Leitura | `YOUTUBE_VIDEO_IDS` (separados por vírgula) | `YOUTUBE_VIDEO_IDS=id1,id2 go run ./examples/video-xray` |
| [`upload-captions`](upload-captions/main.go) | Escrita | `COMPOSIO_CONFIRM_WRITE=yes`, `YOUTUBE_VIDEO_ID`, `YOUTUBE_CAPTION_FILE`, `YOUTUBE_CAPTION_LANGUAGE`, `YOUTUBE_CAPTION_NAME` | `COMPOSIO_CONFIRM_WRITE=yes YOUTUBE_VIDEO_ID=id1 YOUTUBE_CAPTION_FILE=legenda.srt go run ./examples/upload-captions` |
| [`moderate-comments`](moderate-comments/main.go) | Leitura / Escrita | `YOUTUBE_VIDEO_ID` (e `COMPOSIO_CONFIRM_WRITE=yes` + `YOUTUBE_REPLY_TEXT` para responder) | `YOUTUBE_VIDEO_ID=id1 go run ./examples/moderate-comments` |
| [`organize-playlist`](organize-playlist/main.go) | Escrita | `COMPOSIO_CONFIRM_WRITE=yes`, `YOUTUBE_PLAYLIST_ID`, `YOUTUBE_VIDEO_ID` | `COMPOSIO_CONFIRM_WRITE=yes YOUTUBE_PLAYLIST_ID=pl1 YOUTUBE_VIDEO_ID=id1 go run ./examples/organize-playlist` |
| [`weekly-analytics`](weekly-analytics/main.go) | Leitura | Nenhuma (usa `channel==MINE` nos últimos 7 dias) | `go run ./examples/weekly-analytics` |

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
