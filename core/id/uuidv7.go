package id

import (
	"crypto/rand"
	"database/sql/driver"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"time"
)

// UUID representa um identificador universal único de 128 bits (RFC 9562).
type UUID [16]byte

// NewUUIDv7 gera um novo UUIDv7 (RFC 9562) usando o instante atual (UTC).
func NewUUIDv7() (UUID, error) {
	return NewUUIDv7At(time.Now())
}

// NewUUIDv7At gera um novo UUIDv7 (RFC 9562) para o instante fornecido.
// Layout: 48 bits unix_ts_ms | 4 bits version (7) | 12 bits rand_a |
// 2 bits variant (10) | 62 bits rand_b.
func NewUUIDv7At(t time.Time) (UUID, error) {
	var u UUID
	ms := uint64(t.UnixMilli())
	if ms > (1<<48)-1 {
		ms = (1 << 48) - 1
	}

	if _, err := io.ReadFull(rand.Reader, u[6:]); err != nil {
		return UUID{}, err
	}

	// 48 bits timestamp em milissegundos (big-endian).
	u[0] = byte(ms >> 40)
	u[1] = byte(ms >> 32)
	u[2] = byte(ms >> 24)
	u[3] = byte(ms >> 16)
	u[4] = byte(ms >> 8)
	u[5] = byte(ms)

	// Versão 7 (0111xxxx).
	u[6] = (u[6] & 0x0F) | 0x70

	// Variante RFC 4122/9562 (10xxxxxx).
	u[8] = (u[8] & 0x3F) | 0x80

	return u, nil
}

// MustNewUUIDv7 gera um novo UUIDv7 e entra em panic em caso de erro.
func MustNewUUIDv7() UUID {
	u, err := NewUUIDv7()
	if err != nil {
		panic(err)
	}
	return u
}

// ParseUUID faz o parse de uma string UUID no formato canônico
// xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx (36 caracteres, case-insensitive).
func ParseUUID(s string) (UUID, error) {
	if len(s) != 36 || s[8] != '-' || s[13] != '-' || s[18] != '-' || s[23] != '-' {
		return UUID{}, fmt.Errorf("%w: invalid format", ErrInvalidUUID)
	}

	var u UUID
	hexParts := [5]string{s[0:8], s[9:13], s[14:18], s[19:23], s[24:36]}
	offsets := [5]int{0, 4, 6, 8, 10}
	for i, part := range hexParts {
		if _, err := hex.Decode(u[offsets[i]:offsets[i]+len(part)/2], []byte(part)); err != nil {
			return UUID{}, fmt.Errorf("%w: %v", ErrInvalidUUID, err)
		}
	}
	return u, nil
}

// String retorna o UUID no formato canônico xxxxxxxx-xxxx-7xxx-yxxx-xxxxxxxxxxxx.
func (u UUID) String() string {
	var buf [36]byte
	hex.Encode(buf[0:8], u[0:4])
	buf[8] = '-'
	hex.Encode(buf[9:13], u[4:6])
	buf[13] = '-'
	hex.Encode(buf[14:18], u[6:8])
	buf[18] = '-'
	hex.Encode(buf[19:23], u[8:10])
	buf[23] = '-'
	hex.Encode(buf[24:36], u[10:16])
	return string(buf[:])
}

// Version retorna o número da versão do UUID (7 para UUIDv7).
func (u UUID) Version() byte {
	return u[6] >> 4
}

// Variant retorna o campo de variante RFC 9562 (2 para 0b10xxxxxx).
func (u UUID) Variant() byte {
	return u[8] >> 6
}

// Time retorna o timestamp UTC embutido nos 48 bits iniciais (válido para UUIDv7).
func (u UUID) Time() time.Time {
	ms := (int64(u[0]) << 40) |
		(int64(u[1]) << 32) |
		(int64(u[2]) << 24) |
		(int64(u[3]) << 16) |
		(int64(u[4]) << 8) |
		int64(u[5])
	return time.UnixMilli(ms).UTC()
}

// IsZero indica se todos os 16 bytes do UUID são zero.
func (u UUID) IsZero() bool {
	return u == UUID{}
}

// MarshalText implementa encoding.TextMarshaler.
func (u UUID) MarshalText() ([]byte, error) {
	return []byte(u.String()), nil
}

// UnmarshalText implementa encoding.TextUnmarshaler.
func (u *UUID) UnmarshalText(text []byte) error {
	parsed, err := ParseUUID(string(text))
	if err != nil {
		return err
	}
	*u = parsed
	return nil
}

// MarshalJSON implementa json.Marshaler.
func (u UUID) MarshalJSON() ([]byte, error) {
	return json.Marshal(u.String())
}

// UnmarshalJSON implementa json.Unmarshaler.
func (u *UUID) UnmarshalJSON(data []byte) error {
	var s string
	if err := json.Unmarshal(data, &s); err != nil {
		return fmt.Errorf("%w: %v", ErrInvalidUUID, err)
	}
	parsed, err := ParseUUID(s)
	if err != nil {
		return err
	}
	*u = parsed
	return nil
}

// Value implementa database/sql/driver.Valuer.
func (u UUID) Value() (driver.Value, error) {
	return u.String(), nil
}

// Scan implementa database/sql.Scanner.
func (u *UUID) Scan(src any) error {
	switch v := src.(type) {
	case nil:
		*u = UUID{}
		return nil
	case string:
		parsed, err := ParseUUID(v)
		if err != nil {
			return err
		}
		*u = parsed
		return nil
	case []byte:
		if len(v) == 16 {
			copy(u[:], v)
			return nil
		}
		parsed, err := ParseUUID(string(v))
		if err != nil {
			return err
		}
		*u = parsed
		return nil
	default:
		return fmt.Errorf("%w: unsupported scan type %T", ErrInvalidUUID, src)
	}
}
