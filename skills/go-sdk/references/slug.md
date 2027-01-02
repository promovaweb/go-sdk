# Usar `slug`

O módulo `github.com/promovaweb/go-sdk/core/slug` fornece geração de slugs PT-BR/Unicode, ShortIDs com `crypto/rand`, validação com palavras reservadas, unicidade plugável (`CheckerFunc` e `SQLChecker` anti-SQLi) e histórico de slugs para redirects HTTP 301 (`go 1.27`, stdlib pura, zero dependências externas).

## Instalação

```bash
go get github.com/promovaweb/go-sdk/core/slug
```

## Recursos Principais

- **Slugs e ShortIDs:**
  - `Slugify(input, opts...)`: transliteração PT-BR/Latin, `WithSeparator('-' | '_')`, `WithMaxLength`, `WithLowercase`.
  - `RandomCode(length, alphabet)`: `crypto/rand` com `DefaultAlphabet` (`23456789abcdefghjkmnpqrstuvwxyz`).
  - `NewGenerator(opts...).Generate(input)`: `ModeText`, `ModeTextWithSuffix` (`WithSuffixLength`, `WithPrefix`), `ModeRandom` (ex.: `usr_k7x9m2p4`).
  - `Validate(s, opts...)`, `IsValid(s, opts...)`, `DefaultReserved()`, `WithReserved(...)`, `WithoutDefaultReserved()`.
- **Unicidade:**
  - `GenerateUnique(ctx, input, checker)` com `CollisionSequential` (`post-2`), `CollisionRandomSuffix` (`post-k7x9`) e `WithMaxAttempts` (padrão 20).
  - `NewSQLChecker(db, table, column, opts...)`: valida identificadores contra SQLi (`ErrInvalidIdentifier`), suporta `WithTenantFilter`, `WithExcludeID`, `WithPlaceholderStyle(PlaceholderQuestion | PlaceholderDollar)`.
- **Histórico 301:**
  - `NewMemoryHistoryStore()`: `RecordChange`, `ResolveCurrent` (resolve cadeias `A -> B -> C` para `C` com `redirected = true`), `ListByEntity`.

## Verificação

```bash
cd core/slug && GOWORK=off go vet ./... && GOWORK=off go test -race -v ./...
```
