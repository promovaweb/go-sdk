# Provider da Orkesio para `modules/chat`

O pacote `orkesiochat` (`github.com/promovaweb/go-sdk/modules/chat/provider/orkesio`) conecta o motor headless `modules/chat` à API da Orkesio (`*.orkesio.dev`), utilizando `connectors/orkesio` com autenticação por headers `token` e `inboxid`.

## Arquitetura

- **`Provider`**: adapta `*orkesio.Client` para a interface `chat.Provider`. Cada operação usa `client.ForInbox(inboxExternalID)` quando informado, mantendo o isolamento entre inboxes sem mutar o cliente compartilhado.
- **`Syncer`**: executa sincronização inicial (`since == nil`) e incremental (`since != nil`) de contatos, conversas e mensagens para o `chat.Service`, sem duplicar mensagens recebidas.
- **`WebhookHandler`**: recebe eventos `POST` JSON da Orkesio, valida o segredo em tempo constante (Standard Webhooks ou header `X-Webhook-Secret`) e injeta eventos no `chat.Service` exigindo tenant válido no contexto (`fail-closed`).
- **`SSEBridge`**: consome `GET /events` da Orkesio e injeta cada evento no `chat.Service`, disparando eventos em tempo real no `runtime/events.Bus` para o frontend.

## Suporte a Canais

Por padrão, `NewProvider` configura `chat.ChannelWhatsApp`. Para usar o canal Instagram assim que estiver ativo na Orkesio, passe `WithChannel(chat.ChannelInstagram)`:

```go
provider, err := orkesiochat.NewProvider(
	client,
	orkesiochat.WithChannel(chat.ChannelInstagram),
)
```

## Ponte SSE em Tempo Real

```go
bridge, err := orkesiochat.NewSSEBridge(
	svc,
	client,
	inbox.ID,
	orkesiochat.WithSSEInboxExternalID("inb_principal"),
)
if err != nil {
	log.Fatal(err)
}

// Encerra de forma limpa quando ctx for cancelado.
if err := bridge.Run(ctx); err != nil {
	log.Fatal(err)
}
```

## Segurança e Isolamento

- Todas as operações de `Syncer`, `WebhookHandler` e `SSEBridge` operam em modo `fail-closed` por tenant (`core/tenant`).
- Tokens e credenciais da Orkesio são redigidos de mensagens de erro antes de retornarem ao chamador.
