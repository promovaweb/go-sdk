# `modules/tags`

[![Go Reference](https://pkg.go.dev/badge/github.com/promovaweb/go-sdk/modules/tags.svg)](https://pkg.go.dev/github.com/promovaweb/go-sdk/modules/tags)

O módulo `modules/tags` oferece taxonomia e associação polimórfica de tags multi-tenant em Go. Toda operação exige um tenant válido em `context.Context` (comportamento fail-closed via `tenant.FromContext`), garantindo isolamento estrito entre clientes.

---

## Instalação e Dependências

```bash
go get github.com/promovaweb/go-sdk/modules/tags
```

- **Módulo:** `github.com/promovaweb/go-sdk/modules/tags`
- **Versão mínima do Go:** `go 1.27`
- **Dependência:** `github.com/promovaweb/go-sdk/core/tenant`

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
	"context"
	"fmt"
	"log"

	"github.com/promovaweb/go-sdk/modules/tags"
	"github.com/promovaweb/go-sdk/core/tenant"
)

func main() {
	svc := tags.NewService(tags.NewMemoryStore())

	ctx, err := tenant.WithTenant(context.Background(), "acme")
	if err != nil {
		log.Fatal(err)
	}

	// Criação idempotente por (tenant, type, slug)
	urgente, err := svc.FindOrCreate(ctx, "Urgente!", "priority")
	if err != nil {
		log.Fatal(err)
	}
	backend, err := svc.FindOrCreate(ctx, "Back-end", "area")
	if err != nil {
		log.Fatal(err)
	}

	ticket := tags.Subject{Type: "ticket", ID: "tk_1042"}

	// Associa tags ao subject
	if err := svc.Attach(ctx, ticket, urgente.ID, backend.ID); err != nil {
		log.Fatal(err)
	}

	// Consulta tags do subject
	attached, err := svc.TagsForSubject(ctx, ticket)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Tags do ticket (%d): %s, %s\n", len(attached), attached[0].Slug, attached[1].Slug)

	// Consulta reversa: quais tickets possuem a tag "urgente"
	ids, err := svc.SubjectsWithTag(ctx, urgente.ID, "ticket")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("Tickets urgentes:", ids)

	// Substitui o conjunto de tags do subject
	if err := svc.Sync(ctx, ticket, backend.ID); err != nil {
		log.Fatal(err)
	}
}
```

---

## Referência da API

### Tipos Exportados

- **`Tag`**: representa uma tag isolada por tenant.
  - `ID string`: identificador único da tag.
  - `TenantID string`: identificador do tenant proprietário.
  - `Name string`: nome original de exibição.
  - `Slug string`: slug ASCII lowercase gerado por `Slugify`.
  - `Type string`: categoria opcional da tag (por exemplo, `"priority"`, `"area"`).
  - `Color string`: cor opcional associada à tag.
  - `Order int`: prioridade de ordenação em listagens.
  - `CreatedAt time.Time`: data e hora de criação.
- **`Subject`**: identifica uma entidade polimórfica que recebe tags.
  - `Type string`: tipo da entidade (por exemplo, `"post"`, `"ticket"`, `"customer"`).
  - `ID string`: identificador da entidade.
  - `Validate() error`: valida que `Type` e `ID` não estão vazios.
- **`Store`**: interface de persistência multi-tenant para tags e associações.
- **`MemoryStore`**: implementação thread-safe em memória de `Store`, isolada por `TenantID`.
- **`Service`**: serviço de domínio que exige `tenant.FromContext(ctx)` em todas as operações.
- **`Option`**: opção funcional de configuração para `NewService`.

### Funções e Construtores

- **`Slugify(name string) string`**: normaliza um nome para slug ASCII lowercase separado por hífens, removendo acentos e pontuação.
- **`NewMemoryStore() *MemoryStore`**: cria uma store em memória pronta para testes offline e prototipação.
- **`NewService(store Store, opts ...Option) *Service`**: instancia o serviço. Quando `store` é `nil`, utiliza `NewMemoryStore()`.
- **`WithClock(now func() time.Time) Option`**: define o relógio usado para preencher `Tag.CreatedAt`.
- **`WithIDGenerator(gen func() string) Option`**: define o gerador de IDs para novas tags.

### Métodos de `Service`

- **`FindOrCreate(ctx context.Context, name, tagType string) (Tag, error)`**: busca ou cria uma tag de forma idempotente pela chave `(tenant, tagType, Slugify(name))`.
- **`List(ctx context.Context, tagType string) ([]Tag, error)`**: lista tags do tenant atual, filtrando por `tagType` quando informado.
- **`Delete(ctx context.Context, tagID string) error`**: remove a tag e todas as suas associações no tenant atual.
- **`Attach(ctx context.Context, subject Subject, tagIDs ...string) error`**: associa uma ou mais tags ao `subject`.
- **`Detach(ctx context.Context, subject Subject, tagIDs ...string) error`**: remove a associação das tags informadas do `subject`.
- **`Sync(ctx context.Context, subject Subject, tagIDs ...string) error`**: substitui todas as tags do `subject` pela lista informada.
- **`TagsForSubject(ctx context.Context, subject Subject) ([]Tag, error)`**: retorna todas as tags associadas ao `subject`.
- **`SubjectsWithTag(ctx context.Context, tagID, subjectType string) ([]string, error)`**: retorna os IDs dos subjects do tipo `subjectType` que possuem `tagID`.

### Migrations SQL & SQLStore

- **`Migrations() fs.FS`**: retorna os arquivos SQL embarcados (`0001_create_tags_tables.sql`) compatíveis com `infra/db.Migrator` (PostgreSQL e SQLite).
- **`NewSQLStore(db *sql.DB, opts ...SQLOption) (*SQLStore, error)`**: implementação de `Store` sobre `*sql.DB` em stdlib pura (zero CGO), com isolamento por `TenantID`.
- **`WithPostgresPlaceholders() SQLOption`**: reescreve placeholders `?` para `$1, $2, ...` quando usado com PostgreSQL.

### Erros Sentinelas

- **`tenant.ErrMissingTenant`**: retornado em qualquer operação quando não há tenant válido no contexto.
- **`ErrInvalidName`**: nome vazio ou incapaz de gerar um slug válido.
- **`ErrInvalidSubject`**: `Subject.Type` ou `Subject.ID` vazio.
- **`ErrInvalidTagID`**: identificador de tag vazio.
- **`ErrNotFound`**: tag inexistente no tenant atual.

---

## Conceitos, Arquitetura e Segurança

### Multi-tenancy Fail-Closed

Todas as operações de `Service` exigem um tenant válido em `context.Context`
via `tenant.FromContext`. Sem tenant, retornam `tenant.ErrMissingTenant`.

### Normalização por Slug

`Slugify` converte nomes livres em slugs ASCII lowercase separados por hífens,
garantindo idempotência em `FindOrCreate` pela chave `(tenant, type, slug)`.

### Associações Polimórficas

Com `Subject{Type, ID}`, o mesmo conjunto de tags pode ser aplicado a tickets,
contatos, negócios, documentos ou qualquer outra entidade do sistema.

---

## Testes Offline

```bash
cd modules/tags && go vet ./... && go test -race -v ./...
```

---

## Exportação Laravel

```bash
gosdk migrations export --modules tags --format laravel
```

---

## Licença

MIT. Consulte o arquivo `LICENSE` na raiz do repositório.

