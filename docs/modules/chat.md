# Módulo `modules/chat`

O módulo `github.com/promovaweb/go-sdk/modules/chat` implementa um motor headless de chat e atendimento omnichannel multi-tenant (WhatsApp, Instagram, Web standalone e canais customizados). O SDK gerencia inboxes, conversas, mensagens, notas internas, persistência SQL/memória, handoff humano <-> IA, observadores, reações, edição, soft delete, busca, ganchos de IA (sentimento, resumo e compactação de histórico), SLA, roteamento automático, macros (`/atalho`), expediente, CSAT, métricas e eventos em tempo real via SSE (`runtime/events`).

## Visão Geral e Casos de Uso

Escolha `modules/chat` quando sua aplicação precisar de:

- **Atendimento omnichannel unificado**: centralize WhatsApp, Instagram e Web standalone em um único modelo de inboxes, conversas e mensagens.
- **Operação humano + IA**: alterne atendimentos entre agentes humanos e agentes de IA com `HandoffToHuman`, `HandoffToAI` e histórico de `Transfer`/`ListAssignments`.
- **Qualidade e SLA**: configure `WithSLAPolicy`, `WithBusinessHours`, `AutoAssign`, `CannedResponse`, `SubmitRating` (CSAT) e `GetMetrics`.
- **Chat web standalone**: use `NewLocalProvider` para rodar sem nenhum gateway externo.

## Instalação e Dependências

```bash
go get github.com/promovaweb/go-sdk/modules/chat
```

- **Import path:** `github.com/promovaweb/go-sdk/modules/chat`
- **Go:** `1.27+`
- **Dependências internas:** `core/identity`, `core/tenant` e `runtime/events`

## Arquitetura e Segurança

- **Fail-closed por tenant**: todas as operações de `Service` validam o tenant ativo via `tenant.Require(ctx)`. Sem tenant válido, retornam `tenant.ErrMissingTenant`.
- **Idempotência**: `UpsertConversation`, `ReceiveMessage`, `AddReaction`, `RemoveReaction`, `AddWatcher` e `RemoveWatcher` podem ser reexecutados com segurança.
- **Persistência flexível**: `MemoryStore` thread-safe para testes offline e `SQLStore` sobre `*sql.DB` (PostgreSQL e SQLite, zero CGO) com `Migrations() fs.FS`.
- **Isolamento de providers**: cada inbox referencia seu próprio provider registrado via `RegisterProvider`.

## Exemplos Completos de Código

### 1. Setup básico com inbox local e envio de mensagem

```go
package main

import (
	"context"
	"fmt"
	"log"

	"github.com/promovaweb/go-sdk/core/tenant"
	"github.com/promovaweb/go-sdk/modules/chat"
)

func main() {
	svc := chat.NewService(chat.NewMemoryStore())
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

	conv, err := svc.UpsertConversation(ctx, chat.Conversation{
		InboxID: inbox.ID,
		Title:   "Atendimento João",
	})
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println(inbox.ID, conv.ID)
}
```

### 2. Handoff humano <-> IA e notas internas

```go
// Adiciona nota interna visível apenas para a equipe
if _, err := svc.AddInternalNote(ctx, conv.ID, "Cliente VIP, priorizar retorno."); err != nil {
	return err
}

// Transfere para atendimento humano
if _, err := svc.HandoffToHuman(ctx, conv.ID, "usr_agente_1", "Solicitou especialista"); err != nil {
	return err
}
```

### 3. Ganchos de IA (sentimento, resumo e compactação)

```go
svc := chat.NewService(
	chat.NewMemoryStore(),
	chat.WithAnalyzer(myAnalyzer),
)

// Analisa sentimento e gera resumo da conversa
_, _ = svc.AnalyzeConversationSentiment(ctx, conv.ID)
_, _ = svc.SummarizeConversation(ctx, conv.ID)
```

## Persistência SQL, Migrations e Laravel

```go
package main

import (
	"context"
	"database/sql"

	"github.com/promovaweb/go-sdk/infra/db"
	"github.com/promovaweb/go-sdk/modules/chat"
)

func setupChatSQL(ctx context.Context, sqlDB *sql.DB) (*chat.Service, error) {
	migrator := db.NewMigrator(sqlDB, chat.Migrations())
	if err := migrator.Up(ctx); err != nil {
		return nil, err
	}

	store, err := chat.NewSQLStore(sqlDB, chat.WithPostgresPlaceholders())
	if err != nil {
		return nil, err
	}
	return chat.NewService(store), nil
}
```

Exportação de migrations para projetos Laravel:

```bash
gosdk migrations export --modules chat --format laravel
```

## Referência Completa da API

- **Inboxes e Providers:**
  - `CreateInbox`, `GetInbox`, `ListInboxes`, `RegisterProvider`, `NewLocalProvider`.
- **Conversas:**
  - `UpsertConversation`, `GetConversation`, `ListConversations`, `MarkRead`, `Assign`, `UpdateStatus`, `EmitPresence`.
- **Transferência e Handoff:**
  - `Transfer`, `HandoffToHuman`, `HandoffToAI`, `ListAssignments`, `AddWatcher`, `RemoveWatcher`.
- **Mensagens e Reações:**
  - `ReceiveMessage`, `SendMessage`, `UpdateMessageStatus`, `AddInternalNote`, `ListMessages`, `EditMessage`, `DeleteMessage`, `SearchMessages`.
  - `AddReaction`, `RemoveReaction`, `ListReactions`.
- **Ganchos de IA:**
  - `WithAnalyzer`, `FuncAnalyzer`, `AnalyzeConversationSentiment`, `SummarizeConversation`, `ListSummaries`, `CompactHistory`.
- **Operação e Qualidade:**
  - `WithSLAPolicy`, `CheckSLAs`, `AutoAssign`, CRUD de `CannedResponse`, `WithBusinessHours`, `IsWithinBusinessHours`, `SubmitRating`, `GetRating`, `GetMetrics`.
- **Funções utilitárias:**
  - `Migrations() fs.FS`: retorna as migrations SQL embarcadas.
- **Erros sentinela:**
  - `tenant.ErrMissingTenant`: contexto sem tenant válido.

## Testes Offline

```bash
cd modules/chat && GOWORK=off go vet ./... && GOWORK=off go test -race -v ./...
```

## Links Úteis

- [README do módulo](../../modules/chat/README.md)
- [Provider Orkesio](./chat-orkesio.md)
- [Código-fonte](../../modules/chat/)
