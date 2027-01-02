# Referência Completa de API — `github.com/promovaweb/go-sdk/core/id`

> Gerado automaticamente via AST por `gosdk apidoc --write`. Não edite manualmente.

- Voltar para o guia do módulo: [README.md](./README.md)
- Resumo: 1 pacote(s), 4 tipo(s), 14 função(ões), 34 método(s), 0 constante(s), 6 variável(is)

## Pacote `id`

```go
import "github.com/promovaweb/go-sdk/core/id"
```

Package id fornece geração, validação e serialização de identificadores
ordenáveis por tempo para APIs e bancos de dados, usando exclusivamente a
biblioteca padrão do Go.

O pacote oferece três primitivas complementares:
  - [ULID]: identificador de 128 bits (48 bits timestamp em ms + 80 bits de
    entropia criptográfica) codificado em Crockford Base32 (26 caracteres),
    com gerador monotônico thread-safe.
  - [UUID]: identificador UUIDv7 conforme a RFC 9562 (48 bits timestamp em ms,
    versão 7 e variante RFC 4122/9562).
  - [PrefixID]: identificador de API no formato <prefix>_<ulid>, com validação
    estrita de prefixo (^[a-z][a-z0-9]{1,15}$).

Todos os tipos implementam [encoding.TextMarshaler],
[encoding.TextUnmarshaler], [encoding/json.Marshaler],
[encoding/json.Unmarshaler], [database/sql.Scanner] e
[database/sql/driver.Valuer].

### Variáveis e Erros

- `ErrEntropyOverflow`: ErrEntropyOverflow indica que os 80 bits de entropia do ULID estouraram no mesmo milissegundo.
- `ErrInvalidPrefix`: ErrInvalidPrefix indica que o prefixo não atende ao padrão ^[a-z][a-z0-9]{1,15}$.
- `ErrInvalidPrefixID`: ErrInvalidPrefixID indica que o valor não está no formato válido <prefix>_<ulid>.
- `ErrInvalidULID`: ErrInvalidULID indica que a string ou sequência de bytes não representa um ULID válido.
- `ErrInvalidUUID`: ErrInvalidUUID indica que a string ou sequência de bytes não representa um UUID válido.
- `ErrPrefixMismatch`: ErrPrefixMismatch indica que o prefixo do identificador diverge do esperado.

### Tipos

#### `type Generator` (struct)

```go
type Generator struct {
	mu       sync.Mutex
	entropy  io.Reader
	lastTime uint64
	lastRand [10]byte
}
```

Generator gera ULIDs monotônicos e ordenáveis de forma segura entre goroutines.

**Construtores:**

```go
func NewGenerator(entropy io.Reader) *Generator
```

- **Parâmetros:** `entropy io.Reader`
- **Retornos:** `*Generator`

NewGenerator cria um novo Generator usando crypto/rand por padrão quando
entropy for nil.

**Métodos:**

```go
func (g *Generator) NewULID() (ULID, error)
```

- **Retornos:** `ULID`, `error`

NewULID gera um novo ULID monotônico no Generator usando time.Now().

```go
func (g *Generator) NewULIDAt(t time.Time) (ULID, error)
```

- **Parâmetros:** `t time.Time`
- **Retornos:** `ULID`, `error`

NewULIDAt gera um novo ULID monotônico no Generator para o instante t.
Se t <= lastTime (mesmo milissegundo ou regressão de relógio), incrementa
os 80 bits de entropia para preservar a ordem lexicográfica estrita.

#### `type PrefixID` (struct)

```go
type PrefixID struct {
	prefix string
	ulid   ULID
}
```

PrefixID representa um identificador de API no formato <prefix>_<ulid>
(ex.: usr_01J..., ord_01J..., inv_01J...).

**Construtores:**

```go
func MustHavePrefix(s, expectedPrefix string) (PrefixID, error)
```

- **Parâmetros:** `s string`, `expectedPrefix string`
- **Retornos:** `PrefixID`, `error`

