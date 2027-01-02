# Módulo `modules/contacts`

O módulo `github.com/promovaweb/go-sdk/modules/contacts` implementa a gestão multi-tenant de contatos com normalização, deduplicação por e-mail ou telefone, mesclagem de registros duplicados e importação/exportação CSV integrada ao `infra/csv`.

## Instalação

```bash
go get github.com/promovaweb/go-sdk/modules/contacts
```

## Garantias de Isolamento e Segurança

- **Fail-closed por tenant**: todas as operações de `Service` exigem um tenant válido no contexto via `tenant.FromContext(ctx)`. Sem tenant válido, o método falha imediatamente com `tenant.ErrMissingTenant`.
- **Unicidade por tenant**: e-mails (minúsculas/trim) e telefones (somente dígitos com `+` opcional) são únicos dentro do mesmo tenant, mas podem existir em tenants diferentes.
- **Imutabilidade defensiva**: `Contact.Clone()` clona `Tags` e `CustomFields` em todas as leituras e escritas do `MemoryStore`.
- **Proteção na exportação CSV**: `ExportCSV` ativa `SanitizeFormulas: true` por padrão, prevenindo CSV Formula Injection em planilhas.

## Exemplo de Uso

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

	c1, _, err := svc.UpsertByEmail(ctx, contacts.Contact{
		Name:  "Ana Silva",
		Email: "Ana@Acme.com",
		Tags:  []string{"vip"},
	})
	if err != nil {
		log.Fatal(err)
	}

	res, err := svc.ImportCSV(ctx, strings.NewReader("nome;email;telefone\nAna;ana@acme.com;+55 11 99999-0000\n"), contacts.ImportOptions{})
	if err != nil {
		log.Fatal(err)
	}

	var buf bytes.Buffer
	if err := svc.ExportCSV(ctx, &buf, contacts.Filter{}); err != nil {
		log.Fatal(err)
	}

	fmt.Println(c1.ID, res.Created, res.Updated, buf.Len())
}
```

## Operações Principais

- **CRUD e consulta**: `Create`, `Get`, `Update`, `Delete`, `List` (com `Query`, `OwnerID`, `Tag`, `Limit` e `Offset`).
- **Busca e deduplicação**: `FindByEmail`, `FindByPhone`, `FindByHandle`, `UpsertByEmail`, `UpsertByPhone`.
- **Mesclagem**: `Merge(ctx, primaryID, duplicateID)` combina campos faltantes, tags, notas e `CustomFields` no contato principal e remove o duplicado.
- **CSV nativo**: `ImportCSV` (detecção automática de `,` ou `;` e BOM UTF-8) e `ExportCSV` (com sanitização de fórmulas).
