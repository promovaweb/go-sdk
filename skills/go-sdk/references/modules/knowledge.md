# Referência: `modules/knowledge`

Base de conhecimento multi-tenant fail-closed sobre Gemini File Search (`ai/filesearch/gemini`), com controle de visibilidade e permissões, deduplicação por SHA-256, versionamento automático de documentos, citações de fundamentação, log de consumo e `SQLStore` embarcado.

## Instalação

```bash
go get github.com/promovaweb/go-sdk/modules/knowledge
```

- **Pacote:** `knowledge`
- **Dependências:** `ai/filesearch/gemini`, `core/identity`, `core/tenant`, `runtime/events`

## Quando usar e integrações

Use para RAG multi-tenant com controle de acesso por base, rastreabilidade de citações e desenvolvimento offline via `NewMemoryBackend()`.

- **`ai/filesearch/gemini`**: backend de produção via `NewGeminiBackend(client, opts...)`.
- **`modules/billing`**: registre consumo de tokens/custo plugando `WithUsageRecorder`.
- **`runtime/events`**: escute criação de bases, indexação de documentos e consultas executadas.

## Exemplo completo de uso

```go
package main

import (
	"context"
	"fmt"
	"log"

	"github.com/promovaweb/go-sdk/core/tenant"
	"github.com/promovaweb/go-sdk/modules/knowledge"
)

func main() {
	svc := knowledge.NewService(
		knowledge.NewMemoryStore(),
		knowledge.NewMemoryBackend(),
	)

	ctx, err := tenant.WithTenant(context.Background(), "acme")
	if err != nil {
		log.Fatal(err)
	}

	base, err := svc.CreateBase(ctx, knowledge.KnowledgeBase{
		Name:       "Manual do Produto",
		Visibility: knowledge.VisibilityPublic,
	})
	if err != nil {
		log.Fatal(err)
	}

	res, err := svc.Query(ctx, knowledge.QueryRequest{
		BaseIDs:  []string{base.ID},
		Question: "Como configurar o webhook?",
	})
	if err != nil {
		log.Fatal(err)
	}

	if err := svc.RateQuery(ctx, res.QueryLogID, true); err != nil {
		log.Fatal(err)
	}
	fmt.Println(base.ID, res.Answer, len(res.Citations))
}
```

## Principais tipos, opções e métodos

- **Visibilidade e status:**
  - `Visibility`: `VisibilityPublic` (`"public"`), `VisibilityAccount` (`"account"`), `VisibilityInternal` (`"internal"`), `VisibilityRestricted` (`"restricted"`).
  - `DocumentStatus`: `StatusPending`, `StatusIndexed`, `StatusFailed`.
- **Entidades:**
  - `KnowledgeBase`: `ID`, `TenantID`, `Name`, `Description`, `Visibility`, `AccountID`, `AllowedRoles`, `ExternalStoreID`, `DocumentCount`, `Active`, `CreatedAt`, `UpdatedAt`.
  - `Document`: `ID`, `TenantID`, `BaseID`, `ExternalDocID`, `Title`, `Filename`, `MIMEType`, `SHA256`, `ByteSize`, `Version`, `Status`, `Tags`, `Metadata`, `UploadedBy`, `CreatedAt`, `UpdatedAt`.
  - `Citation`: `{DocumentID, Title, Snippet, Score}`.
  - `QueryRequest`: `{BaseIDs, Question, AgentID, TopK}`.
  - `QueryResult`: `{QueryLogID, Answer, Citations, TokensUsed, LatencyMs, CostMicroCents}`.
  - `QueryLog`, `UsageStats`, `AccessCheckerFunc`, `UsageRecorderFunc`, `SearchBackend`, `GeminiBackend`, `MemoryBackend`.
- **Opções `Service`:** `WithAccessChecker`, `WithUsageRecorder`, `WithEventBus`, `WithClock`, `WithIDGenerator`, `WithGeminiModel`.
- **Opções `SQLStore`:** `WithPostgresPlaceholders`.
- **Construtores:** `NewGeminiBackend`, `NewMemoryBackend`, `NewMemoryStore`, `NewSQLStore`, `NewService`.
- **Métodos de `Service` (fail-closed em `tenant.Require`):**
  - Bases: `CreateBase`, `GetBase`, `ListBases`, `DeleteBase`.
  - Documentos: `UploadDocument`, `ListDocuments`, `DeleteDocument`.
  - Consultas e telemetria: `Query`, `RateQuery`, `ListQueryLogs`, `GetUsageStats`.

## Eventos (`runtime/events.Bus`)

- `knowledge.base.created`, `knowledge.base.deleted`
- `knowledge.document.indexed`, `knowledge.document.deleted`
- `knowledge.query.executed`, `knowledge.query.rated`

## Erros sentinela

- `tenant.ErrMissingTenant`
- `ErrNotFound`, `ErrInvalidInput`, `ErrAccessDenied`
- `ErrBaseInactive`, `ErrNoAccessibleBases`, `ErrNilDB`, `ErrNilBackend`

## Migrations SQL & SQLStore

```go
migrator := db.NewMigrator(sqlDB, knowledge.Migrations())
if err := migrator.Up(ctx); err != nil {
	return nil, err
}
store, err := knowledge.NewSQLStore(sqlDB, knowledge.WithPostgresPlaceholders())
if err != nil {
	return nil, err
}
svc := knowledge.NewService(store, backend)
```

Exportação para Laravel:

```bash
gosdk migrations export --modules knowledge --format laravel
```

## Links diretos

- README: https://github.com/promovaweb/go-sdk/blob/main/modules/knowledge/README.md
- Guia completo: https://github.com/promovaweb/go-sdk/blob/main/docs/modules/knowledge.md
