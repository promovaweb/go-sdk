# Referência: `infra/search` (Busca Global Unificada e BM25 Multi-Tenant)

Use o módulo `github.com/promovaweb/go-sdk/infra/search` (pacote `search`) para adicionar busca global instantânea (`Ctrl+K` / Command Palette), *autocomplete* por prefixo, *Full-Text Search* BM25 em português, facetas por entidade e sincronização automática via `runtime/events`.

## Importação e Dependências

```go
import "github.com/promovaweb/go-sdk/infra/search"
```

- **Go:** `go 1.27`, biblioteca padrão pura, zero CGO, zero `replace`.
- **Módulos internos:** `core/identity v0.40.0`, `core/tenant v0.40.0`, `runtime/events v0.40.0`.

## Quando Usar

- Busca unificada transversal (`deal`, `ticket`, `task`, `contact`, `product`, `knowledge`, `comment`).
- *Autocomplete* tolerante a falta de acentuação PT-BR (`cobranca` encontra `Cobrança`) e erros de digitação (`Fuzzy: true`, Levenshtein ≤ 1 em termos ≥ 5 caracteres).
- Renderização segura de snippets HTML com `<mark>` e escape anti-XSS automático.
- Filtragem combinada por `AllowedRoles` do `identity.Actor` e `AccessFilter` customizado (`core/authz`).

## Construtores e Superfície Principal

```go
// 1. Índice em memória ou SQL portável (*sql.DB)
memIdx := search.NewMemoryIndex()
sqlIdx, err := search.NewSQLIndex(
	db,
	search.WithDialect(search.DialectPostgres),
	search.WithPostgresPlaceholders(), // ? por padrão; $1 no PostgreSQL
)
fsys := search.Migrations() // contém 0001_create_search_tables.sql

// 2. Serviço multi-tenant fail-closed
svc := search.NewService(
	memIdx,
	search.WithAccessFilter(func(ctx context.Context, actor *identity.Actor, doc search.Document) bool {
		return true
	}),
	search.WithClock(time.Now),
)

// 3. Indexação e remoção
saved, err := svc.IndexDocument(ctx, search.Document{
	EntityType:   "deal",
	EntityID:     "deal_1",
	Title:        "Proposta Comercial Enterprise",
	Body:         "Escopo técnico de implantação e suporte.",
	Tags:         []string{"vip", "2027"},
	Metadata:     map[string]string{"owner_id": "usr_1"},
	AllowedRoles: []string{"sales", "admin"},
	Visibility:   search.VisibilityRestricted,
})
err = svc.IndexBatch(ctx, docs)
err = svc.Delete(ctx, saved.ID)
err = svc.DeleteByEntity(ctx, "deal", "deal_1")

// 4. Consulta BM25 (Title > Tags > Body)
res, err := svc.Search(ctx, search.Query{
	Text:        "implantacao enterpris",
	EntityTypes: []string{"deal", "ticket"},
	Tags:        []string{"vip"},
	Limit:       20,
	Offset:      0,
	Highlight:   true,
	Fuzzy:       true,
})
// res.Hits ([]search.Hit com Document, Score, TitleHighlight, SnippetHighlight)
// res.Total (int) e res.Facets (map[string]int por EntityType)
```

## Auto-Indexação com `runtime/events` (`EventIndexer`)

```go
indexer := search.NewEventIndexer(svc)
defer indexer.Close()

indexer.RegisterEventMapper("tickets.ticket.*", func(ctx context.Context, ev events.Event) (search.EventAction, error) {
	if ev.Topic == "tickets.ticket.deleted" {
		return search.DeleteEntityAction("ticket", entityID), nil
	}
	return search.UpsertAction(search.Document{
		EntityType: "ticket",
		EntityID:   entityID,
		Title:      title,
		Body:       body,
	}), nil
})

err := indexer.Attach(bus, "acme") // ou indexer.AttachTenant(tenantCtx, bus)
```

## Regras de Segurança e Erros

- Todas as operações do `Service` chamam `tenant.Require(ctx)` (*fail-closed* com `tenant.ErrMissingTenant`).
- `Document.TenantID` divergente do tenant no contexto retorna `search.ErrInvalidDocument`.
- Documentos bloqueados por `AllowedRoles` ou `AccessFilter` nunca entram em `Hits`, `Total` ou `Facets`.
- `HighlightText` e `HighlightSnippet` sempre escapam HTML com `html.EscapeString` antes de inserir `<mark>...</mark>`.
- Erros sentinela: `search.ErrNotFound`, `search.ErrInvalidDocument`, `search.ErrNilDB`.

## Validação Offline

```bash
go vet ./infra/search/... && go test -race -v ./infra/search/...
```
