# Módulo `modules/timeline`

O módulo `github.com/promovaweb/go-sdk/modules/timeline` implementa feeds cronológicos de eventos, notas e interações por entidade com isolamento multi-tenant para sistemas como CRM, chamados, projetos e prontuários.

## Visão Geral e Casos de Uso

Escolha `modules/timeline` quando sua aplicação precisar de:

- **Histórico legível para humanos**: diferentemente de `modules/activitylog` (auditoria técnica append-only com diff), a timeline é um feed de interação com suporte a fixar (`Pin`/`Unpin`), arquivar (`Archive`) e remover (`Delete`).
- **Feed polimórfico por entidade**: agrupe notas, ligações, e-mails e marcos por `(SubjectType, SubjectID)`.
- **Ordenação flexível**: liste eventos em ordem decrescente de `OccurredAt` com opção de priorizar itens fixados (`PinnedFirst`).
- **Persistência SQL pronta**: comece em memória e migre para SQLite ou PostgreSQL com `Migrations() fs.FS`.

## Instalação e Dependências

```bash
go get github.com/promovaweb/go-sdk/modules/timeline
```

- **Import path:** `github.com/promovaweb/go-sdk/modules/timeline`
- **Go:** `1.27+`
- **Dependências internas:** `github.com/promovaweb/go-sdk/core/identity` e `github.com/promovaweb/go-sdk/core/tenant`

## Arquitetura e Segurança

- **Fail-closed sem tenant**: todas as operações de `Service` (`Append`, `Get`, `List`, `Pin`, `Unpin`, `Archive`, `Delete`) exigem tenant válido via `tenant.FromContext(ctx)`. Quando ausente, retornam `tenant.ErrMissingTenant`.
- **Isolamento estrito no `Store`**: `MemoryStore` particiona itens por `TenantID` validado e impede leitura, alteração ou exclusão entre tenants distintos.
- **Captura automática de ator**: em `Append`, quando `ActorID` e `ActorType` não são informados, o serviço lê `identity.FromContext(ctx)`. Sem ator autenticado no contexto, registra `identity.TypeAnonymous`.
- **Imutabilidade defensiva**: `Item.Clone()` realiza cópia profunda de `Metadata` (incluindo mapas e slices aninhados) na escrita e na leitura.

## Exemplos Completos de Código

### 1. Setup básico e criação de item

```go
package main

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/promovaweb/go-sdk/core/tenant"
	"github.com/promovaweb/go-sdk/modules/timeline"
)

func main() {
	svc := timeline.NewService(
		timeline.NewMemoryStore(),
		timeline.WithClock(time.Now),
	)

	ctx, err := tenant.WithTenant(context.Background(), "acme")
	if err != nil {
		log.Fatal(err)
	}

	item, err := svc.Append(ctx, timeline.Item{
		SubjectType: "ticket",
		SubjectID:   "tkt_42",
		Kind:        "note",
		Title:       "Retorno do cliente",
		Body:        "Aprovado para próxima etapa.",
	})
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println(item.ID, item.Kind, item.OccurredAt)
}
```

### 2. Fixar, arquivar e listar o feed

```go
// Fixar item no topo do feed
pinned, err := svc.Pin(ctx, item.ID)
if err != nil {
	return err
}

// Listar priorizando itens fixados
items, err := svc.List(ctx, timeline.ListOptions{
	SubjectType:     "ticket",
	SubjectID:       "tkt_42",
	PinnedFirst:     true,
	IncludeArchived: false,
	Limit:           20,
})
if err != nil {
	return err
}

// Arquivar item antigo
_, err = svc.Archive(ctx, pinned.ID)
_ = items
```

### 3. Integração com `core/identity`

```go
actorCtx := identity.WithActor(ctx, identity.Actor{
	ID:   "usr_10",
	Type: identity.TypeUser,
})

_, err := svc.Append(actorCtx, timeline.Item{
	SubjectType: "contact",
	SubjectID:   "cnt_7",
	Kind:        "call",
	Title:       "Ligação de onboarding",
	Metadata:    map[string]any{"duration_sec": 420},
})
```

## Persistência SQL, Migrations e Laravel

```go
package main

import (
	"context"
	"database/sql"

	"github.com/promovaweb/go-sdk/infra/db"
	"github.com/promovaweb/go-sdk/modules/timeline"
)

func setupTimelineSQL(ctx context.Context, sqlDB *sql.DB) (*timeline.Service, error) {
	migrator := db.NewMigrator(sqlDB, timeline.Migrations())
	if err := migrator.Up(ctx); err != nil {
		return nil, err
	}

	store, err := timeline.NewSQLStore(sqlDB, timeline.WithPostgresPlaceholders())
	if err != nil {
		return nil, err
	}
	return timeline.NewService(store), nil
}
```

Exportação de migrations para projetos Laravel:

```bash
gosdk migrations export --modules timeline --format laravel
```

## Referência Completa da API

- **Tipos principais:**
  - `Item`: `ID`, `TenantID`, `SubjectType`, `SubjectID`, `Kind`, `Title`, `Body`, `ActorID`, `ActorType`, `Pinned`, `Archived`, `Metadata`, `OccurredAt`, `CreatedAt` e `Clone()`.
  - `ListOptions`: `PinnedFirst`, `SubjectType`, `SubjectID`, `Kinds`, `IncludeArchived`, `Before`, `After`, `Limit`.
  - `Store`, `MemoryStore`, `SQLStore`, `Service`, `Option`.
- **Opções `Option` (Service):**
  - `WithClock(fn func() time.Time)`: substitui o relógio UTC.
  - `WithIDGenerator(fn func() string)`: substitui o gerador de IDs `tl_<hex>`.
- **Opções `SQLOption` (SQLStore):**
  - `WithPostgresPlaceholders()`: usa placeholders `$1, $2, ...` para PostgreSQL.
- **Métodos do `Service`:**
  - `Append(ctx, item)`
  - `Get(ctx, id)`
  - `List(ctx, opts)`
  - `Pin(ctx, id)`
  - `Unpin(ctx, id)`
  - `Archive(ctx, id)`
  - `Delete(ctx, id)`
- **Funções utilitárias:**
  - `Migrations() fs.FS`: retorna as migrations SQL embarcadas.
- **Erros sentinela:**
  - `timeline.ErrNilDB`: retornado por `NewSQLStore` quando `db == nil`.
  - `tenant.ErrMissingTenant`: contexto sem tenant válido.

## Testes Offline

```bash
cd modules/timeline && GOWORK=off go vet ./... && GOWORK=off go test -race -v ./...
```

## Links Úteis

- [README do módulo](../../modules/timeline/README.md)
- [Código-fonte](../../modules/timeline/)
