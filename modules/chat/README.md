# `modules/chat`: Motor Headless de Chat Omnichannel Multi-Tenant

[![Go Reference](https://pkg.go.dev/badge/github.com/promovaweb/go-sdk/modules/chat.svg)](https://pkg.go.dev/github.com/promovaweb/go-sdk/modules/chat)

O módulo `modules/chat` oferece um motor headless de chat e atendimento omnichannel multi-tenant em modo fail-closed (WhatsApp, Instagram, Web e canais customizados). A interface visual fica a cargo da aplicação; o SDK cuida de inboxes, conversas, mensagens, notas internas, vínculo com contatos, tempo real via SSE (`runtime/events`) e contrato plugável de `Provider`.

---

## Instalação e Dependências

```bash
go get github.com/promovaweb/go-sdk/modules/chat
```

- **Módulo:** `github.com/promovaweb/go-sdk/modules/chat`
- **Versão mínima do Go:** `go 1.27`
- **Dependências:** `core/tenant`, `core/identity` e `runtime/events` (zero dependências externas).

---

<!-- apoio:inicio -->
<!-- markdownlint-capture -->
<!-- markdownlint-disable MD013 MD033 -->

## Apoio

Este projeto é aberto e gratuito. Obrigado às empresas que apoiam o trabalho da Promovaweb e ajudam a manter este repositório.

<table>
  <tr>
    <td width="50%" align="center" valign="top">
      <a href="https://cart.staycloud.com/aff?aff=343&amp;to=vps-cloud&amp;utm_source=afiliado&amp;utm_campaign=promovaweb&amp;utm_medium=readme&amp;utm_content=go-sdk" rel="sponsored noopener"><img src="https://media.promovaweb.com/apoiadores/staycloud.png" alt="StayCloud: feche o notebook, seus agentes continuam no servidor. VPS em São Paulo, com acesso root e NVMe."></a><br><br>
      <a href="https://cart.staycloud.com/aff?aff=343&amp;to=vps-cloud&amp;utm_source=afiliado&amp;utm_campaign=promovaweb&amp;utm_medium=readme&amp;utm_content=go-sdk" rel="sponsored noopener"><strong>StayCloud</strong></a><br>
      VPS no Brasil para aplicações e agentes de código.<br>
      <sub>Link de afiliado: a Promovaweb recebe comissão pelas contratações.</sub>
    </td>
    <td width="50%" align="center" valign="top">
      <a href="https://orkesio.com/?utm_source=github&amp;utm_medium=readme&amp;utm_campaign=promovaweb&amp;utm_content=go-sdk"><img src="https://media.promovaweb.com/apoiadores/orkesio.png" alt="Orkesio: uma chamada de API, mensagem entregue no WhatsApp. API de WhatsApp com suporte humano."></a><br><br>
      <a href="https://orkesio.com/?utm_source=github&amp;utm_medium=readme&amp;utm_campaign=promovaweb&amp;utm_content=go-sdk"><strong>Orkesio</strong></a><br>
      API para integrar o seu sistema ao WhatsApp.
    </td>
  </tr>
</table>

<!-- markdownlint-restore -->
<!-- apoio:fim -->

## Exemplo Completo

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
	defer bus.Close()

	svc := chat.NewService(
		chat.NewMemoryStore(),
		chat.WithEventBus(bus),
		chat.WithContactSync(func(ctx context.Context, p chat.Participant) (string, error) {
			return "cnt_" + p.ExternalID, nil
		}),
	)

	ctx, err := tenant.WithTenant(context.Background(), "acme")
	if err != nil {
		log.Fatal(err)
	}

	inbox, err := svc.CreateInbox(ctx, chat.Inbox{
		Name:    "WhatsApp Principal",
		Channel: chat.ChannelWhatsApp,
	})
	if err != nil {
		log.Fatal(err)
	}

	conv, _, err := svc.UpsertConversation(ctx, chat.Conversation{
		InboxID:    inbox.ID,
		ExternalID: "5511999991111@s.whatsapp.net",
		Participant: chat.Participant{
			ExternalID: "5511999991111@s.whatsapp.net",
			Name:       "Maria Silva",
			Phone:      "+55 (11) 99999-1111",
		},
	})
	if err != nil {
		log.Fatal(err)
	}

	msg, _, err := svc.ReceiveMessage(ctx, chat.Message{
		ConversationID: conv.ID,
		ExternalID:     "wamid-001",
		Body:           "Olá! Preciso de suporte.",
	})
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("Conversa %s | Contato %s | Mensagem %s\n", conv.ID, conv.ContactID, msg.ID)
}
```

---

## Referência da API

### Canais, Estados e Tipos

- **Canais (`ChannelKind`)**: `ChannelWhatsApp`, `ChannelInstagram`, `ChannelWeb`, `ChannelCustom`.
- **Status de conversa (`ConversationStatus`)**: `StatusOpen`, `StatusPending`, `StatusResolved`, `StatusSnoozed`.
- **Tipos de mensagem (`MessageKind`)**: `KindText`, `KindImage`, `KindAudio`, `KindVideo`, `KindDocument`, `KindStoryReply`, `KindNote`, `KindReaction`.
- **Status de mensagem (`MessageStatus`)**: `MsgQueued`, `MsgSent`, `MsgDelivered`, `MsgRead`, `MsgFailed`.
- **Presença (`PresenceState`)**: `PresenceComposing`, `PresenceRecording`, `PresencePaused`.
- **Entidades**: `Inbox`, `Participant`, `Conversation`, `MediaAttachment`, `Message`, `ConversationFilter`, `MessageFilter`.

### Eventos em Tempo Real (SSE)

Quando configurado com `WithEventBus(bus)`, o `Service` publica automaticamente no `runtime/events.Bus`:

- `EventMessageReceived` (`chat.message.received`)
- `EventMessageSent` (`chat.message.sent`)
- `EventMessageStatus` (`chat.message.status`)
- `EventConversationUpdated` (`chat.conversation.updated`)
- `EventPresenceChanged` (`chat.presence.changed`)

Use `events.SSEHandler(bus, "chat.*")` para expor o stream HTTP `text/event-stream` com isolamento por tenant.

### Contrato `Provider` e `ContactSyncFunc`

- **`Provider`**: interface implementada por adaptadores de canal (`SendText`, `SendMedia`, `MarkRead`, `SendPresence`, `SyncConversations`, `SyncMessages`, `SyncContacts`). Registre por inbox via `svc.RegisterProvider(inboxID, provider)`.
- **`ContactSyncFunc`**: hook opcional (`WithContactSync`) chamado em `UpsertConversation` para integrar diretamente com `modules/contacts` sem acoplamento rígido.

### Operações de `Service`

Todas as operações exigem tenant válido no contexto (`tenant.Require(ctx)`):

- `CreateInbox`, `GetInbox`, `ListInboxes`
- `UpsertConversation`, `GetConversation`, `ListConversations`
- `ReceiveMessage` (idempotente por `ExternalID`), `SendMessage`, `UpdateMessageStatus`, `AddInternalNote`, `ListMessages`
- `MarkRead`, `Assign`, `UpdateStatus`, `EmitPresence`

### Erros Exportados

- `ErrNotFound`, `ErrInvalidInput`, `ErrDuplicateExternalID`, `ErrProviderNotConfigured`, `ErrChannelMismatch`.
- `tenant.ErrMissingTenant` quando o contexto não possui tenant válido.

---

## Licença

MIT. Consulte o arquivo `LICENSE` na raiz do repositório.

