# `core/slug` — Slugs PT-BR/Unicode, ShortID, Unicidade SQL e Histórico 301

## Visão Geral e Casos de Uso

O pacote `core/slug` converte títulos em slugs amigáveis para URLs com transliteração PT-BR/Latin, gera códigos curtos aleatórios (`RandomCode`/`ModeRandom`) com `crypto/rand`, bloqueia palavras reservadas, garante unicidade via `Checker` ou `SQLChecker` (com validação anti-SQLi) e rastreia histórico de renomeações para redirects HTTP 301. É **stdlib pura**.

- **Termfy Go**: gera IDs curtos legíveis com prefixo (`usr_k7x9m2p4`) usando alfabeto sem caracteres ambíguos (`0`, `1`, `i`, `l`, `o`).
- **Full-Stack Go**: cria slugs únicos multi-tenant no banco (`SQLChecker` com `WithTenantFilter` e `WithExcludeID`) e resolve redirects 301 com `HistoryStore`.
- **Laravel Go**: padroniza validação e normalização de slugs em artigos, produtos, contas e páginas públicas.

## Instalação

```bash
go get github.com/promovaweb/go-sdk/core/slug
```

Zero dependências externas (apenas stdlib Go).

## Arquitetura e Segurança

- **Anti-SQL injection**: `NewSQLChecker`, `WithTenantFilter` e `WithExcludeID` validam todos os identificadores SQL (`table`, `column`, `tenantCol`, `idCol`) contra `^[a-zA-Z_][a-zA-Z0-9_]*$`, retornando `ErrInvalidIdentifier` em entradas maliciosas. Todos os valores são passados como parâmetros (`?` ou `$1`).
- **Aleatoriedade sem viés**: `RandomCode` usa `crypto/rand` com *rejection sampling* para eliminar viés de módulo.
- **Proteção contra loops de redirect**: `MemoryHistoryStore.ResolveCurrent` mantém um conjunto `visited` ao seguir cadeias (`A -> B -> C`), evitando loop infinito mesmo se houver ciclo.
- **Truncamento inteligente**: `smartTruncate` evita cortar palavras no meio quando possível e remove separadores pendentes.

## Exemplos Completos de Código em Go

### Exemplo 1: Slugify PT-BR, validação e ShortID com prefixo

```go
package main

import (
	"fmt"

	"github.com/promovaweb/go-sdk/core/slug"
)

func main() {
	s := slug.Slugify("Atenção: Configuração Avançada!", slug.WithMaxLength(24))
	fmt.Println("slug:", s, "válido:", slug.IsValid(s))

	gen := slug.NewGenerator(
		slug.WithMode(slug.ModeRandom),
		slug.WithPrefix("usr"),
		slug.WithRandomLength(8),
	)
	id, err := gen.Generate("")
	if err != nil {
		panic(err)
	}
	fmt.Println("id:", id)
}
```

### Exemplo 2: Unicidade em memória e histórico de redirect 301

```go
package main

import (
	"context"
	"fmt"

	"github.com/promovaweb/go-sdk/core/slug"
)

func main() {
	ctx := context.Background()
	taken := map[string]bool{"guia-go": true}
	checker := slug.CheckerFunc(func(_ context.Context, s string) (bool, error) {
		return taken[s], nil
	})

	gen := slug.NewGenerator(slug.WithCollisionStrategy(slug.CollisionSequential))
	unique, err := gen.GenerateUnique(ctx, "Guia Go", checker)
	if err != nil {
		panic(err)
	}
	fmt.Println("único:", unique) // guia-go-2

	hist := slug.NewMemoryHistoryStore()
	_ = hist.RecordChange(ctx, slug.HistoryEntry{
		TenantID: "acme", EntityType: "post", EntityID: "1", OldSlug: "guia-antigo", CurrentSlug: unique,
	})
	current, redirected, _ := hist.ResolveCurrent(ctx, "acme", "post", "guia-antigo")
	fmt.Printf("current=%s redirected=%v\n", current, redirected)
}
```

## Referência Completa da API

### Constantes e modos

- `DefaultAlphabet = "23456789abcdefghjkmnpqrstuvwxyz"`
- `ModeText`, `ModeTextWithSuffix`, `ModeRandom`
- `CollisionSequential`, `CollisionRandomSuffix`
- `PlaceholderQuestion` (`?`), `PlaceholderDollar` (`$1`)
- `DefaultReserved() []string`

### Opções `With*`

- `WithMode(Mode)`, `WithSeparator(rune)`, `WithMaxLength(int)`, `WithMinLength(int)`, `WithLowercase(bool)`
- `WithSuffixLength(int)`, `WithRandomLength(int)`, `WithAlphabet(string)`, `WithPrefix(string)`
- `WithReserved(words ...string)`, `WithoutDefaultReserved()`
- `WithCollisionStrategy(CollisionStrategy)`, `WithMaxAttempts(int)`

### Funções e tipos principais

- `Slugify(input string, opts ...Option) string`
- `RandomCode(length int, alphabet string) (string, error)`
- `Validate(s string, opts ...Option) error`, `IsValid(s string, opts ...Option) bool`
- `Generator`: `NewGenerator(opts...)`, `Generate(input)`, `GenerateUnique(ctx, input, checker)`
- `Checker`, `CheckerFunc`
- `SQLChecker`: `NewSQLChecker(db, table, column, opts...)`, `BuildQuery(slug)`, `Exists(ctx, slug)`
- `SQLOption`: `WithTenantFilter(tenantCol, tenantID)`, `WithExcludeID(idCol, id)`, `WithPlaceholderStyle(style)`
- `HistoryEntry`, `HistoryStore`, `MemoryHistoryStore` (`NewMemoryHistoryStore()`, `RecordChange`, `ResolveCurrent`, `ListByEntity`).

## Testes Offline

```bash
cd core/slug && go test -race ./...
```

- Use `CheckerFunc` e `NewMemoryHistoryStore()` para testar colisões, cadeias de redirect e ciclos sem banco de dados.
- Teste `NewSQLChecker` com identificadores inválidos (ex.: `"users; DROP TABLE"`) para validar `ErrInvalidIdentifier`.
