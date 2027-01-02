# Módulo `modules/chat`

O módulo `github.com/promovaweb/go-sdk/modules/chat` implementa um motor headless de chat e atendimento omnichannel multi-tenant (WhatsApp, Instagram, Web standalone e canais customizados). O SDK gerencia inboxes, conversas, mensagens, notas internas, persistência SQL/memória, handoff humano <-> IA, observadores, reações, edição, soft delete, busca, ganchos de IA (sentimento, resumo e compactação de histórico), SLA, roteamento automático, macros (`/atalho`), expediente, CSAT, métricas e eventos em tempo real via SSE (`runtime/events`).

## Instalação

```bash
go get github.com/promovaweb/go-sdk/modules/chat
```

## Garantias de Isolamento e Segurança

- **Fail-closed por tenant**: todas as operações de `Service` validam o tenant ativo via `tenant.Require(ctx)`. Sem tenant válido, retornam `tenant.ErrMissingTenant`.
- **Idempotência**: `UpsertConversation`, `ReceiveMessage`, `AddReaction`, `RemoveReaction`, `AddWatcher` e `RemoveWatcher` são idempotentes.
- **Persistência flexível**: `MemoryStore` thread-safe para testes offline e `SQLStore` sobre `*sql.DB` (PostgreSQL e SQLite, zero CGO) com `Migrations() fs.FS`.
- **Chat web standalone**: `LocalProvider` implementa `Provider` sem gateway externo.

## Operações Principais

- **Inboxes e Providers**: `CreateInbox`, `GetInbox`, `ListInboxes`, `RegisterProvider`, `NewLocalProvider`.
- **Conversas**: `UpsertConversation`, `GetConversation`, `ListConversations`, `MarkRead`, `Assign`, `UpdateStatus`, `EmitPresence`.
- **Transferência e Handoff**: `Transfer`, `HandoffToHuman`, `HandoffToAI`, `ListAssignments`, `AddWatcher`, `RemoveWatcher`.
- **Mensagens**: `ReceiveMessage`, `SendMessage`, `UpdateMessageStatus`, `AddInternalNote`, `ListMessages`, `EditMessage`, `DeleteMessage`, `SearchMessages`.
- **Reações**: `AddReaction`, `RemoveReaction`, `ListReactions`.
- **Ganchos de IA**: `WithAnalyzer`, `FuncAnalyzer`, `AnalyzeConversationSentiment`, `SummarizeConversation`, `ListSummaries`, `CompactHistory`.
- **Operação e Qualidade**: `WithSLAPolicy`, `CheckSLAs`, `AutoAssign`, CRUD de `CannedResponse`, `WithBusinessHours`, `IsWithinBusinessHours`, `SubmitRating`, `GetRating`, `GetMetrics`.
