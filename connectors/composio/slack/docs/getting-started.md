# Primeiros passos

O pacote `slack` (`github.com/promovaweb/go-sdk/connectors/composio/slack`) executa todas as 176 ações do toolkit **Slack** da [Composio](https://composio.dev) sobre o cliente base [composio-sdk-go](https://github.com/promovaweb/go-sdk/connectors/composio).

> **Importante — age como a pessoa, não como bot:** o toolkit `slack` na Composio usa **User Token** (OAuth de usuário). Toda mensagem enviada, arquivo compartilhado, reação ou ação administrativa acontece em nome da **pessoa conectada**, com as permissões dela no workspace. Para operar como bot, use um app de bot (`slackbot` na Composio).

## Instalação

Requer Go 1.26.0 ou mais novo:

```bash
go get github.com/promovaweb/go-sdk/connectors/composio/slack@latest
```

## Configuração por variáveis de ambiente

Defina a chave da Composio e o identificador da conta conectada:

```bash
export COMPOSIO_API_KEY="sua-chave-composio"
export COMPOSIO_SLACK_CONNECTED_ACCOUNT_ID="ca_sua_conta"
```

Variáveis opcionais:

- `COMPOSIO_SLACK_USER_ID`: usuário final na Composio.
- `COMPOSIO_SLACK_VERSION`: substitui a versão fixada `DefaultVersion` (`"20261211_01"`).

## Criando o cliente

### Início rápido com `NewClientFromEnv`

```go
client, err := slack.NewClientFromEnv()
if err != nil {
	log.Fatal(err)
}
```

### Compartilhando um `*composio.Client` com outros toolkits

```go
base, err := composio.NewClientFromEnv()
if err != nil {
	log.Fatal(err)
}

client, err := slack.NewClient(
	base,
	slack.WithConnectedAccountID("ca_sua_conta"),
	slack.WithUserID("usr_seu_usuario"),
)
if err != nil {
	log.Fatal(err)
}
```

## Próximos passos

- [Conectar conta no Composio](connect-account.md)
- [Mensagens, threads, busca e arquivos](messages-and-files.md)
- [Exemplos executáveis](../examples/README.md)
