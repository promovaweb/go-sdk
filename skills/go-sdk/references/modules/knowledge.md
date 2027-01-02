# Referência: `modules/knowledge`

- **Módulo:** `github.com/promovaweb/go-sdk/modules/knowledge`
- **Pacote:** `knowledge`
- **Dependências:** `ai/filesearch/gemini`, `core/identity`, `core/tenant`, `runtime/events`

## Quando usar

Use `modules/knowledge` para base de conhecimento multi-tenant fail-closed sobre Gemini File Search (`ai/filesearch/gemini`), com controle de visibilidade/permissões, deduplicação por SHA-256, versionamento, citações de fundamentação, log de consumo plugável em `modules/billing` e persistência em memória ou `*sql.DB`.

## Contrato principal

- `Visibility`: `VisibilityPublic` (`"public"`), `VisibilityAccount` (`"account"`), `VisibilityInternal` (`"internal"`), `VisibilityRestricted` (`"restricted"`).
- `KnowledgeBase`: `ID`, `TenantID`, `Name`, `Description`, `Visibility`, `AccountID`, `AllowedRoles`, `ExternalStoreID`, `DocumentCount`, `Active`, `CreatedAt`, `UpdatedAt`.
- `DocumentStatus`: `StatusPending`, `StatusIndexed`, `StatusFailed`.
- `Document`: `ID`, `TenantID`, `BaseID`, `ExternalDocID`, `Title`, `Filename`, `MIMEType`, `SHA256`, `ByteSize`, `Version`, `Status`, `Tags`, `Metadata`, `UploadedBy`, `CreatedAt`, `UpdatedAt`.
- `Citation`: `{DocumentID, Title, Snippet, Score}`.
- `QueryRequest`: `{BaseIDs, Question, AgentID, TopK}`.
- `QueryResult`: `{QueryLogID, Answer, Citations, TokensUsed, LatencyMs, CostMicroCents}`.
- `QueryLog`: `ID`, `TenantID`, `BaseID`, `ActorID`, `AgentID`, `Question`, `Answer`, `Citations`, `TokensUsed`, `LatencyMs`, `CostMicroCents`, `Helpful`, `CreatedAt`.
- `UsageStats`: `TotalQueries`, `TotalTokens`, `TotalCostMicroCents`, `AvgLatencyMs`, `HelpfulCount`, `UnhelpfulCount`, `ByBase`, `ByAgent`.
- `AccessCheckerFunc`: `func(ctx context.Context, actor identity.Actor, base KnowledgeBase) error`.
- `UsageRecorderFunc`: `func(ctx context.Context, log QueryLog) error`.
- `SearchBackend`: `CreateRemoteStore`, `DeleteRemoteStore`, `IndexDocument`, `DeleteDocument`, `Query` (`GeminiBackend` sobre `*gemini.Client` e `MemoryBackend` offline).
- `NewService(store Store, backend SearchBackend, opts ...Option)`: `WithAccessChecker`, `WithUsageRecorder`, `WithEventBus`, `WithClock`, `WithIDGenerator`.
- `NewSQLStore(db *sql.DB, opts ...SQLOption)`: `WithPostgresPlaceholders`.
- `Migrations() fs.FS`: SQL embarcado (`0001_create_knowledge_tables.sql`) compatível com `infra/db.Migrator`.

## Métodos de `Service`

Todos os métodos de `Service` são fail-closed em `tenant.Require(ctx)`:

- **Bases:** `CreateBase`, `GetBase`, `ListBases`, `DeleteBase`.
- **Documentos:** `UploadDocument`, `ListDocuments`, `DeleteDocument`.
- **Consultas e Telemetria:** `Query`, `RateQuery`, `ListQueryLogs`, `GetUsageStats`.

## Tópicos no `runtime/events.Bus`

- `knowledge.base.created`, `knowledge.base.deleted`
- `knowledge.document.indexed`, `knowledge.document.deleted`
- `knowledge.query.executed`, `knowledge.query.rated`

## Erros sentinelas

- `tenant.ErrMissingTenant`
- `ErrNotFound`, `ErrInvalidInput`, `ErrAccessDenied`
- `ErrBaseInactive`, `ErrNoAccessibleBases`, `ErrNilDB`, `ErrNilBackend`
