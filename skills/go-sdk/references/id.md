# Referência Rápida: `core/id`

Módulo: `github.com/promovaweb/go-sdk/core/id` (pacote `id`, Go 1.27, zero dependências externas).

## Quando usar

Use `core/id` sempre que precisar gerar, validar ou serializar identificadores ordenáveis por tempo:
- `ULID`: 16 bytes, Crockford Base32 (26 chars), monotônico e thread-safe.
- `UUID`: UUIDv7 (RFC 9562), 16 bytes, formato `8-4-4-4-12`, versão `7`, variante `2`.
- `PrefixID`: formato `<prefix>_<ulid>` com validação `^[a-z][a-z0-9]{1,15}$`.

## Snippets Essenciais

### ULID Monotônico

```go
u, err := id.NewULID()
if err != nil {
	return err
}
ts := u.Time()
parsed, err := id.ParseULID(u.String())
_ = parsed.Compare(u) // 0
_ = ts
```

Para uso isolado ou testes determinísticos, crie um gerador dedicado:

```go
gen := id.NewGenerator(nil) // nil usa crypto/rand
u1, err := gen.NewULIDAt(fixedTime)
u2, err := gen.NewULIDAt(fixedTime) // estritamente maior que u1
```

### UUIDv7 (RFC 9562)

```go
u, err := id.NewUUIDv7()
if err != nil {
	return err
}
// u.Version() == 7, u.Variant() == 2
parsed, err := id.ParseUUID(u.String())
```

### PrefixID de API

```go
pid, err := id.New("ord")
if err != nil {
	return err
}
checked, err := id.MustHavePrefix(pid.String(), "ord")
if err != nil {
	return err // errors.Is(err, id.ErrPrefixMismatch)
}
_ = checked.Prefix() // "ord"
_ = checked.ULID()
_ = checked.Time()
```

## Interfaces Implementadas

Todos os tipos (`ULID`, `UUID`, `PrefixID`) implementam:
- `encoding.TextMarshaler` / `encoding.TextUnmarshaler`
- `encoding/json.Marshaler` / `encoding/json.Unmarshaler`
- `database/sql/driver.Valuer` / `database/sql.Scanner`

## Erros Sentinela

- `id.ErrInvalidULID`
- `id.ErrInvalidUUID`
- `id.ErrInvalidPrefix`
- `id.ErrInvalidPrefixID`
- `id.ErrPrefixMismatch`
- `id.ErrEntropyOverflow`

## Regras de Validação

- Prefixo de `PrefixID`: `^[a-z][a-z0-9]{1,15}$` (minúsculas, começa com letra, 2 a 16 chars).
- ULID: exatamente 26 chars Crockford Base32; aliases `I`/`L`->`1` e `O`->`0` aceitos no parse.
- UUID: 36 chars `xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx` (case-insensitive no parse).

## Teste Offline

```bash
cd core/id && GOWORK=off go vet ./... && GOWORK=off go test -race -v ./...
```
