# Driver da Orkesio para `infra/notify`

O pacote `notifyorkesio` (`github.com/promovaweb/go-sdk/infra/notify/driver/orkesio`) implementa a interface `notify.Channel` sobre a API da Orkesio (`*.orkesio.dev`), utilizando `connectors/orkesio` com autenticação por headers `token` e `inboxid`.

## Arquitetura

- **`Config`**: recebe `*orkesio.Client` (obrigatório), `DefaultNumber` (destinatário padrão opcional) e `Name` (padrão `"orkesio"`).
- **`Channel`**: adapta `*orkesio.Client` para `notify.Channel`, formatando severidade, título (`Subject`) e corpo (`Body`) em texto pronto para envio via `Messages.Send` (`POST /messages`, `type: "text"`).
- **Zero dependências externas**: depende apenas de `infra/notify` e `connectors/orkesio`.

## Resolução do Destinatário

A ordem de resolução para cada disparo é:

1. `Notification.Metadata["phone"]`
2. `Notification.Metadata["number"]`
3. `Recipient.Phone`
4. `Recipient.Address[channelName]`, `Recipient.Address["orkesio"]` ou `Recipient.Address["whatsapp"]`
5. `Config.DefaultNumber`

Caso nenhum destino esteja presente, retorna `ErrMissingRecipient`.

## Exemplo com `notify.Router`

```go
client, err := orkesio.NewClient(
	orkesio.WithBaseURL("https://sua-instancia.orkesio.dev"),
	orkesio.WithToken(orkesio.NewSecret(os.Getenv("ORKESIO_TOKEN"))),
	orkesio.WithInboxID(os.Getenv("ORKESIO_INBOX_ID")),
)
if err != nil {
	return err
}

ch, err := notifyorkesio.New(notifyorkesio.Config{
	Client:        client,
	DefaultNumber: "5511999990000",
})
if err != nil {
	return err
}

router, err := notify.NewRouter(ch)
if err != nil {
	return err
}
```

## Segurança

- A autenticação na Orkesio utiliza `orkesio.Secret` nos headers `token` e `inboxid`.
- Erros HTTP da API (como `401 Unauthorized`) são sanitizados pelo driver, garantindo que o token nunca vaze em mensagens de erro.