MustHavePrefix faz o parse de s e exige que o prefixo seja igual a expectedPrefix.

```go
func MustNew(prefix string) PrefixID
```

- **Parâmetros:** `prefix string`
- **Retornos:** `PrefixID`

MustNew gera um novo PrefixID e entra em panic em caso de erro.

```go
func New(prefix string) (PrefixID, error)
```

- **Parâmetros:** `prefix string`
- **Retornos:** `PrefixID`, `error`

New gera um novo PrefixID com o prefixo informado e um ULID monotônico.

```go
func Parse(s string) (PrefixID, error)
```

- **Parâmetros:** `s string`
- **Retornos:** `PrefixID`, `error`

Parse faz o parse de uma string no formato <prefix>_<ulid>.

**Métodos:**

```go
func (p PrefixID) IsZero() bool
```

- **Retornos:** `bool`

IsZero indica se o PrefixID não foi inicializado.

```go
func (p PrefixID) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON implementa json.Marshaler.

```go
func (p PrefixID) MarshalText() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalText implementa encoding.TextMarshaler.

```go
func (p PrefixID) Prefix() string
```

- **Retornos:** `string`

Prefix retorna o prefixo do identificador.

```go
func (p *PrefixID) Scan(src any) error
```

- **Parâmetros:** `src any`
- **Retornos:** `error`

Scan implementa database/sql.Scanner.

```go
func (p PrefixID) String() string
```

- **Retornos:** `string`

String retorna a representação canônica <prefix>_<ulid>.

```go
func (p PrefixID) Time() time.Time
```

- **Retornos:** `time.Time`

Time retorna o timestamp UTC embutido no ULID.

```go
func (p PrefixID) ULID() ULID
```

- **Retornos:** `ULID`

ULID retorna o ULID subjacente.

```go
func (p *PrefixID) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON implementa json.Unmarshaler.

```go
func (p *PrefixID) UnmarshalText(text []byte) error
```

- **Parâmetros:** `text []byte`
- **Retornos:** `error`

UnmarshalText implementa encoding.TextUnmarshaler.

```go
func (p PrefixID) Value() (driver.Value, error)
```

- **Retornos:** `driver.Value`, `error`

Value implementa database/sql/driver.Valuer.

#### `type ULID` (named)

```go
type ULID [16]byte
```

ULID é um identificador ordenável lexicograficamente de 128 bits
(48 bits timestamp em milissegundos + 80 bits de entropia criptográfica).

**Construtores:**

```go
func MustNewULID() ULID
```

- **Retornos:** `ULID`

MustNewULID gera um novo ULID monotônico e entra em panic em caso de erro.

```go
func MustParseULID(s string) ULID
```

- **Parâmetros:** `s string`
- **Retornos:** `ULID`

MustParseULID faz o parse de um ULID e entra em panic em caso de erro.

```go
func NewULID() (ULID, error)
```

- **Retornos:** `ULID`, `error`

NewULID gera um novo ULID monotônico usando o instante atual (UTC).

```go
func NewULIDAt(t time.Time) (ULID, error)
```

- **Parâmetros:** `t time.Time`
- **Retornos:** `ULID`, `error`

NewULIDAt gera um novo ULID monotônico para o instante fornecido.

```go
func ParseULID(s string) (ULID, error)
```

- **Parâmetros:** `s string`
- **Retornos:** `ULID`, `error`

ParseULID faz o parse de uma string Crockford Base32 de 26 caracteres.
Aceita maiúsculas, minúsculas e os aliases I/L->1 e O->0.

**Métodos:**

```go
func (u ULID) Compare(other ULID) int
```

- **Parâmetros:** `other ULID`
- **Retornos:** `int`

Compare compara u com other lexicograficamente (-1, 0 ou +1).

```go
func (u ULID) IsZero() bool
```

- **Retornos:** `bool`

IsZero indica se todos os 16 bytes do ULID são zero.

```go
func (u ULID) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON implementa json.Marshaler.

