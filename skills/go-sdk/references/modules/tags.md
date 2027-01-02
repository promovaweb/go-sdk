# Referência: `modules/tags`

Taxonomia multi-tenant e associação polimórfica de tags a diferentes entidades (`Subject{Type, ID}`), com consulta direta e reversa e isolamento fail-closed via `tenant.FromContext`.

## Instalação

```bash
go get github.com/promovaweb/go-sdk/modules/tags
```

- **Import path:** `github.com/promovaweb/go-sdk/modules/tags`
- **Dependências internas:** `core/tenant`

## Quando usar e integrações

Use quando qualquer entidade do domínio (deals, tickets, contatos, posts, arquivos) precisar de rótulos compartilhados ou segmentados por `Type`, com `FindOrCreate` idempotente e sincronização (`Sync`).

- **`infra/db`**: aplique `tags.Migrations()` antes de instanciar `NewSQLStore`.
- **Qualquer módulo de domínio**: passe `tags.Subject{Type: "ticket", ID: t.ID}` para anexar/listar tags sem acoplar schemas.

## Exemplo completo

```go
package main

import (
	"context"
	"fmt"
	"log"

	"github.com/promovaweb/go-sdk/core/tenant"
	"github.com/promovaweb/go-sdk/modules/tags"
)

func main() {
	svc := tags.NewService(tags.NewMemoryStore())
	ctx, err := tenant.WithTenant(context.Background(), "acme")
	if err != nil {
		log.Fatal(err)
	}

	vip, err := svc.FindOrCreate(ctx, "Cliente VIP", "crm")
	if err != nil {
		log.Fatal(err)
	}

	subj := tags.Subject{Type: "deal", ID: "dl_42"}
	if err := svc.Attach(ctx, subj, vip.ID); err != nil {
		log.Fatal(err)
	}

	list, err := svc.TagsForSubject(ctx, subj)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(vip.Slug, len(list))
}
```

## Principais tipos, opções e métodos

- **Construtor e opções:** `NewService(store Store, opts ...Option) *Service` (cria `NewMemoryStore()` se `store == nil`) com `WithClock(now func() time.Time)` e `WithIDGenerator(gen func() string)`.
- **`Tag`:** `ID`, `TenantID`, `Name`, `Slug`, `Type`, `Color`, `Order`, `CreatedAt`.
- **`Subject`:** `Type`, `ID` e `Validate() error`.
- **Utilitário:** `Slugify(name string) string` (ASCII lowercase separado por hífens, com transliteração de acentos).
- **Métodos de `Service`:**
  - `FindOrCreate(ctx, name, tagType) (Tag, error)`: idempotente por `(tenant, tagType, Slugify(name))`.
  - `List(ctx, tagType) ([]Tag, error)`: lista tags do tenant (filtra por `tagType` quando não vazio).
  - `Delete(ctx, tagID) error`: remove a tag e suas associações no tenant.
  - `Attach(ctx, subject, tagIDs...) error`: associa tags existentes ao subject.
  - `Detach(ctx, subject, tagIDs...) error`: remove associações do subject.
  - `Sync(ctx, subject, tagIDs...) error`: substitui o conjunto de tags do subject.
  - `TagsForSubject(ctx, subject) ([]Tag, error)`: consulta direta.
  - `SubjectsWithTag(ctx, tagID, subjectType) ([]string, error)`: consulta reversa.
- **Armazenamento:** `NewMemoryStore()` (thread-safe, isolado por `TenantID`) e `NewSQLStore(db, opts...)`.

## Erros sentinela

- `tenant.ErrMissingTenant`
- `tags.ErrInvalidName`
- `tags.ErrInvalidSubject`
- `tags.ErrInvalidTagID`
- `tags.ErrNotFound`

## Migrations SQL & SQLStore

```go
migrator := db.NewMigrator(sqlDB, tags.Migrations())
if err := migrator.Up(ctx); err != nil {
	return err
}
store, err := tags.NewSQLStore(sqlDB)
if err != nil {
	return err
}
svc := tags.NewService(store)
```

Exportação para Laravel:

```bash
gosdk migrations export --modules tags --format laravel
```

## Links

- README: `https://github.com/promovaweb/go-sdk/blob/main/modules/tags/README.md`
- Guia completo: `https://github.com/promovaweb/go-sdk/blob/main/docs/modules/tags.md`
