# Exemplos — Discord SDK para Go, pelo Composio

Todos os exemplos leem `COMPOSIO_API_KEY` e a conta conectada correspondente (`COMPOSIO_DISCORDBOT_CONNECTED_ACCOUNT_ID` ou `COMPOSIO_DISCORD_CONNECTED_ACCOUNT_ID`). Exemplos que escrevem no Discord exigem `COMPOSIO_CONFIRM_WRITE=yes`.

| Exemplo | Tipo | O que demonstra |
| --- | --- | --- |
| [announcement-thread](announcement-thread/main.go) | Escrita | Publicar anúncio com embed (`SendMessage`) e abrir tópico de discussão (`OpenThread`) |
| [channel-history](channel-history/main.go) | Leitura | Ler histórico de um canal em ordem cronológica (`ReadChannelHistory`) |
| [list-servers-channels](list-servers-channels/main.go) | Leitura | Listar servidores do usuário (`user.ListGuilds`) e canais do servidor do bot (`bot.ListChannels`) |
| [webhook-alert](webhook-alert/main.go) | Escrita | Enviar alerta por webhook oficial do Discord com `Secret` (`SendWebhook`) |
| [direct-message](direct-message/main.go) | Escrita | Enviar mensagem direta 1-para-1 pelo bot (`SendDirectMessage`) |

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

## Como executar

```bash
export COMPOSIO_API_KEY="sua-chave-composio"
export COMPOSIO_DISCORDBOT_CONNECTED_ACCOUNT_ID="ca_seu_bot"

# Leitura:
DISCORD_CHANNEL_ID="111111111111111111" go run ./examples/channel-history

# Escrita (exige confirmação):
COMPOSIO_CONFIRM_WRITE=yes DISCORD_CHANNEL_ID="111111111111111111" go run ./examples/announcement-thread
```

