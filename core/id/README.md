# `core/id`: IDs Ordenáveis e Prefixados para Go (ULID, UUIDv7 e PrefixID)

[![Go Reference](https://pkg.go.dev/badge/github.com/promovaweb/go-sdk/core/id.svg)](https://pkg.go.dev/github.com/promovaweb/go-sdk/core/id)

O pacote `id` (`github.com/promovaweb/go-sdk/core/id`) fornece geração, validação e serialização de identificadores ordenáveis por tempo para APIs e bancos de dados, escrito 100% com a biblioteca padrão do Go (`go 1.27`, zero dependências externas e zero CGO).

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

---

## Instalação e Dependências

```bash
go get github.com/promovaweb/go-sdk/core/id
```

- **Módulo:** `github.com/promovaweb/go-sdk/core/id`
- **Pacote Go:** `id`
- **Versão mínima do Go:** `go 1.27`
- **Dependências diretas:** nenhuma (100% biblioteca padrão pura do Go).

---

## Por que usar `core/id`?

1. **Ordenação temporal em B-Trees:** tanto `ULID` quanto `UUIDv7` armazenam um timestamp de 48 bits em milissegundos nos bytes iniciais, evitando fragmentação de índices em PostgreSQL, MySQL e SQLite.
2. **Monotonicidade estrita no mesmo milissegundo:** o `Generator` do `ULID` é thread-safe (`sync.Mutex`) e incrementa os 80 bits de entropia quando múltiplas chamadas ocorrem no mesmo milissegundo (ou em caso de pequena regressão de relógio).
3. **IDs autoexplicativos em APIs:** `PrefixID` gera valores no formato `<prefix>_<ulid>` (ex.: `usr_01J...`, `ord_01J...`, `inv_01J...`) com validação estrita `^[a-z][a-z0-9]{1,15}$`.
4. **Integração nativa com Go:** todos os tipos implementam `encoding.TextMarshaler`, `encoding.TextUnmarshaler`, `json.Marshaler`, `json.Unmarshaler`, `database/sql.Scanner` e `database/sql/driver.Valuer`.

---

## Comparativo dos Tipos

| Tipo | Tamanho | Formato textual | Timestamp | Monotônico | Uso recomendado |
| --- | --- | --- | --- | --- | --- |
| `ULID` | 16 bytes | 26 chars Crockford Base32 | 48 bits (ms) | Sim (via `Generator`) | Chaves internas ordenáveis e logs |
| `UUID` (v7) | 16 bytes | 36 chars (`8-4-4-4-12`) | 48 bits (ms) | Timestamp + aleatório | Interoperabilidade com colunas `UUID` RFC 9562 |
| `PrefixID` | prefixo + `ULID` | `<prefix>_<ulid>` | 48 bits (ms) | Sim (via `ULID`) | IDs públicos de API REST/GraphQL/MCP |

---

## Exemplos de Uso

### 1. ULID Monotônico e Extração de Timestamp

```go
package main

import (
	"fmt"
	"time"

	"github.com/promovaweb/go-sdk/core/id"
)

func main() {
	u1, err := id.NewULID()
	if err != nil {
		panic(err)
	}
	u2, err := id.NewULID()
	if err != nil {
		panic(err)
	}

	fmt.Println("u1:", u1.String())
	fmt.Println("u2:", u2.String())
	fmt.Println("ordenado:", u1.Compare(u2) < 0)
	fmt.Println("criado em:", u1.Time().Format(time.RFC3339Nano))

	// Parse tolerante a maiúsculas/minúsculas e aliases Crockford (I/L -> 1, O -> 0)
	parsed, err := id.ParseULID("01arz3ndektsv4rrffq69g5fav")
	if err != nil {
		panic(err)
	}
	fmt.Println("parse:", parsed.String())
}
```

### 2. UUIDv7 conforme RFC 9562

```go
package main

import (
	"fmt"

	"github.com/promovaweb/go-sdk/core/id"
)

func main() {
	u, err := id.NewUUIDv7()
	if err != nil {
		panic(err)
	}

	fmt.Println("uuidv7:", u.String())
	fmt.Println("versão:", u.Version())  // 7
	fmt.Println("variante:", u.Variant()) // 2 (RFC 9562)
	fmt.Println("instante:", u.Time())

	parsed, err := id.ParseUUID(u.String())
	if err != nil {
		panic(err)
	}
	fmt.Println("igual:", parsed == u)
}
```

### 3. PrefixID em Structs JSON e Validação de API

```go
package main

import (
	"encoding/json"
	"fmt"

	"github.com/promovaweb/go-sdk/core/id"
)

type Order struct {
	ID         id.PrefixID `json:"id"`
	CustomerID id.PrefixID `json:"customer_id"`
}

func main() {
	order := Order{
		ID:         id.MustNew("ord"),
		CustomerID: id.MustNew("cus"),
	}

	payload, err := json.Marshal(order)
	if err != nil {
		panic(err)
	}
	fmt.Println("json:", string(payload))

	// Valida que o ID recebido na rota pertence ao recurso esperado.
	checked, err := id.MustHavePrefix(order.ID.String(), "ord")
	if err != nil {
		panic(err)
	}
	fmt.Println("prefixo:", checked.Prefix(), "ulid:", checked.ULID())
}
```

---

## Referência da API

### ULID (`ulid.go`)

- `type ULID [16]byte`
- `type Generator struct`
- `NewGenerator(entropy io.Reader) *Generator`
- `NewULID() (ULID, error)` / `MustNewULID() ULID`
- `NewULIDAt(t time.Time) (ULID, error)`
- `(g *Generator) NewULID() (ULID, error)` / `(g *Generator) NewULIDAt(t time.Time) (ULID, error)`
- `ParseULID(s string) (ULID, error)` / `MustParseULID(s string) ULID`
- `(u ULID) String() string`
- `(u ULID) Time() time.Time`
- `(u ULID) IsZero() bool`
- `(u ULID) Compare(other ULID) int`
- Interfaces: `MarshalText`, `UnmarshalText`, `MarshalJSON`, `UnmarshalJSON`, `Value`, `Scan`

### UUIDv7 (`uuidv7.go`)

- `type UUID [16]byte`
- `NewUUIDv7() (UUID, error)` / `MustNewUUIDv7() UUID`
- `NewUUIDv7At(t time.Time) (UUID, error)`
- `ParseUUID(s string) (UUID, error)`
- `(u UUID) String() string`
- `(u UUID) Version() byte`
- `(u UUID) Variant() byte`
- `(u UUID) Time() time.Time`
- `(u UUID) IsZero() bool`
- Interfaces: `MarshalText`, `UnmarshalText`, `MarshalJSON`, `UnmarshalJSON`, `Value`, `Scan`

### PrefixID (`prefix.go`)

- `type PrefixID struct`
- `New(prefix string) (PrefixID, error)` / `MustNew(prefix string) PrefixID`
- `Parse(s string) (PrefixID, error)`
- `MustHavePrefix(s, expectedPrefix string) (PrefixID, error)`
- `(p PrefixID) Prefix() string`
- `(p PrefixID) ULID() ULID`
- `(p PrefixID) Time() time.Time`
- `(p PrefixID) String() string`
- `(p PrefixID) IsZero() bool`
- Interfaces: `MarshalText`, `UnmarshalText`, `MarshalJSON`, `UnmarshalJSON`, `Value`, `Scan`

### Erros Sentinela (`errors.go`)

- `ErrInvalidULID`: string ou bytes não representam um ULID válido.
- `ErrInvalidUUID`: string ou bytes não representam um UUID válido.
- `ErrInvalidPrefix`: prefixo fora do padrão `^[a-z][a-z0-9]{1,15}$`.
- `ErrInvalidPrefixID`: formato inválido de `<prefix>_<ulid>`.
- `ErrPrefixMismatch`: prefixo diferente do exigido em `MustHavePrefix`.
- `ErrEntropyOverflow`: estouro dos 80 bits de entropia do ULID no mesmo milissegundo.

---

## Testes Offline

```bash
cd core/id
GOWORK=off go vet ./...
GOWORK=off go test -race -v ./...
```

---

## Licença

MIT — consulte o arquivo `LICENSE` na raiz do repositório.
