# Conectar contas no Composio

O Discord na Composio usa **duas conexões separadas**, com conta conectada, versão e variáveis de ambiente próprias:

| Cliente | Toolkit | Como age | Variáveis de ambiente |
| --- | --- | --- | --- |
| `*BotClient` | `discordbot` | Bot instalado em um servidor | `COMPOSIO_DISCORDBOT_CONNECTED_ACCOUNT_ID`, `COMPOSIO_DISCORDBOT_USER_ID`, `COMPOSIO_DISCORDBOT_VERSION` |
| `*UserClient` | `discord` | Pessoa autenticada via OAuth2 | `COMPOSIO_DISCORD_CONNECTED_ACCOUNT_ID`, `COMPOSIO_DISCORD_USER_ID`, `COMPOSIO_DISCORD_VERSION` |

Ambas compartilham `COMPOSIO_API_KEY` (e opcionalmente `COMPOSIO_BASE_URL` e `COMPOSIO_TIMEOUT`) lidas pelo `composio-sdk-go`.

## Observações importantes

- **Servidor do bot:** uma conexão `discordbot` atua no servidor onde o bot foi instalado (`bot.ConnectedGuild(ctx, ...)`). A ferramenta legada `DISCORDBOT_LIST_MY_GUILDS` é obsoleta no bot; para listar todos os servidores de uma pessoa, use `user.ListGuilds(ctx, ...)`.
- **Mensagens diretas (DM):** `bot.SendDirectMessage` usa `DISCORDBOT_CREATE_DM`, que exige um aplicativo Discord próprio configurado na Composio — DMs não ficam disponíveis no bot gerenciado padrão da Composio.
- **Conteúdo do histórico:** para ler o campo `Content` em `bot.ReadChannelHistory`, o bot precisa da permissão `READ_MESSAGE_HISTORY` no canal e do intent privilegiado `MESSAGE_CONTENT` ativado no Discord Developer Portal; sem ele, o Discord devolve mensagens com `Content` vazio mesmo em chamadas bem-sucedidas.
