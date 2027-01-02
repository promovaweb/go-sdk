# Módulo `modules/chat`

O módulo `github.com/promovaweb/go-sdk/modules/chat` implementa um motor headless de chat e atendimento omnichannel multi-tenant (WhatsApp, Instagram, Web e canais customizados). O SDK gerencia inboxes, conversas, mensagens, notas internas, vínculo com contatos, eventos em tempo real via SSE (`runtime/events`) e o contrato plugável `Provider`.

## Instalação

```bash
go get github.com/promovaweb/go-sdk/modules/chat
```

## Garantias de Isolamento e Segurança

- **Fail-closed por tenant**: todas as operações de `Service` validam o tenant ativo via `tenant.Require(ctx)`. Sem tenant válido, retornam `tenant.ErrMissingTenant`.
- **Idempotência por `ExternalID`**: `UpsertConversation` e `ReceiveMessage` evitam duplicidades em entregas repetidas de webhooks.
- **Notas internas isoladas**: `AddInternalNote` grava mensagens com `KindNote` e `Internal: true` sem acionar o `Provider` externo.
- **Cópias defensivas**: `MemoryStore` é thread-safe (`sync.RWMutex`) e clona entidades em leituras e escritas.

## Exemplo de Uso

```go
bus := events.NewBus()
defer bus.Close()

svc := chat.NewService(
	chat.NewMemoryStore(),
	chat.WithEventBus(bus),
)

ctx, err := tenant.WithTenant(context.Background(), "acme")
if err != nil {
	log.Fatal(err)
}

inbox, err := svc.CreateInbox(ctx, chat.Inbox{
	Name:    "Instagram Oficial",
	Channel: chat.ChannelInstagram,
})
if err != nil {
	log.Fatal(err)
}

conv, _, err := svc.UpsertConversation(ctx, chat.Conversation{
	InboxID:    inbox.ID,
	ExternalID: "ig-user-42",
	Participant: chat.Participant{
		ExternalID: "ig-user-42",
		Name:       "João",
		Handle:     "@joaodev",
	},
})
if err != nil {
	log.Fatal(err)
}

_, _, err = svc.ReceiveMessage(ctx, chat.Message{
	ConversationID: conv.ID,
	ExternalID:     "ig-msg-1",
	Kind:           chat.KindStoryReply,
	Body:           "Qual o valor?",
})
```

## Operações Principais

- **Inboxes**: `CreateInbox`, `GetInbox`, `ListInboxes`, `RegisterProvider`.
- **Conversas**: `UpsertConversation`, `GetConversation`, `ListConversations` (filtros por canal, inbox, status, responsável, não lidas, busca textual e cursor).
- **Mensagens**: `ReceiveMessage`, `SendMessage`, `UpdateMessageStatus`, `AddInternalNote`, `ListMessages` (paginação por `BeforeID` e `Limit`).
- **Atendimento**: `MarkRead`, `Assign`, `UpdateStatus`, `EmitPresence`.
- **Tempo real**: eventos `chat.message.received`, `chat.message.sent`, `chat.message.status`, `chat.conversation.updated` e `chat.presence.changed` via `runtime/events.Bus` e `events.SSEHandler`.
