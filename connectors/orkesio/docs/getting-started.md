# Primeiros passos

O `orkesio-sdk-go` é o SDK da Promovaweb para integrar a API nova da Orkesio
(`https://{subdomain}.orkesio.dev`, contrato OpenAPI `3.1.8`) em Go.

## Requisitos

- Go `1.26.0` ou mais novo.
- Server URL da sua conta na Orkesio (`https://<subdominio>.orkesio.dev`),
  obtido no painel `app.orkesio.com`.
- Token da inbox (`token`) e identificador da inbox (`inboxid`), ou
  `admintoken` para rotas administrativas.

## Instalação

```bash
go get github.com/promovaweb/go-sdk/connectors/orkesio
```

## Exemplo mínimo

```go
client, err := orkesio.NewClient(
	orkesio.WithBaseURL("https://sua-conta.orkesio.dev"),
	orkesio.WithToken(orkesio.NewSecret(token)),
	orkesio.WithInboxID(inboxID),
)
if err != nil {
	return err
}

msg, _, err := client.Messages.Send(ctx, orkesio.SendMessageParams{
	To:   "5511999990001",
	Type: "text",
	Text: "Olá!",
})
```

A resposta de `Messages.Send` retorna `status: "queued"` por padrão: a mensagem
entrou na fila da inbox e ainda não foi entregue. Acompanhe a confirmação pelos
eventos `message.sent` / `message.status` ou consultando `Messages.List`.
