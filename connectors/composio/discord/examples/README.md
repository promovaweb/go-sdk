# Exemplos — Discord SDK para Go, pelo Composio

Todos os exemplos leem `COMPOSIO_API_KEY` e a conta conectada correspondente (`COMPOSIO_DISCORDBOT_CONNECTED_ACCOUNT_ID` ou `COMPOSIO_DISCORD_CONNECTED_ACCOUNT_ID`). Exemplos que escrevem no Discord exigem `COMPOSIO_CONFIRM_WRITE=yes`.

| Exemplo | Tipo | O que demonstra |
| --- | --- | --- |
| [announcement-thread](announcement-thread/main.go) | Escrita | Publicar anúncio com embed (`SendMessage`) e abrir tópico de discussão (`OpenThread`) |
| [channel-history](channel-history/main.go) | Leitura | Ler histórico de um canal em ordem cronológica (`ReadChannelHistory`) |
| [list-servers-channels](list-servers-channels/main.go) | Leitura | Listar servidores do usuário (`user.ListGuilds`) e canais do servidor do bot (`bot.ListChannels`) |
| [webhook-alert](webhook-alert/main.go) | Escrita | Enviar alerta por webhook oficial do Discord com `Secret` (`SendWebhook`) |
| [direct-message](direct-message/main.go) | Escrita | Enviar mensagem direta 1-para-1 pelo bot (`SendDirectMessage`) |

## Como executar

```bash
export COMPOSIO_API_KEY="sua-chave-composio"
export COMPOSIO_DISCORDBOT_CONNECTED_ACCOUNT_ID="ca_seu_bot"

# Leitura:
DISCORD_CHANNEL_ID="111111111111111111" go run ./examples/channel-history

# Escrita (exige confirmação):
COMPOSIO_CONFIRM_WRITE=yes DISCORD_CHANNEL_ID="111111111111111111" go run ./examples/announcement-thread
```