```go
func (u ULID) MarshalText() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalText implementa encoding.TextMarshaler.

```go
func (u *ULID) Scan(src any) error
```

- **Parâmetros:** `src any`
- **Retornos:** `error`

Scan implementa database/sql.Scanner.

```go
func (u ULID) String() string
```

- **Retornos:** `string`

String retorna a representação canônica Crockford Base32 de 26 caracteres.

```go
func (u ULID) Time() time.Time
```

- **Retornos:** `time.Time`

Time retorna o timestamp UTC embutido nos 48 bits iniciais do ULID.

```go
func (u *ULID) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON implementa json.Unmarshaler.

```go
func (u *ULID) UnmarshalText(text []byte) error
```

- **Parâmetros:** `text []byte`
- **Retornos:** `error`

UnmarshalText implementa encoding.TextUnmarshaler.

```go
func (u ULID) Value() (driver.Value, error)
```

- **Retornos:** `driver.Value`, `error`

Value implementa database/sql/driver.Valuer.

#### `type UUID` (named)

```go
type UUID [16]byte
```

UUID representa um identificador universal único de 128 bits (RFC 9562).

**Construtores:**

```go
func MustNewUUIDv7() UUID
```

- **Retornos:** `UUID`

MustNewUUIDv7 gera um novo UUIDv7 e entra em panic em caso de erro.

```go
func NewUUIDv7() (UUID, error)
```

- **Retornos:** `UUID`, `error`

NewUUIDv7 gera um novo UUIDv7 (RFC 9562) usando o instante atual (UTC).

```go
func NewUUIDv7At(t time.Time) (UUID, error)
```

- **Parâmetros:** `t time.Time`
- **Retornos:** `UUID`, `error`

NewUUIDv7At gera um novo UUIDv7 (RFC 9562) para o instante fornecido.
Layout: 48 bits unix_ts_ms | 4 bits version (7) | 12 bits rand_a |
2 bits variant (10) | 62 bits rand_b.

```go
func ParseUUID(s string) (UUID, error)
```

- **Parâmetros:** `s string`
- **Retornos:** `UUID`, `error`

ParseUUID faz o parse de uma string UUID no formato canônico
xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx (36 caracteres, case-insensitive).

**Métodos:**

```go
func (u UUID) IsZero() bool
```

- **Retornos:** `bool`

IsZero indica se todos os 16 bytes do UUID são zero.

```go
func (u UUID) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON implementa json.Marshaler.

```go
func (u UUID) MarshalText() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalText implementa encoding.TextMarshaler.

```go
func (u *UUID) Scan(src any) error
```

- **Parâmetros:** `src any`
- **Retornos:** `error`

Scan implementa database/sql.Scanner.

```go
func (u UUID) String() string
```

- **Retornos:** `string`

String retorna o UUID no formato canônico xxxxxxxx-xxxx-7xxx-yxxx-xxxxxxxxxxxx.

```go
func (u UUID) Time() time.Time
```

- **Retornos:** `time.Time`

Time retorna o timestamp UTC embutido nos 48 bits iniciais (válido para UUIDv7).

```go
func (u *UUID) UnmarshalJSON(data []byte) error
```

- **Parâmetros:** `data []byte`
- **Retornos:** `error`

UnmarshalJSON implementa json.Unmarshaler.

```go
func (u *UUID) UnmarshalText(text []byte) error
```

- **Parâmetros:** `text []byte`
- **Retornos:** `error`

UnmarshalText implementa encoding.TextUnmarshaler.

```go
func (u UUID) Value() (driver.Value, error)
```

- **Retornos:** `driver.Value`, `error`

Value implementa database/sql/driver.Valuer.

```go
func (u UUID) Variant() byte
```

- **Retornos:** `byte`

Variant retorna o campo de variante RFC 9562 (2 para 0b10xxxxxx).

```go
func (u UUID) Version() byte
```

- **Retornos:** `byte`

Version retorna o número da versão do UUID (7 para UUIDv7).

