# Módulo `core/id` — IDs Ordenáveis e Prefixados

O módulo `core/id` (`github.com/promovaweb/go-sdk/core/id`, pacote `id`) fornece geração, validação e serialização de identificadores ordenáveis por tempo para APIs e bancos de dados, utilizando exclusivamente a biblioteca padrão do Go (`go 1.27`).

## Quando usar

- **Chaves primárias ordenáveis:** evite fragmentação de índices B-Tree em bancos relacionais utilizando `ULID` ou `UUIDv7` em vez de UUIDv4 totalmente aleatório.
- **IDs públicos de API:** exponha identificadores tipados no formato `<prefix>_<ulid>` (ex.: `usr_01J...`, `ord_01J...`) para impedir que um ID de cliente seja aceito por engano em um endpoint de pedido.
- **Microsserviços e concorrência:** gere identificadores unívocos e estritamente monotônicos em alta concorrência sem coordenação central.

## Instalação

```bash
go get github.com/promovaweb/go-sdk/core/id
```

Zero dependências externas e zero CGO.

## Primitivas Principais

### 1. ULID Monotônico (`ulid.go`)

Representado por `type ULID [16]byte`:
- 48 bits iniciais: timestamp Unix em milissegundos (big-endian).
- 80 bits finais: entropia criptográfica (`crypto/rand`).
- Codificação canônica: Crockford Base32 com 26 caracteres.
- Parser tolerante: case-insensitive, com suporte aos aliases Crockford (`I`/`L` -> `1`, `O` -> `0`).

```go
u1, err := id.NewULID()
if err != nil {
	return err
}
u2, err := id.NewULIDAt(time.Now().UTC())
if err != nil {
	return err
}
_ = u1.Compare(u2) // -1
_ = u1.Time()      // timestamp UTC embutido
```

O `Generator` mantém o último milissegundo e os últimos 80 bits protegidos por `sync.Mutex`. Quando duas ou mais chamadas acontecem no mesmo milissegundo, a entropia é incrementada em big-endian, preservando a ordem lexicográfica estrita.

### 2. UUIDv7 RFC 9562 (`uuidv7.go`)

Representado por `type UUID [16]byte`:
- 48 bits `unix_ts_ms`.
- 4 bits de versão fixados em `7` (`0b0111`).
- 2 bits de variante fixados em RFC 4122/9562 (`0b10`).
- 74 bits aleatórios de `crypto/rand`.

```go
u, err := id.NewUUIDv7()
if err != nil {
	return err
}
fmt.Println(u.String())   // xxxxxxxx-xxxx-7xxx-yxxx-xxxxxxxxxxxx
fmt.Println(u.Version())  // 7
fmt.Println(u.Variant())  // 2
fmt.Println(u.Time())     // timestamp UTC embutido
```

### 3. IDs Prefixados (`prefix.go`)

Representado por `type PrefixID struct`, no formato `<prefix>_<ulid>`.
O prefixo é validado contra `^[a-z][a-z0-9]{1,15}$`:

```go
userID, err := id.New("usr")
if err != nil {
	return err
}
parsed, err := id.MustHavePrefix(userID.String(), "usr")
if err != nil {
	return err // retorna ErrPrefixMismatch se o prefixo divergir
}
fmt.Println(parsed.Prefix(), parsed.ULID(), parsed.Time())
```

## Serialização Nativa (JSON, Text e SQL)

Os três tipos (`ULID`, `UUID` e `PrefixID`) implementam:
- `encoding.TextMarshaler` / `encoding.TextUnmarshaler`
- `encoding/json.Marshaler` / `encoding/json.Unmarshaler`
- `database/sql/driver.Valuer` / `database/sql.Scanner`

No `Scan`, `ULID` e `UUID` aceitam `nil`, `string`, `[]byte` de 16 bytes (binário bruto) ou `[]byte` textual. `PrefixID` aceita `nil`, `string` e `[]byte` textual.

## Tratamento de Erros

Todos os erros retornados podem ser verificados com `errors.Is`:

| Erro sentinela | Significado |
| --- | --- |
| `id.ErrInvalidULID` | Tamanho diferente de 26, caractere inválido ou overflow |
| `id.ErrInvalidUUID` | Formato diferente de `8-4-4-4-12` ou hex inválido |
| `id.ErrInvalidPrefix` | Prefixo fora de `^[a-z][a-z0-9]{1,15}$` |
| `id.ErrInvalidPrefixID` | Separador `_` ausente ou ULID inválido |
| `id.ErrPrefixMismatch` | Prefixo do ID diverge do esperado em `MustHavePrefix` |
| `id.ErrEntropyOverflow` | Estouro dos 80 bits de entropia no mesmo milissegundo |

## Validação Offline

```bash
cd core/id
GOWORK=off go vet ./...
GOWORK=off go test -race -v ./...
```
