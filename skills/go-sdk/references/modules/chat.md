# Usar `modules/chat`

O módulo `github.com/promovaweb/go-sdk/modules/chat` fornece um motor headless de chat e atendimento omnichannel multi-tenant (WhatsApp, Instagram, Web e canais customizados) com `Provider` plugável, sincronização opcional de contatos e eventos SSE via `runtime/events`.

## Instalação

```bash
go get github.com/promovaweb/go-sdk/modules/chat
```

## Fluxo Padrão

1. Anexe o tenant ativo no contexto com `tenant.WithTenant`.
2. Instancie `chat.NewService(store, chat.WithEventBus(bus), chat.WithContactSync(fn))`.
3. Crie inboxes (`CreateInbox`) e registre adaptadores de canal com `RegisterProvider(inboxID, provider)`.
4. Faça ingestão de conversas e mensagens com `UpsertConversation` e `ReceiveMessage` (idempotentes por `ExternalID`).
5. Envie respostas com `SendMessage`, registre notas privadas com `AddInternalNote` e gerencie atendimento com `MarkRead`, `Assign`, `UpdateStatus` e `EmitPresence`.
6. Exponha tempo real HTTP com `events.SSEHandler(bus, "chat.*")`.

```go
bus := events.NewBus()
defer bus.Close()

svc := chat.NewService(chat.NewMemoryStore(), chat.WithEventBus(bus))
ctx, err := tenant.WithTenant(context.Background(), "acme")
if err != nil {
	return err
}

inb, err := svc.CreateInbox(ctx, chat.Inbox{
	Name:    "WhatsApp",
	Channel: chat.ChannelWhatsApp,
})
if err != nil {
	return err
}

conv, _, err := svc.UpsertConversation(ctx, chat.Conversation{
	InboxID:    inb.ID,
	ExternalID: "5511999991111@s.whatsapp.net",
	Participant: chat.Participant{
		ExternalID: "5511999991111@s.whatsapp.net",
		Name:       "Maria",
		Phone:      "+55 (11) 99999-1111",
	},
})
if err != nil {
	return err
}

_, _, err = svc.ReceiveMessage(ctx, chat.Message{
	ConversationID: conv.ID,
	ExternalID:     "wamid-1",
	Body:           "Olá!",
})
```

## Regras Práticas

- **Fail-closed**: nunca chame `Service` sem tenant no contexto; o serviço retorna `tenant.ErrMissingTenant`.
- **Idempotência**: sempre informe `ExternalID` em `UpsertConversation` e `ReceiveMessage` ao processar webhooks.
- **Notas internas**: use `AddInternalNote` para comentários da equipe; elas nunca disparam `Provider.SendText`.
- **Vínculo com contatos**: conecte `modules/contacts` passando uma `ContactSyncFunc` em `WithContactSync` sem acoplar os módulos.
