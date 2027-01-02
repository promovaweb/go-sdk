# Referência: `modules/chat`

Motor headless de chat e atendimento omnichannel multi-tenant (`whatsapp`, `instagram`, `web`, `custom`) com persistência SQL/memória, `LocalProvider`, handoff humano <-> IA, reações, edição, soft delete, busca, ganchos de IA, SLA, macros, expediente, CSAT e métricas.

## Instalação

```bash
go get github.com/promovaweb/go-sdk/modules/chat
```

- **Import path:** `github.com/promovaweb/go-sdk/modules/chat`
- **Dependências internas:** `core/identity`, `core/tenant`, `runtime/events`

## Quando usar e integrações

Use para caixas de entrada unificadas, chat web standalone ou atendimento híbrido humano + IA.

- **`runtime/events`**: exponha eventos `chat.*` em tempo real via `events.SSEHandler(bus, "chat.*")`.
- **`modules/crm`**: vincule `conv.ID` a um deal com `crmSvc.LinkConversation`.
- **`infra/db`**: aplique `chat.Migrations()` antes de instanciar `NewSQLStore`.

## Exemplo completo

```go
package main

import (
	"context"
	"fmt"
	"log"

	"github.com/promovaweb/go-sdk/core/tenant"
	"github.com/promovaweb/go-sdk/modules/chat"
	"github.com/promovaweb/go-sdk/runtime/events"
)

func main() {
	bus := events.NewBus()
	svc := chat.NewService(
		chat.NewMemoryStore(),
		chat.WithEventBus(bus),
	)
	ctx, err := tenant.WithTenant(context.Background(), "acme")
	if err != nil {
		log.Fatal(err)
	}

	inbox, err := svc.CreateInbox(ctx, chat.Inbox{
		Name:    "Web Chat",
		Channel: chat.ChannelWeb,
	})
	if err != nil {
		log.Fatal(err)
	}
	svc.RegisterProvider(inbox.ID, chat.NewLocalProvider())

	conv, created, err := svc.UpsertConversation(ctx, chat.Conversation{
		InboxID:    inbox.ID,
		ExternalID: "web_001",
		Channel:    chat.ChannelWeb,
	})
	if err != nil {
		log.Fatal(err)
	}

	if _, err := svc.AddInternalNote(ctx, conv.ID, "Cliente prioritário."); err != nil {
		log.Fatal(err)
	}
	if _, err := svc.HandoffToHuman(ctx, conv.ID, "usr_agente_1", "Solicitou especialista"); err != nil {
		log.Fatal(err)
	}
	fmt.Println(conv.ID, created)
}
```

## Principais tipos, opções e métodos

- **Construtor e opções:** `NewService(store Store, opts ...Option) *Service` (cria `NewMemoryStore()` se `store == nil`) com `WithEventBus`, `WithContactSync`, `WithClock`, `WithIDGenerator`, `WithAnalyzer`, `WithSLAPolicy` e `WithBusinessHours`.
- **Enums:** `ChannelKind` (`whatsapp`, `instagram`, `web`, `custom`), `ConversationStatus` (`open`, `pending`, `resolved`, `snoozed`), `MessageDirection` (`inbound`, `outbound`), `MessageKind` (`text`, `image`, `audio`, `video`, `document`, `story_reply`, `note`, `reaction`), `MessageStatus` (`queued`, `sent`, `delivered`, `read`, `failed`), `PresenceState` (`composing`, `recording`, `paused`), `AssigneeKind` (`human`, `ai_agent`, `team`), `SentimentLabel` (`positive`, `neutral`, `negative`, `urgent`).
- **Inboxes e providers:** `CreateInbox`, `GetInbox`, `ListInboxes`, `RegisterProvider`, `NewLocalProvider`.
- **Conversas:** `UpsertConversation`, `GetConversation`, `ListConversations`, `MarkRead`, `Assign`, `UpdateStatus`, `EmitPresence`.
- **Handoff e roteamento:** `Transfer`, `HandoffToHuman`, `HandoffToAI`, `ListAssignments`, `AddWatcher`, `RemoveWatcher`, `AutoAssign`.
- **Mensagens e reações:** `ReceiveMessage`, `SendMessage`, `UpdateMessageStatus`, `AddInternalNote`, `ListMessages`, `EditMessage`, `DeleteMessage`, `SearchMessages`, `AddReaction`, `RemoveReaction`, `ListReactions`.
- **IA e operação:** `AnalyzeConversationSentiment`, `SummarizeConversation`, `ListSummaries`, `CompactHistory`, `CheckSLAs`, `IsWithinBusinessHours`, `SubmitRating`, `GetRating`, `GetMetrics` e CRUD de `CannedResponse`.

## Eventos e erros sentinela

- **Tópicos:** `chat.message.received`, `chat.message.sent`, `chat.message.status`, `chat.message.edited`, `chat.message.deleted`, `chat.reaction.updated`, `chat.conversation.updated`, `chat.conversation.assigned`, `chat.presence.changed`, `chat.sentiment.updated`, `chat.sla.breached`.
- **Erros:** `tenant.ErrMissingTenant`, `chat.ErrNotFound`, `chat.ErrInvalidInput`, `chat.ErrDuplicateExternalID`, `chat.ErrProviderNotConfigured`, `chat.ErrChannelMismatch`, `chat.ErrNilDB`, `chat.ErrMessageDeleted`, `chat.ErrAnalyzerNotConfigured`, `chat.ErrDuplicateShortcut`, `chat.ErrUnsupportedStore`.

## Migrations SQL & SQLStore

```go
migrator := db.NewMigrator(sqlDB, chat.Migrations())
if err := migrator.Up(ctx); err != nil {
	return err
}
store, err := chat.NewSQLStore(sqlDB, chat.WithPostgresPlaceholders())
if err != nil {
	return err
}
svc := chat.NewService(store)
```

Exportação para Laravel:

```bash
gosdk migrations export --modules chat --format laravel
```

## Links

- README: `https://github.com/promovaweb/go-sdk/blob/main/modules/chat/README.md`
- Guia completo: `https://github.com/promovaweb/go-sdk/blob/main/docs/modules/chat.md`
