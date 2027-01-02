# Módulo `modules/contacts`

O módulo `github.com/promovaweb/go-sdk/modules/contacts` implementa gestão multi-tenant de contatos com normalização automática, deduplicação por e-mail ou telefone, mesclagem de registros duplicados e importação/exportação CSV integrada ao `infra/csv`.

## Visão Geral e Casos de Uso

Escolha `modules/contacts` quando sua aplicação precisar de:

- **Base única de contatos por tenant**: CRM, atendimento, marketing ou faturamento com isolamento total entre clientes.
- **Deduplicação confiável**: `UpsertByEmail` e `UpsertByPhone` normalizam chaves antes de comparar ou gravar.
- **Higienização de base**: `Merge(ctx, primaryID, duplicateID)` consolida campos faltantes, tags, notas e `CustomFields` no contato principal.
- **Troca de dados em planilha**: `ImportCSV` detecta `,` ou `;` e BOM UTF-8 automaticamente; `ExportCSV` aplica sanitização contra Formula Injection por padrão.

## Instalação e Dependências

```bash
go get github.com/promovaweb/go-sdk/modules/contacts
```

- **Import path:** `github.com/promovaweb/go-sdk/modules/contacts`
- **Go:** `1.27+`
- **Dependências internas:** `github.com/promovaweb/go-sdk/core/tenant` e `github.com/promovaweb/go-sdk/infra/csv`

## Arquitetura e Segurança

- **Fail-closed por tenant**: todas as operações de `Service` exigem tenant válido no contexto via `tenant.FromContext(ctx)`. Sem tenant, retornam `tenant.ErrMissingTenant`.
- **Unicidade por tenant**: e-mails (minúsculas/trim) e telefones (somente dígitos com `+` opcional) são únicos dentro do mesmo tenant, mas podem se repetir em tenants distintos.
- **Imutabilidade defensiva**: `Contact.Clone()` copia `Tags` e `CustomFields` em todas as leituras e escritas do `MemoryStore`.
- **Proteção na exportação CSV**: `ExportCSV` ativa `SanitizeFormulas: true` por padrão, prevenindo CSV Formula Injection em planilhas.
- **SQL parametrizado**: `SQLStore` suporta SQLite (`?`) e PostgreSQL (`WithPostgresPlaceholders()`).

## Exemplos Completos de Código

### 1. Setup básico e upsert por e-mail

```go
package main

import (
	"context"
	"fmt"
	"log"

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
		Name:  "Ana Silva",
		Email: "Ana@Acme.com",
		Tags:  []string{"vip"},
	})
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println(c.ID, created, c.Email)
}
```

### 2. Importação e exportação CSV

```go
import (
	"bytes"
	"strings"

	"github.com/promovaweb/go-sdk/modules/contacts"
)

func syncCSV(ctx context.Context, svc *contacts.Service) (int, error) {
	csvData := "nome;email;telefone\nAna;ana@acme.com;+55 11 99999-0000\nBruno;bruno@acme.com;+55 21 98888-1111\n"
	res, err := svc.ImportCSV(ctx, strings.NewReader(csvData), contacts.ImportOptions{})
	if err != nil {
		return 0, err
	}

	var buf bytes.Buffer
	if err := svc.ExportCSV(ctx, &buf, contacts.Filter{}); err != nil {
		return 0, err
	}

	return res.Created + res.Updated, nil
}
```

### 3. Mesclagem de duplicados e integração com `modules/tags`

```go
import (
	"context"

	"github.com/promovaweb/go-sdk/modules/contacts"
	"github.com/promovaweb/go-sdk/modules/tags"
)

func mergeAndTag(ctx context.Context, contactSvc *contacts.Service, tagSvc *tags.Service, primaryID, dupID string) (contacts.Contact, error) {
	merged, err := contactSvc.Merge(ctx, primaryID, dupID)
	if err != nil {
		return contacts.Contact{}, err
	}

	tag, err := tagSvc.FindOrCreate(ctx, "Cliente Ativo", "status")
	if err != nil {
		return contacts.Contact{}, err
	}

	err = tagSvc.Attach(ctx, tags.Subject{Type: "contact", ID: merged.ID}, tag.ID)
	return merged, err
}
```

## Persistência SQL, Migrations e Laravel

```go
package main

import (
	"context"
	"database/sql"

	"github.com/promovaweb/go-sdk/infra/db"
	"github.com/promovaweb/go-sdk/modules/contacts"
)

func setupContactsSQL(ctx context.Context, sqlDB *sql.DB) (*contacts.Service, error) {
	migrator := db.NewMigrator(sqlDB, contacts.Migrations())
	if err := migrator.Up(ctx); err != nil {
		return nil, err
	}

	store, err := contacts.NewSQLStore(sqlDB, contacts.WithPostgresPlaceholders())
	if err != nil {
		return nil, err
	}
	return contacts.NewService(store), nil
}
```

Exportação de migrations para projetos Laravel:

```bash
gosdk migrations export --modules contacts --format laravel
```

## Referência Completa da API

- **Tipos principais:**
  - `Contact`: entidade de contato com `Clone()`.
  - `Filter`: critérios de listagem (`Query`, `OwnerID`, `Tag`, `Limit`, `Offset`).
  - `ImportOptions`: configuração de importação CSV.
  - `Store`, `MemoryStore`, `SQLStore`, `Service`.
- **Opções `SQLOption` (SQLStore):**
  - `WithPostgresPlaceholders()`: usa placeholders `$1, $2, ...` para PostgreSQL.
- **Operações principais do `Service`:**
  - CRUD e consulta: `Create`, `Get`, `Update`, `Delete`, `List`.
  - Busca e deduplicação: `FindByEmail`, `FindByPhone`, `FindByHandle`, `UpsertByEmail`, `UpsertByPhone`.
  - Mesclagem: `Merge(ctx, primaryID, duplicateID)`.
  - CSV nativo: `ImportCSV(ctx, reader, opts)`, `ExportCSV(ctx, writer, filter)`.
- **Funções utilitárias:**
  - `Migrations() fs.FS`: retorna as migrations SQL embarcadas.
- **Erros sentinela:**
  - `tenant.ErrMissingTenant`: contexto sem tenant válido.

## Testes Offline

```bash
cd modules/contacts && GOWORK=off go vet ./... && GOWORK=off go test -race -v ./...
```

## Links Úteis

- [README do módulo](../../modules/contacts/README.md)
- [Código-fonte](../../modules/contacts/)
