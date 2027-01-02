# Referência Rápida: `ai/memory`

Módulo isolado `github.com/promovaweb/go-sdk/ai/memory` (pacote `memory`) para memória em 3 camadas multi-tenant *fail-closed* de agentes de IA.

## Dependências

- `github.com/promovaweb/go-sdk/ai`
- `github.com/promovaweb/go-sdk/core/identity`
- `github.com/promovaweb/go-sdk/core/tenant`

Zero dependências externas e zero CGO.

## Tipos principais

- `SubjectKind`: `SubjectUser`, `SubjectContact`, `SubjectCompany`, `SubjectAccount`, `SubjectAgent`
- `Subject`: `{Kind SubjectKind, ID string}`
- `MemoryKind`: `KindFact`, `KindPreference`, `KindEpisodic`, `KindCorrection`
- `MemoryItem`: `ID`, `TenantID`, `SubjectKind`, `SubjectID`, `Kind`, `Key`, `Content`, `Confidence`, `SourceSessionID`, `Tags`, `Metadata`, `ExpiresAt`, `CreatedAt`, `UpdatedAt`
- `CorrectionRecord`: `ID`, `TenantID`, `AgentID`, `Input`, `WrongOutput`, `CorrectedOutput`, `Rule`, `CreatedAt`
- `RecallFilter`: `Subject`, `Kinds`, `Tags`, `Query`, `IncludeExpired`, `Limit`

## Erros sentinela

- `ErrNotFound`
- `ErrInvalidSubject`
- `ErrInvalidMemory`
- `ErrNilDB`

## Stores e Migrations

- `NewMemoryStore() *MemoryStore`: thread-safe em RAM.
- `NewSQLStore(db *sql.DB, opts ...SQLStoreOption) *SQLStore`: usa `?` por padrão; `WithPostgresPlaceholders()` habilita `$1, $2, ...`.
- `Migrations() fs.FS`: expõe `0001_create_memory_tables.sql` (`ai_memory_items` e `ai_memory_corrections`).

## Operações do `Service`

Todas exigem `tenant.MustWithTenant(ctx, id)` / `tenant.WithTenant(ctx, id)`.

```go
svc := memory.NewService(store, memory.WithExtractor(memory.NewLLMExtractor(provider, "model")))
```

- `Remember(ctx, item)` — cria ou faz upsert por `(Subject, Kind, Key)`.
- `Recall(ctx, filter)` — filtra por sujeito, tipos, tags, busca case-insensitive e expiração.
- `Update(ctx, item)` — atualiza item existente no tenant.
- `Forget(ctx, id)` — remove um item.
- `ForgetSubject(ctx, subject)` — exclusão completa do sujeito no tenant (LGPD).
- `PruneExpired(ctx)` — remove itens expirados do tenant.
- `RecordCorrection(ctx, agentID, input, wrong, corrected, rule)` — salva lição aprendida.
- `ListCorrections(ctx, agentID, limit)` — lista correções recentes.
- `BuildContextPrompt(ctx, subject, agentID, limit)` — gera bloco Markdown para `ai/agents`.
- `ExtractFromSession(ctx, subject, sessionID, messages)` — extrai e persiste memórias via `Extractor`.

## Dicas de uso

- Use `Key` estável para fatos/preferências únicas (ex.: `idioma`, `plano`, `canal`).
- Injete o retorno de `BuildContextPrompt` no system prompt antes de chamar o agente.
- Rode `go vet ./...` e `go test -race -v ./...` com testes 100% offline.
