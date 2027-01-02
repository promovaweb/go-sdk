# Usar `modules/chat`

O módulo `github.com/promovaweb/go-sdk/modules/chat` fornece um motor headless de chat e atendimento omnichannel multi-tenant (WhatsApp, Instagram, Web standalone e canais customizados) com persistência SQL (`SQLStore` + `Migrations() fs.FS`) ou em memória (`MemoryStore`), `LocalProvider`, handoff humano <-> IA, observadores, reações, edição, soft delete, busca, ganchos de IA (sentimento, resumo e compactação), SLA, roteamento, macros, expediente, CSAT e métricas.

## Instalação

```bash
go get github.com/promovaweb/go-sdk/modules/chat
```

## Fluxo Padrão

1. Anexe o tenant ativo no contexto com `tenant.WithTenant`.
2. Instancie `chat.NewService(store, chat.WithEventBus(bus), chat.WithSLAPolicy(...), chat.WithAnalyzer(...))`.
   - Para SQL: `store, err := chat.NewSQLStore(db, chat.WithPostgresPlaceholders())` e aplique `chat.Migrations()`.
   - Para chat web standalone: registre `chat.NewLocalProvider()` na inbox com `RegisterProvider`.
3. Crie inboxes (`CreateInbox`) e faça ingestão de conversas e mensagens com `UpsertConversation` e `ReceiveMessage`.
4. Gerencie atendimento com `Transfer`, `HandoffToHuman`, `HandoffToAI`, `AddWatcher`/`RemoveWatcher`, `AutoAssign` e `CheckSLAs`.
5. Use `AddReaction`, `EditMessage`, `DeleteMessage` (soft delete) e `SearchMessages`.
6. Plugue IA via `Analyzer` / `FuncAnalyzer` para `AnalyzeConversationSentiment`, `SummarizeConversation` e `CompactHistory`.
7. Gerencie macros (`/atalho`) com `CreateCannedResponse`, avalie atendimento com `SubmitRating` (1..5) e consulte indicadores em `GetMetrics`.

## Regras Práticas

- **Fail-closed**: nunca chame `Service` sem tenant no contexto; o serviço retorna `tenant.ErrMissingTenant`.
- **Retrocompatibilidade**: `Store` mantém o contrato original; `MemoryStore` e `SQLStore` implementam `SuiteStore`.
- **Zero CGO**: `SQLStore` usa apenas `database/sql` da biblioteca padrão.
- **Tempo real**: exponha eventos `chat.*` com `events.SSEHandler(bus, "chat.*")`.
