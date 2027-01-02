# Referência: `modules/timeline`

Feeds cronológicos multi-tenant de eventos, notas e interações por entidade (`SubjectType`, `SubjectID`), com isolamento fail-closed via `tenant.FromContext` e captura automática de ator via `identity.FromContext`.

## Instalação

```bash
go get github.com/promovaweb/go-sdk/modules/timeline
```

- **Import path:** `github.com/promovaweb/go-sdk/modules/timeline`
- **Dependências internas:** `core/identity`, `core/tenant`

## Quando usar e integrações

Use para exibir históricos unificados de contatos, tickets, projetos ou pedidos, com suporte a itens fixados (`Pinned`), arquivamento e filtragem temporal.

- **`modules/crm`**: combine com eventos comerciais ou use quando precisar de timeline genérica fora do CRM.
- **`modules/activitylog`**: use `timeline` para leitura de negócio do usuário final e `activitylog` para auditoria técnica imutável com diff (`Old`/`New`).
- **`infra/db`**: aplique `timeline.Migrations()` antes de instanciar `NewSQLStore`.

## Exemplo completo

```go
package main

import (
	"context"
	"fmt"
	"log"

	"github.com/promovaweb/go-sdk/core/identity"
	"github.com/promovaweb/go-sdk/core/tenant"
	"github.com/promovaweb/go-sdk/modules/timeline"
)

func main() {
	svc := timeline.NewService(timeline.NewMemoryStore())
	ctx, err := tenant.WithTenant(context.Background(), "acme")
	if err != nil {
		log.Fatal(err)
	}
	ctx = identity.WithActor(ctx, identity.Actor{ID: "usr_1", Type: "user"})

	item, err := svc.Append(ctx, timeline.Item{
		SubjectType: "deal",
		SubjectID:   "dl_42",
		Kind:        "note",
		Title:       "Reunião de alinhamento",
		Body:        "Cliente solicitou proposta para 50 assentos.",
		Metadata:    map[string]any{"channel": "video"},
	})
	if err != nil {
		log.Fatal(err)
	}

	if _, err := svc.Pin(ctx, item.ID); err != nil {
		log.Fatal(err)
	}

	items, err := svc.List(ctx, timeline.ListOptions{
		SubjectType: "deal",
		SubjectID:   "dl_42",
		PinnedFirst: true,
		Limit:       20,
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(len(items), items[0].ID)
}
```

## Principais tipos, opções e métodos

- **Construtor e opções:** `NewService(store Store, opts ...Option) *Service` com `WithClock(fn func() time.Time)` e `WithIDGenerator(fn func() string)`.
- **`Item`:** `ID`, `TenantID`, `SubjectType`, `SubjectID`, `Kind`, `Title`, `Body`, `ActorID`, `ActorType`, `Pinned`, `Archived`, `Metadata` (`Clone()`), `OccurredAt`, `CreatedAt`.
- **`ListOptions`:** `SubjectType`, `SubjectID`, `Kinds`, `IncludeArchived`, `PinnedFirst`, `Before`, `After`, `Limit`.
- **Métodos de `Service`:**
  - `Append(ctx, Item) (Item, error)`: exige `SubjectType`, `SubjectID`, `Kind` e `Title`; gera `ID` quando vazio e preenche `ActorID`/`ActorType` via `identity.FromContext`.
  - `Get(ctx, id) (Item, error)`: busca por ID no tenant ativo.
  - `List(ctx, ListOptions) ([]Item, error)`: ordena por `OccurredAt` decrescente.
  - `Pin(ctx, id)` / `Unpin(ctx, id)`: fixa ou desafixa o item.
  - `Archive(ctx, id)` / `Delete(ctx, id)`: arquiva ou remove o item.
- **Armazenamento:** `NewMemoryStore()` (thread-safe, isolado por `TenantID`) e `NewSQLStore(db, opts...)`.

## Erros sentinela

- `tenant.ErrMissingTenant`
- `timeline.ErrNilStore`
- `timeline.ErrNotFound`
- `timeline.ErrDuplicateID`
- `timeline.ErrEmptyID`
- `timeline.ErrEmptySubject`
- `timeline.ErrEmptyKind`
- `timeline.ErrEmptyTitle`

## Migrations SQL & SQLStore

```go
migrator := db.NewMigrator(sqlDB, timeline.Migrations())
if err := migrator.Up(ctx); err != nil {
	return err
}
store, err := timeline.NewSQLStore(sqlDB)
if err != nil {
	return err
}
svc := timeline.NewService(store)
```

Exportação para Laravel:

```bash
gosdk migrations export --modules timeline --format laravel
```

## Links

- README: `https://github.com/promovaweb/go-sdk/blob/main/modules/timeline/README.md`
- Guia completo: `https://github.com/promovaweb/go-sdk/blob/main/docs/modules/timeline.md`
