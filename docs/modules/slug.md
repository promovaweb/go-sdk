# Módulo `slug`

O módulo `github.com/promovaweb/go-sdk/core/slug` oferece um framework completo de slugs PT-BR/Unicode, códigos curtos aleatórios (ShortID), palavras reservadas, unicidade plugável (`CheckerFunc` e `SQLChecker` anti-SQLi) e histórico de slugs para redirects HTTP 301, usando apenas a biblioteca padrão do Go.

## Instalação e Dependências

```bash
go get github.com/promovaweb/go-sdk/core/slug
```

- **Import path:** `github.com/promovaweb/go-sdk/core/slug`
- **Go:** `1.27+`
- **Dependências:** nenhuma (stdlib pura).

---

## API Principal

- **Geração e Transliteração (`slug.go`):**
  - `Slugify(input string, opts ...Option) string`: transliteração PT-BR/Latin, separador (`'-'` ou `'_'`), `WithLowercase` e `WithMaxLength` inteligente.
  - `RandomCode(length int, alphabet string) (string, error)`: gera códigos com `crypto/rand` usando `DefaultAlphabet` sem caracteres ambíguos.
  - `Validate(s string, opts ...Option) error` e `IsValid(s string, opts ...Option) bool`.
  - `DefaultReserved() []string`: 26 palavras reservadas padrão.
  - `NewGenerator(opts ...Option) *Generator` com `Generate(input string)` nos modos `ModeText`, `ModeTextWithSuffix` e `ModeRandom`.
- **Unicidade (`unique.go`):**
  - `Checker` / `CheckerFunc` e `(*Generator).GenerateUnique(ctx, input, checker)` com `CollisionSequential` e `CollisionRandomSuffix`.
  - `NewSQLChecker(db *sql.DB, table, column string, opts ...SQLOption)` com validação estrita de identificadores (`^[a-zA-Z_][a-zA-Z0-9_]*$`), `WithTenantFilter`, `WithExcludeID` e `WithPlaceholderStyle` (`PlaceholderQuestion` / `PlaceholderDollar`).
- **Histórico 301 (`history.go`):**
  - `HistoryEntry`, `HistoryStore` e `MemoryHistoryStore` thread-safe com `RecordChange`, `ResolveCurrent` (cadeias `A -> B -> C`) e `ListByEntity`.
- **Erros (`errors.go`):**
  - `ErrEmptySlug`, `ErrInvalidSlug`, `ErrReservedSlug`, `ErrMaxAttemptsExceeded`, `ErrInvalidIdentifier`.

---

## Testes Offline

```bash
cd core/slug && GOWORK=off go vet ./... && GOWORK=off go test -race -v ./...
```
