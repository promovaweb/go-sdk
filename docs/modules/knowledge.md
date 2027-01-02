# Módulo `modules/knowledge`

O módulo `github.com/promovaweb/go-sdk/modules/knowledge` fornece uma base de conhecimento multi-tenant fail-closed sobre Gemini File Search (`ai/filesearch/gemini`), com controle de visibilidade e permissões, deduplicação por SHA-256, versionamento de documentos, citações de fundamentação, log de consumo, feedback de consultas, migrações SQL embarcadas e `SQLStore` sobre `*sql.DB`.

## Instalação e Dependências

```bash
go get github.com/promovaweb/go-sdk/modules/knowledge
```

- **Import path:** `github.com/promovaweb/go-sdk/modules/knowledge`
- **Go:** `1.27+`
- **Dependências:** `ai/filesearch/gemini`, `core/identity`, `core/tenant`, `runtime/events`

---

## Visão Geral

O módulo desacopla persistência (`Store`: `MemoryStore` e `SQLStore` sobre `*sql.DB`, zero CGO) e motor de busca semântica (`SearchBackend`: `GeminiBackend` sobre `*gemini.Client` e `MemoryBackend` offline), oferecendo `Migrations() fs.FS` compatível com `infra/db.Migrator`.

Principais recursos:

- **Fail-closed por tenant:** todos os métodos de `Service` exigem um tenant válido em `context.Context` via `tenant.Require`.
- **Visibilidade e controle de acesso:** `Visibility` (`public`, `account`, `internal`, `restricted`), `AllowedRoles` e `AccessCheckerFunc` customizável.
- **Deduplicação e versionamento:** `UploadDocument` calcula SHA-256 para evitar reindexação duplicada na mesma base e incrementa `Version` quando o mesmo `Filename` recebe conteúdo atualizado.
- **Consultas com citações e log de consumo:** `Query` verifica permissões em cada base, executa busca no `SearchBackend`, grava `QueryLog` e invoca `UsageRecorderFunc` (plugável em `modules/billing`).
- **Avaliação e estatísticas:** `RateQuery` registra feedback (`helpful`) e `GetUsageStats` consolida métricas por base e por agente.

---

## Referência Rápida

- **Tipos:** `Visibility` (`public`, `account`, `internal`, `restricted`), `KnowledgeBase`, `DocumentStatus` (`pending`, `indexed`, `failed`), `Document`, `Citation`, `QueryRequest`, `QueryResult`, `QueryLog`, `UsageStats`, `AccessCheckerFunc`, `UsageRecorderFunc`, `SearchBackend`, `GeminiBackend`, `MemoryBackend`, `Store`, `MemoryStore`, `SQLStore`, `Service`, `Option`.
- **Opções:** `WithAccessChecker`, `WithUsageRecorder`, `WithEventBus`, `WithClock`, `WithIDGenerator`, `WithGeminiModel`, `WithPostgresPlaceholders`.
- **Funções:** `Migrations`, `NewGeminiBackend`, `NewMemoryBackend`, `NewMemoryStore`, `NewSQLStore`, `NewService`.
- **Métodos de `Service`:** `CreateBase`, `GetBase`, `ListBases`, `DeleteBase`, `UploadDocument`, `ListDocuments`, `DeleteDocument`, `Query`, `RateQuery`, `ListQueryLogs`, `GetUsageStats`.
- **Tópicos no `runtime/events.Bus`:** `knowledge.base.created`, `knowledge.base.deleted`, `knowledge.document.indexed`, `knowledge.document.deleted`, `knowledge.query.executed`, `knowledge.query.rated`.
