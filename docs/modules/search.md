# `infra/search` — Busca Global Unificada e Full-Text Search Multi-Tenant

O módulo `github.com/promovaweb/go-sdk/infra/search` (pacote `search`) implementa busca global unificada (`Ctrl+K` / Command Palette) e *Full-Text Search* multi-tenant *fail-closed* em biblioteca padrão pura do Go (`go 1.27`), integrado nativamente a `core/tenant`, `core/identity` e `runtime/events`.

## Instalação

```bash
go get github.com/promovaweb/go-sdk/infra/search
```

## Visão Geral e Capacidades

- **Zero dependências externas e zero CGO:** usa exclusivamente a biblioteca padrão do Go mais `core/identity`, `core/tenant` e `runtime/events`.
- **Documento Polimórfico (`Document`):** indexa registros de qualquer módulo (`deal`, `ticket`, `task`, `contact`, `product`, `knowledge`, `comment`) com `ID`, `TenantID`, `EntityType`, `EntityID`, `Title`, `Body`, `Tags`, `Metadata`, `AllowedRoles`, `Visibility` e `UpdatedAt`.
- **Normalização PT-BR e Ranking BM25:** remove acentos e cedilha (`NormalizeText`, `Tokenize`), aplica pontuação BM25 ponderada por campo (`Title` > `Tags` > `Body`), suporta *autocomplete* por prefixo em tempo de digitação e tolerância a erros de digitação (distância de edição Levenshtein ≤ 1 para termos ≥ 5 caracteres quando `Query.Fuzzy: true`).
- **Highlight Anti-XSS:** escapa todo HTML bruto com `html.EscapeString` antes de aplicar `<mark>...</mark>` nos termos encontrados, impedindo injeção de `<script>` ou handlers inline em `TitleHighlight` e `SnippetHighlight`.
- **Facetas e Segurança *Fail-Closed*:** exige `tenant.Require(ctx)` em todas as chamadas, cruza `AllowedRoles` com os papéis do `identity.Actor` do contexto e executa `AccessFilter(ctx, actor, doc)` antes de contabilizar `Hits` e `Facets`.
- **Backends Plugáveis (`Index`):** `MemoryIndex` concorrente em memória e `SQLIndex` portável sobre `*sql.DB` (`?` para SQLite/MySQL/D1 e `$1` para PostgreSQL), acompanhado de `Migrations() fs.FS`.
- **Auto-Indexação (`EventIndexer`):** assina tópicos e wildcards no `runtime/events.Bus` para atualizar ou remover documentos automaticamente quando entidades mudam.

## Configuração do Serviço e Opções

```go
svc := search.NewService(
	search.NewMemoryIndex(),
	search.WithAccessFilter(func(ctx context.Context, actor *identity.Actor, doc search.Document) bool {
		return true
	}),
	search.WithClock(time.Now),
)
```

| Opção / Construtor | Descrição |
| --- | --- |
| `NewMemoryIndex()` | Índice BM25 thread-safe em memória particionado por `TenantID`. |
| `NewSQLIndex(db, opts...)` | Índice persistente em `*sql.DB` usando a tabela `search_documents`. |
| `WithPostgresPlaceholders()` | Converte placeholders SQL de `?` para `$1, $2, ...`. |
| `WithDialect(dialect)` | Seleciona `DialectGeneric`, `DialectSQLite`, `DialectMySQL`, `DialectD1` ou `DialectPostgres`. |
| `WithAccessFilter(fn)` | Aplica autorização fina por documento antes de devolver resultados ou somar facetas. |
| `WithClock(fn)` | Substitui o relógio UTC usado em `UpdatedAt` quando omitido no documento. |

## Exemplo Completo: Indexação, Busca `Ctrl+K` e Auto-Indexação por Eventos

Em aplicações SaaS hospedadas em VPS Linux na [StayCloud](https://cart.staycloud.com/aff?aff=343&to=vps-cloud&utm_source=afiliado&utm_campaign=promovaweb) *(link de afiliado: a Promovaweb recebe comissão pelas contratações)*, o `EventIndexer` mantém a busca global sincronizada com os eventos de negócio do `runtime/events.Bus`:

```go
package main

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/promovaweb/go-sdk/core/identity"
	"github.com/promovaweb/go-sdk/core/tenant"
	"github.com/promovaweb/go-sdk/infra/search"
	"github.com/promovaweb/go-sdk/runtime/events"
)

func main() {
	bus := events.NewBus()
	defer bus.Close()

	svc := search.NewService(search.NewMemoryIndex())
	indexer := search.NewEventIndexer(svc)
	defer indexer.Close()

	indexer.RegisterEventMapper("crm.deal.*", func(_ context.Context, ev events.Event) (search.EventAction, error) {
		var payload struct {
			ID    string   `json:"id"`
			Title string   `json:"title"`
			Notes string   `json:"notes"`
			Roles []string `json:"roles"`
		}
		if err := json.Unmarshal(ev.Payload, &payload); err != nil {
			return search.IgnoreAction(), err
		}
		if ev.Topic == "crm.deal.deleted" {
			return search.DeleteEntityAction("deal", payload.ID), nil
		}
		return search.UpsertAction(search.Document{
			EntityType:   "deal",
			EntityID:     payload.ID,
			Title:        payload.Title,
			Body:         payload.Notes,
			AllowedRoles: payload.Roles,
			Tags:         []string{"comercial"},
		}), nil
	})

	_ = indexer.Attach(bus, "acme")

	ctx := tenant.MustWithTenant(context.Background(), "acme")
	_, _ = bus.Publish(ctx, "crm.deal.created", map[string]any{
		"id":    "deal_77",
		"title": "Renovação Anual Plataforma Enterprise",
		"notes": "Inclui migração dedicada e SLA 24x7.",
		"roles": []string{"sales", "admin"},
	})

	time.Sleep(20 * time.Millisecond)

	actorCtx := identity.WithActor(ctx, identity.Actor{
		ID:    "usr_1",
		Type:  identity.TypeUser,
		Roles: []string{"sales"},
	})

	res, err := svc.Search(actorCtx, search.Query{
		Text:      "renovacao enterpris",
		Highlight: true,
		Fuzzy:     true,
	})
	if err != nil {
		panic(err)
	}
	fmt.Printf("Total=%d Facets=%v Primeiro=%s\n",
		res.Total, res.Facets, res.Hits[0].TitleHighlight)
}
```

## Migrations SQL (`search.Migrations()`)

Para persistência relacional, aplique o arquivo `0001_create_search_tables.sql` exposto por `search.Migrations()`:

```go
ddl, err := fs.ReadFile(search.Migrations(), "0001_create_search_tables.sql")
if err != nil {
	return err
}
_, err = db.ExecContext(ctx, string(ddl))
```

A tabela `search_documents` define `PRIMARY KEY (tenant_id, id)` e índice único `(tenant_id, entity_type, entity_id)`, garantindo que reindexações da mesma entidade substituam o registro anterior sem duplicatas.

## Erros Sentinela

- `tenant.ErrMissingTenant`: contexto sem tenant válido (*fail-closed*).
- `search.ErrInvalidDocument`: documento sem `EntityType`, `EntityID`, sem `Title`/`Body`, ou com `TenantID` divergente do contexto.
- `search.ErrNotFound`: documento ausente na operação `Delete`.
- `search.ErrNilDB`: `*sql.DB` nulo passado para `NewSQLIndex`.

## Validação e Testes Offline

```bash
go vet ./infra/search/...
go test -race -v ./infra/search/...
```
