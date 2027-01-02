# Módulo `modules/tags`

O módulo `github.com/promovaweb/go-sdk/modules/tags` fornece taxonomia e associação polimórfica de tags multi-tenant para qualquer entidade de domínio representada por `Subject{Type, ID}`.

## Visão Geral e Casos de Uso

Escolha `modules/tags` quando sua aplicação precisar de:

- **Classificação flexível**: categorize contatos, documentos, chamados, artigos, mídias ou qualquer outra entidade sem alterar as tabelas de cada módulo.
- **Agrupamento por tipo**: separe namespaces de tags (ex.: `"area"`, `"status"`, `"prioridade"`).
- **Criação idempotente**: `FindOrCreate` normaliza o nome com `Slugify` e garante unicidade por `(tenant, type, slug)`.
- **Consultas bidirecionais**: descubra todas as tags de uma entidade (`TagsForSubject`) ou todas as entidades com determinada tag (`SubjectsWithTag`).

## Instalação e Dependências

```bash
go get github.com/promovaweb/go-sdk/modules/tags
```

- **Import path:** `github.com/promovaweb/go-sdk/modules/tags`
- **Go:** `1.27+`
- **Dependência interna:** `github.com/promovaweb/go-sdk/core/tenant`

## Arquitetura e Segurança

- **Fail-closed por tenant**: todos os métodos de `Service` exigem tenant válido em `context.Context` via `tenant.FromContext`. Sem tenant, retornam `tenant.ErrMissingTenant`.
- **Isolamento estrito**: tags e associações de um tenant não são visíveis nem podem ser vinculadas ou removidas por outro tenant.
- **Validação explícita**: `Subject.Validate()` impede associações com `Type` ou `ID` vazios (`ErrInvalidSubject`).
- **Persistência plugável**: use `NewMemoryStore()` em testes offline e `NewSQLStore(db)` em produção.

## Exemplos Completos de Código

### 1. Setup básico e criação idempotente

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

	ctx, err := tenant.WithTenant(context.Background(), "empresa-01")
	if err != nil {
		log.Fatal(err)
	}

	tag, err := svc.FindOrCreate(ctx, "Gestão Financeira", "area")
	if err != nil {
		log.Fatal(err)
	}

	doc := tags.Subject{Type: "document", ID: "doc_99"}
	if err := svc.Attach(ctx, doc, tag.ID); err != nil {
		log.Fatal(err)
	}

	docs, err := svc.SubjectsWithTag(ctx, tag.ID, "document")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("Documentos encontrados:", docs)
}
```

### 2. Sincronização completa de tags de uma entidade

```go
t1, err := svc.FindOrCreate(ctx, "Urgente", "prioridade")
if err != nil {
	return err
}
t2, err := svc.FindOrCreate(ctx, "Financeiro", "area")
if err != nil {
	return err
}

ticket := tags.Subject{Type: "ticket", ID: "tkt_12"}
if err := svc.Sync(ctx, ticket, []string{t1.ID, t2.ID}); err != nil {
	return err
}

attached, err := svc.TagsForSubject(ctx, ticket)
if err != nil {
	return err
}
_ = attached
```

### 3. Uso com `modules/contacts`

```go
docTag, err := tagSvc.FindOrCreate(ctx, "VIP", "segmento")
if err != nil {
	return err
}

subj := tags.Subject{Type: "contact", ID: contact.ID}
if err := tagSvc.Attach(ctx, subj, docTag.ID); err != nil {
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
	"github.com/promovaweb/go-sdk/modules/tags"
)

func setupTagsSQL(ctx context.Context, sqlDB *sql.DB) (*tags.Service, error) {
	migrator := db.NewMigrator(sqlDB, tags.Migrations())
	if err := migrator.Up(ctx); err != nil {
		return nil, err
	}

	store, err := tags.NewSQLStore(sqlDB, tags.WithPostgresPlaceholders())
	if err != nil {
		return nil, err
	}
	return tags.NewService(store), nil
}
```

Exportação de migrations para projetos Laravel:

```bash
gosdk migrations export --modules tags --format laravel
```

## Referência Completa da API

- **Tipos principais:**
  - `Tag`: entidade de taxonomia.
  - `Subject`: referência polimórfica `{Type, ID}` com `Validate() error`.
  - `Store`, `MemoryStore`, `SQLStore`, `Service`, `Option`.
- **Opções `Option` (Service):**
  - `WithClock(fn)`: injeta relógio UTC.
  - `WithIDGenerator(fn)`: injeta gerador de IDs.
- **Opções `SQLOption` (SQLStore):**
  - `WithPostgresPlaceholders()`: usa placeholders `$1, $2, ...` para PostgreSQL.
- **Operações do `Service`:**
  - `FindOrCreate(ctx, name, tagType)`
  - `List(ctx, tagType)`
  - `Delete(ctx, tagID)`
  - `Attach(ctx, subject, tagID)`
  - `Detach(ctx, subject, tagID)`
  - `Sync(ctx, subject, tagIDs)`
  - `TagsForSubject(ctx, subject)`
  - `SubjectsWithTag(ctx, tagID, subjectType)`
- **Funções utilitárias:**
  - `Slugify(name string) string`: normaliza nomes para slugs únicos.
  - `Migrations() fs.FS`: retorna as migrations SQL embarcadas.
- **Erros sentinela:**
  - `tenant.ErrMissingTenant`
  - `ErrInvalidName`
  - `ErrInvalidSubject`
  - `ErrInvalidTagID`
  - `ErrNotFound`

## Testes Offline

```bash
cd modules/tags && GOWORK=off go vet ./... && GOWORK=off go test -race -v ./...
```

## Links Úteis

- [README do módulo](../../modules/tags/README.md)
- [Código-fonte](../../modules/tags/)
