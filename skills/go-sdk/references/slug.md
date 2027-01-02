# `core/slug` — Slugs PT-BR/Unicode, ShortID, Unicidade SQL e Histórico 301

Módulo independente (`stdlib` pura, zero dependências externas) para geração de slugs PT-BR/Latin, ShortIDs seguros com `crypto/rand` (sem viés de módulo), validação com palavras reservadas, unicidade plugável (`CheckerFunc` e `SQLChecker` anti-SQLi) e histórico de renomeações para redirects HTTP 301.

## Instalação

```bash
go get github.com/promovaweb/go-sdk/core/slug
```

## Quando usar e integrações

- **Quando usar**: gerar URLs amigáveis para posts, produtos, páginas ou contas, criar IDs curtos legíveis (`usr_k7x9m2p4`), garantir unicidade por tenant no banco e resolver redirects 301 de slugs antigos.
- **Integrações recomendadas**:
  - `core/tenant` para passar o `tenantID` em `WithTenantFilter` no `SQLChecker` e em `HistoryEntry`.
  - `infra/http` ou `net/http` para emitir `301 Moved Permanently` quando `ResolveCurrent` retornar `redirected == true`.

## Exemplo completo de uso

```go
package main

import (
	"context"
	"fmt"
	"log"

	"github.com/promovaweb/go-sdk/core/slug"
)

func main() {
	ctx := context.Background()

	s := slug.Slugify("Atenção: Configuração Avançada!", slug.WithMaxLength(24))
	fmt.Printf("slug=%q válido=%v\n", s, slug.IsValid(s))

	idGen := slug.NewGenerator(
		slug.WithMode(slug.ModeRandom),
		slug.WithPrefix("usr"),
		slug.WithRandomLength(8),
	)
	id, err := idGen.Generate("")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("shortid:", id)

	taken := map[string]bool{"guia-go": true}
	checker := slug.CheckerFunc(func(_ context.Context, candidate string) (bool, error) {
		return taken[candidate], nil
	})

	uniqueGen := slug.NewGenerator(
		slug.WithCollisionStrategy(slug.CollisionSequential),
		slug.WithMaxAttempts(20),
	)
	unique, err := uniqueGen.GenerateUnique(ctx, "Guia Go", checker)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("único:", unique) // guia-go-2

	hist := slug.NewMemoryHistoryStore()
	_ = hist.RecordChange(ctx, slug.HistoryEntry{
		TenantID:    "acme",
		EntityType:  "post",
		EntityID:    "1",
		OldSlug:     "guia-antigo",
		CurrentSlug: unique,
	})
	current, redirected, err := hist.ResolveCurrent(ctx, "acme", "post", "guia-antigo")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("current=%s redirected=%v\n", current, redirected)
}
```

## Referência da API

### Constantes, modos e estratégias

- `DefaultAlphabet = "23456789abcdefghjkmnpqrstuvwxyz"` (sem `0`, `1`, `i`, `l`, `o`).
- Modos: `ModeText`, `ModeTextWithSuffix`, `ModeRandom`.
- Colisão: `CollisionSequential` (`post-2`), `CollisionRandomSuffix` (`post-k7x9`).
- Placeholders SQL: `PlaceholderQuestion` (`?`), `PlaceholderDollar` (`$1`).
- Palavras reservadas: `DefaultReserved() []string`.

### Funções e opções `With*`

- `Slugify(input string, opts ...Option) string`
- `RandomCode(length int, alphabet string) (string, error)` — `crypto/rand` com *rejection sampling*.
- `Validate(s string, opts ...Option) error`, `IsValid(s string, opts ...Option) bool`.
- `NewGenerator(opts ...Option) *Generator`: `Generate(input)`, `GenerateUnique(ctx, input, checker)`.
- Opções: `WithMode`, `WithSeparator('-' | '_')`, `WithMaxLength`, `WithMinLength`, `WithLowercase`, `WithSuffixLength`, `WithRandomLength`, `WithAlphabet`, `WithPrefix`, `WithReserved`, `WithoutDefaultReserved`, `WithCollisionStrategy`, `WithMaxAttempts`.

### Unicidade SQL (anti-SQLi)

- `NewSQLChecker(db, table, column, opts ...SQLOption)` — valida identificadores contra `^[a-zA-Z_][a-zA-Z0-9_]*$`, retornando `ErrInvalidIdentifier` se inválido.
- `SQLOption`: `WithTenantFilter(tenantCol, tenantID)`, `WithExcludeID(idCol, id)`, `WithPlaceholderStyle(style)`.
- Métodos: `BuildQuery(slug)`, `Exists(ctx, slug)`.

### Histórico de redirects 301

- `NewMemoryHistoryStore()` — implementa `HistoryStore` (`RecordChange`, `ResolveCurrent`, `ListByEntity`).
- `ResolveCurrent` resolve cadeias `A -> B -> C` para `C` com `redirected = true` e mantém conjunto `visited` contra ciclos.

## Links

- README: https://github.com/promovaweb/go-sdk/blob/main/core/slug/README.md
- Guia completo: https://github.com/promovaweb/go-sdk/blob/main/docs/modules/slug.md
