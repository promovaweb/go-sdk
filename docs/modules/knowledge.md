# Módulo `modules/knowledge`

O módulo `github.com/promovaweb/go-sdk/modules/knowledge` fornece uma base de conhecimento multi-tenant fail-closed sobre Gemini File Search (`ai/filesearch/gemini`), com controle de visibilidade e permissões, deduplicação por SHA-256, versionamento de documentos, citações de fundamentação, log de consumo, feedback de consultas, migrações SQL embarcadas e `SQLStore` sobre `*sql.DB`.

## Visão Geral e Casos de Uso

Escolha `modules/knowledge` quando sua aplicação precisar de:

- **RAG multi-tenant com permissões**: controle acesso por `Visibility` (`public`, `account`, `internal`, `restricted`), `AllowedRoles` ou `AccessCheckerFunc`.
- **Deduplicação e versionamento automático**: `UploadDocument` calcula SHA-256 para evitar reindexar conteúdo idêntico e incrementa `Version` ao atualizar o mesmo `Filename`.
- **Citações e auditoria**: `Query` retorna citações de fundamentação, grava `QueryLog` e aciona `UsageRecorderFunc` (plugável em `modules/billing`).
- **Desenvolvimento offline**: use `NewMemoryBackend()` e `NewMemoryStore()` sem chamadas externas.

## Instalação e Dependências

```bash
go get github.com/promovaweb/go-sdk/modules/knowledge
```

- **Import path:** `github.com/promovaweb/go-sdk/modules/knowledge`
- **Go:** `1.27+`
- **Dependências internas:** `ai/filesearch/gemini`, `core/identity`, `core/tenant` e `runtime/events`

## Arquitetura e Segurança

- **Fail-closed por tenant**: todos os métodos de `Service` exigem tenant válido em `context.Context` via `tenant.Require`.
- **Checagem de acesso por base**: antes de executar a busca semântica, `Query` valida permissão em cada base solicitada.
- **Integridade de documentos**: SHA-256 evita duplicatas e rastreia versões.

## Exemplos Completos de Código

### 1. Setup offline com `MemoryBackend`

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

	fmt.Println(base.ID, base.Name)
}
```

### 2. Consulta semântica e avaliação de resposta

```go
res, err := svc.Query(ctx, knowledge.QueryRequest{
	BaseIDs: []string{base.ID},
	Query:   "Como configurar o webhook?",
})
if err != nil {
	return err
}

// Registra feedback positivo da consulta
if err := svc.RateQuery(ctx, res.QueryID, true); err != nil {
	return err
}
```

## Persistência SQL, Migrations e Laravel

```go
package main

import (
	"context"
	"database/sql"

	"github.com/promovaweb/go-sdk/infra/db"
	"github.com/promovaweb/go-sdk/modules/knowledge"
)

func setupKnowledgeSQL(ctx context.Context, sqlDB *sql.DB, backend knowledge.SearchBackend) (*knowledge.Service, error) {
	migrator := db.NewMigrator(sqlDB, knowledge.Migrations())
	if err := migrator.Up(ctx); err != nil {
		return nil, err
	}

	store, err := knowledge.NewSQLStore(sqlDB, knowledge.WithPostgresPlaceholders())
	if err != nil {
		return nil, err
	}
	return knowledge.NewService(store, backend), nil
}
```

Exportação de migrations para projetos Laravel:

```bash
gosdk migrations export --modules knowledge --format laravel
```

## Referência Completa da API

- **Tipos principais:**
  - `Visibility` (`public`, `account`, `internal`, `restricted`), `KnowledgeBase`.
  - `DocumentStatus` (`pending`, `indexed`, `failed`), `Document`, `Citation`.
  - `QueryRequest`, `QueryResult`, `QueryLog`, `UsageStats`.
  - `AccessCheckerFunc`, `UsageRecorderFunc`, `SearchBackend`, `GeminiBackend`, `MemoryBackend`.
  - `Store`, `MemoryStore`, `SQLStore`, `Service`, `Option`.
- **Opções:**
  - `WithAccessChecker`, `WithUsageRecorder`, `WithEventBus`, `WithClock`, `WithIDGenerator`, `WithGeminiModel`, `WithPostgresPlaceholders`.
- **Funções:**
  - `Migrations`, `NewGeminiBackend`, `NewMemoryBackend`, `NewMemoryStore`, `NewSQLStore`, `NewService`.
- **Métodos de `Service`:**
  - `CreateBase`, `GetBase`, `ListBases`, `DeleteBase`, `UploadDocument`, `ListDocuments`, `DeleteDocument`, `Query`, `RateQuery`, `ListQueryLogs`, `GetUsageStats`.
- **Eventos emitidos no `runtime/events.Bus`:**
  - `knowledge.base.created`, `knowledge.base.deleted`, `knowledge.document.indexed`, `knowledge.document.deleted`, `knowledge.query.executed`, `knowledge.query.rated`.

## Testes Offline

```bash
cd modules/knowledge && GOWORK=off go vet ./... && GOWORK=off go test -race -v ./...
```

## Links Úteis

- [README do módulo](../../modules/knowledge/README.md)
- [Código-fonte](../../modules/knowledge/)
