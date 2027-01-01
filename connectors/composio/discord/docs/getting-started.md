# Primeiros passos

Este pacote oferece dois clientes tipados no mesmo pacote Go `discord`, correspondendo aos dois toolkits oficiais do Discord na Composio:

- **`*BotClient`** (toolkit `discordbot`, 169 ferramentas): opera como o **bot instalado em um servidor** (enviar mensagens e embeds, responder, abrir tópicos, enviar DM, ler histórico, listar canais, disparar webhooks e moderar).
- **`*UserClient`** (toolkit `discord`, 28 ferramentas + gatilho `TriggerNewMessage`): opera como a **pessoa conectada via OAuth2** (perfil, lista de servidores do usuário, conexões externas e permissões).

## Instalação

```bash
go get github.com/promovaweb/go-sdk/connectors/composio/discord@latest
```

## Início rápido com variáveis de ambiente

```go
bot, err := discord.NewBotClientFromEnv()
if err != nil {
	log.Fatal(err)
}

msg, err := bot.SendMessage(ctx, discord.SendMessageRequest{
	ChannelID: "111111111111111111",
	Content:   "Olá da Promovaweb!",
})
```

## Compartilhando uma única conexão Composio

```go
base, err := composio.NewClientFromEnv()
if err != nil {
	log.Fatal(err)
}

bot, err := discord.NewBotClient(base, discord.WithBotConnectedAccountID("ca_bot"))
user, err := discord.NewUserClient(base, discord.WithUserConnectedAccountID("ca_user"))
```
