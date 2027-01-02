# `modules/contacts`: Gestão Multi-Tenant de Contatos

[![Go Reference](https://pkg.go.dev/badge/github.com/promovaweb/go-sdk/modules/contacts.svg)](https://pkg.go.dev/github.com/promovaweb/go-sdk/modules/contacts)

O módulo `modules/contacts` oferece gestão completa de contatos multi-tenant em modo fail-closed, com normalização de e-mail, telefone e handle, deduplicação por tenant, mesclagem de duplicados (`Merge`) e importação/exportação CSV nativa integrada ao `infra/csv`.

---

## Instalação e Dependências

```bash
go get github.com/promovaweb/go-sdk/modules/contacts
```

- **Módulo:** `github.com/promovaweb/go-sdk/modules/contacts`
- **Versão mínima do Go:** `go 1.27`
- **Dependências:** `github.com/promovaweb/go-sdk/core/tenant`, `github.com/promovaweb/go-sdk/core/identity` e `github.com/promovaweb/go-sdk/infra/csv`.

---

<!-- apoio:inicio -->
<!-- markdownlint-capture -->
<!-- markdownlint-disable MD013 MD033 -->

## Apoio

Este projeto é aberto e gratuito. Obrigado às empresas que apoiam o trabalho da Promovaweb e ajudam a manter este repositório.

<table>
  <tr>
    <td width="50%" align="center" valign="top">
      <a href="https://cart.staycloud.com/aff?aff=343&amp;to=vps-cloud&amp;utm_source=afiliado&amp;utm_campaign=promovaweb&amp;utm_medium=readme&amp;utm_content=go-sdk" rel="sponsored noopener"><img src="https://media.promovaweb.com/apoiadores/staycloud.png" alt="StayCloud: feche o notebook, seus agentes continuam no servidor. VPS em São Paulo, com acesso root e NVMe."></a><br><br>
      <a href="https://cart.staycloud.com/aff?aff=343&amp;to=vps-cloud&amp;utm_source=afiliado&amp;utm_campaign=promovaweb&amp;utm_medium=readme&amp;utm_content=go-sdk" rel="sponsored noopener"><strong>StayCloud</strong></a><br>
      VPS no Brasil para aplicações e agentes de código.<br>
      <sub>Link de afiliado: a Promovaweb recebe comissão pelas contratações.</sub>
    </td>
    <td width="50%" align="center" valign="top">
      <a href="https://orkesio.com/?utm_source=github&amp;utm_medium=readme&amp;utm_campaign=promovaweb&amp;utm_content=go-sdk"><img src="https://media.promovaweb.com/apoiadores/orkesio.png" alt="Orkesio: uma chamada de API, mensagem entregue no WhatsApp. API de WhatsApp com suporte humano."></a><br><br>
      <a href="https://orkesio.com/?utm_source=github&amp;utm_medium=readme&amp;utm_campaign=promovaweb&amp;utm_content=go-sdk"><strong>Orkesio</strong></a><br>
      API para integrar o seu sistema ao WhatsApp.
    </td>
  </tr>
</table>

<!-- markdownlint-restore -->
<!-- apoio:fim -->

## Exemplo Completo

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

	ctx, err := tenant.WithTenant(context.Background(), "acme-prod")
	if err != nil {
		log.Fatal(err)
	}

	c, err := svc.Create(ctx, contacts.Contact{
		Name:    "Ana Silva",
		Email:   "Ana@Acme.com",
		Phone:   "+55 (11) 99999-1111",
		Handle:  "@anasilva",
		Company: "Acme Corp",
		Role:    "CTO",
		Tags:    []string{"vip", "cliente"},
	})
	if err != nil {
		log.Fatal(err)
	}

	csvData := "nome;email;telefone;empresa\nBruno;bruno@acme.com;+55 11 98888-2222;Acme\n"
	res, err := svc.ImportCSV(ctx, strings.NewReader(csvData), contacts.ImportOptions{})
	if err != nil {
		log.Fatal(err)
	}

	var out bytes.Buffer
	if err := svc.ExportCSV(ctx, &out, contacts.Filter{}); err != nil {
		log.Fatal(err)
	}

	fmt.Printf("Criado %s | Importados: %d (criados=%d, atualizados=%d)\n",
		c.ID, res.Report.Imported, res.Created, res.Updated)
}
```

---

## Referência da API

### Tipos Principais

- **`Contact`**: registro de contato isolado por tenant.
  - `ID`, `TenantID`, `Name`, `Email`, `Phone`, `Handle` (ex: `@usuario`), `Company`, `Role`, `OwnerID`, `Tags []string`, `CustomFields map[string]string`, `Notes`, `CreatedAt`, `UpdatedAt`.
  - `(c Contact) Clone() Contact`: cópia profunda defensiva de `Tags` e `CustomFields`.
- **`Filter`**: critérios de busca e paginação.
  - `Query`: busca case-insensitive em nome, e-mail, telefone, handle e empresa.
  - `OwnerID`, `Tag`, `Limit`, `Offset`.
- **`ImportOptions` / `ImportResult`**: configuração e relatório de importação CSV com `csv.ImportReport`, `Created` e `Updated`.

### Normalização e Deduplicação

- `NormalizeEmail(email string) string`: remove espaços e converte para minúsculas.
- `NormalizePhone(phone string) string`: mantém apenas dígitos com prefixo `+` opcional.
- `NormalizeHandle(handle string) string`: normaliza em minúsculas com prefixo `@`.
- `NormalizeTags(tags []string) []string`: remove espaços, vazios e duplicados.

### Persistência e Serviço

- **`Store`**, **`NewMemoryStore() *MemoryStore`** e **`NewSQLStore(db *sql.DB, opts ...SQLOption) (*SQLStore, error)`**: persistência multi-tenant com unicidade de e-mail e telefone por tenant (`MemoryStore` thread-safe em memória e `SQLStore` em `database/sql` puro, zero CGO).
- **`NewService(store Store, opts ...Option) *Service`**: suporta `WithClock` e `WithIDGenerator`. Se `OwnerID` estiver vazio e houver `identity.Actor` no contexto, o serviço preenche `OwnerID` automaticamente.
- **Métodos de `Service`** (todos fail-closed via `tenant.FromContext`):
  - `Create`, `Get`, `Update`, `Delete`, `List`
  - `FindByEmail`, `FindByPhone`, `FindByHandle`
  - `UpsertByEmail`, `UpsertByPhone`
  - `Merge(ctx, primaryID, duplicateID)`: mescla campos faltantes, tags, notas e `CustomFields` no contato principal e remove o duplicado.
  - `ImportCSV(ctx, r, opts)`: leitura streaming via `infra/csv` com detecção automática de `,` ou `;` e BOM UTF-8.
  - `ExportCSV(ctx, w, filter, opts...)`: exportação CSV via `infra/csv` com proteção contra CSV Formula Injection ativada por padrão.

## Migrations SQL & SQLStore

O módulo embute suas migrations SQL padrão compatíveis com PostgreSQL e SQLite via `embed.FS`, prontas para uso com `infra/db.Migrator`:

```go
migrator := db.NewMigrator(sqlDB, contacts.Migrations())
if err := migrator.Up(ctx); err != nil {
	log.Fatal(err)
}

store, err := contacts.NewSQLStore(sqlDB, contacts.WithPostgresPlaceholders())
if err != nil {
	log.Fatal(err)
}
svc := contacts.NewService(store)
```

- `Migrations() fs.FS`: retorna os arquivos SQL embutidos (`0001_create_contacts_tables.sql`).
- `WithPostgresPlaceholders()`: reescreve placeholders `?` para `$1, $2, ...` em PostgreSQL.
- `ErrNilDB`: retornado por `NewSQLStore` quando `db == nil`.

### Erros Exportados

- `ErrNotFound`, `ErrInvalidContactID`, `ErrInvalidContact`, `ErrInvalidEmail`, `ErrInvalidPhone`, `ErrInvalidHandle`, `ErrDuplicateEmail`, `ErrDuplicatePhone`, `ErrSameContact`.
- `tenant.ErrMissingTenant` / `tenant.ErrInvalidTenant` quando o contexto não possui tenant válido.

---

## Conceitos, Arquitetura e Segurança

### Multi-tenancy Fail-Closed

Toda operação de `Service` exige um tenant válido no `context.Context` via
`tenant.FromContext`. E-mail e telefone são únicos dentro de cada tenant.

### Normalização e Deduplicação

Os helpers `NormalizeEmail`, `NormalizePhone`, `NormalizeHandle` e
`NormalizeTags` padronizam dados de entrada antes da persistência. `Merge`
consolida dois contatos duplicados preservando campos preenchidos, tags, notas
e `CustomFields`.

### Segurança na Exportação CSV

`ExportCSV` utiliza `infra/csv`, que aplica proteção contra CSV Formula
Injection por padrão.

---

## Testes Offline

```bash
cd modules/contacts && go vet ./... && go test -race -v ./...
```

---

## Exportação Laravel

```bash
gosdk migrations export --modules contacts --format laravel
```

---

## Licença

MIT. Consulte o arquivo `LICENSE` na raiz do repositório.

