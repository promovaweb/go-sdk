// Package id fornece geração, validação e serialização de identificadores
// ordenáveis por tempo para APIs e bancos de dados, usando exclusivamente a
// biblioteca padrão do Go.
//
// O pacote oferece três primitivas complementares:
//   - [ULID]: identificador de 128 bits (48 bits timestamp em ms + 80 bits de
//     entropia criptográfica) codificado em Crockford Base32 (26 caracteres),
//     com gerador monotônico thread-safe.
//   - [UUID]: identificador UUIDv7 conforme a RFC 9562 (48 bits timestamp em ms,
//     versão 7 e variante RFC 4122/9562).
//   - [PrefixID]: identificador de API no formato <prefix>_<ulid>, com validação
//     estrita de prefixo (^[a-z][a-z0-9]{1,15}$).
//
// Todos os tipos implementam [encoding.TextMarshaler],
// [encoding.TextUnmarshaler], [encoding/json.Marshaler],
// [encoding/json.Unmarshaler], [database/sql.Scanner] e
// [database/sql/driver.Valuer].
package id
