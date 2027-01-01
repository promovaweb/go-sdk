# Arquitetura

O pacote `discord` encapsula os dois toolkits Discord da Composio sobre uma única dependência (`github.com/promovaweb/go-sdk/connectors/composio`):

- **`client.go` e `env.go`:** definem `*BotClient` (`discordbot`, 169 ferramentas) e `*UserClient` (`discord`, 28 ferramentas + `TriggerNewMessage`) com opções, versões fixadas e variáveis de ambiente isoladas.
- **`tools_bot.go` e `tools_user.go`:** métodos tipados e constantes de slug gerados a partir dos catálogos oficiais (`Slug*`/`*Params` para bot e `SlugUser*`/`User*Params` para usuário, eliminando colisões no mesmo pacote).
- **`helpers.go`:** atalhos de mensagens, respostas, tópicos, DMs, histórico cronológico e servidores/canais, com validação de snowflakes (`uint64` sem `float64`), contagem de code points Unicode e `MentionPolicy` seguro.
- **`webhooks_moderation.go`:** `SendWebhook` (hosts oficiais Discord + redação de segredos) e moderação/exclusão com confirmação explícita.
- **`secret.go` e `errors.go`:** tipo protegido `Secret`, redação de URLs/tokens de webhook e classificação de `*ProviderError`.
