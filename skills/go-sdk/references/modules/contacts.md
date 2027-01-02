# Referência: `modules/contacts`

Gestão multi-tenant fail-closed de contatos com normalização automática de e-mail, telefone e handle, deduplicação (`UpsertByEmail`/`UpsertByPhone`), mesclagem de registros duplicados (`Merge`) e importação/exportação CSV segura via `infra/csv`.

## Instalação

```bash
go get github.com/promovaweb/go-sdk/modules/contacts
```

- **Pacote:** `contacts`
- **Dependências:** `core/tenant`, `infra/csv`

## Quando usar e integrações

Use como base única de contatos por tenant para CRM, atendimento, marketing ou faturamento.

- **`modules/tags`**: categorize contatos com `tagSvc.Attach(ctx, tags.Subject{Type: "contact", ID: c.ID}, tag.ID)`.
- **`modules/kanban`**: associe deals ao `ContactID`.
- **`modules/webinars`**: sincronize inscritos via `WithContactSync`.
- **`infra/csv`**: importação detecta `,` ou `;` e remove BOM UTF-8; exportação ativa `SanitizeFormulas: true` contra CSV Formula Injection.

## Exemplo completo de uso

```go
package main

import (
	"bytes"
	"context"
	"fmt"
	"log"
	"strings"

	"github.com/promovaweb/go-sdk/core/tenant"
	"github.com/promovaweb/go-sdk/modules/contacts"
)

func main() {
	svc := contacts.NewService(contacts.NewMemoryStore())
	ctx, err := tenant.WithTenant(context.Background(), "acme")
	if err != nil {
		log.Fatal(err)
	}

	c, created, err := svc.UpsertByEmail(ctx, contacts.Contact{
		Name:   "Ana Silva",
		Email:  "Ana@Acme.com",
		Phone:  "+55 (11) 99999-1111",
		Handle: "@anasilva",
		Tags:   []string{"vip"},
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(c.ID, created, c.Email)

	csvData := "nome;email;telefone\nBruno;bruno@acme.com;+55 21 98888-1111\n"
	res, err := svc.ImportCSV(ctx, strings.NewReader(csvData), contacts.ImportOptions{})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(res.Created, res.Updated)

	var buf bytes.Buffer
	if err := svc.ExportCSV(ctx, &buf, contacts.Filter{}); err != nil {
		log.Fatal(err)
	}
}
```

## Principais tipos, opções e métodos

- **Tipos:**
  - `Contact`: entidade de contato com `Clone()` (cópia defensiva de `Tags` e `CustomFields`).
  - `Filter`: `{Query, OwnerID, Tag, Limit, Offset}`.
  - `ImportOptions`: configuração de importação CSV.
  - `Store`, `MemoryStore`, `SQLStore`, `Service`.
- **Regras de normalização:**
  - E-mails: minúsculas e trim (únicos por tenant).
  - Telefones: apenas dígitos com `+` opcional (únicos por tenant).
  - Handles: prefixo `@` em minúsculas.
- **Opções `SQLStore`:** `WithPostgresPlaceholders()`.
- **Construtores:** `NewMemoryStore()`, `NewService(store, opts...)`.
- **Métodos de `Service` (fail-closed em `tenant.FromContext`):**
  - CRUD e consulta: `Create`, `Get`, `Update`, `Delete`, `List`.
  - Busca e deduplicação: `FindByEmail`, `FindByPhone`, `FindByHandle`, `UpsertByEmail`, `UpsertByPhone`.
  - Mesclagem: `Merge(ctx, primaryID, duplicateID)` (preserva tags e `CustomFields`).
  - CSV nativo: `ImportCSV(ctx, reader, opts)`, `ExportCSV(ctx, writer, filter)`.

## Erros sentinela

- `tenant.ErrMissingTenant`: contexto sem tenant válido.

## Migrations SQL & SQLStore

```go
migrator := db.NewMigrator(sqlDB, contacts.Migrations())
if err := migrator.Up(ctx); err != nil {
	return nil, err
}
store, err := contacts.NewSQLStore(sqlDB, contacts.WithPostgresPlaceholders())
if err != nil {
	return nil, err
}
svc := contacts.NewService(store)
```

Exportação para Laravel:

```bash
gosdk migrations export --modules contacts --format laravel
```

## Links diretos

- README: https://github.com/promovaweb/go-sdk/blob/main/modules/contacts/README.md
- Guia completo: https://github.com/promovaweb/go-sdk/blob/main/docs/modules/contacts.md
